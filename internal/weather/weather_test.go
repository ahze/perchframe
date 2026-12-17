package weather

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestColdBootOfflineBackoffAndTempFormat(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()

	c := NewClient()
	// Point client transport at failing server via custom RoundTripper.
	c.httpClient = srv.Client()
	origTransport := c.httpClient.Transport
	c.httpClient.Transport = roundTripFunc(func(req *http.Request) (*http.Response, error) {
		redirected, _ := http.NewRequestWithContext(req.Context(), req.Method, srv.URL, nil)
		return origTransport.RoundTrip(redirected)
	})

	_ = c.Get(context.Background(), 35.779, -78.638)
	_ = c.Get(context.Background(), 35.779, -78.638)
	_ = c.Get(context.Background(), 35.779, -78.638)
	if hits.Load() != 1 {
		t.Fatalf("expected cold-boot failure backoff to coalesce to 1 request, got %d", hits.Load())
	}

	info := Info{Available: true, TempF: 68, TempC: 20}
	if info.FormatTemp("F") != "68°F" || info.FormatTemp("C") != "20°C" {
		t.Fatalf("unexpected FormatTemp: F=%s C=%s", info.FormatTemp("F"), info.FormatTemp("C"))
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
