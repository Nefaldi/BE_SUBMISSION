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
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	borrowings, err := h.borrowingService.List(r.Context(), claims.UserID, claims.Role)
	if err != nil {
		handleServiceError(w, err, "failed to retrieve borrowings")
		return
	}

	response.Success(w, http.StatusOK, "borrowings retrieved", borrowings)
}

func (h *BorrowingHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	borrowing, err := h.borrowingService.GetByID(r.Context(), id, claims.UserID, claims.Role)
	if err != nil {
		handleServiceError(w, err, "failed to retrieve borrowing")
		return
	}

	response.Success(w, http.StatusOK, "borrowing retrieved", borrowing)
}

func (h *BorrowingHandler) Create(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	var req dto.CreateBorrowingRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	borrowing, err := h.borrowingService.Create(r.Context(), claims.UserID, req)
	if err != nil {
		handleServiceError(w, err, "failed to create borrowing")
		return
	}

	response.Success(w, http.StatusCreated, "book borrowed successfully", borrowing)
}

func (h *BorrowingHandler) Update(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var req dto.UpdateBorrowingRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	borrowing, err := h.borrowingService.Update(r.Context(), id, claims.UserID, claims.Role, req)
	if err != nil {
		handleServiceError(w, err, "failed to update borrowing")
		return
	}

	response.Success(w, http.StatusOK, "borrowing updated successfully", borrowing)
}

func (h *BorrowingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	claims, ok := middleware.UserFromContext(r.Context())
	if !ok {
		response.Error(w, http.StatusUnauthorized, "unauthorized")
		return
	}

	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.borrowingService.Delete(r.Context(), id, claims.UserID, claims.Role); err != nil {
		handleServiceError(w, err, "failed to delete borrowing")
		return
	}

	response.Success(w, http.StatusOK, "borrowing deleted successfully", nil)
}
