<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { handleBirdImgError } from '../lib/api';
  import type { MediaStyle, RangeMode, SpeciesSummary, StateResponse } from '../lib/types';
  import { photoUrlForStyle, resolveViewArtwork, thumbUrl } from '../lib/sky';
  import PaperBird from '../lib/components/PaperBird.svelte';

  interface Props {
    state: StateResponse;
    styleOverride?: MediaStyle;
    inReel?: boolean;
    dockHidden?: boolean;
    range: RangeMode;
    onRangeChange: (r: RangeMode) => void;
    onOpenModal: (sp: SpeciesSummary) => void;
  }

  let { state: data, styleOverride, inReel = false, dockHidden = false, range, onRangeChange, onOpenModal }: Props = $props();

  const REEL_PAGE_SIZE = 6;
  let reelTick = $state(Math.floor(Date.now() / 10000));
  let reelPageCount = $derived(Math.max(1, Math.ceil(data.species.length / REEL_PAGE_SIZE)));
  let safeReelPage = $derived(reelTick % reelPageCount);
  let visibleSpecies = $derived(
    inReel ? data.species.slice(safeReelPage * REEL_PAGE_SIZE, (safeReelPage + 1) * REEL_PAGE_SIZE) : data.species
  );

  let reelTimer: ReturnType<typeof setInterval> | null = null;
  onMount(() => {
    reelTick = Math.floor(Date.now() / 10000);
    reelTimer = setInterval(() => {
      if (inReel && reelPageCount > 1) {
        reelTick = Math.floor(Date.now() / 10000);
      }
    }, 10000);
  });
  onDestroy(() => {
    if (reelTimer) clearInterval(reelTimer);
  });

  let resolvedArt = $derived(resolveViewArtwork(data, 'species'));
  let randomStyle = $state<MediaStyle | null>(null);
  let lastArtKey = '';
  $effect(() => {
    const pool = resolvedArt.packs;
    const key = `${resolvedArt.mode}|${pool.join(',')}`;
    if (key !== lastArtKey) {
      lastArtKey = key;
      if (resolvedArt.mode === 'random' && pool.length > 0) {
        const candidates = pool.length > 1 && randomStyle ? pool.filter((s) => s !== randomStyle) : pool;
        randomStyle = candidates[Math.floor(Math.random() * candidates.length)];
      } else {
        randomStyle = null;
      }
    }
  });
  let activeStyle = $derived(
    styleOverride
      ? styleOverride
      : resolvedArt.mode === 'random' && randomStyle && resolvedArt.packs.includes(randomStyle)
        ? randomStyle
        : resolvedArt.primary
  );
  function speciesPhoto(raw: string): string {
    return photoUrlForStyle(raw, activeStyle, resolvedArt.packs);
  }
  let isContainedArt = $derived(
    activeStyle === 'paperbirb' || activeStyle === 'illustrated' || activeStyle === 'classic'
  );
  let titleLabel = $derived(
    range === 'today'
      ? data.is_yesterday_fallback
        ? "Yesterday's Visitors"
        : "Today's Visitors"
      : range === '7d'
        ? 'Past 7 Days'
        : `Yard Life List (${data.life_list_count})`
  );
</script>

<section class="species-view" class:in-reel={inReel} class:dock-hidden={dockHidden}>
  <header class="header">
    <div>
      <h1>{titleLabel}</h1>
      <p>{data.species.length} unique species · tap any bird to listen, verify, or read field notes</p>
    </div>
    <div class="hdr-right">
      {#if inReel}
        {#if reelPageCount > 1}
          <span class="reel-page-pill">Page {safeReelPage + 1} / {reelPageCount}</span>
        {/if}
      {:else}
        <a class="action-btn" href={`/api/export/ebird.csv?range=${range}`} download>
          Export eBird CSV
        </a>
        <div class="seg">
          <button class:active={range === 'today'} onclick={() => onRangeChange('today')}>Today</button>
          <button class:active={range === '7d'} onclick={() => onRangeChange('7d')}>7 Days</button>
          <button class:active={range === 'all'} onclick={() => onRangeChange('all')}>Life List</button>
        </div>
      {/if}
    </div>
  </header>

  <div class="grid">
    {#each visibleSpecies as sp (sp.common_name)}
      <div
        class="card"
        role="button"
        tabindex="0"
        onclick={() => onOpenModal(sp)}
        onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && onOpenModal(sp)}
      >
        <div class="img-stage" class:art={isContainedArt} class:plate={activeStyle === 'illustrated' || activeStyle === 'classic'}>
          {#if activeStyle === 'paperbirb'}
            <PaperBird
              src={thumbUrl(speciesPhoto(sp.photo_url), 480)}
              alt={sp.common_name}
              speciesName={sp.common_name}
              propsMode={data.frame.props_mode}
              weather={data.weather}
              localHour={data.local_hour}
              compact={true}
            />
          {:else}
            <img class:contain={isContainedArt} src={thumbUrl(speciesPhoto(sp.photo_url), 480)} alt={sp.common_name} loading="lazy" decoding="async" onerror={handleBirdImgError} />
          {/if}
          <div class="count">{sp.count}×</div>
          {#if sp.is_life_bird}
            <div class="life">★ Life Bird</div>
          {:else if sp.is_rare}
            <div class="rare-pill">✦ Uncommon</div>
          {:else if sp.from_yesterday && !data.is_yesterday_fallback}
            <div class="yest-pill">Yesterday</div>
          {:else if sp.is_critter && data.frame.critter_mode !== 'show'}
            <div class="critter-pill">✦ Critter</div>
          {/if}
        </div>
        <div class="body">
          <div class="name">{sp.common_name}</div>
          <div class="meta">
            {#if sp.last_source}{sp.last_source} · {/if}
            {#if sp.last_time}{sp.last_time} · {/if}
            Peak {sp.max_confidence}%
          </div>
        </div>
      </div>
    {:else}
      <div class="empty-card">
        <h3>No species in this range yet</h3>
        <p>Listening to the yard. Check back after dawn or browse the past week.</p>
        {#if range === 'today'}
          <button type="button" class="action-btn primary" onclick={() => onRangeChange('7d')}>View Past 7 Days</button>
        {/if}
      </div>
    {/each}
  </div>
</section>

<style>
  .species-view {
    position: absolute;
    inset: 0;
    padding: 22px 26px 86px;
    background: var(--bg);
    display: flex;
    flex-direction: column;
    gap: 16px;
    transition: padding-bottom 0.3s ease;
  }

  .species-view.dock-hidden {
    padding-bottom: 22px;
  }

  :global(body.native-kiosk) .species-view .header {
    padding-left: 20px;
  }

  .reel-page-pill {
    padding: 5px 12px;
    border-radius: 999px;
    background: var(--surface);
    border: 1px solid var(--border);
    font-size: 12px;
    font-weight: 700;
    color: var(--muted);
  }

  .header {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    flex-wrap: wrap;
    gap: 12px;
  }

  h1 {
    margin: 0;
    font-family: var(--serif);
    font-size: clamp(24px, 4vw, 32px);
  }

  p {
    margin: 4px 0 0;
    color: var(--muted);
    font-size: 14px;
  }

  .grid {
    flex: 1;
    overflow-y: auto;
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(230px, 1fr));
    grid-auto-rows: max-content;
    gap: 16px;
    align-content: start;
    padding: 6px 2px 16px;
    scrollbar-width: thin;
    scrollbar-color: var(--border) transparent;
  }

  .card {
    position: relative;
    padding: 0;
    text-align: left;
    border-radius: 20px;
    overflow: hidden;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--text);
    cursor: pointer;
    display: flex;
    flex-direction: column;
    content-visibility: auto;
    contain-intrinsic-size: 260px;
    transition: transform 0.15s ease, border-color 0.15s ease;
  }

  :global(body.native-kiosk) .card {
    transition: none;
  }

  .card:hover {
    border-color: var(--accent);
    transform: translateY(-2px);
  }

  .card:active {
    transform: scale(0.98);
  }

  .img-stage {
    position: relative;
    width: 100%;
    height: 172px;
    flex-shrink: 0;
    background: var(--surface-2);
    overflow: hidden;
    box-sizing: border-box;
  }

  .body {
    width: 100%;
    box-sizing: border-box;
    padding: 12px 15px 14px;
    flex-shrink: 0;
    background: var(--surface);
  }

  .img-stage.art {
    padding: 10px 14px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .img-stage.plate {
    background: #f5efe2;
  }

  .hdr-right {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .rare-pill {
    position: absolute;
    left: 10px;
    top: 10px;
    padding: 3px 9px;
    border-radius: 999px;
    background: rgba(91, 33, 182, 0.86);
    color: #ede9fe;
    font-size: 11px;
    font-weight: 700;
    z-index: 4;
  }

  .critter-pill {
    position: absolute;
    left: 10px;
    top: 10px;
    padding: 3px 9px;
    border-radius: 999px;
    background: rgba(180, 83, 9, 0.85);
    color: #fef3c7;
    font-size: 11px;
    font-weight: 700;
    z-index: 4;
  }

  .yest-pill {
    position: absolute;
    left: 10px;
    top: 10px;
    padding: 3px 9px;
    border-radius: 999px;
    background: rgba(15, 23, 20, 0.78);
    border: 1px solid rgba(255, 255, 255, 0.2);
    color: #dbe4df;
    font-size: 11px;
    font-weight: 700;
    z-index: 4;
  }

  .empty-card {
    grid-column: 1 / -1;
    padding: 36px 20px;
    border-radius: 20px;
    background: var(--surface);
    border: 1px solid var(--border);
    text-align: center;
    color: var(--muted);
  }

  .empty-card h3 {
    margin: 0 0 6px;
    font-family: var(--serif);
    color: var(--text);
  }

  @media (max-width: 600px) {
    .species-view {
      padding: 14px 14px 86px;
    }

    .grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 10px;
    }
  }

  .img-stage img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 22%;
    display: block;
  }

  .img-stage img.contain {
    object-fit: contain;
    object-position: center;
  }

  .count {
    position: absolute;
    top: 12px;
    right: 12px;
    padding: 5px 11px;
    border-radius: 999px;
    background: rgba(10, 14, 15, 0.78);
    border: 1px solid rgba(255, 255, 255, 0.16);
    color: #fff;
    font-size: 13px;
    font-weight: 800;
  }

  .life {
    position: absolute;
    top: 12px;
    left: 12px;
    padding: 5px 10px;
    border-radius: 999px;
    background: rgba(161, 98, 7, 0.9);
    color: #fef9c3;
    font-size: 12px;
    font-weight: 800;
  }

  .name {
    font-family: var(--serif);
    font-size: 18px;
    font-weight: 700;
    line-height: 1.15;
  }

  .meta {
    font-size: 13px;
    color: var(--muted);
    margin-top: 4px;
  }
  .species-view.in-reel .grid {
    overflow: hidden;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    grid-template-rows: repeat(2, minmax(0, 1fr));
    grid-auto-rows: minmax(0, 1fr);
    align-content: stretch;
    padding-bottom: 4px;
  }

  .species-view.in-reel .card {
    height: 100%;
    min-height: 0;
  }

  .species-view.in-reel .img-stage {
    flex: 1;
    min-height: 0;
    height: auto;
  }

  @media (max-width: 720px) {
    .species-view.in-reel .grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
      grid-template-rows: repeat(3, minmax(0, 1fr));
    }
  }

  @media (max-height: 720px) {
    .species-view {
      padding: 14px 18px 66px;
      gap: 10px;
    }
    .species-view.dock-hidden {
      padding-bottom: 16px;
    }
    h1 {
      font-size: clamp(20px, 3vw, 25px);
    }
    p {
      font-size: 12.5px;
      margin-top: 2px;
    }
    .grid {
      gap: 11px;
      padding: 2px 2px 8px;
    }
    .img-stage {
      height: 112px;
    }
    .body {
      padding: 8px 12px 10px;
    }
  }

  :global(body.ui-scaled) .species-view {
    padding: 14px 18px 68px;
    gap: 10px;
  }

  :global(body.ui-scaled) .species-view.dock-hidden {
    padding-bottom: 16px;
  }

  :global(body.ui-scaled) .species-view .grid {
    grid-template-columns: repeat(auto-fill, minmax(190px, 1fr));
    gap: 12px;
  }

  :global(body.ui-scaled) .species-view .img-stage {
    height: 128px;
  }
</style>
