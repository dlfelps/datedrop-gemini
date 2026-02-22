package datedrop

import (
	"encoding/json"
	"testing"
)

func TestIngest(t *testing.T) {
	s := NewInMemoryStore()
	
	data := []DateDrop{
		{ID: "m-1", User1ID: "alice", User2ID: "bob", Score: 0.9},
		{ID: "m-2", User1ID: "charlie", User2ID: "delta", Score: 0.7},
	}
	payload, _ := json.Marshal(data)

	if err := Ingest(s, payload); err != nil {
		t.Fatalf("ingest failed: %v", err)
	}

	all, _ := s.List()
	if len(all) != 2 {
		t.Errorf("expected 2 items, got %d", len(all))
	}

	if err := Ingest(s, []byte("invalid json")); err == nil {
		t.Error("expected error for invalid json")
	}
}