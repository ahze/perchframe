package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ahze/perchframe/internal/auth"
	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/frigate"
	"github.com/ahze/perchframe/internal/ingest"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/notify"
	"github.com/ahze/perchframe/internal/store"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
	"github.com/ahze/perchframe/internal/widgets"
)

// Server wires BirdNET-Go, media cache, weather, WallPanel, SSE fan-out, and embedded UI.
type Server struct {
	cfg               config.Config
	birdnet           *birdnet.Client
	media             *media.Store
	weather           *weather.Client
	wallpanel         *wallpanel.Client
	ingest            *ingest.Store
	frigate           *frigate.Client
	notifier          *notify.Dispatcher
	auth              *auth.Manager
	widgets           *widgets.Store
	uiFS              fs.FS
	uiVersion         string
	settingsPath      string
	framesDir         string
	einkTelemetryPath string
	dismissedPath     string

	mu                   sync.RWMutex
	settings             UISettings
	settingsTZ           atomic.Pointer[string]
	settingsExtra        map[string]json.RawMessage
	settingsCorrupt      bool
	settingsFutureSchema int
	persistedBirdNETURL  string
	persistedGo2RTCURL   string
	frames               map[string]FrameProfile
	frameExtra           map[string]map[string]json.RawMessage
	corruptFrames        map[string]bool
	frameFutureSchema    map[string]int
	frameNow             map[string]FrameNow
	einkLastPoll         map[string]time.Time
	einkLastWrite        map[string]time.Time
	einkTelemetry        map[string]einkTelemetry
	einkTelemetryWrite   time.Time
	einkSlideIdx         map[string]int
	einkHeroIdx          map[string]int
	einkSlideAt          map[string]time.Time
	einkLastDataSig      map[string]string
	achievementsCache    map[string]savedAchievement
	achievementsLoaded   bool
	dismissedIDs         map[int64]bool
	storeWarnings        []string
	lastChimeSpecies     map[string]string
	location             birdnet.Location
	lifeListCount        map[string]int // lower common_name -> all-time count
	lifeListReady        bool
	lastNightMode        map[string]bool

	// Lock ordering: always acquire s.mu before s.hubMu, never the reverse.
	hubMu   sync.Mutex
	clients map[*sseClient]struct{}

	precacheMu       sync.Mutex
	precache         PrecacheStatus
	blurbFetchMu     sync.Mutex
	apkReleasesMu    sync.Mutex
	apkReleasesCache []APKVersionOption
	apkReleasesAt    time.Time
}

// NewServer creates a PerchFrame HTTP API + UI server.
func NewServer(cfg config.Config, bn *birdnet.Client, ms *media.Store, wc *weather.Client, wp *wallpanel.Client, uiFS fs.FS) *Server {
	uiVer := "dev"
	if uiFS != nil {
		if raw, err := fs.ReadFile(uiFS, "index.html"); err == nil && len(raw) > 0 {
			sum := sha256.Sum256(raw)
			uiVer = hex.EncodeToString(sum[:4])
		}
	}
	s := &Server{
		cfg:               cfg,
		birdnet:           bn,
		media:             ms,
		weather:           wc,
		wallpanel:         wp,
		ingest:            ingest.NewStore(cfg.DataDir),
		frigate:           frigate.NewClient(),
		notifier:          notify.NewDispatcher(),
		auth:              auth.NewManager(cfg.DataDir, cfg.EditPIN),
		widgets:           widgets.NewStore(cfg.DataDir),
		uiFS:              uiFS,
		uiVersion:         uiVer,
		settingsPath:      filepath.Join(cfg.DataDir, "settings.json"),
		framesDir:         filepath.Join(cfg.DataDir, "frames"),
		einkTelemetryPath: filepath.Join(cfg.DataDir, "eink_telemetry.json"),
		dismissedPath:     filepath.Join(cfg.DataDir, "dismissed_ids.json"),
		frames:            make(map[string]FrameProfile),
		frameExtra:        make(map[string]map[string]json.RawMessage),
		corruptFrames:     make(map[string]bool),
		frameFutureSchema: make(map[string]int),
		frameNow:          make(map[string]FrameNow),
		einkLastPoll:      make(map[string]time.Time),
		einkLastWrite:     make(map[string]time.Time),
		einkTelemetry:     make(map[string]einkTelemetry),
		einkSlideIdx:      make(map[string]int),
		einkHeroIdx:       make(map[string]int),
		einkSlideAt:       make(map[string]time.Time),
		einkLastDataSig:   make(map[string]string),
		dismissedIDs:      make(map[int64]bool),
		lastChimeSpecies:  make(map[string]string),
		lifeListCount:     make(map[string]int),
		lastNightMode:     make(map[string]bool),
		clients:           make(map[*sseClient]struct{}),
		settings: UISettings{
			Schema:           store.CurrentSchema,
			SetupCompleted:   false,
			Title:            cfg.Title,
			BirdNETURL:       cfg.BirdNETURL,
			Go2RTCURL:        cfg.Go2RTCURL,
			WallPanelURL:     "",
			Theme:            "dark",
			MediaStyle:       media.StylePaperBIRB,
			EnabledMedia:     []media.Style{media.StylePaperBIRB, media.StyleClassic, media.StyleIllustrated, media.StylePhoto},
			DefaultMediaMode: "priority",
			PropsMode:        "fun",
			RotateSec:        30,
			NightMode:        "off",
			NightStart:       21,
			NightEnd:         6,
			Chime:            false,
			FrigateURL:       cfg.FrigateURL,
			FrigateCameras:   cfg.FrigateCameras,
			IngestToken:      cfg.IngestToken,
			AlertWebhookURL:  cfg.AlertWebhookURL,
			AlertOnLifeBird:  true,
			AlertOnRare:      true,
		},
	}
	if w := s.auth.Warning(); w != "" {
		s.storeWarnings = append(s.storeWarnings, w)
	}
	if w := s.ingest.Warning(); w != "" {
		s.storeWarnings = append(s.storeWarnings, w)
	}
	var loadedSettings UISettings
	res, err := store.ReadJSON(s.settingsPath, &loadedSettings, 0o600)
	if res.Warning != "" {
		s.storeWarnings = append(s.storeWarnings, res.Warning)
	}
	switch res.Source {
	case store.SourcePrimary, store.SourceBackup:
		s.settings = loadedSettings
		s.settingsExtra = store.ExtractExtra(res.RawMap, knownSettingsKeys)
		if res.Schema > store.CurrentSchema {
			s.settingsFutureSchema = res.Schema
		}
	case store.SourceCorrupt:
		_ = err
		s.settingsCorrupt = true
	}
	s.persistedBirdNETURL = s.settings.BirdNETURL
	s.persistedGo2RTCURL = s.settings.Go2RTCURL
	if cfg.EnvBirdNET {
		s.settings.BirdNETURL = cfg.BirdNETURL
	}
	if cfg.EnvGo2RTC {
		s.settings.Go2RTCURL = cfg.Go2RTCURL
	}
	s.normalizeSettings()
	s.applyConnectionSettings()
	s.loadEInkTelemetryLocked()
	s.loadDismissedIDsLocked()
	s.loadFrames()
	return s
}

func atomicWriteFile(path string, data []byte) error {
	return store.WriteAtomic(path, data, 0o600)
}

func (s *Server) serverVersion() string {
	ver := strings.TrimPrefix(strings.TrimSpace(s.cfg.Version), "v")
	if ver == "" || ver == "dev" {
		return "0.1.0"
	}
	return ver
}

func (s *Server) nowInLocation(loc birdnet.Location) time.Time {
	return s.nowInLocationWithFrame(loc, "")
}

func (s *Server) nowInLocationWithFrame(loc birdnet.Location, frameTZ string) time.Time {
	now := time.Now()
	serverTZ := ""
	if p := s.settingsTZ.Load(); p != nil {
		serverTZ = *p
	}
	for _, cand := range []string{
		strings.TrimSpace(frameTZ),
		strings.TrimSpace(serverTZ),
		strings.TrimSpace(loc.Timezone),
	} {
		if cand != "" && !strings.EqualFold(cand, "Local") {
			if l, err := time.LoadLocation(cand); err == nil {
				return now.In(l)
			}
		}
	}
	return now
}

func (s *Server) StartBackground(ctx context.Context) {
	// Initial location + life list warm-up
	go func() {
		if loc, err := s.birdnet.FetchLocation(ctx); err == nil {
			s.mu.Lock()
			s.location = loc
			s.mu.Unlock()
		}
		s.refreshLifeList(ctx)
	}()

	// Upstream BirdNET-Go SSE subscriber -> fan out to all connected frames + optional alerts
	go s.birdnet.SubscribeDetections(ctx, func(det birdnet.Detection) {
		s.mu.RLock()
		style := s.frames["default"].MediaStyle
		s.mu.RUnlock()

		det.PhotoURL = media.PhotoURL(det.CommonName, det.ScientificName, style)
		s.recordAndBroadcastDetection(det)
	})

	// Optional Frigate NVR bird event poller
	go s.frigateLoop(ctx)

	// Kiosk (WallPanel / Fully Kiosk) night brightness scheduler
	go s.nightLoop(ctx)
}

func (s *Server) nightLoop(ctx context.Context) {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	for {
		s.applyWallPanelBrightness(ctx)
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Server) applyWallPanelBrightness(ctx context.Context) {
	s.mu.RLock()
	loc := s.location
	framesCopy := make([]FrameProfile, 0, len(s.frames))
	for _, fp := range s.frames {
		if fp.WallPanelURL != "" {
			framesCopy = append(framesCopy, fp)
		}
	}
	s.mu.RUnlock()

	var sunWeather weather.Info
	var fetchedSun bool
	type target struct {
		id      string
		wpURL   string
		isNight bool
	}
	var updates []target
	s.mu.RLock()
	for _, fp := range framesCopy {
		if frameUsesSun(fp) && !fetchedSun && (loc.Latitude != 0 || loc.Longitude != 0) {
			s.mu.RUnlock()
			sunWeather = s.weather.Get(ctx, loc.Latitude, loc.Longitude)
			fetchedSun = true
			s.mu.RLock()
		}
		isNight := isFrameNightNow(s.nowInLocationWithFrame(loc, fp.Timezone), fp, sunWeather)
		if prev, ok := s.lastNightMode[fp.ID]; ok && prev == isNight {
			continue
		}
		updates = append(updates, target{id: fp.ID, wpURL: fp.WallPanelURL, isNight: isNight})
	}
	s.mu.RUnlock()

	for _, u := range updates {
		wp := wallpanel.NewClient(u.wpURL)
		var err error
		if u.isNight {
			err = wp.SetBrightness(ctx, 12)
		} else {
			_ = wp.Wake(ctx)
			err = wp.SetBrightness(ctx, 210)
		}
		if err == nil {
			s.mu.Lock()
			s.lastNightMode[u.id] = u.isNight
			s.mu.Unlock()
		}
	}
}

func inNightWindow(hour, start, end int) bool {
	if start == end {
		return false
	}
	if start > end {
		return hour >= start || hour < end
	}
	return hour >= start && hour < end
}

func parseClockMinutes(s string) (int, bool) {
	t, err := time.Parse("3:04 PM", strings.TrimSpace(s))
	if err != nil {
		t, err = time.Parse("15:04", strings.TrimSpace(s))
		if err != nil {
			return 0, false
		}
	}
	return t.Hour()*60 + t.Minute(), true
}

func isNightBySun(now time.Time, w weather.Info, sunsetOffMin, sunriseOffMin int) bool {
	if sunsetOffMin == 0 && sunriseOffMin == 0 {
		return !w.IsDay
	}
	sr, ok1 := parseClockMinutes(w.Sunrise)
	ss, ok2 := parseClockMinutes(w.Sunset)
	if !ok1 || !ok2 {
		return !w.IsDay
	}
	start := ((ss+sunsetOffMin)%1440 + 1440) % 1440
	end := ((sr+sunriseOffMin)%1440 + 1440) % 1440
	cur := now.Hour()*60 + now.Minute()
	if start == end {
		return false
	}
	if start > end {
		return cur >= start || cur < end
	}
	return cur >= start && cur < end
}

func (s *Server) refreshLifeList(ctx context.Context) []birdnet.SpeciesSummary {
	list, err := s.birdnet.FetchSpeciesSummary(ctx)
	if err != nil {
		return nil
	}
	s.mu.Lock()
	for _, sp := range list {
		s.lifeListCount[strings.ToLower(strings.TrimSpace(sp.CommonName))] = sp.Count
	}
	s.lifeListReady = true
	s.mu.Unlock()
	return list
}

// Handler returns the root HTTP mux.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", s.handleHealth)
	mux.HandleFunc("/api/health", s.handleHealth)
	mux.HandleFunc("/api/probe", s.handleProbe)
	mux.HandleFunc("/api/state", s.handleState)
	mux.HandleFunc("/api/events", s.handleEvents)
	mux.HandleFunc("/api/photo/", s.handlePhoto)
	mux.HandleFunc("/api/species-facts", s.handleSpeciesFacts)
	mux.HandleFunc("/api/cache/refresh", s.handleCacheRefresh)
	mux.HandleFunc("/api/cache/precache", s.handleCachePrecache)
	mux.HandleFunc("/api/paperbirb/catalog", s.handlePaperBIRBCatalog)
	mux.HandleFunc("/api/paperbirb/prop/", s.handlePaperBIRBProp)
	mux.HandleFunc("/api/paperplume/catalog", s.handlePaperBIRBCatalog)
	mux.HandleFunc("/api/paperplume/prop/", s.handlePaperBIRBProp)
	mux.HandleFunc("/api/classic/perches", s.handleClassicPerches)
	mux.HandleFunc("/api/classic/perch/", s.handleClassicPerch)
	mux.HandleFunc("/api/export/ebird.csv", s.handleExportEBird)
	mux.HandleFunc("/api/render.png", s.handleRenderPNG)
	mux.HandleFunc("/api/render.bmp", s.handleRenderPNG)
	mux.HandleFunc("/api/render/preview", s.handleRenderPreview)
	mux.HandleFunc("/api/setup", s.handleTRMNLSetup)
	mux.HandleFunc("/api/display", s.handleTRMNLDisplay)
	mux.HandleFunc("/api/widgets", s.handleWidgets)
	mux.HandleFunc("/api/widgets/presets", s.handleWidgetPresets)
	mux.HandleFunc("/api/widgets/install", s.handleWidgetInstall)
	mux.HandleFunc("/api/widgets/", s.handleWidgetByID)
	mux.HandleFunc("/api/summary", s.handleSummary)
	mux.HandleFunc("/api/ingest", s.handleIngest)
	mux.HandleFunc("/api/ingest/snapshot/", s.handleIngestSnapshot)
	mux.HandleFunc("/api/notify/test", s.handleNotifyTest)
	mux.HandleFunc("/api/audio/", s.handleAudio)
	mux.HandleFunc("/api/detections/", s.handleDetectionAction)
	mux.HandleFunc("/api/settings", s.handleSettings)
	mux.HandleFunc("/api/frames", s.handleFrames)
	mux.HandleFunc("/api/frames/", s.handleFrameByID)
	mux.HandleFunc("/api/wallpanel/brightness", s.handleWallPanelBrightness)
	mux.HandleFunc("/api/wallpanel/control", s.handleWallPanelControl)
	mux.HandleFunc("/api/auth/unlock", s.handleAuthUnlock)
	mux.HandleFunc("/api/auth/lock", s.handleAuthLock)
	mux.HandleFunc("/api/auth/pin", s.handleAuthPIN)
	mux.HandleFunc("/api/backup.json", s.handleBackup)
	mux.HandleFunc("/api/restore", s.handleRestore)
	mux.HandleFunc("/api/apk/versions", s.handleAPKVersions)
	mux.HandleFunc("/flash", s.handleFlashRedirect)
	mux.HandleFunc("/flash/version.json", s.handleFlashVersion)
	mux.HandleFunc("/flash/perchframe-kiosk.apk", s.handleFlashAPK)
	mux.HandleFunc("/flash/apk", s.handleFlashTaggedAPK)
	mux.Handle("/", s.spaHandler())
	return mux
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	warnings := len(s.storeWarnings)
	s.mu.RUnlock()
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "ok",
		"version":        s.serverVersion(),
		"store_warnings": warnings,
	})
}

func (s *Server) handleSpeciesFacts(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	name := strings.TrimSpace(r.URL.Query().Get("name"))
	sci := strings.TrimSpace(r.URL.Query().Get("sci"))
	if name == "" && sci == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "name or sci query param required"})
		return
	}
	facts := s.media.GetSpeciesFacts(r.Context(), name, sci)
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(facts)
}

func (s *Server) handleCacheRefresh(w http.ResponseWriter, r *http.Request) {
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
		Pack string `json:"pack"`
	}
	_ = decodeJSON(w, r, &body)
	removed := s.media.ClearArtCache(body.Pack)
	s.broadcast("frame_command", map[string]string{"action": "reload"})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":      true,
		"removed": removed,
		"rev":     media.CacheRevision(),
	})
}

func requireSameOriginWrite(w http.ResponseWriter, r *http.Request) bool {
	if sfs := strings.ToLower(strings.TrimSpace(r.Header.Get("Sec-Fetch-Site"))); sfs == "cross-site" {
		writeJSON(w, http.StatusForbidden, map[string]string{"error": "cross-site request blocked"})
		return false
	}
	if orig := strings.TrimSpace(r.Header.Get("Origin")); orig != "" {
		u, err := url.Parse(orig)
		if err != nil || !matchesRequestHost(u.Host, r) {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "origin mismatch"})
			return false
		}
	}
	if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch {
		ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
		if !strings.HasPrefix(ct, "application/json") {
			writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "application/json required"})
			return false
		}
	}
	return true
}

func matchesRequestHost(originHost string, r *http.Request) bool {
	if strings.EqualFold(originHost, strings.TrimSpace(r.Host)) {
		return true
	}
	if xfh := strings.TrimSpace(r.Header.Get("X-Forwarded-Host")); xfh != "" {
		first, _, _ := strings.Cut(xfh, ",")
		first = strings.TrimSpace(first)
		if first != "" && strings.EqualFold(originHost, first) {
			return true
		}
	}
	return false
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, 64*1024)
	return json.NewDecoder(r.Body).Decode(dst)
}

func (s *Server) spaHandler() http.Handler {
	fileServer := http.FileServer(http.FS(s.uiFS))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
			return
		}
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if p == "flash/" || p == "flash/index.html" {
			if raw, err := fs.ReadFile(s.uiFS, "flash/index.html"); err == nil {
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Cache-Control", "no-store")
				_, _ = w.Write(raw)
				return
			}
			http.NotFound(w, r)
			return
		}
		if f, err := s.uiFS.Open(p); err == nil {
			st, stErr := f.Stat()
			_ = f.Close()
			if stErr == nil && !st.IsDir() {
				if strings.HasPrefix(p, "assets/") {
					w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
				} else {
					w.Header().Set("Cache-Control", "no-store")
				}
				fileServer.ServeHTTP(w, r)
				return
			}
		}
		// Never serve SPA index.html for missing static assets or /flash/* files
		if strings.HasPrefix(p, "assets/") || strings.HasPrefix(p, "flash/") {
			http.NotFound(w, r)
			return
		}
		// Fallback to index.html for SPA routes
		raw, err := fs.ReadFile(s.uiFS, "index.html")
		if err != nil {
			log.Printf("missing embedded index.html: %v", err)
			http.Error(w, "UI not built", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(raw)
	})
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}
