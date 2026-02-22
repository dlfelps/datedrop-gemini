package datedrop

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateDateDropAPI(t *testing.T) {
	s := NewInMemoryStore()
	h := NewHandler(s)

	payload := map[string]interface{}{
		"id":       "test-1",
		"user1_id": "alice",
		"user2_id": "bob",
		"score":    0.9,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("POST", "/datedrops", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	http.HandlerFunc(h.Create).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusCreated {
		t.Errorf("handler returned wrong status code: got %v want %v", status, http.StatusCreated)
	}

	var got DateDrop
	json.Unmarshal(rr.Body.Bytes(), &got)
	if got.ID != "test-1" {
		t.Errorf("expected ID test-1, got %s", got.ID)
	}
}