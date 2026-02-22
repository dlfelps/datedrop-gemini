package main

import (
	"fmt"
	"github.com/datedrop/backend/internal/datedrop"
)

func main() {
	fmt.Println("Starting Final Phase Verification...")
	
	store := datedrop.NewInMemoryStore()
	
	// 1. Ingest
	fmt.Println("Step 1: Data Ingestion")
	data := `[` +
		`{"id": "ingest-1", "user1_id": "alice", "user2_id": "bob", "score": 0.9},` +
		`{"id": "ingest-2", "user1_id": "charlie", "user2_id": "delta", "score": 0.7}` +
	`]`
	if err := datedrop.Ingest(store, []byte(data)); err != nil {
		fmt.Printf("Ingest failed: %v\n", err)
		return
	}
	
	// 2. List
	fmt.Println("Step 2: List Data")
	all, _ := store.List()
	fmt.Printf("Retrieved %d items\n", len(all))
	for _, dd := range all {
		fmt.Printf("- %s: %s matched with %s (score %.2f)\n", dd.ID, dd.User1ID, dd.User2ID, dd.Score)
	}
	
	// 3. Reset
	fmt.Println("Step 3: System Reset")
	store.Reset()
	all, _ = store.List()
	fmt.Printf("Items after reset: %d\n", len(all))
}