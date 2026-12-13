<script lang="ts">
  import { fade } from 'svelte/transition';
  import type { SpeciesSummary, StateResponse } from '../lib/types';
  import { weatherGlyph } from '../lib/api';
  import { skyPhase } from '../lib/sky';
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

  let current = $derived(data.species[index] ?? null);
  let activeStyle = $derived(data.active_media_style ?? data.frame.media_style);
  let sky = $derived(skyPhase(data.local_hour, data.weather));
  let activePlaying = $derived(Boolean(current?.audio_url && playingUrl === current.audio_url && isPlaying));
  let showDigestChip = $derived(data.species_today > 0 && data.local_hour >= 8 && data.local_hour <= 11);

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
  $effect(() => {
    const k = current?.common_name ?? '';
    if (k !== lastBirdKey) {
      lastBirdKey = k;
      propOffset = 0;
    }
  });

  function handlePointerDown(e: PointerEvent) {
    if ((e.target as HTMLElement)?.closest('button, a, nav, .caption, .digest-card')) return;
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
  class:dock-hidden={dockHidden}
  class:tv-mat={Boolean(data.frame.tv_mat)}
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
      {#key current.common_name}
        {#if activeStyle === 'paperbirb'}
          <div class={`backdrop paperbirb sky-${sky}`} transition:fade={{ duration: 380 }}>
            <PaperBird
              src={current.photo_url}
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
              src={current.photo_url}
              alt={current.common_name}
              draggable="false"
            />
          </div>
        {:else}
          <img
            class="backdrop"
            class:illustrated={activeStyle === 'illustrated'}
            transition:fade={{ duration: 380 }}
            src={current.photo_url}
            alt={current.common_name}
            draggable="false"
          />
        {/if}
      {/key}
    </div>
  {/if}
  <div class="scrim"></div>

  {#if celebrateBird}
    <div class="life-celebration" aria-live="polite">
      <div class="life-banner">★ New Life Bird! {celebrateBird} — First time ever in your yard!</div>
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
          <span>Reconnecting to BirdNET-Go...</span>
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
            <strong>{data.weather.temp_f}°</strong>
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
        <div class="meta-row">
          {#if current.is_life_bird}
            <span class="meta-tag gold">★ New Life Bird!</span>
          {:else if current.is_rare}
            <span class="meta-tag rare">✦ Uncommon Visitor</span>
          {/if}
          {#if current.is_critter && data.frame.critter_mode !== 'show'}
            <span class="meta-tag critter">🐾 Yard Critter</span>
          {/if}
          <span class="meta-tag emerald">{current.max_confidence}% match</span>
          {#if current.last_source || current.last_time}
            <span class="meta-tag">
              {[current.last_source, current.last_time].filter(Boolean).join(' · ')}
            </span>
          {/if}
          <span class="meta-tag">{current.count}×</span>
        </div>
        <h1 class="bird-name">{current.common_name}</h1>
        {#if current.scientific_name}
          <div class="bird-sci">{current.scientific_name}</div>
        {/if}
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
    object-position: center 26%;
    animation: fadein 0.8s ease, kenburns 24s ease-in-out infinite alternate;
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
    text-shadow: 0 2px 16px rgba(0, 0, 0, 0.65);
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
    max-width: calc(100vw - 32px);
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
    max-width: calc(100vw - 32px);
    z-index: 12;
    padding: 16px 18px;
    border-radius: 20px;
    background: var(--surface);
    border: 1px solid var(--border);
    box-shadow: 0 18px 46px rgba(0, 0, 0, 0.45);
    color: var(--text);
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
</style>
