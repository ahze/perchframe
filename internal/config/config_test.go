package config

import (
	"flag"
	"os"
	"testing"
)

func runLoadWithArgs(t *testing.T, args []string) Config {
	t.Helper()
	origFS := flag.CommandLine
	origArgs := os.Args
	t.Cleanup(func() {
		flag.CommandLine = origFS
		os.Args = origArgs
	})
	flag.CommandLine = flag.NewFlagSet("perchframed-test", flag.ContinueOnError)
	os.Args = append([]string{"perchframed-test"}, args...)
	return Load()
}

func clearConfigEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"PERCHFRAME_LISTEN", "BIRDFRAME_LISTEN",
		"PERCHFRAME_BIRDNET_URL", "BIRDFRAME_BIRDNET_URL",
		"PERCHFRAME_GO2RTC_URL", "BIRDFRAME_GO2RTC_URL",
		"PERCHFRAME_DATA_DIR", "BIRDFRAME_DATA_DIR",
		"PERCHFRAME_TITLE", "BIRDFRAME_TITLE",
		"PERCHFRAME_WALLPANEL_URL", "BIRDFRAME_WALLPANEL_URL",
		"PERCHFRAME_ADMIN_PIN", "PERCHFRAME_EDIT_PIN", "BIRDFRAME_EDIT_PIN",
		"PERCHFRAME_FRIGATE_URL", "PERCHFRAME_FRIGATE_CAMERAS",
		"PERCHFRAME_INGEST_TOKEN", "PERCHFRAME_ALERT_WEBHOOK_URL",
		"PERCHFRAME_BIRDNET_HOST_PORT", "BIRDNET_HOST_PORT",
		"PERCHFRAME_GO2RTC_HOST_PORT", "GO2RTC_HOST_PORT",
	}
	for _, k := range keys {
		t.Setenv(k, "")
	}
}

func TestLoadDefaultsAndEnvPrecedence(t *testing.T) {
	clearConfigEnv(t)

	def := runLoadWithArgs(t, nil)
	if def.ListenAddr != ":8082" || def.BirdNETURL != "http://127.0.0.1:8080" || def.Title != "Backyard Birds" {
		t.Fatalf("unexpected defaults: %+v", def)
	}
	if def.EnvBirdNET || def.EnvGo2RTC || def.EditPIN != "" {
		t.Fatalf("expected unset env flags on default load: %+v", def)
	}

	// Legacy BIRDFRAME_* fallback works when PERCHFRAME_* is blank/whitespace, and PERCHFRAME_* wins when set.
	t.Setenv("PERCHFRAME_TITLE", "   ")
	t.Setenv("BIRDFRAME_TITLE", "Legacy Yard")
	t.Setenv("PERCHFRAME_BIRDNET_URL", "http://birdnet-go:8080///")
	t.Setenv("BIRDFRAME_BIRDNET_URL", "http://ignored:8080")
	t.Setenv("PERCHFRAME_GO2RTC_URL", "http://go2rtc:1984/")
	t.Setenv("PERCHFRAME_ADMIN_PIN", "4321")
	t.Setenv("PERCHFRAME_EDIT_PIN", "9999")
	t.Setenv("PERCHFRAME_WALLPANEL_URL", "http://192.168.1.50:2971/")
	t.Setenv("PERCHFRAME_FRIGATE_URL", "http://frigate.lan:5000/")
	t.Setenv("BIRDNET_HOST_PORT", "18080")
	t.Setenv("GO2RTC_HOST_PORT", "99999")

	cfg := runLoadWithArgs(t, nil)
	if cfg.BirdNETHostPort != 18080 || cfg.Go2RTCHostPort != 0 {
		t.Fatalf("unexpected host port overrides: birdnet=%d go2rtc=%d", cfg.BirdNETHostPort, cfg.Go2RTCHostPort)
	}
	if cfg.Title != "Legacy Yard" {
		t.Fatalf("expected legacy title fallback, got %q", cfg.Title)
	}
	if cfg.BirdNETURL != "http://birdnet-go:8080" || !cfg.EnvBirdNET {
		t.Fatalf("unexpected BirdNETURL/EnvBirdNET: %+v", cfg)
	}
	if cfg.Go2RTCURL != "http://go2rtc:1984" || !cfg.EnvGo2RTC {
		t.Fatalf("unexpected Go2RTCURL/EnvGo2RTC: %+v", cfg)
	}
	if cfg.EditPIN != "4321" {
		t.Fatalf("expected PERCHFRAME_ADMIN_PIN to take precedence, got %q", cfg.EditPIN)
	}
	if cfg.WallPanelURL != "http://192.168.1.50:2971" || cfg.FrigateURL != "http://frigate.lan:5000" {
		t.Fatalf("expected trailing slashes trimmed: %+v", cfg)
	}
}

func TestLoadCLIFlagsOverrideEnv(t *testing.T) {
	clearConfigEnv(t)
	t.Setenv("PERCHFRAME_TITLE", "Env Title")
	t.Setenv("PERCHFRAME_BIRDNET_URL", "http://env-host:8080")

	cfg := runLoadWithArgs(t, []string{
		"-listen", "127.0.0.1:9090",
		"-title", "Flag Yard",
		"-birdnet-url", "birdweather://18711/",
		"-go2rtc-url", "http://127.0.0.1:1984/",
	})
	if cfg.ListenAddr != "127.0.0.1:9090" || cfg.Title != "Flag Yard" {
		t.Fatalf("expected CLI flags to override env: %+v", cfg)
	}
	if cfg.BirdNETURL != "birdweather://18711" || cfg.Go2RTCURL != "http://127.0.0.1:1984" {
		t.Fatalf("expected CLI URLs trimmed: %+v", cfg)
	}
}
