package api

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
)

func TestIsCritterSpeciesNoFalsePositives(t *testing.T) {
	realBirds := [][2]string{
		{"Gray Catbird", "Dumetella carolinensis"},
		{"Swainson's Thrush", "Catharus ustulatus"},
		{"Cattle Egret", "Bubulcus ibis"},
		{"Fox Sparrow", "Passerella iliaca"},
		{"Northern Cardinal", "Cardinalis cardinalis"},
	}
	for _, b := range realBirds {
		if isCritterSpecies(b[0], b[1]) {
			t.Errorf("real bird %q (%q) was falsely flagged as critter", b[0], b[1])
		}
	}

	critters := [][2]string{
		{"Coyote", "Canis latrans"},
		{"Eastern Gray Squirrel", "Sciurus carolinensis"},
		{"Domestic Cat", "Felis catus"},
		{"American Bullfrog", "Lithobates catesbeianus"},
		{"Red Fox", "Vulpes vulpes"},
	}
	for _, c := range critters {
		if !isCritterSpecies(c[0], c[1]) {
			t.Errorf("critter %q (%q) was not detected", c[0], c[1])
		}
	}
}

func TestSecurityGuardsProbeIngestAndEvents(t *testing.T) {
	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("media store: %v", err)
	}
	cfg := config.Config{
		ListenAddr: ":0",
		BirdNETURL: "birdweather://demo",
		DataDir:    dir,
		Title:      "Sec Yard",
		EditPIN:    "4321",
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html></html>")}}
	srv := NewServer(cfg, birdnet.NewClient(cfg.BirdNETURL, ""), ms, weather.NewClient(), wallpanel.NewClient(""), ui)
	h := srv.Handler()

	// 1. /api/probe must reject unauthenticated requests when Admin PIN is set.
	reqProbe := httptest.NewRequest(http.MethodPost, "/api/probe", strings.NewReader(`{"birdnet_url":"http://127.0.0.1:8080"}`))
	reqProbe.Header.Set("Content-Type", "application/json")
	recProbe := httptest.NewRecorder()
	h.ServeHTTP(recProbe, reqProbe)
	if recProbe.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated /api/probe, got %d", recProbe.Code)
	}

	// 2. /api/ingest must reject text/plain (blocks cross-site no-cors POST).
	reqPlain := httptest.NewRequest(http.MethodPost, "/api/ingest", bytes.NewBufferString(`{"common_name":"Robin"}`))
	reqPlain.Header.Set("Content-Type", "text/plain")
	recPlain := httptest.NewRecorder()
	h.ServeHTTP(recPlain, reqPlain)
	if recPlain.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 on text/plain /api/ingest, got %d", recPlain.Code)
	}

	// 3. /api/ingest without token must require admin when PIN is set.
	reqUnauthIngest := httptest.NewRequest(http.MethodPost, "/api/ingest", bytes.NewBufferString(`{"common_name":"Robin"}`))
	reqUnauthIngest.Header.Set("Content-Type", "application/json")
	recUnauthIngest := httptest.NewRecorder()
	h.ServeHTTP(recUnauthIngest, reqUnauthIngest)
	if recUnauthIngest.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated tokenless /api/ingest, got %d", recUnauthIngest.Code)
	}

	// 4. Invalid hardware control action must return 400 (after unlocking admin).
	reqUnlock := httptest.NewRequest(http.MethodPost, "/api/auth/unlock", strings.NewReader(`{"pin":"4321"}`))
	reqUnlock.Header.Set("Content-Type", "application/json")
	recUnlock := httptest.NewRecorder()
	h.ServeHTTP(recUnlock, reqUnlock)
	cookie := recUnlock.Result().Cookies()[0]

	reqBadCtrl := httptest.NewRequest(http.MethodPost, "/api/wallpanel/control", strings.NewReader(`{"frame_id":"default","action":"evil_cmd"}`))
	reqBadCtrl.Header.Set("Content-Type", "application/json")
	reqBadCtrl.AddCookie(cookie)
	recBadCtrl := httptest.NewRecorder()
	h.ServeHTTP(recBadCtrl, reqBadCtrl)
	if recBadCtrl.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on unknown hardware action, got %d", recBadCtrl.Code)
	}

	// 5. setup.sh strips control chars from Name and rejects hostile Host headers.
	fp := normalizeFrame(FrameProfile{ID: "inky", Name: "Inky\nrm -rf /", DeviceType: "eink"})
	if strings.ContainsAny(fp.Name, "\r\n") {
		t.Fatalf("expected normalizeFrame to strip newlines from Name, got %q", fp.Name)
	}
	reqSetup := httptest.NewRequest(http.MethodGet, "http://yard.lan:8082/api/frames/default/setup.sh", nil)
	reqSetup.Host = `evil"$(id)`
	recSetup := httptest.NewRecorder()
	h.ServeHTTP(recSetup, reqSetup)
	if strings.Contains(recSetup.Body.String(), "$(id)") {
		t.Fatalf("hostile Host header leaked into setup.sh:\n%s", recSetup.Body.String())
	}

	// 6. Redacted secrets round-trip cleanly without wiping existing passwords or tokens.
	pubSt := redactSettingsForPublic(UISettings{IngestToken: "tok123", AlertWebhookURL: "https://hook", WallPanelURL: "http://10.0.0.5:2323?password=secret"})
	if pubSt.IngestToken != "configured" || pubSt.AlertWebhookURL != "configured" || strings.Contains(pubSt.WallPanelURL, "secret") {
		t.Fatalf("unexpected redacted settings: %+v", pubSt)
	}
	restoredURL := restoreKioskURLPassword("http://10.0.0.5:2323?password=secret", pubSt.WallPanelURL)
	if !strings.Contains(restoredURL, "password=secret") {
		t.Fatalf("expected restoreKioskURLPassword to restore secret, got %q", restoredURL)
	}
}

func TestDefaultFrameAndSettingsTwoWaySync(t *testing.T) {
	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("media store: %v", err)
	}
	cfg := config.Config{
		ListenAddr: ":0",
		BirdNETURL: "birdweather://demo",
		DataDir:    dir,
		Title:      "Sync Yard",
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html></html>")}}
	srv := NewServer(cfg, birdnet.NewClient(cfg.BirdNETURL, ""), ms, weather.NewClient(), wallpanel.NewClient(""), ui)
	h := srv.Handler()

	// 1. Update Default Frame via POST /api/frames (simulating Yard -> Frames)
	noAudio := false
	frameEdit := FrameProfile{
		ID:                "default",
		Name:              "Default Frame",
		Theme:             "paper",
		MediaMode:         "random",
		MediaPriority:     []media.Style{media.StylePaperBIRB, media.StyleIllustrated},
		NightMode:         "sun",
		NightDimKind:      "sun",
		SunsetOffsetMin:   60,
		NightDimNotBefore: "20:30",
		NightWakeKind:     "fixed",
		NightEnd:          7,
		CritterMode:       "show",
		HasAudio:          &noAudio,
		Chime:             false,
	}
	rawFrame, _ := json.Marshal(frameEdit)
	reqFrame := httptest.NewRequest(http.MethodPost, "/api/frames", bytes.NewReader(rawFrame))
	reqFrame.Header.Set("Content-Type", "application/json")
	recFrame := httptest.NewRecorder()
	h.ServeHTTP(recFrame, reqFrame)
	if recFrame.Code != http.StatusOK {
		t.Fatalf("POST /api/frames failed: %d %s", recFrame.Code, recFrame.Body.String())
	}

	// 2. GET /api/settings must immediately reflect Default Frame's edits
	recGetSt := httptest.NewRecorder()
	h.ServeHTTP(recGetSt, httptest.NewRequest(http.MethodGet, "/api/settings", nil))
	var st UISettings
	if err := json.Unmarshal(recGetSt.Body.Bytes(), &st); err != nil {
		t.Fatalf("unmarshal settings: %v", err)
	}
	if st.Theme != "paper" || st.SunsetOffsetMin != 60 || st.NightDimNotBefore != "20:30" || st.NightWakeKind != "fixed" || st.NightEnd != 7 || st.CritterMode != "show" || st.HasAudio == nil || *st.HasAudio != false {
		t.Fatalf("settings did not sync from default frame: %+v", st)
	}

	// 3. Saving Integrations via POST /api/settings (posting st with a webhook) must NOT clobber Default Frame
	st.AlertWebhookURL = "https://ntfy.sh/test-birds"
	rawSt, _ := json.Marshal(st)
	reqSaveSt := httptest.NewRequest(http.MethodPost, "/api/settings", bytes.NewReader(rawSt))
	reqSaveSt.Header.Set("Content-Type", "application/json")
	recSaveSt := httptest.NewRecorder()
	h.ServeHTTP(recSaveSt, reqSaveSt)
	if recSaveSt.Code != http.StatusOK {
		t.Fatalf("POST /api/settings failed: %d", recSaveSt.Code)
	}

	recGetFrames := httptest.NewRecorder()
	h.ServeHTTP(recGetFrames, httptest.NewRequest(http.MethodGet, "/api/frames", nil))
	var frames []FrameProfile
	if err := json.Unmarshal(recGetFrames.Body.Bytes(), &frames); err != nil {
		t.Fatalf("unmarshal frames: %v", err)
	}
	def := frames[0]
	if def.Theme != "paper" || def.SunsetOffsetMin != 60 || def.NightDimNotBefore != "20:30" || def.NightWakeKind != "fixed" || def.NightEnd != 7 || def.CritterMode != "show" || def.HasAudio == nil || *def.HasAudio != false {
		t.Fatalf("default frame was clobbered after POST /api/settings: %+v", def)
	}
}

func TestNativeFrameZeroTouchAutoRegisterUnderPin(t *testing.T) {
	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("media store: %v", err)
	}
	cfg := config.Config{
		ListenAddr: ":0",
		BirdNETURL: "birdweather://demo",
		DataDir:    dir,
		Title:      "PIN Yard",
		EditPIN:    "9999",
	}
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html></html>")}}
	srv := NewServer(cfg, birdnet.NewClient(cfg.BirdNETURL, ""), ms, weather.NewClient(), wallpanel.NewClient(""), ui)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Unauthenticated native Android Kiosk (frame-abc123) must auto-register even when PIN is enabled
	resp, err := http.Get(ts.URL + "/api/events?frame=frame-abc123&native=1&name=Kitchen+Frame")
	if err != nil {
		t.Fatalf("GET /api/events: %v", err)
	}
	_ = resp.Body.Close()

	// Unauthenticated non-frame-* arbitrary query must NOT auto-register when PIN is enabled
	resp2, err := http.Get(ts.URL + "/api/events?frame=rogue-id&native=1&name=Rogue")
	if err != nil {
		t.Fatalf("GET /api/events rogue: %v", err)
	}
	_ = resp2.Body.Close()

	framesRes, err := http.Get(ts.URL + "/api/frames")
	if err != nil {
		t.Fatalf("GET /api/frames: %v", err)
	}
	defer framesRes.Body.Close()
	var list []FrameProfile
	if err := json.NewDecoder(framesRes.Body).Decode(&list); err != nil {
		t.Fatalf("decode frames: %v", err)
	}
	foundNative := false
	for _, f := range list {
		if f.ID == "frame-abc123" && f.Name == "Kitchen Frame" {
			foundNative = true
		}
		if f.ID == "rogue-id" {
			t.Fatalf("rogue non-frame-* id was registered without PIN")
		}
	}
	if !foundNative {
		t.Fatalf("expected frame-abc123 to auto-register under PIN, got %+v", list)
	}
}

func TestFlashEndpointAndDualTLSListener(t *testing.T) {
	dir := t.TempDir()
	fakeAPK := append([]byte{0x50, 0x4b, 0x03, 0x04}, bytes.Repeat([]byte("A"), 5000)...)
	ui := fstest.MapFS{
		"index.html":                 &fstest.MapFile{Data: []byte("<html>SPA_INDEX</html>")},
		"flash/index.html":           &fstest.MapFile{Data: []byte("<html>PERCHFRAME_WEBUSB_FLASHER</html>")},
		"flash/webadb.js":            &fstest.MapFile{Data: []byte("export function isWebUsbSupported(){return true;}")},
		"flash/perchframe-kiosk.apk": &fstest.MapFile{Data: fakeAPK},
	}
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("media store: %v", err)
	}
	cfg := config.Config{DataDir: dir, Title: "Test"}
	srv := NewServer(cfg, birdnet.NewClient("birdweather://demo", ""), ms, weather.NewClient(), wallpanel.NewClient(""), ui)

	rawLn, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	dualLn, err := WrapDualTLSListener(rawLn, dir)
	if err != nil {
		t.Fatalf("WrapDualTLSListener: %v", err)
	}
	httpSrv := &http.Server{
		Handler:   srv.Handler(),
		TLSConfig: &tls.Config{NextProtos: []string{"h2", "http/1.1"}},
	}
	defer httpSrv.Close()
	go func() { _ = httpSrv.Serve(dualLn) }()

	addr := rawLn.Addr().String()

	// 1. Plain HTTP on the same port: /flash redirects to /flash/ and serves flasher HTML (never SPA index.html)
	respHTTP, err := http.Get("http://" + addr + "/flash")
	if err != nil {
		t.Fatalf("HTTP GET /flash: %v", err)
	}
	bodyHTTP, _ := io.ReadAll(respHTTP.Body)
	_ = respHTTP.Body.Close()
	if respHTTP.StatusCode != http.StatusOK || !strings.Contains(string(bodyHTTP), "PERCHFRAME_WEBUSB_FLASHER") {
		t.Fatalf("expected /flash/ HTML over HTTP, got status=%d body=%q", respHTTP.StatusCode, string(bodyHTTP))
	}

	// 2. HTTPS on the exact same port: /flash/ and /flash/perchframe-kiosk.apk both work cleanly over HTTP/2
	httpsClient := &http.Client{
		Transport: &http.Transport{
			ForceAttemptHTTP2: true,
			TLSClientConfig: &tls.Config{
				InsecureSkipVerify: true,
				ServerName:         "perchframe.lan",
			},
		},
	}
	respHTTPS, err := httpsClient.Get("https://" + addr + "/flash/")
	if err != nil {
		t.Fatalf("HTTPS GET /flash/: %v", err)
	}
	bodyHTTPS, _ := io.ReadAll(respHTTPS.Body)
	_ = respHTTPS.Body.Close()
	if respHTTPS.StatusCode != http.StatusOK || !strings.Contains(string(bodyHTTPS), "PERCHFRAME_WEBUSB_FLASHER") {
		t.Fatalf("expected /flash/ HTML over HTTPS, got status=%d body=%q", respHTTPS.StatusCode, string(bodyHTTPS))
	}
	if respHTTPS.Proto != "HTTP/2.0" {
		t.Fatalf("expected HTTP/2.0 multiplexing on same-port HTTPS, got %q", respHTTPS.Proto)
	}
	if respHTTPS.TLS == nil || len(respHTTPS.TLS.PeerCertificates) == 0 {
		t.Fatalf("expected TLS peer certificate on same-port HTTPS")
	}

	respVer, err := http.Get("http://" + addr + "/flash/version.json")
	if err != nil {
		t.Fatalf("HTTP GET /flash/version.json: %v", err)
	}
	verBody, _ := io.ReadAll(respVer.Body)
	_ = respVer.Body.Close()
	if respVer.StatusCode != http.StatusOK || !strings.Contains(string(verBody), `"apk_url":"/flash/perchframe-kiosk.apk"`) {
		t.Fatalf("expected /flash/version.json metadata, got status=%d body=%q", respVer.StatusCode, string(verBody))
	}

	respAPK, err := httpsClient.Get("https://" + addr + "/flash/perchframe-kiosk.apk")
	if err != nil {
		t.Fatalf("HTTPS GET /flash/perchframe-kiosk.apk: %v", err)
	}
	apkBytes, _ := io.ReadAll(respAPK.Body)
	_ = respAPK.Body.Close()
	if respAPK.StatusCode != http.StatusOK || !bytes.Equal(apkBytes, fakeAPK) {
		t.Fatalf("expected embedded APK (%d bytes), got status=%d len=%d", len(fakeAPK), respAPK.StatusCode, len(apkBytes))
	}
}

func TestDefaultFrameNeverAllowsHardwareLink(t *testing.T) {
	dir := t.TempDir()
	ui := fstest.MapFS{"index.html": &fstest.MapFile{Data: []byte("<html></html>")}}
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("media store: %v", err)
	}
	cfg := config.Config{DataDir: dir, Title: "Test", WallPanelURL: "http://192.168.50.182:2971"}
	srv := NewServer(cfg, birdnet.NewClient("birdweather://demo", ""), ms, weather.NewClient(), wallpanel.NewClient(""), ui)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// Even if cfg/settings or a PUT /api/frames/default tries to attach a WallPanel URL to "default", it must be stripped.
	body := bytes.NewBufferString(`{"id":"default","name":"Default Frame","wallpanel_url":"http://192.168.50.182:2971"}`)
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/frames/default", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("PUT /api/frames/default: %v", err)
	}
	_ = resp.Body.Close()

	def := srv.getFrame("default")
	if def.WallPanelURL != "" {
		t.Fatalf("expected Default Frame WallPanelURL to be empty, got %q", def.WallPanelURL)
	}
}

func TestDualTLSPersistsCertAcrossRestarts(t *testing.T) {
	dir := t.TempDir()
	cfg1, err := buildLocalTLSConfig(dir)
	if err != nil {
		t.Fatalf("buildLocalTLSConfig #1: %v", err)
	}
	cert1, err := cfg1.GetCertificate(&tls.ClientHelloInfo{ServerName: "perchframe.lan"})
	if err != nil || len(cert1.Certificate) == 0 {
		t.Fatalf("GetCertificate #1: %v", err)
	}

	// Simulate service restart: new TLS config instance against the same DataDir must return identical leaf cert bytes.
	cfg2, err := buildLocalTLSConfig(dir)
	if err != nil {
		t.Fatalf("buildLocalTLSConfig #2: %v", err)
	}
	cert2, err := cfg2.GetCertificate(&tls.ClientHelloInfo{ServerName: "perchframe.lan"})
	if err != nil || len(cert2.Certificate) == 0 {
		t.Fatalf("GetCertificate #2: %v", err)
	}
	if !bytes.Equal(cert1.Certificate[0], cert2.Certificate[0]) {
		t.Fatalf("expected SNI leaf certificate to remain identical across restarts so open HTTPS tabs never break")
	}
}
