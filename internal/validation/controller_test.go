package validation

import "testing"

func TestEvaluate(t *testing.T) {
	tests := []struct {
		name      string
		iteration int
		valid     bool
		expected  Decision
	}{
		{"accept_first", 1, true, Accept},
		{"retry_first", 1, false, Retry},
		{"retry_ninth", 9, false, Retry},
		{"accept_tenth", 10, true, Accept},
		{"stop_tenth", 10, false, Stop},
		{"stop_overflow", 11, true, Stop},
		{"stop_zero", 0, true, Stop},
		{"stop_negative", -1, false, Stop},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := Evaluate(tt.iteration, Verdict{
				Valid: tt.valid,
			})
			if result.Decision != tt.expected {
				t.Fatalf("expected %v, got %v",
					tt.expected, result.Decision)
			}
		})
	}
}
