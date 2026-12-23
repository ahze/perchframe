# Roadmap

PerchFrame is open source (MIT) and developed in the open on [GitHub](https://github.com/ahze/perchframe). This page tracks what has shipped, what is actively landing for `v0.2.0`, and where community contributions help most.

---

## Shipped (`v0.1.0`)

Core 24/7 appliance stability, guided onboarding, and multi-OS container parity:

- **1-Click WebUSB Android Frame Flasher (`/flash/`):** Browser-based USB ADB pairing for retail Frameo frames and Android 10+ tablets with dual HTTP + local HTTPS, Wi-Fi OTA APK updates, and 1-click stock restore.
- **Four Built-In Art Packs + Drop-In Custom Packs (`pack.json`):**
  - **PaperBIRB (`536+` species):** Layered cut-paper vector birds across North America, Europe, and New Zealand (with native flora perches, weather props, and Māori names on NZ stations).
  - **Classic Cuts (`1,500+` species):** Public-domain 1800s botanical cutouts from Fugleramme.
  - **Inky Plates (`205` species):** Hand-illustrated naturalist field plates from Inky-Bird.
  - **HD Photos:** Wildlife photography from iNaturalist and Wikipedia, plus live Frigate NVR feeder snapshots.
- **Multi-Frame Management & E-Ink Renderer:** Per-room display profiles, E-Ink / TRMNL BYOS rendering (`HTTP 304 Not Modified`), and multi-OS **FreeBSD 15** + **Linux** (`amd64`/`arm64`) containers via `ghcr.io/daemonless/perchframe`.

---

## In Progress (`v0.2.0` — Seamless UX, Kiosk Reliability & Art Packs)

Making everyday setup, display tuning, and Frame Studio calm and effortless while keeping every power-user control intact:

- **3-Step Setup Wizard & Calm `Manage` Dashboard:** Streamlined `Bird Source → Look & Art → Ready` onboarding, renamed `Manage` tab with 3-tab Frame Detail (`Display`, `Day & Night`, `Device`), visual 24-hour Day & Night timeline with separate Day/Night brightness and **Dim Clock** vs **Screen Off**, configurable `Time & Date Format`, and consolidated Settings.
- **Preset-First Frame Studio:** Opens in a clean **Slides** mode by default with an opt-in **Customize Grid** toggle for 12×8 widget editing, plus a subtle dock **Reel** badge with 2-minute idle auto-return.
- **Android Kiosk Polish & Hardware Control:** Rear ambient LED control (`/dev/kb_pwr` on supported Frameo models), smoother low-end frame performance (`RK3326` / WebView `v106`), silent background mDNS IP self-healing, and reachable `Screen Off` support.
- **Public-Domain Art Packs & Offline Cache:** Curated CC0 WebP packs (Audubon *Birds of America*, John Gould, Nozeman & Sepp), ZIP/URL `pack.json` install, and 1-click per-pack **Download Full Pack** / **Clear Cache**.
- **Container Diagnostics:** Clear plain-English DNS and connection diagnostics when pairing BirdNET-Go or fetching artwork inside containers.

---

## Later (`v0.3.0+`)

- **Multi-Source Support:** Combine multiple BirdNET-Go, BirdNET-Pi, BirdWeather, or Frigate stations in **Manage → Settings** with automatic deduplication and per-frame source filters.
- **Achievements & Badges v2:** Rebalanced long-term milestones (`100 / 250` Life List, seasonal streaks) with custom illustrated patch art.
- **Expanded E-Ink & Smart-Home Recipes:** Additional declarative `widget.json` presets and deeper Home Assistant / ESPHome integrations.

---

## Where Contributions Help Most

- **Tested Retail Frame & Tablet Reports:** Flashed a Frameo model, refurb tablet, or E-Ink panel not yet in the [Hardware Guide](hardware-guide.md)? Open a PR or issue with the brand, SKU, Android version, chipset, and ADB steps.
- **Regional Bird Batches in [PaperBIRB](https://github.com/ahze/PaperBIRB):** PaperBIRB includes a deterministic SVG generator (`scripts/build.py`), validator (`scripts/validate.py`), and preview gallery. Regional batches for Australia, South & Central America, Asia, and Africa are very welcome.
- **Custom Art Packs (`pack.json`) & Widgets (`widget.json`):** Share community packs or widgets built against the open [Custom Art Packs](custom-art-packs.md) spec.
