# Get Started

Run live backyard bird displays on a countertop frame, wall TV, or e-ink panel with no cloud accounts, no config files, and no environment variables required.

<div class="pf-steps-3">
  <div class="pf-step-card">
    <span class="pf-step-num">1</span>
    <h3>Start the Server</h3>
    <p>Run one lightweight container or single binary (~30 MB RAM, no external database) on <strong>Linux</strong> or <strong>FreeBSD</strong>.</p>
  </div>
  <div class="pf-step-card">
    <span class="pf-step-num">2</span>
    <h3>3-Step Setup Wizard</h3>
    <p>Connect <strong>BirdNET-Go</strong>, <strong>BirdNET-Pi</strong>, a public <strong>BirdWeather</strong> station, or <strong>Demo Yard</strong>, then pick your theme and art packs.</p>
  </div>
  <div class="pf-step-card">
    <span class="pf-step-num">3</span>
    <h3>Add Your Screen</h3>
    <p>Open in any browser right away, USB-flash an Android 10+ Frameo frame with the <strong><a href="flash/">Web Flasher</a></strong>, or pair a TV or e-ink panel.</p>
  </div>
</div>

---

## Step 1: Start the Server

Pick **Docker / Podman** or **Compose** if you already run a bird station (or want to try **Demo Yard** / **BirdWeather**). Pick **With BirdNET-Go** to bring up PerchFrame and BirdNET-Go together for an outdoor camera mic or USB microphone.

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

    Brings up **PerchFrame** (`:8082`) and **BirdNET-Go** (`:8080`) on one network:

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

    Then open **`http://<your-host>:8080`** → **Settings** to paste your outdoor camera's `rtsp://` stream (or select a USB mic) and set your **Latitude, Longitude, and Timezone**. Use **`http://birdnet-go:8080`** in Step 2 below.

=== "AppJail"

    Run natively in a FreeBSD VNET OCI jail:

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

    Download `perchframed` for Linux or FreeBSD (`amd64` / `arm64`) from [GitHub Releases](https://github.com/ahze/perchframe/releases):

    ```sh
    chmod +x perchframed
    ./perchframed
    ```

!!! tip "Host networking & bind mounts"
    Swap `-p 8082:8082` for `--network host` if you want multicast mDNS auto-discovery for Android frames on your LAN — or keep `-p 8082:8082` and click **`+ Use This Server`** inside `https://<your-host>:8082/flash/`. If you bind-mount a host folder instead of a named volume, make it writable by UID `1000` (`sudo chown -R 1000:1000 ./perchframe-data`).

---

## Step 2: Finish the 3-Step Setup Wizard

Open **`http://<your-host>:8082`** in any browser. On first launch, the 3-step **Setup Wizard** walks you through:

1. **Bird Source:** Pick your detection source and click **Test Connection** *(you can change it anytime under **Manage → Settings**)*:

    | Source | What to Enter | Best For |
    | :--- | :--- | :--- |
    | **BirdNET-Go** *(recommended)* | `http://birdnet-go:8080` or `http://<ip>:8080` | Your own camera mic or USB mic (live arrivals, call playback, GPS weather). |
    | **BirdNET-Pi** | `birdnetpi.local` or IP address | Existing Raspberry Pi [BirdNET-Pi](https://github.com/Nachtzuster/BirdNET-Pi) station. |
    | **BirdWeather** | Numeric Station ID (e.g. `18711`) | Your own BirdWeather PUC or any public station from the [BirdWeather Map](https://app.birdweather.com). |
    | **Demo Yard** | Click **Demo Yard** | Instant preview with simulated birds, calls, and weather — no mic needed. |

2. **Look & Art:** Name your yard, pick a color theme, and toggle the art packs you want (**PaperBIRB**, **Classic Cuts**, **Inky Plates**, **HD Photos**).
3. **Ready:** Optionally set a Caretaker passcode for shared Wi-Fi and click **Start Watching →**.

<figure class="doc-shot">
  <img src="screenshots/gallery.png" alt="PerchFrame Gallery view" />
  <figcaption>Clicking Start Watching opens straight into the live ambient display.</figcaption>
</figure>

---

## Step 3: Put It on a Dedicated Screen

One PerchFrame server drives as many screens as you like, each with its own theme, artwork order, Day & Night brightness schedule, and timezone under **Manage → Frames**.

=== "Android Photo Frame"

    Repurpose an Android 10+ **Frameo** photo frame (Walmart Onn 10.1", Pexar, Akimart, Aeezo) or spare Android tablet in about two minutes:

    1. **Enable ADB once:**
        - *Frameo frames:* Connect to Wi-Fi, then open **Frameo Settings → About** → turn **Beta Program ON** → turn **ADB Access ON**.
        - *Android tablets:* **Settings → About tablet** → tap **Build number** 7 times → **Developer options → USB debugging ON**.
    2. **Flash over USB in 10 seconds:** Plug the frame into your computer with a **data-capable USB cable** *(many cables in frame boxes are charge-only)*. Open **[perchframe.org/flash/](flash/)** (or **`https://<your-host>:8082/flash/`**) in Chrome, Edge, or Brave, click **Connect & Flash Frame**, and tap **Always allow → Allow** on the frame.
    3. **Move to wall power:** Unplug from your computer and use the frame's wall adapter. It registers itself in **Manage → Frames** with brightness, Day & Night schedules, rear ambient light (on supported models), and 1-click Wi-Fi APK updates.

    *Using Safari or Firefox? Run `curl -fsSL https://perchframe.org/flash/setup-frame.sh | bash`. Need to revert? Click **Restore Stock Frame** on `/flash/`. Full details in the [Android Photo Frames Guide](displays/android-frames.md).*

=== "TV, Monitor, or iPad"

    1. Open **Manage → Frames → + Add Frame → Live Display** and name the room (for example `living-room`).
    2. Enable **TV Art Mode (Framed Mat)** and **Hide Dock** for clean across-the-room viewing.
    3. Open **`http://<your-host>:8082/?frame=living-room`** fullscreen *(on iPad, use **Share → Add to Home Screen**)*. See [TVs & Wall Monitors](displays/tv-and-monitors.md).

=== "E-Ink & TRMNL"

    1. Open **Manage → Frames → + Add Frame → E-Ink & Snapshot** and pick a preset (**TRMNL `800×480`**, **Inky Impression**, or custom `200–1600px`).
    2. Point **TRMNL BYOS** at your PerchFrame URL, run the generated **Raspberry Pi + Inky** setup script, or pull `/api/render.png` / `/api/render.bmp`. See [E-Ink & TRMNL Panels](displays/eink-and-trmnl.md).

<!-- PHOTO SLOT: Add 4-step WebUSB /flash/ hardware photos here when captured. -->
<div class="shot-grid">
  <figure class="shot-card">
    <img src="images/frame-gallery.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Gallery view on a desk" loading="lazy" />
    <figcaption><strong>Gallery Portrait:</strong> 10.1" Frameo picture frame flashed via WebUSB running PerchFrame Kiosk over Wi-Fi.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-shadowbox.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Shadowbox oak tree view" loading="lazy" />
    <figcaption><strong>Shadowbox Oak Tree:</strong> Today's visitors gathered in PaperBIRB cut-paper art on the countertop display.</figcaption>
  </figure>
</div>

---

## Where to Go Next

- **Day & Night Schedules:** Tune sunrise/sunset dimming, **Dim Clock** vs **Screen Off**, and rear ambient light per screen under **Manage → Frames → Day & Night**.
- **Frame Studio & Multi-Slide Reels:** Mix Gallery, Field Guide, Recent Quartet, and Shadowbox per room — see [Frame Studio & Reels](guides/frame-studio.md).
- **Guest & Gift Frames:** Turn on **Display Lock** and set a recipient's local **Frame Timezone** — see [Security & Guest Lock](security.md) and [Hardware Guide](hardware-guide.md).
- **Frigate Cameras, Alerts & Home Assistant:** Layer feeder camera snapshots and Life-Bird webhooks — see [Sources, Frigate & Alerts](integrations.md).
- **Filtering False Positives:** Raise **Minimum Match Confidence** under **Manage → Settings** or see [Troubleshooting & FAQ](guides/troubleshooting.md).

---

## Advanced & Reference { #cli-flags-environment-reference }

Everything above is configured in the Web UI and saved under `/data`. Expand these only if you need custom ports, service files, reverse proxies, or headless Compose overrides.

??? note "Environment variables & CLI flags"

    | Environment Variable | CLI Flag | Default | Purpose |
    | :--- | :--- | :--- | :--- |
    | `PERCHFRAME_LISTEN` | `-listen` | `:8082` | HTTP listen address and port |
    | `PERCHFRAME_DATA_DIR` | `-data-dir` | `/data` (or `./data`) | Persistent directory for settings, frames, and cached art |
    | `TZ` | - | System timezone | Default server timezone |
    | `PERCHFRAME_BIRDNET_URL` | `-birdnet-url` | - | Pre-seed BirdNET-Go URL, `birdnetpi://...`, or `birdweather://<id\|demo>` |
    | `PERCHFRAME_GO2RTC_URL` | `-go2rtc-url` | - | Optional standalone `go2rtc` URL for live mic stream status |
    | `BIRDNET_HOST_PORT` / `GO2RTC_HOST_PORT` | - | - | Published host port for **Open BirdNET-Go** / **Open go2rtc** browser launchers |
    | `PERCHFRAME_ADMIN_PIN` | `-edit-pin` | - | Pre-seed an optional Caretaker passcode |

    Frigate NVR, `/api/ingest` tokens, and alert webhook variables are documented in [Sources, Frigate & Alerts](integrations.md).

??? note "Run the static binary as a service (`systemd` / FreeBSD `rc.d`)"

    **Linux (`systemd`):** Save `/etc/systemd/system/perchframe.service`:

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

    **FreeBSD (`rc.d` / Jail):**

    ```sh
    sudo install -m 0755 perchframed /usr/local/bin/perchframed
    sudo install -m 0755 deploy/freebsd/perchframe.rc /usr/local/etc/rc.d/perchframe
    sudo pw useradd birdnet -d /nonexistent -s /usr/sbin/nologin 2>/dev/null || true
    sudo sysrc perchframe_enable="YES"
    sudo service perchframe start
    ```

??? note "Reverse proxy examples (Caddy / Nginx)"

    Preserve `Host`, forward `X-Forwarded-Proto: https`, and keep response buffering disabled so `/api/events` (SSE) streams live.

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
