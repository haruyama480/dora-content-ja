package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDefaultOutputFlags(t *testing.T) {
	var stderr strings.Builder
	if err := run(context.Background(), []string{"-h"}, io.Discard, &stderr); err != nil {
		t.Fatal(err)
	}
	help := stderr.String()
	if !strings.Contains(help, "-stream\n") || !strings.Contains(help, "(default true)") {
		t.Fatalf("stream default missing:\n%s", help)
	}
	if !strings.Contains(help, "-stats\n") {
		t.Fatalf("stats flag missing:\n%s", help)
	}
	statsHelp := help[strings.Index(help, "-stats"):]
	if i := strings.Index(statsHelp, "\n  -"); i >= 0 {
		statsHelp = statsHelp[:i]
	}
	if strings.Contains(statsHelp, "default true") {
		t.Fatalf("stats should default off:\n%s", statsHelp)
	}
}

func TestOutFlag(t *testing.T) {
	ctx := context.Background()
	err := run(ctx, []string{"-out", "x.md", "-dry-run", "-slug", "version-control"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-out と -dry-run") {
		t.Fatalf("dry-run conflict: %v", err)
	}
	err = run(ctx, []string{"-out", "x.md"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "記事が1件") {
		t.Fatalf("many slugs: %v", err)
	}
}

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

func TestChannelStreamMatchesVisibleReply(t *testing.T) {
	samples := []string{
		"そのままの訳です。",
		"<|channel|>analysis<|message|>The user says ping.<|end|><|start|>assistant<|channel|>final<|message|>pong",
		"<|channel|>analysis<|message|>only thinking",
		"<|channel|>final<|message|>こんにちは",
		"前置き<|channel|>final<|message|>本文<|end|>余り",
		"<|channel|>analysis<|message|>A<|end|><|channel|>final<|constrain|>json<|message|>B",
	}
	for _, raw := range samples {
		whole := newChannelStream(io.Discard)
		whole.feed(raw)
		if got := whole.finish(); got != visibleReply(raw) {
			t.Fatalf("whole %q: stream %q visible %q", raw, got, visibleReply(raw))
		}
		split := newChannelStream(io.Discard)
		for _, r := range raw {
			split.feed(string(r))
		}
		if got := split.finish(); got != visibleReply(raw) {
			t.Fatalf("split %q: stream %q visible %q", raw, got, visibleReply(raw))
		}
	}

	var log strings.Builder
	s := newChannelStream(&log)
	s.feed("<|channel|>analysis<|message|>The user says ping.<|end|><|start|>assistant<|channel|>final<|message|>pong")
	if got := s.finish(); got != "pong" {
		t.Fatalf("finish = %q", got)
	}
	want := "thinking: The user says ping.\noutput: pong\n"
	if log.String() != want {
		t.Fatalf("log = %q", log.String())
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
		w.Header().Set("Content-Type", "text/event-stream")
		events := []string{
			": keepalive 2048/4096",
			`{"choices":[{"delta":{"content":"<|channel|>analysis<|message|>下調べ"}}]}`,
			`{"choices":[{"delta":{"content":"<|end|><|start|>assistant<|channel|>final<|message|>こんにちは"}}]}`,
			`{"choices":[{"finish_reason":"stop","delta":{}}]}`,
			`{"choices":[],"usage":{"prompt_tokens":10,"completion_tokens":10,"completion_tokens_details":{"reasoning_tokens":4}}}`,
			"[DONE]",
		}
		for _, event := range events {
			if strings.HasPrefix(event, ":") {
				fmt.Fprintf(w, "%s\n\n", event)
				continue
			}
			fmt.Fprintf(w, "data: %s\n\n", event)
		}
	}))
	defer server.Close()

	var log strings.Builder
	client := newAPIClient(server.URL+"/v1/chat/completions", "", 256, "high", time.Second, &log)
	base := time.Unix(1_700_000_000, 0)
	var tick int
	client.now = func() time.Time {
		tick++
		return base.Add(time.Duration(tick) * time.Second)
	}
	text, stats, err := client.chat(context.Background(), "規則", "Hello")
	if err != nil {
		t.Fatal(err)
	}
	if text != "こんにちは" {
		t.Fatalf("text = %q", text)
	}
	if stats.InputTokens != 10 || stats.OutputTokens != 10 || stats.ReasoningTokens != 4 {
		t.Fatalf("stats = %+v", stats)
	}
	if stats.TokensPerSecond != 10 {
		t.Fatalf("tps = %v", stats.TokensPerSecond)
	}
	logged := log.String()
	if !strings.Contains(logged, "prefill 2048/4096\n") || !strings.Contains(logged, "thinking: 下調べ\n") || !strings.Contains(logged, "output: こんにちは\n") {
		t.Fatalf("log = %q", logged)
	}
	if !got.Stream || got.StreamOptions == nil || !got.StreamOptions.IncludeUsage {
		t.Fatalf("stream = %+v", got.StreamOptions)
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

func TestChatFallsBackToJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"choices": [{
				"finish_reason": "stop",
				"message": {"role": "assistant", "content": "<|channel|>final<|message|>こんにちは", "reasoning": "下調べ"}
			}],
			"usage": {"prompt_tokens": 10, "completion_tokens": 4}
		}`))
	}))
	defer server.Close()

	var log strings.Builder
	client := newAPIClient(server.URL+"/v1/chat/completions", "", 256, "high", time.Second, &log)
	text, stats, err := client.chat(context.Background(), "規則", "Hello")
	if err != nil {
		t.Fatal(err)
	}
	if text != "こんにちは" {
		t.Fatalf("text = %q", text)
	}
	if stats.InputTokens != 10 || stats.OutputTokens != 4 || stats.TokensPerSecond != 0 {
		t.Fatalf("stats = %+v", stats)
	}
	logged := log.String()
	if !strings.Contains(logged, "thinking: 下調べ\n") || !strings.Contains(logged, "output: こんにちは\n") {
		t.Fatalf("log = %q", logged)
	}
}

func TestChatStreamStopsOnLength(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"途中\"}}]}\n\n")
		fmt.Fprint(w, "data: {\"choices\":[{\"finish_reason\":\"length\",\"delta\":{}}],\"usage\":{\"prompt_tokens\":2,\"completion_tokens\":256}}\n\n")
		fmt.Fprint(w, "data: [DONE]\n\n")
	}))
	defer server.Close()

	client := newAPIClient(server.URL+"/v1/chat/completions", "", 256, "", time.Second, io.Discard)
	text, _, err := client.chat(context.Background(), "", "Hello")
	if err == nil || !strings.Contains(err.Error(), "max_tokens=256") {
		t.Fatalf("err = %v", err)
	}
	if text != "途中" {
		t.Fatalf("text = %q", text)
	}
}

func TestChatCancelClosesServerRequest(t *testing.T) {
	started := make(chan struct{})
	sawCancel := make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		fmt.Fprint(w, ": keepalive 1/2\n\n")
		w.(http.Flusher).Flush()
		close(started)
		<-r.Context().Done()
		close(sawCancel)
	}))
	defer server.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	client := newAPIClient(server.URL+"/v1/chat/completions", "", 256, "", 5*time.Second, io.Discard)
	errCh := make(chan error, 1)
	go func() {
		_, _, err := client.chat(ctx, "", "Hello")
		errCh <- err
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not start")
	}
	cancel()
	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("chat did not return")
	}
	select {
	case <-sawCancel:
	case <-time.After(2 * time.Second):
		t.Fatal("server did not see cancel")
	}
}

type cancelChatter struct {
	calls   int
	started chan struct{}
}

func (c *cancelChatter) chat(ctx context.Context, system, input string) (string, usage, error) {
	c.calls++
	select {
	case <-c.started:
	default:
		close(c.started)
	}
	<-ctx.Done()
	return "", usage{}, ctx.Err()
}

func TestTranslateOneDoesNotRetryAfterCancel(t *testing.T) {
	root, err := findRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	ch := &cancelChatter{started: make(chan struct{})}
	errCh := make(chan error, 1)
	go func() {
		errCh <- translateOne(ctx, ch, root, "", nil, "version-control", 2, true, false, "", io.Discard, io.Discard)
	}()
	select {
	case <-ch.started:
	case <-time.After(2 * time.Second):
		t.Fatal("chat did not start")
	}
	cancel()
	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("translateOne did not return")
	}
	if ch.calls != 1 {
		t.Fatalf("calls = %d", ch.calls)
	}
}
