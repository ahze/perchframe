<script lang="ts">
  import type { FrameLayout, FrameSlide, GridTile, MediaStyle, RangeMode, SpeciesFacts, SpeciesSummary, StateResponse, TileSurface } from '../types';
  import PaperBird from './PaperBird.svelte';
  import ShadowboxView from '../../views/ShadowboxView.svelte';
  import JournalView from '../../views/JournalView.svelte';
  import SpeciesView from '../../views/SpeciesView.svelte';
  import { fetchSpeciesFacts, weatherGlyph } from '../api';
  import { photoUrlForStyle, resolveViewArtwork } from '../sky';

  interface Props {
    state: StateResponse;
    layout: FrameLayout;
    forcedSlideIdx?: number | null;
    clockText: string;
    clock24Text: string;
    dateText: string;
    playingUrl?: string;
    isPlaying?: boolean;
    audioProgress?: number;
    range?: RangeMode;
    onRangeChange?: (r: RangeMode) => void;
    onPlay?: (url: string) => void;
    onOpenModal: (species: SpeciesSummary) => void;
  }

  let {
    state: data,
    layout,
    forcedSlideIdx = null,
    clockText,
    clock24Text,
    dateText,
    playingUrl = '',
    isPlaying = false,
    audioProgress = 0,
    range = 'today',
    onRangeChange = () => {},
    onPlay = () => {},
    onOpenModal
  }: Props = $props();

  let topFacts = $state<SpeciesFacts | null>(null);
  let slideIdx = $state(0);

  let slides = $derived.by<FrameSlide[]>(() => {
    const raw: FrameSlide[] =
      layout.slides && layout.slides.length > 0
        ? layout.slides
        : [{ id: 's1', kind: 'custom', name: 'Slide 1', duration_sec: 30, framed_mat: layout.framed_mat, overlay: layout.overlay, tiles: layout.tiles }];
    const active = raw.filter((s) => !s.disabled);
    return active.length > 0 ? active : raw;
  });
  let effectiveSlideIdx = $derived(
    forcedSlideIdx !== null && forcedSlideIdx >= 0
      ? forcedSlideIdx % Math.max(1, slides.length)
      : slideIdx % Math.max(1, slides.length)
  );
  let activeSlide = $derived<FrameSlide>(slides[effectiveSlideIdx] ?? slides[0]);
  let slideCount = $derived(slides.length);
  let reelOrder = $derived(layout.order === 'random' ? 'random' : 'sequence');
  let activeSlideKey = $derived(
    forcedSlideIdx !== null || slideCount <= 1
      ? 'single'
      : `${slideIdx % slideCount}:${activeSlide?.id ?? ''}:${Math.max(5, activeSlide?.duration_sec || 30)}:${slideCount}:${reelOrder}`
  );

  let singleSlideTick = $state(0);

  $effect(() => {
    const key = activeSlideKey;
    if (key === 'single') {
      slideIdx = 0;
      if (forcedSlideIdx !== null) return;
      const sec = Math.max(12, activeSlide?.duration_sec || data.frame.rotate_sec || 30);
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
        let next = Math.floor(Math.random() * total);
        if (next === cur) next = (cur + 1) % total;
        slideIdx = next;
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

  let randomHeroIdx = $state(0);
  let lastHeroRollKey = '';
  $effect(() => {
    const n = uniqueBirds.length;
    const rollKey = `${activeSlideKey}|${activeSlide?.id ?? ''}|${forcedSlideIdx ?? ''}|${singleSlideTick}|${n}`;
    if (rollKey !== lastHeroRollKey) {
      lastHeroRollKey = rollKey;
      if (n <= 1) {
        randomHeroIdx = 0;
      } else {
        let next = Math.floor(Math.random() * n);
        if (next === randomHeroIdx) {
          next = (next + 1 + Math.floor(Math.random() * (n - 1))) % n;
        }
        randomHeroIdx = next;
      }
    }
  });

  let singleHeroBird = $derived(
    uniqueBirds.length > 0 ? uniqueBirds[randomHeroIdx % uniqueBirds.length] : null
  );

  $effect(() => {
    const target = heroSlots.size === 1 ? singleHeroBird : uniqueBirds[0];
    if (!target) return;
    fetchSpeciesFacts(target.common_name, target.scientific_name)
      .then((f) => (topFacts = f))
      .catch(() => {});
  });

  let sortedTiles = $derived([...(activeSlide?.tiles ?? [])].sort((a, b) => (a.z ?? 1) - (b.z ?? 1)));
  let resolvedArt = $derived(resolveViewArtwork(data, 'gallery'));
  let randomStyle = $state<MediaStyle | null>(null);
  let lastArtRollKey = '';
  $effect(() => {
    const mode = resolvedArt.mode;
    const pool = resolvedArt.packs;
    const rollKey = `${activeSlideKey}|${activeSlide?.id ?? ''}|${forcedSlideIdx ?? ''}|${singleSlideTick}|${singleHeroBird?.common_name ?? ''}|${mode}|${pool.join(',')}`;
    if (rollKey !== lastArtRollKey) {
      lastArtRollKey = rollKey;
      if (mode === 'random' && pool.length > 0) {
        const candidates = pool.length > 1 && randomStyle ? pool.filter((s) => s !== randomStyle) : pool;
        randomStyle = candidates[Math.floor(Math.random() * candidates.length)];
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
    if ((e.target as HTMLElement | null)?.closest('.reel-dots, input, select, textarea, a')) return;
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
    if (slideCount <= 1) return;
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
  role="region"
  aria-label="Frame Reel"
  onpointerdown={handlePointerDown}
  onpointerup={handlePointerUp}
  onpointercancel={() => (dragStart = null)}
  onclickcapture={handleClickCapture}
>
{#if activeSlide?.kind === 'shadowbox'}
  <div class="builtin-slide">
    <ShadowboxView state={data} {onOpenModal} />
  </div>
{:else if activeSlide?.kind === 'journal'}
  <div class="builtin-slide">
    <JournalView state={data} {playingUrl} {isPlaying} {audioProgress} {onPlay} {onOpenModal} />
  </div>
{:else if activeSlide?.kind === 'species'}
  <div class="builtin-slide">
    <SpeciesView state={data} {range} {onRangeChange} {onOpenModal} />
  </div>
{:else}
<div class="grid-root" class:mat={activeSlide?.framed_mat}>
  <div class="grid-frame">
    {#if activeSlide?.overlay?.enabled && (activeSlide.overlay.show_title || activeSlide.overlay.show_time || activeSlide.overlay.show_weather)}
      <header class="ov-bar" class:floating={Boolean(activeSlide.overlay.floating)}>
        <div class="ov-left">
          {#if activeSlide.overlay.show_title}
            <div class="ov-pill">
              <span class="dot" class:on={data.birdnet_online}></span>
              <span class="yard-title">{data.settings.title || 'Backyard Birds'}</span>
              {#if activeSlide.overlay.floating}
                <span class="ov-meta">· {data.species_today} species · {data.detections_today} calls</span>
              {/if}
            </div>
          {/if}
        </div>
        {#if activeSlide.overlay.show_time || activeSlide.overlay.show_weather}
          <div class="ov-clock">
            <div class="ov-clock-top">
              {#if activeSlide.overlay.show_weather && data.weather?.available}
                <span class="ov-wx">
                  <span>{weatherGlyph(data.weather.icon)}</span>
                  <strong>{Math.round(data.weather.temp_f)}°</strong>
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
              <button type="button" class="hero-btn" onclick={() => onOpenModal(bird)}>
                <div class="hero-art">
                  {#if activeStyle === 'paperbirb'}
                    <PaperBird
                      src={birdSrc}
                      alt={bird.common_name}
                      speciesName={bird.common_name}
                      propsMode={data.frame.props_mode}
                      weather={data.weather}
                      localHour={data.local_hour}
                      hero
                    />
                  {:else}
                    <img src={birdSrc} alt={bird.common_name} draggable={false} />
                  {/if}
                </div>
                {#if cfgBool(t, 'show_name', true)}
                  <h2 class="hero-name">{bird.common_name}</h2>
                {/if}
                {#if cfgBool(t, 'show_sci', true) || cfgBool(t, 'show_badge', true)}
                  <div class="hero-sub">
                    {[
                      cfgBool(t, 'show_sci', true) ? bird.scientific_name : '',
                      cfgBool(t, 'show_badge', true) ? `${bird.max_confidence}% · ${bird.last_time || ''}`.replace(/ · $/, '') : ''
                    ]
                      .filter(Boolean)
                      .join(' · ')}
                  </div>
                {/if}
              </button>
            {:else if uniqueBirds.length === 0 && (heroSlots.get(t.id) ?? 0) === 0}
              <div class="empty-msg">Listening for backyard birds...</div>
            {/if}
          {:else if t.type === 'bird_strip'}
            {#if t.show_header}<div class="kicker">Recent Birds</div>{/if}
            <div class="strip-row">
              {#each stripBirds(t) as b (b.common_name)}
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
                      <img src={stripSrc} alt={b.common_name} draggable={false} />
                    {/if}
                  </div>
                  <div class="strip-name">{b.common_name}</div>
                  {#if cfgBool(t, 'show_time', true) && b.last_time}
                    <div class="sub">{b.last_time}</div>
                  {/if}
                </button>
              {/each}
            </div>
          {:else if t.type === 'clock'}
            {#if t.show_header}<div class="kicker">Local Time</div>{/if}
            <div class="big-val">{cfgBool(t, 'hour24', false) ? clock24Text : clockText}</div>
            {#if cfgBool(t, 'show_date', true)}<div class="sub">{dateText}</div>{/if}
          {:else if t.type === 'weather'}
            {#if t.show_header}<div class="kicker">Weather</div>{/if}
            {#if data.weather?.available}
              {@const useC = String(t.config?.unit ?? 'F').toUpperCase() === 'C'}
              <div class="big-val">
                {useC ? `${Math.round(((data.weather.temp_f - 32) * 5) / 9)}°C` : `${Math.round(data.weather.temp_f)}°F`} {data.weather.condition}
              </div>
              {#if cfgBool(t, 'show_sun', true) && (data.weather.sunrise || data.weather.sunset)}
                <div class="sub">Sunrise {data.weather.sunrise} · Sunset {data.weather.sunset}</div>
              {/if}
            {:else}
              <div class="sub">Weather unavailable</div>
            {/if}
          {:else if t.type === 'field_guide'}
            {@const fgBird = heroSlots.size === 1 ? singleHeroBird : (uniqueBirds[0] ?? null)}
            {#if t.show_header}<div class="kicker">Field Guide</div>{/if}
            {#if fgBird}
              <div class="fg-wrap">
                <div class="fg-hdr">
                  <div class="fg-title">{fgBird.common_name}</div>
                  {#if fgBird.scientific_name}
                    <div class="fg-sci">{fgBird.scientific_name}</div>
                  {/if}
                </div>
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
                  <span>{fgBird.count} {fgBird.count === 1 ? 'visit' : 'visits'} · Peak {fgBird.max_confidence}%</span>
                  {#if fgBird.audio_url}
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
              <div class="sub">Curated species facts appear here.</div>
            {/if}
          {:else if t.type === 'recent_log'}
            {#if t.show_header}<div class="kicker">Last Seen</div>{/if}
            <div class="log-list">
              {#each uniqueBirds.slice(0, cfgInt(t, 'limit', 5)) as b (b.common_name)}
                <button type="button" class="log-row" onclick={() => onOpenModal(b)}>
                  <span>{b.common_name}{b.count > 1 ? ` (${b.count}×)` : ''}</span>
                  {#if cfgBool(t, 'show_time', true)}
                    <span class="sub">{b.last_time || ''}</span>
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

{#if slides.length > 1}
  <div class="reel-dots" role="tablist" aria-label="Frame Reel Slides">
    {#each slides as sl, i (`${sl.id}-${i}`)}
      <button
        type="button"
        class="reel-dot"
        class:active={i === slideIdx % slides.length}
        title={sl.name || `Slide ${i + 1}`}
        onclick={() => (slideIdx = i)}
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
    background: color-mix(in srgb, var(--surface) 76%, transparent);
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
    line-height: 1.55;
    color: var(--text);
  }

  .fg-foot {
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
    flex: 1;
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
  }

  .hero-art {
    flex: 1;
    min-height: 0;
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
  }

  .hero-art img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    border-radius: 10px;
  }

  .hero-name {
    margin: 6px 0 0;
    font-family: var(--serif);
    font-size: clamp(18px, 2.2vw, 32px);
    line-height: 1.1;
  }

  .hero-sub {
    margin-top: 3px;
    font-size: 12px;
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
    flex: 1;
    min-height: 0;
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
  }

  .strip-art img {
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

  .empty-msg {
    margin: auto;
    color: var(--muted);
    font-size: 14px;
  }

  .reel-dots {
    position: absolute;
    bottom: 22px;
    right: 22px;
    display: flex;
    gap: 6px;
    z-index: 40;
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
</style>
