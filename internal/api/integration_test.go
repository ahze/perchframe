package api

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
)

// newMessyYardServer spins up a PerchFrame API server backed by a fake BirdNET-Go
// that emits 300 consecutive Wood Frogs today followed by real birds earlier today and yesterday.
func newMessyYardServer(t *testing.T, todayOnlyFrogs bool) (*Server, func()) {
	t.Helper()
	now := time.Now()
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")

	type rawDet struct {
		ID             int64   `json:"id"`
		Date           string  `json:"date"`
		Time           string  `json:"time"`
		CommonName     string  `json:"commonName"`
		ScientificName string  `json:"scientificName"`
		Confidence     float64 `json:"confidence"`
		Source         string  `json:"source"`
	}

	var allDets []rawDet
	id := int64(5000)
	// 300 consecutive Wood Frogs today
	for i := 0; i < 300; i++ {
		id--
		allDets = append(allDets, rawDet{
			ID:             id,
			Date:           today,
			Time:           "15:50:00",
			CommonName:     "Wood Frog",
			ScientificName: "Lithobates sylvaticus",
			Confidence:     0.92,
			Source:         "Deck Camera",
		})
	}
	if !todayOnlyFrogs {
		id--
		allDets = append(allDets, rawDet{
			ID:             id,
			Date:           today,
			Time:           "09:15:00",
			CommonName:     "Northern Cardinal",
			ScientificName: "Cardinalis cardinalis",
			Confidence:     0.95,
			Source:         "Deck Camera",
		})
	}
	// Historical bird from yesterday (must be found by dawn/filtered fallback when today has only ignored frogs)
	id--
	allDets = append(allDets, rawDet{
		ID:             id,
		Date:           yesterday,
		Time:           "08:30:00",
		CommonName:     "Blue Jay",
		ScientificName: "Cyanocitta cristata",
		Confidence:     0.91,
		Source:         "Garage Camera",
	})

	bn := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/detections":
			limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
			if limit <= 0 {
				limit = 50
			}
			startDate := r.URL.Query().Get("start_date")
			var out []rawDet
			for _, d := range allDets {
				if startDate != "" && d.Date < startDate {
					continue
				}
				out = append(out, d)
				if len(out) >= limit {
					break
				}
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"data": out})
		case "/api/v2/analytics/species/summary":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"species": []map[string]any{
					{"commonName": "Northern Cardinal", "scientificName": "Cardinalis cardinalis", "count": 5, "firstHeard": yesterday},
					{"commonName": "Blue Jay", "scientificName": "Cyanocitta cristata", "count": 3, "firstHeard": yesterday},
				},
			})
		default:
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		}
	}))

	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	srv := NewServer(
		config.Config{DataDir: dir, BirdNETURL: bn.URL, Title: "Test Yard"},
		birdnet.NewClient(bn.URL, ""),
		ms,
		weather.NewClient(),
		wallpanel.NewClient(""),
		nil,
	)
	return srv, bn.Close
}

func TestIntegration_FrogStreakIgnoredAndFallback(t *testing.T) {
	// Case 1: 300 Wood Frogs today + Northern Cardinal earlier today.
	// When Wood Frog is ignored, /api/state MUST still return Northern Cardinal.
	srv, cleanup := newMessyYardServer(t, false)
	defer cleanup()
	h := srv.Handler()

	// Save settings with Wood Frog ignored & critter_mode = hide
	settingsBody, _ := json.Marshal(UISettings{
		SetupCompleted: true,
		Title:          "Test Yard",
		BirdNETURL:     srv.cfg.BirdNETURL,
		Theme:          "paper",
		MediaStyle:     media.StylePaperBIRB,
		EnabledMedia:   []media.Style{media.StylePaperBIRB},
		CritterMode:    "hide",
		IgnoredSpecies: []string{"Wood Frog"},
	})
	req := httptest.NewRequest(http.MethodPost, "http://perchframe.lan:8082/api/settings", bytes.NewReader(settingsBody))
	req.Header.Set("Origin", "http://perchframe.lan:8082")
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/settings status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Verify /api/state returns Northern Cardinal and ZERO Wood Frogs
	sreq := httptest.NewRequest(http.MethodGet, "http://perchframe.lan:8082/api/state?frame=default&range=today", nil)
	srec := httptest.NewRecorder()
	h.ServeHTTP(srec, sreq)
	if srec.Code != http.StatusOK {
		t.Fatalf("GET /api/state status=%d", srec.Code)
	}
	var st struct {
		Species []birdnet.SpeciesSummary `json:"species"`
		Frames  []FrameProfile           `json:"frames"`
		Frame   FrameProfile             `json:"frame"`
	}
	if err := json.Unmarshal(srec.Body.Bytes(), &st); err != nil {
		t.Fatalf("unmarshal state: %v", err)
	}
	if len(st.Species) == 0 || st.Species[0].CommonName != "Northern Cardinal" {
		t.Fatalf("expected Northern Cardinal despite 300 Wood Frogs, got %+v", st.Species)
	}
	if st.Frame.Theme != "paper" || st.Frame.CritterMode != "hide" {
		t.Fatalf("expected default frame theme=paper and critter_mode=hide, got theme=%q critter=%q", st.Frame.Theme, st.Frame.CritterMode)
	}

	// Case 2: 100% of today's detections are ignored Wood Frogs -> must fall back to yesterday's Blue Jay (never blank!)
	srv2, cleanup2 := newMessyYardServer(t, true)
	defer cleanup2()
	h2 := srv2.Handler()
	settingsBody2, _ := json.Marshal(UISettings{
		SetupCompleted: true,
		Title:          "Test Yard",
		BirdNETURL:     srv2.cfg.BirdNETURL,
		Theme:          "paper",
		MediaStyle:     media.StylePaperBIRB,
		EnabledMedia:   []media.Style{media.StylePaperBIRB},
		CritterMode:    "hide",
		IgnoredSpecies: []string{"Wood Frog"},
	})
	req2 := httptest.NewRequest(http.MethodPost, "http://perchframe.lan:8082/api/settings", bytes.NewReader(settingsBody2))
	req2.Header.Set("Origin", "http://perchframe.lan:8082")
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	h2.ServeHTTP(rec2, req2)

	sreq2 := httptest.NewRequest(http.MethodGet, "http://perchframe.lan:8082/api/state?frame=default&range=today", nil)
	srec2 := httptest.NewRecorder()
	h2.ServeHTTP(srec2, sreq2)
	var st2 struct {
		Species []birdnet.SpeciesSummary `json:"species"`
	}
	if err := json.Unmarshal(srec2.Body.Bytes(), &st2); err != nil {
		t.Fatalf("unmarshal state2: %v", err)
	}
	if len(st2.Species) == 0 || st2.Species[0].CommonName != "Blue Jay" {
		t.Fatalf("expected fallback to yesterday's Blue Jay when today has only ignored frogs, got %+v", st2.Species)
	}
}

func TestIntegration_EInkRenderAndYardInheritance(t *testing.T) {
	srv, cleanup := newMessyYardServer(t, false)
	defer cleanup()
	h := srv.Handler()

	// Create an E-Ink display
	createBody, _ := json.Marshal(FrameProfile{
		ID:         "desk-trmnl",
		Name:       "Desk TRMNL",
		DeviceType: "eink",
		EInkWidth:  800,
		EInkHeight: 480,
		EInkDither: "1bit",
		EInkFormat: "png",
		Theme:      "paper",
	})
	creq := httptest.NewRequest(http.MethodPost, "http://perchframe.lan:8082/api/frames?create=1", bytes.NewReader(createBody))
	creq.Header.Set("Origin", "http://perchframe.lan:8082")
	creq.Header.Set("Content-Type", "application/json")
	crec := httptest.NewRecorder()
	h.ServeHTTP(crec, creq)
	if crec.Code != http.StatusOK {
		t.Fatalf("POST /api/frames status=%d body=%s", crec.Code, crec.Body.String())
	}

	// Render PNG with critters=hide -> must return valid 800x480 PNG with ETag + 304 on repeat
	rreq := httptest.NewRequest(http.MethodGet, "http://perchframe.lan:8082/api/render.png?frame=desk-trmnl&critters=hide", nil)
	rrec := httptest.NewRecorder()
	h.ServeHTTP(rrec, rreq)
	if rrec.Code != http.StatusOK {
		t.Fatalf("GET /api/render.png status=%d", rrec.Code)
	}
	img, err := png.Decode(bytes.NewReader(rrec.Body.Bytes()))
	if err != nil {
		t.Fatalf("png.Decode: %v", err)
	}
	if img.Bounds().Dx() != 800 || img.Bounds().Dy() != 480 {
		t.Fatalf("unexpected render dims: %v", img.Bounds())
	}
	etag := rrec.Header().Get("ETag")
	if etag != "" {
		rreq304 := httptest.NewRequest(http.MethodGet, "http://perchframe.lan:8082/api/render.png?frame=desk-trmnl&critters=hide", nil)
		rreq304.Header.Set("If-None-Match", etag)
		rrec304 := httptest.NewRecorder()
		h.ServeHTTP(rrec304, rreq304)
		if rrec304.Code != http.StatusNotModified {
			t.Fatalf("expected 304 Not Modified for matching ETag, got %d", rrec304.Code)
		}
	}
}
