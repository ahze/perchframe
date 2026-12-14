package media

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"
)

var globalCacheRev atomic.Int64

func init() {
	globalCacheRev.Store(time.Now().Unix())
}

// CacheRevision returns a short token that increments whenever cached artwork is invalidated.
func CacheRevision() string {
	return hex.EncodeToString([]byte{
		byte(globalCacheRev.Load() >> 24),
		byte(globalCacheRev.Load() >> 16),
		byte(globalCacheRev.Load() >> 8),
		byte(globalCacheRev.Load()),
	})
}

func bumpCacheRevision() {
	globalCacheRev.Add(1)
}

func shortHash(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:6])
}

// invalidateDirFiles removes cached files matching any of the given extensions from dir.
func invalidateDirFiles(dir string, exts ...string) int {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return 0
	}
	removed := 0
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := strings.ToLower(e.Name())
		for _, ext := range exts {
			if strings.HasSuffix(name, ext) {
				if os.Remove(filepath.Join(dir, e.Name())) == nil {
					removed++
				}
				break
			}
		}
	}
	return removed
}

// ClearArtCache purges cached artwork files on disk and forces upstream catalogs to refresh.
// pack may be "", "all", "paperbirb", "classic", "illustrated", or "photo".
func (s *Store) ClearArtCache(pack string) int {
	p := strings.ToLower(strings.TrimSpace(pack))
	removed := 0
	if p == "" || p == "all" || p == "paperbirb" {
		removed += invalidateDirFiles(s.paperDir, ".svg", ".json")
		removed += invalidateDirFiles(s.paperPropsDir, ".svg")
		s.paperMu.Lock()
		s.paperLoaded = false
		s.paperLastTry = time.Time{}
		s.paperMu.Unlock()
	}
	if p == "" || p == "all" || p == "classic" {
		removed += invalidateDirFiles(s.classicDir, ".webp", ".png", ".json")
		removed += invalidateDirFiles(s.classicPerchDir, ".webp", ".png")
		s.classicMu.Lock()
		s.classicLoaded = false
		s.classicLastTry = time.Time{}
		s.classicMu.Unlock()
	}
	if p == "" || p == "all" || p == "illustrated" {
		removed += invalidateDirFiles(s.plateDir, ".png", ".jpg", ".webp", ".json")
		s.inkyMu.Lock()
		s.inkyLoaded = false
		s.inkyLastTry = time.Time{}
		s.inkyMu.Unlock()
	}
	if p == "" || p == "all" || p == "photo" {
		removed += invalidateDirFiles(s.photoDir, ".jpg", ".jpeg", ".png", ".webp")
	}
	bumpCacheRevision()
	return removed
}
