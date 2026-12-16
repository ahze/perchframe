---
hide:
  - navigation
  - toc
---

<div class="pf-hero" markdown>

# Turn backyard birdsong into a living picture frame.

<p class="pf-lead">
  Open-source, single-binary bird display for <strong>BirdNET-Go</strong>, <strong>BirdNET-Pi</strong>,
  <strong>BirdWeather</strong>, and <strong>Frigate</strong> — with a <code>94 KB</code> Android Kiosk APK and four curated art packs.
</p>

<div class="pf-ctas" markdown>
[Try Live Demo](/demo/){ .md-button .md-button--primary }
[Start-to-Finish Setup](getting-started.md){ .md-button }
[Flash a $30 Frame](/flash/){ .md-button }
</div>

<div class="frame-bezel">
  <img src="screenshots/gallery.png" alt="PerchFrame Gallery view displaying a Fish Crow PaperBIRB visitor with live weather, sunrise/sunset, and call playback" />
</div>

</div>

## Inside PerchFrame

Every screen in your home gets a calm, museum-grade view of your backyard visitors — no cluttered graphs or raw log tables.

<div class="shot-grid">
  <figure class="shot-card">
    <img src="screenshots/gallery-light.png" alt="PerchFrame Light Theme Gallery on a guest-locked photo frame" />
    <figcaption><strong>6 Curated Palettes + Frame Studio</strong> — Clean Light, Museum Paper, Botanical Sage, Forest Dark, Midnight Slate, and Warm Dusk, plus a 12×8 Keynote-style Frame Builder Studio.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="screenshots/journal.png" alt="PerchFrame Field Log Journal with recorded call playback and verify controls" />
    <figcaption><strong>Field Log Journal</strong> — Tap any detection to listen to the recorded bird call, inspect confidence, or verify/dismiss.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="screenshots/species.png" alt="PerchFrame Today's Visitors and Life List grid with Uncommon and Life Bird badges" />
    <figcaption><strong>Today, 7-Day &amp; Life List</strong> — Automatic Life Bird and Uncommon badges plus one-click eBird CSV export.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="screenshots/yard.png" alt="PerchFrame Yard Command Center with Dawn Chorus chart, live microphones, and multi-frame controls" />
    <figcaption><strong>Yard Command Center</strong> — Hourly dawn chorus, live microphone status, and remote brightness, volume, and view controls for every frame.</figcaption>
  </figure>
</div>

## Four Curated Artwork Packs

<div class="grid cards" markdown>

-   :material-content-cut: **PaperBIRB**

    ---

    Layered cut-paper SVG birds with live weather gear, natural perches, and seasonal props.

    [Explore PaperBIRB](https://paperbirb.perchframe.org)

-   :material-feather: **Classic Cuts**

    ---

    1,500+ vintage 1800s hand-cut ornithological illustrations paired with botanical branches.

-   :material-book-open-page-variant: **Inky Plates**

    ---

    Crisp field-journal plates tuned for high-contrast reading on both LCD and e-ink displays.

-   :material-camera: **HD Wildlife Photos**

    ---

    High-resolution photography cached locally from iNaturalist & Wikipedia, plus your own yard photos.

</div>

## Built for Real Hardware

<div class="grid cards" markdown>

-   :material-tablet: **$30 Android Photo Frames**

    ---

    Ships with a `94 KB` MIT-licensed Android Kiosk APK and a 1-click WebUSB browser flasher: mDNS auto-discovery, brightness & volume sliders, floating Settings return pill, and Wi-Fi OTA updates.

    [Web Flasher](/flash/) · [Android Frame Guide](displays/android-frames.md)

-   :material-television: **TVs & Wall Monitors**

    ---

    Frameless non-touch kiosk mode with scaled typography and remote control from your phone.

    [TV & Monitor Guide](displays/tv-and-monitors.md)

-   :material-newspaper-variant-outline: **E-Ink & TRMNL Panels**

    ---

    Native TRMNL BYOS server, 1-click Raspberry Pi Inky Impression installer, and pure-Go 12×8 PNG/BMP renderer with ETag caching.

    [E-Ink Guide](displays/eink-and-trmnl.md)

-   :material-home-automation: **Integrations & Alerts**

    ---

    BirdNET-Go, BirdNET-Pi, BirdWeather, Frigate NVR, Home Assistant `/api/summary`, and ntfy/Discord Life-Bird alerts.

    [Integrations Guide](integrations.md)

</div>

## Quick Start

Multi-OS container images (**Linux + FreeBSD**) are published through [Daemonless](https://daemonless.io) (use `--network host` on Linux for automatic mDNS Android Kiosk discovery, or `-p 8082:8082` on bridged hosts):

```sh
podman run -d --name perchframe --restart unless-stopped --network host \
  -v perchframe-data:/data \
  -e PERCHFRAME_BIRDNET_URL=http://192.168.1.10:8080 \
  ghcr.io/daemonless/perchframe:latest
```
