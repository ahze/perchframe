package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
)

// FrameProfile holds per-device display settings for one physical frame or browser.
type FrameProfile struct {
	ID                string        `json:"id"`
	Name              string        `json:"name"`
	DefaultView       string        `json:"default_view"` // "gallery" | "shadowbox" | "journal" | "species"
	Theme             string        `json:"theme"`        // "dark" | "paper"
	MediaStyle        media.Style   `json:"media_style"`  // "photo" | "illustrated" | "paperbirb"
	MediaMode         string        `json:"media_mode"`   // "priority" | "rotate"
	MediaPriority     []media.Style `json:"media_priority"`
	MediaRotateHours  int           `json:"media_rotate_hours"`
	MediaRotateOffset int           `json:"media_rotate_offset"`
	PropsMode         string        `json:"props_mode"`   // "off" | "natural" | "fun"
	CritterMode       string        `json:"critter_mode"` // "hide" | "badge" | "show"
	RotateSec         int           `json:"rotate_sec"`
	NightMode         string        `json:"night_mode,omitempty"` // "sun" | "custom" | "off"
	NightStart        int           `json:"night_start"`
	NightEnd          int           `json:"night_end"`
	SunsetOffsetMin   int           `json:"sunset_offset_min,omitempty"`
	SunriseOffsetMin  int           `json:"sunrise_offset_min,omitempty"`
	Chime             bool          `json:"chime"`
	HasAudio          *bool         `json:"has_audio"`
	HideDock          bool          `json:"hide_dock"`
	LockFrame         bool          `json:"lock_frame,omitempty"`
	TVMat             bool          `json:"tv_mat"`
	UIScale           int           `json:"ui_scale,omitempty"` // 85 | 100 | 115 | 130
	WallPanelURL      string        `json:"wallpanel_url,omitempty"`
	Online            bool          `json:"online,omitempty"`
	NativeApp         bool          `json:"native_app,omitempty"`
	ActiveMediaStyle  media.Style   `json:"active_media_style,omitempty"`
	MediaRotateInMin  int           `json:"media_rotate_in_min,omitempty"`
}

type sseClient struct {
	ch        chan []byte
	frameID   string
	nativeApp bool
}

func sanitizeFrameID(raw string) string {
	id := media.Slug(raw)
	if id == "" || id == "unknown" {
		return "default"
	}
	return id
}

func (s *Server) defaultFrameProfile() FrameProfile {
	return FrameProfile{
		ID:           "default",
		Name:         "Default Frame",
		DefaultView:  "gallery",
		Theme:        s.settings.Theme,
		MediaStyle:   s.settings.MediaStyle,
		PropsMode:    "fun",
		RotateSec:    s.settings.RotateSec,
		NightMode:    s.settings.NightMode,
		NightStart:   s.settings.NightStart,
		NightEnd:     s.settings.NightEnd,
		Chime:        s.settings.Chime,
		HideDock:     false,
		WallPanelURL: s.settings.WallPanelURL,
	}
}

func normalizeFrame(f FrameProfile) FrameProfile {
	f.ID = sanitizeFrameID(f.ID)
	if strings.TrimSpace(f.Name) == "" {
		f.Name = strings.ToUpper(f.ID[:1]) + f.ID[1:]
	}
	switch f.DefaultView {
	case "gallery", "shadowbox", "journal", "species":
	default:
		f.DefaultView = "gallery"
	}
	if f.Theme != "paper" {
		f.Theme = "dark"
	}
	f.MediaStyle = media.NormalizeStyle(f.MediaStyle)
	if f.MediaMode != "rotate" {
		f.MediaMode = "priority"
	}
	if len(f.MediaPriority) == 0 {
		switch f.MediaStyle {
		case media.StylePaperBIRB:
			f.MediaPriority = []media.Style{media.StylePaperBIRB, media.StyleIllustrated, media.StylePhoto}
		case media.StyleIllustrated:
			f.MediaPriority = []media.Style{media.StyleIllustrated, media.StylePaperBIRB, media.StylePhoto}
		default:
			f.MediaPriority = []media.Style{media.StylePhoto, media.StylePaperBIRB, media.StyleIllustrated}
		}
	} else {
		f.MediaPriority = media.NormalizeOrder(f.MediaPriority, f.MediaStyle)
	}
	f.MediaStyle = f.MediaPriority[0]
	if f.MediaRotateHours < 1 || f.MediaRotateHours > 24 {
		f.MediaRotateHours = 4
	}
	if f.MediaRotateOffset < 0 {
		f.MediaRotateOffset = 0
	}
	switch f.PropsMode {
	case "off", "natural", "fun_only", "fun":
	default:
		f.PropsMode = "fun"
	}
	switch f.CritterMode {
	case "hide", "badge", "show":
	default:
		f.CritterMode = "badge"
	}
	if f.RotateSec < 8 || f.RotateSec > 120 {
		f.RotateSec = 20
	}
	switch f.NightMode {
	case "off", "sun", "custom":
	default:
		if f.NightStart == f.NightEnd {
			f.NightMode = "off"
		} else {
			f.NightMode = "custom"
		}
	}
	if f.NightStart < 0 || f.NightStart > 23 {
		f.NightStart = 21
	}
	if f.NightEnd < 0 || f.NightEnd > 23 {
		f.NightEnd = 6
	}
	if f.SunsetOffsetMin < -180 || f.SunsetOffsetMin > 240 {
		f.SunsetOffsetMin = 0
	}
	if f.SunriseOffsetMin < -180 || f.SunriseOffsetMin > 240 {
		f.SunriseOffsetMin = 0
	}
	if f.HasAudio == nil {
		t := true
		f.HasAudio = &t
	}
	if !*f.HasAudio {
		f.Chime = false
	}
	switch f.UIScale {
	case 85, 100, 115, 130:
	default:
		f.UIScale = 100
	}
	f.WallPanelURL = strings.TrimRight(strings.TrimSpace(f.WallPanelURL), "/")
	return f
}

func (s *Server) loadFrames() {
	_ = os.MkdirAll(s.framesDir, 0o755)
	entries, err := os.ReadDir(s.framesDir)
	if err == nil {
		for _, e := range entries {
			if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
				continue
			}
			if raw, rerr := os.ReadFile(filepath.Join(s.framesDir, e.Name())); rerr == nil {
				var fp FrameProfile
				if json.Unmarshal(raw, &fp) == nil {
					fp = normalizeFrame(fp)
					s.frames[fp.ID] = fp
				}
			}
		}
	}
	if _, ok := s.frames["default"]; !ok {
		def := normalizeFrame(s.defaultFrameProfile())
		s.frames["default"] = def
		s.saveFrameFile(def)
	}
}

func (s *Server) saveFrameFile(fp FrameProfile) {
	if raw, err := json.MarshalIndent(fp, "", "  "); err == nil {
		_ = atomicWriteFile(filepath.Join(s.framesDir, fp.ID+".json"), raw)
	}
}

func (s *Server) listFramesLocked() []FrameProfile {
	onlineSet := make(map[string]bool)
	nativeSet := make(map[string]bool)
	s.hubMu.Lock()
	for cl := range s.clients {
		onlineSet[cl.frameID] = true
		if cl.nativeApp {
			nativeSet[cl.frameID] = true
		}
	}
	s.hubMu.Unlock()

	now := time.Now()
	out := make([]FrameProfile, 0, len(s.frames))
	for _, fp := range s.frames {
		fp.Online = onlineSet[fp.ID]
		fp.NativeApp = nativeSet[fp.ID]
		_, activeStyle, rotMin := effectiveMediaOrder(fp, now)
		fp.ActiveMediaStyle = activeStyle
		fp.MediaRotateInMin = rotMin
		out = append(out, fp)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID == "default" {
			return true
		}
		if out[j].ID == "default" {
			return false
		}
		return out[i].Name < out[j].Name
	})
	return out
}

func (s *Server) getFrame(id string) FrameProfile {
	id = sanitizeFrameID(id)
	s.mu.RLock()
	fp, ok := s.frames[id]
	if !ok {
		fp = s.frames["default"]
		fp.ID = id
		if id != "default" {
			fp.Name = strings.ToUpper(id[:1]) + id[1:]
		}
	}
	s.mu.RUnlock()
	return fp
}

// ensureNativeFrame auto-registers an unknown PerchFrame Kiosk device the first time it connects.
func (s *Server) ensureNativeFrame(id, rawName string) {
	id = sanitizeFrameID(id)
	if id == "default" {
		return
	}
	s.mu.Lock()
	if _, exists := s.frames[id]; exists || len(s.frames) >= 50 {
		s.mu.Unlock()
		return
	}
	fp := s.defaultFrameProfile()
	fp.ID = id
	fp.WallPanelURL = ""
	name := strings.TrimSpace(rawName)
	if len(name) > 48 {
		name = name[:48]
	}
	if name == "" {
		name = "PerchFrame " + strings.TrimPrefix(id, "frame-")
	}
	fp.Name = name
	fp = normalizeFrame(fp)
	s.frames[id] = fp
	s.saveFrameFile(fp)
	s.mu.Unlock()
	log.Printf("auto-registered native frame %q (%s)", fp.ID, fp.Name)
}

func effectiveMediaOrder(f FrameProfile, now time.Time) ([]media.Style, media.Style, int) {
	base := media.NormalizeOrder(f.MediaPriority, f.MediaStyle)
	if f.MediaMode != "rotate" || len(base) <= 1 {
		return base, base[0], 0
	}
	hours := f.MediaRotateHours
	if hours < 1 || hours > 24 {
		hours = 4
	}
	periodSec := int64(hours) * 3600
	unix := now.Unix()
	if unix < 0 {
		unix = 0
	}
	bucket := uint64(unix / periodSec)
	remSec := periodSec - (unix % periodSec)
	nextInMin := int((remSec + 59) / 60)

	var h uint64 = 1469598103934665603
	for i := 0; i < len(f.ID); i++ {
		h ^= uint64(f.ID[i])
		h *= 1099511628211
	}
	idx := int((bucket + h + uint64(f.MediaRotateOffset)) % uint64(len(base)))
	rotated := make([]media.Style, 0, len(base))
	rotated = append(rotated, base[idx])
	for i, st := range base {
		if i != idx {
			rotated = append(rotated, st)
		}
	}
	return rotated, rotated[0], nextInMin
}

func (s *Server) handleEvents(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	frameID := sanitizeFrameID(r.URL.Query().Get("frame"))
	isNative := r.URL.Query().Get("native") == "1"
	if isNative && frameID != "default" && s.auth.IsAdminRequest(r) {
		s.ensureNativeFrame(frameID, r.URL.Query().Get("name"))
	}
	cl := &sseClient{ch: make(chan []byte, 16), frameID: frameID, nativeApp: isNative}
	s.hubMu.Lock()
	s.clients[cl] = struct{}{}
	s.hubMu.Unlock()
	defer func() {
		s.hubMu.Lock()
		delete(s.clients, cl)
		s.hubMu.Unlock()
	}()

	_, _ = w.Write([]byte(": connected\n\n"))
	flusher.Flush()

	keepalive := time.NewTicker(25 * time.Second)
	defer keepalive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-cl.ch:
			_, _ = w.Write(msg)
			flusher.Flush()
		case <-keepalive.C:
			_, _ = w.Write([]byte(": ping\n\n"))
			flusher.Flush()
		}
	}
}

func (s *Server) broadcast(event string, payload any) {
	s.broadcastTo("", event, payload)
}

func (s *Server) broadcastTo(targetFrameID, event string, payload any) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return
	}
	msg := []byte(fmt.Sprintf("event: %s\ndata: %s\n\n", event, raw))
	s.hubMu.Lock()
	for cl := range s.clients {
		if targetFrameID != "" && cl.frameID != targetFrameID {
			continue
		}
		select {
		case cl.ch <- msg:
		default:
		}
	}
	s.hubMu.Unlock()
}

func (s *Server) handleFrames(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.mu.RLock()
		list := s.listFramesLocked()
		s.mu.RUnlock()
		if !s.auth.IsAdminRequest(r) {
			list = redactFramesForPublic(list)
		}
		writeJSON(w, http.StatusOK, list)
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
	var fp FrameProfile
	if err := decodeJSON(w, r, &fp); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(fp.ID) == "" && strings.TrimSpace(fp.Name) != "" {
		fp.ID = fp.Name
	}
	fp = normalizeFrame(fp)

	s.mu.Lock()
	if r.URL.Query().Get("create") == "1" {
		if _, exists := s.frames[fp.ID]; exists {
			s.mu.Unlock()
			writeJSON(w, http.StatusConflict, map[string]string{"error": "a frame with that name already exists"})
			return
		}
	}
	s.frames[fp.ID] = fp
	s.saveFrameFile(fp)
	delete(s.lastNightMode, fp.ID)
	s.mu.Unlock()

	s.broadcastTo(fp.ID, "frame_updated", fp)
	writeJSON(w, http.StatusOK, fp)
}

func (s *Server) handleFrameByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/frames/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}
	id := sanitizeFrameID(parts[0])

	if len(parts) == 2 && parts[1] == "command" && r.Method == http.MethodPost {
		if !requireSameOriginWrite(w, r) {
			return
		}
		if !s.requireAdmin(w, r) {
			return
		}
		var cmd struct {
			Action string `json:"action"` // "view" | "reload" | "night" | "wake" | "show_bird"
			View   string `json:"view,omitempty"`
			Bird   string `json:"bird,omitempty"`
		}
		if err := decodeJSON(w, r, &cmd); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		switch cmd.Action {
		case "view":
			switch cmd.View {
			case "gallery", "shadowbox", "journal", "species", "yard":
			default:
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid view"})
				return
			}
		case "show_bird":
			cmd.Bird = strings.TrimSpace(cmd.Bird)
			if cmd.Bird == "" {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": "bird name required"})
				return
			}
		case "reload", "night", "wake":
		default:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid action"})
			return
		}
		fp := s.getFrame(id)
		if fp.WallPanelURL != "" {
			wp := wallpanel.NewClient(fp.WallPanelURL)
			switch cmd.Action {
			case "wake":
				_ = wp.Wake(r.Context())
				_ = wp.SetBrightness(r.Context(), 200)
			case "night":
				_ = wp.SetBrightness(r.Context(), 1)
			}
		}
		s.broadcastTo(id, "frame_command", cmd)
		writeJSON(w, http.StatusOK, map[string]any{"ok": true, "frame_id": id, "action": cmd.Action})
		return
	}

	if len(parts) == 1 && r.Method == http.MethodDelete {
		if !requireSameOriginWrite(w, r) {
			return
		}
		if !s.requireAdmin(w, r) {
			return
		}
		if id == "default" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "cannot delete default frame"})
			return
		}
		s.mu.Lock()
		delete(s.frames, id)
		delete(s.lastNightMode, id)
		_ = os.Remove(filepath.Join(s.framesDir, id+".json"))
		s.mu.Unlock()
		writeJSON(w, http.StatusOK, map[string]any{"deleted": id})
		return
	}

	http.NotFound(w, r)
}

func (s *Server) handleWallPanelBrightness(w http.ResponseWriter, r *http.Request) {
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
		FrameID    string `json:"frame_id"`
		Brightness int    `json:"brightness"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	fp := s.getFrame(body.FrameID)
	s.broadcastTo(fp.ID, "frame_command", map[string]any{
		"action": "brightness",
		"value":  body.Brightness,
	})
	if fp.WallPanelURL != "" {
		if err := wallpanel.NewClient(fp.WallPanelURL).SetBrightness(r.Context(), body.Brightness); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"brightness": body.Brightness})
}
