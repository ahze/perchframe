package ingest

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
)

const (
	maxRecords = 2000
	idBase     = int64(900000000) // avoids colliding with BirdNET-Go SQLite row IDs
)

// Record is a persisted ingested sighting with optional upstream snapshot URL.
type Record struct {
	Detection   birdnet.Detection `json:"detection"`
	SnapshotURL string            `json:"snapshot_url,omitempty"`
	ExternalID  string            `json:"external_id,omitempty"`
}

// Store persists externally ingested detections (webhooks, Frigate, Bird Buddy, HA).
type Store struct {
	path string

	mu      sync.RWMutex
	nextID  int64
	records []Record
}

// NewStore loads or initializes <dataDir>/ingested.json.
func NewStore(dataDir string) *Store {
	s := &Store{
		path:   filepath.Join(dataDir, "ingested.json"),
		nextID: idBase,
	}
	if raw, err := os.ReadFile(s.path); err == nil {
		var recs []Record
		if json.Unmarshal(raw, &recs) == nil {
			s.records = recs
			for _, r := range recs {
				if r.Detection.ID >= s.nextID {
					s.nextID = r.Detection.ID + 1
				}
			}
		}
	}
	return s
}

// Add inserts a detection if it is not a duplicate, persisting atomically to disk.
// Returns the stored Detection and whether it was newly added.
func (s *Store) Add(det birdnet.Detection, snapshotURL, externalID string) (birdnet.Detection, bool) {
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
	if det.Date == "" {
		det.Date = ts.Local().Format("2006-01-02")
	}
	if det.Time == "" {
		det.Time = ts.Local().Format("15:04:05")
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
	_ = s.saveLocked()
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
	raw, err := json.Marshal(s.records)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.path), ".ingested-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, s.path)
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
