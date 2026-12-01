package main

import (
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// captureActiveWindow writes a PNG of the focused X11 window to a temp file.
// The returned path (if non-empty) must be removed by the caller.
func captureActiveWindow(ctx context.Context) (string, error) {
	out, err := exec.CommandContext(ctx, "xdotool", "getactivewindow").Output()
	if err != nil {
		return "", fmt.Errorf("xdotool getactivewindow: %w", err)
	}
	id := strings.TrimSpace(string(out))
	if id == "" {
		return "", fmt.Errorf("no active window")
	}
	path := screenshotTempPath()
	if out, err := exec.CommandContext(ctx, "import", "-window", id, "png:"+path).CombinedOutput(); err != nil {
		return path, fmt.Errorf("import -window %s: %w: %s", id, err, strings.TrimSpace(string(out)))
	}
	return path, nil
}
