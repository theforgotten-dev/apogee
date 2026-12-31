package provider

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
)

type ollamaCodec struct {
	client *Client
}

func (o *ollamaCodec) path() string {
	return "/api/chat"
}

func (o *ollamaCodec) headers(apiKey string) map[string]string {
	if apiKey == "" {
		return nil
	}
	return map[string]string{
		"Authorization": "Bearer " + apiKey,
	}
}

func (o *ollamaCodec) encode(req Request) ([]byte, sentRequest, error) {
	if req.ContextWindow < 0 {
		return nil, sentRequest{}, fmt.Errorf("invalid context window: %d", req.ContextWindow)
	}

	var numCtx *int
	if req.ContextWindow > 0 {
		numCtx = &req.ContextWindow
	}

	body := ollamaRequest{
		Model:    req.Model,
		Stream:   req.Stream,
		Messages: make([]ollamaMessage, 0, len(req.Messages)),
		Options: ollamaOptions{
			NumCtx:        numCtx,
			Temperature:   req.Sampling.Temperature,
			TopP:          req.Sampling.TopP,
			TopK:          req.Sampling.TopK,
			RepeatPenalty: req.Sampling.RepeatPenalty,
			NumPredict:    req.Sampling.MaxTokens,
		},
	}

	if req.EffortDialect != EffortDialectOff &&
		isNamedEffort(req.ThinkingEffort) {
		think := req.ThinkingEffort != EffortOff &&
			req.ThinkingEffort != EffortNone
		body.Think = &think
	}

	toolNames := make(map[string]string)

	for _, msg := range req.Messages {
		m := ollamaMessage{
			Role:       msg.Role,
			Content:    msg.Content,
			ToolCallID: msg.ToolCallID,
		}

		for _, img := range msg.Images {
			m.Images = append(m.Images,
				base64.StdEncoding.EncodeToString(img.Data))
		}

		for i, call := range msg.ToolCalls {
			args := json.RawMessage(call.Function.Arguments)

			var object map[string]json.RawMessage
			if err := json.Unmarshal(args, &object); err != nil ||
				object == nil {
				return nil, sentRequest{},
					fmt.Errorf("invalid arguments for tool %q",
						call.Function.Name)
			}

			index := i

			m.ToolCalls = append(m.ToolCalls, ollamaToolCall{
				ID: call.ID,
				Function: ollamaFunction{
					Index:     &index,
					Name:      call.Function.Name,
					Arguments: args,
				},
			})

			if call.ID != "" {
				toolNames[call.ID] = call.Function.Name
			}
		}

		if msg.Role == "tool" {
			name, exists := toolNames[msg.ToolCallID]
			if !exists {
				return nil, sentRequest{},
					fmt.Errorf("unmatched tool result: %q",
						msg.ToolCallID)
			}
			m.ToolName = name
		}

		body.Messages = append(body.Messages, m)
	}

	for _, tool := range req.Tools {
		body.Tools = append(body.Tools, chatTool{
			Type:     "function",
			Function: chatToolFunction(tool),
		})
	}

	data, err := json.Marshal(body)
	if err != nil {
		return nil, sentRequest{}, err
	}

	return data, sentRequest{
		carriesEffort: body.Think != nil,
	}, nil
}
