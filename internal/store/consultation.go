package store

import (
	"context"
	"errors"
	"sync"
	"time"

	"github.com/josh-min99/coop-pre-training/internal/model"
)

var ErrNotFound = errors.New("consultation not found")

type CreateConsultationParams struct {
	CompanyID      int64
	CustomerID     string
	InitialMessage *string
}

type ConsultationStore interface {
	Create(ctx context.Context, params CreateConsultationParams) (model.Consultation, error)
	GetByID(ctx context.Context, companyID, id int64) (model.Consultation, error)
}

type MemoryConsultationStore struct {
	mu     sync.RWMutex
	nextID int64
	items  map[int64]model.Consultation
	now    func() time.Time
}

func NewMemoryConsultationStore() *MemoryConsultationStore {
	return &MemoryConsultationStore{
		nextID: 1,
		items:  make(map[int64]model.Consultation),
		now:    func() time.Time { return time.Now().UTC() },
	}
}

func (s *MemoryConsultationStore) Create(_ context.Context, params CreateConsultationParams) (model.Consultation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	id := s.nextID
	s.nextID++

	c := model.Consultation{
		ID:             id,
		CompanyID:      params.CompanyID,
		CustomerID:     params.CustomerID,
		AgentID:        nil,
		Status:         model.StatusWaiting,
		InitialMessage: params.InitialMessage,
		CreatedAt:      s.now(),
	}

	s.items[id] = cloneConsultation(c)
	return cloneConsultation(c), nil
}

func (s *MemoryConsultationStore) GetByID(_ context.Context, companyID, id int64) (model.Consultation, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	c, ok := s.items[id]
	if !ok || c.CompanyID != companyID {
		return model.Consultation{}, ErrNotFound
	}

	return cloneConsultation(c), nil
}

func cloneConsultation(c model.Consultation) model.Consultation {
	if c.AgentID != nil {
		agentID := *c.AgentID
		c.AgentID = &agentID
	}
	if c.InitialMessage != nil {
		msg := *c.InitialMessage
		c.InitialMessage = &msg
	}
	return c
}
