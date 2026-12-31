package validation

import (
	"context"
	"fmt"
)

type Generator func(
	ctx context.Context,
	task string,
	previous string,
	feedback string,
) (string, error)

type Validator func(
	ctx context.Context,
	task string,
	candidate string,
) (Verdict, error)

type RefinementResult struct {
	Candidate  string
	Iterations int
	Accepted   bool
	Reason     string
}

func Refine(
	ctx context.Context,
	task string,
	generate Generator,
	validate Validator,
) (RefinementResult, error) {
	var result RefinementResult
	var previous, feedback string

	if generate == nil || validate == nil {
		return result, fmt.Errorf("Missing generator or validator")
	}

	for iteration := 1; iteration <= MaxIterations; iteration++ {
		if err := ctx.Err(); err != nil {
			return result, err
		}

		result.Iterations = iteration

		candidate, err := generate(ctx, task, previous, feedback)
		if err != nil {
			return result, err
		}

		verdict, err := validate(ctx, task, candidate)
		if err != nil {
			return result, err
		}

		if err := ctx.Err(); err != nil {
			return result, err
		}

		decision := Evaluate(iteration, verdict)
		result.Reason = decision.Reason

		switch decision.Decision {
		case Accept:
			result.Candidate = candidate
			result.Accepted = true
			return result, nil

		case Retry:
			previous = candidate
			feedback = verdict.Reason

		case Stop:
			return result, fmt.Errorf(
				"Validation stopped after %d iterations: %s",
				iteration, verdict.Reason,
			)
		}
	}

	return result, fmt.Errorf("Iteration limit reached")
}
