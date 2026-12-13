package frigate

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchBirdEventsSubLabelVariants(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/events" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"id":"ev1","camera":"feeder_cam","label":"bird","sub_label":["Northern Cardinal",0.94],"start_time":1734000000,"top_score":0.91,"has_snapshot":true},
			{"id":"ev2","camera":"porch_cam","label":"bird","sub_label":"Blue Jay","start_time":1734000060,"top_score":0.85,"has_snapshot":false},
			{"id":"ev3","camera":"other_cam","label":"bird","sub_label":null,"start_time":1734000120,"top_score":0.80,"has_snapshot":true}
		]`))
	}))
	defer srv.Close()

	c := NewClient()
	events, err := c.FetchBirdEvents(context.Background(), srv.URL, "feeder_cam,porch_cam", 10)
	if err != nil {
		t.Fatalf("FetchBirdEvents failed: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("expected 2 filtered events, got %d", len(events))
	}
	if events[0].CommonName != "Northern Cardinal" || events[0].Confidence != 91 {
		t.Fatalf("unexpected first event: %+v", events[0])
	}
	if events[0].SnapshotURL != srv.URL+"/api/events/ev1/snapshot.jpg" {
		t.Fatalf("unexpected snapshot URL: %q", events[0].SnapshotURL)
	}
	if events[1].CommonName != "Blue Jay" || events[1].SnapshotURL != "" {
		t.Fatalf("unexpected second event: %+v", events[1])
	}
}
