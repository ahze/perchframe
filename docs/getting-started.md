# Start-to-Finish Setup & Deployment Guide

This guide takes you from zero to a live PerchFrame display on your kitchen counter, wall TV, or e-ink panel in under 10 minutes.

## Step 1: Choose Your Bird Source

PerchFrame works with any of the following primary sources (and you can switch anytime in the web UI under **Yard → Settings → Change Source (Setup)**):

| Source | Best For | What to Enter in Setup | Notes |
| :--- | :--- | :--- | :--- |
| **BirdNET-Go** *(recommended)* | Real-time backyard audio with live SSE updates, call playback & Verify/Dismiss | Your BirdNET-Go address (e.g. `http://192.168.1.10:8080` or `birdnet.lan:8080`) | Set latitude, longitude, and timezone in BirdNET-Go so PerchFrame auto-configures Backyard Weather and `Sunset–Sunrise` quiet hours. |
| **BirdNET-Pi** | Existing Raspberry Pi BirdNET-Pi stations | Hostname/IP (`birdnetpi.local` or `192.168.1.20`), `birdnetpi://...`, or `birdnetpi+https://...` | Polls detections every 25s (no recorded audio clips or GPS coordinates — use `Custom` fixed night hours instead of `Sunset–Sunrise`). |
| **BirdWeather** | Following a BirdWeather PUC or public community station | Numeric Station ID (e.g. `12345`) or `birdweather://12345` | Pulls the latest 60 station detections (no audio playback; weather defaults to Ithaca, NY). |
| **Demo Yard** | Exploring PerchFrame immediately with zero hardware | Click **Demo Yard** (`birdweather://demo`) | Built-in simulated backyard visitors, hourly dawn chorus, and weather. |

> You can also layer **Frigate NVR** (`label=bird` feeder camera snapshots) and **Generic HTTP Ingest** (`POST /api/ingest`) on top of any source — see [Integrations & Sources](integrations.md).

---

## Step 2: Deploy PerchFrame

Multi-OS container images (**Linux** and **FreeBSD**) are published through [Daemonless](https://daemonless.io), alongside single static binaries on [GitHub Releases](https://github.com/ahze/perchframe/releases).

### Option A: Docker / Podman (Linux & FreeBSD)

On Linux hosts, `--network host` is recommended so PerchFrame can advertise `_perchframe._tcp` mDNS on your LAN for zero-touch Android Kiosk discovery (and reach a local BirdNET-Go on `127.0.0.1:8080`):

```sh
podman run -d \
  --name perchframe \
  --restart unless-stopped \
  --network host \
  -v perchframe-data:/data \
  -e TZ=America/New_York \
  ghcr.io/daemonless/perchframe:latest
```

On macOS, Windows, or isolated bridge networks (or FreeBSD Podman jails without host networking), publish port `8082` instead and use your BirdNET-Go server's LAN IP (`http://192.168.1.10:8080`, not `127.0.0.1`):

```sh
podman run -d \
  --name perchframe \
  --restart unless-stopped \
  -p 8082:8082 \
  -v perchframe-data:/data \
  -e TZ=America/New_York \
  ghcr.io/daemonless/perchframe:latest
```

### Option B: Docker Compose (`compose.yaml`)

```yaml
services:
  perchframe:
    image: ghcr.io/daemonless/perchframe:latest
    container_name: perchframe
    restart: unless-stopped
    # Recommended on Linux for mDNS (_perchframe._tcp) Android auto-discovery.
    # On macOS / Windows, remove network_mode: host and uncomment ports below.
    network_mode: host
    # ports:
    #   - "8082:8082"
    environment:
      - TZ=America/New_York
      - PERCHFRAME_TITLE=Backyard Birds
      # Optional: omit PERCHFRAME_BIRDNET_URL to pick your source interactively in the web Setup Wizard
      # - PERCHFRAME_BIRDNET_URL=http://192.168.1.10:8080
    volumes:
      - perchframe-data:/data
    healthcheck:
      test: ["CMD-SHELL", "wget -qO- http://127.0.0.1:8082/healthz || fetch -qo - http://127.0.0.1:8082/healthz || exit 1"]
      interval: 30s
      timeout: 5s
      retries: 3

volumes:
  perchframe-data:
```

> **Host Bind Mount Note:** The container runs unprivileged as UID/GID `1000:1000`. Named volumes (`perchframe-data:/data`) work automatically; if you bind-mount a host folder (`./perchframe-data:/data`), create it writable by UID `1000` first (`mkdir -p ./perchframe-data && sudo chown -R 1000:1000 ./perchframe-data`).

### Option C: Prebuilt Binary + `systemd` (Linux / Raspberry Pi)

Download `perchframed-linux-arm64` (Raspberry Pi 4/5) or `perchframed-linux-amd64` from [GitHub Releases](https://github.com/ahze/perchframe/releases):

```sh
sudo install -m 0755 perchframed-linux-arm64 /usr/local/bin/perchframed
sudo useradd -r -s /usr/sbin/nologin -d /var/lib/perchframe perchframe || true
sudo install -d -o perchframe -g perchframe -m 0750 /var/lib/perchframe
```

Create `/etc/systemd/system/perchframe.service`:

```ini
[Unit]
Description=PerchFrame Backyard Bird Display
After=network-online.target
Wants=network-online.target

[Service]
User=perchframe
Group=perchframe
WorkingDirectory=/var/lib/perchframe
Environment=PERCHFRAME_LISTEN=:8082
Environment=PERCHFRAME_DATA_DIR=/var/lib/perchframe
ExecStart=/usr/local/bin/perchframed
Restart=on-failure
RestartSec=3

[Install]
WantedBy=multi-user.target
```

Enable and start:

```sh
sudo systemctl daemon-reload
sudo systemctl enable --now perchframe
```

### Option D: FreeBSD Native (`rc.d` / Jail)

Install the FreeBSD static binary (`perchframed-freebsd-amd64` or `arm64`) and the bundled `rc.d` service script (`deploy/freebsd/perchframe.rc`):

```sh
sudo install -m 0755 perchframed /usr/local/bin/perchframed
sudo install -m 0755 deploy/freebsd/perchframe.rc /usr/local/etc/rc.d/perchframe
sudo pw useradd birdnet -d /nonexistent -s /usr/sbin/nologin 2>/dev/null || true
sudo sysrc perchframe_enable="YES"
# Optional: leave perchframe_birdnet_url unset to configure via the Web UI Setup Wizard,
# or pin it in /etc/rc.conf:
# sudo sysrc perchframe_birdnet_url="http://127.0.0.1:8080"
sudo service perchframe start
```

Data and cached bird plates are stored in `/var/db/perchframe` (`perchframe_data_dir`).

### Option E: Build From Source

Requires Go 1.24+ and Node.js 22+:

```sh
git clone https://github.com/ahze/perchframe.git
cd perchframe
make build
./perchframed
```

Verify the server is healthy:

```sh
curl http://127.0.0.1:8082/healthz
# {"status":"ok","version":"v0.1.0"}
```

### Optional: Reverse Proxy (Caddy / Nginx / HTTPS)

If you expose PerchFrame behind a reverse proxy, keep three behaviors intact:
1. **Preserve the `Host` header:** PerchFrame enforces same-origin write checks (`Origin` vs `Host`) on `POST`/`DELETE` requests.
2. **Pass `X-Forwarded-Proto: https`:** Ensures TRMNL BYOS (`/api/setup`, `/api/display`) and Raspberry Pi `setup.sh` generate `https://` image pull URLs.
3. **Do not buffer `/api/events` (SSE):** PerchFrame sets `X-Accel-Buffering: no` automatically; keep proxy read timeouts above `60s` (SSE sends keepalive pings every `25s`).

**Caddy (`Caddyfile`):**
```caddyfile
birds.example.com {
    reverse_proxy 127.0.0.1:8082
}
```

**Nginx:**
```nginx
location / {
    proxy_pass http://127.0.0.1:8082;
    proxy_http_version 1.1;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    proxy_set_header X-Forwarded-Proto $scheme;
    proxy_buffering off;
    proxy_read_timeout 3600s;
}
```

---

## Step 3: Complete First-Run Setup

Open `http://<your-server-ip>:8082/` in a browser on your computer or phone. On a fresh install, the **PerchFrame Setup Wizard** opens automatically:

> **Note:** If you passed `PERCHFRAME_BIRDNET_URL` via environment variable and the source is already online, PerchFrame skips straight into the live display so headless deployments work unattended. You can open the wizard anytime under **Yard → Settings → Run Setup Wizard**.

1. **Bird Source:** Pick **BirdNET-Go**, **BirdNET-Pi**, **BirdWeather**, or **Demo Yard**, enter your address or station ID, and click **Test Connection**.
2. **Look & Art:** Set your **Yard Title**, pick one of the **6 color themes** (**Clean Light**, **Museum Paper**, **Botanical Sage**, **Forest Dark**, **Midnight Slate**, **Warm Dusk** — previewed live as you click), and select any combination of **Artwork Styles** (**PaperBIRB**, **Classic Cuts**, **Inky Plates**, **HD Photos** — click **See examples ↗** to compare full-size specimens across all four styles in a new tab).
3. **Frame & Night:** Configure **Speaker & Arrival Chime** (`Has Audio` / `No Audio`, `Mute` / `Chime`), **Non-Bird Detections** (`Hide` / `Badge` / `Show`), and your **Night Schedule** (`Off` by default so new frames stay awake out of the box, or `Scheduled` with independent **Sunset/Sunrise** offsets or **Fixed time** hours and optional earliest/latest `not before` / `not after` limits — identical to **Yard → Frames**).
4. **Ready:** Copy your display URL, optionally set a suggested **Admin Passcode** (`4+` characters to protect `Yard` settings and remote frame controls on shared Wi-Fi while keeping wall frames and Today/Badges open, or leave blank for LAN-open), and click **Start Watching →** (even if you finish setup late at night, PerchFrame wakes the display for a 5-minute preview before dimming to the Night Clock).

<figure class="doc-shot">
  <img src="/screenshots/gallery.png" alt="PerchFrame Gallery view" />
  <figcaption>Live Gallery view with field plate art, backyard weather, sunrise/sunset, and call playback.</figcaption>
</figure>

---

## Step 4: Pair Your Displays

PerchFrame drives as many rooms and screens as you want from one server — each with its own Reel, artwork, theme, UI scale, and Night Schedule (or linked to **Default Frame** via **Follow Default**):

- **$30 Android Photo Frames (Onn / Frameo / Tablets):** Plug the frame into USB and flash our `94 KB` MIT-licensed **PerchFrame Kiosk APK** right from Chrome, Edge, or Brave at [**perchframe.org/flash/**](/flash/) (no `adb` install needed). It disables stock Frameo, discovers PerchFrame automatically over Wi-Fi via mDNS (`_perchframe._tcp.`), registers itself in **Yard → Frames**, and unlocks native hardware brightness, volume, and Screen Off/On controls. See the [Android Photo Frames Guide](displays/android-frames.md).
- **Living Room TVs & Wall Monitors:** Create a profile in **Yard → Frames → + Add Frame → Live Screen**, open `http://<server>:8082/?frame=living-room-tv`, and enable **TV Art Mode (Framed Mat)** + **Non-Touch Kiosk (Hide Dock)**. See [TVs & Wall Monitors](displays/tv-and-monitors.md).
- **E-Ink & TRMNL Panels:** Create an **E-Ink & Snapshot** frame in **Yard → Frames → + Add Frame** to get native TRMNL BYOS (`/api/setup` & `/api/display`), a 1-click Raspberry Pi Inky installer (`/api/frames/<id>/setup.sh`), or direct `/api/render.png` and `/api/render.bmp` pull URLs. See [E-Ink & TRMNL Panels](displays/eink-and-trmnl.md).

---

## Step 5: Customize Reels in Keynote Studio & Manage Your Yard

Open the **Yard** tab from your phone or desktop to manage displays, design multi-slide reels, and configure integrations:

<figure class="doc-shot">
  <img src="/screenshots/yard.png" alt="PerchFrame Yard Command Center" />
  <figcaption>The Yard Command Center shows live microphones, dawn chorus activity, weather, and quick frame controls.</figcaption>
</figure>

- **Yard → Today:** View your hourly Dawn Chorus, today's species count, live microphone status, and **Quick Frame Control** (remote view switching, Wake/Night, and Android hardware Brightness & Volume sliders).
- **Yard → Frames:**
  - Edit **Default Frame** (your home's baseline Reel, Theme, and Bird Artwork) or select any room display.
  - Use **Follow Default** on room displays to mirror Default Frame's Reel and Artwork while keeping room-specific **Theme**, **UI Scale** (`85%`–`130%`), **Speaker/Chime**, **Critters**, and **Night Schedule** independent (and switching back to **Custom for This Frame** restores your remembered settings).
  - Configure **Night Schedule** with independent solar or fixed `Dim` and `Wake` rules (plus optional `+ Add earliest / latest time limits`, e.g., `Sunset +1h, not before 7:00 PM` and `Sunrise -30m, not before 9:00 AM`).
  - Enable **Display Lock (Guest Safe)** to hide the **Yard** tab on shared kitchen or living-room screens.
- **Keynote Frame Builder Studio (`Open Studio`):**
  - **Left Slide Rail:** Drag slides to reorder, click **+ Add Slide ▾** to add `12×8` widget presets (**Gallery Hero**, **Field Guide**, **Last 4 Birds**, **Yard Dashboard**, **13.3" Wall Art**, **Blank Grid**) or full-screen live views (**Shadowbox Tree**, **Live Journal**, **Species Guide**), skip/duplicate slides, switch **Playback** (`In Order` | `Random`), or load **Starter Reels…**.
  - **Center WYSIWYG Canvas:** Drag and resize widgets with 8 handles, drop new widgets from **+ Widget ▾** (including drop-in declarative `widget.json` plugins installed by URL or placed in `<DATA_DIR>/widgets/<id>/widget.json`), swap layouts via **Layout ▾**, or test live in **▶ Preview** / **E-Ink** mode.
  - **Right Format Inspector (`Slide` & `Widget` tabs):** Configure per-slide **Hold Duration**, per-slide **Bird Artwork** (`Follow Frame`, a built-in pack, or a custom pack), per-slide **Frequency** (`Once per loop`, `After every slide`, `Every 2 slides`, `Every 3 slides` — out of the box, `#1 Gallery` repeats after every slide with a fresh bird each return), **Framed Mat**, **Top Status Bar** (`Docked` | `Floating`), and widget **Surface** (`Card` | `Glass` | `Clear`).

<figure class="doc-shot">
  <img src="/screenshots/studio.png" alt="PerchFrame Keynote-style 12x8 Frame Builder Studio" />
  <figcaption>Keynote-style 12×8 Frame Builder Studio with multi-slide reel rail, WYSIWYG grid canvas, and per-slide Format Inspector.</figcaption>
</figure>
- **Yard → Settings:** Connect **Frigate NVR**, set an **Ingest Token**, configure **Life-Bird & Uncommon Visitor** notifications (`ntfy`, Discord, Home Assistant), manage **Ignored Species**, or enable an optional **Caretaker Passcode** — see [Integrations](integrations.md) and [Security & Access Control](security.md).

---

## CLI Flags & Environment Reference

Every CLI flag has a matching `PERCHFRAME_*` environment variable (legacy `BIRDFRAME_*` names are also accepted):

| Environment Variable | CLI Flag | Default | Description |
| :--- | :--- | :--- | :--- |
| `PERCHFRAME_LISTEN` | `-listen` | `:8082` | HTTP listen address (`0.0.0.0:8082` or `127.0.0.1:8082`) |
| `PERCHFRAME_BIRDNET_URL` | `-birdnet-url` | `http://127.0.0.1:8080` | BirdNET-Go URL, `birdnetpi://`, `birdnetpi+https://`, or `birdweather://<id\|demo>` |
| `PERCHFRAME_GO2RTC_URL` | `-go2rtc-url` | _(empty)_ | Optional go2rtc URL for live mic status (auto-reads BirdNET-Go sources when empty) |
| `PERCHFRAME_DATA_DIR` | `-data-dir` | `/data` (if present) or `./data` | Persistent directory for settings, frames, cached art, custom packs, and widgets |
| `PERCHFRAME_TITLE` | `-title` | `Backyard Birds` | Default yard title |
| `PERCHFRAME_ADMIN_PIN` | `-edit-pin` | _(empty)_ | Optional Caretaker passcode (`PERCHFRAME_EDIT_PIN` also accepted) |
| `PERCHFRAME_FRIGATE_URL` | `-frigate-url` | _(empty)_ | Optional Frigate NVR base URL for `label=bird` events and snapshot proxying |
| `PERCHFRAME_FRIGATE_CAMERAS` | `-frigate-cameras` | _(empty)_ | Optional comma-separated Frigate camera names |
| `PERCHFRAME_INGEST_TOKEN` | `-ingest-token` | _(empty)_ | Optional Bearer or `X-PerchFrame-Token` secret for `POST /api/ingest` |
| `PERCHFRAME_ALERT_WEBHOOK_URL` | `-alert-webhook-url` | _(empty)_ | Optional `ntfy` (`https://` or `ntfy://`), Discord, or JSON webhook URL |
| `PERCHFRAME_WALLPANEL_URL` | `-wallpanel-url` | _(empty)_ | Optional WallPanel / Fully Kiosk REST URL for Default Frame |
| _(flag only)_ | `-version` | `false` | Print version and exit |
