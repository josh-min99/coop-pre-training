package handler

import (
	"net/http"

	"github.com/josh-min99/coop-pre-training/internal/httpx"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func Health(w http.ResponseWriter, r *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, HealthResponse{Status: "ok"})
}
