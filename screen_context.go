package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// ScreenContext is what the vision model extracts from the active window.
type ScreenContext struct {
	WhisperPrompt string `json:"whisper_prompt"` // short prompt to prime STT
	Context       string `json:"context"`        // richer description for the corrector
	Terms         string `json:"terms"`          // exhaustive verbatim term list for the corrector
}

// parseScreenContext parses the model answer, tolerating code fences and prose
// around the JSON object.
func parseScreenContext(raw string) (ScreenContext, error) {
	var fields struct {
		WhisperPrompt json.RawMessage `json:"whisper_prompt"`
		Context       json.RawMessage `json:"context"`
		Terms         json.RawMessage `json:"terms"`
	}
	s := strings.TrimSpace(raw)
	if err := json.Unmarshal([]byte(s), &fields); err != nil {
		start, end := strings.Index(s, "{"), strings.LastIndex(s, "}")
		if start < 0 || end <= start {
			return ScreenContext{}, fmt.Errorf("no JSON object in model answer")
		}
		if err := json.Unmarshal([]byte(s[start:end+1]), &fields); err != nil {
			return ScreenContext{}, fmt.Errorf("parse model answer: %w", err)
		}
	}
	sc := ScreenContext{
		WhisperPrompt: jsonTextField(fields.WhisperPrompt),
		Context:       jsonTextField(fields.Context),
		Terms:         jsonTextField(fields.Terms),
	}
	if sc.WhisperPrompt == "" && sc.Context == "" && sc.Terms == "" {
		return ScreenContext{}, fmt.Errorf("model answer has no whisper_prompt, context or terms")
	}
	return sc, nil
}

// jsonTextField reads a JSON string, or an array of strings joined with ", "
// (models sometimes return term lists as arrays). Anything else yields "".
func jsonTextField(raw json.RawMessage) string {
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var list []string
	if json.Unmarshal(raw, &list) == nil {
		var parts []string
		for _, item := range list {
			if item = strings.TrimSpace(item); item != "" {
				parts = append(parts, item)
			}
		}
		return strings.Join(parts, ", ")
	}
	return ""
}

type screenContextClient struct {
	httpClient *http.Client
	chatURL    string
	apiKey     string
	model      string
}

// Describe sends the JPEG screenshot to the vision model and parses its answer.
// Servers that reject response_format=json_object (e.g. LM Studio) get one
// retry without it; the answer is parsed leniently either way.
func (c *screenContextClient) Describe(ctx context.Context, jpegData []byte) (ScreenContext, error) {
	dataURL := "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(jpegData)
	sc, status, err := c.post(ctx, dataURL, true)
	if err != nil && (status == http.StatusBadRequest || status == http.StatusUnprocessableEntity) {
		eventLogf("screen context: %v; retrying without response_format", err)
		sc, _, err = c.post(ctx, dataURL, false)
	}
	return sc, err
}

// post makes one Chat Completions call and returns the HTTP status (0 if the
// request did not complete).
func (c *screenContextClient) post(ctx context.Context, dataURL string, jsonFormat bool) (ScreenContext, int, error) {
	payload := map[string]any{
		"model": c.model,
		"messages": []map[string]any{
			{"role": "system", "content": screenContextSystemPrompt},
			{"role": "user", "content": []map[string]any{
				{"type": "image_url", "image_url": map[string]string{"url": dataURL}},
			}},
		},
	}
	if jsonFormat {
		payload["response_format"] = map[string]string{"type": "json_object"}
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return ScreenContext{}, 0, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.chatURL, bytes.NewReader(body))
	if err != nil {
		return ScreenContext{}, 0, err
	}
	req.Header.Set("Authorization", "Bearer "+c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return ScreenContext{}, 0, err
	}
	defer resp.Body.Close()
	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return ScreenContext{}, resp.StatusCode, fmt.Errorf("vision LLM API error %d: %s", resp.StatusCode, respBody)
	}
	var parsed struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(respBody, &parsed); err != nil {
		return ScreenContext{}, resp.StatusCode, err
	}
	if len(parsed.Choices) == 0 {
		return ScreenContext{}, resp.StatusCode, fmt.Errorf("vision LLM returned no choices")
	}
	sc, err := parseScreenContext(parsed.Choices[0].Message.Content)
	return sc, resp.StatusCode, err
}

// screenContextSystemPrompt asks the vision model for STT priming context.
const screenContextSystemPrompt = `You see a screenshot of the window the user is about to dictate into (chat, terminal, code editor, browser, etc.). Your output primes a speech-to-text model and a transcript corrector.

Return ONLY a JSON object with exactly these keys ("whisper_prompt", "context", "terms"):
- "whisper_prompt": the words the user is most likely to say that a speech recognizer could mishear: names of people, project and product names, technical terms and jargon, identifiers, and topic words of the current conversation. Write them as they should appear in a transcript, keeping the on-screen language mix (e.g. Russian text with English terms). Prefer the text near the input field and the most recent messages. Plain comma-separated phrases, at most 150 words.
- "context": 2-4 sentences: what app and task are shown, what is being discussed or edited near the input, notable terms.
- "terms": an exhaustive list of every distinctive token visible anywhere in the screenshot, copied verbatim with exact spelling and case: identifiers, function and variable names, file names and paths, git branch names, URLs, shell commands and flags, product and project names, people's names, window and tab titles, prompt text. Do not select or summarize; include everything distinctive, each item once, comma-separated. Skip common words.
  NEVER include UI chrome nobody would dictate: editor line numbers or gutters (sequences like 17, 16, 15 or 1, 2, 3), log timestamps (like [13:06:49.506] or 12:34), elapsed times, token counters, percentages and status-bar indicators. Bare numbers are never terms on their own. Keep numbers only when they are part of an identifier, version, port, issue/PR number or command (e.g. go1.25, :1234, #13, --port 8080).

Never include secrets, tokens, passwords or keys. No commentary, no markdown.`
