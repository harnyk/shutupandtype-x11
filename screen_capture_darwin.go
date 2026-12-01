package main

/*
#cgo LDFLAGS: -framework CoreGraphics -framework CoreFoundation
#include <CoreGraphics/CoreGraphics.h>
#include <CoreFoundation/CoreFoundation.h>

// frontWindowID returns the id of the frontmost normal (layer 0) on-screen
// window, or 0 if none. CGWindowList returns windows front to back.
static unsigned int frontWindowID(void) {
	CFArrayRef list = CGWindowListCopyWindowInfo(
		kCGWindowListOptionOnScreenOnly | kCGWindowListExcludeDesktopElements, kCGNullWindowID);
	if (!list) return 0;
	unsigned int found = 0;
	CFIndex n = CFArrayGetCount(list);
	for (CFIndex i = 0; i < n && !found; i++) {
		CFDictionaryRef w = (CFDictionaryRef)CFArrayGetValueAtIndex(list, i);
		int layer = -1;
		CFNumberRef layerRef = (CFNumberRef)CFDictionaryGetValue(w, kCGWindowLayer);
		if (!layerRef || !CFNumberGetValue(layerRef, kCFNumberIntType, &layer) || layer != 0) continue;
		int id = 0;
		CFNumberRef idRef = (CFNumberRef)CFDictionaryGetValue(w, kCGWindowNumber);
		if (idRef && CFNumberGetValue(idRef, kCFNumberIntType, &id) && id > 0) found = (unsigned int)id;
	}
	CFRelease(list);
	return found;
}
*/
import "C"

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// captureActiveWindow writes a PNG of the frontmost window to a temp file.
// Requires the Screen Recording permission. The returned path (if non-empty)
// must be removed by the caller.
func captureActiveWindow(ctx context.Context) (string, error) {
	id := uint(C.frontWindowID())
	if id == 0 {
		return "", fmt.Errorf("no frontmost window")
	}
	path := screenshotTempPath()
	if out, err := exec.CommandContext(ctx, "screencapture", "-x", "-o", "-l", fmt.Sprint(id), path).CombinedOutput(); err != nil {
		return path, fmt.Errorf("screencapture: %w: %s", err, strings.TrimSpace(string(out)))
	}
	if st, err := os.Stat(path); err != nil || st.Size() == 0 {
		return path, fmt.Errorf("screencapture produced no image (Screen Recording permission missing?)")
	}
	return path, nil
}
