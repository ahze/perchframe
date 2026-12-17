package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Info is a compact local weather snapshot from Open-Meteo (zero API key).
type Info struct {
	Available bool   `json:"available"`
	TempF     int    `json:"temp_f"`
	TempC     int    `json:"temp_c"`
	Condition string `json:"condition"`
	Icon      string `json:"icon"`
	Sunrise   string `json:"sunrise"`
	Sunset    string `json:"sunset"`
	IsDay     bool   `json:"is_day"`
	UpdatedAt string `json:"updated_at"`
}

// FormatTemp formats the temperature in °F or °C according to unit ("C" vs default "F").
func (i Info) FormatTemp(unit string) string {
	if strings.EqualFold(strings.TrimSpace(unit), "C") {
		c := i.TempC
		if c == 0 && i.TempF != 32 {
			c = int(math.Round(float64(i.TempF-32) * 5.0 / 9.0))
		}
		return fmt.Sprintf("%d°C", c)
	}
	return fmt.Sprintf("%d°F", i.TempF)
}

// Client fetches and caches local weather for 15 minutes per coordinates, coalescing
// concurrent refreshes and backing off cleanly on cold-boot WAN outages.
type Client struct {
	httpClient *http.Client
	fetchMu    sync.Mutex
	mu         sync.Mutex
	cached     Info
	cachedKey  string
	lastFetch  time.Time
	lastError  time.Time
	lastErrKey string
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
	if out, ok := c.checkCache(coordKey); ok {
		return out
	}

	// Coalesce concurrent polls across multiple room displays.
	c.fetchMu.Lock()
	defer c.fetchMu.Unlock()
	if out, ok := c.checkCache(coordKey); ok {
		return out
	}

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

	tempF := int(math.Round(raw.Current.Temperature))
	tempC := int(math.Round((raw.Current.Temperature - 32.0) * 5.0 / 9.0))
	cond, icon := describeWMO(raw.Current.WeatherCode, raw.Current.IsDay == 1)
	info := Info{
		Available: true,
		TempF:     tempF,
		TempC:     tempC,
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
	c.lastError = time.Time{}
	c.lastErrKey = ""
	c.mu.Unlock()
	return info
}

func (c *Client) checkCache(coordKey string) (Info, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.cachedKey == coordKey && c.cached.Available && time.Since(c.lastFetch) < 15*time.Minute {
		return c.cached, true
	}
	if c.lastErrKey == coordKey && time.Since(c.lastError) < 2*time.Minute {
		if c.cachedKey == coordKey && c.cached.Available && time.Since(c.lastFetch) < 3*time.Hour {
			return c.cached, true
		}
		return Info{}, true
	}
	return Info{}, false
}

func (c *Client) recordError(coordKey string) Info {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.lastError = time.Now()
	c.lastErrKey = coordKey
	// Expire stale weather older than 3 hours so multi-day WAN outages do not serve yesterday's temp/daylight.
	if c.cachedKey == coordKey && c.cached.Available && time.Since(c.lastFetch) < 3*time.Hour {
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
	if t, err := time.Parse("2006-01-02T15:04", iso); err == nil {
		return t.Format("3:04 PM")
	}
	return iso
}

func describeWMO(code int, isDay bool) (cond, icon string) {
	switch {
	case code == 0:
		if isDay {
			return "Clear", "sun"
		}
		return "Clear", "moon"
	case code == 1 || code == 2:
		return "Partly Cloudy", "partly"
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
	case code >= 85 && code <= 86:
		return "Snow Showers", "snow"
	case code >= 95:
		return "Thunderstorm", "storm"
	default:
		return "Cloudy", "cloud"
	}
}
