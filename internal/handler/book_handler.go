package handler

import (
	"net/http"
	"strconv"

	"library-api/internal/dto"
	"library-api/internal/repository"
	"library-api/internal/service"
	"library-api/pkg/response"
)

type BookHandler struct {
	bookService service.BookService
}

func NewBookHandler(bookService service.BookService) *BookHandler {
	return &BookHandler{bookService: bookService}
}

func (h *BookHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := repository.BookFilter{
		Search: q.Get("search"),
	}

	if rawAuthor := q.Get("author_id"); rawAuthor != "" {
		parsed, err := strconv.ParseUint(rawAuthor, 10, 64)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "invalid author_id query parameter")
			return
		}
		filter.AuthorID = uint(parsed)
	}

	if rawCategory := q.Get("category_id"); rawCategory != "" {
		parsed, err := strconv.ParseUint(rawCategory, 10, 64)
		if err != nil {
			response.Error(w, http.StatusBadRequest, "invalid category_id query parameter")
			return
		}
		filter.CategoryID = uint(parsed)
	}

	books, err := h.bookService.List(r.Context(), filter)
	if err != nil {
		handleServiceError(w, err, "failed to retrieve books")
		return
	}

	response.Success(w, http.StatusOK, "books retrieved", books)
}

func (h *BookHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	book, err := h.bookService.GetByID(r.Context(), id)
	if err != nil {
		handleServiceError(w, err, "failed to retrieve book")
		return
	}

	response.Success(w, http.StatusOK, "book retrieved", book)
}

func (h *BookHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req dto.BookRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	book, err := h.bookService.Create(r.Context(), req)
	if err != nil {
		handleServiceError(w, err, "failed to create book")
		return
	}

	response.Success(w, http.StatusCreated, "book created successfully", book)
}

func (h *BookHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	var req dto.BookRequest
	if err := response.DecodeJSON(r, &req); err != nil {
		response.Error(w, http.StatusBadRequest, "invalid request payload")
		return
	}

	if fieldErrs := req.Validate(); len(fieldErrs) > 0 {
		response.ValidationError(w, fieldErrs)
		return
	}

	book, err := h.bookService.Update(r.Context(), id, req)
	if err != nil {
		handleServiceError(w, err, "failed to update book")
		return
	}

	response.Success(w, http.StatusOK, "book updated successfully", book)
}

func (h *BookHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseUintParam(r, "id")
	if err != nil {
		response.Error(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := h.bookService.Delete(r.Context(), id); err != nil {
		handleServiceError(w, err, "failed to delete book")
		return
	}

	response.Success(w, http.StatusOK, "book deleted successfully", nil)
}
