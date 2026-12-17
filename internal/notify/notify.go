package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Event describes a notable bird sighting to announce.
type Event struct {
	Kind           string `json:"event"` // "life_bird" | "rare_bird" | "test"
	CommonName     string `json:"common_name"`
	ScientificName string `json:"scientific_name,omitempty"`
	Confidence     int    `json:"confidence,omitempty"`
	Source         string `json:"source,omitempty"`
	Timestamp      string `json:"timestamp"`
	Title          string `json:"title"`
	Message        string `json:"message"`
}

// Dispatcher sends Life-Bird and Rare-Bird alerts to ntfy, Discord, or generic JSON webhooks.
type Dispatcher struct {
	httpClient *http.Client
	cooldown   time.Duration

	mu       sync.Mutex
	lastSent map[string]time.Time
}

// NewDispatcher creates an alert dispatcher with a 6-hour per-species cooldown.
func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		httpClient: &http.Client{Timeout: 6 * time.Second},
		cooldown:   6 * time.Hour,
		lastSent:   make(map[string]time.Time),
	}
}

// Send dispatches an alert unless the same species+kind was sent within the cooldown window.
func (d *Dispatcher) Send(ctx context.Context, webhookURL string, ev Event) error {
	target := strings.TrimSpace(webhookURL)
	if target == "" {
		return nil
	}
	lower := strings.ToLower(target)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") && !strings.HasPrefix(lower, "ntfy://") {
		return fmt.Errorf("unsupported webhook URL scheme")
	}

	key := ""
	if ev.Kind != "test" {
		key = ev.Kind + ":" + strings.ToLower(strings.TrimSpace(ev.CommonName))
		d.mu.Lock()
		if prev, ok := d.lastSent[key]; ok && time.Since(prev) < d.cooldown {
			d.mu.Unlock()
			return nil
		}
		d.mu.Unlock()
	}

	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339)
	}
	if ev.Title == "" {
		switch ev.Kind {
		case "life_bird":
			ev.Title = fmt.Sprintf("New Life Bird: %s", ev.CommonName)
		case "rare_bird":
			ev.Title = fmt.Sprintf("Uncommon Visitor: %s", ev.CommonName)
		default:
			ev.Title = fmt.Sprintf("PerchFrame Alert: %s", ev.CommonName)
		}
	}
	if ev.Message == "" {
		parts := []string{ev.CommonName}
		if ev.ScientificName != "" {
			parts[0] = fmt.Sprintf("%s (%s)", ev.CommonName, ev.ScientificName)
		}
		if ev.Confidence > 0 {
			parts = append(parts, fmt.Sprintf("%d%% match", ev.Confidence))
		}
		if ev.Source != "" {
			parts = append(parts, ev.Source)
		}
		ev.Message = strings.Join(parts, " · ")
	}

	var err error
	switch {
	case strings.HasPrefix(lower, "ntfy://"):
		err = d.sendNtfy(ctx, "https://"+target[len("ntfy://"):], ev)
	case strings.Contains(lower, "ntfy.sh/") || strings.Contains(lower, "/ntfy/"):
		err = d.sendNtfy(ctx, target, ev)
	case strings.Contains(lower, "discord.com/api/webhooks") || strings.Contains(lower, "discordapp.com/api/webhooks"):
		err = d.sendDiscord(ctx, target, ev)
	default:
		err = d.sendGenericJSON(ctx, target, ev)
	}
	if err != nil {
		return err
	}
	if key != "" {
		now := time.Now()
		d.mu.Lock()
		if len(d.lastSent) > 256 {
			for k, ts := range d.lastSent {
				if now.Sub(ts) > 24*time.Hour {
					delete(d.lastSent, k)
				}
			}
		}
		d.lastSent[key] = now
		d.mu.Unlock()
	}
	return nil
}

func (d *Dispatcher) sendNtfy(ctx context.Context, target string, ev Event) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, strings.NewReader(ev.Message))
	if err != nil {
		return err
	}
	req.Header.Set("Title", ev.Title)
	req.Header.Set("Tags", "bird,sparkles")
	if ev.Kind == "life_bird" {
		req.Header.Set("Priority", "4")
	} else {
		req.Header.Set("Priority", "3")
	}
	resp, err := d.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("ntfy returned %d", resp.StatusCode)
	}
	return nil
}

func (d *Dispatcher) sendDiscord(ctx context.Context, target string, ev Event) error {
	color := 0x4D7C52
	if ev.Kind == "life_bird" {
		color = 0xD97706
	}
	body := map[string]any{
		"content": fmt.Sprintf("**%s**\n%s", ev.Title, ev.Message),
		"embeds": []map[string]any{
			{
				"title":       ev.Title,
				"description": ev.Message,
				"color":       color,
				"timestamp":   ev.Timestamp,
			},
		},
	}
	return d.postJSON(ctx, target, body)
}

func (d *Dispatcher) sendGenericJSON(ctx context.Context, target string, ev Event) error {
	return d.postJSON(ctx, target, ev)
}

func (d *Dispatcher) postJSON(ctx context.Context, target string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := d.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned %d", resp.StatusCode)
	}
	return nil
}
