<script lang="ts">
  import type { Detection, MediaStyle, SpeciesFacts, SpeciesSummary, StateResponse } from '../lib/types';
  import { fetchSpeciesFacts, handleBirdImgError } from '../lib/api';
  import { photoUrlForStyle, resolveViewArtwork, thumbUrl } from '../lib/sky';
  import PaperBird from '../lib/components/PaperBird.svelte';

  interface Props {
    state: StateResponse;
    styleOverride?: MediaStyle;
    inReel?: boolean;
    dockHidden?: boolean;
    playingUrl: string;
    isPlaying: boolean;
    audioProgress: number;
    onPlay: (url: string) => void;
    onOpenModal: (sp: SpeciesSummary) => void;
  }

  let { state: data, styleOverride, inReel = false, dockHidden = false, playingUrl, isPlaying, audioProgress, onPlay, onOpenModal }: Props = $props();

  let selectedId = $state<number | null>(null);

  let selected = $derived<Detection | null>(
    (selectedId !== null ? data.detections.find((d) => d.id === selectedId) : null) ?? data.detections[0] ?? null
  );
  let matchedSpecies = $derived.by<SpeciesSummary | null>(() => {
    if (!selected) return null;
    const found = data.species.find((s) => s.common_name === selected.common_name);
    if (found) return found;
    const allForSp = data.detections.filter((d) => d.common_name === selected.common_name);
    const maxConf = allForSp.reduce((m, d) => Math.max(m, d.confidence), selected.confidence);
    return {
      common_name: selected.common_name,
      scientific_name: selected.scientific_name,
      species_code: selected.species_code,
      count: allForSp.length || 1,
      first_heard: selected.timestamp,
      last_heard: selected.timestamp,
      avg_confidence: selected.confidence,
      max_confidence: maxConf,
      last_source: selected.source,
      last_time: selected.time,
      latest_id: selected.id,
      audio_url: selected.audio_url,
      photo_url: selected.photo_url,
      is_life_bird: selected.is_life_bird,
      is_critter: selected.is_critter
    };
  });
  let resolvedArt = $derived(resolveViewArtwork(data, 'journal'));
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
  function journalPhoto(raw: string): string {
    return photoUrlForStyle(raw, activeStyle, resolvedArt.packs);
  }
  let isContainedArt = $derived(
    activeStyle === 'paperbirb' || activeStyle === 'illustrated' || activeStyle === 'classic'
  );
  let activePlaying = $derived(Boolean(selected?.audio_url && playingUrl === selected.audio_url && isPlaying));
  let facts = $state<SpeciesFacts | null>(null);

  $effect(() => {
    if (!selected) {
      facts = null;
      return;
    }
    const name = selected.common_name;
    const sci = selected.scientific_name || '';
    let cancelled = false;
    void fetchSpeciesFacts(name, sci).then((res) => {
      if (!cancelled) facts = res;
    });
    return () => {
      cancelled = true;
    };
  });
  function formatDetTime(det: Detection): string {
    if (det.date && data.today_date && det.date !== data.today_date) {
      return `Prev · ${det.time}`;
    }
    return det.time;
  }
</script>

<section class="journal" class:in-reel={inReel} class:dock-hidden={dockHidden}>
  <div class="hero-card">
    {#if selected}
      <div class="photo-wrap" class:art={isContainedArt} class:plate={activeStyle === 'illustrated' || activeStyle === 'classic'} role="button" tabindex="0" onclick={() => matchedSpecies && onOpenModal(matchedSpecies)} onkeydown={(e) => (e.key === 'Enter' || e.key === ' ') && matchedSpecies && onOpenModal(matchedSpecies)}>
        {#if activeStyle === 'paperbirb'}
          <PaperBird
            src={journalPhoto(selected.photo_url)}
            alt={selected.common_name}
            speciesName={selected.common_name}
            propsMode={data.frame.props_mode}
            weather={data.weather}
            localHour={data.local_hour}
          />
        {:else}
          <img class:contain={isContainedArt} src={journalPhoto(selected.photo_url)} alt={selected.common_name} onerror={handleBirdImgError} />
        {/if}
        <div class="conf-badge">{selected.confidence}% match</div>
        {#if selected.is_life_bird}
          <div class="life-badge">★ New Life Bird!</div>
        {/if}
      </div>
      <div class="hero-body">
        <div class="hero-top">
          <button type="button" class="title-btn" onclick={() => matchedSpecies && onOpenModal(matchedSpecies)}>
            <h1>{selected.common_name}</h1>
            <div class="sci">{selected.scientific_name}</div>
          </button>
          <div class="hero-badges">
            <span class="meta-tag surface">{selected.source} · {formatDetTime(selected)}</span>
            <button type="button" class="action-btn" onclick={() => matchedSpecies && onOpenModal(matchedSpecies)}>
              Calls &amp; Verify
            </button>
          </div>
        </div>
        <p class="blurb">
          {matchedSpecies?.blurb || 'Detected live on your backyard bird station.'}
        </p>
        {#if facts && (facts.habitat || facts.diet || facts.season)}
          <div class="fact-pills">
            {#if facts.habitat}<span class="fact-pill"><strong>Habitat:</strong> {facts.habitat}</span>{/if}
            {#if facts.diet}<span class="fact-pill"><strong>Diet:</strong> {facts.diet}</span>{/if}
            {#if facts.season}<span class="fact-pill"><strong>Season:</strong> {facts.season}</span>{/if}
          </div>
        {/if}
        {#if data.frame.has_audio !== false && selected.audio_url}
          <div class="audio-bar">
            <button class="audio-btn" onclick={() => onPlay(selected.audio_url!)}>
              {activePlaying ? '❚❚' : '▶'}
            </button>
            <div class="progress">
              <div class="fill" style:width={`${activePlaying ? audioProgress : 0}%`}></div>
            </div>
            <span class="audio-lbl">{activePlaying ? 'Playing clip' : 'Recorded call'}</span>
          </div>
        {/if}
      </div>
    {:else}
      <div class="empty">Waiting for backyard detections...</div>
    {/if}
  </div>

  <div class="feed-card">
    <div class="panel-hdr">
      <h2>Field Log</h2>
      <span>{data.detections_today} calls today</span>
    </div>
    <div class="feed-list">
      {#each data.detections.slice(0, inReel ? 6 : 35) as det (det.id)}
        <button
          class="feed-row"
          class:selected={selected?.id === det.id}
          onclick={() => (selectedId = det.id)}
        >
          <img class="thumb" class:contain={isContainedArt} class:plate={activeStyle === 'illustrated' || activeStyle === 'classic'} src={thumbUrl(journalPhoto(det.photo_url), 480)} alt={det.common_name} loading="lazy" decoding="async" onerror={handleBirdImgError} />
          <div class="info">
            <div class="name">{det.common_name}</div>
            <div class="sub">{det.source}</div>
          </div>
          <div class="right">
            <div class="time">{formatDetTime(det)}</div>
            <div class="conf">{det.confidence}%</div>
          </div>
        </button>
      {:else}
        <div class="empty">No calls logged yet today.</div>
      {/each}
    </div>
  </div>
</section>

<style>
  .journal {
    position: absolute;
    inset: 0;
    padding: 22px 26px 86px;
    display: grid;
    grid-template-columns: 1.32fr 1fr;
    gap: 22px;
    background: var(--bg);
    transition: padding-bottom 0.3s ease;
  }

  .journal.dock-hidden {
    padding-bottom: 22px;
  }

  :global(body.native-kiosk) .journal {
    padding-left: 34px;
  }

  .hero-card,
  .feed-card {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 22px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    min-height: 0;
  }

  .photo-wrap {
    position: relative;
    flex: 1 1 0;
    min-height: 110px;
    background: var(--surface-2);
    cursor: pointer;
    overflow: hidden;
  }

  .photo-wrap.art {
    padding: 16px;
  }

  .photo-wrap.plate {
    background: #f5efe2;
  }

  @media (max-width: 700px) {
    .journal:not(.in-reel) {
      grid-template-columns: 1fr;
      overflow-y: auto;
      padding: 14px 14px 86px;
      gap: 14px;
    }

    .journal:not(.in-reel) .hero-card,
    .journal:not(.in-reel) .feed-card {
      overflow: visible;
    }

    .journal:not(.in-reel) .photo-wrap {
      min-height: 220px;
      height: 240px;
      flex: none;
    }
  }

  .photo-wrap img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 25%;
  }

  .photo-wrap img.contain,
  .thumb.contain {
    object-fit: contain;
    object-position: center;
    padding: 2px;
  }

  .conf-badge {
    position: absolute;
    top: 14px;
    right: 14px;
    padding: 6px 12px;
    border-radius: 999px;
    background: rgba(10, 14, 15, 0.76);
    border: 1px solid rgba(255, 255, 255, 0.16);
    color: #4ade80;
    font-weight: 700;
    font-size: 13px;
  }

  .life-badge {
    position: absolute;
    top: 14px;
    left: 14px;
    padding: 6px 12px;
    border-radius: 999px;
    background: rgba(161, 98, 7, 0.9);
    color: #fef9c3;
    font-weight: 800;
    font-size: 13px;
  }

  .hero-body {
    flex-shrink: 0;
    padding: 18px 22px 20px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .hero-top {
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    flex-wrap: wrap;
    gap: 10px;
  }

  .title-btn {
    border: none;
    background: transparent;
    padding: 0;
    text-align: left;
    color: inherit;
    cursor: pointer;
  }

  .title-btn:hover h1 {
    color: var(--accent);
  }

  .hero-badges {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  h1 {
    margin: 0;
    font-family: var(--serif);
    font-size: 32px;
    line-height: 1.08;
  }

  .sci {
    font-family: var(--serif);
    font-style: italic;
    font-size: 16px;
    color: var(--muted);
    margin-top: 2px;
  }

  .blurb {
    margin: 0;
    font-size: 14px;
    line-height: 1.48;
    color: var(--muted);
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .audio-bar {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 14px;
    border-radius: 14px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .audio-btn {
    width: 40px;
    height: 40px;
    border-radius: 50%;
    border: none;
    background: var(--accent);
    color: var(--accent-ink);
    font-size: 15px;
    font-weight: 800;
    cursor: pointer;
    flex-shrink: 0;
  }

  .progress {
    flex: 1;
    height: 6px;
    border-radius: 999px;
    background: var(--border);
    overflow: hidden;
  }

  .fill {
    height: 100%;
    background: var(--accent);
    transition: width 0.12s linear;
  }

  .audio-lbl {
    font-size: 12px;
    color: var(--muted);
    font-weight: 600;
  }

  .panel-hdr {
    padding: 16px 20px 12px;
    border-bottom: 1px solid var(--border);
    display: flex;
    justify-content: space-between;
    align-items: baseline;
  }

  .panel-hdr h2 {
    margin: 0;
    font-size: 13px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--accent);
  }

  .panel-hdr span {
    font-size: 13px;
    color: var(--muted);
    font-weight: 600;
  }

  .feed-list {
    flex: 1;
    overflow-y: auto;
    padding: 10px 12px 16px;
    display: flex;
    flex-direction: column;
    gap: 8px;
    scrollbar-width: thin;
    scrollbar-color: var(--border) transparent;
  }

  .feed-list::-webkit-scrollbar {
    width: 6px;
  }

  .feed-list::-webkit-scrollbar-track {
    background: transparent;
  }

  .feed-list::-webkit-scrollbar-thumb {
    background: var(--border);
    border-radius: 999px;
  }

  .fact-pills {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    margin-bottom: 10px;
  }

  .fact-pill {
    font-size: 11.5px;
    font-weight: 600;
    padding: 4px 10px;
    border-radius: 999px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    color: var(--muted);
  }

  .feed-row {
    width: 100%;
    text-align: left;
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 10px 12px;
    border-radius: 14px;
    background: transparent;
    border: 1px solid transparent;
    color: var(--text);
    cursor: pointer;
  }

  .feed-row.selected {
    background: var(--surface-2);
    border-color: var(--accent);
  }

  .thumb {
    width: 48px;
    height: 48px;
    border-radius: 12px;
    object-fit: cover;
    object-position: center 25%;
    flex-shrink: 0;
    background: var(--surface-2);
  }

  .thumb.plate {
    background: #f5efe2;
    padding: 3px;
    box-sizing: border-box;
  }

  .info {
    flex: 1;
    min-width: 0;
  }

  .name {
    font-family: var(--serif);
    font-size: 17px;
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .sub {
    font-size: 12px;
    color: var(--muted);
    margin-top: 2px;
  }

  .right {
    text-align: right;
    flex-shrink: 0;
  }

  .time {
    font-size: 13px;
    font-weight: 700;
  }

  .conf {
    font-size: 12px;
    color: var(--accent);
    font-weight: 700;
  }

  .empty {
    margin: auto;
    color: var(--muted);
    font-family: var(--serif);
    font-style: italic;
    font-size: 20px;
  }
  .journal.in-reel .feed-list {
    overflow: hidden;
  }

  @media (max-height: 720px) {
    .journal {
      padding: 14px 18px 66px;
      gap: 14px;
    }
    .journal.dock-hidden {
      padding-bottom: 16px;
    }
    .photo-wrap {
      min-height: 92px;
    }
    .photo-wrap.art {
      padding: 10px;
    }
    .hero-body {
      padding: 12px 16px 14px;
      gap: 6px;
    }
    h1 {
      font-size: 24px;
    }
    .sci {
      font-size: 13.5px;
    }
    .blurb {
      font-size: 12.5px;
      line-height: 1.38;
      -webkit-line-clamp: 2;
      line-clamp: 2;
    }
    .fact-pills {
      margin-bottom: 2px;
      max-height: 27px;
      overflow: hidden;
    }
    .fact-pill {
      font-size: 11px;
      padding: 3px 8px;
    }
    .audio-bar {
      padding: 7px 11px;
      gap: 10px;
    }
    .audio-btn {
      width: 32px;
      height: 32px;
      font-size: 13px;
    }
    .panel-hdr {
      padding: 12px 16px 9px;
    }
    .feed-list {
      padding: 8px 10px 10px;
      gap: 5px;
    }
    .feed-row {
      padding: 7px 10px;
      gap: 10px;
    }
    .thumb {
      width: 38px;
      height: 38px;
      border-radius: 10px;
    }
    .name {
      font-size: 15px;
    }
  }

  :global(body.ui-scaled) .journal {
    padding: 14px 18px 68px;
    gap: 14px;
  }

  :global(body.ui-scaled) .journal.dock-hidden {
    padding-bottom: 16px;
  }

  :global(body.ui-scaled) .journal .hero-body {
    padding: 12px 16px 14px;
    gap: 6px;
  }

  :global(body.ui-scaled) .journal h1 {
    font-size: 24px;
  }

  :global(body.ui-scaled) .journal .feed-row {
    padding: 7px 10px;
  }
</style>
