package widgets

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

const (
	DefaultCols = 12
	DefaultRows = 8
)

// OverlayConfig controls the optional built-in top overlay bar and live controls.
type OverlayConfig struct {
	Enabled      bool `json:"enabled"`
	Floating     bool `json:"floating,omitempty"`
	ShowTitle    bool `json:"show_title"`
	ShowTime     bool `json:"show_time"`
	ShowWeather  bool `json:"show_weather"`
	ShowControls bool `json:"show_controls"`
}

// Tile represents one placed widget on the 12x8 grid.
type Tile struct {
	ID         string         `json:"id"`
	Type       string         `json:"type"`
	X          int            `json:"x"`
	Y          int            `json:"y"`
	W          int            `json:"w"`
	H          int            `json:"h"`
	Z          int            `json:"z,omitempty"`
	Surface    string         `json:"surface,omitempty"`
	Frameless  bool           `json:"frameless,omitempty"`
	ShowHeader bool           `json:"show_header,omitempty"`
	Config     map[string]any `json:"config,omitempty"`
}

// Slide represents one frame layout or built-in view inside a multi-slide Frame Reel.
type Slide struct {
	ID          string        `json:"id"`
	Kind        string        `json:"kind,omitempty"` // "" or "custom" | "shadowbox" | "journal" | "species"
	Name        string        `json:"name,omitempty"`
	Disabled    bool          `json:"disabled,omitempty"`
	DurationSec int           `json:"duration_sec,omitempty"`
	RepeatEvery int           `json:"repeat_every,omitempty"` // 0 = once per loop, 1 = after every slide, 2 = every 2 slides, etc.
	MinBirds    int           `json:"min_birds,omitempty"`    // optional minimum species count required before playing slide
	MediaStyle  string        `json:"media_style,omitempty"`  // "" (follow frame) | "paperbirb" | "classic" | "illustrated" | "photo" | "pack:<slug>"
	FramedMat   bool          `json:"framed_mat"`
	Overlay     OverlayConfig `json:"overlay"`
	Tiles       []Tile        `json:"tiles"`
}

// FrameLayout defines a complete 12x8 grid layout (or multi-slide reel) shared by Live Displays and E-Ink.
type FrameLayout struct {
	Cols             int           `json:"cols"`
	Rows             int           `json:"rows"`
	Order            string        `json:"order,omitempty"`              // "" or "sequence" | "random"
	SpotlightSlideID string        `json:"spotlight_slide_id,omitempty"` // optional slide ID interleaved between other slides
	SpotlightEvery   int           `json:"spotlight_every,omitempty"`    // 0 = off, 1 = after every slide, 2 = every 2 slides, etc.
	MediaStyle       string        `json:"media_style,omitempty"`
	FramedMat        bool          `json:"framed_mat"`
	Overlay          OverlayConfig `json:"overlay"`
	Tiles            []Tile        `json:"tiles"`
	Slides           []Slide       `json:"slides,omitempty"`
}

// SizeSpec defines widget grid dimensions.
type SizeSpec struct {
	W int `json:"w"`
	H int `json:"h"`
}

// ConfigField describes one per-tile setting rendered in the Widget Inspector.
type ConfigField struct {
	Key     string   `json:"key"`
	Label   string   `json:"label"`
	Type    string   `json:"type"` // "bool" | "string" | "number" | "url" | "secret" | "select"
	Options []string `json:"options,omitempty"`
	Default any      `json:"default,omitempty"`
}

// SourceSpec defines an optional external JSON endpoint for declarative widget.json plugins.
type SourceSpec struct {
	URL        string            `json:"url"`
	Headers    map[string]string `json:"headers,omitempty"`
	RefreshSec int               `json:"refresh_sec,omitempty"`
}

// TemplateSpec defines the declarative visual output of a widget.json plugin.
type TemplateSpec struct {
	Kicker   string   `json:"kicker,omitempty"`
	Value    string   `json:"value,omitempty"`
	Subtitle string   `json:"subtitle,omitempty"`
	Rows     []string `json:"rows,omitempty"`
}

// Manifest describes a built-in or drop-in widget.json plugin.
type Manifest struct {
	ID               string        `json:"id"`
	Name             string        `json:"name"`
	Author           string        `json:"author,omitempty"`
	Version          string        `json:"version,omitempty"`
	Description      string        `json:"description,omitempty"`
	Builtin          bool          `json:"builtin,omitempty"`
	HasHeader        bool          `json:"has_header"`
	DefaultFrameless bool          `json:"default_frameless,omitempty"`
	DefaultSize      SizeSpec      `json:"default_size"`
	MinSize          SizeSpec      `json:"min_size"`
	ConfigFields     []ConfigField `json:"config_fields,omitempty"`
	Source           *SourceSpec   `json:"source,omitempty"`
	Template         *TemplateSpec `json:"template,omitempty"`
}

// RenderedCustom holds evaluated text fields for a declarative widget.json tile.
type RenderedCustom struct {
	Kicker   string   `json:"kicker,omitempty"`
	Value    string   `json:"value,omitempty"`
	Subtitle string   `json:"subtitle,omitempty"`
	Rows     []string `json:"rows,omitempty"`
}

func normalizeTiles(in []Tile) []Tile {
	clean := make([]Tile, 0, len(in))
	for i, t := range in {
		typ := strings.TrimSpace(t.Type)
		if typ == "" {
			continue
		}
		if strings.TrimSpace(t.ID) == "" {
			t.ID = fmt.Sprintf("t%d", i+1)
		}
		t.Type = typ
		if t.W < 1 {
			t.W = 2
		}
		if t.W > DefaultCols {
			t.W = DefaultCols
		}
		if t.H < 1 {
			t.H = 1
		}
		if t.H > DefaultRows {
			t.H = DefaultRows
		}
		if t.X < 0 {
			t.X = 0
		}
		if t.X+t.W > DefaultCols {
			t.X = DefaultCols - t.W
		}
		if t.Y < 0 {
			t.Y = 0
		}
		if t.Y+t.H > DefaultRows {
			t.Y = DefaultRows - t.H
		}
		if t.Z < 1 {
			t.Z = i + 1
		}
		clean = append(clean, t)
	}
	return clean
}

// EffectiveSlides returns the normalized slide list (synthesizing 1 slide from top-level Tiles if Slides is empty).
func (l *FrameLayout) EffectiveSlides() []Slide {
	if l == nil {
		return nil
	}
	if len(l.Slides) > 0 {
		return l.Slides
	}
	if len(l.Tiles) == 0 {
		return nil
	}
	return []Slide{{
		ID:          "s1",
		Name:        "Slide 1",
		DurationSec: 30,
		FramedMat:   l.FramedMat,
		Overlay:     l.Overlay,
		Tiles:       l.Tiles,
	}}
}

// IsCustomSlide reports whether a slide renders a 12x8 widget grid (vs an interactive built-in view).
func (sl Slide) IsCustomSlide() bool {
	k := strings.ToLower(strings.TrimSpace(sl.Kind))
	switch k {
	case "shadowbox", "journal", "species":
		return false
	default:
		return true
	}
}

// ExpandSlidesWithRepeats expands an active slide slice using per-slide RepeatEvery cadences
// (plus legacy FrameLayout SpotlightSlideID / SpotlightEvery fallback) without ever placing
// the same slide twice in a row or immediately before its own wrap-around turn.
func (l *FrameLayout) ExpandSlidesWithRepeats(base []Slide) []Slide {
	n := len(base)
	if n < 3 {
		return base
	}
	effEvery := func(sl Slide) int {
		ev := sl.RepeatEvery
		if ev <= 0 && l != nil && l.SpotlightSlideID != "" && l.SpotlightEvery > 0 && sl.ID == l.SpotlightSlideID {
			ev = l.SpotlightEvery
		}
		if ev < 0 {
			return 0
		}
		if ev > 5 {
			return 5
		}
		return ev
	}

	scheduledAfter := make([][]int, n)
	hasAny := false
	for every := 1; every <= 5; every++ {
		for r := 0; r < n; r++ {
			if effEvery(base[r]) != every {
				continue
			}
			for k := 1; k <= n-2; k++ {
				if k%every == 0 {
					idx := (r + k) % n
					scheduledAfter[idx] = append(scheduledAfter[idx], r)
					hasAny = true
				}
			}
		}
	}
	if !hasAny {
		return base
	}

	expanded := make([]Slide, 0, n*2)
	for i := 0; i < n; i++ {
		expanded = append(expanded, base[i])
		cands := scheduledAfter[i]
		if len(cands) == 0 {
			continue
		}
		lastID := base[i].ID
		kept := make([]int, 0, len(cands))
		for _, r := range cands {
			if base[r].ID != lastID {
				kept = append(kept, r)
				lastID = base[r].ID
			}
		}
		nextBaseID := base[(i+1)%n].ID
		for len(kept) > 0 && base[kept[len(kept)-1]].ID == nextBaseID {
			kept = kept[:len(kept)-1]
		}
		for _, r := range kept {
			expanded = append(expanded, base[r])
		}
	}
	return expanded
}

// EffectiveGridSlides returns enabled 12x8 custom grid slides suitable for E-Ink rendering
// (falling back to all custom slides if every slide is disabled), expanded with per-slide repeats.
func (l *FrameLayout) EffectiveGridSlides() []Slide {
	all := l.EffectiveSlides()
	if len(all) == 0 {
		return nil
	}
	enabled := make([]Slide, 0, len(all))
	fallback := make([]Slide, 0, len(all))
	for _, sl := range all {
		if sl.IsCustomSlide() && len(sl.Tiles) > 0 {
			fallback = append(fallback, sl)
			if !sl.Disabled {
				enabled = append(enabled, sl)
			}
		}
	}
	base := fallback
	if len(enabled) > 0 {
		base = enabled
	}
	return l.ExpandSlidesWithRepeats(base)
}

// GridSlideLayout returns a single-slide FrameLayout view for E-Ink grid slide index idx.
func (l *FrameLayout) GridSlideLayout(idx int) *FrameLayout {
	slides := l.EffectiveGridSlides()
	if len(slides) == 0 {
		return nil
	}
	if idx < 0 || idx >= len(slides) {
		idx = 0
	}
	sl := slides[idx]
	return &FrameLayout{
		Cols:       DefaultCols,
		Rows:       DefaultRows,
		MediaStyle: sl.MediaStyle,
		FramedMat:  sl.FramedMat,
		Overlay:    sl.Overlay,
		Tiles:      sl.Tiles,
	}
}

// SlideLayout returns a single-slide FrameLayout view for slide index idx.
func (l *FrameLayout) SlideLayout(idx int) *FrameLayout {
	slides := l.EffectiveSlides()
	if len(slides) == 0 {
		return nil
	}
	if idx < 0 || idx >= len(slides) {
		idx = 0
	}
	sl := slides[idx]
	return &FrameLayout{
		Cols:       DefaultCols,
		Rows:       DefaultRows,
		MediaStyle: sl.MediaStyle,
		FramedMat:  sl.FramedMat,
		Overlay:    sl.Overlay,
		Tiles:      sl.Tiles,
	}
}

func normalizeSlideMediaStyle(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	switch s {
	case "paperbirb", "classic", "illustrated", "photo":
		return s
	default:
		if strings.HasPrefix(s, "pack:") && len(s) > len("pack:") {
			slug := s[len("pack:"):]
			valid := true
			for _, r := range slug {
				if !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' || r == '_') {
					valid = false
					break
				}
			}
			if valid {
				return s
			}
		}
		return ""
	}
}

// NormalizeLayout clamps a FrameLayout (and any reel slides) to safe 12x8 bounds.
func NormalizeLayout(l *FrameLayout) *FrameLayout {
	if l == nil {
		return nil
	}
	out := *l
	out.Cols = DefaultCols
	out.Rows = DefaultRows
	out.MediaStyle = normalizeSlideMediaStyle(out.MediaStyle)
	if strings.EqualFold(strings.TrimSpace(out.Order), "random") {
		out.Order = "random"
	} else {
		out.Order = "sequence"
	}
	out.Tiles = normalizeTiles(l.Tiles)
	if len(l.Slides) > 0 {
		cleanSlides := make([]Slide, 0, len(l.Slides))
		for i, sl := range l.Slides {
			if strings.TrimSpace(sl.ID) == "" {
				sl.ID = fmt.Sprintf("s%d", i+1)
			}
			k := strings.ToLower(strings.TrimSpace(sl.Kind))
			if k == "" {
				sl.Kind = "custom"
			} else if validWidgetID.MatchString(k) {
				sl.Kind = k
			} else {
				sl.Kind = "custom"
			}
			if sl.MinBirds < 0 {
				sl.MinBirds = 0
			} else if sl.MinBirds > 50 {
				sl.MinBirds = 50
			}
			if strings.TrimSpace(sl.Name) == "" {
				sl.Name = fmt.Sprintf("Slide %d", i+1)
			}
			if sl.DurationSec != 0 && (sl.DurationSec < 5 || sl.DurationSec > 3600) {
				sl.DurationSec = 30
			}
			if sl.RepeatEvery < 0 {
				sl.RepeatEvery = 0
			} else if sl.RepeatEvery > 5 {
				sl.RepeatEvery = 5
			}
			sl.MediaStyle = normalizeSlideMediaStyle(sl.MediaStyle)
			sl.Tiles = normalizeTiles(sl.Tiles)
			cleanSlides = append(cleanSlides, sl)
		}
		// Migrate legacy layout-level SpotlightSlideID/SpotlightEvery onto Slide.RepeatEvery
		legacyID := strings.TrimSpace(out.SpotlightSlideID)
		legacyEvery := out.SpotlightEvery
		if legacyEvery > 5 {
			legacyEvery = 5
		}
		if legacyID != "" && legacyEvery > 0 {
			for i := range cleanSlides {
				if cleanSlides[i].ID == legacyID && cleanSlides[i].RepeatEvery == 0 {
					cleanSlides[i].RepeatEvery = legacyEvery
					break
				}
			}
		}
		out.SpotlightSlideID = ""
		out.SpotlightEvery = 0
		out.Slides = cleanSlides
		if len(cleanSlides) > 0 && len(out.Tiles) == 0 {
			for _, sl := range cleanSlides {
				if sl.IsCustomSlide() && len(sl.Tiles) > 0 {
					out.Tiles = sl.Tiles
					out.MediaStyle = sl.MediaStyle
					out.FramedMat = sl.FramedMat
					out.Overlay = sl.Overlay
					break
				}
			}
		}
	}
	return &out
}

// HasClockTile reports whether the layout displays a clock (via a clock tile or top overlay bar).
func (l *FrameLayout) HasClockTile() bool {
	if l == nil {
		return false
	}
	if l.Overlay.Enabled && l.Overlay.ShowTime {
		return true
	}
	for _, t := range l.Tiles {
		if t.Type == "clock" {
			return true
		}
	}
	return false
}

// LayoutSig returns a short deterministic hash of a FrameLayout for cache/ETag busting.
func (l *FrameLayout) LayoutSig() string {
	if l == nil {
		return ""
	}
	raw, err := json.Marshal(l)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:6])
}
