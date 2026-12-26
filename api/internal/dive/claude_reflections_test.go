package dive

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// A fake Messages API: checks what ClaudeClient sends, and answers with the given status and body
func testClaudeServer(t *testing.T, status int, answer string) *ClaudeClient {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

		if r.Header.Get("x-api-key") != "test-key" || r.Header.Get("anthropic-version") != claudeVersion {
			t.Errorf("headers: %v", r.Header)
		}

		body, _ := io.ReadAll(r.Body)
		var request claudeRequest
		if err := json.Unmarshal(body, &request); err != nil {
			t.Fatal(err)
		}

		// The instructions go in as the system prompt, the dive as the one user message
		if request.Model != claudeModel || request.System != reflectionInstructions || len(request.Messages) != 1 ||
			request.Thinking.Type != claudeThinking ||
			!strings.Contains(request.Messages[0].Content, "Max depth: 12.5 m") {
			t.Errorf("request: %+v", request)
		}

		w.WriteHeader(status)
		io.WriteString(w, answer)
	}))
	t.Cleanup(server.Close)

	reflector := NewClaudeClient("test-key")
	reflector.url = server.URL
	return reflector
}

func TestClaudeReflect(t *testing.T) {
	reflector := testClaudeServer(t, http.StatusOK,
		`{"model":"claude-sonnet-5-5","stop_reason":"end_turn","content":[{"type":"text","text":"  A calm reef dive.\n- Try a longer stop.  "}]}`)

	reflection, err := reflector.Reflect(context.Background(), Dive{MaxDepthM: 12.5, DurationSeconds: 1800})
	if err != nil {
		t.Fatal(err)
	}
	if reflection.Text != "A calm reef dive.\n- Try a longer stop." || reflection.Model != "claude-sonnet-5-5" || reflection.CreatedAt.IsZero() {
		t.Errorf("got %+v", reflection)
	}
}

// An API error (bad key, no credits, overloaded) comes back as an error, not an empty reflection
func TestClaudeReflectError(t *testing.T) {
	reflector := testClaudeServer(t, http.StatusBadRequest,
		`{"type":"error","error":{"type":"invalid_request_error","message":"Your credit balance is too low"}}`)

	_, err := reflector.Reflect(context.Background(), Dive{MaxDepthM: 12.5})
	if err == nil || !strings.Contains(err.Error(), "credit balance") {
		t.Errorf("got %v, want the API's error message", err)
	}
}

// A reply that ran out of tokens is an error, so a half-finished reflection is never saved
func TestClaudeReflectCutOff(t *testing.T) {
	reflector := testClaudeServer(t, http.StatusOK,
		`{"model":"claude-sonnet-5-5","stop_reason":"max_tokens","content":[{"type":"text","text":"Your tank went from 215 to 56 bar,"}]}`)

	_, err := reflector.Reflect(context.Background(), Dive{MaxDepthM: 12.5})
	if err == nil || !strings.Contains(err.Error(), "cut off") {
		t.Errorf("got %v, want a cut-off error", err)
	}
}
