package validation

import (
	"context"
	"fmt"
	"strings"

	"github.com/airiclenz/apogee/internal/provider"
)

type Responder interface {
	Respond(context.Context, provider.Request) (provider.RawResponse, error)
}

func NewGenerator(client Responder, model string, maxTokens int) Generator {
	return func(
		ctx context.Context,
		task, previous, feedback string,
	) (string, error) {
		if client == nil || maxTokens <= 0 {
			return "", fmt.Errorf("Invalid generator configuration")
		}

		temperature := 0.0

		messages := []provider.Message{
			{
				Role: "system",
				Content: "Return a complete and correct result. " +
					"Preserve the original requirements. " +
					"Return only the requested artifact, without markdown fences.",
			},
			{
				Role:    "user",
				Content: task,
			},
		}

		if previous != "" {
			messages = append(messages,
				provider.Message{
					Role:    "assistant",
					Content: previous,
				},
				provider.Message{
					Role: "user",
					Content: "Correct the previous response. " +
						"Validation feedback:\n" + feedback,
				},
			)
		}

		reply, err := client.Respond(ctx, provider.Request{
			Model:    model,
			Messages: messages,
			Sampling: provider.Sampling{
				Temperature: &temperature,
				MaxTokens:   &maxTokens,
			},
			Stream: false,
		})

		if err != nil {
			return "", err
		}

		if reply.FinishReason != "stop" {
			fmt.Printf("INFERENCE_DIAG finish=%q prompt_tokens=%d completion_tokens=%d thinking_bytes=%d content_bytes=%d\n", reply.FinishReason, reply.Usage.PromptTokens, reply.Usage.CompletionTokens, len(reply.Thinking), len(reply.Content))
			return "", fmt.Errorf(
				"Unsafe finish reason: %q", reply.FinishReason,
			)
		}

		if len(reply.ToolCalls) > 0 {
			return "", fmt.Errorf("Unexpected tool calls")
		}

		if strings.TrimSpace(reply.Content) == "" {
			return "", fmt.Errorf("Empty candidate")
		}

		return reply.Content, nil
	}
}
