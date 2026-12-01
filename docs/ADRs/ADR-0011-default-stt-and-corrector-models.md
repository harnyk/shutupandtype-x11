# ADR-0011: Default STT and corrector models

- **Status:** Accepted
- **Date:** 2026-12-01

## Context
With context prompts (ADR-0009), the old defaults misbehaved in live tests. `whisper-1` translated English speech into Russian when the prompt was mostly Cyrillic (one recording replayed across 3 models × 4 prompts; only `whisper-1` switched language). `gpt-4o-mini` as corrector lost Russian case endings and pasted glossary terms into English sentences; `gpt-4.1-mini` did the same.

## Decision
- `openai_model_stt` default: `gpt-4o-mini-transcribe` (keeps the spoken language with any prompt).
- `smart_llm_model` default: `gpt-4.1` (correct in both languages, ~0.6–1 s). `gpt-5-mini` was also correct but took 12–21 s.

## Consequences
- Higher cost per corrector call than `gpt-4o-mini`.
- The vision model follows `smart_llm_model` unless `screen_context_model` is set, so it also defaults to `gpt-4.1`.
- Local whisper.cpp keeps the prompt-language issue; README advises setting `whisper_language` for single-language users.
