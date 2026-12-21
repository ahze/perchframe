# Hardware Guide

Whether you are trying PerchFrame for free in your browser today, putting a dedicated **countertop bird frame** in your kitchen, or pre-flashing a frame for family across the country, every PerchFrame setup has three simple parts.

---

## 1. The 3-Part Mental Model: Ears, Brain & Face

| Part | Role | Options |
| :--- | :--- | :--- |
| **1. The Ears** *(Bird Source)* | Listens to birds outside and identifies species | **BirdNET-Go** *(recommended)*, **BirdNET-Pi**, a **BirdWeather PUC** (yours or a nearby public station), **Frigate NVR**, or **built-in Demo Yard** *(zero hardware needed on day one)* |
| **2. The Brain** *(PerchFrame Server)* | Turns detections into artwork, field notes, weather & E-Ink renders | Single static binary or container (`ghcr.io/daemonless/perchframe`) on **FreeBSD** or **Linux** (Raspberry Pi, mini-PC, NAS, or home server, ~30 MB RAM, zero external database) |
| **3. The Face** *(Your Displays)* | Shows today's visitors in your kitchen, study, or living room | **Android Photo Frame** (Onn, Pexar, Akimart, Aeezo, flashed over WebUSB), **Android Tablet** (Fire, Lenovo, Samsung), **TRMNL / Pimoroni Inky E-Ink**, or a **Wall TV** |

> **Don't own a microphone yet?** Start with **Demo Yard** or enter a nearby public **BirdWeather** station ID during First-Run Setup so you can test your display hardware before mounting an outdoor mic.

---

## 2. Deep Dive: Android Photo Frames & Tablets

Most Wi-Fi digital photo frames running the **Frameo** app are actually fanless, wall-powered Android displays with built-in kickstands and wall-mount keyholes, which makes them more practical for 24/7 AC wall power than old tablets with aging batteries. However, **the internal chipset and Android version matter**.

<div class="shot-grid">
  <figure class="shot-card">
    <img src="images/frame-gallery.webp" alt="10.1-inch Frameo frame running PerchFrame Gallery view" loading="lazy" />
    <figcaption>10.1" Frameo display running PerchFrame Kiosk in Gallery view with live arrival notifications.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-shadowbox.webp" alt="10.1-inch Frameo frame running PerchFrame Shadowbox oak tree" loading="lazy" />
    <figcaption>PaperBIRB Shadowbox oak tree view rendered on the frame's IPS panel.</figcaption>
  </figure>
  <figure class="shot-card">
    <img src="images/frame-journal.webp" alt="10.1-inch Frameo frame running PerchFrame Field Journal" loading="lazy" />
    <figcaption>Touch-friendly Field Journal with recorded call playback and field notes.</figcaption>
  </figure>
</div>

### The 3-Rule Buyer's Checklist

1. **Insist on Android 10 / 11 / 13+ (`Allwinner A133`, `Rockchip RK3566`, or `RK3326` Android 11):**
   - Photo frames do not ship with Google Play Store, so their factory `Android System WebView` never auto-updates.
   - **Android 11 / 13** frames (like the Walmart Onn 10.1" and Pexar) ship with a modern Chromium `v100+` WebView that renders PerchFrame's live reels, PaperBIRB SVGs, and `130%` scaling smoothly out of the box.
   - **Avoid older Android 6.0 / 8.1 frames (`Rockchip RK3126` / `Allwinner A33`):** Those ultra-cheap boards ship with a frozen 2016–2018 WebView (`v44–v61`) that cannot run modern web apps without root/WebView replacement.
2. **Stick to the Frameo Ecosystem (or Stock Android Tablets):**
   - Frameo-based frames expose USB ADB directly inside Frameo via **`Settings → About → Beta Program → ADB Access`** (no swipe-down shade required), while standard Android tablets use **`Settings → About tablet → Build number (7×) → USB debugging`**.
3. **Bring Your Own Data-Capable USB Cable (USB-C or Micro-USB):**
   - Nearly every USB cable bundled inside a digital photo frame box is **charge-only** (missing the `D+`/`D-` data wires), and some models (like the Onn 10" White `SKU 100147212`, which uses **Micro-USB**) do not include a USB cable at all. Use any real phone/laptop USB data cable for the one-time 10-second flash at [perchframe.org/flash/](flash/), then plug the frame back into its included `5V/2A` wall power adapter.

### Brand-by-Brand Compatibility Matrix

| Brand / Model | Typical Price | Status | Chipset / ADB Notes |
| :--- | :---: | :---: | :--- |
| **Walmart Onn 10.1" Wi-Fi Frameo** *(Standard & Ambient Light, USB-C)* | ~$59–$69 retail *(~$35–$45 sale / open-box)* | **Tested (Recommended)** | **Allwinner A133 · Android 11/13 · 16GB · Speaker.** Enable `Frameo Settings → About → Beta Program → ADB Access` → WebUSB flashes in 10s. |
| **Walmart Onn 10" Wi-Fi Frameo White** *(`SKU 100147212`, Model `107K`, Micro-USB)* | ~$39–$59 | **Tested (Recommended)** | **Rockchip RK3326 · Android 11 · WebView `v106` · 1GB RAM / 16GB · `1280×800` · Micro-USB (no USB cable in box; bring a Micro-USB data cable).** Flashes cleanly over WebUSB; display panel looks slightly crisper than the newer USB-C revision. |
| **Pexar by Lexar (`10.1"` & `11"` 2K Anti-Glare Frameo)** | ~$89–$139 | **Compatible (Matte Screen)** | **Modern Android · Anti-glare matte IPS.** Enable ADB via Frameo `Settings → About → Beta Program → ADB Access`. |
| **Akimart / Aeezo / NexFoto / Dragon Touch / ARZOPA** *(`10.1"`–`15.6"` Frameo)* | ~$45–$99 | **Compatible (Verify Android 10+)** | Enable ADB via Frameo `Settings → About → Beta Program → ADB Access` (or `Build number 7×`). **Check specs/About for Android 10+** (`A133`/`RK3566`); return/skip older `RK3126` Android 6.0 revisions. |
| **Denver PFF Series (`10.1"` / `15.6"` Frameo, EU/UK)** | ~€55–€110 | **Compatible (Android 10+ models)** | Widely available European Frameo hardware; verify recent **Android 10+** revision rather than legacy Android 6.0 stock. |
| **Google Pixel Tablet** *(with Charging Speaker Dock)* | ~$279–$399 | **Compatible (Docked Tablet)** | **Android 15/16 · Magnetic speaker dock · Battery Defender (80% charge cap).** Installs `perchframe-kiosk.apk` with zero legacy SDK warning and fills the full 16:10 display edge-to-edge. |
| **Lenovo Tab M8 / M9 / M10 & Smart Tab** *(with Charging Dock)* | ~$45–$75 refurb / ~$99 new | **Compatible** | **Stock Android + Google Play** (auto-updating WebView). Pair with Lenovo's `CD-100` pogo-pin countertop dock or a 3D-printed wall frame. |
| **Amazon Fire HD 8 / HD 10** *(`2020+` · Fire OS 7 / 8)* | ~$35–$65 sale / refurb | **Compatible** | Enable `Settings → Device Options → About Fire Tablet → Serial Number (7×) → USB Debugging` and flash via [perchframe.org/flash/](flash/). |
| **Samsung Galaxy Tab A7 Lite / A9 / A9+** | ~$60–$119 | **Compatible** | Auto-updating WebView + built-in **Protect Battery (`80%` max charge limit)** in Samsung One UI Settings for safe 24/7 plug-in use. |
| **Uhale ("Whale") / VPhoto / BiuFrame** | ~$39–$59 | **Partial / Caution** | Android underneath, but many boards run Android 6.0/8.1 or disable USB device data lines (requiring FAT32 MicroSD APK sideloading instead of WebUSB). |
| **Aura / Nixplay / Skylight / Pix-Star / Cozyla Cloud** | $99–$299 | **No (Locked Cloud)** | Closed cloud ecosystems with locked bootloaders/watchdogs and no supported APK sideloading. |

---

## 3. Other Great Display Tiers (E-Ink & Wall TVs)

### Zero-Glare E-Ink Panels
- **TRMNL 7.5" (`800×480` 1-bit battery e-ink, ~$129):** Point TRMNL's Custom Server URI (`BYOS`) at your PerchFrame server. PerchFrame's **E-Ink Duo** reel omits live clocks and returns `HTTP 304 Not Modified` on quiet wakeups so the panel only redraws when a new bird arrives, extending battery life.
- **Raspberry Pi Zero 2 W + Pimoroni Inky Impression (`7.3"` or `13.3"` Spectra 6 full-color e-ink):** Pair in one command via PerchFrame's generated `/api/frames/<id>/setup.sh` script.

### Living-Room TV or Existing iPad
- Any iPad, Mac/PC monitor, or smart TV browser can open `http://<your-server>:8082/?frame=living-room` with **TV Art Mode (Framed Mat)** and **Non-Touch Kiosk (Hide Dock)** enabled.

---

## 4. Room, Mounting & Pre-Flashing Recipes

- **Kitchen Countertop:** Set theme to **Museum Paper** or **Forest Dark**, enable **UI Scale `115%`** for 8-foot glanceability while making morning coffee, and set **Night Schedule** to dim at `Sunset + 30m` and wake at `Sunrise - 15m`.
- **Onn 10.1" Ambient Light Model:** If your Onn frame has a rear accent LED ring, **short-press the physical power button on the back once** to cycle the rear LED off while leaving the front screen on.
- **Shadowbox / Wood Mat Frame:** For wall mounting, pair a slim right-angle USB-C power cable with an IKEA `SANNAHED` or `RIBBA` deep shadowbox frame and enable **Framed Mat** in Frame Studio.
- **Pre-Flashing a Frame for Family:**
  1. In **`Yard → Frames → + Add Frame`**, create a profile (e.g. `frame=sisters-kitchen`), set **Frame Timezone** to their local timezone so their clock and `Sunset–Sunrise` schedule follow *their* sun, and enable **Display Lock (Guest Safe)**.
  2. Open [perchframe.org/flash/](flash/) on your desk, pre-fill your server URL (`?frame=sisters-kitchen`) and their timezone, and click **Connect & Flash Frame** before boxing it up.
  3. When they plug into wall power, PerchFrame Kiosk prompts once for home Wi-Fi and immediately begins showing live backyard birds.

---

## 5. BirdNET-Go Tuning Tips for the Best Display UX

- **Set Latitude, Longitude & Timezone in BirdNET-Go:** PerchFrame reads your station coordinates automatically to power **Backyard Weather**, **Sunrise/Sunset** backlight schedules, and **eBird CSV** exports with zero duplicate configuration.
- **Filter Road or HVAC False Positives:** Under **Yard → Settings → Minimum Match Confidence**, choose **`70%+`** (or **`80%+`**) to keep low-confidence background noise off your wall frames while preserving full raw history in BirdNET-Go. If one specific species chronically false-triggers, tap that bird on PerchFrame and click **Hide Species** to add it to **Ignored Species** (restorable anytime in one click).
