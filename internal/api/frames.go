package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/render"
	"github.com/ahze/perchframe/internal/store"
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
	View             string `json:"view,omitempty"`
	Bird             string `json:"bird,omitempty"`
	Style            string `json:"style,omitempty"`
	Layout           string `json:"layout,omitempty"`
	Night            bool   `json:"night,omitempty"`
	ClearManualNight bool   `json:"clear_manual_night,omitempty"`
	IP               string `json:"ip,omitempty"`
	HasRearLight     bool   `json:"has_rear_light,omitempty"`
	OTAStatus        string `json:"ota_status,omitempty"`
	OTAAt            string `json:"ota_at,omitempty"`
	UpdatedAt        string `json:"updated_at,omitempty"`
}

func requestClientIP(r *http.Request) string {
	for _, hdr := range []string{"X-Forwarded-For", "X-Real-IP"} {
		if raw := strings.TrimSpace(r.Header.Get(hdr)); raw != "" {
			if idx := strings.IndexByte(raw, ','); idx >= 0 {
				raw = strings.TrimSpace(raw[:idx])
			}
			if ip := net.ParseIP(raw); ip != nil && !ip.IsLoopback() {
				return ip.String()
			}
		}
	}
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		host = strings.TrimSpace(r.RemoteAddr)
	}
	if ip := net.ParseIP(host); ip != nil && !ip.IsLoopback() {
		return ip.String()
	}
	return ""
}

// FrameProfile holds per-device display settings for one physical frame or browser.
type FrameProfile struct {
	Schema             int                    `json:"schema,omitempty"`
	ID                 string                 `json:"id"`
	Name               string                 `json:"name"`
	Timezone           string                 `json:"timezone,omitempty"`         // optional per-frame IANA timezone (e.g. remote family/sister frame)
	TempUnit           string                 `json:"temp_unit,omitempty"`        // optional "" | "F" | "C"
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
	NightUseBounds     *bool                  `json:"night_use_bounds,omitempty"`
	NightScreenOff     bool                   `json:"night_screen_off,omitempty"`
	ManualNight        bool                   `json:"manual_night,omitempty"`
	DayBrightness      int                    `json:"day_brightness,omitempty"`
	NightBrightness    int                    `json:"night_brightness,omitempty"`
	Chime              bool                   `json:"chime"`
	HasAudio           *bool                  `json:"has_audio"`
	HideDock           bool                   `json:"hide_dock"`
	LockFrame          bool                   `json:"lock_frame,omitempty"`
	RearLight          bool                   `json:"rear_light,omitempty"`
	RearLightNight     bool                   `json:"rear_light_night,omitempty"`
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
	EInkRotateMode     string                 `json:"eink_rotate_mode,omitempty"` // "" ("smart") | "smart" | "every_poll"
	EInkBatteryV       float64                `json:"eink_battery_v,omitempty"`
	EInkRSSI           int                    `json:"eink_rssi,omitempty"`
	EInkFW             string                 `json:"eink_fw,omitempty"`
	LastPollAt         string                 `json:"last_poll_at,omitempty"`
	Online             bool                   `json:"online,omitempty"`
	NativeApp          bool                   `json:"native_app,omitempty"`
	NativeAppVersion   string                 `json:"native_app_version,omitempty"`
	ActiveMediaStyle   media.Style            `json:"active_media_style,omitempty"`
	MediaRotateInMin   int                    `json:"media_rotate_in_min,omitempty"`
}

type sseClient struct {
	ch         chan []byte
	frameID    string
	nativeApp  bool
	apkVersion string
	preview    bool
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
		Schema:             store.CurrentSchema,
		ID:                 "default",
		Name:               "House Style",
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
	f.Timezone = normalizeTimezone(f.Timezone)
	f.TempUnit = normalizeTempUnit(f.TempUnit)
	switch f.DefaultView {
	case "gallery", "shadowbox", "journal", "species":
	default:
		if !isSafeFutureEnum(f.DefaultView) {
			f.DefaultView = "gallery"
		}
	}
	switch f.ViewMode {
	case "single", "cycle", "random":
	default:
		if f.AutoCycleViews {
			f.ViewMode = "cycle"
		} else if !isSafeFutureEnum(f.ViewMode) {
			f.ViewMode = "single"
		}
	}
	f.AutoCycleViews = f.ViewMode == "cycle" || f.ViewMode == "random"
	validViews := make([]string, 0, len(f.CycleViews))
	seenViews := make(map[string]bool)
	for _, v := range f.CycleViews {
		if (v == "gallery" || v == "shadowbox" || v == "journal" || v == "species" || isSafeFutureEnum(v)) && !seenViews[v] {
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
		if !isSafeFutureEnum(f.GalleryLayout) {
			f.GalleryLayout = "centered"
		}
	}
	if strings.TrimSpace(f.Theme) == "" || !isSafeFutureEnum(f.Theme) {
		f.Theme = "dark"
	} else {
		f.Theme = strings.ToLower(strings.TrimSpace(f.Theme))
	}
	rawStyle := strings.ToLower(strings.TrimSpace(string(f.MediaStyle)))
	if rawStyle == "paperplume" {
		rawStyle = string(media.StylePaperBIRB)
	}
	if rawStyle == "" || !isSafeFutureEnum(rawStyle) {
		f.MediaStyle = media.StylePhoto
	} else {
		f.MediaStyle = media.Style(rawStyle)
	}
	switch f.MediaMode {
	case "priority", "rotate", "random":
	default:
		if !isSafeFutureEnum(f.MediaMode) {
			f.MediaMode = "priority"
		}
	}
	if len(f.MediaPriority) == 0 {
		switch media.NormalizeStyle(f.MediaStyle) {
		case media.StylePaperBIRB:
			f.MediaPriority = []media.Style{media.StylePaperBIRB, media.StyleIllustrated, media.StylePhoto}
		case media.StyleIllustrated:
			f.MediaPriority = []media.Style{media.StyleIllustrated, media.StylePaperBIRB, media.StylePhoto}
		default:
			if isSafeFutureEnum(string(f.MediaStyle)) && f.MediaStyle != media.StylePhoto {
				f.MediaPriority = []media.Style{f.MediaStyle, media.StylePaperBIRB, media.StyleIllustrated, media.StylePhoto}
			} else {
				f.MediaPriority = []media.Style{media.StylePhoto, media.StylePaperBIRB, media.StyleIllustrated}
			}
		}
	} else {
		cleanPrio := make([]media.Style, 0, len(f.MediaPriority))
		seenPrio := make(map[media.Style]bool, len(f.MediaPriority))
		for _, st := range f.MediaPriority {
			rs := strings.ToLower(strings.TrimSpace(string(st)))
			if rs == "paperplume" {
				rs = string(media.StylePaperBIRB)
			}
			if rs == "" || !isSafeFutureEnum(rs) {
				continue
			}
			ms := media.Style(rs)
			if !seenPrio[ms] {
				seenPrio[ms] = true
				cleanPrio = append(cleanPrio, ms)
			}
		}
		if len(cleanPrio) == 0 {
			cleanPrio = media.NormalizeOrder(nil, f.MediaStyle)
		}
		f.MediaPriority = cleanPrio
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
		switch strings.ToLower(strings.TrimSpace(f.EInkRotateMode)) {
		case "every_poll":
			f.EInkRotateMode = "every_poll"
		case "smart", "":
			f.EInkRotateMode = "smart"
		default:
			if !isSafeFutureEnum(f.EInkRotateMode) {
				f.EInkRotateMode = "smart"
			}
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
		f.EInkRotateMode = ""
	}
	return f
}

func (s *Server) loadFrames() {
	_ = os.MkdirAll(s.framesDir, 0o755)
	entries, err := os.ReadDir(s.framesDir)
	if err == nil {
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".json") {
				continue
			}
			baseID := sanitizeFrameID(strings.TrimSuffix(name, ".json"))
			fullPath := filepath.Join(s.framesDir, name)
			var fp FrameProfile
			res, rerr := store.ReadJSON(fullPath, &fp, 0o600)
			if res.Warning != "" {
				s.storeWarnings = append(s.storeWarnings, res.Warning)
				log.Printf("frame store notice (%s): %s", name, res.Warning)
			}
			if res.Source == store.SourceCorrupt || rerr != nil {
				s.corruptFrames[baseID] = true
				log.Printf("warning: frame file %s is damaged and was NOT overwritten", name)
				continue
			}
			if strings.TrimSpace(fp.ID) == "" {
				fp.ID = baseID
			}
			// Seed in-memory E-Ink telemetry from legacy frame files once without rewriting them.
			if fp.DeviceType == "eink" && (fp.LastPollAt != "" || fp.EInkBatteryV > 0 || fp.EInkRSSI != 0 || fp.EInkFW != "") {
				existingTel := s.einkTelemetry[fp.ID]
				if existingTel.LastPollAt == "" && fp.LastPollAt != "" {
					existingTel.LastPollAt = fp.LastPollAt
					if ts, perr := time.Parse(time.RFC3339, fp.LastPollAt); perr == nil {
						s.einkLastPoll[fp.ID] = ts
					}
				}
				if existingTel.BatteryV == 0 && fp.EInkBatteryV > 0 {
					existingTel.BatteryV = fp.EInkBatteryV
				}
				if existingTel.RSSI == 0 && fp.EInkRSSI != 0 {
					existingTel.RSSI = fp.EInkRSSI
				}
				if existingTel.FW == "" && fp.EInkFW != "" {
					existingTel.FW = fp.EInkFW
				}
				s.einkTelemetry[fp.ID] = existingTel
			}
			fp = normalizeFrame(fp)
			s.frames[fp.ID] = fp
			s.frameExtra[fp.ID] = store.ExtractExtra(res.RawMap, knownFrameKeys)
			if res.Schema > store.CurrentSchema {
				s.frameFutureSchema[fp.ID] = res.Schema
			}
		}
	}
	if def, ok := s.frames["default"]; !ok {
		def = normalizeFrame(s.defaultFrameProfile())
		s.frames["default"] = def
		if !s.corruptFrames["default"] {
			_ = s.saveFrameFileLocked(def)
		}
	} else {
		// Do NOT rewrite frames/default.json on boot; keep stored future fields untouched.
		hadStaleDefaultWP := s.settings.WallPanelURL != ""
		s.syncSettingsFromDefaultFrameLocked(def)
		if hadStaleDefaultWP && !s.settingsCorrupt && s.settingsFutureSchema <= store.CurrentSchema {
			_ = s.saveSettingsFileLocked()
		}
	}
}

func (s *Server) saveFrameFile(fp FrameProfile) {
	_ = s.saveFrameFileLocked(fp)
}

func (s *Server) listFramesLocked() []FrameProfile {
	onlineSet := make(map[string]bool)
	nativeSet := make(map[string]bool)
	apkVerMap := make(map[string]string)
	s.hubMu.Lock()
	for cl := range s.clients {
		if cl.preview {
			continue
		}
		onlineSet[cl.frameID] = true
		if cl.nativeApp {
			nativeSet[cl.frameID] = true
			if cl.apkVersion != "" {
				apkVerMap[cl.frameID] = cl.apkVersion
			}
		}
	}
	s.hubMu.Unlock()

	now := time.Now()
	out := make([]FrameProfile, 0, len(s.frames))
	for _, fp := range s.frames {
		fp = cloneFrameProfile(fp)
		fp.Online = onlineSet[fp.ID]
		fp.NativeApp = fp.NativeApp || nativeSet[fp.ID]
		fp.NativeAppVersion = apkVerMap[fp.ID]
		if fp.DeviceType == "eink" {
			if tel, okTel := s.einkTelemetry[fp.ID]; okTel {
				if tel.LastPollAt != "" {
					fp.LastPollAt = tel.LastPollAt
				}
				if tel.BatteryV > 0 {
					fp.EInkBatteryV = tel.BatteryV
				}
				if tel.RSSI != 0 {
					fp.EInkRSSI = tel.RSSI
				}
				if tel.FW != "" {
					fp.EInkFW = tel.FW
				}
			}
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
			eff.Timezone = f.Timezone
			eff.TempUnit = f.TempUnit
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
			eff.NightUseBounds = f.NightUseBounds
			eff.NightScreenOff = f.NightScreenOff
			eff.ManualNight = f.ManualNight
			eff.DayBrightness = f.DayBrightness
			eff.NightBrightness = f.NightBrightness
			eff.WallPanelURL = f.WallPanelURL
			eff.Online = f.Online
			eff.NativeApp = f.NativeApp
			eff.NativeAppVersion = f.NativeAppVersion
			eff.HasAudio = f.HasAudio
			eff.UIScale = f.UIScale
			eff.TVMat = f.TVMat
			eff.HideDock = f.HideDock
			eff.LockFrame = f.LockFrame
			eff.RearLight = f.RearLight
			eff.RearLightNight = f.RearLightNight
			eff.Chime = f.Chime
			eff.DeviceType = f.DeviceType
			eff.EInkPreset = f.EInkPreset
			eff.EInkWidth = f.EInkWidth
			eff.EInkHeight = f.EInkHeight
			eff.EInkDither = f.EInkDither
			eff.EInkFormat = f.EInkFormat
			eff.EInkRefreshSec = f.EInkRefreshSec
			eff.EInkRotateMode = f.EInkRotateMode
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
	// Coerce any unknown future enum values safely at read/render time without mutating stored FrameProfile.
	eff.Theme = normalizeTheme(eff.Theme)
	switch eff.DefaultView {
	case "gallery", "shadowbox", "journal", "species":
	default:
		eff.DefaultView = "gallery"
	}
	switch eff.ViewMode {
	case "single", "cycle", "random":
	default:
		eff.ViewMode = "single"
	}
	switch eff.GalleryLayout {
	case "centered", "field_guide", "yard_stats", "random":
	default:
		eff.GalleryLayout = "centered"
	}
	switch eff.MediaMode {
	case "priority", "rotate", "random":
	default:
		eff.MediaMode = "priority"
	}
	switch eff.PropsMode {
	case "off", "natural", "fun_only", "fun":
	default:
		eff.PropsMode = "fun"
	}
	switch eff.CritterMode {
	case "hide", "badge", "show":
	default:
		eff.CritterMode = "badge"
	}
	eff.MediaPriority = media.NormalizeOrder(eff.MediaPriority, eff.MediaStyle)
	eff.MediaStyle = eff.MediaPriority[0]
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
	fp = cloneFrameProfile(fp)
	if fp.DeviceType == "eink" {
		if tel, okTel := s.einkTelemetry[fp.ID]; okTel {
			if tel.LastPollAt != "" {
				fp.LastPollAt = tel.LastPollAt
			}
			if tel.BatteryV > 0 {
				fp.EInkBatteryV = tel.BatteryV
			}
			if tel.RSSI != 0 {
				fp.EInkRSSI = tel.RSSI
			}
			if tel.FW != "" {
				fp.EInkFW = tel.FW
			}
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
		pollStr := now.UTC().Format(time.RFC3339)
		tel := s.einkTelemetry[id]
		tel.LastPollAt = pollStr
		s.einkTelemetry[id] = tel
		// Persist telemetry separately at most every 30m — never rewrite frames/<id>.json on polls!
		s.flushEInkTelemetryLocked(false)
		s.frameNow[id] = FrameNow{
			View:      "eink",
			Bird:      strings.TrimSpace(birdName),
			Style:     strings.TrimSpace(style),
			UpdatedAt: pollStr,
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
		tel := s.einkTelemetry[id]
		changed := false
		if batteryV > 0 && tel.BatteryV != batteryV {
			tel.BatteryV = batteryV
			changed = true
		}
		if rssi != 0 && tel.RSSI != rssi {
			tel.RSSI = rssi
			changed = true
		}
		if fw != "" && tel.FW != fw {
			tel.FW = fw
			changed = true
		}
		if changed {
			s.einkTelemetry[id] = tel
			s.flushEInkTelemetryLocked(false)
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
	// Never overwrite a frame whose config file exists on disk in a damaged state.
	if existing, exists := s.frames[id]; exists {
		if !existing.NativeApp {
			existing.NativeApp = true
			s.frames[id] = existing
			_ = s.saveFrameFileLocked(existing)
		}
		s.mu.Unlock()
		return
	}
	if s.corruptFrames[id] || len(s.frames) >= 50 {
		s.mu.Unlock()
		return
	}
	fp := s.defaultFrameProfile()
	fp.ID = id
	fp.NativeApp = true
	fp.SyncFrom = ""
	fp.InheritArtwork = false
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
	_ = s.saveFrameFileLocked(fp)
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
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	if r.ProtoMajor < 2 {
		w.Header().Set("Connection", "keep-alive")
	}
	w.Header().Set("X-Accel-Buffering", "no")

	frameID := sanitizeFrameID(r.URL.Query().Get("frame"))
	isNative := r.URL.Query().Get("native") == "1"
	isPreview := r.URL.Query().Get("preview") == "1"
	apkVer := strings.TrimSpace(r.URL.Query().Get("apk"))
	if apkVer == "" && isNative {
		if ua := r.UserAgent(); strings.Contains(ua, "PerchFrame-Kiosk/") {
			after := ua[strings.Index(ua, "PerchFrame-Kiosk/")+len("PerchFrame-Kiosk/"):]
			if sp := strings.IndexAny(after, " \t;)"); sp >= 0 {
				after = after[:sp]
			}
			apkVer = strings.TrimSpace(after)
		}
	}
	if len(apkVer) > 32 {
		apkVer = apkVer[:32]
	}
	if isNative && !isPreview && frameID != "default" && (strings.HasPrefix(frameID, "frame-") || s.auth.IsAdminRequest(r)) {
		s.ensureNativeFrame(frameID, r.URL.Query().Get("name"))
	}
	cl := &sseClient{
		ch:         make(chan []byte, 16),
		frameID:    frameID,
		nativeApp:  isNative && !isPreview,
		apkVersion: apkVer,
		preview:    isPreview,
	}
	s.hubMu.Lock()
	s.clients[cl] = struct{}{}
	s.hubMu.Unlock()
	defer func() {
		s.hubMu.Lock()
		delete(s.clients, cl)
		s.hubMu.Unlock()
	}()

	rc := http.NewResponseController(w)
	writeSSE := func(chunk []byte) bool {
		_ = rc.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if _, err := w.Write(chunk); err != nil {
			return false
		}
		flusher.Flush()
		return true
	}

	if !writeSSE([]byte(": connected\n\n")) {
		return
	}
	if !isPreview && s.uiVersion != "" {
		if !writeSSE([]byte(fmt.Sprintf("event: version\ndata: {\"ui\":%q}\n\n", s.uiVersion))) {
			return
		}
	}

	keepalive := time.NewTicker(25 * time.Second)
	defer keepalive.Stop()

	for {
		select {
		case <-r.Context().Done():
			return
		case msg := <-cl.ch:
			if !writeSSE(msg) {
				return
			}
		case <-keepalive.C:
			if !writeSSE([]byte(": ping\n\n")) {
				return
			}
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
	incomingRaw, err := decodeJSONWithRaw(w, r, &fp)
	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(fp.ID) == "" && strings.TrimSpace(fp.Name) != "" {
		fp.ID = fp.Name
	}
	fp.ID = sanitizeFrameID(fp.ID)

	s.mu.Lock()
	if fSchema := s.frameFutureSchema[fp.ID]; fSchema > store.CurrentSchema {
		s.mu.Unlock()
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": fmt.Sprintf("frame %q was saved by a newer PerchFrame release (schema %d); upgrade PerchFrame to edit safely", fp.ID, fSchema),
		})
		return
	}
	secretKeys := s.widgets.SecretConfigKeys()
	if r.URL.Query().Get("create") == "1" {
		if _, exists := s.frames[fp.ID]; exists || s.corruptFrames[fp.ID] {
			s.mu.Unlock()
			writeJSON(w, http.StatusConflict, map[string]string{"error": "a frame with that name already exists"})
			return
		}
		fp = normalizeFrame(fp)
		if fp.Layout == nil && fp.SyncFrom == "" {
			if fp.DeviceType == "eink" {
				fp.Layout = widgets.DefaultEInkLayout()
			} else {
				fp.Layout = widgets.DefaultLiveLayout()
			}
		}
		s.frameExtra[fp.ID] = store.ExtractExtra(incomingRaw, knownFrameKeys)
	} else if existing, ok := s.frames[fp.ID]; ok {
		// Merge incoming JSON keys onto existing FrameProfile so stale tabs omit-safe preserve newer fields.
		merged := cloneFrameProfile(existing)
		if _, okL := incomingRaw["layout"]; okL {
			merged.Layout = nil
		}
		if _, okVMS := incomingRaw["view_media_style"]; okVMS {
			merged.ViewMediaStyle = nil
		}
		if _, okVA := incomingRaw["view_artwork"]; okVA {
			merged.ViewArtwork = nil
		}
		if rawPatch, merr := json.Marshal(incomingRaw); merr == nil && len(incomingRaw) > 0 {
			_ = json.Unmarshal(rawPatch, &merged)
		}
		merged = normalizeFrame(merged)
		fp = preserveRememberedFrameSettingsWithSecrets(existing, merged, secretKeys)
		s.frameExtra[fp.ID] = store.MergeExtra(s.frameExtra[fp.ID], incomingRaw, knownFrameKeys)
	} else {
		fp = normalizeFrame(fp)
		s.frameExtra[fp.ID] = store.ExtractExtra(incomingRaw, knownFrameKeys)
	}
	delete(s.corruptFrames, fp.ID)
	s.frames[fp.ID] = fp
	saveErr := s.saveFrameFileLocked(fp)
	var syncedSettings *UISettings
	if fp.ID == "default" {
		s.syncSettingsFromDefaultFrameLocked(fp)
		if !s.settingsCorrupt && s.settingsFutureSchema <= store.CurrentSchema {
			_ = s.saveSettingsFileLocked()
		}
		effSt := effectiveSettingsForView(s.settings)
		syncedSettings = &effSt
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

	if saveErr != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "failed to persist frame: " + saveErr.Error()})
		return
	}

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
PF_SCRIPT_VERSION=1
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
tmp_file = img_file + ".tmp"
headers = {"User-Agent": "PerchFrame-Inky/1"}
if os.path.exists(etag_file):
    headers["If-None-Match"] = open(etag_file).read().strip()

req = urllib.request.Request(url, headers=headers)
try:
    with urllib.request.urlopen(req, timeout=20) as resp:
        data = resp.read()
        with open(tmp_file, "wb") as f:
            f.write(data)
            f.flush()
            os.fsync(f.fileno())
        os.replace(tmp_file, img_file)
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
CRON_LINE=%s
EXISTING_CRON="$({ crontab -l 2>/dev/null || true; } | { grep -v "update-inky.py" || true; })"
if [ -n "$EXISTING_CRON" ]; then
  printf '%%s\n%%s\n' "$EXISTING_CRON" "$CRON_LINE" | crontab -
else
  printf '%%s\n' "$CRON_LINE" | crontab -
fi
echo "PerchFrame Inky frame '$FRAME_ID' (script v$PF_SCRIPT_VERSION) installed and scheduled every %s!"
`, safeCommentName, qFrameID, qPullURL, ext, shellSingleQuote(fmt.Sprintf("%s PULL_URL=%s /usr/bin/python3 /opt/perchframe/update-inky.py", cronExpr, qPullURL)), cronLabel)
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
		nowState.IP = strings.TrimSpace(nowState.IP)
		if nowState.IP != "" {
			if ip := net.ParseIP(nowState.IP); ip != nil && !ip.IsLoopback() {
				nowState.IP = ip.String()
			} else {
				nowState.IP = ""
			}
		}
		if nowState.IP == "" {
			nowState.IP = requestClientIP(r)
		}
		nowState.OTAStatus = strings.TrimSpace(nowState.OTAStatus)
		if len(nowState.OTAStatus) > 360 {
			nowState.OTAStatus = nowState.OTAStatus[:360]
		}
		nowUTC := time.Now().UTC()
		nowState.UpdatedAt = nowUTC.Format(time.RFC3339)
		if nowState.OTAStatus != "" {
			nowState.OTAAt = nowState.UpdatedAt
		}

		clearManual := nowState.ClearManualNight
		nowState.ClearManualNight = false

		s.mu.Lock()
		if id != "default" {
			if _, exists := s.frames[id]; !exists {
				s.mu.Unlock()
				http.NotFound(w, r)
				return
			}
		}
		var manualNight bool
		if fp, exists := s.frames[id]; exists {
			if clearManual && fp.ManualNight {
				fp.ManualNight = false
				s.frames[id] = fp
				_ = s.saveFrameFileLocked(fp)
			}
			manualNight = fp.ManualNight
		}
		if s.frameNow == nil {
			s.frameNow = make(map[string]FrameNow)
		}
		if prev, ok := s.frameNow[id]; ok {
			if nowState.View == "" {
				nowState.View = prev.View
				nowState.Bird = prev.Bird
				nowState.Style = prev.Style
				nowState.Layout = prev.Layout
				if !clearManual {
					nowState.Night = prev.Night
				}
			}
			if nowState.IP == "" && prev.IP != "" {
				nowState.IP = prev.IP
			}
			if !nowState.HasRearLight && prev.HasRearLight {
				nowState.HasRearLight = true
			}
			if nowState.OTAStatus == "" && prev.OTAStatus != "" {
				if t, err := time.Parse(time.RFC3339, prev.OTAAt); err == nil && nowUTC.Sub(t) < 5*time.Minute {
					nowState.OTAStatus = prev.OTAStatus
					nowState.OTAAt = prev.OTAAt
				}
			}
		}
		s.frameNow[id] = nowState
		s.mu.Unlock()

		s.broadcast("frame_now", map[string]any{"frame_id": id, "current": nowState, "manual_night": manualNight})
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
			Action  string `json:"action"` // "view" | "reload" | "night" | "wake" | "show_bird" | "update_app"
			View    string `json:"view,omitempty"`
			Bird    string `json:"bird,omitempty"`
			Version string `json:"version,omitempty"`
			APKURL  string `json:"apk_url,omitempty"`
			SHA256  string `json:"sha256,omitempty"`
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
		case "update_app":
			cmd.Version = strings.TrimSpace(cmd.Version)
			cmd.APKURL = strings.TrimSpace(cmd.APKURL)
			cmd.SHA256 = strings.ToLower(strings.TrimSpace(cmd.SHA256))
			if cmd.APKURL != "" {
				allowed := cmd.APKURL == "/flash/perchframe-kiosk.apk" ||
					strings.HasPrefix(cmd.APKURL, "/flash/apk?tag=") ||
					strings.HasPrefix(cmd.APKURL, "https://github.com/ahze/perchframe/releases/download/")
				if !allowed {
					writeJSON(w, http.StatusBadRequest, map[string]string{"error": "untrusted apk_url"})
					return
				}
			}
		case "reload", "night", "wake":
		default:
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid action"})
			return
		}
		fp := s.getFrame(id)
		if cmd.Action == "night" || cmd.Action == "wake" {
			wantNight := cmd.Action == "night"
			nowUTC := time.Now().UTC().Format(time.RFC3339)
			s.mu.Lock()
			if stored, exists := s.frames[id]; exists {
				stored.ManualNight = wantNight
				s.frames[id] = stored
				_ = s.saveFrameFileLocked(stored)
			}
			if s.frameNow == nil {
				s.frameNow = make(map[string]FrameNow)
			}
			cur := s.frameNow[id]
			cur.Night = wantNight
			cur.UpdatedAt = nowUTC
			s.frameNow[id] = cur
			s.mu.Unlock()
			s.broadcast("frame_now", map[string]any{"frame_id": id, "current": cur, "manual_night": wantNight})
		}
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
		delete(s.frameExtra, id)
		delete(s.corruptFrames, id)
		delete(s.frameFutureSchema, id)
		delete(s.lastNightMode, id)
		delete(s.frameNow, id)
		delete(s.einkLastPoll, id)
		delete(s.einkLastWrite, id)
		delete(s.einkTelemetry, id)
		delete(s.einkSlideIdx, id)
		delete(s.einkHeroIdx, id)
		delete(s.einkSlideAt, id)
		delete(s.einkLastDataSig, id)
		for fid, other := range s.frames {
			if other.SyncFrom == id {
				other.SyncFrom = ""
				s.frames[fid] = other
				_ = s.saveFrameFileLocked(other)
			}
		}
		_ = os.Remove(filepath.Join(s.framesDir, id+".json"))
		_ = os.Remove(filepath.Join(s.framesDir, id+".json.bak"))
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
