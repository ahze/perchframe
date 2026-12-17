package widgets

// DefaultLiveLayout returns a calm, 8-foot-legible 4-slide ambient starter reel
// (Gallery + Field Guide + 2x2 Recent Quartet + Shadowbox) for Live Display frames.
// Interactive browse tools (Journal & Species) stay one tap away in the touch dock.
func DefaultLiveLayout() *FrameLayout {
	slides := []Slide{
		{
			ID:          "s1",
			Kind:        "custom",
			Name:        "Gallery",
			RepeatEvery: 1,
			FramedMat:   false,
			Overlay:     OverlayConfig{Enabled: true, Floating: true, ShowTitle: true, ShowTime: true, ShowWeather: true, ShowControls: true},
			Tiles: []Tile{
				{ID: "t1", Type: "bird_hero", X: 0, Y: 0, W: 12, H: 8, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
			},
		},
		{
			ID:        "s2",
			Kind:      "custom",
			Name:      "Field Guide",
			FramedMat: true,
			Overlay:   OverlayConfig{Enabled: true, ShowTitle: true, ShowTime: true, ShowWeather: true, ShowControls: true},
			Tiles: []Tile{
				{ID: "t3", Type: "bird_hero", X: 0, Y: 0, W: 6, H: 8, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t4", Type: "field_guide", X: 6, Y: 0, W: 6, H: 5, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"show_traits": true, "show_note": true}},
				{ID: "t5", Type: "recent_log", X: 6, Y: 5, W: 6, H: 3, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"limit": "4", "show_time": true}},
			},
		},
		{
			ID:        "s3",
			Kind:      "custom",
			Name:      "Recent Quartet",
			MinBirds:  2,
			FramedMat: true,
			Overlay:   OverlayConfig{Enabled: true, ShowTitle: true, ShowTime: true, ShowWeather: true, ShowControls: true},
			Tiles: []Tile{
				{ID: "t6", Type: "bird_hero", X: 0, Y: 0, W: 6, H: 4, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": false, "show_badge": true}},
				{ID: "t7", Type: "bird_hero", X: 6, Y: 0, W: 6, H: 4, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": false, "show_badge": true}},
				{ID: "t8", Type: "bird_hero", X: 0, Y: 4, W: 6, H: 4, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": false, "show_badge": true}},
				{ID: "t9", Type: "bird_hero", X: 6, Y: 4, W: 6, H: 4, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": false, "show_badge": true}},
			},
		},
		{
			ID:   "s4",
			Kind: "shadowbox",
			Name: "Shadowbox",
		},
	}
	return NormalizeLayout(&FrameLayout{
		Cols:   DefaultCols,
		Rows:   DefaultRows,
		Order:  "sequence",
		Slides: slides,
	})
}

// DefaultEInkLayout returns a high-legibility 2-slide battery-smart starter reel for E-Ink frames.
// Clocks are omitted and DurationSec is 0 (smart on-new-bird advance) so quiet wakeups return HTTP 304.
func DefaultEInkLayout() *FrameLayout {
	slides := []Slide{
		{
			ID:        "s1",
			Kind:      "custom",
			Name:      "Field Guide",
			FramedMat: true,
			Overlay:   OverlayConfig{Enabled: true, ShowTitle: true, ShowTime: false, ShowWeather: true},
			Tiles: []Tile{
				{ID: "t1", Type: "bird_hero", X: 0, Y: 0, W: 6, H: 8, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t2", Type: "field_guide", X: 6, Y: 0, W: 6, H: 5, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"show_traits": true, "show_note": true}},
				{ID: "t3", Type: "recent_log", X: 6, Y: 5, W: 6, H: 3, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"limit": "4", "show_time": true}},
			},
		},
		{
			ID:        "s2",
			Kind:      "custom",
			Name:      "Yard Snapshot",
			MinBirds:  2,
			FramedMat: true,
			Overlay:   OverlayConfig{Enabled: true, ShowTitle: true, ShowTime: false, ShowWeather: true},
			Tiles: []Tile{
				{ID: "t4", Type: "bird_hero", X: 0, Y: 0, W: 6, H: 5, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "1", "show_name": true, "show_sci": false, "show_badge": true}},
				{ID: "t5", Type: "bird_hero", X: 6, Y: 0, W: 6, H: 5, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "2", "show_name": true, "show_sci": false, "show_badge": true}},
				{ID: "t6", Type: "hourly_chart", X: 0, Y: 5, W: 8, H: 3, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"show_labels": true}},
				{ID: "t7", Type: "yard_tally", X: 8, Y: 5, W: 4, H: 3, Z: 2, Surface: "card", Config: map[string]any{"show_brand": true}},
			},
		},
	}
	return NormalizeLayout(&FrameLayout{
		Cols:   DefaultCols,
		Rows:   DefaultRows,
		Order:  "sequence",
		Slides: slides,
	})
}
