package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"sync"
	"time"
)

// Info is a compact local weather snapshot from Open-Meteo (zero API key).
type Info struct {
	Available bool   `json:"available"`
	TempF     int    `json:"temp_f"`
	Condition string `json:"condition"`
	Icon      string `json:"icon"`
	Sunrise   string `json:"sunrise"`
	Sunset    string `json:"sunset"`
	IsDay     bool   `json:"is_day"`
	UpdatedAt string `json:"updated_at"`
}

// Client fetches and caches local weather for 15 minutes per coordinates.
type Client struct {
	httpClient *http.Client
	mu         sync.Mutex
	cached     Info
	cachedKey  string
	lastFetch  time.Time
	lastError  time.Time
}

// NewClient constructs an Open-Meteo weather client.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 5 * time.Second},
	}
}

// Get returns cached weather or refreshes from Open-Meteo if stale.
func (c *Client) Get(ctx context.Context, lat, lon float64) Info {
	if lat == 0 && lon == 0 {
		return Info{}
	}
	coordKey := fmt.Sprintf("%.3f,%.3f", lat, lon)
	c.mu.Lock()
	if c.cachedKey == coordKey {
		if c.cached.Available && time.Since(c.lastFetch) < 15*time.Minute {
			out := c.cached
			c.mu.Unlock()
			return out
		}
		if time.Since(c.lastError) < 2*time.Minute {
			out := c.cached
			c.mu.Unlock()
			return out
		}
	}
	c.mu.Unlock()

	endpoint := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,weather_code,is_day&daily=sunrise,sunset&temperature_unit=fahrenheit&timezone=auto&forecast_days=1",
		lat, lon,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return c.recordError(coordKey)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return c.recordError(coordKey)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return c.recordError(coordKey)
	}

	var raw struct {
		Current struct {
			Temperature float64 `json:"temperature_2m"`
			WeatherCode int     `json:"weather_code"`
			IsDay       int     `json:"is_day"`
		} `json:"current"`
		Daily struct {
			Sunrise []string `json:"sunrise"`
			Sunset  []string `json:"sunset"`
		} `json:"daily"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&raw); err != nil {
		return c.recordError(coordKey)
	}

	cond, icon := describeWMO(raw.Current.WeatherCode, raw.Current.IsDay == 1)
	info := Info{
		Available: true,
		TempF:     int(math.Round(raw.Current.Temperature)),
		Condition: cond,
		Icon:      icon,
		Sunrise:   shortClock(first(raw.Daily.Sunrise)),
		Sunset:    shortClock(first(raw.Daily.Sunset)),
		IsDay:     raw.Current.IsDay == 1,
		UpdatedAt: time.Now().Format("3:04 PM"),
	}

	c.mu.Lock()
	c.cached = info
	c.cachedKey = coordKey
	c.lastFetch = time.Now()
	c.mu.Unlock()
	return info
}

func (c *Client) recordError(coordKey string) Info {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastError = time.Now()
	if c.cachedKey == coordKey {
		return c.cached
	}
	return Info{}
}

func first(ss []string) string {
	if len(ss) > 0 {
		return ss[0]
	}
	return ""
}

func shortClock(iso string) string {
	// Open-Meteo format: 2026-12-12T07:16
	t, err := time.Parse("2006-01-02T15:04", iso)
	if err != nil {
		return ""
	}
	return t.Format("3:04 PM")
}

func describeWMO(code int, isDay bool) (string, string) {
	switch {
	case code == 0:
		if isDay {
			return "Clear", "sun"
		}
		return "Clear", "moon"
	case code <= 2:
		return "Partly Cloudy", "cloud-sun"
	case code == 3:
		return "Overcast", "cloud"
	case code == 45 || code == 48:
		return "Fog", "fog"
	case code >= 51 && code <= 67:
		return "Rain", "rain"
	case code >= 71 && code <= 77:
		return "Snow", "snow"
	case code >= 80 && code <= 82:
		return "Showers", "rain"
	case code >= 95:
		return "Storm", "storm"
	default:
		return "Fair", "cloud-sun"
	}
}
