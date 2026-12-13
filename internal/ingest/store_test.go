package ingest

import (
	"testing"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
)

func TestStoreAddDedupeAndReload(t *testing.T) {
	dir := t.TempDir()
	st := NewStore(dir)

	now := time.Now().UTC().Truncate(time.Second)
	det, added := st.Add(birdnet.Detection{
		CommonName:     "Northern Cardinal",
		ScientificName: "Cardinalis cardinalis",
		Confidence:     93,
		Source:         "Feeder Cam",
		Timestamp:      now.Format(time.RFC3339),
	}, "http://frigate.lan:5000/api/events/abc/snapshot.jpg", "frigate-abc")
	if !added {
		t.Fatalf("expected first Add to succeed")
	}
	if det.ID < idBase {
		t.Fatalf("expected ID >= %d, got %d", idBase, det.ID)
	}

	// Duplicate external ID must be ignored.
	_, added2 := st.Add(birdnet.Detection{
		CommonName: "Northern Cardinal",
		Source:     "Feeder Cam",
		Timestamp:  now.Format(time.RFC3339),
	}, "", "frigate-abc")
	if added2 {
		t.Fatalf("expected duplicate external_id to be rejected")
	}

	// Reload from disk and verify snapshot URL and list.
	reloaded := NewStore(dir)
	if reloaded.Count() != 1 {
		t.Fatalf("expected 1 record after reload, got %d", reloaded.Count())
	}
	snap, ok := reloaded.SnapshotURL(det.ID)
	if !ok || snap != "http://frigate.lan:5000/api/events/abc/snapshot.jpg" {
		t.Fatalf("unexpected snapshot URL: %q (ok=%v)", snap, ok)
	}
	list := reloaded.List(now.Add(-time.Minute), 10)
	if len(list) != 1 || list[0].CommonName != "Northern Cardinal" {
		t.Fatalf("unexpected list: %+v", list)
	}
}
