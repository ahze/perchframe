<script lang="ts">
  import type { CustomPackInfo, MediaStyle, ThemeMode } from '../lib/types';
  import { FRAME_THEMES } from '../lib/yardTheme';

  interface Props {
    theme: ThemeMode;
    customPacks?: CustomPackInfo[];
    onThemeChange: (next: ThemeMode) => void;
  }

  let { theme, customPacks = [], onThemeChange }: Props = $props();

  interface PackMeta {
    id: MediaStyle;
    name: string;
    badge: string;
    desc: string;
    sourceLabel: string;
    sourceUrl: string;
    extraLabel?: string;
    extraUrl?: string;
  }

  const BUILTIN_PACKS: PackMeta[] = [
    {
      id: 'paperbirb',
      name: 'PaperBIRB',
      badge: 'Vector · MIT',
      desc: 'Layered cut-paper birds with composable weather, time-of-day, and seasonal props.',
      sourceLabel: 'ahze/PaperBIRB',
      sourceUrl: 'https://github.com/ahze/PaperBIRB'
    },
    {
      id: 'classic',
      name: 'Classic Cuts',
      badge: '1,500+ Species · MIT',
      desc: 'Vintage 1800s public-domain ornithological cutouts perched on natural branches.',
      sourceLabel: 'arnegiacomo/fugleramme',
      sourceUrl: 'https://github.com/arnegiacomo/fugleramme'
    },
    {
      id: 'illustrated',
      name: 'Inky Plates',
      badge: '205 Plates · MIT',
      desc: 'Hand-illustrated field-guide plates with callouts and plumage notes, great on e-ink and Museum Paper.',
      sourceLabel: 'veteranbv/inky-bird',
      sourceUrl: 'https://github.com/veteranbv/inky-bird'
    },
    {
      id: 'photo',
      name: 'HD Photos',
      badge: 'Global · CC / PD',
      desc: 'High-resolution wildlife photography fetched on demand and cached locally on disk.',
      sourceLabel: 'iNaturalist',
      sourceUrl: 'https://www.inaturalist.org',
      extraLabel: 'Wikimedia Commons',
      extraUrl: 'https://commons.wikimedia.org'
    }
  ];

  interface SpecimenBird {
    slug: string;
    name: string;
    sci: string;
  }

  const SPECIMENS: SpecimenBird[] = [
    { slug: 'northern-cardinal', name: 'Northern Cardinal', sci: 'Cardinalis cardinalis' },
    { slug: 'blue-jay', name: 'Blue Jay', sci: 'Cyanocitta cristata' },
    { slug: 'american-goldfinch', name: 'American Goldfinch', sci: 'Spinus tristis' },
    { slug: 'black-capped-chickadee', name: 'Black-capped Chickadee', sci: 'Poecile atricapillus' },
    { slug: 'eastern-bluebird', name: 'Eastern Bluebird', sci: 'Sialia sialis' },
    { slug: 'red-bellied-woodpecker', name: 'Red-bellied Woodpecker', sci: 'Melanerpes carolinus' },
    { slug: 'american-robin', name: 'American Robin', sci: 'Turdus migratorius' },
    { slug: 'carolina-wren', name: 'Carolina Wren', sci: 'Thryothorus ludovicianus' }
  ];

  function specimenUrl(bird: SpecimenBird, styleKey: string, width = 520): string {
    const q = new URLSearchParams({
      name: bird.name,
      sci: bird.sci,
      style: styleKey,
      order: styleKey,
      w: String(width)
    });
    return `/api/photo/${bird.slug}.jpg?${q.toString()}`;
  }

  let zoom = $state<{ birdIdx: number; packIdx: number } | null>(null);

  function stepZoomStyle(delta: number) {
    if (!zoom) return;
    const nextPack = (zoom.packIdx + delta + BUILTIN_PACKS.length) % BUILTIN_PACKS.length;
    zoom = { birdIdx: zoom.birdIdx, packIdx: nextPack };
  }

  function stepZoomBird(delta: number) {
    if (!zoom) return;
    const nextBird = (zoom.birdIdx + delta + SPECIMENS.length) % SPECIMENS.length;
    zoom = { birdIdx: nextBird, packIdx: zoom.packIdx };
  }

  function handleKeydown(e: KeyboardEvent) {
    if (!zoom) return;
    if (e.key === 'Escape') {
      zoom = null;
    } else if (e.key === 'ArrowRight') {
      e.preventDefault();
      stepZoomStyle(1);
    } else if (e.key === 'ArrowLeft') {
      e.preventDefault();
      stepZoomStyle(-1);
    } else if (e.key === 'ArrowDown') {
      e.preventDefault();
      stepZoomBird(1);
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      stepZoomBird(-1);
    }
  }
  function handleBack() {
    if (typeof window === 'undefined') return;
    if (window.opener) {
      window.close();
      return;
    }
    if (window.history.length > 1) {
      window.history.back();
    } else {
      const m = window.location.pathname.match(/^(.*\/demo)(?:\/|$)/);
      window.location.href = m ? `${m[1]}/` : '/';
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<div class="showcase-scroll">
  <div class="showcase-wrap">
    <header class="sc-header">
      <div class="sc-title-block">
        <div class="sc-top-nav">
          <button type="button" class="sc-back-btn" onclick={handleBack}>← Back to PerchFrame</button>
          <span class="sc-kicker">PerchFrame Artwork Showcase</span>
        </div>
        <h1>Bird Artwork Styles</h1>
        <p class="sc-lead">
          Compare all four built-in styles side by side across common backyard visitors. You can mix any combination of styles during setup, prioritize fallback order per frame, or pin a specific style to individual slides in Frame Studio.
        </p>
      </div>

      <div class="sc-theme-box">
        <div class="sc-theme-lbl">Preview Wall Theme</div>
        <div class="sc-theme-pills">
          {#each FRAME_THEMES as t (t.id)}
            <button
              type="button"
              class="theme-chip"
              class:active={theme === t.id}
              onclick={() => onThemeChange(t.id)}
            >
              <span class="swatches" aria-hidden="true">
                <span style:background={t.swatches[0]}></span>
                <span style:background={t.swatches[2]}></span>
              </span>
              <span>{t.label}</span>
            </button>
          {/each}
        </div>
      </div>
    </header>

    <section class="pack-cards" aria-label="Built-in artwork packs">
      {#each BUILTIN_PACKS as pack (pack.id)}
        <article class="pack-card">
          <div class="pack-card-top">
            <h2>{pack.name}</h2>
            <span class="pack-badge">{pack.badge}</span>
          </div>
          <p>{pack.desc}</p>
          <div class="pack-links">
            <a href={pack.sourceUrl} target="_blank" rel="noopener noreferrer">{pack.sourceLabel} ↗</a>
            {#if pack.extraUrl && pack.extraLabel}
              <span class="dot">·</span>
              <a href={pack.extraUrl} target="_blank" rel="noopener noreferrer">{pack.extraLabel} ↗</a>
            {/if}
          </div>
        </article>
      {/each}
    </section>

    {#if customPacks.length > 0}
      <section class="custom-banner" aria-label="Installed custom art packs">
        <div class="cb-title">Installed Custom Art Packs ({customPacks.length})</div>
        <div class="cb-list">
          {#each customPacks as cp (cp.id)}
            <span class="cb-pill">
              <strong>{cp.name}</strong> · {cp.species_count} species
              {#if cp.url}
                · <a href={cp.url} target="_blank" rel="noopener noreferrer">Source ↗</a>
              {/if}
            </span>
          {/each}
        </div>
      </section>
    {/if}

    <section class="matrix" aria-label="Side-by-side species comparison">
      {#each SPECIMENS as bird, bIdx (bird.slug)}
        <div class="bird-block">
          <div class="bird-hdr">
            <h3>{bird.name}</h3>
            <span class="sci">{bird.sci}</span>
          </div>
          <div class="tile-grid">
            {#each BUILTIN_PACKS as pack, pIdx (pack.id)}
              <button
                type="button"
                class="art-tile"
                class:paper-stage={pack.id === 'classic' || pack.id === 'illustrated'}
                class:photo-stage={pack.id === 'photo'}
                onclick={() => (zoom = { birdIdx: bIdx, packIdx: pIdx })}
                aria-label={`Inspect ${bird.name} in ${pack.name}`}
              >
                <div class="tile-stage">
                  <img
                    src={specimenUrl(bird, pack.id, 520)}
                    alt={`${bird.name} (${pack.name})`}
                    loading={bIdx < 2 ? 'eager' : 'lazy'}
                  />
                </div>
                <div class="tile-cap">
                  <span>{pack.name}</span>
                  <span class="zoom-hint">Inspect ↗</span>
                </div>
              </button>
            {/each}
          </div>
        </div>
      {/each}
    </section>

    <footer class="sc-footer">
      <div>
        <strong>Bring Your Own Art Pack (<code>pack.json</code>)</strong> — Drop any folder of WebP, SVG, PNG, or JPEG plates into <code>&lt;DATA_DIR&gt;/packs/&lt;pack-id&gt;/</code> (for example public-domain Audubon plates or your own feeder photos) and PerchFrame discovers it automatically with zero code changes.
      </div>
    </footer>
  </div>
</div>

{#if zoom}
  {@const zBird = SPECIMENS[zoom.birdIdx]}
  {@const zPack = BUILTIN_PACKS[zoom.packIdx]}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <div
    class="lightbox"
    role="dialog"
    aria-modal="true"
    aria-label={`${zBird.name} in ${zPack.name}`}
    tabindex="-1"
    onclick={(e) => {
      if (e.target === e.currentTarget) zoom = null;
    }}
  >
    <div class="lb-card">
      <header class="lb-hdr">
        <div>
          <div class="lb-kicker">{zPack.name} · {zPack.badge}</div>
          <div class="lb-title">{zBird.name} <span>{zBird.sci}</span></div>
        </div>
        <div class="lb-actions">
          <div class="lb-style-tabs">
            {#each BUILTIN_PACKS as p, idx (p.id)}
              <button
                type="button"
                class:active={idx === zoom.packIdx}
                onclick={() => {
                  if (zoom) zoom = { birdIdx: zoom.birdIdx, packIdx: idx };
                }}
              >
                {p.name}
              </button>
            {/each}
          </div>
          <button type="button" class="lb-close" onclick={() => (zoom = null)} aria-label="Close preview">✕</button>
        </div>
      </header>

      <div
        class="lb-stage"
        class:paper-stage={zPack.id === 'classic' || zPack.id === 'illustrated'}
        class:photo-stage={zPack.id === 'photo'}
      >
        <button type="button" class="lb-nav prev" onclick={() => stepZoomStyle(-1)} aria-label="Previous style">‹</button>
        <img src={specimenUrl(zBird, zPack.id, 1280)} alt={`${zBird.name} (${zPack.name})`} />
        <button type="button" class="lb-nav next" onclick={() => stepZoomStyle(1)} aria-label="Next style">›</button>
      </div>

      <footer class="lb-ftr">
        <div class="lb-bird-switch">
          <button type="button" onclick={() => stepZoomBird(-1)}>↑ Previous Bird</button>
          <button type="button" onclick={() => stepZoomBird(1)}>↓ Next Bird</button>
        </div>
        <a href={zPack.sourceUrl} target="_blank" rel="noopener noreferrer">View {zPack.sourceLabel} ↗</a>
      </footer>
    </div>
  </div>
{/if}

<style>
  .showcase-scroll {
    width: 100%;
    height: 100%;
    overflow-y: auto;
    overflow-x: hidden;
    background: var(--bg);
    color: var(--text);
  }

  .showcase-wrap {
    max-width: 1360px;
    margin: 0 auto;
    padding: 32px 28px 64px;
    display: flex;
    flex-direction: column;
    gap: 28px;
  }

  .sc-header {
    display: flex;
    align-items: flex-end;
    justify-content: space-between;
    gap: 24px;
    flex-wrap: wrap;
    padding-bottom: 20px;
    border-bottom: 1px solid var(--border);
  }

  .sc-title-block {
    max-width: 680px;
  }

  .sc-top-nav {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
    margin-bottom: 4px;
  }

  .sc-back-btn {
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    border-radius: 999px;
    padding: 5px 12px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
  }

  .sc-back-btn:hover {
    border-color: var(--accent);
    color: var(--accent);
  }

  .sc-kicker {
    font-size: 11px;
    font-weight: 800;
    letter-spacing: 0.14em;
    text-transform: uppercase;
    color: var(--accent);
  }

  h1 {
    margin: 6px 0 10px;
    font-family: var(--serif);
    font-size: 36px;
    line-height: 1.1;
  }

  .sc-lead {
    margin: 0;
    font-size: 15px;
    line-height: 1.55;
    color: var(--muted);
  }

  .sc-theme-box {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .sc-theme-lbl {
    font-size: 12px;
    font-weight: 700;
    color: var(--muted);
  }

  .sc-theme-pills {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .theme-chip {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    padding: 7px 11px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    transition: border-color 0.15s ease, background 0.15s ease;
  }

  .theme-chip:hover {
    border-color: color-mix(in srgb, var(--text) 28%, var(--border));
  }

  .theme-chip.active {
    border-color: var(--accent);
    background: color-mix(in srgb, var(--accent) 15%, var(--surface));
  }

  .swatches {
    display: inline-flex;
    gap: 3px;
  }

  .swatches span {
    width: 10px;
    height: 10px;
    border-radius: 50%;
    border: 1px solid rgba(128, 128, 128, 0.35);
  }

  .pack-cards {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 14px;
  }

  .pack-card {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 16px;
    padding: 16px 18px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .pack-card-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
  }

  .pack-card h2 {
    margin: 0;
    font-size: 17px;
    font-weight: 700;
  }

  .pack-badge {
    font-size: 11px;
    font-weight: 700;
    padding: 3px 8px;
    border-radius: 999px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    color: var(--muted);
  }

  .pack-card p {
    margin: 0;
    font-size: 13px;
    line-height: 1.45;
    color: var(--muted);
    flex: 1;
  }

  .pack-links {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 6px;
    font-size: 12px;
    font-weight: 700;
    margin-top: 2px;
  }

  .pack-links a,
  .cb-pill a,
  .lb-ftr a {
    color: var(--accent);
    text-decoration: none;
  }

  .pack-links a:hover,
  .cb-pill a:hover,
  .lb-ftr a:hover {
    text-decoration: underline;
  }

  .dot {
    color: var(--muted);
  }

  .custom-banner {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 14px;
    padding: 14px 18px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .cb-title {
    font-size: 13px;
    font-weight: 700;
    color: var(--accent);
  }

  .cb-list {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .cb-pill {
    font-size: 12px;
    padding: 5px 10px;
    border-radius: 999px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .matrix {
    display: flex;
    flex-direction: column;
    gap: 24px;
  }

  .bird-block {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 18px;
    padding: 18px 20px 20px;
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .bird-hdr {
    display: flex;
    align-items: baseline;
    gap: 10px;
    flex-wrap: wrap;
  }

  .bird-hdr h3 {
    margin: 0;
    font-family: var(--serif);
    font-size: 22px;
  }

  .bird-hdr .sci {
    font-size: 13px;
    font-style: italic;
    color: var(--muted);
  }

  .tile-grid {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 14px;
  }

  .art-tile {
    border: 1px solid var(--border);
    border-radius: 14px;
    background: var(--surface-2);
    color: var(--text);
    padding: 0;
    overflow: hidden;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    text-align: left;
    transition: transform 0.15s ease, border-color 0.15s ease;
  }

  .art-tile:hover {
    border-color: var(--accent);
    transform: translateY(-2px);
  }

  .tile-stage {
    width: 100%;
    aspect-ratio: 4 / 3;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 14px;
    overflow: hidden;
  }

  .art-tile.paper-stage .tile-stage {
    background: #f5f0e4;
  }

  .art-tile.photo-stage .tile-stage {
    padding: 0;
    background: #0d1210;
  }

  .tile-stage img {
    width: 100%;
    height: 100%;
    object-fit: contain;
    display: block;
  }

  .art-tile.photo-stage .tile-stage img {
    object-fit: cover;
  }

  .tile-cap {
    padding: 9px 12px;
    border-top: 1px solid var(--border);
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 12px;
    font-weight: 700;
  }

  .zoom-hint {
    font-weight: 600;
    color: var(--muted);
    font-size: 11px;
  }

  .art-tile:hover .zoom-hint {
    color: var(--accent);
  }

  .sc-footer {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 14px;
    padding: 16px 20px;
    font-size: 13px;
    line-height: 1.55;
    color: var(--muted);
  }

  .sc-footer strong {
    color: var(--text);
  }

  .sc-footer code {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 12px;
    padding: 2px 5px;
    border-radius: 5px;
    background: var(--surface-2);
    color: var(--text);
  }

  .lightbox {
    position: fixed;
    inset: 0;
    z-index: 260;
    background: rgba(5, 8, 7, 0.84);
    backdrop-filter: blur(12px);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 20px;
  }

  .lb-card {
    width: min(980px, 100%);
    max-height: 92vh;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 20px;
    box-shadow: 0 28px 80px rgba(0, 0, 0, 0.6);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .lb-hdr {
    padding: 16px 20px;
    border-bottom: 1px solid var(--border);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 14px;
    flex-wrap: wrap;
  }

  .lb-kicker {
    font-size: 11px;
    font-weight: 800;
    letter-spacing: 0.1em;
    text-transform: uppercase;
    color: var(--accent);
  }

  .lb-title {
    font-family: var(--serif);
    font-size: 22px;
    font-weight: 700;
  }

  .lb-title span {
    font-family: var(--sans);
    font-size: 13px;
    font-style: italic;
    font-weight: 400;
    color: var(--muted);
    margin-left: 6px;
  }

  .lb-actions {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .lb-style-tabs {
    display: inline-flex;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 3px;
    gap: 3px;
  }

  .lb-style-tabs button {
    border: 0;
    background: transparent;
    color: var(--muted);
    padding: 6px 11px;
    border-radius: 7px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
  }

  .lb-style-tabs button.active {
    background: var(--accent);
    color: var(--accent-ink);
  }

  .lb-close {
    width: 34px;
    height: 34px;
    border-radius: 50%;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
  }

  .lb-stage {
    position: relative;
    flex: 1;
    min-height: 360px;
    max-height: 68vh;
    background: var(--surface-2);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px 64px;
    overflow: hidden;
  }

  .lb-stage.paper-stage {
    background: #f5f0e4;
  }

  .lb-stage.photo-stage {
    background: #0a0d0c;
    padding: 0;
  }

  .lb-stage img {
    max-width: 100%;
    max-height: 62vh;
    object-fit: contain;
    display: block;
  }

  .lb-stage.photo-stage img {
    width: 100%;
    height: 64vh;
    object-fit: contain;
  }

  .lb-nav {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    width: 40px;
    height: 40px;
    border-radius: 50%;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    font-size: 22px;
    line-height: 1;
    cursor: pointer;
    box-shadow: 0 6px 20px rgba(0, 0, 0, 0.35);
  }

  .lb-nav.prev {
    left: 14px;
  }

  .lb-nav.next {
    right: 14px;
  }

  .lb-ftr {
    padding: 12px 20px;
    border-top: 1px solid var(--border);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
    font-size: 13px;
    font-weight: 700;
  }

  .lb-bird-switch {
    display: flex;
    gap: 8px;
  }

  .lb-bird-switch button {
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    border-radius: 8px;
    padding: 6px 11px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
  }

  @media (max-width: 1040px) {
    .pack-cards,
    .tile-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  @media (max-width: 600px) {
    .showcase-wrap {
      padding: 20px 14px 48px;
    }

    h1 {
      font-size: 28px;
    }

    .pack-cards {
      grid-template-columns: 1fr;
    }

    .tile-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 10px;
    }

    .lb-stage {
      padding: 16px 48px;
    }
  }
</style>
