# ADR-0010: Personal glossary as a plain file, no built-in vocabulary

- **Status:** Accepted
- **Date:** 2026-12-01

## Context
Terms the user often says are misrecognized when they are not on screen. The app serves any profession, so a built-in vocabulary (e.g. Russian IT jargon) would be wrong for most users.

## Decision
- `glossary.txt` next to the config file: one term or phrase per line, spelled as it should appear; `#` comments and blank lines ignored; earlier lines win when the STT budget is tight.
- Created at startup from a commented template (format help, examples from several professions, advice for multilingual use) if missing; never overwritten. No active terms by default.
- Filled by the user or their LLM agent; re-read on every dictation, so edits apply without restart.
- Rejected: a `glossary:` list in `config.yaml` — agents editing YAML can break the config.

## Consequences
- Empty glossary = previous behaviour.
- Users dictating in several languages should prefer language-neutral terms and add names in each spelling (see ADR-0009 consequences).
