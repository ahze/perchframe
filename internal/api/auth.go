package api

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/ahze/perchframe/internal/auth"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/widgets"
)

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) bool {
	if s.auth.IsAdminRequest(r) {
		return true
	}
	msg := "Admin passcode required"
	if s.auth.Corrupt() {
		msg = auth.ErrCorruptAuth.Error()
	}
	writeJSON(w, http.StatusUnauthorized, map[string]any{
		"error":         msg,
		"auth_required": true,
		"auth_corrupt":  s.auth.Corrupt(),
	})
	return false
}

func (s *Server) handleAuthUnlock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireSameOriginWrite(w, r) {
		return
	}
	var body struct {
		PIN string `json:"pin"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if err := s.auth.Verify(body.PIN); err != nil {
		code := http.StatusUnauthorized
		if errors.Is(err, auth.ErrRateLimited) {
			code = http.StatusTooManyRequests
		}
		writeJSON(w, code, map[string]string{"error": err.Error()})
		return
	}
	s.auth.IssueCookieForRequest(w, r)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"admin_unlocked": true,
	})
}

func (s *Server) handleAuthLock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireSameOriginWrite(w, r) {
		return
	}
	s.auth.ClearCookieForRequest(w, r)
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) handleAuthPIN(w http.ResponseWriter, r *http.Request) {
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
	if s.auth.EnvManaged() {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Admin passcode is managed by environment variable"})
		return
	}
	var body struct {
		PIN string `json:"pin"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	pin := strings.TrimSpace(body.PIN)
	if pin != "" {
		if len(pin) < 4 {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "PIN must be at least 4 digits"})
			return
		}
		for i := 0; i < len(pin); i++ {
			if pin[i] < '0' || pin[i] > '9' {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "PIN must contain numbers only (0–9)"})
				return
			}
		}
	}
	if err := s.auth.SetPIN(pin); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	if pin != "" {
		s.auth.IssueCookieForRequest(w, r)
	} else {
		s.auth.ClearCookieForRequest(w, r)
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":             true,
		"has_pin":        s.auth.Enabled(),
		"admin_unlocked": true,
	})
}

func (s *Server) handleWallPanelControl(w http.ResponseWriter, r *http.Request) {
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
	var body struct {
		FrameID string `json:"frame_id"`
		Action  string `json:"action"` // "brightness" | "screen_off" | "wake" | "volume" | "reload"
		Value   int    `json:"value"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	switch body.Action {
	case "brightness", "screen_off", "wake", "volume", "reload":
	default:
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown action"})
		return
	}

	fp := s.getFrame(body.FrameID)
	// Always broadcast over SSE so frames running the PerchFrame Android Kiosk App receive commands directly.
	s.broadcastTo(fp.ID, "frame_command", map[string]any{
		"action": body.Action,
		"value":  body.Value,
	})

	if fp.WallPanelURL != "" {
		wp := wallpanel.NewClient(fp.WallPanelURL)
		var err error
		switch body.Action {
		case "brightness":
			err = wp.SetBrightness(r.Context(), body.Value)
		case "screen_off":
			err = wp.ScreenOff(r.Context())
		case "wake":
			err = wp.Wake(r.Context())
		case "volume":
			err = wp.SetVolume(r.Context(), body.Value)
		case "reload":
			err = wp.Reload(r.Context())
		default:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "unknown action"})
			return
		}
		if err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "action": body.Action, "value": body.Value})
}

func redactKioskURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil {
		return s
	}
	q := u.Query()
	if q.Has("password") {
		q.Set("password", "••••")
		u.RawQuery = q.Encode()
		return u.String()
	}
	return s
}

func redactSettingsForPublic(st UISettings) UISettings {
	if st.IngestToken != "" {
		st.IngestToken = "configured"
	}
	if st.AlertWebhookURL != "" {
		st.AlertWebhookURL = "configured"
	}
	st.WallPanelURL = redactKioskURL(st.WallPanelURL)
	return st
}

func restoreKioskURLPassword(existingRaw, incomingRaw string) string {
	inc := strings.TrimSpace(incomingRaw)
	if inc == "" {
		return ""
	}
	incU, err := url.Parse(inc)
	if err != nil {
		return inc
	}
	incQ := incU.Query()
	if incQ.Get("password") != "••••" {
		return inc
	}
	exU, err := url.Parse(strings.TrimSpace(existingRaw))
	if err != nil {
		return inc
	}
	if exPass := exU.Query().Get("password"); exPass != "" && exPass != "••••" {
		incQ.Set("password", exPass)
		incU.RawQuery = incQ.Encode()
		return incU.String()
	}
	return inc
}

func restoreTilesSecrets(existing, incoming []widgets.Tile, secretKeys map[string]map[string]bool) []widgets.Tile {
	if len(incoming) == 0 || len(existing) == 0 || len(secretKeys) == 0 {
		return incoming
	}
	exByID := make(map[string]widgets.Tile, len(existing))
	for _, et := range existing {
		if et.ID != "" {
			exByID[et.ID] = et
		}
	}
	out := make([]widgets.Tile, len(incoming))
	for i, t := range incoming {
		secrets := secretKeys[t.Type]
		if len(secrets) > 0 {
			if et, ok := exByID[t.ID]; ok && et.Type == t.Type && len(et.Config) > 0 {
				var merged map[string]any
				for k := range secrets {
					incVal, hasInc := t.Config[k]
					incStr, _ := incVal.(string)
					if (!hasInc || incStr == "" || incStr == "••••" || incStr == "configured") && et.Config[k] != nil {
						if merged == nil {
							merged = make(map[string]any, len(t.Config)+len(secrets))
							for ck, cv := range t.Config {
								merged[ck] = cv
							}
						}
						merged[k] = et.Config[k]
					}
				}
				if merged != nil {
					t.Config = merged
				}
			}
		}
		out[i] = t
	}
	return out
}

func restoreLayoutSecrets(existing, incoming *widgets.FrameLayout, secretKeys map[string]map[string]bool) *widgets.FrameLayout {
	if existing == nil || incoming == nil || len(secretKeys) == 0 {
		return incoming
	}
	lc := *incoming
	lc.Tiles = restoreTilesSecrets(existing.Tiles, lc.Tiles, secretKeys)
	if len(lc.Slides) > 0 && len(existing.Slides) > 0 {
		exSlides := make(map[string]widgets.Slide, len(existing.Slides))
		for _, es := range existing.Slides {
			if es.ID != "" {
				exSlides[es.ID] = es
			}
		}
		slides := make([]widgets.Slide, len(lc.Slides))
		for i, sl := range lc.Slides {
			if es, ok := exSlides[sl.ID]; ok {
				sl.Tiles = restoreTilesSecrets(es.Tiles, sl.Tiles, secretKeys)
			}
			slides[i] = sl
		}
		lc.Slides = slides
	}
	return &lc
}

func redactTilesForPublic(in []widgets.Tile, secretKeys map[string]map[string]bool) []widgets.Tile {
	if len(in) == 0 {
		return in
	}
	out := make([]widgets.Tile, len(in))
	for i, t := range in {
		if len(t.Config) > 0 {
			secrets := secretKeys[t.Type]
			if len(secrets) > 0 {
				cleanCfg := make(map[string]any, len(t.Config))
				for k, v := range t.Config {
					if secrets[k] {
						continue
					}
					cleanCfg[k] = v
				}
				t.Config = cleanCfg
			}
		}
		out[i] = t
	}
	return out
}

func redactFrameForPublic(f FrameProfile, secretKeys map[string]map[string]bool) FrameProfile {
	f.WallPanelURL = redactKioskURL(f.WallPanelURL)
	if f.Layout != nil && len(secretKeys) > 0 {
		lc := *f.Layout
		lc.Tiles = redactTilesForPublic(lc.Tiles, secretKeys)
		if len(lc.Slides) > 0 {
			slides := make([]widgets.Slide, len(lc.Slides))
			for i, sl := range lc.Slides {
				sl.Tiles = redactTilesForPublic(sl.Tiles, secretKeys)
				slides[i] = sl
			}
			lc.Slides = slides
		}
		f.Layout = &lc
	}
	return f
}

func redactFramesForPublic(frames []FrameProfile, secretKeys map[string]map[string]bool) []FrameProfile {
	out := make([]FrameProfile, len(frames))
	for i, f := range frames {
		out[i] = redactFrameForPublic(f, secretKeys)
	}
	return out
}
