package domain

import (
	"context"
	"errors"
	"log"
	"strings"

	"perpus/internal/config"
	"perpus/internal/tenant"
	"perpus/internal/timeutil"
)

// Service orchestrates Cloudflare DNS records and Fly certificates for tenant
// domains.
type Service struct {
	cfg config.Config
	mgr *tenant.Manager
	cf  *CloudflareClient
	fly *FlyClient
}

// New builds a domain automation service. mgr may be nil for CLI use of the
// base-domain helpers.
func New(cfg config.Config, mgr *tenant.Manager) *Service {
	return &Service{
		cfg: cfg,
		mgr: mgr,
		cf:  NewCloudflareClient(cfg.CloudflareAPIBase, cfg.CloudflareAPIToken),
		fly: NewFlyClient(cfg.FlyAPIBase, cfg.FlyAPIToken, cfg.FlyAppName),
	}
}

// CloudflareConfigured reports whether a Cloudflare API token is available.
func (s *Service) CloudflareConfigured() bool {
	return strings.TrimSpace(s.cfg.CloudflareAPIToken) != ""
}

// FlyConfigured reports whether Fly API credentials are complete.
func (s *Service) FlyConfigured() bool {
	return strings.TrimSpace(s.cfg.FlyAPIToken) != "" && strings.TrimSpace(s.cfg.FlyAppName) != ""
}

// Configured reports whether full domain automation is available.
func (s *Service) Configured() bool {
	return s.CloudflareConfigured() && s.FlyConfigured()
}

// BaseDomain returns the normalized tenant base domain.
func (s *Service) BaseDomain() string {
	return config.NormalizeHost(s.cfg.TenantBaseDomain)
}

func (s *Service) isInternalHost(host string) bool {
	base := s.BaseDomain()
	if base == "" {
		return false
	}
	return strings.HasSuffix(config.NormalizeHost(host), "."+base)
}

func (s *Service) findZone(ctx context.Context, host string) (Zone, error) {
	host = config.NormalizeHost(host)
	if host == "" {
		return Zone{}, ErrZoneNotFound
	}
	base := s.BaseDomain()
	if base != "" && (host == base || strings.HasSuffix(host, "."+base)) &&
		strings.TrimSpace(s.cfg.CloudflareZoneID) != "" {
		return Zone{ID: strings.TrimSpace(s.cfg.CloudflareZoneID), Name: base}, nil
	}
	labels := strings.Split(host, ".")
	for i := 0; i < len(labels)-1; i++ {
		candidate := strings.Join(labels[i:], ".")
		if strings.HasPrefix(candidate, "*.") {
			continue
		}
		zones, err := s.cf.ListZones(ctx, candidate)
		if err != nil {
			return Zone{}, err
		}
		for _, zone := range zones {
			if strings.EqualFold(config.NormalizeHost(zone.Name), candidate) {
				return zone, nil
			}
		}
	}
	return Zone{}, ErrZoneNotFound
}

func buildInstructions(host string, info *CertInfo) []tenant.DNSInstruction {
	if info == nil {
		return nil
	}
	req := info.DNSRequirements
	instructions := make([]tenant.DNSInstruction, 0, 4)

	if cname := strings.TrimSpace(req.CNAME); cname != "" {
		instructions = append(instructions, tenant.DNSInstruction{Type: "CNAME", Name: host, Value: cname})
	} else {
		for _, ip := range req.A {
			instructions = append(instructions, tenant.DNSInstruction{Type: "A", Name: host, Value: ip})
		}
		for _, ip := range req.AAAA {
			instructions = append(instructions, tenant.DNSInstruction{Type: "AAAA", Name: host, Value: ip})
		}
	}
	if req.ACMEChallenge.Name != "" && req.ACMEChallenge.Target != "" {
		instructions = append(instructions, tenant.DNSInstruction{
			Type:  "CNAME",
			Name:  req.ACMEChallenge.Name,
			Value: req.ACMEChallenge.Target,
		})
	}
	if req.Ownership.Name != "" {
		values := make([]string, 0, 2)
		if req.Ownership.AppValue != "" {
			values = append(values, req.Ownership.AppValue)
		}
		if req.Ownership.OrgValue != "" {
			values = append(values, req.Ownership.OrgValue)
		}
		if len(values) > 0 {
			instructions = append(instructions, tenant.DNSInstruction{
				Type:  "TXT",
				Name:  req.Ownership.Name,
				Value: strings.Join(values, ";"),
			})
		}
	}
	return instructions
}

func certStatusFromInfo(info *CertInfo) string {
	if info == nil {
		return tenant.CertPending
	}
	if info.Configured || strings.EqualFold(info.Status, "active") {
		return tenant.CertActive
	}
	if strings.TrimSpace(info.Status) == "" {
		return tenant.CertPending
	}
	return strings.ToLower(strings.TrimSpace(info.Status))
}

func domainStatusFromInfo(info *CertInfo) string {
	if info == nil {
		return tenant.DomainPending
	}
	if info.Configured || strings.EqualFold(info.Status, "active") {
		return tenant.DomainActive
	}
	if strings.Contains(strings.ToLower(info.Status), "error") {
		return tenant.DomainError
	}
	return tenant.DomainPending
}

func dnsStatusFromInfo(info *CertInfo) string {
	if info == nil {
		return "pending"
	}
	v := info.Validation
	if v.DNSConfigured || v.ALPNConfigured || v.HTTPConfigured || v.OwnershipTXTConfigured || info.Configured {
		return "configured"
	}
	return "pending"
}

func isAddressRecordType(recordType string) bool {
	switch strings.ToUpper(recordType) {
	case "A", "AAAA", "CNAME":
		return true
	default:
		return false
	}
}

// pruneAddressRecords removes address records for host that are not part of
// the desired instructions. Changing a host between A/AAAA and CNAME requires
// deleting the old record first, otherwise Cloudflare rejects the new one.
func (s *Service) pruneAddressRecords(ctx context.Context, zoneID, host string, instructions []tenant.DNSInstruction) error {
	desired := map[string]bool{}
	for _, inst := range instructions {
		if inst.Name == host && isAddressRecordType(inst.Type) {
			desired[strings.ToUpper(inst.Type)+"|"+inst.Value] = true
		}
	}
	records, err := s.cf.ListRecords(ctx, zoneID, "", host)
	if err != nil {
		return err
	}
	for _, rec := range records {
		if !strings.EqualFold(rec.Name, host) || !isAddressRecordType(rec.Type) {
			continue
		}
		if desired[strings.ToUpper(rec.Type)+"|"+rec.Content] {
			continue
		}
		if err := s.cf.DeleteRecord(ctx, zoneID, rec.ID); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) ensureCloudflareRecords(ctx context.Context, zoneID, host string, instructions []tenant.DNSInstruction, proxied bool) ([]string, error) {
	if err := s.pruneAddressRecords(ctx, zoneID, host, instructions); err != nil {
		return nil, err
	}
	ids := make([]string, 0, len(instructions))
	for _, inst := range instructions {
		rec := CFRecord{
			Type:    inst.Type,
			Name:    inst.Name,
			Content: inst.Value,
			TTL:     1,
			Proxied: false,
		}
		if inst.Name == host && inst.Type != "TXT" {
			rec.Proxied = proxied
		}
		saved, err := s.cf.EnsureRecord(ctx, zoneID, rec)
		if err != nil {
			return ids, err
		}
		if saved.ID != "" {
			ids = append(ids, saved.ID)
		}
	}
	return ids, nil
}

func (s *Service) cleanupStaleRecords(ctx context.Context, zoneID string, oldIDs, newIDs []string) {
	keep := map[string]bool{}
	for _, id := range newIDs {
		keep[id] = true
	}
	for _, id := range oldIDs {
		if id == "" || keep[id] {
			continue
		}
		if err := s.cf.DeleteRecord(ctx, zoneID, id); err != nil {
			log.Printf("domain: delete stale record %s: %v", id, err)
		}
	}
}

// AddDomain maps a domain to a tenant and provisions its DNS/certificate when
// automation is configured.
func (s *Service) AddDomain(ctx context.Context, tenantID int64, raw string, proxiedOverride *bool) (*tenant.Tenant, error) {
	if s.mgr == nil {
		return nil, ErrNotConfigured
	}
	host, err := tenant.ValidateDomain(raw)
	if err != nil {
		return nil, err
	}
	proxied := s.cfg.CloudflareProxied
	if proxiedOverride != nil {
		proxied = *proxiedOverride
	}

	if s.isInternalHost(host) {
		meta := tenant.DomainMeta{
			Status:        tenant.DomainActive,
			ManagedBy:     tenant.ManagedInternal,
			Proxied:       false,
			CertStatus:    tenant.CertWildcard,
			DNSStatus:     "wildcard",
			LastCheckedAt: timeutil.NowString(),
		}
		if _, err := s.mgr.AddDomainWithMeta(ctx, tenantID, host, meta); err != nil {
			return nil, err
		}
		return s.mgr.TenantByID(ctx, tenantID)
	}

	if !s.Configured() {
		meta := tenant.DomainMeta{
			Status:        tenant.DomainActive,
			ManagedBy:     tenant.ManagedManual,
			Proxied:       proxied,
			CertStatus:    tenant.CertManual,
			DNSStatus:     "manual",
			LastCheckedAt: timeutil.NowString(),
		}
		if _, err := s.mgr.AddDomainWithMeta(ctx, tenantID, host, meta); err != nil {
			return nil, err
		}
		return s.mgr.TenantByID(ctx, tenantID)
	}

	initial := tenant.DomainMeta{
		Status:     tenant.DomainPending,
		ManagedBy:  tenant.ManagedCloudflare,
		Proxied:    proxied,
		CertStatus: tenant.CertPending,
		DNSStatus:  "pending",
	}
	if _, err := s.mgr.AddDomainWithMeta(ctx, tenantID, host, initial); err != nil {
		return nil, err
	}

	info, err := s.fly.EnsureCertificate(ctx, host)
	if err != nil {
		s.recordError(ctx, tenantID, host, initial, "Fly: "+err.Error())
		return nil, &UpstreamError{Provider: "Fly", Err: err}
	}
	instructions := buildInstructions(host, info)
	meta := tenant.DomainMeta{
		Status:          domainStatusFromInfo(info),
		ManagedBy:       tenant.ManagedCloudflare,
		Proxied:         proxied,
		CertStatus:      certStatusFromInfo(info),
		DNSStatus:       dnsStatusFromInfo(info),
		LastError:       strings.Join(info.ValidationErrors, "; "),
		LastCheckedAt:   timeutil.NowString(),
		DNSInstructions: instructions,
	}

	zone, zoneErr := s.findZone(ctx, host)
	switch {
	case zoneErr == nil:
		ids, dnsErr := s.ensureCloudflareRecords(ctx, zone.ID, host, instructions, proxied)
		if dnsErr != nil {
			meta.ZoneID = zone.ID
			meta.RecordIDs = ids
			meta.Status = tenant.DomainError
			meta.LastError = "Cloudflare: " + dnsErr.Error()
			_, _ = s.mgr.UpdateDomainMeta(ctx, tenantID, host, meta)
			return nil, &UpstreamError{Provider: "Cloudflare", Err: dnsErr}
		}
		meta.ZoneID = zone.ID
		meta.RecordIDs = ids
	case errors.Is(zoneErr, ErrZoneNotFound):
		meta.ManagedBy = tenant.ManagedManual
		meta.ZoneID = ""
		meta.RecordIDs = nil
	default:
		meta.ManagedBy = tenant.ManagedManual
		meta.Status = tenant.DomainError
		meta.LastError = "Cloudflare: " + zoneErr.Error()
		_, _ = s.mgr.UpdateDomainMeta(ctx, tenantID, host, meta)
		return nil, &UpstreamError{Provider: "Cloudflare", Err: zoneErr}
	}

	if _, err := s.mgr.UpdateDomainMeta(ctx, tenantID, host, meta); err != nil {
		return nil, err
	}
	return s.mgr.TenantByID(ctx, tenantID)
}

func (s *Service) recordError(ctx context.Context, tenantID int64, host string, base tenant.DomainMeta, message string) {
	base.Status = tenant.DomainError
	base.LastError = message
	base.LastCheckedAt = timeutil.NowString()
	_, _ = s.mgr.UpdateDomainMeta(ctx, tenantID, host, base)
}

// RefreshDomain re-checks certificate validation and repairs managed DNS
// records when possible.
func (s *Service) RefreshDomain(ctx context.Context, tenantID int64, raw string) (*tenant.Tenant, error) {
	if s.mgr == nil {
		return nil, ErrNotConfigured
	}
	host, err := tenant.ValidateDomain(raw)
	if err != nil {
		return nil, err
	}
	existing, err := s.mgr.FindDomain(ctx, tenantID, host)
	if err != nil {
		return nil, err
	}
	if existing.ManagedBy == tenant.ManagedInternal {
		return s.mgr.TenantByID(ctx, tenantID)
	}
	if !s.FlyConfigured() {
		return nil, ErrNotConfigured
	}

	info, err := s.fly.CheckCertificate(ctx, host)
	if errors.Is(err, ErrCertNotFound) {
		info, err = s.fly.EnsureCertificate(ctx, host)
	}
	if err != nil {
		meta := metaFromExisting(existing)
		meta.Status = tenant.DomainError
		meta.LastError = "Fly: " + err.Error()
		meta.LastCheckedAt = timeutil.NowString()
		_, _ = s.mgr.UpdateDomainMeta(ctx, tenantID, host, meta)
		return nil, &UpstreamError{Provider: "Fly", Err: err}
	}

	instructions := buildInstructions(host, info)
	meta := metaFromExisting(existing)
	meta.Status = domainStatusFromInfo(info)
	meta.CertStatus = certStatusFromInfo(info)
	meta.DNSStatus = dnsStatusFromInfo(info)
	meta.LastError = strings.Join(info.ValidationErrors, "; ")
	meta.LastCheckedAt = timeutil.NowString()
	meta.DNSInstructions = instructions

	if existing.ManagedBy == tenant.ManagedCloudflare && existing.ZoneID != "" && s.CloudflareConfigured() {
		ids, dnsErr := s.ensureCloudflareRecords(ctx, existing.ZoneID, host, instructions, existing.Proxied)
		if dnsErr != nil {
			meta.Status = tenant.DomainError
			meta.LastError = "Cloudflare: " + dnsErr.Error()
			_, _ = s.mgr.UpdateDomainMeta(ctx, tenantID, host, meta)
			return nil, &UpstreamError{Provider: "Cloudflare", Err: dnsErr}
		}
		s.cleanupStaleRecords(ctx, existing.ZoneID, existing.RecordIDs, ids)
		meta.RecordIDs = ids
	}

	if _, err := s.mgr.UpdateDomainMeta(ctx, tenantID, host, meta); err != nil {
		return nil, err
	}
	return s.mgr.TenantByID(ctx, tenantID)
}

func metaFromExisting(d *tenant.Domain) tenant.DomainMeta {
	return tenant.DomainMeta{
		Status:          d.Status,
		ManagedBy:       d.ManagedBy,
		Proxied:         d.Proxied,
		CertStatus:      d.CertStatus,
		DNSStatus:       d.DNSStatus,
		LastError:       d.LastError,
		LastCheckedAt:   d.LastCheckedAt,
		DNSInstructions: d.DNSInstructions,
		ZoneID:          d.ZoneID,
		RecordIDs:       d.RecordIDs,
	}
}

// RemoveDomain cleans up managed DNS records and certificate then removes the
// domain mapping from the tenant.
func (s *Service) RemoveDomain(ctx context.Context, tenantID int64, raw string) (*tenant.Tenant, error) {
	if s.mgr == nil {
		return nil, ErrNotConfigured
	}
	host, err := tenant.ValidateDomain(raw)
	if err != nil {
		return nil, err
	}
	existing, err := s.mgr.FindDomain(ctx, tenantID, host)
	if err != nil {
		return nil, err
	}

	if existing.ManagedBy != tenant.ManagedInternal {
		if existing.ZoneID != "" && s.CloudflareConfigured() {
			for _, id := range existing.RecordIDs {
				if err := s.cf.DeleteRecord(ctx, existing.ZoneID, id); err != nil {
					log.Printf("domain: delete record %s for %s: %v", id, host, err)
				}
			}
		}
		if s.FlyConfigured() {
			if err := s.fly.DeleteCertificate(ctx, host); err != nil {
				log.Printf("domain: delete certificate %s: %v", host, err)
			}
		}
	}

	if _, err := s.mgr.RemoveDomainWithMeta(ctx, tenantID, host); err != nil {
		return nil, err
	}
	return s.mgr.TenantByID(ctx, tenantID)
}

// BaseDNSRecord is the summary of the wildcard DNS record for the base domain.
type BaseDNSRecord struct {
	ID      string `json:"id,omitempty"`
	Type    string `json:"type"`
	Name    string `json:"name"`
	Content string `json:"content"`
	Proxied bool   `json:"proxied"`
}

// BaseDomainStatus reports the readiness of the platform wildcard domain and
// its apex (landing page) hostname.
type BaseDomainStatus struct {
	BaseDomain           string                  `json:"base_domain"`
	PlatformHosts        []string                `json:"platform_hosts"`
	CloudflareConfigured bool                    `json:"cloudflare_configured"`
	FlyConfigured        bool                    `json:"fly_configured"`
	Configured           bool                    `json:"configured"`
	ZoneID               string                  `json:"zone_id,omitempty"`
	WildcardDomain       string                  `json:"wildcard_domain,omitempty"`
	DNSRecord            *BaseDNSRecord          `json:"dns_record,omitempty"`
	CertStatus           string                  `json:"cert_status,omitempty"`
	ValidationErrors     []string                `json:"validation_errors,omitempty"`
	DNSInstructions      []tenant.DNSInstruction `json:"dns_instructions,omitempty"`
	ApexDomain           string                  `json:"apex_domain,omitempty"`
	ApexDNSRecord        *BaseDNSRecord          `json:"apex_dns_record,omitempty"`
	ApexCertStatus       string                  `json:"apex_cert_status,omitempty"`
	ApexValidationErrors []string                `json:"apex_validation_errors,omitempty"`
	ApexDNSInstructions  []tenant.DNSInstruction `json:"apex_dns_instructions,omitempty"`
	ApexReady            bool                    `json:"apex_ready"`
	Ready                bool                    `json:"ready"`
	Error                string                  `json:"error,omitempty"`
}

func (s *Service) mainRecord(ctx context.Context, zoneID, host string) (*BaseDNSRecord, error) {
	records, err := s.cf.ListRecords(ctx, zoneID, "", host)
	if err != nil {
		return nil, err
	}
	for _, rec := range records {
		if !strings.EqualFold(rec.Name, host) || strings.EqualFold(rec.Type, "TXT") {
			continue
		}
		return &BaseDNSRecord{
			ID:      rec.ID,
			Type:    rec.Type,
			Name:    rec.Name,
			Content: rec.Content,
			Proxied: rec.Proxied,
		}, nil
	}
	return nil, nil
}

func (s *Service) certStatus(ctx context.Context, host string) (string, []string, []tenant.DNSInstruction, error) {
	info, err := s.fly.GetCertificate(ctx, host)
	if errors.Is(err, ErrCertNotFound) {
		return "not_created", nil, nil, nil
	}
	if err != nil {
		return "", nil, nil, err
	}
	return certStatusFromInfo(info), info.ValidationErrors, buildInstructions(host, info), nil
}

// BaseDomainStatus returns the current wildcard and apex DNS/certificate status.
func (s *Service) BaseDomainStatus(ctx context.Context) (*BaseDomainStatus, error) {
	status := &BaseDomainStatus{
		BaseDomain:           s.BaseDomain(),
		PlatformHosts:        s.cfg.PlatformDomains,
		CloudflareConfigured: s.CloudflareConfigured(),
		FlyConfigured:        s.FlyConfigured(),
		Configured:           s.Configured(),
	}
	if status.BaseDomain == "" {
		status.Error = "TENANT_BASE_DOMAIN belum diatur."
		return status, nil
	}
	if !status.Configured {
		status.Error = "CLOUDFLARE_API_TOKEN, FLY_API_TOKEN, dan FLY_APP_NAME belum lengkap."
		return status, nil
	}

	base := status.BaseDomain
	wildcard := "*." + base
	status.ApexDomain = base
	status.WildcardDomain = wildcard

	zone, err := s.findZone(ctx, wildcard)
	if err != nil {
		if errors.Is(err, ErrZoneNotFound) {
			status.Error = "Zone Cloudflare untuk base domain tidak ditemukan."
		} else {
			status.Error = "Cloudflare: " + err.Error()
		}
		return status, nil
	}
	status.ZoneID = zone.ID

	if rec, err := s.mainRecord(ctx, zone.ID, wildcard); err != nil {
		status.Error = "Cloudflare: " + err.Error()
	} else {
		status.DNSRecord = rec
	}

	if cert, errors_, instructions, err := s.certStatus(ctx, wildcard); err != nil {
		if status.Error == "" {
			status.Error = "Fly: " + err.Error()
		}
	} else {
		status.CertStatus = cert
		status.ValidationErrors = errors_
		status.DNSInstructions = instructions
	}

	if rec, err := s.mainRecord(ctx, zone.ID, base); err != nil {
		if status.Error == "" {
			status.Error = "Cloudflare: " + err.Error()
		}
	} else {
		status.ApexDNSRecord = rec
	}

	if cert, errors_, instructions, err := s.certStatus(ctx, base); err != nil {
		if status.Error == "" {
			status.Error = "Fly: " + err.Error()
		}
	} else {
		status.ApexCertStatus = cert
		status.ApexValidationErrors = errors_
		status.ApexDNSInstructions = instructions
	}

	wildcardReady := status.DNSRecord != nil && status.CertStatus == tenant.CertActive
	status.ApexReady = status.ApexDNSRecord != nil && status.ApexCertStatus == tenant.CertActive
	status.Ready = wildcardReady && status.ApexReady
	return status, nil
}

// SetupBaseDomain ensures the apex and wildcard DNS records and Fly
// certificates for the base domain exist, then returns the refreshed status.
func (s *Service) SetupBaseDomain(ctx context.Context) (*BaseDomainStatus, error) {
	base := s.BaseDomain()
	if base == "" {
		return nil, ErrNotConfigured
	}
	if !s.Configured() {
		return nil, ErrNotConfigured
	}

	for _, host := range []string{base, "*." + base} {
		zone, err := s.findZone(ctx, host)
		if err != nil {
			return nil, &UpstreamError{Provider: "Cloudflare", Err: err}
		}
		info, err := s.fly.EnsureCertificate(ctx, host)
		if err != nil {
			return nil, &UpstreamError{Provider: "Fly", Err: err}
		}
		instructions := buildInstructions(host, info)
		if _, err := s.ensureCloudflareRecords(ctx, zone.ID, host, instructions, s.cfg.CloudflareProxied); err != nil {
			return nil, &UpstreamError{Provider: "Cloudflare", Err: err}
		}
		if checked, err := s.fly.CheckCertificate(ctx, host); err == nil {
			instructions = buildInstructions(host, checked)
			if _, err := s.ensureCloudflareRecords(ctx, zone.ID, host, instructions, s.cfg.CloudflareProxied); err != nil {
				return nil, &UpstreamError{Provider: "Cloudflare", Err: err}
			}
		}
	}
	return s.BaseDomainStatus(ctx)
}
