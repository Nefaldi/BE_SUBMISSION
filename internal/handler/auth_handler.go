package handler

import (
	"net/http"

	"library-api/internal/dto"
	"library-api/internal/middleware"
	"library-api/internal/service"
	"library-api/pkg/response"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req dto.RegisterRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "payload permintaan tidak valid")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	result, err := h.authService.Register(r.Context(), req)
	if err != nil {
		handleServiceError(w, err, "gagal mendaftarkan pengguna")
		return
	}

	response.Success(w, http.StatusCreated, "registrasi berhasil", result)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req dto.LoginRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "payload permintaan tidak valid")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	result, err := h.authService.Login(r.Context(), req)
	if err != nil {
		handleServiceError(w, err, "gagal melakukan login")
		return
	}

	response.Success(w, http.StatusOK, "login berhasil", result)
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "tidak terautentikasi")
		return
	}

	user, err := h.authService.GetProfile(r.Context(), claims.UserID)
	if err != nil {
		handleServiceError(w, err, "gagal mengambil profil pengguna")
		return
	}

	response.Success(w, http.StatusOK, "profil pengguna berhasil diambil", user)
}
