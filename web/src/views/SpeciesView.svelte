<script lang="ts">
  import type { RangeMode, SpeciesSummary, StateResponse } from '../lib/types';
  import { photoUrlForStyle, resolveViewArtwork, thumbUrl } from '../lib/sky';
  import PaperBird from '../lib/components/PaperBird.svelte';

  interface Props {
    state: StateResponse;
    range: RangeMode;
    onRangeChange: (r: RangeMode) => void;
    onOpenModal: (sp: SpeciesSummary) => void;
  }

  let { state: data, range, onRangeChange, onOpenModal }: Props = $props();

  let resolvedArt = $derived(resolveViewArtwork(data, 'species'));
  let activeStyle = $derived(resolvedArt.primary);
  function speciesPhoto(raw: string): string {
    return photoUrlForStyle(raw, activeStyle, resolvedArt.packs);
  }
  let isContainedArt = $derived(
    activeStyle === 'paperbirb' || activeStyle === 'illustrated' || activeStyle === 'classic'
  );
  let titleLabel = $derived(
    range === 'today' ? "Today's Visitors" : range === '7d' ? 'Past 7 Days' : `Yard Life List (${data.life_list_count})`
  );
</script>

<section class="species-view">
  <header class="header">
    <div>
      <h1>{titleLabel}</h1>
      <p>{data.species.length} unique species · tap any bird to listen, verify, or read field notes</p>
    </div>
    <div class="hdr-right">
      <a class="action-btn" href={`/api/export/ebird.csv?range=${range}`} download>
        Export eBird CSV
      </a>
      <div class="seg">
        <button class:active={range === 'today'} onclick={() => onRangeChange('today')}>Today</button>
        <button class:active={range === '7d'} onclick={() => onRangeChange('7d')}>7 Days</button>
        <button class:active={range === 'all'} onclick={() => onRangeChange('all')}>Life List</button>
      </div>
    </div>
  </header>

  <div class="grid">
    {#each data.species as sp (sp.common_name)}
      <div
        class="card"
        role="button"
        tabindex="0"
        onclick={() => onOpenModal(sp)}
        onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && onOpenModal(sp)}
      >
        <div class="img-stage" class:art={isContainedArt} class:plate={activeStyle === 'illustrated'}>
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
            <img class:contain={isContainedArt} src={thumbUrl(speciesPhoto(sp.photo_url), 480)} alt={sp.common_name} loading="lazy" />
          {/if}
          <div class="count">{sp.count}×</div>
          {#if sp.is_life_bird}
            <div class="life">★ Life Bird</div>
          {:else if sp.is_rare}
            <div class="rare-pill">✦ Uncommon</div>
          {:else if sp.is_critter && data.frame.critter_mode !== 'show'}
            <div class="critter-pill">🐾 Critter</div>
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
        <p>Listening to the yard — check back after dawn or browse the past week.</p>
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
    transition: transform 0.15s ease, border-color 0.15s ease;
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
</style>
