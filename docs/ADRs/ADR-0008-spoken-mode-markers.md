# ADR-0008: Spoken mode markers (PROSE/CODE/VERBATIM)

- **Status:** Rejected
- **Date:** 2026-10-01 (rejected 2026-11-30)

## Context
Smart mode initially let the user switch the LLM between PROSE (polish), CODE (recover symbols from dictated code) and VERBATIM (minimal cleanup) by saying configurable marker phrases (`smart_markers`) inside the utterance.

## Decision
Removed (#3). In practice the modes did not prove useful, and markers were themselves misrecognized. Smart mode is now a single plain STT-error corrector (ADR-0007).

## Consequences
- `smart_markers` is no longer read; old configs containing it keep working.
- Simpler prompt, easier to extend with context (screen text, glossary).
