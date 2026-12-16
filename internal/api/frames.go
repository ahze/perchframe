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
	"github.com/ahze/perchframe/internal/render"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/widgets"
)

// ViewArtRule overrides which art packs and mode one display section uses.
type ViewArtRule struct {
	Packs []media.Style `json:"packs,omitempty"`
	Mode  string        `json:"mode,omitempty"` // "" (inherit frame) | "priority" | "rotate" | "random"
}

// FrameNow tracks what a physical frame is currently displaying on screen.
type FrameNow struct {
	View      string `json:"view,omitempty"`
	Bird      string `json:"bird,omitempty"`
	Style     string `json:"style,omitempty"`
	Layout    string `json:"layout,omitempty"`
	Night     bool   `json:"night,omitempty"`
	UpdatedAt string `json:"updated_at,omitempty"`
}

// FrameProfile holds per-device display settings for one physical frame or browser.
type FrameProfile struct {
	ID                 string                 `json:"id"`
	Name               string                 `json:"name"`
	SyncFrom           string                 `json:"sync_from,omitempty"`        // optional frame ID whose display settings this frame mirrors
	Current            *FrameNow              `json:"current,omitempty"`          // live now-showing telemetry from the physical frame
	DefaultView        string                 `json:"default_view"`               // "gallery" | "shadowbox" | "journal" | "species"
	ViewMode           string                 `json:"view_mode,omitempty"`        // "single" | "cycle" | "random"
	CycleViews         []string               `json:"cycle_views,omitempty"`      // subset of gallery, shadowbox, journal, species
	ViewCycleMin       int                    `json:"view_cycle_min,omitempty"`   // minutes between idle view switches
	GalleryLayout      string                 `json:"gallery_layout,omitempty"`   // "centered" | "field_guide" | "yard_stats" | "random"
	Layout             *widgets.FrameLayout   `json:"layout,omitempty"`           // optional unified 12x8 grid Frame Builder layout
	AutoCycleViews     bool                   `json:"auto_cycle_views,omitempty"` // legacy alias for view_mode=cycle
	Theme              string                 `json:"theme"`                      // "dark" | "paper"
	CustomOverrides    bool                   `json:"custom_overrides,omitempty"` // when true, display overrides Yard defaults (Theme, Artwork, View)
	InheritArtwork     bool                   `json:"inherit_artwork,omitempty"`  // when true, inherits Yard global art library & mode
	MediaStyle         media.Style            `json:"media_style"`                // "photo" | "illustrated" | "paperbirb" | "classic"
	MediaMode          string                 `json:"media_mode"`                 // "priority" | "rotate" | "random"
	ViewMediaStyle     map[string]media.Style `json:"view_media_style,omitempty"`
	ViewArtwork        map[string]ViewArtRule `json:"view_artwork,omitempty"`
	MediaPriority      []media.Style          `json:"media_priority"`
	MediaRotateHours   int                    `json:"media_rotate_hours"`
	MediaRotateOffset  int                    `json:"media_rotate_offset"`
	PropsMode          string                 `json:"props_mode"`   // "off" | "natural" | "fun"
	CritterMode        string                 `json:"critter_mode"` // "hide" | "badge" | "show"
	RotateSec          int                    `json:"rotate_sec"`
	NightMode          string                 `json:"night_mode,omitempty"` // "sun" | "custom" | "off"
	NightStart         int                    `json:"night_start"`
	NightEnd           int                    `json:"night_end"`
	SunsetOffsetMin    int                    `json:"sunset_offset_min,omitempty"`
	SunriseOffsetMin   int                    `json:"sunrise_offset_min,omitempty"`
	NightDimKind       string                 `json:"night_dim_kind,omitempty"`       // "" | "sun" | "fixed"
	NightWakeKind      string                 `json:"night_wake_kind,omitempty"`      // "" | "sun" | "fixed"
	NightDimNotBefore  string                 `json:"night_dim_not_before,omitempty"` // "" or "HH:MM"
	NightDimNotAfter   string                 `json:"night_dim_not_after,omitempty"`  // "" or "HH:MM"
	NightWakeNotBefore string                 `json:"night_wake_not_before,omitempty"`
	NightWakeNotAfter  string                 `json:"night_wake_not_after,omitempty"`
	Chime              bool                   `json:"chime"`
	HasAudio           *bool                  `json:"has_audio"`
	HideDock           bool                   `json:"hide_dock"`
	LockFrame          bool                   `json:"lock_frame,omitempty"`
	TVMat              bool                   `json:"tv_mat"`
	UIScale            int                    `json:"ui_scale,omitempty"` // 85 | 100 | 115 | 130
	WallPanelURL       string                 `json:"wallpanel_url,omitempty"`
	DeviceType         string                 `json:"device_type,omitempty"` // "" ("interactive") | "eink"
	EInkPreset         string                 `json:"eink_preset,omitempty"` // "" | "trmnl" | "inky73s6" | "inky133s6" | "inky73" | "esp32" | "kindle" | "custom"
	EInkWidth          int                    `json:"eink_width,omitempty"`
	EInkHeight         int                    `json:"eink_height,omitempty"`
	EInkDither         string                 `json:"eink_dither,omitempty"` // "" | "1bit" | "7color"
	EInkFormat         string                 `json:"eink_format,omitempty"` // "" ("png") | "bmp"
	EInkRefreshSec     int                    `json:"eink_refresh_sec,omitempty"`
	EInkBatteryV       float64                `json:"eink_battery_v,omitempty"`
	EInkRSSI           int                    `json:"eink_rssi,omitempty"`
	EInkFW             string                 `json:"eink_fw,omitempty"`
	LastPollAt         string                 `json:"last_poll_at,omitempty"`
	Online             bool                   `json:"online,omitempty"`
	NativeApp          bool                   `json:"native_app,omitempty"`
	ActiveMediaStyle   media.Style            `json:"active_media_style,omitempty"`
	MediaRotateInMin   int                    `json:"media_rotate_in_min,omitempty"`
}

type sseClient struct {
	ch        chan []byte
	frameID   string
	nativeApp bool
	preview   bool
}

func sanitizeFrameID(raw string) string {
	id := media.Slug(raw)
	if id == "" || id == "unknown" {
		return "default"
	}
	return id
}

func (s *Server) defaultFrameProfile() FrameProfile {
	var hasAudio *bool
	if s.settings.HasAudio != nil {
		ha := *s.settings.HasAudio
		hasAudio = &ha
	}
	return FrameProfile{
		ID:                 "default",
		Name:               "Default Frame",
		DefaultView:        "gallery",
		Layout:             widgets.DefaultLiveLayout(),
		Theme:              s.settings.Theme,
		InheritArtwork:     false,
		MediaStyle:         s.settings.MediaStyle,
		MediaMode:          s.settings.DefaultMediaMode,
		MediaRotateHours:   s.settings.DefaultMediaRotateHours,
		MediaPriority:      append([]media.Style(nil), s.settings.EnabledMedia...),
		PropsMode:          s.settings.PropsMode,
		CritterMode:        s.settings.CritterMode,
		RotateSec:          s.settings.RotateSec,
		NightMode:          s.settings.NightMode,
		NightStart:         s.settings.NightStart,
		NightEnd:           s.settings.NightEnd,
		SunsetOffsetMin:    s.settings.SunsetOffsetMin,
		SunriseOffsetMin:   s.settings.SunriseOffsetMin,
		NightDimKind:       s.settings.NightDimKind,
		NightWakeKind:      s.settings.NightWakeKind,
		NightDimNotBefore:  s.settings.NightDimNotBefore,
		NightDimNotAfter:   s.settings.NightDimNotAfter,
		NightWakeNotBefore: s.settings.NightWakeNotBefore,
		NightWakeNotAfter:  s.settings.NightWakeNotAfter,
		HasAudio:           hasAudio,
		Chime:              s.settings.Chime,
		HideDock:           false,
		WallPanelURL:       "",
	}
}

func (s *Server) syncSettingsFromDefaultFrameLocked(fp FrameProfile) {
	s.settings.Theme = fp.Theme
	s.settings.EnabledMedia = append([]media.Style(nil), fp.MediaPriority...)
	s.settings.MediaStyle = fp.MediaStyle
	s.settings.DefaultMediaMode = fp.MediaMode
	s.settings.DefaultMediaRotateHours = fp.MediaRotateHours
	s.settings.PropsMode = fp.PropsMode
	s.settings.CritterMode = fp.CritterMode
	s.settings.RotateSec = fp.RotateSec
	s.settings.NightMode = fp.NightMode
	s.settings.NightStart = fp.NightStart
	s.settings.NightEnd = fp.NightEnd
	s.settings.SunsetOffsetMin = fp.SunsetOffsetMin
	s.settings.SunriseOffsetMin = fp.SunriseOffsetMin
	s.settings.NightDimKind = fp.NightDimKind
	s.settings.NightWakeKind = fp.NightWakeKind
	s.settings.NightDimNotBefore = fp.NightDimNotBefore
	s.settings.NightDimNotAfter = fp.NightDimNotAfter
	s.settings.NightWakeNotBefore = fp.NightWakeNotBefore
	s.settings.NightWakeNotAfter = fp.NightWakeNotAfter
	if fp.HasAudio != nil {
		ha := *fp.HasAudio
		s.settings.HasAudio = &ha
	}
	s.settings.Chime = fp.Chime
	s.settings.WallPanelURL = ""
}

func normalizeTheme(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "dark", "light", "paper", "sage", "slate", "dusk":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return "dark"
	}
}

func isLightTheme(t string) bool {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case "light", "paper", "sage":
		return true
	default:
		return false
	}
}

func normalizeEInkPreset(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "trmnl", "inky73s6", "inky133s6", "inky73", "esp32", "kindle", "custom":
		return strings.ToLower(strings.TrimSpace(raw))
	default:
		return ""
	}
}

func einkCronSchedule(sec int) (cronExpr, label string) {
	switch sec {
	case 1800:
		return "*/30 * * * *", "30m"
	case 3600:
		return "0 * * * *", "1h"
	case 7200:
		return "0 */2 * * *", "2h"
	default:
		if sec >= 60 {
			mins := sec / 60
			if mins < 60 && 60%mins == 0 {
				return fmt.Sprintf("*/%d * * * *", mins), fmt.Sprintf("%dm", mins)
			}
			hrs := mins / 60
			if hrs == 1 {
				return "0 * * * *", "1h"
			}
			if hrs > 1 && hrs <= 24 {
				return fmt.Sprintf("0 */%d * * *", hrs), fmt.Sprintf("%dh", hrs)
			}
		}
		return "*/15 * * * *", "15m"
	}
}

func normalizeFrame(f FrameProfile) FrameProfile {
	f.ID = sanitizeFrameID(f.ID)
	if f.ID == "default" {
		f.SyncFrom = ""
		f.InheritArtwork = false
	} else if strings.TrimSpace(f.SyncFrom) != "" {
		sf := sanitizeFrameID(f.SyncFrom)
		if sf == f.ID {
			f.SyncFrom = ""
		} else {
			f.SyncFrom = sf
		}
	} else {
		f.SyncFrom = ""
	}
	f.Name = strings.Map(func(r rune) rune {
		if r < 0x20 || r == 0x7f {
			return -1
		}
		return r
	}, strings.TrimSpace(f.Name))
	if f.Name == "" {
		f.Name = strings.ToUpper(f.ID[:1]) + f.ID[1:]
	}
	switch f.DefaultView {
	case "gallery", "shadowbox", "journal", "species":
	default:
		f.DefaultView = "gallery"
	}
	switch f.ViewMode {
	case "single", "cycle", "random":
	default:
		if f.AutoCycleViews {
			f.ViewMode = "cycle"
		} else {
			f.ViewMode = "single"
		}
	}
	f.AutoCycleViews = f.ViewMode == "cycle" || f.ViewMode == "random"
	validViews := make([]string, 0, len(f.CycleViews))
	seenViews := make(map[string]bool)
	for _, v := range f.CycleViews {
		if (v == "gallery" || v == "shadowbox" || v == "journal" || v == "species") && !seenViews[v] {
			seenViews[v] = true
			validViews = append(validViews, v)
		}
	}
	if len(validViews) == 0 {
		validViews = []string{"gallery", "shadowbox"}
	}
	f.CycleViews = validViews
	if f.ViewCycleMin < 1 || f.ViewCycleMin > 60 {
		f.ViewCycleMin = 3
	}
	switch f.GalleryLayout {
	case "centered", "field_guide", "yard_stats", "random":
	default:
		f.GalleryLayout = "centered"
	}
	f.Theme = normalizeTheme(f.Theme)
	f.MediaStyle = media.NormalizeStyle(f.MediaStyle)
	switch f.MediaMode {
	case "priority", "rotate", "random":
	default:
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
	if len(f.ViewMediaStyle) > 0 {
		cleanVMS := make(map[string]media.Style, len(f.ViewMediaStyle))
		for k, v := range f.ViewMediaStyle {
			if (k == "gallery" || k == "shadowbox" || k == "journal" || k == "species") && v != "" {
				cleanVMS[k] = media.NormalizeStyle(v)
			}
		}
		if len(cleanVMS) > 0 {
			f.ViewMediaStyle = cleanVMS
		} else {
			f.ViewMediaStyle = nil
		}
	}
	if len(f.ViewArtwork) > 0 {
		cleanVA := make(map[string]ViewArtRule, len(f.ViewArtwork))
		for k, rule := range f.ViewArtwork {
			if k != "gallery" && k != "shadowbox" && k != "journal" && k != "species" {
				continue
			}
			var cleanPacks []media.Style
			if len(rule.Packs) > 0 {
				cleanPacks = media.NormalizeOrder(rule.Packs, rule.Packs[0])
			}
			mode := rule.Mode
			if mode != "priority" && mode != "rotate" && mode != "random" {
				mode = ""
			}
			if len(cleanPacks) > 0 || mode != "" {
				cleanVA[k] = ViewArtRule{Packs: cleanPacks, Mode: mode}
			}
		}
		if len(cleanVA) > 0 {
			f.ViewArtwork = cleanVA
		} else {
			f.ViewArtwork = nil
		}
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
	if f.RotateSec < 5 || f.RotateSec > 3600 {
		f.RotateSec = 30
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
	if f.NightDimKind != "sun" && f.NightDimKind != "fixed" {
		f.NightDimKind = ""
	}
	if f.NightWakeKind != "sun" && f.NightWakeKind != "fixed" {
		f.NightWakeKind = ""
	}
	f.NightDimNotBefore = normalizeHHMM(f.NightDimNotBefore)
	f.NightDimNotAfter = normalizeHHMM(f.NightDimNotAfter)
	f.NightWakeNotBefore = normalizeHHMM(f.NightWakeNotBefore)
	f.NightWakeNotAfter = normalizeHHMM(f.NightWakeNotAfter)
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
	if f.Layout != nil {
		f.Layout = widgets.NormalizeLayout(f.Layout)
	}
	if f.ID == "default" {
		f.WallPanelURL = ""
		f.SyncFrom = ""
	} else {
		f.WallPanelURL = strings.TrimRight(strings.TrimSpace(f.WallPanelURL), "/")
	}
	if strings.EqualFold(strings.TrimSpace(f.DeviceType), "eink") {
		f.DeviceType = "eink"
		f.SyncFrom = ""
		f.EInkPreset = normalizeEInkPreset(f.EInkPreset)
		if f.EInkWidth < 200 || f.EInkWidth > 1600 {
			f.EInkWidth = 800
		}
		if f.EInkHeight < 200 || f.EInkHeight > 1600 {
			f.EInkHeight = 480
		}
		f.EInkDither = render.NormalizeDither(f.EInkDither)
		if strings.EqualFold(strings.TrimSpace(f.EInkFormat), "bmp") {
			f.EInkFormat = "bmp"
		} else {
			f.EInkFormat = "png"
		}
		if f.EInkRefreshSec != -1 && (f.EInkRefreshSec < 60 || f.EInkRefreshSec > 86400) {
			f.EInkRefreshSec = 0
		}
		f.Chime = false
		no := false
		f.HasAudio = &no
	} else {
		f.DeviceType = ""
		f.EInkPreset = ""
		f.EInkWidth = 0
		f.EInkHeight = 0
		f.EInkDither = ""
		f.EInkFormat = ""
	}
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
	if def, ok := s.frames["default"]; !ok {
		def = normalizeFrame(s.defaultFrameProfile())
		s.frames["default"] = def
		s.saveFrameFile(def)
	} else {
		def = normalizeFrame(def)
		s.frames["default"] = def
		s.saveFrameFile(def)
		hadStaleDefaultWP := s.settings.WallPanelURL != ""
		s.syncSettingsFromDefaultFrameLocked(def)
		if hadStaleDefaultWP {
			if raw, err := json.MarshalIndent(s.settings, "", "  "); err == nil {
				_ = atomicWriteFile(s.settingsPath, raw)
			}
		}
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
		if cl.preview {
			continue
		}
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
		if fp.DeviceType == "eink" {
			if t, ok := s.einkLastPoll[fp.ID]; ok && !t.IsZero() {
				fp.LastPollAt = t.UTC().Format(time.RFC3339)
				if time.Since(t) < 65*time.Minute {
					fp.Online = true
				}
			}
		}
		if nowState, ok := s.frameNow[fp.ID]; ok && fp.Online {
			copyNow := nowState
			fp.Current = &copyNow
		}
		eff := s.resolveEffectiveFrameLocked(fp)
		_, activeStyle, rotMin := effectiveMediaOrder(eff, now)
		eff.ActiveMediaStyle = activeStyle
		eff.MediaRotateInMin = rotMin
		out = append(out, eff)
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

// resolveEffectiveFrameLocked merges display settings from f.SyncFrom and global Yard Art Library
// while preserving f's own device-specific identity and hardware settings.
func (s *Server) resolveEffectiveFrameLocked(f FrameProfile) FrameProfile {
	eff := f
	if f.SyncFrom != "" && f.SyncFrom != f.ID {
		if src, ok := s.frames[f.SyncFrom]; ok {
			// Follow at most one hop to prevent any accidental cycle
			if src.SyncFrom != "" && src.SyncFrom != src.ID && src.SyncFrom != f.ID {
				if src2, ok2 := s.frames[src.SyncFrom]; ok2 {
					src = src2
				}
			}
			eff = src
			eff.ID = f.ID
			eff.Name = f.Name
			eff.SyncFrom = f.SyncFrom
			eff.Theme = f.Theme
			eff.CritterMode = f.CritterMode
			eff.RotateSec = f.RotateSec
			eff.NightMode = f.NightMode
			eff.NightStart = f.NightStart
			eff.NightEnd = f.NightEnd
			eff.SunsetOffsetMin = f.SunsetOffsetMin
			eff.SunriseOffsetMin = f.SunriseOffsetMin
			eff.NightDimKind = f.NightDimKind
			eff.NightWakeKind = f.NightWakeKind
			eff.NightDimNotBefore = f.NightDimNotBefore
			eff.NightDimNotAfter = f.NightDimNotAfter
			eff.NightWakeNotBefore = f.NightWakeNotBefore
			eff.NightWakeNotAfter = f.NightWakeNotAfter
			eff.WallPanelURL = f.WallPanelURL
			eff.Online = f.Online
			eff.NativeApp = f.NativeApp
			eff.HasAudio = f.HasAudio
			eff.UIScale = f.UIScale
			eff.TVMat = f.TVMat
			eff.HideDock = f.HideDock
			eff.LockFrame = f.LockFrame
			eff.Chime = f.Chime
			eff.DeviceType = f.DeviceType
			eff.EInkPreset = f.EInkPreset
			eff.EInkWidth = f.EInkWidth
			eff.EInkHeight = f.EInkHeight
			eff.EInkDither = f.EInkDither
			eff.EInkFormat = f.EInkFormat
			eff.EInkRefreshSec = f.EInkRefreshSec
			eff.EInkBatteryV = f.EInkBatteryV
			eff.EInkRSSI = f.EInkRSSI
			eff.EInkFW = f.EInkFW
			eff.LastPollAt = f.LastPollAt
		}
	}

	if eff.ID != "default" && eff.InheritArtwork {
		def, hasDef := s.frames["default"]
		var defPacks []media.Style
		if hasDef && len(def.MediaPriority) > 0 {
			defPacks = append([]media.Style(nil), def.MediaPriority...)
		} else if len(s.settings.EnabledMedia) > 0 {
			defPacks = append([]media.Style(nil), s.settings.EnabledMedia...)
		} else {
			defPacks = []media.Style{media.StylePaperBIRB, media.StyleClassic, media.StyleIllustrated, media.StylePhoto}
		}
		if eff.DeviceType == "eink" {
			einkPacks := make([]media.Style, 0, len(defPacks))
			for _, st := range defPacks {
				if st != media.StyleClassic {
					einkPacks = append(einkPacks, st)
				}
			}
			if len(einkPacks) > 0 {
				defPacks = einkPacks
			}
		}
		eff.MediaPriority = defPacks
		eff.MediaStyle = defPacks[0]
		if hasDef && def.MediaMode != "" {
			eff.MediaMode = def.MediaMode
		} else if s.settings.DefaultMediaMode != "" {
			eff.MediaMode = s.settings.DefaultMediaMode
		} else {
			eff.MediaMode = "priority"
		}
		if hasDef && def.MediaRotateHours >= 1 && def.MediaRotateHours <= 24 {
			eff.MediaRotateHours = def.MediaRotateHours
		} else if s.settings.DefaultMediaRotateHours >= 1 && s.settings.DefaultMediaRotateHours <= 24 {
			eff.MediaRotateHours = s.settings.DefaultMediaRotateHours
		}
		if hasDef && def.PropsMode != "" {
			eff.PropsMode = def.PropsMode
		}
	}
	if eff.DeviceType == "eink" {
		filtered := make([]media.Style, 0, len(eff.MediaPriority))
		for _, st := range eff.MediaPriority {
			if st != media.StyleClassic {
				filtered = append(filtered, st)
			}
		}
		if len(filtered) == 0 {
			filtered = []media.Style{media.StylePaperBIRB, media.StyleIllustrated, media.StylePhoto}
		}
		eff.MediaPriority = filtered
		if eff.MediaStyle == "" || eff.MediaStyle == media.StyleClassic {
			eff.MediaStyle = filtered[0]
		}
	}
	return eff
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
	fp = s.resolveEffectiveFrameLocked(fp)
	_, activeStyle, rotMin := effectiveMediaOrder(fp, time.Now())
	fp.ActiveMediaStyle = activeStyle
	fp.MediaRotateInMin = rotMin
	s.mu.RUnlock()
	return fp
}

func (s *Server) recordEInkPoll(frameID, birdName, style string) {
	id := sanitizeFrameID(frameID)
	s.mu.Lock()
	if fp, ok := s.frames[id]; ok && fp.DeviceType == "eink" {
		now := time.Now()
		s.einkLastPoll[id] = now
		fp.LastPollAt = now.UTC().Format(time.RFC3339)
		s.frames[id] = fp
		if lastW, okW := s.einkLastWrite[id]; !okW || now.Sub(lastW) >= 60*time.Second {
			s.einkLastWrite[id] = now
			s.saveFrameFile(fp)
		}
		s.frameNow[id] = FrameNow{
			View:      "eink",
			Bird:      strings.TrimSpace(birdName),
			Style:     strings.TrimSpace(style),
			UpdatedAt: fp.LastPollAt,
		}
	}
	s.mu.Unlock()
}

func (s *Server) recordEInkTelemetry(frameID string, batteryV float64, rssi int, fw string) {
	if batteryV <= 0 && rssi == 0 && fw == "" {
		return
	}
	id := sanitizeFrameID(frameID)
	s.mu.Lock()
	if fp, ok := s.frames[id]; ok && fp.DeviceType == "eink" {
		changed := false
		if batteryV > 0 && fp.EInkBatteryV != batteryV {
			fp.EInkBatteryV = batteryV
			changed = true
		}
		if rssi != 0 && fp.EInkRSSI != rssi {
			fp.EInkRSSI = rssi
			changed = true
		}
		if fw != "" && fp.EInkFW != fw {
			fp.EInkFW = fw
			changed = true
		}
		if changed {
			s.frames[id] = fp
			s.saveFrameFile(fp)
		}
	}
	s.mu.Unlock()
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
	if (f.MediaMode != "rotate" && f.MediaMode != "random") || len(base) <= 1 {
		return base, base[0], 0
	}
	var periodSec int64 = 900
	if f.MediaMode == "rotate" {
		hours := f.MediaRotateHours
		if hours < 1 || hours > 24 {
			hours = 4
		}
		periodSec = int64(hours) * 3600
	}
	unix := now.Unix()
	if unix < 0 {
		unix = 0
	}
	bucket := uint64(unix / periodSec)
	remSec := periodSec - (unix % periodSec)
	nextInMin := int((remSec + 59) / 60)
	if f.MediaMode == "random" {
		nextInMin = 0
		bucket *= 2654435761
	}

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
	w.Header().Set("X-Accel-Buffering", "no")

	frameID := sanitizeFrameID(r.URL.Query().Get("frame"))
	isNative := r.URL.Query().Get("native") == "1"
	isPreview := r.URL.Query().Get("preview") == "1"
	if isNative && !isPreview && frameID != "default" && (strings.HasPrefix(frameID, "frame-") || s.auth.IsAdminRequest(r)) {
		s.ensureNativeFrame(frameID, r.URL.Query().Get("name"))
	}
	cl := &sseClient{ch: make(chan []byte, 16), frameID: frameID, nativeApp: isNative && !isPreview, preview: isPreview}
	s.hubMu.Lock()
	s.clients[cl] = struct{}{}
	s.hubMu.Unlock()
	defer func() {
		s.hubMu.Lock()
		delete(s.clients, cl)
		s.hubMu.Unlock()
	}()

	_, _ = w.Write([]byte(": connected\n\n"))
	if !isPreview && s.uiVersion != "" {
		_, _ = fmt.Fprintf(w, "event: version\ndata: {\"ui\":%q}\n\n", s.uiVersion)
	}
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
			list = redactFramesForPublic(list, s.widgets.SecretConfigKeys())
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
	secretKeys := s.widgets.SecretConfigKeys()
	if r.URL.Query().Get("create") == "1" {
		if _, exists := s.frames[fp.ID]; exists {
			s.mu.Unlock()
			writeJSON(w, http.StatusConflict, map[string]string{"error": "a frame with that name already exists"})
			return
		}
		if fp.Layout == nil && fp.SyncFrom == "" {
			if fp.DeviceType == "eink" {
				fp.Layout = widgets.DefaultEInkLayout()
			} else {
				fp.Layout = widgets.DefaultLiveLayout()
			}
		}
	} else if existing, ok := s.frames[fp.ID]; ok {
		fp = preserveRememberedFrameSettingsWithSecrets(existing, fp, secretKeys)
	}
	s.frames[fp.ID] = fp
	s.saveFrameFile(fp)
	var syncedSettings *UISettings
	if fp.ID == "default" {
		s.syncSettingsFromDefaultFrameLocked(fp)
		stCopy := s.settings
		syncedSettings = &stCopy
		if raw, err := json.MarshalIndent(s.settings, "", "  "); err == nil {
			_ = atomicWriteFile(s.settingsPath, raw)
		}
	}
	delete(s.lastNightMode, fp.ID)

	effSelf := s.resolveEffectiveFrameLocked(fp)
	var followers []FrameProfile
	for _, other := range s.frames {
		if other.ID == fp.ID {
			continue
		}
		follows := other.SyncFrom == fp.ID || (fp.ID == "default" && other.InheritArtwork)
		if !follows && other.SyncFrom != "" {
			if mid, ok := s.frames[other.SyncFrom]; ok && mid.SyncFrom == fp.ID {
				follows = true
			}
		}
		if follows {
			delete(s.lastNightMode, other.ID)
			followers = append(followers, s.resolveEffectiveFrameLocked(other))
		}
	}
	s.mu.Unlock()

	if syncedSettings != nil {
		s.broadcast("settings", redactSettingsForPublic(*syncedSettings))
	}
	s.broadcastTo(fp.ID, "frame_updated", redactFrameForPublic(effSelf, secretKeys))
	for _, fl := range followers {
		s.broadcastTo(fl.ID, "frame_updated", redactFrameForPublic(fl, secretKeys))
	}
	writeJSON(w, http.StatusOK, effSelf)
}

// preserveRememberedFrameSettings ensures that toggling Follow Default (SyncFrom)
// or Follow Yard (InheritArtwork) on and off never overwrites a room's own custom
// Reel, Bird Artwork, or local device preferences.
func preserveRememberedFrameSettings(existing, incoming FrameProfile) FrameProfile {
	return preserveRememberedFrameSettingsWithSecrets(existing, incoming, nil)
}

func preserveRememberedFrameSettingsWithSecrets(existing, incoming FrameProfile, secretKeys map[string]map[string]bool) FrameProfile {
	// Keep server-tracked telemetry and redacted secrets intact if omitted by client payloads
	incoming.WallPanelURL = restoreKioskURLPassword(existing.WallPanelURL, incoming.WallPanelURL)
	incoming.Layout = restoreLayoutSecrets(existing.Layout, incoming.Layout, secretKeys)
	if incoming.LastPollAt == "" {
		incoming.LastPollAt = existing.LastPollAt
	}
	if incoming.EInkBatteryV == 0 {
		incoming.EInkBatteryV = existing.EInkBatteryV
	}
	if incoming.EInkRSSI == 0 {
		incoming.EInkRSSI = existing.EInkRSSI
	}
	if incoming.EInkFW == "" {
		incoming.EInkFW = existing.EInkFW
	}

	restoreReelAndArtwork := func(dst *FrameProfile, src FrameProfile) {
		if src.Layout != nil {
			dst.Layout = src.Layout
		}
		dst.DefaultView = src.DefaultView
		dst.ViewMode = src.ViewMode
		dst.AutoCycleViews = src.AutoCycleViews
		if len(src.CycleViews) > 0 {
			dst.CycleViews = append([]string(nil), src.CycleViews...)
		}
		dst.ViewCycleMin = src.ViewCycleMin
		dst.GalleryLayout = src.GalleryLayout
		dst.InheritArtwork = src.InheritArtwork
		dst.MediaStyle = src.MediaStyle
		dst.MediaMode = src.MediaMode
		if len(src.MediaPriority) > 0 {
			dst.MediaPriority = append([]media.Style(nil), src.MediaPriority...)
		}
		dst.MediaRotateHours = src.MediaRotateHours
		dst.MediaRotateOffset = src.MediaRotateOffset
		dst.PropsMode = src.PropsMode
		dst.ViewMediaStyle = src.ViewMediaStyle
		dst.ViewArtwork = src.ViewArtwork
	}

	if incoming.SyncFrom != "" {
		// While following another frame, keep this room's own custom Reel & Artwork saved underneath
		restoreReelAndArtwork(&incoming, existing)
		return incoming
	}
	if existing.SyncFrom != "" && incoming.SyncFrom == "" {
		// Just switched from Follow Default -> Custom: restore this room's remembered Reel & Artwork
		restoreReelAndArtwork(&incoming, existing)
		return incoming
	}

	// Not following another frame: apply the same memory when toggling Follow Yard (InheritArtwork)
	restoreArtworkOnly := func(dst *FrameProfile, src FrameProfile) {
		if len(src.MediaPriority) > 0 {
			dst.MediaPriority = append([]media.Style(nil), src.MediaPriority...)
		}
		if src.MediaStyle != "" {
			dst.MediaStyle = src.MediaStyle
		}
		if src.MediaMode != "" {
			dst.MediaMode = src.MediaMode
		}
		if src.MediaRotateHours > 0 {
			dst.MediaRotateHours = src.MediaRotateHours
		}
		dst.MediaRotateOffset = src.MediaRotateOffset
		if src.PropsMode != "" {
			dst.PropsMode = src.PropsMode
		}
	}
	if incoming.InheritArtwork {
		restoreArtworkOnly(&incoming, existing)
	} else if existing.InheritArtwork && !incoming.InheritArtwork {
		restoreArtworkOnly(&incoming, existing)
	}
	return incoming
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

func (s *Server) handleFrameByID(w http.ResponseWriter, r *http.Request) {
	rest := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/frames/"), "/")
	parts := strings.Split(rest, "/")
	if len(parts) == 0 || parts[0] == "" {
		http.NotFound(w, r)
		return
	}
	id := sanitizeFrameID(parts[0])

	if len(parts) == 2 && parts[1] == "setup.sh" && r.Method == http.MethodGet {
		fp := s.getFrame(id)
		ext := "png"
		if fp.EInkFormat == "bmp" {
			ext = "bmp"
		}
		pullURL := fmt.Sprintf("%s/api/render.%s?frame=%s", requestBaseURL(r), ext, fp.ID)
		cronExpr, cronLabel := einkCronSchedule(fp.EInkRefreshSec)
		safeCommentName := strings.Map(func(c rune) rune {
			if c < 0x20 || c == 0x7f {
				return -1
			}
			return c
		}, fp.Name)
		qFrameID := shellSingleQuote(fp.ID)
		qPullURL := shellSingleQuote(pullURL)
		script := fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
# PerchFrame 1-Click Raspberry Pi + Pimoroni Inky Setup (%s)
FRAME_ID=%s
PULL_URL=%s
mkdir -p /opt/perchframe
cat << 'PYEOF' > /opt/perchframe/update-inky.py
#!/usr/bin/env python3
import os, sys, urllib.request
from PIL import Image
from inky.auto import auto

url = os.environ["PULL_URL"]
etag_file = "/opt/perchframe/last.etag"
img_file = "/opt/perchframe/latest.%s"
headers = {"User-Agent": "PerchFrame-Inky/1.0"}
if os.path.exists(etag_file):
    headers["If-None-Match"] = open(etag_file).read().strip()

req = urllib.request.Request(url, headers=headers)
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        open(img_file, "wb").write(resp.read())
        if resp.headers.get("ETag"):
            open(etag_file, "w").write(resp.headers["ETag"])
except urllib.error.HTTPError as e:
    if e.code == 304:
        sys.exit(0)
    raise

disp = auto()
img = Image.open(img_file).convert("RGB").resize(disp.resolution)
disp.set_image(img)
disp.show()
PYEOF
chmod +x /opt/perchframe/update-inky.py
PULL_URL="$PULL_URL" python3 /opt/perchframe/update-inky.py || true
(crontab -l 2>/dev/null | grep -v "update-inky.py"; echo "%s PULL_URL=%s /usr/bin/python3 /opt/perchframe/update-inky.py") | crontab -
echo "PerchFrame Inky frame '$FRAME_ID' installed and scheduled every %s!"
`, safeCommentName, qFrameID, qPullURL, ext, cronExpr, qPullURL, cronLabel)
		w.Header().Set("Content-Type", "text/x-shellscript; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(script))
		return
	}

	if len(parts) == 2 && parts[1] == "now" && r.Method == http.MethodPost {
		if !requireSameOriginWrite(w, r) {
			return
		}
		var nowState FrameNow
		if err := decodeJSON(w, r, &nowState); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		nowState.View = strings.TrimSpace(nowState.View)
		nowState.Bird = strings.TrimSpace(nowState.Bird)
		nowState.Style = strings.TrimSpace(nowState.Style)
		nowState.Layout = strings.TrimSpace(nowState.Layout)
		nowState.UpdatedAt = time.Now().UTC().Format(time.RFC3339)

		s.mu.Lock()
		if id != "default" {
			if _, exists := s.frames[id]; !exists {
				s.mu.Unlock()
				http.NotFound(w, r)
				return
			}
		}
		if s.frameNow == nil {
			s.frameNow = make(map[string]FrameNow)
		}
		s.frameNow[id] = nowState
		s.mu.Unlock()

		s.broadcast("frame_now", map[string]any{"frame_id": id, "current": nowState})
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
		return
	}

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
		delete(s.frameNow, id)
		delete(s.einkLastPoll, id)
		delete(s.einkLastWrite, id)
		delete(s.einkSlideIdx, id)
		delete(s.einkHeroIdx, id)
		delete(s.einkSlideAt, id)
		for fid, other := range s.frames {
			if other.SyncFrom == id {
				other.SyncFrom = ""
				s.frames[fid] = other
				s.saveFrameFile(other)
			}
		}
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
