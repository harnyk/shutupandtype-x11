package main

import (
	"context"
	"time"
)

type screenCaptureFunc func(ctx context.Context) ([]byte, error)
type screenDescribeFunc func(ctx context.Context, jpeg []byte) (ScreenContext, error)

// screenContextJob fetches screen context for exactly one recording. Each
// recording owns its job, so a late result can never leak into the next one.
type screenContextJob struct {
	done   chan struct{}
	res    ScreenContext
	err    error
	cancel context.CancelFunc
}

// startScreenContextJob runs capture and describe in the background under an
// overall timeout.
func startScreenContextJob(capture screenCaptureFunc, describe screenDescribeFunc, timeout time.Duration) *screenContextJob {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	j := &screenContextJob{done: make(chan struct{}), cancel: cancel}
	go func() {
		defer close(j.done)
		defer cancel()
		start := time.Now()
		img, err := capture(ctx)
		if err != nil {
			j.err = err
			eventLogf("screen context: capture failed after %s: %v", time.Since(start), err)
			return
		}
		eventLogf("screen context: captured in %s (%d bytes)", time.Since(start), len(img))
		start = time.Now()
		j.res, j.err = describe(ctx, img)
		if j.err != nil {
			eventLogf("screen context: describe failed after %s: %v", time.Since(start), j.err)
			return
		}
		eventLogf("screen context: described in %s; whisper_prompt=%q; context=%q; terms=%q",
			time.Since(start), j.res.WhisperPrompt, j.res.Context, j.res.Terms)
	}()
	return j
}

// Wait returns the result if it arrives within d. Otherwise the job is
// cancelled and ok is false. A nil job yields ok=false.
func (j *screenContextJob) Wait(d time.Duration) (ScreenContext, bool) {
	if j == nil {
		return ScreenContext{}, false
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-j.done:
		return j.res, j.err == nil
	case <-timer.C:
		j.cancel()
		eventLogf("screen context: not ready after %s, transcribing without it", d)
		return ScreenContext{}, false
	}
}
