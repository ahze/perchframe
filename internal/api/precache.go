package api

import (
	"context"
	"net/http"
	"sync"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/media"
)

// PrecacheStatus tracks progress of an offline art pre-cache job for yard species.
type PrecacheStatus struct {
	Running    bool   `json:"running"`
	Total      int    `json:"total"`
	Done       int    `json:"done"`
	Cached     int    `json:"cached"`
	Packs      int    `json:"packs"`
	FinishedAt string `json:"finished_at,omitempty"`
}

func (s *Server) handleCachePrecache(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		s.precacheMu.Lock()
		st := s.precache
		s.precacheMu.Unlock()
		writeJSON(w, http.StatusOK, st)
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

	s.precacheMu.Lock()
	if s.precache.Running {
		st := s.precache
		s.precacheMu.Unlock()
		writeJSON(w, http.StatusOK, st)
		return
	}
	s.precacheMu.Unlock()

	s.mu.RLock()
	seenPacks := make(map[media.Style]bool, 4)
	var enabled []media.Style
	addPack := func(st media.Style) {
		st = media.NormalizeStyle(st)
		if !seenPacks[st] {
			seenPacks[st] = true
			enabled = append(enabled, st)
		}
	}
	if def, ok := s.frames["default"]; ok {
		for _, st := range def.MediaPriority {
			addPack(st)
		}
	}
	for _, fp := range s.frames {
		if fp.SyncFrom == "" && !fp.InheritArtwork {
			for _, st := range fp.MediaPriority {
				addPack(st)
			}
		}
	}
	for _, st := range s.settings.EnabledMedia {
		addPack(st)
	}
	ignored := append([]string(nil), s.settings.IgnoredSpecies...)
	s.mu.RUnlock()
	if len(enabled) == 0 {
		enabled = []media.Style{media.StylePaperBIRB, media.StyleClassic, media.StyleIllustrated, media.StylePhoto}
	}

	species, err := s.birdnet.FetchSpeciesSummary(r.Context())
	if err != nil || len(species) == 0 {
		if dets, derr := s.birdnet.FetchDetections(r.Context(), 250, ""); derr == nil {
			seen := make(map[string]bool)
			for _, d := range dets {
				k := media.Slug(d.CommonName)
				if k == "" || seen[k] {
					continue
				}
				seen[k] = true
				species = append(species, birdnet.SpeciesSummary{
					CommonName:     d.CommonName,
					ScientificName: d.ScientificName,
				})
			}
		}
	}
	if len(ignored) > 0 && len(species) > 0 {
		filtered := make([]birdnet.SpeciesSummary, 0, len(species))
		for _, sp := range species {
			if !isIgnoredSpecies(ignored, sp.CommonName) {
				filtered = append(filtered, sp)
			}
		}
		species = filtered
	}

	s.precacheMu.Lock()
	if s.precache.Running {
		st := s.precache
		s.precacheMu.Unlock()
		writeJSON(w, http.StatusOK, st)
		return
	}
	s.precache = PrecacheStatus{
		Running: len(species) > 0,
		Total:   len(species),
		Done:    0,
		Cached:  0,
		Packs:   len(enabled),
	}
	if len(species) == 0 {
		s.precache.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	}
	st := s.precache
	s.precacheMu.Unlock()

	if len(species) > 0 {
		go s.runPrecacheJob(species, enabled)
	}
	writeJSON(w, http.StatusOK, st)
}

func (s *Server) runPrecacheJob(species []birdnet.SpeciesSummary, styles []media.Style) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Cap concurrent fetches so we stay polite to upstream GitHub/iNaturalist/Wikipedia APIs.
	const workers = 3
	ch := make(chan birdnet.SpeciesSummary, len(species))
	for _, sp := range species {
		ch <- sp
	}
	close(ch)

	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for sp := range ch {
				if ctx.Err() != nil {
					return
				}
				slug := media.Slug(sp.CommonName)
				gotAny := false
				for _, st := range styles {
					perCtx, perCancel := context.WithTimeout(ctx, 12*time.Second)
					if _, _, _, err := s.media.GetImageByOrderSized(perCtx, slug, sp.CommonName, sp.ScientificName, []media.Style{st}, 0); err == nil {
						gotAny = true
					}
					perCancel()
				}
				s.precacheMu.Lock()
				s.precache.Done++
				if gotAny {
					s.precache.Cached++
				}
				s.precacheMu.Unlock()
			}
		}()
	}
	wg.Wait()

	s.precacheMu.Lock()
	s.precache.Running = false
	s.precache.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	s.precacheMu.Unlock()
}
