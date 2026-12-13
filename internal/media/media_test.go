package media

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestNormalizeStyleAndOrder(t *testing.T) {
	if got := NormalizeStyle("paperplume"); got != StylePaperBIRB {
		t.Fatalf("expected paperbirb, got %q", got)
	}
	order := ParseOrder("paperplume,illustrated,photo,paperbirb", StylePhoto)
	if len(order) != 3 || order[0] != StylePaperBIRB || order[1] != StyleIllustrated || order[2] != StylePhoto {
		t.Fatalf("unexpected order: %v", order)
	}
}

func TestDownscaleJPEG(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 1600, 1200))
	for y := 0; y < 1200; y += 10 {
		for x := 0; x < 1600; x += 10 {
			src.SetNRGBA(x, y, color.NRGBA{R: 180, G: 60, B: 40, A: 200})
		}
	}
	var pngBuf bytes.Buffer
	if err := png.Encode(&pngBuf, src); err != nil {
		t.Fatal(err)
	}
	out, err := downscaleJPEG(pngBuf.Bytes(), 480, 82)
	if err != nil {
		t.Fatalf("downscaleJPEG failed: %v", err)
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(out))
	if err != nil {
		t.Fatalf("decode resized jpeg: %v", err)
	}
	if format != "jpeg" || cfg.Width != 480 || cfg.Height != 360 {
		t.Fatalf("expected 480x360 jpeg, got %s %dx%d", format, cfg.Width, cfg.Height)
	}
}
