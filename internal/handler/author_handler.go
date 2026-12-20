package handler

import (
	"net/http"

	"library-api/internal/dto"
	"library-api/internal/service"
	"library-api/pkg/response"
)

type AuthorHandler struct {
	authorService service.AuthorService
}

func NewAuthorHandler(authorService service.AuthorService) *AuthorHandler {
	return &AuthorHandler{authorService: authorService}
}

func (h *AuthorHandler) List(w http.ResponseWriter, r *http.Request) {
	authors, err := h.authorService.List(r.Context())
	if err != nil {
		handleServiceError(w, err, "gagal mengambil daftar penulis")
		return
	}

	response.Success(w, http.StatusOK, "daftar penulis berhasil diambil", authors)
}

func (h *AuthorHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	author, err := h.authorService.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err, "gagal mengambil detail penulis")
		return
	}

	response.Success(w, http.StatusOK, "detail penulis berhasil diambil", author)
}

func (h *AuthorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.AuthorRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "payload permintaan tidak valid")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	author, err := h.authorService.Create(r.Context(), req)
	if err != nil {
		handleServiceError(w, err, "gagal membuat penulis")
		return
	}

	response.Success(w, http.StatusCreated, "penulis berhasil ditambahkan", author)
}

func (h *AuthorHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var req dto.AuthorRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "payload permintaan tidak valid")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	author, err := h.authorService.Update(r.Context(), id, req)
	if err != nil {
		handleServiceError(w, err, "gagal memperbarui penulis")
		return
	}

	response.Success(w, http.StatusOK, "penulis berhasil diperbarui", author)
}

func (h *AuthorHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.authorService.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err, "gagal menghapus penulis")
		return
	}

	response.Success(w, http.StatusOK, "penulis berhasil dihapus", nil)
}
