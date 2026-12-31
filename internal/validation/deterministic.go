package validation

import (
	"fmt"
	"math/big"
	"regexp"
	"strings"
)

var arithmeticTask = regexp.MustCompile(
	`(?i)^\s*(?:calculate\s+)?(-?\d+)\s*([+*×-])\s*(-?\d+)\s*[?.]?\s*$`,
)

func ValidateDeterministic(task, candidate string) (Verdict, bool) {
	match := arithmeticTask.FindStringSubmatch(task)
	if match == nil {
		return Verdict{}, false
	}

	a, _ := new(big.Int).SetString(match[1], 10)
	b, _ := new(big.Int).SetString(match[3], 10)
	expected := new(big.Int)

	switch match[2] {
	case "+":
		expected.Add(a, b)
	case "-":
		expected.Sub(a, b)
	case "*", "×":
		expected.Mul(a, b)
	}

	actual, ok := new(big.Int).SetString(
		strings.TrimSpace(candidate), 10,
	)

	if !ok || actual.Cmp(expected) != 0 {
		return Verdict{
			Valid: false,
			Reason: fmt.Sprintf(
				"Expected numerical result: %s", expected.String(),
			),
		}, true
	}

	return Verdict{Valid: true}, true
}
