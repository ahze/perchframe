# E-Ink Displays (TRMNL, Inky, Kindle, ESP32)

PerchFrame includes a pure-Go 12×8 grid compositor and native **TRMNL BYOS** server designed specifically for battery- and wall-powered e-ink panels — with zero headless browser overhead.

## 1. Create an E-Ink Frame in Yard

Open **Yard → Frames → + Add Frame**, select **E-Ink & Snapshot**, enter a **Name** (e.g. *Study Desk* or *Hallway E-Ink*), and click **Create →**.

Your new frame opens directly with **E-Ink Hardware** and **Setup & URL** expanded so any custom or commercial panel works without friction:

- **Custom Resolution / Any Panel** *(default)* — Enter any width and height (`200`–`1600` px, `800×480` out of the box), pick **Color & Dithering** (`1-bit B&W`, `7-Color`, or `Full Color`), and choose **Image Format** (`PNG` or uncompressed `BMP`).
- **One-Click Hardware Presets** — Or pick a preset to pre-fill exact panel specs:
  - **TRMNL 7.5"** (`800×480` · 1-bit Atkinson B&W PNG)
  - **Inky 7.3" Spectra 6** (`800×480` · Full-Color PNG for Pimoroni's Python Spectra 6 driver)
  - **Inky 13.3" Spectra 6** (`1600×1200` · Full-Color PNG for Pimoroni's Python Spectra 6 driver)
  - **Inky 7.3" Legacy 7-Color** (`800×480` · Server-side ACeP 7-color dithered PNG)
  - **ESP32 / Waveshare** (`800×480` · 1-bit uncompressed BMP)
  - **Kindle / Portrait** (`800×1066` · 1-bit PNG)

> **Why Spectra 6 uses `Full Color`:** Pimoroni's `inky` Python driver (`inky.auto`) applies its own calibrated Spectra 6 dithering on the Raspberry Pi, so sending a clean `Full Color` PNG avoids double-dithering artifacts. Raw ESP32, Waveshare, TRMNL, and Legacy 7-Color scripts use PerchFrame's server-side `1-bit B&W` or `7-Color` dithering directly.

New E-Ink frames start with a battery-friendly 3-slide reel (**Field Guide**, **Last 4 Birds**, **Dashboard**) without minute-ticking clocks so quiet wakeups return `304 Not Modified` instead of reflashing the screen. Single-hero slides automatically rotate through today's detected birds across pulls, per-slide **Frequency** repeats are honored, and slide/bird advancement freezes during the frame's **Night Schedule** so panels sleep cleanly overnight.

Open **Studio** anytime to customize widgets or click **E-Ink** in the Studio toolbar to preview the exact server-rendered bitmap.

## 2. Native TRMNL BYOS (`/api/setup` & `/api/display`)

Point your TRMNL device's **Custom Server (BYOS)** URL directly at your PerchFrame host:

```text
http://<perchframe-host>:8082
```

PerchFrame handles `GET /api/setup` and `GET /api/display` automatically:
- Auto-registers the panel by MAC address (`trmnl-<xxxx>`), records **battery voltage, Wi-Fi RSSI, and firmware version**, and advances slides/visitors on each wakeup.
- Uses your frame's **TRMNL Sleep Interval** (`15m` / `30m` / `1h` / `2h`, defaulting to `15m`) and automatically stretches overnight sleep to `1h` (`3600s`) during the frame's **Night Schedule**.
- Note: If a **Caretaker Passcode** is enabled on PerchFrame, create the frame ID in **Yard → Frames** first (or unlock/disable the passcode during initial pairing) before auto-registering an unknown TRMNL MAC.

## 3. Pimoroni Inky Impression (1-Click Raspberry Pi Installer)

Ensure your Raspberry Pi has Pimoroni's `inky` library and Pillow installed (`pip install inky pillow` or Pimoroni's Inky installer), then open **Yard → Frames → `<your-eink-frame>` → Setup & URL** (which opens automatically on newly created E-Ink frames):

- Leave **Pull Schedule** on **Every Pull (Own Timer)** if you already run your own cron/script or want the 1-click installer's default 15-minute schedule, or pick `15m` / `30m` / `1h` / `2h` to bake that cron cadence into `setup.sh`.
- Run the generated 1-line installer on your Raspberry Pi:

```sh
curl -fsSL "http://<perchframe-host>:8082/api/frames/<frame-id>/setup.sh" | sudo bash
```

`setup.sh` installs `/opt/perchframe/update-inky.py` and an `/etc/cron.d` / root `crontab` job that sends `If-None-Match` (`ETag`) headers on every pull so the E-Ink display only flashes when a new bird or slide change actually occurs.

## 4. ESPHome & Direct Snapshot Endpoints (`/api/render.png` & `/api/render.bmp`)

**Setup & URL** also generates a ready-to-paste **ESPHome** `online_image` YAML snippet for ESP32 panels. Any device or script can pull a fresh rendered frame directly:

```text
GET http://<perchframe-host>:8082/api/render.png?frame=<frame-id>
GET http://<perchframe-host>:8082/api/render.bmp?frame=<frame-id>
```

Responses include `Cache-Control: no-cache` and a content `ETag` (plus a 3-second duplicate-pull buffer so browser preloads or double-fetches never skip a slide).

| Parameter | Default | Description |
| :--- | :--- | :--- |
| `frame` | `default` | Frame profile ID (uses that frame's Reel, resolution, dithering, artwork, and theme) |
| `slide` | _(auto-advance)_ | Optional 0-based slide index (`0`, `1`, `2`, ...) to pin a specific slide instead of advancing on each pull |
| `hero` | _(auto-rotate)_ | Optional 0-based visitor offset when `slide` is pinned on a single-hero layout |
| `w` / `h` | _(from frame, `800`×`480`)_ | Output dimensions in pixels (`200`–`1600`) |
| `theme` | _(from frame)_ | `paper`, `light`, `sage` (crisp dark ink on white/paper) or `dark`, `slate`, `dusk` (inverted) |
| `style` | _(from slide/frame)_ | Optional artwork override (`paperbirb`, `illustrated`, `photo`, or `pack:<id>`) |
| `dither` | _(from frame)_ | `none` (full color), `1bit` (Atkinson B&W), or `7color` (ACeP 7-color) |
| `critters` | _(from frame)_ | Non-bird detection filter (`hide`, `badge`, or `show`) |
| `format` | `png` (or `bmp` on `.bmp`) | `png` or uncompressed `bmp` (`1-bit` packed BMP when `dither=1bit`, `24-bit` RGB otherwise) |
