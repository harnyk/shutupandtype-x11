package main

import (
	"context"
	"errors"
	"testing"
	"time"
)

func okCapture(context.Context) ([]byte, error) { return []byte{1}, nil }

func TestScreenContextJob_success(t *testing.T) {
	j := startScreenContextJob(okCapture, func(context.Context, []byte) (ScreenContext, error) {
		return ScreenContext{WhisperPrompt: "p", Context: "c"}, nil
	}, time.Second)
	got, ok := j.Wait(time.Second)
	if !ok || got != (ScreenContext{"p", "c", ""}) {
		t.Fatalf("got %+v ok=%v", got, ok)
	}
}

func TestScreenContextJob_captureError(t *testing.T) {
	called := make(chan struct{}, 1)
	j := startScreenContextJob(func(context.Context) ([]byte, error) {
		return nil, errors.New("no window")
	}, func(context.Context, []byte) (ScreenContext, error) {
		called <- struct{}{}
		return ScreenContext{WhisperPrompt: "x"}, nil
	}, time.Second)
	if _, ok := j.Wait(time.Second); ok {
		t.Fatal("want ok=false on capture error")
	}
	select {
	case <-called:
		t.Fatal("describe must not run after capture error")
	default:
	}
}

func TestScreenContextJob_waitTimesOut(t *testing.T) {
	cancelled := make(chan struct{})
	j := startScreenContextJob(okCapture, func(ctx context.Context, _ []byte) (ScreenContext, error) {
		<-ctx.Done()
		close(cancelled)
		return ScreenContext{}, ctx.Err()
	}, 10*time.Second)
	start := time.Now()
	if _, ok := j.Wait(50 * time.Millisecond); ok {
		t.Fatal("want ok=false on timeout")
	}
	if d := time.Since(start); d > 200*time.Millisecond {
		t.Fatalf("Wait took %s", d)
	}
	select {
	case <-cancelled:
	case <-time.After(time.Second):
		t.Fatal("describe context was not cancelled")
	}
}

func TestScreenContextJob_independentJobs(t *testing.T) {
	release := make(chan struct{})
	a := startScreenContextJob(okCapture, func(context.Context, []byte) (ScreenContext, error) {
		<-release
		return ScreenContext{WhisperPrompt: "A"}, nil
	}, 10*time.Second)
	b := startScreenContextJob(okCapture, func(context.Context, []byte) (ScreenContext, error) {
		return ScreenContext{WhisperPrompt: "B"}, nil
	}, 10*time.Second)
	if got, ok := b.Wait(time.Second); !ok || got.WhisperPrompt != "B" {
		t.Fatalf("B got %+v ok=%v", got, ok)
	}
	close(release)
	if got, ok := a.Wait(time.Second); !ok || got.WhisperPrompt != "A" {
		t.Fatalf("A got %+v ok=%v", got, ok)
	}
}

func TestScreenContextJob_nil(t *testing.T) {
	var j *screenContextJob
	if _, ok := j.Wait(time.Second); ok {
		t.Fatal("nil job must return ok=false")
	}
}
