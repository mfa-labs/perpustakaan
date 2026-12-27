package handlers

import (
	"encoding/json"
	"net/http"
	"strings"

	"perpus/internal/auth"
	"perpus/internal/content"
	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
	"perpus/internal/timeutil"
)

// contactKeys are the settings exposed publicly as library identity.
var contactKeys = []string{
	"school_name", "library_name", "address", "phone", "email",
	"opening_hours_weekday", "opening_hours_saturday",
}

func (h *Handler) publicSettings(r *http.Request) (map[string]string, error) {
	all, err := h.store(r).Settings(r.Context())
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, key := range contactKeys {
		out[key] = all[key]
	}
	return out, nil
}

// PublicContactInfo returns the library's public identity settings.
func (h *Handler) PublicContactInfo(w http.ResponseWriter, r *http.Request) {
	info, err := h.publicSettings(r)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, info)
}

// PublicHome returns the landing-page aggregates.
func (h *Handler) PublicHome(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	settings, err := h.publicSettings(r)
	if err != nil {
		h.internalError(w)
		return
	}
	today := timeutil.Today()

	totalBooks, _ := h.store(r).CountBooks(ctx)
	totalStock, _ := h.store(r).TotalStock(ctx)
	totalUsers, _ := h.store(r).CountUsers(ctx)
	totalVisits, _ := h.store(r).CountVisitLogs(ctx)
	activeLoans, _ := h.store(r).CountLoans(ctx, models.LoanActive)
	todayVisits, _ := h.store(r).CountVisitLogsOn(ctx, today)

	approved := true
	works, _, err := h.store(r).ListLiterary(ctx, store.LiteraryFilter{Approved: &approved, Featured: true, Limit: 3})
	if err != nil {
		h.internalError(w)
		return
	}
	published := true
	announcements, _, err := h.store(r).ListAnnouncements(ctx, store.AnnouncementFilter{Published: &published, Limit: 3})
	if err != nil {
		h.internalError(w)
		return
	}
	recent, err := h.store(r).RecentBooks(ctx, 5)
	if err != nil {
		h.internalError(w)
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"settings":       settings,
		"total_books":    totalBooks,
		"total_copies":   totalStock,
		"total_users":    totalUsers,
		"total_visits":   totalVisits,
		"active_loans":   activeLoans,
		"today_visits":   todayVisits,
		"featured_works": works,
		"announcements":  announcements,
		"recent_books":   recent,
	})
}

// PublicKatalog returns the public catalogue (only books in stock).
func (h *Handler) PublicKatalog(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 12, 100)
	books, total, err := h.store(r).ListBooks(r.Context(), store.BookFilter{
		Search:      httpx.Query(r, "search"),
		CategoryID:  int64(httpx.QueryInt(r, "category_id", 0)),
		OnlyInStock: true,
		Limit:       perPage,
		Offset:      offset,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	if books == nil {
		books = []models.Book{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: books, Meta: httpx.NewMeta(page, perPage, total)})
}

// PublicBook returns a single catalogue book.
func (h *Handler) PublicBook(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Buku tidak ditemukan.")
		return
	}
	book, err := h.store(r).BookByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Buku tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, book)
}

// PublicStatistik returns the public statistics page data.
func (h *Handler) PublicStatistik(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	today := timeutil.Today()

	pageToday, _ := h.store(r).CountPageVisitsOn(ctx, today)
	pageTotal, _ := h.store(r).CountPageVisits(ctx)
	pageDaily, err := h.store(r).DailyPageVisitCounts(ctx, 7)
	if err != nil {
		h.internalError(w)
		return
	}

	visitToday, _ := h.store(r).CountVisitLogsOn(ctx, today)
	visitTotal, _ := h.store(r).CountVisitLogs(ctx)
	visitDaily, err := h.store(r).DailyVisitCounts(ctx, 7)
	if err != nil {
		h.internalError(w)
		return
	}

	loanDaily, err := h.store(r).DailyLoanCounts(ctx, 7)
	if err != nil {
		h.internalError(w)
		return
	}
	loanTotal, _ := h.store(r).CountLoans(ctx, "")
	activeLoans, _ := h.store(r).CountLoans(ctx, models.LoanActive)

	categories, err := h.store(r).PopularCategories(ctx, 5)
	if err != nil {
		h.internalError(w)
		return
	}
	latest, err := h.store(r).RecentBooks(ctx, 5)
	if err != nil {
		h.internalError(w)
		return
	}
	if latest == nil {
		latest = []models.Book{}
	}

	totalBooks, _ := h.store(r).CountBooks(ctx)
	totalCopies, _ := h.store(r).TotalStock(ctx)
	totalMembers, _ := h.store(r).CountUsers(ctx)
	totalCategories, _ := h.store(r).CountCategories(ctx)
	popularBooks, err := h.store(r).PopularBooks(ctx, 5)
	if err != nil {
		h.internalError(w)
		return
	}
	if popularBooks == nil {
		popularBooks = []store.BookLoanCount{}
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"page_visits": map[string]any{
			"today": pageToday,
			"total": pageTotal,
			"daily": pageDaily,
		},
		"visits": map[string]any{
			"today": visitToday,
			"total": visitTotal,
			"daily": visitDaily,
		},
		"loans": map[string]any{
			"daily":  loanDaily,
			"total":  loanTotal,
			"active": activeLoans,
		},
		"collection": map[string]any{
			"books":      totalBooks,
			"copies":     totalCopies,
			"members":    totalMembers,
			"categories": totalCategories,
		},
		"popular_categories": categories,
		"popular_books":      popularBooks,
		"latest_books":       latest,
	})
}

// PublicDigitalBooks lists digital books for the public catalogue. Metadata is
// visible without logging in; reading still requires an authenticated session.
func (h *Handler) PublicDigitalBooks(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 12, 100)
	books, total, err := h.store(r).ListDigitalBooks(r.Context(), store.DigitalBookFilter{
		Search:    httpx.Query(r, "search"),
		Directory: httpx.Query(r, "directory"),
		Limit:     perPage,
		Offset:    offset,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	items := make([]models.PublicDigitalBook, 0, len(books))
	for _, book := range books {
		items = append(items, models.PublicDigitalBook{
			ID:          book.ID,
			Title:       book.Title,
			Author:      book.Author,
			Directory:   book.Directory,
			Description: book.Description,
			MimeType:    book.MimeType,
			FileSize:    book.FileSize,
			IsLink:      book.URL != "",
			CreatedAt:   book.CreatedAt,
		})
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: items, Meta: httpx.NewMeta(page, perPage, total)})
}

// PublicLiteraryWorks lists approved literary works.
func (h *Handler) PublicLiteraryWorks(w http.ResponseWriter, r *http.Request) {
	approved := true
	page, perPage, offset := httpx.Pagination(r, 12, 100)
	filter := store.LiteraryFilter{
		Search:   httpx.Query(r, "search"),
		Category: httpx.Query(r, "category"),
		Approved: &approved,
		Featured: httpx.QueryBool(r, "featured"),
		Limit:    perPage,
		Offset:   offset,
	}
	works, total, err := h.store(r).ListLiterary(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if works == nil {
		works = []models.LiteraryWork{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: works, Meta: httpx.NewMeta(page, perPage, total)})
}

// PublicLiteraryWork returns an approved literary work.
func (h *Handler) PublicLiteraryWork(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
		return
	}
	work, err := h.store(r).LiteraryByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	if !work.IsApproved {
		httpx.Error(w, http.StatusNotFound, "Karya tidak ditemukan.")
		return
	}
	httpx.JSON(w, http.StatusOK, work)
}

type publicWorkRequest struct {
	AuthorName  string `json:"author_name"`
	AuthorClass string `json:"author_class"`
	Title       string `json:"title"`
	Category    string `json:"category"`
	Content     string `json:"content"`
}

// PublicSubmitWork accepts a public literary work submission (pending review).
func (h *Handler) PublicSubmitWork(w http.ResponseWriter, r *http.Request) {
	var req publicWorkRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	req.AuthorName = strings.TrimSpace(req.AuthorName)
	req.AuthorClass = strings.TrimSpace(req.AuthorClass)
	req.Title = strings.TrimSpace(req.Title)
	req.Content = strings.TrimSpace(req.Content)
	if req.Category == "" {
		req.Category = models.WorkCerpen
	}

	validator := httpx.NewValidator()
	validator.Required("author_name", req.AuthorName)
	validator.MaxLen("author_name", req.AuthorName, 255)
	validator.Required("title", req.Title)
	validator.MaxLen("title", req.Title, 255)
	validator.Required("category", req.Category)
	validator.In("category", req.Category, literaryCategories...)
	validator.Required("content", req.Content)
	if !validator.OK() {
		httpx.Validation(w, validator.Errors())
		return
	}

	var userID *int64
	if user, ok := auth.User(r.Context()); ok {
		userID = &user.ID
	}

	work, err := h.store(r).CreateLiterary(r.Context(), store.LiteraryParams{
		UserID:      userID,
		Title:       req.Title,
		AuthorName:  req.AuthorName,
		AuthorClass: strPtr(req.AuthorClass),
		Category:    req.Category,
		Content:     req.Content,
		Excerpt:     strPtr(autoExcerpt(req.Content)),
	})
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"message": "Karya berhasil dikirim dan akan ditinjau oleh petugas.",
		"work":    work,
	})
}

// PublicAnnouncements lists published announcements.
func (h *Handler) PublicAnnouncements(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 10, 100)
	published := true
	items, total, err := h.store(r).ListAnnouncements(r.Context(), store.AnnouncementFilter{
		Published: &published,
		Limit:     perPage,
		Offset:    offset,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	if items == nil {
		items = []models.Announcement{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: items, Meta: httpx.NewMeta(page, perPage, total)})
}

// PublicAnnouncement returns a published announcement.
func (h *Handler) PublicAnnouncement(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
		return
	}
	item, err := h.store(r).AnnouncementByID(r.Context(), id)
	if err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}
	if !item.IsPublished {
		httpx.Error(w, http.StatusNotFound, "Pengumuman tidak ditemukan.")
		return
	}
	httpx.JSON(w, http.StatusOK, item)
}

// PublicSOP returns the parsed SOP sections.
func (h *Handler) PublicSOP(w http.ResponseWriter, r *http.Request) {
	raw, err := h.store(r).SettingValue(r.Context(), "sop_content", "")
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"content":  raw,
		"sections": content.ParseSOP(raw),
	})
}

// PublicProfil returns the parsed profile sections and library identity.
func (h *Handler) PublicProfil(w http.ResponseWriter, r *http.Request) {
	raw, err := h.store(r).SettingValue(r.Context(), "about_content", "")
	if err != nil {
		h.internalError(w)
		return
	}
	settings, err := h.publicSettings(r)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"content":  raw,
		"sections": content.ParseAbout(raw),
		"settings": settings,
	})
}

// PublicOrganization returns the organization chart boxes and signature block.
func (h *Handler) PublicOrganization(w http.ResponseWriter, r *http.Request) {
	raw, err := h.store(r).SettingValue(r.Context(), "organization_content", "")
	if err != nil {
		h.internalError(w)
		return
	}
	signature, err := h.store(r).SettingValue(r.Context(), "organization_signature", "")
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"nodes":     content.ParseOrganization(raw),
		"signature": signature,
	})
}

// faqItem is one question/answer pair stored as JSON.
type faqItem struct {
	Question string `json:"question"`
	Answer   string `json:"answer"`
}

// PublicFAQ returns the FAQ items.
func (h *Handler) PublicFAQ(w http.ResponseWriter, r *http.Request) {
	raw, err := h.store(r).SettingValue(r.Context(), "faq_content", "[]")
	if err != nil {
		h.internalError(w)
		return
	}
	items := []faqItem{}
	if err := json.Unmarshal([]byte(raw), &items); err != nil {
		items = []faqItem{}
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"data": items})
}

// RecordPageVisit stores a page view beacon from the frontend.
func (h *Handler) RecordPageVisit(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Path string `json:"path"`
	}
	if !h.decodeJSON(w, r, &req) {
		return
	}
	path := strings.TrimSpace(req.Path)
	if path == "" || !strings.HasPrefix(path, "/") {
		httpx.Error(w, http.StatusBadRequest, "Path tidak valid.")
		return
	}

	ip := clientIP(r)
	userAgent := r.UserAgent()
	var userID *int64
	if user, ok := auth.User(r.Context()); ok {
		userID = &user.ID
	}
	if err := h.store(r).RecordPageVisit(r.Context(), path, &ip, &userAgent, userID); err != nil {
		h.internalError(w)
		return
	}
	httpx.NoContent(w)
}

// clientIP extracts the request IP for visit tracking.
func clientIP(r *http.Request) string {
	if forwarded := r.Header.Get("X-Forwarded-For"); forwarded != "" {
		return strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	host := r.RemoteAddr
	if index := strings.LastIndex(host, ":"); index > 0 {
		host = host[:index]
	}
	return host
}
