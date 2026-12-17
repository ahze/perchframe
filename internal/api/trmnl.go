package api

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/weather"
	"github.com/ahze/perchframe/internal/widgets"
)

// trmnlFrameID derives a stable PerchFrame frame ID and friendly ID from TRMNL's MAC ID header.
func trmnlFrameID(mac string) (frameID, friendly string) {
	var hexOnly strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(mac)) {
		if (r >= '0' && r <= '9') || (r >= 'a' && r <= 'f') {
			hexOnly.WriteRune(r)
		}
	}
	clean := hexOnly.String()
	if len(clean) >= 4 {
		suffix := clean[len(clean)-4:]
		return "trmnl-" + suffix, "PF-" + strings.ToUpper(suffix)
	}
	if clean != "" {
		return "trmnl-" + clean, "PF-" + strings.ToUpper(clean)
	}
	return "trmnl", "PF-TRMNL"
}

func isSafeHostHeader(h string) bool {
	if h == "" || len(h) > 253 {
		return false
	}
	for _, r := range h {
		if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '.' || r == '-' || r == '_' || r == ':' || r == '[' || r == ']') {
			return false
		}
	}
	return true
}

func requestBaseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil || strings.EqualFold(strings.TrimSpace(r.Header.Get("X-Forwarded-Proto")), "https") {
		scheme = "https"
	}
	host := strings.TrimSpace(r.Host)
	if xfh := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); xfh != "" {
		first, _, _ := strings.Cut(xfh, ",")
		first = strings.TrimSpace(first)
		if isSafeHostHeader(first) {
			host = first
		}
	}
	if !isSafeHostHeader(host) {
		host = "127.0.0.1:8082"
	}
	return scheme + "://" + host
}

func (s *Server) ensureTRMNLFrame(frameID string, width, height int, allowCreate bool) FrameProfile {
	id := sanitizeFrameID(frameID)
	s.mu.Lock()
	defer s.mu.Unlock()
	if fp, ok := s.frames[id]; ok {
		if fp.DeviceType == "eink" {
			changed := false
			if fp.EInkPreset == "" {
				fp.EInkPreset = "trmnl"
				changed = true
			}
			if width >= 200 && width <= 1600 && fp.EInkWidth == 0 {
				fp.EInkWidth = width
				changed = true
			}
			if height >= 200 && height <= 1600 && fp.EInkHeight == 0 {
				fp.EInkHeight = height
				changed = true
			}
			if changed {
				fp = normalizeFrame(fp)
				s.frames[id] = fp
				s.saveFrameFile(fp)
			}
		}
		eff := s.resolveEffectiveFrameLocked(fp)
		_, activeStyle, rotMin := effectiveMediaOrder(eff, s.nowInLocation(s.location))
		eff.ActiveMediaStyle = activeStyle
		eff.MediaRotateInMin = rotMin
		return eff
	}
	if width < 200 || width > 1600 {
		width = 800
	}
	if height < 200 || height > 1600 {
		height = 480
	}
	no := false
	fp := normalizeFrame(FrameProfile{
		ID:             id,
		Name:           strings.ToUpper(strings.ReplaceAll(id, "-", " ")),
		DeviceType:     "eink",
		EInkPreset:     "trmnl",
		EInkWidth:      width,
		EInkHeight:     height,
		EInkDither:     "1bit",
		EInkFormat:     "bmp",
		Layout:         widgets.DefaultEInkLayout(),
		Theme:          "paper",
		InheritArtwork: true,
		MediaStyle:     media.StylePaperBIRB,
		MediaPriority:  []media.Style{media.StylePaperBIRB, media.StyleIllustrated, media.StylePhoto},
		HasAudio:       &no,
		Chime:          false,
	})
	if allowCreate && !s.corruptFrames[id] && len(s.frames) < 50 {
		s.frames[id] = fp
		_ = s.saveFrameFileLocked(fp)
	}
	eff := s.resolveEffectiveFrameLocked(fp)
	_, activeStyle, rotMin := effectiveMediaOrder(eff, s.nowInLocation(s.location))
	eff.ActiveMediaStyle = activeStyle
	eff.MediaRotateInMin = rotMin
	return eff
}

// handleTRMNLSetup implements the TRMNL BYOS /api/setup auto-provisioning endpoint.
func (s *Server) handleTRMNLSetup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	mac := r.Header.Get("ID")
	frameID, friendly := trmnlFrameID(mac)
	if qf := strings.TrimSpace(r.URL.Query().Get("frame")); qf != "" {
		frameID = sanitizeFrameID(qf)
	}
	wPx, _ := strconv.Atoi(r.Header.Get("Width"))
	hPx, _ := strconv.Atoi(r.Header.Get("Height"))
	allowCreate := strings.TrimSpace(mac) != "" || !s.auth.Enabled() || s.auth.IsAdminRequest(r)
	fp := s.ensureTRMNLFrame(frameID, wPx, hPx, allowCreate)

	ext := "bmp"
	if fp.EInkFormat == "png" {
		ext = "png"
	}
	imgURL := fmt.Sprintf("%s/api/render.%s?frame=%s", requestBaseURL(r), ext, fp.ID)

	writeJSON(w, http.StatusOK, map[string]any{
		"status":      200,
		"api_key":     fp.ID,
		"friendly_id": friendly,
		"image_url":   imgURL,
		"message":     "Connected to PerchFrame",
	})
}

// handleTRMNLDisplay implements the TRMNL BYOS /api/display polling endpoint.
func (s *Server) handleTRMNLDisplay(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	frameID := strings.TrimSpace(r.URL.Query().Get("frame"))
	if frameID == "" {
		if tok := strings.TrimSpace(r.Header.Get("Access-Token")); tok != "" {
			frameID = sanitizeFrameID(tok)
		} else {
			frameID, _ = trmnlFrameID(r.Header.Get("ID"))
		}
	}
	wPx, _ := strconv.Atoi(r.Header.Get("Width"))
	hPx, _ := strconv.Atoi(r.Header.Get("Height"))
	allowCreate := !s.auth.Enabled() || s.auth.IsAdminRequest(r)
	fp := s.ensureTRMNLFrame(frameID, wPx, hPx, allowCreate)

	s.mu.RLock()
	ignored := append([]string(nil), s.settings.IgnoredSpecies...)
	minConf := s.settings.MinConfidence
	loc := s.location
	s.mu.RUnlock()
	now := s.nowInLocationWithFrame(loc, fp.Timezone)

	latestKey := "empty"
	latestBird := ""
	speciesSet := make(map[string]struct{})
	dets, _ := s.birdnet.FetchDetections(r.Context(), 250, "")
	if extra := s.ingest.List(now.AddDate(0, 0, -7), 100); len(extra) > 0 {
		dets = mergeDetections(dets, extra)
	}
	if len(dets) > 0 {
		normalizeDetectionsTZ(dets, now.Location())
		for i := range dets {
			d := dets[i]
			if !s.allowDetection(d, ignored, minConf, fp.CritterMode) {
				continue
			}
			low := strings.ToLower(strings.TrimSpace(d.CommonName))
			speciesSet[low] = struct{}{}
			if latestBird == "" {
				latestBird = d.CommonName
				latestKey = fmt.Sprintf("%d|%s|%s", d.ID, d.CommonName, d.Timestamp)
			}
		}
	}

	activeStyle := fp.ActiveMediaStyle
	if activeStyle == "" {
		activeStyle = fp.MediaStyle
	}
	s.recordEInkPoll(fp.ID, latestBird, string(activeStyle))
	battV, _ := strconv.ParseFloat(strings.TrimSpace(r.Header.Get("Battery-Voltage")), 64)
	rssi, _ := strconv.Atoi(strings.TrimSpace(r.Header.Get("RSSI")))
	fw := strings.TrimSpace(r.Header.Get("FW-Version"))
	s.recordEInkTelemetry(fp.ID, battV, rssi, fw)

	refreshRate := fp.EInkRefreshSec
	if refreshRate < 60 || refreshRate > 86400 {
		refreshRate = 900
	}
	isNight := false
	if fp.NightMode != "off" {
		var sunW weather.Info
		if frameUsesSun(fp) && (loc.Latitude != 0 || loc.Longitude != 0) {
			sunW = s.weather.Get(r.Context(), loc.Latitude, loc.Longitude)
		}
		if isFrameNightNow(now, fp, sunW) {
			isNight = true
			if refreshRate < 3600 {
				refreshRate = 3600
			}
		}
	}

	ext := "bmp"
	if fp.EInkFormat == "png" {
		ext = "png"
	}
	slideIdx := 0
	heroIdx := 0
	layoutPart := ""
	slideParam := ""
	if fp.Layout != nil {
		slides := fp.Layout.EffectiveGridSlides()
		if len(slides) > 0 {
			slideIdx, heroIdx = s.nextEInkSlideState(fp.ID, slides, fp.Layout.Order == "random", !isNight, latestKey, fp.EInkRotateMode, len(speciesSet))
			activeSlide := fp.Layout.GridSlideLayout(slideIdx)
			layoutPart = fmt.Sprintf("|s%d|h%d|%s", slideIdx, heroIdx, activeSlide.LayoutSig())
			if activeSlide.HasClockTile() {
				layoutPart += "|" + now.Format("15:04")
			}
			slideParam = fmt.Sprintf("&slide=%d&hero=%d", slideIdx, heroIdx)
		}
	}
	sig := fmt.Sprintf("%s|%dx%d|%s|%s|%s|%s|%v|%s%s", latestKey, fp.EInkWidth, fp.EInkHeight, fp.Theme, fp.EInkDither, ext, activeStyle, fp.MediaPriority, media.CacheRevision(), layoutPart)
	sum := sha256.Sum256([]byte(sig))
	ver := hex.EncodeToString(sum[:6])

	imgURL := fmt.Sprintf("%s/api/render.%s?frame=%s%s&v=%s", requestBaseURL(r), ext, fp.ID, slideParam, ver)
	writeJSON(w, http.StatusOK, map[string]any{
		"status":           0,
		"image_url":        imgURL,
		"filename":         fmt.Sprintf("perchframe-%s.%s", ver, ext),
		"refresh_rate":     refreshRate,
		"reset_firmware":   false,
		"update_firmware":  false,
		"special_function": "none",
	})
}
