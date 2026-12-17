package media

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/url"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/ahze/perchframe/internal/store"
)

//go:embed species_facts.json
var embeddedFactsJSON []byte

// SpeciesFacts holds concise field-guide traits for a bird species.
type SpeciesFacts struct {
	Name         string `json:"name,omitempty"`
	Sci          string `json:"sci,omitempty"`
	Family       string `json:"family,omitempty"`
	EBird        string `json:"ebird,omitempty"`
	Habitat      string `json:"habitat,omitempty"`
	Diet         string `json:"diet,omitempty"`
	Size         string `json:"size,omitempty"`
	Season       string `json:"season,omitempty"`
	Song         string `json:"song,omitempty"`
	Note         string `json:"note,omitempty"`
	Conservation string `json:"conservation,omitempty"`
	Source       string `json:"source,omitempty"`
}

var (
	factsOnce     sync.Once
	factsByName   map[string]SpeciesFacts
	factsBySci    map[string]SpeciesFacts
	factsDiskMu   sync.Mutex
	factsMemCache map[string]map[string]SpeciesFacts
	factsNegCache = make(map[string]time.Time)
)

func loadEmbeddedFacts() {
	factsOnce.Do(func() {
		factsByName = make(map[string]SpeciesFacts)
		factsBySci = make(map[string]SpeciesFacts)
		var list []SpeciesFacts
		if err := json.Unmarshal(embeddedFactsJSON, &list); err != nil {
			return
		}
		for _, f := range list {
			f.Source = "field_guide"
			if f.Name != "" {
				factsByName[strings.ToLower(strings.TrimSpace(f.Name))] = f
			}
			if f.Sci != "" {
				factsBySci[strings.ToLower(strings.TrimSpace(f.Sci))] = f
			}
		}
	})
}

// GetSpeciesFacts returns curated field-guide traits when available, or falls back to
// cached iNaturalist taxonomy/conservation metadata for any species worldwide.
func (s *Store) GetSpeciesFacts(ctx context.Context, commonName, sciName string) SpeciesFacts {
	loadEmbeddedFacts()
	cnKey := strings.ToLower(strings.TrimSpace(commonName))
	sciKey := strings.ToLower(strings.TrimSpace(sciName))

	if f, ok := factsByName[cnKey]; ok {
		return f
	}
	if sciKey != "" {
		if f, ok := factsBySci[sciKey]; ok {
			return f
		}
	}

	// Fallback: check disk cache or query iNaturalist taxa API (free, zero API key)
	cacheKey := sciKey
	if cacheKey == "" {
		cacheKey = cnKey
	}
	if cacheKey == "" {
		return SpeciesFacts{}
	}

	diskPath := filepath.Join(filepath.Dir(s.photoDir), "facts.json")
	now := time.Now()
	factsDiskMu.Lock()
	cached := getFactsMemLocked(diskPath)
	if f, ok := cached[cacheKey]; ok {
		factsDiskMu.Unlock()
		return f
	}
	if negUntil, ok := factsNegCache[cacheKey]; ok && now.Before(negUntil) {
		factsDiskMu.Unlock()
		return SpeciesFacts{Name: commonName, Sci: sciName}
	}
	factsDiskMu.Unlock()

	query := strings.TrimSpace(sciName)
	if query == "" {
		query = strings.TrimSpace(commonName)
	}
	var resp struct {
		Results []struct {
			Name               string `json:"name"`
			PreferredCommon    string `json:"preferred_common_name"`
			ObservationsCount  int    `json:"observations_count"`
			ConservationStatus *struct {
				StatusName string `json:"status_name"`
			} `json:"conservation_status"`
			IconicTaxonName string `json:"iconic_taxon_name"`
		} `json:"results"`
	}
	endpoint := "https://api.inaturalist.org/v1/taxa?q=" + url.QueryEscape(query) + "&per_page=1&is_active=true"
	if err := s.getJSON(ctx, endpoint, &resp); err != nil || len(resp.Results) == 0 {
		factsDiskMu.Lock()
		if len(factsNegCache) > 256 {
			for k, exp := range factsNegCache {
				if now.After(exp) {
					delete(factsNegCache, k)
				}
			}
		}
		factsNegCache[cacheKey] = now.Add(5 * time.Minute)
		factsDiskMu.Unlock()
		return SpeciesFacts{Name: commonName, Sci: sciName}
	}
	r := resp.Results[0]
	cons := "Least Concern"
	if r.ConservationStatus != nil && r.ConservationStatus.StatusName != "" {
		cons = titleWords(strings.ReplaceAll(r.ConservationStatus.StatusName, "_", " "))
	}
	season := "Regional visitor"
	if r.ObservationsCount > 250000 {
		season = "Widespread & common"
	} else if r.ObservationsCount > 50000 {
		season = "Common in range"
	} else if r.ObservationsCount > 0 && r.ObservationsCount < 5000 {
		season = "Uncommon / localized"
	}

	out := SpeciesFacts{
		Name:         commonName,
		Sci:          sciName,
		Family:       r.IconicTaxonName,
		Season:       season,
		Conservation: cons,
		Source:       "inaturalist",
	}
	factsDiskMu.Lock()
	cached = getFactsMemLocked(diskPath)
	cached[cacheKey] = out
	delete(factsNegCache, cacheKey)
	if raw, err := json.MarshalIndent(cached, "", "  "); err == nil {
		_ = writeAtomic(diskPath, raw)
	}
	factsDiskMu.Unlock()
	return out
}

func getFactsMemLocked(path string) map[string]SpeciesFacts {
	if factsMemCache == nil {
		factsMemCache = make(map[string]map[string]SpeciesFacts)
	}
	if m, ok := factsMemCache[path]; ok {
		return m
	}
	m := make(map[string]SpeciesFacts)
	_, _ = store.ReadJSON(path, &m, 0o644)
	factsMemCache[path] = m
	return m
}

func titleWords(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(w[:1]) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}
