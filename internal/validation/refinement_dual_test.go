package validation

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/airiclenz/apogee/internal/provider"
)

func TestDualGPUCorrectionLive(t *testing.T) {
	endpoint := os.Getenv("APOGEE_GENERATOR_ENDPOINT")
	model := os.Getenv("APOGEE_GENERATOR_MODEL")

	if endpoint == "" || model == "" ||
		os.Getenv("APOGEE_JUDGE_ENDPOINT") == "" ||
		os.Getenv("APOGEE_JUDGE_MODEL") == "" {
		t.Skip("Dual GPU configuration unavailable")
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
			return "def multiply(a, b):\n    return a + b", nil
		}

		t.Logf("Correction %d: %s", calls, feedback)
		return generator(ctx, task, previous, feedback)
	}

	validate := func(
		ctx context.Context,
		task, candidate string,
	) (Verdict, error) {
		start := time.Now()
		verdict, err := ValidateSemantic(ctx, task, candidate)

		t.Logf("Candidate:\n%s\nValid=%v Reason=%q Duration=%v",
			candidate, verdict.Valid,
			verdict.Reason, time.Since(start))

		return verdict, err
	}

	result, err := Refine(
		ctx,
		"Write a Python function that multiplies two integers.",
		generate,
		validate,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !result.Accepted || result.Iterations < 2 {
		t.Fatalf("Correction failed: %+v", result)
	}

	t.Logf("DUAL_GPU_OK: %+v", result)
}
