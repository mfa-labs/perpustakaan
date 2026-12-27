package handlers

import (
	"net/http"

	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
	"perpus/internal/timeutil"
)

// Dashboard returns role-appropriate statistics for the authenticated user.
func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
		return
	}
	if user.IsSiswa() {
		h.studentDashboard(w, r, user)
		return
	}
	h.staffDashboard(w, r, user)
}

func (h *Handler) staffDashboard(w http.ResponseWriter, r *http.Request, user *models.User) {
	ctx := r.Context()
	today := timeutil.Today()

	totalBooks, err := h.store(r).CountBooks(ctx)
	if err != nil {
		h.internalError(w)
		return
	}
	totalStock, err := h.store(r).TotalStock(ctx)
	if err != nil {
		h.internalError(w)
		return
	}
	totalUsers, err := h.store(r).CountUsers(ctx)
	if err != nil {
		h.internalError(w)
		return
	}
	students, err := h.store(r).CountUsersByRole(ctx, models.RoleSiswa)
	if err != nil {
		h.internalError(w)
		return
	}
	librarians, err := h.store(r).CountUsersByRole(ctx, models.RolePustakawan)
	if err != nil {
		h.internalError(w)
		return
	}
	activeLoans, err := h.store(r).CountLoans(ctx, models.LoanActive)
	if err != nil {
		h.internalError(w)
		return
	}
	overdueLoans, err := h.store(r).CountLoans(ctx, models.LoanOverdue)
	if err != nil {
		h.internalError(w)
		return
	}
	unpaidFines, err := h.store(r).SumUnpaidFines(ctx)
	if err != nil {
		h.internalError(w)
		return
	}
	todayLoans, err := h.store(r).CountLoansSince(ctx, today)
	if err != nil {
		h.internalError(w)
		return
	}
	weeklyLoans, err := h.store(r).CountLoansSince(ctx, timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -6)))
	if err != nil {
		h.internalError(w)
		return
	}
	monthlyLoans, err := h.store(r).CountLoansSince(ctx, timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -29)))
	if err != nil {
		h.internalError(w)
		return
	}
	todayVisits, err := h.store(r).CountVisitLogsOn(ctx, today)
	if err != nil {
		h.internalError(w)
		return
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"role":              user.Role,
		"total_books":       totalBooks,
		"total_copies":      totalStock,
		"total_users":       totalUsers,
		"active_students":   students,
		"active_librarians": librarians,
		"active_loans":      activeLoans,
		"overdue_loans":     overdueLoans,
		"unpaid_fines":      unpaidFines,
		"today_loans":       todayLoans,
		"weekly_loans":      weeklyLoans,
		"monthly_loans":     monthlyLoans,
		"today_visits":      todayVisits,
	})
}

func (h *Handler) studentDashboard(w http.ResponseWriter, r *http.Request, user *models.User) {
	ctx := r.Context()

	maxBorrow, err := h.store(r).SettingInt(ctx, "max_borrow", 3)
	if err != nil {
		h.internalError(w)
		return
	}
	activeLoans, _, err := h.store(r).ListLoans(ctx, store.LoanFilter{
		Status: models.LoanActive,
		UserID: user.ID,
		Limit:  200,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	if activeLoans == nil {
		activeLoans = []models.Loan{}
	}
	overdueLoans := 0
	for _, loan := range activeLoans {
		if loan.IsOverdue {
			overdueLoans++
		}
	}
	dueSoon, err := h.store(r).LoansDueSoonForUser(ctx, user.ID, 3)
	if err != nil {
		h.internalError(w)
		return
	}
	if dueSoon == nil {
		dueSoon = []models.Loan{}
	}
	totalFines, err := h.store(r).SumUnpaidFinesForUser(ctx, user.ID)
	if err != nil {
		h.internalError(w)
		return
	}
	totalLoans, err := h.store(r).CountLoansForUser(ctx, user.ID)
	if err != nil {
		h.internalError(w)
		return
	}
	history, err := h.store(r).RecentLoansForUser(ctx, user.ID, 5)
	if err != nil {
		h.internalError(w)
		return
	}
	if history == nil {
		history = []models.Loan{}
	}

	httpx.JSON(w, http.StatusOK, map[string]any{
		"role":           user.Role,
		"max_borrow":     maxBorrow,
		"borrowed_count": len(activeLoans),
		"active_loans":   activeLoans,
		"due_soon_loans": dueSoon,
		"overdue_loans":  overdueLoans,
		"total_fines":    totalFines,
		"total_loans":    totalLoans,
		"loan_history":   history,
	})
}
