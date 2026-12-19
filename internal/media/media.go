package media

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/ahze/perchframe/internal/store"
)

const (
	userAgent        = "PerchFrame/1.0 (https://perchframe.org; https://github.com/ahze/perchframe)"
	inkyBirdCommit   = "97884f2ad47d035dcec9f04627be0660200c16c1"
	fuglerammeCommit = "7f5e73e8a225128c9572aa8e820395881d26473a"
)

var (
	nonAlnumRe = regexp.MustCompile(`[^a-z0-9]+`)
	wikiSizeRe = regexp.MustCompile(`/\d+px-`)
	sentenceRe = regexp.MustCompile(`([.!?])\s+`)
)

// Style selects the artwork provider.
type Style string

const (
	StylePhoto       Style = "photo"
	StyleIllustrated Style = "illustrated"
	StylePaperBIRB   Style = "paperbirb"
	StyleClassic     Style = "classic"
)

// NormalizeStyle maps legacy style aliases ("paperplume") to canonical styles
// and preserves valid drop-in custom art pack keys ("pack:<id>").
func NormalizeStyle(st Style) Style {
	raw := strings.ToLower(strings.TrimSpace(string(st)))
	if IsCustomPackStyle(Style(raw)) {
		return Style(raw)
	}
	switch raw {
	case "paperbirb", "paperplume":
		return StylePaperBIRB
	case "classic":
		return StyleClassic
	case "illustrated":
		return StyleIllustrated
	default:
		return StylePhoto
	}
}

// PaperProp describes a composable cut-paper prop from PaperBIRB's catalog.json.
type PaperProp struct {
	Slug                 string   `json:"slug"`
	Name                 string   `json:"name"`
	Layer                string   `json:"layer"`
	Category             string   `json:"category"`
	Anchor               string   `json:"anchor"`
	Contexts             []string `json:"contexts,omitempty"`
	Triggers             []string `json:"triggers"`
	CompatibleArchetypes []string `json:"compatible_archetypes,omitempty"`
	Zones                []string `json:"zones,omitempty"`
	Biomes               []string `json:"biomes,omitempty"`
	Regions              []string `json:"regions,omitempty"`
	SurfaceY             float64  `json:"surface_y,omitempty"`
	File                 string   `json:"file"`
}

// PaperCatalog holds PaperBIRB's canonical anchors, per-species metadata, and prop definitions.
type PaperCatalog struct {
	SchemaVersion     int                          `json:"schema_version,omitempty"`
	CanonicalAnchors  map[string][2]int            `json:"canonical_anchors"`
	SpeciesAnchors    map[string]map[string][2]int `json:"species_anchors"`
	SpeciesScales     map[string]float64           `json:"species_scales,omitempty"`
	SpeciesArchetypes map[string]string            `json:"species_archetypes,omitempty"`
	SpeciesMaoriNames map[string]string            `json:"species_maori_names,omitempty"`
	SpeciesZones      map[string][]string          `json:"species_zones,omitempty"`
	SpeciesBiomes     map[string][]string          `json:"species_biomes,omitempty"`
	SpeciesActivity   map[string]string            `json:"species_activity,omitempty"`
	SpeciesRegions    map[string][]string          `json:"species_regions,omitempty"`
	Props             []PaperProp                  `json:"props"`
}

// Store caches bird photos, illustrated plates, PaperBIRB SVGs, and Wikipedia field blurbs on disk.
type Store struct {
	photoDir        string
	plateDir        string
	paperDir        string
	paperPropsDir   string
	classicDir      string
	classicPerchDir string
	blurbPath       string
	customDir       string
	httpClient      *http.Client
	mu              sync.RWMutex
	blurbs          map[string]string
	blurbNeg        map[string]time.Time
	inkyFetchMu     sync.Mutex
	inkyMu          sync.Mutex
	inkyIndex       map[string]string
	inkyLoaded      bool
	inkyLastTry     time.Time
	paperFetchMu    sync.Mutex
	paperMu         sync.Mutex
	paperIndex      map[string]string
	paperPropURLs   map[string]string
	paperCatalog    PaperCatalog
	paperLoaded     bool
	paperLastTry    time.Time
	classicFetchMu  sync.Mutex
	classicMu       sync.Mutex
	classicIndex    map[string][]string
	classicPerches  []string
	classicLoaded   bool
	classicLastTry  time.Time
}

// NewStore initializes a media cache under dataDir.
func NewStore(dataDir string) (*Store, error) {
	photoDir := filepath.Join(dataDir, "cache", "photos")
	plateDir := filepath.Join(dataDir, "cache", "plates")
	paperDir := filepath.Join(dataDir, "cache", "paperbirb")
	paperPropsDir := filepath.Join(dataDir, "cache", "paperbirb", "props")
	classicDir := filepath.Join(dataDir, "cache", "classic")
	classicPerchDir := filepath.Join(dataDir, "cache", "classic", "perches")
	customDir := filepath.Join(dataDir, "photos")
	for _, d := range []string{photoDir, plateDir, paperDir, paperPropsDir, classicDir, classicPerchDir, customDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return nil, err
		}
	}
	s := &Store{
		photoDir:        photoDir,
		plateDir:        plateDir,
		paperDir:        paperDir,
		paperPropsDir:   paperPropsDir,
		classicDir:      classicDir,
		classicPerchDir: classicPerchDir,
		customDir:       customDir,
		blurbPath:       filepath.Join(dataDir, "cache", "blurbs.json"),
		httpClient:      &http.Client{Timeout: 8 * time.Second},
		blurbs:          make(map[string]string),
		blurbNeg:        make(map[string]time.Time),
		inkyIndex:       make(map[string]string),
		paperIndex:      make(map[string]string),
		paperPropURLs:   make(map[string]string),
		classicIndex:    make(map[string][]string),
		paperCatalog: PaperCatalog{
			CanonicalAnchors: map[string][2]int{
				"crown": {254, 168},
				"eye":   {228, 232},
				"neck":  {246, 276},
				"feet":  {265, 416},
			},
			SpeciesAnchors:    make(map[string]map[string][2]int),
			SpeciesScales:     make(map[string]float64),
			SpeciesArchetypes: make(map[string]string),
			SpeciesMaoriNames: make(map[string]string),
			SpeciesZones:      make(map[string][]string),
			SpeciesBiomes:     make(map[string][]string),
			SpeciesActivity:   make(map[string]string),
			SpeciesRegions:    make(map[string][]string),
		},
	}
	_, _ = store.ReadJSON(s.blurbPath, &s.blurbs, 0o644)
	return s, nil
}

func writeAtomic(path string, data []byte) error {
	return store.WriteAtomic(path, data, 0o644)
}

// Slug normalizes a species name to a safe URL/file slug.
func Slug(name string) string {
	s := strings.ToLower(strings.TrimSpace(name))
	s = nonAlnumRe.ReplaceAllString(s, "-")
	s = strings.Trim(s, "-")
	if s == "" {
		return "unknown"
	}
	return s
}

// PhotoURL builds the local PerchFrame photo endpoint URL for a single preferred style.
func PhotoURL(commonName, sciName string, style Style) string {
	return PhotoURLWithOrder(commonName, sciName, []Style{style})
}

// PhotoURLWithOrder builds the local PerchFrame photo endpoint URL with an ordered fallback list.
func PhotoURLWithOrder(commonName, sciName string, order []Style) string {
	slug := Slug(commonName)
	if slug == "unknown" {
		slug = Slug(sciName)
	}
	q := url.Values{}
	if commonName != "" {
		q.Set("name", commonName)
	}
	if sciName != "" {
		q.Set("sci", sciName)
	}
	clean := NormalizeOrder(order, StylePhoto)
	if len(clean) == 1 {
		if clean[0] != StylePhoto {
			q.Set("style", string(clean[0]))
		}
	} else if len(clean) > 1 {
		parts := make([]string, len(clean))
		for i, st := range clean {
			parts[i] = string(st)
		}
		q.Set("order", strings.Join(parts, ","))
	}
	q.Set("v", CacheRevision())
	return fmt.Sprintf("/api/photo/%s.jpg?%s", slug, q.Encode())
}

// ParseOrder parses a comma-separated artwork priority list (or single fallback style).
func ParseOrder(raw string, fallback Style) []Style {
	var parsed []Style
	for _, tok := range strings.Split(raw, ",") {
		norm := strings.ToLower(strings.TrimSpace(tok))
		if IsCustomPackStyle(Style(norm)) {
			parsed = append(parsed, Style(norm))
			continue
		}
		switch norm {
		case "paperbirb", "paperplume":
			parsed = append(parsed, StylePaperBIRB)
		case "classic":
			parsed = append(parsed, StyleClassic)
		case "illustrated":
			parsed = append(parsed, StyleIllustrated)
		case "photo":
			parsed = append(parsed, StylePhoto)
		}
	}
	return NormalizeOrder(parsed, fallback)
}

// NormalizeOrder deduplicates and validates a style priority list, ensuring at least one valid style.
func NormalizeOrder(order []Style, fallback Style) []Style {
	seen := make(map[Style]bool, 3)
	out := make([]Style, 0, 3)
	for _, raw := range order {
		st := NormalizeStyle(raw)
		if strings.TrimSpace(string(raw)) == "" {
			continue
		}
		if !seen[st] {
			seen[st] = true
			out = append(out, st)
		}
	}
	if len(out) == 0 {
		out = append(out, NormalizeStyle(fallback))
	}
	return out
}

// GetImage returns cached or freshly fetched JPEG/PNG/SVG bytes for a bird species.
func (s *Store) GetImage(ctx context.Context, slug, commonName, sciName string, style Style) ([]byte, string, error) {
	raw, ctype, _, err := s.GetImageByOrder(ctx, slug, commonName, sciName, []Style{style, StylePhoto})
	return raw, ctype, err
}

// GetImageByOrder tries each artwork style in priority order and returns the bytes, MIME type, and resolved style.
func (s *Store) GetImageByOrder(ctx context.Context, slug, commonName, sciName string, order []Style) ([]byte, string, Style, error) {
	return s.GetImageByOrderSized(ctx, slug, commonName, sciName, order, 0)
}

// GetImageByOrderSized tries each artwork style in priority order, optionally returning a fast resized thumbnail when maxWidth is set.
func (s *Store) GetImageByOrderSized(ctx context.Context, slug, commonName, sciName string, order []Style, maxWidth int) ([]byte, string, Style, error) {
	// 1. Custom backyard photo override always wins if present.
	for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp"} {
		customPath := filepath.Join(s.customDir, slug+ext)
		if raw, err := os.ReadFile(customPath); err == nil && len(raw) > 512 {
			return raw, mimeForExt(ext), StylePhoto, nil
		}
	}

	chain := NormalizeOrder(order, StylePhoto)
	hasPhoto := false
	for _, st := range chain {
		if st == StylePhoto {
			hasPhoto = true
			break
		}
	}
	if !hasPhoto {
		chain = append(chain, StylePhoto)
	}

	wantThumb := maxWidth > 0 && maxWidth <= 600

	for _, st := range chain {
		switch st {
		case StylePaperBIRB:
			svgPath := filepath.Join(s.paperDir, slug+".svg")
			if raw, err := os.ReadFile(svgPath); err == nil && len(raw) > 256 {
				return raw, "image/svg+xml", StylePaperBIRB, nil
			}
			if raw, err := s.fetchPaperBIRBSVG(ctx, commonName, sciName); err == nil && len(raw) > 256 {
				_ = writeAtomic(svgPath, raw)
				return raw, "image/svg+xml", StylePaperBIRB, nil
			}
		case StyleClassic:
			daySlot := time.Now().YearDay()
			if raw, ok := s.loadOrFetchClassicBird(ctx, slug, commonName, sciName, daySlot); ok {
				return raw, "image/webp", StyleClassic, nil
			}
		case StyleIllustrated:
			if raw, ok := s.loadOrBuildPlateJPEG(ctx, slug, commonName, sciName, wantThumb); ok {
				return raw, "image/jpeg", StyleIllustrated, nil
			}
		case StylePhoto:
			if raw, ctype, ok := s.loadOrBuildPhoto(ctx, slug, commonName, sciName, wantThumb); ok {
				return raw, ctype, StylePhoto, nil
			}
		default:
			if IsCustomPackStyle(st) {
				packID := strings.TrimPrefix(string(st), "pack:")
				if raw, ctype, ok := s.GetCustomPackImage(packID, commonName, sciName); ok {
					return raw, ctype, st, nil
				}
			}
		}
	}

	return nil, "", "", fmt.Errorf("no image found for %s (%s)", commonName, sciName)
}

func (s *Store) loadOrBuildPlateJPEG(ctx context.Context, slug, commonName, sciName string, thumb bool) ([]byte, bool) {
	heroPath := filepath.Join(s.plateDir, slug+"-1280.jpg")
	thumbPath := filepath.Join(s.plateDir, slug+"-480.jpg")
	if thumb {
		if raw, err := os.ReadFile(thumbPath); err == nil && len(raw) > 512 {
			return raw, true
		}
	} else {
		if raw, err := os.ReadFile(heroPath); err == nil && len(raw) > 512 {
			return raw, true
		}
	}

	// Reuse legacy PNG if already cached, otherwise fetch from Inky-Bird
	legacyPNG := filepath.Join(s.plateDir, slug+".png")
	srcRaw, err := os.ReadFile(legacyPNG)
	if err != nil || len(srcRaw) <= 512 {
		srcRaw, _, err = s.fetchInkyPlate(ctx, commonName, sciName)
		if err != nil || len(srcRaw) <= 512 {
			return nil, false
		}
	}

	heroJPG, err := downscaleJPEG(srcRaw, 1280, 86)
	if err == nil && len(heroJPG) > 512 {
		_ = writeAtomic(heroPath, heroJPG)
		_ = os.Remove(legacyPNG)
	} else {
		heroJPG = srcRaw
	}
	if thumb {
		if thumbJPG, terr := downscaleJPEG(heroJPG, 480, 82); terr == nil && len(thumbJPG) > 512 {
			_ = writeAtomic(thumbPath, thumbJPG)
			return thumbJPG, true
		}
	}
	return heroJPG, true
}

func (s *Store) loadOrBuildPhoto(ctx context.Context, slug, commonName, sciName string, thumb bool) ([]byte, string, bool) {
	cachePath := filepath.Join(s.photoDir, slug+".jpg")
	thumbPath := filepath.Join(s.photoDir, slug+"-480.jpg")
	if thumb {
		if raw, err := os.ReadFile(thumbPath); err == nil && len(raw) > 512 {
			return raw, "image/jpeg", true
		}
	}
	raw, err := os.ReadFile(cachePath)
	if err != nil || len(raw) <= 1024 {
		raw, err = s.fetchINaturalistPhoto(ctx, sciName, commonName)
		if err != nil || len(raw) <= 1024 {
			raw, err = s.fetchWikipediaPhoto(ctx, commonName, sciName)
		}
		if err != nil || len(raw) <= 1024 {
			return nil, "", false
		}
		_ = writeAtomic(cachePath, raw)
	}
	if thumb {
		if thumbJPG, terr := downscaleJPEG(raw, 480, 82); terr == nil && len(thumbJPG) > 512 {
			_ = writeAtomic(thumbPath, thumbJPG)
			return thumbJPG, "image/jpeg", true
		}
	}
	return raw, http.DetectContentType(raw), true
}

// GetCachedBlurb returns a cached blurb without making any network calls.
func (s *Store) GetCachedBlurb(commonName, sciName string) string {
	key := strings.ToLower(strings.TrimSpace(commonName))
	if key == "" {
		key = strings.ToLower(strings.TrimSpace(sciName))
	}
	if key == "" {
		return ""
	}
	s.mu.RLock()
	v := s.blurbs[key]
	s.mu.RUnlock()
	return v
}

// GetBlurb returns a short 2-sentence natural history summary cached on disk.
func (s *Store) GetBlurb(ctx context.Context, commonName, sciName string) string {
	key := strings.ToLower(strings.TrimSpace(commonName))
	if key == "" {
		key = strings.ToLower(strings.TrimSpace(sciName))
	}
	if key == "" {
		return ""
	}

	s.mu.RLock()
	if v, ok := s.blurbs[key]; ok && v != "" {
		s.mu.RUnlock()
		return v
	}
	if negUntil, ok := s.blurbNeg[key]; ok && time.Now().Before(negUntil) {
		s.mu.RUnlock()
		return ""
	}
	s.mu.RUnlock()

	blurb := s.fetchWikipediaBlurb(ctx, commonName, sciName)
	if blurb == "" {
		// Record 5m negative backoff even on WAN timeout so offline LANs never spawn blurb retry storms.
		now := time.Now()
		s.mu.Lock()
		if len(s.blurbNeg) > 256 {
			for k, exp := range s.blurbNeg {
				if now.After(exp) {
					delete(s.blurbNeg, k)
				}
			}
		}
		s.blurbNeg[key] = now.Add(5 * time.Minute)
		s.mu.Unlock()
		return ""
	}

	s.mu.Lock()
	s.blurbs[key] = blurb
	delete(s.blurbNeg, key)
	if encoded, err := json.MarshalIndent(s.blurbs, "", "  "); err == nil {
		_ = writeAtomic(s.blurbPath, encoded)
	}
	s.mu.Unlock()
	return blurb
}

func (s *Store) fetchINaturalistPhoto(ctx context.Context, sciName, commonName string) ([]byte, error) {
	query := strings.TrimSpace(sciName)
	if query == "" {
		query = strings.TrimSpace(commonName)
	}
	if query == "" {
		return nil, fmt.Errorf("empty query")
	}
	endpoint := "https://api.inaturalist.org/v1/taxa?per_page=3&q=" + url.QueryEscape(query)
	var resp struct {
		Results []struct {
			Name         string `json:"name"`
			DefaultPhoto *struct {
				MediumURL string `json:"medium_url"`
			} `json:"default_photo"`
		} `json:"results"`
	}
	if err := s.getJSON(ctx, endpoint, &resp); err != nil {
		return nil, err
	}
	for _, r := range resp.Results {
		if r.DefaultPhoto == nil || r.DefaultPhoto.MediumURL == "" {
			continue
		}
		largeURL := strings.Replace(r.DefaultPhoto.MediumURL, "/medium.", "/large.", 1)
		for _, tryURL := range []string{largeURL, r.DefaultPhoto.MediumURL} {
			if raw, err := s.download(ctx, tryURL); err == nil && len(raw) > 1024 {
				return raw, nil
			}
		}
	}
	return nil, fmt.Errorf("inaturalist: no photo")
}

func (s *Store) fetchWikipediaPhoto(ctx context.Context, commonName, sciName string) ([]byte, error) {
	for _, candidate := range []string{commonName, sciName} {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		title := url.PathEscape(strings.ReplaceAll(candidate, " ", "_"))
		var summary struct {
			Thumbnail *struct {
				Source string `json:"source"`
			} `json:"thumbnail"`
			OriginalImage *struct {
				Source string `json:"source"`
			} `json:"originalimage"`
		}
		if err := s.getJSON(ctx, "https://en.wikipedia.org/api/rest_v1/page/summary/"+title, &summary); err != nil {
			continue
		}
		candidates := make([]string, 0, 3)
		if summary.Thumbnail != nil && summary.Thumbnail.Source != "" {
			candidates = append(candidates, wikiSizeRe.ReplaceAllString(summary.Thumbnail.Source, "/1280px-"))
		}
		if summary.OriginalImage != nil && summary.OriginalImage.Source != "" {
			candidates = append(candidates, summary.OriginalImage.Source)
		}
		if summary.Thumbnail != nil && summary.Thumbnail.Source != "" {
			candidates = append(candidates, summary.Thumbnail.Source)
		}
		for _, tryURL := range candidates {
			if raw, err := s.download(ctx, tryURL); err == nil && len(raw) > 1024 {
				return raw, nil
			}
		}
	}
	return nil, fmt.Errorf("wikipedia: no photo")
}

func (s *Store) fetchWikipediaBlurb(ctx context.Context, commonName, sciName string) string {
	for _, candidate := range []string{commonName, sciName} {
		candidate = strings.TrimSpace(candidate)
		if candidate == "" {
			continue
		}
		title := url.PathEscape(strings.ReplaceAll(candidate, " ", "_"))
		var summary struct {
			Extract string `json:"extract"`
		}
		if err := s.getJSON(ctx, "https://en.wikipedia.org/api/rest_v1/page/summary/"+title, &summary); err != nil {
			continue
		}
		ext := strings.TrimSpace(summary.Extract)
		if ext == "" {
			continue
		}
		// Keep up to 2 concise sentences (~260 runes max, UTF-8 safe)
		locs := sentenceRe.FindAllStringIndex(ext, 2)
		if len(locs) >= 2 {
			ext = ext[:locs[1][0]+1]
		}
		if runes := []rune(ext); len(runes) > 260 {
			ext = string(runes[:257]) + "..."
		}
		return ext
	}
	return ""
}

func (s *Store) ensureInkyIndex() {
	s.inkyFetchMu.Lock()
	defer s.inkyFetchMu.Unlock()

	s.inkyMu.Lock()
	ttl := 60 * time.Second
	if s.inkyLoaded {
		ttl = 6 * time.Hour
	}
	if time.Since(s.inkyLastTry) < ttl {
		s.inkyMu.Unlock()
		return
	}
	s.inkyLastTry = time.Now()
	s.inkyMu.Unlock()

	bgCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	var idx struct {
		Species []struct {
			CommonName     string `json:"common_name"`
			ScientificName string `json:"scientific_name"`
			DisplayPath    string `json:"display_path"`
			PortraitPath   string `json:"portrait_path"`
			PlatePath      string `json:"plate_path"`
			Image          string `json:"image"`
			Slug           string `json:"slug"`
		} `json:"species"`
	}
	diskPath := filepath.Join(s.plateDir, "index.json")
	if err := s.getJSON(bgCtx, "https://raw.githubusercontent.com/veteranbv/inky-bird/"+inkyBirdCommit+"/catalog/index.json", &idx); err != nil {
		if raw, rerr := os.ReadFile(diskPath); rerr == nil {
			_ = json.Unmarshal(raw, &idx)
		}
	} else if raw, merr := json.Marshal(&idx); merr == nil {
		_ = writeAtomic(diskPath, raw)
	}
	if len(idx.Species) == 0 {
		return
	}

	nextIndex := make(map[string]string, len(idx.Species)*2)
	for _, sp := range idx.Species {
		// portrait_path is upright (1200x1600); display_path is rotated 90deg for portrait e-ink panels.
		rel := sp.PortraitPath
		if rel == "" {
			rel = sp.DisplayPath
		}
		if rel == "" {
			rel = sp.PlatePath
		}
		if rel == "" {
			rel = sp.Image
		}
		if rel == "" && sp.Slug != "" {
			rel = fmt.Sprintf("species/%s/display.png", sp.Slug)
		}
		if rel == "" {
			continue
		}
		trimmed := strings.TrimLeft(rel, "/")
		if !strings.HasPrefix(trimmed, "catalog/") {
			trimmed = "catalog/" + trimmed
		}
		fullURL := "https://raw.githubusercontent.com/veteranbv/inky-bird/" + inkyBirdCommit + "/" + trimmed
		if sp.CommonName != "" {
			nextIndex[strings.ToLower(strings.TrimSpace(sp.CommonName))] = fullURL
		}
		if sp.ScientificName != "" {
			nextIndex[strings.ToLower(strings.TrimSpace(sp.ScientificName))] = fullURL
		}
	}
	if len(nextIndex) > 0 {
		s.inkyMu.Lock()
		s.inkyIndex = nextIndex
		s.inkyLoaded = true
		s.inkyMu.Unlock()
	}
}

func (s *Store) fetchInkyPlate(ctx context.Context, commonName, sciName string) ([]byte, string, error) {
	s.ensureInkyIndex()
	s.inkyMu.Lock()
	var imgURL string
	for _, key := range []string{strings.ToLower(strings.TrimSpace(commonName)), strings.ToLower(strings.TrimSpace(sciName))} {
		if u, ok := s.inkyIndex[key]; ok {
			imgURL = u
			break
		}
	}
	s.inkyMu.Unlock()
	if imgURL != "" {
		raw, err := s.download(ctx, imgURL)
		if err == nil && len(raw) > 512 {
			return raw, http.DetectContentType(raw), nil
		}
	}
	return nil, "", fmt.Errorf("inky plate not found")
}

type rawPaperCatalog struct {
	SchemaVersion    int               `json:"schema_version,omitempty"`
	CanonicalAnchors map[string][2]int `json:"canonical_anchors"`
	Species          []struct {
		Slug           string            `json:"slug"`
		CommonName     string            `json:"common_name"`
		MaoriName      string            `json:"maori_name"`
		ScientificName string            `json:"scientific_name"`
		EBirdCode      string            `json:"ebird_code"`
		RelativeScale  float64           `json:"relative_scale"`
		Anchors        map[string][2]int `json:"anchors"`
		Archetype      string            `json:"archetype"`
		Zones          []string          `json:"zones"`
		Biomes         []string          `json:"biomes"`
		Activity       string            `json:"activity"`
		Regions        []string          `json:"regions"`
		File           string            `json:"file"`
	} `json:"species"`
	Props []PaperProp `json:"props"`
}

func projectPaperCatalog(idx rawPaperCatalog, paperBaseURL string) (PaperCatalog, map[string]string, map[string]string) {
	nextIndex := make(map[string]string, len(idx.Species)*3)
	speciesAnchors := make(map[string]map[string][2]int, len(idx.Species))
	speciesScales := make(map[string]float64, len(idx.Species)*2)
	speciesArchetypes := make(map[string]string, len(idx.Species)*2)
	speciesMaori := make(map[string]string)
	speciesZones := make(map[string][]string, len(idx.Species)*2)
	speciesBiomes := make(map[string][]string, len(idx.Species)*2)
	speciesActivity := make(map[string]string, len(idx.Species)*2)
	speciesRegions := make(map[string][]string, len(idx.Species)*2)

	for _, sp := range idx.Species {
		rel := sp.File
		if rel == "" && sp.Slug != "" {
			rel = fmt.Sprintf("birds/%s.svg", sp.Slug)
		}
		if rel == "" {
			continue
		}
		fullURL := paperBaseURL + strings.TrimLeft(rel, "/")
		maori := strings.TrimSpace(sp.MaoriName)
		activity := strings.TrimSpace(sp.Activity)
		recordKey := func(k string) {
			nextIndex[k] = fullURL
			if len(sp.Anchors) > 0 {
				speciesAnchors[k] = sp.Anchors
			}
			if sp.RelativeScale > 0 {
				speciesScales[k] = sp.RelativeScale
			}
			if sp.Archetype != "" {
				speciesArchetypes[k] = sp.Archetype
			}
			if len(sp.Zones) > 0 {
				speciesZones[k] = append([]string(nil), sp.Zones...)
			}
			if len(sp.Biomes) > 0 {
				speciesBiomes[k] = append([]string(nil), sp.Biomes...)
			}
			if activity != "" {
				speciesActivity[k] = activity
			}
			if len(sp.Regions) > 0 {
				speciesRegions[k] = append([]string(nil), sp.Regions...)
			}
		}
		if sp.CommonName != "" {
			key := strings.ToLower(strings.TrimSpace(sp.CommonName))
			recordKey(key)
			if maori != "" {
				speciesMaori[key] = maori
			}
		}
		if maori != "" {
			recordKey(strings.ToLower(maori))
		}
		if sp.ScientificName != "" {
			recordKey(strings.ToLower(strings.TrimSpace(sp.ScientificName)))
		}
		if sp.EBirdCode != "" {
			nextIndex[strings.ToLower(strings.TrimSpace(sp.EBirdCode))] = fullURL
		}
	}

	nextPropURLs := make(map[string]string, len(idx.Props))
	props := make([]PaperProp, len(idx.Props))
	for i, p := range idx.Props {
		if p.Triggers == nil {
			p.Triggers = []string{}
		}
		props[i] = p
		if p.Slug == "" {
			continue
		}
		rel := p.File
		if rel == "" {
			rel = fmt.Sprintf("props/%s.svg", p.Slug)
		}
		nextPropURLs[Slug(p.Slug)] = paperBaseURL + strings.TrimLeft(rel, "/")
	}

	cat := PaperCatalog{
		SchemaVersion:     idx.SchemaVersion,
		CanonicalAnchors:  idx.CanonicalAnchors,
		SpeciesAnchors:    speciesAnchors,
		SpeciesScales:     speciesScales,
		SpeciesArchetypes: speciesArchetypes,
		SpeciesMaoriNames: speciesMaori,
		SpeciesZones:      speciesZones,
		SpeciesBiomes:     speciesBiomes,
		SpeciesActivity:   speciesActivity,
		SpeciesRegions:    speciesRegions,
		Props:             props,
	}
	return cat, nextIndex, nextPropURLs
}

func (s *Store) ensurePaperIndex() {
	s.paperFetchMu.Lock()
	defer s.paperFetchMu.Unlock()

	s.paperMu.Lock()
	ttl := 60 * time.Second
	if s.paperLoaded {
		ttl = 30 * time.Minute
	}
	if time.Since(s.paperLastTry) < ttl {
		s.paperMu.Unlock()
		return
	}
	s.paperLastTry = time.Now()
	s.paperMu.Unlock()

	bgCtx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()

	var idx rawPaperCatalog
	diskPath := filepath.Join(s.paperDir, "catalog.json")
	prevRaw, prevErr := os.ReadFile(diskPath)
	// On cold boot, hydrate immediately from disk catalog.json if present before attempting WAN refresh.
	s.paperMu.Lock()
	alreadyHydrated := len(s.paperIndex) > 0
	s.paperMu.Unlock()
	if !alreadyHydrated && prevErr == nil && len(prevRaw) > 0 {
		_ = json.Unmarshal(prevRaw, &idx)
	}
	paperBaseURL := "https://paperbirb.perchframe.org/"
	fetched := false
	if err := s.getJSON(bgCtx, paperBaseURL+"catalog.json", &idx); err != nil {
		paperBaseURL = "https://raw.githubusercontent.com/ahze/PaperBIRB/main/"
		if err2 := s.getJSON(bgCtx, paperBaseURL+"catalog.json", &idx); err2 != nil {
			if prevErr == nil {
				_ = json.Unmarshal(prevRaw, &idx)
			}
		} else {
			fetched = true
		}
	} else {
		fetched = true
	}
	if fetched {
		if raw, merr := json.Marshal(&idx); merr == nil {
			if prevErr == nil && len(prevRaw) > 0 && shortHash(prevRaw) != shortHash(raw) {
				invalidateDirFiles(s.paperDir, ".svg")
				invalidateDirFiles(s.paperPropsDir, ".svg")
				bumpCacheRevision()
			}
			_ = writeAtomic(diskPath, raw)
		}
	}
	if len(idx.Species) == 0 && len(idx.Props) == 0 {
		return
	}

	projected, nextIndex, nextPropURLs := projectPaperCatalog(idx, paperBaseURL)

	s.paperMu.Lock()
	if projected.SchemaVersion > 0 {
		s.paperCatalog.SchemaVersion = projected.SchemaVersion
	}
	if len(projected.CanonicalAnchors) > 0 {
		s.paperCatalog.CanonicalAnchors = projected.CanonicalAnchors
	}
	if len(projected.SpeciesAnchors) > 0 {
		s.paperCatalog.SpeciesAnchors = projected.SpeciesAnchors
	}
	if len(projected.SpeciesScales) > 0 {
		s.paperCatalog.SpeciesScales = projected.SpeciesScales
	}
	if len(projected.SpeciesArchetypes) > 0 {
		s.paperCatalog.SpeciesArchetypes = projected.SpeciesArchetypes
	}
	if len(projected.SpeciesMaoriNames) > 0 {
		s.paperCatalog.SpeciesMaoriNames = projected.SpeciesMaoriNames
	}
	if len(projected.SpeciesZones) > 0 {
		s.paperCatalog.SpeciesZones = projected.SpeciesZones
	}
	if len(projected.SpeciesBiomes) > 0 {
		s.paperCatalog.SpeciesBiomes = projected.SpeciesBiomes
	}
	if len(projected.SpeciesActivity) > 0 {
		s.paperCatalog.SpeciesActivity = projected.SpeciesActivity
	}
	if len(projected.SpeciesRegions) > 0 {
		s.paperCatalog.SpeciesRegions = projected.SpeciesRegions
	}
	if len(projected.Props) > 0 {
		s.paperCatalog.Props = projected.Props
		s.paperPropURLs = nextPropURLs
	}
	if len(nextIndex) > 0 {
		s.paperIndex = nextIndex
		s.paperLoaded = true
	}
	s.paperMu.Unlock()
}

// GetPaperCatalog returns PaperBIRB's canonical anchors, per-species metadata, and available props.
func (s *Store) GetPaperCatalog() PaperCatalog {
	s.ensurePaperIndex()
	s.paperMu.Lock()
	defer s.paperMu.Unlock()
	out := PaperCatalog{
		SchemaVersion:     s.paperCatalog.SchemaVersion,
		CanonicalAnchors:  make(map[string][2]int, len(s.paperCatalog.CanonicalAnchors)),
		SpeciesAnchors:    make(map[string]map[string][2]int, len(s.paperCatalog.SpeciesAnchors)),
		SpeciesScales:     make(map[string]float64, len(s.paperCatalog.SpeciesScales)),
		SpeciesArchetypes: make(map[string]string, len(s.paperCatalog.SpeciesArchetypes)),
		SpeciesMaoriNames: make(map[string]string, len(s.paperCatalog.SpeciesMaoriNames)),
		SpeciesZones:      make(map[string][]string, len(s.paperCatalog.SpeciesZones)),
		SpeciesBiomes:     make(map[string][]string, len(s.paperCatalog.SpeciesBiomes)),
		SpeciesActivity:   make(map[string]string, len(s.paperCatalog.SpeciesActivity)),
		SpeciesRegions:    make(map[string][]string, len(s.paperCatalog.SpeciesRegions)),
		Props:             make([]PaperProp, len(s.paperCatalog.Props)),
	}
	for i, p := range s.paperCatalog.Props {
		cp := p
		if p.Contexts != nil {
			cp.Contexts = append([]string(nil), p.Contexts...)
		}
		if p.Triggers != nil {
			cp.Triggers = append([]string(nil), p.Triggers...)
		} else {
			cp.Triggers = []string{}
		}
		if p.CompatibleArchetypes != nil {
			cp.CompatibleArchetypes = append([]string(nil), p.CompatibleArchetypes...)
		}
		if p.Zones != nil {
			cp.Zones = append([]string(nil), p.Zones...)
		}
		if p.Biomes != nil {
			cp.Biomes = append([]string(nil), p.Biomes...)
		}
		if p.Regions != nil {
			cp.Regions = append([]string(nil), p.Regions...)
		}
		out.Props[i] = cp
	}
	for k, v := range s.paperCatalog.CanonicalAnchors {
		out.CanonicalAnchors[k] = v
	}
	for sp, amap := range s.paperCatalog.SpeciesAnchors {
		cp := make(map[string][2]int, len(amap))
		for k, v := range amap {
			cp[k] = v
		}
		out.SpeciesAnchors[sp] = cp
	}
	for sp, sc := range s.paperCatalog.SpeciesScales {
		out.SpeciesScales[sp] = sc
	}
	for sp, arch := range s.paperCatalog.SpeciesArchetypes {
		out.SpeciesArchetypes[sp] = arch
	}
	for sp, mn := range s.paperCatalog.SpeciesMaoriNames {
		out.SpeciesMaoriNames[sp] = mn
	}
	for sp, zones := range s.paperCatalog.SpeciesZones {
		out.SpeciesZones[sp] = append([]string(nil), zones...)
	}
	for sp, biomes := range s.paperCatalog.SpeciesBiomes {
		out.SpeciesBiomes[sp] = append([]string(nil), biomes...)
	}
	for sp, act := range s.paperCatalog.SpeciesActivity {
		out.SpeciesActivity[sp] = act
	}
	for sp, regions := range s.paperCatalog.SpeciesRegions {
		out.SpeciesRegions[sp] = append([]string(nil), regions...)
	}
	return out
}

// GetPaperPropSVG returns cached or freshly fetched PaperBIRB prop SVG bytes.
func (s *Store) GetPaperPropSVG(ctx context.Context, slug string) ([]byte, error) {
	safeSlug := Slug(slug)
	cachePath := filepath.Join(s.paperPropsDir, safeSlug+".svg")
	if raw, err := os.ReadFile(cachePath); err == nil && len(raw) > 100 {
		return raw, nil
	}
	s.ensurePaperIndex()
	s.paperMu.Lock()
	propURL := s.paperPropURLs[safeSlug]
	s.paperMu.Unlock()
	if propURL == "" {
		return nil, fmt.Errorf("paperbirb prop not found: %s", safeSlug)
	}
	raw, err := s.download(ctx, propURL)
	if err != nil || len(raw) <= 100 {
		return nil, fmt.Errorf("paperbirb prop fetch failed: %s", safeSlug)
	}
	_ = writeAtomic(cachePath, raw)
	return raw, nil
}

func (s *Store) fetchPaperBIRBSVG(ctx context.Context, commonName, sciName string) ([]byte, error) {
	s.ensurePaperIndex()
	s.paperMu.Lock()
	var svgURL string
	for _, key := range []string{strings.ToLower(strings.TrimSpace(commonName)), strings.ToLower(strings.TrimSpace(sciName))} {
		if u, ok := s.paperIndex[key]; ok {
			svgURL = u
			break
		}
	}
	s.paperMu.Unlock()
	if svgURL != "" {
		raw, err := s.download(ctx, svgURL)
		if err == nil && len(raw) > 256 {
			return raw, nil
		}
	}
	return nil, fmt.Errorf("paperbirb svg not found")
}

func (s *Store) ensureClassicIndex() {
	s.classicFetchMu.Lock()
	defer s.classicFetchMu.Unlock()

	s.classicMu.Lock()
	ttl := 60 * time.Second
	if s.classicLoaded {
		ttl = 6 * time.Hour
	}
	if time.Since(s.classicLastTry) < ttl {
		s.classicMu.Unlock()
		return
	}
	s.classicLastTry = time.Now()
	s.classicMu.Unlock()

	bgCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var manifest map[string]any
	diskPath := filepath.Join(s.classicDir, "manifest.json")
	if err := s.getJSON(bgCtx, "https://raw.githubusercontent.com/arnegiacomo/fugleramme/"+fuglerammeCommit+"/assets/artwork/classic/manifest.json", &manifest); err != nil {
		if raw, rerr := os.ReadFile(diskPath); rerr == nil {
			_ = json.Unmarshal(raw, &manifest)
		}
	} else if raw, merr := json.Marshal(manifest); merr == nil {
		_ = writeAtomic(diskPath, raw)
	}
	if len(manifest) == 0 {
		return
	}

	nextIndex := make(map[string][]string, len(manifest))
	var perches []string
	const base = "https://raw.githubusercontent.com/arnegiacomo/fugleramme/" + fuglerammeCommit + "/assets/artwork/classic/"
	var variantSuffixRe = regexp.MustCompile(`-\d+$`)
	for rel := range manifest {
		if strings.HasPrefix(rel, "birds/") && strings.HasSuffix(rel, ".webp") {
			stem := strings.TrimSuffix(strings.TrimPrefix(rel, "birds/"), ".webp")
			baseStem := variantSuffixRe.ReplaceAllString(stem, "")
			nextIndex[baseStem] = append(nextIndex[baseStem], base+rel)
		} else if strings.HasPrefix(rel, "perches/") && strings.HasSuffix(rel, ".webp") {
			stem := strings.TrimSuffix(strings.TrimPrefix(rel, "perches/"), ".webp")
			perches = append(perches, stem)
		}
	}
	if len(nextIndex) > 0 {
		s.classicMu.Lock()
		s.classicIndex = nextIndex
		s.classicPerches = perches
		s.classicLoaded = true
		s.classicMu.Unlock()
	}
}

func (s *Store) loadOrFetchClassicBird(ctx context.Context, slug, commonName, sciName string, daySlot int) ([]byte, bool) {
	s.ensureClassicIndex()
	s.classicMu.Lock()
	var variants []string
	for _, cand := range []string{Slug(sciName), Slug(commonName)} {
		if cand == "" || cand == "unknown" {
			continue
		}
		if list, ok := s.classicIndex[cand]; ok && len(list) > 0 {
			variants = append([]string(nil), list...)
			break
		}
	}
	s.classicMu.Unlock()
	if len(variants) == 0 {
		return nil, false
	}
	idx := daySlot % len(variants)
	cacheName := slug + ".webp"
	if idx > 0 {
		cacheName = fmt.Sprintf("%s-v%d.webp", slug, idx)
	}
	classicPath := filepath.Join(s.classicDir, cacheName)
	if raw, err := os.ReadFile(classicPath); err == nil && len(raw) > 512 {
		return raw, true
	}
	raw, err := s.download(ctx, variants[idx])
	if err == nil && len(raw) > 512 {
		_ = writeAtomic(classicPath, raw)
		return raw, true
	}
	return nil, false
}

// GetClassicPerches returns the list of available botanical perch branch slugs from Fugleramme.
func (s *Store) GetClassicPerches() []string {
	s.ensureClassicIndex()
	s.classicMu.Lock()
	defer s.classicMu.Unlock()
	return append([]string(nil), s.classicPerches...)
}

// GetClassicPerch returns cached or freshly fetched WebP bytes for a Fugleramme botanical perch branch.
func (s *Store) GetClassicPerch(ctx context.Context, slug string) ([]byte, error) {
	safeSlug := Slug(slug)
	cachePath := filepath.Join(s.classicPerchDir, safeSlug+".webp")
	if raw, err := os.ReadFile(cachePath); err == nil && len(raw) > 512 {
		return raw, nil
	}
	endpoint := "https://raw.githubusercontent.com/arnegiacomo/fugleramme/" + fuglerammeCommit + "/assets/artwork/classic/perches/" + safeSlug + ".webp"
	raw, err := s.download(ctx, endpoint)
	if err != nil || len(raw) <= 512 {
		return nil, fmt.Errorf("classic perch not found: %s", safeSlug)
	}
	_ = writeAtomic(cachePath, raw)
	return raw, nil
}

func (s *Store) getJSON(ctx context.Context, endpoint string, dst any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(dst)
}

func (s *Store) download(ctx context.Context, target string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
}

func mimeForExt(ext string) string {
	switch strings.ToLower(ext) {
	case ".svg":
		return "image/svg+xml"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	default:
		return "image/jpeg"
	}
}
