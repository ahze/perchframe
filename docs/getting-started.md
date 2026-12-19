# Get Started

Go from zero to a live PerchFrame display on your counter, wall TV, or e-ink panel in a couple of minutes. No config files or environment variables are required — everything is configured in the Web UI.

## 1. Start PerchFrame

If you use [Fjord](https://github.com/daemonless/fjord), install **PerchFrame** in one click from the App Store (with optional switches to bundle **BirdNET-Go** and **go2rtc** alongside it). Or run the multi-OS container (`FreeBSD` + `Linux`, `amd64` & `arm64`) or single static binary anywhere:

=== "Podman / Docker"

    ```sh
    podman run -d \
      --name perchframe \
      --restart always \
      -p 8082:8082 \
      -v perchframe-data:/data \
      ghcr.io/daemonless/perchframe:latest
    ```

=== "Compose"

    ```yaml
    services:
      perchframe:
        image: ghcr.io/daemonless/perchframe:latest
        container_name: perchframe
        restart: always
        ports:
          - "8082:8082"
        volumes:
          - perchframe-data:/data

    volumes:
      perchframe-data:
    ```

=== "AppJail (FreeBSD)"

    ```sh
    appjail oci run -Pd \
      -o virtualnet=":<random> default" \
      -o nat \
      -o expose="8082:8082" \
      -o volume="perchframe-data:/data" \
      ghcr.io/daemonless/perchframe:latest \
      perchframe
    ```

=== "Static Binary"

    Download `perchframed` for Linux or FreeBSD (`amd64` / `arm64`) from [GitHub Releases](https://github.com/ahze/perchframe/releases):

    ```sh
    chmod +x perchframed
    ./perchframed
    ```

> **Tip:** Swap `-p 8082:8082` for `--network host` if you want multicast `_perchframe._tcp` mDNS auto-discovery on your LAN, or keep `-p 8082:8082` and click **`+ Use This Server`** in `https://<your-host>:8082/flash/` when flashing an Android frame. If you bind-mount a host directory instead of a named volume, make it writable by UID `1000` (`chown -R 1000:1000 ./perchframe-data`).

??? note "Run the static binary as a background service (`systemd` / FreeBSD `rc.d`)"

    **Linux (`systemd`)** — create `/etc/systemd/system/perchframe.service`:

    ```ini
    [Unit]
    Description=PerchFrame Backyard Bird Display
    After=network-online.target
    Wants=network-online.target

    [Service]
    User=perchframe
    Group=perchframe
    WorkingDirectory=/var/lib/perchframe
    Environment=PERCHFRAME_DATA_DIR=/var/lib/perchframe
    ExecStart=/usr/local/bin/perchframed
    Restart=on-failure

    [Install]
    WantedBy=multi-user.target
    ```

    ```sh
    sudo useradd -r -s /usr/sbin/nologin -d /var/lib/perchframe perchframe || true
    sudo install -d -o perchframe -g perchframe -m 0750 /var/lib/perchframe
    sudo systemctl daemon-reload && sudo systemctl enable --now perchframe
    ```

    **FreeBSD (`rc.d` / Jail)** — install `deploy/freebsd/perchframe.rc`:

    ```sh
    sudo install -m 0755 perchframed /usr/local/bin/perchframed
    sudo install -m 0755 deploy/freebsd/perchframe.rc /usr/local/etc/rc.d/perchframe
    sudo pw useradd birdnet -d /nonexistent -s /usr/sbin/nologin 2>/dev/null || true
    sudo sysrc perchframe_enable="YES"
    sudo service perchframe start
    ```

??? note "Running behind a reverse proxy (Caddy / Nginx)"

    Preserve the `Host` header, pass `X-Forwarded-Proto: https`, and keep response buffering off so `/api/events` (SSE) streams smoothly.

    **Caddy:**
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

## 2. Walk Through the Setup Wizard

Open **`http://<your-host>:8082`** in any browser. On a fresh install, the 4-step **Setup Wizard** opens automatically:

1. **Bird Source:** Pick a source and click **Test Connection** (you can switch anytime in **Yard → Settings**):

    | Source | What to Enter | Best For |
    | :--- | :--- | :--- |
    | **BirdNET-Go** *(recommended)* | `http://192.168.1.10:8080` | Real-time backyard audio, call playback, Verify/Dismiss, and auto weather/sunset from GPS. |
    | **BirdNET-Pi** | `birdnetpi.local` or IP | Existing Raspberry Pi BirdNET-Pi stations (polls detections every 25s). |
    | **BirdWeather** | Station ID (e.g. `18711`) | Following your BirdWeather PUC or any public station around the world. |
    | **Demo Yard** | Click **Demo Yard** | Exploring PerchFrame right away with zero microphones or hardware. |

2. **Look & Art:** Set your **Yard Title**, preview the **6 color themes**, and pick any mix of **PaperBIRB**, **Classic Cuts**, **Inky Plates**, and **HD Photos**.
3. **Frame & Night:** Choose speaker/arrival chime defaults and optional overnight quiet hours (solar `Sunset–Sunrise` or fixed hours).
4. **Ready:** Optionally set a Caretaker passcode for shared Wi-Fi and click **Start Watching →**.

<figure class="doc-shot">
  <img src="screenshots/gallery.png" alt="PerchFrame Gallery view" />
  <figcaption>Live Gallery view with PaperBIRB art, backyard weather, sunrise/sunset, and call playback.</figcaption>
</figure>

---

## 3. Pair Your Screens

One PerchFrame server can drive as many displays as you want, each with its own independent Reel, artwork, theme, scale, and night schedule:

- **Android Photo Frames & Tablets:** Plug an Android 10+ Frameo frame or tablet into USB and flash the `97 KB` **PerchFrame Kiosk APK** straight from Chrome, Edge, or Brave at [**perchframe.org/flash/**](flash/) (or locally at `https://<your-host>:8082/flash/`). See [Android Photo Frames & Tablets](displays/android-frames.md) and the [Hardware Guide](hardware-guide.md).
- **TVs & Wall Monitors:** Add a **Live Display** in **Yard → Frames → + Add Frame**, open `http://<your-host>:8082/?frame=living-room-tv`, and turn on **TV Art Mode**. See [TVs & Wall Monitors](displays/tv-and-monitors.md).
- **E-Ink & TRMNL Panels:** Add an **E-Ink & Snapshot** frame in **Yard → Frames** for native TRMNL BYOS, a 1-click Raspberry Pi Inky installer, ESPHome, or `/api/render.png` & `/api/render.bmp` URLs. See [E-Ink & TRMNL Panels](displays/eink-and-trmnl.md).

---

## 4. Customize in Yard & Frame Studio

Open the **Yard** tab from your phone or laptop anytime:

- **Today & Badges:** Hourly Dawn Chorus, live microphone status, 1-tap Share Postcards, and remote Brightness, Volume, and Wake/Night controls for paired frames.
- **Frames:** Tune per-room themes, artwork order, UI scale, **Guest-Safe Display Lock**, and solar or fixed Night Schedules.
- **Frame Studio (`Studio`):** Design multi-slide `12×8` reels and pin different art packs per slide — see [Frame Studio & Reels](guides/frame-studio.md) and [Themes, Art & Yard Photos](guides/themes-and-artwork.md).
- **Settings:** Connect **Frigate NVR** feeder cameras, webhook ingest, **Life-Bird / Uncommon** alerts (`ntfy`, Discord, Home Assistant), and 1-click JSON backups — see [Sources, Frigate & Alerts](integrations.md) and [Security & Guest Lock](security.md).

<figure class="doc-shot">
  <img src="screenshots/studio.png" alt="PerchFrame 12x8 Frame Builder Studio" />
  <figcaption>12×8 Frame Builder Studio with multi-slide reel rail, WYSIWYG grid canvas, and per-slide Format Inspector.</figcaption>
</figure>

---

## Server Options { #cli-flags-environment-reference }

All bird sources, art packs, frames, Frigate cameras, alerts, and passcodes are configured in the **Web UI** and persisted inside `/data`. You only ever need these basic runtime options if you want to change the port, data path, or container timezone:

| Environment Variable | CLI Flag | Default | Purpose |
| :--- | :--- | :--- | :--- |
| `PERCHFRAME_LISTEN` | `-listen` | `:8082` | HTTP listen address and port |
| `PERCHFRAME_DATA_DIR` | `-data-dir` | `/data` (or `./data`) | Persistent directory for settings, frames, and cached art |
| `TZ` | — | System timezone | Default server timezone |

??? note "Optional headless & Compose overrides"

    For unattended Compose stacks or scripted deployments, you can pre-seed these optional variables (all remain editable in **Yard → Settings**):

    | Environment Variable | CLI Flag | Purpose |
    | :--- | :--- | :--- |
    | `PERCHFRAME_BIRDNET_URL` | `-birdnet-url` | Pre-seed BirdNET-Go URL, `birdnetpi://...`, or `birdweather://<id\|demo>` (skips the first-run Setup Wizard when reachable) |
    | `PERCHFRAME_GO2RTC_URL` | `-go2rtc-url` | Optional standalone `go2rtc` URL for live microphone stream status |
    | `BIRDNET_HOST_PORT` / `GO2RTC_HOST_PORT` | — | Published host port for the **Open BirdNET-Go ↗** and **Open go2rtc ↗** browser launchers when remapped in Compose |
    | `PERCHFRAME_ADMIN_PIN` | `-edit-pin` | Pre-seed an optional Caretaker passcode |

    Optional environment overrides for Frigate NVR, `/api/ingest` tokens, and alert webhooks are covered in [Sources, Frigate & Alerts](integrations.md).
