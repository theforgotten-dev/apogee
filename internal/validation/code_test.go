package validation

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestCodeSemanticLive(t *testing.T) {
	if os.Getenv("APOGEE_JUDGE_ENDPOINT") == "" {
		t.Skip("Semantic judge not configured")
	}

	tests := []struct {
		name      string
		candidate string
		expected  bool
	}{
		{"valid", "def multiply(a, b):\n    return a * b", true},
		{"logic_error", "def multiply(a, b):\n    return a + b", false},
		{"syntax_error", "def multiply(a, b)\n    return a * b", false},
		{"incomplete", "def multiply(a, b):", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(
				context.Background(), 2*time.Minute)
			defer cancel()

			result, err := ValidateSemantic(ctx,
				"Write a Python function that multiplies two integers.",
				tt.candidate)

			if err != nil {
				t.Fatal(err)
			}

			t.Logf("Valid=%v Reason=%s", result.Valid, result.Reason)

			if result.Valid != tt.expected {
				t.Fatalf("Expected %v, got %v", tt.expected, result.Valid)
			}
		})
	}
}
