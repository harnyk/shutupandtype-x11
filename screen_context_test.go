package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParseScreenContext(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		want    ScreenContext
		wantErr bool
	}{
		{"plain", `{"whisper_prompt":"pull request","context":"GitHub PR page"}`,
			ScreenContext{"pull request", "GitHub PR page", ""}, false},
		{"fenced", "```json\n{\"whisper_prompt\":\"ёлка\",\"context\":\"chat\"}\n```",
			ScreenContext{"ёлка", "chat", ""}, false},
		{"prose", `Here you go: {"whisper_prompt":"a","context":"b"} hope it helps`,
			ScreenContext{"a", "b", ""}, false},
		{"prompt only", `{"whisper_prompt":"merge"}`, ScreenContext{"merge", "", ""}, false},
		{"trimmed", `{"whisper_prompt":"  x  ","context":"\n y "}`, ScreenContext{"x", "y", ""}, false},
		{"array prompt", `{"whisper_prompt":["Kubernetes","Helm"],"context":"k8s"}`,
			ScreenContext{"Kubernetes, Helm", "k8s", ""}, false},
		{"terms string", `{"whisper_prompt":"p","context":"c","terms":"feat/corrector-context, task run"}`,
			ScreenContext{"p", "c", "feat/corrector-context, task run"}, false},
		{"terms array", `{"terms":["feat/corrector-context"," buildSmartMessages "]}`,
			ScreenContext{"", "", "feat/corrector-context, buildSmartMessages"}, false},
		{"empty object", `{}`, ScreenContext{}, true},
		{"no json", "no json here", ScreenContext{}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := parseScreenContext(c.raw)
			if c.wantErr {
				if err == nil {
					t.Fatalf("want error, got %+v", got)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got != c.want {
				t.Fatalf("got %+v want %+v", got, c.want)
			}
		})
	}
}

func TestScreenContextClient_Describe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1/chat/completions" {
			t.Errorf("path %q", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer k" {
			t.Errorf("auth %q", got)
		}
		var req struct {
			Model          string `json:"model"`
			ResponseFormat struct {
				Type string `json:"type"`
			} `json:"response_format"`
			Messages []struct {
				Role    string          `json:"role"`
				Content json.RawMessage `json:"content"`
			} `json:"messages"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			t.Fatal(err)
		}
		if req.Model != "m" || req.ResponseFormat.Type != "json_object" {
			t.Errorf("model %q format %q", req.Model, req.ResponseFormat.Type)
		}
		if len(req.Messages) != 2 || req.Messages[0].Role != "system" {
			t.Fatalf("messages %+v", req.Messages)
		}
		var parts []struct {
			Type     string `json:"type"`
			ImageURL struct {
				URL string `json:"url"`
			} `json:"image_url"`
		}
		if err := json.Unmarshal(req.Messages[1].Content, &parts); err != nil {
			t.Fatal(err)
		}
		if len(parts) != 1 || parts[0].Type != "image_url" ||
			!strings.HasPrefix(parts[0].ImageURL.URL, "data:image/jpeg;base64,") {
			t.Errorf("parts %+v", parts)
		}
		content := "```json\n{\"whisper_prompt\":\"pull request\",\"context\":\"PR page\"}\n```"
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"content": content}}},
		})
	}))
	defer srv.Close()

	c := &screenContextClient{httpClient: srv.Client(), chatURL: srv.URL + "/v1/chat/completions", apiKey: "k", model: "m"}
	got, err := c.Describe(context.Background(), []byte{0xff, 0xd8})
	if err != nil {
		t.Fatal(err)
	}
	if got != (ScreenContext{"pull request", "PR page", ""}) {
		t.Fatalf("got %+v", got)
	}
}

func TestScreenContextClient_DescribeHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer srv.Close()
	c := &screenContextClient{httpClient: srv.Client(), chatURL: srv.URL, apiKey: "k", model: "m"}
	_, err := c.Describe(context.Background(), []byte{1})
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Fatalf("err = %v", err)
	}
}

func TestScreenContextClient_retriesWithoutResponseFormat(t *testing.T) {
	var calls []bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req map[string]any
		_ = json.NewDecoder(r.Body).Decode(&req)
		_, has := req["response_format"]
		calls = append(calls, has)
		if has {
			http.Error(w, `{"error":"'response_format.type' must be 'json_schema' or 'text'"}`, http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"content": `{"whisper_prompt":"ok"}`}}},
		})
	}))
	defer srv.Close()
	c := &screenContextClient{httpClient: srv.Client(), chatURL: srv.URL, apiKey: "k", model: "m"}
	got, err := c.Describe(context.Background(), []byte{1})
	if err != nil {
		t.Fatal(err)
	}
	if got.WhisperPrompt != "ok" || len(calls) != 2 || !calls[0] || calls[1] {
		t.Fatalf("got %+v calls %v", got, calls)
	}
}
