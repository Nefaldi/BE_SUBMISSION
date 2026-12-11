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
		handleServiceError(w, err, "failed to retrieve authors")
		return
	}

	response.Success(w, http.StatusOK, "authors retrieved", authors)
}

func (h *AuthorHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	author, err := h.authorService.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err, "failed to retrieve author")
		return
	}

	response.Success(w, http.StatusOK, "author retrieved", author)
}

func (h *AuthorHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.AuthorRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	author, err := h.authorService.Create(r.Context(), req)
	if err != nil {
		handleServiceError(w, err, "failed to create author")
		return
	}

	response.Success(w, http.StatusCreated, "author created successfully", author)
}

func (h *AuthorHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var req dto.AuthorRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	author, err := h.authorService.Update(r.Context(), id, req)
	if err != nil {
		handleServiceError(w, err, "failed to update author")
		return
	}

	response.Success(w, http.StatusOK, "author updated successfully", author)
}

func (h *AuthorHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.authorService.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err, "failed to delete author")
		return
	}

	response.Success(w, http.StatusOK, "author deleted successfully", nil)
}
