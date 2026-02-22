package datedrop

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFullBackendFlow(t *testing.T) {
	s := NewInMemoryStore()
	h := NewHandler(s)

	mux := http.NewServeMux()
	mux.HandleFunc("/datedrops", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			h.Create(w, r)
		} else {
			h.List(w, r)
		}
	})
	mux.HandleFunc("/datedrops/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			h.Get(w, r)
		} else if r.Method == http.MethodPut {
			h.Update(w, r)
		} else if r.Method == http.MethodDelete {
			h.Delete(w, r)
		}
	})
	mux.HandleFunc("/reset", h.Reset)

	srv := httptest.NewServer(mux)
	defer srv.Close()

	client := srv.Client()

	// 1. Create
	dd := DateDrop{ID: "i-1", User1ID: "alice", User2ID: "bob", Score: 0.9}
	body, _ := json.Marshal(dd)
	resp, _ := client.Post(srv.URL+"/datedrops", "application/json", bytes.NewBuffer(body))
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201, got %d", resp.StatusCode)
	}

	// 2. List
	resp, _ = client.Get(srv.URL + "/datedrops")
	var all []DateDrop
	json.NewDecoder(resp.Body).Decode(&all)
	if len(all) != 1 {
		t.Errorf("expected 1 item, got %d", len(all))
	}

	// 3. Get
	resp, _ = client.Get(srv.URL + "/datedrops/i-1")
	var got DateDrop
	json.NewDecoder(resp.Body).Decode(&got)
	if got.ID != "i-1" {
		t.Errorf("expected i-1, got %s", got.ID)
	}

	// 4. Update
	got.Score = 0.5
	body, _ = json.Marshal(got)
	req, _ := http.NewRequest("PUT", srv.URL+"/datedrops/i-1", bytes.NewBuffer(body))
	resp, _ = client.Do(req)
	if resp.StatusCode != http.StatusOK {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}

	// 5. Ingest (using Ingest function but can be wrapped in API)
	mockData := []DateDrop{
		{ID: "m-1", User1ID: "u1", User2ID: "u2", Score: 0.1},
	}
	mockPayload, _ := json.Marshal(mockData)
	if err := Ingest(s, mockPayload); err != nil {
		t.Fatalf("ingest failed: %v", err)
	}
	resp, _ = client.Get(srv.URL + "/datedrops")
	json.NewDecoder(resp.Body).Decode(&all)
	if len(all) != 2 {
		t.Errorf("expected 2 items after ingest, got %d", len(all))
	}

	// 6. Reset
	resp, _ = client.Post(srv.URL+"/reset", "application/json", nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("expected 204, got %d", resp.StatusCode)
	}
	resp, _ = client.Get(srv.URL + "/datedrops")
	json.NewDecoder(resp.Body).Decode(&all)
	if len(all) != 0 {
		t.Errorf("expected 0 items after reset, got %d", len(all))
	}
}