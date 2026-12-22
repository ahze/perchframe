package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/store"
)

// UISettings are user-facing frame preferences persisted in data/settings.json.
type UISettings struct {
	Schema                  int           `json:"schema,omitempty"`
	SetupCompleted          bool          `json:"setup_completed"`
	Title                   string        `json:"title,omitempty"`
	Timezone                string        `json:"timezone,omitempty"`
	TempUnit                string        `json:"temp_unit,omitempty"`      // "" ("F") | "F" | "C"
	TimeFormat              string        `json:"time_format,omitempty"`    // "" ("12h") | "12h" | "24h"
	DateFormat              string        `json:"date_format,omitempty"`    // "" ("mdy") | "mdy" | "dmy" | "iso"
	MinConfidence           int           `json:"min_confidence,omitempty"` // 0 (off) or 40..95 display floor
	BirdNETURL              string        `json:"birdnet_url,omitempty"`
	Go2RTCURL               string        `json:"go2rtc_url,omitempty"`
	WallPanelURL            string        `json:"wallpanel_url,omitempty"`
	Theme                   string        `json:"theme"`
	MediaStyle              media.Style   `json:"media_style"`
	EnabledMedia            []media.Style `json:"enabled_media,omitempty"`
	DefaultMediaMode        string        `json:"default_media_mode,omitempty"` // "priority" | "rotate" | "random"
	DefaultMediaRotateHours int           `json:"default_media_rotate_hours,omitempty"`
	PropsMode               string        `json:"props_mode,omitempty"`     // "off" | "natural" | "fun"
	GalleryLayout           string        `json:"gallery_layout,omitempty"` // "centered" | "field_guide" | "yard_stats" | "random"
	ViewMode                string        `json:"view_mode,omitempty"`      // "single" | "cycle" | "random"
	RotateSec               int           `json:"rotate_sec"`
	NightMode               string        `json:"night_mode,omitempty"` // "sun" | "custom" | "off"
	NightStart              int           `json:"night_start"`
	NightEnd                int           `json:"night_end"`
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
	Chime                   bool          `json:"chime"`
	FrigateURL              string        `json:"frigate_url,omitempty"`
	FrigateCameras          string        `json:"frigate_cameras,omitempty"`
	IngestToken             string        `json:"ingest_token,omitempty"`
	AlertWebhookURL         string        `json:"alert_webhook_url,omitempty"`
	AlertOnLifeBird         bool          `json:"alert_on_life_bird"`
	AlertOnRare             bool          `json:"alert_on_rare"`
	IgnoredSpecies          []string      `json:"ignored_species,omitempty"`
}

func isSafeFutureEnum(raw string) bool {
	s := strings.TrimSpace(raw)
	if len(s) == 0 || len(s) > 48 {
		return false
	}
	for _, r := range s {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' || r == '-' || r == ':') {
			return false
		}
	}
	return true
}

func normalizeTempUnit(raw string) string {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "C":
		return "C"
	case "F":
		return "F"
	default:
		return ""
	}
}

func normalizeTimezone(raw string) string {
	tz := strings.TrimSpace(raw)
	if tz == "" || strings.EqualFold(tz, "Local") {
		return ""
	}
	if _, err := time.LoadLocation(tz); err != nil {
		return ""
	}
	return tz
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
	s.settings.Timezone = normalizeTimezone(s.settings.Timezone)
	tzCopy := s.settings.Timezone
	s.settingsTZ.Store(&tzCopy)
	s.settings.TempUnit = normalizeTempUnit(s.settings.TempUnit)
	if s.settings.MinConfidence != 0 {
		if s.settings.MinConfidence < 40 {
			s.settings.MinConfidence = 40
		} else if s.settings.MinConfidence > 95 {
			s.settings.MinConfidence = 95
		}
	}
	if strings.TrimSpace(s.settings.Theme) == "" || !isSafeFutureEnum(s.settings.Theme) {
		s.settings.Theme = "dark"
	} else {
		s.settings.Theme = strings.ToLower(strings.TrimSpace(s.settings.Theme))
	}
	if strings.TrimSpace(string(s.settings.MediaStyle)) == "" || !isSafeFutureEnum(string(s.settings.MediaStyle)) {
		s.settings.MediaStyle = media.StylePaperBIRB
	} else if strings.EqualFold(string(s.settings.MediaStyle), "paperplume") {
		s.settings.MediaStyle = media.StylePaperBIRB
	} else {
		s.settings.MediaStyle = media.Style(strings.ToLower(strings.TrimSpace(string(s.settings.MediaStyle))))
	}
	if len(s.settings.EnabledMedia) == 0 {
		s.settings.EnabledMedia = []media.Style{media.StylePaperBIRB, media.StyleClassic, media.StyleIllustrated, media.StylePhoto}
	} else {
		cleanOrder := make([]media.Style, 0, len(s.settings.EnabledMedia))
		seen := make(map[media.Style]bool, len(s.settings.EnabledMedia))
		for _, st := range s.settings.EnabledMedia {
			rawSt := strings.ToLower(strings.TrimSpace(string(st)))
			if rawSt == "paperplume" {
				rawSt = string(media.StylePaperBIRB)
			}
			if rawSt == "" || !isSafeFutureEnum(rawSt) {
				continue
			}
			ms := media.Style(rawSt)
			if !seen[ms] {
				seen[ms] = true
				cleanOrder = append(cleanOrder, ms)
			}
		}
		if len(cleanOrder) == 0 {
			cleanOrder = []media.Style{media.StylePaperBIRB, media.StyleClassic, media.StyleIllustrated, media.StylePhoto}
		}
		s.settings.EnabledMedia = cleanOrder
	}
	switch s.settings.DefaultMediaMode {
	case "priority", "rotate", "random":
	default:
		if !isSafeFutureEnum(s.settings.DefaultMediaMode) {
			s.settings.DefaultMediaMode = "priority"
		}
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
		if !isSafeFutureEnum(s.settings.CritterMode) {
			s.settings.CritterMode = "badge"
		}
	}
	switch s.settings.PropsMode {
	case "off", "natural", "fun_only", "fun":
	default:
		if !isSafeFutureEnum(s.settings.PropsMode) {
			s.settings.PropsMode = "fun"
		}
	}
	switch s.settings.GalleryLayout {
	case "centered", "field_guide", "yard_stats", "random":
	default:
		if !isSafeFutureEnum(s.settings.GalleryLayout) {
			s.settings.GalleryLayout = "centered"
		}
	}
	switch s.settings.ViewMode {
	case "single", "cycle", "random":
	default:
		if !isSafeFutureEnum(s.settings.ViewMode) {
			s.settings.ViewMode = "single"
		}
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

func effectiveSettingsForView(st UISettings) UISettings {
	out := cloneSettings(st)
	out.Theme = normalizeTheme(out.Theme)
	out.MediaStyle = media.NormalizeStyle(out.MediaStyle)
	if len(out.EnabledMedia) > 0 {
		out.EnabledMedia = media.NormalizeOrder(out.EnabledMedia, out.MediaStyle)
	}
	switch out.DefaultMediaMode {
	case "priority", "rotate", "random":
	default:
		out.DefaultMediaMode = "priority"
	}
	switch out.CritterMode {
	case "hide", "badge", "show":
	default:
		out.CritterMode = "badge"
	}
	switch out.PropsMode {
	case "off", "natural", "fun_only", "fun":
	default:
		out.PropsMode = "fun"
	}
	switch out.GalleryLayout {
	case "centered", "field_guide", "yard_stats", "random":
	default:
		out.GalleryLayout = "centered"
	}
	switch out.ViewMode {
	case "single", "cycle", "random":
	default:
		out.ViewMode = "single"
	}
	return out
}

func (s *Server) handleSettings(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.mu.RLock()
		st := effectiveSettingsForView(s.settings)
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

	s.mu.RLock()
	futureSchema := s.settingsFutureSchema
	next := cloneSettings(s.settings)
	s.mu.RUnlock()
	if futureSchema > store.CurrentSchema {
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": fmt.Sprintf("settings.json was saved by a newer PerchFrame release (schema %d); upgrade PerchFrame to edit safely", futureSchema),
		})
		return
	}

	incomingRaw, err := decodeJSONWithRaw(w, r, &next)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	_, hasExplicitEnabledMedia := incomingRaw["enabled_media"]
	if hasExplicitEnabledMedia && len(next.EnabledMedia) == 0 {
		hasExplicitEnabledMedia = false
	}

	s.mu.Lock()
	if s.settingsFutureSchema > store.CurrentSchema {
		s.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": fmt.Sprintf("settings.json was saved by a newer PerchFrame release (schema %d); upgrade PerchFrame to edit safely", s.settingsFutureSchema),
		})
		return
	}
	wasSetupCompleted := s.settings.SetupCompleted
	// Merge onto live s.settings under lock in case another field changed concurrently.
	merged := cloneSettings(s.settings)
	if rawPatch, merr := json.Marshal(incomingRaw); merr == nil && len(incomingRaw) > 0 {
		_ = json.Unmarshal(rawPatch, &merged)
		next = merged
	}
	s.settingsExtra = store.MergeExtra(s.settingsExtra, incomingRaw, knownSettingsKeys)

	if s.cfg.EnvBirdNET {
		next.BirdNETURL = s.cfg.BirdNETURL
	}
	if s.cfg.EnvGo2RTC {
		next.Go2RTCURL = s.cfg.Go2RTCURL
	}
	urlChanged := strings.TrimRight(strings.TrimSpace(next.BirdNETURL), "/") != s.settings.BirdNETURL
	if next.AlertWebhookURL == "configured" {
		next.AlertWebhookURL = s.settings.AlertWebhookURL
	}
	if next.IngestToken == "configured" {
		next.IngestToken = s.settings.IngestToken
	}
	next.WallPanelURL = ""
	s.settings = next
	s.settingsCorrupt = false
	s.normalizeSettings()
	s.applyConnectionSettings()
	saved := s.settings
	if urlChanged {
		s.location = birdnet.Location{}
		s.lifeListCount = make(map[string]int)
		s.lifeListReady = false
	}
	// Keep default frame synced when server settings are saved via SetupWizard or API
	if !s.corruptFrames["default"] && s.frameFutureSchema["default"] <= store.CurrentSchema {
		def := s.frames["default"]
		if _, ok := incomingRaw["theme"]; ok {
			def.Theme = saved.Theme
		}
		if !hasExplicitEnabledMedia && !wasSetupCompleted && saved.MediaStyle != "" {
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
		} else if hasExplicitEnabledMedia && len(saved.EnabledMedia) > 0 {
			def.MediaPriority = append([]media.Style(nil), saved.EnabledMedia...)
			def.MediaStyle = def.MediaPriority[0]
		}
		if _, ok := incomingRaw["default_media_mode"]; ok && saved.DefaultMediaMode != "" {
			def.MediaMode = saved.DefaultMediaMode
		}
		if _, ok := incomingRaw["default_media_rotate_hours"]; ok && saved.DefaultMediaRotateHours >= 1 && saved.DefaultMediaRotateHours <= 24 {
			def.MediaRotateHours = saved.DefaultMediaRotateHours
		}
		if _, ok := incomingRaw["rotate_sec"]; ok {
			def.RotateSec = saved.RotateSec
		}
		if _, ok := incomingRaw["props_mode"]; ok {
			def.PropsMode = saved.PropsMode
		}
		if _, ok := incomingRaw["night_mode"]; ok {
			def.NightMode = saved.NightMode
		}
		if _, ok := incomingRaw["night_start"]; ok {
			def.NightStart = saved.NightStart
		}
		if _, ok := incomingRaw["night_end"]; ok {
			def.NightEnd = saved.NightEnd
		}
		if _, ok := incomingRaw["sunset_offset_min"]; ok {
			def.SunsetOffsetMin = saved.SunsetOffsetMin
		}
		if _, ok := incomingRaw["sunrise_offset_min"]; ok {
			def.SunriseOffsetMin = saved.SunriseOffsetMin
		}
		if _, ok := incomingRaw["night_dim_kind"]; ok {
			def.NightDimKind = saved.NightDimKind
		}
		if _, ok := incomingRaw["night_wake_kind"]; ok {
			def.NightWakeKind = saved.NightWakeKind
		}
		if _, ok := incomingRaw["night_dim_not_before"]; ok {
			def.NightDimNotBefore = saved.NightDimNotBefore
		}
		if _, ok := incomingRaw["night_dim_not_after"]; ok {
			def.NightDimNotAfter = saved.NightDimNotAfter
		}
		if _, ok := incomingRaw["night_wake_not_before"]; ok {
			def.NightWakeNotBefore = saved.NightWakeNotBefore
		}
		if _, ok := incomingRaw["night_wake_not_after"]; ok {
			def.NightWakeNotAfter = saved.NightWakeNotAfter
		}
		if _, ok := incomingRaw["critter_mode"]; ok {
			def.CritterMode = saved.CritterMode
		}
		if _, ok := incomingRaw["has_audio"]; ok && saved.HasAudio != nil {
			ha := *saved.HasAudio
			def.HasAudio = &ha
		}
		if _, ok := incomingRaw["chime"]; ok {
			def.Chime = saved.Chime
		}
		def.WallPanelURL = ""
		s.frames["default"] = normalizeFrame(def)
		_ = s.saveFrameFileLocked(s.frames["default"])
		delete(s.lastNightMode, "default")
	}
	var effFrames []FrameProfile
	for _, fp := range s.frames {
		effFrames = append(effFrames, s.resolveEffectiveFrameLocked(fp))
	}
	saveErr := s.saveSettingsFileLocked()
	effSaved := effectiveSettingsForView(saved)
	s.mu.Unlock()

	if saveErr != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to persist settings: " + saveErr.Error()})
		return
	}
	secretKeys := s.widgets.SecretConfigKeys()
	s.broadcast("settings", redactSettingsForPublic(effSaved))
	for _, eff := range effFrames {
		s.broadcastTo(eff.ID, "frame_updated", redactFrameForPublic(eff, secretKeys))
	}
	writeJSON(w, http.StatusOK, effSaved)
}
