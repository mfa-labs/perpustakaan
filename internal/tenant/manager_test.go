package tenant_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"perpus/internal/config"
	"perpus/internal/database"
	"perpus/internal/tenant"

	"golang.org/x/crypto/bcrypt"
)

func testConfig(t *testing.T) config.Config {
	t.Helper()
	dir := t.TempDir()
	cfg := config.Load()
	cfg.BcryptCost = bcrypt.MinCost
	cfg.DBPath = filepath.Join(dir, "legacy.db")
	cfg.UploadDir = filepath.Join(dir, "legacy-uploads")
	cfg.ControlDBPath = filepath.Join(dir, "control.db")
	cfg.TenantsDir = filepath.Join(dir, "tenants")
	cfg.SeedDir = filepath.Join(dir, "seed")
	cfg.PlatformDomains = []string{"admin.test"}
	cfg.DefaultDomains = nil
	cfg.PlatformAdminEmail = "platform@test.local"
	cfg.PlatformAdminPassword = "password"
	cfg.TenantBaseDomain = ""
	return cfg
}

func createLegacyFixture(t *testing.T, cfg config.Config) {
	t.Helper()
	db, err := database.Open(cfg.DBPath)
	if err != nil {
		t.Fatalf("open legacy db: %v", err)
	}
	if err := database.Migrate(db); err != nil {
		t.Fatalf("migrate legacy db: %v", err)
	}
	if err := database.SeedIfEmpty(db, cfg); err != nil {
		t.Fatalf("seed legacy db: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO settings (key, value, created_at, updated_at)
		VALUES ('seed_marker', 'legacy-value', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert seed marker: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close legacy db: %v", err)
	}
	covers := filepath.Join(cfg.UploadDir, "covers")
	if err := os.MkdirAll(covers, 0o755); err != nil {
		t.Fatalf("create legacy covers: %v", err)
	}
	if err := os.WriteFile(filepath.Join(covers, "marker.txt"), []byte("legacy-cover"), 0o644); err != nil {
		t.Fatalf("write legacy cover: %v", err)
	}
}

func TestValidationHelpers(t *testing.T) {
	if got := config.NormalizeHost("Admin.Test:8080"); got != "admin.test" {
		t.Errorf("NormalizeHost = %q, want admin.test", got)
	}
	if got := config.NormalizeHost("admin.test."); got != "admin.test" {
		t.Errorf("NormalizeHost trailing dot = %q, want admin.test", got)
	}
	slug, err := tenant.ValidateSlug(" SMPN-1 ")
	if err != nil || slug != "smpn-1" {
		t.Errorf("ValidateSlug = %q, %v; want smpn-1, nil", slug, err)
	}
	for _, bad := range []string{"", "a b", "_x", "-x"} {
		if _, err := tenant.ValidateSlug(bad); !errors.Is(err, tenant.ErrInvalidSlug) {
			t.Errorf("ValidateSlug(%q) err = %v, want ErrInvalidSlug", bad, err)
		}
	}
	domain, err := tenant.ValidateDomain(" Perpus.SMPN1.Sch.ID:8080 ")
	if err != nil || domain != "perpus.smpn1.sch.id" {
		t.Errorf("ValidateDomain = %q, %v; want perpus.smpn1.sch.id, nil", domain, err)
	}
	for _, bad := range []string{"", "http://a.test", "a.test/path", "a test"} {
		if _, err := tenant.ValidateDomain(bad); !errors.Is(err, tenant.ErrInvalidDomain) {
			t.Errorf("ValidateDomain(%q) err = %v, want ErrInvalidDomain", bad, err)
		}
	}
}

func TestLegacySnapshotSeedsAllTenantsAndClearReset(t *testing.T) {
	cfg := testConfig(t)
	createLegacyFixture(t, cfg)

	legacyBefore, err := os.ReadFile(cfg.DBPath)
	if err != nil {
		t.Fatalf("read legacy db: %v", err)
	}
	legacyCoverBefore, err := os.ReadFile(filepath.Join(cfg.UploadDir, "covers", "marker.txt"))
	if err != nil {
		t.Fatalf("read legacy cover: %v", err)
	}

	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()

	ctx := context.Background()
	a, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "alpha", Name: "Alpha", Domains: []string{"a.test"},
	})
	if err != nil {
		t.Fatalf("create alpha: %v", err)
	}
	b, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "beta", Name: "Beta", Domains: []string{"b.test"},
	})
	if err != nil {
		t.Fatalf("create beta: %v", err)
	}
	if a.DBPath == b.DBPath || a.UploadDir == b.UploadDir {
		t.Fatalf("tenants share storage: %+v vs %+v", a, b)
	}

	// Domain resolution normalizes case and port.
	resolved, err := mgr.Resolve(ctx, "A.TEST:8080")
	if err != nil || resolved.ID != a.ID {
		t.Fatalf("Resolve = %+v, %v; want tenant %d", resolved, err, a.ID)
	}
	if _, err := mgr.Resolve(ctx, "unknown.test"); !errors.Is(err, tenant.ErrTenantNotFound) {
		t.Fatalf("Resolve unknown err = %v, want ErrTenantNotFound", err)
	}

	// Both tenants clone the legacy DB and uploads.
	for _, tnt := range []*tenant.Tenant{a, b} {
		rt, err := mgr.Runtime(ctx, tnt)
		if err != nil {
			t.Fatalf("runtime %s: %v", tnt.Slug, err)
		}
		var marker string
		if err := rt.DB.QueryRow(`SELECT value FROM settings WHERE key = 'seed_marker'`).Scan(&marker); err != nil {
			t.Fatalf("marker %s: %v", tnt.Slug, err)
		}
		if marker != "legacy-value" {
			t.Errorf("marker %s = %q, want legacy-value", tnt.Slug, marker)
		}
		cover, err := os.ReadFile(filepath.Join(rt.UploadDir, "covers", "marker.txt"))
		if err != nil || string(cover) != "legacy-cover" {
			t.Errorf("cover %s = %q, %v; want legacy-cover", tnt.Slug, cover, err)
		}
	}

	// Legacy source files must remain untouched.
	legacyAfter, _ := os.ReadFile(cfg.DBPath)
	if string(legacyBefore) != string(legacyAfter) {
		t.Errorf("legacy DB was modified by snapshot")
	}
	legacyCoverAfter, _ := os.ReadFile(filepath.Join(cfg.UploadDir, "covers", "marker.txt"))
	if string(legacyCoverBefore) != string(legacyCoverAfter) {
		t.Errorf("legacy upload was modified by snapshot")
	}

	// Clear alpha: empty schema, no seed, uploads wiped, beta untouched.
	if _, err := mgr.ClearTenant(ctx, a.ID); err != nil {
		t.Fatalf("clear alpha: %v", err)
	}
	rtA, err := mgr.RuntimeBySlug(ctx, "alpha")
	if err != nil {
		t.Fatalf("reopen alpha: %v", err)
	}
	var users, books, markers int
	if err := rtA.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if err := rtA.DB.QueryRow(`SELECT COUNT(*) FROM books`).Scan(&books); err != nil {
		t.Fatalf("count books: %v", err)
	}
	if err := rtA.DB.QueryRow(`SELECT COUNT(*) FROM settings WHERE key = 'seed_marker'`).Scan(&markers); err != nil {
		t.Fatalf("count marker: %v", err)
	}
	if users != 0 || books != 0 || markers != 0 {
		t.Errorf("cleared alpha still has data: users=%d books=%d markers=%d", users, books, markers)
	}
	if _, err := os.Stat(filepath.Join(rtA.UploadDir, "covers", "marker.txt")); !os.IsNotExist(err) {
		t.Errorf("cleared alpha still has uploads: %v", err)
	}
	// Reopening a cleared tenant must not reseed it.
	rtA2, err := mgr.RuntimeBySlug(ctx, "alpha")
	if err != nil {
		t.Fatalf("reopen cleared alpha: %v", err)
	}
	if err := rtA2.DB.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&users); err != nil {
		t.Fatalf("count users after reopen: %v", err)
	}
	if users != 0 {
		t.Errorf("cleared tenant reseeded on open: users=%d", users)
	}

	rtB, err := mgr.RuntimeBySlug(ctx, "beta")
	if err != nil {
		t.Fatalf("beta runtime: %v", err)
	}
	var betaMarker string
	if err := rtB.DB.QueryRow(`SELECT value FROM settings WHERE key = 'seed_marker'`).Scan(&betaMarker); err != nil {
		t.Fatalf("beta marker: %v", err)
	}
	if betaMarker != "legacy-value" {
		t.Errorf("beta marker = %q, want legacy-value", betaMarker)
	}

	// Reset alpha restores seed data and uploads.
	if _, err := mgr.ResetTenant(ctx, a.ID); err != nil {
		t.Fatalf("reset alpha: %v", err)
	}
	rtA3, err := mgr.RuntimeBySlug(ctx, "alpha")
	if err != nil {
		t.Fatalf("reopen reset alpha: %v", err)
	}
	var restored string
	if err := rtA3.DB.QueryRow(`SELECT value FROM settings WHERE key = 'seed_marker'`).Scan(&restored); err != nil {
		t.Fatalf("restored marker: %v", err)
	}
	if restored != "legacy-value" {
		t.Errorf("restored marker = %q, want legacy-value", restored)
	}
	if cover, err := os.ReadFile(filepath.Join(rtA3.UploadDir, "covers", "marker.txt")); err != nil || string(cover) != "legacy-cover" {
		t.Errorf("restored cover = %q, %v; want legacy-cover", cover, err)
	}
}

func TestCreateTenantUniquenessAndDomainRules(t *testing.T) {
	cfg := testConfig(t)
	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()
	ctx := context.Background()

	a, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "alpha", Name: "Alpha", Domains: []string{"a.test"},
	})
	if err != nil {
		t.Fatalf("create alpha: %v", err)
	}
	if _, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "alpha", Name: "Alpha 2", Domains: []string{"a2.test"},
	}); !errors.Is(err, tenant.ErrSlugTaken) {
		t.Errorf("duplicate slug err = %v, want ErrSlugTaken", err)
	}
	if _, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "beta", Name: "Beta", Domains: []string{"A.TEST"},
	}); !errors.Is(err, tenant.ErrDomainTaken) {
		t.Errorf("duplicate domain err = %v, want ErrDomainTaken", err)
	}
	if _, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "gamma", Name: "Gamma", Domains: []string{"g.test"}, AdminEmail: "g@test.local",
	}); !errors.Is(err, tenant.ErrInvalidAdmin) {
		t.Errorf("admin pair err = %v, want ErrInvalidAdmin", err)
	}

	if _, err := mgr.AddDomain(ctx, a.ID, "b.test"); err != nil {
		t.Fatalf("add domain: %v", err)
	}
	if _, err := mgr.AddDomain(ctx, a.ID, "b.test"); !errors.Is(err, tenant.ErrDomainTaken) {
		t.Errorf("duplicate add err = %v, want ErrDomainTaken", err)
	}
	if _, err := mgr.RemoveDomain(ctx, a.ID, "a.test"); err != nil {
		t.Fatalf("remove first domain: %v", err)
	}
	if _, err := mgr.RemoveDomain(ctx, a.ID, "b.test"); !errors.Is(err, tenant.ErrLastDomain) {
		t.Errorf("remove last domain err = %v, want ErrLastDomain", err)
	}
}

func TestTenantKindAutoSubdomainAndReservedHost(t *testing.T) {
	cfg := testConfig(t)
	cfg.TenantBaseDomain = "gradiva.biz.id"
	cfg.PlatformDomains = []string{"su.gradiva.biz.id"}
	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	defer mgr.Close()
	ctx := context.Background()

	if _, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "x", Name: "X", Kind: "unknown",
	}); !errors.Is(err, tenant.ErrInvalidKind) {
		t.Errorf("invalid kind err = %v, want ErrInvalidKind", err)
	}
	if _, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "su", Name: "Reserved",
	}); !errors.Is(err, tenant.ErrReservedDomain) {
		t.Errorf("reserved slug err = %v, want ErrReservedDomain", err)
	}

	alpha, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{
		Slug: "alpha", Name: "Alpha", Kind: tenant.KindWebsiteSekolah,
	})
	if err != nil {
		t.Fatalf("create alpha without explicit domains: %v", err)
	}
	if alpha.Kind != tenant.KindWebsiteSekolah {
		t.Errorf("kind = %q, want website_sekolah", alpha.Kind)
	}
	if len(alpha.Domains) != 1 || alpha.Domains[0].Domain != "alpha.gradiva.biz.id" {
		t.Fatalf("domains = %+v, want auto subdomain alpha.gradiva.biz.id", alpha.Domains)
	}
	if alpha.Domains[0].ManagedBy != tenant.ManagedInternal || alpha.Domains[0].CertStatus != tenant.CertWildcard {
		t.Errorf("auto subdomain meta = %+v", alpha.Domains[0])
	}

	beta, err := mgr.CreateTenant(ctx, tenant.CreateTenantParams{Slug: "beta", Name: "Beta"})
	if err != nil {
		t.Fatalf("create beta: %v", err)
	}
	if beta.Kind != tenant.KindPerpustakaan {
		t.Errorf("default kind = %q, want perpustakaan", beta.Kind)
	}

	resolved, err := mgr.Resolve(ctx, "alpha.gradiva.biz.id")
	if err != nil || resolved.ID != alpha.ID {
		t.Fatalf("resolve auto subdomain = %+v, %v", resolved, err)
	}

	updated, err := mgr.UpdateTenant(ctx, alpha.ID, tenant.UpdateTenantParams{
		Name: "Alpha Baru", Kind: tenant.KindUMKM,
	})
	if err != nil {
		t.Fatalf("update tenant: %v", err)
	}
	if updated.Name != "Alpha Baru" || updated.Kind != tenant.KindUMKM {
		t.Errorf("updated tenant = %+v", updated)
	}
	kindOnly, err := mgr.UpdateTenant(ctx, alpha.ID, tenant.UpdateTenantParams{Kind: tenant.KindPerpustakaan})
	if err != nil {
		t.Fatalf("update kind only: %v", err)
	}
	if kindOnly.Name != "Alpha Baru" || kindOnly.Kind != tenant.KindPerpustakaan {
		t.Errorf("kind-only update = %+v", kindOnly)
	}

	if _, err := mgr.AddDomain(ctx, alpha.ID, "su.gradiva.biz.id"); !errors.Is(err, tenant.ErrReservedDomain) {
		t.Errorf("reserved domain add err = %v, want ErrReservedDomain", err)
	}
}

func TestControlMigrationFromLegacySchema(t *testing.T) {
	cfg := testConfig(t)
	db, err := database.Open(cfg.ControlDBPath)
	if err != nil {
		t.Fatalf("open legacy control db: %v", err)
	}
	if _, err := db.Exec(`
CREATE TABLE tenants (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    slug       TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    db_path    TEXT NOT NULL,
    upload_dir TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE tenant_domains (
    domain     TEXT PRIMARY KEY,
    tenant_id  INTEGER NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL
);
CREATE TABLE platform_admins (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    email      TEXT NOT NULL UNIQUE,
    password   TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);
CREATE TABLE platform_tokens (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    admin_id     INTEGER NOT NULL REFERENCES platform_admins(id) ON DELETE CASCADE,
    token_hash   TEXT NOT NULL UNIQUE,
    last_used_at TEXT,
    expires_at   TEXT NOT NULL,
    created_at   TEXT NOT NULL
);`); err != nil {
		t.Fatalf("create legacy control schema: %v", err)
	}
	tenantDir := filepath.Join(cfg.TenantsDir, "old")
	if _, err := db.Exec(`
		INSERT INTO tenants (slug, name, db_path, upload_dir, created_at, updated_at)
		VALUES ('old', 'Old', ?, ?, '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`,
		filepath.Join(tenantDir, "perpus.db"), filepath.Join(tenantDir, "uploads")); err != nil {
		t.Fatalf("insert legacy tenant: %v", err)
	}
	if _, err := db.Exec(`
		INSERT INTO tenant_domains (domain, tenant_id, created_at)
		VALUES ('old.test', 1, '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatalf("insert legacy domain: %v", err)
	}
	if err := db.Close(); err != nil {
		t.Fatalf("close legacy control db: %v", err)
	}

	mgr, err := tenant.NewManager(cfg)
	if err != nil {
		t.Fatalf("new manager on legacy schema: %v", err)
	}
	defer mgr.Close()

	tenants, err := mgr.ListTenants(context.Background())
	if err != nil {
		t.Fatalf("list tenants: %v", err)
	}
	if len(tenants) != 1 {
		t.Fatalf("tenants = %+v, want 1", tenants)
	}
	if tenants[0].Kind != tenant.KindPerpustakaan {
		t.Errorf("migrated kind = %q, want perpustakaan", tenants[0].Kind)
	}
	if len(tenants[0].Domains) != 1 {
		t.Fatalf("domains = %+v, want 1", tenants[0].Domains)
	}
	d := tenants[0].Domains[0]
	if d.Domain != "old.test" || d.Status != tenant.DomainActive || d.ManagedBy != tenant.ManagedManual || d.CertStatus != tenant.CertManual {
		t.Errorf("migrated domain = %+v", d)
	}

	var applied int
	if err := mgr.ControlDB().QueryRow(`SELECT COUNT(*) FROM control_migrations`).Scan(&applied); err != nil {
		t.Fatalf("count control migrations: %v", err)
	}
	if applied != 3 {
		t.Errorf("control_migrations = %d, want 3", applied)
	}
}
