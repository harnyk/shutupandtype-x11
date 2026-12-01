# Screen context via multimodal LLM — design

- **Date:** 2026-12-01
- **Issues:** #5 (rewritten), #6 (closed as obsolete), #7 (screen part), epic #11

## Intent

Whisper mishears domain and topic words that are plainly visible on screen:
"замёрджить пулл-реквест" → "замёрзнуть Paul-Rick West", "купим ёлку" → "тёлку".
The app must stay app-agnostic (terminal, Cursor, Telegram…), so the only source of
context is a screenshot of the active window.

Instead of local OCR + heuristic text cleanup (original #5/#6), the screenshot is sent
to a multimodal LLM that directly returns a short prompt for Whisper plus a richer
context description for the corrector (#8, later). One call replaces OCR, layout
reconstruction and noise filtering, and the model can judge what is relevant.

## Goals

- On recording start, capture the active window and ask a vision LLM for context, in
  parallel with recording, never delaying recording start.
- Feed the returned `whisper_prompt` to STT: `--prompt` for whisper-cli, `prompt` form
  field for the OpenAI transcription API (#7).
- Keep the richer `context` field in memory and in the log, ready for #8.
- Fully optional and non-fatal: any failure means "no context", dictation proceeds.

## Non-goals

- Tesseract / local OCR (dropped for now).
- Glossary (#9) — #7's glossary part lands with #9; the prompt builder should accept an
  optional glossary string so #9 only has to supply it.
- Feeding `context` to the corrector (#8).
- Dictation log (#10).
- Windows, Wayland.

## Anti-goals

- Recording start delayed by capture or the LLM call.
- A slow or failing vision call blocking or dropping a dictation.
- Screenshots left on disk.
- Whisper hallucinating the prompt text as the transcript (prompt echo) and pasting it.

## Constraints

- Go, existing structure: platform code via `_linux.go` / `_darwin.go` suffixes
  (ADR-0005), external tools via `exec` (ADR-0003 style).
- LLM access via the existing OpenAI-compatible Chat Completions setup (ADR-0007);
  endpoint, model and key configurable separately, defaulting to smart mode's.
- Whisper prompt limit ~224 tokens; Cyrillic is token-heavy.
- Privacy: the screenshot of whatever window is active (chats, terminals with secrets)
  goes to the configured LLM host. Off by default; README must say this plainly and
  mention that a local OpenAI-compatible server keeps it on the machine.

## Approaches considered

1. **Vision LLM at recording start → JSON {whisper_prompt, context}** (chosen).
   Helps Whisper itself, runs in parallel with recording, one call serves both STT
   and the future corrector.
2. **Screenshot only to the corrector after STT.** One call fewer, but Whisper still
   mishears and the corrector has to guess back from garbage. Rejected: the user wants
   to fix recognition at the source.
3. **Local OCR (tesseract) + heuristic cleanup** (original #5/#6). Fully local, but
   needs layout reconstruction and noise filtering, and cannot judge relevance.
   Postponed by the user.
4. Local vision model — too slow for this path; still reachable via approach 1 by
   pointing `smart_llm_base_url` at a local server.

## Decided

- **Trigger:** on hotkey press that starts recording, after `rec.Start()` succeeds,
  launch a goroutine: capture → downscale → vision call → parse JSON.
- **Capture:**
  - Linux/X11: `xdotool getactivewindow` → window id → `import -window <id>` to a temp
    file (ImageMagick, already a de facto dep via xdotool setups; add to README).
  - macOS: `screencapture -x -l <windowID>`; front window id obtained via cgo
    (`CGWindowListCopyWindowInfo`, frontmost layer-0 window of the frontmost app).
    Requires Screen Recording permission; document it.
  - Temp file deleted right after it is read.
- **Downscale** to max 1280 px on the long side, encode as JPEG, send as a base64
  `data:` URL in an `image_url` content part.
- **LLM call:** `POST {screen_context_base_url}/chat/completions`, model
  `screen_context_model`; base URL, model and key are configured separately from
  smart mode and each defaults to the smart-mode value. Request JSON output (`response_format: {"type":"json_object"}`), but also parse
  leniently (strip code fences, accept term arrays) and retry once without
  `response_format` on HTTP 400/422 because not all compatible servers honour it.
- **Response schema:**
  ```json
  {
    "whisper_prompt": "short text in the on-screen language(s): key terms, names, identifiers, topic; <= ~150 words",
    "context": "a few sentences: what app/task is shown, what is near the input, notable terms"
  }
  ```
  System prompt asks for the terms most likely to be dictated (names, project and
  technical terms, identifiers, topic words), written the way they should appear in
  the transcript, preserving the screen's language mix; no secrets-hunting, no
  commentary.
- **Timing:** when recording stops, wait for the context result at most
  `screen_context_wait` (default `1.5s`) **before** starting STT, since STT needs the
  prompt up front. If not ready, transcribe without prompt; the late result is
  discarded. The vision call has its own HTTP timeout (e.g. 15 s) and is cancelled
  via context when abandoned.
- **Concurrency:** each recording gets its own result holder (channel/struct); a stale
  result from a previous recording must never be used for the next one.
- **Prompt to STT (#7):** `buildSTTPrompt(glossary, screenPrompt)` — glossary first,
  screen prompt last (closest to the audio); truncated to a char budget that keeps the
  end (budget chosen to stay under ~224 tokens for Cyrillic, ~600 chars is a safe
  start). Empty → no prompt flag/field at all.
  - whisper-cli: `--prompt <text>` appended to the existing args.
  - OpenAI: `prompt` multipart field.
- **Echo guard (#7):** normalize transcript and prompt (lowercase, punctuation and
  whitespace collapsed). Treat the transcript as a hallucination only if it is a
  substring of the prompt **and** covers a large part of it (≥ 50% of the prompt's
  normalized length) **and** has at least 4 words, and only when the prompt itself has
  at least 8 words. A short dictation of an on-screen
  term ("пулл-реквест", "да", a name) is legitimately a substring of the prompt and
  must pass. *(Builder's call, thresholds tunable.)*
- **Empty / echo transcript handling:** unified in `run` (`main.go`) after
  `transcribe()`, for both backends: log, notify "Nothing recognized", reset the tray,
  **no** smart pass, clipboard write or paste. This also changes today's OpenAI
  behaviour, where an empty `text` overwrote the clipboard with "" and pasted nothing
  — that was a bug. *(Builder's call.)*
- **Config (viper keys, defaults):**
  - `screen_context` — `false`
  - `screen_context_model` — falls back to `smart_llm_model`
  - `screen_context_base_url` — falls back to `smart_llm_base_url`
  - `screen_context_api_key` — falls back to `smart_llm_api_key`, then `openai_api_key`
  - `screen_context_wait` — `1.5s`
  - Enabled only if an effective screen-context API key is available; otherwise log
    and disable at startup. Independent of `smart_mode` being on.
  - Tray: checkbox "Screen context", persisted like "Smart mode".
- **Logging:** capture duration, LLM duration, both JSON fields, final STT prompt,
  whether context arrived in time, any failure reason.
- **Tests:** pure functions unit-tested — JSON parsing (clean, fenced, missing fields,
  garbage), prompt building/truncation, echo guard, whisper args with/without prompt.
  Capture and the HTTP call are behind small interfaces/functions so the orchestration
  (wait/timeout/stale result) can be tested with fakes.
- **Issues:** rewrite #5 to this design, close #6 as obsolete (link this spec), note in
  #7 that the glossary part waits for #9. Record an ADR for "screen context via vision
  LLM instead of OCR" when compacting.

## Left to the builder

- File/func names and exact package layout within the flat `main` package.
- Downscale implementation (`golang.org/x/image/draw` vs. ImageMagick `-resize`).
- Exact system prompt wording and the char budget number, within the constraints above.
- How the tray checkbox is wired, following the existing smart-mode pattern.
