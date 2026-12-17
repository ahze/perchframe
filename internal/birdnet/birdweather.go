package birdnet

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func urlPathEscape(s string) string {
	return url.PathEscape(strings.TrimSpace(s))
}

// isBirdWeatherURL reports whether baseURL uses the birdweather://<station|demo> demo/public mode.
func isBirdWeatherURL(baseURL string) bool {
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(baseURL)), "birdweather://")
}

func birdWeatherStation(baseURL string) string {
	s := strings.TrimSpace(baseURL)
	if len(s) >= len("birdweather://") {
		s = s[len("birdweather://"):]
	}
	s = strings.Trim(s, "/")
	if s == "" || strings.EqualFold(s, "demo") {
		return "demo"
	}
	return s
}

const birdWeatherGraphQLQuery = `query($id: ID!) {
  station(id: $id) {
    id
    name
    timezone
    coords { lat lon }
    detections(first: 60) {
      nodes {
        id
        timestamp
        confidence
        species { commonName scientificName ebirdCode }
      }
    }
  }
}`

func (c *Client) fetchBirdWeatherPublicStation(ctx context.Context, station string) ([]Detection, Location, error) {
	payload, _ := json.Marshal(map[string]any{
		"query":     birdWeatherGraphQLQuery,
		"variables": map[string]string{"id": station},
	})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://app.birdweather.com/graphql", bytes.NewReader(payload))
	if err != nil {
		return nil, Location{}, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "PerchFrame/1.0")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, Location{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, Location{}, fmt.Errorf("BirdWeather station %q not found (HTTP %d)", station, resp.StatusCode)
	}
	var gql struct {
		Data struct {
			Station *struct {
				ID       string `json:"id"`
				Name     string `json:"name"`
				Timezone string `json:"timezone"`
				Coords   *struct {
					Lat float64 `json:"lat"`
					Lon float64 `json:"lon"`
				} `json:"coords"`
				Detections struct {
					Nodes []struct {
						ID         string  `json:"id"`
						Timestamp  string  `json:"timestamp"`
						Confidence float64 `json:"confidence"`
						Species    struct {
							CommonName     string `json:"commonName"`
							ScientificName string `json:"scientificName"`
							EbirdCode      string `json:"ebirdCode"`
						} `json:"species"`
					} `json:"nodes"`
				} `json:"detections"`
			} `json:"station"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&gql); err != nil {
		return nil, Location{}, err
	}
	if gql.Data.Station == nil {
		if len(gql.Errors) > 0 && gql.Errors[0].Message != "" {
			return nil, Location{}, fmt.Errorf("BirdWeather: %s", gql.Errors[0].Message)
		}
		return nil, Location{}, fmt.Errorf("BirdWeather station %q not found", station)
	}
	st := gql.Data.Station
	loc := Location{Timezone: st.Timezone}
	if st.Coords != nil {
		loc.Latitude = st.Coords.Lat
		loc.Longitude = st.Coords.Lon
	}
	srcName := "BirdWeather #" + station
	if trimmed := strings.TrimSpace(st.Name); trimmed != "" && trimmed != "#" {
		srcName = trimmed
	}
	out := make([]Detection, 0, len(st.Detections.Nodes))
	for _, d := range st.Detections.Nodes {
		ts, terr := time.Parse(time.RFC3339, strings.TrimSpace(d.Timestamp))
		if terr != nil || ts.IsZero() {
			continue
		}
		conf := int(d.Confidence * 100)
		if d.Confidence > 1 {
			conf = int(d.Confidence)
		}
		numID, perr := strconv.ParseInt(d.ID, 10, 64)
		if perr != nil || numID <= 0 {
			h := fnv.New64a()
			_, _ = h.Write([]byte(station + "|" + d.Timestamp + "|" + d.Species.CommonName))
			numID = int64(h.Sum64()&0x3fffffffffffffff) + 1000000
		}
		out = append(out, Detection{
			ID:             numID,
			Date:           ts.Local().Format("2006-01-02"),
			Time:           ts.Local().Format("15:04"),
			Timestamp:      ts.Format(time.RFC3339),
			CommonName:     d.Species.CommonName,
			ScientificName: d.Species.ScientificName,
			SpeciesCode:    d.Species.EbirdCode,
			Confidence:     conf,
			Source:         srcName,
			Verified:       "unverified",
		})
	}
	return out, loc, nil
}

func (c *Client) fetchBirdWeatherDetections(ctx context.Context, station string) ([]Detection, error) {
	if station != "" && station != "demo" {
		if _, numErr := strconv.Atoi(station); numErr == nil {
			dets, _, err := c.fetchBirdWeatherPublicStation(ctx, station)
			return dets, err
		}
		if len(station) < 16 || strings.ContainsAny(station, " /?&#") {
			return nil, fmt.Errorf("invalid BirdWeather station ID %q (enter a numeric public station ID like 12345, or a 24-character station token)", station)
		}
		// Fallback for private v1 station API tokens
		endpoint := fmt.Sprintf("https://app.birdweather.com/api/v1/stations/%s/detections?limit=60", urlPathEscape(station))
		var resp struct {
			Success    *bool  `json:"success"`
			Message    string `json:"message"`
			Error      string `json:"error"`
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
			return nil, fmt.Errorf("BirdWeather station %q not found or private", station)
		}
		if resp.Error != "" {
			return nil, fmt.Errorf("BirdWeather rejected station %q: %s", station, resp.Error)
		}
		if resp.Success == nil || !*resp.Success {
			msg := strings.TrimSpace(resp.Message)
			if msg == "" {
				msg = "station not found or invalid token"
			}
			return nil, fmt.Errorf("BirdWeather rejected station %q: %s", station, msg)
		}
		out := make([]Detection, 0, len(resp.Detections))
		for _, d := range resp.Detections {
			ts, terr := time.Parse(time.RFC3339, strings.TrimSpace(d.Timestamp))
			if terr != nil || ts.IsZero() {
				continue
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
