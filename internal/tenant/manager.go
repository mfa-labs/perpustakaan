package tenant

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"perpus/internal/auth"
	"perpus/internal/config"
	"perpus/internal/database"
	"perpus/internal/store"
	"perpus/internal/timeutil"
)

// Manager owns the control database, domain cache and per-tenant runtimes.
type Manager struct {
	cfg     config.Config
	control *sql.DB

	mu        sync.RWMutex
	hostCache map[string]*Tenant
	runtimes  map[int64]*Runtime
}

type controlMigration struct {
	name string
	sql  string
}

var controlMigrations = []controlMigration{
	{
		name: "0001_control_init",
		sql: `
CREATE TABLE IF NOT EXISTS tenants (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    slug       TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    db_path    TEXT NOT NULL,
    upload_dir TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS tenant_domains (
    domain     TEXT PRIMARY KEY,
    tenant_id  INTEGER NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    created_at TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_tenant_domains_tenant ON tenant_domains(tenant_id);

CREATE TABLE IF NOT EXISTS platform_admins (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    name       TEXT NOT NULL,
    email      TEXT NOT NULL UNIQUE,
    password   TEXT NOT NULL,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS platform_tokens (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    admin_id     INTEGER NOT NULL REFERENCES platform_admins(id) ON DELETE CASCADE,
    token_hash   TEXT NOT NULL UNIQUE,
    last_used_at TEXT,
    expires_at   TEXT NOT NULL,
    created_at   TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_platform_tokens_admin ON platform_tokens(admin_id);
`,
	},
	{
		name: "0002_tenant_kind",
		sql:  `ALTER TABLE tenants ADD COLUMN kind TEXT NOT NULL DEFAULT 'perpustakaan';`,
	},
	{
		name: "0003_domain_automation",
		sql: `
ALTER TABLE tenant_domains ADD COLUMN status TEXT NOT NULL DEFAULT 'active';
ALTER TABLE tenant_domains ADD COLUMN managed_by TEXT NOT NULL DEFAULT 'manual';
ALTER TABLE tenant_domains ADD COLUMN proxied INTEGER NOT NULL DEFAULT 0;
ALTER TABLE tenant_domains ADD COLUMN zone_id TEXT NOT NULL DEFAULT '';
ALTER TABLE tenant_domains ADD COLUMN record_ids TEXT NOT NULL DEFAULT '[]';
ALTER TABLE tenant_domains ADD COLUMN dns_requirements TEXT NOT NULL DEFAULT '[]';
ALTER TABLE tenant_domains ADD COLUMN cert_status TEXT NOT NULL DEFAULT 'manual';
ALTER TABLE tenant_domains ADD COLUMN dns_status TEXT NOT NULL DEFAULT 'manual';
ALTER TABLE tenant_domains ADD COLUMN last_error TEXT NOT NULL DEFAULT '';
ALTER TABLE tenant_domains ADD COLUMN last_checked_at TEXT NOT NULL DEFAULT '';
ALTER TABLE tenant_domains ADD COLUMN updated_at TEXT NOT NULL DEFAULT '';
`,
	},
}

// NewManager opens the control plane, bootstraps the platform admin, prepares
// the seed template and creates the default tenant when configured.
func NewManager(cfg config.Config) (*Manager, error) {
	if err := os.MkdirAll(cfg.TenantsDir, 0o755); err != nil {
		return nil, fmt.Errorf("create tenants dir: %w", err)
	}
	control, err := database.Open(cfg.ControlDBPath)
	if err != nil {
		return nil, fmt.Errorf("open control db: %w", err)
	}
	m := &Manager{
		cfg:       cfg,
		control:   control,
		hostCache: map[string]*Tenant{},
		runtimes:  map[int64]*Runtime{},
	}
	if err := m.initControlSchema(); err != nil {
		m.Close()
		return nil, err
	}
	if err := m.ensurePlatformAdmin(); err != nil {
		m.Close()
		return nil, err
	}
	if err := m.ensureSeedTemplate(); err != nil {
		m.Close()
		return nil, err
	}
	if err := m.ensureDefaultTenant(); err != nil {
		m.Close()
		return nil, err
	}
	return m, nil
}

func (m *Manager) initControlSchema() error {
	if _, err := m.control.Exec(`
CREATE TABLE IF NOT EXISTS control_migrations (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    migration  TEXT NOT NULL UNIQUE,
    applied_at TEXT NOT NULL
)`); err != nil {
		return fmt.Errorf("create control_migrations: %w", err)
	}

	applied := map[string]bool{}
	rows, err := m.control.Query(`SELECT migration FROM control_migrations`)
	if err != nil {
		return fmt.Errorf("read control_migrations: %w", err)
	}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			rows.Close()
			return err
		}
		applied[name] = true
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	rows.Close()

	for _, migration := range controlMigrations {
		if applied[migration.name] {
			continue
		}
		tx, err := m.control.BeginTx(context.Background(), nil)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(migration.sql); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply control migration %s: %w", migration.name, err)
		}
		if _, err := tx.Exec(
			`INSERT INTO control_migrations (migration, applied_at) VALUES (?, ?)`,
			migration.name, timeutil.NowString(),
		); err != nil {
			tx.Rollback()
			return fmt.Errorf("record control migration %s: %w", migration.name, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit control migration %s: %w", migration.name, err)
		}
	}
	return nil
}

func (m *Manager) ensurePlatformAdmin() error {
	var count int
	if err := m.control.QueryRow(`SELECT COUNT(*) FROM platform_admins`).Scan(&count); err != nil {
		return fmt.Errorf("count platform admins: %w", err)
	}
	if count > 0 {
		return nil
	}
	hash, err := auth.HashPassword(m.cfg.PlatformAdminPassword, m.cfg.BcryptCost)
	if err != nil {
		return fmt.Errorf("hash platform admin password: %w", err)
	}
	now := timeutil.NowString()
	if _, err := m.control.Exec(
		`INSERT INTO platform_admins (name, email, password, created_at, updated_at)
		 VALUES (?, ?, ?, ?, ?)`,
		"Platform Admin", m.cfg.PlatformAdminEmail, hash, now, now,
	); err != nil {
		return fmt.Errorf("create platform admin: %w", err)
	}
	if m.cfg.PlatformAdminPassword == "password" {
		log.Printf("peringatan: platform admin memakai password default; set PLATFORM_ADMIN_PASSWORD")
	}
	return nil
}

func (m *Manager) ensureDefaultTenant() error {
	var count int
	if err := m.control.QueryRow(`SELECT COUNT(*) FROM tenants`).Scan(&count); err != nil {
		return fmt.Errorf("count tenants: %w", err)
	}
	if count > 0 || len(m.cfg.DefaultDomains) == 0 {
		return nil
	}
	slug := NormalizeSlug(m.cfg.DefaultTenantSlug)
	if slug == "" {
		slug = "default"
	}
	_, err := m.CreateTenant(context.Background(), CreateTenantParams{
		Slug:    slug,
		Name:    "Perpustakaan",
		Kind:    KindPerpustakaan,
		Domains: m.cfg.DefaultDomains,
	})
	if errors.Is(err, ErrSlugTaken) || errors.Is(err, ErrDomainTaken) || errors.Is(err, ErrReservedDomain) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("create default tenant: %w", err)
	}
	return nil
}

// ControlDB exposes the control-plane database for platform admin storage.
func (m *Manager) ControlDB() *sql.DB { return m.control }

// Config exposes the manager configuration.
func (m *Manager) Config() config.Config { return m.cfg }

// Ping checks the control database connection.
func (m *Manager) Ping(ctx context.Context) error {
	if m.control == nil {
		return errors.New("control database closed")
	}
	return m.control.PingContext(ctx)
}

// Close closes every cached tenant database and the control database.
func (m *Manager) Close() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	var firstErr error
	for id, rt := range m.runtimes {
		if err := rt.DB.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		delete(m.runtimes, id)
	}
	if m.control != nil {
		if err := m.control.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
		m.control = nil
	}
	m.hostCache = map[string]*Tenant{}
	return firstErr
}

// Resolve maps a request host to a tenant. Unknown hosts yield ErrTenantNotFound.
func (m *Manager) Resolve(ctx context.Context, host string) (*Tenant, error) {
	host = NormalizeHost(host)
	if host == "" {
		return nil, ErrTenantNotFound
	}

	m.mu.RLock()
	if t, ok := m.hostCache[host]; ok {
		m.mu.RUnlock()
		return t, nil
	}
	m.mu.RUnlock()

	m.mu.Lock()
	defer m.mu.Unlock()
	if t, ok := m.hostCache[host]; ok {
		return t, nil
	}
	t, err := m.fetchTenantByDomain(ctx, host)
	if err != nil {
		return nil, err
	}
	m.hostCache[host] = t
	return t, nil
}

// Runtime returns the live resources for a tenant, opening its database lazily.
func (m *Manager) Runtime(ctx context.Context, t *Tenant) (*Runtime, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if rt, ok := m.runtimes[t.ID]; ok {
		return rt, nil
	}
	return m.openRuntimeLocked(t)
}

func (m *Manager) openRuntimeLocked(t *Tenant) (*Runtime, error) {
	if err := os.MkdirAll(t.UploadDir, 0o755); err != nil {
		return nil, err
	}
	db, err := database.Open(t.DBPath)
	if err != nil {
		return nil, err
	}
	if err := database.Migrate(db); err != nil {
		_ = db.Close()
		return nil, err
	}
	rt := &Runtime{
		Tenant:    t,
		DB:        db,
		Store:     store.New(db),
		UploadDir: t.UploadDir,
	}
	m.runtimes[t.ID] = rt
	return rt, nil
}

// RuntimeBySlug returns the runtime for a tenant slug.
func (m *Manager) RuntimeBySlug(ctx context.Context, slug string) (*Runtime, error) {
	t, err := m.fetchTenantBySlug(ctx, NormalizeSlug(slug))
	if err != nil {
		return nil, err
	}
	return m.Runtime(ctx, t)
}

// TenantByID returns a tenant with its domains.
func (m *Manager) TenantByID(ctx context.Context, id int64) (*Tenant, error) {
	return m.fetchTenantByID(ctx, id)
}

func (m *Manager) fetchTenantByID(ctx context.Context, id int64) (*Tenant, error) {
	var t Tenant
	err := m.control.QueryRowContext(ctx, `
		SELECT id, slug, name, kind, db_path, upload_dir, created_at, updated_at
		FROM tenants WHERE id = ?`, id,
	).Scan(&t.ID, &t.Slug, &t.Name, &t.Kind, &t.DBPath, &t.UploadDir, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTenantNotFound
	}
	if err != nil {
		return nil, err
	}
	domains, err := m.tenantDomains(ctx, id)
	if err != nil {
		return nil, err
	}
	t.Domains = domains
	return &t, nil
}

func (m *Manager) fetchTenantBySlug(ctx context.Context, slug string) (*Tenant, error) {
	var id int64
	err := m.control.QueryRowContext(ctx, `SELECT id FROM tenants WHERE slug = ?`, slug).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTenantNotFound
	}
	if err != nil {
		return nil, err
	}
	return m.fetchTenantByID(ctx, id)
}

func (m *Manager) fetchTenantByDomain(ctx context.Context, domain string) (*Tenant, error) {
	var id int64
	err := m.control.QueryRowContext(ctx, `SELECT tenant_id FROM tenant_domains WHERE domain = ?`, domain).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrTenantNotFound
	}
	if err != nil {
		return nil, err
	}
	return m.fetchTenantByID(ctx, id)
}

const domainColumns = `domain, status, managed_by, proxied, zone_id, record_ids,
	dns_requirements, cert_status, dns_status, last_error, last_checked_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func scanDomain(sc rowScanner) (*Domain, error) {
	var (
		d            Domain
		proxied      int
		recordIDs    string
		requirements string
	)
	if err := sc.Scan(
		&d.Domain, &d.Status, &d.ManagedBy, &proxied, &d.ZoneID, &recordIDs,
		&requirements, &d.CertStatus, &d.DNSStatus, &d.LastError, &d.LastCheckedAt,
	); err != nil {
		return nil, err
	}
	d.Proxied = proxied == 1
	d.RecordIDs = decodeStringList(recordIDs)
	d.DNSInstructions = decodeInstructions(requirements)
	return &d, nil
}

func (m *Manager) tenantDomains(ctx context.Context, id int64) ([]Domain, error) {
	rows, err := m.control.QueryContext(ctx,
		`SELECT `+domainColumns+` FROM tenant_domains WHERE tenant_id = ? ORDER BY domain`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	domains := []Domain{}
	for rows.Next() {
		d, err := scanDomain(rows)
		if err != nil {
			return nil, err
		}
		domains = append(domains, *d)
	}
	return domains, rows.Err()
}

// CreateTenantParams describes a new tenant and its optional initial admin.
type CreateTenantParams struct {
	Slug          string
	Name          string
	Kind          string
	Domains       []string
	AdminEmail    string
	AdminPassword string
}

// UpdateTenantParams holds the mutable tenant fields. Empty fields are left
// unchanged.
type UpdateTenantParams struct {
	Name string
	Kind string
}

// CreateTenant provisions a tenant by cloning the seed template into its own
// database and uploads directory.
func (m *Manager) CreateTenant(ctx context.Context, p CreateTenantParams) (*Tenant, error) {
	slug, err := ValidateSlug(p.Slug)
	if err != nil {
		return nil, err
	}
	kind, err := ValidateKind(p.Kind)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(p.Name)
	if name == "" {
		return nil, ErrInvalidName
	}

	autoDomain := m.cfg.TenantSubdomain(slug)
	if autoDomain != "" {
		if _, err := m.validateTenantDomain(autoDomain); err != nil {
			return nil, err
		}
	}

	var domains []string
	seen := map[string]bool{}
	for _, raw := range p.Domains {
		domain, err := m.validateTenantDomain(raw)
		if err != nil {
			return nil, err
		}
		if seen[domain] {
			continue
		}
		seen[domain] = true
		domains = append(domains, domain)
	}
	if autoDomain != "" && !seen[autoDomain] {
		domains = append(domains, autoDomain)
	}
	if len(domains) == 0 {
		return nil, ErrInvalidDomain
	}

	adminEmail := strings.TrimSpace(p.AdminEmail)
	if (adminEmail == "") != (p.AdminPassword == "") {
		return nil, ErrInvalidAdmin
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	var count int
	if err := m.control.QueryRowContext(ctx, `SELECT COUNT(*) FROM tenants WHERE slug = ?`, slug).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrSlugTaken
	}
	for _, domain := range domains {
		if err := m.control.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM tenant_domains WHERE domain = ?`, domain).Scan(&count); err != nil {
			return nil, err
		}
		if count > 0 {
			return nil, ErrDomainTaken
		}
	}

	tenantDir := filepath.Join(m.cfg.TenantsDir, slug)
	dbPath := filepath.Join(tenantDir, "perpus.db")
	uploadDir := filepath.Join(tenantDir, "uploads")

	if err := m.cloneSeedTo(dbPath, uploadDir); err != nil {
		_ = os.RemoveAll(tenantDir)
		return nil, err
	}
	if err := m.applyInitialAdmin(dbPath, adminEmail, p.AdminPassword); err != nil {
		_ = os.RemoveAll(tenantDir)
		return nil, err
	}

	now := timeutil.NowString()
	tx, err := m.control.BeginTx(ctx, nil)
	if err != nil {
		_ = os.RemoveAll(tenantDir)
		return nil, err
	}
	res, err := tx.ExecContext(ctx, `
		INSERT INTO tenants (slug, name, kind, db_path, upload_dir, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		slug, name, kind, dbPath, uploadDir, now, now,
	)
	if err != nil {
		tx.Rollback()
		_ = os.RemoveAll(tenantDir)
		if isUniqueErr(err) {
			return nil, ErrSlugTaken
		}
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		tx.Rollback()
		_ = os.RemoveAll(tenantDir)
		return nil, err
	}
	for _, domain := range domains {
		meta := manualDomainMeta()
		if domain == autoDomain {
			meta = internalDomainMeta()
		}
		if err := insertDomainRow(ctx, tx, id, domain, meta, now); err != nil {
			tx.Rollback()
			_ = os.RemoveAll(tenantDir)
			if isUniqueErr(err) {
				return nil, ErrDomainTaken
			}
			return nil, err
		}
	}
	if err := tx.Commit(); err != nil {
		_ = os.RemoveAll(tenantDir)
		return nil, err
	}

	m.hostCache = map[string]*Tenant{}
	return m.fetchTenantByID(ctx, id)
}

func manualDomainMeta() DomainMeta {
	return DomainMeta{
		Status:     DomainActive,
		ManagedBy:  ManagedManual,
		CertStatus: CertManual,
		DNSStatus:  "manual",
	}
}

func internalDomainMeta() DomainMeta {
	return DomainMeta{
		Status:     DomainActive,
		ManagedBy:  ManagedInternal,
		CertStatus: CertWildcard,
		DNSStatus:  "wildcard",
	}
}

type execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

func insertDomainRow(ctx context.Context, ex execer, tenantID int64, domain string, meta DomainMeta, now string) error {
	meta = normalizeDomainMeta(meta)
	_, err := ex.ExecContext(ctx, `
		INSERT INTO tenant_domains
		  (domain, tenant_id, created_at, status, managed_by, proxied, zone_id,
		   record_ids, dns_requirements, cert_status, dns_status, last_error,
		   last_checked_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		domain, tenantID, now, meta.Status, meta.ManagedBy, boolToInt(meta.Proxied),
		meta.ZoneID, encodeStringList(meta.RecordIDs), encodeInstructions(meta.DNSInstructions),
		meta.CertStatus, meta.DNSStatus, meta.LastError, meta.LastCheckedAt, now,
	)
	return err
}

func normalizeDomainMeta(meta DomainMeta) DomainMeta {
	if meta.Status == "" {
		meta.Status = DomainActive
	}
	if meta.ManagedBy == "" {
		meta.ManagedBy = ManagedManual
	}
	if meta.CertStatus == "" {
		meta.CertStatus = CertManual
	}
	if meta.DNSStatus == "" {
		meta.DNSStatus = "manual"
	}
	if meta.RecordIDs == nil {
		meta.RecordIDs = []string{}
	}
	if meta.DNSInstructions == nil {
		meta.DNSInstructions = []DNSInstruction{}
	}
	return meta
}

func (m *Manager) applyInitialAdmin(dbPath, email, password string) error {
	if email == "" && password == "" {
		return nil
	}
	db, err := database.Open(dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	hash, err := auth.HashPassword(password, m.cfg.BcryptCost)
	if err != nil {
		return err
	}
	now := timeutil.NowString()

	var id int64
	err = db.QueryRow(`SELECT id FROM users WHERE role = 'admin' ORDER BY id LIMIT 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		_, err = db.Exec(`
			INSERT INTO users (role, name, email, password, created_at, updated_at)
			VALUES ('admin', 'Admin', ?, ?, ?, ?)`,
			email, hash, now, now,
		)
		return err
	}
	if err != nil {
		return err
	}
	_, err = db.Exec(`UPDATE users SET email = ?, password = ?, updated_at = ? WHERE id = ?`,
		email, hash, now, id)
	return err
}

// ListTenants returns every tenant with its mapped domains.
func (m *Manager) ListTenants(ctx context.Context) ([]Tenant, error) {
	rows, err := m.control.QueryContext(ctx, `
		SELECT id, slug, name, kind, db_path, upload_dir, created_at, updated_at
		FROM tenants ORDER BY name COLLATE NOCASE, id`)
	if err != nil {
		return nil, err
	}
	var tenants []Tenant
	for rows.Next() {
		var t Tenant
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Kind, &t.DBPath, &t.UploadDir, &t.CreatedAt, &t.UpdatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		tenants = append(tenants, t)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}
	rows.Close()

	// Load domains after closing the first cursor: the control DB has a single
	// connection so nested queries while rows are open would deadlock.
	for i := range tenants {
		domains, err := m.tenantDomains(ctx, tenants[i].ID)
		if err != nil {
			return nil, err
		}
		tenants[i].Domains = domains
	}
	if tenants == nil {
		tenants = []Tenant{}
	}
	return tenants, nil
}

// UpdateTenant updates a tenant's name and/or kind; empty fields are unchanged.
func (m *Manager) UpdateTenant(ctx context.Context, id int64, p UpdateTenantParams) (*Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	current, err := m.fetchTenantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	name := current.Name
	if trimmed := strings.TrimSpace(p.Name); trimmed != "" {
		name = trimmed
	}
	kind := current.Kind
	if strings.TrimSpace(p.Kind) != "" {
		kind, err = ValidateKind(p.Kind)
		if err != nil {
			return nil, err
		}
	}
	if _, err := m.control.ExecContext(ctx,
		`UPDATE tenants SET name = ?, kind = ?, updated_at = ? WHERE id = ?`,
		name, kind, timeutil.NowString(), id); err != nil {
		return nil, err
	}
	t, err := m.fetchTenantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rt, ok := m.runtimes[id]; ok {
		rt.Tenant = t
	}
	m.hostCache = map[string]*Tenant{}
	return t, nil
}

func (m *Manager) validateTenantDomain(raw string) (string, error) {
	domain, err := ValidateDomain(raw)
	if err != nil {
		return "", err
	}
	if m.cfg.IsPlatformHost(domain) || m.cfg.IsLandingHost(domain) {
		return "", ErrReservedDomain
	}
	return domain, nil
}

// FindDomain returns one domain record for a tenant.
func (m *Manager) FindDomain(ctx context.Context, tenantID int64, raw string) (*Domain, error) {
	domain, err := ValidateDomain(raw)
	if err != nil {
		return nil, err
	}
	row := m.control.QueryRowContext(ctx,
		`SELECT `+domainColumns+` FROM tenant_domains WHERE tenant_id = ? AND domain = ?`,
		tenantID, domain)
	d, err := scanDomain(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrDomainNotFound
	}
	if err != nil {
		return nil, err
	}
	return d, nil
}

// AddDomain maps an additional domain to a tenant using the default manual
// metadata. It rejects duplicates, including domains already on the tenant.
func (m *Manager) AddDomain(ctx context.Context, id int64, raw string) (*Tenant, error) {
	domain, err := m.validateTenantDomain(raw)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, err := m.fetchTenantByID(ctx, id); err != nil {
		return nil, err
	}
	var count int
	if err := m.control.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM tenant_domains WHERE domain = ?`, domain).Scan(&count); err != nil {
		return nil, err
	}
	if count > 0 {
		return nil, ErrDomainTaken
	}
	now := timeutil.NowString()
	if err := insertDomainRow(ctx, m.control, id, domain, manualDomainMeta(), now); err != nil {
		if isUniqueErr(err) {
			return nil, ErrDomainTaken
		}
		return nil, err
	}
	m.hostCache = map[string]*Tenant{}
	return m.fetchTenantByID(ctx, id)
}

// AddDomainWithMeta inserts a domain mapping or updates its metadata when the
// same domain already belongs to the tenant. A domain owned by another tenant
// still yields ErrDomainTaken.
func (m *Manager) AddDomainWithMeta(ctx context.Context, tenantID int64, raw string, meta DomainMeta) (*Domain, error) {
	domain, err := m.validateTenantDomain(raw)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, err := m.fetchTenantByID(ctx, tenantID); err != nil {
		return nil, err
	}
	var owner int64
	err = m.control.QueryRowContext(ctx,
		`SELECT tenant_id FROM tenant_domains WHERE domain = ?`, domain).Scan(&owner)
	if err == nil {
		if owner != tenantID {
			return nil, ErrDomainTaken
		}
		return m.updateDomainMetaLocked(ctx, tenantID, domain, meta)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	now := timeutil.NowString()
	if err := insertDomainRow(ctx, m.control, tenantID, domain, meta, now); err != nil {
		if isUniqueErr(err) {
			return nil, ErrDomainTaken
		}
		return nil, err
	}
	m.hostCache = map[string]*Tenant{}
	return m.FindDomain(ctx, tenantID, domain)
}

// UpdateDomainMeta updates automation metadata for an existing domain mapping.
func (m *Manager) UpdateDomainMeta(ctx context.Context, tenantID int64, raw string, meta DomainMeta) (*Domain, error) {
	domain, err := ValidateDomain(raw)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.updateDomainMetaLocked(ctx, tenantID, domain, meta)
}

func (m *Manager) updateDomainMetaLocked(ctx context.Context, tenantID int64, domain string, meta DomainMeta) (*Domain, error) {
	var exists int
	if err := m.control.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM tenant_domains WHERE tenant_id = ? AND domain = ?`,
		tenantID, domain).Scan(&exists); err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, ErrDomainNotFound
	}
	meta = normalizeDomainMeta(meta)
	if _, err := m.control.ExecContext(ctx, `
		UPDATE tenant_domains SET
		  status = ?, managed_by = ?, proxied = ?, zone_id = ?, record_ids = ?,
		  dns_requirements = ?, cert_status = ?, dns_status = ?, last_error = ?,
		  last_checked_at = ?, updated_at = ?
		WHERE tenant_id = ? AND domain = ?`,
		meta.Status, meta.ManagedBy, boolToInt(meta.Proxied), meta.ZoneID,
		encodeStringList(meta.RecordIDs), encodeInstructions(meta.DNSInstructions),
		meta.CertStatus, meta.DNSStatus, meta.LastError, meta.LastCheckedAt,
		timeutil.NowString(), tenantID, domain,
	); err != nil {
		return nil, err
	}
	return m.FindDomain(ctx, tenantID, domain)
}

// RemoveDomain unmaps a domain from a tenant, refusing to remove the last one.
func (m *Manager) RemoveDomain(ctx context.Context, id int64, raw string) (*Tenant, error) {
	if _, err := m.RemoveDomainWithMeta(ctx, id, raw); err != nil {
		return nil, err
	}
	return m.fetchTenantByID(ctx, id)
}

// RemoveDomainWithMeta deletes a domain mapping and returns the removed record
// so callers can clean up its DNS records and certificate.
func (m *Manager) RemoveDomainWithMeta(ctx context.Context, id int64, raw string) (*Domain, error) {
	domain, err := ValidateDomain(raw)
	if err != nil {
		return nil, err
	}
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, err := m.fetchTenantByID(ctx, id); err != nil {
		return nil, err
	}
	removed, err := m.FindDomain(ctx, id, domain)
	if err != nil {
		return nil, err
	}
	var count int
	if err := m.control.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM tenant_domains WHERE tenant_id = ?`, id).Scan(&count); err != nil {
		return nil, err
	}
	if count <= 1 {
		return nil, ErrLastDomain
	}
	if _, err := m.control.ExecContext(ctx,
		`DELETE FROM tenant_domains WHERE tenant_id = ? AND domain = ?`, id, domain); err != nil {
		return nil, err
	}
	m.hostCache = map[string]*Tenant{}
	return removed, nil
}

// ResetTenant replaces the tenant's database and uploads with the seed template.
func (m *Manager) ResetTenant(ctx context.Context, id int64) (*Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	t, err := m.fetchTenantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rt, ok := m.runtimes[id]; ok {
		_ = rt.DB.Close()
		delete(m.runtimes, id)
	}
	if err := m.cloneSeedTo(t.DBPath, t.UploadDir); err != nil {
		return nil, err
	}
	return t, nil
}

// ClearTenant wipes all of a tenant's data and uploads, leaving only the empty
// schema and the tenant/domain records in the control plane.
func (m *Manager) ClearTenant(ctx context.Context, id int64) (*Tenant, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	t, err := m.fetchTenantByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if rt, ok := m.runtimes[id]; ok {
		_ = rt.DB.Close()
		delete(m.runtimes, id)
	}
	removeSQLiteFiles(t.DBPath)
	if err := os.RemoveAll(t.UploadDir); err != nil {
		return nil, err
	}
	if err := os.MkdirAll(t.UploadDir, 0o755); err != nil {
		return nil, err
	}
	db, err := database.Open(t.DBPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	if err := database.Migrate(db); err != nil {
		return nil, err
	}
	return t, nil
}

func isUniqueErr(err error) bool {
	return err != nil && strings.Contains(strings.ToLower(err.Error()), "unique constraint")
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func encodeStringList(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	raw, err := json.Marshal(values)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func decodeStringList(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var values []string
	if err := json.Unmarshal([]byte(raw), &values); err != nil {
		return nil
	}
	return values
}

func encodeInstructions(instructions []DNSInstruction) string {
	if len(instructions) == 0 {
		return "[]"
	}
	raw, err := json.Marshal(instructions)
	if err != nil {
		return "[]"
	}
	return string(raw)
}

func decodeInstructions(raw string) []DNSInstruction {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	var instructions []DNSInstruction
	if err := json.Unmarshal([]byte(raw), &instructions); err != nil {
		return nil
	}
	return instructions
}
