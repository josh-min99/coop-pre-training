package store_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/josh-min99/coop-pre-training/internal/model"
	"github.com/josh-min99/coop-pre-training/internal/store"
)

func TestMemoryConsultationStore(t *testing.T) {
	ctx := context.Background()
	s := store.NewMemoryConsultationStore()

	msg := "hello"
	first, err := s.Create(ctx, store.CreateConsultationParams{
		CompanyID:      1,
		CustomerID:     "cust-1",
		InitialMessage: &msg,
	})
	if err != nil {
		t.Fatalf("unexpected error creating first consultation: %v", err)
	}
	if first.ID != 1 {
		t.Fatalf("expected ID 1, got %d", first.ID)
	}
	if first.Status != model.StatusWaiting {
		t.Fatalf("expected status WAITING, got %s", first.Status)
	}
	if first.AgentID != nil {
		t.Fatalf("expected nil AgentID, got %v", first.AgentID)
	}
	if first.CreatedAt.Location() != time.UTC {
		t.Fatalf("expected UTC CreatedAt, got %v", first.CreatedAt.Location())
	}

	// Mutating caller pointers must not affect stored state.
	msg = "mutated input"
	*first.InitialMessage = "mutated return"
	agentID := int64(99)
	first.AgentID = &agentID

	gotFirst, err := s.GetByID(ctx, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error fetching first consultation: %v", err)
	}
	if gotFirst.InitialMessage == nil || *gotFirst.InitialMessage != "hello" {
		t.Fatalf("expected stored initial_message=hello, got %v", gotFirst.InitialMessage)
	}
	if gotFirst.AgentID != nil {
		t.Fatalf("expected stored AgentID to remain nil, got %v", gotFirst.AgentID)
	}

	// Mutating fetched pointer must not affect stored state either.
	*gotFirst.InitialMessage = "mutated fetched"
	gotFirstAgain, err := s.GetByID(ctx, 1, 1)
	if err != nil {
		t.Fatalf("unexpected error re-fetching first consultation: %v", err)
	}
	if *gotFirstAgain.InitialMessage != "hello" {
		t.Fatalf("expected stored initial_message=hello, got %q", *gotFirstAgain.InitialMessage)
	}

	second, err := s.Create(ctx, store.CreateConsultationParams{
		CompanyID:  1,
		CustomerID: "cust-2",
	})
	if err != nil {
		t.Fatalf("unexpected error creating second consultation: %v", err)
	}
	if second.ID != 2 {
		t.Fatalf("expected sequential ID 2, got %d", second.ID)
	}
	if second.InitialMessage != nil {
		t.Fatalf("expected nil InitialMessage, got %v", second.InitialMessage)
	}

	if _, err := s.GetByID(ctx, 2, 1); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for cross-company lookup, got %v", err)
	}
	if _, err := s.GetByID(ctx, 1, 999); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unknown ID, got %v", err)
	}
}
