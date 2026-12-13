# PerchFrame

**A living digital picture frame and multi-frame command center for your backyard birds.**

PerchFrame connects to [BirdNET-Go](https://github.com/tphakala/birdnet-go), **BirdNET-Pi**, [BirdWeather](https://www.birdweather.com), **Frigate NVR**, or any custom webhook and turns live bird visits into gallery-grade art on repurposed Android picture frames, tablets, TVs (Art Mode), and e-ink panels.

Website: [perchframe.org](https://perchframe.org)

## Features

- **4 Switchable Art Packs** — Mix, prioritize, or auto-rotate across:
  - **PaperBIRB** ([`ahze/PaperBIRB`](https://github.com/ahze/PaperBIRB)) — Layered cut-paper bird illustrations with composable **Natural & Weather** and **Fun & Seasonal** props.
  - **Classic Cuts** ([`arnegiacomo/fugleramme`](https://github.com/arnegiacomo/fugleramme)) — Vintage 1800s ornithological cutouts with daily alternate poses.
  - **Inky Plates** ([`veteranbv/inky-bird`](https://github.com/veteranbv/inky-bird)) — Illustrated field-guide plates, automatically downscaled and cached.
  - **HD Photos** — Wildlife photography via iNaturalist and Wikipedia (plus live feeder camera snapshots from Frigate NVR).
- **4 Views** — **Gallery** (hero art with dawn-to-dusk sky and TV Art Mode mat border), **Shadowbox** (cut-paper oak tree, specimen collage, framed print wall, or photo wall), **Field Journal** (live detection log with audio playback and verification), and **Species** (life list, uncommon visitor badges, and eBird CSV export).
- **Multi-Frame Command Center (`Yard`)** — Organized into **Overview**, **Frames**, and **Integrations** tabs with per-frame themes, UI scale (`85%`–`130%`), Sunset–Sunrise night schedules with `±` offsets, and QR code pairing.
- **PerchFrame Android Kiosk App (`android/`)** — Tiny ~21 KB MIT-licensed Android WebView kiosk APK (`org.perchframe.kiosk`) with `_perchframe._tcp` mDNS auto-discovery, zero-touch device registration, native hardware **Brightness, Volume, and Screen Off/On** over SSE, and a 5-tap top-left **Frame Settings** rescue menu.
- **Smart Home & Alerts** — Frigate NVR bird event poller, `POST /api/ingest` generic webhook, `GET /api/summary` for Home Assistant REST sensors, and Life-Bird / Uncommon Visitor alerts via `ntfy`, Discord, or webhooks.
- **E-Ink & Static Display Support** — Built-in `GET /api/render.png?w=800&h=480&theme=paper|dark` compositor for TRMNL, Inky, Kindle, and ESP32 panels.
- **Guest-Safe Access Control** — LAN-open by default, with optional per-frame **Display Lock** and salted **Admin PIN** (`HttpOnly` HMAC cookie + secret redaction).
- **Single Static Binary** — Pure Go backend with embedded Svelte 5 UI; zero runtime dependencies.

## Quick Start

### From Source

Requires Go 1.24+ and Node.js 22+.

```sh
make build
./perchframed -birdnet-url http://127.0.0.1:8080
```

Open `http://localhost:8082` in your browser (or pick **Demo Yard** in the setup wizard to try PerchFrame with zero hardware).

### Container

```sh
podman build -t perchframe .
podman run -d --name perchframe \
  -p 8082:8082 \
  -v perchframe-data:/data \
  -e PERCHFRAME_BIRDNET_URL=http://birdnet-go:8080 \
  perchframe
```

### Android Frame Kiosk App (`android/`)

Build and flash `perchframe-kiosk.apk` onto any USB-connected Android photo frame (Onn 10.1" Frameo, Fire, Lenovo) in one step:

```sh
cd android
podman run --rm -v "$PWD:/work:Z" -w /work ghcr.io/cirruslabs/android-sdk:34 bash build-apk.sh
./setup-frame.sh
```

## Documentation

- [Getting Started](docs/getting-started.md)
- [Android Photo Frames & Tablets](docs/displays/android-frames.md)
- [E-Ink Displays (TRMNL, Inky, Kindle, ESP32)](docs/displays/eink-and-trmnl.md)
- [TVs & Wall Monitors](docs/displays/tv-and-monitors.md)
- [Integrations (Frigate, Home Assistant, Alerts, Webhooks)](docs/integrations.md)
- [Access Control & Security](docs/security.md)

## Configuration

PerchFrame can be configured via CLI flags, the web UI, or environment variables (`PERCHFRAME_*`, with `BIRDFRAME_*` supported as legacy fallbacks):

| Environment Variable | Flag | Default | Description |
| :--- | :--- | :--- | :--- |
| `PERCHFRAME_LISTEN` | `-listen` | `:8082` | HTTP listen address |
| `PERCHFRAME_BIRDNET_URL` | `-birdnet-url` | `http://127.0.0.1:8080` | BirdNET-Go, `birdnetpi://`, or `birdweather://<station\|demo>` |
| `PERCHFRAME_DATA_DIR` | `-data-dir` | `/data` (if present) or `./data` | Cache, frames, and settings directory |
| `PERCHFRAME_TITLE` | `-title` | `Backyard Birds` | Display title |
| `PERCHFRAME_ADMIN_PIN` | `-edit-pin` | _(empty)_ | Optional Admin passcode guarding settings and controls |
| `PERCHFRAME_FRIGATE_URL` | `-frigate-url` | _(empty)_ | Optional Frigate NVR URL for bird events & snapshots |
| `PERCHFRAME_FRIGATE_CAMERAS` | `-frigate-cameras` | _(empty)_ | Optional comma-separated Frigate camera filter |
| `PERCHFRAME_INGEST_TOKEN` | `-ingest-token` | _(empty)_ | Optional Bearer token for `POST /api/ingest` |
| `PERCHFRAME_ALERT_WEBHOOK_URL` | `-alert-webhook-url` | _(empty)_ | Optional `ntfy`, Discord, or Home Assistant alert webhook |
| `PERCHFRAME_WALLPANEL_URL` | `-wallpanel-url` | _(empty)_ | Optional WallPanel / Fully Kiosk URL for default frame |

## Development

```sh
make check   # gofmt, go vet, go test -race, and Svelte typecheck
```

## Artwork Attribution & Licenses

PerchFrame fetches optional artwork packs at runtime and caches them locally in `<data_dir>`:

- **PaperBIRB** (`ahze/PaperBIRB`) — MIT License
- **Classic Cuts** (`arnegiacomo/fugleramme`) — MIT License (public-domain 1800s ornithological illustrations)
- **Inky Plates** (`veteranbv/inky-bird`) — MIT License
- **HD Photos** — Fetched from iNaturalist and Wikipedia/Wikimedia Commons under their respective Creative Commons / public-domain licenses

## License

MIT — see [LICENSE](LICENSE).
