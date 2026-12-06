package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// apiClient calls an OpenAI-compatible /v1/chat/completions endpoint.
// mlx_lm.server uses that path and the model loaded at startup.
// chat streams tokens to log: harmony analysis (and delta.reasoning) as
// "thinking", the final channel as "output".
type apiClient struct {
	endpoint   string
	model      string
	maxTokens  int
	reasoning  string
	stop       []string
	log        io.Writer
	httpClient *http.Client
	now        func() time.Time
}

type usage struct {
	InputTokens     int
	OutputTokens    int
	ReasoningTokens int
	TokensPerSecond float64
}

func (u usage) String() string {
	s := fmt.Sprintf("in %d out %d", u.InputTokens, u.OutputTokens)
	if u.ReasoningTokens > 0 {
		s += fmt.Sprintf(" reasoning %d", u.ReasoningTokens)
	}
	if u.TokensPerSecond > 0 {
		s += fmt.Sprintf(" %.1f tok/s", u.TokensPerSecond)
	}
	return s
}

func withTPS(u usage, first, last time.Time) usage {
	if u.OutputTokens > 0 && last.After(first) {
		u.TokensPerSecond = float64(u.OutputTokens) / last.Sub(first).Seconds()
	}
	return u
}

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type streamOptions struct {
	IncludeUsage bool `json:"include_usage"`
}

type chatRequest struct {
	Model              string            `json:"model,omitempty"`
	Messages           []chatMessage     `json:"messages"`
	MaxTokens          int               `json:"max_tokens"`
	Temperature        float64           `json:"temperature"`
	Stream             bool              `json:"stream,omitempty"`
	StreamOptions      *streamOptions    `json:"stream_options,omitempty"`
	ChatTemplateKwargs map[string]string `json:"chat_template_kwargs,omitempty"`
	Stop               []string          `json:"stop,omitempty"`
}

type chatResponse struct {
	Error   json.RawMessage `json:"error"`
	Choices []struct {
		FinishReason string `json:"finish_reason"`
		Message      struct {
			Content   string `json:"content"`
			Reasoning string `json:"reasoning"`
		} `json:"message"`
	} `json:"choices"`
	Usage json.RawMessage `json:"usage"`
}

type streamChunk struct {
	Error   json.RawMessage `json:"error"`
	Choices []struct {
		FinishReason *string `json:"finish_reason"`
		Delta        struct {
			Content          string `json:"content"`
			Reasoning        string `json:"reasoning"`
			ReasoningContent string `json:"reasoning_content"`
		} `json:"delta"`
		Message struct {
			Content   string `json:"content"`
			Reasoning string `json:"reasoning"`
		} `json:"message"`
	} `json:"choices"`
	Usage json.RawMessage `json:"usage"`
}

func (c *apiClient) clock() time.Time {
	if c.now != nil {
		return c.now()
	}
	return time.Now()
}

func (c *apiClient) chat(ctx context.Context, system, input string) (string, usage, error) {
	messages := make([]chatMessage, 0, 2)
	if strings.TrimSpace(system) != "" {
		messages = append(messages, chatMessage{Role: "system", Content: system})
	}
	messages = append(messages, chatMessage{Role: "user", Content: input})
	reqBody := chatRequest{
		Model:         c.model,
		Messages:      messages,
		MaxTokens:     c.maxTokens,
		Temperature:   0,
		Stream:        true,
		StreamOptions: &streamOptions{IncludeUsage: true},
	}
	if c.reasoning != "" {
		reqBody.ChatTemplateKwargs = map[string]string{"reasoning_effort": c.reasoning}
	}
	if len(c.stop) > 0 {
		reqBody.Stop = c.stop
	}
	body, err := json.Marshal(reqBody)
	if err != nil {
		return "", usage{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(body))
	if err != nil {
		return "", usage{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return "", usage{}, ctx.Err()
		}
		return "", usage{}, fmt.Errorf("%s に接続できない。先に blum8 へポートフォワードする: %w", c.endpoint, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, readErr := io.ReadAll(resp.Body)
		if readErr != nil {
			if ctx.Err() != nil {
				return "", usage{}, ctx.Err()
			}
			return "", usage{}, readErr
		}
		return "", usage{}, fmt.Errorf("API が %s を返した: %s", resp.Status, trimBody(raw))
	}
	br := bufio.NewReader(resp.Body)
	peek, _ := br.Peek(64)
	if isSSE(resp.Header.Get("Content-Type"), peek) {
		return c.readStream(ctx, br)
	}
	raw, err := io.ReadAll(br)
	if err != nil {
		if ctx.Err() != nil {
			return "", usage{}, ctx.Err()
		}
		return "", usage{}, err
	}
	return c.parseCompletion(raw)
}

func isSSE(contentType string, peek []byte) bool {
	if strings.Contains(strings.ToLower(contentType), "text/event-stream") {
		return true
	}
	s := strings.TrimLeft(string(peek), " \t\r\n")
	return strings.HasPrefix(s, "data:") || strings.HasPrefix(s, ":")
}

var errStreamDone = errors.New("stream done")

type streamState struct {
	view      *channelStream
	raw       strings.Builder
	stats     usage
	finish    string
	sawFinish bool
	first     time.Time
	last      time.Time
}

func (c *apiClient) readStream(ctx context.Context, r io.Reader) (string, usage, error) {
	st := &streamState{view: newChannelStream(c.log)}
	br := bufio.NewReader(r)
	var streamErr error
	for {
		line, err := br.ReadString('\n')
		line = strings.TrimRight(line, "\r\n")
		if line != "" {
			if perr := st.consume(line, c); perr != nil {
				if !errors.Is(perr, errStreamDone) {
					streamErr = perr
				}
				break
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			streamErr = err
			break
		}
	}
	text := visibleReply(st.raw.String())
	st.view.finish()
	stats := withTPS(st.stats, st.first, st.last)
	if ctx.Err() != nil {
		return text, stats, ctx.Err()
	}
	if streamErr != nil {
		return text, stats, streamErr
	}
	if text == "" {
		return "", stats, fmt.Errorf("API の応答に本文がない: %s", trimBody([]byte(st.raw.String())))
	}
	if !st.sawFinish {
		return text, stats, fmt.Errorf("ストリームが途中で切れた")
	}
	if st.finish == "length" || (c.maxTokens > 0 && stats.OutputTokens >= c.maxTokens) {
		return text, stats, fmt.Errorf("出力が max_tokens=%d で切れた", c.maxTokens)
	}
	return text, stats, nil
}

func (st *streamState) consume(line string, c *apiClient) error {
	if strings.HasPrefix(line, ":") {
		notePrefill(c.log, line)
		return nil
	}
	if !strings.HasPrefix(line, "data:") {
		return nil
	}
	data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
	if data == "" {
		return nil
	}
	if data == "[DONE]" {
		if st.finish == "" {
			st.finish = "stop"
		}
		st.sawFinish = true
		return errStreamDone
	}
	var chunk streamChunk
	if err := json.Unmarshal([]byte(data), &chunk); err != nil {
		return fmt.Errorf("API のストリームを読めない: %w", err)
	}
	if msg := apiError(chunk.Error); msg != "" {
		return fmt.Errorf("API エラー: %s", msg)
	}
	applyUsage(&st.stats, chunk.Usage)
	if len(chunk.Choices) == 0 {
		return nil
	}
	choice := chunk.Choices[0]
	if choice.FinishReason != nil && *choice.FinishReason != "" {
		st.finish = *choice.FinishReason
		st.sawFinish = true
	}
	content := choice.Delta.Content
	reasoning := choice.Delta.Reasoning
	if reasoning == "" {
		reasoning = choice.Delta.ReasoningContent
	}
	if content == "" {
		content = choice.Message.Content
	}
	if reasoning == "" {
		reasoning = choice.Message.Reasoning
	}
	if content == "" && reasoning == "" {
		return nil
	}
	now := c.clock()
	if st.first.IsZero() {
		st.first = now
	}
	st.last = now
	if reasoning != "" {
		st.view.addReasoning(reasoning)
	}
	if content != "" {
		st.raw.WriteString(content)
		st.view.feed(content)
	}
	return nil
}

func notePrefill(w io.Writer, line string) {
	if w == nil {
		return
	}
	rest := strings.TrimSpace(strings.TrimPrefix(line, ":"))
	if !strings.HasPrefix(rest, "keepalive") {
		return
	}
	rest = strings.TrimSpace(strings.TrimPrefix(rest, "keepalive"))
	if rest == "" {
		return
	}
	fmt.Fprintf(w, "prefill %s\n", rest)
}

func (c *apiClient) parseCompletion(raw []byte) (string, usage, error) {
	var parsed chatResponse
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", usage{}, fmt.Errorf("API の応答を読めない: %w: %s", err, trimBody(raw))
	}
	if msg := apiError(parsed.Error); msg != "" {
		return "", usage{}, fmt.Errorf("API エラー: %s", msg)
	}
	if len(parsed.Choices) == 0 {
		return "", usage{}, fmt.Errorf("API の応答に choices がない: %s", trimBody(raw))
	}
	choice := parsed.Choices[0]
	var stats usage
	applyUsage(&stats, parsed.Usage)
	view := newChannelStream(c.log)
	if choice.Message.Reasoning != "" {
		view.addReasoning(choice.Message.Reasoning)
	}
	view.feed(choice.Message.Content)
	view.finish()
	text := visibleReply(choice.Message.Content)
	if text == "" {
		return "", stats, fmt.Errorf("API の応答に本文がない: %s", trimBody(raw))
	}
	if choice.FinishReason == "length" || (c.maxTokens > 0 && stats.OutputTokens >= c.maxTokens) {
		return text, stats, fmt.Errorf("出力が max_tokens=%d で切れた", c.maxTokens)
	}
	return text, stats, nil
}

func applyUsage(stats *usage, raw json.RawMessage) {
	if len(raw) == 0 || string(raw) == "null" {
		return
	}
	var parsed struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		Details          struct {
			ReasoningTokens int `json:"reasoning_tokens"`
		} `json:"completion_tokens_details"`
	}
	if json.Unmarshal(raw, &parsed) != nil {
		return
	}
	stats.InputTokens = parsed.PromptTokens
	stats.OutputTokens = parsed.CompletionTokens
	stats.ReasoningTokens = parsed.Details.ReasoningTokens
}

func apiError(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return text
	}
	var obj struct {
		Message string `json:"message"`
	}
	if json.Unmarshal(raw, &obj) == nil && obj.Message != "" {
		return obj.Message
	}
	return strings.TrimSpace(string(raw))
}

// visibleReply keeps the gpt-oss final channel and drops the analysis channel.
// mlx_lm.server sometimes returns both inside message.content. Tags such as
// <|constrain|> may sit between the channel name and <|message|>.
func visibleReply(content string) string {
	const channel = "<|channel|>final"
	search := content
	for {
		i := strings.LastIndex(search, channel)
		if i < 0 {
			break
		}
		rest := search[i+len(channel):]
		if strings.HasPrefix(rest, "<|") {
			const msg = "<|message|>"
			j := strings.Index(rest, msg)
			if j < 0 {
				return ""
			}
			rest = rest[j+len(msg):]
			if k := strings.Index(rest, "<|"); k >= 0 {
				rest = rest[:k]
			}
			return strings.TrimSpace(rest)
		}
		search = search[:i]
	}
	if strings.Contains(content, "<|channel|>") || strings.Contains(content, "<|message|>") {
		return ""
	}
	return strings.TrimSpace(content)
}

// channelStream prints harmony channels as they arrive. analysis is thinking,
// final is output, and any other channel keeps its name. Tags may split
// across chunks. The saved translation still comes from visibleReply.
type channelStream struct {
	w          io.Writer
	buf        string
	phase      streamPhase
	channel    string
	label      string
	sawChannel bool
	final      strings.Builder
	plain      strings.Builder
	done       bool
}

type streamPhase int

const (
	phasePlain streamPhase = iota
	phaseTag
	phaseName
	phaseBody
	phaseSkip
)

func newChannelStream(w io.Writer) *channelStream {
	if w == nil {
		w = io.Discard
	}
	return &channelStream{w: w}
}

func (s *channelStream) addReasoning(text string) {
	s.show("thinking", text)
}

func (s *channelStream) feed(text string) {
	if s.done || text == "" {
		return
	}
	s.buf += text
	s.drain()
}

func (s *channelStream) drain() {
	for s.buf != "" {
		if s.phase == phaseTag {
			end := strings.Index(s.buf, "|>")
			if end < 0 {
				return
			}
			tag := s.buf[:end]
			s.buf = s.buf[end+2:]
			tag = strings.TrimPrefix(tag, "<|")
			s.onTag(tag)
			continue
		}
		i := strings.Index(s.buf, "<|")
		if i < 0 {
			if strings.HasSuffix(s.buf, "<") {
				s.take(s.buf[:len(s.buf)-1])
				s.buf = "<"
				return
			}
			s.take(s.buf)
			s.buf = ""
			return
		}
		if i > 0 {
			s.take(s.buf[:i])
		}
		s.buf = s.buf[i:]
		s.phase = phaseTag
	}
}

func (s *channelStream) onTag(tag string) {
	switch tag {
	case "channel":
		s.sawChannel = true
		s.channel = ""
		s.phase = phaseName
	case "message":
		s.sawChannel = true
		s.channel = strings.TrimSpace(s.channel)
		if channelLabel(s.channel) == "output" {
			s.final.Reset()
		}
		s.phase = phaseBody
	default:
		s.channel = strings.TrimSpace(s.channel)
		s.phase = phaseSkip
	}
}

func channelLabel(name string) string {
	switch strings.TrimSpace(name) {
	case "", "final":
		return "output"
	case "analysis":
		return "thinking"
	default:
		return strings.TrimSpace(name)
	}
}

func (s *channelStream) take(text string) {
	if text == "" {
		return
	}
	switch s.phase {
	case phasePlain:
		s.plain.WriteString(text)
		s.show("output", text)
	case phaseName:
		s.channel += text
	case phaseBody:
		if channelLabel(s.channel) == "output" {
			s.final.WriteString(text)
		}
		s.show(channelLabel(s.channel), text)
	default:
	}
}

func (s *channelStream) show(label, text string) {
	if text == "" {
		return
	}
	if label != s.label {
		if s.label != "" {
			fmt.Fprintln(s.w)
		}
		fmt.Fprintf(s.w, "%s: ", label)
		s.label = label
	}
	fmt.Fprint(s.w, text)
}

func (s *channelStream) finish() string {
	if !s.done {
		s.done = true
		if s.phase == phaseTag && !s.sawChannel {
			s.phase = phasePlain
		}
		if s.phase != phaseTag {
			s.take(s.buf)
		}
		s.buf = ""
		if s.label != "" {
			fmt.Fprintln(s.w)
			s.label = ""
		}
	}
	if s.sawChannel {
		return strings.TrimSpace(s.final.String())
	}
	return strings.TrimSpace(s.plain.String())
}

func trimBody(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 800 {
		return s[:800] + "…"
	}
	return s
}

func (c *apiClient) withLog(w io.Writer) *apiClient {
	next := *c
	if w == nil {
		w = io.Discard
	}
	next.log = w
	return &next
}

func newAPIClient(endpoint, model string, maxTokens int, reasoning string, timeout time.Duration, log io.Writer) *apiClient {
	if log == nil {
		log = io.Discard
	}
	return &apiClient{
		endpoint:  endpoint,
		model:     model,
		maxTokens: maxTokens,
		reasoning: reasoning,
		log:       log,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}
