package api

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/tls"
	"encoding/csv"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
)

func buildValidTestAPK(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)

	w1, err := zw.Create("AndroidManifest.xml")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w1.Write([]byte("manifest-stub")); err != nil {
		t.Fatal(err)
	}

	// Store >= 4096 uncompressed bytes so the ZIP exceeds flash.go's 4096-byte APK header check.
	fh := &zip.FileHeader{Name: "classes.dex", Method: zip.Store}
	w2, err := zw.CreateHeader(fh)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w2.Write(bytes.Repeat([]byte("D"), 4500)); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestHealthAndSPARoutes(t *testing.T) {
	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	ui := fstest.MapFS{
		"index.html":       &fstest.MapFile{Data: []byte("<html>perchframe-spa</html>")},
		"flash/index.html": &fstest.MapFile{Data: []byte("<html>perchframe-flasher</html>")},
		"assets/bundle.js": &fstest.MapFile{Data: []byte("console.log('ok');")},
		"manifest.json":    &fstest.MapFile{Data: []byte(`{"name":"PerchFrame"}`)},
		"flash/apk-meta.json": &fstest.MapFile{
			Data: []byte(`{"apk_version":"v0.1.2","apk_version_code":0}`),
		},
	}
	srv := NewServer(
		config.Config{BirdNETURL: "birdweather://demo", DataDir: dir, Title: "Test Yard", Version: "0.1.2"},
		birdnet.NewClient("birdweather://demo", ""),
		ms,
		weather.NewClient(),
		wallpanel.NewClient(""),
		ui,
	)
	h := srv.Handler()

	for _, ep := range []string{"/healthz", "/api/health"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ep, nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s = %d", ep, rec.Code)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		if body["status"] != "ok" || body["version"] != "0.1.2" {
			t.Fatalf("unexpected health response on %s: %+v", ep, body)
		}
	}

	// Root & deep SPA route fallback
	for _, p := range []string{"/", "/journal"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "perchframe-spa") {
			t.Fatalf("GET %s expected SPA index.html, got %d %q", p, rec.Code, rec.Body.String())
		}
	}

	// Static asset immutable cache header vs missing asset 404 (never SPA HTML)
	recAsset := httptest.NewRecorder()
	h.ServeHTTP(recAsset, httptest.NewRequest(http.MethodGet, "/assets/bundle.js", nil))
	if recAsset.Code != http.StatusOK || !strings.Contains(recAsset.Header().Get("Cache-Control"), "immutable") {
		t.Fatalf("GET /assets/bundle.js got %d Cache-Control=%q", recAsset.Code, recAsset.Header().Get("Cache-Control"))
	}

	for _, missing := range []string{"/assets/missing.js", "/flash/missing.bin"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, missing, nil))
		if rec.Code != http.StatusNotFound {
			t.Fatalf("GET %s expected 404, got %d", missing, rec.Code)
		}
	}

	// Unknown /api/* returns JSON 404
	recAPI404 := httptest.NewRecorder()
	h.ServeHTTP(recAPI404, httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil))
	if recAPI404.Code != http.StatusNotFound || !strings.Contains(recAPI404.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("GET /api/does-not-exist got %d ct=%q", recAPI404.Code, recAPI404.Header().Get("Content-Type"))
	}
}

func TestDynamicAdminPINLockAndEnvGuard(t *testing.T) {
	// 1. Dynamic PIN lifecycle when no env PIN is set
	h, _ := newTestServer(t, "")

	// Reject short PIN (< 4 chars)
	reqShort := httptest.NewRequest(http.MethodPost, "/api/auth/pin", strings.NewReader(`{"pin":"12"}`))
	reqShort.Header.Set("Content-Type", "application/json")
	recShort := httptest.NewRecorder()
	h.ServeHTTP(recShort, reqShort)
	if recShort.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for short PIN, got %d", recShort.Code)
	}

	// Set a 4-digit PIN -> issues admin session cookie
	reqSet := httptest.NewRequest(http.MethodPost, "/api/auth/pin", strings.NewReader(`{"pin":"5678"}`))
	reqSet.Header.Set("Content-Type", "application/json")
	recSet := httptest.NewRecorder()
	h.ServeHTTP(recSet, reqSet)
	if recSet.Code != http.StatusOK || len(recSet.Result().Cookies()) == 0 {
		t.Fatalf("POST /api/auth/pin failed: code=%d cookies=%d", recSet.Code, len(recSet.Result().Cookies()))
	}

	// Lock session -> clears cookie, unauthenticated write now returns 401
	reqLock := httptest.NewRequest(http.MethodPost, "/api/auth/lock", strings.NewReader(`{}`))
	reqLock.Header.Set("Content-Type", "application/json")
	recLock := httptest.NewRecorder()
	h.ServeHTTP(recLock, reqLock)
	if recLock.Code != http.StatusOK {
		t.Fatalf("POST /api/auth/lock got %d", recLock.Code)
	}

	reqBlocked := httptest.NewRequest(http.MethodPost, "/api/cache/refresh", strings.NewReader(`{"pack":"paperbirb"}`))
	reqBlocked.Header.Set("Content-Type", "application/json")
	recBlocked := httptest.NewRecorder()
	h.ServeHTTP(recBlocked, reqBlocked)
	if recBlocked.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on POST /api/cache/refresh when locked, got %d", recBlocked.Code)
	}

	// Unlock with new PIN and clear PIN back to ""
	reqUnlock := httptest.NewRequest(http.MethodPost, "/api/auth/unlock", strings.NewReader(`{"pin":"5678"}`))
	reqUnlock.Header.Set("Content-Type", "application/json")
	recUnlock := httptest.NewRecorder()
	h.ServeHTTP(recUnlock, reqUnlock)
	if recUnlock.Code != http.StatusOK || len(recUnlock.Result().Cookies()) == 0 {
		t.Fatalf("unlock with new PIN failed: %d", recUnlock.Code)
	}
	cookie := recUnlock.Result().Cookies()[0]

	reqRefresh := httptest.NewRequest(http.MethodPost, "/api/cache/refresh", strings.NewReader(`{"pack":"paperbirb"}`))
	reqRefresh.Header.Set("Content-Type", "application/json")
	reqRefresh.AddCookie(cookie)
	recRefresh := httptest.NewRecorder()
	h.ServeHTTP(recRefresh, reqRefresh)
	if recRefresh.Code != http.StatusOK {
		t.Fatalf("authenticated POST /api/cache/refresh got %d", recRefresh.Code)
	}

	reqClear := httptest.NewRequest(http.MethodPost, "/api/auth/pin", strings.NewReader(`{"pin":""}`))
	reqClear.Header.Set("Content-Type", "application/json")
	reqClear.AddCookie(cookie)
	recClear := httptest.NewRecorder()
	h.ServeHTTP(recClear, reqClear)
	if recClear.Code != http.StatusOK {
		t.Fatalf("clearing PIN failed: %d", recClear.Code)
	}

	// 2. Env-managed PIN refuses mutation over HTTP
	hEnv, _ := newTestServer(t, "9876")
	reqEnvUnlock := httptest.NewRequest(http.MethodPost, "/api/auth/unlock", strings.NewReader(`{"pin":"9876"}`))
	reqEnvUnlock.Header.Set("Content-Type", "application/json")
	recEnvUnlock := httptest.NewRecorder()
	hEnv.ServeHTTP(recEnvUnlock, reqEnvUnlock)
	envCookie := recEnvUnlock.Result().Cookies()[0]

	reqEnvMutate := httptest.NewRequest(http.MethodPost, "/api/auth/pin", strings.NewReader(`{"pin":"1111"}`))
	reqEnvMutate.Header.Set("Content-Type", "application/json")
	reqEnvMutate.AddCookie(envCookie)
	recEnvMutate := httptest.NewRecorder()
	hEnv.ServeHTTP(recEnvMutate, reqEnvMutate)
	if recEnvMutate.Code != http.StatusBadRequest || !strings.Contains(recEnvMutate.Body.String(), "environment variable") {
		t.Fatalf("expected 400 env-managed rejection, got %d %s", recEnvMutate.Code, recEnvMutate.Body.String())
	}
}

func TestEBirdExportAndCoordinateRedaction(t *testing.T) {
	bnSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v2/detections":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{"data":[
				{"id":1,"date":"2026-12-12","time":"07:10:00","commonName":"American Robin","scientificName":"Turdus migratorius","confidence":0.9,"source":{"displayName":"Deck"}},
				{"id":2,"date":"2026-12-12","time":"07:12:00","commonName":"American Robin","scientificName":"Turdus migratorius","confidence":0.88,"source":{"displayName":"Deck"}}
			]}`))
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`{}`))
		}
	}))
	defer bnSrv.Close()

	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	srv := NewServer(
		config.Config{BirdNETURL: bnSrv.URL, DataDir: dir, Title: "Oak Yard", EditPIN: "1234"},
		birdnet.NewClient(bnSrv.URL, ""),
		ms,
		weather.NewClient(),
		wallpanel.NewClient(""),
		fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("ok")}},
	)
	srv.mu.Lock()
	srv.location = birdnet.Location{Latitude: 35.7796, Longitude: -78.6382}
	srv.mu.Unlock()
	h := srv.Handler()

	// Public viewer: coordinates redacted (empty columns 6 & 7)
	recPub := httptest.NewRecorder()
	h.ServeHTTP(recPub, httptest.NewRequest(http.MethodGet, "/api/export/ebird.csv?range=all", nil))
	if recPub.Code != http.StatusOK || !strings.HasPrefix(recPub.Header().Get("Content-Type"), "text/csv") {
		t.Fatalf("public eBird export failed: %d ct=%q", recPub.Code, recPub.Header().Get("Content-Type"))
	}
	rowsPub, err := csv.NewReader(recPub.Body).ReadAll()
	if err != nil || len(rowsPub) != 1 {
		t.Fatalf("unexpected public CSV rows: rows=%v err=%v", rowsPub, err)
	}
	if rowsPub[0][0] != "American Robin" || rowsPub[0][1] != "Turdus" || rowsPub[0][2] != "migratorius" || rowsPub[0][3] != "2" {
		t.Fatalf("unexpected aggregated species row: %v", rowsPub[0])
	}
	if rowsPub[0][6] != "" || rowsPub[0][7] != "" {
		t.Fatalf("expected coordinates omitted for unauthenticated export, got lat=%q lon=%q", rowsPub[0][6], rowsPub[0][7])
	}

	// Admin viewer: exact coordinates included
	reqUnlock := httptest.NewRequest(http.MethodPost, "/api/auth/unlock", strings.NewReader(`{"pin":"1234"}`))
	reqUnlock.Header.Set("Content-Type", "application/json")
	recUnlock := httptest.NewRecorder()
	h.ServeHTTP(recUnlock, reqUnlock)
	adminCookie := recUnlock.Result().Cookies()[0]

	reqAdm := httptest.NewRequest(http.MethodGet, "/api/export/ebird.csv?range=all", nil)
	reqAdm.AddCookie(adminCookie)
	recAdm := httptest.NewRecorder()
	h.ServeHTTP(recAdm, reqAdm)
	rowsAdm, err := csv.NewReader(recAdm.Body).ReadAll()
	if err != nil || len(rowsAdm) != 1 {
		t.Fatalf("unexpected admin CSV rows: rows=%v err=%v", rowsAdm, err)
	}
	if rowsAdm[0][6] != "35.77960" || rowsAdm[0][7] != "-78.63820" {
		t.Fatalf("expected coordinates included for admin export, got lat=%q lon=%q", rowsAdm[0][6], rowsAdm[0][7])
	}
}

func TestArtworkPropsPresetsAndWallPanelRoutes(t *testing.T) {
	wpCalls := 0
	wpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		wpCalls++
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"ok":true}`))
	}))
	defer wpSrv.Close()

	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}

	// Seed offline cached PaperBIRB prop SVG (>100B), Classic perch WebP (>512B), and PaperBIRB bird SVG (>100B).
	propSVG := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><circle cx="256" cy="256" r="80" fill="#2d6a4f"/></svg>`
	if err := os.WriteFile(filepath.Join(dir, "cache", "paperbirb", "props", "pine-bough.svg"), []byte(propSVG), 0o644); err != nil {
		t.Fatal(err)
	}
	perchWebP := append([]byte("RIFFxxxxWEBPVP8 "), bytes.Repeat([]byte("P"), 600)...)
	if err := os.WriteFile(filepath.Join(dir, "cache", "classic", "perches", "oak-branch.webp"), perchWebP, 0o644); err != nil {
		t.Fatal(err)
	}
	birdSVG := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><path d="M10 10 H 200 V 200 Z" fill="#c1121f"/></svg>`
	if err := os.WriteFile(filepath.Join(dir, "cache", "paperbirb", "american-robin-turdus-migratorius.svg"), []byte(birdSVG), 0o644); err != nil {
		t.Fatal(err)
	}

	srv := NewServer(
		config.Config{BirdNETURL: "birdweather://demo", DataDir: dir, Title: "Art Yard"},
		birdnet.NewClient("birdweather://demo", ""),
		ms,
		weather.NewClient(),
		wallpanel.NewClient(""),
		fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("ok")}},
	)
	srv.mu.Lock()
	def := srv.frames["default"]
	if def.ID == "" {
		def.ID = "default"
	}
	def.WallPanelURL = wpSrv.URL
	srv.frames["default"] = def
	srv.mu.Unlock()
	h := srv.Handler()

	// PaperBIRB prop SVG + CSP sandbox header
	for _, ep := range []string{"/api/paperbirb/prop/pine-bough.svg", "/api/paperplume/prop/pine-bough.svg"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, ep, nil))
		if rec.Code != http.StatusOK || rec.Header().Get("Content-Security-Policy") != "sandbox" {
			t.Fatalf("GET %s = %d csp=%q", ep, rec.Code, rec.Header().Get("Content-Security-Policy"))
		}
	}

	// Classic perch WebP
	recPerch := httptest.NewRecorder()
	h.ServeHTTP(recPerch, httptest.NewRequest(http.MethodGet, "/api/classic/perch/oak-branch.webp", nil))
	if recPerch.Code != http.StatusOK || recPerch.Header().Get("Content-Type") != "image/webp" {
		t.Fatalf("GET /api/classic/perch/oak-branch.webp = %d ct=%q", recPerch.Code, recPerch.Header().Get("Content-Type"))
	}

	// Cached PaperBIRB bird via /api/photo/
	recPhoto := httptest.NewRecorder()
	h.ServeHTTP(recPhoto, httptest.NewRequest(http.MethodGet, "/api/photo/american-robin.jpg?name=American+Robin&sci=Turdus+migratorius&style=paperbirb", nil))
	if recPhoto.Code != http.StatusOK || recPhoto.Header().Get("X-PerchFrame-Style") != "paperbirb" || recPhoto.Header().Get("Content-Security-Policy") != "sandbox" {
		t.Fatalf("GET /api/photo/ got %d style=%q csp=%q", recPhoto.Code, recPhoto.Header().Get("X-PerchFrame-Style"), recPhoto.Header().Get("Content-Security-Policy"))
	}

	// Widget presets
	recPresets := httptest.NewRecorder()
	h.ServeHTTP(recPresets, httptest.NewRequest(http.MethodGet, "/api/widgets/presets", nil))
	if recPresets.Code != http.StatusOK {
		t.Fatalf("GET /api/widgets/presets = %d", recPresets.Code)
	}

	// WallPanel control: unknown action -> 400; reload -> forwards to WallPanel URL
	reqBadWP := httptest.NewRequest(http.MethodPost, "/api/wallpanel/control", strings.NewReader(`{"frame_id":"default","action":"explode"}`))
	reqBadWP.Header.Set("Content-Type", "application/json")
	recBadWP := httptest.NewRecorder()
	h.ServeHTTP(recBadWP, reqBadWP)
	if recBadWP.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for unknown wallpanel action, got %d", recBadWP.Code)
	}

	reqReload := httptest.NewRequest(http.MethodPost, "/api/wallpanel/control", strings.NewReader(`{"frame_id":"default","action":"reload"}`))
	reqReload.Header.Set("Content-Type", "application/json")
	recReload := httptest.NewRecorder()
	h.ServeHTTP(recReload, reqReload)
	if recReload.Code != http.StatusOK || wpCalls == 0 {
		t.Fatalf("expected 200 and WallPanel call on reload, got %d calls=%d", recReload.Code, wpCalls)
	}
}

func TestFlashAndAPKVersionRoutes(t *testing.T) {
	if got := deriveSemverCode("v0.1.3-rc1"); got != 103 {
		t.Fatalf("deriveSemverCode(v0.1.3-rc1) = %d, want 103", got)
	}
	if got := deriveSemverCode("dev"); got != 100 {
		t.Fatalf("deriveSemverCode(dev) = %d, want 100", got)
	}

	apkBytes := buildValidTestAPK(t)
	dir := t.TempDir()
	// Also seed a cached tagged APK for /flash/apk?tag=v0.1.0-rc1 so no external GitHub call occurs.
	if err := os.WriteFile(filepath.Join(dir, "perchframe-kiosk-tag-v0.1.0-rc1.apk"), apkBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	ui := fstest.MapFS{
		"index.html":                 &fstest.MapFile{Data: []byte("ok")},
		"flash/index.html":           &fstest.MapFile{Data: []byte("<html>flasher</html>")},
		"flash/apk-meta.json":        &fstest.MapFile{Data: []byte(`{"apk_version":"0.1.0-rc1","apk_version_code":100,"min_server":"0.1.0"}`)},
		"flash/perchframe-kiosk.apk": &fstest.MapFile{Data: apkBytes},
	}
	srv := NewServer(
		config.Config{BirdNETURL: "birdweather://demo", DataDir: dir, Version: "0.1.0-rc1"},
		birdnet.NewClient("birdweather://demo", ""),
		ms,
		weather.NewClient(),
		wallpanel.NewClient(""),
		ui,
	)
	// Prime GitHub APK releases cache so /api/apk/versions stays 100% offline.
	srv.apkReleasesMu.Lock()
	srv.apkReleasesAt = time.Now()
	srv.apkReleasesCache = []APKVersionOption{{
		ID:      "github:v0.1.0-rc1",
		Source:  "github",
		Label:   "GitHub Release — v0.1.0-rc1 (pre-release)",
		Version: "v0.1.0-rc1",
		APKURL:  "/flash/apk?tag=v0.1.0-rc1",
	}}
	srv.apkReleasesMu.Unlock()

	h := srv.Handler()

	// /flash redirects to /flash/ preserving query params
	recRedir := httptest.NewRecorder()
	h.ServeHTTP(recRedir, httptest.NewRequest(http.MethodGet, "/flash?server=https://yard.lan:8082", nil))
	if recRedir.Code != http.StatusFound || recRedir.Header().Get("Location") != "/flash/?server=https://yard.lan:8082" {
		t.Fatalf("GET /flash got %d Location=%q", recRedir.Code, recRedir.Header().Get("Location"))
	}

	// /flash/version.json returns embedded APK metadata and sha256
	recVer := httptest.NewRecorder()
	h.ServeHTTP(recVer, httptest.NewRequest(http.MethodGet, "/flash/version.json", nil))
	if recVer.Code != http.StatusOK {
		t.Fatalf("GET /flash/version.json = %d", recVer.Code)
	}
	var verMeta map[string]any
	if err := json.Unmarshal(recVer.Body.Bytes(), &verMeta); err != nil {
		t.Fatal(err)
	}
	if verMeta["apk_version"] != "0.1.0-rc1" || int(verMeta["bytes"].(float64)) != len(apkBytes) {
		t.Fatalf("unexpected /flash/version.json: %+v", verMeta)
	}

	// /flash/perchframe-kiosk.apk serves embedded APK on GET and empty body on HEAD
	recHEAD := httptest.NewRecorder()
	h.ServeHTTP(recHEAD, httptest.NewRequest(http.MethodHead, "/flash/perchframe-kiosk.apk", nil))
	if recHEAD.Code != http.StatusOK || recHEAD.Body.Len() != 0 {
		t.Fatalf("HEAD /flash/perchframe-kiosk.apk = %d len=%d", recHEAD.Code, recHEAD.Body.Len())
	}

	recAPK := httptest.NewRecorder()
	h.ServeHTTP(recAPK, httptest.NewRequest(http.MethodGet, "/flash/perchframe-kiosk.apk", nil))
	if recAPK.Code != http.StatusOK || !bytes.Equal(recAPK.Body.Bytes(), apkBytes) {
		t.Fatalf("GET /flash/perchframe-kiosk.apk = %d bytes=%d want=%d", recAPK.Code, recAPK.Body.Len(), len(apkBytes))
	}

	// /api/apk/versions returns both embedded server APK and cached GitHub option
	recList := httptest.NewRecorder()
	h.ServeHTTP(recList, httptest.NewRequest(http.MethodGet, "/api/apk/versions", nil))
	if recList.Code != http.StatusOK {
		t.Fatalf("GET /api/apk/versions = %d", recList.Code)
	}
	var listResp struct {
		Versions []APKVersionOption `json:"versions"`
	}
	if err := json.Unmarshal(recList.Body.Bytes(), &listResp); err != nil || len(listResp.Versions) != 2 {
		t.Fatalf("unexpected /api/apk/versions: %+v err=%v", listResp, err)
	}

	// /flash/apk rejects path-traversal / invalid tags and serves cached valid tags
	for _, badTag := range []string{"", "../etc/passwd", "latest", "v1.2"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/flash/apk?tag="+badTag, nil))
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for bad tag %q, got %d", badTag, rec.Code)
		}
	}
	recTagged := httptest.NewRecorder()
	h.ServeHTTP(recTagged, httptest.NewRequest(http.MethodGet, "/flash/apk?tag=v0.1.0-rc1", nil))
	if recTagged.Code != http.StatusOK || !bytes.Equal(recTagged.Body.Bytes(), apkBytes) {
		t.Fatalf("GET /flash/apk?tag=v0.1.0-rc1 = %d len=%d", recTagged.Code, recTagged.Body.Len())
	}
}

func TestDualTLSListenerHTTPAndHTTPSOnSamePort(t *testing.T) {
	dir := t.TempDir()
	rawLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	dualLn, err := WrapDualTLSListener(rawLn, dir)
	if err != nil {
		_ = rawLn.Close()
		t.Fatalf("WrapDualTLSListener: %v", err)
	}
	httpSrv := &http.Server{
		Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, _ = w.Write([]byte("dual-ok"))
		}),
	}
	go func() { _ = httpSrv.Serve(dualLn) }()
	t.Cleanup(func() { _ = httpSrv.Close() })

	addr := dualLn.Addr().String()

	// 1. Plain HTTP works on the port
	plainResp, err := http.Get("http://" + addr + "/healthz")
	if err != nil {
		t.Fatalf("plain HTTP GET failed: %v", err)
	}
	plainBody, _ := io.ReadAll(plainResp.Body)
	_ = plainResp.Body.Close()
	if plainResp.StatusCode != http.StatusOK || string(plainBody) != "dual-ok" {
		t.Fatalf("unexpected plain HTTP response: %d %q", plainResp.StatusCode, string(plainBody))
	}

	// 2. Self-signed HTTPS with dynamic SNI ("perchframe-box.lan") works on the exact same port
	tlsClient := &http.Client{
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{
				ServerName:         "perchframe-box.lan",
				InsecureSkipVerify: true,
			},
		},
	}
	tlsResp, err := tlsClient.Get("https://" + addr + "/flash/")
	if err != nil {
		t.Fatalf("HTTPS GET on dual listener failed: %v", err)
	}
	tlsBody, _ := io.ReadAll(tlsResp.Body)
	_ = tlsResp.Body.Close()
	if tlsResp.StatusCode != http.StatusOK || string(tlsBody) != "dual-ok" {
		t.Fatalf("unexpected HTTPS response: %d %q", tlsResp.StatusCode, string(tlsBody))
	}
	if tlsResp.TLS == nil || len(tlsResp.TLS.PeerCertificates) == 0 {
		t.Fatal("expected peer TLS certificate")
	}
	leaf := tlsResp.TLS.PeerCertificates[0]
	if err := leaf.VerifyHostname("perchframe-box.lan"); err != nil {
		t.Fatalf("expected dynamic SNI certificate to cover perchframe-box.lan: %v (DNSNames=%v)", err, leaf.DNSNames)
	}

	// 3. Key and host cert were persisted in dataDir for zero re-trust on restart
	if _, err := os.Stat(filepath.Join(dir, "tls-local-key.pem")); err != nil {
		t.Fatalf("expected persisted tls-local-key.pem: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tls-certs", "perchframe-box.lan.pem")); err != nil {
		t.Fatalf("expected persisted SNI cert perchframe-box.lan.pem: %v", err)
	}
}

func TestClassifyProbeErrorsAndProbeEndpoint(t *testing.T) {
	dnsMsg := classifyProbeError(&net.DNSError{Err: "no such host", Name: "app.birdweather.com"})
	if !strings.Contains(dnsMsg, "DNS lookup failed") || !strings.Contains(dnsMsg, "app.birdweather.com") {
		t.Fatalf("expected DNS guidance with host, got %q", dnsMsg)
	}
	mdnsMsg := classifyProbeError(&net.DNSError{Err: "no such host", Name: "birdnetpi.local"})
	if !strings.Contains(mdnsMsg, ".local") || !strings.Contains(mdnsMsg, "IP address") {
		t.Fatalf("expected .local mDNS guidance, got %q", mdnsMsg)
	}
	svcMsg := classifyProbeError(&net.DNSError{Err: "no such host", Name: "birdnet-go"})
	if !strings.Contains(svcMsg, "Docker/Podman network") {
		t.Fatalf("expected container network guidance, got %q", svcMsg)
	}
	tlsMsg := classifyProbeError(errors.New("Get \"https://192.168.1.10:8080\": http: server gave HTTP response to HTTPS client"))
	if !strings.Contains(tlsMsg, "plain HTTP") {
		t.Fatalf("expected plain HTTP mismatch guidance, got %q", tlsMsg)
	}
	certMsg := classifyProbeError(errors.New("tls: failed to verify certificate: x509: certificate signed by unknown authority"))
	if !strings.Contains(certMsg, "TLS") {
		t.Fatalf("expected TLS guidance, got %q", certMsg)
	}
	toMsg := classifyProbeError(context.DeadlineExceeded)
	if !strings.Contains(toMsg, "timed out") {
		t.Fatalf("expected timeout guidance, got %q", toMsg)
	}
	refMsg := classifyProbeError(errors.New("dial tcp 127.0.0.1:1: connect: connection refused"))
	if !strings.Contains(refMsg, "Connection refused") {
		t.Fatalf("expected connection refused guidance, got %q", refMsg)
	}
	bwMsg := classifyProbeError(errors.New(`BirdWeather station "99999" not found`))
	if bwMsg != `BirdWeather station "99999" not found` {
		t.Fatalf("expected BirdWeather message preserved, got %q", bwMsg)
	}

	h, _ := newTestServer(t, "")
	req := httptest.NewRequest(http.MethodPost, "/api/probe", strings.NewReader(`{"birdnet_url":"birdweather://short"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "invalid BirdWeather station ID") {
		t.Fatalf("expected actionable BirdWeather validation error from /api/probe, got %d %s", rec.Code, rec.Body.String())
	}
}
