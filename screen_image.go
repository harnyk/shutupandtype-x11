package main

import (
	"bytes"
	"image"
	"image/jpeg"
	_ "image/png" // register the PNG decoder for screenshots
	"io"

	"golang.org/x/image/draw"
)

// screenshotMaxSide is the max length of the long side sent to the vision model.
const screenshotMaxSide = 1280

// encodeScreenshotJPEG decodes an image, downscales it so the long side is at
// most screenshotMaxSide (never upscaling) and re-encodes it as JPEG.
func encodeScreenshotJPEG(r io.Reader) ([]byte, error) {
	src, _, err := image.Decode(r)
	if err != nil {
		return nil, err
	}
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if long := max(w, h); long > screenshotMaxSide {
		w = (w*screenshotMaxSide + long/2) / long
		h = (h*screenshotMaxSide + long/2) / long
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)
		src = dst
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 80}); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
