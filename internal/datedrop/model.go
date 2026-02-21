package datedrop

import "time"

// DateDrop represents a match between two users with a score.
type DateDrop struct {
	ID        string    `json:"id"`
	User1ID   string    `json:"user1_id"`
	User2ID   string    `json:"user2_id"`
	Score     float64   `json:"score"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate checks if the DateDrop entity is valid.
func (dd DateDrop) Validate() error {
	if dd.User1ID == "" {
		return &ValidationError{"User1ID is required"}
	}
	if dd.User2ID == "" {
		return &ValidationError{"User2ID is required"}
	}
	if dd.Score < 0 || dd.Score > 1 {
		return &ValidationError{"Score must be between 0 and 1"}
	}
	return nil
}

// ValidationError represents a validation error.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}