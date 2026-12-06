package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
	if !strings.Contains(help, `default "plamo-3-translate-31b"`) {
		t.Fatalf("model default missing:\n%s", help)
	}
	if !strings.Contains(help, "-batch") || !strings.Contains(help, "パスは original/") {
		t.Fatalf("batch or path help missing:\n%s", help)
	}
	if !strings.Contains(help, "-jobs") || !strings.Contains(help, "(default 1)") {
		t.Fatalf("jobs default missing:\n%s", help)
	}
	if !strings.Contains(help, "-throttle") || !strings.Contains(help, "0 で待たない") {
		t.Fatalf("throttle help missing:\n%s", help)
	}
	if strings.Contains(help, `(default "high")`) {
		t.Fatalf("reasoning should default empty:\n%s", help)
	}
}

func TestOutFlag(t *testing.T) {
	ctx := context.Background()
	err := run(ctx, []string{"-out", "x.md", "-dry-run", "capabilities/version-control"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-out と -dry-run") {
		t.Fatalf("dry-run conflict: %v", err)
	}
	err = run(ctx, []string{"-fail-out", "bad", "-dry-run", "capabilities/version-control"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-fail-out と -dry-run") {
		t.Fatalf("fail-out with dry-run: %v", err)
	}
	dir := t.TempDir()
	err = run(ctx, []string{"-out", dir, "-fail-out", dir, "capabilities/version-control"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "別のディレクトリ") {
		t.Fatalf("same dir: %v", err)
	}
	file := filepath.Join(t.TempDir(), "not-dir")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	err = run(ctx, []string{"-out", file, "capabilities/version-control"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-out はディレクトリ") {
		t.Fatalf("out file: %v", err)
	}
	err = run(ctx, []string{"-fail-out", file, "capabilities/version-control"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-fail-out はディレクトリ") {
		t.Fatalf("fail-out file: %v", err)
	}
	err = run(ctx, []string{"-batch", "-1", "capabilities/version-control"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-batch は 0 以上") {
		t.Fatalf("negative batch: %v", err)
	}
	err = run(ctx, []string{"-jobs", "0", "capabilities/version-control"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-jobs は 1 以上") {
		t.Fatalf("jobs: %v", err)
	}
	err = run(ctx, []string{"-throttle", "-0.1", "capabilities/version-control"}, io.Discard, io.Discard)
	if err == nil || !strings.Contains(err.Error(), "-throttle は 0 以上") {
		t.Fatalf("throttle: %v", err)
	}
}

func TestThrottleAfterJob(t *testing.T) {
	var got time.Duration
	old := waitFn
	waitFn = func(ctx context.Context, d time.Duration) error {
		got = d
		return nil
	}
	t.Cleanup(func() { waitFn = old })

	var stderr strings.Builder
	if err := throttleAfter(context.Background(), "version-control", "headline", 2*time.Second, 0.5, &stderr); err != nil {
		t.Fatal(err)
	}
	if got != time.Second {
		t.Fatalf("wait = %s", got)
	}
	if !strings.Contains(stderr.String(), "version-control: headline 1.0s 待機") {
		t.Fatalf("stderr = %q", stderr.String())
	}

	got = -1
	if err := throttleAfter(context.Background(), "version-control", "headline", 2*time.Second, 0, &stderr); err != nil {
		t.Fatal(err)
	}
	if got != -1 {
		t.Fatal("割合 0 で待った")
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := throttleAfter(ctx, "version-control", "headline", 2*time.Second, 1, io.Discard); err != nil {
		t.Fatalf("中断後に待った: %v", err)
	}

	waitFn = func(ctx context.Context, d time.Duration) error {
		return context.Canceled
	}
	err := throttleAfter(context.Background(), "version-control", "headline", time.Second, 1, io.Discard)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("待機中の中断: %v", err)
	}
}

func TestThrottlePerInference(t *testing.T) {
	var waits []time.Duration
	oldWait := waitFn
	oldNow := monoNow
	clock := time.Unix(0, 0)
	monoNow = func() time.Time { return clock }
	waitFn = func(ctx context.Context, d time.Duration) error {
		waits = append(waits, d)
		return nil
	}
	t.Cleanup(func() {
		waitFn = oldWait
		monoNow = oldNow
	})
	ch := &stepChatter{advance: func() { clock = clock.Add(2 * time.Second) }}
	var stderr strings.Builder
	text, err := translateSource(context.Background(), ch, "Hello.", 1, 0.5, false, "version-control", "headline", &stderr)
	if err != nil {
		t.Fatal(err)
	}
	if text != "訳です" {
		t.Fatalf("text = %q", text)
	}
	if ch.calls != 2 {
		t.Fatalf("calls = %d", ch.calls)
	}
	if len(waits) != 2 || waits[0] != time.Second || waits[1] != time.Second {
		t.Fatalf("waits = %v", waits)
	}
	if strings.Count(stderr.String(), "headline 1.0s 待機") != 2 {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestSaveFailedSeveralSlugs(t *testing.T) {
	root := t.TempDir()
	out := filepath.Join(root, "ok")
	fail := filepath.Join(root, "bad")
	raw := &fixedChatter{text: "これは訳ではない"}
	for _, slug := range []string{"alpha", "beta"} {
		writeFixture(t, root, slug)
		err := translateOne(context.Background(), raw, root, "capabilities/"+slug, 0, 0, 0, false, false, false, out, fail, io.Discard, io.Discard)
		if err == nil {
			t.Fatalf("%s を成功にした", slug)
		}
		saved := filepath.Join(fail, "capabilities-"+slug+"-1.md")
		body, err := os.ReadFile(saved)
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(body), "これは訳ではない") {
			t.Fatalf("%s saved = %q", slug, body)
		}
		if _, err := os.Stat(filepath.Join(root, "ja", "capabilities", slug, "index.md")); !os.IsNotExist(err) {
			t.Fatalf("%s の index.md を書いた: %v", slug, err)
		}
	}
	err := translateOne(context.Background(), raw, root, "capabilities/alpha", 0, 0, 0, false, false, false, out, fail, io.Discard, io.Discard)
	if err == nil {
		t.Fatal("再実行を成功にした")
	}
	if _, err := os.Stat(filepath.Join(fail, "capabilities-alpha-2.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatalf("失敗が -out に書かれた: %v", err)
	}
	first, err := os.ReadFile(filepath.Join(fail, "capabilities-alpha-1.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(first), "これは訳ではない") {
		t.Fatal("最初の失敗ファイルを上書きした")
	}
	ok := &fixedChatter{text: "これは成功した訳です"}
	if err := translateOne(context.Background(), ok, root, "capabilities/alpha", 0, 0, 0, false, false, true, out, fail, io.Discard, io.Discard); err != nil {
		t.Fatal(err)
	}
	saved, err := os.ReadFile(filepath.Join(out, "capabilities-alpha-1.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(saved), "これは成功した訳です") {
		t.Fatalf("success = %q", saved)
	}
	if _, err := os.Stat(filepath.Join(fail, "capabilities-alpha-3.md")); !os.IsNotExist(err) {
		t.Fatalf("成功が -fail-out に書かれた: %v", err)
	}
}

func writeFixture(t *testing.T, root, slug string) {
	t.Helper()
	dir := filepath.Join(root, "original", "capabilities", slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	doc := "---\ntitle: \"T\"\nslug: " + slug + "\nheadline: \"Hello there.\"\nsummary: \"Use [Git](https://git-scm.com).\"\n---\n\nSee [the guide](https://example.com).\n"
	if err := os.WriteFile(filepath.Join(dir, "index.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestSaveFailedAndSkipCheck(t *testing.T) {
	root, err := findRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	fail := t.TempDir()
	raw := &fixedChatter{text: "これは訳ではない"}
	err = translateOne(context.Background(), raw, root, "capabilities/version-control", 2, 0, 0, false, false, false, out, fail, io.Discard, io.Discard)
	if err == nil {
		t.Fatal("検査落ちを成功にした")
	}
	firstPath := filepath.Join(fail, "capabilities-version-control-1.md")
	first, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(first), "これは訳ではない") {
		t.Fatalf("saved = %q", first)
	}
	art, err := loadArticle(root, "capabilities/version-control")
	if err != nil {
		t.Fatal(err)
	}
	if raw.calls != translationCalls(art) {
		t.Fatalf("calls = %d, want %d", raw.calls, translationCalls(art))
	}
	err = translateOne(context.Background(), raw, root, "capabilities/version-control", 0, 0, 0, false, false, false, out, fail, io.Discard, io.Discard)
	if err == nil {
		t.Fatal("2回目を成功にした")
	}
	secondPath := filepath.Join(fail, "capabilities-version-control-2.md")
	second, err := os.ReadFile(secondPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(second), "これは訳ではない") {
		t.Fatalf("second = %q", second)
	}
	again, err := os.ReadFile(firstPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(again) != string(first) {
		t.Fatal("最初の失敗ファイルを上書きした")
	}

	parsed := &fixedChatter{text: "見出しです。<|plamo:tag|>"}
	var stdout strings.Builder
	err = translateOne(context.Background(), parsed, root, "capabilities/version-control", 2, 0, 0, true, false, true, "", "", &stdout, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.calls != translationCalls(art) {
		t.Fatalf("calls = %d, want %d", parsed.calls, translationCalls(art))
	}
	if parsed.inputs[0] != art.headline {
		t.Fatalf("headline input = %q", parsed.inputs[0])
	}
	if joinSourceBlocks(splitSourceBlocks(art.summary), blockTexts(splitSourceBlocks(art.summary))) != art.summary {
		t.Fatal("summary blocks do not rebuild the source")
	}
	bodyBlocks := splitSourceBlocks(art.body)
	gotBody := parsed.inputs[len(parsed.inputs)-len(bodyBlocks):]
	if joinSourceBlocks(bodyBlocks, blockTexts(bodyBlocks)) != art.body {
		t.Fatal("body blocks do not rebuild the source")
	}
	for i, block := range bodyBlocks {
		if gotBody[i] != block.text {
			t.Fatalf("body block %d = %q", i, gotBody[i])
		}
	}
	for _, system := range parsed.systems {
		if system != plamoSystem {
			t.Fatalf("system = %q", system)
		}
	}
	if strings.Contains(stdout.String(), "<|plamo") {
		t.Fatalf("stop marker leaked: %q", stdout.String())
	}
	if !strings.Contains(stdout.String(), "見出しです。") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

type stepChatter struct {
	calls   int
	advance func()
}

func (s *stepChatter) chat(ctx context.Context, system, input string) (string, usage, error) {
	s.calls++
	if s.advance != nil {
		s.advance()
	}
	if s.calls == 1 {
		return "", usage{}, errors.New("一時的な失敗")
	}
	return "訳です", usage{}, nil
}

type fixedChatter struct {
	text    string
	calls   int
	systems []string
	inputs  []string
}

func translationCalls(a article) int {
	n := 0
	if strings.TrimSpace(a.headline) != "" {
		n++
	}
	n += len(splitSourceBlocks(a.summary))
	n += len(splitSourceBlocks(a.subhead))
	n += len(splitSourceBlocks(a.body))
	return n
}

func blockTexts(blocks []sourceBlock) []string {
	texts := make([]string, len(blocks))
	for i, block := range blocks {
		texts[i] = block.text
	}
	return texts
}

func (f *fixedChatter) chat(ctx context.Context, system, input string) (string, usage, error) {
	f.calls++
	f.systems = append(f.systems, system)
	f.inputs = append(f.inputs, input)
	return f.text, usage{}, nil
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

func TestPlamoRequestMatchesCurlShape(t *testing.T) {
	var got chatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("content-type = %s", r.Header.Get("Content-Type"))
		}
		if err := json.NewDecoder(r.Body).Decode(&got); err != nil {
			t.Errorf("decode: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"finish_reason":"stop","message":{"role":"assistant","content":"素早い茶色の狐は怠惰な犬を飛び越える。"}}],"usage":{"prompt_tokens":20,"completion_tokens":15}}`))
	}))
	defer server.Close()

	client := newAPIClient(server.URL+"/v1/chat/completions", "plamo-3-translate-31b", 128, "", time.Second, io.Discard)
	client.stop = plamoStop
	text, _, err := client.chat(context.Background(), plamoSystem, plamoPing)
	if err != nil {
		t.Fatal(err)
	}
	if text != "素早い茶色の狐は怠惰な犬を飛び越える。" {
		t.Fatalf("text = %q", text)
	}
	if got.Model != "plamo-3-translate-31b" {
		t.Fatalf("model = %q", got.Model)
	}
	if len(got.Messages) != 2 || got.Messages[0].Role != "system" || got.Messages[0].Content != plamoSystem {
		t.Fatalf("system = %#v", got.Messages)
	}
	if got.Messages[1].Role != "user" || got.Messages[1].Content != plamoPing {
		t.Fatalf("user = %#v", got.Messages[1])
	}
	if got.Temperature != 0 || got.MaxTokens != 128 {
		t.Fatalf("request = %+v", got)
	}
	if got.ChatTemplateKwargs != nil {
		t.Fatalf("kwargs = %+v", got.ChatTemplateKwargs)
	}
	if !got.Stream || got.StreamOptions == nil || !got.StreamOptions.IncludeUsage {
		t.Fatalf("stream = %v options %+v", got.Stream, got.StreamOptions)
	}
	if strings.Join(got.Stop, "\n") != strings.Join(plamoStop, "\n") {
		t.Fatalf("stop = %#v", got.Stop)
	}
}

type failThenChatter struct {
	fails int
	text  string
	calls int
}

func (f *failThenChatter) chat(ctx context.Context, system, input string) (string, usage, error) {
	f.calls++
	if f.fails > 0 {
		f.fails--
		return "", usage{}, fmt.Errorf("接続できない")
	}
	return f.text, usage{}, nil
}

func TestTranslateOneRetriesTransportOnly(t *testing.T) {
	root, err := findRoot(".")
	if err != nil {
		t.Fatal(err)
	}
	art, err := loadArticle(root, "capabilities/version-control")
	if err != nil {
		t.Fatal(err)
	}
	ch := &failThenChatter{fails: 1, text: "見出しです。"}
	var stdout strings.Builder
	err = translateOne(context.Background(), ch, root, "capabilities/version-control", 2, 0, 0, true, false, true, "", "", &stdout, io.Discard)
	if err != nil {
		t.Fatal(err)
	}
	if ch.calls != translationCalls(art)+1 {
		t.Fatalf("calls = %d, want %d", ch.calls, translationCalls(art)+1)
	}
	if !strings.Contains(stdout.String(), "見出しです。") {
		t.Fatalf("stdout = %q", stdout.String())
	}
}

func TestTranslateSlugsParallel(t *testing.T) {
	started := make(chan string, 2)
	release := make(chan struct{})
	errCh := make(chan error, 1)
	go func() {
		errCh <- translateSlugs(context.Background(), []string{"a", "b"}, 2, func(ctx context.Context, slug string) error {
			started <- slug
			<-release
			return nil
		})
	}()
	got := map[string]bool{}
	for i := 0; i < 2; i++ {
		select {
		case slug := <-started:
			got[slug] = true
		case <-time.After(2 * time.Second):
			t.Fatal("2件が同時に始まらない")
		}
	}
	if len(got) != 2 {
		t.Fatalf("started = %v", got)
	}
	close(release)
	if err := <-errCh; err != nil {
		t.Fatal(err)
	}
}

func TestTranslateSlugsStaySerialWithinLimit(t *testing.T) {
	started := make(chan struct{}, 2)
	release := make(chan struct{})
	done := make(chan struct{})
	go func() {
		_ = translateSlugs(context.Background(), []string{"a", "b"}, 1, func(ctx context.Context, slug string) error {
			started <- struct{}{}
			<-release
			return nil
		})
		close(done)
	}()
	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("1件目が始まらない")
	}
	select {
	case <-started:
		t.Fatal("jobs=1 で2件目が始まった")
	case <-time.After(150 * time.Millisecond):
	}
	close(release)
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("終わらない")
	}
}

func TestStripPlamoTail(t *testing.T) {
	if got := stripPlamoTail("訳文です。<|plamo:tag|>"); got != "訳文です。" {
		t.Fatalf("%q", got)
	}
	if got := stripPlamoTail("訳文です。\n<|plamo:bos|>\n続き"); got != "訳文です。" {
		t.Fatalf("%q", got)
	}
	if got := stripPlamoTail("  訳文です。  "); got != "訳文です。" {
		t.Fatalf("%q", got)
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
		errCh <- translateOne(ctx, ch, root, "capabilities/version-control", 2, 0, 0, true, false, false, "", "", io.Discard, io.Discard)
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
