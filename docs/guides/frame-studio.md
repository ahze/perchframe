# Frame Studio & Multi-Slide Reels

Every display in PerchFrame runs a **Reel** — a loop of one or more slides designed on a crisp **12×8 grid** inside **Frame Builder Studio**. You can keep a frame as simple as a single full-screen bird portrait, or mix illustrated field guides, 4-bird strips, the living Shadowbox tree, and your Field Journal into a calm room-by-room broadcast.

Open Studio for any frame under **Yard → Frames → select frame → Open Studio**.

<figure class="doc-shot">
  <img src="../screenshots/studio.png" alt="PerchFrame 12x8 Frame Builder Studio" />
  <figcaption>Frame Builder Studio: Slide Rail on the left, live 12×8 WYSIWYG canvas in the center, and Slide/Widget Inspector on the right.</figcaption>
</figure>

---

## 1. How Reels & Slide Frequency Work

The **Left Slide Rail** controls which slides play on your frame and how often they appear:

- **Playback Order (`In Order` | `Random`):** Play your enabled slides sequentially from top to bottom, or shuffle them on each step.
- **Skip Without Deleting (`Include in Reel`):** Toggle any slide off temporarily while keeping its layout saved for later.
- **Starter Reels (`Starter Reels…`):** Load a pre-built multi-slide template (*Default 4-Slide Ambient Reel*, *E-Ink Duo (Battery Smart)*, *Art Showcase*, or *Dashboard & Live Views*) in one click.
- **Slide Frequency (`Once per loop` | `After every slide` | `Every 2 slides` | `Every 3 slides`):**
  - Out of the box, **Slide #1 (Gallery)** is set to **`After every slide`**, while interactive browse tools (**Journal** and **Species**) stay one tap away in the touch dock instead of cluttering passive wall rotation.
  - That means your frame naturally alternates between a full-screen bird portrait and your ambient views (*Gallery → Field Guide → Gallery → Recent Quartet → Gallery → Shadowbox*) without forcing you to duplicate Slide #1 by hand.
  - Multi-bird slides like **Recent Quartet (`2×2`)** automatically wait until at least 2 species are in your active pool (`min_birds: 2`), and early mornings with 1–3 arrivals blend in yesterday's visitors labeled `Yesterday` so dawn never looks sparse.
  - Each time a repeating single-bird Gallery slide comes back around, PerchFrame advances to a **different species from today's visitors** so back-to-back returns always feel fresh.

---

## 2. How `Bird Hero` Slots Choose Species

`Bird Hero` is the primary bird artwork widget on `12×8` custom slides. Its **`Bird Slot`** setting (`auto` or `1`–`6`) adapts automatically based on how many `Bird Hero` tiles sit on the same slide:

| Layout on Slide | `Bird Slot: auto` Behavior |
| :--- | :--- |
| **Single `Bird Hero` on the slide** *(e.g. Gallery, Field Guide)* | Rotates randomly/sequentially through **all species heard today** across slide cycles (and switches immediately when a live bird call arrives). |
| **Multiple `Bird Hero` tiles on one slide** *(e.g. Last 4 Birds)* | Automatically assigns each tile to the **last *N* unique species heard today in chronological order** (left-to-right, top-to-bottom) so two tiles on the same slide never show duplicate birds. |
| **Pinned `Bird Slot: 1`..`6`** | Always pins that tile to the `#1` most recent unique species, `#2` most recent, and so on. |

> **Field Guide Companion Pairing:** When a `Field Guide` widget sits on the same slide as a single `Bird Hero`, both widgets automatically lock onto the **same bird** so the illustration and its habitat, diet, and natural-history note always match.

---

## 3. Pinning Different Art Packs Per Slide

By default, every slide inherits its frame's artwork setting (`Bird Artwork: Follow Frame`). In the right-hand **Slide** inspector, you can override **Bird Artwork** on individual slides:

- **Slide 1 (Gallery):** `PaperBIRB` (layered vector birds with live weather gear)
- **Slide 2 (Field Guide):** `Inky Plates` (hand-illustrated naturalist plates with plumage notes)
- **Slide 3 (Last 4 Birds):** `Classic Cuts` (1800s vintage ornithological illustrations) or `HD Photos`
- **Custom Pack:** Any drop-in pack installed under `<DATA_DIR>/packs/<id>/`

---

## 4. Built-In Widgets Reference

Click **+ Widget ▾** in the top Studio toolbar to add any of the 9 built-in widgets onto a `12×8` custom slide, then drag corners to resize or switch **Surface** (`Card`, `Glass`, or `Clear / Frameless`):

| Widget | Default Size | Purpose & Key Options |
| :--- | :---: | :--- |
| **Bird Hero** (`bird_hero`) | `6×6` | Bird artwork with optional Common Name, Scientific Name, and Confidence/Time badge (`slot`, `show_name`, `show_sci`, `show_badge`). |
| **Field Guide** (`field_guide`) | `6×3` | Family, Habitat, Diet, Size, Song description, and curated natural-history note (`show_traits`, `show_note`). |
| **Recent Birds Strip** (`bird_strip`) | `12×3` | Horizontal strip of `3`–`6` unique recent species (`start_at`, `count`, `show_time`). |
| **Last Seen Log** (`recent_log`) | `6×3` | Timestamped feed of recent detections (`limit`: `3`/`5`/`8`/`10`, `show_time`). |
| **Hourly Activity** (`hourly_chart`) | `6×2` | Dawn Chorus bar chart of today's call activity by hour (`show_labels`). |
| **Local Weather** (`weather`) | `3×2` | Current temperature (`°F` or `°C`), sky condition, and sunrise/sunset times (`unit`, `show_sun`). |
| **Clock & Date** (`clock`) | `3×2` | Crisp local time (`12h` or `24h`) and weekday/date (`hour24`, `show_date`). *Tip: Omit on battery E-Ink slides so quiet wakeups skip redraws.* |
| **Yard Tally** (`yard_tally`) | `6×1` | Compact footer bar with today's species count, total calls, and optional PerchFrame stamp (`show_brand`). |
| **Yard Header** (`yard_title`) | `6×1` | Yard title and live microphone status dot (`show_status`). |

---

## 5. Custom `widget.json` Plugins

Need a tile showing your backyard weather station, Home Assistant feeder battery, air quality sensor, or solar output? Drop a declarative `widget.json` into `<DATA_DIR>/widgets/<widget-id>/widget.json` (or paste a raw URL into **Studio → + Widget ▾ → Install**):

```json
{
  "id": "feeder-battery",
  "name": "Feeder Cam Battery",
  "author": "Your Yard",
  "version": "1.0.0",
  "description": "Reads battery level from Home Assistant",
  "has_header": true,
  "default_size": { "w": 3, "h": 2 },
  "min_size": { "w": 2, "h": 2 },
  "config_fields": [
    { "key": "ha_token", "label": "HA Long-Lived Token", "type": "secret" }
  ],
  "source": {
    "url": "http://homeassistant.lan:8123/api/states/sensor.bird_feeder_battery",
    "interval_sec": 300,
    "headers": {
      "Authorization": "Bearer {{config.ha_token}}"
    }
  },
  "template": {
    "kicker": "FEEDER CAM",
    "value": "{{data.state}}%",
    "subtitle": "Updated {{data.last_changed}}"
  }
}
```

- **Server-side evaluation:** `perchframed` fetches `source.url` on the backend (avoiding browser CORS issues and keeping private LAN endpoints unreachable from guest tablets) and renders identical output on both live displays and E-Ink panels.
- **Secret redaction:** Any `config_fields` marked `"type": "secret"` and `source.headers` values are never exposed in public `/api/state`, `/api/widgets`, or SSE payloads.
