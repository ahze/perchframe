package config

import (
	"flag"
	"os"
	"strconv"
	"strings"
)

// Config holds runtime settings for perchframed.
type Config struct {
	ListenAddr      string
	BirdNETURL      string
	Go2RTCURL       string
	EnvBirdNET      bool
	EnvGo2RTC       bool
	BirdNETHostPort int
	Go2RTCHostPort  int
	DataDir         string
	Title           string
	WallPanelURL    string
	EditPIN         string
	FrigateURL      string
	FrigateCameras  string
	IngestToken     string
	AlertWebhookURL string
	MDNS            bool
	Version         string
	ShowVersion     bool
}

// Load parses environment variables and CLI flags.
// PERCHFRAME_* env vars take precedence, with BIRDFRAME_* kept as legacy fallbacks.
func Load() Config {
	envBN := envFirst("PERCHFRAME_BIRDNET_URL", "BIRDFRAME_BIRDNET_URL")
	envG2 := envFirst("PERCHFRAME_GO2RTC_URL", "BIRDFRAME_GO2RTC_URL")
	defaultDataDir := "./data"
	if st, err := os.Stat("/data"); err == nil && st.IsDir() {
		defaultDataDir = "/data"
	}
	cfg := Config{
		ListenAddr:      envOrAny(":8082", "PERCHFRAME_LISTEN", "BIRDFRAME_LISTEN"),
		BirdNETURL:      strings.TrimRight(envOrAny("http://127.0.0.1:8080", "PERCHFRAME_BIRDNET_URL", "BIRDFRAME_BIRDNET_URL"), "/"),
		Go2RTCURL:       strings.TrimRight(envOrAny("", "PERCHFRAME_GO2RTC_URL", "BIRDFRAME_GO2RTC_URL"), "/"),
		EnvBirdNET:      envBN != "",
		EnvGo2RTC:       envG2 != "",
		BirdNETHostPort: envInt("PERCHFRAME_BIRDNET_HOST_PORT", "BIRDNET_HOST_PORT"),
		Go2RTCHostPort:  envInt("PERCHFRAME_GO2RTC_HOST_PORT", "GO2RTC_HOST_PORT"),
		DataDir:         envOrAny(defaultDataDir, "PERCHFRAME_DATA_DIR", "BIRDFRAME_DATA_DIR"),
		Title:           envOrAny("Backyard Birds", "PERCHFRAME_TITLE", "BIRDFRAME_TITLE"),
		WallPanelURL:    strings.TrimRight(envOrAny("", "PERCHFRAME_WALLPANEL_URL", "BIRDFRAME_WALLPANEL_URL"), "/"),
		EditPIN:         envFirst("PERCHFRAME_ADMIN_PIN", "PERCHFRAME_EDIT_PIN", "BIRDFRAME_EDIT_PIN"),
		FrigateURL:      strings.TrimRight(envFirst("PERCHFRAME_FRIGATE_URL"), "/"),
		FrigateCameras:  envFirst("PERCHFRAME_FRIGATE_CAMERAS"),
		IngestToken:     envFirst("PERCHFRAME_INGEST_TOKEN"),
		AlertWebhookURL: envFirst("PERCHFRAME_ALERT_WEBHOOK_URL"),
		MDNS:            envBool(true, "PERCHFRAME_MDNS"),
	}

	flag.StringVar(&cfg.ListenAddr, "listen", cfg.ListenAddr, "HTTP listen address")
	flag.StringVar(&cfg.BirdNETURL, "birdnet-url", cfg.BirdNETURL, "Upstream BirdNET-Go, birdnetpi://, or birdweather:// URL")
	flag.StringVar(&cfg.Go2RTCURL, "go2rtc-url", cfg.Go2RTCURL, "Optional go2rtc base URL for mic status")
	flag.StringVar(&cfg.DataDir, "data-dir", cfg.DataDir, "Directory for photo/blurb cache and UI settings")
	flag.StringVar(&cfg.Title, "title", cfg.Title, "Display title")
	flag.StringVar(&cfg.WallPanelURL, "wallpanel-url", cfg.WallPanelURL, "Optional WallPanel or Fully Kiosk REST URL")
	flag.StringVar(&cfg.EditPIN, "edit-pin", cfg.EditPIN, "Optional Admin passcode guarding settings, controls, and Verify/Dismiss actions")
	flag.StringVar(&cfg.FrigateURL, "frigate-url", cfg.FrigateURL, "Optional Frigate NVR base URL for bird camera events")
	flag.StringVar(&cfg.FrigateCameras, "frigate-cameras", cfg.FrigateCameras, "Optional comma-separated Frigate camera filter")
	flag.StringVar(&cfg.IngestToken, "ingest-token", cfg.IngestToken, "Optional bearer token for POST /api/ingest")
	flag.StringVar(&cfg.AlertWebhookURL, "alert-webhook-url", cfg.AlertWebhookURL, "Optional ntfy, Discord, or Home Assistant webhook URL for notable birds")
	flag.BoolVar(&cfg.MDNS, "mdns", cfg.MDNS, "Advertise _perchframe._tcp over LAN mDNS for zero-touch display discovery")
	flag.BoolVar(&cfg.ShowVersion, "version", false, "Print version and exit")
	flag.Parse()

	cfg.BirdNETURL = strings.TrimRight(cfg.BirdNETURL, "/")
	cfg.Go2RTCURL = strings.TrimRight(cfg.Go2RTCURL, "/")
	cfg.WallPanelURL = strings.TrimRight(cfg.WallPanelURL, "/")
	cfg.FrigateURL = strings.TrimRight(cfg.FrigateURL, "/")
	return cfg
}

func envFirst(keys ...string) string {
	for _, key := range keys {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
	}
	return ""
}

func envOrAny(fallback string, keys ...string) string {
	if v := envFirst(keys...); v != "" {
		return v
	}
	return fallback
}

func envInt(keys ...string) int {
	if raw := envFirst(keys...); raw != "" {
		if n, err := strconv.Atoi(raw); err == nil && n > 0 && n <= 65535 {
			return n
		}
	}
	return 0
}

func envBool(fallback bool, keys ...string) bool {
	raw := strings.ToLower(envFirst(keys...))
	switch raw {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}
