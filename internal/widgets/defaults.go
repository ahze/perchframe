package widgets

// DefaultLiveLayout returns a polished 6-slide starter reel (3 gallery layouts + Shadowbox + Journal + Species)
// for newly created Live Display frames and the default frame on fresh installs.
func DefaultLiveLayout() *FrameLayout {
	slides := []Slide{
		{
			ID:          "s1",
			Kind:        "custom",
			Name:        "Gallery",
			DurationSec: 60,
			FramedMat:   false,
			Overlay:     OverlayConfig{Enabled: true, Floating: true, ShowTitle: true, ShowTime: true, ShowWeather: true, ShowControls: true},
			Tiles: []Tile{
				{ID: "t1", Type: "bird_hero", X: 0, Y: 0, W: 12, H: 8, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
			},
		},
		{
			ID:          "s2",
			Kind:        "custom",
			Name:        "Field Guide",
			DurationSec: 60,
			FramedMat:   true,
			Overlay:     OverlayConfig{Enabled: true, ShowTitle: true, ShowTime: true, ShowWeather: true, ShowControls: true},
			Tiles: []Tile{
				{ID: "t3", Type: "bird_hero", X: 0, Y: 0, W: 6, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t4", Type: "field_guide", X: 6, Y: 0, W: 6, H: 4, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"show_traits": true, "show_note": true}},
				{ID: "t5", Type: "recent_log", X: 6, Y: 4, W: 6, H: 3, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"limit": "5", "show_time": true}},
				{ID: "t5b", Type: "yard_tally", X: 0, Y: 7, W: 12, H: 1, Z: 2, Surface: "card", Config: map[string]any{"show_brand": true}},
			},
		},
		{
			ID:          "s3",
			Kind:        "custom",
			Name:        "Last 4 Birds",
			DurationSec: 60,
			FramedMat:   true,
			Overlay:     OverlayConfig{Enabled: true, ShowTitle: true, ShowTime: true, ShowWeather: true, ShowControls: true},
			Tiles: []Tile{
				{ID: "t6", Type: "bird_hero", X: 0, Y: 0, W: 3, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t7", Type: "bird_hero", X: 3, Y: 0, W: 3, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t8", Type: "bird_hero", X: 6, Y: 0, W: 3, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t9", Type: "bird_hero", X: 9, Y: 0, W: 3, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t10", Type: "yard_tally", X: 0, Y: 7, W: 12, H: 1, Z: 2, Surface: "card", Config: map[string]any{"show_brand": true}},
			},
		},
		{
			ID:          "s4",
			Kind:        "shadowbox",
			Name:        "Shadowbox",
			DurationSec: 60,
		},
		{
			ID:          "s5",
			Kind:        "journal",
			Name:        "Journal",
			DurationSec: 60,
		},
		{
			ID:          "s6",
			Kind:        "species",
			Name:        "Species",
			DurationSec: 60,
		},
	}
	return NormalizeLayout(&FrameLayout{
		Cols:   DefaultCols,
		Rows:   DefaultRows,
		Order:  "sequence",
		Slides: slides,
	})
}

// DefaultEInkLayout returns a polished 3-slide battery-friendly starter reel for newly created E-Ink frames.
// Clock tiles are omitted by default so quiet wakeups skip redundant E-Ink redraws.
func DefaultEInkLayout() *FrameLayout {
	slides := []Slide{
		{
			ID:          "s1",
			Kind:        "custom",
			Name:        "Field Guide",
			DurationSec: 300,
			FramedMat:   true,
			Overlay:     OverlayConfig{Enabled: true, ShowTitle: true, ShowTime: false, ShowWeather: true},
			Tiles: []Tile{
				{ID: "t1", Type: "bird_hero", X: 0, Y: 0, W: 6, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t2", Type: "field_guide", X: 6, Y: 0, W: 6, H: 7, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"show_traits": true, "show_note": true}},
				{ID: "t3", Type: "yard_tally", X: 0, Y: 7, W: 12, H: 1, Z: 2, Surface: "card", Config: map[string]any{"show_brand": true}},
			},
		},
		{
			ID:          "s2",
			Kind:        "custom",
			Name:        "Last 4 Birds",
			DurationSec: 300,
			FramedMat:   true,
			Overlay:     OverlayConfig{Enabled: true, ShowTitle: true, ShowTime: false, ShowWeather: true},
			Tiles: []Tile{
				{ID: "t4", Type: "bird_hero", X: 0, Y: 0, W: 3, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t5", Type: "bird_hero", X: 3, Y: 0, W: 3, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t6", Type: "bird_hero", X: 6, Y: 0, W: 3, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t7", Type: "bird_hero", X: 9, Y: 0, W: 3, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t8", Type: "yard_tally", X: 0, Y: 7, W: 12, H: 1, Z: 2, Surface: "card", Config: map[string]any{"show_brand": true}},
			},
		},
		{
			ID:          "s3",
			Kind:        "custom",
			Name:        "Dashboard",
			DurationSec: 300,
			FramedMat:   true,
			Overlay:     OverlayConfig{Enabled: false, ShowTitle: true, ShowTime: false, ShowWeather: true},
			Tiles: []Tile{
				{ID: "t9", Type: "bird_hero", X: 0, Y: 0, W: 6, H: 7, Z: 1, Surface: "frameless", Frameless: true, Config: map[string]any{"slot": "auto", "show_name": true, "show_sci": true, "show_badge": true}},
				{ID: "t10", Type: "weather", X: 6, Y: 0, W: 6, H: 2, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"unit": "F", "show_sun": true}},
				{ID: "t11", Type: "recent_log", X: 6, Y: 2, W: 6, H: 3, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"limit": "5", "show_time": true}},
				{ID: "t12", Type: "hourly_chart", X: 6, Y: 5, W: 6, H: 2, Z: 2, Surface: "card", ShowHeader: true, Config: map[string]any{"show_labels": false}},
				{ID: "t13", Type: "yard_tally", X: 0, Y: 7, W: 12, H: 1, Z: 2, Surface: "card", Config: map[string]any{"show_brand": true}},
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
