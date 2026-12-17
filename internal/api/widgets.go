package api

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/weather"
	"github.com/ahze/perchframe/internal/widgets"
)

func (s *Server) handleWidgets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, s.widgets.PublicList())
}

func (s *Server) handleWidgetPresets(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"live": widgets.DefaultLiveLayout(),
		"eink": widgets.DefaultEInkLayout(),
	})
}

func (s *Server) handleWidgetInstall(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireSameOriginWrite(w, r) || !s.requireAdmin(w, r) {
		return
	}
	var body struct {
		URL string `json:"url"`
	}
	if err := decodeJSON(w, r, &body); err != nil || strings.TrimSpace(body.URL) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": "url is required"})
		return
	}
	m, err := s.widgets.InstallFromURL(r.Context(), body.URL)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "widget": m})
}

func (s *Server) handleWidgetByID(w http.ResponseWriter, r *http.Request) {
	id := strings.Trim(strings.TrimPrefix(r.URL.Path, "/api/widgets/"), "/")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !requireSameOriginWrite(w, r) || !s.requireAdmin(w, r) {
		return
	}
	if err := s.widgets.Remove(id); err != nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"ok": false, "error": "widget not found"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "id": id})
}

func (s *Server) evalLayoutCustomWidgets(ctx context.Context, layout *widgets.FrameLayout, yardTitle string, loc birdnet.Location, latest *birdnet.Detection, wx weather.Info, todaySpecies, todayCalls int) map[string]widgets.RenderedCustom {
	if layout == nil {
		return nil
	}
	slides := layout.EffectiveSlides()
	if len(slides) == 0 {
		return nil
	}
	type evalJob struct {
		slideID  string
		tile     widgets.Tile
		manifest widgets.Manifest
	}
	var jobs []evalJob
	for _, sl := range slides {
		if sl.Disabled {
			continue
		}
		for _, t := range sl.Tiles {
			m, ok := s.widgets.GetCustom(t.Type)
			if !ok {
				continue
			}
			jobs = append(jobs, evalJob{slideID: sl.ID, tile: t, manifest: m})
		}
	}
	if len(jobs) == 0 {
		return nil
	}

	now := s.nowInLocation(loc)
	birdMap := map[string]any{}
	if latest != nil {
		birdMap["common_name"] = latest.CommonName
		birdMap["scientific_name"] = latest.ScientificName
		birdMap["confidence"] = latest.Confidence
		birdMap["time"] = latest.Time
		birdMap["source"] = latest.Source
	}
	builtins := map[string]any{
		"yard":    map[string]any{"title": yardTitle},
		"bird":    birdMap,
		"weather": map[string]any{"temp_f": wx.TempF, "condition": wx.Condition, "available": wx.Available},
		"stats":   map[string]any{"today_species": todaySpecies, "today_calls": todayCalls},
		"clock":   map[string]any{"time": now.Format("3:04 PM"), "time24": now.Format("15:04"), "date": now.Format("Mon, Jan 2")},
	}

	evalCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	out := make(map[string]widgets.RenderedCustom, len(jobs)*2)
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, job := range jobs {
		wg.Add(1)
		go func(j evalJob) {
			defer wg.Done()
			res := s.widgets.EvalCustom(evalCtx, j.manifest, j.tile.Config, builtins)
			mu.Lock()
			if j.slideID != "" {
				out[j.slideID+":"+j.tile.ID] = res
			}
			if _, exists := out[j.tile.ID]; !exists {
				out[j.tile.ID] = res
			}
			mu.Unlock()
		}(job)
	}
	wg.Wait()
	return out
}

func (s *Server) evalFrameCustomWidgets(ctx context.Context, frame FrameProfile, yardTitle string, loc birdnet.Location, latest *birdnet.Detection, wx weather.Info, todaySpecies, todayCalls int) map[string]widgets.RenderedCustom {
	return s.evalLayoutCustomWidgets(ctx, frame.Layout, yardTitle, loc, latest, wx, todaySpecies, todayCalls)
}
