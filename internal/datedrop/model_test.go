package datedrop

import (
	"testing"
)

func TestDateDropModel(t *testing.T) {
	dd := DateDrop{
		User1ID: "user-123",
		User2ID: "user-456",
		Score:   0.85,
	}

	if dd.User1ID != "user-123" {
		t.Errorf("expected User1ID to be user-123, got %s", dd.User1ID)
	}
	if dd.User2ID != "user-456" {
		t.Errorf("expected User2ID to be user-456, got %s", dd.User2ID)
	}
	if dd.Score != 0.85 {
		t.Errorf("expected Score to be 0.85, got %f", dd.Score)
	}

	if err := dd.Validate(); err != nil {
		t.Errorf("expected DateDrop to be valid, got error %v", err)
	}

	invalid := DateDrop{
		User1ID: "",
		Score:   1.5,
	}

	if err := invalid.Validate(); err == nil {
		t.Error("expected DateDrop to be invalid")
	}

	testCases := []struct {
		name    string
		dd      DateDrop
		wantErr bool
	}{
		{"Valid", DateDrop{User1ID: "a", User2ID: "b", Score: 0.5}, false},
		{"Missing User1ID", DateDrop{User2ID: "b", Score: 0.5}, true},
		{"Missing User2ID", DateDrop{User1ID: "a", Score: 0.5}, true},
		{"Score too low", DateDrop{User1ID: "a", User2ID: "b", Score: -0.1}, true},
		{"Score too high", DateDrop{User1ID: "a", User2ID: "b", Score: 1.1}, true},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			err := tc.dd.Validate()
			if (err != nil) != tc.wantErr {
				t.Errorf("got error %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}
