package api

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
)

func TestIsCritterSpeciesNoFalsePositives(t *testing.T) {
	realBirds := [][2]string{
		{"Gray Catbird", "Dumetella carolinensis"},
		{"Swainson's Thrush", "Catharus ustulatus"},
		{"Cattle Egret", "Bubulcus ibis"},
		{"Fox Sparrow", "Passerella iliaca"},
		{"Northern Cardinal", "Cardinalis cardinalis"},
	}
	for _, b := range realBirds {
		if isCritterSpecies(b[0], b[1]) {
			t.Errorf("real bird %q (%q) was falsely flagged as critter", b[0], b[1])
		}
	}

	critters := [][2]string{
		{"Coyote", "Canis latrans"},
		{"Eastern Gray Squirrel", "Sciurus carolinensis"},
		{"Domestic Cat", "Felis catus"},
		{"American Bullfrog", "Lithobates catesbeianus"},
		{"Red Fox", "Vulpes vulpes"},
	}
	for _, c := range critters {
		if !isCritterSpecies(c[0], c[1]) {
			t.Errorf("critter %q (%q) was not detected", c[0], c[1])
		}
	}
}

func TestSecurityGuardsProbeIngestAndEvents(t *testing.T) {
	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("media store: %v", err)
	}
	cfg := config.Config{
		ListenAddr: ":0",
		BirdNETURL: "birdweather://demo",
		DataDir:    dir,
		Title:      "Sec Yard",
		EditPIN:    "4321",
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html></html>")}}
	srv := NewServer(cfg, birdnet.NewClient(cfg.BirdNETURL, ""), ms, weather.NewClient(), wallpanel.NewClient(""), ui)
	h := srv.Handler()

	// 1. /api/probe must reject unauthenticated requests when Admin PIN is set.
	reqProbe := httptest.NewRequest(http.MethodPost, "/api/probe", strings.NewReader(`{"birdnet_url":"http://127.0.0.1:8080"}`))
	reqProbe.Header.Set("Content-Type", "application/json")
	recProbe := httptest.NewRecorder()
	h.ServeHTTP(recProbe, reqProbe)
	if recProbe.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated /api/probe, got %d", recProbe.Code)
	}

	// 2. /api/ingest must reject text/plain (blocks cross-site no-cors POST).
	reqPlain := httptest.NewRequest(http.MethodPost, "/api/ingest", bytes.NewBufferString(`{"common_name":"Robin"}`))
	reqPlain.Header.Set("Content-Type", "text/plain")
	recPlain := httptest.NewRecorder()
	h.ServeHTTP(recPlain, reqPlain)
	if recPlain.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 on text/plain /api/ingest, got %d", recPlain.Code)
	}

	// 3. /api/ingest without token must require admin when PIN is set.
	reqUnauthIngest := httptest.NewRequest(http.MethodPost, "/api/ingest", bytes.NewBufferString(`{"common_name":"Robin"}`))
	reqUnauthIngest.Header.Set("Content-Type", "application/json")
	recUnauthIngest := httptest.NewRecorder()
	h.ServeHTTP(recUnauthIngest, reqUnauthIngest)
	if recUnauthIngest.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated tokenless /api/ingest, got %d", recUnauthIngest.Code)
	}

	// 4. Invalid hardware control action must return 400 (after unlocking admin).
	reqUnlock := httptest.NewRequest(http.MethodPost, "/api/auth/unlock", strings.NewReader(`{"pin":"4321"}`))
	reqUnlock.Header.Set("Content-Type", "application/json")
	recUnlock := httptest.NewRecorder()
	h.ServeHTTP(recUnlock, reqUnlock)
	cookie := recUnlock.Result().Cookies()[0]

	reqBadCtrl := httptest.NewRequest(http.MethodPost, "/api/wallpanel/control", strings.NewReader(`{"frame_id":"default","action":"evil_cmd"}`))
	reqBadCtrl.Header.Set("Content-Type", "application/json")
	reqBadCtrl.AddCookie(cookie)
	recBadCtrl := httptest.NewRecorder()
	h.ServeHTTP(recBadCtrl, reqBadCtrl)
	if recBadCtrl.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on unknown hardware action, got %d", recBadCtrl.Code)
	}
}
