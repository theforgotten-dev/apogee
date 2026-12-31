package provider

import (
	"encoding/json"
	"testing"
)

func TestOllamaContextWindow(t *testing.T) {
	tests := []struct {
		name    string
		window  int
		wantErr bool
	}{
		{"negative", -1, true},
		{"default", 0, false},
		{"context_4k", 4096, false},
		{"context_16k", 16384, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			codec := &ollamaCodec{}
			maxTokens := 1024

			raw, _, err := codec.encode(Request{
				Model:         "test-model",
				ContextWindow: tt.window,
				Sampling: Sampling{
					MaxTokens: &maxTokens,
				},
			})

			if tt.wantErr {
				if err == nil {
					t.Fatal("Expected invalid context error")
				}
				return
			}

			if err != nil {
				t.Fatal(err)
			}

			var body ollamaRequest
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Fatal(err)
			}

			if tt.window == 0 {
				if body.Options.NumCtx != nil {
					t.Fatal("Default context must be omitted")
				}
			} else if body.Options.NumCtx == nil ||
				*body.Options.NumCtx != tt.window {
				t.Fatal("Incorrect context window")
			}

			if body.Options.NumPredict == nil ||
				*body.Options.NumPredict != maxTokens {
				t.Fatal("Generation limit was altered")
			}

			t.Logf("Context=%d JSON=%s", tt.window, raw)
		})
	}
}
