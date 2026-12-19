package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"library-api/pkg/response"
)

func TestSuccessAndErrorResponses(t *testing.T) {
	// Success
	rec := httptest.NewRecorder()
	response.Success(rec, http.StatusCreated, "data created", map[string]int{"id": 1})

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201, got %d", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.Contains(ct, "application/json") {
		t.Fatalf("expected application/json Content-Type, got %q", ct)
	}

	var env response.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal success envelope: %v", err)
	}
	if !env.Success || env.Message != "data created" || env.Data == nil {
		t.Fatalf("unexpected success envelope: %+v", env)
	}

	// Error
	rec = httptest.NewRecorder()
	response.Error(rec, http.StatusBadRequest, "bad input")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	env = response.Envelope{}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal error envelope: %v", err)
	}
	if env.Success || env.Message != "bad input" {
		t.Fatalf("unexpected error envelope: %+v", env)
	}

	// ValidationError
	rec = httptest.NewRecorder()
	response.ValidationError(rec, map[string]string{"nama": "wajib diisi"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected status 422, got %d", rec.Code)
	}
	env = response.Envelope{}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal validation envelope: %v", err)
	}
	if env.Success || env.Message != "validation failed" || env.Error == nil {
		t.Fatalf("unexpected validation envelope: %+v", env)
	}
}

func TestDecodeJSON(t *testing.T) {
	type samplePayload struct {
		Nama string `json:"nama"`
	}

	// Valid single JSON object
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"nama":"Budi"}`))
	var dst samplePayload
	if err := response.DecodeJSON(req, &dst); err != nil {
		t.Fatalf("expected valid JSON decode, got error: %v", err)
	}
	if dst.Nama != "Budi" {
		t.Fatalf("expected Nama=Budi, got %q", dst.Nama)
	}

	// Nil body
	reqNil := &http.Request{Body: nil}
	if err := response.DecodeJSON(reqNil, &dst); err == nil {
		t.Fatal("expected error for nil body")
	}

	// Unknown field rejected
	reqUnknown := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"nama":"Budi","extra":123}`))
	if err := response.DecodeJSON(reqUnknown, &dst); err == nil {
		t.Fatal("expected error for unknown JSON field")
	}

	// Multiple JSON objects rejected
	reqMulti := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"nama":"A"}{"nama":"B"}`))
	if err := response.DecodeJSON(reqMulti, &dst); err == nil {
		t.Fatal("expected error for trailing JSON object")
	}
}
