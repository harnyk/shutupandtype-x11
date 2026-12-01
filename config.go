package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/viper"
)

func initConfig() {
	home, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("cannot find home dir: %v", err)
	}

	cfgDir := filepath.Join(home, ".config", "shutupandtype")
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(cfgDir)

	setConfigDefaults()

	// Allow env var overrides (e.g. OPENAI_API_KEY still works).
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			log.Fatalf("config error: %v", err)
		}
	}
	normalizeSmartConfig()
	normalizeScreenContextConfig()
}

// setConfigDefaults registers default values. gpt-4o-mini-transcribe keeps the
// spoken language even when the prompt is in another language; whisper-1 tends
// to translate speech into the prompt's language.
func setConfigDefaults() {
	viper.SetDefault("openai_model_stt", "gpt-4o-mini-transcribe")
	viper.SetDefault("timeout", "90s")
	viper.SetDefault("backend", "openai")
	viper.SetDefault("whisper_bin", "whisper-cli")
	viper.SetDefault("whisper_language", "")
	viper.SetDefault("smart_mode", false)
	viper.SetDefault("smart_llm_base_url", "https://api.openai.com/v1")
	viper.SetDefault("smart_llm_model", defaultSmartLLMModel)
	viper.SetDefault("screen_context", false)
	viper.SetDefault("screen_context_wait", "3s")
}

func cfgTimeout() time.Duration {
	d, err := time.ParseDuration(viper.GetString("timeout"))
	if err != nil {
		return 90 * time.Second
	}
	return d
}

func cfgBackend() string {
	b := strings.ToLower(strings.TrimSpace(viper.GetString("backend")))
	if b == "" {
		return "openai"
	}
	return b
}

func audioFormatForBackend() string {
	if cfgBackend() == "whisper" {
		return "wav"
	}
	return "mp3"
}

func expandPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return p
	}
	if strings.HasPrefix(p, "~/") {
		home, err := os.UserHomeDir()
		if err == nil {
			return filepath.Join(home, p[2:])
		}
	}
	return p
}

func validateSTTConfig() error {
	switch cfgBackend() {
	case "openai":
		if viper.GetString("openai_api_key") == "" {
			return fmt.Errorf("openai_api_key not configured")
		}
		return nil
	case "whisper":
		bin := resolveBin(viper.GetString("whisper_bin"))
		if bin == "" {
			return fmt.Errorf("whisper_bin not configured")
		}
		if _, err := exec.LookPath(bin); err != nil {
			if _, err2 := os.Stat(bin); err2 != nil {
				return fmt.Errorf("whisper_bin %q not found: %v (GUI apps need Homebrew on PATH — restart after update, or set an absolute path)", bin, err)
			}
		}
		// persist resolved absolute path for the process
		viper.Set("whisper_bin", bin)
		model := expandPath(viper.GetString("whisper_model"))
		if model == "" {
			return fmt.Errorf("whisper_model not configured")
		}
		if _, err := os.Stat(model); err != nil {
			return fmt.Errorf("whisper_model %q: %w", model, err)
		}
		return nil
	default:
		return fmt.Errorf("unknown backend %q (want openai or whisper)", cfgBackend())
	}
}
