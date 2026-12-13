package wallpanel

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

// Client sends optional screen brightness, wake, and reload commands to either
// WallPanel (http://host:2971) or Fully Kiosk Browser (http://host:2323/?password=...).
type Client struct {
	baseURL    string
	isFully    bool
	password   string
	httpClient *http.Client
}

// NewClient creates a kiosk remote client. Empty baseURL disables calls cleanly.
// Fully Kiosk Browser is auto-detected when using fully://, port 2323, or a password query param.
func NewClient(rawURL string) *Client {
	raw := strings.TrimSpace(rawURL)
	c := &Client{
		httpClient: &http.Client{Timeout: 3 * time.Second},
	}
	if raw == "" {
		return c
	}

	isFully := false
	if strings.HasPrefix(strings.ToLower(raw), "fully://") {
		isFully = true
		raw = "http://" + raw[len("fully://"):]
	} else if !strings.Contains(raw, "://") {
		raw = "http://" + raw
	}

	u, err := url.Parse(raw)
	if err != nil {
		c.baseURL = strings.TrimRight(raw, "/")
		return c
	}

	pw := u.Query().Get("password")
	if pw != "" || u.Port() == "2323" {
		isFully = true
	}

	if isFully {
		c.isFully = true
		c.password = pw
		u.RawQuery = ""
		u.Fragment = ""
		c.baseURL = strings.TrimRight(u.String(), "/")
	} else {
		c.baseURL = strings.TrimRight(raw, "/")
	}
	return c
}

// Enabled reports whether kiosk control is configured.
func (c *Client) Enabled() bool {
	return c.baseURL != ""
}

// Kind returns "fully" or "wallpanel" (or "" when disabled).
func (c *Client) Kind() string {
	if !c.Enabled() {
		return ""
	}
	if c.isFully {
		return "fully"
	}
	return "wallpanel"
}

// SetBrightness adjusts Android screen brightness (0-255).
func (c *Client) SetBrightness(ctx context.Context, level int) error {
	if !c.Enabled() {
		return nil
	}
	if level < 1 {
		level = 1
	}
	if level > 255 {
		level = 255
	}
	if c.isFully {
		return c.sendFully(ctx, url.Values{
			"cmd":   {"setStringSetting"},
			"key":   {"screenBrightness"},
			"value": {strconv.Itoa(level)},
		})
	}
	return c.sendWallPanel(ctx, map[string]any{"brightness": level})
}

// Wake turns the screen on.
func (c *Client) Wake(ctx context.Context) error {
	if !c.Enabled() {
		return nil
	}
	if c.isFully {
		return c.sendFully(ctx, url.Values{"cmd": {"screenOn"}})
	}
	return c.sendWallPanel(ctx, map[string]any{"wake": true})
}

// ScreenOff puts the display to sleep (Fully Kiosk screenOff, or WallPanel minimum dim + wake false).
func (c *Client) ScreenOff(ctx context.Context) error {
	if !c.Enabled() {
		return nil
	}
	if c.isFully {
		return c.sendFully(ctx, url.Values{"cmd": {"screenOff"}})
	}
	return c.sendWallPanel(ctx, map[string]any{"brightness": 1, "wake": false})
}

// SetVolume sets Android media volume (0-100).
func (c *Client) SetVolume(ctx context.Context, level int) error {
	if !c.Enabled() {
		return nil
	}
	if level < 0 {
		level = 0
	}
	if level > 100 {
		level = 100
	}
	if c.isFully {
		return c.sendFully(ctx, url.Values{
			"cmd":    {"setAudioVolume"},
			"level":  {strconv.Itoa(level)},
			"stream": {"3"},
		})
	}
	return c.sendWallPanel(ctx, map[string]any{"volume": level})
}

// Reload reloads the active page in the kiosk browser.
func (c *Client) Reload(ctx context.Context) error {
	if !c.Enabled() {
		return nil
	}
	if c.isFully {
		return c.sendFully(ctx, url.Values{"cmd": {"loadStartUrl"}})
	}
	return c.sendWallPanel(ctx, map[string]any{"relaunch": true})
}

func (c *Client) sendWallPanel(ctx context.Context, payload map[string]any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/command", bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("wallpanel returned %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) sendFully(ctx context.Context, params url.Values) error {
	params.Set("type", "json")
	if c.password != "" {
		params.Set("password", c.password)
	}
	endpoint := c.baseURL + "/?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("fully kiosk returned %d", resp.StatusCode)
	}
	return nil
}
