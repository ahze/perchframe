package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/store"
	"github.com/ahze/perchframe/internal/widgets"
)

type einkTelemetry struct {
	LastPollAt string  `json:"last_poll_at,omitempty"`
	BatteryV   float64 `json:"battery_v,omitempty"`
	RSSI       int     `json:"rssi,omitempty"`
	FW         string  `json:"fw,omitempty"`
}

type einkTelemetryEnvelope struct {
	Schema int                      `json:"schema"`
	Frames map[string]einkTelemetry `json:"frames"`
}

type dismissedEnvelope struct {
	Schema int     `json:"schema"`
	IDs    []int64 `json:"ids"`
}

var (
	knownSettingsKeys = store.KnownJSONKeys(UISettings{})
	knownFrameKeys    = store.KnownJSONKeys(FrameProfile{})
)

func cloneSettings(st UISettings) UISettings {
	out := st
	if len(st.EnabledMedia) > 0 {
		out.EnabledMedia = append([]media.Style(nil), st.EnabledMedia...)
	}
	if len(st.IgnoredSpecies) > 0 {
		out.IgnoredSpecies = append([]string(nil), st.IgnoredSpecies...)
	}
	if st.HasAudio != nil {
		ha := *st.HasAudio
		out.HasAudio = &ha
	}
	return out
}

func cloneFrameProfile(fp FrameProfile) FrameProfile {
	out := fp
	if fp.Current != nil {
		cp := *fp.Current
		out.Current = &cp
	}
	if len(fp.CycleViews) > 0 {
		out.CycleViews = append([]string(nil), fp.CycleViews...)
	}
	if len(fp.MediaPriority) > 0 {
		out.MediaPriority = append([]media.Style(nil), fp.MediaPriority...)
	}
	if len(fp.ViewMediaStyle) > 0 {
		out.ViewMediaStyle = make(map[string]media.Style, len(fp.ViewMediaStyle))
		for k, v := range fp.ViewMediaStyle {
			out.ViewMediaStyle[k] = v
		}
	}
	if len(fp.ViewArtwork) > 0 {
		out.ViewArtwork = make(map[string]ViewArtRule, len(fp.ViewArtwork))
		for k, v := range fp.ViewArtwork {
			var packs []media.Style
			if len(v.Packs) > 0 {
				packs = append([]media.Style(nil), v.Packs...)
			}
			out.ViewArtwork[k] = ViewArtRule{Packs: packs, Mode: v.Mode}
		}
	}
	if fp.HasAudio != nil {
		ha := *fp.HasAudio
		out.HasAudio = &ha
	}
	if fp.Layout != nil {
		raw, err := json.Marshal(fp.Layout)
		if err == nil {
			var l widgets.FrameLayout
			if json.Unmarshal(raw, &l) == nil {
				out.Layout = &l
			}
		}
	}
	return out
}

// cleanFrameForStorage strips transient runtime-only fields before writing frames/<id>.json.
func cleanFrameForStorage(fp FrameProfile) FrameProfile {
	out := cloneFrameProfile(fp)
	out.Schema = store.CurrentSchema
	out.Current = nil
	out.Online = false
	out.NativeApp = false
	out.ActiveMediaStyle = ""
	out.MediaRotateInMin = 0
	out.LastPollAt = ""
	out.EInkBatteryV = 0
	out.EInkRSSI = 0
	out.EInkFW = ""
	return out
}

func (s *Server) saveSettingsFileLocked() error {
	diskSettings := cloneSettings(s.settings)
	diskSettings.Schema = store.CurrentSchema
	// Never overwrite a user's persisted BirdNET/Go2RTC URL on disk with a temporary env override.
	if s.cfg.EnvBirdNET {
		diskSettings.BirdNETURL = s.persistedBirdNETURL
	} else {
		s.persistedBirdNETURL = diskSettings.BirdNETURL
	}
	if s.cfg.EnvGo2RTC {
		diskSettings.Go2RTCURL = s.persistedGo2RTCURL
	} else {
		s.persistedGo2RTCURL = diskSettings.Go2RTCURL
	}
	raw, err := store.MarshalWithSchemaAndExtra(store.CurrentSchema, diskSettings, s.settingsExtra)
	if err != nil {
		return err
	}
	return store.WriteAtomic(s.settingsPath, raw, 0o600)
}

func (s *Server) saveFrameFileLocked(fp FrameProfile) error {
	clean := cleanFrameForStorage(fp)
	var extra map[string]json.RawMessage
	if s.frameExtra != nil {
		extra = s.frameExtra[clean.ID]
	}
	raw, err := store.MarshalWithSchemaAndExtra(store.CurrentSchema, clean, extra)
	if err != nil {
		return err
	}
	return store.WriteAtomic(filepath.Join(s.framesDir, clean.ID+".json"), raw, 0o600)
}

func (s *Server) loadEInkTelemetryLocked() {
	if s.einkTelemetry == nil {
		s.einkTelemetry = make(map[string]einkTelemetry)
	}
	if s.einkTelemetryPath == "" {
		return
	}
	var env einkTelemetryEnvelope
	res, err := store.ReadJSON(s.einkTelemetryPath, &env, 0o600)
	if err == nil && (res.Source == store.SourcePrimary || res.Source == store.SourceBackup) {
		for id, tel := range env.Frames {
			s.einkTelemetry[id] = tel
			if tel.LastPollAt != "" {
				if ts, perr := time.Parse(time.RFC3339, tel.LastPollAt); perr == nil {
					s.einkLastPoll[id] = ts
				}
			}
		}
	}
}

func (s *Server) flushEInkTelemetryLocked(force bool) {
	if s.einkTelemetryPath == "" || len(s.einkTelemetry) == 0 {
		return
	}
	now := time.Now()
	if !force && !s.einkTelemetryWrite.IsZero() && now.Sub(s.einkTelemetryWrite) < 30*time.Minute {
		return
	}
	s.einkTelemetryWrite = now
	raw, err := json.MarshalIndent(einkTelemetryEnvelope{
		Schema: store.CurrentSchema,
		Frames: s.einkTelemetry,
	}, "", "  ")
	if err == nil {
		_ = store.WriteAtomic(s.einkTelemetryPath, raw, 0o600)
	}
}

func (s *Server) loadDismissedIDsLocked() {
	if s.dismissedIDs == nil {
		s.dismissedIDs = make(map[int64]bool)
	}
	if s.dismissedPath == "" {
		return
	}
	var env dismissedEnvelope
	res, err := store.ReadJSON(s.dismissedPath, &env, 0o600)
	if err == nil && (res.Source == store.SourcePrimary || res.Source == store.SourceBackup) {
		for _, id := range env.IDs {
			if id > 0 {
				s.dismissedIDs[id] = true
			}
		}
	}
}

func (s *Server) setDismissedIDLocked(id int64, dismissed bool) error {
	if id <= 0 {
		return nil
	}
	if s.dismissedIDs == nil {
		s.dismissedIDs = make(map[int64]bool)
	}
	if dismissed {
		s.dismissedIDs[id] = true
	} else {
		delete(s.dismissedIDs, id)
	}
	if s.dismissedPath == "" {
		return nil
	}
	ids := make([]int64, 0, len(s.dismissedIDs))
	for k := range s.dismissedIDs {
		ids = append(ids, k)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	if len(ids) > 5000 {
		ids = ids[len(ids)-5000:]
	}
	raw, err := json.MarshalIndent(dismissedEnvelope{
		Schema: store.CurrentSchema,
		IDs:    ids,
	}, "", "  ")
	if err != nil {
		return err
	}
	return store.WriteAtomic(s.dismissedPath, raw, 0o600)
}

func decodeJSONWithRaw(w http.ResponseWriter, r *http.Request, dst any) (map[string]json.RawMessage, error) {
	r.Body = http.MaxBytesReader(w, r.Body, 256*1024)
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(body)
	if err := json.Unmarshal(trimmed, dst); err != nil {
		return nil, err
	}
	var rawMap map[string]json.RawMessage
	if len(trimmed) > 0 && trimmed[0] == '{' {
		_ = json.Unmarshal(trimmed, &rawMap)
	}
	return rawMap, nil
}

// BackupBundle is a portable 1-click JSON export of a PerchFrame Yard's configuration.
type BackupBundle struct {
	Schema        int                         `json:"schema"`
	ExportedAt    string                      `json:"exported_at"`
	Version       string                      `json:"version"`
	Settings      UISettings                  `json:"settings"`
	Frames        []FrameProfile              `json:"frames"`
	CustomWidgets []widgets.Manifest          `json:"custom_widgets,omitempty"`
	Achievements  map[string]savedAchievement `json:"achievements,omitempty"`
	DismissedIDs  []int64                     `json:"dismissed_ids,omitempty"`
}

func (s *Server) handleBackup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if !s.requireAdmin(w, r) {
		return
	}
	includeSecrets := r.URL.Query().Get("include_secrets") == "1"

	s.mu.RLock()
	st := cloneSettings(s.settings)
	if !includeSecrets {
		st = redactSettingsForPublic(st)
	}
	secretKeys := s.widgets.SecretConfigKeys()
	frames := make([]FrameProfile, 0, len(s.frames))
	for _, fp := range s.frames {
		clean := cleanFrameForStorage(fp)
		if !includeSecrets {
			clean = redactFrameForPublic(clean, secretKeys)
		}
		frames = append(frames, clean)
	}
	sort.Slice(frames, func(i, j int) bool {
		if frames[i].ID == "default" {
			return true
		}
		if frames[j].ID == "default" {
			return false
		}
		return frames[i].ID < frames[j].ID
	})
	var ach map[string]savedAchievement
	if len(s.achievementsCache) > 0 {
		ach = make(map[string]savedAchievement, len(s.achievementsCache))
		for k, v := range s.achievementsCache {
			ach[k] = v
		}
	}
	var dismissed []int64
	for id := range s.dismissedIDs {
		dismissed = append(dismissed, id)
	}
	sort.Slice(dismissed, func(i, j int) bool { return dismissed[i] < dismissed[j] })
	s.mu.RUnlock()

	var customWidgets []widgets.Manifest
	for _, m := range s.widgets.List() {
		if !m.Builtin {
			customWidgets = append(customWidgets, m)
		}
	}

	bundle := BackupBundle{
		Schema:        store.CurrentSchema,
		ExportedAt:    time.Now().UTC().Format(time.RFC3339),
		Version:       s.serverVersion(),
		Settings:      st,
		Frames:        frames,
		CustomWidgets: customWidgets,
		Achievements:  ach,
		DismissedIDs:  dismissed,
	}
	filename := fmt.Sprintf("perchframe-backup-%s.json", time.Now().Format("2006-01-02"))
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(bundle)
}

func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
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
	var bundle BackupBundle
	if _, err := decodeJSONWithRaw(w, r, &bundle); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid backup json"})
		return
	}
	if bundle.Schema > store.CurrentSchema {
		writeJSON(w, http.StatusConflict, map[string]string{
			"error": fmt.Sprintf("backup was created by a newer PerchFrame schema (%d); upgrade PerchFrame before restoring", bundle.Schema),
		})
		return
	}

	s.mu.Lock()
	nextSettings := bundle.Settings
	if nextSettings.AlertWebhookURL == "configured" || nextSettings.AlertWebhookURL == "" {
		if nextSettings.AlertWebhookURL == "configured" {
			nextSettings.AlertWebhookURL = s.settings.AlertWebhookURL
		}
	}
	if nextSettings.IngestToken == "configured" {
		nextSettings.IngestToken = s.settings.IngestToken
	}
	if strings.TrimSpace(nextSettings.BirdNETURL) == "" {
		nextSettings.BirdNETURL = s.settings.BirdNETURL
	}
	s.settings = nextSettings
	s.settingsCorrupt = false
	s.settingsFutureSchema = 0
	s.normalizeSettings()
	if s.cfg.EnvBirdNET {
		s.settings.BirdNETURL = s.cfg.BirdNETURL
	}
	if s.cfg.EnvGo2RTC {
		s.settings.Go2RTCURL = s.cfg.Go2RTCURL
	}
	s.applyConnectionSettings()
	_ = s.saveSettingsFileLocked()

	secretKeys := s.widgets.SecretConfigKeys()
	restoredFrames := 0
	for _, incoming := range bundle.Frames {
		if strings.TrimSpace(incoming.ID) == "" {
			continue
		}
		fp := normalizeFrame(incoming)
		if existing, ok := s.frames[fp.ID]; ok {
			fp = preserveRememberedFrameSettingsWithSecrets(existing, fp, secretKeys)
		}
		delete(s.corruptFrames, fp.ID)
		delete(s.frameFutureSchema, fp.ID)
		s.frames[fp.ID] = fp
		_ = s.saveFrameFileLocked(fp)
		restoredFrames++
	}
	if len(bundle.Achievements) > 0 {
		if s.achievementsCache == nil {
			s.achievementsCache = make(map[string]savedAchievement)
		}
		for k, v := range bundle.Achievements {
			s.achievementsCache[k] = v
		}
		s.achievementsLoaded = true
		diskPath := filepath.Join(filepath.Dir(s.framesDir), "achievements.json")
		if raw, err := json.MarshalIndent(s.achievementsCache, "", "  "); err == nil {
			_ = store.WriteAtomic(diskPath, raw, 0o600)
		}
	}
	for _, id := range bundle.DismissedIDs {
		if id > 0 {
			_ = s.setDismissedIDLocked(id, true)
		}
	}
	savedSettings := s.settings
	s.mu.Unlock()

	s.broadcast("settings", redactSettingsForPublic(savedSettings))
	s.broadcast("frame_command", map[string]string{"action": "reload"})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":              true,
		"restored_frames": restoredFrames,
	})
}
