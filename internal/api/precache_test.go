package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/ahze/perchframe/internal/auth"
	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/media"
)

func TestHandleCachePrecache(t *testing.T) {
	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	bnSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer bnSrv.Close()

	srv := &Server{
		birdnet: birdnet.NewClient(bnSrv.URL, ""),
		media:   ms,
		auth:    auth.NewManager(dir, ""),
	}

	// GET returns idle status
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/cache/precache", nil)
	srv.handleCachePrecache(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET status = %d, want 200", rec.Code)
	}

	// POST with empty life list finishes immediately
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/api/cache/precache", nil)
	req.Header.Set("Content-Type", "application/json")
	srv.handleCachePrecache(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST status = %d, want 200", rec.Code)
	}
	var st PrecacheStatus
	if err := json.Unmarshal(rec.Body.Bytes(), &st); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if st.Running || st.Total != 0 || st.FinishedAt == "" {
		t.Fatalf("unexpected status: %+v", st)
	}
}
