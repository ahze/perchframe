# PerchFrame

**A self-hosted digital picture frame and display manager for backyard birds.**

PerchFrame connects to [BirdNET-Go](https://github.com/tphakala/birdnet-go), **BirdNET-Pi**, [BirdWeather](https://www.birdweather.com), **Frigate NVR**, or any custom webhook and renders live bird detections on repurposed Android picture frames, tablets, TVs (Art Mode), and e-ink panels.

Website: [perchframe.org](https://perchframe.org) · Live Demo: [perchframe.org/demo](https://perchframe.org/demo/) · Web Flasher: [perchframe.org/flash](https://perchframe.org/flash/)

## Features

- **4 Built-In Art Packs + Custom Packs (`pack.json`):** Mix, prioritize, randomize, auto-rotate, or pin per slide across:
  - **PaperBIRB** ([`ahze/PaperBIRB`](https://github.com/ahze/PaperBIRB)): 536+ layered cut-paper bird illustrations across North America, Europe, and New Zealand with composable **Natural & Weather** and **Fun & Seasonal** props (plus an interactive oak tree squirrel and acorn in Shadowbox).
  - **Classic Cuts** ([`arnegiacomo/fugleramme`](https://github.com/arnegiacomo/fugleramme)): Public-domain 1800s ornithological cutouts with daily alternate poses.
  - **Inky Plates** ([`veteranbv/inky-bird`](https://github.com/veteranbv/inky-bird)): Illustrated field-guide plates, automatically downscaled and cached.
  - **HD Photos:** Wildlife photography via iNaturalist and Wikipedia (plus live feeder camera snapshots from Frigate NVR).
- **Unified Frame Reel & 12×8 Frame Studio:** Combine built-in views (**Shadowbox**, **Field Journal**, **Species**) with custom 12×8 widget slides (**Gallery**, **Field Guide**, **Recent Quartet**, **Dashboard**, or declarative `widget.json` plugins) in a 3-pane Frame Studio with per-slide **Artwork**, **Hold Duration**, and **Frequency** repeat intervals (`Once per loop` / `After every slide` / `Every 2–3 slides`), `Card | Glass | Clear` surfaces, and swipe/arrow navigation.
- **6 Color Palettes:** **Clean Light**, **Museum Paper**, **Botanical Sage**, **Forest Dark**, **Midnight Slate**, and **Warm Dusk**, selectable per browser in `Yard` (plus `Auto / System`) and per wall display.
- **Multi-Frame Management (`Yard`):** Open **Today** and **Badges** tabs (with Share Postcard) paired with optional passcode-protected **Frames** and **Settings** tabs, **Follow Default** room syncing (syncs Reel and Artwork while keeping room Theme, UI Scale, Audio, Critters, and Night Schedule independent), and **Night Schedules** (independent solar or fixed Dim/Wake rules with `not before` / `not after` bounds and a Night Clock).
- **Android Kiosk App (`android/`) & WebUSB Flasher:** ~97 KB MIT-licensed Android WebView kiosk APK (`org.perchframe.kiosk`) with browser flashing over WebUSB ([`perchframe.org/flash/`](https://perchframe.org/flash/)), `_perchframe._tcp` mDNS auto-discovery, automatic device registration, native hardware **Brightness, Volume, and Screen Off/On** over SSE, dark offline/404 auto-recovery, floating Settings return pill, and opt-in Wi-Fi updates.
- **Smart Home & Alerts:** Frigate NVR bird event poller, `POST /api/ingest` generic webhook, `GET /api/summary` for Home Assistant REST sensors, and Life-Bird / Uncommon Visitor alerts via `ntfy`, Discord, or webhooks.
- **E-Ink & TRMNL BYOS Support:** Pure-Go PNG/BMP grid renderer (`/api/render.png` and `/api/render.bmp` with `1-bit` / `7-color` dithering, `Cache-Control: no-cache` + `ETag` `304 Not Modified`, and visitor rotation across pulls), native **TRMNL BYOS** endpoints (`/api/setup` and `/api/display` with battery/RSSI telemetry and overnight sleep), and a **Raspberry Pi + Inky Impression** cron installer (`/api/frames/<id>/setup.sh`).
- **Access Control:** LAN-open by default, with optional per-frame **Display Lock** and salted **Caretaker Passcode** (`HttpOnly` HMAC cookie + automatic webhook/widget secret redaction).
- **Single Static Binary:** Pure Go backend with embedded Svelte 5 UI (`perchframed -version`) and zero runtime dependencies.

## Quick Start

### Prebuilt Static Binary (Linux & FreeBSD)

Download the latest single static binary (`linux-amd64`, `linux-arm64`, `freebsd-amd64`, `freebsd-arm64`) from [GitHub Releases](https://github.com/ahze/perchframe/releases):

```sh
chmod +x perchframed
./perchframed
```

Open `http://localhost:8082` in your browser to walk through the setup wizard (or pick **Demo Yard** to try PerchFrame without hardware).

### From Source

Requires Go 1.24+ and Node.js 22+.

```sh
make build
./perchframed
```

### Container (Podman / Docker, FreeBSD & Linux)

The multi-OS `ghcr.io/daemonless/perchframe:latest` image runs with the same command on both FreeBSD and Linux (swap `-p 8082:8082` for `--network host` if you want multicast mDNS Android auto-discovery on the host LAN):

```sh
podman run -d --name perchframe \
  --restart always \
  -p 8082:8082 \
  -v perchframe-data:/data \
  ghcr.io/daemonless/perchframe:latest
```

### Android Frame Kiosk App (`android/`)

Flash a USB-connected Android photo frame (Onn 10.1" Frameo, Fire, Lenovo) from Chrome, Edge, or Brave at **[perchframe.org/flash/](https://perchframe.org/flash/)** (WebUSB, no terminal or `adb` needed), or build and flash via CLI:

```sh
cd android
podman run --rm -v "$PWD:/work:Z" -w /work ghcr.io/cirruslabs/android-sdk:34 bash build-apk.sh
./setup-frame.sh
```

## Documentation

- [Getting Started](docs/getting-started.md)
- [Hardware Guide](docs/hardware-guide.md)
- [Frame Studio & Multi-Slide Reels](docs/guides/frame-studio.md)
- [Themes, Artwork & Backyard Photos](docs/guides/themes-and-artwork.md)
- [Android Photo Frames & Tablets](docs/displays/android-frames.md)
- [E-Ink Displays (TRMNL, Inky, Kindle, ESP32)](docs/displays/eink-and-trmnl.md)
- [TVs & Wall Monitors](docs/displays/tv-and-monitors.md)
- [Integrations (Frigate, Home Assistant, Alerts, Webhooks)](docs/integrations.md)
- [Access Control & Security](docs/security.md)
- [Troubleshooting & FAQ](docs/guides/troubleshooting.md)
- [Roadmap](docs/roadmap.md)

## Configuration

All bird sources, art packs, frames, Frigate cameras, webhooks, alerts, and passcodes are configured in the **Web UI** (**Setup Wizard** on first open, and **Yard → Settings** anytime) and persisted in `/data`:

| Environment Variable | Flag | Default | Purpose |
| :--- | :--- | :--- | :--- |
| `PERCHFRAME_LISTEN` | `-listen` | `:8082` | HTTP listen address and port |
| `PERCHFRAME_DATA_DIR` | `-data-dir` | `/data` (if present) or `./data` | Persistent storage for settings, frames, custom packs/widgets, and cached art |
| `TZ` | *(none)* | System timezone | Default container/server timezone |

Optional headless Compose overrides (`PERCHFRAME_BIRDNET_URL`, `PERCHFRAME_GO2RTC_URL`, `BIRDNET_HOST_PORT`, `GO2RTC_HOST_PORT`, `PERCHFRAME_ADMIN_PIN`) are documented in [Getting Started](docs/getting-started.md#cli-flags-environment-reference) and [Integrations](docs/integrations.md).

## Development

```sh
make check   # gofmt, go vet, go test -race, and Svelte typecheck
```

## Ecosystem & Artwork Attribution

PerchFrame works with these open-source birding and self-hosted projects:

### Birding & Frame Projects
- **[Fugleramme](https://arnegiacomo.dev/fugleramme/)** ([`arnegiacomo/fugleramme`](https://github.com/arnegiacomo/fugleramme), MIT): Open-source BirdNET picture frame and source of the 1,500+ public-domain 1800s botanical cutouts in Classic Cuts.
- **[Inky-Bird](https://github.com/veteranbv/inky-bird)** ([`veteranbv/inky-bird`](https://github.com/veteranbv/inky-bird), MIT): Raspberry Pi E-Ink bird display and creator of the naturalist field plates in Inky Plates.
- **[BirdNET-Go](https://github.com/tphakala/birdnet-go)** & **[BirdNET-Pi](https://github.com/Nachtzuster/BirdNET-Pi)**: Real-time acoustic bird identification engines.
- **[ImmichFrame](https://github.com/immichFrame/ImmichFrame)**: Open-source kiosk app for turning Android Frameo displays into self-hosted Immich photo frames.

### Sister Projects
- **[PaperBIRB](https://paperbirb.perchframe.org)** ([`ahze/PaperBIRB`](https://github.com/ahze/PaperBIRB), MIT): Cut-paper vector bird illustrations, perches, and weather props.
- **[Daemonless](https://daemonless.io)** ([`github.com/daemonless`](https://github.com/daemonless)): Native FreeBSD and multi-OS OCI container images (`ghcr.io/daemonless/perchframe`, `birdnet-go`, and 100+ self-hosted apps).
- **[Fjord](https://github.com/daemonless/fjord)**: Single-binary compose stack manager and app store UI for FreeBSD and Linux.

### Additional Licenses
- **HD Photos:** Fetched from iNaturalist and Wikipedia/Wikimedia Commons under their respective Creative Commons / public-domain licenses.
- **WebUSB ADB Flasher (`@yume-chan/adb` / `ya-webadb`):** MIT License (`Copyright (c) 2019-2026 Simon Chan`).

## License

MIT. See [LICENSE](LICENSE).
