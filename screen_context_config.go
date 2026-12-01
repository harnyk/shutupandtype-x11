package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/spf13/viper"
)

const (
	screenContextDefaultWait = 1500 * time.Millisecond
	screenContextHTTPTimeout = 15 * time.Second
)

func cfgScreenContext() bool {
	viperMu.RLock()
	defer viperMu.RUnlock()
	return viper.GetBool("screen_context")
}

func cfgScreenContextModel() string {
	viperMu.RLock()
	m := strings.TrimSpace(viper.GetString("screen_context_model"))
	viperMu.RUnlock()
	if m != "" {
		return m
	}
	return cfgSmartLLMModel()
}

func cfgScreenContextBaseURL() string {
	viperMu.RLock()
	defer viperMu.RUnlock()
	return cfgScreenContextBaseURLUnlocked()
}

func cfgScreenContextBaseURLUnlocked() string {
	if b := strings.TrimSpace(viper.GetString("screen_context_base_url")); b != "" {
		return strings.TrimRight(b, "/")
	}
	return cfgSmartLLMBaseURLUnlocked()
}

func effectiveScreenContextAPIKey() string {
	viperMu.RLock()
	defer viperMu.RUnlock()
	return effectiveScreenContextAPIKeyUnlocked()
}

func effectiveScreenContextAPIKeyUnlocked() string {
	if k := strings.TrimSpace(viper.GetString("screen_context_api_key")); k != "" {
		return k
	}
	return effectiveSmartLLMAPIKeyUnlocked()
}

func cfgScreenContextWait() time.Duration {
	viperMu.RLock()
	s := viper.GetString("screen_context_wait")
	viperMu.RUnlock()
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return screenContextDefaultWait
	}
	return d
}

func screenContextCanEnable() bool {
	return effectiveScreenContextAPIKey() != ""
}

// normalizeScreenContextConfig disables screen context at startup when it
// cannot work (no API key or an invalid base URL).
func normalizeScreenContextConfig() {
	viperMu.Lock()
	defer viperMu.Unlock()
	if !viper.GetBool("screen_context") {
		return
	}
	if effectiveScreenContextAPIKeyUnlocked() == "" {
		eventLogf("screen_context is enabled but no API key is configured; disabling screen context")
		viper.Set("screen_context", false)
		return
	}
	if _, err := smartLLMChatCompletionsURL(cfgScreenContextBaseURLUnlocked()); err != nil {
		eventLogf("screen_context_base_url invalid: %v; disabling screen context", err)
		viper.Set("screen_context", false)
	}
}

func newScreenContextClientFromConfig() (*screenContextClient, error) {
	chatURL, err := smartLLMChatCompletionsURL(cfgScreenContextBaseURL())
	if err != nil {
		return nil, err
	}
	key := effectiveScreenContextAPIKey()
	if key == "" {
		return nil, fmt.Errorf("screen context API key not configured")
	}
	return &screenContextClient{
		httpClient: &http.Client{Timeout: screenContextHTTPTimeout},
		chatURL:    chatURL,
		apiKey:     key,
		model:      cfgScreenContextModel(),
	}, nil
}

// startScreenContextFromConfig starts a job for the current recording, or
// returns nil when screen context is off or misconfigured.
func startScreenContextFromConfig() *screenContextJob {
	if !cfgScreenContext() {
		return nil
	}
	c, err := newScreenContextClientFromConfig()
	if err != nil {
		eventLogf("screen context: %v", err)
		return nil
	}
	return startScreenContextJob(captureScreenshotJPEG, c.Describe, screenContextHTTPTimeout)
}

// captureScreenshotJPEG captures the active window and returns it as a
// downscaled JPEG. The temporary PNG is always removed.
func captureScreenshotJPEG(ctx context.Context) ([]byte, error) {
	path, err := captureActiveWindow(ctx)
	if path != "" {
		defer os.Remove(path)
	}
	if err != nil {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return encodeScreenshotJPEG(f)
}

func screenshotTempPath() string {
	return fmt.Sprintf("%s/suatype-screen-%d.png", strings.TrimRight(os.TempDir(), "/"), time.Now().UnixNano())
}
