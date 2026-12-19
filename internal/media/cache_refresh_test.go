package media

import (
	"os"
	"path/filepath"
	"testing"
)

func TestClearArtCacheSelectiveAndAll(t *testing.T) {
	dir := t.TempDir()
	s, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}

	seed := func(d, name string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(d, name), []byte("stub"), 0o644); err != nil {
			t.Fatalf("seed %s/%s: %v", d, name, err)
		}
	}

	seed(s.paperDir, "northern-cardinal.svg")
	seed(s.paperDir, "catalog.json")
	seed(s.paperPropsDir, "pine-bough.svg")
	seed(s.classicDir, "northern-cardinal.webp")
	seed(s.classicPerchDir, "branch.webp")
	seed(s.plateDir, "northern-cardinal.png")
	seed(s.photoDir, "northern-cardinal.jpg")
	seed(s.photoDir, "keep.txt")

	s.paperLoaded = true
	s.classicLoaded = true
	s.inkyLoaded = true
	rev0 := CacheRevision()

	removedPaper := s.ClearArtCache("paperbirb")
	if removedPaper != 3 {
		t.Fatalf("expected 3 paperbirb cache files removed, got %d", removedPaper)
	}
	rev1 := CacheRevision()
	if rev1 == rev0 {
		t.Fatalf("expected CacheRevision to advance (%q -> %q)", rev0, rev1)
	}
	if s.paperLoaded {
		t.Fatal("expected paperLoaded reset to false")
	}
	if !s.classicLoaded || !s.inkyLoaded {
		t.Fatal("expected other art pack loaded flags untouched")
	}

	removedAll := s.ClearArtCache("all")
	if removedAll != 4 {
		t.Fatalf("expected remaining 4 cached artwork files removed, got %d", removedAll)
	}
	if CacheRevision() == rev1 {
		t.Fatal("expected CacheRevision to advance on ClearArtCache(all)")
	}
	if s.classicLoaded || s.inkyLoaded {
		t.Fatal("expected classicLoaded and inkyLoaded reset to false")
	}
	if _, err := os.Stat(filepath.Join(s.photoDir, "keep.txt")); err != nil {
		t.Fatalf("expected non-artwork extension keep.txt left intact: %v", err)
	}

	if got := shortHash([]byte("perchframe")); len(got) != 12 {
		t.Fatalf("expected 12-char hex shortHash, got %q", got)
	}
}
