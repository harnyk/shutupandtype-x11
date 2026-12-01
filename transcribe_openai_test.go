package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/viper"
)

func runOpenAITranscriber(t *testing.T, prompt string) map[string][]string {
	t.Helper()
	viper.Set("openai_api_key", "k")
	viper.Set("openai_model_stt", "whisper-1")
	t.Cleanup(viper.Reset)

	var form map[string][]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("parse form: %v", err)
		}
		form = r.MultipartForm.Value
		_, _ = w.Write([]byte(`{"text":"ok"}`))
	}))
	defer srv.Close()

	audio := filepath.Join(t.TempDir(), "a.mp3")
	if err := os.WriteFile(audio, []byte("fake"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := (&openaiTranscriber{url: srv.URL}).Transcribe(audio, prompt)
	if err != nil {
		t.Fatal(err)
	}
	if got != "ok" {
		t.Fatalf("got %q", got)
	}
	return form
}

func TestOpenAITranscriber_sendsPrompt(t *testing.T) {
	form := runOpenAITranscriber(t, "пулл-реквест")
	if got := form["prompt"]; len(got) != 1 || got[0] != "пулл-реквест" {
		t.Fatalf("prompt field = %v", got)
	}
	if got := form["model"]; len(got) != 1 || got[0] != "whisper-1" {
		t.Fatalf("model field = %v", got)
	}
}

func TestOpenAITranscriber_omitsEmptyPrompt(t *testing.T) {
	form := runOpenAITranscriber(t, "")
	if _, ok := form["prompt"]; ok {
		t.Fatalf("prompt field must be absent, form = %v", form)
	}
}
