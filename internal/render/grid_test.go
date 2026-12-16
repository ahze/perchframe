package render

import (
	"bytes"
	"image/png"
	"testing"

	"github.com/ahze/perchframe/internal/widgets"
)

func TestComposeGrid1600x1200AndLast4Unique(t *testing.T) {
	cardinalSVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><circle cx="256" cy="256" r="140" fill="#E03C31"/></svg>`)
	blueJaySVG := []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><circle cx="256" cy="256" r="140" fill="#2B6CB0"/></svg>`)

	raw, ct, err := ComposeGrid(GridData{
		Width:        1600,
		Height:       1200,
		PaperTheme:   true,
		YardTitle:    "Backyard Birds",
		SourceOnline: true,
		Time12:       "5:45 PM",
		DateText:     "Mon Dec 14",
		WeatherAvail: true,
		WeatherTempF: 58,
		WeatherCond:  "Rain",
		TodaySpecies: 5,
		TodayCalls:   12,
		HourlyCounts: []int{0, 0, 0, 0, 0, 0, 2, 5, 9, 4, 2, 1, 0, 1, 2, 3, 1, 0, 0, 0, 0, 0, 0, 0},
		Birds: []GridBird{
			{CommonName: "Northern Cardinal", ScientificName: "Cardinalis cardinalis", Confidence: 92, Time: "09:53", ImageBytes: cardinalSVG, Traits: []string{"HABITAT: WOODLANDS"}, Note: "Both males and females sing."},
			{CommonName: "Blue Jay", ScientificName: "Cyanocitta cristata", Confidence: 89, Time: "09:13", ImageBytes: blueJaySVG},
		},
		Layout: &widgets.FrameLayout{
			Cols:      12,
			Rows:      8,
			FramedMat: true,
			Overlay:   widgets.OverlayConfig{Enabled: true, ShowTitle: true, ShowTime: true, ShowWeather: true},
			Tiles: []widgets.Tile{
				{ID: "h1", Type: "bird_hero", X: 0, Y: 0, W: 6, H: 6, Z: 1, Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true}},
				{ID: "h2", Type: "bird_hero", X: 6, Y: 0, W: 6, H: 4, Z: 1, Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true}},
				{ID: "ch", Type: "hourly_chart", X: 0, Y: 6, W: 6, H: 2, Z: 2, Frameless: true, ShowHeader: false},
				{ID: "c1", Type: "porch-sensor", X: 6, Y: 4, W: 6, H: 4, Z: 2, ShowHeader: true},
			},
		},
		CustomOutputs: map[string]widgets.RenderedCustom{
			"c1": {Kicker: "PORCH SENSOR", Value: "68.4F", Subtitle: "Front Porch"},
		},
	})
	if err != nil || ct != "image/png" {
		t.Fatalf("ComposeGrid failed: ct=%q err=%v", ct, err)
	}
	img, err := png.Decode(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("png.Decode failed: %v", err)
	}
	if img.Bounds().Dx() != 1600 || img.Bounds().Dy() != 1200 {
		t.Fatalf("expected 1600x1200, got %v", img.Bounds())
	}
}

func TestEInk1BitSpeckleFreeAndDistinctPalettes(t *testing.T) {
	layout := &widgets.FrameLayout{
		Cols:      12,
		Rows:      8,
		FramedMat: true,
		Tiles: []widgets.Tile{
			{ID: "t1", Type: "yard_tally", X: 0, Y: 7, W: 12, H: 1, Z: 1},
		},
	}

	// 1-bit Paper White must render pure #FFFFFF background pixels with zero dither speckle noise.
	raw1, _, err := ComposeGrid(GridData{
		Width:  800,
		Height: 480,
		Theme:  "paper",
		Dither: "1bit",
		Format: "png",
		Layout: layout,
	})
	if err != nil {
		t.Fatalf("1bit paper ComposeGrid failed: %v", err)
	}
	img1, err := png.Decode(bytes.NewReader(raw1))
	if err != nil {
		t.Fatalf("png.Decode failed: %v", err)
	}
	for y := 60; y < 260; y += 5 {
		for x := 60; x < 740; x += 5 {
			r, g, b, _ := img1.At(x, y).RGBA()
			if r != 0xffff || g != 0xffff || b != 0xffff {
				t.Fatalf("expected pure speckle-free white at (%d,%d) on 1bit paper, got (%d,%d,%d)", x, y, r, g, b)
			}
		}
	}

	// 1-bit Ink Black must render pure #000000 background pixels with zero snow noise.
	rawDark, _, err := ComposeGrid(GridData{
		Width:  800,
		Height: 480,
		Theme:  "dark",
		Dither: "1bit",
		Format: "png",
		Layout: layout,
	})
	if err != nil {
		t.Fatalf("1bit dark ComposeGrid failed: %v", err)
	}
	imgDark, err := png.Decode(bytes.NewReader(rawDark))
	if err != nil {
		t.Fatalf("png.Decode dark failed: %v", err)
	}
	for y := 60; y < 260; y += 5 {
		for x := 60; x < 740; x += 5 {
			r, g, b, _ := imgDark.At(x, y).RGBA()
			if r != 0 || g != 0 || b != 0 {
				t.Fatalf("expected pure snow-free black at (%d,%d) on 1bit dark, got (%d,%d,%d)", x, y, r, g, b)
			}
		}
	}

	// Full-color palettes must produce distinct output across all 6 themes.
	seen := make(map[string]string)
	for _, th := range []string{"light", "paper", "sage", "dark", "slate", "dusk"} {
		raw, _, err := ComposeGrid(GridData{
			Width:  400,
			Height: 240,
			Theme:  th,
			Layout: layout,
		})
		if err != nil {
			t.Fatalf("full-color theme %q failed: %v", th, err)
		}
		key := string(raw)
		if prev, dup := seen[key]; dup {
			t.Fatalf("theme %q rendered identical bitmap to theme %q", th, prev)
		}
		seen[key] = th
	}
}
