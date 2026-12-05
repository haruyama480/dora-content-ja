package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// apiClient calls an OpenAI-compatible /v1/chat/completions endpoint.
// mlx_lm.server uses that path and the model loaded at startup.
type apiClient struct {
	endpoint   string
	model      string
	maxTokens  int
	reasoning  string
	httpClient *http.Client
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

type chatMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type chatRequest struct {
	Model              string            `json:"model,omitempty"`
	Messages           []chatMessage     `json:"messages"`
	MaxTokens          int               `json:"max_tokens"`
	Temperature        float64           `json:"temperature"`
	ChatTemplateKwargs map[string]string `json:"chat_template_kwargs,omitempty"`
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
	Usage struct {
		PromptTokens     int `json:"prompt_tokens"`
		CompletionTokens int `json:"completion_tokens"`
		Details          struct {
			ReasoningTokens int `json:"reasoning_tokens"`
		} `json:"completion_tokens_details"`
	} `json:"usage"`
}

func (c *apiClient) chat(ctx context.Context, system, input string) (string, usage, error) {
	messages := make([]chatMessage, 0, 2)
	if strings.TrimSpace(system) != "" {
		messages = append(messages, chatMessage{Role: "system", Content: system})
	}
	messages = append(messages, chatMessage{Role: "user", Content: input})
	reqBody := chatRequest{
		Model:       c.model,
		Messages:    messages,
		MaxTokens:   c.maxTokens,
		Temperature: 0,
	}
	if c.reasoning != "" {
		reqBody.ChatTemplateKwargs = map[string]string{"reasoning_effort": c.reasoning}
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
		return "", usage{}, fmt.Errorf("%s に接続できない。先に blum8 へポートフォワードする: %w", c.endpoint, err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", usage{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return "", usage{}, fmt.Errorf("API が %s を返した: %s", resp.Status, trimBody(raw))
	}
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
	stats := usage{
		InputTokens:     parsed.Usage.PromptTokens,
		OutputTokens:    parsed.Usage.CompletionTokens,
		ReasoningTokens: parsed.Usage.Details.ReasoningTokens,
	}
	text := visibleReply(choice.Message.Content)
	if text == "" {
		return "", stats, fmt.Errorf("API の応答に本文がない: %s", trimBody(raw))
	}
	if choice.FinishReason == "length" || (c.maxTokens > 0 && stats.OutputTokens >= c.maxTokens) {
		return text, stats, fmt.Errorf("出力が max_tokens=%d で切れた", c.maxTokens)
	}
	return text, stats, nil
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
// mlx_lm.server sometimes returns both inside message.content.
func visibleReply(content string) string {
	const marker = "<|channel|>final<|message|>"
	if i := strings.LastIndex(content, marker); i >= 0 {
		content = content[i+len(marker):]
		if j := strings.Index(content, "<|"); j >= 0 {
			content = content[:j]
		}
		return strings.TrimSpace(content)
	}
	if strings.Contains(content, "<|channel|>") || strings.Contains(content, "<|message|>") {
		return ""
	}
	return strings.TrimSpace(content)
}

func trimBody(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) > 800 {
		return s[:800] + "…"
	}
	return s
}

func newAPIClient(endpoint, model string, maxTokens int, reasoning string, timeout time.Duration) *apiClient {
	return &apiClient{
		endpoint:  endpoint,
		model:     model,
		maxTokens: maxTokens,
		reasoning: reasoning,
		httpClient: &http.Client{
			Timeout: timeout,
		},
	}
}
