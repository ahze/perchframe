package api

import (
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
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
		writeJSON(w, http.StatusOK, map[string]any{"ok": false, "error": "could not reach bird source"})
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
	settings := s.settings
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

	now = s.nowInLocation(loc)
	todayStr := now.Format("2006-01-02")
	startDate := ""
	limit := 250
	switch rng {
	case "today":
		startDate = todayStr
		if len(settings.IgnoredSpecies) > 0 || frame.CritterMode == "hide" {
			limit = 1000
		}
	case "7d":
		startDate = now.AddDate(0, 0, -6).Format("2006-01-02")
		limit = 400
		if len(settings.IgnoredSpecies) > 0 || frame.CritterMode == "hide" {
			limit = 1200
		}
	case "all":
		limit = 200
		if len(settings.IgnoredSpecies) > 0 || frame.CritterMode == "hide" {
			limit = 1000
		}
	}

	dets, err := s.birdnet.FetchDetections(ctx, limit, startDate)
	online := err == nil
	if online && !settings.SetupCompleted {
		s.mu.Lock()
		if !s.settings.SetupCompleted {
			s.settings.SetupCompleted = true
			settings.SetupCompleted = true
			if raw, merr := json.MarshalIndent(s.settings, "", "  "); merr == nil {
				_ = atomicWriteFile(s.settingsPath, raw)
			}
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

	// Tag critters & optionally hide non-bird or user-ignored detections
	filterAndEnrich := func(raw []birdnet.Detection) []birdnet.Detection {
		out := make([]birdnet.Detection, 0, len(raw))
		for i := range raw {
			d := raw[i]
			if isIgnoredSpecies(settings.IgnoredSpecies, d.CommonName) {
				continue
			}
			d.IsCritter = isCritterSpecies(d.CommonName, d.ScientificName)
			if d.IsCritter && frame.CritterMode == "hide" {
				continue
			}
			if _, hasSnap := s.ingest.SnapshotURL(d.ID); hasSnap && activeMediaStyle == media.StylePhoto {
				d.PhotoURL = fmt.Sprintf("/api/ingest/snapshot/%d", d.ID)
			} else {
				d.PhotoURL = media.PhotoURLWithOrder(d.CommonName, d.ScientificName, mediaOrder)
			}
			key := strings.ToLower(strings.TrimSpace(d.CommonName))
			if ll, ok := lifeByName[key]; ok && ll.Count <= 1 && strings.HasPrefix(ll.FirstHeard, todayStr) {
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
			}
			aggMap[key] = sp
		}
		sp.Count++
		if d.Confidence > sp.MaxConfidence {
			sp.MaxConfidence = d.Confidence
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
		species = make([]birdnet.SpeciesSummary, 0, len(aggMap))
		for _, sp := range aggMap {
			species = append(species, *sp)
		}
		sort.Slice(species, func(i, j int) bool {
			if species[i].Count != species[j].Count {
				return species[i].Count > species[j].Count
			}
			return species[i].MaxConfidence > species[j].MaxConfidence
		})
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
			bgCtx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			for _, it := range items {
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
	w.Header().Set("Cache-Control", "public, max-age=86400")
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
		http.Error(w, "upstream birdnet unavailable", http.StatusBadGateway)
		return
	}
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
	if loc.Latitude != 0 || loc.Longitude != 0 {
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

	paperTheme := isLightTheme(frame.Theme)
	if th := strings.TrimSpace(r.URL.Query().Get("theme")); th != "" {
		paperTheme = isLightTheme(th)
	}

	s.mu.RLock()
	ignored := append([]string(nil), s.settings.IgnoredSpecies...)
	yardTitle := s.settings.Title
	loc := s.location
	s.mu.RUnlock()

	now := s.nowInLocation(loc)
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
	if dets, err := s.birdnet.FetchDetections(ctx, 1000, ""); err == nil {
		sourceOnline = true
		normalizeDetectionsTZ(dets, now.Location())
		for i := range dets {
			d := dets[i]
			if isIgnoredSpecies(ignored, d.CommonName) {
				continue
			}
			if critterMode == "hide" && isCritterSpecies(d.CommonName, d.ScientificName) {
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
	if matched == nil {
		if dets, err := s.birdnet.FetchDetections(ctx, 1000, "7d"); err == nil {
			normalizeDetectionsTZ(dets, now.Location())
			for i := range dets {
				d := dets[i]
				if isIgnoredSpecies(ignored, d.CommonName) {
					continue
				}
				if critterMode == "hide" && isCritterSpecies(d.CommonName, d.ScientificName) {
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
			}
		}
	}

	wxInfo := weather.Info{}
	headerRight := now.Format("Mon Jan 2")
	if loc.Latitude != 0 || loc.Longitude != 0 {
		if wx := s.weather.Get(ctx, loc.Latitude, loc.Longitude); wx.Available {
			wxInfo = wx
			headerRight = fmt.Sprintf("%s - %dF %s", now.Format("Mon Jan 2"), wx.TempF, wx.Condition)
		}
	}
	statsLine := ""
	if todayCalls > 0 {
		statsLine = fmt.Sprintf("%d SPECIES TODAY - %d CALLS", len(todaySpecies), todayCalls)
	}

	captionTitle := ""
	captionSub := ""
	sciName := ""
	badgeLine := ""
	var traitLines []string
	factNote := ""
	cacheRev := media.CacheRevision()
	etagKey := fmt.Sprintf("empty|%dx%d|%v|%s|%s|%s|%s", width, height, paperTheme, dither, format, statsLine, cacheRev)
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
		etagKey = fmt.Sprintf("%d|%s|%s|%dx%d|%v|%s|%s|%s|%s|%s|%s", matched.ID, matched.CommonName, matched.Timestamp, width, height, paperTheme, dither, format, activeStyleKey, statsLine, headerRight, cacheRev)
	}

	var activeGridLayout *widgets.FrameLayout
	layoutSig := ""
	var customOutputs map[string]widgets.RenderedCustom
	if frame.Layout != nil {
		slides := frame.Layout.EffectiveGridSlides()
		if len(slides) > 0 {
			slideIdx := 0
			if qs := strings.TrimSpace(r.URL.Query().Get("slide")); qs != "" {
				if n, err := strconv.Atoi(qs); err == nil && n >= 0 {
					slideIdx = n % len(slides)
				}
			} else if len(slides) > 1 {
				slideIdx = s.nextEInkSlide(rawFrameID, len(slides), r.URL.Query().Get("preview") != "1")
			}
			activeGridLayout = frame.Layout.GridSlideLayout(slideIdx)
			layoutSig = fmt.Sprintf("s%d-%s", slideIdx, activeGridLayout.LayoutSig())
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

	if rawFrameID != "" && r.URL.Query().Get("preview") != "1" {
		s.recordEInkPoll(rawFrameID, captionTitle, string(frame.MediaStyle))
	}

	sum := sha256.Sum256([]byte(etagKey))
	etag := `"pf-` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if inm := strings.TrimSpace(r.Header.Get("If-None-Match")); inm != "" && (inm == etag || inm == "W/"+etag) {
		w.Header().Set("ETag", etag)
		w.Header().Set("Cache-Control", "public, max-age=60")
		w.WriteHeader(http.StatusNotModified)
		return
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
				facts := s.media.GetSpeciesFacts(ctx, d.CommonName, d.ScientificName)
				if facts.Habitat != "" {
					gb.Traits = append(gb.Traits, "HABITAT: "+facts.Habitat)
				}
				if facts.Diet != "" {
					gb.Traits = append(gb.Traits, "DIET: "+facts.Diet)
				}
				if facts.Size != "" {
					gb.Traits = append(gb.Traits, "SIZE: "+facts.Size)
				}
				gb.Note = facts.Note
			}
			gridBirds = append(gridBirds, gb)
		}
		wxSun := ""
		if wxInfo.Sunrise != "" || wxInfo.Sunset != "" {
			wxSun = strings.TrimSpace("SUN " + wxInfo.Sunrise + " - " + wxInfo.Sunset)
		}
		tempC := int(math.Round(float64(wxInfo.TempF-32) * 5.0 / 9.0))
		outBytes, contentType, err := render.ComposeGrid(render.GridData{
			Width:         width,
			Height:        height,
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
			http.Error(w, "render failed", http.StatusInternalServerError)
			return
		}
		w.Header().Set("ETag", etag)
		if frame.Layout != nil && len(frame.Layout.EffectiveGridSlides()) > 1 && strings.TrimSpace(r.URL.Query().Get("slide")) == "" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=60")
		}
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
		w.Header().Set("Cache-Control", "public, max-age=60")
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
		s.auth.IssueCookie(w)
	}

	switch action {
	case "verify":
		if err := s.birdnet.VerifyDetection(r.Context(), id); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		s.birdnet.InvalidateCache()
		writeJSON(w, http.StatusOK, map[string]any{"status": "verified", "id": id})
	case "dismiss":
		if err := s.birdnet.DismissDetection(r.Context(), id); err != nil {
			writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
			return
		}
		s.birdnet.InvalidateCache()
		writeJSON(w, http.StatusOK, map[string]any{"status": "dismissed", "id": id})
	default:
		http.NotFound(w, r)
	}
}

// nextEInkSlide returns the active slide index for an E-Ink frame and optionally advances it
// per device poll (with a 10s debounce so rapid retries do not skip slides).
func (s *Server) nextEInkSlide(frameID string, numSlides int, advance bool) int {
	if numSlides <= 1 {
		return 0
	}
	if frameID == "" {
		frameID = "default"
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := s.einkSlideIdx[frameID] % numSlides
	if advance {
		now := time.Now()
		if last, ok := s.einkSlideAt[frameID]; !ok || now.Sub(last) >= 3*time.Second {
			if ok {
				idx = (idx + 1) % numSlides
			}
			s.einkSlideIdx[frameID] = idx
			s.einkSlideAt[frameID] = now
		}
	}
	return idx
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
	activeSlide := norm.SlideLayout(req.SlideIdx)
	if activeSlide == nil || len(activeSlide.Tiles) == 0 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "slide has no tiles"})
		return
	}
	width := req.Width
	height := req.Height
	if width < 200 || width > 2400 {
		width = 800
	}
	if height < 200 || height > 2400 {
		height = 480
	}
	paperTheme := isLightTheme(req.Theme)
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

	if dets, err := s.birdnet.FetchDetections(ctx, 1000, ""); err == nil {
		sourceOnline = true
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
		if i < 6 {
			slug := media.Slug(d.CommonName)
			if raw, _, _, ierr := s.media.GetImageByOrderSized(ctx, slug, d.CommonName, d.ScientificName, order, 1024); ierr == nil {
				gb.ImageBytes = raw
			}
		}
		if i == 0 {
			facts := s.media.GetSpeciesFacts(ctx, d.CommonName, d.ScientificName)
			if facts.Habitat != "" {
				gb.Traits = append(gb.Traits, "HABITAT: "+facts.Habitat)
			}
			if facts.Diet != "" {
				gb.Traits = append(gb.Traits, "DIET: "+facts.Diet)
			}
			if facts.Size != "" {
				gb.Traits = append(gb.Traits, "SIZE: "+facts.Size)
			}
			gb.Note = facts.Note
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
	customOutputs := s.evalLayoutCustomWidgets(ctx, activeSlide, yardTitle, loc, matched, wxInfo, len(todaySpecies), todayCalls)

	outBytes, contentType, err := render.ComposeGrid(render.GridData{
		Width:         width,
		Height:        height,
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
