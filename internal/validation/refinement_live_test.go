package validation

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/airiclenz/apogee/internal/provider"
)

func TestRefinementLive(t *testing.T) {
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
		endpoint,
		model,
		provider.WithRequestTimeout(2*time.Minute),
	)

	generator := NewGenerator(client, model, 1024)

	generate := func(
		ctx context.Context,
		task, previous, feedback string,
	) (string, error) {
		start := time.Now()
		candidate, err := generator(ctx, task, previous, feedback)

		t.Logf("Generation: %q Duration: %v Error: %v",
			candidate, time.Since(start), err)

		return candidate, err
	}

	result, err := Refine(
		ctx,
		"Calculate 12 * 13",
		generate,
		ValidateSemantic,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Accepted || result.Candidate != "156" {
		t.Fatalf("Unexpected result: %+v", result)
	}

	t.Logf("Final result: %+v", result)
}
