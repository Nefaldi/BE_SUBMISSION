package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"library-api/internal/handler"
	"library-api/pkg/response"
)

func TestHealthHandlerCheck(t *testing.T) {
	// 1. Without DB pinger -> 200 OK
	hNoDB := handler.NewHealthHandler()
	rec := httptest.NewRecorder()
	hNoDB.Check(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 without DB pinger, got %d", rec.Code)
	}

	// 2. With healthy DB pinger -> 200 OK + database=ok
	hHealthy := handler.NewHealthHandler(func(_ context.Context) error {
		return nil
	})
	rec = httptest.NewRecorder()
	hHealthy.Check(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 when DB is healthy, got %d", rec.Code)
	}

	var env response.Envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	data, _ := env.Data.(map[string]any)
	if !env.Success || data["database"] != "ok" {
		t.Fatalf("expected database=ok, got %+v", env)
	}

	// 3. With failing DB pinger -> 503 Service Unavailable + database=down
	hDown := handler.NewHealthHandler(func(_ context.Context) error {
		return errors.New("connection refused")
	})
	rec = httptest.NewRecorder()
	hDown.Check(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 when DB is down, got %d", rec.Code)
	}

	env = response.Envelope{}
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("unmarshal error response: %v", err)
	}
	data, _ = env.Data.(map[string]any)
	if env.Success || data["database"] != "down" || data["status"] != "degraded" {
		t.Fatalf("expected degraded response, got %+v", env)
	}
}
