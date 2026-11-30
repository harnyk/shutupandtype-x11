# ADR-0003: whisper.cpp as an external `whisper-cli` process

- **Status:** Accepted
- **Date:** 2026-07-18

## Context
whisper.cpp can be linked via cgo (libwhisper) or run as its CLI. Linking complicates builds on every platform and ties releases to a library version.

## Decision
Run `whisper-cli -m <model> -f <wav> -l <lang> -nt -np` as a subprocess and take trimmed stdout as the transcript. Always pass `-l`: `auto` when `whisper_language` is empty, because whisper-cli's own default `en` turns non-English speech into "(speaking in foreign language)".

## Consequences
- No cgo for STT; users install whisper.cpp themselves (e.g. Homebrew `whisper-cpp`).
- Non-zero exit or empty output is an error; stderr is logged.
- Extra features (prompt, token probabilities) are reached through CLI flags and output formats.
