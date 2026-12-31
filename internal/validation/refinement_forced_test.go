package validation

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/airiclenz/apogee/internal/provider"
)

func TestForcedCorrectionLive(t *testing.T) {
	endpoint := os.Getenv("APOGEE_GENERATOR_ENDPOINT")
	model := os.Getenv("APOGEE_GENERATOR_MODEL")

	if endpoint == "" || model == "" {
		t.Skip("Generator configuration unavailable")
	}

	ctx, cancel := context.WithTimeout(
		context.Background(), 5*time.Minute,
	)
	defer cancel()

	client := provider.NewClient(
		endpoint, model,
		provider.WithRequestTimeout(2*time.Minute),
	)

	generator := NewGenerator(client, model, 1024)
	calls := 0

	generate := func(
		ctx context.Context,
		task, previous, feedback string,
	) (string, error) {
		calls++

		if calls == 1 {
			t.Log("Iteration 1: injected incorrect candidate 146")
			return "146", nil
		}

		t.Logf("Iteration %d: previous=%q feedback=%q",
			calls, previous, feedback)

		candidate, err := generator(ctx, task, previous, feedback)
		t.Logf("Candidate=%q Error=%v", candidate, err)

		return candidate, err
	}

	result, err := Refine(
		ctx, "Calculate 12 * 13",
		generate, ValidateSemantic,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Accepted ||
		result.Candidate != "156" ||
		result.Iterations < 2 ||
		result.Iterations > MaxIterations {
		t.Fatalf("Correction failed: %+v", result)
	}

	t.Logf("CORRECTION_OK: %+v", result)
}
