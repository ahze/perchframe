package frigate

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
)

// Event represents a Frigate bird detection event normalized for PerchFrame.
type Event struct {
	EventID     string
	Camera      string
	CommonName  string
	Confidence  int
	Timestamp   time.Time
	SnapshotURL string
}

// Client polls Frigate NVR for bird detections and proxies event snapshots.
type Client struct {
	httpClient *http.Client
}

// NewClient creates a Frigate NVR HTTP client.
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{Timeout: 8 * time.Second},
	}
}

type rawEvent struct {
	ID          string          `json:"id"`
	Camera      string          `json:"camera"`
	Label       string          `json:"label"`
	SubLabel    json.RawMessage `json:"sub_label"`
	StartTime   float64         `json:"start_time"`
	TopScore    float64         `json:"top_score"`
	Score       float64         `json:"score"`
	HasSnapshot bool            `json:"has_snapshot"`
	Data        struct {
		TopScore float64 `json:"top_score"`
		Score    float64 `json:"score"`
	} `json:"data"`
}

// FetchBirdEvents queries Frigate /api/events?label=bird&limit=N.
func (c *Client) FetchBirdEvents(ctx context.Context, baseURL, camerasCSV string, limit int) ([]Event, error) {
	base := strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if base == "" {
		return nil, nil
	}
	if limit <= 0 || limit > 100 {
		limit = 25
	}

	allowed := map[string]bool{}
	for _, cam := range strings.Split(camerasCSV, ",") {
		if k := strings.ToLower(strings.TrimSpace(cam)); k != "" {
			allowed[k] = true
		}
	}

	endpoint := fmt.Sprintf("%s/api/events?label=bird&limit=%d", base, limit)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("frigate returned %d", resp.StatusCode)
	}

	var rows []rawEvent
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&rows); err != nil {
		return nil, err
	}

	out := make([]Event, 0, len(rows))
	for _, r := range rows {
		if len(allowed) > 0 && !allowed[strings.ToLower(strings.TrimSpace(r.Camera))] {
			continue
		}
		score := r.TopScore
		if score <= 0 {
			score = r.Data.TopScore
		}
		if score <= 0 {
			score = r.Score
		}
		if score <= 0 {
			score = r.Data.Score
		}
		if score <= 0 {
			score = 0.80
		}
		if score > 0 && score < 0.55 {
			continue
		}

		name := parseSubLabel(r.SubLabel)
		if name == "" {
			name = "Backyard Bird"
		}

		ts := time.Now().UTC()
		if r.StartTime > 0 {
			sec := int64(r.StartTime)
			nsec := int64((r.StartTime - float64(sec)) * 1e9)
			ts = time.Unix(sec, nsec).UTC()
		}

		snap := ""
		if r.HasSnapshot && r.ID != "" {
			snap = fmt.Sprintf("%s/api/events/%s/snapshot.jpg", base, r.ID)
		}

		out = append(out, Event{
			EventID:     r.ID,
			Camera:      r.Camera,
			CommonName:  name,
			Confidence:  int(math.Round(score * 100)),
			Timestamp:   ts,
			SnapshotURL: snap,
		})
	}
	return out, nil
}

// ToDetection converts a Frigate Event to a normalized PerchFrame Detection.
func (e Event) ToDetection() birdnet.Detection {
	src := "Frigate"
	if e.Camera != "" {
		src = "Frigate · " + e.Camera
	}
	return birdnet.Detection{
		CommonName: e.CommonName,
		Confidence: e.Confidence,
		Source:     src,
		Timestamp:  e.Timestamp.UTC().Format(time.RFC3339),
		Date:       e.Timestamp.Local().Format("2006-01-02"),
		Time:       e.Timestamp.Local().Format("15:04:05"),
	}
}

// ProxyImage fetches an upstream raster snapshot URL and writes it safely to w.
func (c *Client) ProxyImage(ctx context.Context, imageURL string, w http.ResponseWriter) error {
	lower := strings.ToLower(strings.TrimSpace(imageURL))
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return fmt.Errorf("unsupported snapshot scheme")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("snapshot upstream returned %d", resp.StatusCode)
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 10<<20))
	if err != nil {
		return err
	}
	ct := http.DetectContentType(raw)
	switch ct {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
	default:
		return fmt.Errorf("upstream did not return a raster image (%s)", ct)
	}
	w.Header().Set("Content-Type", ct)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, err = w.Write(raw)
	return err
}

func parseSubLabel(raw json.RawMessage) string {
	if len(raw) == 0 || string(raw) == "null" {
		return ""
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		return strings.TrimSpace(s)
	}
	var pair []any
	if json.Unmarshal(raw, &pair) == nil && len(pair) > 0 {
		if label, ok := pair[0].(string); ok {
			return strings.TrimSpace(label)
		}
	}
	return ""
}
