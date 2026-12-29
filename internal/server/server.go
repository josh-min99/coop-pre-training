package server

import (
	"log/slog"
	"net/http"

	"github.com/josh-min99/coop-pre-training/internal/handler"
	"github.com/josh-min99/coop-pre-training/internal/store"
)

func New(logger *slog.Logger, consultationStore store.ConsultationStore) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}
	if consultationStore == nil {
		consultationStore = store.NewMemoryConsultationStore()
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.Health)
	mux.HandleFunc("GET /openapi.yaml", handleOpenAPISpec)
	mux.HandleFunc("GET /swagger", handleSwaggerRedirect)
	mux.HandleFunc("GET /swagger/{$}", handleSwaggerUI)

	apiMux := http.NewServeMux()
	consultationHandler := handler.NewConsultationHandler(consultationStore)
	apiMux.HandleFunc("POST /api/v1/consultations", consultationHandler.Create)
	apiMux.HandleFunc("GET /api/v1/consultations/{id}", consultationHandler.GetByID)
	mux.Handle("/api/v1/", requireCompanyID(apiMux))

	return loggingMiddleware(logger, recoverMiddleware(logger, mux))
}
