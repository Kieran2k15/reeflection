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
	"time"
)

const (
	claudeURL     = "https://api.anthropic.com/v1/messages"
	claudeVersion = "2023-06-01"
	claudeModel   = "claude-sonnet-5-5"
	claudeTimeout = 25 * time.Second
)

type ClaudeClient struct {
	apiKey string
	url    string
	client *http.Client
}

func NewClaudeClient(apiKey string) *ClaudeClient {
	return &ClaudeClient{apiKey: apiKey, url: claudeURL, client: &http.Client{Timeout: claudeTimeout}}
}

type claudeResponse struct {
	Model      string `json:"model"`
	StopReason string `json:"stop_reason"` // "end_turn" when it finished, "max_tokens" when cut off
	Content    []struct {
		Type string `json:"type"`
		Text string `json:"text"`
	} `json:"content"`
}

// Sends a request body (JSON) to the Messages API, and returns Claude's answer. Shared by reflections and scans
func (r *ClaudeClient) send(ctx context.Context, body []byte) (claudeResponse, error) {

	request, err := http.NewRequestWithContext(ctx, http.MethodPost, r.url, bytes.NewReader(body))

	if err != nil {
		return claudeResponse{}, err
	}

	request.Header.Set("x-api-key", r.apiKey)
	request.Header.Set("anthropic-version", claudeVersion)
	request.Header.Set("content-type", "application/json")

	response, err := r.client.Do(request)
	if err != nil {
		return claudeResponse{}, fmt.Errorf("claude request: %w", err)
	}

	defer response.Body.Close()

	responseBody, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return claudeResponse{}, fmt.Errorf("claude response: %w", err)
	}

	// Errors come back as JSON too, keep it for the log
	if response.StatusCode != http.StatusOK {
		return claudeResponse{}, fmt.Errorf("claude returned %d: %s", response.StatusCode, responseBody)
	}

	var answer claudeResponse
	if err := json.Unmarshal(responseBody, &answer); err != nil {
		return claudeResponse{}, fmt.Errorf("claude response: %w", err)
	}

	return answer, nil
}
