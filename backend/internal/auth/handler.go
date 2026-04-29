package auth

import (
	"encoding/json"
	"errors"
	"net/http"
)

type Handler struct {
	svc *Service
}

func NewHandler(svc *Service) *Handler {
	return &Handler{svc: svc}
}

// Login godoc
// POST /api/v1/auth/login
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		jsonError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if req.AssociationCode == "" || req.Email == "" || req.Password == "" {
		jsonError(w, http.StatusBadRequest, "association_code, email, password are required")
		return
	}

	resp, err := h.svc.Login(r.Context(), req)
	switch {
	case errors.Is(err, ErrInvalidCredentials):
		jsonError(w, http.StatusUnauthorized, "invalid credentials")
	case errors.Is(err, ErrUserInactive):
		jsonError(w, http.StatusForbidden, "account is inactive")
	case err != nil:
		jsonError(w, http.StatusInternalServerError, "login failed")
	default:
		jsonOK(w, resp)
	}
}

// Refresh godoc
// POST /api/v1/auth/refresh
func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	var req RefreshRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		jsonError(w, http.StatusBadRequest, "refresh_token is required")
		return
	}

	tokens, err := h.svc.Refresh(r.Context(), req)
	switch {
	case errors.Is(err, ErrInvalidToken):
		jsonError(w, http.StatusUnauthorized, "invalid or expired refresh token")
	case errors.Is(err, ErrUserInactive):
		jsonError(w, http.StatusForbidden, "account is inactive")
	case err != nil:
		jsonError(w, http.StatusInternalServerError, "token refresh failed")
	default:
		jsonOK(w, tokens)
	}
}

// Logout godoc
// POST /api/v1/auth/logout  (要認証)
func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) {
	claims := ClaimsFromContext(r.Context())
	if err := h.svc.Logout(r.Context(), claims.UserID); err != nil {
		jsonError(w, http.StatusInternalServerError, "logout failed")
		return
	}
	jsonOK(w, map[string]string{"message": "logged out"})
}

// Me godoc
// GET /api/v1/auth/me  (要認証)
func (h *Handler) Me(w http.ResponseWriter, r *http.Request) {
	claims := ClaimsFromContext(r.Context())
	user, err := h.svc.GetMe(r.Context(), claims.UserID)
	switch {
	case errors.Is(err, ErrNotFound):
		jsonError(w, http.StatusNotFound, "user not found")
	case err != nil:
		jsonError(w, http.StatusInternalServerError, "failed to get user")
	default:
		jsonOK(w, user)
	}
}

func jsonOK(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(v)
}

func jsonError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
