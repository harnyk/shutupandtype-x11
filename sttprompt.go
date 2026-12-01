package main

import (
	"strings"
	"unicode"
)

// sttPromptMaxRunes keeps the STT prompt under whisper's ~224-token limit
// even for token-heavy Cyrillic text.
const sttPromptMaxRunes = 600

// buildSTTPrompt joins the glossary and the screen prompt (screen last, closest
// to the audio). The glossary is kept as given (callers size it with
// glossaryForSTT); the screen prompt is truncated to the remaining budget of
// sttPromptMaxRunes, keeping its end and never splitting a word.
func buildSTTPrompt(glossary, screenPrompt string) string {
	glossary = strings.TrimSpace(glossary)
	screen := strings.TrimSpace(screenPrompt)
	budget := sttPromptMaxRunes
	if glossary != "" {
		budget -= len([]rune(glossary)) + 1 // +1 for the newline separator
	}
	screen = keepEnd(screen, max(budget, 0))
	switch {
	case glossary == "":
		return screen
	case screen == "":
		return glossary
	default:
		return glossary + "\n" + screen
	}
}

// keepEnd truncates s to at most n runes, keeping the end and dropping a word
// split by the cut.
func keepEnd(s string, n int) string {
	runes := []rune(s)
	if len(runes) <= n {
		return s
	}
	tail := runes[len(runes)-n:]
	// Unless the cut fell exactly on a word boundary, drop the partial word.
	if !unicode.IsSpace(runes[len(runes)-n-1]) {
		i := 0
		for i < len(tail) && !unicode.IsSpace(tail[i]) {
			i++
		}
		tail = tail[i:]
	}
	return strings.TrimSpace(string(tail))
}

// normalizeForEcho lowercases s and collapses every run of non-letter,
// non-digit runes into a single space.
func normalizeForEcho(s string) string {
	return strings.Join(strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}), " ")
}

// isPromptEcho reports whether the transcript looks like whisper hallucinating
// the prompt back: a substring of the prompt that covers at least half of it
// and has at least 4 words. Short dictations of on-screen terms pass, and a
// prompt under 8 words never counts, so a real dictation of a short on-screen
// title is not swallowed.
func isPromptEcho(transcript, prompt string) bool {
	tr := normalizeForEcho(transcript)
	pr := normalizeForEcho(prompt)
	if tr == "" || len(strings.Fields(pr)) < 8 || !strings.Contains(pr, tr) {
		return false
	}
	if len(strings.Fields(tr)) < 4 {
		return false
	}
	return 2*len([]rune(tr)) >= len([]rune(pr))
}
