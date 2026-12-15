package render

import (
	"bytes"
	"image/png"
	"testing"
)

func TestComposeSnapshotWithCaption(t *testing.T) {
	raw, err := ComposeSnapshotWithCaption(nil, 800, 480, true, "Northern Cardinal", "07:42 AM")
	if err != nil {
		t.Fatalf("ComposeSnapshotWithCaption failed: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("png.Decode failed: %v", err)
	}
	if img.Bounds().Dx() != 800 || img.Bounds().Dy() != 480 {
		t.Fatalf("unexpected dimensions %v", img.Bounds())
	}

	// Verify dark ink pixels were drawn in the bottom caption band
	inkPixels := 0
	for y := 410; y < 470; y++ {
		for x := 10; x < 790; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 < 60 && g>>8 < 60 && b>>8 < 60 {
				inkPixels++
			}
		}
	}
	if inkPixels < 50 {
		t.Fatalf("expected caption ink pixels in bottom band, got %d", inkPixels)
	}
}

func TestComposeSnapshotDefaultDimensions(t *testing.T) {
	raw, err := ComposeSnapshot(nil, 0, 0, false)
	if err != nil {
		t.Fatalf("ComposeSnapshot failed: %v", err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("png.Decode failed: %v", err)
	}
	if img.Bounds().Dx() != 800 || img.Bounds().Dy() != 480 {
		t.Fatalf("expected 800x480 default, got %v", img.Bounds())
	}
}

func TestComposeSnapshotDitherAndBMP(t *testing.T) {
	// 1-bit PNG (TRMNL / Kindle)
	raw1, ct1, err := ComposeSnapshotOptions(nil, Options{
		Width:      400,
		Height:     300,
		PaperTheme: true,
		Title:      "Blue Jay",
		Dither:     "1bit",
		Format:     "png",
	})
	if err != nil || ct1 != "image/png" {
		t.Fatalf("1bit png failed: ct=%q err=%v", ct1, err)
	}
	img1, err := png.Decode(bytes.NewReader(raw1))
	if err != nil {
		t.Fatalf("1bit png decode failed: %v", err)
	}
	for y := 0; y < 300; y += 10 {
		for x := 0; x < 400; x += 10 {
			r, g, b, _ := img1.At(x, y).RGBA()
			isBlack := r == 0 && g == 0 && b == 0
			isWhite := r == 0xffff && g == 0xffff && b == 0xffff
			if !isBlack && !isWhite {
				t.Fatalf("expected pure 1-bit pixel at (%d,%d), got (%d,%d,%d)", x, y, r, g, b)
			}
		}
	}

	// 7-color PNG (Inky Impression)
	raw7, ct7, err := ComposeSnapshotOptions(nil, Options{
		Width:      400,
		Height:     300,
		PaperTheme: true,
		Title:      "American Robin",
		Dither:     "7color",
		Format:     "png",
	})
	if err != nil || ct7 != "image/png" {
		t.Fatalf("7color png failed: ct=%q err=%v", ct7, err)
	}
	if _, err := png.Decode(bytes.NewReader(raw7)); err != nil {
		t.Fatalf("7color png decode failed: %v", err)
	}

	// 1-bit BMP (TRMNL / ESP32)
	rawBMP1, ctBMP1, err := ComposeSnapshotOptions(nil, Options{
		Width:      400,
		Height:     300,
		PaperTheme: true,
		Dither:     "1bit",
		Format:     "bmp",
	})
	if err != nil || ctBMP1 != "image/bmp" {
		t.Fatalf("1bit bmp failed: ct=%q err=%v", ctBMP1, err)
	}
	if len(rawBMP1) < 62 || rawBMP1[0] != 'B' || rawBMP1[1] != 'M' || rawBMP1[28] != 1 {
		t.Fatalf("invalid 1-bit BMP header: len=%d", len(rawBMP1))
	}

	// 24-bit BMP (7-color / full-color ESP32)
	rawBMP24, ctBMP24, err := ComposeSnapshotOptions(nil, Options{
		Width:      400,
		Height:     300,
		PaperTheme: true,
		Dither:     "7color",
		Format:     "bmp",
	})
	if err != nil || ctBMP24 != "image/bmp" {
		t.Fatalf("24bit bmp failed: ct=%q err=%v", ctBMP24, err)
	}
	if len(rawBMP24) < 54 || rawBMP24[0] != 'B' || rawBMP24[1] != 'M' || rawBMP24[28] != 24 {
		t.Fatalf("invalid 24-bit BMP header: len=%d", len(rawBMP24))
	}
}

func TestComposeSnapshotPaperBIRBSVG(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512">
	  <defs><clipPath id="body"><circle cx="256" cy="256" r="140"/></clipPath></defs>
	  <circle cx="256" cy="256" r="140" fill="#E03C31"/>
	  <g clip-path="url(#body)"><ellipse cx="212" cy="246" rx="34" ry="34" fill="#1D1A18"/></g>
	  <polygon points="204,220 158,240 204,260" fill="#F29E0B"/>
	</svg>`)

	raw, ct, err := ComposeSnapshotOptions(svg, Options{
		Width:      600,
		Height:     400,
		PaperTheme: true,
		Title:      "Northern Cardinal",
		Subtitle:   "08:15 AM",
		Dither:     "7color",
		Format:     "png",
	})
	if err != nil || ct != "image/png" {
		t.Fatalf("svg render failed: ct=%q err=%v", ct, err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("png decode failed: %v", err)
	}
	redPixels := 0
	for y := 60; y < 320; y++ {
		for x := 150; x < 450; x++ {
			r, g, b, _ := img.At(x, y).RGBA()
			if r>>8 > 200 && g>>8 < 50 && b>>8 < 50 {
				redPixels++
			}
		}
	}
	if redPixels < 1000 {
		t.Fatalf("expected red PaperBIRB pixels in center, got %d", redPixels)
	}
}
