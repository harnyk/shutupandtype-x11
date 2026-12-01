# ADR-0005: Platform code via file suffixes and OS tools

- **Status:** Accepted
- **Date:** 2026-07-18

## Context
The app runs on Linux (X11) and macOS. Hotkeys, recording, clipboard and paste differ per OS, while the pipeline is the same.

## Decision
Keep shared orchestration in `main.go` and put OS-specific code in thin `*_linux.go` / `*_darwin.go` files selected by Go filename suffixes. Prefer well-known external tools over native bindings:

| Concern | Linux | macOS |
|---------|-------|-------|
| Hotkey | X11 `GrabKey` | in-process event tap (Accessibility) |
| Recording | `ffmpeg -f alsa` | `ffmpeg -f avfoundation` |
| Clipboard | `xclip` | `pbcopy` |
| Paste | `xdotool` | `osascript` |
| Screen capture | `xdotool` + ImageMagick `import` | `screencapture` + CoreGraphics |

Tray (`getlantern/systray`) and the single-instance `flock` lock are shared. Default hotkey on both: Ctrl+Shift+F12.

## Consequences
- Runtime dependencies must be installed and documented per OS.
- Wayland and Windows are not supported; adding them means new suffix files.
