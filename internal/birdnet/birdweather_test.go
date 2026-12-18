package birdnet

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func jsonHTTPResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestBirdWeatherURLHelpers(t *testing.T) {
	if !isBirdWeatherURL("birdweather://18711") || !isBirdWeatherURL("  BIRDWEATHER://demo ") {
		t.Fatal("expected birdweather:// URLs to be recognized")
	}
	if isBirdWeatherURL("http://127.0.0.1:8080") || isBirdWeatherURL("birdnetpi://192.168.1.5") {
		t.Fatal("unexpected birdweather match for non-birdweather URL")
	}

	cases := []struct {
		in, want string
	}{
		{"birdweather://", "demo"},
		{"birdweather://demo/", "demo"},
		{"birdweather://DEMO", "demo"},
		{"birdweather://18711/", "18711"},
		{"birdweather://abcdefghijklmnopqrstuvwx", "abcdefghijklmnopqrstuvwx"},
	}
	for _, tc := range cases {
		if got := birdWeatherStation(tc.in); got != tc.want {
			t.Fatalf("birdWeatherStation(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFetchBirdWeatherDemoYard(t *testing.T) {
	c := NewClient("birdweather://demo", "")
	dets, err := c.FetchDetections(context.Background(), 20, "")
	if err != nil {
		t.Fatalf("FetchDetections(demo): %v", err)
	}
	if len(dets) != 10 {
		t.Fatalf("expected 10 curated demo birds, got %d", len(dets))
	}
	if dets[0].CommonName != "Northern Cardinal" || dets[0].Source != "Demo Yard Mic" || dets[0].Verified != "correct" {
		t.Fatalf("unexpected first demo detection: %+v", dets[0])
	}
}

func TestFetchBirdWeatherPublicStationGraphQL(t *testing.T) {
	c := NewClient("birdweather://18711", "")
	c.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Method != http.MethodPost || r.URL.String() != "https://app.birdweather.com/graphql" {
				t.Fatalf("unexpected request: %s %s", r.Method, r.URL.String())
			}
			return jsonHTTPResponse(http.StatusOK, `{
				"data": {
					"station": {
						"id": "18711",
						"name": "Wellington Garden",
						"timezone": "Pacific/Auckland",
						"coords": {"lat": -41.2865, "lon": 174.7762},
						"detections": {
							"nodes": [
								{
									"id": "5501",
									"timestamp": "2026-12-18T08:15:00Z",
									"confidence": 0.93,
									"species": {"commonName": "Tui", "scientificName": "Prosthemadera novaeseelandiae", "ebirdCode": "tui1"}
								},
								{
									"id": "uuid-abc",
									"timestamp": "2026-12-18T08:10:00Z",
									"confidence": 87.0,
									"species": {"commonName": "Silvereye", "scientificName": "Zosterops lateralis", "ebirdCode": "silver1"}
								},
								{
									"id": "bad-ts",
									"timestamp": "not-a-timestamp",
									"confidence": 0.8,
									"species": {"commonName": "Skipped", "scientificName": "Skip sp", "ebirdCode": "skip"}
								}
							]
						}
					}
				}
			}`), nil
		}),
	}

	dets, loc, err := c.fetchBirdWeatherPublicStation(context.Background(), "18711")
	if err != nil {
		t.Fatalf("fetchBirdWeatherPublicStation: %v", err)
	}
	if loc.Timezone != "Pacific/Auckland" || loc.Latitude != -41.2865 || loc.Longitude != 174.7762 {
		t.Fatalf("unexpected station location: %+v", loc)
	}
	if len(dets) != 2 {
		t.Fatalf("expected 2 valid detections (skipping bad timestamp), got %d", len(dets))
	}
	if dets[0].ID != 5501 || dets[0].Confidence != 93 || dets[0].Source != "Wellington Garden" || dets[0].SpeciesCode != "tui1" {
		t.Fatalf("unexpected first detection: %+v", dets[0])
	}
	if dets[1].ID <= 1000000 || dets[1].Confidence != 87 || dets[1].CommonName != "Silvereye" {
		t.Fatalf("unexpected hashed-ID second detection: %+v", dets[1])
	}
}

func TestFetchBirdWeatherErrorsAndPrivateTokens(t *testing.T) {
	c := NewClient("birdweather://short", "")
	if _, err := c.fetchBirdWeatherDetections(context.Background(), "short"); err == nil || !strings.Contains(err.Error(), "invalid BirdWeather station ID") {
		t.Fatalf("expected validation error for short non-numeric token, got %v", err)
	}
	if _, err := c.fetchBirdWeatherDetections(context.Background(), "bad/token?x=1234567890"); err == nil {
		t.Fatal("expected validation error for token containing URL metacharacters")
	}

	// GraphQL station null with error message
	c.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return jsonHTTPResponse(http.StatusOK, `{"data":{"station":null},"errors":[{"message":"Station is private"}]}`), nil
		}),
	}
	if _, err := c.fetchBirdWeatherDetections(context.Background(), "99999"); err == nil || !strings.Contains(err.Error(), "Station is private") {
		t.Fatalf("expected GraphQL error message, got %v", err)
	}

	// Private v1 station token success + rejection
	token := "abcdefghijklmnopqrstuvwx"
	c.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if !strings.Contains(r.URL.Path, "/api/v1/stations/"+token+"/detections") {
				t.Fatalf("unexpected private endpoint path: %s", r.URL.Path)
			}
			return jsonHTTPResponse(http.StatusOK, `{
				"success": true,
				"detections": [{
					"id": 77,
					"timestamp": "2026-12-18T12:00:00Z",
					"confidence": 0.91,
					"species": {"commonName": "Northern Cardinal", "scientificName": "Cardinalis cardinalis", "ebirdCode": "norcar"}
				}]
			}`), nil
		}),
	}
	dets, err := c.fetchBirdWeatherDetections(context.Background(), token)
	if err != nil || len(dets) != 1 || dets[0].ID != 77 || dets[0].Confidence != 91 {
		t.Fatalf("private station fetch failed: dets=%+v err=%v", dets, err)
	}

	c.httpClient = &http.Client{
		Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			return jsonHTTPResponse(http.StatusOK, `{"success": false, "message": "Invalid token"}`), nil
		}),
	}
	if _, err := c.fetchBirdWeatherDetections(context.Background(), token); err == nil || !strings.Contains(err.Error(), "Invalid token") {
		t.Fatalf("expected private token rejection, got %v", err)
	}
}

func TestCacheStateInvalidation(t *testing.T) {
	cs := newCacheState()
	now := time.Now()
	cs.dets["20|"] = detCacheEntry{dets: []Detection{{ID: 1}}, at: now}
	cs.species = []SpeciesSummary{{CommonName: "Blue Jay"}}
	cs.speciesAt = now
	cs.streams = []StreamStatus{{Name: "deck", Active: true}}
	cs.streamsAt = now
	cs.location = Location{Latitude: 35.0, Longitude: -80.0}
	cs.locationSet = true
	cs.locationAt = now

	cs.invalidateDetections()
	if len(cs.dets) != 0 || !cs.speciesAt.IsZero() {
		t.Fatal("expected invalidateDetections to clear dets and speciesAt")
	}
	if !cs.locationSet || len(cs.streams) != 1 {
		t.Fatal("expected invalidateDetections to keep location and streams cached")
	}

	cs.dets["20|"] = detCacheEntry{dets: []Detection{{ID: 2}}, at: now}
	cs.speciesAt = now
	cs.invalidateAll()
	if len(cs.dets) != 0 || cs.species != nil || cs.streams != nil || cs.locationSet || !cs.locationAt.IsZero() {
		t.Fatalf("expected invalidateAll to reset all cache state: %+v", cs)
	}
}
