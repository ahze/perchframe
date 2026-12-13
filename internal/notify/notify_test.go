package notify

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestDispatcherGenericAndCooldown(t *testing.T) {
	var hits atomic.Int32
	var got Event
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	d := NewDispatcher()
	ev := Event{
		Kind:           "life_bird",
		CommonName:     "Painted Bunting",
		ScientificName: "Passerina ciris",
		Confidence:     94,
		Source:         "Deck Camera",
	}
	if err := d.Send(context.Background(), srv.URL, ev); err != nil {
		t.Fatalf("first send failed: %v", err)
	}
	// Second send for same species should be suppressed by cooldown.
	if err := d.Send(context.Background(), srv.URL, ev); err != nil {
		t.Fatalf("second send failed: %v", err)
	}
	if hits.Load() != 1 {
		t.Fatalf("expected 1 webhook call due to cooldown, got %d", hits.Load())
	}
	if got.CommonName != "Painted Bunting" || got.Title != "New Life Bird: Painted Bunting" {
		t.Fatalf("unexpected payload: %+v", got)
	}
}

func TestDispatcherNtfy(t *testing.T) {
	var gotTitle, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotTitle = r.Header.Get("Title")
		b, _ := io.ReadAll(r.Body)
		gotBody = string(b)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	d := NewDispatcher()
	err := d.Send(context.Background(), srv.URL+"/ntfy/birds", Event{
		Kind:       "rare_bird",
		CommonName: "Snowy Owl",
		Confidence: 88,
	})
	if err != nil {
		t.Fatalf("ntfy send failed: %v", err)
	}
	if gotTitle != "Uncommon Visitor: Snowy Owl" {
		t.Fatalf("unexpected title: %q", gotTitle)
	}
	if gotBody != "Snowy Owl · 88% match" {
		t.Fatalf("unexpected body: %q", gotBody)
	}
}

func TestDispatcherFailedSendDoesNotBurnCooldown(t *testing.T) {
	var attempts atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if attempts.Add(1) == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	d := NewDispatcher()
	ev := Event{Kind: "life_bird", CommonName: "Indigo Bunting", Confidence: 91}
	if err := d.Send(context.Background(), srv.URL, ev); err == nil {
		t.Fatalf("expected first attempt to fail")
	}
	// Second attempt must still be sent because the first failed.
	if err := d.Send(context.Background(), srv.URL, ev); err != nil {
		t.Fatalf("expected retry after failure to succeed, got %v", err)
	}
	if attempts.Load() != 2 {
		t.Fatalf("expected 2 attempts, got %d", attempts.Load())
	}
}
