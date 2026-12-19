# Get Started

From zero to live backyard birds on your kitchen counter, wall TV, or e-ink panel — with no cloud accounts, no config files, and no environment variables required.

<div class="pf-steps-3">
  <div class="pf-step-card">
    <span class="pf-step-num">1</span>
    <h3>The Ears · Bird Source</h3>
    <p>Identify birds outside with <strong><a href="https://github.com/tphakala/birdnet-go">BirdNET-Go</a></strong> (any outdoor RTSP camera mic or USB mic), connect an existing <strong>BirdNET-Pi</strong> or <strong>BirdWeather PUC</strong>, or start today with <strong>zero hardware</strong> via <strong>Demo Yard</strong> or a public <a href="https://app.birdweather.com">BirdWeather</a> station.</p>
  </div>
  <div class="pf-step-card">
    <span class="pf-step-num">2</span>
    <h3>The Brain · PerchFrame</h3>
    <p>Run one lightweight container or single static binary (~30 MB RAM, no external database) on a Raspberry Pi, mini-PC, NAS, or home server on <strong>Linux</strong> or <strong>FreeBSD</strong>.</p>
  </div>
  <div class="pf-step-card">
    <span class="pf-step-num">3</span>
    <h3>The Frame · Any Screen</h3>
    <p>Open in any browser right away, USB-flash a ~$59 Android 10+ Frameo picture frame in 10 seconds with the <strong><a href="flash/">Web Flasher</a></strong>, or pair a TV or battery e-ink panel.</p>
  </div>
</div>

---

## Step 1: Start the Server

Pick **Docker / Podman** or **Compose** if you want to try **Demo Yard** / **BirdWeather** today or already run a bird station. Pick **With BirdNET-Go** if you are setting up a new backyard microphone or outdoor camera stream on one machine.

=== "Docker / Podman"

    Works identically with `docker` or `podman` on **Linux** and **FreeBSD** (`amd64` & `arm64`):

    ```sh
    docker run -d \
      --name perchframe \
      --restart always \
      -p 8082:8082 \
      -v perchframe-data:/data \
      ghcr.io/daemonless/perchframe:latest
    ```

=== "Compose"

    Save as `compose.yaml` and run `docker compose up -d` (or `podman compose up -d`):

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

=== "With BirdNET-Go"

    Brings up **PerchFrame** (`:8082`) and **BirdNET-Go** (`:8080`) together on one network so you can analyze audio from an outdoor RTSP security camera or USB microphone:

    ```yaml
    services:
      perchframe:
        image: ghcr.io/daemonless/perchframe:latest
        container_name: perchframe
        restart: always
        depends_on:
          - birdnet-go
        ports:
          - "8082:8082"
        volumes:
          - perchframe-data:/data

      birdnet-go:
        # Linux (amd64 / arm64):
        image: ghcr.io/tphakala/birdnet-go:nightly
        # FreeBSD (amd64): swap to ghcr.io/daemonless/birdnet-go:latest
        container_name: birdnet-go
        restart: always
        ports:
          - "8080:8080"
        volumes:
          - birdnet-config:/config
          - birdnet-data:/data
        # Uncomment if plugging a USB microphone directly into this host:
        # devices:
        #   - /dev/snd:/dev/snd

    volumes:
      perchframe-data:
      birdnet-config:
      birdnet-data:
    ```

    **60-second BirdNET-Go setup after `docker compose up -d`:**

    1. Open **`http://<your-host>:8080`** → **Settings**:
        - **Audio Source:** Paste your outdoor camera's **`rtsp://`** stream URL (most PoE/Wi-Fi cameras like Reolink, UniFi, Amcrest, and Tapo include a built-in mic; for Google Nest or WebRTC cameras, bridge them with [go2rtc](https://github.com/AlexxIT/go2rtc)), or select your USB sound card.
        - **Location:** Enter your **Latitude, Longitude, and Timezone** so BirdNET-Go filters species to your region — PerchFrame reads these automatically for **Backyard Weather** and **Sunset–Sunrise** quiet hours.
    2. Continue to **Step 2** below and enter **`http://birdnet-go:8080`** as your BirdNET-Go address.

=== "AppJail"

    Run natively in a FreeBSD VNET OCI jail (pair with `ghcr.io/daemonless/birdnet-go:latest` if running BirdNET-Go locally on FreeBSD):

    ```sh
    appjail oci run -Pd \
      -o virtualnet=":<random> default" \
      -o nat \
      -o expose="8082:8082" \
      -o volume="perchframe-data:/data" \
      ghcr.io/daemonless/perchframe:latest \
      perchframe
    ```

=== "Binary"

    Download `perchframed` for Linux or FreeBSD (`amd64` / `arm64`) from [GitHub Releases](https://github.com/ahze/perchframe/releases) and run it directly:

    ```sh
    chmod +x perchframed
    ./perchframed
    ```

> **LAN Discovery & Bind-Mount Note:** Swap `-p 8082:8082` for `--network host` if you want multicast `_perchframe._tcp` mDNS auto-discovery on your LAN, or keep `-p 8082:8082` and click **`+ Use This Server`** inside `https://<your-host>:8082/flash/` when flashing an Android frame. Named volumes (`perchframe-data:/data`) work automatically; if you bind-mount a host folder (`./perchframe-data:/data`), make it writable by UID `1000` (`mkdir -p ./perchframe-data && sudo chown -R 1000:1000 ./perchframe-data`).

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

    Preserve the `Host` header, pass `X-Forwarded-Proto: https`, and keep response buffering off so `/api/events` (SSE) streams without delay.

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

## Step 2: Complete the 60-Second Setup Wizard

Open **`http://<your-host>:8082`** in any browser on your computer or phone. On a fresh install, the 4-step **Setup Wizard** opens automatically:

1. **Bird Source:** Choose how PerchFrame gets bird detections and click **Test Connection** *(you can switch sources anytime under **Yard → Settings**)*:

    | Source | What to Enter | When to Pick It |
    | :--- | :--- | :--- |
    | **BirdNET-Go** *(recommended)* | `http://birdnet-go:8080` *(With BirdNET-Go)* or `http://192.168.1.10:8080` | Your own backyard camera mic or USB mic — live SSE arrivals, recorded call playback, Verify/Dismiss, and GPS weather. |
    | **BirdNET-Pi** | `birdnetpi.local` or IP address | Existing Raspberry Pi [BirdNET-Pi](https://github.com/Nachtzuster/BirdNET-Pi) station (polls detections every 25s). |
    | **BirdWeather** | Numeric Station ID (e.g. `18711`) | Your own BirdWeather PUC or any public station from the [BirdWeather Map](https://app.birdweather.com) (includes local station weather). |
    | **Demo Yard** | Click **Demo Yard** | Try PerchFrame immediately with simulated backyard visitors, calls, and weather — zero hardware needed. |

2. **Look & Art:** Name your yard, preview the **6 color themes** live, and enable any combination of **PaperBIRB**, **Classic Cuts**, **Inky Plates**, and **HD Photos**.
3. **Frame & Night:** Choose arrival chime defaults and optional overnight quiet hours (**Sunset–Sunrise** or fixed hours).
4. **Ready:** Optionally set a Caretaker passcode for shared Wi-Fi and click **Start Watching →**.

<figure class="doc-shot">
  <img src="screenshots/gallery.png" alt="PerchFrame Gallery view" />
  <figcaption>Once you click Start Watching, your browser opens directly into the live ambient reel.</figcaption>
</figure>

---

## Step 3: Put It on a Dedicated Screen

One PerchFrame server can drive as many screens across your home (or family) as you want — each with its own independent theme, artwork, reel, UI scale, timezone, and night schedule.

=== "Android Photo Frame"

    Inexpensive **Frameo** Wi-Fi picture frames (like the ~$59 **Walmart Onn 10.1"**, **Pexar**, or **Akimart / Aeezo** Android 10+ models) and budget Android tablets (**Amazon Fire**, **Lenovo**, **Samsung**) turn into dedicated, wall-powered bird frames in about two minutes:

    1. **Verify Android 10+:** Before peeling off the screen protector, check **Settings → About** to confirm the frame runs **Android 10, 11, or 13+** *(skip locked cloud frames like Aura, Nixplay, or Skylight — see the [Hardware Guide](hardware-guide.md) for tested models)*.
    2. **Turn on ADB Access once before flashing:**
        - *Frameo photo frames (Walmart Onn, Elime, Pexar, Akimart, Aeezo, NexFoto):* Connect to Wi-Fi in Frameo, then open **Frameo Settings → About** → toggle **Beta Program ON** → toggle **ADB Access ON** *(if the frame just rebooted into stock Frameo before flashing, toggle **ADB Access OFF and back ON** once with your USB cable plugged in so USB wakes up)*.
        - *Standard Android tablets (Amazon Fire, Lenovo, Samsung):* Open **Android Settings → About tablet** → tap **Build number** 7 times → **System → Developer options → USB debugging ON**.
    3. **Flash in 10 seconds over USB:** Connect the frame to your computer with a **data-capable USB cable** *(most cables packed inside photo frame boxes are charge-only and will not appear!)*. Open **[perchframe.org/flash/](flash/)** — or **`https://<your-host>:8082/flash/`** on your LAN and click **`+ Use This Server`** — in Chrome, Edge, or Brave, click **⚡ Connect & Flash Frame**, and tap **Always allow → Allow** on the frame.
    4. **Plug into wall power on your counter:** Unplug from your computer and use the frame's included `5V/2A` wall adapter. PerchFrame Kiosk connects over Wi-Fi, disables stock Frameo, registers itself in **Yard → Frames**, and unlocks physical brightness, volume, and overnight backlight sleep.
    5. **Easy to revert anytime:** Click **↺ Restore Stock Frame** on **[perchframe.org/flash/](flash/)** over USB to return to Frameo while keeping your Wi-Fi and photos, or factory-reset directly on the touchscreen via the top-left **`⚙`** gear → **Android System Settings → System → Reset options → Erase all data (factory reset)**.

    *(Using Safari or Firefox? Run `curl -fsSL https://perchframe.org/flash/setup-frame.sh | bash` instead — see the full [Android Photo Frames Guide](displays/android-frames.md).)*

=== "TV, Monitor, or iPad"

    Any smart TV browser, desktop monitor, or iPad works with zero app install:

    1. Open **Yard → Frames → + Add Frame → Live Display** and give the room a name (for example `living-room`).
    2. Turn on **TV Art Mode (Framed Mat)** for a gallery border and **Non-Touch Kiosk (Hide Dock)** for clean across-the-room viewing.
    3. Open **`http://<your-host>:8082/?frame=living-room`** fullscreen on your TV or monitor *(on iPad, tap **Share → Add to Home Screen** for borderless fullscreen)*. See [TVs & Wall Monitors](displays/tv-and-monitors.md).

=== "E-Ink & TRMNL"

    PerchFrame includes a built-in pure-Go e-ink renderer (`1-bit` Atkinson and `7-color` dithering) that returns `HTTP 304 Not Modified` on quiet wakeups so battery panels only redraw when a new bird arrives:

    1. Open **Yard → Frames → + Add Frame → E-Ink & Snapshot** and pick your display preset (**TRMNL `800×480`**, **Inky Impression**, or any custom resolution `200–1600px`).
    2. Point your **TRMNL** Custom Server (`BYOS`) at your PerchFrame URL, run the generated 1-command **Raspberry Pi + Inky** installer (`/api/frames/<id>/setup.sh`), or pull `/api/render.png` / `/api/render.bmp` from ESPHome or Kindle. See [E-Ink & TRMNL Panels](displays/eink-and-trmnl.md).

<div class="shot-grid">
  <figure class="shot-card">
    <img src="images/frame-gallery.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Gallery view on a desk" loading="lazy" />
    <figcaption><strong>Gallery Portrait</strong> — A 10.1" Frameo picture frame flashed via WebUSB running PerchFrame Kiosk over Wi-Fi.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-shadowbox.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Shadowbox oak tree view" loading="lazy" />
    <figcaption><strong>Shadowbox Oak Tree</strong> — Today's visitors gathered in PaperBIRB cut-paper art on the countertop display.</figcaption>
  </figure>
</div>

---

## Step 4: Everyday Tuning & Next Steps

Once birds are showing up on your screen, open the **Yard** tab from your phone or laptop anytime:

<div class="pf-bento">
  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Countertops &amp; Family Gifts</span>
      <h3>Lock Guest &amp; Gift Screens</h3>
      <p>In <strong>Yard → Frames</strong>, turn on <strong>Display Lock (Guest Safe)</strong> so family and visitors can tap birds to replay songs and read Field Notes without opening settings. Pre-flashing a gift for family? Set their local <strong>Frame Timezone</strong> so sunset sleep follows <em>their</em> sun.</p>
    </div>
    <div class="pf-bento-links">
      <a href="security/">Security &amp; Guest Lock →</a> &nbsp;·&nbsp; <a href="hardware-guide/#4-room-mounting-pre-flashing-recipes">Gift Pre-Flashing Recipe →</a>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Clean Up Noise</span>
      <h3>Filter False Positives</h3>
      <p>Hearing traffic or HVAC false triggers? Raise <strong>Minimum Match Confidence</strong> to <code>70%+</code> under <strong>Yard → Settings</strong> to keep low-confidence guesses off your wall frames, or tap any chronic false-positive species and click <strong>Hide Species</strong>.</p>
    </div>
    <div class="pf-bento-links">
      <a href="guides/troubleshooting/">Troubleshooting &amp; FAQ →</a>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">12×8 Canvas · 4 Art Packs</span>
      <h3>Design Multi-Slide Room Reels</h3>
      <p>Open <strong>Studio</strong> to combine <em>Gallery</em>, <em>Field Guide</em>, <em>2×2 Recent Quartet</em>, and the <em>Shadowbox</em> oak tree, pin different art packs to individual slides, or drop in your own backyard bird photos and custom <code>pack.json</code> packs.</p>
    </div>
    <div class="pf-bento-links">
      <a href="guides/frame-studio/">Frame Studio &amp; Reels →</a> &nbsp;·&nbsp; <a href="guides/themes-and-artwork/">Themes &amp; Art →</a>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Cameras · Alerts · Smart Home</span>
      <h3>Add Feeder Cameras &amp; Alerts</h3>
      <p>Layer live <code>label=bird</code> feeder snapshots from <strong>Frigate NVR</strong>, send <strong>Life-Bird &amp; Uncommon Visitor</strong> push alerts to <code>ntfy</code> or Discord, push custom sightings to <code>POST /api/ingest</code>, or add a Home Assistant sensor.</p>
    </div>
    <div class="pf-bento-links">
      <a href="integrations/">Sources, Frigate &amp; Alerts →</a>
    </div>
  </div>
</div>

---

## Server Options { #cli-flags-environment-reference }

All bird sources, art packs, frames, Frigate cameras, alerts, and passcodes are configured in the **Web UI** and persisted inside `/data`. You only need these basic runtime options if you want to change the listen port, data directory, or container timezone:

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
