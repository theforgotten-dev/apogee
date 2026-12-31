//go:build !cgo

package validation

import "testing"

func TestStructuralUnavailable(t *testing.T) {
	verdict, err := ValidatePythonStructure(
		"def multiply(a, b):\n    return a * b",
	)

	if err == nil || verdict.Valid {
		t.Fatal("Unverified source must not be accepted")
	}

	t.Logf("Protection active: %v", err)
}
