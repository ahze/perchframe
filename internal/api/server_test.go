package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
)

func newTestServer(t *testing.T, editPIN string) (http.Handler, *httptest.Server) {
	t.Helper()
	bnSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/detections/42/review":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"status":"success"}`))
		case "/api/v2/detections":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":[{"id":1,"date":"2026-12-12","time":"07:10:00","commonName":"American Robin","scientificName":"Turdus migratorius","confidence":0.9,"source":{"displayName":"Deck"}}]}`))
		case "/api/v2/analytics/species/summary":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`[{"common_name":"American Robin","scientific_name":"Turdus migratorius","species_code":"amerob","count":3,"first_heard":"2026-12-12T07:10:00Z","last_heard":"2026-12-12T07:10:00Z","max_confidence":0.9}]`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	t.Cleanup(bnSrv.Close)

	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{
		BirdNETURL: bnSrv.URL,
		DataDir:    dir,
		Title:      "Test Yard",
		EditPIN:    editPIN,
	}
	srv := NewServer(
		cfg,
		birdnet.NewClient(bnSrv.URL, ""),
		ms,
		weather.NewClient(),
		wallpanel.NewClient(""),
		fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html>ok</html>")}},
	)
	return srv.Handler(), bnSrv
}

func TestInNightWindow(t *testing.T) {
	cases := []struct {
		hour, start, end int
		want             bool
	}{
		{22, 21, 6, true},
		{2, 21, 6, true},
		{6, 21, 6, false},
		{14, 21, 6, false},
		{10, 10, 10, false},
	}
	for _, tc := range cases {
		if got := inNightWindow(tc.hour, tc.start, tc.end); got != tc.want {
			t.Fatalf("inNightWindow(%d,%d,%d)=%v want %v", tc.hour, tc.start, tc.end, got, tc.want)
		}
	}
}

func TestSettingsRoundTripAndPIN(t *testing.T) {
	h, _ := newTestServer(t, "1234")

	// Reject cross-site and non-JSON writes
	reqCS := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{}`))
	reqCS.Header.Set("Content-Type", "application/json")
	reqCS.Header.Set("Sec-Fetch-Site", "cross-site")
	recCS := httptest.NewRecorder()
	h.ServeHTTP(recCS, reqCS)
	if recCS.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for cross-site write, got %d", recCS.Code)
	}

	reqPlain := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{}`))
	reqPlain.Header.Set("Content-Type", "text/plain")
	recPlain := httptest.NewRecorder()
	h.ServeHTTP(recPlain, reqPlain)
	if recPlain.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 for text/plain write, got %d", recPlain.Code)
	}

	// Unauthenticated settings write is blocked when Admin PIN is configured
	reqUnauth := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"theme":"paper"}`))
	reqUnauth.Header.Set("Content-Type", "application/json")
	recUnauth := httptest.NewRecorder()
	h.ServeHTTP(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauthenticated POST /api/settings, got %d", recUnauth.Code)
	}

	// Unlock admin session with PIN
	reqUnlock := httptest.NewRequest(http.MethodPost, "/api/auth/unlock", strings.NewReader(`{"pin":"1234"}`))
	reqUnlock.Header.Set("Content-Type", "application/json")
	recUnlock := httptest.NewRecorder()
	h.ServeHTTP(recUnlock, reqUnlock)
	if recUnlock.Code != http.StatusOK || len(recUnlock.Result().Cookies()) == 0 {
		t.Fatalf("POST /api/auth/unlock failed: status=%d cookies=%d", recUnlock.Code, len(recUnlock.Result().Cookies()))
	}
	adminCookie := recUnlock.Result().Cookies()[0]

	// Valid JSON settings write with admin cookie
	req := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"theme":"paper","media_style":"paperplume","rotate_sec":15,"night_start":22,"night_end":7,"chime":true}`))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(adminCookie)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/settings got %d", rec.Code)
	}
	var saved UISettings
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.Theme != "paper" || saved.MediaStyle != media.StylePaperBIRB || !saved.Chime {
		t.Fatalf("unexpected settings: %+v", saved)
	}

	// Wrong PIN rejected
	reqBad := httptest.NewRequest(http.MethodPost, "/api/detections/42/dismiss", strings.NewReader(`{"pin":"9999"}`))
	reqBad.Header.Set("Content-Type", "application/json")
	recBad := httptest.NewRecorder()
	h.ServeHTTP(recBad, reqBad)
	if recBad.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for bad PIN, got %d", recBad.Code)
	}

	// Correct PIN succeeds
	reqOK := httptest.NewRequest(http.MethodPost, "/api/detections/42/dismiss", strings.NewReader(`{"pin":"1234"}`))
	reqOK.Header.Set("Content-Type", "application/json")
	recOK := httptest.NewRecorder()
	h.ServeHTTP(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("expected 200 for valid PIN, got %d", recOK.Code)
	}
}

func TestFramesCRUDAndDuplicateGuard(t *testing.T) {
	h, _ := newTestServer(t, "")

	// Duplicate default creation rejected
	reqDup := httptest.NewRequest(http.MethodPost, "/api/frames?create=1", strings.NewReader(`{"name":"Default"}`))
	reqDup.Header.Set("Content-Type", "application/json")
	recDup := httptest.NewRecorder()
	h.ServeHTTP(recDup, reqDup)
	if recDup.Code != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate default frame, got %d", recDup.Code)
	}

	// Create kitchen frame
	reqCreate := httptest.NewRequest(http.MethodPost, "/api/frames?create=1", strings.NewReader(`{"name":"Kitchen Counter","theme":"paper","media_style":"paperbirb"}`))
	reqCreate.Header.Set("Content-Type", "application/json")
	recCreate := httptest.NewRecorder()
	h.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != http.StatusOK {
		t.Fatalf("expected 200 creating frame, got %d", recCreate.Code)
	}

	// Unknown API route returns 404 JSON (not 200 SPA HTML)
	req404 := httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil)
	rec404 := httptest.NewRecorder()
	h.ServeHTTP(rec404, req404)
	if rec404.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for unknown /api route, got %d", rec404.Code)
	}
}

func TestConcurrentSettingsAndStateNoRace(t *testing.T) {
	h, bnSrv := newTestServer(t, "")
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"birdnet_url":"`+bnSrv.URL+`","theme":"dark","media_style":"photo"}`))
			req.Header.Set("Content-Type", "application/json")
			h.ServeHTTP(httptest.NewRecorder(), req)
		}()
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodGet, "/api/state?range=today", nil)
			h.ServeHTTP(httptest.NewRecorder(), req)
		}()
	}
	wg.Wait()
}
