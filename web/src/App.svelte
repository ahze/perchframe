<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { fetchState, playGentleChime, saveFrame, saveSettings } from './lib/api';
  import type {
    Detection,
    FrameProfile,
    RangeMode,
    SpeciesSummary,
    StateResponse,
    UISettings,
    ViewName
  } from './lib/types';
  import GalleryView from './views/GalleryView.svelte';
  import ShadowboxView from './views/ShadowboxView.svelte';
  import JournalView from './views/JournalView.svelte';
  import SpeciesView from './views/SpeciesView.svelte';
  import YardView from './views/YardView.svelte';
  import SpeciesModal from './lib/components/SpeciesModal.svelte';
  import NightClock from './lib/components/NightClock.svelte';
  import SetupWizard from './lib/components/SetupWizard.svelte';

  function slugify(name: string): string {
    return name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
  }

  function parseInitialRoute() {
    const u = new URL(window.location.href);
    const frameId = (u.searchParams.get('frame') || 'default').trim().toLowerCase() || 'default';
    const r = u.searchParams.get('range');
    const range: RangeMode = r === '7d' || r === 'all' ? r : 'today';
    const segs = u.pathname.replace(/^\/+|\/+$/g, '').split('/').filter(Boolean);
    let view: ViewName | null = null;
    let birdSlug = u.searchParams.get('bird') || '';
    if (segs[0] === 'gallery' || segs[0] === 'shadowbox' || segs[0] === 'journal' || segs[0] === 'species' || segs[0] === 'yard') {
      view = segs[0];
    }
    if (segs[0] === 'species' && segs[1]) {
      birdSlug = segs[1];
    }
    return { frameId, view, range, birdSlug };
  }

  const init = parseInitialRoute();

  let frameId = $state(init.frameId);
  let data = $state<StateResponse | null>(null);
  let view = $state<ViewName>(init.view ?? 'gallery');
  let userPickedView = $state(init.view !== null);
  let range = $state<RangeMode>(init.range);
  let pendingBirdSlug = $state(init.birdSlug);
  let galleryBirdName = $state('');
  let dockHidden = $state(false);
  let forceShowDock = $state(false);
  let modalSpeciesName = $state('');
  let modalFallbackSpecies = $state<SpeciesSummary | null>(null);
  let arrival = $state<Detection | null>(null);
  let celebrateBird = $state('');
  let celebrateTimer: ReturnType<typeof setTimeout> | null = null;
  let loadError = $state('');
  let manualNight = $state<boolean | null>(null);
  let setupOpen = $state(false);
  let setupAutoOpened = $state(false);
  let setupDismissed = $state(false);

  let clockText = $state('');
  let clock24Short = $state('');
  let dateText = $state('');

  let audioEl: HTMLAudioElement | null = null;
  let playingUrl = $state('');
  let isPlaying = $state(false);
  let audioProgress = $state(0);

  let idleTimer: ReturnType<typeof setTimeout> | null = null;
  let slideTimer: ReturnType<typeof setInterval> | null = null;
  let activeRotateSec = 0;
  let loadSeq = 0;
  let toastTimer: ReturnType<typeof setTimeout> | null = null;
  let pollTimer: ReturnType<typeof setInterval> | null = null;
  let clockTimer: ReturnType<typeof setInterval> | null = null;
  let sse: EventSource | null = null;

  let activeFrame = $derived<FrameProfile | null>(data?.frame ?? null);
  let galleryIdx = $derived.by(() => {
    const list = data?.species ?? [];
    if (!list.length) return 0;
    if (galleryBirdName) {
      const i = list.findIndex((s) => s.common_name === galleryBirdName);
      if (i >= 0) return i;
    }
    return 0;
  });
  let modalSpecies = $derived<SpeciesSummary | null>(
    modalSpeciesName && data
      ? data.species.find((s) => s.common_name === modalSpeciesName) ??
          (modalFallbackSpecies?.common_name === modalSpeciesName ? modalFallbackSpecies : null)
      : null
  );

  function parseSunMinutes(label?: string): number | null {
    if (!label) return null;
    const m = label.trim().match(/^(\d{1,2}):(\d{2})\s*(AM|PM)?$/i);
    if (!m) return null;
    let hr = Number(m[1]);
    const min = Number(m[2]);
    const ap = (m[3] || '').toUpperCase();
    if (ap === 'PM' && hr < 12) hr += 12;
    if (ap === 'AM' && hr === 12) hr = 0;
    return hr * 60 + min;
  }

  let autoNight = $derived.by(() => {
    const f = activeFrame;
    if (!f) return false;
    const mode = f.night_mode ?? (f.night_start === f.night_end ? 'off' : 'custom');
    if (mode === 'off') return false;
    if (mode === 'sun') {
      if (data?.weather?.available) {
        const ssOff = f.sunset_offset_min ?? 0;
        const srOff = f.sunrise_offset_min ?? 0;
        if (ssOff === 0 && srOff === 0) {
          return !data.weather.is_day;
        }
        const ss = parseSunMinutes(data.weather.sunset);
        const sr = parseSunMinutes(data.weather.sunrise);
        if (ss !== null && sr !== null) {
          const start = (((ss + ssOff) % 1440) + 1440) % 1440;
          const end = (((sr + srOff) % 1440) + 1440) % 1440;
          const cur = (data.local_hour ?? new Date().getHours()) * 60 + new Date().getMinutes();
          if (start === end) return false;
          return start > end ? cur >= start || cur < end : cur >= start && cur < end;
        }
        return !data.weather.is_day;
      }
      const h = data?.local_hour ?? new Date().getHours();
      return h >= 21 || h < 6;
    }
    const h = data?.local_hour ?? new Date().getHours();
    const s = f.night_start;
    const e = f.night_end;
    if (s === e) return false;
    return s > e ? h >= s || h < e : h >= s && h < e;
  });

  let nightActive = $derived(manualNight !== null ? manualNight : autoNight);

  function syncURL() {
    const params = new URLSearchParams();
    if (frameId && frameId !== 'default') params.set('frame', frameId);
    if (view === 'species' && range !== 'today') params.set('range', range);
    let path = `/${view}`;
    if (modalSpecies) {
      path = `/species/${slugify(modalSpecies.common_name)}`;
    }
    const qs = params.toString();
    const nextUrl = qs ? `${path}?${qs}` : path;
    if (window.location.pathname + window.location.search !== nextUrl) {
      window.history.replaceState(null, '', nextUrl);
    }
  }

  function updateClock() {
    const now = new Date();
    const tz = data?.timezone && data.timezone !== 'Local' ? data.timezone : undefined;
    if (tz) {
      try {
        const full = now.toLocaleTimeString('en-US', {
          hour: 'numeric',
          minute: '2-digit',
          hour12: true,
          timeZone: tz
        });
        clockText = full;
        clock24Short = full.replace(/\s*(AM|PM)$/i, '');
        dateText = now.toLocaleDateString('en-US', {
          weekday: 'long',
          month: 'long',
          day: 'numeric',
          timeZone: tz
        });
        return;
      } catch {
        // Fall through to server UTC offset
      }
    }
    const displayNow =
      typeof data?.tz_offset_min === 'number'
        ? new Date(now.getTime() + (data.tz_offset_min + now.getTimezoneOffset()) * 60000)
        : now;
    const h = displayNow.getHours();
    const m = String(displayNow.getMinutes()).padStart(2, '0');
    const h12 = h % 12 || 12;
    clockText = `${h12}:${m} ${h >= 12 ? 'PM' : 'AM'}`;
    clock24Short = `${h12}:${m}`;
    dateText = displayNow.toLocaleDateString('en-US', { weekday: 'long', month: 'long', day: 'numeric' });
  }

  function applyTheme(theme: string) {
    document.body.classList.toggle('theme-paper', theme === 'paper');
  }

  function resetIdle() {
    dockHidden = false;
    if (idleTimer) clearTimeout(idleTimer);
    if (view === 'gallery') {
      idleTimer = setTimeout(() => {
        if (view === 'gallery') dockHidden = true;
      }, 6500);
    }
  }

  interface NativeBridge {
    getDeviceId?: () => string;
    getDeviceName?: () => string;
    setBrightness?: (level: number) => void;
    setVolume?: (percent: number) => void;
    screenOff?: () => void;
    screenOn?: () => void;
    reload?: () => void;
  }

  function nativeBridge(): NativeBridge | null {
    if (typeof window === 'undefined') return null;
    return (window as unknown as { PerchFrameNative?: NativeBridge }).PerchFrameNative ?? null;
  }

  $effect(() => {
    const scale = activeFrame?.ui_scale || 100;
    document.documentElement.style.zoom = scale === 100 ? '' : `${scale}%`;
  });

  let lastNativeNight: boolean | null = null;
  $effect(() => {
    const nb = nativeBridge();
    if (!nb || !data) return;
    if (lastNativeNight === nightActive) return;
    lastNativeNight = nightActive;
    if (nightActive) {
      nb.setBrightness?.(1);
      nb.screenOff?.();
    } else {
      nb.screenOn?.();
      nb.setBrightness?.(200);
    }
  });

  function ensureSlideTimer(force = false) {
    const sec = Math.max(8, activeFrame?.rotate_sec ?? 20);
    if (!force && slideTimer && activeRotateSec === sec) return;
    activeRotateSec = sec;
    if (slideTimer) clearInterval(slideTimer);
    slideTimer = setInterval(() => {
      if (view === 'gallery' && !modalSpeciesName && !nightActive && data && data.species.length > 1) {
        const nextIdx = (galleryIdx + 1) % data.species.length;
        galleryBirdName = data.species[nextIdx].common_name;
      }
    }, sec * 1000);
  }

  async function load(r: RangeMode = range) {
    const seq = ++loadSeq;
    try {
      const next = await fetchState(r, frameId);
      if (seq !== loadSeq) return;
      data = next;
      loadError = '';
      updateClock();
      frameId = next.frame_id;
      applyTheme(next.frame.theme);
      if (!userPickedView && next.frame.default_view) {
        view = next.frame.default_view;
      }
      if (!next.birdnet_online && !next.settings.setup_completed && !setupDismissed) {
        setupOpen = true;
        setupAutoOpened = true;
      } else if (next.birdnet_online && setupAutoOpened) {
        setupOpen = false;
        setupAutoOpened = false;
      }
      if (pendingBirdSlug) {
        const found = next.species.find((s) => slugify(s.common_name) === pendingBirdSlug);
        if (found) {
          modalSpeciesName = found.common_name;
          galleryBirdName = found.common_name;
        }
        pendingBirdSlug = '';
      }
      if (!galleryBirdName && next.species.length > 0) {
        galleryBirdName = next.species[0].common_name;
      }
      ensureSlideTimer(false);
      syncURL();
    } catch (e) {
      if (seq === loadSeq) {
        loadError = e instanceof Error ? e.message : 'Unable to reach PerchFrame';
        if (data) {
          data = { ...data, birdnet_online: false };
        }
      }
    }
  }

  function connectSSE() {
    if (sse) sse.close();
    const nb = nativeBridge();
    const nativeParam = nb ? `&native=1&name=${encodeURIComponent(nb.getDeviceName?.() || '')}` : '';
    sse = new EventSource(`/api/events?frame=${encodeURIComponent(frameId)}${nativeParam}`);
    sse.addEventListener('detection', (ev) => {
      try {
        const det: Detection = JSON.parse((ev as MessageEvent).data);
        arrival = det;
        if (toastTimer) clearTimeout(toastTimer);
        toastTimer = setTimeout(() => (arrival = null), 10000);
        if (det.is_life_bird) {
          celebrateBird = det.common_name;
          if (celebrateTimer) clearTimeout(celebrateTimer);
          celebrateTimer = setTimeout(() => (celebrateBird = ''), 5500);
        }
        if (activeFrame?.has_audio !== false && activeFrame?.chime) playGentleChime();
        load(range).then(() => {
          if (data && view === 'gallery') {
            const match = data.species.find((s) => s.common_name.toLowerCase() === det.common_name.toLowerCase());
            if (match) galleryBirdName = match.common_name;
          }
        });
      } catch {
        // Ignore
      }
    });
    sse.addEventListener('frame_updated', (ev) => {
      try {
        const fp: FrameProfile = JSON.parse((ev as MessageEvent).data);
        if (data && fp.id === data.frame_id) {
          const mediaChanged =
            data.frame.media_style !== fp.media_style ||
            data.frame.media_mode !== fp.media_mode ||
            data.frame.media_rotate_hours !== fp.media_rotate_hours ||
            data.frame.media_rotate_offset !== fp.media_rotate_offset ||
            (data.frame.media_priority ?? []).join(',') !== (fp.media_priority ?? []).join(',');
          data = { ...data, frame: fp };
          applyTheme(fp.theme);
          ensureSlideTimer(false);
          if (mediaChanged) load(range);
        }
      } catch {
        // Ignore
      }
    });
    sse.addEventListener('frame_command', (ev) => {
      try {
        const nb = nativeBridge();
        const cmd: { action: string; view?: ViewName; bird?: string; value?: number } = JSON.parse((ev as MessageEvent).data);
        if (cmd.action === 'brightness' && typeof cmd.value === 'number') {
          nb?.setBrightness?.(cmd.value);
          return;
        }
        if (cmd.action === 'volume' && typeof cmd.value === 'number') {
          nb?.setVolume?.(cmd.value);
          return;
        }
        if (cmd.action === 'screen_off') {
          nb?.screenOff?.();
          return;
        }
        // Keep the Yard control panel open when driving another display of the same frame profile
        if (view === 'yard') return;
        if (cmd.action === 'reload') {
          if (nb?.reload) nb.reload();
          else window.location.reload();
        } else if (cmd.action === 'night') {
          manualNight = true;
          nb?.setBrightness?.(1);
          nb?.screenOff?.();
        } else if (cmd.action === 'wake') {
          manualNight = false;
          nb?.screenOn?.();
          nb?.setBrightness?.(200);
        } else if (cmd.action === 'show_bird' && cmd.bird) {
          manualNight = false;
          userPickedView = true;
          view = 'gallery';
          modalSpeciesName = '';
          galleryBirdName = cmd.bird;
          ensureSlideTimer(true);
          syncURL();
        } else if (cmd.action === 'view' && cmd.view) {
          manualNight = false;
          userPickedView = true;
          view = cmd.view;
          modalSpeciesName = '';
          syncURL();
        }
      } catch {
        // Ignore
      }
    });
  }

  function switchView(next: ViewName) {
    userPickedView = true;
    view = next;
    modalSpeciesName = '';
    resetIdle();
    syncURL();
  }

  function openModal(sp: SpeciesSummary) {
    modalSpeciesName = sp.common_name;
    modalFallbackSpecies = sp;
    syncURL();
  }

  function closeModal() {
    modalSpeciesName = '';
    modalFallbackSpecies = null;
    syncURL();
  }

  function handleRangeChange(next: RangeMode) {
    range = next;
    load(next);
  }

  async function handleUpdateSettings(next: UISettings) {
    const saved = await saveSettings(next);
    if (data) {
      data = { ...data, settings: saved };
    }
    await load(range);
  }

  async function handleUpdateFrame(fp: FrameProfile) {
    await saveFrame(fp);
    await load(range);
  }

  function handlePlay(url: string) {
    if (!audioEl || !url) return;
    if (playingUrl === url && !audioEl.paused) {
      audioEl.pause();
      isPlaying = false;
      return;
    }
    if (playingUrl !== url) {
      audioProgress = 0;
    }
    playingUrl = url;
    audioEl.src = url;
    audioEl.play().then(() => (isPlaying = true)).catch(() => (isPlaying = false));
  }

  function openArrival() {
    if (!arrival || !data) return;
    const match = data.species.find((s) => s.common_name.toLowerCase() === arrival!.common_name.toLowerCase());
    if (match) galleryBirdName = match.common_name;
    switchView('gallery');
    arrival = null;
  }

  onMount(() => {
    updateClock();
    clockTimer = setInterval(updateClock, 10000);
    load(range);
    connectSSE();
    pollTimer = setInterval(() => load(range), 25000);
    resetIdle();
  });

  onDestroy(() => {
    if (idleTimer) clearTimeout(idleTimer);
    if (slideTimer) clearInterval(slideTimer);
    if (toastTimer) clearTimeout(toastTimer);
    if (celebrateTimer) clearTimeout(celebrateTimer);
    if (pollTimer) clearInterval(pollTimer);
    if (clockTimer) clearInterval(clockTimer);
    if (sse) sse.close();
  });
</script>

<main class="shell" onpointerdown={resetIdle}>
  {#if data && !data.birdnet_online && view !== 'gallery'}
    <div class="offline-banner" role="status" aria-live="polite">
      <span class="live-dot" style="background:#f59e0b"></span>
      Reconnecting to BirdNET-Go...
      <button type="button" class="action-btn" onclick={() => load(range)}>Retry</button>
    </div>
  {/if}

  {#if arrival}
    <button class="arrival" aria-live="polite" onclick={openArrival}>
      <img src={arrival.photo_url} alt={arrival.common_name} />
      <div class="arrival-text">
        <div class="kicker">
          {arrival.is_life_bird ? '★ NEW LIFE BIRD' : 'JUST HEARD'} · {arrival.source} · {arrival.confidence}%
        </div>
        <div class="title">{arrival.common_name}</div>
      </div>
    </button>
  {/if}

  {#if data}
    {#if view === 'gallery'}
      <GalleryView
        state={data}
        index={galleryIdx}
        {clockText}
        {dateText}
        dockHidden={dockHidden || Boolean(activeFrame?.hide_dock)}
        modalOpen={Boolean(modalSpecies || setupOpen || nightActive)}
        {celebrateBird}
        {playingUrl}
        {isPlaying}
        onStep={(d) => {
          if (data && data.species.length) {
            const nextIdx = (galleryIdx + d + data.species.length) % data.species.length;
            galleryBirdName = data.species[nextIdx].common_name;
            ensureSlideTimer(true);
          }
        }}
        onJump={(i) => {
          if (data?.species[i]) {
            galleryBirdName = data.species[i].common_name;
            ensureSlideTimer(true);
          }
        }}
        onPlay={handlePlay}
        onOpenModal={openModal}
      />
    {:else if view === 'shadowbox'}
      <ShadowboxView
        state={data}
        onOpenModal={openModal}
      />
    {:else if view === 'journal'}
      <JournalView
        state={data}
        {playingUrl}
        {isPlaying}
        {audioProgress}
        onPlay={handlePlay}
        onOpenModal={openModal}
      />
    {:else if view === 'species'}
      <SpeciesView
        state={data}
        {range}
        onRangeChange={handleRangeChange}
        onOpenModal={openModal}
      />
    {:else}
      <YardView
        state={data}
        onUpdateFrame={handleUpdateFrame}
        onReload={() => load(range)}
        onPreviewNight={() => (manualNight = true)}
        onOpenSetup={() => (setupOpen = true)}
      />
    {/if}

    <SetupWizard
      open={setupOpen}
      settings={data.settings}
      envManagedBirdNET={Boolean(data.env_managed_birdnet)}
      envManagedGo2RTC={Boolean(data.env_managed_go2rtc)}
      onSave={async (next) => {
        await handleUpdateSettings(next);
      }}
      onClose={() => {
        setupOpen = false;
        setupDismissed = true;
      }}
    />

    <SpeciesModal
      species={modalSpecies}
      detections={data.detections}
      hasPin={data.has_pin}
      hasAudio={data.frame.has_audio !== false}
      mediaStyle={data.active_media_style ?? data.frame.media_style}
      propsMode={data.frame.props_mode}
      critterMode={data.frame.critter_mode ?? 'badge'}
      weather={data.weather}
      localHour={data.local_hour}
      frames={data.frames}
      currentFrameId={data.frame_id}
      {playingUrl}
      {isPlaying}
      onPlay={handlePlay}
      onClose={closeModal}
      onMutated={() => load(range)}
    />

    <NightClock
      active={nightActive}
      clockText={clock24Short}
      {dateText}
      lastBird={data.detections[0]?.common_name || 'the dawn chorus'}
      onWake={() => (manualNight = false)}
    />
  {:else}
    <div class="loading">
      <div>{loadError ? `Could not reach PerchFrame (${loadError})` : 'Connecting to PerchFrame...'}</div>
      {#if loadError}
        <button type="button" class="action-btn primary" style="margin-top:14px" onclick={() => load(range)}>
          Retry
        </button>
      {/if}
    </div>
  {/if}

  {#if !activeFrame?.hide_dock || forceShowDock}
    <nav
      class="dock"
      aria-label="Primary views"
      class:hidden={dockHidden && view === 'gallery' && !forceShowDock}
      inert={dockHidden && view === 'gallery' && !forceShowDock}
    >
      <button class:active={view === 'gallery'} aria-current={view === 'gallery' ? 'page' : undefined} onclick={() => switchView('gallery')}>Gallery</button>
      <button class:active={view === 'shadowbox'} aria-current={view === 'shadowbox' ? 'page' : undefined} onclick={() => switchView('shadowbox')}>Shadowbox</button>
      <button class:active={view === 'journal'} aria-current={view === 'journal' ? 'page' : undefined} onclick={() => switchView('journal')}>Journal</button>
      <button class:active={view === 'species'} aria-current={view === 'species' ? 'page' : undefined} onclick={() => switchView('species')}>Species</button>
      {#if !activeFrame?.lock_frame || (data?.has_pin && data?.admin_unlocked)}
        <button class:active={view === 'yard'} aria-current={view === 'yard' ? 'page' : undefined} onclick={() => switchView('yard')}>Yard</button>
      {/if}
    </nav>
  {:else}
    <button
      class="dock-reveal"
      aria-label="Show navigation dock"
      onclick={() => (forceShowDock = true)}
    >
      •••
    </button>
  {/if}

  <audio
    bind:this={audioEl}
    preload="none"
    ontimeupdate={() => {
      if (audioEl?.duration) audioProgress = (audioEl.currentTime / audioEl.duration) * 100;
    }}
    onpause={() => {
      isPlaying = false;
    }}
    onerror={() => {
      isPlaying = false;
      audioProgress = 0;
    }}
    onended={() => {
      isPlaying = false;
      audioProgress = 0;
    }}
  ></audio>
</main>

<style>
  .shell {
    position: relative;
    width: 100%;
    height: 100%;
    overflow: hidden;
    background: var(--bg);
  }

  .loading {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    padding: 24px;
    text-align: center;
    font-family: var(--serif);
    font-style: italic;
    font-size: 22px;
    color: var(--muted);
  }

  .offline-banner {
    position: absolute;
    top: 12px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 62;
    display: inline-flex;
    align-items: center;
    gap: 10px;
    padding: 6px 14px;
    border-radius: 999px;
    background: var(--surface);
    border: 1px solid rgba(245, 158, 11, 0.5);
    box-shadow: 0 10px 28px rgba(0, 0, 0, 0.4);
    font-size: 13px;
    font-weight: 600;
  }

  .arrival {
    position: absolute;
    top: 22px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 65;
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 9px 20px 9px 9px;
    border-radius: 999px;
    background: rgba(10, 32, 20, 0.92);
    border: 1px solid rgba(74, 222, 128, 0.6);
    box-shadow: 0 18px 50px rgba(0, 0, 0, 0.55);
    backdrop-filter: blur(16px);
    color: #ecfdf5;
    cursor: pointer;
    text-align: left;
  }

  .arrival img {
    width: 44px;
    height: 44px;
    border-radius: 50%;
    object-fit: cover;
    border: 2px solid #4ade80;
  }

  .arrival-text .kicker {
    font-size: 11px;
    font-weight: 800;
    letter-spacing: 0.08em;
    color: #4ade80;
  }

  .arrival-text .title {
    font-family: var(--serif);
    font-size: 18px;
    font-weight: 700;
  }

  .dock {
    position: absolute;
    bottom: 18px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 50;
    display: flex;
    gap: 6px;
    padding: 6px;
    max-width: calc(100vw - 16px);
    border-radius: 999px;
    background: var(--glass);
    border: 1px solid var(--glass-border);
    backdrop-filter: blur(18px);
    box-shadow: 0 14px 40px rgba(0, 0, 0, 0.45);
    transition: transform 0.35s ease, opacity 0.35s ease;
  }

  .dock.hidden {
    transform: translateX(-50%) translateY(90px);
    opacity: 0;
    pointer-events: none;
  }

  .dock button {
    border: none;
    background: transparent;
    color: var(--muted);
    font-size: 14px;
    font-weight: 700;
    padding: 10px 18px;
    border-radius: 999px;
    cursor: pointer;
    white-space: nowrap;
  }

  .dock button.active {
    background: var(--accent);
    color: var(--accent-ink);
  }

  .dock-reveal {
    position: absolute;
    bottom: 10px;
    right: 12px;
    z-index: 50;
    border: 1px solid var(--glass-border);
    background: var(--glass);
    color: var(--muted);
    border-radius: 999px;
    min-width: 44px;
    min-height: 36px;
    padding: 4px 12px;
    font-size: 13px;
    cursor: pointer;
  }

  @media (max-width: 560px) {
    .dock {
      bottom: 12px;
      gap: 2px;
      padding: 4px;
    }

    .dock button {
      font-size: 12px;
      padding: 9px 10px;
    }

    .arrival {
      max-width: calc(100vw - 24px);
    }
  }
</style>
