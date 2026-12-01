package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spf13/viper"
)

func TestSmartLLMChatCompletionsURL(t *testing.T) {
	got, err := smartLLMChatCompletionsURL("https://api.openai.com/v1/")
	if err != nil {
		t.Fatal(err)
	}
	want := "https://api.openai.com/v1/chat/completions"
	if got != want {
		t.Fatalf("got %q want %q", got, want)
	}
	got, err = smartLLMChatCompletionsURL("http://127.0.0.1:1234/v1")
	if err != nil {
		t.Fatal(err)
	}
	if got != "http://127.0.0.1:1234/v1/chat/completions" {
		t.Fatalf("got %q", got)
	}
}

func TestOpenAICompatSmartTransformer_transform(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Fatalf("path %q", r.URL.Path)
		}
		if !strings.HasPrefix(r.Header.Get("Authorization"), "Bearer test-key") {
			t.Fatalf("auth header %q", r.Header.Get("Authorization"))
		}
		var req struct {
			Model    string `json:"model"`
			Messages []struct {
				Role    string `json:"role"`
				Content string `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Model != "test-model" || len(req.Messages) != 2 {
			t.Fatalf("req %+v", req)
		}
		if req.Messages[0].Role != "system" || req.Messages[0].Content != smartSystemPrompt {
			t.Fatalf("system message %+v", req.Messages[0])
		}
		if req.Messages[1].Role != "user" || req.Messages[1].Content != "raw transcript" {
			t.Fatalf("user message %+v", req.Messages[1])
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{
				{"message": map[string]string{"content": "hello world"}},
			},
		})
	}))
	defer srv.Close()

	tr := &openAICompatSmartTransformer{
		httpClient: srv.Client(),
		chatURL:    srv.URL + "/v1/chat/completions",
		apiKey:     "test-key",
		model:      "test-model",
	}
	out, err := tr.Transform("raw transcript", smartReference{})
	if err != nil {
		t.Fatal(err)
	}
	if out != "hello world" {
		t.Fatalf("got %q", out)
	}
}

func TestEffectiveSmartLLMAPIKey_fallback(t *testing.T) {
	viper.Reset()
	viper.Set("smart_llm_api_key", "")
	viper.Set("openai_api_key", "sk-fallback")
	if got := effectiveSmartLLMAPIKey(); got != "sk-fallback" {
		t.Fatalf("got %q", got)
	}
	viper.Set("smart_llm_api_key", "sk-dedicated")
	if got := effectiveSmartLLMAPIKey(); got != "sk-dedicated" {
		t.Fatalf("got %q", got)
	}
}

func TestBuildSmartMessages_noReference(t *testing.T) {
	for _, ref := range []smartReference{{}, {Screen: ScreenContext{WhisperPrompt: "  ", Context: "\n"}, Glossary: " "}} {
		system, user := buildSmartMessages("raw transcript", ref)
		if system != smartSystemPrompt || user != "raw transcript" {
			t.Fatalf("ref %+v: system changed or user = %q", ref, user)
		}
	}
}

func TestBuildSmartMessages_withReference(t *testing.T) {
	ref := smartReference{Screen: ScreenContext{
		WhisperPrompt: "Shutupandtype-x11, pull request",
		Context:       "Terminal with a GitHub PR.",
	}}
	system, user := buildSmartMessages("Подключаем репозиторий Shutupandtype-x11", ref)
	if system != smartSystemPrompt+smartReferenceRules {
		t.Fatalf("system = %q", system)
	}
	want := "<transcript>\nПодключаем репозиторий Shutupandtype-x11\n</transcript>\n<reference>\n" +
		"Screen: Terminal with a GitHub PR.\nOn-screen terms: Shutupandtype-x11, pull request\n</reference>"
	if user != want {
		t.Fatalf("user =\n%s\nwant\n%s", user, want)
	}
}

func TestBuildSmartMessages_partialReference(t *testing.T) {
	_, user := buildSmartMessages("poll request", smartReference{Screen: ScreenContext{WhisperPrompt: "pull request"}})
	want := "<transcript>\npoll request\n</transcript>\n<reference>\nOn-screen terms: pull request\n</reference>"
	if user != want {
		t.Fatalf("user = %q", user)
	}
	_, user = buildSmartMessages("x", smartReference{Glossary: "Kubernetes"})
	if !strings.Contains(user, "Glossary: Kubernetes") || strings.Contains(user, "Screen:") {
		t.Fatalf("user = %q", user)
	}
}

func TestStripTranscriptTags(t *testing.T) {
	cases := map[string]string{
		"<transcript>\nfixed text\n</transcript>": "fixed text",
		"  <transcript>fixed</transcript> ":       "fixed",
		"plain text":                              "plain text",
	}
	for in, want := range cases {
		if got := stripTranscriptTags(in); got != want {
			t.Errorf("stripTranscriptTags(%q) = %q want %q", in, got, want)
		}
	}
}

func TestOpenAICompatSmartTransformer_sendsReference(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Messages []struct {
				Content string `json:"content"`
			} `json:"messages"`
		}
		_ = json.NewDecoder(r.Body).Decode(&req)
		if len(req.Messages) != 2 || !strings.Contains(req.Messages[1].Content, "On-screen terms: pull request") ||
			!strings.HasSuffix(req.Messages[0].Content, smartReferenceRules) {
			t.Errorf("messages %+v", req.Messages)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"content": "<transcript>pull request</transcript>"}}},
		})
	}))
	defer srv.Close()
	tr := &openAICompatSmartTransformer{httpClient: srv.Client(), chatURL: srv.URL, apiKey: "k", model: "m"}
	out, err := tr.Transform("poll request", smartReference{Screen: ScreenContext{WhisperPrompt: "pull request"}})
	if err != nil {
		t.Fatal(err)
	}
	if out != "pull request" {
		t.Fatalf("got %q", out)
	}
}

func TestBuildSmartMessages_prefersFullTerms(t *testing.T) {
	ref := smartReference{Screen: ScreenContext{
		WhisperPrompt: "buildSmartMessages",
		Terms:         "buildSmartMessages, feat/corrector-context",
	}}
	_, user := buildSmartMessages("x", ref)
	if !strings.Contains(user, "On-screen terms: buildSmartMessages, feat/corrector-context\n") ||
		strings.Count(user, "On-screen terms:") != 1 {
		t.Fatalf("user = %q", user)
	}
	if (smartReference{Screen: ScreenContext{Terms: "only"}}).empty() {
		t.Fatal("terms alone must count as a reference")
	}
}

func TestScreenContextSystemPrompt_asksForTerms(t *testing.T) {
	if !strings.Contains(screenContextSystemPrompt, `"terms"`) {
		t.Fatal("vision prompt must request the terms field")
	}
}

func TestSmartReferenceRules_allowInflection(t *testing.T) {
	if !strings.Contains(smartReferenceRules, "inflect") {
		t.Fatal("corrector rules must allow inflecting reference terms to fit the sentence grammar")
	}
}

func TestScreenContextSystemPrompt_skipsUIChrome(t *testing.T) {
	for _, s := range []string{"line numbers", "timestamps"} {
		if !strings.Contains(screenContextSystemPrompt, s) {
			t.Errorf("vision prompt must tell the model to skip %s", s)
		}
	}
}

func TestSmartReferenceRules_keepTranscriptLanguage(t *testing.T) {
	for _, s := range []string{"Never translate", "script"} {
		if !strings.Contains(smartReferenceRules, s) {
			t.Errorf("corrector rules must mention %q", s)
		}
	}
}
