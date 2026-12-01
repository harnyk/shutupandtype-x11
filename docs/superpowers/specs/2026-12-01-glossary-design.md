# Personal glossary — design

- **Date:** 2026-12-01
- **Issues:** #9, glossary parts of #7 and #8, epic #11

## Intent

Terms the user often says are misrecognized when they are not on screen
("замерджим" → "замёрзнем"). A personal glossary primes Whisper and the
corrector with them. The app serves any profession, so there is **no default
seed**: the glossary is empty until the user (or their LLM agent) fills it.

## Decided

- File `glossary.txt` next to the config (`~/.config/shutupandtype/glossary.txt`,
  or the directory of the config file in use). Created at startup from a
  template if missing; never overwritten.
- Format: one term or phrase per line, spelled as it should appear in output;
  blank lines and lines starting with `#` ignored; duplicates dropped; order kept
  (earlier lines win when the STT budget is tight).
- Template: short format explanation, a note that an LLM agent may fill it, and
  commented examples from several professions (IT, medicine, law, names).
- Re-read on every dictation, so edits apply without restart. Missing or
  unreadable file → no glossary (logged), dictation proceeds.
- STT prompt: terms joined with ", ", whole terms only, up to 200 runes; the
  glossary always comes first and is kept, the screen prompt gets the remaining
  budget of the 600 runes (truncated keeping its end).
- Corrector: full glossary in the `Glossary:` line of `<reference>`.
- Empty glossary → behaviour identical to today.

## Approaches considered

1. Separate plain-text file with a commented template (chosen): easy for people
   and agents to edit, cannot break the YAML config.
2. `glossary:` list in config.yaml — rejected: agents editing YAML can break the
   config; tray persistence rewrites the file.
3. Built-in IT seed — rejected by the user: wrong for other professions.
