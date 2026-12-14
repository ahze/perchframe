package media

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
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
	factsOnce   sync.Once
	factsByName map[string]SpeciesFacts
	factsBySci  map[string]SpeciesFacts
	factsDiskMu sync.Mutex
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
	factsDiskMu.Lock()
	cached := loadFactsDisk(diskPath)
	if f, ok := cached[cacheKey]; ok {
		factsDiskMu.Unlock()
		return f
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
	cached = loadFactsDisk(diskPath)
	cached[cacheKey] = out
	if raw, err := json.MarshalIndent(cached, "", "  "); err == nil {
		_ = writeAtomic(diskPath, raw)
	}
	factsDiskMu.Unlock()
	return out
}

func loadFactsDisk(path string) map[string]SpeciesFacts {
	m := make(map[string]SpeciesFacts)
	raw, err := os.ReadFile(path)
	if err == nil {
		_ = json.Unmarshal(raw, &m)
	}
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
