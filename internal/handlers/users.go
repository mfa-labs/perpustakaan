package handlers

import (
	"net/http"
	"strings"

	"perpus/internal/auth"
	"perpus/internal/httpx"
	"perpus/internal/models"
	"perpus/internal/store"
)

// ListUsers returns a paginated, searchable list of users.
func (h *Handler) ListUsers(w http.ResponseWriter, r *http.Request) {
	page, perPage, offset := httpx.Pagination(r, 15, 100)
	filter := store.UserFilter{
		Search: httpx.Query(r, "search"),
		Role:   normalizeRole(httpx.Query(r, "role")),
		Limit:  perPage,
		Offset: offset,
	}

	users, total, err := h.store(r).ListUsers(r.Context(), filter)
	if err != nil {
		h.internalError(w)
		return
	}
	if users == nil {
		users = []models.User{}
	}
	httpx.JSON(w, http.StatusOK, httpx.List{Data: users, Meta: httpx.NewMeta(page, perPage, total)})
}

type userRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	NISN     string `json:"nisn"`
	Role     string `json:"role"`
	Password string `json:"password"`
}

// CreateUser creates a new user account.
func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	var req userRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.NISN = strings.TrimSpace(req.NISN)
	req.Role = normalizeRole(req.Role)
	if req.Role == "" {
		req.Role = models.RoleSiswa
	}

	validator := httpx.NewValidator()
	validator.Required("name", req.Name)
	validator.MaxLen("name", req.Name, 255)
	validator.Required("email", req.Email)
	validator.Email("email", req.Email)
	validator.MaxLen("email", req.Email, 255)
	validator.MaxLen("nisn", req.NISN, 20)
	validator.In("role", req.Role, models.RoleAdmin, models.RolePustakawan, models.RoleSiswa)
	validator.Required("password", req.Password)
	validator.MinLen("password", req.Password, 6)

	if req.Email != "" {
		if exists, err := h.store(r).EmailExists(r.Context(), req.Email, 0); err != nil {
			h.internalError(w)
			return
		} else if exists {
			validator.Add("email", "Email sudah terdaftar.")
		}
	}
	if req.NISN != "" {
		if exists, err := h.store(r).NISNExists(r.Context(), req.NISN, 0); err != nil {
			h.internalError(w)
			return
		} else if exists {
			validator.Add("nisn", "NISN sudah terdaftar.")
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
		NISN:         strPtr(req.NISN),
		Name:         req.Name,
		Email:        req.Email,
		Role:         req.Role,
		PasswordHash: hash,
	})
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusCreated, user)
}

// UpdateUser updates an existing user, optionally changing the password.
func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := httpx.PathInt(r, "id")
	if !ok {
		httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan.")
		return
	}
	if _, err := h.store(r).UserByID(r.Context(), id); err != nil {
		if isNotFound(err) {
			httpx.Error(w, http.StatusNotFound, "Data tidak ditemukan.")
			return
		}
		h.internalError(w)
		return
	}

	var req userRequest
	if !h.decodeJSON(w, r, &req) {
		return
	}
	req.Name = strings.TrimSpace(req.Name)
	req.Email = strings.TrimSpace(req.Email)
	req.NISN = strings.TrimSpace(req.NISN)
	req.Role = normalizeRole(req.Role)
	if req.Role == "" {
		req.Role = models.RoleSiswa
	}

	validator := httpx.NewValidator()
	validator.Required("name", req.Name)
	validator.MaxLen("name", req.Name, 255)
	validator.Required("email", req.Email)
	validator.Email("email", req.Email)
	validator.MaxLen("email", req.Email, 255)
	validator.MaxLen("nisn", req.NISN, 20)
	validator.In("role", req.Role, models.RoleAdmin, models.RolePustakawan, models.RoleSiswa)
	if req.Password != "" {
		validator.MinLen("password", req.Password, 6)
	}

	if req.Email != "" {
		if exists, err := h.store(r).EmailExists(r.Context(), req.Email, id); err != nil {
			h.internalError(w)
			return
		} else if exists {
			validator.Add("email", "Email sudah terdaftar.")
		}
	}
	if req.NISN != "" {
		if exists, err := h.store(r).NISNExists(r.Context(), req.NISN, id); err != nil {
			h.internalError(w)
			return
		} else if exists {
			validator.Add("nisn", "NISN sudah terdaftar.")
		}
	}
	if !validator.OK() {
		httpx.Validation(w, validator.Errors())
		return
	}

	params := store.UpdateUserParams{
		NISN:  strPtr(req.NISN),
		Name:  req.Name,
		Email: req.Email,
		Role:  req.Role,
	}
	if req.Password != "" {
		hash, err := auth.HashPassword(req.Password, h.cfg.BcryptCost)
		if err != nil {
			h.internalError(w)
			return
		}
		params.PasswordHash = &hash
	}

	user, err := h.store(r).UpdateUser(r.Context(), id, params)
	if err != nil {
		h.internalError(w)
		return
	}
	httpx.JSON(w, http.StatusOK, user)
}
