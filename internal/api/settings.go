package api

import (
	"encoding/json"
	"net/http"
	"sort"
	"strings"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/media"
)

// UISettings are user-facing frame preferences persisted in data/settings.json.
type UISettings struct {
	SetupCompleted          bool          `json:"setup_completed"`
	Title                   string        `json:"title,omitempty"`
	BirdNETURL              string        `json:"birdnet_url,omitempty"`
	Go2RTCURL               string        `json:"go2rtc_url,omitempty"`
	WallPanelURL            string        `json:"wallpanel_url,omitempty"`
	Theme                   string        `json:"theme"`                        // "dark" | "paper"
	MediaStyle              media.Style   `json:"media_style"`                  // "photo" | "illustrated" | "paperbirb" | "classic"
	EnabledMedia            []media.Style `json:"enabled_media,omitempty"`      // global art library order & enabled packs
	DefaultMediaMode        string        `json:"default_media_mode,omitempty"` // "priority" | "rotate" | "random"
	DefaultMediaRotateHours int           `json:"default_media_rotate_hours,omitempty"`
	PropsMode               string        `json:"props_mode,omitempty"`     // "off" | "natural" | "fun"
	GalleryLayout           string        `json:"gallery_layout,omitempty"` // "centered" | "field_guide" | "yard_stats" | "random"
	ViewMode                string        `json:"view_mode,omitempty"`      // "single" | "cycle" | "random"
	RotateSec               int           `json:"rotate_sec"`               // Gallery slide interval in seconds
	NightMode               string        `json:"night_mode,omitempty"`     // "sun" | "custom" | "off"
	NightStart              int           `json:"night_start"`              // 0-23 local hour (default 21)
	NightEnd                int           `json:"night_end"`                // 0-23 local hour (default 6)
	SunsetOffsetMin         int           `json:"sunset_offset_min,omitempty"`
	SunriseOffsetMin        int           `json:"sunrise_offset_min,omitempty"`
	NightDimKind            string        `json:"night_dim_kind,omitempty"`
	NightWakeKind           string        `json:"night_wake_kind,omitempty"`
	NightDimNotBefore       string        `json:"night_dim_not_before,omitempty"`
	NightDimNotAfter        string        `json:"night_dim_not_after,omitempty"`
	NightWakeNotBefore      string        `json:"night_wake_not_before,omitempty"`
	NightWakeNotAfter       string        `json:"night_wake_not_after,omitempty"`
	CritterMode             string        `json:"critter_mode,omitempty"` // "hide" | "badge" | "show"
	HasAudio                *bool         `json:"has_audio,omitempty"`
	Chime                   bool          `json:"chime"` // Subtle audio chime on live arrival
	FrigateURL              string        `json:"frigate_url,omitempty"`
	FrigateCameras          string        `json:"frigate_cameras,omitempty"`
	IngestToken             string        `json:"ingest_token,omitempty"`
	AlertWebhookURL         string        `json:"alert_webhook_url,omitempty"`
	AlertOnLifeBird         bool          `json:"alert_on_life_bird"`
	AlertOnRare             bool          `json:"alert_on_rare"`
	IgnoredSpecies          []string      `json:"ignored_species,omitempty"`
}

func isIgnoredSpecies(ignored []string, commonName string) bool {
	if len(ignored) == 0 {
		return false
	}
	target := strings.ToLower(strings.TrimSpace(commonName))
	if target == "" {
		return false
	}
	for _, name := range ignored {
		if strings.ToLower(strings.TrimSpace(name)) == target {
			return true
		}
	}
	return false
}

func (s *Server) applyConnectionSettings() {
	if s.settings.BirdNETURL != "" {
		s.birdnet.SetURLs(s.settings.BirdNETURL, s.settings.Go2RTCURL)
	}
}

func (s *Server) normalizeSettings() {
	if strings.TrimSpace(s.settings.Title) == "" {
		s.settings.Title = s.cfg.Title
	}
	if strings.TrimSpace(s.settings.BirdNETURL) == "" {
		s.settings.BirdNETURL = s.cfg.BirdNETURL
	}
	s.settings.Theme = normalizeTheme(s.settings.Theme)
	s.settings.MediaStyle = media.NormalizeStyle(s.settings.MediaStyle)
	if len(s.settings.EnabledMedia) == 0 {
		s.settings.EnabledMedia = []media.Style{media.StylePaperBIRB, media.StyleClassic, media.StyleIllustrated, media.StylePhoto}
	} else {
		s.settings.EnabledMedia = media.NormalizeOrder(s.settings.EnabledMedia, s.settings.MediaStyle)
	}
	switch s.settings.DefaultMediaMode {
	case "priority", "rotate", "random":
	default:
		s.settings.DefaultMediaMode = "priority"
	}
	if s.settings.DefaultMediaRotateHours < 1 || s.settings.DefaultMediaRotateHours > 24 {
		s.settings.DefaultMediaRotateHours = 4
	}
	if s.settings.RotateSec < 5 || s.settings.RotateSec > 3600 {
		s.settings.RotateSec = 30
	}
	switch s.settings.NightMode {
	case "off", "sun", "custom":
	default:
		if s.settings.NightStart == s.settings.NightEnd {
			s.settings.NightMode = "off"
		} else {
			s.settings.NightMode = "sun"
		}
	}
	if s.settings.NightStart < 0 || s.settings.NightStart > 23 {
		s.settings.NightStart = 21
	}
	if s.settings.NightEnd < 0 || s.settings.NightEnd > 23 {
		s.settings.NightEnd = 6
	}
	if s.settings.SunsetOffsetMin < -180 || s.settings.SunsetOffsetMin > 240 {
		s.settings.SunsetOffsetMin = 0
	}
	if s.settings.SunriseOffsetMin < -180 || s.settings.SunriseOffsetMin > 240 {
		s.settings.SunriseOffsetMin = 0
	}
	if s.settings.NightDimKind != "sun" && s.settings.NightDimKind != "fixed" {
		s.settings.NightDimKind = ""
	}
	if s.settings.NightWakeKind != "sun" && s.settings.NightWakeKind != "fixed" {
		s.settings.NightWakeKind = ""
	}
	s.settings.NightDimNotBefore = normalizeHHMM(s.settings.NightDimNotBefore)
	s.settings.NightDimNotAfter = normalizeHHMM(s.settings.NightDimNotAfter)
	s.settings.NightWakeNotBefore = normalizeHHMM(s.settings.NightWakeNotBefore)
	s.settings.NightWakeNotAfter = normalizeHHMM(s.settings.NightWakeNotAfter)
	if s.settings.HasAudio == nil {
		t := true
		s.settings.HasAudio = &t
	}
	if !*s.settings.HasAudio {
		s.settings.Chime = false
	}
	switch s.settings.CritterMode {
	case "hide", "badge", "show":
	default:
		s.settings.CritterMode = "badge"
	}
	switch s.settings.PropsMode {
	case "off", "natural", "fun_only", "fun":
	default:
		s.settings.PropsMode = "fun"
	}
	switch s.settings.GalleryLayout {
	case "centered", "field_guide", "yard_stats", "random":
	default:
		s.settings.GalleryLayout = "centered"
	}
	switch s.settings.ViewMode {
	case "single", "cycle", "random":
	default:
		s.settings.ViewMode = "single"
	}
	if len(s.settings.IgnoredSpecies) > 0 {
		seen := make(map[string]bool, len(s.settings.IgnoredSpecies))
		clean := make([]string, 0, len(s.settings.IgnoredSpecies))
		for _, raw := range s.settings.IgnoredSpecies {
			name := strings.TrimSpace(raw)
			if name == "" {
				continue
			}
			low := strings.ToLower(name)
			if !seen[low] {
				seen[low] = true
				clean = append(clean, name)
			}
		}
		sort.Slice(clean, func(i, j int) bool {
			return strings.ToLower(clean[i]) < strings.ToLower(clean[j])
		})
		s.settings.IgnoredSpecies = clean
	}
}

// StartBackground launches the BirdNET-Go SSE listener and optional WallPanel night-dimming loop.

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.mu.RLock()
		st := s.settings
		s.mu.RUnlock()
		if !s.auth.IsAdminRequest(r) {
			st = redactSettingsForPublic(st)
		}
		writeJSON(w, http.StatusOK, st)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireSameOriginWrite(w, r) {
		return
	}
	if !s.requireAdmin(w, r) {
		return
	}
	var next UISettings
	if err := decodeJSON(w, r, &next); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	wasSetupCompleted := s.settings.SetupCompleted
	hadExplicitEnabledMedia := len(next.EnabledMedia) > 0
	urlChanged := strings.TrimRight(strings.TrimSpace(next.BirdNETURL), "/") != s.settings.BirdNETURL
	// Never clobber secrets if a client posts back a redacted placeholder.
	if next.AlertWebhookURL == "configured" {
		next.AlertWebhookURL = s.settings.AlertWebhookURL
	}
	if next.IngestToken == "configured" {
		next.IngestToken = s.settings.IngestToken
	}
	next.WallPanelURL = ""
	s.settings = next
	s.normalizeSettings()
	s.applyConnectionSettings()
	saved := s.settings
	if urlChanged {
		s.location = birdnet.Location{}
		s.lifeListCount = make(map[string]int)
		s.lifeListReady = false
	}
	// Keep default frame synced when server settings are saved via SetupWizard or API
	def := s.frames["default"]
	def.Theme = saved.Theme
	if !hadExplicitEnabledMedia && !wasSetupCompleted && saved.MediaStyle != "" {
		ordered := []media.Style{saved.MediaStyle}
		for _, st := range saved.EnabledMedia {
			if st != saved.MediaStyle {
				ordered = append(ordered, st)
			}
		}
		def.MediaPriority = ordered
		def.MediaStyle = saved.MediaStyle
		s.settings.EnabledMedia = ordered
		saved = s.settings
	} else if len(saved.EnabledMedia) > 0 {
		def.MediaPriority = append([]media.Style(nil), saved.EnabledMedia...)
		def.MediaStyle = def.MediaPriority[0]
	}
	if saved.DefaultMediaMode != "" {
		def.MediaMode = saved.DefaultMediaMode
	}
	if saved.DefaultMediaRotateHours >= 1 && saved.DefaultMediaRotateHours <= 24 {
		def.MediaRotateHours = saved.DefaultMediaRotateHours
	}
	def.RotateSec = saved.RotateSec
	def.PropsMode = saved.PropsMode
	def.NightMode = saved.NightMode
	def.NightStart = saved.NightStart
	def.NightEnd = saved.NightEnd
	def.SunsetOffsetMin = saved.SunsetOffsetMin
	def.SunriseOffsetMin = saved.SunriseOffsetMin
	def.NightDimKind = saved.NightDimKind
	def.NightWakeKind = saved.NightWakeKind
	def.NightDimNotBefore = saved.NightDimNotBefore
	def.NightDimNotAfter = saved.NightDimNotAfter
	def.NightWakeNotBefore = saved.NightWakeNotBefore
	def.NightWakeNotAfter = saved.NightWakeNotAfter
	def.CritterMode = saved.CritterMode
	if saved.HasAudio != nil {
		ha := *saved.HasAudio
		def.HasAudio = &ha
	}
	def.Chime = saved.Chime
	def.WallPanelURL = ""
	s.frames["default"] = normalizeFrame(def)
	s.saveFrameFile(s.frames["default"])
	delete(s.lastNightMode, "default")
	var effFrames []FrameProfile
	for _, fp := range s.frames {
		effFrames = append(effFrames, s.resolveEffectiveFrameLocked(fp))
	}
	var saveErr error
	if raw, err := json.MarshalIndent(saved, "", "  "); err == nil {
		saveErr = atomicWriteFile(s.settingsPath, raw)
	}
	s.mu.Unlock()

	if saveErr != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to persist settings: " + saveErr.Error()})
		return
	}
	secretKeys := s.widgets.SecretConfigKeys()
	s.broadcast("settings", redactSettingsForPublic(saved))
	for _, eff := range effFrames {
		s.broadcastTo(eff.ID, "frame_updated", redactFrameForPublic(eff, secretKeys))
	}
	writeJSON(w, http.StatusOK, saved)
}
