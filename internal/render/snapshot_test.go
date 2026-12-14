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
