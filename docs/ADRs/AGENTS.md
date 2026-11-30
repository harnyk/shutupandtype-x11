# ADRs

Architecture Decision Records for this project. One decision per file. Specs in `docs/superpowers/` are temporary and get compacted into ADRs with the `compact-specs` skill.

- Name: `ADR-{NNNN}-{kebab-title}.md`, next free number, zero-padded to 4 digits.
- Keep each ADR short (about one screen). Record the decision and why, not implementation details — those belong in code and issues.
- Write an ADR when an issue makes a decision that is costly to reverse or not obvious from the code.
- To change a decision, add a new ADR and set the old one to `Superseded by ADR-NNNN`. Small fixes go in place.
- No index file: the directory listing is the index.

Template:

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
