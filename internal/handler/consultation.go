package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/josh-min99/coop-pre-training/internal/httpx"
	"github.com/josh-min99/coop-pre-training/internal/store"
)

const (
	maxCustomerIDRunes     = 100
	maxInitialMessageRunes = 2000
)

type CreateConsultationRequest struct {
	CustomerID     string  `json:"customer_id"`
	InitialMessage *string `json:"initial_message"`
}

type ConsultationHandler struct {
	store store.ConsultationStore
}

func NewConsultationHandler(s store.ConsultationStore) *ConsultationHandler {
	return &ConsultationHandler{store: s}
}

func (h *ConsultationHandler) Create(w http.ResponseWriter, r *http.Request) {
	companyID, ok := resolveCompanyID(w, r)
	if !ok {
		return
	}

	var req CreateConsultationRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_JSON", "request body must be valid JSON")
		return
	}

	customerID := strings.TrimSpace(req.CustomerID)
	if customerID == "" {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "customer_id is required")
		return
	}
	if utf8.RuneCountInString(customerID) > maxCustomerIDRunes {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "customer_id must be at most 100 characters")
		return
	}

	var initialMessage *string
	if req.InitialMessage != nil {
		msg := strings.TrimSpace(*req.InitialMessage)
		if msg == "" {
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "initial_message cannot be blank")
			return
		}
		if utf8.RuneCountInString(msg) > maxInitialMessageRunes {
			httpx.WriteError(w, http.StatusBadRequest, "INVALID_REQUEST", "initial_message must be at most 2000 characters")
			return
		}
		initialMessage = &msg
	}

	created, err := h.store.Create(r.Context(), store.CreateConsultationParams{
		CompanyID:      companyID,
		CustomerID:     customerID,
		InitialMessage: initialMessage,
	})
	if err != nil {
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to create consultation")
		return
	}

	w.Header().Set("Location", fmt.Sprintf("/api/v1/consultations/%d", created.ID))
	httpx.WriteJSON(w, http.StatusCreated, created)
}

func (h *ConsultationHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	companyID, ok := resolveCompanyID(w, r)
	if !ok {
		return
	}

	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		httpx.WriteError(w, http.StatusBadRequest, "INVALID_CONSULTATION_ID", "consultation id must be a positive integer")
		return
	}

	consultation, err := h.store.GetByID(r.Context(), companyID, id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httpx.WriteError(w, http.StatusNotFound, "CONSULTATION_NOT_FOUND", "consultation not found")
			return
		}
		httpx.WriteError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "failed to retrieve consultation")
		return
	}

	httpx.WriteJSON(w, http.StatusOK, consultation)
}

func resolveCompanyID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	if companyID, ok := httpx.CompanyIDFromContext(r.Context()); ok {
		return companyID, true
	}

	companyID, err := httpx.ParseCompanyID(r)
	if err != nil {
		code := "INVALID_COMPANY_ID"
		if errors.Is(err, httpx.ErrMissingCompanyID) {
			code = "MISSING_COMPANY_ID"
		}
		httpx.WriteError(w, http.StatusBadRequest, code, err.Error())
		return 0, false
	}

	return companyID, true
}
