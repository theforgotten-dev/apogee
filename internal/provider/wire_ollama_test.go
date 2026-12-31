package provider

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestOllamaCodecEffort(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name   string
		effort Effort
		want   bool
	}{
		{"disabled", EffortOff, false},
		{"none", EffortNone, false},
		{"low", EffortLow, true},
		{"medium", EffortMedium, true},
		{"high", EffortHigh, true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			codec := &ollamaCodec{}
			tokens := 1024

			body, sent, err := codec.encode(Request{
				Model:          "qwen3.5-4b:q4-32k",
				ThinkingEffort: tc.effort,
				Messages: []Message{
					{Role: "user", Content: "Calculate 2 + 2"},
				},
				Sampling: Sampling{
					MaxTokens: &tokens,
				},
			})

			if err != nil {
				t.Fatal(err)
			}

			var got ollamaRequest

			if err := json.Unmarshal(body, &got); err != nil {
				t.Fatal(err)
			}

			if got.Think == nil || *got.Think != tc.want {
				t.Fatalf("unexpected think: %s", body)
			}

			if !sent.carriesEffort {
				t.Fatal("missing effort metadata")
			}

			if got.Options.NumPredict == nil ||
				*got.Options.NumPredict != tokens {
				t.Fatal("incorrect token limit")
			}

			if got.Model != "qwen3.5-4b:q4-32k" ||
				len(got.Messages) != 1 ||
				got.Messages[0].Content != "Calculate 2 + 2" {
				t.Fatal("request context was altered")
			}

			if codec.path() != "/api/chat" {
				t.Fatal("incorrect native endpoint")
			}
		})
	}
}

func TestOllamaCodecDecode(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name  string
		body  string
		valid bool
	}{
		{"complete", `{"model":"qwen","message":{"content":"156"},"done":true,"done_reason":"stop"}`, true},
		{"incomplete", `{"message":{"content":"156"},"done":false}`, false},
		{"missing_reason", `{"done":true}`, false},
		{"invalid_json", `{"done":`, false},
		{"upstream_error", `{"error":"model unavailable"}`, false},
		{"valid_tool", `{"message":{"tool_calls":[{"id":"tc1","function":{"name":"multiply","arguments":{"a":12,"b":13}}}]},"done":true,"done_reason":"stop"}`, true},
		{"truncated_tool", `{"message":{"tool_calls":[{"id":"tc1","function":{"name":"multiply","arguments":{"a":12}}}]},"done":true,"done_reason":"length"}`, false},
		{"invalid_arguments", `{"message":{"tool_calls":[{"id":"tc1","function":{"name":"multiply","arguments":[]}}]},"done":true,"done_reason":"stop"}`, false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			codec := &ollamaCodec{}

			result, upstream, err := codec.decodeWhole(
				strings.NewReader(tc.body), sentRequest{},
			)

			valid := err == nil && upstream == nil

			if valid != tc.valid {
				t.Fatalf("valid=%v expected=%v error=%v upstream=%v",
					valid, tc.valid, err, upstream)
			}

			if !valid && len(result.ToolCalls) != 0 {
				t.Fatal("unsafe tool calls exposed")
			}

			if tc.name == "complete" && result.Content != "156" {
				t.Fatal("response content altered")
			}

			if tc.name == "valid_tool" {
				if result.FinishReason != "tool_calls" ||
					len(result.ToolCalls) != 1 ||
					result.ToolCalls[0].ID != "tc1" ||
					result.ToolCalls[0].Function.Name != "multiply" ||
					result.ToolCalls[0].Function.Arguments != `{"a":12,"b":13}` {
					t.Fatalf("incorrect tool response: %+v", result)
				}
			}
		})
	}
}

func TestOllamaCodecStream(t *testing.T) {
	t.Parallel()

	const tool = `{"message":{"tool_calls":[{"id":"tc1","function":{"index":0,"name":"multiply","arguments":{"a":12,"b":13}}}]},"done":false}`

	const done = `{"model":"qwen","done":true,"done_reason":"stop","prompt_eval_count":20,"eval_count":5}`

	cases := []struct {
		name    string
		body    string
		valid   bool
		tools   int
		content string
	}{
		{"complete", `{"message":{"content":"156"}}` + "\n" + done, true, 0, "156"},
		{"valid_tool", tool + "\n" + done, true, 1, ""},
		{"premature_eof", tool, false, 0, ""},
		{"duplicate_tool", tool + "\n" + tool + "\n" + done, false, 0, ""},
		{"invalid_json", tool + "\n" + `{broken}`, false, 0, ""},
		{"upstream_error", tool + "\n" + `{"error":"failed"}`, false, 0, ""},
		{"truncated_tool", tool + "\n" + `{"done":true,"done_reason":"length"}`, false, 0, ""},
		{"missing_reason", tool + "\n" + `{"done":true}`, false, 0, ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			codec := &ollamaCodec{}
			var events []Delta
			var content strings.Builder
			tools := 0
			terminals := 0

			codec.parseSSE(
				strings.NewReader(tc.body),
				sentRequest{},
				nil,
				func(d Delta) bool {
					events = append(events, d)

					switch d.Kind {
					case DeltaContent:
						content.WriteString(d.Content)
					case DeltaToolCall:
						tools++
					case DeltaDone, DeltaError:
						terminals++
					}

					return true
				},
			)

			if len(events) == 0 || terminals != 1 {
				t.Fatalf("invalid terminal count: %d", terminals)
			}

			last := events[len(events)-1]

			if tc.valid && last.Kind != DeltaDone {
				t.Fatalf("expected completion: %+v", last)
			}

			if !tc.valid && last.Kind != DeltaError {
				t.Fatalf("expected rejection: %+v", last)
			}

			if tools != tc.tools {
				t.Fatalf("tool calls=%d expected=%d", tools, tc.tools)
			}

			if content.String() != tc.content {
				t.Fatal("incorrect streamed content")
			}

			if tc.name == "valid_tool" {
				if last.FinishReason != "tool_calls" ||
					last.Usage == nil ||
					last.Usage.TotalTokens != 25 {
					t.Fatalf("incorrect completion metadata: %+v", last)
				}
			}
		})
	}
}
