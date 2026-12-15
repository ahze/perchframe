package api

import (
	"bytes"
	"encoding/json"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ahze/perchframe/internal/birdnet"
	"github.com/ahze/perchframe/internal/config"
	"github.com/ahze/perchframe/internal/media"
	"github.com/ahze/perchframe/internal/wallpanel"
	"github.com/ahze/perchframe/internal/weather"
	"github.com/ahze/perchframe/internal/widgets"
)

func TestWidgetAuthAndSecretRedaction(t *testing.T) {
	var seenAuthHeader string
	sensorSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenAuthHeader = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"state": "72F"})
	}))
	defer sensorSrv.Close()

	manifestSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"id": "secret-sensor",
			"name": "Secret Sensor",
			"author": "ahze",
			"default_size": {"w": 4, "h": 2},
			"source": {"url": "` + sensorSrv.URL + `", "headers": {"Authorization": "Bearer {{config.api_key}}"}, "refresh_sec": 60},
			"config_fields": [
				{"key": "api_key", "label": "API Key", "type": "secret"}
			],
			"template": {"kicker": "SENSOR", "value": "{{data.state}}"}
		}`))
	}))
	defer manifestSrv.Close()

	dir := t.TempDir()
	ms, err := media.NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	srv := NewServer(
		config.Config{DataDir: dir, Title: "Test Yard", EditPIN: "1234"},
		birdnet.NewClient("http://127.0.0.1:1", ""),
		ms,
		weather.NewClient(),
		wallpanel.NewClient(""),
		nil,
	)
	mux := srv.Handler()

	// 1. Unauthenticated install must fail with 401
	req := httptest.NewRequest(http.MethodPost, "/api/widgets/install", strings.NewReader(`{"url":"`+manifestSrv.URL+`/widget.json"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauth widget install, got %d", rec.Code)
	}

	// 2. Unlock admin session
	unlockReq := httptest.NewRequest(http.MethodPost, "/api/auth/unlock", strings.NewReader(`{"pin":"1234"}`))
	unlockReq.Header.Set("Content-Type", "application/json")
	unlockRec := httptest.NewRecorder()
	mux.ServeHTTP(unlockRec, unlockReq)
	if unlockRec.Code != http.StatusOK {
		t.Fatalf("unlock failed: %d", unlockRec.Code)
	}
	adminCookies := unlockRec.Result().Cookies()

	// 3. Authenticated install succeeds
	instReq := httptest.NewRequest(http.MethodPost, "/api/widgets/install", strings.NewReader(`{"url":"`+manifestSrv.URL+`/widget.json"}`))
	instReq.Header.Set("Content-Type", "application/json")
	for _, c := range adminCookies {
		instReq.AddCookie(c)
	}
	instRec := httptest.NewRecorder()
	mux.ServeHTTP(instRec, instReq)
	if instRec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin widget install, got %d: %s", instRec.Code, instRec.Body.String())
	}

	// 4. Public GET /api/widgets strips Source.Headers
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, httptest.NewRequest(http.MethodGet, "/api/widgets", nil))
	if strings.Contains(listRec.Body.String(), "Authorization") {
		t.Fatalf("public /api/widgets leaked Source.Headers: %s", listRec.Body.String())
	}

	// 5. Save a frame layout containing a secret api_key
	fp := srv.getFrame("default")
	fp.Layout = &widgets.FrameLayout{
		Cols: 12,
		Rows: 8,
		Tiles: []widgets.Tile{
			{ID: "t1", Type: "secret-sensor", X: 0, Y: 0, W: 4, H: 2, Config: map[string]any{"api_key": "super-secret-xyz"}},
		},
	}
	body, _ := json.Marshal(fp)
	saveReq := httptest.NewRequest(http.MethodPost, "/api/frames", bytes.NewReader(body))
	saveReq.Header.Set("Content-Type", "application/json")
	for _, c := range adminCookies {
		saveReq.AddCookie(c)
	}
	saveRec := httptest.NewRecorder()
	mux.ServeHTTP(saveRec, saveReq)
	if saveRec.Code != http.StatusOK {
		t.Fatalf("save frame failed: %d %s", saveRec.Code, saveRec.Body.String())
	}

	// 6. Public /api/state MUST NOT contain the secret key, yet CustomWidgets MUST still evaluate with it
	stateRec := httptest.NewRecorder()
	mux.ServeHTTP(stateRec, httptest.NewRequest(http.MethodGet, "/api/state?frame=default", nil))
	if stateRec.Code != http.StatusOK {
		t.Fatalf("state failed: %d", stateRec.Code)
	}
	if strings.Contains(stateRec.Body.String(), "super-secret-xyz") {
		t.Fatalf("public /api/state leaked tile secret config!")
	}
	var st StateResponse
	if err := json.Unmarshal(stateRec.Body.Bytes(), &st); err != nil {
		t.Fatalf("decode state: %v", err)
	}
	if st.CustomWidgets["t1"].Value != "72F" {
		t.Fatalf("expected server-side custom widget eval 72F, got %+v", st.CustomWidgets["t1"])
	}
	if seenAuthHeader != "Bearer super-secret-xyz" {
		t.Fatalf("expected backend to pass secret header, got %q", seenAuthHeader)
	}

	// 7. Public /api/frames MUST NOT contain the secret key
	framesRec := httptest.NewRecorder()
	mux.ServeHTTP(framesRec, httptest.NewRequest(http.MethodGet, "/api/frames", nil))
	if strings.Contains(framesRec.Body.String(), "super-secret-xyz") {
		t.Fatalf("public /api/frames leaked tile secret config!")
	}

	// 8. Unauthenticated DELETE /api/widgets/secret-sensor must fail with 401
	delUnauth := httptest.NewRecorder()
	mux.ServeHTTP(delUnauth, httptest.NewRequest(http.MethodDelete, "/api/widgets/secret-sensor", nil))
	if delUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unauth widget delete, got %d", delUnauth.Code)
	}
}

func TestTRMNLDisplayAndEInkSlideRotation(t *testing.T) {
	srv, cleanup := newMessyYardServer(t, false)
	defer cleanup()
	mux := srv.Handler()

	fp := FrameProfile{
		ID:         "desk-trmnl",
		Name:       "Desk TRMNL",
		DeviceType: "eink",
		EInkWidth:  800,
		EInkHeight: 480,
		EInkFormat: "png",
		Theme:      "paper",
		Layout: &widgets.FrameLayout{
			Cols: 12,
			Rows: 8,
			Slides: []widgets.Slide{
				{
					ID:          "s1",
					Name:        "Hero",
					DurationSec: 30,
					Tiles: []widgets.Tile{
						{ID: "t1", Type: "bird_hero", X: 0, Y: 0, W: 12, H: 8},
					},
				},
				{
					ID:          "s2",
					Name:        "Log",
					DurationSec: 30,
					Tiles: []widgets.Tile{
						{ID: "t2", Type: "recent_log", X: 0, Y: 0, W: 12, H: 8},
					},
				},
			},
		},
	}
	raw, _ := json.Marshal(fp)
	saveReq := httptest.NewRequest(http.MethodPost, "/api/frames", bytes.NewReader(raw))
	saveReq.Header.Set("Content-Type", "application/json")
	saveRec := httptest.NewRecorder()
	mux.ServeHTTP(saveRec, saveReq)
	if saveRec.Code != http.StatusOK {
		t.Fatalf("save frame failed: %d %s", saveRec.Code, saveRec.Body.String())
	}

	// TRMNL /api/display includes &slide=0 in image_url
	dispRec := httptest.NewRecorder()
	mux.ServeHTTP(dispRec, httptest.NewRequest(http.MethodGet, "/api/display?frame=desk-trmnl", nil))
	if dispRec.Code != http.StatusOK {
		t.Fatalf("display failed: %d", dispRec.Code)
	}
	var disp struct {
		ImageURL string `json:"image_url"`
		Filename string `json:"filename"`
	}
	if err := json.Unmarshal(dispRec.Body.Bytes(), &disp); err != nil {
		t.Fatalf("decode display: %v", err)
	}
	if !strings.Contains(disp.ImageURL, "slide=0") {
		t.Fatalf("expected slide=0 in TRMNL image_url, got %q", disp.ImageURL)
	}

	// Render slide 0 and slide 1 explicitly; ETags must differ and both must be valid PNGs
	r0 := httptest.NewRecorder()
	mux.ServeHTTP(r0, httptest.NewRequest(http.MethodGet, "/api/render.png?frame=desk-trmnl&slide=0", nil))
	if r0.Code != http.StatusOK {
		t.Fatalf("render slide 0 failed: %d", r0.Code)
	}
	if _, err := png.Decode(bytes.NewReader(r0.Body.Bytes())); err != nil {
		t.Fatalf("slide 0 invalid PNG: %v", err)
	}

	r1 := httptest.NewRecorder()
	mux.ServeHTTP(r1, httptest.NewRequest(http.MethodGet, "/api/render.png?frame=desk-trmnl&slide=1", nil))
	if r1.Code != http.StatusOK {
		t.Fatalf("render slide 1 failed: %d", r1.Code)
	}
	if _, err := png.Decode(bytes.NewReader(r1.Body.Bytes())); err != nil {
		t.Fatalf("slide 1 invalid PNG: %v", err)
	}
	if r0.Header().Get("ETag") == r1.Header().Get("ETag") {
		t.Fatalf("expected distinct ETags for slide 0 vs slide 1, both got %s", r0.Header().Get("ETag"))
	}

	// Draft preview POST /api/render/preview returns valid PNG
	prevBody, _ := json.Marshal(map[string]any{
		"frame_id":  "desk-trmnl",
		"width":     800,
		"height":    480,
		"theme":     "paper",
		"dither":    "1bit",
		"layout":    fp.Layout,
		"slide_idx": 1,
	})
	prevReq := httptest.NewRequest(http.MethodPost, "/api/render/preview", bytes.NewReader(prevBody))
	prevReq.Header.Set("Content-Type", "application/json")
	prevRec := httptest.NewRecorder()
	mux.ServeHTTP(prevRec, prevReq)
	if prevRec.Code != http.StatusOK {
		t.Fatalf("render preview failed: %d %s", prevRec.Code, prevRec.Body.String())
	}
	if _, err := png.Decode(bytes.NewReader(prevRec.Body.Bytes())); err != nil {
		t.Fatalf("render preview invalid PNG: %v", err)
	}
}
