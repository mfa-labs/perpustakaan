package domain_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"perpus/internal/config"
	"perpus/internal/domain"
	"perpus/internal/tenant"

	"golang.org/x/crypto/bcrypt"
)

func serviceTestConfig(t *testing.T) config.Config {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Load()
	cfg.BcryptCost = bcrypt.MinCost
	cfg.DBPath = filepath.Join(dir, "legacy.db")
	cfg.UploadDir = filepath.Join(dir, "legacy-uploads")
	cfg.ControlDBPath = filepath.Join(dir, "control.db")
	cfg.TenantsDir = filepath.Join(dir, "tenants")
	cfg.SeedDir = filepath.Join(dir, "seed")
	cfg.DefaultDomains = nil
	cfg.PlatformDomains = []string{"su.gradiva.biz.id"}
	cfg.TenantBaseDomain = "gradiva.biz.id"
	cfg.PlatformAdminEmail = "platform@test.local"
	cfg.PlatformAdminPassword = "password"
	cfg.CloudflareAPIToken = ""
	cfg.CloudflareZoneID = ""
	cfg.CloudflareProxied = false
	cfg.FlyAPIToken = ""
	cfg.FlyAppName = ""
	return cfg
}

type fakeCFState struct {
	mu       sync.Mutex
	zones    map[string]string
	records  map[string][]domain.CFRecord
	nextID   int
	requests int
}

func newFakeCloudflare(t *testing.T, zones map[string]string) (*httptest.Server, *fakeCFState) {
	t.Helper()
	state := &fakeCFState{
		zones:   zones,
		records: map[string][]domain.CFRecord{},
		nextID:  1,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state.mu.Lock()
		defer state.mu.Unlock()
		state.requests++
		if r.Header.Get("Authorization") != "Bearer cf-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		write := func(result any) {
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"success": true,
				"errors":  []any{},
				"result":  result,
			})
		}
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/"), "/")
		switch {
		case len(parts) == 1 && parts[0] == "zones" && r.Method == http.MethodGet:
			name := r.URL.Query().Get("name")
			results := []map[string]string{}
			if id, ok := state.zones[name]; ok {
				results = append(results, map[string]string{"id": id, "name": name})
			}
			write(results)
		case len(parts) >= 3 && parts[0] == "zones" && parts[2] == "dns_records":
			zoneID := parts[1]
			switch r.Method {
			case http.MethodGet:
				recordType := r.URL.Query().Get("type")
				name := r.URL.Query().Get("name")
				out := []domain.CFRecord{}
				for _, rec := range state.records[zoneID] {
					if (recordType == "" || rec.Type == recordType) && (name == "" || rec.Name == name) {
						out = append(out, rec)
					}
				}
				write(out)
			case http.MethodPost:
				var rec domain.CFRecord
				_ = json.NewDecoder(r.Body).Decode(&rec)
				rec.ID = fmt.Sprintf("rec-%d", state.nextID)
				state.nextID++
				state.records[zoneID] = append(state.records[zoneID], rec)
				write(rec)
			case http.MethodPut:
				if len(parts) != 4 {
					http.NotFound(w, r)
					return
				}
				var rec domain.CFRecord
				_ = json.NewDecoder(r.Body).Decode(&rec)
				rec.ID = parts[3]
				for i := range state.records[zoneID] {
					if state.records[zoneID][i].ID == rec.ID {
						state.records[zoneID][i] = rec
						write(rec)
						return
					}
				}
				http.NotFound(w, r)
			case http.MethodDelete:
				if len(parts) != 4 {
					http.NotFound(w, r)
					return
				}
				id := parts[3]
				kept := make([]domain.CFRecord, 0, len(state.records[zoneID]))
				found := false
				for _, rec := range state.records[zoneID] {
					if rec.ID == id {
						found = true
						continue
					}
					kept = append(kept, rec)
				}
				if !found {
					http.NotFound(w, r)
					return
				}
				state.records[zoneID] = kept
				write(map[string]any{"id": id})
			default:
				http.NotFound(w, r)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, state
}

func (s *fakeCFState) recordsFor(zoneID string) []domain.CFRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]domain.CFRecord, len(s.records[zoneID]))
	copy(out, s.records[zoneID])
	return out
}

func (s *fakeCFState) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

type fakeFlyState struct {
	mu       sync.Mutex
	certs    map[string]domain.CertInfo
	deleted  []string
	requests int
}

func makeFlyCert(host string, active bool) domain.CertInfo {
	base := strings.TrimPrefix(host, "*.")
	req := domain.CertDNSRequirements{
		CNAME: "perpus.fly.dev",
		A:     []string{"1.2.3.4"},
		AAAA:  []string{"::1"},
	}
	req.ACMEChallenge.Name = "_acme-challenge." + base
	req.ACMEChallenge.Target = "challenge.flydns.net"
	req.Ownership.Name = "_fly-ownership." + base
	req.Ownership.AppValue = "app-123"
	req.Ownership.OrgValue = "org-456"

	info := domain.CertInfo{
		Hostname:        host,
		Status:          "pending_validation",
		ACMERequested:   true,
		DNSRequirements: req,
	}
	if active {
		info.Status = "active"
		info.Configured = true
		info.Validation = domain.CertValidation{
			DNSConfigured:          true,
			ALPNConfigured:         true,
			HTTPConfigured:         true,
			OwnershipTXTConfigured: true,
		}
	}
	return info
}

func newFakeFly(t *testing.T) (*httptest.Server, *fakeFlyState) {
	t.Helper()
	state := &fakeFlyState{certs: map[string]domain.CertInfo{}}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		state.mu.Lock()
		defer state.mu.Unlock()
		state.requests++
		if r.Header.Get("Authorization") != "Bearer fly-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		prefix := "/v1/apps/perpus/certificates/"
		if !strings.HasPrefix(r.URL.Path, prefix) {
			http.NotFound(w, r)
			return
		}
		rest := strings.TrimPrefix(r.URL.Path, prefix)
		if decoded, err := url.PathUnescape(rest); err == nil {
			rest = decoded
		}

		if rest == "acme" && r.Method == http.MethodPost {
			var body struct {
				Hostname string `json:"hostname"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			info := makeFlyCert(body.Hostname, false)
			state.certs[body.Hostname] = info
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(info)
			return
		}
		if strings.HasSuffix(rest, "/check") && r.Method == http.MethodPost {
			host := strings.TrimSuffix(rest, "/check")
			if _, ok := state.certs[host]; !ok {
				http.NotFound(w, r)
				return
			}
			info := makeFlyCert(host, true)
			state.certs[host] = info
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(info)
			return
		}
		host := rest
		switch r.Method {
		case http.MethodGet:
			info, ok := state.certs[host]
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(info)
		case http.MethodDelete:
			if _, ok := state.certs[host]; !ok {
				http.NotFound(w, r)
				return
			}
			delete(state.certs, host)
			state.deleted = append(state.deleted, host)
			w.WriteHeader(http.StatusNoContent)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv, state
}

func (s *fakeFlyState) deletedHosts() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, len(s.deleted))
	copy(out, s.deleted)
	return out
}

func (s *fakeFlyState) requestCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.requests
}

func findDomain(t *testing.T, tnt *tenant.Tenant, host string) tenant.Domain {
	t.Helper()
	for _, d := range tnt.Domains {
		if d.Domain == host {
			return d
		}
	}
	t.Fatalf("domain %s not found in tenant %+v", host, tnt.Domains)
	return tenant.Domain{}
}

func hasRecord(records []domain.CFRecord, recordType, name, content string, proxied bool) bool {
	for _, rec := range records {
		if rec.Type == recordType && rec.Name == name && rec.Content == content && rec.Proxied == proxied {
			return true
		}
	}
	return false
}

func TestServiceCustomDomainProvisionRefreshRemove(t *testing.T) {
	cfg := serviceTestConfig(t)
	cfSrv, cfState := newFakeCloudflare(t, map[string]string{"example.org": "zone-example"})
	flySrv, flyState := newFakeFly(t)
	cfg.CloudflareAPIToken = "cf-token"
	cfg.CloudflareAPIBase = cfSrv.URL
	cfg.FlyAPIToken = "fly-token"
	cfg.FlyAppName = "perpus"
	cfg.FlyAPIBase = flySrv.URL

	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()
	svc := domain.New(cfg, mgr)
	ctx := context.Background()

	tnt, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "alpha", Name: "Alpha", Kind: tenant.KindWebsiteSekolah,
	})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	auto := findDomain(t, tnt, "alpha.gradiva.biz.id")
	if auto.ManagedBy != tenant.ManagedInternal || auto.CertStatus != tenant.CertWildcard {
		t.Errorf("auto subdomain meta = %+v", auto)
	}

	proxied := true
	updated, err := svc.AddDomain(ctx, tnt.ID, "custom.example.org", &proxied)
	if err != nil {
		t.Fatalf("add domain: %v", err)
	}
	custom := findDomain(t, updated, "custom.example.org")
	if custom.ManagedBy != tenant.ManagedCloudflare {
		t.Errorf("managed_by = %q, want cloudflare", custom.ManagedBy)
	}
	if custom.Status != tenant.DomainPending {
		t.Errorf("status = %q, want pending", custom.Status)
	}
	if !custom.Proxied {
		t.Error("proxied flag not saved")
	}
	if custom.ZoneID != "zone-example" {
		t.Errorf("zone_id = %q, want zone-example", custom.ZoneID)
	}
	if len(custom.RecordIDs) != 3 {
		t.Errorf("record_ids = %v, want 3 records", custom.RecordIDs)
	}
	if len(custom.DNSInstructions) != 3 {
		t.Errorf("dns_instructions = %+v, want 3", custom.DNSInstructions)
	}

	records := cfState.recordsFor("zone-example")
	if !hasRecord(records, "CNAME", "custom.example.org", "perpus.fly.dev", true) {
		t.Errorf("missing main CNAME: %+v", records)
	}
	if !hasRecord(records, "CNAME", "_acme-challenge.custom.example.org", "challenge.flydns.net", false) {
		t.Errorf("missing acme challenge record: %+v", records)
	}
	if !hasRecord(records, "TXT", "_fly-ownership.custom.example.org", "app-123;org-456", false) {
		t.Errorf("missing ownership TXT record: %+v", records)
	}

	if resolved, err := mgr.Resolve(ctx, "custom.example.org"); err != nil || resolved.ID != tnt.ID {
		t.Fatalf("resolve custom domain = %+v, %v", resolved, err)
	}

	refreshed, err := svc.RefreshDomain(ctx, tnt.ID, "custom.example.org")
	if err != nil {
		t.Fatalf("refresh domain: %v", err)
	}
	custom = findDomain(t, refreshed, "custom.example.org")
	if custom.Status != tenant.DomainActive || custom.CertStatus != tenant.CertActive {
		t.Errorf("after refresh status=%q cert=%q, want active", custom.Status, custom.CertStatus)
	}
	if got := len(cfState.recordsFor("zone-example")); got != 3 {
		t.Errorf("records after refresh = %d, want 3 (no duplicates)", got)
	}

	removed, err := svc.RemoveDomain(ctx, tnt.ID, "custom.example.org")
	if err != nil {
		t.Fatalf("remove domain: %v", err)
	}
	if len(removed.Domains) != 1 {
		t.Errorf("domains after remove = %+v, want only internal subdomain", removed.Domains)
	}
	if got := len(cfState.recordsFor("zone-example")); got != 0 {
		t.Errorf("records after remove = %d, want 0", got)
	}
	if deleted := flyState.deletedHosts(); len(deleted) != 1 || deleted[0] != "custom.example.org" {
		t.Errorf("fly deleted = %v, want custom.example.org", deleted)
	}
	if _, err := mgr.Resolve(ctx, "custom.example.org"); !errors.Is(err, tenant.ErrTenantNotFound) {
		t.Errorf("resolve removed domain err = %v, want ErrTenantNotFound", err)
	}
}

func TestServiceCustomDomainOutsideCloudflareZone(t *testing.T) {
	cfg := serviceTestConfig(t)
	cfSrv, cfState := newFakeCloudflare(t, map[string]string{})
	flySrv, flyState := newFakeFly(t)
	cfg.CloudflareAPIToken = "cf-token"
	cfg.CloudflareAPIBase = cfSrv.URL
	cfg.FlyAPIToken = "fly-token"
	cfg.FlyAppName = "perpus"
	cfg.FlyAPIBase = flySrv.URL

	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()
	svc := domain.New(cfg, mgr)
	ctx := context.Background()

	tnt, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{Slug: "beta", Name: "Beta"})
	if err != nil {
		t.Fatalf("create tenant: %v", err)
	}
	updated, err := svc.AddDomain(ctx, tnt.ID, "other.net", nil)
	if err != nil {
		t.Fatalf("add manual domain: %v", err)
	}
	d := findDomain(t, updated, "other.net")
	if d.ManagedBy != tenant.ManagedManual || d.ZoneID != "" || len(d.RecordIDs) != 0 {
		t.Errorf("expected manual DNS mode, got %+v", d)
	}
	if len(d.DNSInstructions) < 3 {
		t.Errorf("dns instructions = %+v, want >= 3", d.DNSInstructions)
	}
	if got := len(cfState.recordsFor("zone-example")); got != 0 {
		t.Errorf("unexpected Cloudflare records: %d", got)
	}

	refreshed, err := svc.RefreshDomain(ctx, tnt.ID, "other.net")
	if err != nil {
		t.Fatalf("refresh: %v", err)
	}
	d = findDomain(t, refreshed, "other.net")
	if d.Status != tenant.DomainActive || d.CertStatus != tenant.CertActive {
		t.Errorf("after refresh status=%q cert=%q, want active", d.Status, d.CertStatus)
	}

	if _, err := svc.RemoveDomain(ctx, tnt.ID, "other.net"); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if deleted := flyState.deletedHosts(); len(deleted) != 1 || deleted[0] != "other.net" {
		t.Errorf("fly deleted = %v, want other.net", deleted)
	}
}

func TestServiceInternalSubdomainAndReservedPlatformHost(t *testing.T) {
	cfg := serviceTestConfig(t)
	cfSrv, cfState := newFakeCloudflare(t, map[string]string{"gradiva.biz.id": "zone-base"})
	flySrv, flyState := newFakeFly(t)
	cfg.CloudflareAPIToken = "cf-token"
	cfg.CloudflareAPIBase = cfSrv.URL
	cfg.CloudflareZoneID = "zone-base"
	cfg.FlyAPIToken = "fly-token"
	cfg.FlyAppName = "perpus"
	cfg.FlyAPIBase = flySrv.URL

	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()
	svc := domain.New(cfg, mgr)
	ctx := context.Background()

	if _, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{Slug: "su", Name: "Reserved"}); !errors.Is(err, tenant.ErrReservedDomain) {
		t.Errorf("slug su err = %v, want ErrReservedDomain", err)
	}
	tnt, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{Slug: "gamma", Name: "Gamma"})
	if err != nil {
		t.Fatalf("create gamma: %v", err)
	}
	updated, err := svc.AddDomain(ctx, tnt.ID, "delta.gradiva.biz.id", nil)
	if err != nil {
		t.Fatalf("add internal subdomain: %v", err)
	}
	d := findDomain(t, updated, "delta.gradiva.biz.id")
	if d.ManagedBy != tenant.ManagedInternal || d.CertStatus != tenant.CertWildcard {
		t.Errorf("internal subdomain meta = %+v", d)
	}
	if _, err := svc.AddDomain(ctx, tnt.ID, "su.gradiva.biz.id", nil); !errors.Is(err, tenant.ErrReservedDomain) {
		t.Errorf("reserved platform host err = %v, want ErrReservedDomain", err)
	}
	if _, err := svc.AddDomain(ctx, tnt.ID, "gradiva.biz.id", nil); !errors.Is(err, tenant.ErrReservedDomain) {
		t.Errorf("reserved apex host err = %v, want ErrReservedDomain", err)
	}
	if cfState.requestCount() != 0 || flyState.requestCount() != 0 {
		t.Errorf("internal subdomains must not call Cloudflare/Fly: cf=%d fly=%d",
			cfState.requestCount(), flyState.requestCount())
	}
}

func TestServiceSetupBaseDomain(t *testing.T) {
	cfg := serviceTestConfig(t)
	cfSrv, cfState := newFakeCloudflare(t, map[string]string{"gradiva.biz.id": "zone-base"})
	flySrv, _ := newFakeFly(t)
	cfg.CloudflareAPIToken = "cf-token"
	cfg.CloudflareZoneID = "zone-base"
	cfg.CloudflareAPIBase = cfSrv.URL
	cfg.FlyAPIToken = "fly-token"
	cfg.FlyAppName = "perpus"
	cfg.FlyAPIBase = flySrv.URL

	svc := domain.New(cfg, nil)
	ctx := context.Background()

	// A legacy apex A record conflicts with the CNAME Fly wants for the apex.
	cfState.records["zone-base"] = []domain.CFRecord{
		{ID: "legacy-apex", Type: "A", Name: "gradiva.biz.id", Content: "103.15.226.115", Proxied: true},
	}
	cfState.nextID = 100

	before, err := svc.BaseDomainStatus(ctx)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if before.Ready || before.CertStatus != "not_created" || !before.Configured {
		t.Errorf("before setup status = %+v", before)
	}

	status, err := svc.SetupBaseDomain(ctx)
	if err != nil {
		t.Fatalf("setup base domain: %v", err)
	}
	if !status.Ready || status.CertStatus != tenant.CertActive {
		t.Errorf("after setup status not ready: %+v", status)
	}
	if status.WildcardDomain != "*.gradiva.biz.id" || status.DNSRecord == nil {
		t.Errorf("wildcard status = %+v", status)
	}
	if status.ApexDomain != "gradiva.biz.id" || status.ApexDNSRecord == nil || !status.ApexReady {
		t.Errorf("apex status = %+v", status)
	}

	records := cfState.recordsFor("zone-base")
	if len(records) != 4 {
		t.Errorf("records = %d (%+v), want 4", len(records), records)
	}
	if !hasRecord(records, "CNAME", "*.gradiva.biz.id", "perpus.fly.dev", false) {
		t.Errorf("missing wildcard CNAME: %+v", records)
	}
	if !hasRecord(records, "CNAME", "gradiva.biz.id", "perpus.fly.dev", false) {
		t.Errorf("missing apex CNAME: %+v", records)
	}
	for _, rec := range records {
		if rec.Name == "gradiva.biz.id" && rec.Type == "A" {
			t.Errorf("legacy apex A record was not removed: %+v", rec)
		}
	}
	if !hasRecord(records, "CNAME", "_acme-challenge.gradiva.biz.id", "challenge.flydns.net", false) {
		t.Errorf("missing acme challenge record: %+v", records)
	}
	if !hasRecord(records, "TXT", "_fly-ownership.gradiva.biz.id", "app-123;org-456", false) {
		t.Errorf("missing ownership TXT record: %+v", records)
	}

	// Without credentials the status reports not configured and setup errors.
	unconfigured := cfg
	unconfigured.CloudflareAPIToken = ""
	unconfigured.FlyAPIToken = ""
	svcOff := domain.New(unconfigured, nil)
	offStatus, err := svcOff.BaseDomainStatus(ctx)
	if err != nil {
		t.Fatalf("unconfigured status: %v", err)
	}
	if offStatus.Configured || offStatus.Error == "" {
		t.Errorf("unconfigured status = %+v", offStatus)
	}
	if _, err := svcOff.SetupBaseDomain(ctx); !errors.Is(err, domain.ErrNotConfigured) {
		t.Errorf("setup unconfigured err = %v, want ErrNotConfigured", err)
	}
}
