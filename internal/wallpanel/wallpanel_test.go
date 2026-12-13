package wallpanel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWallPanelClient(t *testing.T) {
	var gotPath string
	var gotBody map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&gotBody)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient(srv.URL)
	if c.Kind() != "wallpanel" {
		t.Fatalf("expected kind wallpanel, got %q", c.Kind())
	}
	if err := c.SetBrightness(context.Background(), 42); err != nil {
		t.Fatalf("SetBrightness failed: %v", err)
	}
	if gotPath != "/api/command" {
		t.Fatalf("unexpected path %q", gotPath)
	}
	if gotBody["brightness"] != float64(42) {
		t.Fatalf("unexpected brightness payload: %#v", gotBody)
	}
}

func TestFullyKioskClient(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient(srv.URL + "/?password=secret")
	if c.Kind() != "fully" {
		t.Fatalf("expected kind fully, got %q", c.Kind())
	}
	if err := c.SetBrightness(context.Background(), 180); err != nil {
		t.Fatalf("SetBrightness failed: %v", err)
	}
	if gotQuery == "" {
		t.Fatalf("expected query params for Fully Kiosk")
	}
	if err := c.Wake(context.Background()); err != nil {
		t.Fatalf("Wake failed: %v", err)
	}
	if gotQuery != "cmd=screenOn&password=secret&type=json" {
		t.Fatalf("unexpected Fully Kiosk query: %q", gotQuery)
	}
}
