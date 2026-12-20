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
		handleServiceError(w, err, "gagal mencari buku di Open Library")
		return
	}

	response.Success(w, http.StatusOK, "daftar buku dari Open Library berhasil diambil", result)
}

func (h *OpenLibraryHandler) GetByISBN(w http.ResponseWriter, r *http.Request) {
	isbn := chi.URLParam(r, "isbn")

	detail, err := h.openLibraryService.GetBookByISBN(r.Context(), isbn)
	if err != nil {
		handleServiceError(w, err, "gagal mengambil detail buku dari Open Library")
		return
	}

	response.Success(w, http.StatusOK, "detail buku dari Open Library berhasil diambil", detail)
}

func (h *OpenLibraryHandler) ImportByISBN(w http.ResponseWriter, r *http.Request) {
	isbn := chi.URLParam(r, "isbn")

	var req dto.ImportBookRequest
	if r.Body != nil && r.ContentLength != 0 {
		if err := response.DecodeJSON(r, &req); err != nil {
			response.Error(w, http.StatusBadRequest, "payload permintaan tidak valid")
			return
		}
		if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
			response.ValidationError(w, fieldErrs)
			return
		}
	}

	book, err := h.openLibraryService.ImportBookByISBN(r.Context(), isbn, req.Stock)
	if err != nil {
		handleServiceError(w, err, "gagal mengimpor buku dari Open Library")
		return
	}

	response.Success(w, http.StatusCreated, "buku berhasil diimpor dari Open Library", book)
}
