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
  or <strong>Frigate</strong> and turns live backyard bird detections into a calm, living display with local artwork,
  recorded calls, and field notes on repurposed Android photo frames, wall TVs, and e-ink panels.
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
[Get Started](getting-started.md){ .md-button }
[Flash an Android Frame](flash/){ .md-button }
</div>

<div class="pf-sub-links">
  No cloud accounts · No subscriptions · MIT Licensed on <a href="https://github.com/ahze/perchframe">GitHub</a>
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
      <label for="pf-hs-studio">Frame Studio</label>
      <label for="pf-hs-journal">Field Journal &amp; Audio</label>
      <label for="pf-hs-species">Life List</label>
    </div>
  </div>

  <div class="frame-bezel">
    <div class="pf-bezel-slides">
      <figure class="pf-slide-dark">
        <img src="screenshots/gallery.png" alt="PerchFrame Forest Dark Gallery view displaying a backyard visitor with live weather and call playback" />
        <figcaption><strong>Gallery Portrait:</strong> Readable across the room, with recorded call playback, local weather, and automatic sunset-to-sunrise dimming.</figcaption>
      </figure>
      <figure class="pf-slide-light">
        <img src="screenshots/gallery-light.png" alt="PerchFrame Museum Light Gallery view" />
        <figcaption><strong>6 Color Palettes:</strong> Clean Light, Museum Paper, Botanical Sage, Forest Dark, Midnight Slate, and Warm Dusk, configurable per screen.</figcaption>
      </figure>
      <figure class="pf-slide-studio">
        <img src="screenshots/studio.png" alt="PerchFrame Frame Studio multi-slide reel editor" />
        <figcaption><strong>Frame Studio:</strong> Combine Gallery, Field Guide, Recent Quartet, and Shadowbox into a room reel, or toggle Customize Grid to arrange widgets.</figcaption>
      </figure>
      <figure class="pf-slide-journal">
        <img src="screenshots/journal.png" alt="PerchFrame Field Log Journal with recorded call playback and verify controls" />
        <figcaption><strong>Field Journal:</strong> Tap any detection to replay the recorded call, check confidence, or verify and clean up your backyard log.</figcaption>
      </figure>
      <figure class="pf-slide-species">
        <img src="screenshots/species.png" alt="PerchFrame Today, 7-Day, and Life List species cards" />
        <figcaption><strong>Today, 7-Day &amp; Life List:</strong> Track first-time Life Birds, uncommon visitors, and export your yard list to eBird CSV.</figcaption>
      </figure>
    </div>
  </div>
</div>

<div class="pf-section-hdr">
  <div class="pf-eyebrow">Four Built-In Art Packs</div>
  <h2>Pick an art style per display, or mix them by slide</h2>
  <p>Switch packs below to preview the same species across all four built-in styles, or drop in your own backyard photos.</p>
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
    <p class="pf-art-desc"><strong>PaperBIRB:</strong> 536+ cut-paper vector birds across North America, Europe, and New Zealand (<a href="https://paperbirb.perchframe.org">paperbirb.perchframe.org</a> · MIT) with perches and live weather props.</p>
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
    <p class="pf-art-desc"><strong>Classic Cuts:</strong> 1,500+ public-domain 1800s ornithological illustrations on botanical branches from <a href="https://arnegiacomo.dev/fugleramme/">Fugleramme</a> (MIT).</p>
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
    <p class="pf-art-desc"><strong>Inky Plates:</strong> Illustrated naturalist field plates with plumage notes and color swatches from <a href="https://github.com/veteranbv/inky-bird">Inky-Bird</a> (MIT).</p>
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
    <p class="pf-art-desc"><strong>HD Wildlife Photos:</strong> Wildlife photography from iNaturalist and Wikimedia Commons, with local overrides for your own yard photos.</p>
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
  <div class="pf-eyebrow">Pick Your Path</div>
  <h2>Start with whatever hardware you have today</h2>
  <p>One lightweight server (~30 MB RAM, no external database) drives every screen in the house from the <strong>Manage</strong> dashboard.</p>
</div>

<div class="pf-persona-grid">
  <div class="pf-persona-card">
    <div>
      <span class="pf-bento-badge">Zero Hardware</span>
      <h3>1. Try the Browser Demo</h3>
      <p>Explore Gallery, Shadowbox, Journal, and Frame Studio right now, or run PerchFrame with the built-in <strong>Demo Yard</strong> or a public <strong>BirdWeather</strong> station.</p>
    </div>
    <a class="pf-persona-cta" href="demo/">Launch Live Demo →</a>
  </div>

  <div class="pf-persona-card">
    <div>
      <span class="pf-bento-badge">Android Photo Frames</span>
      <h3>2. Flash a Retail Frameo Frame</h3>
      <p>Plug a $30–$59 Android 10+ Frameo frame (Walmart Onn 10.1", Pexar, Akimart, Aeezo) into USB and flash our tiny kiosk APK from Chrome, Edge, or Brave in 10 seconds.</p>
    </div>
    <a class="pf-persona-cta" href="flash/">Open WebUSB Flasher →</a>
  </div>

  <div class="pf-persona-card">
    <div>
      <span class="pf-bento-badge">TVs · Tablets · E-Ink</span>
      <h3>3. Pair Any Screen or E-Ink Panel</h3>
      <p>Open full-screen on a wall TV or iPad, or connect a <strong>TRMNL</strong> / <strong>Inky Impression</strong> panel with 1-bit or 7-color dithering and <code>HTTP 304</code> battery sleep.</p>
    </div>
    <a class="pf-persona-cta" href="hardware-guide/">Read Hardware Guide →</a>
  </div>
</div>

<div class="pf-section-hdr">
  <div class="pf-eyebrow">On Real Hardware</div>
  <h2>Running on everyday Frameo frames</h2>
  <p>Per-room themes, Day &amp; Night brightness schedules, rear ambient light control, and 1-click Wi-Fi kiosk updates.</p>
</div>

<!-- PHOTO SLOT: Replace or prepend with real Onn 10.1" countertop hero & Frameo-vs-PerchFrame side-by-side photos when captured. -->
<div class="shot-grid">
  <figure class="shot-card">
    <img src="images/frame-gallery.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Gallery view with a live Just Heard American Robin pill" loading="lazy" />
    <figcaption><strong>Gallery Portrait:</strong> A 10.1" Frameo picture frame flashed over WebUSB showing a live arrival pill.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-shadowbox.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Shadowbox oak tree view with perched PaperBIRB birds" loading="lazy" />
    <figcaption><strong>Shadowbox Oak Tree:</strong> Today's visitors perched in PaperBIRB cut-paper art with seasonal props and squirrel hollow.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-journal.webp" alt="10.1-inch Frameo digital picture frame running PerchFrame Field Journal view with audio playback and call log" loading="lazy" />
    <figcaption><strong>Field Journal &amp; Audio:</strong> Split-screen species notes, recorded call playback, and timestamped detections.</figcaption>
  </figure>
</div>

## Quick Start { #quick-start }

Multi-OS OCI images (**FreeBSD + Linux**, `amd64` and `arm64`) are published via [Daemonless](https://daemonless.io). Works identically with `docker` or `podman`:

=== "Docker / Podman"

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

Open **`http://<your-host>:8082`** to finish the 3-step Setup Wizard. For bundled **BirdNET-Go**, **AppJail**, **static binaries**, or **reverse proxies**, see [Get Started](getting-started.md).

<div class="pf-section-hdr">
  <div class="pf-eyebrow">Built With</div>
  <h2>Open-source birding &amp; self-hosting ecosystem</h2>
</div>

<div class="pf-bento">
  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Community Projects</span>
      <h3>Birding &amp; Artwork</h3>
      <ul class="pf-eco-list">
        <li><a href="https://github.com/tphakala/birdnet-go"><strong>BirdNET-Go</strong></a> &amp; <a href="https://github.com/Nachtzuster/BirdNET-Pi"><strong>BirdNET-Pi</strong></a>: Real-time acoustic bird identification engines.</li>
        <li><a href="https://arnegiacomo.dev/fugleramme/"><strong>Fugleramme</strong></a>: Source of the 1,500+ public-domain 1800s botanical cuts in Classic Cuts.</li>
        <li><a href="https://github.com/veteranbv/inky-bird"><strong>Inky-Bird</strong></a>: Creator of the naturalist plates in Inky Plates.</li>
        <li><a href="https://github.com/immichFrame/ImmichFrame"><strong>ImmichFrame</strong></a>: Self-hosted family photo frame client for Android Frameo displays.</li>
      </ul>
    </div>
  </div>

  <div class="pf-bento-card">
    <div>
      <span class="pf-bento-badge">Sister Projects</span>
      <h3>Related Repos</h3>
      <ul class="pf-eco-list">
        <li><a href="https://paperbirb.perchframe.org"><strong>PaperBIRB</strong></a> (<a href="https://github.com/ahze/PaperBIRB">GitHub</a>): MIT-licensed cut-paper vector bird art, perches, and weather props.</li>
        <li><a href="https://daemonless.io"><strong>Daemonless</strong></a> (<a href="https://github.com/daemonless">GitHub</a>): Native FreeBSD and multi-OS OCI container images without a Linux VM.</li>
        <li><a href="https://github.com/daemonless/fjord"><strong>Fjord</strong></a>: Single-binary web app store and compose stack manager for FreeBSD and Linux.</li>
      </ul>
    </div>
  </div>
</div>

<div class="pf-cta-banner" markdown>
## Try it in your browser

Browse Gallery, check Shadowbox, replay calls in Journal, and test Frame Studio with zero setup.

<div class="pf-ctas" style="margin-bottom:0" markdown>
[Launch Live Demo](demo/){ .md-button .md-button--primary }
[Get Started](getting-started.md){ .md-button }
[Open WebUSB Flasher](flash/){ .md-button }
[Hardware Guide](hardware-guide.md){ .md-button }
</div>
</div>
