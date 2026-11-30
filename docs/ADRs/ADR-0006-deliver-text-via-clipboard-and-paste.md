# ADR-0006: Deliver text via clipboard and simulated paste

- **Status:** Accepted
- **Date:** 2026-07-18

## Context
The transcript must land in whatever app has focus (terminal, editor, chat) without app-specific integrations.

## Decision
Copy the final text to the clipboard, then simulate a paste keystroke: Shift+Insert on X11 (works in terminals), Cmd+V on macOS via System Events.

## Consequences
- Works in any app that accepts paste; the clipboard content is replaced.
- macOS requires the Accessibility permission.
