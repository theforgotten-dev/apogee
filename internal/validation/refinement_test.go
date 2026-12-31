package validation

import (
	"context"
	"testing"
)

func TestRefine(t *testing.T) {
	tests := []struct {
		name       string
		correctAt  int
		iterations int
		accepted   bool
	}{
		{"immediate_acceptance", 1, 1, true},
		{"automatic_correction", 2, 2, true},
		{"multiple_corrections", 5, 5, true},
		{"accept_at_limit", 10, 10, true},
		{"stop_at_limit", 11, 10, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			calls := 0

			generate := func(
				ctx context.Context,
				task, previous, feedback string,
			) (string, error) {
				calls++

				if task != "Calculate 2 + 2" {
					t.Fatal("Original task was modified")
				}

				if calls > 1 && (previous != "3" ||
					feedback != "Expected numerical result: 4") {
					t.Fatal("Correction context was lost")
				}

				if calls >= tt.correctAt {
					return "4", nil
				}

				return "3", nil
			}

			validate := func(
				ctx context.Context,
				task, candidate string,
			) (Verdict, error) {
				verdict, handled := ValidateDeterministic(task, candidate)
				if !handled {
					t.Fatal("Deterministic validation unavailable")
				}
				return verdict, nil
			}

			result, err := Refine(
				context.Background(),
				"Calculate 2 + 2",
				generate,
				validate,
			)

			if result.Accepted != tt.accepted ||
				result.Iterations != tt.iterations ||
				calls != tt.iterations {
				t.Fatalf("Unexpected result: %+v calls=%d", result, calls)
			}

			if tt.accepted && (err != nil || result.Candidate != "4") {
				t.Fatal("Valid candidate was not accepted")
			}

			if !tt.accepted && (err == nil || result.Candidate != "") {
				t.Fatal("Invalid candidate was exposed")
			}

			t.Logf("Iterations=%d Accepted=%v Candidate=%q",
				result.Iterations, result.Accepted, result.Candidate)
		})
	}
}
