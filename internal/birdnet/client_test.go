package birdnet

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
)

func TestClientConcurrentSetURLsAndNormalize(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"data":[{"id":7,"date":"2026-12-12","time":"08:15:22","commonName":"Blue Jay","scientificName":"Cyanocitta cristata","speciesCode":"blujay","confidence":0.88,"source":"Deck Mic"}]}`))
	}))
	defer srv.Close()

	c := NewClient(srv.URL, "")
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			c.SetURLs(srv.URL, "")
		}()
		go func() {
			defer wg.Done()
			dets, err := c.FetchDetections(context.Background(), 5, "")
			if err != nil {
				t.Errorf("FetchDetections error: %v", err)
				return
			}
			if len(dets) != 1 || dets[0].Confidence != 88 || dets[0].Source != "Deck Mic" || dets[0].Time != "08:15" {
				t.Errorf("unexpected detection: %+v", dets)
			}
		}()
	}
	wg.Wait()
}
