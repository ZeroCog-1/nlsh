package ollama

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Suggestion is the structured response we ask the model to produce.
type Suggestion struct {
	Command     string `json:"command"`
	Explanation string `json:"explanation"`
}

type Client struct {
	Host      string // e.g. http://localhost:11434
	Model     string // e.g. qwen2.5:3b-instruct
	KeepAlive string // e.g. "5m" - how long to keep model loaded in RAM
	HTTP      *http.Client
}

func NewClient(host, model, keepAlive string) *Client {
	if host == "" {
		host = "http://ollama:11434"
	}
	if keepAlive == "" {
		keepAlive = "5m"
	}
	return &Client{
		Host:      host,
		Model:     model,
		KeepAlive: keepAlive,
		HTTP:      &http.Client{Timeout: 60 * time.Second},
	}
}

type generateRequest struct {
	Model     string `json:"model"`
	Prompt    string `json:"prompt"`
	Stream    bool   `json:"stream"`
	KeepAlive string `json:"keep_alive,omitempty"`
	Options   struct {
		Temperature float64 `json:"temperature"`
	} `json:"options"`
}

type generateResponse struct {
	Response string `json:"response"`
	Done     bool   `json:"done"`
}

var jsonBlockRe = regexp.MustCompile(`(?s)\{.*\}`)

// systemPreamble instructs the model to respond with strict JSON so we can
// parse it reliably without extra dependencies.
const systemPreamble = `You are a shell command generator for a macOS/Linux terminal.
Given the user's request, respond with ONLY a single JSON object, no prose,
no markdown fences, no explanation outside the JSON. Format exactly:

{"command": "<the single shell command to run>", "explanation": "<one short sentence explaining what it does>"}

Rules:
- Prefer POSIX-compatible / standard macOS+Linux commands.
- If multiple steps are needed, chain them with && in a single command string.
- Never invent flags that don't exist.
- Do not add comments inside the command.
- If the request is unsafe or impossible, still return your best-guess command; the human will review it before running.
`

// GenerateCommand asks the local model to turn a natural-language request
// into a shell command suggestion.
func (c *Client) GenerateCommand(userRequest, cwd string) (*Suggestion, error) {
	osName := runtime.GOOS
	prompt := fmt.Sprintf(
		"%s\n\nContext:\n- OS: %s\n- Current directory: %s\n\nUser request: %s\n\nJSON response:",
		systemPreamble, osName, cwd, userRequest,
	)

	reqBody := generateRequest{
		Model:     c.Model,
		Prompt:    prompt,
		Stream:    false,
		KeepAlive: c.KeepAlive,
	}
	reqBody.Options.Temperature = 0.1

	b, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}

	resp, err := c.HTTP.Post(c.Host+"/api/generate", "application/json", bytes.NewReader(b))
	if err != nil {
		return nil, fmt.Errorf("could not reach Ollama at %s (is it running? try `ollama serve`): %w", c.Host, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("ollama returned %d: %s", resp.StatusCode, string(body))
	}

	var gr generateResponse
	if err := json.NewDecoder(resp.Body).Decode(&gr); err != nil {
		return nil, fmt.Errorf("failed to decode ollama response: %w", err)
	}

	return parseSuggestion(gr.Response)
}

func parseSuggestion(raw string) (*Suggestion, error) {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "```json")
	raw = strings.TrimPrefix(raw, "```")
	raw = strings.TrimSuffix(raw, "```")

	match := jsonBlockRe.FindString(raw)
	if match == "" {
		return nil, fmt.Errorf("model did not return JSON, got: %s", raw)
	}

	var s Suggestion
	if err := json.Unmarshal([]byte(match), &s); err != nil {
		return nil, fmt.Errorf("failed to parse model JSON: %w (raw: %s)", err, match)
	}
	if strings.TrimSpace(s.Command) == "" {
		return nil, fmt.Errorf("model returned an empty command")
	}
	return &s, nil
}

// EnvOr returns the environment variable value or a fallback.
func EnvOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
