---
hide:
  - navigation
  - toc
---

<div class="pf-hero" markdown>

<div class="pf-kicker">Free &amp; Open Source · No Cloud or Subscriptions · Frames, TVs &amp; E-Ink</div>

# Turn backyard birdsong into a living picture frame.

<p class="pf-lead">
  It’s 6:30 AM, coffee in hand, and you hear a song outside the kitchen window. Before you even reach for your phone,
  a calm portrait of a <strong>Northern Cardinal</strong> is already glowing on your counter — powered privately by
  <strong>BirdNET-Go</strong>, <strong>BirdNET-Pi</strong>, <strong>BirdWeather</strong>, or <strong>Frigate</strong>
  on repurposed Android photo frames, wall TVs, and battery e-ink panels.
</p>

<div class="pf-audio-row">
  <button type="button" class="pf-audio-chip" id="pfHeroAudioBtn" onclick="(function(btn){var a=document.getElementById('pfHeroAudio');if(!a)return;if(a.paused){a.play();btn.classList.add('playing');btn.querySelector('.pf-audio-lbl').textContent='❚❚ Playing Northern Cardinal (CC0 field recording)…';}else{a.pause();a.currentTime=0;btn.classList.remove('playing');btn.querySelector('.pf-audio-lbl').textContent='▶ Hear a 6:30 AM Northern Cardinal Arrival';}})(this)">
    <span class="pf-audio-dot" aria-hidden="true"></span>
    <span class="pf-audio-lbl">▶ Hear a 6:30 AM Northern Cardinal Arrival</span>
  </button>
  <audio id="pfHeroAudio" preload="none" src="demo/demo-audio/northern-cardinal.mp3" onended="var b=document.getElementById('pfHeroAudioBtn');if(b){b.classList.remove('playing');b.querySelector('.pf-audio-lbl').textContent='▶ Hear a 6:30 AM Northern Cardinal Arrival';}"></audio>
</div>

<div class="pf-ctas" markdown>
[Try Interactive Demo](demo/){ .md-button .md-button--primary }
[⚡ Flash an Android Frame](flash/){ .md-button }
[Hardware Guide](hardware-guide.md){ .md-button }
</div>

<div class="pf-sub-links">
  Live browser sandbox at <a href="demo/">perchframe.org/demo</a> ·
  1-click WebUSB flasher at <a href="flash/">perchframe.org/flash</a> ·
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
      <label for="pf-hs-dark">Ambient Portrait</label>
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
        <figcaption><strong>Ambient Portrait (Forest Dark)</strong> — Readable from 8 feet away, with recorded bird-call playback, local weather, and automatic sunset/sunrise backlight sleep.</figcaption>
      </figure>
      <figure class="pf-slide-light">
        <img src="screenshots/gallery-light.png" alt="PerchFrame Museum Light Gallery view" />
        <figcaption><strong>6 Curated Palettes</strong> — Clean Light, Museum Paper, Botanical Sage, Forest Dark, Midnight Slate, and Warm Dusk tailored per room.</figcaption>
      </figure>
      <figure class="pf-slide-studio">
        <img src="screenshots/studio.png" alt="PerchFrame 12x8 Frame Studio multi-slide reel editor" />
        <figcaption><strong>12×8 Frame Studio</strong> — Compose calm multi-slide reels with Field Guide traits, 2×2 Recent Quartet, per-slide art pins, and live E-Ink previews.</figcaption>
      </figure>
      <figure class="pf-slide-journal">
        <img src="screenshots/journal.png" alt="PerchFrame Field Log Journal with recorded call playback and verify controls" />
        <figcaption><strong>Field Log Journal</strong> — Tap any detection to replay the recorded bird call, inspect match confidence, or verify and curate your yard log.</figcaption>
      </figure>
      <figure class="pf-slide-species">
        <img src="screenshots/species.png" alt="PerchFrame Today, 7-Day, and Life List species cards" />
        <figcaption><strong>Today, 7-Day &amp; Life List</strong> — Automatic Life Bird celebrations, Uncommon visitor pins, backyard badges, and 1-click eBird CSV export.</figcaption>
      </figure>
    </div>
  </div>
</div>

<div class="pf-section-hdr">
  <div class="pf-eyebrow">What You Need · Ears, Brain &amp; Face</div>
  <h2>Start where you are — even with zero hardware today</h2>
  <p>Zero cloud accounts, zero subscriptions, and zero external databases. Pick the starting path that matches your setup:</p>
</div>

<div class="pf-persona-grid">
  <div class="pf-persona-card">
    <div>
      <span class="pf-bento-badge">No Microphone Yet · $0 Today</span>
      <h3>1. Explore or Follow a Nearby Station</h3>
      <p>Run PerchFrame with its built-in <strong>Demo Yard</strong> or point it at any public <strong>BirdWeather</strong> community station in your town while you decide on a backyard mic.</p>
    </div>
    <a class="pf-persona-cta" href="demo/">Try Interactive Demo →</a>
  </div>

  <div class="pf-persona-card">
    <div>
      <span class="pf-bento-badge">Already Run BirdNET or Frigate</span>
      <h3>2. Drop In One Container or Binary</h3>
      <p>Connect your existing <strong>BirdNET-Go</strong>, <strong>BirdNET-Pi</strong>, <strong>BirdWeather PUC</strong>, or <strong>Frigate NVR</strong> in 60 seconds on Linux or FreeBSD. All art and field notes cache locally on disk.</p>
    </div>
    <a class="pf-persona-cta" href="#quick-start">Jump to 1-Command Quick Start →</a>
  </div>

  <div class="pf-persona-card">
    <div>
      <span class="pf-bento-badge">Android Frames &amp; E-Ink · Family Gift</span>
      <h3>3. Pick a Dedicated Countertop Screen</h3>
      <p>Plug a <strong>Frameo Android photo frame</strong> (Walmart Onn 10.1", Pexar, Akimart, Aeezo) or budget tablet into USB-C and flash it right from your browser — or pair a zero-glare e-ink panel.</p>
    </div>
    <a class="pf-persona-cta" href="hardware-guide/">Read Hardware Guide →</a>
  </div>
</div>

<div class="pf-section-hdr">
  <div class="pf-eyebrow">Four Curated Art Packs</div>
  <h2>Pick the mood for every room — or mix them per slide</h2>
  <p>Switch artwork packs below to preview the exact same backyard visitors across all four built-in styles, or drop in your own backyard bird photography.</p>
</div>

<div class="pf-art-showcase">
  <input type="radio" name="pf-art-pack" id="pf-ap-paper" checked />
  <input type="radio" name="pf-art-pack" id="pf-ap-classic" />
  <input type="radio" name="pf-art-pack" id="pf-ap-inky" />
  <input type="radio" name="pf-art-pack" id="pf-ap-photo" />

  <div class="pf-art-top">
    <div class="pf-art-tabs" role="tablist" aria-label="Curated artwork packs">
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
    <p class="pf-art-desc"><strong>PaperBIRB</strong> — 536+ layered cut-paper vector birds across North America, Europe, and New Zealand (<a href="https://paperbirb.perchframe.org">paperbirb.perchframe.org</a> · <a href="https://github.com/ahze/PaperBIRB">GitHub</a>, MIT) with composable perches, music notes, and live rain/snow weather gear.</p>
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
    <p class="pf-art-desc"><strong>Classic Cuts</strong> — 1,500+ vintage 1800s public-domain ornithological illustrations perched on natural botanical branches, curated by <a href="https://arnegiacomo.dev/fugleramme/">Fugleramme</a> (<a href="https://github.com/arnegiacomo/fugleramme">GitHub</a>, MIT).</p>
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
    <p class="pf-art-desc"><strong>Inky Plates</strong> — Hand-illustrated naturalist field plates with plumage notes and color swatches from <a href="https://github.com/veteranbv/inky-bird">Inky-Bird</a> (MIT), crisp on both e-ink and Museum Paper themes.</p>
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
    <p class="pf-art-desc"><strong>HD Wildlife Photos</strong> — High-resolution wildlife photography fetched automatically from iNaturalist &amp; Wikimedia Commons, with local overrides for your own yard photos.</p>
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
  <div class="pf-eyebrow">Designed for Every Display</div>
  <h2>Built like an appliance, customizable like a studio</h2>
  <p>Every frame in your home gets its own theme, reel, timezone, schedule, and UI scale — managed from one clean Yard dashboard with 1-click JSON backups.</p>
</div>

<div class="pf-bento">
  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">1-Click WebUSB · 97 KB APK</span>
      <h3>Turn an Android Photo Frame Into a Dedicated Bird Kiosk</h3>
      <p>Plug an Android 10+ Frameo frame (Walmart Onn 10.1", Pexar, Akimart, Aeezo) or Fire/Lenovo tablet into USB and flash directly from Chrome, Edge, or Brave — just like Meshtastic or ESPHome. Auto-discovers your server over Wi-Fi mDNS, unlocks physical brightness &amp; speaker sliders, truly powers off the LCD backlight overnight, and supports opt-in Wi-Fi updates.</p>
    </div>
    <div class="pf-bento-links">
      <a href="flash/">Open Web Flasher →</a> &nbsp;·&nbsp; <a href="displays/android-frames/">Android Frame Guide →</a>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">12×8 Canvas · Calm Ambient Reels</span>
      <h3>Frame Studio &amp; Smart Morning Reels</h3>
      <p>Out of the box, live displays run a calm 4-slide ambient reel (<em>Gallery</em>, <em>Field Guide</em>, <em>2×2 Recent Quartet</em>, and <em>Shadowbox</em>) that blends yesterday's visitors with early dawn arrivals so 6:30 AM never looks empty. Customize every tile or pin art styles per slide in Frame Studio.</p>
    </div>
    <div class="pf-bento-links">
      <a href="guides/frame-studio/">Frame Studio Guide →</a> &nbsp;·&nbsp; <a href="demo/?view=yard">Try in Live Demo →</a>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">TRMNL · Inky · ESP32 · Kindle</span>
      <h3>Battery-Smart E-Ink &amp; Snapshot Renderer</h3>
      <p>Built-in TRMNL BYOS server, 1-command Raspberry Pi Inky Impression installer, and pure-Go PNG/BMP renderer (`200–1600px`) with 1-bit Atkinson and 7-color dithering. Quiet wakeups return `HTTP 304 Not Modified` so battery panels only redraw when a new bird sings.</p>
    </div>
    <div class="pf-bento-links">
      <a href="displays/eink-and-trmnl/">E-Ink &amp; TRMNL Setup →</a>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Living Yard · Home Automation</span>
      <h3>Shadowbox Oak Tree, Alerts &amp; Home Assistant</h3>
      <p>Watch today's species gather in a cut-paper oak tree scaled to natural proportions (tap any perched bird to hear its call, or toss an acorn to the neighborhood squirrel), trigger ntfy or Discord webhooks on Life Birds, and expose `/api/summary` to Home Assistant.</p>
    </div>
    <div class="pf-bento-links">
      <a href="demo/?view=shadowbox">Explore Shadowbox →</a> &nbsp;·&nbsp; <a href="guides/themes-and-artwork/">Themes &amp; Artwork →</a> &nbsp;·&nbsp; <a href="integrations/">Integrations →</a>
    </div>
  </div>
</div>

<div class="pf-section-hdr">
  <div class="pf-eyebrow">In the Real World</div>
  <h2>Real $30 retail Frameo hardware on the desk</h2>
  <p>One lightweight server drives dedicated Android photo frames, wall TVs, and e-ink displays across your home and family.</p>
</div>

<div class="shot-grid">
  <figure class="shot-card">
    <img src="images/frame-gallery.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Gallery view with a live Just Heard American Robin pill" loading="lazy" />
    <figcaption><strong>Gallery Portrait</strong> — A 10.1" Frameo picture frame flashed over WebUSB showing a House Finch with a live <em>Just Heard: American Robin</em> arrival pill.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-shadowbox.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Shadowbox oak tree view with perched PaperBIRB birds" loading="lazy" />
    <figcaption><strong>Shadowbox Oak Tree</strong> — Today's backyard visitors perched together in PaperBIRB cut-paper art with seasonal props, peeking squirrel, and acorn.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-journal.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Field Journal view with audio playback and call log" loading="lazy" />
    <figcaption><strong>Field Journal &amp; Audio</strong> — Split-screen species notes, recorded bird-call playback, and timestamped camera-mic detections.</figcaption>
  </figure>
</div>

<div class="pf-showcase-grid">
  <div class="pf-showcase-card">
    <div>
      <span class="pf-bento-badge">Kitchen Countertop</span>
      <h3>The Morning Coffee Frame</h3>
      <p>An Onn 10.1" Frameo digital frame running PerchFrame Kiosk in <strong>Museum Paper</strong> at <code>115%</code> scale, connected to a backyard BirdNET-Go mic with gentle first-arrival chimes and sunset backlight sleep.</p>
    </div>
    <div class="pf-showcase-meta">
      <span>Onn 10.1" Frameo</span>
      <span>BirdNET-Go</span>
      <span>PaperBIRB + Inky</span>
    </div>
  </div>

  <div class="pf-showcase-card">
    <div>
      <span class="pf-bento-badge">Remote Family Gift</span>
      <h3>The Sister Gift Frame</h3>
      <p>Pre-flashed over WebUSB with <strong>Display Lock (Guest Safe)</strong> and her own local <strong>Frame Timezone</strong>, sharing live backyard birds and recorded songs with family with zero upkeep.</p>
    </div>
    <div class="pf-showcase-meta">
      <span>Pre-Flashed Gift</span>
      <span>Per-Frame Timezone</span>
      <span>Guest Safe</span>
    </div>
  </div>

  <div class="pf-showcase-card">
    <div>
      <span class="pf-bento-badge">Study Desk · Zero Glare</span>
      <h3>Battery E-Ink Field Guide</h3>
      <p>A wireless 7.5" TRMNL / Inky panel running the clock-free <strong>E-Ink Duo</strong> reel — crisp 1-bit dithering that only refreshes when a new species lands in the yard.</p>
    </div>
    <div class="pf-showcase-meta">
      <span>TRMNL / Inky</span>
      <span>Smart HTTP 304</span>
      <span>Classic + Inky</span>
    </div>
  </div>
</div>

## Quick Start

Multi-OS OCI images (**FreeBSD + Linux**, `amd64` & `arm64`) are published via [Daemonless](https://daemonless.io) (and installable in one click via [Fjord](https://github.com/daemonless/fjord)) — the exact same command runs natively on both operating systems:

=== "Podman / Docker (FreeBSD & Linux)"

    ```sh
    podman run -d --name perchframe --restart always -p 8082:8082 \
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

Then open **`http://<your-host>:8082`** (or **`https://<your-host>:8082/flash/`** to USB-flash an Android frame directly from your browser). *(Tip: swap `-p 8082:8082` for `--network host` if you want multicast mDNS Android auto-discovery instead of clicking `+ Use This Server` in `/flash/`.)*

<div class="pf-section-hdr">
  <div class="pf-eyebrow">Open-Source Ecosystem &amp; Friends</div>
  <h2>Built alongside great backyard &amp; self-hosted projects</h2>
  <p>PerchFrame stands on the shoulders of the open-source birding community and pairs seamlessly with our sister projects.</p>
</div>

<div class="pf-bento">
  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Backyard Bird Displays &amp; Stations</span>
      <h3>Fellow Birding &amp; Frame Projects</h3>
      <ul class="pf-eco-list">
        <li><a href="https://arnegiacomo.dev/fugleramme/"><strong>Fugleramme</strong></a> (<a href="https://github.com/arnegiacomo/fugleramme">GitHub</a>) — Norwegian open-source BirdNET picture frame and the home of the 1,500+ vintage 1800s botanical cutouts in Classic Cuts.</li>
        <li><a href="https://github.com/veteranbv/inky-bird"><strong>Inky-Bird</strong></a> — Raspberry Pi &amp; Pimoroni Inky bird display and creator of the hand-illustrated naturalist plates in Inky Plates.</li>
        <li><a href="https://github.com/tphakala/birdnet-go"><strong>BirdNET-Go</strong></a> &amp; <a href="https://github.com/Nachtzuster/BirdNET-Pi"><strong>BirdNET-Pi</strong></a> — Real-time acoustic bird identification engines that give PerchFrame its ears.</li>
        <li><a href="https://github.com/immichFrame/ImmichFrame"><strong>ImmichFrame</strong></a> — Turn those same Android Frameo displays into a self-hosted family photo frame for Immich.</li>
      </ul>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Sister Projects</span>
      <h3>From the Same Workshop</h3>
      <ul class="pf-eco-list">
        <li><a href="https://paperbirb.perchframe.org"><strong>PaperBIRB</strong></a> (<a href="https://github.com/ahze/PaperBIRB">GitHub</a>) — Open MIT cut-paper vector bird illustrations, seasonal perches, and weather props built for screens and e-ink.</li>
        <li><a href="https://daemonless.io"><strong>Daemonless</strong></a> (<a href="https://github.com/daemonless">GitHub</a>) — Native FreeBSD and multi-OS OCI container images (including <code>ghcr.io/daemonless/perchframe</code> and <code>birdnet-go</code>) running without a Linux VM.</li>
        <li><a href="https://github.com/daemonless/fjord"><strong>Fjord</strong></a> — Single-binary web app store and compose stack manager for deploying PerchFrame, BirdNET-Go, and self-hosted stacks on FreeBSD and Linux.</li>
      </ul>
    </div>
  </div>
</div>

<div class="pf-cta-banner" markdown>
## See PerchFrame in action right now

Explore Gallery, feed the squirrel in Shadowbox, replay calls in Journal, and build a custom reel in Frame Studio — right inside your browser with zero setup.

<div class="pf-ctas" style="margin-bottom:0" markdown>
[Launch Live Demo](demo/){ .md-button .md-button--primary }
[Open WebUSB Flasher](flash/){ .md-button }
[Start-to-Finish Guide](getting-started.md){ .md-button }
[Hardware Guide](hardware-guide.md){ .md-button }
</div>
</div>
