package ingest

import (
	"bytes"
	"encoding/json"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/store"
)

const (
	idBase     int64 = 900_000_000
	maxRecords       = 2000
)

// Record pairs a normalized BirdNET detection with optional camera snapshot metadata.
type Record struct {
	Detection   birdnet.Detection `json:"detection"`
	SnapshotURL string            `json:"snapshot_url,omitempty"`
	ExternalID  string            `json:"external_id,omitempty"`
}

type persistedEnvelope struct {
	Schema  int      `json:"schema,omitempty"`
	NextID  int64    `json:"next_id,omitempty"`
	Records []Record `json:"records"`
}

var knownIngestKeys = store.KnownJSONKeys(persistedEnvelope{})

// Store manages persisted webhook and Frigate camera bird detections.
type Store struct {
	path string

	mu      sync.RWMutex
	records []Record
	nextID  int64
	corrupt bool
	warning string
	extra   map[string]json.RawMessage
}

// NewStore loads or initializes <dataDir>/ingested.json (accepting both v1 schema envelopes
// and legacy bare JSON arrays, with automatic .bak recovery).
func NewStore(dataDir string) *Store {
	s := &Store{
		path:   filepath.Join(dataDir, "ingested.json"),
		nextID: idBase,
	}
	var raw json.RawMessage
	res, err := store.ReadJSON(s.path, &raw, 0o600)
	if res.Warning != "" {
		s.warning = res.Warning
	}
	switch res.Source {
	case store.SourceMissing:
		return s
	case store.SourcePrimary, store.SourceBackup:
		trimmed := bytes.TrimSpace(raw)
		if len(trimmed) > 0 && trimmed[0] == '[' {
			var recs []Record
			if json.Unmarshal(trimmed, &recs) == nil {
				s.records = recs
			}
		} else {
			var env persistedEnvelope
			if json.Unmarshal(trimmed, &env) == nil {
				s.records = env.Records
				if env.NextID > s.nextID {
					s.nextID = env.NextID
				}
				s.extra = store.ExtractExtra(res.RawMap, knownIngestKeys)
			}
		}
		for _, r := range s.records {
			if r.Detection.ID >= s.nextID {
				s.nextID = r.Detection.ID + 1
			}
		}
	default:
		_ = err
		s.corrupt = true
		// Advance ID base using wall clock so new session IDs cannot collide with unreadable history.
		s.nextID = idBase + (time.Now().UTC().Unix() % 100_000_000)
	}
	return s
}

// Warning returns any startup recovery or corruption message.
func (s *Store) Warning() string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.warning
}

// Add inserts a detection if it is not a duplicate, persisting atomically to disk.
// Returns the stored Detection and whether it was newly added.
func (s *Store) Add(det birdnet.Detection, snapshotURL, externalID string) (birdnet.Detection, bool) {
	return s.AddInLocation(det, snapshotURL, externalID, time.Local)
}

// AddInLocation normalizes timestamps into loc (or time.Local when nil) and persists atomically.
func (s *Store) AddInLocation(det birdnet.Detection, snapshotURL, externalID string, loc *time.Location) (birdnet.Detection, bool) {
	if loc == nil {
		loc = time.Local
	}
	det.CommonName = strings.TrimSpace(det.CommonName)
	det.ScientificName = strings.TrimSpace(det.ScientificName)
	det.Source = strings.TrimSpace(det.Source)
	if det.CommonName == "" {
		det.CommonName = "Backyard Bird"
	}
	if det.Source == "" {
		det.Source = "Webhook"
	}
	if det.Confidence <= 0 {
		det.Confidence = 85
	}
	if det.Confidence > 100 {
		det.Confidence = 100
	}

	ts := parseTimestamp(det.Timestamp)
	det.Timestamp = ts.UTC().Format(time.RFC3339)
	localTS := ts.In(loc)
	if det.Date == "" {
		det.Date = localTS.Format("2006-01-02")
	}
	if det.Time == "" {
		det.Time = localTS.Format("15:04:05")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	extID := strings.TrimSpace(externalID)
	for _, existing := range s.records {
		if extID != "" && existing.ExternalID == extID {
			return existing.Detection, false
		}
		if strings.EqualFold(existing.Detection.CommonName, det.CommonName) &&
			strings.EqualFold(existing.Detection.Source, det.Source) &&
			existing.Detection.Timestamp == det.Timestamp {
			return existing.Detection, false
		}
	}

	det.ID = s.nextID
	s.nextID++
	rec := Record{
		Detection:   det,
		SnapshotURL: strings.TrimSpace(snapshotURL),
		ExternalID:  extID,
	}
	s.records = append([]Record{rec}, s.records...)
	sort.SliceStable(s.records, func(i, j int) bool {
		return s.records[i].Detection.Timestamp > s.records[j].Detection.Timestamp
	})
	if len(s.records) > maxRecords {
		s.records = s.records[:maxRecords]
	}
	if !s.corrupt {
		_ = s.saveLocked()
	}
	return det, true
}

// List returns newest-first ingested detections since the given time (zero = all).
func (s *Store) List(since time.Time, limit int) []birdnet.Detection {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]birdnet.Detection, 0, min(len(s.records), max(limit, 16)))
	for _, r := range s.records {
		if !since.IsZero() {
			if ts := parseTimestamp(r.Detection.Timestamp); ts.Before(since) {
				continue
			}
		}
		out = append(out, r.Detection)
		if limit > 0 && len(out) >= limit {
			break
		}
	}
	return out
}

// SnapshotURL returns the stored upstream snapshot URL for an ingested detection ID.
func (s *Store) SnapshotURL(id int64) (string, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.records {
		if r.Detection.ID == id && r.SnapshotURL != "" {
			return r.SnapshotURL, true
		}
	}
	return "", false
}

// Count returns total stored ingested detections.
func (s *Store) Count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.records)
}

func (s *Store) saveLocked() error {
	env := persistedEnvelope{
		Schema:  store.CurrentSchema,
		NextID:  s.nextID,
		Records: s.records,
	}
	raw, err := store.MarshalWithSchemaAndExtra(store.CurrentSchema, env, s.extra)
	if err != nil {
		return err
	}
	return store.WriteAtomic(s.path, raw, 0o600)
}

func parseTimestamp(raw string) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Now().UTC()
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Now().UTC()
}
