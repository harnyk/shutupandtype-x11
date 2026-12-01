package main

import (
	"testing"
	"time"

	"github.com/spf13/viper"
)

func resetViper(t *testing.T) {
	t.Helper()
	viper.Reset()
	t.Cleanup(viper.Reset)
}

func TestCfgScreenContextModel_fallsBackToSmartModel(t *testing.T) {
	resetViper(t)
	viper.Set("smart_llm_model", "smart-m")
	if got := cfgScreenContextModel(); got != "smart-m" {
		t.Fatalf("got %q", got)
	}
	viper.Set("screen_context_model", "vision-m")
	if got := cfgScreenContextModel(); got != "vision-m" {
		t.Fatalf("got %q", got)
	}
}

func TestCfgScreenContextBaseURL_fallsBack(t *testing.T) {
	resetViper(t)
	viper.Set("smart_llm_base_url", "http://smart/v1")
	if got := cfgScreenContextBaseURL(); got != "http://smart/v1" {
		t.Fatalf("got %q", got)
	}
	viper.Set("screen_context_base_url", "http://x/v1/")
	if got := cfgScreenContextBaseURL(); got != "http://x/v1" {
		t.Fatalf("got %q", got)
	}
}

func TestEffectiveScreenContextAPIKey_fallsBack(t *testing.T) {
	resetViper(t)
	viper.Set("openai_api_key", "o")
	if got := effectiveScreenContextAPIKey(); got != "o" {
		t.Fatalf("got %q", got)
	}
	viper.Set("smart_llm_api_key", "s")
	if got := effectiveScreenContextAPIKey(); got != "s" {
		t.Fatalf("got %q", got)
	}
	viper.Set("screen_context_api_key", "v")
	if got := effectiveScreenContextAPIKey(); got != "v" {
		t.Fatalf("got %q", got)
	}
}

func TestCfgScreenContextWait(t *testing.T) {
	cases := map[string]time.Duration{"2s": 2 * time.Second, "bogus": 1500 * time.Millisecond, "0s": 1500 * time.Millisecond}
	for in, want := range cases {
		resetViper(t)
		viper.Set("screen_context_wait", in)
		if got := cfgScreenContextWait(); got != want {
			t.Errorf("%q: got %s want %s", in, got, want)
		}
	}
}

func TestNormalizeScreenContextConfig_disablesWithoutKey(t *testing.T) {
	resetViper(t)
	viper.Set("screen_context", true)
	normalizeScreenContextConfig()
	if cfgScreenContext() {
		t.Fatal("screen_context must be disabled without an API key")
	}
}

func TestNormalizeScreenContextConfig_keepsWithKey(t *testing.T) {
	resetViper(t)
	viper.Set("screen_context", true)
	viper.Set("openai_api_key", "o")
	normalizeScreenContextConfig()
	if !cfgScreenContext() {
		t.Fatal("screen_context must stay enabled with an API key")
	}
}

func TestStartScreenContextFromConfig_disabled(t *testing.T) {
	resetViper(t)
	if j := startScreenContextFromConfig(); j != nil {
		t.Fatal("want nil job when screen_context is off")
	}
}
