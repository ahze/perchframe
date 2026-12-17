package api

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/ahze/perchframe/internal/store"
)

const releaseAPKDownloadURL = "https://github.com/ahze/perchframe/releases/latest/download/perchframe-kiosk.apk"

type embeddedAPKMeta struct {
	APKVersion     string `json:"apk_version"`
	APKVersionCode int    `json:"apk_version_code"`
	MinServer      string `json:"min_server,omitempty"`
}

func (s *Server) handleFlashRedirect(w http.ResponseWriter, r *http.Request) {
	target := "/flash/"
	if r.URL.RawQuery != "" {
		target += "?" + r.URL.RawQuery
	}
	http.Redirect(w, r, target, http.StatusFound)
}

func (s *Server) versionedAPKCachePath() string {
	if strings.TrimSpace(s.cfg.DataDir) == "" {
		return ""
	}
	return filepath.Join(s.cfg.DataDir, "perchframe-kiosk-"+s.serverVersion()+".apk")
}

func (s *Server) readLocalFlashAPK() []byte {
	if s.uiFS != nil {
		if raw, err := fs.ReadFile(s.uiFS, "flash/perchframe-kiosk.apk"); err == nil && isValidAPKHeader(raw) {
			return raw
		}
	}
	if cachePath := s.versionedAPKCachePath(); cachePath != "" {
		if raw, err := os.ReadFile(cachePath); err == nil && isValidAPKZip(raw) {
			return raw
		}
	}
	return nil
}

func (s *Server) readEmbeddedAPKMeta() embeddedAPKMeta {
	ver := s.serverVersion()
	meta := embeddedAPKMeta{
		APKVersion:     ver,
		APKVersionCode: deriveSemverCode(ver),
		MinServer:      "0.1.0",
	}
	if s.uiFS != nil {
		if raw, err := fs.ReadFile(s.uiFS, "flash/apk-meta.json"); err == nil {
			var parsed embeddedAPKMeta
			if json.Unmarshal(raw, &parsed) == nil && strings.TrimSpace(parsed.APKVersion) != "" {
				parsed.APKVersion = strings.TrimPrefix(strings.TrimSpace(parsed.APKVersion), "v")
				if parsed.APKVersionCode <= 0 {
					parsed.APKVersionCode = deriveSemverCode(parsed.APKVersion)
				}
				if parsed.MinServer == "" {
					parsed.MinServer = "0.1.0"
				}
				return parsed
			}
		}
	}
	return meta
}

func deriveSemverCode(ver string) int {
	clean := strings.TrimPrefix(strings.TrimSpace(ver), "v")
	if idx := strings.IndexByte(clean, '-'); idx >= 0 {
		clean = clean[:idx]
	}
	parts := strings.Split(clean, ".")
	var nums [3]int
	for i := 0; i < len(parts) && i < 3; i++ {
		if n, err := strconv.Atoi(parts[i]); err == nil && n >= 0 {
			nums[i] = n
		}
	}
	code := nums[0]*10000 + nums[1]*100 + nums[2]
	if code <= 0 {
		return 100
	}
	return code
}

func (s *Server) handleFlashVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	raw := s.readLocalFlashAPK()
	if raw == nil {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "no local kiosk apk embedded"})
		return
	}
	meta := s.readEmbeddedAPKMeta()
	sum := sha256.Sum256(raw)
	w.Header().Set("Cache-Control", "no-cache")
	writeJSON(w, http.StatusOK, map[string]any{
		"version":          "v" + meta.APKVersion,
		"apk_version":      meta.APKVersion,
		"apk_version_code": meta.APKVersionCode,
		"server_version":   s.serverVersion(),
		"min_server":       meta.MinServer,
		"apk_url":          "/flash/perchframe-kiosk.apk",
		"sha256":           hex.EncodeToString(sum[:]),
		"bytes":            len(raw),
	})
}

func (s *Server) handleFlashAPK(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// 1. Prefer the release-signed APK embedded directly inside s.uiFS (or version-keyed cache).
	if raw := s.readLocalFlashAPK(); raw != nil {
		serveAPKBytes(w, r, raw)
		return
	}
	cachePath := s.versionedAPKCachePath()

	// 2. Server-side proxy from GitHub Releases (pinned to matching release tag when non-dev).
	dlURL := releaseAPKDownloadURL
	if ver := s.serverVersion(); ver != "" && ver != "dev" {
		dlURL = "https://github.com/ahze/perchframe/releases/download/v" + ver + "/perchframe-kiosk.apk"
	}
	client := &http.Client{Timeout: 25 * time.Second}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, dlURL, nil)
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
	if err != nil || !isValidAPKZip(raw) {
		http.Error(w, "invalid APK payload from upstream release", http.StatusBadGateway)
		return
	}
	if cachePath != "" {
		_ = store.WriteAtomic(cachePath, raw, 0o644)
	}
	serveAPKBytes(w, r, raw)
}

func isValidAPKHeader(b []byte) bool {
	return len(b) >= 4096 && b[0] == 0x50 && b[1] == 0x4b
}

func isValidAPKZip(b []byte) bool {
	if !isValidAPKHeader(b) {
		return false
	}
	zr, err := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if err != nil {
		return false
	}
	hasManifest := false
	hasDex := false
	for _, f := range zr.File {
		switch f.Name {
		case "AndroidManifest.xml":
			hasManifest = true
		case "classes.dex":
			hasDex = true
		}
	}
	return hasManifest && hasDex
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
