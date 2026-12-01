package main

import (
	"bytes"
	"image"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

func pngOfSize(t *testing.T, w, h int) *bytes.Reader {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))); err != nil {
		t.Fatal(err)
	}
	return bytes.NewReader(buf.Bytes())
}

func TestEncodeScreenshotJPEG(t *testing.T) {
	cases := []struct{ w, h, wantW, wantH int }{
		{2560, 1440, 1280, 720},
		{1000, 3000, 427, 1280},
		{800, 600, 800, 600},
	}
	for _, c := range cases {
		out, err := encodeScreenshotJPEG(pngOfSize(t, c.w, c.h))
		if err != nil {
			t.Fatal(err)
		}
		img, err := jpeg.Decode(bytes.NewReader(out))
		if err != nil {
			t.Fatalf("output is not JPEG: %v", err)
		}
		if b := img.Bounds(); b.Dx() != c.wantW || b.Dy() != c.wantH {
			t.Errorf("%dx%d -> %dx%d, want %dx%d", c.w, c.h, b.Dx(), b.Dy(), c.wantW, c.wantH)
		}
	}
}

func TestEncodeScreenshotJPEG_garbage(t *testing.T) {
	if _, err := encodeScreenshotJPEG(strings.NewReader("not an image")); err == nil {
		t.Fatal("want error")
	}
}
