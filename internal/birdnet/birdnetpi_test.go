package birdnet

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBirdNETPiAdapter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/detections" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"detections":[
			{"Date":"2026-12-13","Time":"08:15:00","Com_Name":"Carolina Wren","Sci_Name":"Thryothorus ludovicianus","Confidence":0.94,"File_Name":"wren.mp3"},
			{"Date":"2026-12-13","Time":"08:10:00","Com_Name":"Blue Jay","Sci_Name":"Cyanocitta cristata","Confidence":88}
		]}`))
	}))
	defer srv.Close()

	piURL := "birdnetpi://" + strings.TrimPrefix(srv.URL, "http://")
	c := NewClient(piURL, "")
	dets, err := c.FetchDetections(context.Background(), 20, "")
	if err != nil {
		t.Fatalf("FetchDetections failed: %v", err)
	}
	if len(dets) != 2 {
		t.Fatalf("expected 2 detections, got %d", len(dets))
	}
	if dets[0].CommonName != "Carolina Wren" || dets[0].Confidence != 94 || dets[0].Source != "BirdNET-Pi" {
		t.Fatalf("unexpected first detection: %+v", dets[0])
	}
	if dets[1].CommonName != "Blue Jay" || dets[1].Confidence != 88 {
		t.Fatalf("unexpected second detection: %+v", dets[1])
	}

	species, err := c.FetchSpeciesSummary(context.Background())
	if err != nil {
		t.Fatalf("FetchSpeciesSummary failed: %v", err)
	}
	if len(species) != 2 {
		t.Fatalf("expected 2 species, got %d", len(species))
	}
}
