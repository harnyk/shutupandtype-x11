# Corrector gets screen context — design

- **Date:** 2026-12-01
- **Issues:** #8 (screen part; glossary part lands with #9), epic #11
- **Builds on:** `2026-12-01-screen-context-design.md` (PR #13)

## Intent

With screen context, Whisper now hears on-screen identifiers correctly
(`Shutupandtype-x11` instead of "Shadow Pen Type X11"), but smart mode then
"corrects" them into plain words (`Shut Up and Type x11`) because the corrector
sees only the transcript. The corrector must see the same context and keep
on-screen spellings. The user wants to dictate exact technical text (URLs,
paths, commands, identifiers).

## Goals / non-goals

- Goal: pass `ScreenContext` (already available in `run` after `job.Wait`) to the
  smart corrector; keep on-screen spellings; fix sound-alike words that clearly
  fit the context better.
- Goal: behaviour without context is byte-for-byte unchanged (same system prompt,
  user message = raw transcript).
- Non-goal: glossary content (#9) — only a slot for it.
- Anti-goal: corrector inserting, quoting, answering or continuing on-screen text.
- Anti-goal: the joke example pair from the epic text must not appear in prompts
  or tests.

## Approaches

1. **Reference section in the user message + extra rules in the system prompt
   only when a reference exists** (chosen). Keeps the no-context path unchanged
   and the reference clearly separated from the text to correct.
2. Reference in the system prompt. Rejected: mixes per-dictation data with rules,
   and the no-context prompt would have to change shape anyway.
3. Send the screenshot to the corrector too. Rejected: second image call, slower;
   the vision model already summarised it.

## Decided

- `type smartReference struct { Screen ScreenContext; Glossary string }`;
  `empty()` when all three strings are blank.
- `SmartTransformer.Transform(transcript string, ref smartReference)`.
- With a reference, user message:
  ```
  <transcript>
  …
  </transcript>
  <reference>
  Screen: <context>            (omitted if empty)
  On-screen terms: <whisper_prompt>   (omitted if empty)
  Glossary: <glossary>         (omitted if empty)
  </reference>
  ```
  and system prompt = `smartSystemPrompt` + `smartReferenceRules`:
  correct only the text inside `<transcript>`; `<reference>` is background only;
  when a word or phrase sounds like a term from the reference, write it exactly as
  in the reference (case, hyphens, digits, punctuation inside the token); keep
  URLs, paths, commands and identifiers verbatim; otherwise replace a word only
  with a phonetically close alternative that clearly fits better; when unsure,
  keep it; never insert, quote, answer or continue reference text; output only the
  corrected transcript, without tags.
- Output: if the model still wraps the answer in `<transcript>` tags, strip them.
- `run`: `smartTransform(rawText, smartReference{Screen: sc})`.
- Tests: message building with/without reference (no-context path equals today's
  exactly), partial references, tag stripping, HTTP test sending the reference.
  Examples: "Shutupandtype-x11", "pull request".
- Live check: replay the logged case (transcript "Подключаем репозиторий
  Shutupandtype-x11" + its context) against the real API; the identifier must
  survive.

## Addendum: exhaustive `terms`

The short `whisper_prompt` (≤150 words, sized for Whisper) dropped on-screen
tokens the user dictated (a git branch name). The vision model now also returns
`terms`: every distinctive token visible, verbatim, unselected (string or array).
The corrector's `On-screen terms:` line uses `terms` and falls back to
`whisper_prompt`; Whisper still gets only `whisper_prompt`. Cost: longer vision
output — live check went from ~2–3 s to ~5.8 s (hidden inside recording, but
short dictations may now miss the `screen_context_wait` window).
