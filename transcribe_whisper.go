package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"
)

type whisperTranscriber struct {
	bin, model, lang string
}

func buildWhisperArgs(model, audio, lang, prompt string) []string {
	if lang == "" {
		lang = "auto"
	}
	args := []string{"-m", model, "-f", audio, "-l", lang, "-nt", "-np"}
	if prompt != "" {
		args = append(args, "--prompt", prompt)
	}
	return args
}

func parseWhisperStdout(s string) string {
	return strings.TrimSpace(s)
}

func (t *whisperTranscriber) Transcribe(audioPath, prompt string) (string, error) {
	cmd := exec.Command(t.bin, buildWhisperArgs(t.model, audioPath, t.lang, prompt)...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("whisper-cli: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	// An empty transcript is not an error here; the caller handles it.
	return parseWhisperStdout(stdout.String()), nil
}
