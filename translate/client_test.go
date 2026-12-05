package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestVisibleReply(t *testing.T) {
	raw := "<|channel|>analysis<|message|>The user says ping.<|end|><|start|>assistant<|channel|>final<|message|>pong"
	if got := visibleReply(raw); got != "pong" {
		t.Fatalf("visibleReply = %q", got)
	}
	if got := visibleReply("そのままの訳です。"); got != "そのままの訳です。" {
		t.Fatalf("plain = %q", got)
	}
	if got := visibleReply("<|channel|>analysis<|message|>only thinking"); got != "" {
		t.Fatalf("analysis only = %q", got)
	}
}

func TestChatRequestUsesOpenAIShape(t *testing.T) {
	var got chatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"finish_reason": "stop",
				"message": {"role": "assistant", "content": "<|channel|>final<|message|>こんにちは"}
			}],
			"usage": {"prompt_tokens": 10, "completion_tokens": 4}
		}`))
	}))
	defer server.Close()

	client := newAPIClient(server.URL+"/v1/chat/completions", "", 256, "high", time.Second)
	text, stats, err := client.chat(context.Background(), "規則", "Hello")
	if err != nil {
		t.Fatal(err)
	}
	if text != "こんにちは" {
		t.Fatalf("text = %q", text)
	}
	if stats.InputTokens != 10 || stats.OutputTokens != 4 {
		t.Fatalf("stats = %+v", stats)
	}
	if got.Model != "" {
		t.Fatalf("model = %q", got.Model)
	}
	if got.MaxTokens != 256 || got.Temperature != 0 {
		t.Fatalf("request = %+v", got)
	}
	if got.ChatTemplateKwargs["reasoning_effort"] != "high" {
		t.Fatalf("kwargs = %+v", got.ChatTemplateKwargs)
	}
	if len(got.Messages) != 2 || got.Messages[0].Role != "system" || got.Messages[1].Role != "user" || got.Messages[1].Content != "Hello" {
		t.Fatalf("messages = %+v", got.Messages)
	}
}
