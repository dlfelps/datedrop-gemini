package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"github.com/datedrop/backend/internal/datedrop"
)

func main() {
	fmt.Println("Starting Phase 2 API Verification...")
	
	store := datedrop.NewInMemoryStore()
	handler := datedrop.NewHandler(store)
	
	// We will use httptest to simulate a real server locally for this script
	mux := http.NewServeMux()
	mux.HandleFunc("/datedrops", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handler.Create(w, r)
		} else {
			handler.List(w, r)
		}
	})
	mux.HandleFunc("/datedrops/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handler.Get(w, r)
		} else if r.Method == http.MethodPut {
			handler.Update(w, r)
		} else if r.Method == http.MethodDelete {
			handler.Delete(w, r)
		}
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()
	fmt.Printf("Test server running at %s\n", srv.URL)

	// 1. Create
	fmt.Println("Step 1: Create DateDrop")
	dd := map[string]interface{}{"id": "match-1", "user1_id": "u1", "user2_id": "u2", "score": 0.8}
	body, _ := json.Marshal(dd)
	resp, _ := http.Post(srv.URL+"/datedrops", "application/json", bytes.NewBuffer(body))
	fmt.Printf("Create Status: %s\n", resp.Status)

	// 2. Get
	fmt.Println("Step 2: Get DateDrop")
	resp, _ = http.Get(srv.URL + "/datedrops/match-1")
	var got datedrop.DateDrop
	json.NewDecoder(resp.Body).Decode(&got)
	fmt.Printf("Get Status: %s, Score: %.2f\n", resp.Status, got.Score)

	// 3. Update
	fmt.Println("Step 3: Update DateDrop")
	got.Score = 0.99
	body, _ = json.Marshal(got)
	req, _ := http.NewRequest("PUT", srv.URL+"/datedrops/match-1", bytes.NewBuffer(body))
	resp, _ = http.DefaultClient.Do(req)
	fmt.Printf("Update Status: %s\n", resp.Status)

	// 4. Delete
	fmt.Println("Step 4: Delete DateDrop")
	req, _ = http.NewRequest("DELETE", srv.URL+"/datedrops/match-1", nil)
	resp, _ = http.DefaultClient.Do(req)
	fmt.Printf("Delete Status: %s\n", resp.Status)
}