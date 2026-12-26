package dive

// Reflections on a dive from Claude

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const (
	claudeMaxTokens = 1000
	claudeThinking  = "between_tools"
)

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

	answer, err := r.send(ctx, body)
	if err != nil {
		return Reflection{}, err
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
