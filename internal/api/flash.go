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
	"net/url"
	"os"
	"path/filepath"
	"regexp"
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

// APKVersionOption describes an installable Android Kiosk APK option for Yard OTA and /flash/.
type APKVersionOption struct {
	ID          string `json:"id"`
	Source      string `json:"source"` // "server" | "github"
	Label       string `json:"label"`
	Version     string `json:"version"`
	VersionCode int    `json:"version_code,omitempty"`
	APKURL      string `json:"apk_url"`
	DirectURL   string `json:"direct_url,omitempty"`
	SHA256      string `json:"sha256,omitempty"`
	Bytes       int    `json:"bytes,omitempty"`
	PublishedAt string `json:"published_at,omitempty"`
	Prerelease  bool   `json:"prerelease,omitempty"`
}

var validReleaseTagRe = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+(-[A-Za-z0-9._-]+)?$`)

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

func (s *Server) fetchGitHubAPKReleases(r *http.Request) []APKVersionOption {
	s.apkReleasesMu.Lock()
	if !s.apkReleasesAt.IsZero() && time.Since(s.apkReleasesAt) < 5*time.Minute {
		cached := append([]APKVersionOption(nil), s.apkReleasesCache...)
		s.apkReleasesMu.Unlock()
		return cached
	}
	s.apkReleasesMu.Unlock()

	client := &http.Client{Timeout: 4 * time.Second}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, "https://api.github.com/repos/ahze/perchframe/releases?per_page=15", nil)
	if err != nil {
		return nil
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "PerchFrame/"+s.serverVersion())
	resp, err := client.Do(req)
	if err != nil {
		return nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		s.apkReleasesMu.Lock()
		s.apkReleasesAt = time.Now()
		s.apkReleasesCache = nil
		s.apkReleasesMu.Unlock()
		return nil
	}

	var releases []struct {
		TagName     string `json:"tag_name"`
		Draft       bool   `json:"draft"`
		Prerelease  bool   `json:"prerelease"`
		PublishedAt string `json:"published_at"`
		Assets      []struct {
			Name               string `json:"name"`
			BrowserDownloadURL string `json:"browser_download_url"`
			Size               int    `json:"size"`
			Digest             string `json:"digest"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 512*1024)).Decode(&releases); err != nil {
		return nil
	}

	var out []APKVersionOption
	for _, rel := range releases {
		tag := strings.TrimSpace(rel.TagName)
		if rel.Draft || !validReleaseTagRe.MatchString(tag) {
			continue
		}
		for _, a := range rel.Assets {
			if a.Name != "perchframe-kiosk.apk" {
				continue
			}
			sha := strings.TrimSpace(strings.ToLower(a.Digest))
			if strings.HasPrefix(sha, "sha256:") {
				sha = strings.TrimPrefix(sha, "sha256:")
			} else {
				sha = ""
			}
			cleanVer := strings.TrimPrefix(strings.TrimPrefix(tag, "v"), "V")
			label := "GitHub Release — v" + cleanVer
			if rel.Prerelease {
				label += " (pre-release)"
			}
			out = append(out, APKVersionOption{
				ID:          "github:" + tag,
				Source:      "github",
				Label:       label,
				Version:     "v" + cleanVer,
				VersionCode: deriveSemverCode(cleanVer),
				APKURL:      "/flash/apk?tag=" + url.QueryEscape(tag),
				DirectURL:   a.BrowserDownloadURL,
				SHA256:      sha,
				Bytes:       a.Size,
				PublishedAt: rel.PublishedAt,
				Prerelease:  rel.Prerelease,
			})
			break
		}
	}

	s.apkReleasesMu.Lock()
	s.apkReleasesCache = append([]APKVersionOption(nil), out...)
	s.apkReleasesAt = time.Now()
	s.apkReleasesMu.Unlock()
	return out
}

func (s *Server) handleAPKVersions(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var list []APKVersionOption
	if raw := s.readLocalFlashAPK(); raw != nil {
		meta := s.readEmbeddedAPKMeta()
		sum := sha256.Sum256(raw)
		sumHex := hex.EncodeToString(sum[:])
		list = append(list, APKVersionOption{
			ID:          "server",
			Source:      "server",
			Label:       "This Server — v" + meta.APKVersion + " (build " + strconv.Itoa(meta.APKVersionCode) + ")",
			Version:     "v" + meta.APKVersion,
			VersionCode: meta.APKVersionCode,
			APKURL:      "/flash/perchframe-kiosk.apk",
			SHA256:      sumHex,
			Bytes:       len(raw),
		})
	}
	ghList := s.fetchGitHubAPKReleases(r)
	list = append(list, ghList...)
	w.Header().Set("Cache-Control", "no-cache")
	writeJSON(w, http.StatusOK, map[string]any{
		"versions": list,
	})
}

func (s *Server) handleFlashTaggedAPK(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	if !validReleaseTagRe.MatchString(tag) {
		http.Error(w, "invalid release tag", http.StatusBadRequest)
		return
	}
	var cachePath string
	if strings.TrimSpace(s.cfg.DataDir) != "" {
		safeTag := strings.Map(func(c rune) rune {
			if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '.' || c == '-' || c == '_' {
				return c
			}
			return '_'
		}, tag)
		cachePath = filepath.Join(s.cfg.DataDir, "perchframe-kiosk-tag-"+safeTag+".apk")
		if raw, err := os.ReadFile(cachePath); err == nil && isValidAPKZip(raw) {
			serveAPKBytes(w, r, raw)
			return
		}
	}

	dlURL := "https://github.com/ahze/perchframe/releases/download/" + url.PathEscape(tag) + "/perchframe-kiosk.apk"
	client := &http.Client{Timeout: 25 * time.Second}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, dlURL, nil)
	if err != nil {
		http.Error(w, "failed to prepare tagged APK download", http.StatusInternalServerError)
		return
	}
	resp, err := client.Do(req)
	if err != nil || resp.StatusCode != http.StatusOK {
		if resp != nil {
			resp.Body.Close()
		}
		http.Error(w, "could not fetch tagged perchframe-kiosk.apk from GitHub Releases", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8*1024*1024))
	if err != nil || !isValidAPKZip(raw) {
		http.Error(w, "invalid tagged APK payload", http.StatusBadGateway)
		return
	}
	if cachePath != "" {
		_ = store.WriteAtomic(cachePath, raw, 0o644)
	}
	serveAPKBytes(w, r, raw)
}
