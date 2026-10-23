package router_test

import (
	"net/http"
	"testing"
)

func TestLoginByEmailForEachStaffRole(t *testing.T) {
	srv := newServer(t)

	cases := []struct {
		email string
		role  string
	}{
		{"admin@perpus.sch.id", "admin"},
		{"pustakawan@perpus.sch.id", "pustakawan"},
	}
	for _, tc := range cases {
		rec := doJSON(t, srv, http.MethodPost, "/api/auth/login", map[string]any{
			"credentials": tc.email,
			"password":    "password",
		}, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d body %s", tc.email, rec.Code, rec.Body.String())
		}
		body := decodeJSON(t, rec)
		user, _ := body["user"].(map[string]any)
		if user["role"] != tc.role {
			t.Errorf("%s: role = %v, want %s", tc.email, user["role"], tc.role)
		}
		if body["token"] == "" || body["token"] == nil {
			t.Errorf("%s: missing token", tc.email)
		}
	}
}

func TestLoginByNISNForSiswa(t *testing.T) {
	srv := newServer(t)
	rec := doJSON(t, srv, http.MethodPost, "/api/auth/login", map[string]any{
		"credentials": "0081234001",
		"password":    "password",
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	user, _ := body["user"].(map[string]any)
	if user["role"] != "siswa" {
		t.Errorf("role = %v, want siswa", user["role"])
	}
}

func TestLoginWrongPasswordReturnsCredentialsError(t *testing.T) {
	srv := newServer(t)
	rec := doJSON(t, srv, http.MethodPost, "/api/auth/login", map[string]any{
		"credentials": "admin@perpus.sch.id",
		"password":    "wrong",
	}, "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422", rec.Code)
	}
	if !hasError(t, rec, "credentials") {
		t.Error("expected credentials error")
	}
}

func TestLoginRequiresFields(t *testing.T) {
	srv := newServer(t)
	rec := doJSON(t, srv, http.MethodPost, "/api/auth/login", map[string]any{}, "")
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422", rec.Code)
	}
	if !hasError(t, rec, "credentials") || !hasError(t, rec, "password") {
		t.Error("expected both credentials and password errors")
	}
}

func TestRegisterCreatesSiswaAndLogsIn(t *testing.T) {
	srv := newServer(t)
	rec := doJSON(t, srv, http.MethodPost, "/api/auth/register", map[string]any{
		"nisn":                  "0099000001",
		"name":                  "Budi Santoso",
		"email":                 "budi@siswa.sch.id",
		"password":              "rahasia",
		"password_confirmation": "rahasia",
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	body := decodeJSON(t, rec)
	user, _ := body["user"].(map[string]any)
	if user["role"] != "siswa" {
		t.Errorf("role = %v, want siswa", user["role"])
	}
	if body["token"] == nil {
		t.Error("expected a token on registration")
	}
}

func TestRegisterRejectsDuplicateAndMismatch(t *testing.T) {
	srv := newServer(t)

	dup := doJSON(t, srv, http.MethodPost, "/api/auth/register", map[string]any{
		"nisn":                  "0081234001",
		"name":                  "Copy",
		"email":                 "ahmad@siswa.sch.id",
		"password":              "rahasia",
		"password_confirmation": "rahasia",
	}, "")
	if dup.Code != http.StatusUnprocessableEntity || !hasError(t, dup, "nisn") || !hasError(t, dup, "email") {
		t.Errorf("expected duplicate errors, got %d %s", dup.Code, dup.Body.String())
	}

	mismatch := doJSON(t, srv, http.MethodPost, "/api/auth/register", map[string]any{
		"nisn":                  "0099000002",
		"name":                  "X",
		"email":                 "x@siswa.sch.id",
		"password":              "rahasia",
		"password_confirmation": "beda",
	}, "")
	if mismatch.Code != http.StatusUnprocessableEntity || !hasError(t, mismatch, "password") {
		t.Errorf("expected password mismatch error, got %d %s", mismatch.Code, mismatch.Body.String())
	}
}

func TestMeRequiresAuth(t *testing.T) {
	srv := newServer(t)
	rec := doJSON(t, srv, http.MethodGet, "/api/auth/me", nil, "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status %d, want 401", rec.Code)
	}
}

func TestMeReturnsCurrentUser(t *testing.T) {
	srv := newServer(t)
	token := login(t, srv, "admin@perpus.sch.id", "password")
	rec := doJSON(t, srv, http.MethodGet, "/api/auth/me", nil, token)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body %s", rec.Code, rec.Body.String())
	}
	if decodeJSON(t, rec)["email"] != "admin@perpus.sch.id" {
		t.Errorf("unexpected user body: %s", rec.Body.String())
	}
}

func TestUsersRequireStaffRole(t *testing.T) {
	srv := newServer(t)

	if rec := doJSON(t, srv, http.MethodGet, "/api/users", nil, ""); rec.Code != http.StatusUnauthorized {
		t.Errorf("anonymous: status %d, want 401", rec.Code)
	}

	siswaToken := login(t, srv, "0081234001", "password")
	if rec := doJSON(t, srv, http.MethodGet, "/api/users", nil, siswaToken); rec.Code != http.StatusForbidden {
		t.Errorf("siswa: status %d, want 403", rec.Code)
	}

	staffToken := login(t, srv, "pustakawan@perpus.sch.id", "password")
	if rec := doJSON(t, srv, http.MethodGet, "/api/users", nil, staffToken); rec.Code != http.StatusOK {
		t.Errorf("pustakawan: status %d, want 200", rec.Code)
	}
}

func TestLogoutRevokesToken(t *testing.T) {
	srv := newServer(t)
	token := login(t, srv, "admin@perpus.sch.id", "password")

	if rec := doJSON(t, srv, http.MethodPost, "/api/auth/logout", nil, token); rec.Code != http.StatusOK {
		t.Fatalf("logout status %d", rec.Code)
	}
	if rec := doJSON(t, srv, http.MethodGet, "/api/auth/me", nil, token); rec.Code != http.StatusUnauthorized {
		t.Errorf("token still valid after logout: status %d", rec.Code)
	}
}

func TestChangePassword(t *testing.T) {
	srv := newServer(t)
	token := login(t, srv, "admin@perpus.sch.id", "password")

	wrong := doJSON(t, srv, http.MethodPut, "/api/auth/password", map[string]any{
		"current_password":      "nope",
		"password":              "passwordbaru",
		"password_confirmation": "passwordbaru",
	}, token)
	if wrong.Code != http.StatusUnprocessableEntity || !hasError(t, wrong, "current_password") {
		t.Fatalf("expected current_password error, got %d %s", wrong.Code, wrong.Body.String())
	}

	ok := doJSON(t, srv, http.MethodPut, "/api/auth/password", map[string]any{
		"current_password":      "password",
		"password":              "passwordbaru",
		"password_confirmation": "passwordbaru",
	}, token)
	if ok.Code != http.StatusOK {
		t.Fatalf("change status %d body %s", ok.Code, ok.Body.String())
	}

	login(t, srv, "admin@perpus.sch.id", "passwordbaru")

	old := doJSON(t, srv, http.MethodPost, "/api/auth/login", map[string]any{
		"credentials": "admin@perpus.sch.id",
		"password":    "password",
	}, "")
	if old.Code != http.StatusUnprocessableEntity {
		t.Errorf("old password still works: status %d", old.Code)
	}
}

func TestChangePasswordValidatesLength(t *testing.T) {
	srv := newServer(t)
	token := login(t, srv, "admin@perpus.sch.id", "password")
	rec := doJSON(t, srv, http.MethodPut, "/api/auth/password", map[string]any{
		"current_password":      "password",
		"password":              "short",
		"password_confirmation": "short",
	}, token)
	if rec.Code != http.StatusUnprocessableEntity || !hasError(t, rec, "password") {
		t.Errorf("expected password length error, got %d %s", rec.Code, rec.Body.String())
	}
}

func TestUsersCRUD(t *testing.T) {
	srv := newServer(t)
	token := login(t, srv, "admin@perpus.sch.id", "password")

	create := doJSON(t, srv, http.MethodPost, "/api/users", map[string]any{
		"name":     "Petugas Baru",
		"email":    "petugas@perpus.sch.id",
		"nisn":     "",
		"role":     "pustakawan",
		"password": "rahasia",
	}, token)
	if create.Code != http.StatusCreated {
		t.Fatalf("create status %d body %s", create.Code, create.Body.String())
	}
	created := decodeJSON(t, create)
	id := int64(created["id"].(float64))

	list := doJSON(t, srv, http.MethodGet, "/api/users?role=pustakawan", nil, token)
	if list.Code != http.StatusOK {
		t.Fatalf("list status %d", list.Code)
	}
	listBody := decodeJSON(t, list)
	data, _ := listBody["data"].([]any)
	if len(data) != 2 {
		t.Errorf("expected 2 pustakawan, got %d", len(data))
	}

	update := doJSON(t, srv, http.MethodPut, "/api/users/1", map[string]any{
		"name":  "Admin Diubah",
		"email": "admin@perpus.sch.id",
		"role":  "admin",
	}, token)
	if update.Code != http.StatusOK {
		t.Fatalf("update status %d body %s", update.Code, update.Body.String())
	}
	if decodeJSON(t, update)["name"] != "Admin Diubah" {
		t.Errorf("name not updated: %s", update.Body.String())
	}

	missing := doJSON(t, srv, http.MethodPut, "/api/users/99999", map[string]any{
		"name": "X", "email": "x@y.z", "role": "siswa",
	}, token)
	if missing.Code != http.StatusNotFound {
		t.Errorf("expected 404 for missing user, got %d", missing.Code)
	}

	_ = id
}

func TestCreateUserValidatesRoleAndUniqueness(t *testing.T) {
	srv := newServer(t)
	token := login(t, srv, "admin@perpus.sch.id", "password")

	rec := doJSON(t, srv, http.MethodPost, "/api/users", map[string]any{
		"name":     "",
		"email":    "admin@perpus.sch.id",
		"role":     "guru",
		"password": "123",
	}, token)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, want 422", rec.Code)
	}
	for _, field := range []string{"name", "email", "role", "password"} {
		if !hasError(t, rec, field) {
			t.Errorf("expected error for %s", field)
		}
	}
}
