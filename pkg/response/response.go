package response

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

type Envelope struct {
	Success bool   `json:"sukses"`
	Message string `json:"pesan,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   any    `json:"kesalahan,omitempty"`
}

func JSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func Success(w http.ResponseWriter, statusCode int, message string, data any) {
	JSON(w, statusCode, Envelope{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Error(w http.ResponseWriter, statusCode int, message string) {
	JSON(w, statusCode, Envelope{
		Success: false,
		Message: message,
	})
}

func ValidationError(w http.ResponseWriter, fieldErrors map[string]string) {
	JSON(w, http.StatusUnprocessableEntity, Envelope{
		Success: false,
		Message: "validation failed",
		Error:   fieldErrors,
	})
}

func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("request body is empty")
	}

	decoder := json.NewDecoder(io.LimitReader(r.Body, 1<<20)) // 1 MB limit
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		return err
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}
