package handlers

import (
	"net/http"
	"strings"

	"perpus/internal/auth"
	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
	"perpus/internal/timeutil"
)

type loginRequest struct {
	Credentials string `json:"credentials"`
	Password    string `json:"password"`
	Remember    bool   `json:"remember"`
}

// Login authenticates a user by email or NISN and issues a bearer token.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}

	validator := httpx.NewValidator()
	validator.Required("credentials", req.Credentials)
	validator.Required("password", req.Password)
	if !validator.OK() {
		httpx.Validation(w, validator.Errors())
		return
	}

	user, err := h.userByLogin(r, req.Credentials)
	if err != nil {
		if !isNotFound(err) {
			h.internalError(w)
			return
		}
		credentialsMismatch(w)
		return
	}
	if !auth.VerifyPassword(user.Password, req.Password) {
		credentialsMismatch(w)
		return
	}

	token, err := h.issueToken(r, user, req.Remember)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, map[string]any{"token": token, "user": user})
}

func credentialsMismatch(w http.ResponseWriter) {
	httpx.Validation(w, map[string][]string{
		"credentials": {"Kredensial ini tidak cocok dengan data kami."},
	})
}

func (h *Handler) userByLogin(r *http.Request, credentials string) (*models.User, error) {
	if httpx.LooksLikeEmail(credentials) {
		return h.store(r).UserByEmail(r.Context(), credentials)
	}
	return h.store(r).UserByNISN(r.Context(), credentials)
}

func (h *Handler) issueToken(r *http.Request, user *models.User, remember bool) (string, error) {
	plain, hash, err := auth.NewToken()
	if err != nil {
		return "", err
	}
	ttl := h.cfg.TokenLifetime(remember)
	expires := timeutil.Now().Add(ttl)
	if err := h.store(r).CreateToken(r.Context(), user.ID, hash, remember, timeutil.FormatTime(expires)); err != nil {
		return "", err
	}
	return plain, nil
}

type registerRequest struct {
	NISN                 string `json:"nisn"`
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// Register creates a siswa account and logs the user in.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	req.NISN = strings.TrimSpace(req.NISN)
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)

	validator := httpx.NewValidator()
	validator.Required("nisn", req.NISN)
	validator.MaxLen("nisn", req.NISN, 20)
	validator.Required("name", req.Name)
	validator.MaxLen("name", req.Name, 255)
	validator.Required("email", req.Email)
	validator.Email("email", req.Email)
	validator.Required("password", req.Password)
	validator.MinLen("password", req.Password, 6)
	validator.Match("password", req.Password, req.PasswordConfirmation, "password")

	if req.NISN != "" {
		exists, err := h.store(r).NISNExists(r.Context(), req.NISN, 0)
		if err != nil {
			h.internalError(w)
			return
		}
		if exists {
			validator.Add("nisn", "NISN sudah terdaftar.")
		}
	}
	if req.Email != "" {
		exists, err := h.store(r).EmailExists(r.Context(), req.Email, 0)
		if err != nil {
			h.internalError(w)
			return
		}
		if exists {
			validator.Add("email", "Email sudah terdaftar.")
		}
	}
	if !validator.OK() {
		httpx.Validation(w, validator.Errors())
		return
	}

	hash, err := auth.HashPassword(req.Password, h.cfg.BcryptCost)
	if err != nil {
		h.internalError(w)
		return
	}
	user, err := h.store(r).CreateUser(r.Context(), store.CreateUserParams{
		NISN:         &req.NISN,
		Name:         req.Name,
		Email:        req.Email,
		Role:         models.RoleSiswa,
		PasswordHash: hash,
	})
	if err != nil {
		h.internalError(w)
		return
	}

	token, err := h.issueToken(r, user, false)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, map[string]any{"token": token, "user": user})
}

// Logout revokes the token used for the current request.
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	if token := auth.BearerToken(r); token != "" {
		if err := h.store(r).DeleteToken(r.Context(), auth.HashToken(token)); err != nil {
			h.internalError(w)
			return
		}
	}
	httpx.JSON(w, http.StatusOK, httpx.Message{Message: "Berhasil keluar."})
}

// Me returns the authenticated user.
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
		return
	}
	httpx.JSON(w, http.StatusOK, user)
}

type changePasswordRequest struct {
	CurrentPassword      string `json:"current_password"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
}

// ChangePassword updates the authenticated user's password.
func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	user, ok := h.currentUser(r)
	if !ok {
		httpx.Error(w, http.StatusUnauthorized, "Unauthenticated.")
		return
	}

	var req changePasswordRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}

	validator := httpx.NewValidator()
	validator.Required("current_password", req.CurrentPassword)
	validator.Required("password", req.Password)
	validator.MinLen("password", req.Password, 8)
	validator.Match("password", req.Password, req.PasswordConfirmation, "password")
	if !validator.OK() {
		httpx.Validation(w, validator.Errors())
		return
	}

	if !auth.VerifyPassword(user.Password, req.CurrentPassword) {
		httpx.Validation(w, map[string][]string{"current_password": {"Password lama salah."}})
		return
	}

	hash, err := auth.HashPassword(req.Password, h.cfg.BcryptCost)
	if err != nil {
		h.internalError(w)
		return
	}
	if err := h.store(r).UpdateUserPassword(r.Context(), user.ID, hash); err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.Message{Message: "Password berhasil diganti."})
}
