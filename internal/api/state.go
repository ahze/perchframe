package api

import (
	"context"
	"crypto/sha256"
	"crypto/x509"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/auth"
	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/render"
	"github.com/ahze/perchframe/internal/weather"
	"github.com/ahze/perchframe/internal/widgets"
)

// StateResponse is the full payload consumed by the PerchFrame Svelte UI.
type StateResponse struct {
	Version             string                            `json:"version,omitempty"`
	Title               string                            `json:"title"`
	UpdatedAt           string                            `json:"updated_at"`
	DateLabel           string                            `json:"date_label"`
	LocalHour           int                               `json:"local_hour"`
	Timezone            string                            `json:"timezone"`
	TZOffsetMin         int                               `json:"tz_offset_min"`
	Range               string                            `json:"range"`
	IsYesterdayFallback bool                              `json:"is_yesterday_fallback,omitempty"`
	EnvManagedBirdNET   bool                              `json:"env_managed_birdnet,omitempty"`
	EnvManagedGo2RTC    bool                              `json:"env_managed_go2rtc,omitempty"`
	BirdNETHostPort     int                               `json:"birdnet_host_port,omitempty"`
	Go2RTCHostPort      int                               `json:"go2rtc_host_port,omitempty"`
	FrameID             string                            `json:"frame_id"`
	Frame               FrameProfile                      `json:"frame"`
	Frames              []FrameProfile                    `json:"frames"`
	ActiveMediaStyle    media.Style                       `json:"active_media_style"`
	MediaRotateInMin    int                               `json:"media_rotate_in_min,omitempty"`
	BirdNETURL          string                            `json:"birdnet_url"`
	BirdNETOnline       bool                              `json:"birdnet_online"`
	HasPIN              bool                              `json:"has_pin"`
	AdminUnlocked       bool                              `json:"admin_unlocked"`
	EnvManagedPIN       bool                              `json:"env_managed_pin,omitempty"`
	WallPanelEnabled    bool                              `json:"wallpanel_enabled"`
	Settings            UISettings                        `json:"settings"`
	Weather             weather.Info                      `json:"weather"`
	Streams             []birdnet.StreamStatus            `json:"streams"`
	Hourly              []int                             `json:"hourly"`
	DetectionsToday     int                               `json:"detections_today"`
	SpeciesToday        int                               `json:"species_today"`
	LifeListCount       int                               `json:"life_list_count"`
	Detections          []birdnet.Detection               `json:"detections"`
	Species             []birdnet.SpeciesSummary          `json:"species"`
	Achievements        []Achievement                     `json:"achievements,omitempty"`
	CustomPacks         []media.CustomPackInfo            `json:"custom_packs,omitempty"`
	Widgets             []widgets.Manifest                `json:"widgets,omitempty"`
	CustomWidgets       map[string]widgets.RenderedCustom `json:"custom_widgets,omitempty"`
}

func (s *Server) handleProbe(w http.ResponseWriter, r *http.Request) {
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
		BirdNETURL string `json:"birdnet_url"`
	}
	if err := decodeJSON(w, r, &body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "invalid json"})
		return
	}
	target := strings.TrimSpace(body.BirdNETURL)
	if target == "" {
		target = s.birdnet.BaseURL()
	}
	if u, err := url.Parse(target); err != nil || !isAllowedBirdSourceScheme(u.Scheme) {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "unsupported URL scheme"})
		return
	}
	count, loc, err := birdnet.Probe(r.Context(), target)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": classifyProbeError(err)})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":            true,
		"species_count": count,
		"latitude":      loc.Latitude,
		"longitude":     loc.Longitude,
	})
}

func isAllowedBirdSourceScheme(scheme string) bool {
	switch strings.ToLower(strings.TrimSpace(scheme)) {
	case "http", "https", "birdnetpi", "birdnetpi+https", "birdweather":
		return true
	default:
		return false
	}
}

func classifyProbeError(err error) string {
	if err == nil {
		return "could not reach bird source"
	}
	msg := strings.TrimSpace(err.Error())
	if strings.HasPrefix(msg, "BirdWeather") || strings.HasPrefix(msg, "invalid BirdWeather") {
		return msg
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		name := strings.TrimSpace(dnsErr.Name)
		lowName := strings.ToLower(name)
		if strings.HasSuffix(lowName, ".local") {
			return fmt.Sprintf("DNS lookup failed for %q. Containers usually cannot resolve .local mDNS names — enter the device's IP address instead.", name)
		}
		if name != "" && !strings.Contains(name, ".") && lowName != "localhost" {
			return fmt.Sprintf("DNS lookup failed for %q. Make sure both containers share the same Docker/Podman network, or enter the host IP address.", name)
		}
		if name != "" {
			return fmt.Sprintf("DNS lookup failed inside PerchFrame (cannot resolve %q). Check container DNS or VLAN firewall rules.", name)
		}
		return "DNS lookup failed inside PerchFrame (cannot resolve host). Check container DNS or VLAN firewall rules."
	}
	var unknownAuth x509.UnknownAuthorityError
	var hostErr x509.HostnameError
	var certInvalid x509.CertificateInvalidError
	if errors.As(err, &unknownAuth) || errors.As(err, &hostErr) || errors.As(err, &certInvalid) {
		return "TLS certificate verification failed. If your bird source uses a self-signed or LAN certificate, try http:// on your local network or verify the server certificate."
	}
	var netErr net.Error
	if errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &netErr) && netErr.Timeout()) {
		return "Connection timed out. Verify the address/port is reachable and container DNS or VLAN firewall rules allow outbound access."
	}
	low := strings.ToLower(msg)
	if strings.Contains(low, "server gave http response to https client") {
		return "HTTPS handshake failed because the server replied with plain HTTP. Try changing https:// to http://."
	}
	if strings.Contains(low, "x509:") || strings.Contains(low, "tls:") {
		return "TLS handshake or certificate verification failed. Try http:// on your local network or verify the server certificate."
	}
	if strings.Contains(low, "connection refused") {
		return "Connection refused. Make sure BirdNET-Go or BirdNET-Pi is running and listening on that port."
	}
	if strings.Contains(low, "no such host") || strings.Contains(low, "server misbehaving") {
		return "DNS lookup failed inside PerchFrame (cannot resolve host). Check container DNS or VLAN firewall rules."
	}
	if strings.Contains(low, "no route to host") || strings.Contains(low, "network is unreachable") {
		return "Network unreachable from PerchFrame. Check container networking or VLAN firewall rules."
	}
	return "could not reach bird source"
}

// allowDetection checks false_positive / dismissed status, ignored species, min_confidence, and critter mode.
func (s *Server) allowDetection(d birdnet.Detection, ignored []string, minConf int, critterMode string) bool {
	if strings.EqualFold(d.Verified, "false_positive") || strings.EqualFold(d.Verified, "dismissed") {
		return false
	}
	s.mu.RLock()
	dismissed := s.dismissedIDs[d.ID]
	s.mu.RUnlock()
	if dismissed {
		return false
	}
	if isIgnoredSpecies(ignored, d.CommonName) {
		return false
	}
	if minConf > 0 && d.Confidence > 0 && d.Confidence < minConf && !strings.EqualFold(d.Verified, "correct") && !strings.EqualFold(d.Verified, "confirmed") {
		return false
	}
	if critterMode == "hide" && isCritterSpecies(d.CommonName, d.ScientificName) {
		return false
	}
	return true
}

func (s *Server) handleState(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	now := time.Now()
	rng := r.URL.Query().Get("range")
	if rng != "7d" && rng != "all" {
		rng = "today"
	}

	frameID := sanitizeFrameID(r.URL.Query().Get("frame"))
	frame := s.getFrame(frameID)

	s.mu.RLock()
	settings := effectiveSettingsForView(s.settings)
	loc := s.location
	frames := s.listFramesLocked()
	s.mu.RUnlock()

	if loc.Latitude == 0 && loc.Longitude == 0 {
		if fetched, err := s.birdnet.FetchLocation(ctx); err == nil {
			loc = fetched
			s.mu.Lock()
			s.location = loc
			s.mu.Unlock()
		}
	}

	now = s.nowInLocationWithFrame(loc, frame.Timezone)
	todayStr := now.Format("2006-01-02")
	startDate := ""
	limit := 1000
	switch rng {
	case "today":
		startDate = todayStr
	case "7d":
		startDate = now.AddDate(0, 0, -6).Format("2006-01-02")
		limit = 1200
	case "all":
		limit = 1000
	}

	dets, err := s.birdnet.FetchDetections(ctx, limit, startDate)
	online := err == nil
	if online && !settings.SetupCompleted {
		s.mu.Lock()
		if !s.settings.SetupCompleted && !s.settingsCorrupt && s.settingsFutureSchema <= 1 {
			s.settings.SetupCompleted = true
			settings.SetupCompleted = true
			_ = s.saveSettingsFileLocked()
		}
		s.mu.Unlock()
	}
	if online && len(dets) == 0 && rng == "today" {
		// Fall back to recent detections so the frame isn't blank before dawn
		if fallback, ferr := s.birdnet.FetchDetections(ctx, 40, ""); ferr == nil {
			dets = fallback
		}
	}

	// Merge externally ingested detections (webhooks / Frigate NVR)
	var ingestSince time.Time
	switch rng {
	case "today":
		ingestSince = time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, now.Location())
	case "7d":
		ingestSince = now.AddDate(0, 0, -7)
	}
	if extra := s.ingest.List(ingestSince, 100); len(extra) > 0 {
		dets = mergeDetections(dets, extra)
	}
	normalizeDetectionsTZ(dets, now.Location())

	lifeList := s.refreshLifeList(ctx)
	if len(settings.IgnoredSpecies) > 0 {
		filteredLife := make([]birdnet.SpeciesSummary, 0, len(lifeList))
		for _, sp := range lifeList {
			if !isIgnoredSpecies(settings.IgnoredSpecies, sp.CommonName) {
				filteredLife = append(filteredLife, sp)
			}
		}
		lifeList = filteredLife
	}
	lifeByName := make(map[string]birdnet.SpeciesSummary, len(lifeList))
	for _, sp := range lifeList {
		lifeByName[strings.ToLower(strings.TrimSpace(sp.CommonName))] = sp
	}

	mediaOrder, activeMediaStyle, rotateInMin := effectiveMediaOrder(frame, now)

	// Tag critters & filter false_positive, dismissed, low-confidence, or user-ignored detections
	filterAndEnrich := func(raw []birdnet.Detection) []birdnet.Detection {
		out := make([]birdnet.Detection, 0, len(raw))
		for i := range raw {
			d := raw[i]
			if !s.allowDetection(d, settings.IgnoredSpecies, settings.MinConfidence, frame.CritterMode) {
				continue
			}
			d.IsCritter = isCritterSpecies(d.CommonName, d.ScientificName)
			if _, hasSnap := s.ingest.SnapshotURL(d.ID); hasSnap && activeMediaStyle == media.StylePhoto {
				d.PhotoURL = fmt.Sprintf("/api/ingest/snapshot/%d", d.ID)
			} else {
				d.PhotoURL = media.PhotoURLWithOrder(d.CommonName, d.ScientificName, mediaOrder)
			}
			key := strings.ToLower(strings.TrimSpace(d.CommonName))
			highConf := d.Confidence == 0 || d.Confidence >= max(settings.MinConfidence, 75) || strings.EqualFold(d.Verified, "correct") || strings.EqualFold(d.Verified, "confirmed")
			if ll, ok := lifeByName[key]; ok && ll.Count <= 1 && strings.HasPrefix(ll.FirstHeard, todayStr) && highConf {
				d.IsLifeBird = true
			}
			out = append(out, d)
		}
		return out
	}

	filteredDets := filterAndEnrich(dets)
	if len(filteredDets) == 0 && online && rng == "today" {
		// Fall back across recent history when today only has ignored/hidden species (e.g., 300 frogs)
		fallbackLimit := 250
		if len(settings.IgnoredSpecies) > 0 || frame.CritterMode == "hide" {
			fallbackLimit = 1000
		}
		if fallback, ferr := s.birdnet.FetchDetections(ctx, fallbackLimit, ""); ferr == nil && len(fallback) > 0 {
			normalizeDetectionsTZ(fallback, now.Location())
			filteredDets = filterAndEnrich(fallback)
		}
	}
	dets = filteredDets

	hourly := make([]int, 24)
	todayCount := 0
	todaySpeciesSet := make(map[string]struct{})
	for i := range dets {
		d := &dets[i]
		if d.Date == todayStr {
			key := strings.ToLower(strings.TrimSpace(d.CommonName))
			todayCount++
			todaySpeciesSet[key] = struct{}{}
			if len(d.Time) >= 2 {
				if hr, herr := strconv.Atoi(d.Time[:2]); herr == nil && hr >= 0 && hr < 24 {
					hourly[hr]++
				}
			}
		}
	}

	isYesterdayFallback := false
	aggDate := ""
	if rng == "today" {
		if todayCount > 0 {
			aggDate = todayStr
		} else if len(dets) > 0 {
			// Before dawn (0 detections today): fall back to the most recent active day
			isYesterdayFallback = true
			aggDate = dets[0].Date
		}
	}

	aggMap := make(map[string]*birdnet.SpeciesSummary)
	for i := range dets {
		d := &dets[i]
		if rng == "today" && aggDate != "" && d.Date != aggDate {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(d.CommonName))
		sp, exists := aggMap[key]
		if !exists {
			ll := lifeByName[key]
			sp = &birdnet.SpeciesSummary{
				CommonName:     d.CommonName,
				ScientificName: d.ScientificName,
				SpeciesCode:    d.SpeciesCode,
				FirstHeard:     ll.FirstHeard,
				LastHeard:      d.Timestamp,
				LastSource:     d.Source,
				LastTime:       d.Time,
				LatestID:       d.ID,
				AudioURL:       d.AudioURL,
				PhotoURL:       d.PhotoURL,
				IsLifeBird:     d.IsLifeBird,
				IsRare:         !d.IsLifeBird && !d.IsCritter && ll.Count > 0 && ll.Count <= 2,
				IsCritter:      d.IsCritter,
				FromYesterday:  isYesterdayFallback,
			}
			aggMap[key] = sp
		}
		sp.Count++
		if d.Confidence > sp.MaxConfidence {
			sp.MaxConfidence = d.Confidence
		}
	}

	// Today-First Sparse Morning Backfill: when 1..3 species have arrived today, backfill up to 4
	// slots with yesterday's recent visitors badged FromYesterday=true so multi-bird layouts never
	// cliff-drop from 15 birds to 1 bird + 3 grey placeholder boxes at 6:20 AM.
	var backfillSpecies []birdnet.SpeciesSummary
	if rng == "today" && online && len(todaySpeciesSet) >= 1 && len(todaySpeciesSet) < 4 {
		recentPool := dets
		hasPriorDay := false
		for i := range recentPool {
			if recentPool[i].Date != todayStr {
				hasPriorDay = true
				break
			}
		}
		if !hasPriorDay {
			if recentFetch, rerr := s.birdnet.FetchDetections(ctx, 80, ""); rerr == nil && len(recentFetch) > 0 {
				normalizeDetectionsTZ(recentFetch, now.Location())
				recentPool = filterAndEnrich(recentFetch)
			}
		}
		needed := 4 - len(todaySpeciesSet)
		seenBackfill := make(map[string]bool)
		for i := range recentPool {
			if len(backfillSpecies) >= needed {
				break
			}
			d := &recentPool[i]
			if d.Date == todayStr {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(d.CommonName))
			if _, todayAlready := aggMap[key]; todayAlready || seenBackfill[key] {
				continue
			}
			seenBackfill[key] = true
			ll := lifeByName[key]
			backfillSpecies = append(backfillSpecies, birdnet.SpeciesSummary{
				CommonName:     d.CommonName,
				ScientificName: d.ScientificName,
				SpeciesCode:    d.SpeciesCode,
				Count:          1,
				FirstHeard:     ll.FirstHeard,
				LastHeard:      d.Timestamp,
				MaxConfidence:  d.Confidence,
				LastSource:     d.Source,
				LastTime:       d.Time,
				LatestID:       d.ID,
				AudioURL:       d.AudioURL,
				PhotoURL:       d.PhotoURL,
				IsCritter:      d.IsCritter,
				FromYesterday:  true,
			})
		}
	}

	var species []birdnet.SpeciesSummary
	if rng == "all" {
		seenAll := make(map[string]struct{}, len(lifeList)+len(aggMap))
		species = make([]birdnet.SpeciesSummary, 0, len(lifeList)+len(aggMap))
		for _, ll := range lifeList {
			ll.IsCritter = isCritterSpecies(ll.CommonName, ll.ScientificName)
			if ll.IsCritter && frame.CritterMode == "hide" {
				continue
			}
			key := strings.ToLower(strings.TrimSpace(ll.CommonName))
			seenAll[key] = struct{}{}
			ll.PhotoURL = media.PhotoURLWithOrder(ll.CommonName, ll.ScientificName, mediaOrder)
			if ll.Count <= 1 && strings.HasPrefix(ll.FirstHeard, todayStr) {
				ll.IsLifeBird = true
			} else if !ll.IsCritter && ll.Count > 0 && ll.Count <= 2 {
				ll.IsRare = true
			}
			if rec, ok := aggMap[key]; ok {
				if rec.Count > ll.Count {
					ll.Count = rec.Count
				}
				if rec.MaxConfidence > ll.MaxConfidence {
					ll.MaxConfidence = rec.MaxConfidence
				}
				ll.LastSource = rec.LastSource
				ll.LastTime = rec.LastTime
				ll.LatestID = rec.LatestID
				ll.AudioURL = rec.AudioURL
			}
			species = append(species, ll)
		}
		// Merge any recently detected species not yet included in BirdNET-Go's lifeList summary
		for key, rec := range aggMap {
			if _, ok := seenAll[key]; !ok {
				species = append(species, *rec)
			}
		}
		sort.Slice(species, func(i, j int) bool {
			if species[i].Count != species[j].Count {
				return species[i].Count > species[j].Count
			}
			return species[i].MaxConfidence > species[j].MaxConfidence
		})
	} else {
		species = make([]birdnet.SpeciesSummary, 0, len(aggMap)+len(backfillSpecies))
		for _, sp := range aggMap {
			species = append(species, *sp)
		}
		sort.Slice(species, func(i, j int) bool {
			if species[i].Count != species[j].Count {
				return species[i].Count > species[j].Count
			}
			return species[i].MaxConfidence > species[j].MaxConfidence
		})
		if len(backfillSpecies) > 0 {
			species = append(species, backfillSpecies...)
		}
	}

	// Populate cached Wikipedia blurbs synchronously; warm missing ones in background without blocking /api/state
	var missingBlurbs [][2]string
	for i := 0; i < len(species) && i < 16; i++ {
		if b := s.media.GetCachedBlurb(species[i].CommonName, species[i].ScientificName); b != "" {
			species[i].Blurb = b
		} else {
			missingBlurbs = append(missingBlurbs, [2]string{species[i].CommonName, species[i].ScientificName})
		}
	}
	if len(missingBlurbs) > 0 {
		go func(items [][2]string) {
			if !s.blurbFetchMu.TryLock() {
				return
			}
			defer s.blurbFetchMu.Unlock()
			bgCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			for _, it := range items {
				if bgCtx.Err() != nil {
					return
				}
				_ = s.media.GetBlurb(bgCtx, it[0], it[1])
			}
		}(missingBlurbs)
	}

	streams := s.birdnet.FetchStreams(ctx)
	if len(streams) == 0 {
		seen := make(map[string]struct{})
		for _, d := range dets {
			if d.Source == "" {
				continue
			}
			if _, ok := seen[d.Source]; !ok {
				seen[d.Source] = struct{}{}
				streams = append(streams, birdnet.StreamStatus{Name: d.Source, Active: true})
			}
		}
	}
	sort.Slice(streams, func(i, j int) bool { return streams[i].Name < streams[j].Name })

	tzName := strings.TrimSpace(loc.Timezone)
	if tzName == "" || tzName == "Local" {
		tzName = now.Location().String()
	}
	_, tzOffSec := now.Zone()
	adminUnlocked := s.auth.IsAdminRequest(r)
	rawFrame := frame
	if !adminUnlocked {
		secretKeys := s.widgets.SecretConfigKeys()
		settings = redactSettingsForPublic(settings)
		frames = redactFramesForPublic(frames, secretKeys)
		frame = redactFrameForPublic(frame, secretKeys)
	}
	wxInfo := s.weather.Get(ctx, loc.Latitude, loc.Longitude)
	var latestDet *birdnet.Detection
	if len(dets) > 0 {
		latestDet = &dets[0]
	}
	resp := StateResponse{
		Version:             s.cfg.Version,
		Title:               settings.Title,
		UpdatedAt:           now.Format("3:04 PM"),
		DateLabel:           now.Format("Monday, January 2"),
		LocalHour:           now.Hour(),
		Timezone:            tzName,
		TZOffsetMin:         tzOffSec / 60,
		Range:               rng,
		IsYesterdayFallback: isYesterdayFallback,
		EnvManagedBirdNET:   s.cfg.EnvBirdNET,
		EnvManagedGo2RTC:    s.cfg.EnvGo2RTC,
		BirdNETHostPort:     s.cfg.BirdNETHostPort,
		Go2RTCHostPort:      s.cfg.Go2RTCHostPort,
		FrameID:             frame.ID,
		Frame:               frame,
		Frames:              frames,
		ActiveMediaStyle:    activeMediaStyle,
		MediaRotateInMin:    rotateInMin,
		BirdNETURL:          s.birdnet.BaseURL(),
		BirdNETOnline:       online,
		HasPIN:              s.auth.Enabled(),
		AdminUnlocked:       adminUnlocked,
		EnvManagedPIN:       s.auth.EnvManaged(),
		WallPanelEnabled:    frame.WallPanelURL != "",
		Settings:            settings,
		Weather:             wxInfo,
		Streams:             streams,
		Hourly:              hourly,
		DetectionsToday:     todayCount,
		SpeciesToday:        len(todaySpeciesSet),
		LifeListCount:       len(lifeList),
		Detections:          dets,
		Species:             species,
		Achievements:        s.evaluateAchievements(now, lifeList, species, dets, hourly, todayCount, len(todaySpeciesSet)),
		CustomPacks:         s.media.ListCustomPacks(),
		Widgets:             s.widgets.PublicList(),
		CustomWidgets:       s.evalFrameCustomWidgets(ctx, rawFrame, settings.Title, loc, latestDet, wxInfo, len(todaySpeciesSet), todayCount),
	}
	writeJSON(w, http.StatusOK, resp)
}

var (
	critterWords = map[string]bool{
		"coyote": true, "squirrel": true, "chipmunk": true, "dog": true, "cat": true,
		"frog": true, "toad": true, "cricket": true, "cicada": true, "katydid": true,
		"fox": true, "deer": true, "raccoon": true, "wolf": true, "monkey": true,
		"human": true, "engine": true, "siren": true, "fireworks": true, "gunshot": true,
		"noise": true, "treefrog": true, "peeper": true, "bullfrog": true,
	}
	critterPhrases = []string{
		"canis latrans", "canis lupus", "felis catus", "sciurus", "tamiasciurus",
		"vulpes", "odocoileus", "procyon lotor", "power tools", "domestic cat", "domestic dog",
	}
	// Bird names that contain mammal/amphibian words as standalone tokens (e.g. "Fox Sparrow").
	birdWordExceptions = []string{
		"sparrow", "bird", "egret", "heron", "hawk", "owl", "duck", "goose", "warbler",
		"thrush", "finch", "wren", "jay", "crow", "woodpecker", "flycatcher", "swallow",
	}
)

func isCritterSpecies(commonName, sciName string) bool {
	comLow := strings.ToLower(strings.TrimSpace(commonName))
	sciLow := strings.ToLower(strings.TrimSpace(sciName))
	combined := comLow + " " + sciLow

	for _, phrase := range critterPhrases {
		if strings.Contains(combined, phrase) {
			return true
		}
	}

	words := strings.FieldsFunc(comLow, func(r rune) bool {
		return !((r >= 'a' && r <= 'z') || (r >= '0' && r <= '9'))
	})
	for _, w := range words {
		for _, exc := range birdWordExceptions {
			if w == exc {
				return false
			}
		}
	}
	for _, w := range words {
		if critterWords[w] {
			return true
		}
	}
	return false
}

func (s *Server) handlePaperBIRBCatalog(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=300")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(s.media.GetPaperCatalog())
}

func (s *Server) handlePaperBIRBProp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fname := filepath.Base(r.URL.Path)
	slug := media.Slug(strings.TrimSuffix(fname, filepath.Ext(fname)))
	raw, err := s.media.GetPaperPropSVG(r.Context(), slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/svg+xml")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "sandbox")
	_, _ = w.Write(raw)
}

func (s *Server) handleClassicPerches(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(map[string]any{"perches": s.media.GetClassicPerches()})
}

func (s *Server) handleClassicPerch(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	fname := filepath.Base(r.URL.Path)
	slug := media.Slug(strings.TrimSuffix(fname, filepath.Ext(fname)))
	raw, err := s.media.GetClassicPerch(r.Context(), slug)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = w.Write(raw)
}

func (s *Server) handlePhoto(w http.ResponseWriter, r *http.Request) {
	fname := filepath.Base(r.URL.Path)
	reqSlug := media.Slug(strings.TrimSuffix(fname, filepath.Ext(fname)))
	cname := strings.TrimSpace(r.URL.Query().Get("name"))
	sname := strings.TrimSpace(r.URL.Query().Get("sci"))
	// Derive canonical cache slug from both name & sci so mismatched query pairs cannot poison a species cache entry.
	slug := reqSlug
	if cname != "" && sname != "" {
		slug = media.Slug(cname + "-" + sname)
	} else if sname != "" {
		slug = media.Slug(sname)
	} else if cname != "" {
		slug = media.Slug(cname)
	}
	orderParam := strings.TrimSpace(r.URL.Query().Get("order"))
	style := media.Style(r.URL.Query().Get("style"))
	var order []media.Style
	if orderParam != "" {
		order = media.ParseOrder(orderParam, media.StylePhoto)
	} else if style != "" {
		order = []media.Style{style}
	} else {
		s.mu.RLock()
		def := s.frames["default"]
		s.mu.RUnlock()
		order, _, _ = effectiveMediaOrder(def, time.Now())
	}

	maxW, _ := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("w")))
	raw, ctype, resolvedStyle, err := s.media.GetImageByOrderSized(r.Context(), slug, cname, sname, order, maxW)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", ctype)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if resolvedStyle != "" {
		w.Header().Set("X-PerchFrame-Style", string(resolvedStyle))
	}
	if ctype == "image/svg+xml" {
		w.Header().Set("Content-Security-Policy", "sandbox")
	}
	if len(order) > 0 && resolvedStyle != "" && resolvedStyle != order[0] {
		w.Header().Set("Cache-Control", "public, max-age=120")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=86400")
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (s *Server) handleExportEBird(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	rng := r.URL.Query().Get("range")
	if rng != "7d" && rng != "all" {
		rng = "today"
	}
	s.mu.RLock()
	loc := s.location
	title := s.settings.Title
	s.mu.RUnlock()
	now := s.nowInLocation(loc)
	startDate := now.Format("2006-01-02")
	limit := 200
	if rng == "7d" {
		startDate = now.AddDate(0, 0, -6).Format("2006-01-02")
		limit = 500
	} else if rng == "all" {
		startDate = ""
		limit = 500
	}

	dets, err := s.birdnet.FetchDetections(ctx, limit, startDate)
	if err != nil {
		extraOnly := s.ingest.List(time.Time{}, limit)
		if len(extraOnly) == 0 {
			http.Error(w, "upstream birdnet unavailable", http.StatusBadGateway)
			return
		}
		dets = extraOnly
	} else {
		var ingestSince time.Time
		if rng == "today" {
			ingestSince = time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, now.Location())
		} else if rng == "7d" {
			ingestSince = now.AddDate(0, 0, -7)
		}
		if extra := s.ingest.List(ingestSince, limit); len(extra) > 0 {
			dets = mergeDetections(dets, extra)
		}
	}
	normalizeDetectionsTZ(dets, now.Location())
	type agg struct {
		common string
		sci    string
		count  int
		date   string
		time   string
	}
	byKey := make(map[string]*agg)
	var keys []string
	for _, d := range dets {
		if isCritterSpecies(d.CommonName, d.ScientificName) {
			continue
		}
		if rng == "today" && d.Date != startDate {
			continue
		}
		k := d.Date + "|" + strings.ToLower(strings.TrimSpace(d.CommonName))
		if a, ok := byKey[k]; ok {
			a.count++
		} else {
			byKey[k] = &agg{common: d.CommonName, sci: d.ScientificName, count: 1, date: d.Date, time: d.Time}
			keys = append(keys, k)
		}
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="ebird-%s-%s.csv"`, rng, now.Format("2006-01-02")))
	cw := csv.NewWriter(w)
	latStr := ""
	lonStr := ""
	if (loc.Latitude != 0 || loc.Longitude != 0) && s.auth.IsAdminRequest(r) {
		latStr = fmt.Sprintf("%.5f", loc.Latitude)
		lonStr = fmt.Sprintf("%.5f", loc.Longitude)
	}
	for _, k := range keys {
		a := byKey[k]
		genus, sp := "", ""
		if parts := strings.Fields(a.sci); len(parts) >= 2 {
			genus, sp = parts[0], parts[1]
		}
		ebDate := a.date
		if dt, derr := time.Parse("2006-01-02", a.date); derr == nil {
			ebDate = dt.Format("01/02/2006")
		}
		_ = cw.Write([]string{
			a.common, genus, sp, strconv.Itoa(a.count),
			"Detected via BirdNET-Go", title, latStr, lonStr,
			ebDate, a.time, "", "", "Stationary", "1", "60", "N", "", "", "Exported from PerchFrame (perchframe.org)",
		})
	}
	cw.Flush()
}

func (s *Server) handleRenderPNG(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	rawFrameID := strings.TrimSpace(r.URL.Query().Get("frame"))
	frame := s.getFrame(rawFrameID)

	width, _ := strconv.Atoi(r.URL.Query().Get("w"))
	height, _ := strconv.Atoi(r.URL.Query().Get("h"))
	if width == 0 && frame.EInkWidth > 0 {
		width = frame.EInkWidth
	}
	if height == 0 && frame.EInkHeight > 0 {
		height = frame.EInkHeight
	}
	if width < 200 || width > 1600 {
		width = 800
	}
	if height < 200 || height > 1600 {
		height = 480
	}

	dither := frame.EInkDither
	if qd := r.URL.Query().Get("dither"); qd != "" {
		if strings.EqualFold(strings.TrimSpace(qd), "none") {
			dither = ""
		} else {
			dither = render.NormalizeDither(qd)
		}
	}
	format := frame.EInkFormat
	if strings.HasSuffix(strings.ToLower(r.URL.Path), ".bmp") {
		format = "bmp"
	}
	if qf := r.URL.Query().Get("format"); qf != "" {
		format = render.NormalizeFormat(qf)
	}
	format = render.NormalizeFormat(format)

	renderTheme := normalizeTheme(frame.Theme)
	if th := strings.TrimSpace(r.URL.Query().Get("theme")); th != "" {
		renderTheme = normalizeTheme(th)
	}
	paperTheme := isLightTheme(renderTheme)

	s.mu.RLock()
	ignored := append([]string(nil), s.settings.IgnoredSpecies...)
	minConf := s.settings.MinConfidence
	stTempUnit := s.settings.TempUnit
	yardTitle := s.settings.Title
	loc := s.location
	s.mu.RUnlock()

	tempUnit := normalizeTempUnit(frame.TempUnit)
	if tempUnit == "" {
		tempUnit = normalizeTempUnit(stTempUnit)
	}
	now := s.nowInLocationWithFrame(loc, frame.Timezone)
	todayStr := now.Format("2006-01-02")

	critterMode := frame.CritterMode
	if qc := strings.TrimSpace(r.URL.Query().Get("critters")); qc == "hide" || qc == "badge" || qc == "show" {
		critterMode = qc
	}

	var matched *birdnet.Detection
	var uniqueDets []birdnet.Detection
	seenSpecies := make(map[string]int) // lower common -> index in uniqueDets
	speciesTodayCount := make(map[string]int)
	todaySpecies := make(map[string]struct{})
	todayCalls := 0
	hourly := make([]int, 24)
	sourceOnline := false
	dets, fetchErr := s.birdnet.FetchDetections(ctx, 1000, "")
	if fetchErr == nil {
		sourceOnline = true
	}
	if extra := s.ingest.List(now.AddDate(0, 0, -7), 100); len(extra) > 0 {
		dets = mergeDetections(dets, extra)
	}
	if len(dets) > 0 {
		normalizeDetectionsTZ(dets, now.Location())
		for i := range dets {
			d := dets[i]
			if !s.allowDetection(d, ignored, minConf, critterMode) {
				continue
			}
			if matched == nil {
				matched = &dets[i]
			}
			low := strings.ToLower(strings.TrimSpace(d.CommonName))
			if _, ok := seenSpecies[low]; !ok && len(uniqueDets) < 10 {
				seenSpecies[low] = len(uniqueDets)
				uniqueDets = append(uniqueDets, d)
			}
			if d.Date == todayStr {
				todayCalls++
				speciesTodayCount[low]++
				todaySpecies[low] = struct{}{}
				if len(d.Time) >= 2 {
					if h, herr := strconv.Atoi(d.Time[:2]); herr == nil && h >= 0 && h < 24 {
						hourly[h]++
					}
				}
			}
		}
	}

	wxInfo := weather.Info{}
	headerRight := now.Format("Mon Jan 2")
	if loc.Latitude != 0 || loc.Longitude != 0 {
		if wx := s.weather.Get(ctx, loc.Latitude, loc.Longitude); wx.Available {
			wxInfo = wx
			if strings.EqualFold(tempUnit, "C") {
				headerRight = fmt.Sprintf("%s - %dC %s", now.Format("Mon Jan 2"), wx.TempC, wx.Condition)
			} else {
				headerRight = fmt.Sprintf("%s - %dF %s", now.Format("Mon Jan 2"), wx.TempF, wx.Condition)
			}
		}
	}
	statsLine := ""
	if todayCalls > 0 {
		callsWord := "CALLS"
		if todayCalls == 1 {
			callsWord = "CALL"
		}
		statsLine = fmt.Sprintf("%d SPECIES TODAY - %d %s", len(todaySpecies), todayCalls, callsWord)
	}

	captionTitle := ""
	captionSub := ""
	sciName := ""
	badgeLine := ""
	var traitLines []string
	factNote := ""
	cacheRev := media.CacheRevision()
	etagKey := fmt.Sprintf("empty|%dx%d|%s|%s|%s|%s|%s", width, height, renderTheme, dither, format, statsLine, cacheRev)
	if matched != nil {
		captionTitle = matched.CommonName
		sciName = matched.ScientificName
		if matched.Time != "" {
			captionSub = matched.Time
		} else if matched.Timestamp != "" {
			captionSub = matched.Timestamp
		}
		if matched.Source != "" {
			if captionSub != "" {
				captionSub += " - " + matched.Source
			} else {
				captionSub = matched.Source
			}
		}
		if matched.Confidence > 0 {
			badgeLine = fmt.Sprintf("%d%% MATCH - %s", matched.Confidence, captionSub)
		} else {
			badgeLine = captionSub
		}
		activeStyleKey := strings.TrimSpace(r.URL.Query().Get("style"))
		if activeStyleKey == "" {
			activeStyleKey = string(frame.ActiveMediaStyle)
		}
		if activeStyleKey == "" {
			activeStyleKey = string(frame.MediaStyle)
		}
		etagKey = fmt.Sprintf("%d|%s|%s|%dx%d|%s|%s|%s|%s|%s|%s|%s", matched.ID, matched.CommonName, matched.Timestamp, width, height, renderTheme, dither, format, activeStyleKey, statsLine, headerRight, cacheRev)
	}

	isNight := frame.NightMode != "off" && isFrameNightNow(now, frame, wxInfo)
	isPreviewReq := r.URL.Query().Get("preview") == "1"

	unrotatedUnique := append([]birdnet.Detection(nil), uniqueDets...)
	var activeGridLayout *widgets.FrameLayout
	layoutSig := ""
	heroOffset := 0
	var customOutputs map[string]widgets.RenderedCustom
	if frame.Layout != nil {
		slides := frame.Layout.EffectiveGridSlides()
		if len(slides) > 0 {
			slideIdx := 0
			if qs := strings.TrimSpace(r.URL.Query().Get("slide")); qs != "" {
				if n, err := strconv.Atoi(qs); err == nil && n >= 0 {
					slideIdx = n % len(slides)
					heroOffset = n
				}
				if qh := strings.TrimSpace(r.URL.Query().Get("hero")); qh != "" {
					if hn, herr := strconv.Atoi(qh); herr == nil && hn >= 0 {
						heroOffset = hn
					}
				}
			} else {
				dataSig := "empty"
				if matched != nil {
					dataSig = fmt.Sprintf("%d|%s|%s", matched.ID, matched.CommonName, matched.Timestamp)
				}
				slideIdx, heroOffset = s.nextEInkSlideState(frame.ID, slides, frame.Layout.Order == "random", !isPreviewReq && !isNight, dataSig, frame.EInkRotateMode, len(uniqueDets))
			}
			activeGridLayout = frame.Layout.GridSlideLayout(slideIdx)
			if len(uniqueDets) > 1 && isSingleAutoHeroSlide(activeGridLayout) {
				rot := heroOffset % len(uniqueDets)
				if rot > 0 {
					rotated := make([]birdnet.Detection, len(uniqueDets))
					copy(rotated, uniqueDets[rot:])
					copy(rotated[len(uniqueDets)-rot:], uniqueDets[:rot])
					uniqueDets = rotated
					matched = &uniqueDets[0]
					captionTitle = matched.CommonName
				}
			}
			layoutSig = fmt.Sprintf("s%d-h%d-%s", slideIdx, heroOffset, activeGridLayout.LayoutSig())
			if activeGridLayout.HasClockTile() {
				layoutSig += "-" + now.Format("15:04")
			}
			customOutputs = s.evalLayoutCustomWidgets(ctx, activeGridLayout, yardTitle, loc, matched, wxInfo, len(todaySpecies), todayCalls)
			if len(customOutputs) > 0 {
				if rawC, cerr := json.Marshal(customOutputs); cerr == nil {
					csum := sha256.Sum256(rawC)
					layoutSig += "-" + hex.EncodeToString(csum[:4])
				}
			}
		}
	}
	etagKey += "|" + layoutSig

	activePollStyle := frame.ActiveMediaStyle
	if activePollStyle == "" {
		activePollStyle = frame.MediaStyle
	}

	sum := sha256.Sum256([]byte(etagKey))
	etag := `"pf-` + hex.EncodeToString(sum[:8]) + `"`
	refreshSec := frame.EInkRefreshSec
	if refreshSec < 60 || refreshSec > 86400 {
		refreshSec = 900
	}
	w.Header().Set("X-PerchFrame-Refresh", strconv.Itoa(refreshSec))
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if inm := strings.TrimSpace(r.Header.Get("If-None-Match")); inm != "" && (inm == etag || inm == "W/"+etag) {
		if rawFrameID != "" && !isPreviewReq {
			s.recordEInkPoll(rawFrameID, captionTitle, string(activePollStyle))
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "no-cache")
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if rawFrameID != "" && !isPreviewReq {
		s.recordEInkPoll(rawFrameID, captionTitle, string(activePollStyle))
	}

	order := []media.Style{}
	if qs := strings.TrimSpace(r.URL.Query().Get("style")); qs != "" {
		st := media.NormalizeStyle(media.Style(qs))
		if st != media.StyleClassic {
			order = append(order, st)
		}
	}
	if frame.ActiveMediaStyle != "" && frame.ActiveMediaStyle != media.StyleClassic {
		order = append(order, frame.ActiveMediaStyle)
	}
	for _, st := range frame.MediaPriority {
		if st == media.StylePaperBIRB || st == media.StyleIllustrated || st == media.StylePhoto || media.IsCustomPackStyle(st) {
			order = append(order, st)
		}
	}
	if len(order) == 0 {
		order = []media.Style{media.StylePaperBIRB, media.StyleIllustrated, media.StylePhoto}
	}
	if activeGridLayout != nil && strings.TrimSpace(activeGridLayout.MediaStyle) != "" {
		slideStyle := media.Style(strings.ToLower(strings.TrimSpace(activeGridLayout.MediaStyle)))
		if slideStyle != media.StyleClassic {
			pinned := []media.Style{slideStyle}
			for _, st := range order {
				if st != slideStyle {
					pinned = append(pinned, st)
				}
			}
			order = pinned
		}
	}

	if activeGridLayout != nil && len(activeGridLayout.Tiles) > 0 {
		gridBirds := make([]render.GridBird, 0, len(uniqueDets))
		for i, d := range uniqueDets {
			low := strings.ToLower(strings.TrimSpace(d.CommonName))
			gb := render.GridBird{
				CommonName:     d.CommonName,
				ScientificName: d.ScientificName,
				Confidence:     d.Confidence,
				Time:           d.Time,
				Source:         d.Source,
				Count:          speciesTodayCount[low],
			}
			if i < 10 {
				slug := media.Slug(d.CommonName)
				if raw, _, _, ierr := s.media.GetImageByOrderSized(ctx, slug, d.CommonName, d.ScientificName, order, 1024); ierr == nil {
					gb.ImageBytes = raw
				}
			}
			if i == 0 {
				gb.Traits, gb.Note = s.populateGridBirdFacts(ctx, d.CommonName, d.ScientificName)
			}
			gridBirds = append(gridBirds, gb)
		}
		logBirds := make([]render.GridBird, 0, len(unrotatedUnique))
		for _, d := range unrotatedUnique {
			low := strings.ToLower(strings.TrimSpace(d.CommonName))
			logBirds = append(logBirds, render.GridBird{
				CommonName:     d.CommonName,
				ScientificName: d.ScientificName,
				Confidence:     d.Confidence,
				Time:           d.Time,
				Source:         d.Source,
				Count:          speciesTodayCount[low],
			})
		}
		wxSun := ""
		if wxInfo.Sunrise != "" || wxInfo.Sunset != "" {
			wxSun = strings.TrimSpace("SUN " + wxInfo.Sunrise + " - " + wxInfo.Sunset)
		}
		tempC := int(math.Round(float64(wxInfo.TempF-32) * 5.0 / 9.0))
		outBytes, contentType, err := render.ComposeGrid(render.GridData{
			Width:         width,
			Height:        height,
			Theme:         renderTheme,
			PaperTheme:    paperTheme,
			Dither:        dither,
			Format:        format,
			Layout:        activeGridLayout,
			YardTitle:     yardTitle,
			SourceOnline:  sourceOnline,
			Time12:        now.Format("3:04 PM"),
			Time24:        now.Format("15:04"),
			DateText:      now.Format("Mon Jan 2"),
			WeatherTempF:  wxInfo.TempF,
			WeatherTempC:  tempC,
			TempUnit:      tempUnit,
			WeatherCond:   wxInfo.Condition,
			WeatherSun:    wxSun,
			WeatherAvail:  wxInfo.Available,
			TodaySpecies:  len(todaySpecies),
			TodayCalls:    todayCalls,
			HourlyCounts:  hourly,
			Birds:         gridBirds,
			LogBirds:      logBirds,
			CustomOutputs: customOutputs,
		})
		if err != nil {
			http.Error(w, "render failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(outBytes)
		return
	}

	var imgBytes []byte
	if matched != nil {
		facts := s.media.GetSpeciesFacts(ctx, matched.CommonName, matched.ScientificName)
		if facts.Habitat != "" {
			traitLines = append(traitLines, "HABITAT: "+facts.Habitat)
		}
		if facts.Diet != "" {
			traitLines = append(traitLines, "DIET: "+facts.Diet)
		}
		if facts.Size != "" {
			traitLines = append(traitLines, "SIZE: "+facts.Size)
		}
		factNote = facts.Note

		slug := media.Slug(matched.CommonName)
		if raw, _, _, ierr := s.media.GetImageByOrderSized(ctx, slug, matched.CommonName, matched.ScientificName, order, 1280); ierr == nil {
			imgBytes = raw
		}
	}

	outBytes, contentType, err := render.ComposeSnapshotOptions(imgBytes, render.Options{
		Width:          width,
		Height:         height,
		Theme:          renderTheme,
		PaperTheme:     paperTheme,
		Title:          captionTitle,
		Subtitle:       captionSub,
		ScientificName: sciName,
		YardTitle:      yardTitle,
		HeaderRight:    headerRight,
		BadgeLine:      badgeLine,
		TraitLines:     traitLines,
		Note:           factNote,
		StatsLine:      statsLine,
		Dither:         dither,
		Format:         format,
	})
	if err != nil {
		http.Error(w, "render failed", http.StatusInternalServerError)
		return
	}
	// Avoid caching a caption-only fallback if upstream art fetch failed on a cold cache.
	if matched != nil && len(imgBytes) == 0 {
		w.Header().Set("Cache-Control", "no-store")
	} else {
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "no-cache")
	}
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(outBytes)
}

func (s *Server) handleAudio(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/api/audio/")
	id, err := strconv.ParseInt(strings.Trim(idStr, "/"), 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid detection id", http.StatusBadRequest)
		return
	}
	s.birdnet.ProxyAudio(r.Context(), w, r, id)
}

func (s *Server) handleDetectionAction(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireSameOriginWrite(w, r) {
		return
	}
	parts := strings.Split(strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/detections/"), "/"), "/")
	if len(parts) != 2 {
		http.NotFound(w, r)
		return
	}
	id, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || id <= 0 {
		http.Error(w, "invalid detection id", http.StatusBadRequest)
		return
	}
	action := parts[1]

	if s.auth.Enabled() && !s.auth.IsAdminRequest(r) {
		var body struct {
			PIN string `json:"pin"`
		}
		_ = decodeJSON(w, r, &body)
		if err := s.auth.Verify(body.PIN); err != nil {
			code := http.StatusForbidden
			if err == auth.ErrRateLimited {
				code = http.StatusTooManyRequests
			}
			writeJSON(w, code, map[string]any{"error": err.Error(), "auth_required": true})
			return
		}
		s.auth.IssueCookieForRequest(w, r)
	}

	switch action {
	case "verify":
		s.mu.Lock()
		_ = s.setDismissedIDLocked(id, false)
		s.mu.Unlock()
		upstreamErr := s.birdnet.VerifyDetection(r.Context(), id)
		s.birdnet.InvalidateCache()
		writeJSON(w, http.StatusOK, map[string]any{
			"status":   "verified",
			"id":       id,
			"upstream": upstreamErr == nil,
		})
	case "dismiss":
		s.mu.Lock()
		_ = s.setDismissedIDLocked(id, true)
		s.mu.Unlock()
		upstreamErr := s.birdnet.DismissDetection(r.Context(), id)
		s.birdnet.InvalidateCache()
		writeJSON(w, http.StatusOK, map[string]any{
			"status":   "dismissed",
			"id":       id,
			"upstream": upstreamErr == nil,
		})
	default:
		http.NotFound(w, r)
	}
}

func isSingleAutoHeroSlide(l *widgets.FrameLayout) bool {
	if l == nil {
		return false
	}
	heroes := 0
	autoSlot := false
	for _, t := range l.Tiles {
		if t.Type == "bird_hero" {
			heroes++
			rawSlot := "auto"
			if t.Config != nil {
				if sv, ok := t.Config["slot"].(string); ok && strings.TrimSpace(sv) != "" {
					rawSlot = strings.TrimSpace(sv)
				}
			}
			if strings.EqualFold(rawSlot, "auto") {
				autoSlot = true
			}
		}
	}
	return heroes == 1 && autoSlot
}

func (s *Server) populateGridBirdFacts(ctx context.Context, commonName, sciName string) (traits []string, note string) {
	facts := s.media.GetSpeciesFacts(ctx, commonName, sciName)
	if facts.Habitat != "" {
		traits = append(traits, "HABITAT: "+facts.Habitat)
	}
	if facts.Diet != "" {
		traits = append(traits, "DIET: "+facts.Diet)
	}
	if facts.Size != "" {
		traits = append(traits, "SIZE: "+facts.Size)
	}
	if len(traits) == 0 {
		if facts.Family != "" {
			traits = append(traits, "FAMILY: "+facts.Family)
		}
		if facts.Season != "" {
			traits = append(traits, "SEASON: "+facts.Season)
		}
		if facts.Conservation != "" {
			traits = append(traits, "STATUS: "+facts.Conservation)
		}
	}
	note = facts.Note
	if note == "" {
		note = s.media.GetCachedBlurb(commonName, sciName)
	}
	return traits, note
}

// nextEInkSlideState returns the active slide index and visitor-deck index for an E-Ink frame.
// In default "smart" battery mode, quiet wakeups with no new detections keep the same slide and
// hero index (unless an explicit slide DurationSec window elapsed) so E-Ink returns HTTP 304
// and skips screen flashes. Unregistered ?frame= query values share the "default" key to prevent map growth.
func (s *Server) nextEInkSlideState(frameID string, slides []widgets.Slide, randomOrder bool, advance bool, dataSig, rotateMode string, speciesCount int) (slideIdx, heroIdx int) {
	numSlides := len(slides)
	if numSlides <= 0 {
		return 0, 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if frameID == "" {
		frameID = "default"
	} else if _, registered := s.frames[frameID]; !registered {
		frameID = "default"
	}

	isEligible := func(i int) bool {
		mb := slides[i].MinBirds
		return mb <= 0 || speciesCount == 0 || speciesCount >= mb
	}
	nextEligible := func(cur int) int {
		if numSlides <= 1 {
			return 0
		}
		for step := 1; step <= numSlides; step++ {
			cand := (cur + step) % numSlides
			if isEligible(cand) {
				return cand
			}
		}
		return cur % numSlides
	}

	idx := s.einkSlideIdx[frameID] % numSlides
	if !isEligible(idx) {
		idx = nextEligible(idx)
	}
	hIdx := s.einkHeroIdx[frameID]
	if !advance {
		return idx, hIdx
	}

	now := time.Now()
	last, seenBefore := s.einkSlideAt[frameID]
	if !seenBefore {
		s.einkSlideIdx[frameID] = idx
		s.einkHeroIdx[frameID] = hIdx
		s.einkSlideAt[frameID] = now
		s.einkLastDataSig[frameID] = dataSig
		return idx, hIdx
	}
	if now.Sub(last) < 3*time.Second {
		return idx, hIdx
	}

	prevSig := s.einkLastDataSig[frameID]
	dataChanged := dataSig != "" && prevSig != "" && dataSig != prevSig
	durElapsed := false
	if slides[idx].DurationSec > 0 && now.Sub(last) >= time.Duration(slides[idx].DurationSec)*time.Second {
		durElapsed = true
	}

	shouldAdvance := rotateMode == "every_poll" || dataChanged || durElapsed
	if shouldAdvance {
		hIdx++
		if numSlides > 1 {
			if randomOrder {
				step := 1 + int(now.UnixNano()%int64(numSlides-1))
				cand := (idx + step) % numSlides
				if isEligible(cand) {
					idx = cand
				} else {
					idx = nextEligible(idx)
				}
			} else {
				idx = nextEligible(idx)
			}
		}
		s.einkSlideIdx[frameID] = idx
		s.einkHeroIdx[frameID] = hIdx
		s.einkSlideAt[frameID] = now
	}
	if dataSig != "" {
		s.einkLastDataSig[frameID] = dataSig
	}
	return idx, hIdx
}

// handleRenderPreview renders a draft FrameLayout slide directly as PNG for the Frame Builder Studio.
func (s *Server) handleRenderPreview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireSameOriginWrite(w, r) || !s.requireAdmin(w, r) {
		return
	}
	var req struct {
		FrameID  string               `json:"frame_id"`
		Width    int                  `json:"width"`
		Height   int                  `json:"height"`
		Theme    string               `json:"theme"`
		Dither   string               `json:"dither"`
		Layout   *widgets.FrameLayout `json:"layout"`
		SlideIdx int                  `json:"slide_idx"`
	}
	if err := decodeJSON(w, r, &req); err != nil || req.Layout == nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "layout is required"})
		return
	}
	norm := widgets.NormalizeLayout(req.Layout)
	var placeholderCustom map[string]widgets.RenderedCustom
	activeSlide := norm.SlideLayout(req.SlideIdx)
	if activeSlide == nil || len(activeSlide.Tiles) == 0 {
		msg := "Add a widget to preview on E-Ink"
		slides := norm.EffectiveSlides()
		if req.SlideIdx >= 0 && req.SlideIdx < len(slides) && !slides[req.SlideIdx].IsCustomSlide() {
			msg = "Interactive live view - skipped on E-Ink hardware"
		}
		activeSlide = &widgets.FrameLayout{
			Cols:    widgets.DefaultCols,
			Rows:    widgets.DefaultRows,
			Overlay: widgets.OverlayConfig{Enabled: true, ShowTitle: true},
			Tiles: []widgets.Tile{
				{ID: "empty_hint", Type: "_preview_notice", X: 1, Y: 2, W: 10, H: 4, Surface: "card", ShowHeader: true},
			},
		}
		placeholderCustom = map[string]widgets.RenderedCustom{
			"empty_hint": {Kicker: "E-INK PREVIEW", Value: "NO E-INK TILES", Subtitle: msg},
		}
	}
	width := req.Width
	height := req.Height
	if width < 200 || width > 2400 {
		width = 800
	}
	if height < 200 || height > 2400 {
		height = 480
	}
	renderTheme := normalizeTheme(req.Theme)
	paperTheme := isLightTheme(renderTheme)
	dither := req.Dither
	if dither == "" {
		dither = "none"
	}

	ctx := r.Context()
	frame := s.getFrame(req.FrameID)
	s.mu.RLock()
	yardTitle := s.settings.Title
	loc := s.location
	ignored := append([]string(nil), s.settings.IgnoredSpecies...)
	s.mu.RUnlock()

	now := s.nowInLocation(loc)
	todayStr := now.Format("2006-01-02")
	var matched *birdnet.Detection
	var uniqueDets []birdnet.Detection
	seenSpecies := make(map[string]int)
	speciesTodayCount := make(map[string]int)
	todaySpecies := make(map[string]struct{})
	todayCalls := 0
	hourly := make([]int, 24)
	sourceOnline := false

	dets, fetchErr := s.birdnet.FetchDetections(ctx, 1000, "")
	if fetchErr == nil {
		sourceOnline = true
	}
	if extra := s.ingest.List(now.AddDate(0, 0, -7), 100); len(extra) > 0 {
		dets = mergeDetections(dets, extra)
	}
	if len(dets) > 0 {
		normalizeDetectionsTZ(dets, now.Location())
		for i := range dets {
			d := dets[i]
			if isIgnoredSpecies(ignored, d.CommonName) {
				continue
			}
			if frame.CritterMode == "hide" && isCritterSpecies(d.CommonName, d.ScientificName) {
				continue
			}
			if matched == nil {
				matched = &dets[i]
			}
			low := strings.ToLower(strings.TrimSpace(d.CommonName))
			if _, ok := seenSpecies[low]; !ok && len(uniqueDets) < 10 {
				seenSpecies[low] = len(uniqueDets)
				uniqueDets = append(uniqueDets, d)
			}
			if d.Date == todayStr {
				todayCalls++
				speciesTodayCount[low]++
				todaySpecies[low] = struct{}{}
				if len(d.Time) >= 2 {
					if h, herr := strconv.Atoi(d.Time[:2]); herr == nil && h >= 0 && h < 24 {
						hourly[h]++
					}
				}
			}
		}
	}

	order := []media.Style{}
	if frame.ActiveMediaStyle != "" && frame.ActiveMediaStyle != media.StyleClassic {
		order = append(order, frame.ActiveMediaStyle)
	}
	for _, st := range frame.MediaPriority {
		if st == media.StylePaperBIRB || st == media.StyleIllustrated || st == media.StylePhoto || media.IsCustomPackStyle(st) {
			order = append(order, st)
		}
	}
	if len(order) == 0 {
		order = []media.Style{media.StylePaperBIRB, media.StyleIllustrated, media.StylePhoto}
	}
	if activeSlide != nil && strings.TrimSpace(activeSlide.MediaStyle) != "" {
		slideStyle := media.Style(strings.ToLower(strings.TrimSpace(activeSlide.MediaStyle)))
		if slideStyle != media.StyleClassic {
			pinned := []media.Style{slideStyle}
			for _, st := range order {
				if st != slideStyle {
					pinned = append(pinned, st)
				}
			}
			order = pinned
		}
	}

	gridBirds := make([]render.GridBird, 0, len(uniqueDets))
	for i, d := range uniqueDets {
		low := strings.ToLower(strings.TrimSpace(d.CommonName))
		gb := render.GridBird{
			CommonName:     d.CommonName,
			ScientificName: d.ScientificName,
			Confidence:     d.Confidence,
			Time:           d.Time,
			Source:         d.Source,
			Count:          speciesTodayCount[low],
		}
		if i < 10 {
			slug := media.Slug(d.CommonName)
			if raw, _, _, ierr := s.media.GetImageByOrderSized(ctx, slug, d.CommonName, d.ScientificName, order, 1024); ierr == nil {
				gb.ImageBytes = raw
			}
		}
		if i == 0 {
			gb.Traits, gb.Note = s.populateGridBirdFacts(ctx, d.CommonName, d.ScientificName)
		}
		gridBirds = append(gridBirds, gb)
	}

	wxInfo := weather.Info{}
	if loc.Latitude != 0 || loc.Longitude != 0 {
		wxInfo = s.weather.Get(ctx, loc.Latitude, loc.Longitude)
	}
	wxSun := ""
	if wxInfo.Sunrise != "" || wxInfo.Sunset != "" {
		wxSun = strings.TrimSpace("SUN " + wxInfo.Sunrise + " - " + wxInfo.Sunset)
	}
	tempC := int(math.Round(float64(wxInfo.TempF-32) * 5.0 / 9.0))
	customOutputs := placeholderCustom
	if customOutputs == nil {
		customOutputs = s.evalLayoutCustomWidgets(ctx, activeSlide, yardTitle, loc, matched, wxInfo, len(todaySpecies), todayCalls)
	}

	outBytes, contentType, err := render.ComposeGrid(render.GridData{
		Width:         width,
		Height:        height,
		Theme:         renderTheme,
		PaperTheme:    paperTheme,
		Dither:        dither,
		Format:        "png",
		Layout:        activeSlide,
		YardTitle:     yardTitle,
		SourceOnline:  sourceOnline,
		Time12:        now.Format("3:04 PM"),
		Time24:        now.Format("15:04"),
		DateText:      now.Format("Mon Jan 2"),
		WeatherTempF:  wxInfo.TempF,
		WeatherTempC:  tempC,
		WeatherCond:   wxInfo.Condition,
		WeatherSun:    wxSun,
		WeatherAvail:  wxInfo.Available,
		TodaySpecies:  len(todaySpecies),
		TodayCalls:    todayCalls,
		HourlyCounts:  hourly,
		Birds:         gridBirds,
		CustomOutputs: customOutputs,
	})
	if err != nil {
		http.Error(w, "render preview failed", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(outBytes)
}
