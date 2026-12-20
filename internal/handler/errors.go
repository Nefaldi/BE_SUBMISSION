package handler

import (
	"errors"
	"net/http"

	"library-api/internal/service"
	"library-api/pkg/response"
)

func handleServiceError(w http.ResponseWriter, err error, fallbackMsg string) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		response.Error(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, service.ErrInvalidCredentials):
		response.Error(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, service.ErrForbidden):
		response.Error(w, http.StatusForbidden, err.Error())
	case errors.Is(err, service.ErrNotFound):
		response.Error(w, http.StatusNotFound, err.Error())
	case errors.Is(err, service.ErrEmailAlreadyExists),
		errors.Is(err, service.ErrConflict),
		errors.Is(err, service.ErrOutOfStock):
		response.Error(w, http.StatusConflict, err.Error())
	case errors.Is(err, service.ErrExternalAPI):
		response.Error(w, http.StatusBadGateway, "layanan eksternal tidak tersedia")
	default:
		response.Error(w, http.StatusInternalServerError, fallbackMsg)
	}
}
