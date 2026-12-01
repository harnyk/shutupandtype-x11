package main

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestBuildSTTPrompt(t *testing.T) {
	cases := []struct{ g, s, want string }{
		{"", "", ""},
		{"  ", "\n", ""},
		{"", "pull request, merge", "pull request, merge"},
		{"Kubernetes", "", "Kubernetes"},
		{"Kubernetes", "pull request", "Kubernetes\npull request"},
	}
	for _, c := range cases {
		if got := buildSTTPrompt(c.g, c.s); got != c.want {
			t.Errorf("buildSTTPrompt(%q,%q)=%q want %q", c.g, c.s, got, c.want)
		}
	}
}

func TestBuildSTTPrompt_truncatesKeepingEnd(t *testing.T) {
	long := strings.Repeat("замёрджить пулл-реквест ", 60) + "ФИНАЛ"
	got := buildSTTPrompt("глоссарий", long)
	if !utf8.ValidString(got) {
		t.Fatalf("invalid UTF-8: %q", got)
	}
	if n := utf8.RuneCountInString(got); n > sttPromptMaxRunes {
		t.Fatalf("too long: %d runes", n)
	}
	if !strings.HasSuffix(got, "ФИНАЛ") {
		t.Fatalf("end not kept: %q", got)
	}
	if !strings.HasPrefix(got, "глоссарий\n") {
		t.Fatalf("glossary must be kept: %q", got[:40])
	}
	screen := strings.TrimPrefix(got, "глоссарий\n")
	if !strings.HasPrefix(screen, "замёрджить") && !strings.HasPrefix(screen, "пулл-реквест") {
		t.Fatalf("cut in the middle of a word: %q", screen[:40])
	}
}

func TestIsPromptEcho(t *testing.T) {
	prompt := "Обсуждаем пулл-реквест про OCR. Mark, ёлка, Новый год, Kubernetes, deploy."
	cases := []struct {
		tr   string
		want bool
	}{
		{"", false},
		{"пулл-реквест", false},
		{"да", false},
		{"Mark, ёлка", false},
		{"обсуждаем пулл реквест про OCR Mark ёлка новый год", true},
		{"Обсуждаем пулл-реквест про OCR.", false},
		{"давай замёрджим пулл-реквест сегодня вечером", false},
		{prompt, true},
	}
	for _, c := range cases {
		if got := isPromptEcho(c.tr, prompt); got != c.want {
			t.Errorf("isPromptEcho(%q)=%v want %v", c.tr, got, c.want)
		}
	}
	// A short prompt must not swallow a real dictation of the same words.
	if isPromptEcho("Add GitHub Actions test workflow", "Add GitHub Actions test workflow") {
		t.Error("prompt under 8 words must never echo")
	}
	if isPromptEcho("anything at all here", "") {
		t.Error("empty prompt must never echo")
	}
}
