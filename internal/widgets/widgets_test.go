package widgets

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestNormalizeLayout(t *testing.T) {
	l := NormalizeLayout(&FrameLayout{
		Cols: 99,
		Rows: 99,
		Tiles: []Tile{
			{ID: "t1", Type: "bird_hero", X: -2, Y: 0, W: 20, H: 10},
			{ID: "t2", Type: "clock", X: 11, Y: 7, W: 3, H: 2},
			{Type: ""},
		},
	})
	if l.Cols != 12 || l.Rows != 8 {
		t.Fatalf("expected 12x8, got %dx%d", l.Cols, l.Rows)
	}
	if len(l.Tiles) != 2 {
		t.Fatalf("expected 2 valid tiles, got %d", len(l.Tiles))
	}
	if l.Tiles[0].X != 0 || l.Tiles[0].W != 12 || l.Tiles[0].H != 8 {
		t.Fatalf("unexpected clamped tile 0: %+v", l.Tiles[0])
	}
	if l.Tiles[1].X != 9 || l.Tiles[1].Y != 6 {
		t.Fatalf("unexpected clamped tile 1: %+v", l.Tiles[1])
	}
}

func TestInstallAndEvalCustomWidget(t *testing.T) {
	sensorSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"state": "68.4",
			"attributes": map[string]any{
				"friendly_name": "Front Porch",
			},
		})
	}))
	defer sensorSrv.Close()

	manifestSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "porch-sensor",
			"name": "Porch Sensor",
			"author": "ahze",
			"default_size": {"w": 3, "h": 2},
			"source": {"url": "{{config.url}}", "refresh_sec": 60},
			"config_fields": [{"key": "url", "label": "URL", "type": "url"}],
			"template": {
				"kicker": "{{yard.title}}",
				"value": "{{data.state}}F",
				"subtitle": "{{data.attributes.friendly_name}}"
			}
		}`))
	}))
	defer manifestSrv.Close()

	st := NewStore(t.TempDir())
	m, err := st.InstallFromURL(context.Background(), manifestSrv.URL+"/widget.json")
	if err != nil {
		t.Fatalf("InstallFromURL failed: %v", err)
	}
	if m.ID != "porch-sensor" || !m.HasHeader {
		t.Fatalf("unexpected manifest: %+v", m)
	}

	rendered := st.EvalCustom(
		context.Background(),
		m,
		map[string]any{"url": sensorSrv.URL},
		map[string]any{"yard": map[string]any{"title": "Backyard Birds"}},
	)
	if rendered.Kicker != "Backyard Birds" || rendered.Value != "68.4F" || rendered.Subtitle != "Front Porch" {
		t.Fatalf("unexpected eval output: %+v", rendered)
	}

	if err := st.Remove("porch-sensor"); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}
	if _, ok := st.GetCustom("porch-sensor"); ok {
		t.Fatalf("expected porch-sensor to be removed")
	}
}

func TestNormalizeMultiSlideReel(t *testing.T) {
	l := NormalizeLayout(&FrameLayout{
		Slides: []Slide{
			{
				ID:          "s1",
				Name:        "Field Guide",
				DurationSec: 2,
				Tiles: []Tile{
					{ID: "t1", Type: "bird_hero", X: 0, Y: 0, W: 7, H: 8},
				},
			},
			{
				ID:          "s2",
				Name:        "Last 4",
				DurationSec: 9999,
				Tiles: []Tile{
					{ID: "t2", Type: "bird_hero", X: 0, Y: 0, W: 3, H: 8},
					{ID: "t3", Type: "bird_hero", X: 3, Y: 0, W: 3, H: 8},
				},
			},
		},
	})
	slides := l.EffectiveSlides()
	if len(slides) != 2 {
		t.Fatalf("expected 2 slides, got %d", len(slides))
	}
	if slides[0].DurationSec != 30 {
		t.Fatalf("expected default duration 30s for out-of-range low, got %d", slides[0].DurationSec)
	}
	if slides[1].DurationSec != 30 {
		t.Fatalf("expected default duration 30s for out-of-range high, got %d", slides[1].DurationSec)
	}
	if len(l.Tiles) != 1 || l.Tiles[0].ID != "t1" {
		t.Fatalf("expected top-level tiles synced from slide 0, got %+v", l.Tiles)
	}
	s1Layout := l.SlideLayout(1)
	if len(s1Layout.Tiles) != 2 || s1Layout.Tiles[0].ID != "t2" {
		t.Fatalf("expected SlideLayout(1) to return slide 1 tiles, got %+v", s1Layout.Tiles)
	}
}

func TestDefaultLiveLayoutAndPerSlideRepeat(t *testing.T) {
	def := DefaultLiveLayout()
	if def.Slides[0].Name != "Gallery" || def.Slides[0].RepeatEvery != 1 {
		t.Fatalf("expected default slide s1 Gallery RepeatEvery=1, got name=%q every=%d", def.Slides[0].Name, def.Slides[0].RepeatEvery)
	}
	for i := 1; i < len(def.Slides); i++ {
		if def.Slides[i].RepeatEvery != 0 {
			t.Fatalf("expected default slide %d (%s) RepeatEvery=0, got %d", i, def.Slides[i].Name, def.Slides[i].RepeatEvery)
		}
	}
	if def.SpotlightSlideID != "" || def.SpotlightEvery != 0 {
		t.Fatalf("expected legacy spotlight fields cleared after normalization, got id=%q every=%d", def.SpotlightSlideID, def.SpotlightEvery)
	}

	// Legacy SpotlightSlideID / SpotlightEvery must migrate cleanly onto Slide.RepeatEvery.
	migrated := NormalizeLayout(&FrameLayout{
		SpotlightSlideID: "s2",
		SpotlightEvery:   2,
		Slides: []Slide{
			{ID: "s1", Tiles: []Tile{{ID: "t1", Type: "bird_hero", W: 12, H: 8}}},
			{ID: "s2", Kind: "shadowbox", Name: "Shadowbox"},
			{ID: "s3", Tiles: []Tile{{ID: "t3", Type: "weather", W: 4, H: 2}}},
			{ID: "s4", Kind: "species", Name: "Species"},
		},
	})
	if migrated.Slides[1].RepeatEvery != 2 || migrated.SpotlightSlideID != "" {
		t.Fatalf("expected legacy spotlight migrated onto s2 RepeatEvery=2, got %+v", migrated.Slides[1])
	}

	// Per-slide custom art pack pin ("pack:<slug>") and multi-slide RepeatEvery must work cleanly.
	customPinned := NormalizeLayout(&FrameLayout{
		Slides: []Slide{
			{ID: "s1", RepeatEvery: 1, MediaStyle: "pack:vintage-audubon", Tiles: []Tile{{ID: "t1", Type: "bird_hero", W: 12, H: 8}}},
			{ID: "s2", Tiles: []Tile{{ID: "t2", Type: "clock", W: 4, H: 2}}},
			{ID: "s3", RepeatEvery: 2, Tiles: []Tile{{ID: "t3", Type: "weather", W: 4, H: 2}}},
			{ID: "s4", Tiles: []Tile{{ID: "t4", Type: "yard_tally", W: 12, H: 1}}},
		},
	})
	if customPinned.Slides[0].MediaStyle != "pack:vintage-audubon" {
		t.Fatalf("expected pack:vintage-audubon preserved, got %q", customPinned.Slides[0].MediaStyle)
	}
	gridSteps := customPinned.EffectiveGridSlides()
	if len(gridSteps) < 6 {
		t.Fatalf("expected expanded multi-repeat grid steps, got len=%d", len(gridSteps))
	}
	for i := range gridSteps {
		next := gridSteps[(i+1)%len(gridSteps)]
		if gridSteps[i].ID == next.ID {
			t.Fatalf("adjacent duplicate slide %q at step %d -> %d in %+v", gridSteps[i].ID, i, (i+1)%len(gridSteps), gridSteps)
		}
	}
}

func TestPublicListStripsHeadersAndSecretKeys(t *testing.T) {
	manifestSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "ha-sensor",
			"name": "HA Sensor",
			"author": "ahze",
			"default_size": {"w": 4, "h": 2},
			"source": {"url": "{{config.url}}", "headers": {"Authorization": "Bearer {{config.token}}"}, "refresh_sec": 60},
			"config_fields": [
				{"key": "url", "label": "URL", "type": "url"},
				{"key": "token", "label": "Token", "type": "secret"}
			],
			"template": {"value": "{{data.state}}"}
		}`))
	}))
	defer manifestSrv.Close()

	st := NewStore(t.TempDir())
	if _, err := st.InstallFromURL(context.Background(), manifestSrv.URL+"/widget.json"); err != nil {
		t.Fatalf("InstallFromURL failed: %v", err)
	}
	pub := st.PublicList()
	found := false
	for _, m := range pub {
		if m.ID == "ha-sensor" {
			found = true
			if m.Source != nil && len(m.Source.Headers) > 0 {
				t.Fatalf("expected PublicList to strip Source.Headers, got %+v", m.Source.Headers)
			}
		}
	}
	if !found {
		t.Fatalf("expected ha-sensor in PublicList")
	}
	secrets := st.SecretConfigKeys()
	if !secrets["ha-sensor"]["token"] || secrets["ha-sensor"]["url"] {
		t.Fatalf("unexpected SecretConfigKeys: %+v", secrets)
	}
}

func TestNegativeCachingAndURLInterpolation(t *testing.T) {
	hits := 0
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		http.Error(w, "boom", http.StatusInternalServerError)
	}))
	defer failSrv.Close()

	st := NewStore(t.TempDir())
	m := Manifest{
		ID:       "fail-test",
		Name:     "Fail Test",
		Source:   &SourceSpec{URL: failSrv.URL + "/api?q={{config.city}}", RefreshSec: 60},
		Template: &TemplateSpec{Value: "{{data.val}}"},
	}
	_ = st.EvalCustom(context.Background(), m, map[string]any{"city": "New York/East"}, nil)
	_ = st.EvalCustom(context.Background(), m, map[string]any{"city": "New York/East"}, nil)
	if hits != 1 {
		t.Fatalf("expected negative cache to limit failed source hits to 1, got %d", hits)
	}
}

func TestNormalizeTileIDsBeyondNine(t *testing.T) {
	tiles := make([]Tile, 12)
	for i := range tiles {
		tiles[i] = Tile{Type: "clock", X: i % 12, Y: 0, W: 1, H: 1}
	}
	l := NormalizeLayout(&FrameLayout{Tiles: tiles})
	seen := make(map[string]bool)
	for _, tile := range l.Tiles {
		if seen[tile.ID] {
			t.Fatalf("duplicate generated tile ID: %s", tile.ID)
		}
		seen[tile.ID] = true
	}
}
