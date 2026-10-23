package router_test

import (
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"perpus/internal/timeutil"
)

// studentID returns the id of the siswa with the given NISN.
func studentID(t *testing.T, srv http.Handler, token, nisn string) int64 {
	t.Helper()
	rec := doGet(t, srv, "/api/users", map[string]string{"role": "siswa", "per_page": "50"}, token)
	body := decodeJSON(t, rec)
	data, _ := body["data"].([]any)
	for _, item := range data {
		user := item.(map[string]any)
		if user["nisn"] == nisn {
			return int64(user["id"].(float64))
		}
	}
	t.Fatalf("student %s not found", nisn)
	return 0
}

// bookIDByTitle returns the id of a seeded book.
func bookIDByTitle(t *testing.T, srv http.Handler, token, title string) int64 {
	t.Helper()
	rec := doGet(t, srv, "/api/books", map[string]string{"search": title, "per_page": "5"}, token)
	body := decodeJSON(t, rec)
	data, _ := body["data"].([]any)
	if len(data) == 0 {
		t.Fatalf("book %q not found", title)
	}
	return int64(data[0].(map[string]any)["id"].(float64))
}

func createLoan(t *testing.T, srv http.Handler, token string, siswaID, bookID int64) *httptest.ResponseRecorder {
	t.Helper()
	return doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{
		"siswaId": siswaID,
		"bookIds": []int64{bookID},
	}, token)
}

// firstLoan returns the first loan from a create-loan response.
func firstLoan(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	data, _ := decodeJSON(t, rec)["data"].([]any)
	if len(data) == 0 {
		t.Fatalf("no loans in response: %s", rec.Body.String())
	}
	return data[0].(map[string]any)
}

// countActiveLoans returns how many active loans the given student has.
func countActiveLoans(t *testing.T, srv http.Handler, token string, siswaID int64) int {
	t.Helper()
	rec := doGet(t, srv, "/api/loans", map[string]string{
		"status":   "active",
		"per_page": "200",
	}, token)
	data, _ := decodeJSON(t, rec)["data"].([]any)
	count := 0
	for _, item := range data {
		if int64(item.(map[string]any)["user_id"].(float64)) == siswaID {
			count++
		}
	}
	return count
}

func TestLoanAcceptsSingleBookIDForCompatibility(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	rec := doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{
		"siswaId": siswa,
		"bookId":  book,
	}, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("single bookId: %d %s", rec.Code, rec.Body.String())
	}
	if decodeJSON(t, rec)["count"].(float64) != 1 {
		t.Errorf("count = %v, want 1", decodeJSON(t, rec)["count"])
	}
}

func TestCreateMultipleLoansAtOnce(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")

	first := bookIDByTitle(t, srv, token, "Laskar Pelangi")
	second := bookIDByTitle(t, srv, token, "Bumi Manusia")

	rec := doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{
		"siswaId": siswa,
		"bookIds": []int64{first, second},
	}, token)
	if rec.Code != http.StatusCreated {
		t.Fatalf("multi loan: %d %s", rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	if body["count"].(float64) != 2 {
		t.Fatalf("count = %v, want 2", body["count"])
	}
	data, _ := body["data"].([]any)
	if len(data) != 2 {
		t.Fatalf("data length = %d, want 2", len(data))
	}
	// The loans are returned in the requested order.
	if int64(data[0].(map[string]any)["book_id"].(float64)) != first ||
		int64(data[1].(map[string]any)["book_id"].(float64)) != second {
		t.Errorf("loans not returned in requested order: %s", rec.Body.String())
	}
	if got := countActiveLoans(t, srv, token, siswa); got != 2 {
		t.Errorf("active loans = %d, want 2", got)
	}

	// Both books' availability dropped.
	for _, id := range []int64{first, second} {
		book := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/books/"+itoa(id), nil, token))
		if book["available_stock"].(float64) != book["stock"].(float64)-1 {
			t.Errorf("book %d available_stock = %v (stock %v)", id, book["available_stock"], book["stock"])
		}
	}
}

func TestMultiLoanRespectsMaxBorrowAtomically(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")

	// max_borrow is 3: two books then two more must fail as a whole.
	if rec := doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{
		"siswaId": siswa,
		"bookIds": []int64{
			bookIDByTitle(t, srv, token, "Laskar Pelangi"),
			bookIDByTitle(t, srv, token, "Bumi Manusia"),
		},
	}, token); rec.Code != http.StatusCreated {
		t.Fatalf("first batch: %d %s", rec.Code, rec.Body.String())
	}

	rec := doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{
		"siswaId": siswa,
		"bookIds": []int64{
			bookIDByTitle(t, srv, token, "Bumi"),
			bookIDByTitle(t, srv, token, "Kamus Sains"),
		},
	}, token)
	if rec.Code != http.StatusUnprocessableEntity || !hasError(t, rec, "siswaId") {
		t.Fatalf("second batch: %d %s", rec.Code, rec.Body.String())
	}
	if got := countActiveLoans(t, srv, token, siswa); got != 2 {
		t.Errorf("active loans = %d, want 2 (batch must not partially apply)", got)
	}
}

func TestMultiLoanRejectedWhenOneBookUnavailable(t *testing.T) {
	srv, db := newServerWithDB(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")

	// Make one book have no copies at all.
	scarce := bookIDByTitle(t, srv, token, "Kamus Sains")
	if _, err := db.Exec(`UPDATE books SET stock = 0 WHERE id = ?`, scarce); err != nil {
		t.Fatal(err)
	}

	before := countActiveLoans(t, srv, token, siswa)
	mixed := doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{
		"siswaId": siswa,
		"bookIds": []int64{bookIDByTitle(t, srv, token, "Laskar Pelangi"), scarce},
	}, token)
	if mixed.Code != http.StatusUnprocessableEntity || !hasError(t, mixed, "bookIds") {
		t.Fatalf("mixed batch: %d %s", mixed.Code, mixed.Body.String())
	}
	if got := countActiveLoans(t, srv, token, siswa); got != before {
		t.Errorf("active loans = %d, want %d (batch must not partially apply)", got, before)
	}
	if !strings.Contains(mixed.Body.String(), "Kamus Sains") {
		t.Errorf("error should name the unavailable book: %s", mixed.Body.String())
	}
}

func TestAvailableFilterExcludesFullyBorrowedBooks(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")

	// Bumi Manusia has stock 2; borrow both copies.
	book := bookIDByTitle(t, srv, token, "Bumi Manusia")
	other := studentID(t, srv, token, "0081234002")
	for _, user := range []int64{siswa, other} {
		if rec := doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{
			"siswaId": user, "bookIds": []int64{book},
		}, token); rec.Code != http.StatusCreated {
			t.Fatalf("borrow: %d %s", rec.Code, rec.Body.String())
		}
	}

	available := doGet(t, srv, "/api/books", map[string]string{"available": "1", "per_page": "100"}, token)
	for _, item := range decodeJSON(t, available)["data"].([]any) {
		if int64(item.(map[string]any)["id"].(float64)) == book {
			t.Error("fully borrowed book should be excluded by available=1")
		}
	}

	inStock := doGet(t, srv, "/api/books", map[string]string{"in_stock": "1", "per_page": "100"}, token)
	found := false
	for _, item := range decodeJSON(t, inStock)["data"].([]any) {
		if int64(item.(map[string]any)["id"].(float64)) == book {
			found = true
		}
	}
	if !found {
		t.Error("in_stock=1 should still include a book whose raw stock is positive")
	}
}

func TestCreateLoanRequiresAtLeastOneBook(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")

	rec := doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{
		"siswaId": siswa,
		"bookIds": []int64{},
	}, token)
	if rec.Code != http.StatusUnprocessableEntity || !hasError(t, rec, "bookIds") {
		t.Errorf("empty bookIds: %d %s", rec.Code, rec.Body.String())
	}
}

func TestLoansRequireStaff(t *testing.T) {
	srv := newServer(t)
	if rec := doJSON(t, srv, http.MethodGet, "/api/loans", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous: %d, want 401", rec.Code)
	}
	siswa := login(t, srv, "0081234001", "password")
	if rec := doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{"siswaId": 3, "bookId": 1}, siswa); rec.Code != http.StatusForbidden {
		t.Errorf("siswa creating loan: %d, want 403", rec.Code)
	}
}

func TestProcessLoanCreatesActiveLoan(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)

	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	rec := createLoan(t, srv, token, siswa, book)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create loan: %d %s", rec.Code, rec.Body.String())
	}
	loan := firstLoan(t, rec)
	if loan["status"] != "active" {
		t.Errorf("status = %v, want active", loan["status"])
	}
	if loan["book"].(map[string]any)["available_stock"].(float64) != 2 {
		t.Errorf("available_stock should drop to 2, got %v", loan["book"].(map[string]any)["available_stock"])
	}
}

func TestMaxBorrowLimit(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")

	books := []string{"Laskar Pelangi", "Bumi Manusia", "Bumi"}
	for i, title := range books {
		if rec := createLoan(t, srv, token, siswa, bookIDByTitle(t, srv, token, title)); rec.Code != http.StatusCreated {
			t.Fatalf("loan %d failed: %d %s", i, rec.Code, rec.Body.String())
		}
	}

	fourth := createLoan(t, srv, token, siswa, bookIDByTitle(t, srv, token, "Kamus Sains"))
	if fourth.Code != http.StatusUnprocessableEntity {
		t.Fatalf("fourth loan: %d, want 422", fourth.Code)
	}
	if !hasError(t, fourth, "siswaId") {
		t.Errorf("expected siswaId limit error, got %s", fourth.Body.String())
	}
}

func TestBookUnavailable(t *testing.T) {
	srv, db := newServerWithDB(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	other := studentID(t, srv, token, "0081234002")
	book := bookIDByTitle(t, srv, token, "Bumi Manusia")

	// Reduce the book to a single copy so a different student runs into the
	// availability rule (rather than the same-book rule).
	if _, err := db.Exec(`UPDATE books SET stock = 1 WHERE id = ?`, book); err != nil {
		t.Fatal(err)
	}

	if rec := createLoan(t, srv, token, siswa, book); rec.Code != http.StatusCreated {
		t.Fatalf("first: %d %s", rec.Code, rec.Body.String())
	}
	third := createLoan(t, srv, token, other, book)
	if third.Code != http.StatusUnprocessableEntity || !hasError(t, third, "bookIds") {
		t.Fatalf("expected bookIds unavailable error, got %d %s", third.Code, third.Body.String())
	}
	if !strings.Contains(third.Body.String(), "tidak tersedia") {
		t.Errorf("expected an availability message, got %s", third.Body.String())
	}
}

func TestCannotBorrowSameBookTwice(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	if rec := createLoan(t, srv, token, siswa, book); rec.Code != http.StatusCreated {
		t.Fatalf("first loan: %d %s", rec.Code, rec.Body.String())
	}

	second := createLoan(t, srv, token, siswa, book)
	if second.Code != http.StatusUnprocessableEntity || !hasError(t, second, "bookIds") {
		t.Fatalf("second loan: %d %s", second.Code, second.Body.String())
	}
	if !strings.Contains(second.Body.String(), "Laskar Pelangi") {
		t.Errorf("error should name the book: %s", second.Body.String())
	}
	if got := countActiveLoans(t, srv, token, siswa); got != 1 {
		t.Errorf("active loans = %d, want 1", got)
	}

	// A different student may still borrow the same title.
	other := studentID(t, srv, token, "0081234002")
	if rec := createLoan(t, srv, token, other, book); rec.Code != http.StatusCreated {
		t.Errorf("other student: %d %s", rec.Code, rec.Body.String())
	}
}

func TestCannotRequestSameBookTwiceInOneLoan(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Kamus Sains")

	rec := doJSON(t, srv, http.MethodPost, "/api/loans", map[string]any{
		"siswaId": siswa,
		"bookIds": []int64{book, book},
	}, token)
	if rec.Code != http.StatusUnprocessableEntity || !hasError(t, rec, "bookIds") {
		t.Fatalf("duplicate bookIds: %d %s", rec.Code, rec.Body.String())
	}
	if got := countActiveLoans(t, srv, token, siswa); got != 0 {
		t.Errorf("active loans = %d, want 0", got)
	}
}

func TestReturnedBookCanBeBorrowedAgain(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	created := firstLoan(t, createLoan(t, srv, token, siswa, book))
	loanID := itoa(int64(created["id"].(float64)))
	if rec := doJSON(t, srv, http.MethodPost, "/api/loans/"+loanID+"/return", nil, token); rec.Code != http.StatusOK {
		t.Fatalf("return: %d %s", rec.Code, rec.Body.String())
	}

	// The rule only applies to active loans, so re-borrowing is allowed.
	if rec := createLoan(t, srv, token, siswa, book); rec.Code != http.StatusCreated {
		t.Errorf("re-borrow after return: %d %s", rec.Code, rec.Body.String())
	}
}

func TestReturnLoanSetsReturned(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	created := firstLoan(t, createLoan(t, srv, token, siswa, book))
	loanID := int64(created["id"].(float64))

	rec := doJSON(t, srv, http.MethodPost, "/api/loans/"+itoa(loanID)+"/return", nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("return: %d %s", rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	loan := body["loan"].(map[string]any)
	if loan["status"] != "returned" {
		t.Errorf("status = %v, want returned", loan["status"])
	}
	if body["fine_amount"].(float64) != 0 {
		t.Errorf("on-time return should have no fine, got %v", body["fine_amount"])
	}

	// Returning twice is rejected.
	again := doJSON(t, srv, http.MethodPost, "/api/loans/"+itoa(loanID)+"/return", nil, token)
	if again.Code != http.StatusUnprocessableEntity {
		t.Errorf("second return: %d, want 422", again.Code)
	}
}

func TestOverdueReturnCreatesFine(t *testing.T) {
	srv, db := newServerWithDB(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	created := firstLoan(t, createLoan(t, srv, token, siswa, book))
	loanID := int64(created["id"].(float64))

	// Make the loan three days overdue.
	overdue := timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -3))
	if _, err := db.Exec(`UPDATE loans SET due_date = ? WHERE id = ?`, overdue, loanID); err != nil {
		t.Fatal(err)
	}

	rec := doJSON(t, srv, http.MethodPost, "/api/loans/"+itoa(loanID)+"/return", nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("return: %d %s", rec.Code, rec.Body.String())
	}
	if got := decodeJSON(t, rec)["fine_amount"].(float64); got != 1500 {
		t.Errorf("fine_amount = %v, want 1500 (3 days × 500)", got)
	}

	fines := doJSON(t, srv, http.MethodGet, "/api/fines", nil, token)
	fineList := decodeJSON(t, fines)
	data, _ := fineList["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("expected 1 fine, got %d", len(data))
	}
	if amount := data[0].(map[string]any)["amount"].(float64); amount != 1500 {
		t.Errorf("fine amount = %v, want 1500", amount)
	}
}

func TestExtendLoanRules(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	created := firstLoan(t, createLoan(t, srv, token, siswa, book))
	loanID := itoa(int64(created["id"].(float64)))
	originalDue := created["due_date"].(string)

	first := doJSON(t, srv, http.MethodPost, "/api/loans/"+loanID+"/extend", nil, token)
	if first.Code != http.StatusOK {
		t.Fatalf("first extend: %d %s", first.Code, first.Body.String())
	}
	extended := decodeJSON(t, first)
	if extended["due_date"] == originalDue {
		t.Error("due date should have moved")
	}
	if extended["extension_count"].(float64) != 1 {
		t.Errorf("extension_count = %v, want 1", extended["extension_count"])
	}

	second := doJSON(t, srv, http.MethodPost, "/api/loans/"+loanID+"/extend", nil, token)
	if second.Code != http.StatusUnprocessableEntity {
		t.Errorf("second extend: %d, want 422 (max_extension=1)", second.Code)
	}
}

func TestExtendBlockedByOtherBorrower(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	first := studentID(t, srv, token, "0081234001")
	second := studentID(t, srv, token, "0081234002")
	book := bookIDByTitle(t, srv, token, "Bumi Manusia")

	loanA := int64(firstLoan(t, createLoan(t, srv, token, first, book))["id"].(float64))
	if rec := createLoan(t, srv, token, second, book); rec.Code != http.StatusCreated {
		t.Fatalf("second loan: %d %s", rec.Code, rec.Body.String())
	}

	rec := doJSON(t, srv, http.MethodPost, "/api/loans/"+itoa(loanA)+"/extend", nil, token)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("extend with queue: %d, want 422", rec.Code)
	}
}

func TestLoanStatusOverdueFilter(t *testing.T) {
	srv, db := newServerWithDB(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	loanID := int64(firstLoan(t, createLoan(t, srv, token, siswa, book))["id"].(float64))
	if _, err := db.Exec(`UPDATE loans SET due_date = ? WHERE id = ?`,
		timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -2)), loanID); err != nil {
		t.Fatal(err)
	}

	rec := doGet(t, srv, "/api/loans", map[string]string{"status": "overdue"}, token)
	data, _ := decodeJSON(t, rec)["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("overdue filter returned %d loans, want 1", len(data))
	}
	loan := data[0].(map[string]any)
	if loan["is_overdue"] != true || loan["days_overdue"].(float64) != 2 {
		t.Errorf("overdue metadata wrong: %s", rec.Body.String())
	}
}

func TestStudentLoanHistory(t *testing.T) {
	srv := newServer(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	createLoan(t, srv, token, siswa, book)

	studentToken := login(t, srv, "0081234001", "password")
	rec := doJSON(t, srv, http.MethodGet, "/api/loans/mine", nil, studentToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("mine: %d %s", rec.Code, rec.Body.String())
	}
	data, _ := decodeJSON(t, rec)["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("student history has %d loans, want 1", len(data))
	}

	staffOnMine := doJSON(t, srv, http.MethodGet, "/api/loans/mine", nil, token)
	if staffOnMine.Code != http.StatusForbidden {
		t.Errorf("staff hitting /mine: %d, want 403", staffOnMine.Code)
	}
}

func TestPayFine(t *testing.T) {
	srv, db := newServerWithDB(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	loanID := int64(firstLoan(t, createLoan(t, srv, token, siswa, book))["id"].(float64))
	due := timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -1))
	if _, err := db.Exec(`UPDATE loans SET due_date = ? WHERE id = ?`, due, loanID); err != nil {
		t.Fatal(err)
	}
	doJSON(t, srv, http.MethodPost, "/api/loans/"+itoa(loanID)+"/return", nil, token)

	fines := decodeJSON(t, doJSON(t, srv, http.MethodGet, "/api/fines", nil, token))
	data, _ := fines["data"].([]any)
	if len(data) != 1 {
		t.Fatalf("expected 1 fine, got %d", len(data))
	}
	fineID := itoa(int64(data[0].(map[string]any)["id"].(float64)))

	if fines["total_unpaid"].(float64) != 500 {
		t.Errorf("total_unpaid = %v, want 500", fines["total_unpaid"])
	}

	pay := doJSON(t, srv, http.MethodPost, "/api/fines/"+fineID+"/pay", nil, token)
	if pay.Code != http.StatusOK {
		t.Fatalf("pay: %d %s", pay.Code, pay.Body.String())
	}
	paid := decodeJSON(t, pay)
	if paid["paid"] != true || paid["paid_at"] == nil {
		t.Errorf("fine not settled: %s", pay.Body.String())
	}

	again := doJSON(t, srv, http.MethodPost, "/api/fines/"+fineID+"/pay", nil, token)
	if again.Code != http.StatusUnprocessableEntity {
		t.Errorf("double pay: %d, want 422", again.Code)
	}
}

func TestFinesFilterByStudentName(t *testing.T) {
	srv, db := newServerWithDB(t)
	token := staffToken(t, srv)
	siswa := studentID(t, srv, token, "0081234001")
	book := bookIDByTitle(t, srv, token, "Laskar Pelangi")

	loanID := int64(firstLoan(t, createLoan(t, srv, token, siswa, book))["id"].(float64))
	due := timeutil.FormatDate(timeutil.Now().AddDate(0, 0, -2))
	if _, err := db.Exec(`UPDATE loans SET due_date = ? WHERE id = ?`, due, loanID); err != nil {
		t.Fatal(err)
	}
	doJSON(t, srv, http.MethodPost, "/api/loans/"+itoa(loanID)+"/return", nil, token)

	found := doGet(t, srv, "/api/fines", map[string]string{"search": "Ahmad"}, token)
	if data, _ := decodeJSON(t, found)["data"].([]any); len(data) != 1 {
		t.Errorf("search Ahmad found %d fines, want 1", len(data))
	}
	none := doGet(t, srv, "/api/fines", map[string]string{"search": "Tidak Ada"}, token)
	if data, _ := decodeJSON(t, none)["data"].([]any); len(data) != 0 {
		t.Errorf("expected no fines, got %d", len(data))
	}
}

func TestDashboardForRoles(t *testing.T) {
	srv := newServer(t)

	staff := staffToken(t, srv)
	staffDash := doJSON(t, srv, http.MethodGet, "/api/dashboard", nil, staff)
	if staffDash.Code != http.StatusOK {
		t.Fatalf("staff dashboard: %d %s", staffDash.Code, staffDash.Body.String())
	}
	if decodeJSON(t, staffDash)["total_books"].(float64) != 6 {
		t.Errorf("total_books = %v, want 6", decodeJSON(t, staffDash)["total_books"])
	}

	studentToken := login(t, srv, "0081234001", "password")
	studentDash := doJSON(t, srv, http.MethodGet, "/api/dashboard", nil, studentToken)
	if studentDash.Code != http.StatusOK {
		t.Fatalf("student dashboard: %d %s", studentDash.Code, studentDash.Body.String())
	}
	body := decodeJSON(t, studentDash)
	if body["role"] != "siswa" || body["max_borrow"].(float64) != 3 {
		t.Errorf("student dashboard wrong: %s", studentDash.Body.String())
	}
}

// itoa formats an int64 for use in URL paths.
func itoa(n int64) string {
	return strconv.FormatInt(n, 10)
}
