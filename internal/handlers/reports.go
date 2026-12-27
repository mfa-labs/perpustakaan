package handlers

import (
	"encoding/csv"
	"net/http"
	"strconv"
	"strings"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
	"perpus/internal/timeutil"
)

// defaultValue returns v, or fallback when v is empty.
func defaultValue(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}

// lastWeekRange returns a from/to pair defaulting to the last seven days.
func lastWeekRange(r *http.Request) (string, string) {
	now := timeutil.Now()
	from := defaultValue(httpx.Query(r, "date_from"), timeutil.FormatDate(now.AddDate(0, 0, -6)))
	to := defaultValue(httpx.Query(r, "date_to"), timeutil.FormatDate(now))
	return from, to
}

// ReportLoans returns the active-loans report.
func (h *Handler) ReportLoans(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 15, 200)
	from, to := httpx.Query(r, "date_from"), httpx.Query(r, "date_to")

	filter := store.LoanFilter{
		Search:   httpx.Query(r, "search"),
		Status:   models.LoanActive,
		DateFrom: from,
		DateTo:   to,
		Limit:    perPage,
		Offset:   offset,
	}
	loans, total, err := h.store(r).ListLoans(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if loans == nil {
		loans = []models.Loan{}
	}
	stats, err := h.store(r).LoanReportStats(r.Context(), from, to)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data":  loans,
		"meta":  httpx.NewMeta(page, perPage, total),
		"stats": stats,
	})
}

// ReportReturns returns the returns report.
func (h *Handler) ReportReturns(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 15, 200)
	from, to := httpx.Query(r, "date_from"), httpx.Query(r, "date_to")

	filter := store.LoanFilter{
		Search:     httpx.Query(r, "search"),
		Status:     models.LoanReturned,
		ReturnFrom: from,
		ReturnTo:   to,
		Limit:      perPage,
		Offset:     offset,
	}
	loans, total, err := h.store(r).ListLoans(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if loans == nil {
		loans = []models.Loan{}
	}
	stats, err := h.store(r).ReturnReportStats(r.Context(), from, to)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data":  loans,
		"meta":  httpx.NewMeta(page, perPage, total),
		"stats": stats,
	})
}

// ReportFines returns the fines report.
func (h *Handler) ReportFines(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 15, 200)
	filter := store.FineFilter{
		Search: httpx.Query(r, "search"),
		Limit:  perPage,
		Offset: offset,
	}
	if raw := httpx.Query(r, "paid"); raw != "" {
		paid := raw == "1" || raw == "true"
		filter.Paid = &paid
	}

	fines, total, err := h.store(r).ListFines(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if fines == nil {
		fines = []models.Fine{}
	}
	stats, err := h.store(r).FineReportStats(r.Context())
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data":  fines,
		"meta":  httpx.NewMeta(page, perPage, total),
		"stats": stats,
	})
}

// ReportInventory returns the inventory report.
func (h *Handler) ReportInventory(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 15, 200)
	filter := store.BookFilter{
		Search: httpx.Query(r, "search"),
		Limit:  perPage,
		Offset: offset,
	}
	switch httpx.Query(r, "stock") {
	case "available":
		filter.OnlyInStock = true
	case "empty":
		filter.EmptyStock = true
	}

	books, total, err := h.store(r).ListBooks(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if books == nil {
		books = []models.Book{}
	}
	stats, err := h.store(r).InventoryReportStats(r.Context())
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data":  books,
		"meta":  httpx.NewMeta(page, perPage, total),
		"stats": stats,
	})
}

// ReportVisit returns the daily visit report.
func (h *Handler) ReportVisit(w http.ResponseWriter, r *http.Request) {
	from, to := lastWeekRange(r)
	daily, err := h.store(r).DailyVisitStats(r.Context(), from, to)
	if err != nil {
		h.internalError(w)
		return
	}
	totals, err := h.store(r).VisitStats(r.Context(), from, to)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{
		"data":      daily,
		"stats":     totals,
		"date_from": from,
		"date_to":   to,
	})
}

// ExportVisit streams the daily visit report as CSV.
func (h *Handler) ExportVisit(w http.ResponseWriter, r *http.Request) {
	from, to := lastWeekRange(r)
	daily, err := h.store(r).DailyVisitStats(r.Context(), from, to)
	if err != nil {
		h.internalError(w)
		return
	}

	writer := h.csvWriter(w, "laporan-kunjungan-"+from+"-sd-"+to+".csv")
	_ = writer.Write([]string{"Tanggal", "Check-In", "Check-Out", "Rata-rata Durasi (menit)"})
	for _, day := range daily {
		_ = writer.Write([]string{
			indonesianDate(day.Date),
			strconv.Itoa(day.CheckIn),
			strconv.Itoa(day.CheckOut),
			strconv.Itoa(day.AvgDuration),
		})
	}
	writer.Flush()
}

// ReportLoanHistory returns one of the four loan-history views.
func (h *Handler) ReportLoanHistory(w http.ResponseWriter, r *http.Request) {
	view := defaultValue(httpx.Query(r, "view"), "all")
	from, to := httpx.Query(r, "date_from"), httpx.Query(r, "date_to")
	filter := store.LoanHistoryFilter{
		Search:   httpx.Query(r, "search"),
		DateFrom: from,
		DateTo:   to,
	}

	stats, err := h.store(r).LoanHistorySummary(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}

	payload := map[string]any{
		"view":      view,
		"stats":     stats,
		"date_from": from,
		"date_to":   to,
	}

	switch view {
	case "per-buku":
		groups, err := h.store(r).GroupLoansByBook(r.Context(), filter)
		if err != nil {
			h.internalError(w)
			return
		}
		if groups == nil {
			groups = []store.BookLoanGroup{}
		}
		payload["data"] = groups
	case "per-hari":
		groups, err := h.store(r).GroupLoansByDay(r.Context(), filter)
		if err != nil {
			h.internalError(w)
			return
		}
		if groups == nil {
			groups = []store.DayLoanGroup{}
		}
		payload["data"] = groups
	case "per-siswa":
		groups, err := h.store(r).GroupLoansByUser(r.Context(), filter)
		if err != nil {
			h.internalError(w)
			return
		}
		if groups == nil {
			groups = []store.UserLoanGroup{}
		}
		payload["data"] = groups
	default:
		page, perPage, offset := httpx.Pagination(r, 20, 500)
		loans, total, err := h.store(r).ListLoans(r.Context(), store.LoanFilter{
			Search:   filter.Search,
			DateFrom: from,
			DateTo:   to,
			Limit:    perPage,
			Offset:   offset,
		})
		if err != nil {
			h.internalError(w)
			return
		}
		if loans == nil {
			loans = []models.Loan{}
		}
		payload["data"] = loans
		payload["meta"] = httpx.NewMeta(page, perPage, total)
	}

	httpx.JSON(w, http.StatusOK, payload)
}

// ExportLoanHistory streams the loan-history report as CSV.
func (h *Handler) ExportLoanHistory(w http.ResponseWriter, r *http.Request) {
	view := defaultValue(httpx.Query(r, "view"), "all")
	from, to := httpx.Query(r, "date_from"), httpx.Query(r, "date_to")
	filter := store.LoanHistoryFilter{
		Search:   httpx.Query(r, "search"),
		DateFrom: from,
		DateTo:   to,
	}

	writer := h.csvWriter(w, "riwayat-peminjaman-"+view+"-"+defaultValue(from, "awal")+"-sd-"+defaultValue(to, "akhir")+".csv")
	ctx := r.Context()

	switch view {
	case "per-buku":
		_ = writer.Write([]string{"Buku", "Kategori", "Total Dipinjam", "Masih Aktif", "Dikembalikan", "Terlambat"})
		groups, err := h.store(r).GroupLoansByBook(ctx, filter)
		if err != nil {
			return
		}
		for _, g := range groups {
			_ = writer.Write([]string{g.Title, g.Category, strconv.Itoa(g.Total), strconv.Itoa(g.Active), strconv.Itoa(g.Returned), strconv.Itoa(g.Overdue)})
		}
	case "per-hari":
		_ = writer.Write([]string{"Tanggal", "Jumlah Pinjam", "Dikembalikan", "Terlambat"})
		groups, err := h.store(r).GroupLoansByDay(ctx, filter)
		if err != nil {
			return
		}
		for _, g := range groups {
			_ = writer.Write([]string{indonesianDate(g.Date), strconv.Itoa(g.Total), strconv.Itoa(g.Returned), strconv.Itoa(g.Overdue)})
		}
	case "per-siswa":
		_ = writer.Write([]string{"Siswa", "NISN", "Total Pinjam", "Masih Aktif", "Dikembalikan", "Terlambat"})
		groups, err := h.store(r).GroupLoansByUser(ctx, filter)
		if err != nil {
			return
		}
		for _, g := range groups {
			nisn := ""
			if g.NISN != nil {
				nisn = *g.NISN
			}
			_ = writer.Write([]string{g.Name, nisn, strconv.Itoa(g.Total), strconv.Itoa(g.Active), strconv.Itoa(g.Returned), strconv.Itoa(g.Overdue)})
		}
	default:
		_ = writer.Write([]string{"ID", "Siswa", "NISN", "Buku", "Kategori", "Tgl Pinjam", "Jatuh Tempo", "Tgl Kembali", "Status", "Denda"})
		loans, _, err := h.store(r).ListLoans(ctx, store.LoanFilter{
			Search:   filter.Search,
			DateFrom: from,
			DateTo:   to,
			Limit:    100000,
		})
		if err != nil {
			return
		}
		for _, loan := range loans {
			_ = writer.Write([]string{
				strconv.FormatInt(loan.ID, 10),
				loanUser(loan),
				loanNISN(loan),
				loanBook(loan),
				loanCategory(loan),
				loan.LoanDate,
				loan.DueDate,
				derefOr(loan.ReturnDate, ""),
				loanStatusLabel(loan),
				loanFine(loan),
			})
		}
	}
	writer.Flush()
}

// csvWriter prepares a CSV download response and returns a writer for it.
func (h *Handler) csvWriter(w http.ResponseWriter, filename string) *csv.Writer {
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	return csv.NewWriter(w)
}

func loanUser(loan models.Loan) string {
	if loan.User != nil {
		return loan.User.Name
	}
	return ""
}

func loanNISN(loan models.Loan) string {
	if loan.User != nil && loan.User.NISN != nil {
		return *loan.User.NISN
	}
	return ""
}

func loanBook(loan models.Loan) string {
	if loan.Book != nil {
		return loan.Book.Title
	}
	return ""
}

func loanCategory(loan models.Loan) string {
	if loan.Book != nil && loan.Book.Category != nil {
		return loan.Book.Category.Name
	}
	return ""
}

func loanStatusLabel(loan models.Loan) string {
	switch {
	case loan.Status == models.LoanReturned:
		return "Dikembalikan"
	case loan.IsOverdue:
		return "Terlambat"
	default:
		return "Aktif"
	}
}

func loanFine(loan models.Loan) string {
	if loan.Fine == nil {
		return "-"
	}
	return "Rp " + thousands(loan.Fine.Amount)
}

func derefOr(value *string, fallback string) string {
	if value == nil {
		return fallback
	}
	return *value
}

// thousands formats an integer with dots as thousands separators (id-ID).
func thousands(n int) string {
	digits := strconv.Itoa(n)
	sign := ""
	if strings.HasPrefix(digits, "-") {
		sign = "-"
		digits = digits[1:]
	}
	var parts []string
	for len(digits) > 3 {
		parts = append([]string{digits[len(digits)-3:]}, parts...)
		digits = digits[:len(digits)-3]
	}
	parts = append([]string{digits}, parts...)
	return sign + strings.Join(parts, ".")
}

// indonesianDate renders an ISO date as "02 Jan 2006".
func indonesianDate(value string) string {
	parsed, err := timeutil.ParseDate(value)
	if err != nil {
		return value
	}
	return parsed.Format("02 Jan 2006")
}
