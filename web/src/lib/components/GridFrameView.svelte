<script lang="ts">
  import type { FrameLayout, FrameSlide, GridTile, MediaStyle, RangeMode, SpeciesFacts, SpeciesSummary, StateResponse, TileSurface } from '../types';
  import PaperBird from './PaperBird.svelte';
  import ShadowboxView from '../../views/ShadowboxView.svelte';
  import JournalView from '../../views/JournalView.svelte';
  import SpeciesView from '../../views/SpeciesView.svelte';
  import { fetchSpeciesFacts, formatTemp, handleBirdImgError, weatherGlyph } from '../api';
  import { effectiveSlideRepeatEvery, expandReelPlayback, photoUrlForStyle, resolveViewArtwork } from '../sky';

  interface Props {
    state: StateResponse;
    layout: FrameLayout;
    forcedSlideIdx?: number | null;
    paused?: boolean;
    dockHidden?: boolean;
    tvMat?: boolean;
    focusBird?: string;
    focusSeq?: number;
    clockText: string;
    clock24Text: string;
    dateText: string;
    playingUrl?: string;
    isPlaying?: boolean;
    audioProgress?: number;
    range?: RangeMode;
    onRangeChange?: (r: RangeMode) => void;
    onPlay?: (url: string) => void;
    onNowChange?: (info: { view: string; bird: string }) => void;
    onOpenModal: (species: SpeciesSummary) => void;
  }

  let {
    state: data,
    layout,
    forcedSlideIdx = null,
    paused = false,
    dockHidden = false,
    tvMat = false,
    focusBird = '',
    focusSeq = 0,
    clockText,
    clock24Text,
    dateText,
    playingUrl = '',
    isPlaying = false,
    audioProgress = 0,
    range = 'today',
    onRangeChange = () => {},
    onPlay = () => {},
    onNowChange,
    onOpenModal
  }: Props = $props();

  let topFacts = $state<SpeciesFacts | null>(null);
  let slideIdx = $state(0);

  let baseSlides = $derived.by<FrameSlide[]>(() => {
    const raw: FrameSlide[] =
      layout.slides && layout.slides.length > 0
        ? layout.slides
        : [{ id: 's1', kind: 'custom', name: 'Slide 1', duration_sec: 30, framed_mat: layout.framed_mat, overlay: layout.overlay, tiles: layout.tiles }];
    const active = raw.filter((s) => !s.disabled);
    return active.length > 0 ? active : raw;
  });

  let playbackSteps = $derived(
    expandReelPlayback(baseSlides, layout, {
      speciesCount: data.species.length,
      hideInteractive: Boolean(dockHidden)
    })
  );

  let lastForcedSlideSync = '';
  $effect(() => {
    const f = forcedSlideIdx;
    const total = Math.max(1, playbackSteps.length);
    const syncKey = f === null ? '' : `${f}|${total}`;
    if (f !== null && f >= 0 && syncKey !== lastForcedSlideSync) {
      lastForcedSlideSync = syncKey;
      slideIdx = f % total;
    } else if (f === null) {
      lastForcedSlideSync = '';
    }
  });

  let effectiveStepIdx = $derived(slideIdx % Math.max(1, playbackSteps.length));
  let activeStep = $derived(playbackSteps[effectiveStepIdx] ?? playbackSteps[0]);
  let activeSlide = $derived<FrameSlide>(activeStep.slide);
  let slideCount = $derived(playbackSteps.length);
  let reelOrder = $derived(layout.order === 'random' ? 'random' : 'sequence');
  let effectiveHoldSec = $derived(
    Math.max(5, (activeSlide?.duration_sec && activeSlide.duration_sec > 0 ? activeSlide.duration_sec : data.frame.rotate_sec) || 30)
  );
  let activeSlideKey = $derived(
    forcedSlideIdx !== null || slideCount <= 1
      ? 'single'
      : `${slideIdx % slideCount}:${activeStep.stepKey}:${effectiveHoldSec}:${slideCount}:${reelOrder}`
  );

  let singleSlideTick = $state(0);
  const randomSinceShown = new Map<string, number>();

  $effect(() => {
    if (paused) return;
    const key = activeSlideKey;
    if (key === 'single') {
      slideIdx = 0;
      if (forcedSlideIdx !== null) return;
      const sec = Math.max(12, effectiveHoldSec);
      const iv = setInterval(() => {
        singleSlideTick += 1;
      }, sec * 1000);
      return () => clearInterval(iv);
    }
    const parts = key.split(':');
    const cur = Number(parts[0]) || 0;
    const sec = Math.max(5, Number(parts[2]) || 30);
    const total = Math.max(1, Number(parts[3]) || 1);
    const ord = parts[4];
    const t = setTimeout(() => {
      if (ord === 'random' && total > 1) {
        const curId = playbackSteps[cur]?.slide.id ?? '';
        for (const sl of baseSlides) {
          if (sl.id === curId) {
            randomSinceShown.set(sl.id, 0);
          } else {
            randomSinceShown.set(sl.id, (randomSinceShown.get(sl.id) ?? 0) + 1);
          }
        }
        // Check if any repeating slide has reached its repeat_every cadence
        let dueSlideId = '';
        let bestOverdue = -1;
        if (baseSlides.length >= 3) {
          for (const sl of baseSlides) {
            if (sl.id === curId) continue;
            const ev = effectiveSlideRepeatEvery(sl, layout);
            if (ev <= 0) continue;
            const since = randomSinceShown.get(sl.id) ?? ev;
            if (since >= ev && since - ev > bestOverdue) {
              bestOverdue = since - ev;
              dueSlideId = sl.id;
            }
          }
        }
        if (dueSlideId) {
          const matching = playbackSteps
            .map((st, idx) => (st.slide.id === dueSlideId ? idx : -1))
            .filter((idx) => idx >= 0);
          slideIdx = matching[Math.floor(Math.random() * matching.length)] ?? (cur + 1) % total;
        } else {
          const nonRepeatPool = baseSlides
            .filter((sl) => sl.id !== curId && effectiveSlideRepeatEvery(sl, layout) === 0)
            .map((sl) => playbackSteps.findIndex((st) => st.slide.id === sl.id))
            .filter((idx) => idx >= 0);
          const diffPool = playbackSteps
            .map((st, idx) => (st.slide.id !== curId ? idx : -1))
            .filter((idx) => idx >= 0);
          const pool = nonRepeatPool.length > 0 ? nonRepeatPool : diffPool;
          if (pool.length > 0) {
            slideIdx = pool[Math.floor(Math.random() * pool.length)];
          } else {
            slideIdx = (cur + 1) % total;
          }
        }
      } else {
        slideIdx = (cur + 1) % total;
      }
    }, sec * 1000);
    return () => clearTimeout(t);
  });

  let uniqueBirds = $derived.by(() => {
    const seen = new Set<string>();
    const out: SpeciesSummary[] = [];
    for (const d of data.detections) {
      const k = d.common_name.toLowerCase();
      if (seen.has(k)) continue;
      seen.add(k);
      const sp = data.species.find((s) => s.common_name.toLowerCase() === k);
      if (sp) out.push(sp);
    }
    for (const sp of data.species) {
      const k = sp.common_name.toLowerCase();
      if (!seen.has(k)) {
        seen.add(k);
        out.push(sp);
      }
    }
    return out;
  });

  let heroSlots = $derived.by(() => {
    const heroes = (activeSlide?.tiles ?? [])
      .filter((t) => t.type === 'bird_hero')
      .sort((a, b) => a.y - b.y || a.x - b.x || a.id.localeCompare(b.id));
    const m = new Map<string, number>();
    heroes.forEach((h, i) => m.set(h.id, i));
    return m;
  });

  // Non-repeating Fisher-Yates shuffle deck of species names so SSE detection reorders never swap birds mid-slide
  let singleHeroBirdName = $state('');
  let birdNameDeck: string[] = [];
  let birdDeckPos = 0;
  let lastDealtBirdKey = '';
  let lastHeroRollKey = '';

  function dealNextBirdName(birds: SpeciesSummary[]): string {
    if (birds.length === 0) return '';
    if (birds.length === 1) return birds[0].common_name;
    const names = birds.map((b) => b.common_name);
    const nameSet = new Set(names.map((n) => n.toLowerCase()));
    const deckValid =
      birdNameDeck.length === names.length &&
      birdNameDeck.every((n) => nameSet.has(n.toLowerCase()));
    if (!deckValid || birdDeckPos >= birdNameDeck.length) {
      const next = [...names];
      for (let i = next.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [next[i], next[j]] = [next[j], next[i]];
      }
      if (next[0].toLowerCase() === lastDealtBirdKey && next.length > 1) {
        const swapWith = 1 + Math.floor(Math.random() * (next.length - 1));
        [next[0], next[swapWith]] = [next[swapWith], next[0]];
      }
      birdNameDeck = next;
      birdDeckPos = 0;
    }
    const picked = birdNameDeck[birdDeckPos++];
    lastDealtBirdKey = picked.toLowerCase();
    return picked;
  }

  let lastFocusSeq = 0;
  $effect(() => {
    const seq = focusSeq;
    const target = focusBird.trim();
    if (seq > 0 && seq !== lastFocusSeq && target) {
      lastFocusSeq = seq;
      const hitIdx = playbackSteps.findIndex((st) =>
        (!st.slide.kind || st.slide.kind === 'custom') && st.slide.tiles.some((t) => t.type === 'bird_hero')
      );
      if (hitIdx >= 0) {
        slideIdx = hitIdx;
      }
      singleHeroBirdName = target;
      lastDealtBirdKey = target.toLowerCase();
    }
  });

  $effect(() => {
    const birds = uniqueBirds;
    const n = birds.length;
    const hasSingleAutoHero =
      heroSlots.size === 1 &&
      (activeSlide?.tiles ?? []).some((t) => t.type === 'bird_hero' && String(t.config?.slot ?? 'auto') === 'auto');
    const rollKey = `${activeSlideKey}|${activeStep.stepKey}|${slideIdx}|${singleSlideTick}`;
    if (rollKey !== lastHeroRollKey) {
      lastHeroRollKey = rollKey;
      if (hasSingleAutoHero && n > 0) {
        // Keep a freshly focused arrival bird pinned for the initial slide after openArrival / show_bird
        if (!singleHeroBirdName || !birds.some((b) => b.common_name.toLowerCase() === singleHeroBirdName.toLowerCase()) || lastFocusSeq === 0) {
          singleHeroBirdName = dealNextBirdName(birds);
        } else {
          lastFocusSeq = 0;
        }
      }
    } else if (hasSingleAutoHero && n > 0 && (!singleHeroBirdName || !birds.some((b) => b.common_name.toLowerCase() === singleHeroBirdName.toLowerCase()))) {
      singleHeroBirdName = dealNextBirdName(birds);
    }
  });

  let singleHeroBird = $derived(
    uniqueBirds.length > 0
      ? uniqueBirds.find((b) => b.common_name.toLowerCase() === singleHeroBirdName.toLowerCase()) ?? uniqueBirds[0]
      : null
  );

  let leadHeroBird = $derived.by(() => {
    const firstHero = (activeSlide?.tiles ?? [])
      .filter((t) => t.type === 'bird_hero')
      .sort((a, b) => a.y - b.y || a.x - b.x || a.id.localeCompare(b.id))[0];
    if (firstHero) return pickBird(firstHero) ?? uniqueBirds[0] ?? null;
    return uniqueBirds[0] ?? null;
  });

  $effect(() => {
    const target = leadHeroBird;
    const kind = activeSlide?.kind && activeSlide.kind !== 'custom' ? activeSlide.kind : 'gallery';
    onNowChange?.({ view: kind, bird: target?.common_name ?? '' });
    if (!target) return;
    let cancelled = false;
    fetchSpeciesFacts(target.common_name, target.scientific_name)
      .then((f) => {
        if (!cancelled) topFacts = f;
      })
      .catch(() => {});
    return () => {
      cancelled = true;
    };
  });

  let effTempUnit = $derived(data.frame.temp_unit || data.settings.temp_unit || 'F');
  let slideHasHeroTile = $derived((activeSlide?.tiles ?? []).some((t) => t.type === 'bird_hero'));

  function trimTime(tm?: string): string {
    const s = (tm || '').trim();
    return /^\d{2}:\d{2}:\d{2}$/.test(s) ? s.slice(0, 5) : s;
  }

  let sortedTiles = $derived([...(activeSlide?.tiles ?? [])].sort((a, b) => (a.z ?? 1) - (b.z ?? 1)));
  let resolvedArt = $derived(resolveViewArtwork(data, 'gallery'));
  let randomStyle = $state<MediaStyle | null>(null);
  let artDeck: MediaStyle[] = [];
  let artDeckPos = 0;
  let artDeckSig = '';
  let lastDealtArt: MediaStyle | null = null;
  let lastArtRollKey = '';

  function dealNextArtStyle(pool: MediaStyle[]): MediaStyle {
    if (pool.length <= 1) return pool[0] ?? 'paperbirb';
    const sig = pool.join(',');
    if (sig !== artDeckSig || artDeckPos >= artDeck.length) {
      const next = [...pool];
      for (let i = next.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1));
        [next[i], next[j]] = [next[j], next[i]];
      }
      if (next[0] === lastDealtArt && next.length > 1) {
        const swapWith = 1 + Math.floor(Math.random() * (next.length - 1));
        [next[0], next[swapWith]] = [next[swapWith], next[0]];
      }
      artDeck = next;
      artDeckPos = 0;
      artDeckSig = sig;
    }
    const picked = artDeck[artDeckPos++];
    lastDealtArt = picked;
    return picked;
  }

  $effect(() => {
    const mode = resolvedArt.mode;
    const pool = resolvedArt.packs;
    const rollKey = `${activeSlideKey}|${activeStep.stepKey}|${forcedSlideIdx ?? ''}|${singleSlideTick}|${singleHeroBird?.common_name ?? ''}|${mode}|${pool.join(',')}`;
    if (rollKey !== lastArtRollKey) {
      lastArtRollKey = rollKey;
      if (mode === 'random' && pool.length > 0) {
        randomStyle = dealNextArtStyle(pool);
      } else {
        randomStyle = null;
      }
    }
  });
  let activeStyle = $derived(
    activeSlide?.media_style
      ? activeSlide.media_style
      : resolvedArt.mode === 'random' && randomStyle && resolvedArt.packs.includes(randomStyle)
        ? randomStyle
        : resolvedArt.primary
  );
  let maxHour = $derived(Math.max(1, ...(data.hourly ?? [1])));

  function pickBird(t: GridTile): SpeciesSummary | null {
    if (uniqueBirds.length === 0) return null;
    const rawSlot = String(t.config?.slot ?? 'auto');
    if (rawSlot === 'auto' && heroSlots.size === 1) {
      return singleHeroBird;
    }
    let idx = heroSlots.get(t.id) ?? 0;
    if (rawSlot !== 'auto') {
      const n = Number(rawSlot);
      if (Number.isFinite(n) && n >= 1) idx = n - 1;
    }
    if (idx < 0 || idx >= uniqueBirds.length) return null;
    return uniqueBirds[idx];
  }

  function stripBirds(t: GridTile): SpeciesSummary[] {
    const count = cfgInt(t, 'count', 4);
    const rawStart = String(t.config?.start_at ?? 'auto').trim().toLowerCase();
    if ((rawStart === '' || rawStart === 'auto') && heroSlots.size === 1 && singleHeroBird) {
      return uniqueBirds
        .filter((b) => b.common_name.toLowerCase() !== singleHeroBird.common_name.toLowerCase())
        .slice(0, count);
    }
    let startIdx = heroSlots.size;
    if (rawStart !== '' && rawStart !== 'auto') {
      const n = Number(rawStart);
      if (Number.isFinite(n) && n >= 1) startIdx = n - 1;
    }
    return uniqueBirds.slice(startIdx, startIdx + count);
  }

  function tileSurface(t: GridTile): TileSurface {
    if (t.surface === 'card' || t.surface === 'glass' || t.surface === 'frameless') return t.surface;
    return t.frameless ? 'frameless' : 'card';
  }

  function cfgBool(t: GridTile, key: string, def: boolean): boolean {
    const v = t.config?.[key];
    return typeof v === 'boolean' ? v : def;
  }

  function cfgInt(t: GridTile, key: string, def: number): number {
    const v = Number(t.config?.[key]);
    return Number.isFinite(v) && v > 0 ? v : def;
  }

  let dragStart: { x: number; y: number; id: number } | null = null;
  let suppressClickUntil = 0;

  function stepSlide(delta: 1 | -1) {
    if (slideCount <= 1) return;
    slideIdx = (slideIdx + delta + slideCount) % slideCount;
  }

  function handlePointerDown(e: PointerEvent) {
    if (slideCount <= 1) return;
    if (e.button !== 0 && e.pointerType === 'mouse') return;
    if ((e.target as HTMLElement | null)?.closest('.reel-dots, .acorn-btn, input, select, textarea, a')) return;
    dragStart = { x: e.clientX, y: e.clientY, id: e.pointerId };
  }

  function handlePointerUp(e: PointerEvent) {
    if (!dragStart || dragStart.id !== e.pointerId) return;
    const dx = e.clientX - dragStart.x;
    const dy = e.clientY - dragStart.y;
    dragStart = null;
    if (Math.abs(dx) >= 48 && Math.abs(dx) > Math.abs(dy) * 1.2) {
      suppressClickUntil = Date.now() + 300;
      stepSlide(dx < 0 ? 1 : -1);
    }
  }

  function handleClickCapture(e: MouseEvent) {
    if (Date.now() < suppressClickUntil) {
      e.preventDefault();
      e.stopPropagation();
    }
  }

  function handleKeyDown(e: KeyboardEvent) {
    if (paused || slideCount <= 1) return;
    const tag = (e.target as HTMLElement | null)?.tagName?.toLowerCase();
    if (tag === 'input' || tag === 'textarea' || tag === 'select') return;
    if (e.key === 'ArrowRight') {
      e.preventDefault();
      stepSlide(1);
    } else if (e.key === 'ArrowLeft') {
      e.preventDefault();
      stepSlide(-1);
    }
  }
</script>

<svelte:window onkeydown={handleKeyDown} />

<div
  class="reel-stage"
  class:tv-mat={tvMat}
  role="region"
  aria-label="Frame Reel"
  onpointerdown={handlePointerDown}
  onpointerup={handlePointerUp}
  onpointercancel={() => (dragStart = null)}
  onclickcapture={handleClickCapture}
>
{#if activeSlide?.kind === 'shadowbox'}
  <div class="builtin-slide">
    <ShadowboxView state={data} styleOverride={activeSlide.media_style || undefined} inReel={true} {dockHidden} {paused} {playingUrl} {isPlaying} {onPlay} {onOpenModal} />
  </div>
{:else if activeSlide?.kind === 'journal'}
  <div class="builtin-slide">
    <JournalView state={data} styleOverride={activeSlide.media_style || undefined} inReel={true} {dockHidden} {playingUrl} {isPlaying} {audioProgress} {onPlay} {onOpenModal} />
  </div>
{:else if activeSlide?.kind === 'species'}
  <div class="builtin-slide">
    <SpeciesView state={data} styleOverride={activeSlide.media_style || undefined} inReel={true} {dockHidden} {range} {onRangeChange} {onOpenModal} />
  </div>
{:else}
<div class="grid-root" class:mat={activeSlide?.framed_mat} class:dock-hidden={dockHidden}>
  <div class="grid-frame">
    {#if activeSlide?.overlay?.enabled && (activeSlide.overlay.show_title || activeSlide.overlay.show_time || activeSlide.overlay.show_weather)}
      <header class="ov-bar" class:floating={Boolean(activeSlide.overlay.floating)}>
        <div class="ov-left">
          {#if activeSlide.overlay.show_title}
            <div class="ov-pill">
              <span class="dot" class:on={data.birdnet_online}></span>
              <span class="yard-title">{data.settings.title || 'Backyard Birds'}</span>
              {#if !data.birdnet_online}
                <span class="ov-meta">· Reconnecting…</span>
              {:else}
                <span class="ov-meta">· {data.species_today} species · {data.detections_today} {data.detections_today === 1 ? 'call' : 'calls'}</span>
              {/if}
            </div>
            {#if data.is_yesterday_fallback}
              <div class="ov-pill subtle-pill">
                {(data.local_hour ?? 8) < 10 ? "Yesterday's visitors · waiting for morning song" : 'Quiet so far today · showing recent visitors'}
              </div>
            {/if}
          {/if}
        </div>
        {#if activeSlide.overlay.show_time || activeSlide.overlay.show_weather}
          <div class="ov-clock">
            <div class="ov-clock-top">
              {#if activeSlide.overlay.show_weather && data.weather?.available}
                <span class="ov-wx">
                  <span>{weatherGlyph(data.weather.icon)}</span>
                  <strong>{formatTemp(data.weather.temp_f, effTempUnit, data.weather.temp_c)}</strong>
                  <span class="ov-cond">{data.weather.condition}</span>
                </span>
              {/if}
              {#if activeSlide.overlay.show_time}
                <span class="ov-time">{clockText}</span>
              {/if}
            </div>
            <div class="ov-clock-sub">
              {dateText}
              {#if activeSlide.overlay.show_weather && data.weather?.available && data.weather.sunrise && data.weather.sunset}
                · ☀ {data.weather.sunrise} / {data.weather.sunset}
              {/if}
            </div>
          </div>
        {/if}
      </header>
    {/if}

    <div class="grid-board">
      {#each sortedTiles as t (t.id)}
        {@const surf = tileSurface(t)}
        <div
          class="tile"
          class:frameless={surf === 'frameless'}
          class:glass={surf === 'glass'}
          style={`grid-column:${t.x + 1} / span ${t.w}; grid-row:${t.y + 1} / span ${t.h}; z-index:${t.z ?? 1}`}
        >
          {#if t.type === 'bird_hero'}
            {@const bird = pickBird(t)}
            {#if bird}
              {@const birdSrc = photoUrlForStyle(bird.photo_url, activeStyle, resolvedArt.packs)}
              {@const isFullBleedHero = t.w >= 10 && t.h >= 7}
              {@const isFullBleedPhoto = activeStyle === 'photo' && isFullBleedHero}
              {@const isColumnHero = t.w <= 4}
              {@const underFloat = Boolean(activeSlide?.overlay?.enabled && activeSlide?.overlay?.floating && t.y === 0)}
              <button
                type="button"
                class="hero-btn"
                class:large-hero={isFullBleedHero}
                class:full-bleed-photo={isFullBleedPhoto}
                class:col-hero={isColumnHero}
                class:under-float={underFloat && !isFullBleedPhoto}
                class:is-photo={activeStyle === 'photo'}
                class:is-classic={activeStyle === 'classic'}
                class:from-yesterday={Boolean(bird.from_yesterday)}
                onclick={() => onOpenModal(bird)}
              >
                <div class="hero-art">
                  {#if activeStyle === 'paperbirb'}
                    <PaperBird
                      src={birdSrc}
                      alt={bird.common_name}
                      speciesName={bird.common_name}
                      propsMode={data.frame.props_mode}
                      weather={data.weather}
                      localHour={data.local_hour}
                    />
                  {:else}
                    <img src={birdSrc} alt={bird.common_name} draggable={false} onerror={handleBirdImgError} />
                  {/if}
                </div>
                {#if cfgBool(t, 'show_name', true) || cfgBool(t, 'show_sci', true) || cfgBool(t, 'show_badge', true)}
                  <div class="hero-caption">
                    {#if bird.is_life_bird || bird.is_rare || bird.from_yesterday}
                      <div class="hero-badges">
                        {#if bird.is_life_bird}
                          <span class="hero-pin life">★ New Life Bird</span>
                        {:else if bird.is_rare}
                          <span class="hero-pin rare">✦ Uncommon Visitor</span>
                        {/if}
                        {#if bird.from_yesterday}
                          <span class="hero-pin yesterday">Yesterday</span>
                        {/if}
                      </div>
                    {/if}
                    {#if cfgBool(t, 'show_name', true)}
                      <h2 class="hero-name">{bird.common_name}</h2>
                    {/if}
                    {#if cfgBool(t, 'show_sci', true) || cfgBool(t, 'show_badge', true)}
                      <div class="hero-sub">
                        {[
                          cfgBool(t, 'show_sci', true) ? bird.scientific_name : '',
                          cfgBool(t, 'show_badge', true)
                            ? [
                                bird.from_yesterday ? 'Yesterday' : bird.count > 1 ? `${bird.count} visits` : 'Heard',
                                trimTime(bird.last_time)
                              ]
                                .filter(Boolean)
                                .join(' · ')
                            : ''
                        ]
                          .filter(Boolean)
                          .join(' · ')}
                      </div>
                    {/if}
                    {#if !dockHidden && t.w >= 6 && t.h >= 6 && data.frame.has_audio !== false && bird.audio_url && activeSlide?.overlay?.show_controls !== false}
                      <span
                        role="button"
                        tabindex="0"
                        class="hero-play-chip"
                        class:playing={playingUrl === bird.audio_url && isPlaying}
                        aria-label={`Play ${bird.common_name} call`}
                        onclick={(e) => {
                          e.stopPropagation();
                          if (bird.audio_url) onPlay(bird.audio_url);
                        }}
                        onkeydown={(e) => {
                          if (e.key === 'Enter' || e.key === ' ') {
                            e.preventDefault();
                            e.stopPropagation();
                            if (bird.audio_url) onPlay(bird.audio_url);
                          }
                        }}
                      >
                        {playingUrl === bird.audio_url && isPlaying ? '❚❚ Playing' : '▶ Hear Call'}
                      </span>
                    {/if}
                  </div>
                {/if}
              </button>
            {:else if uniqueBirds.length === 0 && (heroSlots.get(t.id) ?? 0) === 0}
              <div class="empty-dawn">
                <div class="empty-dawn-title">Listening to the yard</div>
                <div class="empty-dawn-sub">Waiting for today's first bird song…</div>
              </div>
            {:else if uniqueBirds.length > 0 && heroSlots.size > 1}
              <div class="empty-slot">
                <span>Waiting for visitor #{(heroSlots.get(t.id) ?? 0) + 1}</span>
              </div>
            {/if}
          {:else if t.type === 'bird_strip'}
            {@const stripList = stripBirds(t)}
            {#if t.show_header}<div class="kicker">Recent Birds</div>{/if}
            {#if stripList.length === 0}
              <div class="sub">Waiting for more visitors today…</div>
            {:else}
              <div class="strip-row">
                {#each stripList as b (b.common_name)}
                  {@const stripSrc = photoUrlForStyle(b.photo_url, activeStyle, resolvedArt.packs)}
                  <button type="button" class="strip-item" onclick={() => onOpenModal(b)}>
                    <div class="strip-art">
                      {#if activeStyle === 'paperbirb'}
                        <PaperBird
                          src={stripSrc}
                          alt={b.common_name}
                          speciesName={b.common_name}
                          propsMode={data.frame.props_mode}
                          weather={data.weather}
                          localHour={data.local_hour}
                          compact
                        />
                      {:else}
                        <img src={stripSrc} alt={b.common_name} draggable={false} onerror={handleBirdImgError} />
                      {/if}
                    </div>
                    <div class="strip-name">{b.common_name}</div>
                    {#if cfgBool(t, 'show_time', true) && b.last_time}
                      <div class="sub">{trimTime(b.last_time)}</div>
                    {/if}
                  </button>
                {/each}
              </div>
            {/if}
          {:else if t.type === 'clock'}
            {#if t.show_header}<div class="kicker">Local Time</div>{/if}
            <div class="big-val">{cfgBool(t, 'hour24', false) ? clock24Text : clockText}</div>
            {#if cfgBool(t, 'show_date', true)}<div class="sub">{dateText}</div>{/if}
          {:else if t.type === 'weather'}
            {#if t.show_header}<div class="kicker">Weather</div>{/if}
            {#if data.weather?.available}
              {@const useUnit = String(t.config?.unit ?? effTempUnit).toUpperCase()}
              <div class="big-val">
                {formatTemp(data.weather.temp_f, useUnit, data.weather.temp_c)} {data.weather.condition}
              </div>
              {#if cfgBool(t, 'show_sun', true) && (data.weather.sunrise || data.weather.sunset)}
                <div class="sub">Sunrise {data.weather.sunrise} · Sunset {data.weather.sunset}</div>
              {/if}
            {:else}
              <div class="sub">Weather unavailable</div>
            {/if}
          {:else if t.type === 'field_guide'}
            {@const fgBird = leadHeroBird}
            {#if t.show_header}<div class="kicker">Field Guide</div>{/if}
            {#if fgBird}
              <div class="fg-wrap">
                {#if !slideHasHeroTile}
                  <div class="fg-hdr">
                    <div class="fg-title">{fgBird.common_name}</div>
                    {#if fgBird.scientific_name}
                      <div class="fg-sci">{fgBird.scientific_name}</div>
                    {/if}
                  </div>
                {/if}
                {#if topFacts && cfgBool(t, 'show_traits', true)}
                  <div class="fg-traits">
                    {#if topFacts.habitat}
                      <div class="fg-pill"><span>Habitat</span><strong>{topFacts.habitat}</strong></div>
                    {/if}
                    {#if topFacts.diet}
                      <div class="fg-pill"><span>Diet</span><strong>{topFacts.diet}</strong></div>
                    {/if}
                    {#if topFacts.size}
                      <div class="fg-pill"><span>Size</span><strong>{topFacts.size}</strong></div>
                    {/if}
                  </div>
                {/if}
                {#if topFacts && cfgBool(t, 'show_note', true) && topFacts.note}
                  <blockquote class="fg-note">{topFacts.note}</blockquote>
                {/if}
                <div class="fg-foot">
                  <span>{fgBird.from_yesterday ? 'Heard yesterday' : `${fgBird.count} ${fgBird.count === 1 ? 'visit' : 'visits'} today`}</span>
                  {#if !slideHasHeroTile && !dockHidden && fgBird.audio_url && data.frame.has_audio !== false}
                    <button
                      type="button"
                      class="fg-play"
                      onclick={(e) => {
                        e.stopPropagation();
                        if (fgBird.audio_url) onPlay(fgBird.audio_url);
                      }}
                    >
                      {playingUrl === fgBird.audio_url && isPlaying ? '■ Stop' : '▶ Hear Call'}
                    </button>
                  {/if}
                </div>
              </div>
            {:else}
              <div class="sub">Species facts appear here.</div>
            {/if}
          {:else if t.type === 'recent_log'}
            {#if t.show_header}<div class="kicker">Last Seen</div>{/if}
            <div class="log-list">
              {#each uniqueBirds.slice(0, cfgInt(t, 'limit', 5)) as b (b.common_name)}
                <button type="button" class="log-row" onclick={() => onOpenModal(b)}>
                  <span class="log-name">{b.common_name}{b.count > 1 && !b.from_yesterday ? ` (${b.count}×)` : ''}</span>
                  {#if cfgBool(t, 'show_time', true)}
                    <span class="sub log-time">{b.from_yesterday ? 'Yesterday' : trimTime(b.last_time)}</span>
                  {/if}
                </button>
              {/each}
            </div>
          {:else if t.type === 'hourly_chart'}
            {#if t.show_header}<div class="kicker">Today's Activity</div>{/if}
            <div class="bars">
              {#each data.hourly ?? [] as v}
                <i style={`height:${Math.max(6, Math.round((v / maxHour) * 100))}%`} class:zero={v === 0}></i>
              {/each}
            </div>
            {#if cfgBool(t, 'show_labels', false)}
              <div class="bar-lbls"><span>12a</span><span>12p</span><span>11p</span></div>
            {/if}
          {:else if t.type === 'yard_tally'}
            <div class="inline-bar">
              <span class="tally">{data.species_today} species today · {data.detections_today} calls</span>
              {#if cfgBool(t, 'show_brand', true)}<span class="sub">PERCHFRAME</span>{/if}
            </div>
          {:else if t.type === 'yard_title'}
            <div class="inline-bar">
              <strong class="yard-title">{data.settings.title || 'Backyard Birds'}</strong>
              {#if cfgBool(t, 'show_status', true)}
                <span class="sub">{data.birdnet_online ? '● Live' : '○ Offline'}</span>
              {/if}
            </div>
          {:else}
            {@const cw = data.custom_widgets?.[`${activeSlide?.id}:${t.id}`] ?? data.custom_widgets?.[t.id]}
            {#if cw}
              {#if t.show_header && cw.kicker}<div class="kicker">{cw.kicker}</div>{/if}
              {#if cw.value}<div class="big-val">{cw.value}</div>{/if}
              {#if cw.subtitle}<div class="sub">{cw.subtitle}</div>{/if}
              {#if cw.rows && cw.rows.length > 0}
                <div class="log-list">
                  {#each cw.rows as r}<div class="sub">{r}</div>{/each}
                </div>
              {/if}
            {/if}
          {/if}
        </div>
      {/each}
    </div>
  </div>
</div>
{/if}

{#if baseSlides.length > 1}
  <div class="reel-dots" class:dock-hidden={dockHidden} role="tablist" aria-label="Frame Reel Slides">
    {#each baseSlides as sl, i (`${sl.id}-${i}`)}
      <button
        type="button"
        class="reel-dot"
        class:active={i === activeStep.baseIndex}
        class:spotlight={effectiveSlideRepeatEvery(sl, layout) > 0 && baseSlides.length >= 3}
        title={sl.name || `Slide ${i + 1}`}
        onclick={() => {
          const stepIdx = playbackSteps.findIndex((st) => st.baseIndex === i && !st.isRepeat);
          slideIdx = stepIdx >= 0 ? stepIdx : 0;
        }}
      ></button>
    {/each}
  </div>
{/if}
</div>

<style>
  .reel-stage {
    height: 100%;
    width: 100%;
    position: relative;
    touch-action: pan-y;
    user-select: none;
  }

  .reel-stage.tv-mat {
    border: 22px solid #171b19;
    box-sizing: border-box;
    box-shadow: inset 0 0 0 2px rgba(255, 255, 255, 0.08), inset 0 0 32px rgba(0, 0, 0, 0.5);
  }

  :global(body.theme-paper) .reel-stage.tv-mat {
    border-color: #f4efe6;
    box-shadow: inset 0 0 0 2px rgba(24, 37, 30, 0.14), inset 0 0 22px rgba(24, 37, 30, 0.14);
  }

  .builtin-slide {
    height: 100%;
    width: 100%;
  }
  .grid-root {
    height: 100%;
    width: 100%;
    display: flex;
    flex-direction: column;
    padding: 14px 16px 76px;
    box-sizing: border-box;
    transition: padding-bottom 0.3s ease;
  }

  .grid-root.dock-hidden {
    padding-bottom: 18px;
  }

  .grid-root.mat .grid-frame {
    border: 1.5px solid var(--border);
    border-radius: 16px;
    padding: 12px;
  }

  .grid-frame {
    position: relative;
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .ov-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding-bottom: 10px;
    border-bottom: 1px solid var(--border);
    font-size: 13px;
    font-weight: 700;
  }

  .ov-bar.floating {
    position: absolute;
    top: 12px;
    left: 14px;
    right: 14px;
    z-index: 30;
    padding-bottom: 0;
    border-bottom: 0;
    pointer-events: none;
    align-items: flex-start;
  }

  :global(body.native-kiosk) .ov-bar:not(.floating) {
    padding-left: 26px;
  }

  :global(body.native-kiosk) .ov-bar.floating {
    left: 34px;
  }

  .fg-hdr {
    flex-shrink: 0;
  }

  .ov-left {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .ov-pill {
    display: inline-flex;
    align-items: center;
    gap: 8px;
  }

  .ov-bar.floating .ov-pill {
    padding: 6px 12px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--surface) 80%, transparent);
    border: 1px solid var(--border);
    backdrop-filter: blur(12px);
  }

  .ov-pill.subtle-pill {
    font-size: 11.5px;
    font-weight: 600;
    color: var(--muted);
  }

  .ov-bar.floating .ov-clock {
    padding: 6px 12px;
    border-radius: 14px;
    background: color-mix(in srgb, var(--surface) 78%, transparent);
    border: 1px solid var(--border);
    backdrop-filter: blur(12px);
  }

  .ov-meta {
    font-weight: 500;
    color: var(--muted);
    font-size: 12px;
  }

  .ov-clock {
    text-align: right;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 2px;
  }

  .ov-clock-top {
    display: flex;
    align-items: baseline;
    gap: 10px;
  }

  .ov-wx {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 13px;
    color: var(--fg);
  }

  .ov-cond {
    color: var(--muted);
    font-weight: 500;
  }

  .ov-time {
    font-size: 22px;
    font-weight: 800;
    letter-spacing: -0.02em;
    line-height: 1;
  }

  .ov-bar:not(.floating) .ov-time {
    font-size: 15px;
  }

  .ov-clock-sub {
    font-size: 11px;
    font-weight: 500;
    color: var(--muted);
  }

  .dot {
    width: 8px;
    height: 8px;
    border-radius: 50%;
    background: #f87171;
  }

  .dot.on {
    background: #4ade80;
    box-shadow: 0 0 8px rgba(74, 222, 128, 0.7);
  }

  .yard-title {
    letter-spacing: 0.04em;
    text-transform: uppercase;
    font-size: 13px;
  }

  .grid-board {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    grid-template-rows: repeat(8, minmax(0, 1fr));
    gap: 10px;
  }

  .tile {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 14px;
    padding: 12px 14px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
  }

  .tile.glass {
    background: color-mix(in srgb, var(--surface) 66%, transparent);
    border: 1px solid color-mix(in srgb, var(--border) 85%, transparent);
    backdrop-filter: blur(14px);
    -webkit-backdrop-filter: blur(14px);
    box-shadow: 0 10px 30px rgba(0, 0, 0, 0.25);
  }

  .tile.frameless {
    background: transparent;
    border-color: transparent;
    box-shadow: none;
    padding: 6px;
  }

  .fg-wrap {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    justify-content: space-between;
    gap: 12px;
    padding-top: 4px;
  }

  .fg-title {
    font-family: var(--serif);
    font-size: clamp(20px, 2.3vw, 32px);
    font-weight: 700;
    line-height: 1.1;
  }

  .fg-sci {
    font-family: var(--serif);
    font-style: italic;
    font-size: clamp(13px, 1.2vw, 16px);
    color: var(--muted);
    margin-top: 2px;
  }

  .fg-traits {
    display: grid;
    grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
    gap: 8px;
  }

  .fg-pill {
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 8px 10px;
    display: flex;
    flex-direction: column;
    gap: 2px;
  }

  .fg-pill span {
    font-size: 9px;
    font-weight: 800;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--accent);
  }

  .fg-pill strong {
    font-size: clamp(12px, 1.1vw, 14px);
    font-weight: 600;
    line-height: 1.3;
  }

  .fg-note {
    margin: 0;
    padding-left: 12px;
    border-left: 2px solid var(--accent);
    font-family: var(--serif);
    font-size: clamp(14px, 1.3vw, 18px);
    line-height: 1.5;
    color: var(--text);
    display: -webkit-box;
    -webkit-line-clamp: 3;
    line-clamp: 3;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }

  .fg-foot {
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    padding-top: 8px;
    border-top: 1px solid var(--border);
    font-size: 12px;
    color: var(--muted);
  }

  .fg-play {
    border: 0;
    background: var(--accent);
    color: var(--accent-ink);
    border-radius: 999px;
    padding: 6px 12px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
  }

  .kicker {
    font-size: 10px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--muted);
    margin-bottom: 6px;
    flex-shrink: 0;
  }

  .hero-btn {
    position: relative;
    flex: 1;
    width: 100%;
    height: 100%;
    min-height: 0;
    border: none;
    background: transparent;
    color: inherit;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    padding: 0;
    font-family: inherit;
    text-align: center;
    box-sizing: border-box;
  }

  .hero-btn.under-float {
    padding-top: 4.5%;
  }

  .hero-art {
    position: relative;
    flex: 1;
    min-height: 0;
    width: 100%;
    display: flex;
    align-items: stretch;
    justify-content: center;
    overflow: hidden;
  }

  .hero-art img {
    margin: auto;
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    border-radius: 12px;
  }

  /* Full-bleed HD wildlife photo on 12x8 Gallery slide */
  .hero-btn.full-bleed-photo {
    border-radius: 14px;
    overflow: hidden;
  }

  .hero-btn.full-bleed-photo .hero-art {
    width: 100%;
    height: 100%;
  }

  .hero-btn.full-bleed-photo .hero-art img {
    width: 100%;
    height: 100%;
    max-width: none;
    max-height: none;
    object-fit: cover;
    border-radius: 0;
  }

  .hero-btn.full-bleed-photo .hero-caption {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    padding: 56px 24px 26px;
    background: linear-gradient(to top, rgba(6, 10, 9, 0.82) 0%, rgba(6, 10, 9, 0.38) 55%, transparent 100%);
    color: #f6f4ee;
  }

  .hero-btn.full-bleed-photo .hero-sub {
    color: rgba(246, 244, 238, 0.82);
  }

  /* Multi-column slides (e.g. Last 4 Birds): keep caption tucked cleanly below uniform photo cards */
  .hero-btn.col-hero.is-photo .hero-art {
    flex: 0 1 auto;
    max-height: 76%;
    aspect-ratio: 4 / 3;
    width: 100%;
  }

  .hero-btn.col-hero.is-photo .hero-art img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 14px;
  }

  /* Classic 1800s cutouts: warm archival paper mat so dark ink lines pop on dark themes */
  .hero-btn.is-classic .hero-art img {
    background: #f4efe4;
    padding: 14px;
    border-radius: 14px;
    box-shadow: 0 10px 28px rgba(0, 0, 0, 0.22);
  }

  .hero-caption {
    margin-top: 10px;
    flex-shrink: 0;
  }

  .hero-name {
    margin: 0;
    font-family: var(--serif);
    font-size: clamp(20px, 2.4vw, 34px);
    line-height: 1.1;
  }

  .hero-btn.large-hero .hero-name {
    font-size: clamp(26px, 3.5vw, 46px);
  }

  .hero-btn.large-hero .hero-sub {
    font-size: clamp(13px, 1.3vw, 17px);
  }

  .hero-btn.from-yesterday .hero-art {
    opacity: 0.88;
  }

  .hero-badges {
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 6px;
    margin-bottom: 5px;
    flex-wrap: wrap;
  }

  .hero-pin {
    display: inline-flex;
    align-items: center;
    padding: 2px 9px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    letter-spacing: 0.02em;
  }

  .hero-pin.life {
    background: rgba(235, 184, 68, 0.22);
    border: 1px solid rgba(235, 184, 68, 0.55);
    color: #f3c862;
  }

  .hero-pin.rare {
    background: color-mix(in srgb, var(--accent) 18%, transparent);
    border: 1px solid color-mix(in srgb, var(--accent) 45%, transparent);
    color: var(--accent);
  }

  .hero-pin.yesterday {
    background: color-mix(in srgb, var(--surface) 80%, transparent);
    border: 1px solid var(--border);
    color: var(--muted);
  }

  .hero-sub {
    margin-top: 3px;
    font-size: 13px;
    color: var(--muted);
    font-style: italic;
  }

  .strip-row {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(0, 1fr);
    gap: 10px;
  }

  .strip-item {
    border: none;
    background: transparent;
    color: inherit;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    min-width: 0;
    min-height: 0;
    font-family: inherit;
  }

  .strip-art {
    position: relative;
    flex: 1;
    min-height: 0;
    width: 100%;
    display: flex;
    align-items: stretch;
    justify-content: center;
    overflow: hidden;
  }

  .strip-art img {
    margin: auto;
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
  }

  .strip-name {
    font-size: 13px;
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
  }

  .big-val {
    font-size: clamp(20px, 2.6vw, 36px);
    font-weight: 800;
    line-height: 1.1;
    font-variant-numeric: tabular-nums;
  }

  .sub {
    font-size: 12px;
    color: var(--muted);
    margin-top: 2px;
  }

  .log-list {
    display: flex;
    flex-direction: column;
    gap: 5px;
    overflow: hidden;
  }

  .log-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    border: none;
    background: transparent;
    color: inherit;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    padding: 2px 0;
    font-family: inherit;
    text-align: left;
    min-width: 0;
  }

  .log-name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .log-time {
    flex-shrink: 0;
    margin-top: 0;
  }

  .bars {
    flex: 1;
    min-height: 24px;
    display: flex;
    align-items: flex-end;
    gap: 3px;
  }

  .bars i {
    flex: 1;
    background: var(--accent);
    border-radius: 2px 2px 0 0;
    opacity: 0.85;
  }

  .bars i.zero {
    background: var(--border);
    opacity: 0.4;
  }

  .bar-lbls {
    display: flex;
    justify-content: space-between;
    font-size: 10px;
    color: var(--muted);
    margin-top: 4px;
  }

  .inline-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    height: 100%;
  }

  .tally {
    font-size: 15px;
    font-weight: 700;
    color: var(--accent);
  }

  .hero-play-chip {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    margin-top: 6px;
    padding: 5px 12px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 700;
    background: color-mix(in srgb, var(--surface) 82%, transparent);
    border: 1px solid var(--border);
    color: var(--text);
    cursor: pointer;
  }

  .hero-play-chip.playing {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--accent-ink);
  }

  .empty-dawn {
    margin: auto;
    text-align: center;
    padding: 20px;
  }

  .empty-dawn-title {
    font-family: var(--serif);
    font-size: 22px;
    font-weight: 700;
    color: var(--text);
  }

  .empty-dawn-sub {
    margin-top: 6px;
    font-size: 14px;
    color: var(--muted);
  }

  .empty-slot {
    margin: auto;
    padding: 12px;
    text-align: center;
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
    opacity: 0.65;
  }

  .reel-dots {
    position: absolute;
    bottom: 22px;
    right: 22px;
    display: flex;
    gap: 6px;
    z-index: 40;
    transition: bottom 0.3s ease;
  }

  .reel-dots.dock-hidden {
    bottom: 14px;
  }

  .reel-dot {
    width: 8px;
    height: 8px;
    border-radius: 999px;
    border: none;
    background: var(--muted);
    opacity: 0.45;
    cursor: pointer;
    padding: 0;
  }

  .reel-dot.active {
    width: 22px;
    background: var(--accent);
    opacity: 1;
  }

  /* Compact density when zoomed (115% / 130% via body.ui-scaled, including Chrome 106 Android WebView where max-height evaluates unzoomed) */
  :global(body.ui-scaled) .grid-root {
    padding: 10px 14px 64px;
  }
  :global(body.ui-scaled) .grid-root.dock-hidden {
    padding-bottom: 14px;
  }
  :global(body.ui-scaled) .grid-frame,
  :global(body.ui-scaled) .grid-board {
    gap: 8px;
  }
  :global(body.ui-scaled) .ov-bar {
    padding-bottom: 6px;
  }
  :global(body.ui-scaled) .tile {
    padding: 8px 11px;
  }
  :global(body.ui-scaled) .kicker {
    margin-bottom: 3px;
  }
  :global(body.ui-scaled) .fg-wrap {
    gap: 5px;
    padding-top: 0;
  }
  :global(body.ui-scaled) .fg-title {
    font-size: clamp(20px, 2.3vw, 28px);
  }
  :global(body.ui-scaled) .fg-sci {
    font-size: 12.5px;
  }
  :global(body.ui-scaled) .fg-traits {
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 5px;
  }
  :global(body.ui-scaled) .fg-pill {
    padding: 4px 7px;
  }
  :global(body.ui-scaled) .fg-pill strong {
    font-size: 11px;
    line-height: 1.18;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
  }
  :global(body.ui-scaled) .fg-note {
    font-size: 13px;
    line-height: 1.34;
    -webkit-line-clamp: 2;
    line-clamp: 2;
  }
  :global(body.ui-scaled) .fg-foot {
    padding-top: 5px;
    font-size: 11px;
  }
  :global(body.ui-scaled) .fg-play {
    padding: 4px 10px;
    font-size: 11px;
  }
  :global(body.ui-scaled) .hero-caption {
    margin-top: 6px;
  }
  :global(body.ui-scaled) .log-list {
    gap: 2px;
  }
  :global(body.ui-scaled) .log-row {
    font-size: 12.5px;
    padding: 1px 0;
  }

  @media (max-height: 720px) {
    .grid-root {
      padding: 10px 14px 66px;
    }
    .grid-root.dock-hidden {
      padding-bottom: 14px;
    }
    .grid-frame,
    .grid-board {
      gap: 8px;
    }
    .ov-bar {
      padding-bottom: 7px;
    }
    .tile {
      padding: 9px 12px;
    }
    .kicker {
      margin-bottom: 4px;
    }
    .fg-wrap {
      gap: 6px;
      padding-top: 0;
    }
    .fg-title {
      font-size: clamp(18px, 2vw, 24px);
    }
    .fg-sci {
      font-size: 13px;
    }
    .fg-traits {
      grid-template-columns: repeat(3, minmax(0, 1fr));
      gap: 6px;
    }
    .fg-pill {
      padding: 5px 8px;
    }
    .fg-pill strong {
      font-size: 11.5px;
      line-height: 1.2;
      display: -webkit-box;
      -webkit-line-clamp: 2;
      line-clamp: 2;
      -webkit-box-orient: vertical;
      overflow: hidden;
    }
    .fg-note {
      font-size: 13.5px;
      line-height: 1.38;
      -webkit-line-clamp: 2;
      line-clamp: 2;
    }
    .fg-foot {
      padding-top: 6px;
      font-size: 11.5px;
    }
    .hero-caption {
      margin-top: 6px;
    }
    .hero-name {
      font-size: clamp(17px, 2vw, 26px);
    }
    .log-list {
      gap: 3px;
    }
    .log-row {
      font-size: 12px;
      padding: 1px 0;
    }
  }
</style>
