# ADR-0009: Context reaches STT as a prompt and the corrector as a reference

- **Status:** Accepted
- **Date:** 2026-12-01

## Context
Screen context (ADR-0008) and the glossary (ADR-0010) must help both the recognizer and the corrector without making either worse. Whisper's prompt is limited (~224 tokens) and is treated as preceding speech; the corrector tends to "fix" identifiers into plain words when it has no context.

## Decision
- **STT:** one prompt for both backends (`--prompt` / `prompt` field), max 600 runes: glossary first and kept (whole terms, up to 200 runes), then the screen `whisper_prompt` truncated to the rest, keeping its end.
- **Echo guard:** a transcript that is a substring of the prompt covering ≥ 50 % of it, with ≥ 4 words and a prompt of ≥ 8 words, is treated as a hallucinated echo and dropped. Short dictations of on-screen terms pass.
- **Corrector:** with context, the user message is `<transcript>…</transcript><reference>Screen / On-screen terms / Glossary</reference>`, and extra rules are appended: take spelling from the reference but inflect it to fit the sentence; keep URLs, paths, commands and identifiers verbatim; keep the transcript's language; never insert reference text or drop spoken words. Without context the request is unchanged.

## Consequences
- On-screen identifiers and glossary terms survive both stages (verified live).
- Prompt rules are not fully reliable: one-language glossary terms (e.g. Cyrillic slang) can leak into sentences in another language, even with gpt-4.1. Mitigated by glossary guidance (ADR-0010), not by code.
