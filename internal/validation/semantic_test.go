package validation

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestSemanticLive(t *testing.T) {
	if os.Getenv("APOGEE_JUDGE_ENDPOINT") == "" {
		t.Skip("Semantic judge not configured")
	}

	tests := []struct {
		name      string
		task      string
		candidate string
		expected  bool
	}{
		{"incorrect", "Calculate 2 + 2", "3", false},
		{"correct", "Calculate 2 + 2", "4", true},
		{"incorrect_product", "Calculate 12 * 13", "146", false},
		{"correct_product", "Calculate 12 * 13", "156", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(
				context.Background(), 2*time.Minute)
			defer cancel()

			result, err := ValidateSemantic(
				ctx, tt.task, tt.candidate)

			if err != nil {
				t.Fatal(err)
			}

			t.Logf("Valid=%v Reason=%s",
				result.Valid, result.Reason)

			if result.Valid != tt.expected {
				t.Fatalf("Expected %v, got %v",
					tt.expected, result.Valid)
			}
		})
	}
}
