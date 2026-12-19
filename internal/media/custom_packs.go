package media

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// CustomPackManifest is the open pack.json schema for drop-in PerchFrame art packs
// located under <dataDir>/packs/<pack-id>/pack.json.
type CustomPackManifest struct {
	ID               string            `json:"id"`
	Name             string            `json:"name"`
	Description      string            `json:"description,omitempty"`
	Author           string            `json:"author,omitempty"`
	License          string            `json:"license,omitempty"`
	URL              string            `json:"url,omitempty"`
	Fit              string            `json:"fit,omitempty"`        // "contain" | "cover"
	Background       string            `json:"background,omitempty"` // "dark" | "paper" | "auto"
	RecommendedViews []string          `json:"recommended_views,omitempty"`
	Species          map[string]string `json:"species,omitempty"` // optional slug/name -> relative filename
}

// CustomPackInfo is the public summary returned to the PerchFrame UI.
type CustomPackInfo struct {
	ID               string   `json:"id"`
	StyleKey         Style    `json:"style_key"` // "pack:<id>"
	Name             string   `json:"name"`
	Description      string   `json:"description,omitempty"`
	Author           string   `json:"author,omitempty"`
	License          string   `json:"license,omitempty"`
	URL              string   `json:"url,omitempty"`
	Fit              string   `json:"fit"`
	Background       string   `json:"background"`
	RecommendedViews []string `json:"recommended_views,omitempty"`
	SpeciesCount     int      `json:"species_count"`
	SampleSpecies    string   `json:"sample_species,omitempty"`
}

func (s *Store) packsDir() string {
	// s.photoDir is <dataDir>/cache/photos -> dataDir is two levels up
	return filepath.Join(filepath.Dir(filepath.Dir(s.photoDir)), "packs")
}

// IsCustomPackStyle reports whether st refers to a drop-in custom art pack ("pack:<id>").
func IsCustomPackStyle(st Style) bool {
	raw := strings.ToLower(strings.TrimSpace(string(st)))
	if !strings.HasPrefix(raw, "pack:") {
		return false
	}
	id := strings.TrimPrefix(raw, "pack:")
	return id != "" && Slug(id) == id
}

// ListCustomPacks scans <dataDir>/packs/*/pack.json and returns metadata for all valid packs.
func (s *Store) ListCustomPacks() []CustomPackInfo {
	root := s.packsDir()
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil
	}
	var out []CustomPackInfo
	seen := make(map[string]bool)
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		// Always derive canonical pack ID from the folder name so ListCustomPacks
		// and GetCustomPackImage resolve the exact same directory.
		id := Slug(e.Name())
		if id == "" || id == "unknown" || seen[id] {
			continue
		}
		dir := filepath.Join(root, e.Name())
		manifestPath := filepath.Join(dir, "pack.json")
		raw, rerr := os.ReadFile(manifestPath)
		if rerr != nil {
			continue
		}
		var m CustomPackManifest
		if json.Unmarshal(raw, &m) != nil {
			continue
		}
		seen[id] = true
		name := strings.TrimSpace(m.Name)
		if name == "" {
			name = id
		}
		fit := m.Fit
		if fit != "cover" {
			fit = "contain"
		}
		bg := m.Background
		if bg != "dark" && bg != "paper" {
			bg = "auto"
		}
		count := len(m.Species)
		sample := firstManifestSpecies(m.Species)
		if count == 0 {
			var fileSample string
			count, fileSample = scanPackImages(dir)
			if sample == "" {
				sample = fileSample
			}
		} else if sample == "" {
			_, sample = scanPackImages(dir)
		}
		out = append(out, CustomPackInfo{
			ID:               id,
			StyleKey:         Style("pack:" + id),
			Name:             name,
			Description:      strings.TrimSpace(m.Description),
			Author:           strings.TrimSpace(m.Author),
			License:          strings.TrimSpace(m.License),
			URL:              strings.TrimSpace(m.URL),
			Fit:              fit,
			Background:       bg,
			RecommendedViews: m.RecommendedViews,
			SpeciesCount:     count,
			SampleSpecies:    sample,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func firstManifestSpecies(species map[string]string) string {
	if len(species) == 0 {
		return ""
	}
	keys := make([]string, 0, len(species))
	for k := range species {
		if t := strings.TrimSpace(k); t != "" {
			keys = append(keys, t)
		}
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		return ""
	}
	return keys[0]
}

func scanPackImages(dir string) (int, string) {
	n := 0
	var first string
	for _, sub := range []string{dir, filepath.Join(dir, "birds")} {
		entries, err := os.ReadDir(sub)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			ext := strings.ToLower(filepath.Ext(e.Name()))
			if ext == ".webp" || ext == ".png" || ext == ".svg" || ext == ".jpg" || ext == ".jpeg" {
				n++
				if first == "" {
					first = strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
				}
			}
		}
	}
	return n, first
}

// GetCustomPackImage resolves a bird image from <dataDir>/packs/<packID>/ safely.
func (s *Store) GetCustomPackImage(packID, commonName, sciName string) ([]byte, string, bool) {
	safeID := Slug(packID)
	if safeID == "" || safeID == "unknown" {
		return nil, "", false
	}
	root := s.packsDir()
	packDir := filepath.Join(root, safeID)
	absPackDir, err := filepath.Abs(packDir)
	if err != nil {
		return nil, "", false
	}

	rawManifest, err := os.ReadFile(filepath.Join(absPackDir, "pack.json"))
	if err != nil {
		return nil, "", false
	}
	var m CustomPackManifest
	if json.Unmarshal(rawManifest, &m) != nil {
		return nil, "", false
	}

	readSafe := func(rel string) ([]byte, string, bool) {
		clean := filepath.Clean(strings.TrimLeft(rel, "/\\"))
		full := filepath.Join(absPackDir, clean)
		absFull, aerr := filepath.Abs(full)
		if aerr != nil || !strings.HasPrefix(absFull, absPackDir+string(filepath.Separator)) {
			return nil, "", false
		}
		raw, rerr := os.ReadFile(absFull)
		if rerr != nil || len(raw) < 64 {
			return nil, "", false
		}
		return raw, mimeForExt(filepath.Ext(absFull)), true
	}

	keys := []string{
		Slug(commonName),
		strings.ToLower(strings.TrimSpace(commonName)),
		Slug(sciName),
		strings.ToLower(strings.TrimSpace(sciName)),
	}

	// 1. Explicit manifest species map
	if len(m.Species) > 0 {
		lowerMap := make(map[string]string, len(m.Species))
		for k, v := range m.Species {
			lowerMap[strings.ToLower(strings.TrimSpace(k))] = v
		}
		for _, k := range keys {
			if k == "" || k == "unknown" {
				continue
			}
			if rel, ok := lowerMap[k]; ok {
				if raw, ctype, found := readSafe(rel); found {
					return raw, ctype, true
				}
			}
		}
	}

	// 2. Convention-based filename lookup in <packDir>/ and <packDir>/birds/
	exts := []string{".webp", ".svg", ".png", ".jpg", ".jpeg"}
	for _, base := range []string{"", "birds"} {
		for _, k := range []string{Slug(commonName), Slug(sciName)} {
			if k == "" || k == "unknown" {
				continue
			}
			for _, ext := range exts {
				rel := k + ext
				if base != "" {
					rel = filepath.Join(base, rel)
				}
				if raw, ctype, found := readSafe(rel); found {
					return raw, ctype, true
				}
			}
		}
	}

	return nil, "", false
}
