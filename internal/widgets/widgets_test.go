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
