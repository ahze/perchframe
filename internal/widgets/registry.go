package widgets

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

var validWidgetID = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]{1,47}$`)
var tplVarRe = regexp.MustCompile(`\{\{\s*([a-zA-Z0-9_.-]+)\s*\}\}`)

// BuiltinManifests returns the Core 9 built-in PerchFrame widget plugins.
func BuiltinManifests() []Manifest {
	return []Manifest{
		{
			ID:               "bird_hero",
			Name:             "Bird Hero",
			Author:           "PerchFrame",
			Version:          "1.0.0",
			Description:      "Bird artwork with name, scientific name & auto-unique slot",
			Builtin:          true,
			HasHeader:        false,
			DefaultFrameless: true,
			DefaultSize:      SizeSpec{W: 6, H: 6},
			MinSize:          SizeSpec{W: 2, H: 3},
			ConfigFields: []ConfigField{
				{Key: "slot", Label: "Bird Slot", Type: "select", Options: []string{"auto", "1", "2", "3", "4", "5", "6"}, Default: "auto"},
				{Key: "show_name", Label: "Show Name", Type: "bool", Default: true},
				{Key: "show_sci", Label: "Show Scientific Name", Type: "bool", Default: true},
				{Key: "show_badge", Label: "Show Match & Time", Type: "bool", Default: true},
			},
		},
		{
			ID:               "bird_strip",
			Name:             "Recent Birds Strip",
			Author:           "PerchFrame",
			Version:          "1.0.0",
			Description:      "Compact strip of the last 3-6 unique species seen today",
			Builtin:          true,
			HasHeader:        true,
			DefaultFrameless: false,
			DefaultSize:      SizeSpec{W: 12, H: 3},
			MinSize:          SizeSpec{W: 4, H: 2},
			ConfigFields: []ConfigField{
				{Key: "start_at", Label: "Start At Bird", Type: "select", Options: []string{"auto", "1", "2", "3", "4", "5", "6"}, Default: "auto"},
				{Key: "count", Label: "Bird Count", Type: "select", Options: []string{"3", "4", "5", "6"}, Default: "4"},
				{Key: "show_time", Label: "Show Time", Type: "bool", Default: true},
			},
		},
		{
			ID:          "clock",
			Name:        "Clock & Date",
			Author:      "PerchFrame",
			Version:     "1.0.0",
			Description: "Local time and formatted date",
			Builtin:     true,
			HasHeader:   true,
			DefaultSize: SizeSpec{W: 3, H: 2},
			MinSize:     SizeSpec{W: 2, H: 1},
			ConfigFields: []ConfigField{
				{Key: "hour24", Label: "24-Hour Clock", Type: "bool", Default: false},
				{Key: "show_date", Label: "Show Date", Type: "bool", Default: true},
			},
		},
		{
			ID:          "weather",
			Name:        "Local Weather",
			Author:      "PerchFrame",
			Version:     "1.0.0",
			Description: "Current temperature, condition, and sunrise/sunset",
			Builtin:     true,
			HasHeader:   true,
			DefaultSize: SizeSpec{W: 3, H: 2},
			MinSize:     SizeSpec{W: 2, H: 1},
			ConfigFields: []ConfigField{
				{Key: "unit", Label: "Temperature Unit", Type: "select", Options: []string{"F", "C"}, Default: "F"},
				{Key: "show_sun", Label: "Show Sunrise/Sunset", Type: "bool", Default: true},
			},
		},
		{
			ID:          "field_guide",
			Name:        "Field Guide",
			Author:      "PerchFrame",
			Version:     "1.0.0",
			Description: "Habitat, diet, size, and curated bird note",
			Builtin:     true,
			HasHeader:   true,
			DefaultSize: SizeSpec{W: 6, H: 3},
			MinSize:     SizeSpec{W: 3, H: 2},
			ConfigFields: []ConfigField{
				{Key: "show_traits", Label: "Show Traits", Type: "bool", Default: true},
				{Key: "show_note", Label: "Show Curated Note", Type: "bool", Default: true},
			},
		},
		{
			ID:          "recent_log",
			Name:        "Last Seen Log",
			Author:      "PerchFrame",
			Version:     "1.0.0",
			Description: "Timestamped list of recent backyard sightings",
			Builtin:     true,
			HasHeader:   true,
			DefaultSize: SizeSpec{W: 6, H: 3},
			MinSize:     SizeSpec{W: 3, H: 2},
			ConfigFields: []ConfigField{
				{Key: "limit", Label: "Max Rows", Type: "select", Options: []string{"3", "5", "8", "10"}, Default: "5"},
				{Key: "show_time", Label: "Show Time", Type: "bool", Default: true},
			},
		},
		{
			ID:          "hourly_chart",
			Name:        "Hourly Activity",
			Author:      "PerchFrame",
			Version:     "1.0.0",
			Description: "Today's hourly call activity bar chart",
			Builtin:     true,
			HasHeader:   true,
			DefaultSize: SizeSpec{W: 6, H: 2},
			MinSize:     SizeSpec{W: 3, H: 1},
			ConfigFields: []ConfigField{
				{Key: "show_labels", Label: "Show Hour Labels", Type: "bool", Default: false},
			},
		},
		{
			ID:          "yard_tally",
			Name:        "Yard Tally",
			Author:      "PerchFrame",
			Version:     "1.0.0",
			Description: "Today's species and total call count",
			Builtin:     true,
			HasHeader:   false,
			DefaultSize: SizeSpec{W: 6, H: 1},
			MinSize:     SizeSpec{W: 3, H: 1},
			ConfigFields: []ConfigField{
				{Key: "show_brand", Label: "Show Brand Stamp", Type: "bool", Default: true},
			},
		},
		{
			ID:          "yard_title",
			Name:        "Yard Header",
			Author:      "PerchFrame",
			Version:     "1.0.0",
			Description: "Yard title and live source status indicator",
			Builtin:     true,
			HasHeader:   false,
			DefaultSize: SizeSpec{W: 6, H: 1},
			MinSize:     SizeSpec{W: 3, H: 1},
			ConfigFields: []ConfigField{
				{Key: "show_status", Label: "Show Source Status", Type: "bool", Default: true},
			},
		},
	}
}

type cachedSource struct {
	data   map[string]any
	failed bool
	at     time.Time
}

const (
	maxSourceCacheEntries = 256
	negativeCacheTTL      = 30 * time.Second
	sourceFetchTimeout    = 2500 * time.Millisecond
)

// Store manages built-in and user-installed widget.json plugins under <dataDir>/widgets/.
type Store struct {
	dir    string
	client *http.Client

	mu     sync.RWMutex
	custom map[string]Manifest
	cache  map[string]cachedSource
}

// NewStore creates a widget plugin store and loads any existing widget.json plugins from disk.
func NewStore(dataDir string) *Store {
	dir := filepath.Join(dataDir, "widgets")
	_ = os.MkdirAll(dir, 0o755)
	st := &Store{
		dir:    dir,
		client: &http.Client{Timeout: 5 * time.Second},
		custom: make(map[string]Manifest),
		cache:  make(map[string]cachedSource),
	}
	st.Reload()
	return st
}

// Reload rescans <dataDir>/widgets/*/widget.json.
func (s *Store) Reload() {
	entries, err := os.ReadDir(s.dir)
	if err != nil {
		return
	}
	loaded := make(map[string]Manifest)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.dir, e.Name(), "widget.json"))
		if err != nil {
			continue
		}
		m, err := ParseManifest(raw)
		if err != nil {
			continue
		}
		loaded[m.ID] = m
	}
	s.mu.Lock()
	s.custom = loaded
	s.mu.Unlock()
}

// ParseManifest validates and normalizes a raw widget.json document.
func ParseManifest(raw []byte) (Manifest, error) {
	if len(raw) > 64*1024 {
		return Manifest{}, errors.New("widget.json exceeds 64 KB limit")
	}
	var m Manifest
	if err := json.Unmarshal(raw, &m); err != nil {
		return Manifest{}, fmt.Errorf("invalid widget.json: %w", err)
	}
	m.ID = strings.ToLower(strings.TrimSpace(m.ID))
	if !validWidgetID.MatchString(m.ID) {
		return Manifest{}, errors.New("widget id must be 2-48 lowercase letters, digits, hyphens, or underscores")
	}
	for _, b := range BuiltinManifests() {
		if b.ID == m.ID {
			return Manifest{}, fmt.Errorf("widget id %q conflicts with a built-in widget", m.ID)
		}
	}
	m.Name = strings.TrimSpace(m.Name)
	if m.Name == "" {
		return Manifest{}, errors.New("widget name is required")
	}
	if m.Template == nil {
		return Manifest{}, errors.New("widget template is required")
	}
	m.Builtin = false
	if m.DefaultSize.W < 1 || m.DefaultSize.W > DefaultCols {
		m.DefaultSize.W = 4
	}
	if m.DefaultSize.H < 1 || m.DefaultSize.H > DefaultRows {
		m.DefaultSize.H = 2
	}
	if m.MinSize.W < 1 || m.MinSize.W > DefaultCols {
		m.MinSize.W = 2
	}
	if m.MinSize.H < 1 || m.MinSize.H > DefaultRows {
		m.MinSize.H = 1
	}
	if m.Template.Kicker != "" {
		m.HasHeader = true
	}
	return m, nil
}

// List returns all built-in and installed custom widget manifests.
func (s *Store) List() []Manifest {
	out := BuiltinManifests()
	s.mu.RLock()
	customs := make([]Manifest, 0, len(s.custom))
	for _, m := range s.custom {
		customs = append(customs, m)
	}
	s.mu.RUnlock()
	sort.Slice(customs, func(i, j int) bool { return customs[i].Name < customs[j].Name })
	return append(out, customs...)
}

// PublicList returns all manifests with Source.Headers stripped so hardcoded tokens never leak to clients.
func (s *Store) PublicList() []Manifest {
	list := s.List()
	for i := range list {
		if list[i].Source != nil && len(list[i].Source.Headers) > 0 {
			srcCopy := *list[i].Source
			srcCopy.Headers = nil
			list[i].Source = &srcCopy
		}
	}
	return list
}

// SecretConfigKeys returns widgetType -> set of secret config field keys for redaction.
func (s *Store) SecretConfigKeys() map[string]map[string]bool {
	out := make(map[string]map[string]bool)
	for _, m := range s.List() {
		for _, f := range m.ConfigFields {
			if strings.EqualFold(f.Type, "secret") {
				if out[m.ID] == nil {
					out[m.ID] = make(map[string]bool)
				}
				out[m.ID][f.Key] = true
			}
		}
	}
	return out
}

// GetCustom returns an installed custom manifest by ID.
func (s *Store) GetCustom(id string) (Manifest, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	m, ok := s.custom[strings.ToLower(strings.TrimSpace(id))]
	return m, ok
}

// InstallFromURL downloads a widget.json from a GitHub repo URL or direct raw HTTP(S) URL and saves it.
func (s *Store) InstallFromURL(ctx context.Context, rawURL string) (Manifest, error) {
	candidates, err := resolveWidgetURLs(rawURL)
	if err != nil {
		return Manifest{}, err
	}
	var lastErr error
	for _, cand := range candidates {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, cand, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "PerchFrame/1.0")
		resp, err := s.client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 65*1024))
		resp.Body.Close()
		if readErr != nil || resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("fetch %s returned status %d", cand, resp.StatusCode)
			continue
		}
		m, perr := ParseManifest(body)
		if perr != nil {
			lastErr = perr
			continue
		}
		targetDir := filepath.Join(s.dir, m.ID)
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			return Manifest{}, err
		}
		norm, _ := json.MarshalIndent(m, "", "  ")
		tmp := filepath.Join(targetDir, "widget.json.tmp")
		if err := os.WriteFile(tmp, norm, 0o644); err != nil {
			return Manifest{}, err
		}
		if err := os.Rename(tmp, filepath.Join(targetDir, "widget.json")); err != nil {
			return Manifest{}, err
		}
		s.mu.Lock()
		s.custom[m.ID] = m
		s.mu.Unlock()
		return m, nil
	}
	if lastErr == nil {
		lastErr = errors.New("unable to fetch widget.json")
	}
	return Manifest{}, lastErr
}

// Remove deletes an installed custom widget by ID.
func (s *Store) Remove(id string) error {
	id = strings.ToLower(strings.TrimSpace(id))
	if !validWidgetID.MatchString(id) {
		return errors.New("invalid widget id")
	}
	s.mu.Lock()
	_, ok := s.custom[id]
	delete(s.custom, id)
	s.mu.Unlock()
	if !ok {
		return os.ErrNotExist
	}
	return os.RemoveAll(filepath.Join(s.dir, id))
}

func resolveWidgetURLs(raw string) ([]string, error) {
	trimmed := strings.TrimSpace(raw)
	u, err := url.Parse(trimmed)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("must be a valid http:// or https:// URL")
	}
	if strings.EqualFold(u.Host, "github.com") {
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) >= 5 && parts[2] == "blob" {
			owner, repo, branch := parts[0], strings.TrimSuffix(parts[1], ".git"), parts[3]
			filePath := strings.Join(parts[4:], "/")
			return []string{
				fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/%s/%s", owner, repo, branch, filePath),
			}, nil
		}
		if len(parts) >= 2 {
			owner, repo := parts[0], strings.TrimSuffix(parts[1], ".git")
			return []string{
				fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/main/widget.json", owner, repo),
				fmt.Sprintf("https://raw.githubusercontent.com/%s/%s/master/widget.json", owner, repo),
			}, nil
		}
	}
	return []string{trimmed}, nil
}

// EvalCustom evaluates a declarative widget.json plugin against PerchFrame built-ins and optional JSON source.
func (s *Store) EvalCustom(ctx context.Context, m Manifest, tileCfg map[string]any, builtins map[string]any) RenderedCustom {
	scope := make(map[string]any, len(builtins)+2)
	for k, v := range builtins {
		scope[k] = v
	}
	cfgMap := make(map[string]any)
	for _, f := range m.ConfigFields {
		if f.Default != nil {
			cfgMap[f.Key] = f.Default
		}
	}
	for k, v := range tileCfg {
		cfgMap[k] = v
	}
	scope["config"] = cfgMap

	if m.Source != nil && strings.TrimSpace(m.Source.URL) != "" {
		resolvedURL := interpolateURL(m.Source.URL, scope)
		if data := s.fetchJSONCached(ctx, resolvedURL, m.Source.Headers, scope, m.Source.RefreshSec); data != nil {
			scope["data"] = data
		}
	}

	out := RenderedCustom{}
	if m.Template != nil {
		out.Kicker = interpolate(m.Template.Kicker, scope)
		out.Value = interpolate(m.Template.Value, scope)
		out.Subtitle = interpolate(m.Template.Subtitle, scope)
		for _, r := range m.Template.Rows {
			out.Rows = append(out.Rows, interpolate(r, scope))
		}
	}
	return out
}

func (s *Store) fetchJSONCached(ctx context.Context, targetURL string, headers map[string]string, scope map[string]any, refreshSec int) map[string]any {
	u, err := url.Parse(strings.TrimSpace(targetURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil
	}
	ttl := time.Duration(refreshSec) * time.Second
	if ttl < 15*time.Second {
		ttl = 60 * time.Second
	}
	s.mu.RLock()
	if ent, ok := s.cache[targetURL]; ok {
		age := time.Since(ent.at)
		if ent.failed && age < negativeCacheTTL {
			s.mu.RUnlock()
			return nil
		}
		if !ent.failed && age < ttl {
			s.mu.RUnlock()
			return ent.data
		}
	}
	s.mu.RUnlock()

	fetchCtx, cancel := context.WithTimeout(ctx, sourceFetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(fetchCtx, http.MethodGet, targetURL, nil)
	if err != nil {
		s.putCache(targetURL, cachedSource{failed: true, at: time.Now()})
		return nil
	}
	req.Header.Set("User-Agent", "PerchFrame/1.0")
	for hk, hv := range headers {
		req.Header.Set(hk, interpolate(hv, scope))
	}
	resp, err := s.client.Do(req)
	if err != nil {
		s.putCache(targetURL, cachedSource{failed: true, at: time.Now()})
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		s.putCache(targetURL, cachedSource{failed: true, at: time.Now()})
		return nil
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
	if err != nil {
		s.putCache(targetURL, cachedSource{failed: true, at: time.Now()})
		return nil
	}
	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil {
		s.putCache(targetURL, cachedSource{failed: true, at: time.Now()})
		return nil
	}
	s.putCache(targetURL, cachedSource{data: parsed, at: time.Now()})
	return parsed
}

func (s *Store) putCache(key string, ent cachedSource) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.cache) >= maxSourceCacheEntries {
		var oldestKey string
		var oldestAt time.Time
		for k, v := range s.cache {
			if oldestKey == "" || v.at.Before(oldestAt) {
				oldestKey = k
				oldestAt = v.at
			}
		}
		if oldestKey != "" {
			delete(s.cache, oldestKey)
		}
	}
	s.cache[key] = ent
}

func interpolateURL(tpl string, scope map[string]any) string {
	trimmed := strings.TrimSpace(tpl)
	if !strings.Contains(trimmed, "{{") {
		return trimmed
	}
	// If the entire URL is a single {{config.url}} variable, keep it unescaped.
	if loc := tplVarRe.FindStringIndex(trimmed); loc != nil && loc[0] == 0 && loc[1] == len(trimmed) {
		return interpolate(trimmed, scope)
	}
	return tplVarRe.ReplaceAllStringFunc(trimmed, func(match string) string {
		return url.QueryEscape(interpolate(match, scope))
	})
}

func interpolate(tpl string, scope map[string]any) string {
	if !strings.Contains(tpl, "{{") {
		return tpl
	}
	return tplVarRe.ReplaceAllStringFunc(tpl, func(match string) string {
		sub := tplVarRe.FindStringSubmatch(match)
		if len(sub) < 2 {
			return ""
		}
		val := lookupPath(scope, sub[1])
		if val == nil {
			return ""
		}
		switch v := val.(type) {
		case string:
			return v
		case float64:
			if v == float64(int64(v)) {
				return fmt.Sprintf("%d", int64(v))
			}
			return fmt.Sprintf("%.1f", v)
		default:
			return fmt.Sprint(v)
		}
	})
}

func lookupPath(scope map[string]any, path string) any {
	parts := strings.Split(path, ".")
	var cur any = scope
	for _, p := range parts {
		switch node := cur.(type) {
		case map[string]any:
			next, ok := node[p]
			if !ok {
				return nil
			}
			cur = next
		case []any:
			idx, err := strconv.Atoi(p)
			if err != nil || idx < 0 || idx >= len(node) {
				return nil
			}
			cur = node[idx]
		default:
			return nil
		}
	}
	return cur
}
