package handler

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"library-api/internal/dto"
	"library-api/internal/service"
	"library-api/pkg/response"

	"github.com/go-chi/chi/v5"
)

type CrossrefHandler struct {
	crossrefService service.CrossrefService
}

func NewCrossrefHandler(crossrefService service.CrossrefService) *CrossrefHandler {
	return &CrossrefHandler{crossrefService: crossrefService}
}

func (h *CrossrefHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	query := q.Get("q")
	workType := q.Get("tipe")
	limit, _ := strconv.Atoi(q.Get("limit"))
	page, _ := strconv.Atoi(q.Get("page"))

	result, err := h.crossrefService.SearchWorks(r.Context(), query, workType, limit, page)
	if err != nil {
		handleServiceError(w, err, "gagal mencari karya di Crossref")
		return
	}

	response.Success(w, http.StatusOK, "daftar karya dari Crossref berhasil diambil", result)
}

func (h *CrossrefHandler) GetByDOI(w http.ResponseWriter, r *http.Request) {
	doi := extractDOIParam(r)

	detail, err := h.crossrefService.GetWorkByDOI(r.Context(), doi)
	if err != nil {
		handleServiceError(w, err, "gagal mengambil detail karya dari Crossref")
		return
	}

	response.Success(w, http.StatusOK, "detail karya dari Crossref berhasil diambil", detail)
}

func (h *CrossrefHandler) ImportByDOI(w http.ResponseWriter, r *http.Request) {
	doi := extractDOIParam(r)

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

	book, err := h.crossrefService.ImportWorkByDOI(r.Context(), doi, req.Stock)
	if err != nil {
		handleServiceError(w, err, "gagal mengimpor karya dari Crossref")
		return
	}

	response.Success(w, http.StatusCreated, "karya berhasil diimpor dari Crossref", book)
}

func extractDOIParam(r *http.Request) string {
	raw := strings.TrimSpace(chi.URLParam(r, "*"))
	if unescaped, err := url.PathUnescape(raw); err == nil {
		raw = unescaped
	}
	return strings.TrimPrefix(raw, "/")
}
