package provider

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func (o *ollamaCodec) parseSSE(
	body io.Reader,
	_ sentRequest,
	toolFragment func(),
	yield func(Delta) bool,
) {
	acc := newReplyAccumulator(toolFragment, yield, nil)

	fail := func(message string) {
		acc.failLocal(Delta{
			Kind:  DeltaError,
			Err:   message,
			Fault: UpstreamFault{Class: FaultLocal},
		})
	}

	scanner := bufio.NewScanner(body)
	scanner.Buffer(make([]byte, 64<<10), maxResponseBodyBytes)

	seen := make(map[string]bool)
	model := ""

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" {
			continue
		}

		var r ollamaResponse

		if err := json.Unmarshal([]byte(line), &r); err != nil {
			fail(fmt.Sprintf("invalid Ollama NDJSON: %v", err))
			return
		}

		if r.Error != "" {
			acc.fail(Delta{
				Kind: DeltaError,
				Err:  r.Error,
			})
			return
		}

		if model == "" && r.Model != "" {
			model = r.Model
			acc.setModel(model)
		}

		if acc.text(Delta{
			Kind:    DeltaContent,
			Content: r.Message.Content,
		}, len(r.Message.Content)) {
			return
		}

		if acc.text(Delta{
			Kind:     DeltaThinking,
			Thinking: r.Message.Thinking,
		}, len(r.Message.Thinking)) {
			return
		}

		for _, call := range r.Message.ToolCalls {
			if call.ID == "" || call.Function.Name == "" ||
				seen[call.ID] {
				fail("invalid or duplicate Ollama tool identity")
				return
			}

			var object map[string]json.RawMessage

			if err := json.Unmarshal(
				call.Function.Arguments, &object,
			); err != nil || object == nil {
				fail("invalid Ollama tool arguments")
				return
			}

			seen[call.ID] = true

			var fragment sseToolCall
			fragment.ID = call.ID
			fragment.Index = call.Function.Index
			fragment.Function.Name = call.Function.Name
			fragment.Function.Arguments =
				string(call.Function.Arguments)

			if acc.foldCall(fragment) {
				return
			}
		}

		if r.Done {
			if r.DoneReason == "" {
				fail("missing Ollama finish reason")
				return
			}

			if len(seen) > 0 && r.DoneReason != "stop" {
				fail("unfinished Ollama tool calls")
				return
			}

			acc.setFinish(ollamaFinishReason(
				r.DoneReason, len(seen) > 0,
			))

			acc.setUsage(r.usage())
			acc.finish()
			return
		}
	}

	if err := scanner.Err(); err != nil {
		acc.fail(Delta{
			Kind:      DeltaError,
			Err:       fmt.Sprintf("Ollama stream read: %v", err),
			Retryable: isTransientReadError(err),
			Fault:     readFault(err),
		})
		return
	}

	acc.fail(Delta{
		Kind:      DeltaError,
		Err:       "Ollama stream ended before done:true",
		Retryable: true,
		Fault:     readFault(io.ErrUnexpectedEOF),
	})
}

var _ wireCodec = (*ollamaCodec)(nil)
