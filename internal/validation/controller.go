package validation

const MaxIterations = 10

type Decision uint8

const (
	Accept Decision = iota + 1
	Retry
	Stop
)

type Verdict struct {
	Valid  bool
	Reason string
}

type Result struct {
	Decision  Decision
	Iteration int
	Reason    string
}

func Evaluate(iteration int, verdict Verdict) Result {
	result := Result{
		Iteration: iteration,
		Reason:    verdict.Reason,
	}

	switch {
	case iteration < 1 || iteration > MaxIterations:
		result.Decision = Stop
		result.Reason = "Invalid iteration"
	case verdict.Valid:
		result.Decision = Accept
	case iteration >= MaxIterations:
		result.Decision = Stop
	default:
		result.Decision = Retry
	}

	return result
}
