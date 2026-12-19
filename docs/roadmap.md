# Roadmap

PerchFrame is open source (MIT) and developed in the open on [GitHub](https://github.com/ahze/perchframe). This page tracks what is shipping now, what is up next, and where community contributions help most.

---

## Now — `v0.1.0`

Core 24/7 appliance stability, zero-friction onboarding, and multi-OS container parity:

- **1-Click WebUSB Android Frame Flasher (`/flash/`):** Browser-based USB ADB pairing for retail Frameo frames and Android 10+ tablets with single-port HTTP + self-signed HTTPS (`WrapDualTLSListener`), persistent local SNI certificates, and Wi-Fi OTA APK updates.
- **Four Curated Art Packs + Drop-In Custom Packs (`pack.json`):**
  - **PaperBIRB (`536+` species):** Layered cut-paper vector birds across North America, Europe, and New Zealand (with native flora perches, seasonal/weather props, and Māori vernacular names on New Zealand stations).
  - **Classic Cuts (`1,500+` species):** Public-domain 1800s botanical cutouts from Fugleramme.
  - **Inky Plates (`205` species):** Hand-illustrated naturalist field plates from Inky-Bird.
  - **HD Photos:** Wildlife photography from iNaturalist and Wikipedia, plus live Frigate NVR feeder snapshots.
- **12×8 Frame Studio & Multi-Frame `Yard`:** Per-room display profiles, independent solar/fixed Night Schedules, E-Ink / TRMNL BYOS rendering (`HTTP 304 Not Modified`), and direct Web UI launchers for bundled **BirdNET-Go** and **go2rtc** services.
- **Multi-OS Containers & Automated Test Gates:** Native **FreeBSD 15** and **Linux** (`amd64` + `arm64`) containers via `ghcr.io/daemonless/perchframe`, backed by Go `-race` tests, Vitest unit tests, and live headless Chromium E2E checks in CI.

---

## Next — `v0.2.0`

- **Audubon & Public-Domain Art Packs:** Pre-optimized WebP packs for John James Audubon's *Birds of America* (435 CC0 Havell plates) and additional 18th/19th-century public-domain collections.
- **1-Click Full-Pack Offline Download:** Optional per-pack **"Download Full Pack"** button in `Yard -> Settings` for completely offline cabins and air-gapped networks (alongside existing life-list pre-caching).
- **Achievements & Backyard Badges v2:** Long-term seasonal and life-list milestones (`100 / 250 Life List`, multi-week streaks, migration waves, woodpecker & owl clubs) with custom illustrated patch artwork.
- **Expanded Smart-Home & Display Integrations:** Additional declarative `widget.json` presets and deeper Home Assistant / ESPHome display recipes.

---

## Where Contributions Help Most

- **Tested Retail Frame & Tablet Reports:** Flashed a Frameo model, refurb tablet, or E-Ink panel that is not in the [Hardware Guide](hardware-guide.md) matrix yet? Open a PR or issue with the brand, retail SKU, Android version, chipset, and how you enabled ADB.
- **Regional Bird Batches in [PaperBIRB](https://github.com/ahze/PaperBIRB):** PaperBIRB includes a deterministic SVG generator (`scripts/build.py`), strict validator (`scripts/validate.py`), and preview gallery (recently expanded by the community with 68 New Zealand species and 8 native flora props). Regional batches for Australia, South & Central America, Asia, and Africa are very welcome.
- **Custom Art Packs (`pack.json`) & Widgets (`widget.json`):** Share community art packs or custom Frame Studio widgets built against the open [Custom Art Packs](custom-art-packs.md) spec.
