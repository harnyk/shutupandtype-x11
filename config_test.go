package main

import (
	"testing"

	"github.com/spf13/viper"
)

func TestSetConfigDefaults_sttModel(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	setConfigDefaults()
	if got := viper.GetString("openai_model_stt"); got != "gpt-4o-mini-transcribe" {
		t.Fatalf("default STT model = %q", got)
	}
}

func TestSmartLLMModel_default(t *testing.T) {
	viper.Reset()
	t.Cleanup(viper.Reset)
	if got := cfgSmartLLMModel(); got != "gpt-4.1" {
		t.Fatalf("fallback smart model = %q", got)
	}
	setConfigDefaults()
	if got := viper.GetString("smart_llm_model"); got != "gpt-4.1" {
		t.Fatalf("default smart model = %q", got)
	}
}
