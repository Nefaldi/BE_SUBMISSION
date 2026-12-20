package handler

import (
	"net/http"

	"library-api/internal/dto"
	"library-api/internal/middleware"
	"library-api/internal/service"
	"library-api/pkg/response"
)

type BorrowingHandler struct {
	borrowingService service.BorrowingService
}

func NewBorrowingHandler(borrowingService service.BorrowingService) *BorrowingHandler {
	return &BorrowingHandler{borrowingService: borrowingService}
}

func (h *BorrowingHandler) List(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "tidak terautentikasi")
		return
	}

	borrowings, err := h.borrowingService.List(r.Context(), claims.UserID, claims.Role)
	if err != nil {
		handleServiceError(w, err, "gagal mengambil daftar peminjaman")
		return
	}

	response.Success(w, http.StatusOK, "daftar peminjaman berhasil diambil", borrowings)
}

func (h *BorrowingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "tidak terautentikasi")
		return
	}

	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	borrowing, err := h.borrowingService.GetByID(r.Context(), id, claims.UserID, claims.Role)
	if err != nil {
		handleServiceError(w, err, "gagal mengambil detail peminjaman")
		return
	}

	response.Success(w, http.StatusOK, "detail peminjaman berhasil diambil", borrowing)
}

func (h *BorrowingHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "tidak terautentikasi")
		return
	}

	var req dto.CreateBorrowingRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "payload permintaan tidak valid")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	borrowing, err := h.borrowingService.Create(r.Context(), claims.UserID, req)
	if err != nil {
		handleServiceError(w, err, "gagal membuat peminjaman")
		return
	}

	response.Success(w, http.StatusCreated, "buku berhasil dipinjam", borrowing)
}

func (h *BorrowingHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "tidak terautentikasi")
		return
	}

	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var req dto.UpdateBorrowingRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "payload permintaan tidak valid")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	borrowing, err := h.borrowingService.Update(r.Context(), id, claims.UserID, claims.Role, req)
	if err != nil {
		handleServiceError(w, err, "gagal memperbarui peminjaman")
		return
	}

	response.Success(w, http.StatusOK, "peminjaman berhasil diperbarui", borrowing)
}

func (h *BorrowingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "tidak terautentikasi")
		return
	}

	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.borrowingService.Delete(r.Context(), id, claims.UserID, claims.Role); err != nil {
		handleServiceError(w, err, "gagal menghapus peminjaman")
		return
	}

	response.Success(w, http.StatusOK, "peminjaman berhasil dihapus", nil)
}
