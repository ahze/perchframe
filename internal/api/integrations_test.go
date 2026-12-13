package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
)

func newTestServerWithToken(t *testing.T, token string) *Server {
	t.Helper()
	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("media store: %v", err)
	}
	cfg := config.Config{
		ListenAddr:  ":0",
		BirdNETURL:  "birdweather://demo",
		DataDir:     dir,
		Title:       "Test Yard",
		IngestToken: token,
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html></html>")}}
	return NewServer(cfg, birdnet.NewClient(cfg.BirdNETURL, ""), ms, weather.NewClient(), wallpanel.NewClient(""), ui)
}

func TestIngestAndSummaryEndpoints(t *testing.T) {
	srv := newTestServerWithToken(t, "secret-token")
	h := srv.Handler()

	// Missing token should be rejected with 401.
	req := httptest.NewRequest(http.MethodPost, "/api/ingest", bytes.NewBufferString(`{"common_name":"Painted Bunting"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", rec.Code)
	}

	// Valid bearer token should ingest and persist.
	req2 := httptest.NewRequest(http.MethodPost, "/api/ingest", bytes.NewBufferString(`{"common_name":"Painted Bunting","scientific_name":"Passerina ciris","confidence":0.95,"source":"Feeder Cam"}`))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer secret-token")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 with valid token, got %d: %s", rec2.Code, rec2.Body.String())
	}

	// Summary endpoint should report ingested_count = 1 and valid JSON for Home Assistant.
	rec3 := httptest.NewRecorder()
	h.ServeHTTP(rec3, httptest.NewRequest(http.MethodGet, "/api/summary", nil))
	if rec3.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/summary, got %d", rec3.Code)
	}
	var sum map[string]any
	if err := json.Unmarshal(rec3.Body.Bytes(), &sum); err != nil {
		t.Fatalf("invalid summary json: %v", err)
	}
	if sum["ingested_count"] != float64(1) {
		t.Fatalf("expected ingested_count=1, got %v", sum["ingested_count"])
	}
}
