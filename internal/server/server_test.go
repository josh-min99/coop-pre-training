package server

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/josh-min99/coop-pre-training/internal/handler"
	"github.com/josh-min99/coop-pre-training/internal/httpx"
	"github.com/josh-min99/coop-pre-training/internal/model"
)

func newDiscardLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestServerRoutes(t *testing.T) {
	srv := New(newDiscardLogger(), nil)

	t.Run("GET /health returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/health", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		var got handler.HealthResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to unmarshal response: %v", err)
		}
		if got.Status != "ok" {
			t.Fatalf("expected status=ok, got %q", got.Status)
		}
	})

	t.Run("POST /health returns 405", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/health", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected status %d, got %d", http.StatusMethodNotAllowed, rec.Code)
		}
	})

	t.Run("GET /unknown returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/unknown", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
		}
	})

	t.Run("GET /openapi.yaml returns OpenAPI spec", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/openapi.yaml", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/yaml") {
			t.Fatalf("expected application/yaml Content-Type, got %q", ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "openapi: 3.0.3") || !strings.Contains(body, "/api/v1/consultations") {
			t.Fatalf("unexpected OpenAPI spec content")
		}
	})

	t.Run("GET /swagger redirects to /swagger/", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/swagger", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusMovedPermanently {
			t.Fatalf("expected status %d, got %d", http.StatusMovedPermanently, rec.Code)
		}
		if loc := rec.Header().Get("Location"); loc != "/swagger/" {
			t.Fatalf("expected redirect to /swagger/, got %q", loc)
		}
	})

	t.Run("GET /swagger/ serves Swagger UI", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/swagger/", nil)
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
		if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
			t.Fatalf("expected text/html Content-Type, got %q", ct)
		}
		body := rec.Body.String()
		if !strings.Contains(body, "SwaggerUIBundle") || !strings.Contains(body, "/openapi.yaml") {
			t.Fatalf("unexpected Swagger UI HTML content")
		}
	})
}

func TestConsultationEndToEnd(t *testing.T) {
	srv := New(newDiscardLogger(), nil)

	t.Run("missing X-Company-ID returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/consultations",
			strings.NewReader(`{"customer_id":"cust-1"}`))
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d: %s", rec.Code, rec.Body.String())
		}
		var got httpx.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to unmarshal error response: %v", err)
		}
		if got.Error.Code != "MISSING_COMPANY_ID" {
			t.Fatalf("expected MISSING_COMPANY_ID, got %q", got.Error.Code)
		}
	})

	t.Run("invalid X-Company-ID returns 400", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/consultations",
			strings.NewReader(`{"customer_id":"cust-1"}`))
		req.Header.Set(httpx.HeaderCompanyID, "abc")
		rec := httptest.NewRecorder()

		srv.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected status 400, got %d: %s", rec.Code, rec.Body.String())
		}
		var got httpx.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to unmarshal error response: %v", err)
		}
		if got.Error.Code != "INVALID_COMPANY_ID" {
			t.Fatalf("expected INVALID_COMPANY_ID, got %q", got.Error.Code)
		}
	})

	t.Run("create, fetch same tenant, isolate cross tenant", func(t *testing.T) {
		createReq := httptest.NewRequest(http.MethodPost, "/api/v1/consultations",
			strings.NewReader(`{"customer_id":"cust-1001","initial_message":"결제 영수증 문의"}`))
		createReq.Header.Set(httpx.HeaderCompanyID, "1")
		createRec := httptest.NewRecorder()

		srv.ServeHTTP(createRec, createReq)

		if createRec.Code != http.StatusCreated {
			t.Fatalf("expected status 201, got %d: %s", createRec.Code, createRec.Body.String())
		}
		var created model.Consultation
		if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
			t.Fatalf("failed to unmarshal created consultation: %v", err)
		}
		if created.ID != 1 {
			t.Fatalf("expected created ID 1, got %d", created.ID)
		}

		getReq := httptest.NewRequest(http.MethodGet, "/api/v1/consultations/1", nil)
		getReq.Header.Set(httpx.HeaderCompanyID, "1")
		getRec := httptest.NewRecorder()
		srv.ServeHTTP(getRec, getReq)
		if getRec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d: %s", getRec.Code, getRec.Body.String())
		}

		crossReq := httptest.NewRequest(http.MethodGet, "/api/v1/consultations/1", nil)
		crossReq.Header.Set(httpx.HeaderCompanyID, "2")
		crossRec := httptest.NewRecorder()
		srv.ServeHTTP(crossRec, crossReq)
		if crossRec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d: %s", crossRec.Code, crossRec.Body.String())
		}
		var gotErr httpx.ErrorResponse
		if err := json.Unmarshal(crossRec.Body.Bytes(), &gotErr); err != nil {
			t.Fatalf("failed to unmarshal error response: %v", err)
		}
		if gotErr.Error.Code != "CONSULTATION_NOT_FOUND" {
			t.Fatalf("expected CONSULTATION_NOT_FOUND, got %q", gotErr.Error.Code)
		}
	})
}

func TestRecoverMiddleware(t *testing.T) {
	panicHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		panic("boom")
	})

	wrapped := recoverMiddleware(newDiscardLogger(), panicHandler)
	req := httptest.NewRequest(http.MethodGet, "/panic", nil)
	rec := httptest.NewRecorder()

	wrapped.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}

	var got httpx.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal error response: %v", err)
	}
	if got.Error.Code != "INTERNAL_ERROR" || got.Error.Message != "internal server error" {
		t.Fatalf("unexpected error response: %+v", got)
	}
}
