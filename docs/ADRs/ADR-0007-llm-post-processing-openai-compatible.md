# ADR-0007: LLM post-processing via OpenAI-compatible API

- **Status:** Accepted
- **Date:** 2026-10-01

## Context
Raw STT output has recognition errors and weak punctuation. An LLM pass fixes much of it, and users want to choose the provider (OpenAI, Groq, local LM Studio, vLLM…).

## Decision
- Optional "smart mode": one Chat Completions call (`POST {smart_llm_base_url}/chat/completions`) after STT; system prompt with correction rules, user message with the transcript.
- Config: `smart_llm_base_url` (default `https://api.openai.com/v1`), `smart_llm_model` (default `gpt-4.1` since ADR-0011; originally `gpt-4o-mini`), `smart_llm_api_key` falling back to `openai_api_key`.
- Toggled from the tray, persisted by writing only that key to the config file (`viper.WriteConfig` would freeze every default into the user's file); disabled at startup if no key or invalid URL.
- Any LLM failure or empty answer falls back to the raw transcript; dictation is never dropped.

## Consequences
- With smart mode on, the full transcript is sent to the configured host (documented in README).
- Adds one network round-trip of latency.
- Providers without an OpenAI-compatible endpoint need a gateway.
