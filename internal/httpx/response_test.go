package httpx_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/josh-min99/coop-pre-training/internal/httpx"
)

func TestWriteJSON(t *testing.T) {
	rec := httptest.NewRecorder()
	payload := map[string]string{"status": "ok"}

	httpx.WriteJSON(rec, http.StatusCreated, payload)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("expected Content-Type application/json; charset=utf-8, got %q", ct)
	}

	var got map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal response: %v", err)
	}
	if got["status"] != "ok" {
		t.Fatalf("expected status=ok, got %q", got["status"])
	}
}

func TestWriteJSONEncodeFailure(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteJSON(rec, http.StatusOK, make(chan int))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected status %d, got %d", http.StatusInternalServerError, rec.Code)
	}
	var got httpx.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal fallback error response: %v", err)
	}
	if got.Error.Code != "INTERNAL_ERROR" {
		t.Fatalf("expected code INTERNAL_ERROR, got %q", got.Error.Code)
	}
}

func TestWriteError(t *testing.T) {
	rec := httptest.NewRecorder()

	httpx.WriteError(rec, http.StatusBadRequest, "INVALID_REQUEST", "customer_id is required")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Fatalf("expected Content-Type application/json; charset=utf-8, got %q", ct)
	}

	var got httpx.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("failed to unmarshal error response: %v", err)
	}
	if got.Error.Code != "INVALID_REQUEST" || got.Error.Message != "customer_id is required" {
		t.Fatalf("unexpected error response: %+v", got)
	}
}

func TestDecodeJSON(t *testing.T) {
	type sample struct {
		Name string `json:"name"`
	}

	t.Run("valid json", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"alice"}`))
		rec := httptest.NewRecorder()
		var dst sample

		if err := httpx.DecodeJSON(rec, req, &dst); err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if dst.Name != "alice" {
			t.Fatalf("expected name=alice, got %q", dst.Name)
		}
	})

	t.Run("malformed json", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":`))
		rec := httptest.NewRecorder()
		var dst sample

		if err := httpx.DecodeJSON(rec, req, &dst); err == nil {
			t.Fatal("expected error for malformed json, got nil")
		}
	})

	t.Run("unknown field", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"alice","extra":true}`))
		rec := httptest.NewRecorder()
		var dst sample

		if err := httpx.DecodeJSON(rec, req, &dst); err == nil {
			t.Fatal("expected error for unknown field, got nil")
		}
	})

	t.Run("trailing json value", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"alice"}{"name":"bob"}`))
		rec := httptest.NewRecorder()
		var dst sample

		if err := httpx.DecodeJSON(rec, req, &dst); err == nil {
			t.Fatal("expected error for trailing json value, got nil")
		}
	})
}
