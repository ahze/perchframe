package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
)

func TestTRMNLSetupAndDisplay(t *testing.T) {
	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	srv := NewServer(
		config.Config{DataDir: dir, BirdNETURL: "http://127.0.0.1:1"},
		birdnet.NewClient("http://127.0.0.1:1", ""),
		ms,
		weather.NewClient(),
		wallpanel.NewClient(""),
		nil,
	)
	h := srv.Handler()

	// 1. /api/setup auto-provisions an E-Ink frame from MAC ID header
	req := httptest.NewRequest(http.MethodGet, "http://pluto.lan:8082/api/setup", nil)
	req.Header.Set("ID", "AA:BB:CC:DD:EE:FF")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("/api/setup status=%d body=%s", rec.Code, rec.Body.String())
	}
	var setupResp struct {
		Status     int    `json:"status"`
		APIKey     string `json:"api_key"`
		FriendlyID string `json:"friendly_id"`
		ImageURL   string `json:"image_url"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &setupResp); err != nil {
		t.Fatalf("unmarshal setup: %v", err)
	}
	if setupResp.APIKey != "trmnl-eeff" || setupResp.FriendlyID != "PF-EEFF" {
		t.Fatalf("unexpected setup resp: %+v", setupResp)
	}
	if !strings.Contains(setupResp.ImageURL, "/api/render.bmp?frame=trmnl-eeff") {
		t.Fatalf("unexpected image_url: %s", setupResp.ImageURL)
	}

	// 2. /api/display returns image_url, filename, refresh_rate and marks frame online
	dreq := httptest.NewRequest(http.MethodGet, "http://pluto.lan:8082/api/display", nil)
	dreq.Header.Set("ID", "AA:BB:CC:DD:EE:FF")
	dreq.Header.Set("Access-Token", setupResp.APIKey)
	drec := httptest.NewRecorder()
	h.ServeHTTP(drec, dreq)
	if drec.Code != http.StatusOK {
		t.Fatalf("/api/display status=%d body=%s", drec.Code, drec.Body.String())
	}
	var dispResp struct {
		Status      int    `json:"status"`
		ImageURL    string `json:"image_url"`
		Filename    string `json:"filename"`
		RefreshRate int    `json:"refresh_rate"`
	}
	if err := json.Unmarshal(drec.Body.Bytes(), &dispResp); err != nil {
		t.Fatalf("unmarshal display: %v", err)
	}
	if dispResp.RefreshRate <= 0 || !strings.HasSuffix(dispResp.Filename, ".bmp") {
		t.Fatalf("unexpected display resp: %+v", dispResp)
	}

	srv.mu.RLock()
	frames := srv.listFramesLocked()
	srv.mu.RUnlock()
	found := false
	for _, f := range frames {
		if f.ID == "trmnl-eeff" {
			found = true
			if f.DeviceType != "eink" || !f.Online {
				t.Fatalf("expected online eink frame, got %+v", f)
			}
		}
	}
	if !found {
		t.Fatalf("expected trmnl-eeff frame in list")
	}
}

func TestEInkPresetSetupScriptAndNoCacheRender(t *testing.T) {
	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	srv := NewServer(
		config.Config{DataDir: dir, BirdNETURL: "http://127.0.0.1:1"},
		birdnet.NewClient("http://127.0.0.1:1", ""),
		ms,
		weather.NewClient(),
		wallpanel.NewClient(""),
		nil,
	)
	h := srv.Handler()

	// Save an Inky 7.3" frame with 30m setup.sh schedule, then verify preset + setup.sh cron
	body := `{"id":"hallway-inky","name":"Hallway Inky","device_type":"eink","eink_preset":"inky73","eink_width":800,"eink_height":480,"eink_dither":"7color","eink_format":"png","eink_refresh_sec":1800,"theme":"paper"}`
	creq := httptest.NewRequest(http.MethodPost, "http://saturn.lan:8082/api/frames", strings.NewReader(body))
	creq.Header.Set("Content-Type", "application/json")
	creq.Header.Set("Origin", "http://saturn.lan:8082")
	crec := httptest.NewRecorder()
	h.ServeHTTP(crec, creq)
	if crec.Code != http.StatusOK {
		t.Fatalf("POST /api/frames status=%d body=%s", crec.Code, crec.Body.String())
	}
	var saved FrameProfile
	if err := json.Unmarshal(crec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("unmarshal saved frame: %v", err)
	}
	if saved.EInkPreset != "inky73" || saved.EInkRefreshSec != 1800 {
		t.Fatalf("unexpected saved preset/refresh: %+v", saved)
	}

	sreq := httptest.NewRequest(http.MethodGet, "http://saturn.lan:8082/api/frames/hallway-inky/setup.sh", nil)
	srec := httptest.NewRecorder()
	h.ServeHTTP(srec, sreq)
	if srec.Code != http.StatusOK {
		t.Fatalf("GET setup.sh status=%d", srec.Code)
	}
	if !strings.Contains(srec.Body.String(), "*/30 * * * *") || !strings.Contains(srec.Body.String(), "every 30m!") {
		t.Fatalf("expected 30m cron in setup.sh, got:\n%s", srec.Body.String())
	}

	// Verify explicit Every Pull (-1) is preserved and /api/render.png returns Cache-Control: no-cache
	ubody := `{"id":"hallway-inky","name":"Hallway Inky","device_type":"eink","eink_preset":"inky73","eink_width":800,"eink_height":480,"eink_dither":"7color","eink_format":"png","eink_refresh_sec":-1,"theme":"paper"}`
	ureq := httptest.NewRequest(http.MethodPost, "http://saturn.lan:8082/api/frames", strings.NewReader(ubody))
	ureq.Header.Set("Content-Type", "application/json")
	ureq.Header.Set("Origin", "http://saturn.lan:8082")
	urec := httptest.NewRecorder()
	h.ServeHTTP(urec, ureq)
	if urec.Code != http.StatusOK {
		t.Fatalf("POST /api/frames status=%d body=%s", urec.Code, urec.Body.String())
	}
	if err := json.Unmarshal(urec.Body.Bytes(), &saved); err != nil {
		t.Fatalf("unmarshal updated frame: %v", err)
	}
	if saved.EInkRefreshSec != -1 {
		t.Fatalf("expected EInkRefreshSec=-1 (Every Pull), got %d", saved.EInkRefreshSec)
	}

	rreq := httptest.NewRequest(http.MethodGet, "http://saturn.lan:8082/api/render.png?frame=hallway-inky", nil)
	rrec := httptest.NewRecorder()
	h.ServeHTTP(rrec, rreq)
	if rrec.Code != http.StatusOK {
		t.Fatalf("GET /api/render.png status=%d", rrec.Code)
	}
	if cc := rrec.Header().Get("Cache-Control"); cc != "no-cache" {
		t.Fatalf("expected Cache-Control=no-cache, got %q", cc)
	}
}
