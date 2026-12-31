//go:build !cgo

package validation

import "errors"

func ValidatePythonStructure(source string) (Verdict, error) {
	return Verdict{}, errors.New(
		"Structural validation unavailable: CGO is disabled",
	)
}
