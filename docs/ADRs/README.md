# Architecture Decision Records

One file per decision: `ADR-{NNNN}-{kebab-title}.md`, numbered sequentially. Keep each ADR short (about one screen). To change a decision, add a new ADR and mark the old one `Superseded by ADR-NNNN`; small corrections can be edited in place.

| ADR | Title | Status |
|-----|-------|--------|
| [0001](ADR-0001-record-decisions-as-adrs.md) | Record decisions as ADRs | Accepted |
| [0002](ADR-0002-two-stt-backends.md) | Two STT backends: OpenAI API and local whisper.cpp | Accepted |
| [0003](ADR-0003-whisper-cpp-as-external-process.md) | whisper.cpp as an external `whisper-cli` process | Accepted |
| [0004](ADR-0004-recording-format-follows-backend.md) | Recording format follows the STT backend | Accepted |
| [0005](ADR-0005-platform-code-via-file-suffixes.md) | Platform code via file suffixes and OS tools | Accepted |
| [0006](ADR-0006-deliver-text-via-clipboard-and-paste.md) | Deliver text via clipboard and simulated paste | Accepted |
| [0007](ADR-0007-llm-post-processing-openai-compatible.md) | LLM post-processing via OpenAI-compatible API | Accepted |
| [0008](ADR-0008-spoken-mode-markers.md) | Spoken mode markers (PROSE/CODE/VERBATIM) | Rejected |

## Template

```markdown
# ADR-NNNN: Title

- **Status:** Proposed | Accepted | Rejected | Superseded by ADR-NNNN
- **Date:** YYYY-MM-DD

## Context
Why a decision is needed; constraints.

## Decision
What we do.

## Consequences
What follows, good and bad.
```
