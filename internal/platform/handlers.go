package platform

import (
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"perpus/internal/auth"
	"perpus/internal/domain"
	"perpus/internal/httpx"
	"perpus/internal/tenant"
	"perpus/internal/timeutil"
)

type platformLoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

// Login authenticates a platform admin and issues a bearer token.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req platformLoginRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	req.Email = strings.TrimSpace(req.Email)

	v := httpx.NewValidator()
	v.Required("email", req.Email)
	v.Email("email", req.Email)
	v.Required("password", req.Password)
	if !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}

	admin, err := h.store.AdminByEmail(r.Context(), req.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			credentialsMismatch(w)
			return
		}
		h.internalError(w)
		return
	}
	if !auth.VerifyPassword(admin.Password, req.Password) {
		credentialsMismatch(w)
		return
	}

	plain, hash, err := auth.NewToken()
	if err != nil {
		h.internalError(w)
		return
	}
	ttl := h.cfg.TokenLifetime(req.Remember)
	expires := timeutil.FormatTime(timeutil.Now().Add(ttl))
	if err := h.store.CreateToken(r.Context(), admin.ID, hash, expires); err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"token": plain, "admin": admin})
}

func credentialsMismatch(w http.ResponseWriter) {
	httpx.Validation(w, map[string][]string{
		"email": {"Kredensial ini tidak cocok dengan data kami."},
	})
}

// Logout revokes the platform token used for the request.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if token := auth.BearerToken(r); token != "" {
		if err := h.store.DeleteToken(r.Context(), auth.HashToken(token)); err != nil {
			h.internalError(w)
			return
		}
	}
	httpx.JSON(w, http.StatusOK, httpx.Message{Message: "Berhasil keluar."})
}

// Me returns the authenticated platform admin.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	admin, ok := CurrentAdmin(r.Context())
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
		return
	}
	httpx.JSON(w, http.StatusOK, admin)
}

// ListTenants returns all tenants with their domains.
func (h *Handler) ListTenants(w http.ResponseWriter, r *http.Request) {
	tenants, err := h.mgr.ListTenants(r.Context())
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": tenants})
}

type createTenantRequest struct {
	Slug          string   `json:"slug"`
	Name          string   `json:"name"`
	Kind          string   `json:"kind"`
	Domains       []string `json:"domains"`
	AdminEmail    string   `json:"admin_email"`
	AdminPassword string   `json:"admin_password"`
}

// CreateTenant provisions a new tenant from the seed template.
func (h *Handler) CreateTenant(w http.ResponseWriter, r *http.Request) {
	var req createTenantRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	req.Slug = strings.TrimSpace(req.Slug)
	req.Name = strings.TrimSpace(req.Name)
	req.Kind = strings.TrimSpace(req.Kind)
	req.AdminEmail = strings.TrimSpace(req.AdminEmail)

	v := httpx.NewValidator()
	v.Required("slug", req.Slug)
	v.MaxLen("slug", req.Slug, 64)
	v.Required("name", req.Name)
	v.MaxLen("name", req.Name, 255)
	if _, err := tenant.ValidateKind(req.Kind); err != nil {
		v.Add("kind", "Jenis tenant tidak valid.")
	}
	if len(req.Domains) == 0 && strings.TrimSpace(h.cfg.TenantBaseDomain) == "" {
		v.Add("domains", "Minimal satu domain wajib diisi.")
	}
	for _, domainName := range req.Domains {
		if _, err := tenant.ValidateDomain(domainName); err != nil {
			v.Add("domains", fmt.Sprintf("Domain tidak valid: %s", strings.TrimSpace(domainName)))
		}
	}
	v.Email("admin_email", req.AdminEmail)
	if (req.AdminEmail == "") != (req.AdminPassword == "") {
		v.Add("admin_password", "admin_email dan admin_password harus diisi bersamaan.")
	}
	if req.AdminPassword != "" {
		v.MinLen("admin_password", req.AdminPassword, 6)
	}
	if !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}

	t, err := h.mgr.CreateTenant(r.Context(), tenant.CreateTenantParams{
		Slug:          req.Slug,
		Name:          req.Name,
		Kind:          req.Kind,
		Domains:       req.Domains,
		AdminEmail:    req.AdminEmail,
		AdminPassword: req.AdminPassword,
	})
	if err != nil {
		h.writeTenantError(w, err)
		return
	}

	// Provision each domain (internal wildcard subdomain or custom domain). Any
	// upstream failure is recorded on the domain row so the tenant is still
	// created and the operator can retry from the panel.
	for _, d := range t.Domains {
		if _, err := h.domains.AddDomain(r.Context(), t.ID, d.Domain, nil); err != nil {
			var upstream *domain.UpstreamError
			if !errors.As(err, &upstream) {
				h.writeTenantError(w, err)
				return
			}
		}
	}
	if final, err := h.mgr.TenantByID(r.Context(), t.ID); err == nil {
		t = final
	}
	httpx.JSON(w, http.StatusCreated, t)
}

type updateTenantRequest struct {
	Name string `json:"name"`
	Kind string `json:"kind"`
}

// UpdateTenant updates a tenant's name and/or kind.
func (h *Handler) UpdateTenant(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Tenant tidak ditemukan.")
		return
	}
	var req updateTenantRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Kind = strings.TrimSpace(req.Kind)
	v := httpx.NewValidator()
	if req.Name == "" && req.Kind == "" {
		v.Add("name", "Nama atau jenis tenant wajib diisi.")
	}
	v.MaxLen("name", req.Name, 255)
	if req.Kind != "" {
		if _, err := tenant.ValidateKind(req.Kind); err != nil {
			v.Add("kind", "Jenis tenant tidak valid.")
		}
	}
	if !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	t, err := h.mgr.UpdateTenant(r.Context(), id, tenant.UpdateTenantParams{
		Name: req.Name,
		Kind: req.Kind,
	})
	if err != nil {
		h.writeTenantError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

type addDomainRequest struct {
	Domain  string `json:"domain"`
	Proxied *bool  `json:"proxied"`
}

// AddDomain maps an additional domain to a tenant.
func (h *Handler) AddDomain(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Tenant tidak ditemukan.")
		return
	}
	var req addDomainRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	req.Domain = strings.TrimSpace(req.Domain)
	v := httpx.NewValidator()
	v.Required("domain", req.Domain)
	if _, err := tenant.ValidateDomain(req.Domain); req.Domain != "" && err != nil {
		v.Add("domain", "Domain tidak valid.")
	}
	if !v.OK() {
		httpx.Validation(w, v.Errors())
		return
	}
	t, err := h.domains.AddDomain(r.Context(), id, req.Domain, req.Proxied)
	if err != nil {
		h.writeTenantError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

// RemoveDomain unmaps a domain from a tenant and cleans up its DNS/cert.
func (h *Handler) RemoveDomain(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Tenant tidak ditemukan.")
		return
	}
	domainName := strings.TrimSpace(r.PathValue("domain"))
	t, err := h.domains.RemoveDomain(r.Context(), id, domainName)
	if err != nil {
		h.writeTenantError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

// RefreshDomain re-checks certificate validation and repairs DNS records.
func (h *Handler) RefreshDomain(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Tenant tidak ditemukan.")
		return
	}
	domainName := strings.TrimSpace(r.PathValue("domain"))
	t, err := h.domains.RefreshDomain(r.Context(), id, domainName)
	if err != nil {
		h.writeTenantError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, t)
}

// DomainStatus reports the wildcard/base-domain automation status.
func (h *Handler) DomainStatus(w http.ResponseWriter, r *http.Request) {
	status, err := h.domains.BaseDomainStatus(r.Context())
	if err != nil {
		h.writeTenantError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, status)
}

// SetupBaseDomain ensures the wildcard DNS record and Fly certificate exist.
func (h *Handler) SetupBaseDomain(w http.ResponseWriter, r *http.Request) {
	status, err := h.domains.SetupBaseDomain(r.Context())
	if err != nil {
		h.writeTenantError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, status)
}

// ResetTenant replaces a tenant's data and uploads with the seed template.
func (h *Handler) ResetTenant(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Tenant tidak ditemukan.")
		return
	}
	t, err := h.mgr.ResetTenant(r.Context(), id)
	if err != nil {
		h.writeTenantError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "Data tenant berhasil direset ke data seed.",
		"tenant":  t,
	})
}

type clearTenantRequest struct {
	Confirm bool `json:"confirm"`
}

// ClearTenant wipes all of a tenant's data and uploads.
func (h *Handler) ClearTenant(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Tenant tidak ditemukan.")
		return
	}
	var req clearTenantRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	if !req.Confirm {
		httpx.Validation(w, map[string][]string{
			"confirm": {"Konfirmasi diperlukan untuk mengosongkan data tenant."},
		})
		return
	}
	t, err := h.mgr.ClearTenant(r.Context(), id)
	if err != nil {
		h.writeTenantError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"message": "Data tenant berhasil dikosongkan.",
		"tenant":  t,
	})
}

func (h *Handler) writeTenantError(w http.ResponseWriter, err error) {
	var upstream *domain.UpstreamError
	switch {
	case errors.As(err, &upstream):
		httpx.Error(w, http.StatusBadGateway,
			"Gagal memproses domain di "+upstream.Provider+": "+upstream.Err.Error())
	case errors.Is(err, domain.ErrNotConfigured):
		httpx.Error(w, http.StatusUnprocessableEntity, "Integrasi domain belum dikonfigurasi.")
	case errors.Is(err, tenant.ErrInvalidSlug):
		httpx.Validation(w, map[string][]string{
			"slug": {"Slug hanya boleh huruf kecil, angka, dan tanda hubung."},
		})
	case errors.Is(err, tenant.ErrSlugTaken):
		httpx.Validation(w, map[string][]string{"slug": {"Slug sudah dipakai."}})
	case errors.Is(err, tenant.ErrInvalidKind):
		httpx.Validation(w, map[string][]string{"kind": {"Jenis tenant tidak valid."}})
	case errors.Is(err, tenant.ErrReservedDomain):
		httpx.Validation(w, map[string][]string{"domain": {"Domain ini dipakai oleh platform."}})
	case errors.Is(err, tenant.ErrInvalidDomain):
		httpx.Validation(w, map[string][]string{"domains": {"Domain tidak valid."}})
	case errors.Is(err, tenant.ErrDomainTaken):
		httpx.Validation(w, map[string][]string{"domains": {"Domain sudah dipakai."}})
	case errors.Is(err, tenant.ErrInvalidAdmin):
		httpx.Validation(w, map[string][]string{
			"admin_password": {"admin_email dan admin_password harus diisi bersamaan."},
		})
	case errors.Is(err, tenant.ErrInvalidName):
		httpx.Validation(w, map[string][]string{"name": {"Nama tenant wajib diisi."}})
	case errors.Is(err, tenant.ErrLastDomain):
		httpx.Validation(w, map[string][]string{
			"domain": {"Tenant harus memiliki minimal satu domain."},
		})
	case errors.Is(err, tenant.ErrDomainNotFound):
		httpx.Error(w, http.StatusNotFound, "Domain tidak ditemukan.")
	case errors.Is(err, tenant.ErrTenantNotFound):
		httpx.Error(w, http.StatusNotFound, "Tenant tidak ditemukan.")
	default:
		h.internalError(w)
	}
}

func (h *Handler) decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := httpx.Decode(r, dst); err != nil {
		httpx.Error(w, http.StatusBadRequest, "Format permintaan tidak valid.")
		return false
	}
	return true
}

func (h *Handler) internalError(w http.ResponseWriter) {
	httpx.Error(w, http.StatusInternalServerError, "Terjadi kesalahan pada server.")
}
