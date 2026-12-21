<script lang="ts">
  import { fade } from 'svelte/transition';
  import type { MediaStyle, SpeciesFacts, SpeciesSummary, StateResponse } from '../lib/types';
  import { fetchSpeciesFacts, formatTemp, handleBirdImgError, weatherGlyph } from '../lib/api';
  import { photoUrlForStyle, resolveViewArtwork, skyPhase } from '../lib/sky';
  import PaperBird from '../lib/components/PaperBird.svelte';

  interface Props {
    state: StateResponse;
    index: number;
    clockText: string;
    dateText: string;
    dockHidden: boolean;
    modalOpen?: boolean;
    celebrateBird?: string;
    playingUrl: string;
    isPlaying: boolean;
    onStep: (delta: number) => void;
    onJump: (i: number) => void;
    onPlay: (url: string) => void;
    onOpenModal: (sp: SpeciesSummary) => void;
  }

  let {
    state: data,
    index,
    clockText,
    dateText,
    dockHidden,
    modalOpen = false,
    celebrateBird = '',
    playingUrl,
    isPlaying,
    onStep,
    onJump,
    onPlay,
    onOpenModal
  }: Props = $props();

  let startX: number | null = null;
  let pointerId: number | null = null;
  let dragX = $state(0);
  let dragging = $state(false);
  let propOffset = $state(0);
  let digestOpen = $state(false);
  let facts = $state<SpeciesFacts | null>(null);
  let randomStyle = $state<MediaStyle | null>(null);
  let randomLayout = $state<'centered' | 'field_guide' | 'yard_stats'>('field_guide');

  const LAYOUT_POOL: Array<'centered' | 'field_guide' | 'yard_stats'> = ['centered', 'field_guide', 'yard_stats'];

  let current = $derived(data.species[index] ?? null);
  let resolvedArt = $derived(resolveViewArtwork(data, 'gallery'));
  let activeStyle = $derived(
    resolvedArt.mode === 'random' && randomStyle && resolvedArt.packs.includes(randomStyle)
      ? randomStyle
      : resolvedArt.primary
  );
  let activePhotoUrl = $derived(
    current ? photoUrlForStyle(current.photo_url, activeStyle, resolvedArt.packs) : ''
  );
  let galleryLayout = $derived(
    data.frame.gallery_layout === 'random' ? randomLayout : (data.frame.gallery_layout ?? 'centered')
  );
  let hasSidePanel = $derived((galleryLayout === 'field_guide' || galleryLayout === 'yard_stats') && Boolean(current));
  let sky = $derived(skyPhase(data.local_hour, data.weather));
  let activePlaying = $derived(Boolean(current?.audio_url && playingUrl === current.audio_url && isPlaying));
  let showDigestChip = $derived(data.species_today > 0 && data.local_hour >= 6 && data.local_hour <= 13);

  let hourlyMax = $derived(Math.max(1, ...data.hourly));
  let recentVisitors = $derived(data.species.slice(0, galleryLayout === 'yard_stats' ? 4 : 3));

  let peakHourLabel = $derived.by(() => {
    let best = 0;
    let bestVal = 0;
    data.hourly.forEach((v, i) => {
      if (v > bestVal) {
        bestVal = v;
        best = i;
      }
    });
    if (bestVal === 0) return '--';
    return `${best % 12 || 12}${best >= 12 ? 'p' : 'a'}`;
  });

  let lastBirdKey = '';
  let lastMode = '';
  let lastLayoutMode = '';
  let lastPoolKey = '';
  $effect(() => {
    const k = current?.common_name ?? '';
    const mode = resolvedArt.mode;
    const lmode = data.frame.gallery_layout ?? 'centered';
    const pool = resolvedArt.packs;
    const poolKey = pool.join(',');
    if (k !== lastBirdKey || mode !== lastMode || lmode !== lastLayoutMode || poolKey !== lastPoolKey) {
      lastBirdKey = k;
      lastMode = mode;
      lastLayoutMode = lmode;
      lastPoolKey = poolKey;
      propOffset = 0;
      if (mode === 'random' && pool.length > 0) {
        const candidates = pool.length > 1 && randomStyle ? pool.filter((s) => s !== randomStyle) : pool;
        randomStyle = candidates[Math.floor(Math.random() * candidates.length)];
      } else {
        randomStyle = null;
      }
      if (lmode === 'random') {
        const lcand = LAYOUT_POOL.filter((l) => l !== randomLayout);
        randomLayout = lcand[Math.floor(Math.random() * lcand.length)];
      }
    }
  });

  $effect(() => {
    if (!hasSidePanel || !current) {
      facts = null;
      return;
    }
    const name = current.common_name;
    const sci = current.scientific_name || '';
    let cancelled = false;
    void fetchSpeciesFacts(name, sci).then((res) => {
      if (!cancelled) facts = res;
    });
    return () => {
      cancelled = true;
    };
  });

  function handlePointerDown(e: PointerEvent) {
    if ((e.target as HTMLElement)?.closest('button, a, nav, .caption, .digest-card, .side-panel')) return;
    // Never hijack taps in the bottom dock zone
    if (typeof window !== 'undefined' && e.clientY > window.innerHeight - 110) return;
    startX = e.clientX;
    pointerId = e.pointerId;
    dragX = 0;
    dragging = true;
    try {
      (e.currentTarget as HTMLElement).setPointerCapture(e.pointerId);
    } catch {
      // Ignore capture errors on older WebViews
    }
  }

  function handlePointerMove(e: PointerEvent) {
    if (!dragging || startX === null || e.pointerId !== pointerId) return;
    dragX = Math.max(-160, Math.min(160, e.clientX - startX));
  }

  function finishSwipe(e: PointerEvent) {
    if (!dragging || startX === null || e.pointerId !== pointerId) return;
    const dx = e.clientX - startX;
    dragging = false;
    startX = null;
    pointerId = null;
    dragX = 0;
    if (Math.abs(dx) >= 45) {
      onStep(dx < 0 ? 1 : -1);
    } else if (
      Math.abs(dx) < 10 &&
      activeStyle === 'paperbirb' &&
      (data.frame.props_mode === 'fun' || data.frame.props_mode === 'fun_only') &&
      (typeof window === 'undefined' || e.clientY <= window.innerHeight - 110)
    ) {
      // Tap-to-cycle Photo Booth prop mode (only on the bird stage, never in the dock zone)
      propOffset += 1;
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    if (modalOpen) return;
    const tag = (e.target as HTMLElement | null)?.tagName;
    if (tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT') return;
    if (e.key === 'ArrowRight') onStep(1);
    else if (e.key === 'ArrowLeft') onStep(-1);
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<section
  class="gallery"
  class:is-photo={activeStyle === 'photo'}
  class:dock-hidden={dockHidden}
  class:tv-mat={Boolean(data.frame.tv_mat)}
  class:has-panel={hasSidePanel}
  aria-label="Bird Gallery"
  onpointerdown={handlePointerDown}
  onpointermove={handlePointerMove}
  onpointerup={finishSwipe}
  onpointercancel={finishSwipe}
>
  {#if current}
    <div
      class="drag-wrap"
      style:transform={dragging ? `translateX(${dragX * 0.35}px)` : 'translateX(0px)'}
      style:transition={dragging ? 'none' : 'transform 0.25s ease'}
    >
      {#key `${current.common_name}:${activeStyle}`}
        {#if activeStyle === 'paperbirb'}
          <div class={`backdrop paperbirb sky-${sky}`} transition:fade={{ duration: 380 }}>
            <PaperBird
              src={activePhotoUrl}
              alt={current.common_name}
              speciesName={current.common_name}
              propsMode={data.frame.props_mode}
              weather={data.weather}
              localHour={data.local_hour}
              {propOffset}
              hero={true}
            />
          </div>
        {:else if activeStyle === 'classic'}
          <div class={`backdrop classic sky-${sky}`} transition:fade={{ duration: 380 }}>
            <img
              class="classic-bird"
              src={activePhotoUrl}
              alt={current.common_name}
              draggable="false"
              onerror={handleBirdImgError}
            />
          </div>
        {:else}
          <img
            class="backdrop"
            class:illustrated={activeStyle === 'illustrated'}
            class:photo={activeStyle === 'photo'}
            transition:fade={{ duration: 380 }}
            src={activePhotoUrl}
            alt={current.common_name}
            draggable="false"
            onerror={handleBirdImgError}
          />
        {/if}
      {/key}
    </div>
  {/if}
  <div class="scrim"></div>

  {#if celebrateBird}
    <div class="life-celebration" aria-live="polite">
      <div class="life-banner">★ New Life Bird! {celebrateBird}: First time in your yard!</div>
      {#each Array.from({ length: 14 }, (_, i) => i) as idx}
        <span
          class="feather"
          style:left={`${6 + ((idx * 7) % 88)}%`}
          style:animation-delay={`${(idx % 5) * 0.14}s`}
        ></span>
      {/each}
    </div>
  {/if}

  {#if digestOpen && data.species.length > 0}
    <div class="digest-card" role="region" aria-label="Morning Chorus Digest">
      <div class="digest-hdr">
        <h3>Morning Chorus Digest</h3>
        <button type="button" class="digest-close" onclick={() => (digestOpen = false)} aria-label="Close digest">✕</button>
      </div>
      <div class="digest-kpis">
        <div><strong>{data.species_today}</strong><span>Species</span></div>
        <div><strong>{data.detections_today}</strong><span>Calls</span></div>
        <div><strong>{peakHourLabel}</strong><span>Peak</span></div>
      </div>
      <div class="digest-foot">
        Top visitor: <strong>{data.species[0].common_name}</strong> ({data.species[0].count}×)
      </div>
    </div>
  {/if}

  <button class="tap-zone prev" aria-label="Previous bird" onclick={() => onStep(-1)}></button>
  <button class="tap-zone next" aria-label="Next bird" onclick={() => onStep(1)}></button>

  <header class="top-bar">
    <div class="top-left">
      <div class="status-pill">
        <span class="live-dot" style:background={data.birdnet_online ? '#4ade80' : '#f59e0b'}></span>
        {#if data.birdnet_online}
          <span>Listening · {data.species_today} species · {data.detections_today} calls today</span>
        {:else}
          <span>Connecting to backyard microphone...</span>
        {/if}
      </div>
      {#if data.is_yesterday_fallback}
        <span class="status-pill subtle">From yesterday · waiting for dawn chorus</span>
      {/if}
      {#if showDigestChip}
        <button type="button" class="status-pill chip-btn" onclick={() => (digestOpen = !digestOpen)}>
          ☀ Morning Digest
        </button>
      {/if}
    </div>

    <div class="clock-box">
      <div class="clock-row">
        {#if data.weather.available}
          <span class="weather-chip">
            <span>{weatherGlyph(data.weather.icon)}</span>
            <strong>{formatTemp(data.weather.temp_f, data.temp_unit, data.weather.temp_c)}</strong>
            <span class="cond">{data.weather.condition}</span>
          </span>
        {/if}
        <span class="clock-time">{clockText}</span>
      </div>
      <div class="clock-sub">
        {dateText}
        {#if data.weather.available && data.weather.sunrise && data.weather.sunset}
          · ☀ {data.weather.sunrise} / {data.weather.sunset}
        {/if}
      </div>
    </div>
  </header>

  <div class="bottom-bar">
    {#if current}
      <div
        class="caption"
        role="button"
        tabindex="0"
        onclick={() => onOpenModal(current)}
        onkeydown={(e) => e.key === 'Enter' && onOpenModal(current)}
      >
        {#if current.is_life_bird || current.is_rare || (current.from_yesterday && !data.is_yesterday_fallback) || (current.is_critter && data.frame.critter_mode !== 'show')}
          <div class="meta-row">
            {#if current.is_life_bird}
              <span class="meta-tag gold">★ New Life Bird!</span>
            {:else if current.is_rare}
              <span class="meta-tag rare">✦ Uncommon Visitor</span>
            {:else if current.from_yesterday && !data.is_yesterday_fallback}
              <span class="meta-tag">From yesterday</span>
            {/if}
            {#if current.is_critter && data.frame.critter_mode !== 'show'}
              <span class="meta-tag critter">✦ Yard Critter</span>
            {/if}
          </div>
        {/if}
        <h1 class="bird-name">{current.common_name}</h1>
        {#if current.scientific_name}
          <div class="bird-sci">{current.scientific_name}</div>
        {/if}
        <div class="bird-meta">
          {[
            current.last_source,
            current.last_time,
            `${current.max_confidence}% match`,
            `${current.count}×`
          ]
            .filter(Boolean)
            .join(' · ')}
        </div>
        {#if current.blurb}
          <p class="bird-blurb">{current.blurb}</p>
        {/if}
      </div>

      <div class="actions">
        {#if data.frame.has_audio !== false && current.audio_url}
          <button
            class="play-pill"
            class:playing={activePlaying}
            onclick={(e) => {
              e.stopPropagation();
              onPlay(current.audio_url!);
            }}
          >
            <span class="eq"><span></span><span></span><span></span></span>
            <span>{activePlaying ? 'Playing...' : 'Play Call'}</span>
          </button>
        {/if}
        <div class="dots">
          {#each data.species.slice(0, 10) as _, i}
            <button
              class="dot"
              class:active={i === index}
              aria-label={`Slide ${i + 1}`}
              onclick={(e) => {
                e.stopPropagation();
                onJump(i);
              }}
            ></button>
          {/each}
        </div>
      </div>
    {:else}
      <div class="caption">
        <h1 class="bird-name">Listening to the yard...</h1>
        <div class="bird-sci">Waiting for the next backyard visitor</div>
      </div>
    {/if}
  </div>

  {#if hasSidePanel && current}
    <aside class="side-panel" aria-label={galleryLayout === 'field_guide' ? 'Field Guide' : 'Yard Activity'}>
      {#if galleryLayout === 'field_guide'}
        <div class="sp-head">
          <span class="sp-eyebrow">Field Guide</span>
          {#if facts?.family}
            <span class="sp-tag">{facts.family}</span>
          {:else if facts?.ebird}
            <span class="sp-tag">{facts.ebird}</span>
          {/if}
        </div>

        <div class="sp-grid">
          <div class="sp-fact">
            <div class="sp-k">Habitat</div>
            <div class="sp-v">{facts?.habitat || 'Backyards & woods'}</div>
          </div>
          <div class="sp-fact">
            <div class="sp-k">Diet</div>
            <div class="sp-v">{facts?.diet || 'Seeds & insects'}</div>
          </div>
          <div class="sp-fact">
            <div class="sp-k">Size</div>
            <div class="sp-v">{facts?.size || (facts?.conservation || 'Local visitor')}</div>
          </div>
          <div class="sp-fact">
            <div class="sp-k">Season</div>
            <div class="sp-v">{facts?.season || 'Regional'}</div>
          </div>
        </div>

        {#if facts?.song}
          <div class="sp-card">
            <div class="sp-k">Song &amp; Call</div>
            <div class="sp-text">{facts.song}</div>
          </div>
        {/if}

        {#if facts?.note || current.blurb}
          <div class="sp-card sp-note">
            <div class="sp-k">Field Note</div>
            <div class="sp-text">{facts?.note || current.blurb}</div>
          </div>
        {/if}
      {:else}
        <div class="sp-head">
          <span class="sp-eyebrow">Yard Activity</span>
          {#if facts?.ebird || current.species_code}
            <span class="sp-tag">{facts?.ebird || current.species_code}</span>
          {/if}
        </div>

        <div class="sp-grid">
          <div class="sp-fact">
            <div class="sp-k">Calls Today</div>
            <div class="sp-v sp-big">{current.count}×</div>
          </div>
          <div class="sp-fact">
            <div class="sp-k">Peak Match</div>
            <div class="sp-v sp-big">{current.max_confidence}%</div>
          </div>
          <div class="sp-fact">
            <div class="sp-k">Last Mic</div>
            <div class="sp-v">{current.last_source || 'Backyard'}</div>
          </div>
          <div class="sp-fact">
            <div class="sp-k">Peak Hour</div>
            <div class="sp-v">{peakHourLabel}</div>
          </div>
        </div>

        <div class="sp-card">
          <div class="sp-k">Today's Chorus</div>
          <div class="sp-spark" aria-hidden="true">
            {#each data.hourly as count, hr}
              <div
                class="sp-bar"
                class:now={hr === data.local_hour}
                style:height={`${Math.max(10, Math.round((count / hourlyMax) * 100))}%`}
              ></div>
            {/each}
          </div>
        </div>
      {/if}

      {#if recentVisitors.length > 1}
        <div class="sp-recent">
          <div class="sp-k">Recent Visitors</div>
          <div class="sp-list">
            {#each recentVisitors as sp, i}
              <button
                type="button"
                class="sp-row"
                class:active={i === index}
                onclick={() => onJump(i)}
              >
                <span class="sp-rname">{sp.common_name}</span>
                <span class="sp-rmeta">{sp.count}× · {sp.last_time || `${sp.max_confidence}%`}</span>
              </button>
            {/each}
          </div>
        </div>
      {/if}

      {#if data.frame.has_audio !== false && current.audio_url}
        <button
          type="button"
          class="sp-play"
          class:playing={activePlaying}
          onclick={() => onPlay(current.audio_url!)}
        >
          <span class="eq"><span></span><span></span><span></span></span>
          <span>{activePlaying ? 'Playing Call...' : 'Play Recorded Call'}</span>
        </button>
      {/if}
    </aside>
  {/if}
</section>

<style>
  .gallery {
    position: absolute;
    inset: 0;
    background: #080a0b;
    overflow: hidden;
    touch-action: pan-y;
    cursor: grab;
  }

  .gallery.tv-mat {
    border: 24px solid #171b19;
    box-shadow: inset 0 0 0 2px rgba(255, 255, 255, 0.08), inset 0 0 36px rgba(0, 0, 0, 0.55);
  }

  :global(body.theme-paper) .gallery.tv-mat {
    border-color: #f4efe6;
    box-shadow: inset 0 0 0 2px rgba(24, 37, 30, 0.14), inset 0 0 24px rgba(24, 37, 30, 0.14);
  }

  .meta-tag.rare {
    background: rgba(91, 33, 182, 0.8);
    border-color: rgba(196, 181, 253, 0.55);
    color: #ede9fe;
  }

  .gallery:active {
    cursor: grabbing;
  }

  .backdrop {
    position: absolute;
    inset: -3%;
    width: 106%;
    height: 106%;
    object-fit: cover;
    object-position: center 42%;
    animation: fadein 0.8s ease, kenburns 24s ease-in-out infinite alternate;
  }

  :global(body.native-kiosk) .backdrop {
    inset: 0;
    width: 100%;
    height: 100%;
    animation: fadein 0.35s ease;
  }

  .backdrop.illustrated {
    object-fit: contain;
    inset: 0;
    width: 100%;
    height: 100%;
    padding: 44px 24px 116px;
    box-sizing: border-box;
    background: radial-gradient(circle at 50% 45%, #232826 0%, #0f1213 78%);
    filter: drop-shadow(0 18px 42px rgba(0, 0, 0, 0.55));
    animation: fadein 0.6s ease;
  }

  :global(body.theme-paper) .backdrop.illustrated {
    background: radial-gradient(circle at 50% 45%, #f5efe2 0%, #e5dcc9 80%);
    filter: drop-shadow(0 14px 32px rgba(24, 37, 30, 0.22));
  }

  :global(body.native-kiosk) .backdrop.illustrated,
  :global(body.native-kiosk) .backdrop.classic,
  :global(body.native-kiosk) .gallery.has-panel .backdrop.photo {
    filter: none !important;
  }

  .drag-wrap {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
  }

  .backdrop.classic {
    inset: 0;
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 52px 24px 148px;
    background: radial-gradient(circle at 50% 45%, #232a26 0%, #101413 78%);
  }

  :global(body.theme-paper) .backdrop.classic {
    background: radial-gradient(circle at 50% 45%, #f5efe2 0%, #e4dac6 80%);
  }

  .classic-bird {
    position: relative;
    z-index: 2;
    max-width: min(620px, 82vw);
    max-height: 100%;
    object-fit: contain;
    pointer-events: none;
    filter: drop-shadow(0 16px 32px rgba(0, 0, 0, 0.45));
  }

  .backdrop.paperbirb {
    object-fit: contain;
    inset: 0;
    width: 100%;
    height: 100%;
    padding: 0;
    background: radial-gradient(circle at 50% 42%, #243832 0%, #121a18 75%);
    transition: background 0.8s ease;
  }

  .backdrop.paperbirb.sky-dawn {
    background: radial-gradient(circle at 50% 42%, #4a303a 0%, #1d1a24 74%);
  }
  .backdrop.paperbirb.sky-day {
    background: radial-gradient(circle at 50% 42%, #243832 0%, #121a18 74%);
  }
  .backdrop.paperbirb.sky-golden {
    background: radial-gradient(circle at 50% 44%, #4f3721 0%, #1b1512 74%);
  }
  .backdrop.paperbirb.sky-twilight {
    background: radial-gradient(circle at 50% 40%, #242947 0%, #0f1220 75%);
  }

  :global(body.theme-paper) .backdrop.paperbirb.sky-dawn {
    background: radial-gradient(circle at 50% 42%, #f9e4d8 0%, #ebd6d2 74%);
  }
  :global(body.theme-paper) .backdrop.paperbirb.sky-day {
    background: radial-gradient(circle at 50% 42%, #f5f0e5 0%, #e4decb 74%);
  }
  :global(body.theme-paper) .backdrop.paperbirb.sky-golden {
    background: radial-gradient(circle at 50% 44%, #f8e5c4 0%, #e7cca6 74%);
  }
  :global(body.theme-paper) .backdrop.paperbirb.sky-twilight {
    background: radial-gradient(circle at 50% 40%, #d8dceb 0%, #bec4db 75%);
  }

  @keyframes fadein {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }

  @keyframes kenburns {
    from {
      transform: scale(1) translate(0%, 0%);
    }
    to {
      transform: scale(1.06) translate(-1.2%, -0.8%);
    }
  }

  .scrim {
    position: absolute;
    inset: 0;
    background: linear-gradient(
      180deg,
      rgba(8, 11, 12, 0.5) 0%,
      rgba(8, 11, 12, 0) 24%,
      rgba(8, 11, 12, 0.06) 52%,
      rgba(8, 11, 12, 0.88) 100%
    );
    pointer-events: none;
  }

  :global(body.theme-paper) .gallery:not(.is-photo) .scrim {
    background: linear-gradient(
      180deg,
      rgba(244, 239, 228, 0.45) 0%,
      rgba(244, 239, 228, 0) 24%,
      rgba(244, 239, 228, 0) 60%,
      rgba(244, 239, 228, 0.85) 100%
    );
  }

  .tap-zone {
    position: absolute;
    top: 86px;
    bottom: 180px;
    width: 14%;
    background: transparent;
    border: none;
    z-index: 4;
    cursor: pointer;
  }
  .tap-zone.prev {
    left: 0;
  }
  .tap-zone.next {
    right: 0;
  }

  .top-bar {
    position: absolute;
    top: 24px;
    left: 30px;
    right: 30px;
    display: flex;
    justify-content: space-between;
    align-items: flex-start;
    gap: 16px;
    z-index: 5;
  }

  :global(body.native-kiosk) .top-bar {
    left: 44px;
  }

  .status-pill {
    display: inline-flex;
    align-items: center;
    gap: 9px;
    padding: 8px 15px;
    border-radius: 999px;
    background: rgba(10, 14, 15, 0.58);
    border: 1px solid rgba(255, 255, 255, 0.14);
    backdrop-filter: blur(12px);
    color: #f3f1ec;
    font-size: 13px;
    font-weight: 600;
  }

  .clock-box {
    text-align: right;
    color: #f8f6f1;
    padding: 8px 14px;
    border-radius: 18px;
    background: rgba(10, 14, 15, 0.56);
    border: 1px solid rgba(255, 255, 255, 0.14);
    backdrop-filter: blur(12px);
    text-shadow: 0 2px 12px rgba(0, 0, 0, 0.5);
  }

  .clock-row {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 14px;
  }

  .weather-chip {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 6px 12px;
    border-radius: 999px;
    background: rgba(10, 14, 15, 0.56);
    border: 1px solid rgba(255, 255, 255, 0.14);
    backdrop-filter: blur(10px);
    font-size: 14px;
  }

  .weather-chip .cond {
    opacity: 0.8;
    font-size: 12px;
  }

  .clock-time {
    font-size: 32px;
    font-weight: 300;
    letter-spacing: -0.02em;
    line-height: 1;
  }

  .clock-sub {
    font-size: 13px;
    color: rgba(248, 246, 241, 0.8);
    margin-top: 5px;
    font-weight: 500;
  }

  .bottom-bar {
    position: absolute;
    left: 34px;
    right: 34px;
    bottom: 84px;
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    gap: 24px;
    z-index: 5;
    transition: bottom 0.35s ease;
  }

  .gallery.dock-hidden .bottom-bar {
    bottom: 32px;
  }

  .caption {
    max-width: 72%;
    cursor: pointer;
  }

  .meta-row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    margin-bottom: 10px;
  }

  .bird-name {
    margin: 0;
    font-family: var(--serif);
    font-size: 54px;
    font-weight: 700;
    line-height: 1.04;
    color: #fff;
    text-shadow: 0 4px 26px rgba(0, 0, 0, 0.7);
  }

  .bird-sci {
    margin-top: 6px;
    font-family: var(--serif);
    font-style: italic;
    font-size: 21px;
    color: rgba(243, 241, 236, 0.82);
    text-shadow: 0 2px 14px rgba(0, 0, 0, 0.65);
  }

  .bird-meta {
    margin-top: 6px;
    font-size: 13px;
    font-weight: 600;
    letter-spacing: 0.01em;
    color: rgba(243, 241, 236, 0.72);
    text-shadow: 0 2px 12px rgba(0, 0, 0, 0.6);
  }

  .bird-blurb {
    margin: 10px 0 0;
    font-size: 15px;
    line-height: 1.45;
    color: rgba(243, 241, 236, 0.84);
    max-width: 640px;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .actions {
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 12px;
  }

  .play-pill {
    display: inline-flex;
    align-items: center;
    gap: 12px;
    padding: 14px 22px;
    border-radius: 999px;
    border: none;
    background: rgba(255, 255, 255, 0.94);
    color: #101914;
    font-size: 16px;
    font-weight: 700;
    cursor: pointer;
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.45);
  }

  .play-pill.playing {
    background: #4ade80;
    color: #062111;
  }

  .eq {
    display: inline-flex;
    align-items: flex-end;
    gap: 3px;
    height: 16px;
  }

  .eq span {
    width: 3px;
    height: 6px;
    border-radius: 2px;
    background: currentColor;
  }

  .play-pill.playing .eq span {
    animation: eq 0.65s ease-in-out infinite alternate;
  }
  .play-pill.playing .eq span:nth-child(2) {
    animation-delay: 0.15s;
  }
  .play-pill.playing .eq span:nth-child(3) {
    animation-delay: 0.3s;
  }

  @keyframes eq {
    from {
      height: 4px;
    }
    to {
      height: 16px;
    }
  }

  .top-left {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
    align-items: center;
  }

  .status-pill.subtle {
    font-size: 12px;
    opacity: 0.9;
  }

  .status-pill.chip-btn {
    cursor: pointer;
    background: rgba(245, 196, 81, 0.22);
    border-color: rgba(245, 196, 81, 0.48);
    color: #fef3c7;
  }

  .life-celebration {
    position: absolute;
    inset: 0;
    pointer-events: none;
    z-index: 15;
    overflow: hidden;
  }

  .life-banner {
    position: absolute;
    top: 84px;
    left: 50%;
    transform: translateX(-50%);
    padding: 12px 22px;
    border-radius: 999px;
    background: linear-gradient(135deg, #f5c451, #f59e0b);
    color: #231404;
    font-weight: 800;
    font-size: 15px;
    box-shadow: 0 12px 34px rgba(245, 196, 81, 0.42);
    white-space: nowrap;
    max-width: calc(100% - 32px);
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .feather {
    position: absolute;
    top: -24px;
    width: 12px;
    height: 24px;
    border-radius: 50% 50% 50% 50% / 70% 70% 30% 30%;
    background: linear-gradient(180deg, #f5c451, #4ade80);
    opacity: 0.9;
    animation: feather-fall 3s ease-in forwards;
  }

  @keyframes feather-fall {
    0% {
      transform: translateY(-20px) rotate(0deg);
      opacity: 1;
    }
    100% {
      transform: translateY(100vh) translateX(50px) rotate(260deg);
      opacity: 0;
    }
  }

  .digest-card {
    position: absolute;
    right: 30px;
    top: 96px;
    width: 290px;
    max-width: calc(100% - 32px);
    z-index: 12;
    padding: 16px 18px;
    border-radius: 20px;
    background: var(--surface);
    border: 1px solid var(--border);
    box-shadow: 0 18px 46px rgba(0, 0, 0, 0.45);
    color: var(--text);
  }

  .gallery.has-panel .digest-card {
    right: 382px;
  }

  .digest-hdr {
    display: flex;
    justify-content: space-between;
    align-items: center;
    margin-bottom: 10px;
  }

  .digest-hdr h3 {
    margin: 0;
    font-family: var(--serif);
    font-size: 18px;
  }

  .digest-close {
    width: 32px;
    height: 32px;
    border-radius: 50%;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    cursor: pointer;
  }

  .digest-kpis {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 8px;
    margin-bottom: 10px;
  }

  .digest-kpis div {
    background: var(--surface-2);
    border-radius: 12px;
    padding: 8px;
    text-align: center;
  }

  .digest-kpis strong {
    display: block;
    font-family: var(--serif);
    font-size: 20px;
    color: var(--accent);
  }

  .digest-kpis span {
    font-size: 11px;
    color: var(--muted);
  }

  .digest-foot {
    font-size: 12px;
    color: var(--muted);
  }

  .dots {
    display: flex;
    gap: 2px;
  }

  .dot {
    width: 28px;
    height: 36px;
    padding: 0;
    border: none;
    background: transparent;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .dot::after {
    content: '';
    width: 8px;
    height: 8px;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.35);
    transition: width 0.25s, background 0.25s;
  }

  .dot.active::after {
    width: 22px;
    background: #fff;
  }

  :global(body.theme-paper) .gallery:not(.is-photo) .status-pill,
  :global(body.theme-paper) .gallery:not(.is-photo) .clock-box,
  :global(body.theme-paper) .gallery:not(.is-photo) .weather-chip {
    background: rgba(251, 248, 241, 0.84);
    border-color: rgba(24, 37, 30, 0.16);
    color: var(--text);
    text-shadow: none;
  }

  :global(body.theme-paper) .gallery:not(.is-photo) .clock-sub {
    color: var(--muted);
  }

  :global(body.theme-paper) .gallery:not(.is-photo) .status-pill.chip-btn {
    background: rgba(217, 119, 6, 0.15);
    border-color: rgba(180, 83, 9, 0.35);
    color: #78350f;
  }

  :global(body.theme-paper) .gallery:not(.is-photo) .bird-name {
    color: var(--text);
    text-shadow: 0 1px 12px rgba(255, 255, 255, 0.7);
  }

  :global(body.theme-paper) .gallery:not(.is-photo) .bird-sci,
  :global(body.theme-paper) .gallery:not(.is-photo) .bird-meta,
  :global(body.theme-paper) .gallery:not(.is-photo) .bird-blurb {
    color: var(--muted);
    text-shadow: none;
  }

  :global(body.theme-paper) .gallery:not(.is-photo) .meta-tag:not(.emerald):not(.gold):not(.rare):not(.critter) {
    background: rgba(251, 248, 241, 0.86);
    border-color: rgba(24, 37, 30, 0.16);
    color: var(--text);
  }

  :global(body.theme-paper) .gallery:not(.is-photo) .dot::after {
    background: rgba(24, 37, 30, 0.25);
  }

  :global(body.theme-paper) .gallery:not(.is-photo) .dot.active::after {
    background: var(--accent);
  }

  /* Field Guide & Yard Stats side panel (1280x800+ landscape frames) */
  .gallery.has-panel .backdrop.paperbirb,
  .gallery.has-panel .backdrop.illustrated,
  .gallery.has-panel .backdrop.classic {
    padding-right: 356px;
    box-sizing: border-box;
  }

  .gallery.has-panel .backdrop.photo {
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: contain;
    object-position: center;
    padding: 72px 376px 176px 32px;
    box-sizing: border-box;
    background: radial-gradient(circle at 36% 45%, #232826 0%, #0f1213 78%);
    filter: drop-shadow(0 18px 40px rgba(0, 0, 0, 0.52));
    animation: fadein 0.6s ease;
  }

  :global(body.theme-paper) .gallery.has-panel .backdrop.photo {
    background: radial-gradient(circle at 36% 45%, #f5efe2 0%, #e5dcc9 80%);
    filter: drop-shadow(0 14px 30px rgba(24, 37, 30, 0.22));
  }

  .gallery.has-panel .tap-zone.next {
    right: 364px;
  }

  .gallery.has-panel .bottom-bar {
    right: 382px;
  }

  .gallery.has-panel .caption {
    max-width: 100%;
  }

  .gallery.has-panel .actions {
    display: none;
  }

  .side-panel {
    position: absolute;
    top: 96px;
    right: 28px;
    bottom: 84px;
    width: 332px;
    z-index: 6;
    display: flex;
    flex-direction: column;
    gap: 11px;
    padding: 16px 16px 14px;
    border-radius: 20px;
    background: rgba(16, 21, 18, 0.78);
    border: 1px solid rgba(255, 255, 255, 0.12);
    backdrop-filter: blur(16px);
    color: #f3f5f3;
    box-shadow: 0 20px 50px rgba(0, 0, 0, 0.42);
    overflow-y: auto;
    transition: bottom 0.35s ease;
  }

  .gallery.dock-hidden .side-panel {
    bottom: 28px;
  }

  .sp-head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .sp-eyebrow {
    font-size: 10.5px;
    font-weight: 800;
    letter-spacing: 0.11em;
    text-transform: uppercase;
    color: #58d68d;
  }

  .sp-tag {
    font-size: 11px;
    font-weight: 700;
    padding: 2px 8px;
    border-radius: 999px;
    background: rgba(255, 255, 255, 0.08);
    color: rgba(243, 245, 243, 0.8);
  }

  .sp-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }

  .sp-fact,
  .sp-card {
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid rgba(255, 255, 255, 0.09);
    border-radius: 12px;
    padding: 8px 10px;
  }

  .sp-k {
    font-size: 10px;
    font-weight: 700;
    letter-spacing: 0.07em;
    text-transform: uppercase;
    color: rgba(210, 222, 214, 0.68);
  }

  .sp-v {
    font-size: 13px;
    font-weight: 600;
    margin-top: 2px;
    line-height: 1.25;
  }

  .sp-v.sp-big {
    font-family: var(--serif);
    font-size: 20px;
    color: #58d68d;
  }

  .sp-text {
    font-size: 12.5px;
    line-height: 1.4;
    margin-top: 3px;
    color: rgba(243, 245, 243, 0.9);
  }

  .sp-note .sp-text {
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .sp-spark {
    display: flex;
    align-items: flex-end;
    gap: 3px;
    height: 36px;
    margin-top: 6px;
  }

  .sp-bar {
    flex: 1;
    border-radius: 3px 3px 1px 1px;
    background: rgba(88, 214, 141, 0.55);
    min-height: 3px;
  }

  .sp-bar.now {
    background: #58d68d;
  }

  .sp-recent {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .sp-list {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .sp-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    width: 100%;
    padding: 7px 10px;
    border-radius: 10px;
    background: rgba(255, 255, 255, 0.05);
    border: 1px solid transparent;
    color: inherit;
    font-size: 12.5px;
    text-align: left;
    cursor: pointer;
  }

  .sp-row:hover,
  .sp-row.active {
    border-color: #58d68d;
    background: rgba(88, 214, 141, 0.12);
  }

  .sp-rname {
    font-weight: 600;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .sp-rmeta {
    font-size: 11px;
    color: rgba(210, 222, 214, 0.72);
    flex-shrink: 0;
  }

  .sp-play {
    margin-top: auto;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 10px;
    width: 100%;
    padding: 11px 16px;
    border-radius: 12px;
    border: none;
    background: #58d68d;
    color: #08170e;
    font-size: 14px;
    font-weight: 700;
    cursor: pointer;
  }

  .sp-play.playing {
    background: #ffffff;
    color: #08170e;
  }

  .sp-play.playing .eq span {
    animation: eq 0.65s ease-in-out infinite alternate;
  }
  .sp-play.playing .eq span:nth-child(2) {
    animation-delay: 0.15s;
  }
  .sp-play.playing .eq span:nth-child(3) {
    animation-delay: 0.3s;
  }

  :global(body.theme-paper) .side-panel {
    background: rgba(255, 252, 246, 0.88);
    border-color: rgba(24, 37, 30, 0.14);
    color: #1c241f;
    box-shadow: 0 18px 42px rgba(24, 37, 30, 0.16);
  }

  :global(body.theme-paper) .sp-eyebrow,
  :global(body.theme-paper) .sp-v.sp-big {
    color: #1d7a47;
  }

  :global(body.theme-paper) .sp-tag {
    background: rgba(24, 37, 30, 0.08);
    color: #3e4d44;
  }

  :global(body.theme-paper) .sp-fact,
  :global(body.theme-paper) .sp-card,
  :global(body.theme-paper) .sp-row {
    background: rgba(24, 37, 30, 0.045);
    border-color: rgba(24, 37, 30, 0.09);
  }

  :global(body.theme-paper) .sp-k,
  :global(body.theme-paper) .sp-rmeta {
    color: #5a675f;
  }

  :global(body.theme-paper) .sp-text {
    color: #243029;
  }

  :global(body.theme-paper) .sp-row:hover,
  :global(body.theme-paper) .sp-row.active {
    border-color: #1d7a47;
    background: rgba(29, 122, 71, 0.1);
  }

  :global(body.theme-paper) .sp-bar {
    background: rgba(29, 122, 71, 0.42);
  }

  :global(body.theme-paper) .sp-bar.now,
  :global(body.theme-paper) .sp-play {
    background: #1d7a47;
    color: #ffffff;
  }

  @media (max-width: 900px) {
    .side-panel {
      display: none;
    }

    .gallery.has-panel .backdrop.paperbirb,
    .gallery.has-panel .backdrop.illustrated,
    .gallery.has-panel .backdrop.classic {
      padding-right: 0;
    }

    .gallery.has-panel .tap-zone.next {
      right: 0;
    }

    .gallery.has-panel .bottom-bar {
      right: 34px;
    }

    .gallery.has-panel .actions {
      display: flex;
    }

    .gallery.has-panel .digest-card {
      right: 30px;
    }
  }

  @media (max-width: 680px) {
    .top-bar {
      top: 14px;
      left: 14px;
      right: 14px;
      flex-direction: column;
      gap: 8px;
    }

    .clock-box {
      text-align: left;
    }

    .clock-row {
      justify-content: flex-start;
    }

    .clock-time {
      font-size: 24px;
    }

    .bottom-bar {
      left: 16px;
      right: 16px;
      bottom: 76px;
      flex-direction: column;
      align-items: flex-start;
      gap: 12px;
    }

    .caption {
      max-width: 100%;
    }

    .bird-name {
      font-size: clamp(28px, 7.5vw, 40px);
    }

    .bird-sci {
      font-size: 16px;
    }

    .actions {
      width: 100%;
      flex-direction: row;
      justify-content: space-between;
      align-items: center;
    }
  }

  :global(body.ui-scaled) .gallery .top-bar {
    top: 16px;
    left: 20px;
    right: 20px;
  }

  :global(body.ui-scaled) .gallery .bottom-bar {
    left: 22px;
    right: 22px;
    bottom: 72px;
  }

  :global(body.ui-scaled) .gallery.dock-hidden .bottom-bar {
    bottom: 20px;
  }

  :global(body.ui-scaled) .gallery.has-panel .bottom-bar {
    right: 356px;
  }
</style>
