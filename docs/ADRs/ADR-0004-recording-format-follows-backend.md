# ADR-0004: Recording format follows the STT backend

- **Status:** Accepted
- **Date:** 2026-07-18

## Context
The OpenAI API accepts compressed audio; whisper-cli expects 16 kHz mono PCM WAV.

## Decision
Record with ffmpeg in the format the active backend needs: MP3 for `openai`, WAV 16 kHz mono for `whisper`. The format depends on the backend, not on the OS.

## Consequences
- No conversion step between recording and transcription.
- Switching backend changes the recorder output format.
