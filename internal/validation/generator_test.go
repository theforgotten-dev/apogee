package validation

import (
	"context"
	"errors"
	"testing"

	"github.com/airiclenz/apogee/internal/provider"
)

type mockResponder struct {
	reply provider.RawResponse
	err   error
	req   provider.Request
}

func (m *mockResponder) Respond(
	ctx context.Context,
	req provider.Request,
) (provider.RawResponse, error) {
	m.req = req
	return m.reply, m.err
}

func TestGeneratorIntegrity(t *testing.T) {
	tests := []struct {
		name  string
		reply provider.RawResponse
		err   error
		valid bool
	}{
		{"complete", provider.RawResponse{
			Content: "4", FinishReason: "stop",
		}, nil, true},
		{"truncated", provider.RawResponse{
			Content: "4", FinishReason: "length",
		}, nil, false},
		{"empty", provider.RawResponse{
			FinishReason: "stop",
		}, nil, false},
		{"thinking_only", provider.RawResponse{
			Thinking: "The result is 4", FinishReason: "stop",
		}, nil, false},
		{"unknown_finish", provider.RawResponse{
			Content: "4",
		}, nil, false},
		{"unexpected_tool", provider.RawResponse{
			Content: "4", FinishReason: "stop",
			ToolCalls: []provider.ToolCall{{ID: "test"}},
		}, nil, false},
		{"transport_failure", provider.RawResponse{},
			errors.New("Connection failed"), false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client := &mockResponder{
				reply: tt.reply,
				err:   tt.err,
			}

			generate := NewGenerator(client, "test-model", 512)

			result, err := generate(
				context.Background(),
				"Calculate 2 + 2",
				"3",
				"Expected numerical result: 4",
			)

			if tt.valid {
				if err != nil || result != "4" {
					t.Fatalf("Unexpected result: %q %v", result, err)
				}
			} else if err == nil || result != "" {
				t.Fatal("Unsafe response was exposed")
			}

			if len(client.req.Messages) != 4 ||
				client.req.Messages[1].Content != "Calculate 2 + 2" ||
				client.req.Messages[2].Content != "3" ||
				client.req.Stream ||
				len(client.req.Tools) != 0 {
				t.Fatal("Invalid request context")
			}

			t.Logf("Accepted=%v Error=%v", err == nil, err)
		})
	}
}
