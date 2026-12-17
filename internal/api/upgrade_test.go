package api

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ahze/perchframe/internal/auth"
	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
)

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, raw, 0o600)
	})
	if err != nil {
		t.Fatalf("copyTree %s -> %s: %v", src, dst, err)
	}
}

func newUpgradeTestServer(t *testing.T, dataDir string) *Server {
	t.Helper()
	ms, err := media.NewStore(dataDir)
	if err != nil {
		t.Fatalf("media store: %v", err)
	}
	cfg := config.Config{
		ListenAddr: ":0",
		BirdNETURL: "birdweather://demo",
		DataDir:    dataDir,
		Title:      "Test Yard",
		Version:    "0.1.0",
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html></html>")}}
	return NewServer(cfg, birdnet.NewClient(cfg.BirdNETURL, ""), ms, weather.NewClient(), wallpanel.NewClient(""), ui)
}

func TestUpgradeFromGoldenV010(t *testing.T) {
	dir := t.TempDir()
	copyTree(t, filepath.Join("testdata", "upgrade", "v0.1.0"), dir)

	// Seed a real PIN=2468 auth.json before booting Server so PIN verification is exercised.
	am := auth.NewManager(dir, "")
	if err := am.SetPIN("2468"); err != nil {
		t.Fatalf("seed PIN: %v", err)
	}

	beforeDefault, err := os.ReadFile(filepath.Join(dir, "frames", "default.json"))
	if err != nil {
		t.Fatal(err)
	}
	beforeSettings, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}

	srv := newUpgradeTestServer(t, dir)
	h := srv.Handler()

	// 1. Booting an existing golden v0.1.0 directory must NOT rewrite settings.json or frames/default.json!
	afterDefault, _ := os.ReadFile(filepath.Join(dir, "frames", "default.json"))
	afterSettings, _ := os.ReadFile(filepath.Join(dir, "settings.json"))
	if !bytes.Equal(beforeDefault, afterDefault) {
		t.Fatalf("frames/default.json was rewritten on boot:\nbefore=%s\nafter=%s", beforeDefault, afterDefault)
	}
	if !bytes.Equal(beforeSettings, afterSettings) {
		t.Fatalf("settings.json was rewritten on boot:\nbefore=%s\nafter=%s", beforeSettings, afterSettings)
	}

	// 2. Passcode must remain active and unlock cleanly.
	if !srv.auth.Enabled() {
		t.Fatalf("expected passcode to stay enabled")
	}
	if err := srv.auth.Verify("2468"); err != nil {
		t.Fatalf("expected passcode 2468 to verify, got %v", err)
	}

	// 3. Legacy E-Ink telemetry on frames/trmnl-a1b2.json must seed into memory without rewriting frames/trmnl-a1b2.json.
	beforeTRMNL, _ := os.ReadFile(filepath.Join(dir, "frames", "trmnl-a1b2.json"))
	srv.recordEInkPoll("trmnl-a1b2", "Northern Cardinal", "illustrated")
	srv.recordEInkTelemetry("trmnl-a1b2", 4.05, -58, "1.6.2")
	afterTRMNL, _ := os.ReadFile(filepath.Join(dir, "frames", "trmnl-a1b2.json"))
	if !bytes.Equal(beforeTRMNL, afterTRMNL) {
		t.Fatalf("E-Ink poll/telemetry rewrote user config frames/trmnl-a1b2.json!")
	}
	trmnl := srv.getFrame("trmnl-a1b2")
	if trmnl.EInkBatteryV != 4.05 || trmnl.EInkRSSI != -58 || trmnl.EInkFW != "1.6.2" {
		t.Fatalf("expected live E-Ink telemetry in memory, got %+v", trmnl)
	}

	// 4. Sister Kitchen frame and legacy ingested record must survive intact.
	sister := srv.getFrame("frame-2923cd")
	if !sister.LockFrame || sister.UIScale != 115 || sister.SyncFrom != "default" {
		t.Fatalf("sister frame settings lost: %+v", sister)
	}
	if srv.ingest.Count() != 1 {
		t.Fatalf("expected 1 legacy ingested record, got %d", srv.ingest.Count())
	}

	// 5. TRMNL BYOS /api/setup contract check.
	reqSetup := httptest.NewRequest(http.MethodGet, "http://perch.lan:8082/api/setup", nil)
	reqSetup.Header.Set("ID", "AA:BB:CC:DD:A1:B2")
	recSetup := httptest.NewRecorder()
	h.ServeHTTP(recSetup, reqSetup)
	if recSetup.Code != http.StatusOK {
		t.Fatalf("/api/setup status=%d", recSetup.Code)
	}
	var setupJSON map[string]any
	if err := json.Unmarshal(recSetup.Body.Bytes(), &setupJSON); err != nil {
		t.Fatal(err)
	}
	if setupJSON["api_key"] != "trmnl-a1b2" || !strings.Contains(setupJSON["image_url"].(string), "/api/render.bmp?frame=trmnl-a1b2") {
		t.Fatalf("unexpected /api/setup response: %+v", setupJSON)
	}
}

func TestRollbackAndUnknownFieldsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "frames"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Write a settings.json and frames/default.json containing future unknown keys AND future enum values.
	futureSettings := `{
  "schema": 1,
  "setup_completed": true,
  "title": "Future Yard",
  "theme": "watercolor",
  "media_style": "audubon_hd",
  "rotate_sec": 35,
  "future_spectrogram": true,
  "future_almanac": {"retention_days": 3650}
}`
	futureDefault := `{
  "schema": 1,
  "id": "default",
  "name": "House Style",
  "default_view": "almanac",
  "theme": "watercolor",
  "media_style": "audubon_hd",
  "rotate_sec": 35,
  "future_frame_glow": "warm",
  "layout": {
    "cols": 12,
    "rows": 8,
    "slides": [
      {
        "id": "s1",
        "kind": "dusk_recap",
        "name": "Dusk Recap",
        "tiles": [{"id": "t1", "type": "bird_hero", "x": 0, "y": 0, "w": 12, "h": 8}]
      }
    ]
  }
}`
	_ = os.WriteFile(filepath.Join(dir, "settings.json"), []byte(futureSettings), 0o600)
	_ = os.WriteFile(filepath.Join(dir, "frames", "default.json"), []byte(futureDefault), 0o600)

	srv := newUpgradeTestServer(t, dir)
	h := srv.Handler()

	// Effective view must safely fall back unknown theme -> "dark" and unknown default_view -> "gallery".
	effDef := srv.getFrame("default")
	if effDef.Theme != "dark" || effDef.DefaultView != "gallery" {
		t.Fatalf("expected safe effective fallback dark/gallery, got theme=%q view=%q", effDef.Theme, effDef.DefaultView)
	}

	// Save an unrelated partial change (rotate_sec: 50) from an older v0.1.0 client.
	req := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"rotate_sec":50}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST /api/settings failed: %d %s", rec.Code, rec.Body.String())
	}

	// Both unknown JSON keys AND future enum values must still exist on disk!
	savedStBytes, _ := os.ReadFile(filepath.Join(dir, "settings.json"))
	var stMap map[string]any
	if err := json.Unmarshal(savedStBytes, &stMap); err != nil {
		t.Fatal(err)
	}
	if stMap["future_spectrogram"] != true || stMap["theme"] != "watercolor" || int(stMap["rotate_sec"].(float64)) != 50 {
		t.Fatalf("future settings keys/enums lost after save: %s", savedStBytes)
	}

	savedDefBytes, _ := os.ReadFile(filepath.Join(dir, "frames", "default.json"))
	var defMap map[string]any
	if err := json.Unmarshal(savedDefBytes, &defMap); err != nil {
		t.Fatal(err)
	}
	if defMap["future_frame_glow"] != "warm" || defMap["theme"] != "watercolor" || defMap["default_view"] != "almanac" {
		t.Fatalf("future frame keys/enums lost after save: %s", savedDefBytes)
	}
	layoutMap := defMap["layout"].(map[string]any)
	slide0 := layoutMap["slides"].([]any)[0].(map[string]any)
	if slide0["kind"] != "dusk_recap" {
		t.Fatalf("future slide.kind lost: %+v", slide0)
	}

	// Now test schema: 99 (major future schema bump): loads read-only and refuses destructive saves with 409!
	_ = os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"schema":99,"title":"V2 Yard","rotate_sec":40}`), 0o600)
	srvFuture := newUpgradeTestServer(t, dir)
	recConflict := httptest.NewRecorder()
	reqConflict := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"title":"Overwrite"}`))
	reqConflict.Header.Set("Content-Type", "application/json")
	srvFuture.Handler().ServeHTTP(recConflict, reqConflict)
	if recConflict.Code != http.StatusConflict {
		t.Fatalf("expected 409 Conflict when saving over future schema 99, got %d", recConflict.Code)
	}
}

func TestTornWriteRecoveryAndCorruptProtection(t *testing.T) {
	dir := t.TempDir()
	srv := newUpgradeTestServer(t, dir)
	h := srv.Handler()

	// Save settings twice so settings.json.bak holds a valid configured copy.
	post := func(body string) {
		req := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("POST /api/settings: %d %s", rec.Code, rec.Body.String())
		}
	}
	post(`{"setup_completed":true,"title":"Saved Yard","ignored_species":["Siren"]}`)
	post(`{"setup_completed":true,"title":"Latest Yard"}`)

	// Create a native frame and corrupt its file WITHOUT a .bak: ensureNativeFrame must NOT clobber it!
	framePath := filepath.Join(dir, "frames", "frame-aabbcc.json")
	_ = os.WriteFile(framePath, []byte("{truncated"), 0o600)

	// Truncate settings.json to 0 bytes (simulating SD power loss): must recover "Saved Yard" from .bak!
	_ = os.WriteFile(filepath.Join(dir, "settings.json"), nil, 0o600)

	srv2 := newUpgradeTestServer(t, dir)
	if srv2.settings.Title != "Saved Yard" || len(srv2.settings.IgnoredSpecies) != 1 {
		t.Fatalf("expected settings restored from .bak, got %+v", srv2.settings)
	}
	srv2.ensureNativeFrame("frame-aabbcc", "Alysia")
	rawCorruptFrame, _ := os.ReadFile(framePath)
	if string(rawCorruptFrame) != "{truncated" {
		t.Fatalf("corrupt frame file was overwritten by ensureNativeFrame: %q", string(rawCorruptFrame))
	}
}

func TestStaleClientPartialPostPreservesNewerFields(t *testing.T) {
	dir := t.TempDir()
	srv := newUpgradeTestServer(t, dir)
	h := srv.Handler()

	req1 := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{
		"setup_completed": true,
		"title": "Main Yard",
		"min_confidence": 70,
		"alert_webhook_url": "https://ntfy.sh/my-birds",
		"ignored_species": ["Dog", "Siren"]
	}`))
	req1.Header.Set("Content-Type", "application/json")
	rec1 := httptest.NewRecorder()
	h.ServeHTTP(rec1, req1)
	if rec1.Code != http.StatusOK {
		t.Fatal(rec1.Body.String())
	}

	// Simulate SetupWizard or stale browser tab posting only title + theme.
	req2 := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"title":"Updated Yard","theme":"sage"}`))
	req2.Header.Set("Content-Type", "application/json")
	rec2 := httptest.NewRecorder()
	h.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatal(rec2.Body.String())
	}

	var got UISettings
	_ = json.Unmarshal(rec2.Body.Bytes(), &got)
	if got.Title != "Updated Yard" || got.Theme != "sage" || got.MinConfidence != 70 || got.AlertWebhookURL != "https://ntfy.sh/my-birds" || len(got.IgnoredSpecies) != 2 {
		t.Fatalf("partial POST wiped omitted settings fields: %+v", got)
	}
}

func TestInkySetupScriptBashAndFreshCrontab(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not installed")
	}
	dir := t.TempDir()
	srv := newUpgradeTestServer(t, dir)
	h := srv.Handler()

	req := httptest.NewRequest(http.MethodGet, "http://saturn.lan:8082/api/frames/default/setup.sh", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET setup.sh: %d", rec.Code)
	}
	script := rec.Body.String()
	if !strings.Contains(script, "PF_SCRIPT_VERSION=1") {
		t.Fatalf("expected PF_SCRIPT_VERSION=1 in setup.sh")
	}

	// Syntax check full script with bash -n.
	scriptFile := filepath.Join(dir, "setup.sh")
	_ = os.WriteFile(scriptFile, []byte(script), 0o755)
	if out, err := exec.Command("bash", "-n", scriptFile).CombinedOutput(); err != nil {
		t.Fatalf("bash -n setup.sh failed: %v\n%s", err, out)
	}

	// Extract the crontab installation block and run it with a fake `crontab` binary:
	// Case A: fresh Pi (no existing crontab -> `crontab -l` exits 1)
	// Case B: re-run where update-inky.py is the only line (`grep -v` exits 1)
	idx := strings.Index(script, "CRON_LINE=")
	if idx < 0 {
		t.Fatalf("missing CRON_LINE block in setup.sh")
	}
	cronSnippet := "set -euo pipefail\nFRAME_ID='default'\nPF_SCRIPT_VERSION=1\n" + script[idx:]

	fakeBin := filepath.Join(dir, "bin")
	_ = os.MkdirAll(fakeBin, 0o755)
	cronState := filepath.Join(dir, "crontab.state")
	fakeCrontab := filepath.Join(fakeBin, "crontab")
	fakeCrontabScript := `#!/usr/bin/env bash
set -eu
STATE="` + cronState + `"
if [ "${1:-}" = "-l" ]; then
  if [ ! -f "$STATE" ]; then
    echo "no crontab for pi" >&2
    exit 1
  fi
  cat "$STATE"
  exit 0
fi
if [ "${1:-}" = "-" ]; then
  cat > "$STATE"
  exit 0
fi
exit 1
`
	_ = os.WriteFile(fakeCrontab, []byte(fakeCrontabScript), 0o755)

	runSnippet := func() string {
		cmd := exec.Command("bash", "-c", cronSnippet)
		cmd.Env = append(os.Environ(), "PATH="+fakeBin+":"+os.Getenv("PATH"))
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("cron snippet failed under set -euo pipefail: %v\n%s", err, out)
		}
		installed, _ := os.ReadFile(cronState)
		return string(installed)
	}

	// Case A: Fresh Pi (no crontab file yet)
	installedA := runSnippet()
	if !strings.Contains(installedA, "update-inky.py") {
		t.Fatalf("fresh Pi crontab was empty or missing update-inky.py: %q", installedA)
	}

	// Case B: Re-run when update-inky.py is the ONLY line in crontab
	installedB := runSnippet()
	if strings.Count(installedB, "update-inky.py") != 1 {
		t.Fatalf("re-run crontab should have exactly 1 update-inky.py entry, got: %q", installedB)
	}
}

func TestBackupAndRestoreRoundTrip(t *testing.T) {
	dirA := t.TempDir()
	srvA := newUpgradeTestServer(t, dirA)
	hA := srvA.Handler()

	reqSt := httptest.NewRequest(http.MethodPost, "/api/settings", strings.NewReader(`{"setup_completed":true,"title":"Cedar Yard","theme":"sage","ignored_species":["Siren"]}`))
	reqSt.Header.Set("Content-Type", "application/json")
	hA.ServeHTTP(httptest.NewRecorder(), reqSt)

	reqFr := httptest.NewRequest(http.MethodPost, "/api/frames?create=1", strings.NewReader(`{"id":"porch","name":"Porch Display","theme":"dusk","rotate_sec":45}`))
	reqFr.Header.Set("Content-Type", "application/json")
	hA.ServeHTTP(httptest.NewRecorder(), reqFr)

	recBackup := httptest.NewRecorder()
	hA.ServeHTTP(recBackup, httptest.NewRequest(http.MethodGet, "/api/backup.json", nil))
	if recBackup.Code != http.StatusOK {
		t.Fatalf("GET /api/backup.json: %d", recBackup.Code)
	}
	backupBytes, _ := io.ReadAll(recBackup.Body)

	// Restore into a brand-new server instance.
	dirB := t.TempDir()
	srvB := newUpgradeTestServer(t, dirB)
	hB := srvB.Handler()

	reqRestore := httptest.NewRequest(http.MethodPost, "/api/restore", bytes.NewReader(backupBytes))
	reqRestore.Header.Set("Content-Type", "application/json")
	recRestore := httptest.NewRecorder()
	hB.ServeHTTP(recRestore, reqRestore)
	if recRestore.Code != http.StatusOK {
		t.Fatalf("POST /api/restore: %d %s", recRestore.Code, recRestore.Body.String())
	}

	if srvB.settings.Title != "Cedar Yard" || srvB.settings.Theme != "sage" || len(srvB.settings.IgnoredSpecies) != 1 {
		t.Fatalf("restored settings mismatch: %+v", srvB.settings)
	}
	porch := srvB.getFrame("porch")
	if porch.Name != "Porch Display" || porch.Theme != "dusk" || porch.RotateSec != 45 {
		t.Fatalf("restored porch frame mismatch: %+v", porch)
	}
}
