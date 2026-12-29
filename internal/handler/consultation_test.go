package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/josh-min99/coop-pre-training/internal/handler"
	"github.com/josh-min99/coop-pre-training/internal/httpx"
	"github.com/josh-min99/coop-pre-training/internal/model"
	"github.com/josh-min99/coop-pre-training/internal/store"
)

func TestConsultationCreate(t *testing.T) {
	t.Run("with initial_message", func(t *testing.T) {
		h := handler.NewConsultationHandler(store.NewMemoryConsultationStore())
		req := httptest.NewRequest(http.MethodPost, "/api/v1/consultations",
			strings.NewReader(`{"customer_id":"cust-1001","initial_message":"  결제 영수증 문의  "}`))
		req.Header.Set(httpx.HeaderCompanyID, "1")
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
		}
		if loc := rec.Header().Get("Location"); loc != "/api/v1/consultations/1" {
			t.Fatalf("expected Location /api/v1/consultations/1, got %q", loc)
		}

		var raw map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("failed to unmarshal raw json: %v", err)
		}
		agentVal, exists := raw["agent_id"]
		if !exists || agentVal != nil {
			t.Fatalf("expected explicit agent_id: null, got exists=%v val=%v", exists, agentVal)
		}

		var got model.Consultation
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to unmarshal consultation: %v", err)
		}
		if got.ID != 1 || got.CompanyID != 1 || got.CustomerID != "cust-1001" || got.Status != model.StatusWaiting {
			t.Fatalf("unexpected consultation fields: %+v", got)
		}
		if got.InitialMessage == nil || *got.InitialMessage != "결제 영수증 문의" {
			t.Fatalf("expected trimmed initial_message, got %v", got.InitialMessage)
		}
	})

	t.Run("without initial_message", func(t *testing.T) {
		h := handler.NewConsultationHandler(store.NewMemoryConsultationStore())
		req := httptest.NewRequest(http.MethodPost, "/api/v1/consultations",
			strings.NewReader(`{"customer_id":"cust-1002"}`))
		req = req.WithContext(httpx.WithCompanyID(req.Context(), 5))
		rec := httptest.NewRecorder()

		h.Create(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected status 201, got %d: %s", rec.Code, rec.Body.String())
		}

		var raw map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
			t.Fatalf("failed to unmarshal raw json: %v", err)
		}
		if _, exists := raw["initial_message"]; exists {
			t.Fatalf("expected initial_message to be omitted, got %v", raw["initial_message"])
		}
	})

	t.Run("validation errors", func(t *testing.T) {
		tests := []struct {
			name     string
			company  string
			body     string
			wantCode string
		}{
			{
				name:     "missing company header",
				body:     `{"customer_id":"cust-1"}`,
				wantCode: "MISSING_COMPANY_ID",
			},
			{
				name:     "missing customer_id",
				company:  "1",
				body:     `{}`,
				wantCode: "INVALID_REQUEST",
			},
			{
				name:     "blank customer_id",
				company:  "1",
				body:     `{"customer_id":"   "}`,
				wantCode: "INVALID_REQUEST",
			},
			{
				name:     "customer_id exceeds 100 runes",
				company:  "1",
				body:     `{"customer_id":"` + strings.Repeat("가", 101) + `"}`,
				wantCode: "INVALID_REQUEST",
			},
			{
				name:     "blank initial_message",
				company:  "1",
				body:     `{"customer_id":"cust-1","initial_message":"   "}`,
				wantCode: "INVALID_REQUEST",
			},
			{
				name:     "initial_message exceeds 2000 runes",
				company:  "1",
				body:     `{"customer_id":"cust-1","initial_message":"` + strings.Repeat("나", 2001) + `"}`,
				wantCode: "INVALID_REQUEST",
			},
			{
				name:     "malformed json",
				company:  "1",
				body:     `{"customer_id":`,
				wantCode: "INVALID_JSON",
			},
			{
				name:     "unknown json field",
				company:  "1",
				body:     `{"customer_id":"cust-1","extra":"nope"}`,
				wantCode: "INVALID_JSON",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				h := handler.NewConsultationHandler(store.NewMemoryConsultationStore())
				req := httptest.NewRequest(http.MethodPost, "/api/v1/consultations", strings.NewReader(tc.body))
				if tc.company != "" {
					req.Header.Set(httpx.HeaderCompanyID, tc.company)
				}
				rec := httptest.NewRecorder()

				h.Create(rec, req)

				if rec.Code != http.StatusBadRequest {
					t.Fatalf("expected status 400, got %d: %s", rec.Code, rec.Body.String())
				}
				var got httpx.ErrorResponse
				if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
					t.Fatalf("failed to unmarshal error response: %v", err)
				}
				if got.Error.Code != tc.wantCode {
					t.Fatalf("expected error code %q, got %q", tc.wantCode, got.Error.Code)
				}
			})
		}
	})
}

func TestConsultationGetByID(t *testing.T) {
	s := store.NewMemoryConsultationStore()
	h := handler.NewConsultationHandler(s)

	createReq := httptest.NewRequest(http.MethodPost, "/api/v1/consultations",
		strings.NewReader(`{"customer_id":"cust-1001"}`))
	createReq.Header.Set(httpx.HeaderCompanyID, "1")
	createRec := httptest.NewRecorder()
	h.Create(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("setup failed: expected 201, got %d", createRec.Code)
	}

	t.Run("same company returns 200", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/consultations/1", nil)
		req.SetPathValue("id", "1")
		req.Header.Set(httpx.HeaderCompanyID, "1")
		rec := httptest.NewRecorder()

		h.GetByID(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("nonexistent id returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/consultations/999", nil)
		req.SetPathValue("id", "999")
		req.Header.Set(httpx.HeaderCompanyID, "1")
		rec := httptest.NewRecorder()

		h.GetByID(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d: %s", rec.Code, rec.Body.String())
		}
		var got httpx.ErrorResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("failed to unmarshal error response: %v", err)
		}
		if got.Error.Code != "CONSULTATION_NOT_FOUND" {
			t.Fatalf("expected CONSULTATION_NOT_FOUND, got %q", got.Error.Code)
		}
	})

	t.Run("cross-tenant lookup returns 404", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/v1/consultations/1", nil)
		req.SetPathValue("id", "1")
		req.Header.Set(httpx.HeaderCompanyID, "2")
		rec := httptest.NewRecorder()

		h.GetByID(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected status 404, got %d: %s", rec.Code, rec.Body.String())
		}
	})

	t.Run("invalid id returns 400", func(t *testing.T) {
		for _, badID := range []string{"abc", "0", "-1"} {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/consultations/"+badID, nil)
			req.SetPathValue("id", badID)
			req.Header.Set(httpx.HeaderCompanyID, "1")
			rec := httptest.NewRecorder()

			h.GetByID(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("id=%q: expected status 400, got %d: %s", badID, rec.Code, rec.Body.String())
			}
			var got httpx.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
				t.Fatalf("failed to unmarshal error response: %v", err)
			}
			if got.Error.Code != "INVALID_CONSULTATION_ID" {
				t.Fatalf("expected INVALID_CONSULTATION_ID, got %q", got.Error.Code)
			}
		}
	})
}
