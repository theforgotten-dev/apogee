package validation

import (
	"context"
	"errors"
	"testing"
)

func TestRefineFailures(t *testing.T) {
	failure := errors.New("Simulated service failure")

	tests := []struct {
		name string
		mode string
	}{
		{"generator_failure", "generate"},
		{"validator_failure", "validate"},
		{"cancel_before_generation", "cancel_before"},
		{"cancel_during_validation", "cancel_during"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()

			calls := 0
			expected := failure

			if tt.mode == "cancel_before" {
				cancel()
				expected = context.Canceled
			}

			if tt.mode == "cancel_during" {
				expected = context.Canceled
			}

			generate := func(
				ctx context.Context,
				task, previous, feedback string,
			) (string, error) {
				calls++

				if tt.mode == "generate" {
					return "", failure
				}

				return "4", nil
			}

			validate := func(
				ctx context.Context,
				task, candidate string,
			) (Verdict, error) {
				if tt.mode == "validate" {
					return Verdict{}, failure
				}

				if tt.mode == "cancel_during" {
					cancel()
				}

				return Verdict{Valid: true}, nil
			}

			result, err := Refine(
				ctx, "Calculate 2 + 2", generate, validate,
			)

			if !errors.Is(err, expected) {
				t.Fatalf("Unexpected error: %v", err)
			}

			if result.Accepted || result.Candidate != "" {
				t.Fatal("Unsafe candidate was exposed")
			}

			expectedCalls := 1
			if tt.mode == "cancel_before" {
				expectedCalls = 0
			}

			if calls != expectedCalls {
				t.Fatalf("Unexpected generator calls: %d", calls)
			}

			t.Logf("Safe termination: %v; calls=%d", err, calls)
		})
	}
}
