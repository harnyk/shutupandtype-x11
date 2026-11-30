# ADR-0002: Two STT backends: OpenAI API and local whisper.cpp

- **Status:** Accepted
- **Date:** 2026-07-18

## Context
The cloud API is accurate and needs no setup, but costs money, needs network and sends audio off the machine. Local recognition avoids that at the price of a model download and CPU time.

## Decision
Support both backends behind one `Transcriber` interface, selected by `backend: openai | whisper` in config (default `openai`). Validation is per backend: API key for `openai`; `whisper_bin` and `whisper_model` for `whisper`.

## Consequences
- Features built on STT must work with both backends or degrade gracefully.
- The user provides the whisper model file; auto-download is out of scope.
