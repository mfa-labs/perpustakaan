// Package router wires HTTP routes to handlers.
package router

import (
	"context"
	"errors"
	"io/fs"
	"log"
	"net/http"
	"strings"
	"time"

	"perpus/internal/auth"
	"perpus/internal/config"
	"perpus/internal/handlers"
	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/platform"
	"perpus/internal/tenant"
	"perpus/web"
)

// Server holds the dependencies shared by all HTTP handlers.
type Server struct {
	cfg         config.Config
	mgr         *tenant.Manager
	h           *handlers.Handler
	ph          *platform.Handler
	static      fs.FS
	tenantMux   *http.ServeMux
	platformMux *http.ServeMux
	landingMux  *http.ServeMux
}

// New builds the HTTP handler for the application. Requests are dispatched by
// Host: platform domains serve the tenant-admin panel, every other domain is
// resolved to a tenant and served from that tenant's own database and uploads.
func New(cfg config.Config, mgr *tenant.Manager) http.Handler {
	s := &Server{
		cfg:         cfg,
		mgr:         mgr,
		h:           handlers.New(cfg),
		ph:          platform.New(cfg, mgr),
		static:      web.Static(),
		tenantMux:   http.NewServeMux(),
		platformMux: http.NewServeMux(),
		landingMux:  http.NewServeMux(),
	}
	s.tenantRoutes()
	s.apiRoutes()
	s.pageRoutes()
	s.platformRoutes()
	s.landingRoutes()

	tenantHandler := s.tenantMiddleware(s.tenantMux)

	root := http.NewServeMux()
	root.HandleFunc("GET /api/health", s.handleHealth)
	root.Handle("GET /assets/", http.FileServerFS(s.static))
	root.Handle("/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.cfg.IsPlatformHost(r.Host) {
			s.platformMux.ServeHTTP(w, r)
			return
		}
		if s.cfg.IsLandingHost(r.Host) {
			s.landingMux.ServeHTTP(w, r)
			return
		}
		tenantHandler.ServeHTTP(w, r)
	}))
	return s.logger(s.recoverer(root))
}

func (s *Server) tenantRoutes() {
	// Uploaded book covers are served from the resolved tenant's upload dir.
	// E-books under uploads/ebooks are served only through the authenticated
	// reader endpoint, never as static files.
	s.tenantMux.Handle("GET /uploads/covers/", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rt, ok := tenant.RuntimeFrom(r.Context())
		if !ok {
			http.NotFound(w, r)
			return
		}
		http.StripPrefix("/uploads/covers/", http.FileServer(http.Dir(rt.CoverDir()))).ServeHTTP(w, r)
	}))

	// Fallback.
	s.tenantMux.HandleFunc("/", s.handleNotFound)
}

func (s *Server) apiRoutes() {
	// Authentication (public).
	s.handle("POST /api/auth/login", s.h.Login)
	s.handle("POST /api/auth/register", s.h.Register)

	// Authentication (bearer required).
	s.handle("POST /api/auth/logout", s.h.Logout, s.auth)
	s.handle("GET /api/auth/me", s.h.Me, s.auth)
	s.handle("PUT /api/auth/password", s.h.ChangePassword, s.auth)

	// Users (staff).
	staff := auth.RequireRole(models.RoleAdmin, models.RolePustakawan)
	s.handle("GET /api/users", s.h.ListUsers, s.auth, staff)
	s.handle("POST /api/users", s.h.CreateUser, s.auth, staff)
	s.handle("PUT /api/users/{id}", s.h.UpdateUser, s.auth, staff)

	// Categories (staff).
	s.handle("GET /api/categories", s.h.ListCategories, s.auth, staff)
	s.handle("POST /api/categories", s.h.CreateCategory, s.auth, staff)
	s.handle("PUT /api/categories/{id}", s.h.UpdateCategory, s.auth, staff)
	s.handle("DELETE /api/categories/{id}", s.h.DeleteCategory, s.auth, staff)

	// Books (staff).
	s.handle("GET /api/books", s.h.ListBooks, s.auth, staff)
	s.handle("GET /api/books/{id}", s.h.GetBook, s.auth, staff)
	s.handle("POST /api/books", s.h.CreateBook, s.auth, staff)
	s.handle("PUT /api/books/{id}", s.h.UpdateBook, s.auth, staff)
	s.handle("DELETE /api/books/{id}", s.h.DeleteBook, s.auth, staff)
	s.handle("GET /api/books/import/template", s.h.BookImportTemplate, s.auth, staff)
	s.handle("POST /api/books/import", s.h.ImportBooks, s.auth, staff)
	s.handle("GET /api/users/import/template", s.h.StudentImportTemplate, s.auth, staff)
	s.handle("POST /api/users/import", s.h.ImportStudents, s.auth, staff)

	// Circulation (staff), plus a student-only view of their own loans.
	s.handle("GET /api/loans", s.h.ListLoans, s.auth, staff)
	s.handle("POST /api/loans", s.h.CreateLoan, s.auth, staff)
	s.handle("POST /api/loans/{id}/return", s.h.ReturnLoan, s.auth, staff)
	s.handle("POST /api/loans/{id}/extend", s.h.ExtendLoan, s.auth, staff)
	s.handle("GET /api/loans/mine", s.h.MyLoans, s.auth, auth.RequireRole(models.RoleSiswa))

	// Fines (staff).
	s.handle("GET /api/fines", s.h.ListFines, s.auth, staff)
	s.handle("GET /api/fines/{id}", s.h.GetFine, s.auth, staff)
	s.handle("POST /api/fines/{id}/pay", s.h.PayFine, s.auth, staff)

	// Digital books (any authenticated user can browse and read; staff manage).
	s.handle("GET /api/digital-books", s.h.ListDigitalBooks, s.auth)
	s.handle("GET /api/digital-books/directories", s.h.ListDigitalBookDirectories, s.auth)
	s.handle("GET /api/digital-books/{id}", s.h.GetDigitalBook, s.auth)
	s.handle("GET /api/digital-books/{id}/file", s.h.ServeDigitalBookFile, s.auth)
	s.handle("POST /api/digital-books", s.h.CreateDigitalBook, s.auth, staff)
	s.handle("PUT /api/digital-books/{id}", s.h.UpdateDigitalBook, s.auth, staff)
	s.handle("DELETE /api/digital-books/{id}", s.h.DeleteDigitalBook, s.auth, staff)

	// Dashboard (any authenticated role).
	s.handle("GET /api/dashboard", s.h.Dashboard, s.auth)

	// Settings (staff read, admin write).
	s.handle("GET /api/settings", s.h.GetSettings, s.auth, staff)
	s.handle("PUT /api/settings", s.h.UpdateSettings, s.auth, auth.RequireRole(models.RoleAdmin))

	// Literary works (admin).
	admin := auth.RequireRole(models.RoleAdmin)
	s.handle("GET /api/literary-works", s.h.ListLiteraryWorks, s.auth, admin)
	s.handle("POST /api/literary-works", s.h.CreateLiteraryWork, s.auth, admin)
	s.handle("GET /api/literary-works/{id}", s.h.GetLiteraryWork, s.auth, admin)
	s.handle("PUT /api/literary-works/{id}", s.h.UpdateLiteraryWork, s.auth, admin)
	s.handle("DELETE /api/literary-works/{id}", s.h.DeleteLiteraryWork, s.auth, admin)
	s.handle("POST /api/literary-works/{id}/approve", s.h.ApproveLiteraryWork, s.auth, admin)
	s.handle("POST /api/literary-works/{id}/reject", s.h.RejectLiteraryWork, s.auth, admin)
	s.handle("POST /api/literary-works/{id}/feature", s.h.FeatureLiteraryWork, s.auth, admin)

	// Announcements (admin).
	s.handle("GET /api/announcements", s.h.ListAnnouncements, s.auth, admin)
	s.handle("POST /api/announcements", s.h.CreateAnnouncement, s.auth, admin)
	s.handle("GET /api/announcements/{id}", s.h.GetAnnouncement, s.auth, admin)
	s.handle("PUT /api/announcements/{id}", s.h.UpdateAnnouncement, s.auth, admin)
	s.handle("DELETE /api/announcements/{id}", s.h.DeleteAnnouncement, s.auth, admin)
	s.handle("POST /api/announcements/{id}/publish", s.h.ToggleAnnouncementPublish, s.auth, admin)

	// Public endpoints (no authentication).
	s.handle("GET /api/public/home", s.h.PublicHome)
	s.handle("GET /api/public/contact-info", s.h.PublicContactInfo)
	s.handle("GET /api/public/katalog", s.h.PublicKatalog)
	s.handle("GET /api/public/books/{id}", s.h.PublicBook)
	s.handle("GET /api/public/statistik", s.h.PublicStatistik)
	s.handle("GET /api/public/literary-works", s.h.PublicLiteraryWorks)
	s.handle("GET /api/public/announcements", s.h.PublicAnnouncements)
	s.handle("GET /api/public/announcements/{id}", s.h.PublicAnnouncement)
	s.handle("GET /api/public/sop", s.h.PublicSOP)
	s.handle("GET /api/public/profil", s.h.PublicProfil)
	s.handle("GET /api/public/organization", s.h.PublicOrganization)
	s.handle("GET /api/public/faq", s.h.PublicFAQ)
	s.handle("GET /api/public/literary-works/{id}", s.h.PublicLiteraryWork)
	s.handle("GET /api/public/digital-books", s.h.PublicDigitalBooks)
	s.handle("GET /api/public/digital-books/directories", s.h.ListDigitalBookDirectories)

	// Public submissions (optional authentication).
	optional := auth.Optional(s.tenantTokenStore)
	s.handle("POST /api/public/literary-works", s.h.PublicSubmitWork, optional)
	s.handle("POST /api/page-visits", s.h.RecordPageVisit, optional)

	// Guest book (public submit, staff moderation).
	s.handle("POST /api/guest-books", s.h.CreateGuestBook)
	s.handle("GET /api/guest-books", s.h.ListGuestBooks, s.auth, staff)
	s.handle("POST /api/guest-books/{id}/approve", s.h.ApproveGuestBook, s.auth, staff)
	s.handle("POST /api/guest-books/{id}/reject", s.h.RejectGuestBook, s.auth, staff)

	// Visit logs (public check-in, staff list/checkout).
	s.handle("POST /api/visit-logs", s.h.CheckIn)
	s.handle("GET /api/visit-logs", s.h.ListVisitLogs, s.auth, staff)
	s.handle("POST /api/visit-logs/{id}/checkout", s.h.CheckOut, s.auth, staff)

	// Reports (staff).
	s.handle("GET /api/reports/loans", s.h.ReportLoans, s.auth, staff)
	s.handle("GET /api/reports/returns", s.h.ReportReturns, s.auth, staff)
	s.handle("GET /api/reports/fines", s.h.ReportFines, s.auth, staff)
	s.handle("GET /api/reports/inventory", s.h.ReportInventory, s.auth, staff)
	s.handle("GET /api/reports/visit", s.h.ReportVisit, s.auth, staff)
	s.handle("GET /api/reports/visit/export", s.h.ExportVisit, s.auth, staff)
	s.handle("GET /api/reports/loan-history", s.h.ReportLoanHistory, s.auth, staff)
	s.handle("GET /api/reports/loan-history/export", s.h.ExportLoanHistory, s.auth, staff)
}

func (s *Server) pageRoutes() {
	s.tenantMux.Handle("GET /{$}", s.page("index.html"))
	s.tenantMux.Handle("GET /login", s.page("login.html"))
	s.tenantMux.Handle("GET /register", s.page("register.html"))
	s.tenantMux.Handle("GET /ganti-password", s.page("ganti-password.html"))
	s.tenantMux.Handle("GET /app", s.page("app.html"))
	s.tenantMux.Handle("GET /app/books", s.page("books.html"))
	s.tenantMux.Handle("GET /app/books/create", s.page("book-form.html"))
	s.tenantMux.Handle("GET /app/books/import", s.page("book-import.html"))
	s.tenantMux.Handle("GET /app/books/{id}/edit", s.page("book-form.html"))
	s.tenantMux.Handle("GET /app/digital-books", s.page("digital-books.html"))
	s.tenantMux.Handle("GET /app/users/import", s.page("users-import.html"))
	s.tenantMux.Handle("GET /app/categories", s.page("categories.html"))
	s.tenantMux.Handle("GET /app/loans", s.page("loans.html"))
	s.tenantMux.Handle("GET /app/loans/create", s.page("loan-process.html"))
	s.tenantMux.Handle("GET /app/loans/return", s.page("loan-return.html"))
	s.tenantMux.Handle("GET /app/fines", s.page("fines.html"))
	s.tenantMux.Handle("GET /app/fines/pay", s.page("fine-process.html"))
	s.tenantMux.Handle("GET /app/my-loans", s.page("my-loans.html"))
	s.tenantMux.Handle("GET /app/guest-books", s.page("guest-books.html"))
	s.tenantMux.Handle("GET /app/visit-logs", s.page("visit-logs.html"))
	s.tenantMux.Handle("GET /app/reports/loans", s.page("report-loans.html"))
	s.tenantMux.Handle("GET /app/reports/returns", s.page("report-returns.html"))
	s.tenantMux.Handle("GET /app/reports/fines", s.page("report-fines.html"))
	s.tenantMux.Handle("GET /app/reports/inventory", s.page("report-inventory.html"))
	s.tenantMux.Handle("GET /app/reports/visit", s.page("report-visit.html"))
	s.tenantMux.Handle("GET /app/reports/loan-history", s.page("report-loan-history.html"))
	s.tenantMux.Handle("GET /app/users", s.page("users.html"))
	s.tenantMux.Handle("GET /app/literary-works", s.page("literary-works.html"))
	s.tenantMux.Handle("GET /app/literary-works/create", s.page("literary-works-form.html"))
	s.tenantMux.Handle("GET /app/literary-works/{id}/edit", s.page("literary-works-form.html"))
	s.tenantMux.Handle("GET /app/announcements", s.page("announcements.html"))
	s.tenantMux.Handle("GET /app/announcements/create", s.page("announcements-form.html"))
	s.tenantMux.Handle("GET /app/announcements/{id}/edit", s.page("announcements-form.html"))
	s.tenantMux.Handle("GET /app/settings", s.page("settings.html"))

	// Public pages.
	s.tenantMux.Handle("GET /katalog", s.page("katalog.html"))
	s.tenantMux.Handle("GET /katalog/{id}", s.page("book-detail.html"))
	s.tenantMux.Handle("GET /buku-digital", s.page("buku-digital.html"))
	s.tenantMux.Handle("GET /statistik", s.page("statistik.html"))
	s.tenantMux.Handle("GET /pojok-literasi", s.page("pojok-literasi.html"))
	s.tenantMux.Handle("GET /pojok-literasi/kirim", s.page("submit-karya.html"))
	s.tenantMux.Handle("GET /pojok-literasi/{id}", s.page("literary-detail.html"))
	s.tenantMux.Handle("GET /sop", s.page("sop.html"))
	s.tenantMux.Handle("GET /profil", s.page("profil.html"))
	s.tenantMux.Handle("GET /struktur-organisasi", s.page("struktur-organisasi.html"))
	s.tenantMux.Handle("GET /faq", s.page("faq.html"))
	s.tenantMux.Handle("GET /pengumuman", s.page("pengumuman.html"))
	s.tenantMux.Handle("GET /pengumuman/{id}", s.page("pengumuman-detail.html"))
	s.tenantMux.Handle("GET /hubungi-kami", s.page("hubungi-kami.html"))
	s.tenantMux.Handle("GET /log-kunjungan", s.page("log-kunjungan.html"))
}

func (s *Server) landingRoutes() {
	s.landingMux.Handle("GET /{$}", s.page("agency.html"))
	s.landingMux.HandleFunc("/", s.handleLandingNotFound)
}

func (s *Server) platformRoutes() {
	s.platformMux.Handle("GET /{$}", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/login", http.StatusFound)
	}))
	s.platformMux.Handle("GET /login", s.page("platform-login.html"))
	s.platformMux.Handle("GET /tenants", s.page("platform-tenants.html"))
	s.platformMux.Handle("GET /domains", s.page("platform-domains.html"))

	s.phandle("POST /api/platform/auth/login", s.ph.Login)
	s.phandle("POST /api/platform/auth/logout", s.ph.Logout, s.ph.RequireAdmin)
	s.phandle("GET /api/platform/auth/me", s.ph.Me, s.ph.RequireAdmin)

	s.phandle("GET /api/platform/tenants", s.ph.ListTenants, s.ph.RequireAdmin)
	s.phandle("POST /api/platform/tenants", s.ph.CreateTenant, s.ph.RequireAdmin)
	s.phandle("PUT /api/platform/tenants/{id}", s.ph.UpdateTenant, s.ph.RequireAdmin)
	s.phandle("POST /api/platform/tenants/{id}/domains", s.ph.AddDomain, s.ph.RequireAdmin)
	s.phandle("POST /api/platform/tenants/{id}/domains/{domain}/refresh", s.ph.RefreshDomain, s.ph.RequireAdmin)
	s.phandle("DELETE /api/platform/tenants/{id}/domains/{domain}", s.ph.RemoveDomain, s.ph.RequireAdmin)
	s.phandle("POST /api/platform/tenants/{id}/reset", s.ph.ResetTenant, s.ph.RequireAdmin)
	s.phandle("POST /api/platform/tenants/{id}/clear", s.ph.ClearTenant, s.ph.RequireAdmin)
	s.phandle("GET /api/platform/domains/status", s.ph.DomainStatus, s.ph.RequireAdmin)
	s.phandle("POST /api/platform/domains/setup", s.ph.SetupBaseDomain, s.ph.RequireAdmin)

	s.platformMux.HandleFunc("/", s.handlePlatformNotFound)
}

// tenantMiddleware resolves the request host to a tenant and attaches that
// tenant's runtime (DB, store, upload dir) to the context.
func (s *Server) tenantMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := config.NormalizeHost(r.Host)
		t, err := s.mgr.Resolve(r.Context(), host)
		if err != nil {
			if errors.Is(err, tenant.ErrTenantNotFound) {
				s.tenantNotFound(w, r)
				return
			}
			log.Printf("resolve tenant %q: %v", host, err)
			httpx.Error(w, http.StatusInternalServerError, "Terjadi kesalahan pada server.")
			return
		}
		rt, err := s.mgr.Runtime(r.Context(), t)
		if err != nil {
			log.Printf("load tenant %q: %v", t.Slug, err)
			httpx.Error(w, http.StatusInternalServerError, "Terjadi kesalahan pada server.")
			return
		}
		next.ServeHTTP(w, r.WithContext(tenant.WithRuntime(r.Context(), rt)))
	})
}

func (s *Server) tenantNotFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		httpx.Error(w, http.StatusNotFound, "Tenant tidak ditemukan.")
		return
	}
	if !s.servePage(w, r, "404.html", http.StatusNotFound) {
		http.NotFound(w, r)
	}
}

// auth is the bearer-token authentication middleware, scoped to the request's
// tenant runtime.
func (s *Server) auth(next http.Handler) http.Handler {
	return auth.Middleware(s.tenantTokenStore)(next)
}

func (s *Server) tenantTokenStore(ctx context.Context) (auth.TokenStore, error) {
	rt, ok := tenant.RuntimeFrom(ctx)
	if !ok || rt == nil {
		return nil, tenant.ErrTenantNotFound
	}
	return rt.Store, nil
}

// handle registers a tenant route pattern with an optional middleware chain
// applied outermost-first.
func (s *Server) handle(pattern string, handler http.HandlerFunc, mws ...func(http.Handler) http.Handler) {
	var h http.Handler = handler
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	s.tenantMux.Handle(pattern, h)
}

// phandle registers a platform route pattern with an optional middleware chain
// applied outermost-first.
func (s *Server) phandle(pattern string, handler http.HandlerFunc, mws ...func(http.Handler) http.Handler) {
	var h http.Handler = handler
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	s.platformMux.Handle(pattern, h)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	status := "ok"
	if err := s.mgr.Ping(r.Context()); err != nil {
		status = "degraded"
	}
	httpx.JSON(w, http.StatusOK, map[string]string{"status": status})
}

func (s *Server) handleNotFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		httpx.Error(w, http.StatusNotFound, "Endpoint tidak ditemukan.")
		return
	}
	if !s.servePage(w, r, "404.html", http.StatusNotFound) {
		http.Error(w, "404 page not found", http.StatusNotFound)
	}
}

func (s *Server) handleLandingNotFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		httpx.Error(w, http.StatusNotFound, "Endpoint tidak ditemukan.")
		return
	}
	if !s.servePage(w, r, "404.html", http.StatusNotFound) {
		http.Error(w, "404 page not found", http.StatusNotFound)
	}
}

func (s *Server) handlePlatformNotFound(w http.ResponseWriter, r *http.Request) {
	if strings.HasPrefix(r.URL.Path, "/api/") {
		httpx.Error(w, http.StatusNotFound, "Endpoint tidak ditemukan.")
		return
	}
	if !s.servePage(w, r, "404.html", http.StatusNotFound) {
		http.Error(w, "404 page not found", http.StatusNotFound)
	}
}

// page serves an embedded HTML file with a 200 status.
func (s *Server) page(name string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.servePage(w, r, name, http.StatusOK) {
			http.NotFound(w, r)
		}
	}
}

// servePage writes an embedded HTML page, reporting whether it was found.
func (s *Server) servePage(w http.ResponseWriter, r *http.Request, name string, status int) bool {
	b, err := fs.ReadFile(s.static, name)
	if err != nil {
		return false
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(b)
	return true
}

// logger logs each request with its method, path, status and duration.
func (s *Server) logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.status, time.Since(start).Round(time.Millisecond))
	})
}

// recoverer converts panics into 500 responses so one bad request cannot take
// down the server.
func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				httpx.Error(w, http.StatusInternalServerError, "Terjadi kesalahan pada server.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (rec *statusRecorder) WriteHeader(status int) {
	rec.status = status
	rec.ResponseWriter.WriteHeader(status)
}
