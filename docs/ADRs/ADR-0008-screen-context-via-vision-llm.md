# ADR-0008: Screen context via a vision LLM

- **Status:** Accepted
- **Date:** 2026-12-01

## Context
Whisper and the corrector mishear domain words that are plainly visible on screen ("shutupandtype" → "Shadow Pen Type"). The app must stay app-agnostic (terminal, editor, chat), so the only universal source of context is a screenshot of the active window. Local OCR (tesseract) was planned first, but it needs layout reconstruction and noise filtering and cannot judge what is relevant.

## Decision
- On recording start, capture the active window (X11: `xdotool` + ImageMagick `import`; macOS: `screencapture -l` with the first on-screen layer-0 window from CoreGraphics), downscale to 1280 px JPEG and send it to an OpenAI-compatible vision model.
- The model returns JSON: `whisper_prompt` (short, for STT), `context` (a few sentences), `terms` (every distinctive on-screen token, verbatim). Parsing is lenient (code fences, prose, arrays); requests without `response_format` are retried when a server rejects it.
- Runs in parallel with recording; never delays recording start. After stop, STT waits at most `screen_context_wait` (default 3 s), then goes on without context. Each recording owns its job, so a late result never reaches the next dictation.
- Any failure is logged and non-fatal. Screenshot temp files are always deleted.
- Off by default (`screen_context`, tray toggle). `screen_context_base_url`, `_api_key`, `_model` default to the smart-mode values (ADR-0007).
- Rejected: sending the screenshot to the corrector after STT (does not help recognition, adds latency on the critical path).

## Consequences
- A screenshot of whatever window is active is sent to the configured host (documented in README); a local server keeps it on the machine.
- The vision call takes ~2–6 s; very short dictations may finish before context arrives.
- macOS needs the Screen Recording permission; Linux needs ImageMagick.
