package api

import (
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const releaseAPKDownloadURL = "https://github.com/ahze/perchframe/releases/latest/download/perchframe-kiosk.apk"

func (s *Server) handleFlashRedirect(w http.ResponseWriter, r *http.Request) {
	target := "/flash/"
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (s *Server) handleFlashAPK(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// 1. Prefer the release-signed APK embedded directly inside s.uiFS at build time.
	if raw, err := fs.ReadFile(s.uiFS, "flash/perchframe-kiosk.apk"); err == nil && isValidAPKArchive(raw) {
		serveAPKBytes(w, r, raw)
		return
	}
	// 2. Fall back to cached APK in dataDir (for source builds without Android SDK).
	var cachePath string
	if strings.TrimSpace(s.cfg.DataDir) != "" {
		cachePath = filepath.Join(s.cfg.DataDir, "perchframe-kiosk.apk")
		if raw, err := os.ReadFile(cachePath); err == nil && isValidAPKArchive(raw) {
			serveAPKBytes(w, r, raw)
			return
		}
	}
	// 3. Server-side proxy from GitHub Releases (avoids browser CORS redirect block).
	client := &http.Client{Timeout: 25 * time.Second}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, releaseAPKDownloadURL, nil)
	if err != nil {
		http.Error(w, "failed to prepare APK download", http.StatusInternalServerError)
		return
	}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "could not download perchframe-kiosk.apk from GitHub Releases; select a local .apk file in the flasher", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		http.Error(w, "perchframe-kiosk.apk is not published on GitHub Releases yet; select a local .apk file in the flasher", http.StatusBadGateway)
		return
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil || !isValidAPKArchive(raw) {
		http.Error(w, "invalid APK payload from upstream release", http.StatusBadGateway)
		return
	}
	if cachePath != "" {
		_ = os.WriteFile(cachePath, raw, 0o644)
	}
	serveAPKBytes(w, r, raw)
}

func isValidAPKArchive(b []byte) bool {
	return len(b) >= 4096 && b[0] == 0x50 && b[1] == 0x4b
}

func serveAPKBytes(w http.ResponseWriter, r *http.Request, raw []byte) {
	w.Header().Set("Content-Type", "application/vnd.android.package-archive")
	w.Header().Set("Content-Disposition", `attachment; filename="perchframe-kiosk.apk"`)
	w.Header().Set("Cache-Control", "no-cache")
	if r.Method == http.MethodHead {
		w.WriteHeader(http.StatusOK)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}
