package main

import (
	"fmt"
	"github.com/datedrop/backend/internal/datedrop"
)

func main() {
	fmt.Println("Starting Phase 1 Verification...")
	
	store := datedrop.NewInMemoryStore()
	
	dd := &datedrop.DateDrop{
		ID:      "test-1",
		User1ID: "Alice",
		User2ID: "Bob",
		Score:   0.95,
	}
	
	fmt.Printf("Attempting to create DateDrop: %+v\n", dd)
	
	if err := dd.Validate(); err != nil {
		fmt.Printf("Validation failed: %v\n", err)
		return
	}
	
	if err := store.Create(dd); err != nil {
		fmt.Printf("Create failed: %v\n", err)
		return
	}
	
	got, err := store.Get("test-1")
	if err != nil {
		fmt.Printf("Get failed: %v\n", err)
		return
	}
	
	fmt.Printf("Successfully retrieved DateDrop: %+v\n", got)
	fmt.Printf("Match between %s and %s with score %.2f\n", got.User1ID, got.User2ID, got.Score)
}