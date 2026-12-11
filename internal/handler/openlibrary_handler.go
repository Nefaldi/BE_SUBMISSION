package handler

import (
	"net/http"
	"strconv"

	"library-api/internal/dto"
	"library-api/internal/service"
	"library-api/pkg/response"

	"github.com/go-chi/chi/v5"
)

type OpenLibraryHandler struct {
	openLibraryService service.OpenLibraryService
}

func NewOpenLibraryHandler(openLibraryService service.OpenLibraryService) *OpenLibraryHandler {
	return &OpenLibraryHandler{openLibraryService: openLibraryService}
}

func (h *OpenLibraryHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))

	result, err := h.openLibraryService.SearchBooks(r.Context(), query, limit, page)
	if err != nil {
		handleServiceError(w, err, "failed to search books in Open Library")
		return
	}

	response.Success(w, http.StatusOK, "books retrieved from Open Library", result)
}

func (h *OpenLibraryHandler) GetByISBN(w http.ResponseWriter, r *http.Request) {
	isbn := chi.URLParam(r, "isbn")

	detail, err := h.openLibraryService.GetBookByISBN(r.Context(), isbn)
	if err != nil {
		handleServiceError(w, err, "failed to fetch book from Open Library")
		return
	}

	response.Success(w, http.StatusOK, "book detail retrieved from Open Library", detail)
}

func (h *OpenLibraryHandler) ImportByISBN(w http.ResponseWriter, r *http.Request) {
	isbn := chi.URLParam(r, "isbn")

	var req dto.ImportBookRequest
	if r.Body != nil && r.ContentLength != 0 {
		if err := response.DecodeJSON(r, &req); err != nil {
			response.Error(w, http.StatusBadRequest, "invalid request payload")
			return
		}
		if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
			response.ValidationError(w, fieldErrs)
			return
		}
	}

	book, err := h.openLibraryService.ImportBookByISBN(r.Context(), isbn, req.Stock)
	if err != nil {
		handleServiceError(w, err, "failed to import book from Open Library")
		return
	}

	response.Success(w, http.StatusCreated, "book imported from Open Library successfully", book)
}
