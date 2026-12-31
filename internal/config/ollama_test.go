package config

import "testing"

func TestValidateOllamaWire(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		wire    string
		dialect string
		wantErr bool
	}{
		{"native_default", "ollama", "", false},
		{"native_auto", "ollama", "auto", false},
		{"native_explicit", "ollama", "ollama", false},
		{"native_disabled", "ollama", "off", false},
		{"reject_kwargs", "ollama", "kwargs", true},
		{"reject_openai", "ollama", "openai", true},
		{"reject_reasoning", "ollama", "reasoning", true},
		{"reject_unknown", "ollama", "bogus", true},
		{"reject_case", "Ollama", "", true},
		{"openai_native_mismatch", "openai", "ollama", true},
		{"anthropic_native_mismatch", "anthropic", "ollama", true},
		{"default_native_mismatch", "", "ollama", true},
		{"openai_unchanged", "openai", "kwargs", false},
		{"anthropic_unchanged", "anthropic", "", false},
		{"default_unchanged", "", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := ValidateServers([]ServerEntry{{
				Name:          "workstation",
				Endpoint:      "http://127.0.0.1:11435",
				Wire:          tt.wire,
				EffortDialect: tt.dialect,
			}})

			if (err != nil) != tt.wantErr {
				t.Fatalf(
					"wire=%q dialect=%q wantErr=%v got=%v",
					tt.wire, tt.dialect, tt.wantErr, err,
				)
			}
		})
	}
}
