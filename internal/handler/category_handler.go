package handler

import (
	"net/http"

	"library-api/internal/dto"
	"library-api/internal/service"
	"library-api/pkg/response"
)

type CategoryHandler struct {
	categoryService service.CategoryService
}

func NewCategoryHandler(categoryService service.CategoryService) *CategoryHandler {
	return &CategoryHandler{categoryService: categoryService}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	categories, err := h.categoryService.List(r.Context())
	if err != nil {
		handleServiceError(w, err, "failed to retrieve categories")
		return
	}

	response.Success(w, http.StatusOK, "categories retrieved", categories)
}

func (h *CategoryHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	category, err := h.categoryService.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err, "failed to retrieve category")
		return
	}

	response.Success(w, http.StatusOK, "category retrieved", category)
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.CategoryRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	category, err := h.categoryService.Create(r.Context(), req)
	if err != nil {
		handleServiceError(w, err, "failed to create category")
		return
	}

	response.Success(w, http.StatusCreated, "category created successfully", category)
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var req dto.CategoryRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	category, err := h.categoryService.Update(r.Context(), id, req)
	if err != nil {
		handleServiceError(w, err, "failed to update category")
		return
	}

	response.Success(w, http.StatusOK, "category updated successfully", category)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.categoryService.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err, "failed to delete category")
		return
	}

	response.Success(w, http.StatusOK, "category deleted successfully", nil)
}
