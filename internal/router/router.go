// Package router wires HTTP routes to handlers.
package router

import (
	"database/sql"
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
	"perpus/internal/store"
	"perpus/web"
)

// Server holds the dependencies shared by all HTTP handlers.
type Server struct {
	cfg    config.Config
	db     *sql.DB
	store  *store.Store
	h      *handlers.Handler
	static fs.FS
	mux    *http.ServeMux
}

// New builds the HTTP handler for the application.
func New(cfg config.Config, db *sql.DB) http.Handler {
	st := store.New(db)
	s := &Server{
		cfg:    cfg,
		db:     db,
		store:  st,
		h:      handlers.New(cfg, st),
		static: web.Static(),
		mux:    http.NewServeMux(),
	}
	s.routes()
	return s.logger(s.recoverer(s.mux))
}

func (s *Server) routes() {
	// Static assets.
	s.mux.Handle("GET /assets/", http.FileServerFS(s.static))

	// Uploaded book covers are public. E-books under uploads/ebooks are served
	// only through the authenticated reader endpoint, never as static files.
	s.mux.Handle("GET /uploads/covers/", http.StripPrefix("/uploads/covers/", http.FileServer(http.Dir(s.cfg.CoverDir()))))

	s.apiRoutes()
	s.pageRoutes()

	// Fallback.
	s.mux.HandleFunc("/", s.handleNotFound)
}

func (s *Server) apiRoutes() {
	// Health.
	s.mux.HandleFunc("GET /api/health", s.handleHealth)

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

	// Digital books (any authenticated user can browse and download; staff
	// manage the files and their directories).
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

	// Public submissions (optional authentication so signed-in students are
	// attributed).
	optional := auth.Optional(s.store)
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
	s.mux.Handle("GET /{$}", s.page("index.html"))
	s.mux.Handle("GET /login", s.page("login.html"))
	s.mux.Handle("GET /register", s.page("register.html"))
	s.mux.Handle("GET /ganti-password", s.page("ganti-password.html"))
	s.mux.Handle("GET /app", s.page("app.html"))
	s.mux.Handle("GET /app/books", s.page("books.html"))
	s.mux.Handle("GET /app/books/create", s.page("book-form.html"))
	s.mux.Handle("GET /app/books/import", s.page("book-import.html"))
	s.mux.Handle("GET /app/books/{id}/edit", s.page("book-form.html"))
	s.mux.Handle("GET /app/digital-books", s.page("digital-books.html"))
	s.mux.Handle("GET /app/users/import", s.page("users-import.html"))
	s.mux.Handle("GET /app/categories", s.page("categories.html"))
	s.mux.Handle("GET /app/loans", s.page("loans.html"))
	s.mux.Handle("GET /app/loans/create", s.page("loan-process.html"))
	s.mux.Handle("GET /app/loans/return", s.page("loan-return.html"))
	s.mux.Handle("GET /app/fines", s.page("fines.html"))
	s.mux.Handle("GET /app/fines/pay", s.page("fine-process.html"))
	s.mux.Handle("GET /app/my-loans", s.page("my-loans.html"))
	s.mux.Handle("GET /app/guest-books", s.page("guest-books.html"))
	s.mux.Handle("GET /app/visit-logs", s.page("visit-logs.html"))
	s.mux.Handle("GET /app/reports/loans", s.page("report-loans.html"))
	s.mux.Handle("GET /app/reports/returns", s.page("report-returns.html"))
	s.mux.Handle("GET /app/reports/fines", s.page("report-fines.html"))
	s.mux.Handle("GET /app/reports/inventory", s.page("report-inventory.html"))
	s.mux.Handle("GET /app/reports/visit", s.page("report-visit.html"))
	s.mux.Handle("GET /app/reports/loan-history", s.page("report-loan-history.html"))
	s.mux.Handle("GET /app/users", s.page("users.html"))
	s.mux.Handle("GET /app/literary-works", s.page("literary-works.html"))
	s.mux.Handle("GET /app/literary-works/create", s.page("literary-works-form.html"))
	s.mux.Handle("GET /app/literary-works/{id}/edit", s.page("literary-works-form.html"))
	s.mux.Handle("GET /app/announcements", s.page("announcements.html"))
	s.mux.Handle("GET /app/announcements/create", s.page("announcements-form.html"))
	s.mux.Handle("GET /app/announcements/{id}/edit", s.page("announcements-form.html"))
	s.mux.Handle("GET /app/settings", s.page("settings.html"))

	// Public pages.
	s.mux.Handle("GET /katalog", s.page("katalog.html"))
	s.mux.Handle("GET /katalog/{id}", s.page("book-detail.html"))
	s.mux.Handle("GET /buku-digital", s.page("buku-digital.html"))
	s.mux.Handle("GET /statistik", s.page("statistik.html"))
	s.mux.Handle("GET /pojok-literasi", s.page("pojok-literasi.html"))
	s.mux.Handle("GET /pojok-literasi/kirim", s.page("submit-karya.html"))
	s.mux.Handle("GET /pojok-literasi/{id}", s.page("literary-detail.html"))
	s.mux.Handle("GET /sop", s.page("sop.html"))
	s.mux.Handle("GET /profil", s.page("profil.html"))
	s.mux.Handle("GET /struktur-organisasi", s.page("struktur-organisasi.html"))
	s.mux.Handle("GET /faq", s.page("faq.html"))
	s.mux.Handle("GET /pengumuman", s.page("pengumuman.html"))
	s.mux.Handle("GET /pengumuman/{id}", s.page("pengumuman-detail.html"))
	s.mux.Handle("GET /hubungi-kami", s.page("hubungi-kami.html"))
	s.mux.Handle("GET /log-kunjungan", s.page("log-kunjungan.html"))
}

// auth is the bearer-token authentication middleware.
func (s *Server) auth(next http.Handler) http.Handler {
	return auth.Middleware(s.store)(next)
}

// handle registers a route pattern with an optional middleware chain applied
// outermost-first.
func (s *Server) handle(pattern string, handler http.HandlerFunc, mws ...func(http.Handler) http.Handler) {
	var h http.Handler = handler
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	s.mux.Handle(pattern, h)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	status := "ok"
	if err := s.db.PingContext(r.Context()); err != nil {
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
