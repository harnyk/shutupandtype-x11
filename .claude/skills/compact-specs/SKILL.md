---
name: compact-specs
description: Compact accumulated specs and plans (docs/superpowers/) into short ADRs in docs/ADRs/ or discard them. Use when the user asks to compact, clean up, squash or archive specs, or to turn specs into ADRs.
---

# Compact specs into ADRs

Specs and plans in `docs/superpowers/` (`specs/`, `plans/`) are a temporary log of recent work. This skill distils the lasting decisions into ADRs and deletes the rest. Follow `docs/ADRs/AGENTS.md` for ADR format.

## Steps

1. **Inventory.** List all files in `docs/superpowers/`. Read the existing ADRs in `docs/ADRs/`.
2. **Extract decisions.** For each spec, list the decisions it makes (tables like "Decisions (locked)" are a good start). Ignore file layouts, test lists, examples and step-by-step plans.
3. **Check against code.** For every decision, verify what the code does now (grep/read). The code wins over the spec; note discrepancies.
4. **Classify each decision:**
   - **Already covered** by an ADR → nothing, or a small in-place fix if the ADR is inaccurate.
   - **New, lasting and not obvious from code** → new ADR.
   - **Changes an earlier decision** → new ADR; set the old one to `Superseded by ADR-NNNN`.
   - **Abandoned** (feature removed) → drop it; no ADR for removed experiments unless the user asks.
   - **Implementation detail / obvious from code** → drop.
5. **Propose a plan and wait for approval.** Show a table: spec → decision → action (new ADR title / update ADR-NNNN / drop) plus discrepancies found. Do not write or delete anything before the user agrees.
6. **Apply.** Write ADRs (next free numbers, date = date of the original decision), update superseded ones, delete the processed spec and plan files. Remove `docs/superpowers/` if it is empty.
7. **Deliver.** Commit on a new branch (`docs/compact-specs-YYYY-MM-DD`) and open a PR listing created/updated ADRs and deleted specs.

## Rules

- Fewer, shorter ADRs are better: merge closely related decisions, keep each about one screen.
- Never invent rationale: if a spec does not say why, write only what was decided, or ask the user.
- Do not touch specs for work that is still in progress unless the user says so.
