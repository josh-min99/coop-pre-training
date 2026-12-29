package model

import "time"

type ConsultationStatus string

const (
	StatusWaiting    ConsultationStatus = "WAITING"
	StatusInProgress ConsultationStatus = "IN_PROGRESS"
	StatusClosed     ConsultationStatus = "CLOSED"
)

type Consultation struct {
	ID             int64              `json:"id"`
	CompanyID      int64              `json:"company_id"`
	CustomerID     string             `json:"customer_id"`
	AgentID        *int64             `json:"agent_id"`
	Status         ConsultationStatus `json:"status"`
	InitialMessage *string            `json:"initial_message,omitempty"`
	CreatedAt      time.Time          `json:"created_at"`
}
