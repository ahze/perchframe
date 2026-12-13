package api

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/media"
)

// UISettings are user-facing frame preferences persisted in data/settings.json.
type UISettings struct {
	SetupCompleted  bool        `json:"setup_completed"`
	Title           string      `json:"title,omitempty"`
	BirdNETURL      string      `json:"birdnet_url,omitempty"`
	Go2RTCURL       string      `json:"go2rtc_url,omitempty"`
	WallPanelURL    string      `json:"wallpanel_url,omitempty"`
	Theme           string      `json:"theme"`                // "dark" | "paper"
	MediaStyle      media.Style `json:"media_style"`          // "photo" | "illustrated" | "paperbirb"
	RotateSec       int         `json:"rotate_sec"`           // Gallery slide interval in seconds
	NightMode       string      `json:"night_mode,omitempty"` // "sun" | "custom" | "off"
	NightStart      int         `json:"night_start"`          // 0-23 local hour (default 21)
	NightEnd        int         `json:"night_end"`            // 0-23 local hour (default 6)
	Chime           bool        `json:"chime"`                // Subtle audio chime on live arrival
	FrigateURL      string      `json:"frigate_url,omitempty"`
	FrigateCameras  string      `json:"frigate_cameras,omitempty"`
	IngestToken     string      `json:"ingest_token,omitempty"`
	AlertWebhookURL string      `json:"alert_webhook_url,omitempty"`
	AlertOnLifeBird bool        `json:"alert_on_life_bird"`
	AlertOnRare     bool        `json:"alert_on_rare"`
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
	if s.settings.Theme != "paper" {
		s.settings.Theme = "dark"
	}
	s.settings.MediaStyle = media.NormalizeStyle(s.settings.MediaStyle)
	if s.settings.RotateSec < 8 || s.settings.RotateSec > 120 {
		s.settings.RotateSec = 20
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
	urlChanged := strings.TrimRight(strings.TrimSpace(next.BirdNETURL), "/") != s.settings.BirdNETURL
	s.settings = next
	s.normalizeSettings()
	s.applyConnectionSettings()
	saved := s.settings
	if urlChanged {
		s.location = birdnet.Location{}
		s.lifeListCount = make(map[string]int)
		s.lifeListReady = false
	}
	// Keep default frame synced when server settings are saved via SetupWizard
	def := s.frames["default"]
	def.Theme = saved.Theme
	if def.MediaStyle != saved.MediaStyle {
		def.MediaStyle = saved.MediaStyle
		def.MediaPriority = nil
	}
	def.RotateSec = saved.RotateSec
	def.NightMode = saved.NightMode
	def.NightStart = saved.NightStart
	def.NightEnd = saved.NightEnd
	def.Chime = saved.Chime
	def.WallPanelURL = strings.TrimRight(strings.TrimSpace(saved.WallPanelURL), "/")
	s.frames["default"] = normalizeFrame(def)
	s.saveFrameFile(s.frames["default"])
	delete(s.lastNightMode, "default")
	var saveErr error
	if raw, err := json.MarshalIndent(saved, "", "  "); err == nil {
		saveErr = atomicWriteFile(s.settingsPath, raw)
	}
	s.mu.Unlock()

	if saveErr != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to persist settings: " + saveErr.Error()})
		return
	}
	s.broadcast("settings", saved)
	s.broadcastTo("default", "frame_updated", s.getFrame("default"))
	writeJSON(w, http.StatusOK, saved)
}
