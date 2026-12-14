# Start-to-Finish Setup Guide

This guide takes you from zero to a live PerchFrame display on your kitchen counter, wall TV, or e-ink panel in about 10 minutes.

## Step 1: Choose Your Bird Source

PerchFrame works with any of the following sources (and you can switch anytime in the Yard UI):

| Source | Best For | What You Need |
| :--- | :--- | :--- |
| **BirdNET-Go** *(recommended)* | Real-time backyard audio with live SSE updates | URL of your BirdNET-Go server (e.g. `http://192.168.1.10:8080`) |
| **BirdNET-Pi** | Existing Raspberry Pi BirdNET-Pi installs | `birdnetpi://192.168.1.20` |
| **BirdWeather** | Trying a nearby station without your own mic | `birdweather://<station-id>` |
| **Demo Yard** | Testing PerchFrame with zero hardware | Built-in (`birdweather://demo`) |

> You can also layer **Frigate NVR** (`label=bird` camera snapshots) and **Generic HTTP Ingest** on top of any primary source — see [Integrations & Sources](integrations.md).

---

## Step 2: Run PerchFrame

Multi-OS container images (**Linux** and **FreeBSD**) are published through [Daemonless](https://daemonless.io).

### Option A: Podman / Docker (Linux & FreeBSD)

```sh
podman run -d \
  --name perchframe \
  --restart unless-stopped \
  -p 8082:8082 \
  -v perchframe-data:/data \
  -e TZ=America/New_York \
  -e PERCHFRAME_BIRDNET_URL=http://192.168.1.10:8080 \
  ghcr.io/daemonless/perchframe:latest
```

### Option B: Compose (`compose.yaml`)

```yaml
services:
  perchframe:
    image: ghcr.io/daemonless/perchframe:latest
    restart: unless-stopped
    ports:
      - "8082:8082"
    environment:
      - TZ=America/New_York
      - PERCHFRAME_TITLE=Backyard Birds
      - PERCHFRAME_BIRDNET_URL=http://192.168.1.10:8080
    volumes:
      - ./perchframe-data:/data
```

### Option C: Build From Source (Single Binary)

Requires Go 1.24+ and Node 22+:

```sh
git clone https://github.com/ahze/perchframe.git
cd perchframe
make build
PERCHFRAME_DATA_DIR=./data ./perchframed
```

Verify the server is healthy:

```sh
curl http://localhost:8082/healthz
# {"status":"ok","version":"1.0.0"}
```

---

## Step 3: Complete First-Run Setup

Open `http://<your-server-ip>:8082/` in a browser on your computer or phone.

1. **Bird Source:** Pick **BirdNET-Go**, **BirdNET-Pi**, **BirdWeather**, or **Demo Yard**, enter your URL, and click **Test Connection**.
2. **Look & Art:** Choose your preferred theme (Dark Charcoal or Warm Parchment) and artwork pack order (**PaperBIRB**, **Classic Cuts**, **Inky Plates**, **HD Photos**).
3. **Frame & Night:** Set **Sunset–Sunrise** quiet hours (automatically calculated from your BirdNET-Go location) and optional arrival chime.

Once saved, PerchFrame opens directly into the live **Gallery** view:

<figure class="doc-shot">
  <img src="/screenshots/gallery.png" alt="PerchFrame Gallery view" />
  <figcaption>Live Gallery view with field plate art, backyard weather, sunrise/sunset, and call playback.</figcaption>
</figure>

---

## Step 4: Pair Your Displays

PerchFrame supports multiple independent displays from a single server — each with its own art pack, theme, UI scale, and quiet hours.

- **$30 Android Photo Frames (Onn / Frameo / Tablets):** Install our `21 KB` MIT-licensed **PerchFrame Kiosk APK**. It discovers PerchFrame automatically over Wi-Fi via mDNS (`_perchframe._tcp.`), registers itself by device ID, and unlocks real hardware brightness, volume, and Screen Off/On controls. Follow the [Android Photo Frames Guide](displays/android-frames.md).
- **Living Room TVs & Wall Monitors:** Open `http://<server>:8082/?frame=tv`, enable **Non-Touch Kiosk (Hide Dock)**, and set UI Scale to `130%`. See [TVs & Wall Monitors](displays/tv-and-monitors.md).
- **E-Ink & TRMNL Panels:** Point your e-ink device at `/api/snapshot.png` for a zero-JS high-contrast plate render. See [E-Ink & TRMNL Panels](displays/eink-and-trmnl.md).

---

## Step 5: Manage Your Yard & Frames

Open the **Yard** tab from your phone or desktop to manage every connected display, inspect your hourly dawn chorus, and configure integrations:

<figure class="doc-shot">
  <img src="/screenshots/yard.png" alt="PerchFrame Yard Command Center" />
  <figcaption>The Yard Command Center shows live microphones, dawn chorus activity, weather, and quick frame controls.</figcaption>
</figure>

From **Yard → Frames**, you can:
- Rename frames and lock guest frames (**Hide Yard Tab**) so family members can browse birds without changing settings.
- Adjust **Screen Brightness**, **Speaker Volume**, **UI Scale** (`85%`–`130%`), and **Sunset–Sunrise `±` hour offsets**.
- Mix and auto-rotate art packs, or toggle **Natural** and **Fun** props on PaperBIRB.

From **Yard → Integrations**, you can:
- Connect **Frigate NVR** for backyard camera bird snapshots.
- Turn on **Life-Bird & Uncommon Visitor** notifications to **ntfy**, **Discord**, or any webhook.
- Set an optional **Admin Passcode (PIN)** — see [Security & Access Control](security.md).
