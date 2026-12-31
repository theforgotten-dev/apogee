//go:build cgo

package validation

import "testing"

func TestPythonStructure(t *testing.T) {
	tests := []struct {
		name   string
		source string
		valid  bool
	}{
		{"valid", "def multiply(a, b):\n    return a * b", true},
		{"missing_colon", "def multiply(a, b)\n    return a * b", false},
		{"incomplete", "def multiply(a, b):", false},
		{"unclosed", "def multiply(a, b", false},
		{"empty", "", false},
		{"logic_error", "def multiply(a, b):\n    return a + b", true},
		{"class_method", "class Calculator:\n    def multiply(self, a, b):\n        return a * b", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ValidatePythonStructure(tt.source)
			if err != nil {
				t.Fatal(err)
			}

			t.Logf("Valid=%v Reason=%s", result.Valid, result.Reason)

			if result.Valid != tt.valid {
				t.Fatalf("Expected %v, got %v", tt.valid, result.Valid)
			}
		})
	}
}
