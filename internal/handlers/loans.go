package handlers

import (
	"errors"
	"net/http"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

type loanRequest struct {
	SiswaID int64   `json:"siswaId"`
	BookID  int64   `json:"bookId"`
	BookIDs []int64 `json:"bookIds"`
}

// ListLoans returns a paginated list of loans.
func (h *Handler) ListLoans(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 15, 200)
	filter := store.LoanFilter{
		Search: httpx.Query(r, "search"),
		Status: httpx.Query(r, "status"),
		Limit:  perPage,
		Offset: offset,
	}
	loans, total, err := h.store(r).ListLoans(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if loans == nil {
		loans = []models.Loan{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: loans, Meta: httpx.NewMeta(page, perPage, total)})
}

// MyLoans returns the authenticated student's own loans.
func (h *Handler) MyLoans(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
		return
	}
	page, perPage, offset := httpx.Pagination(r, 10, 200)
	filter := store.LoanFilter{
		Status: httpx.Query(r, "status"),
		UserID: user.ID,
		Limit:  perPage,
		Offset: offset,
	}
	loans, total, err := h.store(r).ListLoans(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if loans == nil {
		loans = []models.Loan{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: loans, Meta: httpx.NewMeta(page, perPage, total)})
}

// CreateLoan processes a new borrowing of one or more books, enforcing the
// configured per-student limit and each book's availability.
func (h *Handler) CreateLoan(w http.ResponseWriter, r *http.Request) {
	var req loanRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}

	// Accept a single bookId for backwards compatibility with callers that
	// still send one book.
	bookIDs := req.BookIDs
	if len(bookIDs) == 0 && req.BookID > 0 {
		bookIDs = []int64{req.BookID}
	}

	validator := httpx.NewValidator()
	if req.SiswaID <= 0 {
		validator.Add("siswaId", "Kolom siswaId wajib diisi.")
	} else if _, err := h.store(r).UserByID(r.Context(), req.SiswaID); err != nil {
		if isNotFound(err) {
			validator.Add("siswaId", "Siswa yang dipilih tidak valid.")
		} else {
			h.internalError(w)
			return
		}
	}
	if len(bookIDs) == 0 {
		validator.Add("bookIds", "Pilih minimal satu buku.")
	}
	for _, bookID := range bookIDs {
		if bookID <= 0 {
			validator.Add("bookIds", "Buku yang dipilih tidak valid.")
			continue
		}
		if _, err := h.store(r).BookByID(r.Context(), bookID); err != nil {
			if isNotFound(err) {
				validator.Add("bookIds", "Buku yang dipilih tidak valid.")
			} else {
				h.internalError(w)
				return
			}
		}
	}
	if !validator.OK() {
		httpx.Validation(w, validator.Errors())
		return
	}

	loans, err := h.store(r).CreateLoans(r.Context(), req.SiswaID, bookIDs)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrMaxBorrow):
			httpx.Validation(w, map[string][]string{
				"siswaId": {"Siswa telah mencapai batas maksimal peminjaman."},
			})
		case errors.Is(err, store.ErrAlreadyBorrowed):
			message := "Buku ini sudah dipinjam oleh siswa tersebut."
			var borrowed store.AlreadyBorrowedError
			if errors.As(err, &borrowed) && borrowed.Title != "" {
				message = "Buku sudah dipinjam oleh siswa ini: " + borrowed.Title + "."
			}
			httpx.Validation(w, map[string][]string{"bookIds": {message}})
		case errors.Is(err, store.ErrBookUnavailable):
			message := "Stok buku tidak tersedia."
			var unavailable store.BookUnavailableError
			if errors.As(err, &unavailable) && unavailable.Title != "" {
				message = "Stok buku tidak tersedia: " + unavailable.Title + "."
			}
			httpx.Validation(w, map[string][]string{"bookIds": {message}})
		default:
			h.internalError(w)
		}
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{
		"data":  loans,
		"count": len(loans),
	})
}

// ReturnLoan processes a book return and any resulting fine.
func (h *Handler) ReturnLoan(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Peminjaman tidak ditemukan.")
		return
	}

	loan, fineAmount, err := h.store(r).ReturnLoan(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrLoanNotActive):
			httpx.Validation(w, map[string][]string{
				"loan_id": {"Peminjaman ini sudah dikembalikan."},
			})
		case isNotFound(err):
			httpx.Error(w, http.StatusNotFound, "Peminjaman tidak ditemukan.")
		default:
			h.internalError(w)
		}
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"loan": loan, "fine_amount": fineAmount})
}

// ExtendLoan extends a loan's due date.
func (h *Handler) ExtendLoan(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Peminjaman tidak ditemukan.")
		return
	}

	loan, err := h.store(r).ExtendLoan(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrExtensionLimit):
			httpx.Validation(w, map[string][]string{
				"loan": {"Peminjaman ini tidak dapat diperpanjang lagi."},
			})
		case errors.Is(err, store.ErrBookQueued):
			httpx.Validation(w, map[string][]string{
				"loan": {"Tidak dapat diperpanjang karena ada peminjam lain yang menunggu."},
			})
		case errors.Is(err, store.ErrLoanNotActive):
			httpx.Validation(w, map[string][]string{
				"loan": {"Peminjaman ini sudah tidak aktif."},
			})
		case isNotFound(err):
			httpx.Error(w, http.StatusNotFound, "Peminjaman tidak ditemukan.")
		default:
			h.internalError(w)
		}
		return
	}
	httpx.JSON(w, http.StatusOK, loan)
}
