package datedrop

import (
	"testing"
)

func TestInMemoryStore(t *testing.T) {
	s := NewInMemoryStore()

	dd := &DateDrop{
		ID:      "id-1",
		User1ID: "user-1",
		User2ID: "user-2",
		Score:   0.9,
	}

	// Create
	if err := s.Create(dd); err != nil {
		t.Fatalf("failed to create: %v", err)
	}

	// Get
	got, err := s.Get("id-1")
	if err != nil {
		t.Fatalf("failed to get: %v", err)
	}
	if got.User1ID != dd.User1ID {
		t.Errorf("expected User1ID %s, got %s", dd.User1ID, got.User1ID)
	}

	// List
	all, err := s.List()
	if err != nil {
		t.Fatalf("failed to list: %v", err)
	}
	if len(all) != 1 {
		t.Errorf("expected 1 item, got %d", len(all))
	}

	// Update
	dd.Score = 0.95
	if err := s.Update(dd); err != nil {
		t.Fatalf("failed to update: %v", err)
	}
	got, _ = s.Get("id-1")
	if got.Score != 0.95 {
		t.Errorf("expected updated score 0.95, got %f", got.Score)
	}

	// Delete
	if err := s.Delete("id-1"); err != nil {
		t.Fatalf("failed to delete: %v", err)
	}
	_, err = s.Get("id-1")
	if err == nil {
		t.Error("expected error getting deleted item, got nil")
	}

	// Reset
	s.Create(&DateDrop{ID: "r1", User1ID: "a", User2ID: "b", Score: 0.5})
	if err := s.Reset(); err != nil {
		t.Fatalf("failed to reset: %v", err)
	}
	all, _ = s.List()
	if len(all) != 0 {
		t.Errorf("expected 0 items after reset, got %d", len(all))
	}
}