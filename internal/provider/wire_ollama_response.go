package provider

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/airiclenz/apogee/internal/boundedio"
)

func (r ollamaResponse) usage() Usage {
	return Usage{
		PromptTokens:       r.PromptEvalCount,
		CompletionTokens:   r.EvalCount,
		TotalTokens:        r.PromptEvalCount + r.EvalCount,
		CachedPromptTokens: r.PromptEvalCachedCount,
	}
}

func ollamaFinishReason(reason string, hasTools bool) string {
	if reason == "stop" && hasTools {
		return "tool_calls"
	}
	return reason
}

func (o *ollamaCodec) decodeWhole(
	body io.Reader, _ sentRequest,
) (RawResponse, *wireError, error) {
	var r ollamaResponse

	if err := boundedio.NewJSONDecoder(
		body, maxResponseBodyBytes,
	).Decode(&r); err != nil {
		return RawResponse{}, nil, err
	}

	if r.Error != "" {
		return RawResponse{}, &wireError{
			Message: r.Error,
		}, nil
	}

	if !r.Done || r.DoneReason == "" {
		return RawResponse{}, nil,
			fmt.Errorf("incomplete Ollama response")
	}

	if len(r.Message.Content)+len(r.Message.Thinking) >
		maxReplyTextBytes {
		return RawResponse{}, nil,
			fmt.Errorf("Ollama reply exceeds text limit")
	}

	if len(r.Message.ToolCalls) > maxOpenToolCalls {
		return RawResponse{}, nil,
			fmt.Errorf("Ollama reply exceeds tool call limit")
	}

	result := RawResponse{
		Model:    r.Model,
		Content:  r.Message.Content,
		Thinking: r.Message.Thinking,
		Usage:    r.usage(),
		FinishReason: ollamaFinishReason(
			r.DoneReason, len(r.Message.ToolCalls) > 0,
		),
	}

	totalArgs := 0
	seen := make(map[string]bool)

	if len(r.Message.ToolCalls) > 0 &&
		r.DoneReason != "stop" {
		return RawResponse{}, nil,
			fmt.Errorf("unfinished Ollama tool calls")
	}

	for _, call := range r.Message.ToolCalls {
		args := call.Function.Arguments
		totalArgs += len(args)

		if totalArgs > maxToolCallBytes {
			return RawResponse{}, nil,
				fmt.Errorf("Ollama tool arguments exceed limit")
		}

		var object map[string]json.RawMessage

		if err := json.Unmarshal(args, &object); err != nil ||
			object == nil {
			return RawResponse{}, nil,
				fmt.Errorf("invalid Ollama tool arguments")
		}

		if call.ID == "" || call.Function.Name == "" ||
			seen[call.ID] {
			return RawResponse{}, nil,
				fmt.Errorf("invalid or duplicate Ollama tool identity")
		}

		seen[call.ID] = true

		result.ToolCalls = append(result.ToolCalls, ToolCall{
			ID:   call.ID,
			Type: "function",
			Function: FunctionCall{
				Name:      call.Function.Name,
				Arguments: string(args),
			},
		})
	}

	return result, nil, nil
}
