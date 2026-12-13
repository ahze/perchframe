package birdnet

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// isBirdWeatherURL reports whether baseURL uses the birdweather://<station|demo> demo/public mode.
func isBirdWeatherURL(baseURL string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(baseURL)), "birdweather://")
}

func birdWeatherStation(baseURL string) string {
	s := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(baseURL)), "birdweather://")
	s = strings.Trim(s, "/")
	if s == "" {
		return "demo"
	}
	return s
}

func (c *Client) fetchBirdWeatherDetections(ctx context.Context, station string) ([]Detection, error) {
	if station != "" && station != "demo" {
		endpoint := fmt.Sprintf("https://app.birdweather.com/api/v1/stations/%s/detections?limit=60", station)
		var resp struct {
			Detections []struct {
				ID         int64   `json:"id"`
				Timestamp  string  `json:"timestamp"`
				Confidence float64 `json:"confidence"`
				Species    struct {
					CommonName     string `json:"commonName"`
					ScientificName string `json:"scientificName"`
					EbirdCode      string `json:"ebirdCode"`
				} `json:"species"`
			} `json:"detections"`
		}
		if err := c.getJSON(ctx, endpoint, &resp); err != nil {
			return nil, err
		}
		out := make([]Detection, 0, len(resp.Detections))
		for _, d := range resp.Detections {
			ts, _ := time.Parse(time.RFC3339, d.Timestamp)
			if ts.IsZero() {
				ts = time.Now()
			}
			conf := int(d.Confidence * 100)
			if d.Confidence > 1 {
				conf = int(d.Confidence)
			}
			out = append(out, Detection{
				ID:             d.ID,
				Date:           ts.Local().Format("2006-01-02"),
				Time:           ts.Local().Format("15:04"),
				Timestamp:      ts.Format(time.RFC3339),
				CommonName:     d.Species.CommonName,
				ScientificName: d.Species.ScientificName,
				SpeciesCode:    d.Species.EbirdCode,
				Confidence:     conf,
				Source:         "BirdWeather #" + station,
				Verified:       "unverified",
			})
		}
		return out, nil
	}

	// Curated Demo Yard fallback so anyone can preview the app in 2 seconds with zero hardware
	now := time.Now()
	today := now.Format("2006-01-02")
	demoBirds := []struct {
		common string
		sci    string
		code   string
		conf   int
		mins   int
	}{
		{"Northern Cardinal", "Cardinalis cardinalis", "norcar", 96, 8},
		{"Black-capped Chickadee", "Poecile atricapillus", "bkcchi", 94, 19},
		{"American Robin", "Turdus migratorius", "amerob", 92, 34},
		{"Blue Jay", "Cyanocitta cristata", "blujay", 95, 48},
		{"Dark-eyed Junco", "Junco hyemalis", "daejun", 89, 65},
		{"Eastern Bluebird", "Sialia sialis", "easblu", 91, 82},
		{"Carolina Wren", "Thryothorus ludovicianus", "carwre", 93, 97},
		{"American Goldfinch", "Spinus tristis", "amegfi", 88, 124},
		{"Red-bellied Woodpecker", "Melanerpes carolinus", "rebwoo", 90, 145},
		{"Tufted Titmouse", "Baeolophus bicolor", "tuftit", 92, 168},
	}
	out := make([]Detection, 0, len(demoBirds))
	for i, b := range demoBirds {
		t := now.Add(-time.Duration(b.mins) * time.Minute)
		out = append(out, Detection{
			ID:             int64(9000 + i),
			Date:           today,
			Time:           t.Format("15:04"),
			Timestamp:      t.Format(time.RFC3339),
			CommonName:     b.common,
			ScientificName: b.sci,
			SpeciesCode:    b.code,
			Confidence:     b.conf,
			Source:         "Demo Yard Mic",
			Verified:       "correct",
		})
	}
	return out, nil
}
