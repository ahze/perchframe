# Themes, Artwork & Backyard Photos

PerchFrame separates **where you manage your yard** from **what each room's screen displays**, so you can browse `Yard` in dark mode on your laptop while a kitchen photo frame glows in warm **Museum Paper** and a bedroom display rests in **Warm Dusk**.

---

## 1. Six Curated Color Palettes

Every display profile (and your own `Yard` browser session) can use any of six palettes tuned for across-the-room legibility:

| Palette | Tone | Best For |
| :--- | :---: | :--- |
| **Clean Light** (`light`) | Crisp daylight white | Bright kitchens, sunrooms, and daytime tablets |
| **Museum Paper** (`paper`) | Warm archival cream | Illustrated plates (`Inky Plates`, `Classic Cuts`), wooden frames, and E-Ink previews |
| **Botanical Sage** (`sage`) | Soft conservatory green | Plant shelves, offices, and calm daytime rooms |
| **Forest Dark** (`dark`) | Deep pine charcoal | Default all-day living-room and countertop displays |
| **Midnight Slate** (`slate`) | Cool night indigo | Desks, studios, and OLED/TV screens |
| **Warm Dusk** (`dusk`) | Candlelit espresso | Bedrooms, hallways, and low-glare evening spaces |

- **Per-Frame Theme:** Set independently on each frame under **Yard → Frames → select frame → Display Theme** (even when **Follow Default** is enabled for reels and artwork!).
- **Your Browser's Yard Theme:** Click the theme pill in the top-right corner of **Yard** (**Auto (System)** or any of the 6 palettes) to style the control center in your current browser without affecting wall frames.

---

## 2. Selecting & Rotating Built-In Art Packs

PerchFrame ships with four MIT / open-access artwork styles (compare them live anytime at `http://<your-server>:8082/artwork` or in the [Interactive Demo](../demo/?view=artwork)):

1. **PaperBIRB (`paperbirb`):** Layered cut-paper SVG birds ([paperbirb.perchframe.org](https://paperbirb.perchframe.org) · [GitHub](https://github.com/ahze/PaperBIRB)) scaled to natural proportions, with optional weather gear (umbrellas in rain, winter scarves in freezing weather, sun hats, dawn coffee mugs) and musical call notes.
2. **Classic Cuts (`classic`):** 1,500+ public-domain 1800s ornithological illustrations perched on botanical branches from [Fugleramme](https://arnegiacomo.dev/fugleramme/) ([GitHub](https://github.com/arnegiacomo/fugleramme)).
3. **Inky Plates (`illustrated`):** 205 hand-illustrated naturalist field-guide plates with plumage callouts and color swatches from [Inky-Bird](https://github.com/veteranbv/inky-bird) — ideal on E-Ink and light paper themes.
4. **HD Photos (`photo`):** High-resolution wildlife photography fetched automatically from iNaturalist and Wikimedia Commons and cached locally on disk.

Under **Yard → Settings → Default Bird Artwork** (or per-frame when **Custom for This Frame** is selected), enable **any combination** of packs and choose how PerchFrame picks among them:

- **Priority Order:** Uses your first enabled pack whenever it covers a bird, falling back cleanly down your list (ending at **HD Photos** for global species coverage) so no visitor ever renders a blank placeholder.
- **Rotate Every N Hours:** Cycles your entire display from one enabled pack to the next on a schedule (e.g., *PaperBIRB* in the morning, *Inky Plates* at midday, *Classic Cuts* in the afternoon).
- **Random Per Bird:** Picks randomly among your enabled packs for each species of the day while keeping the choice stable while you click around.

> **Pre-Cache Yard Art:** Under **Yard → Settings**, click **Pre-cache Yard Art** to download artwork across all enabled packs for every bird on your Life List ahead of time so offline operation and E-Ink renders are instant.

---

## 3. Using Your Own Backyard Bird Photos

Have your own photos of the Northern Cardinal or Blue Jay that visits your feeder? Drop a JPEG, PNG, or WebP into `<DATA_DIR>/custom/` named after the bird's common-name slug:

```text
<DATA_DIR>/custom/
├── northern-cardinal.jpg
├── blue-jay.webp
└── carolina-wren.png
```

- Whenever a frame or slide displays **HD Photos** (or falls back to photos), your personal `<DATA_DIR>/custom/<slug>.{jpg,jpeg,png,webp}` photo **automatically takes top priority** over stock iNaturalist/Wikimedia photography.
- Prefer keeping an entire themed set selectable as its own pack alongside PaperBIRB and Inky Plates? Create a folder under `<DATA_DIR>/packs/<id>/` instead — see [Custom Art Packs (`pack.json`)](../custom-art-packs.md).

---

## 4. PaperBIRB Props, Shadowbox & Backyard Critters

- **PaperBIRB Props (`Off` | `Natural Perches` | `Weather & Fun`):** Control whether PaperBIRB visitors perch on simple natural branches or dress for live backyard weather and time of day.
- **Non-Bird Detections (`Hide` | `Badge` | `Show`):** BirdNET microphones often pick up **Eastern Gray Squirrels**, **Chipmunks**, **Spring Peepers**, or **Coyotes**. Choose per frame whether to hide non-birds completely, tag them with a subtle `Critter` badge, or display them alongside your birds.
- **Shadowbox Easter Egg:** In **Shadowbox**, keep an eye on the ground beneath the backyard tree — if you spot a fallen acorn, try picking it up or tapping around the branches.
