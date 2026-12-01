package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

const openAITranscriptionsURL = "https://api.openai.com/v1/audio/transcriptions"

type openaiTranscriber struct {
	url string // empty means openAITranscriptionsURL
}

func (t *openaiTranscriber) Transcribe(audioPath, prompt string) (string, error) {
	apiKey := viper.GetString("openai_api_key")
	if apiKey == "" {
		return "", fmt.Errorf("openai_api_key not configured")
	}
	model := viper.GetString("openai_model_stt")

	f, err := os.Open(audioPath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, err := w.CreateFormFile("file", filepath.Base(audioPath))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(fw, f); err != nil {
		return "", err
	}
	_ = w.WriteField("model", model)
	if prompt != "" {
		_ = w.WriteField("prompt", prompt)
	}
	w.Close()

	url := t.url
	if url == "" {
		url = openAITranscriptionsURL
	}
	req, err := http.NewRequest("POST", url, &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+apiKey)
	req.Header.Set("Content-Type", w.FormDataContentType())

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("API error %d: %s", resp.StatusCode, body)
	}

	var result struct {
		Text string `json:"text"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return "", err
	}
	return result.Text, nil
}
