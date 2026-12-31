package provider

import (
	"context"
	"os"
	"testing"
	"time"
)

func TestDiscoverOllamaLive(t *testing.T) {
	if os.Getenv("APOGEE_OLLAMA_LIVE") != "1" {
		t.Skip("Live Ollama testing disabled")
	}

	tests := []struct {
		name     string
		endpoint string
		model    string
		thinking bool
	}{
		{"CUDA", "http://127.0.0.1:11435", "qwen3.5-4b:q4-32k", true},
		{"Vulkan", "http://127.0.0.1:11434", "qwen2.5-coder:7b-instruct-q5_K_M", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
			defer cancel()

			client := NewClient(tt.endpoint, tt.model, WithWire(WireOllama))

			info, err := client.Discover(ctx)
			if err != nil {
				t.Fatal(err)
			}

			t.Logf("Model=%s Context=%d Resolution=%v",
				info.ActiveModel, info.ContextWindow, info.Resolution)

			t.Logf("Thinking=%v Dialect=%v Efforts=%v Models=%d",
				info.EffortSupport.Supported,
				info.EffortSupport.Dialect,
				info.EffortSupport.Efforts,
				len(info.AvailableModels))

			if info.ActiveModel != tt.model {
				t.Fatalf("Unexpected active model: %s", info.ActiveModel)
			}

			if len(info.AvailableModels) == 0 {
				t.Fatal("No installed models discovered")
			}

			if info.EffortSupport.Supported != tt.thinking {
				t.Fatal("Unexpected thinking capability")
			}
		})
	}
}
