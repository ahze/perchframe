---
hide:
  - navigation
  - toc
---

<div class="pf-hero" markdown>

<div class="pf-kicker">Open Source · Self-Hosted · Android Frames, TVs &amp; E-Ink</div>

# Backyard bird display for frames, TVs, and e-ink.

<p class="pf-lead">
  PerchFrame connects to <strong>BirdNET-Go</strong>, <strong>BirdNET-Pi</strong>, <strong>BirdWeather</strong>,
  or <strong>Frigate</strong> and displays live backyard bird detections with local artwork, recorded calls, and field notes
  on repurposed Android photo frames, wall TVs, and battery e-ink panels.
</p>

<div class="pf-audio-row">
  <button type="button" class="pf-audio-chip" id="pfHeroAudioBtn" onclick="(function(btn){var a=document.getElementById('pfHeroAudio');if(!a)return;if(a.paused){a.play();btn.classList.add('playing');btn.querySelector('.pf-audio-lbl').textContent='❚❚ Playing Northern Cardinal (CC0 field recording)…';}else{a.pause();a.currentTime=0;btn.classList.remove('playing');btn.querySelector('.pf-audio-lbl').textContent='▶ Play Northern Cardinal call';}})(this)">
    <span class="pf-audio-dot" aria-hidden="true"></span>
    <span class="pf-audio-lbl">▶ Play Northern Cardinal call</span>
  </button>
  <audio id="pfHeroAudio" preload="none" src="demo/demo-audio/northern-cardinal.mp3" onended="var b=document.getElementById('pfHeroAudioBtn');if(b){b.classList.remove('playing');b.querySelector('.pf-audio-lbl').textContent='▶ Play Northern Cardinal call';}"></audio>
</div>

<div class="pf-ctas" markdown>
[Try Interactive Demo](demo/){ .md-button .md-button--primary }
[Flash an Android Frame](flash/){ .md-button }
[Hardware Guide](hardware-guide.md){ .md-button }
</div>

<div class="pf-sub-links">
  Browser demo at <a href="demo/">perchframe.org/demo</a> ·
  WebUSB flasher at <a href="flash/">perchframe.org/flash</a> ·
  MIT Licensed on <a href="https://github.com/ahze/perchframe">GitHub</a>
</div>

</div>

<div class="pf-stage-wrap">
  <input type="radio" name="pf-hero-screen" id="pf-hs-dark" checked />
  <input type="radio" name="pf-hero-screen" id="pf-hs-light" />
  <input type="radio" name="pf-hero-screen" id="pf-hs-studio" />
  <input type="radio" name="pf-hero-screen" id="pf-hs-journal" />
  <input type="radio" name="pf-hero-screen" id="pf-hs-species" />

  <div class="pf-screen-tabs-row">
    <div class="pf-screen-tabs" role="tablist" aria-label="PerchFrame screen previews">
      <label for="pf-hs-dark">Gallery Portrait</label>
      <label for="pf-hs-light">Museum Paper</label>
      <label for="pf-hs-studio">12×8 Frame Studio</label>
      <label for="pf-hs-journal">Field Journal &amp; Audio</label>
      <label for="pf-hs-species">Yard Life List</label>
    </div>
  </div>

  <div class="frame-bezel">
    <div class="pf-bezel-slides">
      <figure class="pf-slide-dark">
        <img src="screenshots/gallery.png" alt="PerchFrame Forest Dark Gallery view displaying a backyard visitor with live weather and call playback" />
        <figcaption><strong>Gallery Portrait (Forest Dark):</strong> Readable from across the room, with recorded call playback, local weather, and automatic sunset/sunrise backlight sleep.</figcaption>
      </figure>
      <figure class="pf-slide-light">
        <img src="screenshots/gallery-light.png" alt="PerchFrame Museum Light Gallery view" />
        <figcaption><strong>6 Color Palettes:</strong> Clean Light, Museum Paper, Botanical Sage, Forest Dark, Midnight Slate, and Warm Dusk, configurable per display.</figcaption>
      </figure>
      <figure class="pf-slide-studio">
        <img src="screenshots/studio.png" alt="PerchFrame 12x8 Frame Studio multi-slide reel editor" />
        <figcaption><strong>12×8 Frame Studio:</strong> Build multi-slide reels with Field Guide traits, a 2×2 Recent Quartet, per-slide art pins, and live e-ink previews.</figcaption>
      </figure>
      <figure class="pf-slide-journal">
        <img src="screenshots/journal.png" alt="PerchFrame Field Log Journal with recorded call playback and verify controls" />
        <figcaption><strong>Field Log Journal:</strong> Tap any detection to replay the recorded bird call, inspect match confidence, or verify and edit your yard log.</figcaption>
      </figure>
      <figure class="pf-slide-species">
        <img src="screenshots/species.png" alt="PerchFrame Today, 7-Day, and Life List species cards" />
        <figcaption><strong>Today, 7-Day &amp; Life List:</strong> Life Bird badges, uncommon visitor tags, yard milestones, and eBird CSV export.</figcaption>
      </figure>
    </div>
  </div>
</div>

<div class="pf-section-hdr">
  <div class="pf-eyebrow">What You Need</div>
  <h2>Start with whatever hardware you already have</h2>
  <p>No cloud accounts, no subscriptions, and no external database. Pick the path that matches your setup:</p>
</div>

<div class="pf-persona-grid">
  <div class="pf-persona-card">
    <div>
      <span class="pf-bento-badge">No Microphone Yet</span>
      <h3>1. Try the Demo or a Nearby Station</h3>
      <p>Run PerchFrame with the built-in <strong>Demo Yard</strong> or connect to any public <strong>BirdWeather</strong> community station nearby while you sort out a backyard mic.</p>
    </div>
    <a class="pf-persona-cta" href="demo/">Try Interactive Demo →</a>
  </div>

  <div class="pf-persona-card">
    <div>
      <span class="pf-bento-badge">Existing BirdNET or Frigate</span>
      <h3>2. Run One Container or Binary</h3>
      <p>Point it at your existing <strong>BirdNET-Go</strong>, <strong>BirdNET-Pi</strong>, <strong>BirdWeather PUC</strong>, or <strong>Frigate NVR</strong> on Linux or FreeBSD. Artwork and field notes cache locally on disk.</p>
    </div>
    <a class="pf-persona-cta" href="#quick-start">Jump to Quick Start →</a>
  </div>

  <div class="pf-persona-card">
    <div>
      <span class="pf-bento-badge">Android Frames &amp; E-Ink</span>
      <h3>3. Add a Dedicated Display</h3>
      <p>Plug a <strong>Frameo Android photo frame</strong> (Walmart Onn 10.1", Pexar, Akimart, Aeezo) or spare tablet into USB-C and flash it from your browser, or pair a battery e-ink panel.</p>
    </div>
    <a class="pf-persona-cta" href="hardware-guide/">Read Hardware Guide →</a>
  </div>
</div>

<div class="pf-section-hdr">
  <div class="pf-eyebrow">Four Built-In Art Packs</div>
  <h2>Pick an art style per display, or mix them by slide</h2>
  <p>Switch packs below to preview the same species across all four built-in styles, or drop in your own backyard bird photos.</p>
</div>

<div class="pf-art-showcase">
  <input type="radio" name="pf-art-pack" id="pf-ap-paper" checked />
  <input type="radio" name="pf-art-pack" id="pf-ap-classic" />
  <input type="radio" name="pf-art-pack" id="pf-ap-inky" />
  <input type="radio" name="pf-art-pack" id="pf-ap-photo" />

  <div class="pf-art-top">
    <div class="pf-art-tabs" role="tablist" aria-label="Artwork packs">
      <label for="pf-ap-paper">PaperBIRB</label>
      <label for="pf-ap-classic">Classic 1800s Cuts</label>
      <label for="pf-ap-inky">Inky Field Plates</label>
      <label for="pf-ap-photo">HD Wildlife Photos</label>
    </div>
    <div style="font-size:0.82rem">
      <a href="demo/?view=artwork" style="color:var(--pf-accent);font-weight:700;text-decoration:none">Compare all packs fullscreen →</a>
    </div>
  </div>

  <div class="pf-art-panel pf-panel-paper">
    <p class="pf-art-desc"><strong>PaperBIRB:</strong> 536+ layered cut-paper vector birds across North America, Europe, and New Zealand (<a href="https://paperbirb.perchframe.org">paperbirb.perchframe.org</a> · <a href="https://github.com/ahze/PaperBIRB">GitHub</a>, MIT) with composable perches, music notes, and live rain/snow weather props.</p>
    <div class="pf-specimen-grid">
      <div class="pf-specimen">
        <div class="pf-specimen-stage"><img src="assets/specimens/paper-northern-cardinal.svg" alt="Northern Cardinal in PaperBIRB" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Northern Cardinal</div><div class="pf-specimen-sci">Cardinalis cardinalis</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage"><img src="assets/specimens/paper-blue-jay.svg" alt="Blue Jay in PaperBIRB" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Blue Jay</div><div class="pf-specimen-sci">Cyanocitta cristata</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage"><img src="assets/specimens/paper-american-goldfinch.svg" alt="American Goldfinch in PaperBIRB" loading="lazy" /></div>
        <div><div class="pf-specimen-name">American Goldfinch</div><div class="pf-specimen-sci">Spinus tristis</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage"><img src="assets/specimens/paper-pileated-woodpecker.svg" alt="Pileated Woodpecker in PaperBIRB" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Pileated Woodpecker</div><div class="pf-specimen-sci">Dryocopus pileatus</div></div>
      </div>
    </div>
  </div>

  <div class="pf-art-panel pf-panel-classic">
    <p class="pf-art-desc"><strong>Classic Cuts:</strong> 1,500+ public-domain 1800s ornithological illustrations perched on botanical branches from <a href="https://arnegiacomo.dev/fugleramme/">Fugleramme</a> (<a href="https://github.com/arnegiacomo/fugleramme">GitHub</a>, MIT).</p>
    <div class="pf-specimen-grid">
      <div class="pf-specimen">
        <div class="pf-specimen-stage paper-mat"><img src="assets/specimens/classic-northern-cardinal.webp" alt="Northern Cardinal in Classic Cuts" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Northern Cardinal</div><div class="pf-specimen-sci">Cardinalis cardinalis</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage paper-mat"><img src="assets/specimens/classic-blue-jay.webp" alt="Blue Jay in Classic Cuts" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Blue Jay</div><div class="pf-specimen-sci">Cyanocitta cristata</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage paper-mat"><img src="assets/specimens/classic-american-goldfinch.webp" alt="American Goldfinch in Classic Cuts" loading="lazy" /></div>
        <div><div class="pf-specimen-name">American Goldfinch</div><div class="pf-specimen-sci">Spinus tristis</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage paper-mat"><img src="assets/specimens/classic-pileated-woodpecker.webp" alt="Pileated Woodpecker in Classic Cuts" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Pileated Woodpecker</div><div class="pf-specimen-sci">Dryocopus pileatus</div></div>
      </div>
    </div>
  </div>

  <div class="pf-art-panel pf-panel-inky">
    <p class="pf-art-desc"><strong>Inky Plates:</strong> Illustrated naturalist field plates with plumage notes and color swatches from <a href="https://github.com/veteranbv/inky-bird">Inky-Bird</a> (MIT), readable on both e-ink and light themes.</p>
    <div class="pf-specimen-grid">
      <div class="pf-specimen">
        <div class="pf-specimen-stage paper-mat"><img src="assets/specimens/inky-northern-cardinal.webp" alt="Northern Cardinal Inky Plate" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Northern Cardinal</div><div class="pf-specimen-sci">Cardinalis cardinalis</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage paper-mat"><img src="assets/specimens/inky-blue-jay.webp" alt="Blue Jay Inky Plate" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Blue Jay</div><div class="pf-specimen-sci">Cyanocitta cristata</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage paper-mat"><img src="assets/specimens/inky-american-goldfinch.webp" alt="American Goldfinch Inky Plate" loading="lazy" /></div>
        <div><div class="pf-specimen-name">American Goldfinch</div><div class="pf-specimen-sci">Spinus tristis</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage paper-mat"><img src="assets/specimens/inky-pileated-woodpecker.webp" alt="Pileated Woodpecker Inky Plate" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Pileated Woodpecker</div><div class="pf-specimen-sci">Dryocopus pileatus</div></div>
      </div>
    </div>
  </div>

  <div class="pf-art-panel pf-panel-photo">
    <p class="pf-art-desc"><strong>HD Wildlife Photos:</strong> Wildlife photography fetched from iNaturalist and Wikimedia Commons, with local overrides for your own yard photos.</p>
    <div class="pf-specimen-grid">
      <div class="pf-specimen">
        <div class="pf-specimen-stage photo-fill"><img src="assets/specimens/photo-northern-cardinal.jpg" alt="Northern Cardinal Photo" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Northern Cardinal</div><div class="pf-specimen-sci">Cardinalis cardinalis</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage photo-fill"><img src="assets/specimens/photo-blue-jay.jpg" alt="Blue Jay Photo" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Blue Jay</div><div class="pf-specimen-sci">Cyanocitta cristata</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage photo-fill"><img src="assets/specimens/photo-american-goldfinch.jpg" alt="American Goldfinch Photo" loading="lazy" /></div>
        <div><div class="pf-specimen-name">American Goldfinch</div><div class="pf-specimen-sci">Spinus tristis</div></div>
      </div>
      <div class="pf-specimen">
        <div class="pf-specimen-stage photo-fill"><img src="assets/specimens/photo-pileated-woodpecker.jpg" alt="Pileated Woodpecker Photo" loading="lazy" /></div>
        <div><div class="pf-specimen-name">Pileated Woodpecker</div><div class="pf-specimen-sci">Dryocopus pileatus</div></div>
      </div>
    </div>
  </div>
</div>

<div class="pf-section-hdr">
  <div class="pf-eyebrow">Per-Display Control</div>
  <h2>One server for every screen in the house</h2>
  <p>Each display gets its own theme, slide reel, timezone, night schedule, and UI scale, all managed from the Yard dashboard with JSON backup and restore.</p>
</div>

<div class="pf-bento">
  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">WebUSB Flasher · 97 KB APK</span>
      <h3>Repurpose an Android Photo Frame</h3>
      <p>Plug an Android 10+ Frameo frame (Walmart Onn 10.1", Pexar, Akimart, Aeezo) or Fire/Lenovo tablet into USB and flash it from Chrome, Edge, or Brave. It discovers your server over Wi-Fi mDNS, exposes physical brightness and volume sliders, powers off the LCD backlight overnight, and supports opt-in Wi-Fi updates.</p>
    </div>
    <div class="pf-bento-links">
      <a href="flash/">Open Web Flasher →</a> &nbsp;·&nbsp; <a href="displays/android-frames/">Android Frame Guide →</a>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">12×8 Canvas · Multi-Slide Reels</span>
      <h3>Frame Studio &amp; Morning Fallback</h3>
      <p>By default, displays cycle through <em>Gallery</em>, <em>Field Guide</em>, <em>2×2 Recent Quartet</em>, and <em>Shadowbox</em>, mixing yesterday's sightings with early morning arrivals so the screen isn't blank at dawn. Rearrange tiles or pin art packs per slide in Frame Studio.</p>
    </div>
    <div class="pf-bento-links">
      <a href="guides/frame-studio/">Frame Studio Guide →</a> &nbsp;·&nbsp; <a href="demo/?view=yard">Try in Live Demo →</a>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">TRMNL · Inky · ESP32 · Kindle</span>
      <h3>E-Ink &amp; Snapshot Renderer</h3>
      <p>Includes a TRMNL BYOS server, a Raspberry Pi Inky Impression installer script, and a pure-Go PNG/BMP renderer (`200–1600px`) with 1-bit Atkinson and 7-color dithering. Quiet wakeups return `HTTP 304 Not Modified` so battery panels only redraw when a new bird arrives.</p>
    </div>
    <div class="pf-bento-links">
      <a href="displays/eink-and-trmnl/">E-Ink &amp; TRMNL Setup →</a>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Shadowbox · Home Automation</span>
      <h3>Shadowbox Tree, Alerts &amp; Home Assistant</h3>
      <p>Watch today's species gather in a cut-paper oak tree scaled to natural proportions (tap any bird to play its call, or drag an acorn to the squirrel), send ntfy or Discord webhooks on Life Birds, and poll `/api/summary` from Home Assistant.</p>
    </div>
    <div class="pf-bento-links">
      <a href="demo/?view=shadowbox">Explore Shadowbox →</a> &nbsp;·&nbsp; <a href="guides/themes-and-artwork/">Themes &amp; Artwork →</a> &nbsp;·&nbsp; <a href="integrations/">Integrations →</a>
    </div>
  </div>
</div>

<div class="pf-section-hdr">
  <div class="pf-eyebrow">On Real Hardware</div>
  <h2>Running on $30 retail Frameo frames</h2>
  <p>A single server instance drives Android photo frames, wall TVs, and e-ink panels across the house.</p>
</div>

<div class="shot-grid">
  <figure class="shot-card">
    <img src="images/frame-gallery.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Gallery view with a live Just Heard American Robin pill" loading="lazy" />
    <figcaption><strong>Gallery Portrait:</strong> A 10.1" Frameo picture frame flashed over WebUSB showing a House Finch with a live <em>Just Heard: American Robin</em> arrival pill.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-shadowbox.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Shadowbox oak tree view with perched PaperBIRB birds" loading="lazy" />
    <figcaption><strong>Shadowbox Oak Tree:</strong> Today's visitors perched in PaperBIRB cut-paper art with seasonal props, squirrel hollow, and acorn.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-journal.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Field Journal view with audio playback and call log" loading="lazy" />
    <figcaption><strong>Field Journal &amp; Audio:</strong> Split-screen species notes, recorded call playback, and timestamped detections.</figcaption>
  </figure>
</div>

<div class="pf-showcase-grid">
  <div class="pf-showcase-card">
    <div>
      <span class="pf-bento-badge">Kitchen Countertop</span>
      <h3>Kitchen Frame</h3>
      <p>An Onn 10.1" Frameo frame running PerchFrame Kiosk in <strong>Museum Paper</strong> at <code>115%</code> scale, backed by a BirdNET-Go mic with first-arrival chimes and sunset backlight sleep.</p>
    </div>
    <div class="pf-showcase-meta">
      <span>Onn 10.1" Frameo</span>
      <span>BirdNET-Go</span>
      <span>PaperBIRB + Inky</span>
    </div>
  </div>

  <div class="pf-showcase-card">
    <div>
      <span class="pf-bento-badge">Remote Family Frame</span>
      <h3>Pre-Flashed Gift Frame</h3>
      <p>Flashed over WebUSB with <strong>Display Lock</strong> and its own local <strong>Frame Timezone</strong>, streaming your backyard sightings and recorded calls to family without maintenance.</p>
    </div>
    <div class="pf-showcase-meta">
      <span>Pre-Flashed</span>
      <span>Per-Frame Timezone</span>
      <span>Display Lock</span>
    </div>
  </div>

  <div class="pf-showcase-card">
    <div>
      <span class="pf-bento-badge">Study Desk · E-Ink</span>
      <h3>Battery E-Ink Display</h3>
      <p>A 7.5" TRMNL or Inky panel running the clock-free <strong>E-Ink Duo</strong> reel, using 1-bit dithering and `HTTP 304` checks so it only refreshes when a new species is detected.</p>
    </div>
    <div class="pf-showcase-meta">
      <span>TRMNL / Inky</span>
      <span>HTTP 304</span>
      <span>Classic + Inky</span>
    </div>
  </div>
</div>

## Quick Start

Multi-OS OCI images (**FreeBSD + Linux**, `amd64` and `arm64`) are published via [Daemonless](https://daemonless.io). The same command runs natively on both operating systems with `docker` or `podman`:

=== "Docker / Podman (FreeBSD & Linux)"

    ```sh
    docker run -d --name perchframe --restart always -p 8082:8082 \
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

=== "Static Binary"

    ```sh
    # Download perchframed for FreeBSD or Linux (amd64 / arm64) from GitHub Releases:
    ./perchframed -listen :8082 -data-dir ./data
    ```

Then open **`http://<your-host>:8082`** (or **`https://<your-host>:8082/flash/`** to USB-flash an Android frame from your browser). *(Swap `-p 8082:8082` for `--network host` if you want multicast mDNS Android auto-discovery instead of clicking `+ Use This Server` in `/flash/`.)*

<div class="pf-section-hdr">
  <div class="pf-eyebrow">Related Projects</div>
  <h2>Built with open-source birding and self-hosting tools</h2>
  <p>PerchFrame works with the birding tools below and shares artwork and packaging with related projects.</p>
</div>

<div class="pf-bento">
  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Birding &amp; Frame Projects</span>
      <h3>Community Projects</h3>
      <ul class="pf-eco-list">
        <li><a href="https://arnegiacomo.dev/fugleramme/"><strong>Fugleramme</strong></a> (<a href="https://github.com/arnegiacomo/fugleramme">GitHub</a>): Open-source BirdNET picture frame and source of the 1,500+ public-domain 1800s cutouts in Classic Cuts.</li>
        <li><a href="https://github.com/veteranbv/inky-bird"><strong>Inky-Bird</strong></a>: Raspberry Pi and Pimoroni Inky bird display and creator of the naturalist plates in Inky Plates.</li>
        <li><a href="https://github.com/tphakala/birdnet-go"><strong>BirdNET-Go</strong></a> &amp; <a href="https://github.com/Nachtzuster/BirdNET-Pi"><strong>BirdNET-Pi</strong></a>: Real-time acoustic bird identification engines.</li>
        <li><a href="https://github.com/immichFrame/ImmichFrame"><strong>ImmichFrame</strong></a>: Self-hosted family photo frame client for Android Frameo displays backed by Immich.</li>
      </ul>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Sister Projects</span>
      <h3>Related Repos</h3>
      <ul class="pf-eco-list">
        <li><a href="https://paperbirb.perchframe.org"><strong>PaperBIRB</strong></a> (<a href="https://github.com/ahze/PaperBIRB">GitHub</a>): MIT-licensed cut-paper vector bird illustrations, perches, and weather props.</li>
        <li><a href="https://daemonless.io"><strong>Daemonless</strong></a> (<a href="https://github.com/daemonless">GitHub</a>): Native FreeBSD and multi-OS OCI container images (including <code>ghcr.io/daemonless/perchframe</code> and <code>birdnet-go</code>) without a Linux VM.</li>
        <li><a href="https://github.com/daemonless/fjord"><strong>Fjord</strong></a>: Single-binary web app store and compose stack manager for FreeBSD and Linux.</li>
      </ul>
    </div>
  </div>
</div>

<div class="pf-cta-banner" markdown>
## Try it in the browser

Browse Gallery, check Shadowbox, replay calls in Journal, and edit a reel in Frame Studio right in your browser with no setup.

<div class="pf-ctas" style="margin-bottom:0" markdown>
[Launch Live Demo](demo/){ .md-button .md-button--primary }
[Open WebUSB Flasher](flash/){ .md-button }
[Getting Started](getting-started.md){ .md-button }
[Hardware Guide](hardware-guide.md){ .md-button }
</div>
</div>
