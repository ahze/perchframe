package birdnet

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Detection is a normalized BirdNET-Go detection record.
type Detection struct {
	ID             int64  `json:"id"`
	Date           string `json:"date"`
	Time           string `json:"time"`
	Timestamp      string `json:"timestamp"`
	CommonName     string `json:"common_name"`
	ScientificName string `json:"scientific_name"`
	SpeciesCode    string `json:"species_code"`
	Confidence     int    `json:"confidence"`
	Source         string `json:"source"`
	Verified       string `json:"verified"`
	Locked         bool   `json:"locked"`
	ClipName       string `json:"clip_name,omitempty"`
	AudioURL       string `json:"audio_url,omitempty"`
	PhotoURL       string `json:"photo_url"`
	IsLifeBird     bool   `json:"is_life_bird,omitempty"`
	IsCritter      bool   `json:"is_critter,omitempty"`
	ShouldChime    bool   `json:"should_chime,omitempty"`
}

// SpeciesSummary is an aggregated species entry from BirdNET-Go analytics.
type SpeciesSummary struct {
	CommonName     string `json:"common_name"`
	ScientificName string `json:"scientific_name"`
	SpeciesCode    string `json:"species_code"`
	Count          int    `json:"count"`
	FirstHeard     string `json:"first_heard"`
	LastHeard      string `json:"last_heard"`
	AvgConfidence  int    `json:"avg_confidence"`
	MaxConfidence  int    `json:"max_confidence"`
	LastSource     string `json:"last_source,omitempty"`
	LastTime       string `json:"last_time,omitempty"`
	LatestID       int64  `json:"latest_id,omitempty"`
	AudioURL       string `json:"audio_url,omitempty"`
	PhotoURL       string `json:"photo_url"`
	Blurb          string `json:"blurb,omitempty"`
	IsLifeBird     bool   `json:"is_life_bird,omitempty"`
	IsRare         bool   `json:"is_rare,omitempty"`
	IsCritter      bool   `json:"is_critter,omitempty"`
	FromYesterday  bool   `json:"from_yesterday,omitempty"`
}

// Location holds coordinates auto-discovered from BirdNET-Go /api/v2/settings.
type Location struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Timezone  string  `json:"timezone"`
}

// StreamStatus describes a live microphone/camera stream from go2rtc.
type StreamStatus struct {
	Name   string `json:"name"`
	Active bool   `json:"active"`
}

// Client talks to BirdNET-Go v2 REST & SSE endpoints.
type Client struct {
	mu           sync.RWMutex
	baseURL      string
	go2rtcURL    string
	reconnectCh  chan struct{}
	streamCancel context.CancelFunc
	httpClient   *http.Client
	streamClient *http.Client
	cache        *cacheState
}

// NewClient creates a BirdNET-Go API client.
func NewClient(baseURL, go2rtcURL string) *Client {
	streamTransport := http.DefaultTransport.(*http.Transport).Clone()
	streamTransport.ResponseHeaderTimeout = 10 * time.Second
	streamTransport.DialContext = (&net.Dialer{
		Timeout:   10 * time.Second,
		KeepAlive: 15 * time.Second,
	}).DialContext
	return &Client{
		baseURL:     strings.TrimRight(baseURL, "/"),
		go2rtcURL:   strings.TrimRight(go2rtcURL, "/"),
		reconnectCh: make(chan struct{}, 1),
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
		streamClient: &http.Client{
			Timeout:   0,
			Transport: streamTransport,
		},
		cache: newCacheState(),
	}
}

// InvalidateCache clears cached detections and species summaries (e.g. on live arrival).
func (c *Client) InvalidateCache() {
	c.cache.invalidateDetections()
}

// BaseURL returns the configured BirdNET-Go URL.
func (c *Client) BaseURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.baseURL
}

// Go2RTCURL returns the configured go2rtc URL.
func (c *Client) Go2RTCURL() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.go2rtcURL
}

// SetURLs updates upstream BirdNET-Go and go2rtc URLs safely at runtime.
func (c *Client) SetURLs(birdnetURL, go2rtcURL string) {
	c.mu.Lock()
	changed := false
	if u := strings.TrimRight(strings.TrimSpace(birdnetURL), "/"); u != "" && u != c.baseURL {
		c.baseURL = u
		changed = true
	}
	c.go2rtcURL = strings.TrimRight(strings.TrimSpace(go2rtcURL), "/")
	cancel := c.streamCancel
	c.mu.Unlock()
	if changed {
		c.cache.invalidateAll()
		if cancel != nil {
			cancel()
		}
		select {
		case c.reconnectCh <- struct{}{}:
		default:
		}
	}
}

// Probe tests connectivity to an arbitrary BirdNET-Go URL, birdnetpi://host, or birdweather://<station|demo>.
func Probe(ctx context.Context, targetURL string) (speciesCount int, loc Location, err error) {
	if isBirdWeatherURL(targetURL) {
		tmp := NewClient(targetURL, "")
		st := birdWeatherStation(targetURL)
		if st != "" && st != "demo" {
			if _, numErr := strconv.Atoi(st); numErr == nil {
				dets, stLoc, gerr := tmp.fetchBirdWeatherPublicStation(ctx, st)
				if gerr != nil {
					return 0, Location{}, gerr
				}
				seen := make(map[string]struct{}, len(dets))
				for _, d := range dets {
					seen[d.CommonName] = struct{}{}
				}
				return len(seen), stLoc, nil
			}
		}
		dets, derr := tmp.fetchBirdWeatherDetections(ctx, st)
		if derr != nil {
			return 0, Location{}, derr
		}
		seen := make(map[string]struct{}, len(dets))
		for _, d := range dets {
			seen[d.CommonName] = struct{}{}
		}
		if st == "demo" {
			return len(seen), Location{Latitude: 42.443, Longitude: -76.501, Timezone: "America/New_York"}, nil
		}
		return len(seen), Location{}, nil
	}
	if isBirdNETPiURL(targetURL) {
		tmp := NewClient(targetURL, "")
		dets, derr := tmp.fetchBirdNETPiDetections(ctx, targetURL, 100)
		if derr != nil {
			return 0, Location{}, derr
		}
		seen := make(map[string]struct{}, len(dets))
		for _, d := range dets {
			seen[d.CommonName] = struct{}{}
		}
		return len(seen), Location{}, nil
	}
	tmp := NewClient(targetURL, "")
	var health map[string]any
	if err = tmp.getJSON(ctx, tmp.baseURL+"/api/v2/health", &health); err != nil {
		return 0, Location{}, err
	}
	loc, _ = tmp.FetchLocation(ctx)
	if list, lerr := tmp.FetchSpeciesSummary(ctx); lerr == nil {
		speciesCount = len(list)
	}
	return speciesCount, loc, nil
}

// FetchLocation reads latitude, longitude, and timezone from BirdNET-Go /api/v2/settings.
func (c *Client) FetchLocation(ctx context.Context) (Location, error) {
	if isBirdWeatherURL(c.BaseURL()) {
		st := birdWeatherStation(c.BaseURL())
		if st != "" && st != "demo" {
			if _, stLoc, err := c.fetchBirdWeatherPublicStation(ctx, st); err == nil && (stLoc.Latitude != 0 || stLoc.Longitude != 0 || stLoc.Timezone != "") {
				return stLoc, nil
			}
			return Location{}, nil
		}
		return Location{Latitude: 42.443, Longitude: -76.501, Timezone: "America/New_York"}, nil
	}
	if isBirdNETPiURL(c.BaseURL()) {
		return Location{}, nil
	}
	var raw struct {
		BirdNET struct {
			Latitude  float64 `json:"latitude"`
			Longitude float64 `json:"longitude"`
		} `json:"birdnet"`
		Logging struct {
			Timezone string `json:"timezone"`
		} `json:"logging"`
	}
	if err := c.getJSON(ctx, c.BaseURL()+"/api/v2/settings", &raw); err != nil {
		return Location{}, err
	}
	return Location{
		Latitude:  raw.BirdNET.Latitude,
		Longitude: raw.BirdNET.Longitude,
		Timezone:  raw.Logging.Timezone,
	}, nil
}

// FetchDetections retrieves recent detections from BirdNET-Go, BirdNET-Pi, or BirdWeather (cached 5s).
func (c *Client) FetchDetections(ctx context.Context, limit int, startDate string) ([]Detection, error) {
	cacheKey := fmt.Sprintf("%d|%s", limit, startDate)
	c.cache.mu.Lock()
	if ent, ok := c.cache.dets[cacheKey]; ok && time.Since(ent.at) < 5*time.Second {
		cp := append([]Detection(nil), ent.dets...)
		c.cache.mu.Unlock()
		return cp, nil
	}
	c.cache.mu.Unlock()

	var (
		out []Detection
		err error
	)
	if isBirdWeatherURL(c.BaseURL()) {
		out, err = c.fetchBirdWeatherDetections(ctx, birdWeatherStation(c.BaseURL()))
	} else if isBirdNETPiURL(c.BaseURL()) {
		out, err = c.fetchBirdNETPiDetections(ctx, c.BaseURL(), limit)
	} else {
		q := url.Values{}
		if limit > 0 {
			q.Set("limit", fmt.Sprintf("%d", limit))
		}
		if startDate != "" {
			q.Set("startDate", startDate)
		}
		endpoint := c.BaseURL() + "/api/v2/detections?" + q.Encode()

		var wrapper struct {
			Data []rawDetection `json:"data"`
		}
		if err = c.getJSON(ctx, endpoint, &wrapper); err == nil {
			out = make([]Detection, 0, len(wrapper.Data))
			for _, r := range wrapper.Data {
				out = append(out, r.normalize())
			}
		}
	}
	if err != nil {
		return nil, err
	}
	now := time.Now()
	c.cache.mu.Lock()
	if len(c.cache.dets) > 32 {
		for k, ent := range c.cache.dets {
			if now.Sub(ent.at) > 30*time.Second {
				delete(c.cache.dets, k)
			}
		}
		if len(c.cache.dets) > 32 {
			c.cache.dets = make(map[string]detCacheEntry)
		}
	}
	c.cache.dets[cacheKey] = detCacheEntry{dets: append([]Detection(nil), out...), at: now}
	c.cache.mu.Unlock()
	return out, nil
}

// FetchSpeciesSummary retrieves the all-time species life list (cached 15s).
func (c *Client) FetchSpeciesSummary(ctx context.Context) ([]SpeciesSummary, error) {
	c.cache.mu.Lock()
	if !c.cache.speciesAt.IsZero() && time.Since(c.cache.speciesAt) < 15*time.Second {
		cp := append([]SpeciesSummary(nil), c.cache.species...)
		c.cache.mu.Unlock()
		return cp, nil
	}
	c.cache.mu.Unlock()

	if isBirdWeatherURL(c.BaseURL()) || isBirdNETPiURL(c.BaseURL()) {
		var (
			dets []Detection
			err  error
		)
		if isBirdWeatherURL(c.BaseURL()) {
			dets, err = c.fetchBirdWeatherDetections(ctx, birdWeatherStation(c.BaseURL()))
		} else {
			dets, err = c.fetchBirdNETPiDetections(ctx, c.BaseURL(), 250)
		}
		if err != nil {
			return nil, err
		}
		byName := make(map[string]*SpeciesSummary)
		for _, d := range dets {
			k := strings.ToLower(d.CommonName)
			if sp, ok := byName[k]; ok {
				sp.Count++
				if d.Confidence > sp.MaxConfidence {
					sp.MaxConfidence = d.Confidence
				}
			} else {
				byName[k] = &SpeciesSummary{
					CommonName:     d.CommonName,
					ScientificName: d.ScientificName,
					SpeciesCode:    d.SpeciesCode,
					Count:          1,
					FirstHeard:     d.Timestamp,
					LastHeard:      d.Timestamp,
					AvgConfidence:  d.Confidence,
					MaxConfidence:  d.Confidence,
				}
			}
		}
		out := make([]SpeciesSummary, 0, len(byName))
		for _, sp := range byName {
			out = append(out, *sp)
		}
		c.cache.mu.Lock()
		c.cache.species = append([]SpeciesSummary(nil), out...)
		c.cache.speciesAt = time.Now()
		c.cache.mu.Unlock()
		return out, nil
	}
	var raw []struct {
		ScientificName string  `json:"scientific_name"`
		CommonName     string  `json:"common_name"`
		SpeciesCode    string  `json:"species_code"`
		Count          int     `json:"count"`
		FirstHeard     string  `json:"first_heard"`
		LastHeard      string  `json:"last_heard"`
		AvgConfidence  float64 `json:"avg_confidence"`
		MaxConfidence  float64 `json:"max_confidence"`
	}
	if err := c.getJSON(ctx, c.BaseURL()+"/api/v2/analytics/species/summary", &raw); err != nil {
		return nil, err
	}
	out := make([]SpeciesSummary, 0, len(raw))
	for _, item := range raw {
		out = append(out, SpeciesSummary{
			CommonName:     item.CommonName,
			ScientificName: item.ScientificName,
			SpeciesCode:    item.SpeciesCode,
			Count:          item.Count,
			FirstHeard:     item.FirstHeard,
			LastHeard:      item.LastHeard,
			AvgConfidence:  toPercent(item.AvgConfidence),
			MaxConfidence:  toPercent(item.MaxConfidence),
		})
	}
	c.cache.mu.Lock()
	c.cache.species = append([]SpeciesSummary(nil), out...)
	c.cache.speciesAt = time.Now()
	c.cache.mu.Unlock()
	return out, nil
}

// FetchStreams queries optional go2rtc /api/streams for live mic health.
func (c *Client) FetchStreams(ctx context.Context) []StreamStatus {
	c.cache.mu.Lock()
	if !c.cache.streamsAt.IsZero() && time.Since(c.cache.streamsAt) < 15*time.Second {
		cp := append([]StreamStatus(nil), c.cache.streams...)
		c.cache.mu.Unlock()
		return cp
	}
	c.cache.mu.Unlock()

	save := func(out []StreamStatus) []StreamStatus {
		c.cache.mu.Lock()
		c.cache.streams = append([]StreamStatus(nil), out...)
		c.cache.streamsAt = time.Now()
		c.cache.mu.Unlock()
		return out
	}

	if g2 := c.Go2RTCURL(); g2 != "" {
		var raw map[string]struct {
			Producers []any `json:"producers"`
			Consumers []any `json:"consumers"`
		}
		if err := c.getJSON(ctx, g2+"/api/streams", &raw); err == nil && len(raw) > 0 {
			out := make([]StreamStatus, 0, len(raw))
			for k, v := range raw {
				label := strings.TrimPrefix(k, "nest_")
				label = strings.ReplaceAll(label, "_", " ")
				label = titleWords(label)
				out = append(out, StreamStatus{
					Name:   label,
					Active: len(v.Producers) > 0 && len(v.Consumers) > 0,
				})
			}
			return save(out)
		}
	}

	// Default: read configured audio/RTSP sources directly from BirdNET-Go (works with USB mics & direct RTSP, zero go2rtc needed).
	base := c.BaseURL()
	if base == "" || isBirdWeatherURL(base) || isBirdNETPiURL(base) {
		return nil
	}
	var cfg struct {
		Realtime struct {
			Audio struct {
				Sources []struct {
					Name    string `json:"name"`
					Device  string `json:"device"`
					Enabled bool   `json:"enabled"`
				} `json:"sources"`
			} `json:"audio"`
			RTSP struct {
				Streams []struct {
					Name    string `json:"name"`
					Enabled bool   `json:"enabled"`
				} `json:"streams"`
			} `json:"rtsp"`
		} `json:"realtime"`
	}
	if err := c.getJSON(ctx, base+"/api/v2/settings", &cfg); err != nil {
		return nil
	}
	out := make([]StreamStatus, 0, len(cfg.Realtime.Audio.Sources)+len(cfg.Realtime.RTSP.Streams))
	for _, s := range cfg.Realtime.Audio.Sources {
		name := strings.TrimSpace(s.Name)
		if name == "" {
			name = strings.TrimSpace(s.Device)
		}
		if name == "" {
			name = "Microphone"
		}
		out = append(out, StreamStatus{Name: name, Active: s.Enabled})
	}
	for _, s := range cfg.Realtime.RTSP.Streams {
		name := strings.TrimSpace(s.Name)
		if name == "" {
			name = "RTSP Stream"
		}
		out = append(out, StreamStatus{Name: name, Active: s.Enabled})
	}
	return save(out)
}

// fetchCSRF obtains a fresh BirdNET-Go CSRF cookie token required for mutating v2 calls.
func (c *Client) fetchCSRF(ctx context.Context) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.BaseURL()+"/api/v2/health", nil)
	if err != nil {
		return "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	for _, ck := range resp.Cookies() {
		if ck.Name == "csrf" && ck.Value != "" {
			return ck.Value, nil
		}
	}
	return "", nil
}

func (c *Client) reviewDetection(ctx context.Context, id int64, verdict string) error {
	csrfTok, err := c.fetchCSRF(ctx)
	if err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]string{"verified": verdict})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, fmt.Sprintf("%s/api/v2/detections/%d/review", c.BaseURL(), id), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if csrfTok != "" {
		req.Header.Set("Cookie", "csrf="+csrfTok)
		req.Header.Set("X-CSRF-Token", csrfTok)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return nil
	}
	return fmt.Errorf("birdnet review returned %d", resp.StatusCode)
}

// VerifyDetection marks a detection as correct in BirdNET-Go.
func (c *Client) VerifyDetection(ctx context.Context, id int64) error {
	return c.reviewDetection(ctx, id, "correct")
}

// DismissDetection marks a detection as false_positive in BirdNET-Go.
func (c *Client) DismissDetection(ctx context.Context, id int64) error {
	return c.reviewDetection(ctx, id, "false_positive")
}

// ProxyAudio streams an audio clip from BirdNET-Go to w.
func (c *Client) ProxyAudio(ctx context.Context, w http.ResponseWriter, r *http.Request, id int64) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/api/v2/audio/%d", c.BaseURL(), id), nil)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	if rng := r.Header.Get("Range"); rng != "" {
		req.Header.Set("Range", rng)
	}
	resp, err := c.streamClient.Do(req)
	if err != nil {
		http.Error(w, "upstream audio unavailable", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()

	for _, hdr := range []string{"Content-Type", "Content-Length", "Content-Range", "Accept-Ranges"} {
		if v := resp.Header.Get(hdr); v != "" {
			w.Header().Set(hdr, v)
		}
	}
	w.WriteHeader(resp.StatusCode)
	_, _ = io.Copy(w, resp.Body)
}

// SubscribeDetections connects to BirdNET-Go's SSE stream and invokes onDetection for every live event.
func (c *Client) SubscribeDetections(ctx context.Context, onDetection func(Detection)) {
	backoff := 2 * time.Second

	for {
		if ctx.Err() != nil {
			return
		}
		streamCtx, cancel := context.WithCancel(ctx)
		c.mu.Lock()
		c.streamCancel = cancel
		c.mu.Unlock()

		start := time.Now()
		_ = c.readSSEOnce(streamCtx, c.streamClient, onDetection)

		c.mu.Lock()
		c.streamCancel = nil
		c.mu.Unlock()
		cancel()

		if ctx.Err() != nil {
			return
		}
		// Reset backoff if the stream stayed healthy for at least 30 seconds
		if time.Since(start) >= 30*time.Second {
			backoff = 2 * time.Second
		}
		select {
		case <-ctx.Done():
			return
		case <-c.reconnectCh:
			backoff = 2 * time.Second
		case <-time.After(backoff):
			if backoff < 20*time.Second {
				backoff *= 2
			}
		}
	}
}

func (c *Client) readSSEOnce(ctx context.Context, streamClient *http.Client, onDetection func(Detection)) error {
	if isBirdWeatherURL(c.BaseURL()) || isBirdNETPiURL(c.BaseURL()) {
		// BirdWeather and BirdNET-Pi poll via /api/state rather than BirdNET-Go SSE
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(20 * time.Second):
			return nil
		}
	}
	readCtx, cancelRead := context.WithCancel(ctx)
	defer cancelRead()
	req, err := http.NewRequestWithContext(readCtx, http.MethodGet, c.BaseURL()+"/api/v2/detections/stream", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "text/event-stream")
	resp, err := streamClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("sse status %d", resp.StatusCode)
	}

	// Watchdog forces reconnect if a 3 AM half-open Wi-Fi/NAT drop stalls the TCP stream silently.
	const sseIdleTimeout = 90 * time.Second
	watchdog := time.AfterFunc(sseIdleTimeout, cancelRead)
	defer watchdog.Stop()

	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0, 64*1024), 512*1024)
	for scanner.Scan() {
		watchdog.Reset(sseIdleTimeout)
		line := strings.TrimSpace(scanner.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		payload := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if payload == "" || payload[0] != '{' {
			continue
		}
		var raw rawDetection
		if err := json.Unmarshal([]byte(payload), &raw); err == nil && raw.CommonName != "" {
			onDetection(raw.normalize())
		}
	}
	return scanner.Err()
}

func (c *Client) getJSON(ctx context.Context, endpoint string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/json")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("GET %s returned %d", endpoint, resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(dst)
}

type rawDetection struct {
	ID             int64           `json:"id"`
	Date           string          `json:"date"`
	Time           string          `json:"time"`
	Timestamp      string          `json:"timestamp"`
	CommonName     string          `json:"commonName"`
	ScientificName string          `json:"scientificName"`
	SpeciesCode    string          `json:"speciesCode"`
	Confidence     float64         `json:"confidence"`
	Source         json.RawMessage `json:"source"`
	Verified       string          `json:"verified"`
	Locked         bool            `json:"locked"`
	ClipName       string          `json:"clipName"`
}

func (r rawDetection) normalize() Detection {
	sourceName := "Backyard"
	if len(r.Source) > 0 {
		var obj struct {
			DisplayName string `json:"displayName"`
			ID          string `json:"id"`
		}
		if err := json.Unmarshal(r.Source, &obj); err == nil && (obj.DisplayName != "" || obj.ID != "") {
			if obj.DisplayName != "" {
				sourceName = obj.DisplayName
			} else {
				sourceName = obj.ID
			}
		} else {
			var str string
			if err := json.Unmarshal(r.Source, &str); err == nil && str != "" {
				sourceName = str
			}
		}
	}

	shortTime := r.Time
	if len(shortTime) >= 5 {
		shortTime = shortTime[:5]
	}

	audioURL := ""
	if r.ID > 0 {
		audioURL = fmt.Sprintf("/api/audio/%d", r.ID)
	}

	return Detection{
		ID:             r.ID,
		Date:           r.Date,
		Time:           shortTime,
		Timestamp:      r.Timestamp,
		CommonName:     r.CommonName,
		ScientificName: r.ScientificName,
		SpeciesCode:    r.SpeciesCode,
		Confidence:     toPercent(r.Confidence),
		Source:         sourceName,
		Verified:       r.Verified,
		Locked:         r.Locked,
		ClipName:       r.ClipName,
		AudioURL:       audioURL,
	}
}

func toPercent(v float64) int {
	if v <= 1.0 {
		v *= 100.0
	}
	return int(v + 0.5)
}

func titleWords(s string) string {
	parts := strings.Fields(s)
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		}
	}
	return strings.Join(parts, " ")
}
