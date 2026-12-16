# Custom Art Packs (`pack.json`)

PerchFrame supports drop-in local art packs so you can add your own bird illustrations, public-domain plates (such as Audubon or John Gould), or personal backyard photography without modifying any code.

## Folder Layout

Place each pack in its own directory under `<DATA_DIR>/packs/<pack-id>/` (for example `/data/packs/my-watercolors/` in Docker/Podman, `./data/packs/my-watercolors/` from source, or `/var/db/perchframe/packs/my-watercolors/` on FreeBSD):

```text
packs/
└── my-watercolors/
    ├── pack.json
    └── birds/
        ├── northern-cardinal.webp
        ├── american-crow.svg
        └── blue-jay.png
```

## `pack.json` Schema

```json
{
  "id": "my-watercolors",
  "name": "Backyard Watercolors",
  "description": "Hand-painted backyard birds",
  "author": "Your Name",
  "license": "CC-BY-4.0",
  "url": "https://example.org/my-watercolors",
  "fit": "contain",
  "background": "paper",
  "recommended_views": ["gallery", "journal", "species"],
  "species": {
    "northern-cardinal": "birds/cardinal-plate-159.webp"
  }
}
```

### Image Matching Order

1. **Explicit `species` map** in `pack.json` (keys matched by common-name slug, common name, scientific-name slug, or scientific name).
2. **Filename convention** in `<pack-dir>/` or `<pack-dir>/birds/`:
   - `<common-name-slug>.{webp,svg,png,jpg,jpeg}` (e.g. `northern-cardinal.webp`)
   - `<scientific-name-slug>.{webp,svg,png,jpg,jpeg}` (e.g. `cardinalis-cardinalis.webp`)

Any species not present in your custom pack automatically falls back to the next enabled pack in your frame's **Bird Artwork** order. Once placed in `<DATA_DIR>/packs/`, custom packs appear automatically in **Yard → Frames → Bird Artwork** and in **Frame Studio → Slide → Bird Artwork** (`pack:<pack-id>`) for per-slide pinning.

## Image Format Recommendations

- **WebP** (~1280–1400 px, quality 85): Best balance of crispness, tiny size (~100–150 KB per plate), and 100% compatibility across Android WebViews, Chrome, Safari, and Firefox.
- **SVG**: Ideal for flat/vector illustrations (like PaperBIRB).
- **Avoid JPEG XL (`.jxl`)**: Chrome and Android WebView dropped `.jxl` support, so `.jxl` files will not render on Android photo frames.
