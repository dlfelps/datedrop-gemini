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

func TestListDateDropAPI(t *testing.T) {
	s := NewInMemoryStore()
	h := NewHandler(s)

	s.Create(&DateDrop{ID: "1", User1ID: "u1", User2ID: "u2", Score: 0.5})
	s.Create(&DateDrop{ID: "2", User1ID: "u3", User2ID: "u4", Score: 0.6})

	req, _ := http.NewRequest("GET", "/datedrops", nil)
	rr := httptest.NewRecorder()

	http.HandlerFunc(h.List).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("wrong status code: got %v want %v", status, http.StatusOK)
	}

	var got []DateDrop
	json.Unmarshal(rr.Body.Bytes(), &got)
	if len(got) != 2 {
		t.Errorf("expected 2 items, got %d", len(got))
	}
}

func TestGetDateDropAPI(t *testing.T) {
	s := NewInMemoryStore()
	h := NewHandler(s)

	s.Create(&DateDrop{ID: "test-id", User1ID: "u1", User2ID: "u2", Score: 0.5})

	req, _ := http.NewRequest("GET", "/datedrops/test-id", nil)
	rr := httptest.NewRecorder()

	// In a real server, we might use a router. Here we simulate it.
	http.HandlerFunc(h.Get).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("wrong status code: got %v want %v", status, http.StatusOK)
	}

	var got DateDrop
	json.Unmarshal(rr.Body.Bytes(), &got)
	if got.ID != "test-id" {
		t.Errorf("expected ID test-id, got %s", got.ID)
	}
}

func TestGetDateDropAPIErrors(t *testing.T) {
	s := NewInMemoryStore()
	h := NewHandler(s)

	testCases := []struct {
		name   string
		path   string
		status int
	}{
		{"Not Found", "/datedrops/missing", http.StatusNotFound},
		{"ID Required", "/datedrops/", http.StatusBadRequest},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", tc.path, nil)
			rr := httptest.NewRecorder()
			http.HandlerFunc(h.Get).ServeHTTP(rr, req)
			if status := rr.Code; status != tc.status {
				t.Errorf("wrong status code: got %v want %v", status, tc.status)
			}
		})
	}
}

func TestAPIMethodErrors(t *testing.T) {
	h := NewHandler(nil)
	testCases := []struct {
		name    string
		handler http.HandlerFunc
		method  string
	}{
		{"Create wrong method", h.Create, "GET"},
		{"List wrong method", h.List, "POST"},
		{"Get wrong method", h.Get, "POST"},
		{"Reset wrong method", h.Reset, "GET"},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req, _ := http.NewRequest(tc.method, "/datedrops", nil)
			rr := httptest.NewRecorder()
			tc.handler.ServeHTTP(rr, req)
			if status := rr.Code; status != http.StatusMethodNotAllowed {
				t.Errorf("wrong status code: got %v want %v", status, http.StatusMethodNotAllowed)
			}
		})
	}
}

func TestIngestValidationFail(t *testing.T) {
	s := NewInMemoryStore()
	data := []DateDrop{
		{ID: "m-1", User1ID: "", Score: 0.9},
	}
	payload, _ := json.Marshal(data)

	if err := Ingest(s, payload); err == nil {
		t.Error("expected error for invalid data")
	}
}

func TestUpdateDateDropAPI(t *testing.T) {
	s := NewInMemoryStore()
	h := NewHandler(s)

	s.Create(&DateDrop{ID: "test-id", User1ID: "u1", User2ID: "u2", Score: 0.5})

	payload := map[string]interface{}{
		"id":       "test-id",
		"user1_id": "u1",
		"user2_id": "u2",
		"score":    0.99,
	}
	body, _ := json.Marshal(payload)

	req, _ := http.NewRequest("PUT", "/datedrops/test-id", bytes.NewBuffer(body))
	rr := httptest.NewRecorder()

	http.HandlerFunc(h.Update).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusOK {
		t.Errorf("wrong status code: got %v want %v", status, http.StatusOK)
	}

	got, _ := s.Get("test-id")
	if got.Score != 0.99 {
		t.Errorf("expected score 0.99, got %f", got.Score)
	}
}

func TestDeleteDateDropAPI(t *testing.T) {
	s := NewInMemoryStore()
	h := NewHandler(s)

	s.Create(&DateDrop{ID: "test-id", User1ID: "u1", User2ID: "u2", Score: 0.5})

	req, _ := http.NewRequest("DELETE", "/datedrops/test-id", nil)
	rr := httptest.NewRecorder()

	http.HandlerFunc(h.Delete).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	_, err := s.Get("test-id")
	if err == nil {
		t.Error("expected error getting deleted item, got nil")
	}
}

func TestUpdateDeleteErrors(t *testing.T) {
	s := NewInMemoryStore()
	h := NewHandler(s)

	t.Run("Update Not Found", func(t *testing.T) {
		body, _ := json.Marshal(DateDrop{ID: "missing", User1ID: "a", User2ID: "b", Score: 0.5})
		req, _ := http.NewRequest("PUT", "/datedrops/missing", bytes.NewBuffer(body))
		rr := httptest.NewRecorder()
		http.HandlerFunc(h.Update).ServeHTTP(rr, req)
		if rr.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", rr.Code)
		}
	})

	t.Run("Delete Not Found", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/datedrops/missing", nil)
		rr := httptest.NewRecorder()
		http.HandlerFunc(h.Delete).ServeHTTP(rr, req)
		if rr.Code != http.StatusNotFound {
			t.Errorf("expected 404, got %d", rr.Code)
		}
	})

	t.Run("Update ID Required", func(t *testing.T) {
		req, _ := http.NewRequest("PUT", "/datedrops/", nil)
		rr := httptest.NewRecorder()
		http.HandlerFunc(h.Update).ServeHTTP(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", rr.Code)
		}
	})

	t.Run("Delete ID Required", func(t *testing.T) {
		req, _ := http.NewRequest("DELETE", "/datedrops/", nil)
		rr := httptest.NewRecorder()
		http.HandlerFunc(h.Delete).ServeHTTP(rr, req)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("expected 400, got %d", rr.Code)
		}
	})
}

func TestResetAPI(t *testing.T) {
	s := NewInMemoryStore()
	h := NewHandler(s)

	s.Create(&DateDrop{ID: "1", User1ID: "u1", User2ID: "u2", Score: 0.5})

	req, _ := http.NewRequest("POST", "/reset", nil)
	rr := httptest.NewRecorder()

	http.HandlerFunc(h.Reset).ServeHTTP(rr, req)

	if status := rr.Code; status != http.StatusNoContent {
		t.Errorf("wrong status code: got %v want %v", status, http.StatusNoContent)
	}

	all, _ := s.List()
	if len(all) != 0 {
		t.Errorf("expected 0 items, got %d", len(all))
	}
}