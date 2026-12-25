<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { fetchState, handleBirdImgError, playGentleChime, reportFrameNow, saveFrame, saveSettings } from './lib/api';
  import type {
    Detection,
    FrameProfile,
    RangeMode,
    SpeciesSummary,
    StateResponse,
    ThemeMode,
    UISettings,
    ViewName
  } from './lib/types';
  import GalleryView from './views/GalleryView.svelte';
  import ShadowboxView from './views/ShadowboxView.svelte';
  import JournalView from './views/JournalView.svelte';
  import SpeciesView from './views/SpeciesView.svelte';
  import YardView from './views/YardView.svelte';
  import ArtworkView from './views/ArtworkView.svelte';
  import SpeciesModal from './lib/components/SpeciesModal.svelte';
  import NightClock from './lib/components/NightClock.svelte';
  import SetupWizard from './lib/components/SetupWizard.svelte';
  import GridFrameView from './lib/components/GridFrameView.svelte';
  import { isFrameNightNow } from './lib/night';
  import { applyYardThemeToBody, isLightThemeMode, loadYardTheme, saveYardTheme, type YardThemeId } from './lib/yardTheme';

  function slugify(name: string): string {
    return name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
  }

  type YardTab = 'overview' | 'frames' | 'integrations';

  const VALID_THEMES: ThemeMode[] = ['light', 'paper', 'sage', 'dark', 'slate', 'dusk'];

  const ROUTE_BASE = (() => {
    if (typeof window === 'undefined') return '';
    const m = window.location.pathname.match(/^(.*\/demo)(?:\/|$)/);
    return m ? m[1] : '';
  })();

  function parseRoute() {
    const u = new URL(window.location.href);
    const frameId = (u.searchParams.get('frame') || 'default').trim().toLowerCase() || 'default';
    const r = u.searchParams.get('range');
    const range: RangeMode = r === '7d' || r === 'all' ? r : 'today';
    const relPath = ROUTE_BASE && u.pathname.startsWith(ROUTE_BASE) ? u.pathname.slice(ROUTE_BASE.length) : u.pathname;
    const segs = relPath.replace(/^\/+|\/+$/g, '').split('/').filter(Boolean);
    const qView = (u.searchParams.get('view') || '').trim().toLowerCase();
    const artworkPage = segs[0] === 'artwork' || qView === 'artwork';
    const rawTheme = (u.searchParams.get('theme') || '').trim().toLowerCase();
    const artworkTheme: ThemeMode | null = VALID_THEMES.includes(rawTheme as ThemeMode)
      ? (rawTheme as ThemeMode)
      : null;
    let view: ViewName | null = null;
    let birdSlug = u.searchParams.get('bird') || '';
    let yardTab: YardTab = 'overview';
    let yardEditFrame = '';
    let yardFrameTab: 'display' | 'schedule' | 'device' = 'display';
    let yardStudioOpen = false;
    let yardStudioSlide = Math.max(0, Number(u.searchParams.get('slide')) || 0);
    if (segs[0] === 'gallery' || segs[0] === 'shadowbox' || segs[0] === 'journal' || segs[0] === 'species' || segs[0] === 'yard') {
      view = segs[0];
    } else if (segs[0] === 'manage') {
      view = 'yard';
    } else if (qView === 'gallery' || qView === 'shadowbox' || qView === 'journal' || qView === 'species' || qView === 'yard') {
      view = qView;
    } else if (qView === 'manage') {
      view = 'yard';
    }
    if (segs[0] === 'species' && segs[1]) {
      birdSlug = segs[1];
    }
    if (segs[0] === 'yard' || segs[0] === 'manage') {
      if (segs[1] === 'frames' || segs[1] === 'integrations') {
        yardTab = segs[1];
      } else if (segs[1] === 'settings') {
        yardTab = 'integrations';
      }
      if (segs[1] === 'frames' && segs[2]) {
        yardEditFrame = decodeURIComponent(segs[2]);
        if (segs[3] === 'studio') {
          yardStudioOpen = true;
        } else if (segs[3] === 'day-night' || segs[3] === 'schedule') {
          yardFrameTab = 'schedule';
        } else if (segs[3] === 'device') {
          yardFrameTab = 'device';
        }
      }
    }
    return { frameId, artworkPage, artworkTheme, view, range, birdSlug, yardTab, yardEditFrame, yardFrameTab, yardStudioOpen, yardStudioSlide };
  }

  const init = parseRoute();

  let frameId = $state(init.frameId);
  let artworkPage = $state(init.artworkPage);
  let artworkTheme = $state<ThemeMode>(init.artworkTheme ?? 'dark');
  let artworkThemeExplicit = $state(init.artworkTheme !== null);
  let data = $state<StateResponse | null>(null);
  let view = $state<ViewName>(init.view ?? 'gallery');
  let userPickedView = $state(init.view !== null);
  let range = $state<RangeMode>(init.range);
  let pendingBirdSlug = $state(init.birdSlug);
  let yardTab = $state<YardTab>(init.yardTab);
  let yardEditFrame = $state(init.yardEditFrame);
  let yardFrameTab = $state<'display' | 'schedule' | 'device'>(init.yardFrameTab);
  let yardStudioOpen = $state(init.yardStudioOpen);
  let yardStudioSlide = $state(init.yardStudioSlide);
  let yardStudioDirty = $state(false);
  let yardTheme = $state<YardThemeId>(loadYardTheme());
  let systemThemeTick = $state(0);
  let previewSlideIdx = $state<number | null>(null);
  let galleryBirdName = $state('');
  let reelFocusSeq = $state(0);
  let reelNowInfo = $state<{ view: string; bird: string } | null>(null);
  let dockHidden = $state(false);
  let forceShowDock = $state(false);
  let previewDockHover = $state(false);
  let modalSpeciesName = $state('');
  let modalFallbackSpecies = $state<SpeciesSummary | null>(null);
  let arrival = $state<Detection | null>(null);
  let celebrateBird = $state('');
  let celebrateTimer: ReturnType<typeof setTimeout> | null = null;
  let loadError = $state('');
  let manualNight = $state<boolean | null>(null);
  let setupOpen = $state(false);
  let setupPreviewTheme = $state<ThemeMode | null>(null);
  let setupAutoOpened = $state(false);
  let setupDismissed = $state(false);

  let clockText = $state('');
  let clock24Short = $state('');
  let clock24Full = $state('');
  let dateText = $state('');
  let localMinutesNow = $state<number | undefined>(undefined);
  let nightPeekTimer: ReturnType<typeof setTimeout> | null = null;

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

  let browsingViaSwitcher = $state(false);
  let isPairedDisplay = $derived(Boolean(nativeBridge()) || (frameId !== 'default' && !browsingViaSwitcher));
  let autoNight = $derived(
    isPairedDisplay ? isFrameNightNow(activeFrame, data?.weather, data?.local_hour, localMinutesNow) : false
  );
  let prevAutoNight: boolean | null = null;
  $effect(() => {
    const curAuto = autoNight;
    if (prevAutoNight !== null && prevAutoNight !== curAuto) {
      // Sunset or sunrise transition clears any temporary manual sleep/wake override
      manualNight = null;
      if (nightPeekTimer) {
        clearTimeout(nightPeekTimer);
        nightPeekTimer = null;
      }
      if (!curAuto && activeFrame?.manual_night && !isPreview && !browsingViaSwitcher) {
        void reportFrameNow(frameId, { night: false, clear_manual_night: true });
      }
    }
    prevAutoNight = curAuto;
  });

  let prevServerManualNight: boolean | null = null;
  $effect(() => {
    const serverManual = Boolean(activeFrame?.manual_night);
    if (serverManual && prevServerManualNight !== true) {
      manualNight = true;
      if (nightPeekTimer) {
        clearTimeout(nightPeekTimer);
        nightPeekTimer = null;
      }
    } else if (!serverManual && prevServerManualNight === true && manualNight === true) {
      manualNight = null;
    }
    prevServerManualNight = serverManual;
  });

  const isPreview =
    typeof window !== 'undefined' && new URLSearchParams(window.location.search).get('preview') === '1';
  const previewNight =
    typeof window !== 'undefined' && new URLSearchParams(window.location.search).get('night') === '1';

  function computeWindowDepth(): number {
    if (typeof window === 'undefined') return 0;
    let d = 0;
    let w: Window = window;
    while (d < 8) {
      try {
        if (!w.parent || w.parent === w) break;
        w = w.parent;
        d++;
      } catch {
        break;
      }
    }
    return d;
  }

  const previewDepth = computeWindowDepth();
  let yardceptionLevel = $derived(isPreview ? previewDepth + (view === 'yard' ? 1 : 0) : 0);

  let isFrameLockedForGuest = $derived(
    Boolean(activeFrame?.lock_frame && !(data?.has_pin && data?.admin_unlocked))
  );
  $effect(() => {
    if (!isPreview && isFrameLockedForGuest && view === 'yard') {
      view = activeFrame?.default_view || 'gallery';
      syncURL();
    }
  });

  let nightActive = $derived(
    artworkPage || view === 'yard' || setupOpen
      ? false
      : isPreview
        ? previewNight
        : (manualNight !== null ? manualNight : autoNight)
  );

  function syncURL(push = false) {
    if (artworkPage) {
      const params = new URLSearchParams();
      if (ROUTE_BASE) params.set('view', 'artwork');
      if (artworkThemeExplicit) params.set('theme', artworkTheme);
      const qs = params.toString();
      const baseArtPath = ROUTE_BASE ? `${ROUTE_BASE}/` : '/artwork';
      const nextUrl = qs ? `${baseArtPath}?${qs}` : baseArtPath;
      if (window.location.pathname + window.location.search !== nextUrl) {
        window.history.replaceState(null, '', nextUrl);
      }
      return;
    }
    const params = new URLSearchParams();
    if (ROUTE_BASE) params.set('view', view);
    if (frameId && frameId !== 'default' && !browsingViaSwitcher) params.set('frame', frameId);
    if (isPreview) params.set('preview', '1');
    if (view === 'species' && range !== 'today') params.set('range', range);
    let path = ROUTE_BASE ? `${ROUTE_BASE}/` : `/${view}`;
    if (!ROUTE_BASE && view === 'yard') {
      if (yardTab === 'frames') {
        if (yardEditFrame && yardStudioOpen) {
          path = `/yard/frames/${encodeURIComponent(yardEditFrame)}/studio`;
          if (yardStudioSlide > 0) params.set('slide', String(yardStudioSlide));
        } else {
          path = yardEditFrame
            ? `/yard/frames/${encodeURIComponent(yardEditFrame)}${yardFrameTab === 'schedule' ? '/day-night' : yardFrameTab === 'device' ? '/device' : ''}`
            : '/yard/frames';
        }
      } else if (yardTab === 'integrations') {
        path = '/yard/integrations';
      }
    }
    if (modalSpecies) {
      params.set('bird', slugify(modalSpecies.common_name));
    }
    const qs = params.toString();
    const nextUrl = qs ? `${path}?${qs}` : path;
    if (window.location.pathname + window.location.search !== nextUrl) {
      if (push && !isPreview) {
        window.history.pushState(null, '', nextUrl);
      } else {
        window.history.replaceState(null, '', nextUrl);
      }
    }
  }

  function formatDisplayDate(d: Date, tz?: string): string {
    const fmt = data?.settings?.date_format || 'mdy';
    if (fmt === 'iso') {
      const parts = new Intl.DateTimeFormat('en-CA', {
        year: 'numeric',
        month: '2-digit',
        day: '2-digit',
        ...(tz ? { timeZone: tz } : {})
      }).formatToParts(d);
      const y = parts.find((p) => p.type === 'year')?.value ?? '';
      const mo = parts.find((p) => p.type === 'month')?.value ?? '';
      const da = parts.find((p) => p.type === 'day')?.value ?? '';
      if (y && mo && da) return `${y}-${mo}-${da}`;
    }
    const locale = fmt === 'dmy' ? 'en-GB' : 'en-US';
    return d.toLocaleDateString(locale, {
      weekday: 'long',
      month: 'long',
      day: 'numeric',
      ...(tz ? { timeZone: tz } : {})
    });
  }

  function updateClock() {
    const now = new Date();
    const use24h = data?.settings?.time_format === '24h';
    const tz = data?.timezone && data.timezone !== 'Local' ? data.timezone : undefined;
    if (tz) {
      try {
        const full24 = now.toLocaleTimeString('en-GB', {
          hour: '2-digit',
          minute: '2-digit',
          hour12: false,
          timeZone: tz
        });
        clock24Full = full24;
        if (use24h) {
          clockText = full24;
          clock24Short = full24;
        } else {
          const full = now.toLocaleTimeString('en-US', {
            hour: 'numeric',
            minute: '2-digit',
            hour12: true,
            timeZone: tz
          });
          clockText = full;
          clock24Short = full.replace(/\s*(AM|PM)$/i, '');
        }
        const [hh, mm] = full24.split(':').map((x) => Number(x));
        if (Number.isFinite(hh) && Number.isFinite(mm)) {
          localMinutesNow = ((hh % 24) * 60 + mm) % 1440;
        }
        dateText = formatDisplayDate(now, tz);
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
    const h24Str = `${String(h).padStart(2, '0')}:${m}`;
    clock24Full = h24Str;
    if (use24h) {
      clockText = h24Str;
      clock24Short = h24Str;
    } else {
      clockText = `${h12}:${m} ${h >= 12 ? 'PM' : 'AM'}`;
      clock24Short = `${h12}:${m}`;
    }
    localMinutesNow = h * 60 + displayNow.getMinutes();
    dateText = formatDisplayDate(displayNow);
  }

  function applyTheme(theme: string) {
    if (artworkPage || (setupOpen && setupPreviewTheme)) return;
    const t = theme || 'dark';
    if (view !== 'yard') {
      document.body.dataset.frameTheme = t;
      document.body.classList.toggle('theme-paper', isLightThemeMode(t));
    }
  }

  $effect(() => {
    void systemThemeTick;
    if (artworkPage) {
      applyYardThemeToBody(false, yardTheme);
      document.body.dataset.frameTheme = artworkTheme;
      document.body.classList.toggle('theme-paper', isLightThemeMode(artworkTheme));
    } else if (setupOpen && setupPreviewTheme) {
      applyYardThemeToBody(false, yardTheme);
      document.body.dataset.frameTheme = setupPreviewTheme;
      document.body.classList.toggle('theme-paper', isLightThemeMode(setupPreviewTheme));
    } else if (view === 'yard') {
      delete document.body.dataset.frameTheme;
      applyYardThemeToBody(true, yardTheme);
    } else {
      applyYardThemeToBody(false, yardTheme);
      const t = activeFrame?.theme ?? data?.settings.theme ?? 'dark';
      document.body.dataset.frameTheme = t;
      document.body.classList.toggle('theme-paper', isLightThemeMode(t));
    }
  });

  $effect(() => {
    if (typeof window === 'undefined' || !window.matchMedia) return;
    const mq = window.matchMedia('(prefers-color-scheme: light)');
    const onChange = () => {
      systemThemeTick += 1;
    };
    mq.addEventListener?.('change', onChange);
    return () => mq.removeEventListener?.('change', onChange);
  });

  let lastInteractionAt = Date.now();
  let lastAutoCycleAt = Date.now();
  let viewCycleTimer: ReturnType<typeof setInterval> | null = null;

  function wakeFromNightPeek() {
    const hadServerManual = Boolean(activeFrame?.manual_night);
    manualNight = autoNight ? false : null;
    if (nightPeekTimer) {
      clearTimeout(nightPeekTimer);
      nightPeekTimer = null;
    }
    if (hadServerManual && !isPreview && !browsingViaSwitcher) {
      void reportFrameNow(frameId, { night: false, clear_manual_night: true });
    }
    if (autoNight) {
      nightPeekTimer = setTimeout(() => {
        if (autoNight && view !== 'yard') {
          manualNight = null;
        }
      }, 5 * 60 * 1000);
    }
  }

  function resetIdle() {
    lastInteractionAt = Date.now();
    dockHidden = false;
    if (autoNight && manualNight === false) {
      if (nightPeekTimer) clearTimeout(nightPeekTimer);
      nightPeekTimer = setTimeout(() => {
        if (autoNight && view !== 'yard') {
          manualNight = null;
        }
      }, 5 * 60 * 1000);
    }
    if (idleTimer) clearTimeout(idleTimer);
    idleTimer = setTimeout(() => {
      forceShowDock = false;
      if (view === 'gallery') dockHidden = true;
    }, 6500);
  }

  interface NativeBridge {
    getDeviceId?: () => string;
    getDeviceName?: () => string;
    getInfo?: () => string;
    setBrightness?: (level: number) => void;
    setVolume?: (percent: number) => void;
    setRearLight?: (on: boolean) => void;
    screenOff?: () => void;
    screenOn?: () => void;
    reload?: () => void;
    checkForUpdate?: () => void;
    installUpdate?: (tag: string, apkUrl: string, sha256: string) => void;
  }

  function nativeBridge(): NativeBridge | null {
    if (typeof window === 'undefined') return null;
    return (window as unknown as { PerchFrameNative?: NativeBridge }).PerchFrameNative ?? null;
  }

  $effect(() => {
    const scale = view === 'yard' ? 100 : (activeFrame?.ui_scale || 100);
    document.documentElement.style.zoom = scale === 100 ? '' : `${scale}%`;
    document.body.classList.toggle('ui-scaled', scale > 100);
    document.body.classList.toggle('native-kiosk', Boolean(nativeBridge()));
  });

  let hasReelLayout = $derived(
    Boolean(activeFrame?.layout && ((activeFrame.layout.slides?.length ?? 0) > 0 || activeFrame.layout.tiles.length > 0))
  );
  let hasMultiSlideReel = $derived(
    Boolean(activeFrame?.layout?.slides && activeFrame.layout.slides.filter((s) => !s.disabled).length > 1)
  );

  function nativeBridgeInfo(): { has_rear_light?: boolean; ip?: string } | null {
    const nb = nativeBridge();
    if (!nb?.getInfo) return null;
    try {
      return JSON.parse(nb.getInfo()) as { has_rear_light?: boolean; ip?: string };
    } catch {
      return null;
    }
  }

  let switchableFrames = $derived.by(() => {
    if (!data?.frames) return [];
    return [...data.frames].sort(
      (a, b) =>
        Number(a.id === 'default') - Number(b.id === 'default') ||
        Number(Boolean(b.online)) - Number(Boolean(a.online)) ||
        a.name.localeCompare(b.name)
    );
  });

  function switchFrame(nextId: string) {
    if (!nextId || nextId === frameId) return;
    browsingViaSwitcher = true;
    frameId = nextId;
    userPickedView = false;
    manualNight = null;
    connectSSE();
    void load(range);
  }

  let lastReportedNowKey = '';
  $effect(() => {
    if (isPreview || browsingViaSwitcher || !data || view === 'yard') return;
    const repView = view === 'gallery' && hasReelLayout && reelNowInfo ? reelNowInfo.view : view;
    const bird =
      view === 'gallery' && hasReelLayout && reelNowInfo
        ? reelNowInfo.bird
        : (data.species[galleryIdx]?.common_name ?? galleryBirdName);
    const info = nativeBridgeInfo();
    const hasRearLight = Boolean(info?.has_rear_light);
    const nativeIP = (info?.ip || '').trim();
    const key = `${frameId}|${repView}|${bird}|${nightActive}|${hasRearLight}|${nativeIP}`;
    if (key === lastReportedNowKey) return;
    lastReportedNowKey = key;
    void reportFrameNow(frameId, {
      view: repView,
      bird,
      night: nightActive,
      ...(nativeIP ? { ip: nativeIP } : {}),
      ...(hasRearLight ? { has_rear_light: true } : {})
    });
  });

  let lastNativeRearLight: boolean | null = null;
  $effect(() => {
    const nb = nativeBridge();
    if (!nb?.setRearLight || !data || !nativeBridgeInfo()?.has_rear_light) return;
    const desired = nightActive ? Boolean(activeFrame?.rear_light_night) : Boolean(activeFrame?.rear_light);
    if (lastNativeRearLight === desired) return;
    lastNativeRearLight = desired;
    nb.setRearLight(desired);
  });

  let lastNativeNightKey: string | null = null;
  $effect(() => {
    const nb = nativeBridge();
    if (!nb || !data) return;
    const screenOff = Boolean(activeFrame?.night_screen_off);
    const nightBrt = activeFrame?.night_brightness || 8;
    const dayBrt = activeFrame?.day_brightness || 0;
    const key = nightActive ? (screenOff ? 'off' : `dim:${nightBrt}`) : `awake:${dayBrt}`;
    if (lastNativeNightKey === key) return;
    lastNativeNightKey = key;
    if (key === 'off') {
      nb.setBrightness?.(1);
      nb.screenOff?.();
    } else if (key.startsWith('dim:')) {
      nb.screenOn?.();
      nb.setBrightness?.(nightBrt);
      if (nativeBridgeInfo()?.has_rear_light) nb.setRearLight?.(Boolean(activeFrame?.rear_light_night));
    } else {
      nb.screenOn?.();
      if (dayBrt >= 15) {
        nb.setBrightness?.(dayBrt);
      }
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
      if (artworkPage && !artworkThemeExplicit) {
        artworkTheme = next.frame.theme || next.settings.theme || 'dark';
      }
      applyTheme(next.frame.theme);
      if (!userPickedView && next.frame.default_view) {
        view = next.frame.default_view;
      }
      if (!artworkPage && !isPreview && !next.settings.setup_completed && !setupDismissed && (!next.birdnet_online || !next.env_managed_birdnet)) {
        setupOpen = true;
        setupAutoOpened = true;
      } else if (next.settings.setup_completed && setupAutoOpened) {
        setupOpen = false;
        setupAutoOpened = false;
      }
      if (pendingBirdSlug) {
        const found = next.species.find(
          (s) => slugify(s.common_name) === pendingBirdSlug || s.common_name.toLowerCase() === pendingBirdSlug.toLowerCase()
        );
        if (found) {
          galleryBirdName = found.common_name;
          if (!isPreview) {
            modalSpeciesName = found.common_name;
          }
        }
        pendingBirdSlug = '';
      }
      if (!galleryBirdName && next.species.length > 0) {
        galleryBirdName = next.species[0].common_name;
      }
      ensureSlideTimer(false);
      syncURL();
    } catch (e) {
      if (seq !== loadSeq) {
        return;
      }
      loadError = e instanceof Error ? e.message : 'Unable to reach PerchFrame';
      if (data) {
        data = { ...data, birdnet_online: false };
      } else {
        // Auto-retry initial load so a transient timeout or server restart never leaves the screen stuck.
        setTimeout(() => {
          if (!data && seq === loadSeq) {
            void load(r);
          }
        }, 3000);
      }
    }
  }

  let knownUIVersion = '';
  let reloadPending = false;
  let serverUpdatedInYard = $state(false);

  async function safeReload() {
    if (reloadPending || isPreview) return;
    reloadPending = true;
    const nb = nativeBridge();
    for (let attempt = 0; attempt < 15; attempt++) {
      try {
        const res = await fetch('/healthz', { cache: 'no-store' });
        if (res.ok) {
          if (nb?.reload) nb.reload();
          else window.location.reload();
          return;
        }
      } catch {
        // Server still restarting; wait and retry
      }
      await new Promise((r) => setTimeout(r, 2000));
    }
    reloadPending = false;
  }

  function ensureSSEConnected() {
    if (isPreview) return;
    if (!sse || sse.readyState === EventSource.CLOSED) {
      connectSSE();
    }
  }

  function connectSSE() {
    if (isPreview) return;
    if (sse) sse.close();
    const nb = nativeBridge();
    let apkVer = '';
    if (nb?.getInfo) {
      try {
        const info = JSON.parse(nb.getInfo());
        if (typeof info?.version === 'string') {
          const sha = typeof info?.sha256 === 'string' && info.sha256 ? ` (${info.sha256})` : '';
          apkVer = `${info.version}${sha}`;
        }
      } catch {
        // Ignore
      }
    }
    if (!apkVer && typeof window !== 'undefined') {
      const qVer = new URLSearchParams(window.location.search).get('pf_app_ver') || '';
      if (qVer) apkVer = qVer;
    }
    const nativeParam =
      nb && !isPreview
        ? `&native=1&name=${encodeURIComponent(nb.getDeviceName?.() || '')}${apkVer ? `&apk=${encodeURIComponent(apkVer)}` : ''}`
        : '';
    const previewParam = isPreview || browsingViaSwitcher ? '&preview=1' : '';
    const es = new EventSource(`/api/events?frame=${encodeURIComponent(frameId)}${nativeParam}${previewParam}`);
    sse = es;
    es.onerror = () => {
      if (es.readyState === EventSource.CLOSED && sse === es) {
        es.close();
        sse = null;
      }
    };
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
        if (!isPreview && !nightActive && activeFrame?.has_audio !== false && activeFrame?.chime && det.should_chime !== false) {
          playGentleChime();
        }
        const vm = activeFrame?.view_mode ?? (activeFrame?.auto_cycle_views ? 'cycle' : 'single');
        const cv = activeFrame?.cycle_views?.length ? activeFrame.cycle_views : ['gallery', 'shadowbox'];
        if (vm !== 'single' && view !== 'yard' && view !== 'gallery' && cv.includes('gallery') && !modalSpeciesName && !setupOpen && !nightActive) {
          view = 'gallery';
          lastAutoCycleAt = Date.now();
          syncURL();
        }
        load(range).then(() => {
          if (data && view === 'gallery' && !hasReelLayout) {
            const match = data.species.find((s) => s.common_name.toLowerCase() === det.common_name.toLowerCase());
            if (match) galleryBirdName = match.common_name;
          }
        });
      } catch {
        // Ignore
      }
    });
    sse.addEventListener('frame_now', (ev) => {
      try {
        const msg = JSON.parse((ev as MessageEvent).data) as {
          frame_id?: string;
          current?: FrameProfile['current'];
          manual_night?: boolean;
        };
        if (data && msg.frame_id && msg.current) {
          const patch = (f: FrameProfile): FrameProfile =>
            f.id === msg.frame_id
              ? {
                  ...f,
                  current: msg.current,
                  ...(typeof msg.manual_night === 'boolean' ? { manual_night: msg.manual_night } : {})
                }
              : f;
          data = {
            ...data,
            frame: patch(data.frame),
            frames: data.frames.map(patch)
          };
        }
      } catch {
        // Ignore
      }
    });
    sse.addEventListener('settings', (ev) => {
      try {
        const st: UISettings = JSON.parse((ev as MessageEvent).data);
        if (data && st) {
          data = { ...data, title: st.title || data.title, settings: st };
        }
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
    sse.addEventListener('version', (ev) => {
      try {
        const info: { ui?: string } = JSON.parse((ev as MessageEvent).data);
        if (!info.ui || isPreview) return;
        if (!knownUIVersion) {
          knownUIVersion = info.ui;
        } else if (info.ui !== knownUIVersion) {
          knownUIVersion = info.ui;
          if (view === 'yard') {
            serverUpdatedInYard = true;
          } else {
            void safeReload();
          }
        }
      } catch {
        // Ignore
      }
    });
    sse.addEventListener('frame_command', (ev) => {
      try {
        const nb = nativeBridge();
        const cmd: {
          action: string;
          view?: ViewName;
          bird?: string;
          value?: number;
          version?: string;
          apk_url?: string;
          sha256?: string;
        } = JSON.parse((ev as MessageEvent).data);
        if (cmd.action === 'brightness' && typeof cmd.value === 'number') {
          if (nightActive && cmd.value >= 10) {
            wakeFromNightPeek();
            nb?.screenOn?.();
          }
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
        if (cmd.action === 'update_app') {
          wakeFromNightPeek();
          nb?.screenOn?.();
          if (nb?.installUpdate && cmd.apk_url) {
            void reportFrameNow(frameId, {
              ota_status: `Woke screen and opened ${cmd.version || 'APK'} Install prompt on frame. Tap Install on the touchscreen.`
            });
            nb.installUpdate(cmd.version || '', cmd.apk_url, cmd.sha256 || '');
          } else if (nb?.checkForUpdate) {
            let hasBridgeV3 = Boolean(nb?.installUpdate);
            if (!hasBridgeV3 && nb?.getInfo) {
              try {
                hasBridgeV3 = Number(JSON.parse(nb.getInfo())?.bridge) >= 3;
              } catch {
                // Ignore
              }
            }
            void reportFrameNow(frameId, {
              ota_status: hasBridgeV3
                ? 'Checking for latest app update on frame touchscreen…'
                : 'Command received on frame (running pre-v3 APK, which only checks GitHub Releases; empty until v0.1.0 is tagged). Flash once via USB at /flash/ or tag v0.1.0 on GitHub to upgrade to local-server OTA.'
            });
            nb.checkForUpdate();
          } else {
            void reportFrameNow(frameId, {
              ota_status: 'Device received command, but is running in a regular browser (or early APK without an OTA bridge).'
            });
          }
          return;
        }
        // Keep the Yard control panel open when driving another display of the same frame profile
        if (view === 'yard') return;
        if (cmd.action === 'reload') {
          void safeReload();
        } else if (cmd.action === 'night') {
          manualNight = true;
          if (activeFrame?.night_screen_off) {
            nb?.setBrightness?.(1);
            nb?.screenOff?.();
          } else {
            nb?.setBrightness?.(activeFrame?.night_brightness || 8);
            if (nativeBridgeInfo()?.has_rear_light) nb?.setRearLight?.(Boolean(activeFrame?.rear_light_night));
          }
        } else if (cmd.action === 'wake') {
          wakeFromNightPeek();
          nb?.screenOn?.();
          if ((activeFrame?.day_brightness || 0) >= 15) {
            nb?.setBrightness?.(activeFrame!.day_brightness!);
          }
        } else if (cmd.action === 'show_bird' && cmd.bird) {
          wakeFromNightPeek();
          userPickedView = true;
          view = 'gallery';
          modalSpeciesName = '';
          galleryBirdName = cmd.bird;
          reelFocusSeq += 1;
          ensureSlideTimer(true);
          syncURL();
        } else if (cmd.action === 'view' && cmd.view) {
          wakeFromNightPeek();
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
    if (next === 'yard' && isFrameLockedForGuest) return;
    userPickedView = true;
    view = next;
    forceShowDock = false;
    modalSpeciesName = '';
    resetIdle();
    syncURL(true);
  }

  function openModal(sp: SpeciesSummary) {
    modalSpeciesName = sp.common_name;
    modalFallbackSpecies = sp;
    syncURL(true);
  }

  function closeModal() {
    modalSpeciesName = '';
    modalFallbackSpecies = null;
    syncURL(true);
  }

  function handleRangeChange(next: RangeMode) {
    range = next;
    syncURL(true);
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
    galleryBirdName = match ? match.common_name : arrival.common_name;
    reelFocusSeq += 1;
    switchView('gallery');
    arrival = null;
  }

  onMount(() => {
    updateClock();
    clockTimer = setInterval(updateClock, 10000);
    load(range);
    const onVisibility = () => {
      if (isPreview) return;
      if (document.hidden) {
        // Keep SSE connected on Android Kiosk tablets so overnight frames stay Online and wake on command
        if (!nativeBridge() && sse) {
          sse.close();
          sse = null;
        }
      } else {
        ensureSSEConnected();
        void load(range);
      }
    };
    const onUnload = () => {
      if (sse) {
        sse.close();
        sse = null;
      }
    };
    const onPopState = () => {
      if (isPreview) return;
      const r = parseRoute();
      if (yardStudioOpen && !r.yardStudioOpen && yardStudioDirty) {
        if (typeof window !== 'undefined' && !window.confirm('Discard unsaved Studio changes?')) {
          syncURL(true);
          return;
        }
        yardStudioDirty = false;
      }
      userPickedView = true;
      artworkPage = r.artworkPage;
      if (r.artworkTheme) {
        artworkTheme = r.artworkTheme;
        artworkThemeExplicit = true;
      }
      view = r.view === 'yard' && isFrameLockedForGuest ? 'gallery' : (r.view ?? 'gallery');
      yardTab = r.yardTab;
      yardEditFrame = r.yardEditFrame;
      yardFrameTab = r.yardFrameTab;
      yardStudioOpen = r.yardStudioOpen;
      yardStudioSlide = r.yardStudioSlide;
      const needReload = r.range !== range || r.frameId !== frameId;
      range = r.range;
      if (r.frameId !== frameId) {
        frameId = r.frameId;
        connectSSE();
      }
      if (needReload) {
        void load(range);
      }
      if (r.birdSlug && data) {
        const found = data.species.find((s) => slugify(s.common_name) === r.birdSlug);
        modalSpeciesName = found ? found.common_name : '';
      } else {
        modalSpeciesName = '';
      }
    };
    const onOnline = () => {
      if (isPreview) return;
      ensureSSEConnected();
      void load(range);
    };
    const onNativeOtaStatus = (ev: Event) => {
      if (isPreview) return;
      const msg = String((ev as CustomEvent<string>).detail || '').trim();
      if (msg) {
        void reportFrameNow(frameId, { ota_status: msg });
      }
    };
    const winAny = window as unknown as {
      __perchframeNativeTick?: () => void;
      __perchframeNativeWake?: () => void;
    };
    if (!isPreview) {
      connectSSE();
      winAny.__perchframeNativeTick = () => {
        updateClock();
        ensureSSEConnected();
        void load(range);
      };
      winAny.__perchframeNativeWake = () => {
        wakeFromNightPeek();
      };
      pollTimer = setInterval(() => {
        const nb = nativeBridge();
        // Skip redundant JS timer poll when Android's 30s nightHeartbeatRunnable is already driving wake polls.
        if (nb !== null && nightActive) return;
        if (!document.hidden || nb !== null) {
          ensureSSEConnected();
          void load(range);
        }
      }, 25000);
      document.addEventListener('visibilitychange', onVisibility);
      window.addEventListener('online', onOnline);
      window.addEventListener('pagehide', onUnload);
      window.addEventListener('beforeunload', onUnload);
      window.addEventListener('popstate', onPopState);
      window.addEventListener('pf-ota-status', onNativeOtaStatus);
    }
    const onPreviewMsg = (ev: MessageEvent) => {
      if (!isPreview || ev.origin !== window.location.origin) return;
      const msg = ev.data as { type?: string; frame?: FrameProfile; view?: ViewName; slide?: number; bird?: string; reload?: boolean } | null;
      if (!msg || typeof msg !== 'object') return;
      if (msg.type === 'perchframe_preview_view' && msg.view) {
        userPickedView = true;
        view = msg.view;
        previewSlideIdx = typeof msg.slide === 'number' ? msg.slide : null;
        modalSpeciesName = '';
        if (msg.bird) {
          galleryBirdName = msg.bird;
        }
      } else if (msg.type === 'perchframe_preview_update' && msg.frame && data) {
        const fp = msg.frame;
        const mediaChanged =
          data.frame.media_style !== fp.media_style ||
          data.frame.media_mode !== fp.media_mode ||
          data.frame.media_rotate_hours !== fp.media_rotate_hours ||
          data.frame.media_rotate_offset !== fp.media_rotate_offset ||
          (data.frame.media_priority ?? []).join(',') !== (fp.media_priority ?? []).join(',');
        data = { ...data, frame: fp };
        applyTheme(fp.theme);
        ensureSlideTimer(false);
        if (mediaChanged || msg.reload) load(range);
      }
    };
    if (isPreview) {
      window.addEventListener('message', onPreviewMsg);
    }
    viewCycleTimer = setInterval(() => {
      if (isPreview) return;
      if (modalSpeciesName || setupOpen || nightActive) return;
      if (view === 'yard') return;
      if (hasMultiSlideReel) {
        // When a guest taps Shadowbox/Journal/Species on a Reel frame, return to the Reel after 2m idle.
        if (view !== 'gallery' && Date.now() - lastInteractionAt >= 120_000) {
          view = 'gallery';
          syncURL();
        }
        return;
      }
      if (activeFrame?.layout && ((activeFrame.layout.slides?.length ?? 0) > 0 || activeFrame.layout.tiles.length > 0)) return;
      const vm = activeFrame?.view_mode ?? (activeFrame?.auto_cycle_views ? 'cycle' : 'single');
      if (vm === 'single') return;
      const pool: ViewName[] = activeFrame?.cycle_views?.length ? activeFrame.cycle_views : ['gallery', 'shadowbox'];
      if (pool.length < 2) return;
      const now = Date.now();
      const intervalMs = Math.max(1, activeFrame?.view_cycle_min ?? 3) * 60_000;
      if (now - lastInteractionAt < 120_000) return;
      if (now - lastAutoCycleAt < intervalMs) return;
      if (vm === 'random') {
        const candidates = pool.filter((v) => v !== view);
        view = candidates[Math.floor(Math.random() * candidates.length)] ?? pool[0];
      } else {
        const idx = pool.indexOf(view);
        view = pool[(idx + 1) % pool.length];
      }
      lastAutoCycleAt = now;
      syncURL();
    }, 15000);
    resetIdle();
    return () => {
      if (isPreview) window.removeEventListener('message', onPreviewMsg);
      else {
        delete winAny.__perchframeNativeTick;
        delete winAny.__perchframeNativeWake;
        document.removeEventListener('visibilitychange', onVisibility);
        window.removeEventListener('online', onOnline);
        window.removeEventListener('pagehide', onUnload);
        window.removeEventListener('beforeunload', onUnload);
        window.removeEventListener('popstate', onPopState);
        window.removeEventListener('pf-ota-status', onNativeOtaStatus);
      }
    };
  });

  onDestroy(() => {
    if (idleTimer) clearTimeout(idleTimer);
    if (nightPeekTimer) clearTimeout(nightPeekTimer);
    if (slideTimer) clearInterval(slideTimer);
    if (toastTimer) clearTimeout(toastTimer);
    if (celebrateTimer) clearTimeout(celebrateTimer);
    if (pollTimer) clearInterval(pollTimer);
    if (clockTimer) clearInterval(clockTimer);
    if (viewCycleTimer) clearInterval(viewCycleTimer);
    if (sse) sse.close();
  });
</script>

<main class="shell" onpointerdown={resetIdle}>
  {#if artworkPage}
    <ArtworkView
      theme={artworkTheme}
      customPacks={data?.custom_packs ?? []}
      onThemeChange={(t) => {
        artworkTheme = t;
        artworkThemeExplicit = true;
        syncURL();
      }}
    />
  {:else}
  {#if data && (!data.birdnet_online || loadError) && view !== 'gallery'}
    <div class="offline-banner" role="status" aria-live="polite">
      <span class="live-dot" style="background:#f59e0b"></span>
      {loadError ? 'Reconnecting to PerchFrame server…' : 'Reconnecting to BirdNET source…'}
      <button type="button" class="action-btn" onclick={() => load(range)}>Retry</button>
      {#if loadError}
        <button type="button" class="action-btn" onclick={() => window.location.reload()}>Reload</button>
      {/if}
    </div>
  {/if}

  {#if arrival}
    <div class="arrival" role="status" aria-live="polite">
      <button type="button" class="arrival-main" onclick={openArrival}>
        <img src={arrival.photo_url} alt={arrival.common_name} onerror={handleBirdImgError} />
        <div class="arrival-text">
          <div class="kicker">
            {arrival.is_life_bird ? '★ NEW LIFE BIRD' : 'JUST HEARD'} · {arrival.source}
          </div>
          <div class="title">{arrival.common_name}</div>
        </div>
      </button>
      {#if arrival.audio_url && activeFrame?.has_audio !== false}
        <button
          type="button"
          class="arrival-play"
          aria-label={`Play ${arrival.common_name} call`}
          onclick={(e) => {
            e.stopPropagation();
            if (arrival?.audio_url) handlePlay(arrival.audio_url);
          }}
        >
          {playingUrl === arrival.audio_url && isPlaying ? '■' : '▶'}
        </button>
      {/if}
    </div>
  {/if}

  {#if celebrateBird && view !== 'yard'}
    <div class="shell-life-celebration" aria-live="polite">
      <div class="shell-life-banner">★ New Life Bird! {celebrateBird}: First time in your yard!</div>
      {#each Array.from({ length: 14 }, (_, i) => i) as idx}
        <span
          class="shell-feather"
          style:left={`${6 + ((idx * 7) % 88)}%`}
          style:animation-delay={`${(idx % 5) * 0.14}s`}
        ></span>
      {/each}
    </div>
  {/if}

  {#if data}
    {#if view === 'gallery' && hasReelLayout && activeFrame?.layout}
      <GridFrameView
        state={data}
        layout={activeFrame.layout}
        forcedSlideIdx={isPreview ? previewSlideIdx : null}
        paused={Boolean(modalSpecies || setupOpen || nightActive)}
        dockHidden={dockHidden || Boolean(activeFrame?.hide_dock)}
        tvMat={Boolean(activeFrame?.tv_mat)}
        focusBird={galleryBirdName}
        focusSeq={reelFocusSeq}
        {clockText}
        clock24Text={clock24Full}
        {dateText}
        {playingUrl}
        {isPlaying}
        {audioProgress}
        {range}
        onRangeChange={handleRangeChange}
        onPlay={handlePlay}
        onNowChange={(info) => (reelNowInfo = info)}
        onOpenModal={openModal}
      />
    {:else if view === 'gallery'}
      <GalleryView
        state={data}
        index={galleryIdx}
        {clockText}
        {dateText}
        dockHidden={dockHidden || Boolean(activeFrame?.hide_dock)}
        modalOpen={Boolean(modalSpecies || setupOpen || nightActive)}
        celebrateBird=""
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
        dockHidden={Boolean(activeFrame?.hide_dock) && !forceShowDock}
        paused={Boolean(modalSpecies || setupOpen || nightActive)}
        onPlay={handlePlay}
        {playingUrl}
        {isPlaying}
        onOpenModal={openModal}
      />
    {:else if view === 'journal'}
      <JournalView
        state={data}
        dockHidden={Boolean(activeFrame?.hide_dock) && !forceShowDock}
        {playingUrl}
        {isPlaying}
        {audioProgress}
        onPlay={handlePlay}
        onOpenModal={openModal}
      />
    {:else if view === 'species'}
      <SpeciesView
        state={data}
        dockHidden={Boolean(activeFrame?.hide_dock) && !forceShowDock}
        {range}
        onRangeChange={handleRangeChange}
        onOpenModal={openModal}
      />
    {:else}
      <YardView
        state={data}
        activeTab={yardTab}
        selectedFrameId={yardEditFrame}
        frameSubTab={yardFrameTab}
        studioOpen={yardStudioOpen}
        studioSlideIdx={yardStudioSlide}
        {yardTheme}
        serverUpdated={serverUpdatedInYard}
        onSafeReload={() => {
          serverUpdatedInYard = false;
          void safeReload();
        }}
        onYardThemeChange={(id) => {
          yardTheme = id;
          saveYardTheme(id);
        }}
        onTabChange={(t) => {
          yardTab = t;
          yardStudioOpen = false;
          syncURL(true);
        }}
        onSelectFrame={(id) => {
          yardEditFrame = id;
          yardFrameTab = 'display';
          yardStudioOpen = false;
          syncURL(true);
        }}
        onFrameSubTabChange={(sub) => {
          yardFrameTab = sub;
          syncURL(true);
        }}
        onStudioChange={(open, slideIdx, push = false) => {
          yardStudioOpen = open;
          yardStudioSlide = slideIdx;
          if (!open) yardStudioDirty = false;
          syncURL(push);
        }}
        onStudioDirtyChange={(dirty) => {
          yardStudioDirty = dirty;
        }}
        onUpdateFrame={handleUpdateFrame}
        onReload={() => load(range)}
        onPreviewNight={() => (manualNight = true)}
        onOpenSetup={() => (setupOpen = true)}
      />
    {/if}

    <SetupWizard
      open={setupOpen}
      settings={data.settings}
      weather={data.weather}
      hasPin={data.has_pin}
      envManagedPin={Boolean(data.env_managed_pin)}
      envManagedBirdNET={Boolean(data.env_managed_birdnet)}
      envManagedGo2RTC={Boolean(data.env_managed_go2rtc)}
      onPreviewTheme={(t) => {
        setupPreviewTheme = t;
      }}
      onSave={async (next) => {
        const wasInitialSetup = !data?.settings.setup_completed;
        await handleUpdateSettings(next);
        setupPreviewTheme = null;
        if (wasInitialSetup && autoNight) {
          wakeFromNightPeek();
        }
      }}
      onClose={() => {
        setupPreviewTheme = null;
        setupOpen = false;
        setupDismissed = true;
      }}
    />

    <SpeciesModal
      species={modalSpecies}
      detections={data.detections}
      hasPin={data.has_pin}
      adminUnlocked={Boolean(data.admin_unlocked)}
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
      {audioProgress}
      onPlay={handlePlay}
      onClose={closeModal}
      onMutated={() => load(range)}
      onIgnoreSpecies={!data.has_pin || data.admin_unlocked
        ? async (commonName) => {
            if (!data) return;
            const cur = data.settings.ignored_species ?? [];
            if (!cur.some((n) => n.toLowerCase() === commonName.toLowerCase())) {
              await handleUpdateSettings({ ...data.settings, ignored_species: [...cur, commonName] });
            }
          }
        : undefined}
    />

    <NightClock
      active={nightActive}
      clockText={clock24Short}
      {dateText}
      lastBird={data.detections[0]?.common_name || ''}
      onWake={wakeFromNightPeek}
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

  {#if yardceptionLevel >= 2}
    <button
      type="button"
      class="yardception-pill"
      title="Return this preview layer to Gallery"
      onclick={() => switchView('gallery')}
    >
      <span>✦ Yard-ception ×{yardceptionLevel}</span>
      <span class="yc-reset">Exit</span>
    </button>
  {/if}

  {#if isPreview}
    <div
      class="preview-dock-zone"
      role="presentation"
      onpointerenter={() => (previewDockHover = true)}
      onpointerleave={() => (previewDockHover = false)}
    >
      <nav
        class="dock preview-dock"
        aria-label="Preview views"
        class:preview-hidden={!previewDockHover}
        inert={!previewDockHover}
      >
        <button class:active={view === 'gallery'} onclick={() => switchView('gallery')}>Gallery</button>
        <button class:active={view === 'shadowbox'} onclick={() => switchView('shadowbox')}>Shadowbox</button>
        <button class:active={view === 'journal'} onclick={() => switchView('journal')}>Journal</button>
        <button class:active={view === 'species'} onclick={() => switchView('species')}>Species</button>
        {#if !activeFrame?.lock_frame || (data?.has_pin && data?.admin_unlocked)}
          <button class:active={view === 'yard'} onclick={() => switchView('yard')}>Manage</button>
        {/if}
      </nav>
    </div>
  {:else if !activeFrame?.hide_dock || forceShowDock}
    <nav
      class="dock"
      aria-label="Primary views"
      class:hidden={dockHidden && view === 'gallery' && !forceShowDock}
      inert={dockHidden && view === 'gallery' && !forceShowDock}
    >
      <button
        class:active={view === 'gallery'}
        aria-current={view === 'gallery' ? 'page' : undefined}
        title={hasMultiSlideReel ? (view === 'gallery' ? 'Studio Reel playing' : 'Resume Studio Reel') : 'Gallery'}
        onclick={() => switchView('gallery')}
      >
        Gallery
        {#if hasMultiSlideReel}
          <span class="dock-reel-pill" class:paused={view !== 'gallery'}>Reel</span>
        {/if}
      </button>
      <button class:active={view === 'shadowbox'} aria-current={view === 'shadowbox' ? 'page' : undefined} onclick={() => switchView('shadowbox')}>Shadowbox</button>
      <button class:active={view === 'journal'} aria-current={view === 'journal' ? 'page' : undefined} onclick={() => switchView('journal')}>Journal</button>
      <button class:active={view === 'species'} aria-current={view === 'species' ? 'page' : undefined} onclick={() => switchView('species')}>Species</button>
      {#if !activeFrame?.lock_frame || (data?.has_pin && data?.admin_unlocked)}
        <button class:active={view === 'yard'} aria-current={view === 'yard' ? 'page' : undefined} onclick={() => switchView('yard')}>
          {#if data?.has_pin && !data?.admin_unlocked}
            <svg class="dock-lock" viewBox="0 0 24 24" width="12" height="12" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <rect x="4" y="11" width="16" height="10" rx="2" />
              <path d="M8 11V7a4 4 0 0 1 8 0v4" />
            </svg>
          {/if}
          Manage
        </button>
      {/if}
      {#if !nativeBridge() && switchableFrames.length > 1 && view !== 'yard'}
        <span class="dock-sep" aria-hidden="true"></span>
        <select
          class="dock-frame-sel"
          aria-label="Switch frame"
          title="Switch displayed frame"
          value={frameId}
          onchange={(e) => switchFrame((e.currentTarget as HTMLSelectElement).value)}
        >
          {#each switchableFrames as sf (sf.id)}
            <option value={sf.id}>{sf.id === 'default' ? 'This Browser' : sf.name}</option>
          {/each}
        </select>
      {/if}
      <span class="dock-sep" aria-hidden="true"></span>
      <button
        type="button"
        class="dock-night"
        aria-label="Enter Night Mode"
        title="Night Mode (tap screen to wake)"
        onclick={() => (manualNight = true)}
      >
        <svg viewBox="0 0 24 24" width="16" height="16" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M21 12.79A9 9 0 1 1 11.21 3 7 7 0 0 0 21 12.79z" />
        </svg>
      </button>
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

  .arrival-main {
    display: flex;
    align-items: center;
    gap: 14px;
    border: 0;
    background: transparent;
    color: inherit;
    padding: 0;
    cursor: pointer;
    text-align: left;
  }

  .arrival-play {
    width: 36px;
    height: 36px;
    border-radius: 50%;
    border: 0;
    background: var(--accent);
    color: var(--accent-ink);
    font-size: 13px;
    font-weight: 800;
    cursor: pointer;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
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
    max-width: calc(100% - 16px);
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

  .preview-dock-zone {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    height: 76px;
    z-index: 55;
    display: flex;
    align-items: flex-end;
    justify-content: center;
  }

  .dock.preview-dock {
    transition: transform 0.22s ease, opacity 0.22s ease;
  }

  .dock.preview-dock.preview-hidden {
    transform: translateX(-50%) translateY(28px);
    opacity: 0;
    pointer-events: none;
  }

  .yardception-pill {
    position: fixed;
    top: 12px;
    right: 12px;
    z-index: 90;
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 6px 12px;
    border-radius: 999px;
    border: 1px solid var(--accent);
    background: rgba(10, 16, 14, 0.9);
    color: #e9f5ef;
    font-size: 12px;
    font-weight: 800;
    cursor: pointer;
    box-shadow: 0 10px 28px rgba(0, 0, 0, 0.45);
    backdrop-filter: blur(10px);
  }

  .yc-reset {
    opacity: 0.75;
    font-size: 13px;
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

  .dock-sep {
    width: 1px;
    height: 20px;
    align-self: center;
    flex-shrink: 0;
    background: var(--glass-border);
    margin: 0 2px;
  }

  .dock-lock {
    vertical-align: -1px;
    margin-right: 4px;
    opacity: 0.8;
  }

  .dock-reel-pill {
    display: inline-block;
    margin-left: 5px;
    padding: 1px 6px;
    border-radius: 999px;
    font-size: 9.5px;
    font-weight: 800;
    letter-spacing: 0.04em;
    text-transform: uppercase;
    vertical-align: 1px;
    background: rgba(0, 0, 0, 0.22);
    color: inherit;
  }

  .dock-reel-pill.paused {
    background: rgba(96, 165, 250, 0.16);
    color: var(--accent);
  }

  .dock-frame-sel {
    appearance: auto;
    border: 1px solid var(--glass-border);
    background: color-mix(in srgb, var(--surface-2) 70%, transparent);
    color: var(--text);
    padding: 6px 10px;
    border-radius: 999px;
    font-size: 12px;
    font-weight: 600;
    max-width: 150px;
    cursor: pointer;
    font-family: inherit;
  }

  .dock button.dock-night {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    padding: 10px 13px;
    color: var(--muted);
    transition: color 0.15s, background 0.15s;
  }

  .dock button.dock-night:hover {
    color: var(--text);
    background: rgba(255, 255, 255, 0.08);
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
      max-width: calc(100vw - 16px);
      overflow-x: auto;
      scrollbar-width: none;
    }

    .dock::-webkit-scrollbar {
      display: none;
    }

    .dock button {
      font-size: 12px;
      padding: 9px 10px;
      flex-shrink: 0;
    }

    .dock button.dock-night {
      padding: 9px 9px;
    }

    .arrival {
      max-width: calc(100% - 24px);
    }
  }

  .shell-life-celebration {
    position: absolute;
    inset: 0;
    pointer-events: none;
    z-index: 80;
    overflow: hidden;
  }

  .shell-life-banner {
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

  .shell-feather {
    position: absolute;
    top: -24px;
    width: 12px;
    height: 24px;
    border-radius: 50% 50% 50% 50% / 70% 70% 30% 30%;
    background: linear-gradient(180deg, #f5c451, #4ade80);
    opacity: 0.9;
    animation: shell-feather-fall 3s ease-in forwards;
  }

  @keyframes shell-feather-fall {
    0% {
      transform: translateY(-20px) rotate(0deg);
      opacity: 1;
    }
    100% {
      transform: translateY(100vh) translateX(50px) rotate(260deg);
      opacity: 0;
    }
  }
</style>
