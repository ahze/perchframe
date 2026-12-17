package api

import (
	"context"
	"crypto/subtle"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/notify"
)

type ingestPayload struct {
	CommonName     string  `json:"common_name"`
	ScientificName string  `json:"scientific_name"`
	SpeciesCode    string  `json:"species_code"`
	Confidence     float64 `json:"confidence"`
	Source         string  `json:"source"`
	Timestamp      string  `json:"timestamp"`
	ImageURL       string  `json:"image_url"`
	AudioURL       string  `json:"audio_url"`
	ExternalID     string  `json:"external_id"`
}

func (s *Server) handleIngest(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	token := strings.TrimSpace(s.settings.IngestToken)
	if token == "" {
		token = s.cfg.IngestToken
	}
	frigateBase := strings.TrimSpace(s.settings.FrigateURL)
	style := s.frames["default"].MediaStyle
	s.mu.RUnlock()

	ct := strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type")))
	if !strings.HasPrefix(ct, "application/json") {
		writeJSON(w, http.StatusUnsupportedMediaType, map[string]string{"error": "application/json required"})
		return
	}

	if token != "" {
		got := strings.TrimSpace(r.Header.Get("X-PerchFrame-Token"))
		if got == "" {
			if auth := strings.TrimSpace(r.Header.Get("Authorization")); strings.HasPrefix(strings.ToLower(auth), "bearer ") {
				got = strings.TrimSpace(auth[7:])
			}
		}
		if subtle.ConstantTimeCompare([]byte(got), []byte(token)) != 1 {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid or missing ingest token"})
			return
		}
	} else {
		// Without an explicit ingest token, block cross-site browser requests and require admin if PIN is enabled.
		if !requireSameOriginWrite(w, r) {
			return
		}
		if !s.requireAdmin(w, r) {
			return
		}
	}

	var p ingestPayload
	if err := decodeJSON(w, r, &p); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json: " + err.Error()})
		return
	}
	if strings.TrimSpace(p.CommonName) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "common_name is required"})
		return
	}

	// Only allow proxying snapshots from the configured Frigate host to prevent arbitrary SSRF.
	safeImageURL := ""
	if rawImg := strings.TrimSpace(p.ImageURL); rawImg != "" && isAllowedSnapshotURL(rawImg, frigateBase) {
		safeImageURL = rawImg
	}

	conf := int(p.Confidence)
	if p.Confidence > 0 && p.Confidence <= 1.0 {
		conf = int(p.Confidence * 100)
	}
	if conf <= 0 {
		conf = 85
	}

	det := birdnet.Detection{
		CommonName:     strings.TrimSpace(p.CommonName),
		ScientificName: strings.TrimSpace(p.ScientificName),
		SpeciesCode:    strings.TrimSpace(p.SpeciesCode),
		Confidence:     conf,
		Source:         strings.TrimSpace(p.Source),
		Timestamp:      strings.TrimSpace(p.Timestamp),
		AudioURL:       strings.TrimSpace(p.AudioURL),
		Verified:       "unverified",
	}
	stored, added := s.ingest.Add(det, safeImageURL, p.ExternalID)
	if safeImageURL != "" && style == media.StylePhoto {
		stored.PhotoURL = fmt.Sprintf("/api/ingest/snapshot/%d", stored.ID)
	} else {
		stored.PhotoURL = media.PhotoURL(stored.CommonName, stored.ScientificName, style)
	}

	if added {
		s.recordAndBroadcastDetection(stored)
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":        true,
		"added":     added,
		"detection": stored,
	})
}

func (s *Server) handleIngestSnapshot(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	idStr := strings.TrimPrefix(r.URL.Path, "/api/ingest/snapshot/")
	id, err := strconv.ParseInt(strings.TrimSpace(idStr), 10, 64)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	snapURL, ok := s.ingest.SnapshotURL(id)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if err := s.frigate.ProxyImage(r.Context(), snapURL, w); err != nil {
		http.Error(w, "snapshot unavailable", http.StatusBadGateway)
	}
}

func (s *Server) handleSummary(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	s.mu.RLock()
	title := s.settings.Title
	loc := s.location
	lifeCount := len(s.lifeListCount)
	s.mu.RUnlock()

	now := s.nowInLocation(loc)
	todayStr := now.Format("2006-01-02")

	dets, err := s.birdnet.FetchDetections(ctx, 100, todayStr)
	online := err == nil
	ingested := s.ingest.List(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()), 100)
	merged := mergeDetections(dets, ingested)
	normalizeDetectionsTZ(merged, now.Location())

	speciesSet := make(map[string]struct{})
	todayCalls := 0
	for _, d := range merged {
		if d.Date == todayStr {
			todayCalls++
			speciesSet[strings.ToLower(strings.TrimSpace(d.CommonName))] = struct{}{}
		}
	}

	s.hubMu.Lock()
	framesOnline := len(s.clients)
	s.hubMu.Unlock()

	resp := map[string]any{
		"title":            title,
		"online":           online,
		"frames_online":    framesOnline,
		"detections_today": todayCalls,
		"species_today":    len(speciesSet),
		"life_list_count":  lifeCount,
		"ingested_count":   s.ingest.Count(),
		"updated_at":       time.Now().UTC().Format(time.RFC3339),
	}
	if len(merged) > 0 {
		last := merged[0]
		resp["last_bird"] = last.CommonName
		resp["last_scientific"] = last.ScientificName
		resp["last_confidence"] = last.Confidence
		resp["last_source"] = last.Source
		resp["last_time"] = last.Time
		resp["last_timestamp"] = last.Timestamp
	}
	writeJSON(w, http.StatusOK, resp)
}

func (s *Server) handleNotifyTest(w http.ResponseWriter, r *http.Request) {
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
		URL string `json:"url"`
	}
	_ = decodeJSON(w, r, &body)

	target := strings.TrimSpace(body.URL)
	if target == "" {
		s.mu.RLock()
		target = strings.TrimSpace(s.settings.AlertWebhookURL)
		s.mu.RUnlock()
	}
	if target == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "enter a webhook URL first"})
		return
	}

	err := s.notifier.Send(r.Context(), target, notify.Event{
		Kind:           "test",
		CommonName:     "Northern Cardinal",
		ScientificName: "Cardinalis cardinalis",
		Confidence:     96,
		Source:         "PerchFrame Test",
		Title:          "PerchFrame Test Alert",
		Message:        "Your PerchFrame notifications are connected and ready for Life Birds and uncommon visitors.",
	})
	if err != nil {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) recordAndBroadcastDetection(det birdnet.Detection) {
	s.birdnet.InvalidateCache()
	if strings.EqualFold(det.Verified, "false_positive") || strings.EqualFold(det.Verified, "dismissed") {
		return
	}
	s.mu.Lock()
	if s.dismissedIDs[det.ID] || isIgnoredSpecies(s.settings.IgnoredSpecies, det.CommonName) {
		s.mu.Unlock()
		return
	}
	minConf := s.settings.MinConfidence
	if minConf > 0 && det.Confidence > 0 && det.Confidence < minConf && !strings.EqualFold(det.Verified, "correct") && !strings.EqualFold(det.Verified, "confirmed") {
		s.mu.Unlock()
		return
	}
	key := strings.ToLower(strings.TrimSpace(det.CommonName))
	prevCount := s.lifeListCount[key]
	ready := s.lifeListReady
	highConfForMilestone := det.Confidence == 0 || det.Confidence >= max(minConf, 75) || strings.EqualFold(det.Verified, "correct") || strings.EqualFold(det.Verified, "confirmed")
	if highConfForMilestone {
		s.lifeListCount[key] = prevCount + 1
	}
	nowLocal := s.nowInLocation(s.location)
	todayStr := nowLocal.Format("2006-01-02")
	firstOfSpeciesToday := false
	if s.lastChimeSpecies == nil {
		s.lastChimeSpecies = make(map[string]string)
	}
	if s.lastChimeSpecies[key] != todayStr {
		s.lastChimeSpecies[key] = todayStr
		firstOfSpeciesToday = true
		if len(s.lastChimeSpecies) > 512 {
			for k, d := range s.lastChimeSpecies {
				if d != todayStr {
					delete(s.lastChimeSpecies, k)
				}
			}
		}
	}
	webhookURL := strings.TrimSpace(s.settings.AlertWebhookURL)
	alertLife := s.settings.AlertOnLifeBird
	alertRare := s.settings.AlertOnRare
	s.mu.Unlock()

	det.IsLifeBird = ready && prevCount == 0 && highConfForMilestone
	isRare := ready && prevCount > 0 && prevCount <= 3 && highConfForMilestone
	det.ShouldChime = firstOfSpeciesToday || det.IsLifeBird || isRare
	s.broadcast("detection", det)

	if webhookURL == "" {
		return
	}
	if det.IsLifeBird && alertLife {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if err := s.notifier.Send(ctx, webhookURL, notify.Event{
				Kind:           "life_bird",
				CommonName:     det.CommonName,
				ScientificName: det.ScientificName,
				Confidence:     det.Confidence,
				Source:         det.Source,
				Timestamp:      det.Timestamp,
			}); err != nil {
				log.Printf("alert webhook (life_bird): %v", err)
			}
		}()
	} else if isRare && alertRare {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
			defer cancel()
			if err := s.notifier.Send(ctx, webhookURL, notify.Event{
				Kind:           "rare_bird",
				CommonName:     det.CommonName,
				ScientificName: det.ScientificName,
				Confidence:     det.Confidence,
				Source:         det.Source,
				Timestamp:      det.Timestamp,
			}); err != nil {
				log.Printf("alert webhook (rare_bird): %v", err)
			}
		}()
	}
}

func (s *Server) frigateLoop(ctx context.Context) {
	ticker := time.NewTicker(20 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.mu.RLock()
			fURL := strings.TrimSpace(s.settings.FrigateURL)
			fCams := strings.TrimSpace(s.settings.FrigateCameras)
			style := s.frames["default"].MediaStyle
			s.mu.RUnlock()
			if fURL == "" {
				continue
			}

			pollCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			events, err := s.frigate.FetchBirdEvents(pollCtx, fURL, fCams, 20)
			cancel()
			if err != nil {
				continue
			}

			// Process oldest-first so live SSE shows newest last
			for i := len(events) - 1; i >= 0; i-- {
				ev := events[i]
				det, added := s.ingest.Add(ev.ToDetection(), ev.SnapshotURL, "frigate:"+ev.EventID)
				if !added {
					continue
				}
				if ev.SnapshotURL != "" && style == media.StylePhoto {
					det.PhotoURL = fmt.Sprintf("/api/ingest/snapshot/%d", det.ID)
				} else {
					det.PhotoURL = media.PhotoURL(det.CommonName, det.ScientificName, style)
				}
				s.recordAndBroadcastDetection(det)
			}
		}
	}
}

func mergeDetections(primary, extra []birdnet.Detection) []birdnet.Detection {
	if len(extra) == 0 {
		return primary
	}
	if len(primary) == 0 {
		return extra
	}
	seen := make(map[string]struct{}, len(primary))
	out := make([]birdnet.Detection, 0, len(primary)+len(extra))
	for _, d := range primary {
		out = append(out, d)
		seen[strings.ToLower(d.CommonName)+"|"+d.Timestamp] = struct{}{}
	}
	for _, d := range extra {
		k := strings.ToLower(d.CommonName) + "|" + d.Timestamp
		if _, dup := seen[k]; dup {
			continue
		}
		out = append(out, d)
	}
	// Sort newest-first by RFC3339 timestamp (falls back cleanly to Date+Time)
	for i := 1; i < len(out); i++ {
		cur := out[i]
		curKey := detectionSortKey(cur)
		j := i - 1
		for j >= 0 && detectionSortKey(out[j]) < curKey {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = cur
	}
	return out
}

func detectionSortKey(d birdnet.Detection) string {
	if d.Timestamp != "" {
		return d.Timestamp
	}
	return d.Date + "T" + d.Time
}

// normalizeDetectionsTZ aligns each detection's Date and Time fields to the BirdNET location's
// timezone so UTC containers and cross-provider sightings (Frigate, webhooks, BirdWeather) match today's counts.
func normalizeDetectionsTZ(dets []birdnet.Detection, loc *time.Location) {
	if loc == nil {
		return
	}
	for i := range dets {
		tsRaw := strings.TrimSpace(dets[i].Timestamp)
		if tsRaw == "" {
			continue
		}
		if ts, err := time.Parse(time.RFC3339Nano, tsRaw); err == nil {
			local := ts.In(loc)
			dets[i].Date = local.Format("2006-01-02")
			dets[i].Time = local.Format("15:04:05")
		}
	}
}

func isAllowedSnapshotURL(rawImg, frigateBase string) bool {
	if frigateBase == "" {
		return false
	}
	u, err := url.Parse(rawImg)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return false
	}
	f, err := url.Parse(frigateBase)
	if err != nil || f.Host == "" {
		return false
	}
	return strings.EqualFold(u.Host, f.Host)
}
