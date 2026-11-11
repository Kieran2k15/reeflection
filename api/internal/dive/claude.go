package dive

// Interface to the Claude Messages API
// https://docs.claude.com/en/api/messages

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

const (
	claudeURL       = "https://api.anthropic.com/v1/messages"
	claudeVersion   = "2023-06-01"
	claudeModel     = "claude-sonnet-5-5"
	claudeMaxTokens = 1000
	claudeThinking  = "between_tools"
	claudeTimeout   = 25 * time.Second
)

type ClaudeClient struct {
	apiKey string
	url    string
	client *http.Client
}

func NewClaudeClient(apiKey string) *ClaudeClient {
	return &ClaudeClient{apiKey: apiKey, url: claudeURL, client: &http.Client{Timeout: claudeTimeout}}
}

type claudeRequest struct {
	Model     string                `json:"model"`
	MaxTokens int                   `json:"max_tokens"`
	System    string                `json:"system"`
	Messages  []claudeMessage       `json:"messages"`
	Thinking  claudeThinkingSetting `json:"thinking"`
}

type claudeThinkingSetting struct {
	Type string `json:"type"`
}

type claudeMessage struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type claudeResponse struct {
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"` // "end_turn" when it finished, "max_tokens" when cut off
	Content    []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
}

func (r *ClaudeClient) Reflect(ctx context.Context, dive Dive) (Reflection, error) {

	body, err := json.Marshal(claudeRequest{
		Model:     claudeModel,
		MaxTokens: claudeMaxTokens,
		System:    reflectionInstructions,
		Messages:  []claudeMessage{{Role: "user", Content: describeDive(dive)}},
		Thinking:  claudeThinkingSetting{Type: claudeThinking},
	})

	if err != nil {
		return Reflection{}, err
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url, bytes.NewReader(body))

	if err != nil {
		return Reflection{}, err
	}

	request.Header.Set("x-api-key", r.apiKey)
	request.Header.Set("anthropic-version", claudeVersion)
	request.Header.Set("content-type", "application/json")

	response, err := r.client.Do(request)
	if err != nil {
		return Reflection{}, fmt.Errorf("claude request: %w", err)
	}

	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return Reflection{}, fmt.Errorf("claude response: %w", err)
	}

	// Errors come back as JSON too, keep it for the log
	if response.StatusCode != http.StatusOK {
		return Reflection{}, fmt.Errorf("claude returned %d: %s", response.StatusCode, responseBody)
	}

	var answer claudeResponse
	if err := json.Unmarshal(responseBody, &answer); err != nil {
		return Reflection{}, fmt.Errorf("claude response: %w", err)
	}

	// Don't save half a sentence
	if answer.StopReason == "max_tokens" {
		return Reflection{}, fmt.Errorf("claude's reply was cut off at %d tokens", claudeMaxTokens)
	}

	var text strings.Builder
	for _, block := range answer.Content {
		if block.Type == "text" {
			text.WriteString(block.Text)
		}
	}

	if strings.TrimSpace(text.String()) == "" {
		return Reflection{}, fmt.Errorf("claude returned no text")
	}

	return Reflection{Text: strings.TrimSpace(text.String()), Model: answer.Model, CreatedAt: time.Now().UTC()}, nil
}
