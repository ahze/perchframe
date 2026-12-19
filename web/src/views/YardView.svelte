<script lang="ts">
  import { onDestroy } from 'svelte';
  import QRCode from 'qrcode';
  import {
    controlFrameHardware,
    deleteFrame,
    fetchAPKVersions,
    formatTemp,
    getPrecacheStatus,
    handleBirdImgError,
    lockAdmin,
    probeBirdNET,
    refreshArtCache,
    restoreYardBackup,
    saveFrame,
    saveSettings,
    sendFrameCommand,
    setAdminPIN,
    setFrameBrightness,
    startPrecacheYardArt,
    testAlertWebhook,
    unlockAdmin,
    type PrecacheStatus
  } from '../lib/api';
  import type { APKVersionOption, DisplayView, EInkDither, EInkFormat, EInkPresetId, FrameLayout, FrameProfile, MediaStyle, StateResponse, ThemeMode, ViewMode } from '../lib/types';
  import FrameBuilder from '../lib/components/FrameBuilder.svelte';
  import {
    effectiveDimKind,
    effectiveNightMode,
    effectiveWakeKind,
    formatClockMinutes,
    resolveNightWindow
  } from '../lib/night';
  import { FRAME_THEMES, YARD_THEMES, isLightThemeMode, type YardThemeId } from '../lib/yardTheme';
  import {
    effectiveSlideRepeatEvery,
    expandReelPlayback,
    formatRepeatBadge,
    resolveExternalServiceUrl
  } from '../lib/sky';

  const DIM_BOUND_OPTIONS: Array<{ value: string; label: string }> = [
    { value: '', label: 'No limit' },
    { value: '17:00', label: '5:00 PM' },
    { value: '18:00', label: '6:00 PM' },
    { value: '19:00', label: '7:00 PM' },
    { value: '19:30', label: '7:30 PM' },
    { value: '20:00', label: '8:00 PM' },
    { value: '20:30', label: '8:30 PM' },
    { value: '21:00', label: '9:00 PM' },
    { value: '21:30', label: '9:30 PM' },
    { value: '22:00', label: '10:00 PM' },
    { value: '22:30', label: '10:30 PM' },
    { value: '23:00', label: '11:00 PM' },
    { value: '23:30', label: '11:30 PM' },
    { value: '00:00', label: '12:00 AM' }
  ];

  const WAKE_BOUND_OPTIONS: Array<{ value: string; label: string }> = [
    { value: '', label: 'No limit' },
    { value: '05:00', label: '5:00 AM' },
    { value: '05:30', label: '5:30 AM' },
    { value: '06:00', label: '6:00 AM' },
    { value: '06:30', label: '6:30 AM' },
    { value: '07:00', label: '7:00 AM' },
    { value: '07:30', label: '7:30 AM' },
    { value: '08:00', label: '8:00 AM' },
    { value: '08:30', label: '8:30 AM' },
    { value: '09:00', label: '9:00 AM' },
    { value: '09:30', label: '9:30 AM' },
    { value: '10:00', label: '10:00 AM' },
    { value: '10:30', label: '10:30 AM' },
    { value: '11:00', label: '11:00 AM' },
    { value: '12:00', label: '12:00 PM' }
  ];

  const DISPLAY_VIEWS: Array<{ id: DisplayView; label: string }> = [
    { id: 'gallery', label: 'Gallery' },
    { id: 'shadowbox', label: 'Shadowbox' },
    { id: 'journal', label: 'Journal' },
    { id: 'species', label: 'Species' }
  ];
  const VIEW_CYCLE_MINS = [2, 3, 5, 10, 15, 30];

  const EINK_PRESETS: Array<{
    id: Exclude<EInkPresetId, '' | 'custom'>;
    label: string;
    shortLabel: string;
    setupTab: 'trmnl' | 'pi' | 'esphome';
    width: number;
    height: number;
    dither: EInkDither;
    format: EInkFormat;
    theme: ThemeMode;
  }> = [
    { id: 'trmnl', label: 'TRMNL 7.5" (800×480 · 1-bit PNG)', shortLabel: 'TRMNL 7.5"', setupTab: 'trmnl', width: 800, height: 480, dither: '1bit', format: 'png', theme: 'paper' },
    { id: 'inky73s6', label: 'Inky 7.3" Spectra 6 (800×480 · Full Color PNG)', shortLabel: 'Inky 7.3" Spectra 6', setupTab: 'pi', width: 800, height: 480, dither: '', format: 'png', theme: 'paper' },
    { id: 'inky133s6', label: 'Inky 13.3" Spectra 6 (1600×1200 · Full Color PNG)', shortLabel: 'Inky 13.3" Spectra 6', setupTab: 'pi', width: 1600, height: 1200, dither: '', format: 'png', theme: 'paper' },
    { id: 'inky73', label: 'Inky 7.3" Legacy 7-Color (800×480 · Dithered)', shortLabel: 'Inky 7.3" 7-Color', setupTab: 'pi', width: 800, height: 480, dither: '7color', format: 'png', theme: 'paper' },
    { id: 'esp32', label: 'ESP32 / Waveshare (800×480 · 1-bit BMP)', shortLabel: 'ESP32 / Waveshare', setupTab: 'esphome', width: 800, height: 480, dither: '1bit', format: 'bmp', theme: 'paper' },
    { id: 'kindle', label: 'Kindle / Portrait (800×1066 · 1-bit PNG)', shortLabel: 'Kindle', setupTab: 'esphome', width: 800, height: 1066, dither: '1bit', format: 'png', theme: 'paper' }
  ];

  function inferEInkPreset(f: FrameProfile): Exclude<EInkPresetId, ''> {
    if (f.eink_preset) return f.eink_preset;
    if (f.eink_fw || f.id.startsWith('trmnl')) return 'trmnl';
    const w = f.eink_width || 800;
    const h = f.eink_height || 480;
    const d = f.eink_dither || '';
    const fmt = f.eink_format || 'png';
    const hit = EINK_PRESETS.find((p) => p.width === w && p.height === h && p.dither === d && p.format === fmt);
    return hit ? hit.id : 'custom';
  }

  function presetForHardware(
    current: Exclude<EInkPresetId, ''>,
    w: number,
    h: number,
    d: EInkDither,
    fmt: EInkFormat
  ): Exclude<EInkPresetId, ''> {
    const curObj = EINK_PRESETS.find((p) => p.id === current);
    if (curObj && curObj.width === w && curObj.height === h && curObj.dither === d && curObj.format === fmt) {
      return curObj.id;
    }
    const hit = EINK_PRESETS.find((p) => p.width === w && p.height === h && p.dither === d && p.format === fmt);
    return hit ? hit.id : 'custom';
  }

  function einkRefreshLabel(sec?: number): string {
    if (sec === 1800) return '30m';
    if (sec === 3600) return '1h';
    if (sec === 7200) return '2h';
    return '15m';
  }

  function einkEspHomeInterval(sec?: number): string {
    if (sec === 1800) return '30min';
    if (sec === 3600) return '1h';
    if (sec === 7200) return '2h';
    return '15min';
  }

  type YardTab = 'overview' | 'frames' | 'badges' | 'integrations';

  interface Props {
    state: StateResponse;
    activeTab?: YardTab;
    selectedFrameId?: string;
    studioOpen?: boolean;
    studioSlideIdx?: number;
    yardTheme?: YardThemeId;
    serverUpdated?: boolean;
    onSafeReload?: () => void;
    onYardThemeChange?: (id: YardThemeId) => void;
    onTabChange?: (tab: YardTab) => void;
    onSelectFrame?: (id: string) => void;
    onStudioChange?: (open: boolean, slideIdx: number, push?: boolean) => void;
    onStudioDirtyChange?: (dirty: boolean) => void;
    onUpdateFrame: (fp: FrameProfile) => Promise<void>;
    onReload: () => void;
    onPreviewNight: () => void;
    onOpenSetup: () => void;
  }

  let {
    state: data,
    activeTab: routeTab = 'overview',
    selectedFrameId: routeFrameId = '',
    studioOpen: routeStudioOpen = false,
    studioSlideIdx: routeStudioSlideIdx = 0,
    yardTheme = 'system',
    serverUpdated = false,
    onSafeReload,
    onYardThemeChange,
    onTabChange,
    onSelectFrame,
    onStudioChange,
    onStudioDirtyChange,
    onUpdateFrame,
    onReload,
    onOpenSetup
  }: Props = $props();

  const DEMO_ROUTE_BASE = (() => {
    if (typeof window !== 'undefined') {
      const m = window.location.pathname.match(/^(.*\/demo)(?:\/|$)/);
      if (m) return m[1];
    }
    if (import.meta.env.BASE_URL === './') return '';
    return null;
  })();

  function buildPreviewSrc(viewName: string, frameId: string): string {
    if (DEMO_ROUTE_BASE !== null) {
      return `${DEMO_ROUTE_BASE}/?view=${encodeURIComponent(viewName)}&frame=${encodeURIComponent(frameId)}&preview=1`;
    }
    return `/${viewName}?frame=${encodeURIComponent(frameId)}&preview=1`;
  }

  function artworkUrl(themeName: string): string {
    const t = encodeURIComponent(themeName || 'dark');
    if (DEMO_ROUTE_BASE !== null) {
      return `${DEMO_ROUTE_BASE}/?view=artwork&theme=${t}`;
    }
    return `/artwork?theme=${t}`;
  }
  const COMMON_TIMEZONES = [
    'America/New_York',
    'America/Chicago',
    'America/Denver',
    'America/Los_Angeles',
    'America/Phoenix',
    'America/Toronto',
    'America/Vancouver',
    'Europe/London',
    'Europe/Berlin',
    'Europe/Paris',
    'Europe/Oslo',
    'Australia/Sydney',
    'Asia/Tokyo'
  ];
  const browserTz = (() => {
    try {
      return Intl.DateTimeFormat().resolvedOptions().timeZone || '';
    } catch {
      return '';
    }
  })();
  let backupBusy = $state(false);
  let backupMsg = $state('');
  let backupErr = $state('');
  let backupFileInput = $state<HTMLInputElement | null>(null);

  async function handleRestoreFile(e: Event) {
    const input = e.currentTarget as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    backupBusy = true;
    backupMsg = '';
    backupErr = '';
    try {
      const text = await file.text();
      const parsed = JSON.parse(text);
      const res = await restoreYardBackup(parsed);
      backupMsg = `Restored configuration${typeof res.restored_frames === 'number' ? ` (${res.restored_frames} frames)` : ''} ✓`;
      onReload();
    } catch (err) {
      backupErr = err instanceof Error ? err.message : 'Failed to restore backup file';
    } finally {
      backupBusy = false;
    }
  }

  let activeTab = $state<YardTab>('overview');
  let selectedFrameId = $state('');
  let detailFrameId = $state('');
  let detailDrawer = $state<'' | 'rename' | 'pair'>('');
  let einkSetupTab = $state<'url' | 'trmnl' | 'pi' | 'esphome'>('url');
  let einkHardwareOpen = $state(true);
  let frameBuilderOpen = $state(false);
  let frameBuilderSlideIdx = $state(0);
  let livePreviewSlideIdx = $state(0);
  let einkPreviewSlideIdx = $state(0);
  let einkPreviewAuto = $state(false);
  let newEInkPreset = $state<Exclude<EInkPresetId, '' | 'custom'>>('trmnl');
  let newFrameKind = $state<'push' | 'pull'>('push');
  let newFrameSyncFrom = $state('');
  let nightBoundsOpen = $state(false);
  let themeMenuOpen = $state(false);
  let activeYardThemeObj = $derived(YARD_THEMES.find((t) => t.id === yardTheme) ?? YARD_THEMES[0]);

  $effect(() => {
    activeTab = routeTab;
  });

  $effect(() => {
    frameBuilderOpen = routeStudioOpen;
    frameBuilderSlideIdx = routeStudioSlideIdx;
  });

  function openStudio(idx = 0) {
    frameBuilderSlideIdx = idx;
    frameBuilderOpen = true;
    onStudioChange?.(true, idx, true);
  }

  function closeStudio() {
    frameBuilderOpen = false;
    onStudioChange?.(false, 0, true);
  }

  let lastInitRouteFrameId: string | null = null;
  $effect(() => {
    const rid = routeFrameId;
    if (rid === lastInitRouteFrameId) return;
    lastInitRouteFrameId = rid;
    detailFrameId = rid;
    if (rid) {
      selectedFrameId = rid;
      livePreviewSlideIdx = 0;
      einkPreviewSlideIdx = 0;
      einkPreviewAuto = false;
      const target = data.frames.find((x) => x.id === rid);
      if (target?.device_type === 'eink' && !target.last_poll_at) {
        detailDrawer = 'pair';
      }
    }
  });

  $effect(() => {
    if (!einkPreviewAuto || editingFrame.device_type !== 'eink') return;
    const count = derivedEInkSteps.length;
    if (count <= 1) return;
    const id = setInterval(() => {
      einkPreviewSlideIdx = (einkPreviewSlideIdx + 1) % count;
    }, 5000);
    return () => clearInterval(id);
  });

  function setTab(t: YardTab) {
    activeTab = t;
    if (t === 'frames') {
      detailFrameId = '';
      detailDrawer = '';
      onSelectFrame?.('');
    }
    onTabChange?.(t);
  }

  function selectFrame(id: string) {
    selectedFrameId = id;
    if (activeTab === 'frames') {
      detailFrameId = id;
      detailDrawer = '';
    }
    onSelectFrame?.(id);
  }

  function focusAndSelect(node: HTMLInputElement) {
    requestAnimationFrame(() => {
      node.focus();
      node.select();
    });
  }

  function openFrameRename(id: string) {
    selectFrame(id);
    const target = data.frames.find((x) => x.id === id);
    if (target) renameInput = target.name ?? '';
    detailDrawer = 'rename';
  }

  function backToFleet() {
    detailFrameId = '';
    detailDrawer = '';
    onSelectFrame?.('');
  }

  function frameNowLabel(f: FrameProfile): string {
    const c = f.current;
    if (!c) return '';
    if (f.device_type === 'eink') return c.bird ? `Last pull · ${c.bird}` : 'Checked in';
    if (c.night) return 'Sleeping · Night Clock';
    const vw = c.view ? c.view.charAt(0).toUpperCase() + c.view.slice(1) : 'Gallery';
    if (c.view === 'gallery' && c.bird) return `${vw} · ${c.bird}`;
    return vw;
  }

  let followLivePreview = $state(true);

  function fitMiniIframe(iframe: HTMLIFrameElement) {
    const update = () => {
      const parent = iframe.parentElement;
      if (!parent) return;
      const s = Math.max(0.12, parent.clientWidth / 1280);
      iframe.style.transform = `scale(${s})`;
    };
    update();
    const ro = new ResizeObserver(update);
    if (iframe.parentElement) ro.observe(iframe.parentElement);
    return {
      destroy() {
        ro.disconnect();
      }
    };
  }

  let lastLiveCurSig = '';
  $effect(() => {
    const cur = editingFrame.current;
    if (derivedLiveSteps.length > 0) return;
    if (activeTab === 'frames' && detailFrameId && followLivePreview && cur && !cur.night) {
      const sig = `${editingFrame.id}|${cur.view ?? ''}|${cur.bird ?? ''}`;
      if (sig === lastLiveCurSig) return;
      lastLiveCurSig = sig;
      if (cur.view === 'gallery' || cur.view === 'shadowbox' || cur.view === 'journal' || cur.view === 'species') {
        previewView = cur.view;
        postPreview({ type: 'perchframe_preview_view', view: cur.view, bird: cur.bird });
      }
    }
  });

  function formatHoldSec(sec: number): string {
    return sec >= 60 && sec % 60 === 0 ? `${sec / 60}m` : `${sec}s`;
  }

  function frameKindLabel(f: FrameProfile): string {
    if (f.device_type === 'eink') return 'E-Ink';
    if (f.native_app) return 'Android Kiosk';
    if (f.id === 'default') return 'House Style';
    return 'Live Display';
  }

  function frameSummary(f: FrameProfile): string {
    if (f.device_type === 'eink') {
      const presetId = inferEInkPreset(f);
      const presetObj = EINK_PRESETS.find((p) => p.id === presetId);
      const pName = presetObj ? presetObj.shortLabel : 'Custom Panel';
      const dims = `${f.eink_width || 800}×${f.eink_height || 480}`;
      const d = f.eink_dither === '1bit' ? '1-bit B&W' : f.eink_dither === '7color' ? '7-color' : 'Full color';
      const fmt = (f.eink_format || 'png').toUpperCase();
      return `${pName} · ${dims} · ${d} · ${fmt}`;
    }
    const src = f.sync_from ? data.frames.find((x) => x.id === f.sync_from) : null;
    if (src) return `Synced with ${src.name}`;
    const th = FRAME_THEMES.find((t) => t.id === f.theme)?.label ?? 'Forest Dark';
    const vm = f.view_mode ?? (f.auto_cycle_views ? 'cycle' : 'single');
    const vw = vm === 'single' ? f.default_view : vm === 'random' ? 'Random Views' : 'Auto-Cycle';
    const art = f.inherit_artwork
      ? 'Default Art'
      : f.media_mode === 'random'
        ? 'Random Art'
        : f.media_mode === 'rotate'
          ? `Rotate ${f.media_rotate_hours || 4}h`
          : styleLabel(f.media_style);
    return `${th} · ${vw} · ${art}`;
  }

  async function cloneFrame(src: FrameProfile) {
    const baseName = `${src.name} Copy`;
    cmdError = '';
    try {
      const created = await saveFrame(
        {
          ...src,
          id: `${src.id}-copy-${Math.floor(Date.now() % 10000)}`,
          name: baseName,
          sync_from: '',
          wallpanel_url: '',
          current: undefined,
          online: false,
          native_app: false,
          last_poll_at: ''
        },
        true
      );
      selectFrame(created.id);
      onReload();
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Failed to clone frame';
    }
  }

  async function linkFrameTo(targetId: string) {
    await patchFrame({ sync_from: targetId });
  }

  async function sendCardCmd(id: string, name: string, action: 'night' | 'wake' | 'reload') {
    cmdError = '';
    try {
      await sendFrameCommand(id, action);
      cmdNote = `Sent "${action}" to ${name}`;
      if (cmdTimer) clearTimeout(cmdTimer);
      cmdTimer = setTimeout(() => (cmdNote = ''), 2400);
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Command failed';
    }
  }
  let newFrameName = $state('');
  let addingFrame = $state(false);
  let qrOpen = $state(false);
  let advancedOpen = $state(false);
  let frigateUrl = $state('');
  let frigateCameras = $state('');
  let ingestToken = $state('');
  let alertWebhookUrl = $state('');
  let alertLifeBird = $state(true);
  let alertRareBird = $state(true);
  let intSaved = $state(false);
  let intBusy = $state(false);
  let intMsg = $state('');
  let intErr = $state('');
  let deleteArmed = $state(false);
  let cmdNote = $state('');
  let cmdError = $state('');
  let copiedUrl = $state(false);
  let urlInputEl = $state<HTMLInputElement | null>(null);
  let wallpanelInput = $state('');
  let wallpanelSaved = $state(false);
  let renameInput = $state('');
  let renameSaved = $state(false);
  let yardTitleInput = $state('');
  let yardTitleSaved = $state(false);
  let yardTitleBusy = $state(false);
  let sourceEditOpen = $state(false);
  let sourceUrlInput = $state('');
  let sourceProbing = $state(false);
  let sourceProbeMsg = $state<{ ok: boolean; text: string } | null>(null);
  let sourceSaving = $state(false);
  let sourceConfirmDemo = $state(false);
  let go2rtcEditOpen = $state(false);
  let go2rtcUrlInput = $state('');
  let go2rtcSaving = $state(false);
  let go2rtcMsg = $state<{ ok: boolean; text: string } | null>(null);
  let birdnetWebLink = $derived(
    resolveExternalServiceUrl(data.birdnet_url, 'birdnet', undefined, data.birdnet_host_port)
  );
  let go2rtcWebLink = $derived(
    resolveExternalServiceUrl(data.settings.go2rtc_url, 'go2rtc', undefined, data.go2rtc_host_port)
  );
  let brightnessVal = $state(200);
  let volumeVal = $state(50);
  let unlockInput = $state('');
  let unlockErr = $state('');
  let unlockNotice = $state('');
  let unlocking = $state(false);
  let newPinInput = $state('');
  let pinBusy = $state(false);
  let pinMsg = $state('');
  let pinErr = $state('');
  let qrDataUrl = $state('');
  let dragIdx = $state<number | null>(null);
  let dragOverIdx = $state<number | null>(null);
  let previewView = $state<DisplayView>('gallery');
  let previewStageW = $state(280);
  const windowNestDepth = (() => {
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
  })();
  let previewIframeEl = $state<HTMLIFrameElement | null>(null);
  let cacheBusy = $state(false);
  let cacheDone = $state(false);
  let precacheStatus = $state<PrecacheStatus | null>(null);
  let precacheTimer: ReturnType<typeof setInterval> | null = null;
  let viewArtOpen = $state(false);

  const SHORT_STYLE_LABELS: Record<MediaStyle, string> = {
    paperbirb: 'PaperBIRB',
    classic: 'Classic',
    illustrated: 'Inky',
    photo: 'Photos'
  };

  const PACK_ABOUT: Record<MediaStyle, { url: string; label: string }> = {
    paperbirb: { url: 'https://paperbirb.perchframe.org', label: 'About ↗' },
    classic: { url: 'https://github.com/arnegiacomo/fugleramme', label: 'About ↗' },
    illustrated: { url: 'https://github.com/veteranbv/inky-bird', label: 'About ↗' },
    photo: { url: 'https://www.inaturalist.org', label: 'About ↗' }
  };

  const PACK_HINT: Record<MediaStyle, string> = {
    paperbirb: 'Best in all views (powers the Shadowbox oak tree)',
    classic: 'Best in Gallery, Journal & Species',
    illustrated: 'Best in Gallery & Species',
    photo: 'Best in Gallery, Journal & Species'
  };

  function packThumbUrl(st: MediaStyle): string {
    if (String(st).startsWith('pack:')) {
      const cp = (data.custom_packs ?? []).find((p) => p.style_key === st);
      const customSample = cp?.sample_species?.trim();
      const yardSample = data.species.find((s) => !s.is_critter);
      const name = customSample || yardSample?.common_name || 'Northern Cardinal';
      const sci = customSample ? '' : yardSample?.scientific_name || 'Cardinalis cardinalis';
      const slug = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '') || 'northern-cardinal';
      const q = new URLSearchParams({ name, ...(sci ? { sci } : {}), style: st, order: `${st},photo`, w: '160' });
      return `/api/photo/${slug}.jpg?${q.toString()}`;
    }
    const q = new URLSearchParams({
      name: 'Northern Cardinal',
      sci: 'Cardinalis cardinalis',
      style: st,
      order: st,
      w: '160'
    });
    return `/api/photo/northern-cardinal.jpg?${q.toString()}`;
  }

  function speciesThumbUrl(name: string): string {
    const slug = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '') || 'bird';
    const order = [...defaultEnabledPacks, 'photo'].join(',');
    const q = new URLSearchParams({ name, style: defaultEnabledPacks[0] ?? 'photo', order, w: '96' });
    return `/api/photo/${slug}.jpg?${q.toString()}`;
  }

  let defaultFrameObj = $derived<FrameProfile>(
    data.frames.find((x) => x.id === 'default') ?? data.frame
  );
  let defaultEnabledPacks = $derived<MediaStyle[]>(currentPriority(defaultFrameObj));

  function postPreview(payload: Record<string, unknown>) {
    try {
      previewIframeEl?.contentWindow?.postMessage(payload, window.location.origin);
    } catch {
      // Ignore before iframe loads
    }
  }

  $effect(() => {
    const fp = editingFrame;
    if (activeTab === 'frames' && previewIframeEl) {
      postPreview({ type: 'perchframe_preview_update', frame: $state.snapshot(fp) });
    }
  });

  $effect(() => {
    const v = previewView;
    if (activeTab === 'frames' && previewIframeEl && derivedLiveSteps.length === 0) {
      postPreview({ type: 'perchframe_preview_view', view: v });
    }
  });

  async function handleRefreshArtCache() {
    cacheBusy = true;
    cacheDone = false;
    cmdError = '';
    try {
      await refreshArtCache('all');
      cacheDone = true;
      onReload();
      setTimeout(() => (cacheDone = false), 2500);
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Failed to refresh artwork cache';
    } finally {
      cacheBusy = false;
    }
  }

  function stopPrecachePoll() {
    if (precacheTimer) {
      clearInterval(precacheTimer);
      precacheTimer = null;
    }
  }

  async function handlePrecacheYardArt() {
    cmdError = '';
    try {
      precacheStatus = await startPrecacheYardArt();
      stopPrecachePoll();
      if (precacheStatus.running) {
        precacheTimer = setInterval(async () => {
          try {
            const st = await getPrecacheStatus();
            precacheStatus = st;
            if (!st.running) {
              stopPrecachePoll();
            }
          } catch {
            stopPrecachePoll();
          }
        }, 1000);
      }
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Failed to pre-cache yard artwork';
    }
  }

  onDestroy(() => {
    stopPrecachePoll();
  });

  let copyTimer: ReturnType<typeof setTimeout> | null = null;
  let wallpanelTimer: ReturnType<typeof setTimeout> | null = null;
  let cmdTimer: ReturnType<typeof setTimeout> | null = null;
  let deleteTimer: ReturnType<typeof setTimeout> | null = null;
  let patchQueue: Promise<void> = Promise.resolve();
  let draftFrame = $state<FrameProfile | null>(null);

  const HOURS = Array.from({ length: 24 }, (_, h) => ({
    value: h,
    label: h === 0 ? '12 AM' : h < 12 ? `${h} AM` : h === 12 ? '12 PM' : `${h - 12} PM`
  }));

  const SUN_OFFSETS = [
    { value: -120, label: '−2h' },
    { value: -60, label: '−1h' },
    { value: -30, label: '−30m' },
    { value: 0, label: 'Exact' },
    { value: 30, label: '+30m' },
    { value: 60, label: '+1h' },
    { value: 120, label: '+2h' },
    { value: 180, label: '+3h' },
    { value: 240, label: '+4h' }
  ];

  function shiftClock(label?: string, offMin = 0): string {
    if (!label) return '';
    const m = label.trim().match(/^(\d{1,2}):(\d{2})\s*(AM|PM)?$/i);
    if (!m) return label;
    let hr = Number(m[1]);
    const min = Number(m[2]);
    const ap = (m[3] || '').toUpperCase();
    if (ap === 'PM' && hr < 12) hr += 12;
    if (ap === 'AM' && hr === 12) hr = 0;
    const total = (((hr * 60 + min + offMin) % 1440) + 1440) % 1440;
    const nh = Math.floor(total / 60);
    const nm = total % 60;
    const suffix = nh >= 12 ? 'PM' : 'AM';
    return `${nh % 12 || 12}:${String(nm).padStart(2, '0')} ${suffix}`;
  }

  const ROTATE_HOURS = [1, 2, 4, 6, 12, 24];

  const ALL_STYLES: MediaStyle[] = ['paperbirb', 'classic', 'illustrated', 'photo'];

  const STYLE_LABELS: Record<MediaStyle, string> = {
    paperbirb: 'PaperBIRB',
    classic: 'Classic Cuts',
    illustrated: 'Inky Plates',
    photo: 'HD Photos'
  };

  const STYLE_DESCS: Record<MediaStyle, string> = {
    paperbirb: 'Layered cut-paper SVG birds with weather & seasonal props',
    classic: '1,500+ vintage 1800s hand-cut birds & botanical branches (Fugleramme)',
    illustrated: 'Hand-illustrated field-journal plates (205 species)',
    photo: 'High-resolution wildlife photography from iNaturalist & Wikipedia'
  };

  function customPackForStyle(st: MediaStyle) {
    return (data.custom_packs ?? []).find((cp) => cp.style_key === st) ?? null;
  }

  function styleLabel(st: MediaStyle): string {
    if (st in STYLE_LABELS) return STYLE_LABELS[st];
    return customPackForStyle(st)?.name ?? st.replace(/^pack:/, '');
  }

  function shortStyleLabel(st: MediaStyle): string {
    if (st in SHORT_STYLE_LABELS) return SHORT_STYLE_LABELS[st];
    return styleLabel(st);
  }

  function styleDesc(st: MediaStyle): string {
    if (st in STYLE_DESCS) return STYLE_DESCS[st];
    const cp = customPackForStyle(st);
    if (!cp) return 'Custom local bird artwork pack';
    return cp.description || `Custom artwork pack (${cp.species_count} species)`;
  }

  function packAbout(st: MediaStyle): { url: string; label: string } | null {
    if (st in PACK_ABOUT) return PACK_ABOUT[st];
    const cp = customPackForStyle(st);
    return cp?.url ? { url: cp.url, label: 'About ↗' } : null;
  }

  function packHint(st: MediaStyle): string {
    if (st in PACK_HINT) return PACK_HINT[st];
    return 'Custom pack in Gallery, Journal, Species & E-Ink';
  }

  function allOrderedStyles(f: FrameProfile): MediaStyle[] {
    const customKeys = (data.custom_packs ?? []).map((cp) => cp.style_key as MediaStyle);
    const allKnown: MediaStyle[] = [...ALL_STYLES, ...customKeys];
    const enabled = currentPriority(f);
    const rest = allKnown.filter((st) => !enabled.includes(st));
    return [...enabled, ...rest];
  }

  function isStyleEnabled(f: FrameProfile, st: MediaStyle): boolean {
    return currentPriority(f).includes(st);
  }

  function toggleStyle(st: MediaStyle, enable: boolean) {
    const list = [...currentPriority(editingFrame)];
    if (enable) {
      if (!list.includes(st)) list.push(st);
    } else {
      if (list.length <= 1) return;
      const idx = list.indexOf(st);
      if (idx >= 0) list.splice(idx, 1);
    }
    void patchFrame({ media_priority: list, media_style: list[0], view_artwork: {} });
  }

  let pairedFrames = $derived(
    [...data.frames]
      .filter((f) => f.id !== 'default')
      .sort((a, b) => Number(Boolean(b.native_app)) - Number(Boolean(a.native_app)) || Number(Boolean(b.online)) - Number(Boolean(a.online)))
  );

  let effectiveFrameId = $derived.by(() => {
    if (activeTab === 'frames' && detailFrameId && data.frames.some((f) => f.id === detailFrameId)) {
      return detailFrameId;
    }
    if (selectedFrameId && pairedFrames.some((f) => f.id === selectedFrameId)) {
      return selectedFrameId;
    }
    if (pairedFrames.length > 0) {
      if (data.frame_id !== 'default' && pairedFrames.some((f) => f.id === data.frame_id)) {
        return data.frame_id;
      }
      return pairedFrames[0].id;
    }
    return 'default';
  });

  let serverFrame = $derived<FrameProfile>(
    data.frames.find((f) => f.id === effectiveFrameId) ?? data.frame
  );

  let editingFrame = $derived<FrameProfile>(
    draftFrame && draftFrame.id === serverFrame.id ? draftFrame : serverFrame
  );
  let hasAnyNightBounds = $derived(
    Boolean(
      editingFrame.night_dim_not_before ||
        editingFrame.night_dim_not_after ||
        editingFrame.night_wake_not_before ||
        editingFrame.night_wake_not_after
    )
  );
  let derivedEInkSteps = $derived.by(() => {
    if (editingFrame.device_type !== 'eink') return [];
    const allCustom = (editingFrame.layout?.slides ?? []).filter((s) => (!s.kind || s.kind === 'custom') && s.tiles.length > 0);
    const enCustom = allCustom.filter((s) => !s.disabled);
    const base = enCustom.length > 0 ? enCustom : allCustom;
    return expandReelPlayback(base, editingFrame.layout);
  });
  let derivedLiveSteps = $derived.by(() => {
    if (editingFrame.device_type === 'eink') return [];
    const linked = editingFrame.sync_from ? data.frames.find((x) => x.id === editingFrame.sync_from) : null;
    const effLayout = linked?.layout ?? editingFrame.layout;
    const allLive = effLayout?.slides?.length
      ? effLayout.slides
      : effLayout?.tiles?.length
        ? [{ id: 's1', kind: 'custom' as const, name: 'Slide 1', duration_sec: 30, framed_mat: effLayout.framed_mat, overlay: effLayout.overlay, tiles: effLayout.tiles }]
        : [];
    const enLive = allLive.filter((s) => !s.disabled);
    const base = enLive.length > 0 ? enLive : allLive;
    return expandReelPlayback(base, effLayout);
  });
  let integrationsDirty = $derived.by(() => {
    const st = data.settings;
    return (
      frigateUrl.trim().replace(/\/+$/, '') !== (st.frigate_url ?? '') ||
      frigateCameras.trim() !== (st.frigate_cameras ?? '') ||
      ingestToken.trim() !== (st.ingest_token ?? '') ||
      alertWebhookUrl.trim() !== (st.alert_webhook_url ?? '') ||
      alertLifeBird !== (st.alert_on_life_bird ?? true) ||
      alertRareBird !== (st.alert_on_rare ?? true)
    );
  });
  $effect(() => {
    if (editingFrame.sync_from && frameBuilderOpen) {
      closeStudio();
    }
  });
  let activeEInkPreset = $derived<Exclude<EInkPresetId, ''>>(inferEInkPreset(editingFrame));
  let lastSyncedPresetKey = '';
  $effect(() => {
    if (editingFrame.device_type !== 'eink') return;
    const key = `${editingFrame.id}|${activeEInkPreset}`;
    if (key !== lastSyncedPresetKey) {
      lastSyncedPresetKey = key;
      const p = EINK_PRESETS.find((x) => x.id === activeEInkPreset);
      einkSetupTab = p ? p.setupTab : 'url';
    }
  });
  let curNightMode = $derived<'off' | 'sun' | 'custom'>(effectiveNightMode(editingFrame));
  let curDimKind = $derived<'sun' | 'fixed'>(effectiveDimKind(editingFrame));
  let curWakeKind = $derived<'sun' | 'fixed'>(effectiveWakeKind(editingFrame));
  let curNightWindow = $derived(resolveNightWindow(editingFrame, data.weather));
  let hasNaturalProps = $derived(editingFrame.props_mode === 'natural' || editingFrame.props_mode === 'fun');
  let hasFunProps = $derived(editingFrame.props_mode === 'fun' || editingFrame.props_mode === 'fun_only');

  function togglePropLayer(layer: 'natural' | 'fun') {
    const nextNat = layer === 'natural' ? !hasNaturalProps : hasNaturalProps;
    const nextFun = layer === 'fun' ? !hasFunProps : hasFunProps;
    const mode = nextNat && nextFun ? 'fun' : nextNat ? 'natural' : nextFun ? 'fun_only' : 'off';
    void patchFrame({ props_mode: mode });
  }

  let activeStreamCount = $derived(data.streams.filter((s) => s.active).length);
  let onlineFrameCount = $derived(pairedFrames.filter((f) => f.online).length);
  let originUrl = $derived(typeof window !== 'undefined' ? window.location.origin : 'http://perchframe:8082');
  let localFlasherUrl = $derived.by(() => {
    if (typeof window === 'undefined') return '/flash/';
    const { protocol, hostname, host } = window.location;
    if (protocol === 'https:' || hostname === 'localhost' || hostname.startsWith('127.') || hostname === '[::1]') {
      return '/flash/';
    }
    return `https://${host}/flash/`;
  });
  let maxHourVal = $derived(Math.max(1, ...data.hourly));
  let peakHour = $derived.by(() => {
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

  let lastWpFrameKey = '';
  $effect(() => {
    const key = `${serverFrame.id}|${serverFrame.name}|${serverFrame.wallpanel_url ?? ''}`;
    if (key !== lastWpFrameKey) {
      lastWpFrameKey = key;
      wallpanelInput = serverFrame.wallpanel_url ?? '';
      renameInput = serverFrame.name ?? '';
      deleteArmed = false;
    }
  });

  let lastIntKey = '';
  $effect(() => {
    const st = data.settings;
    const key = `${st.title ?? ''}|${st.frigate_url ?? ''}|${st.frigate_cameras ?? ''}|${st.ingest_token ?? ''}|${st.alert_webhook_url ?? ''}|${st.alert_on_life_bird ?? true}|${st.alert_on_rare ?? true}`;
    if (key !== lastIntKey) {
      lastIntKey = key;
      yardTitleInput = st.title || data.title || 'Backyard Birds';
      frigateUrl = st.frigate_url ?? '';
      frigateCameras = st.frigate_cameras ?? '';
      ingestToken = st.ingest_token ?? '';
      alertWebhookUrl = st.alert_webhook_url ?? '';
      alertLifeBird = st.alert_on_life_bird ?? true;
      alertRareBird = st.alert_on_rare ?? true;
    }
  });

  async function testInlineSource(urlToTest?: string) {
    const raw = (urlToTest ?? sourceUrlInput ?? data.birdnet_url ?? '').trim() || 'http://127.0.0.1:8080';
    sourceProbing = true;
    sourceProbeMsg = null;
    try {
      const res = await probeBirdNET(raw);
      if (res.ok) {
        const loc = res.latitude || res.longitude ? ' · weather auto-configured' : '';
        sourceProbeMsg = { ok: true, text: `Connected! ${res.species_count ?? 0} species found${loc}.` };
      } else {
        sourceProbeMsg = { ok: false, text: res.error || 'Could not reach bird source.' };
      }
    } finally {
      sourceProbing = false;
    }
  }

  async function saveInlineSource() {
    let target = sourceUrlInput.trim();
    if (!target) return;
    if (!/^(https?|birdnetpi(\+https)?|birdweather):\/\//i.test(target)) {
      target = /^\d+$/.test(target) ? `birdweather://${target}` : `http://${target}`;
    }
    const isDemoTarget = target.toLowerCase() === 'birdweather://demo';
    const wasLive = (data.birdnet_url || '').trim().toLowerCase() !== 'birdweather://demo';
    if (isDemoTarget && wasLive && !sourceConfirmDemo) {
      sourceConfirmDemo = true;
      sourceProbeMsg = {
        ok: false,
        text: `Confirm switching away from live station (${data.birdnet_url}) to simulated Demo Yard? Click Confirm Demo Yard to proceed.`
      };
      return;
    }
    sourceSaving = true;
    sourceProbeMsg = null;
    try {
      await saveSettings({ ...data.settings, birdnet_url: target });
      sourceUrlInput = target;
      sourceConfirmDemo = false;
      sourceEditOpen = false;
      sourceProbeMsg = { ok: true, text: `Saved bird source (${target}).` };
      onReload();
    } catch (e) {
      sourceProbeMsg = { ok: false, text: e instanceof Error ? e.message : 'Failed to save bird source.' };
    } finally {
      sourceSaving = false;
    }
  }

  async function saveInlineGo2RTC() {
    let target = go2rtcUrlInput.trim();
    if (target && !/^https?:\/\//i.test(target)) {
      target = `http://${target}`;
    }
    target = target.replace(/\/+$/, '');
    go2rtcSaving = true;
    go2rtcMsg = null;
    try {
      await saveSettings({ ...data.settings, go2rtc_url: target });
      go2rtcUrlInput = target;
      go2rtcEditOpen = false;
      go2rtcMsg = {
        ok: true,
        text: target ? `Saved go2rtc address (${target}).` : 'Cleared go2rtc address.'
      };
      onReload();
    } catch (e) {
      go2rtcMsg = { ok: false, text: e instanceof Error ? e.message : 'Failed to save go2rtc address.' };
    } finally {
      go2rtcSaving = false;
    }
  }

  async function saveYardTitle() {
    const trimmed = yardTitleInput.trim() || 'Backyard Birds';
    yardTitleBusy = true;
    cmdError = '';
    try {
      await saveSettings({ ...data.settings, title: trimmed });
      yardTitleInput = trimmed;
      yardTitleSaved = true;
      setTimeout(() => {
        yardTitleSaved = false;
      }, 2000);
      onReload();
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Failed to save Yard Title';
    } finally {
      yardTitleBusy = false;
    }
  }

  async function saveIntegrations() {
    intBusy = true;
    intErr = '';
    intMsg = '';
    try {
      await saveSettings({
        ...data.settings,
        frigate_url: frigateUrl.trim().replace(/\/+$/, ''),
        frigate_cameras: frigateCameras.trim(),
        ingest_token: ingestToken.trim(),
        alert_webhook_url: alertWebhookUrl.trim(),
        alert_on_life_bird: alertLifeBird,
        alert_on_rare: alertRareBird
      });
      intSaved = true;
      intMsg = 'Integrations saved';
      setTimeout(() => {
        intSaved = false;
        intMsg = '';
      }, 2200);
      onReload();
    } catch (e) {
      intErr = e instanceof Error ? e.message : 'Failed to save integrations';
    } finally {
      intBusy = false;
    }
  }

  async function runTestAlert() {
    intBusy = true;
    intErr = '';
    intMsg = '';
    try {
      const res = await testAlertWebhook(alertWebhookUrl.trim());
      if (res.ok) {
        intMsg = 'Test alert sent!';
      } else {
        intErr = res.error || 'Alert webhook failed';
      }
    } catch (e) {
      intErr = e instanceof Error ? e.message : 'Alert webhook failed';
    } finally {
      intBusy = false;
    }
  }

  $effect(() => {
    const url = shareUrl(editingFrame.id);
    if (!qrOpen || !url) return;
    QRCode.toDataURL(url, { width: 164, margin: 1, color: { dark: '#111814', light: '#ffffff' } })
      .then((out) => (qrDataUrl = out))
      .catch(() => (qrDataUrl = ''));
  });

  onDestroy(() => {
    if (copyTimer) clearTimeout(copyTimer);
    if (wallpanelTimer) clearTimeout(wallpanelTimer);
    if (cmdTimer) clearTimeout(cmdTimer);
    if (deleteTimer) clearTimeout(deleteTimer);
  });

  function currentPriority(f: FrameProfile): MediaStyle[] {
    if (f.media_priority && f.media_priority.length > 0) return f.media_priority;
    if (f.media_style === 'paperbirb') return ['paperbirb', 'illustrated', 'photo'];
    if (f.media_style === 'illustrated') return ['illustrated', 'paperbirb', 'photo'];
    return ['photo', 'paperbirb', 'illustrated'];
  }

  function formatMins(mins?: number): string {
    if (!mins || mins <= 0) return '';
    const h = Math.floor(mins / 60);
    const m = mins % 60;
    if (h > 0 && m > 0) return `${h}h ${m}m`;
    if (h > 0) return `${h}h`;
    return `${m}m`;
  }

  function einkPullUrl(f: FrameProfile): string {
    const origin = typeof window !== 'undefined' ? window.location.origin : '';
    const ext = f.eink_format === 'bmp' ? 'bmp' : 'png';
    return `${origin}/api/render.${ext}?frame=${encodeURIComponent(f.id)}`;
  }

  function einkPreviewUrl(f: FrameProfile, slideOverride?: number): string {
    const style = f.active_media_style || f.media_style || 'paperbirb';
    const packs = (f.media_priority ?? []).join(',');
    let lsig = 'classic';
    if (f.layout) {
      const raw = JSON.stringify(f.layout);
      let h = 2166136261;
      for (let i = 0; i < raw.length; i++) {
        h ^= raw.charCodeAt(i);
        h = Math.imul(h, 16777619);
      }
      lsig = `${raw.length}-${(h >>> 0).toString(36)}`;
    }
    const q = new URLSearchParams({
      frame: f.id,
      preview: '1',
      w: String(f.eink_width || 800),
      h: String(f.eink_height || 480),
      theme: f.theme || 'paper',
      dither: f.eink_dither || 'none',
      format: 'png',
      style,
      packs,
      critters: f.critter_mode || 'badge',
      lsig
    });
    if (slideOverride !== undefined) {
      q.set('slide', String(slideOverride));
    }
    return `/api/render.png?${q.toString()}`;
  }

  function shareUrl(id: string): string {
    const fp = data.frames.find((x) => x.id === id) ?? (editingFrame.id === id ? editingFrame : null);
    if (fp?.device_type === 'eink') return einkPullUrl(fp);
    const origin = typeof window !== 'undefined' ? window.location.origin : '';
    const prefix = DEMO_ROUTE_BASE || '';
    return id === 'default' ? (prefix ? `${origin}${prefix}/` : origin) : `${origin}${prefix}/?frame=${encodeURIComponent(id)}`;
  }

  function patchFrame(partial: Partial<FrameProfile>): Promise<boolean> {
    cmdError = '';
    const next: FrameProfile = { ...editingFrame, ...partial };
    draftFrame = next;
    const run = patchQueue.then(async () => {
      try {
        await onUpdateFrame(next);
        if (draftFrame?.id === next.id) {
          draftFrame = null;
        }
        return true;
      } catch (e) {
        draftFrame = null;
        cmdError = e instanceof Error ? e.message : 'Failed to save frame setting';
        return false;
      }
    });
    patchQueue = run.then(() => undefined);
    return run;
  }

  function setTheme(theme: ThemeMode) {
    void patchFrame({ theme });
  }

  function effectiveViewMode(f: FrameProfile): ViewMode {
    if (f.view_mode === 'cycle' || f.view_mode === 'random' || f.view_mode === 'single') return f.view_mode;
    return f.auto_cycle_views ? 'cycle' : 'single';
  }

  function enabledCycleViews(f: FrameProfile): DisplayView[] {
    return f.cycle_views?.length ? f.cycle_views : ['gallery', 'shadowbox'];
  }

  function setViewMode(mode: ViewMode) {
    const cur = enabledCycleViews(editingFrame);
    const nextViews: DisplayView[] =
      mode === 'single' ? cur : cur.length >= 2 ? cur : ['gallery', 'shadowbox'];
    void patchFrame({
      view_mode: mode,
      auto_cycle_views: mode !== 'single',
      cycle_views: nextViews,
      view_cycle_min: editingFrame.view_cycle_min || 3
    });
  }

  function toggleCycleView(v: DisplayView) {
    const cur = enabledCycleViews(editingFrame);
    const has = cur.includes(v);
    if (has && cur.length <= 1) return;
    const next = has ? cur.filter((x) => x !== v) : [...cur, v];
    void patchFrame({ cycle_views: next });
  }

  let vMode = $derived(effectiveViewMode(editingFrame));
  let cViews = $derived(enabledCycleViews(editingFrame));
  let galleryUsed = $derived(vMode === 'single' ? editingFrame.default_view === 'gallery' : cViews.includes('gallery'));
  let previewUrl = $derived(buildPreviewSrc('gallery', editingFrame.id));
  let isInheritedArt = $derived(editingFrame.id !== 'default' && Boolean(editingFrame.inherit_artwork));
  let dispArtMode = $derived(isInheritedArt ? (defaultFrameObj.media_mode ?? 'priority') : editingFrame.media_mode);
  let dispRotateHrs = $derived(isInheritedArt ? (defaultFrameObj.media_rotate_hours || 4) : (editingFrame.media_rotate_hours || 4));
  let dispArtOrder = $derived(
    allOrderedStyles(isInheritedArt ? defaultFrameObj : editingFrame).filter(
      (st) => editingFrame.device_type !== 'eink' || st !== 'classic'
    )
  );
  let badges = $derived(data.achievements ?? []);
  let unlockedCount = $derived(badges.filter((b) => b.unlocked).length);
  let badgeFilter = $state<'all' | 'unlocked' | 'almost'>('all');
  let filteredBadges = $derived.by(() => {
    if (badgeFilter === 'unlocked') return badges.filter((b) => b.unlocked);
    if (badgeFilter === 'almost') {
      return [...badges.filter((b) => !b.unlocked)].sort((a, b) => b.progress - a.progress);
    }
    return [...badges].sort((a, b) => Number(b.unlocked) - Number(a.unlocked) || b.progress - a.progress);
  });

  function movePriority(index: number, delta: number) {
    const list = [...currentPriority(editingFrame)];
    const target = index + delta;
    if (target < 0 || target >= list.length) return;
    [list[index], list[target]] = [list[target], list[index]];
    void patchFrame({ media_priority: list, media_style: list[0], view_artwork: {} });
  }

  function reorderPriority(fromIdx: number, toIdx: number) {
    if (fromIdx === toIdx) return;
    const list = [...currentPriority(editingFrame)];
    if (fromIdx < 0 || toIdx < 0 || fromIdx >= list.length || toIdx >= list.length) return;
    const [moved] = list.splice(fromIdx, 1);
    list.splice(toIdx, 0, moved);
    void patchFrame({ media_priority: list, media_style: list[0], view_artwork: {} });
  }

  function setNightEnabled(enabled: boolean) {
    if (!enabled) {
      void patchFrame({ night_mode: 'off' });
      return;
    }
    const dimK = editingFrame.night_dim_kind || 'sun';
    const wakeK = editingFrame.night_wake_kind || 'sun';
    const start = editingFrame.night_start === editingFrame.night_end ? 21 : editingFrame.night_start;
    const end = editingFrame.night_start === editingFrame.night_end ? 7 : editingFrame.night_end;
    void patchFrame({
      night_mode: dimK === 'sun' || wakeK === 'sun' ? 'sun' : 'custom',
      night_dim_kind: dimK,
      night_wake_kind: wakeK,
      night_start: start,
      night_end: end
    });
  }

  function setNightDimKind(kind: 'sun' | 'fixed') {
    const wakeK = curWakeKind;
    const start = editingFrame.night_start === editingFrame.night_end ? 21 : editingFrame.night_start;
    void patchFrame({
      night_mode: kind === 'sun' || wakeK === 'sun' ? 'sun' : 'custom',
      night_dim_kind: kind,
      night_wake_kind: wakeK,
      night_start: start
    });
  }

  function setNightWakeKind(kind: 'sun' | 'fixed') {
    const dimK = curDimKind;
    const end = editingFrame.night_start === editingFrame.night_end ? 7 : editingFrame.night_end;
    void patchFrame({
      night_mode: dimK === 'sun' || kind === 'sun' ? 'sun' : 'custom',
      night_dim_kind: dimK,
      night_wake_kind: kind,
      night_end: end
    });
  }

  async function saveFrameName() {
    const trimmed = renameInput.trim();
    if (!trimmed) return;
    if (trimmed === editingFrame.name) {
      detailDrawer = '';
      return;
    }
    const ok = await patchFrame({ name: trimmed });
    if (ok) {
      renameSaved = true;
      detailDrawer = '';
      setTimeout(() => (renameSaved = false), 1800);
    }
  }

  async function saveWallPanel() {
    const trimmed = wallpanelInput.trim().replace(/\/+$/, '');
    const ok = await patchFrame({ wallpanel_url: trimmed });
    if (ok) {
      wallpanelSaved = true;
      if (wallpanelTimer) clearTimeout(wallpanelTimer);
      wallpanelTimer = setTimeout(() => {
        wallpanelSaved = false;
      }, 2000);
    }
  }

  async function copyShareUrl() {
    const url = shareUrl(editingFrame.id);
    let ok = false;
    if (navigator.clipboard?.writeText) {
      try {
        await navigator.clipboard.writeText(url);
        ok = true;
      } catch {
        // Fallback below for non-HTTPS LAN origins
      }
    }
    if (!ok && urlInputEl) {
      urlInputEl.focus();
      urlInputEl.select();
      try {
        ok = document.execCommand('copy');
      } catch {
        ok = false;
      }
    }
    if (ok) {
      copiedUrl = true;
      if (copyTimer) clearTimeout(copyTimer);
      copyTimer = setTimeout(() => {
        copiedUrl = false;
      }, 2000);
    } else {
      cmdError = 'Select the Frame URL and copy manually';
    }
  }

  async function createNewFrame() {
    const name = newFrameName.trim();
    if (!name) return;
    cmdError = '';
    const isPull = newFrameKind === 'pull';
    try {
      const cleanBase: FrameProfile = {
        ...data.frame,
        current: undefined,
        online: false,
        native_app: false,
        last_poll_at: ''
      };
      const payload: FrameProfile = isPull
        ? {
            ...cleanBase,
            id: name,
            name,
            layout: undefined,
            sync_from: '',
            wallpanel_url: '',
            device_type: 'eink',
            eink_preset: 'custom',
            eink_width: 800,
            eink_height: 480,
            eink_dither: '',
            eink_format: 'png',
            eink_refresh_sec: -1,
            theme: 'paper',
            media_style: 'paperbirb',
            media_priority: ['paperbirb', 'illustrated', 'photo'],
            inherit_artwork: false,
            has_audio: false,
            chime: false
          }
        : {
            ...cleanBase,
            id: name,
            name,
            sync_from: '',
            inherit_artwork: false,
            wallpanel_url: '',
            device_type: ''
          };
      const created = await saveFrame(payload, true);
      newFrameName = '';
      newFrameSyncFrom = '';
      newFrameKind = 'push';
      addingFrame = false;
      selectFrame(created.id);
      if (isPull) {
        einkHardwareOpen = true;
        einkSetupTab = 'url';
      }
      detailDrawer = 'pair';
      qrOpen = !isPull;
      onReload();
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Failed to create frame';
    }
  }

  async function handleDeleteClick() {
    if (editingFrame.id === 'default') return;
    if (!deleteArmed) {
      deleteArmed = true;
      if (deleteTimer) clearTimeout(deleteTimer);
      deleteTimer = setTimeout(() => (deleteArmed = false), 4500);
      return;
    }
    cmdError = '';
    try {
      await deleteFrame(editingFrame.id);
      deleteArmed = false;
      selectFrame('default');
      onReload();
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Failed to delete frame';
    }
  }

  function formatHardwareError(e: unknown, fallback: string): string {
    const raw = e instanceof Error ? e.message : fallback;
    if (
      editingFrame.wallpanel_url &&
      /connection refused|i\/o timeout|no route to host|dial tcp|api\/command/i.test(raw)
    ) {
      const host = editingFrame.wallpanel_url.replace(/^https?:\/\//i, '');
      return `Couldn't reach WallPanel at ${host} — check that WallPanel is running, or clear the URL in Frames → ${editingFrame.name} → Advanced.`;
    }
    return raw;
  }

  function openFrameAdvanced() {
    advancedOpen = true;
    setTab('frames');
    selectFrame(editingFrame.id);
  }

  let apkVersions = $state<APKVersionOption[]>([]);
  let serverApkShortSha = $derived.by(() => {
    const srv = apkVersions.find((x) => x.source === 'server') ?? apkVersions[0];
    return srv?.sha256 ? srv.sha256.slice(0, 8).toLowerCase() : '';
  });

  let installedApkMatchesServer = $derived.by(() => {
    const raw = (editingFrame.native_app_version || '').toLowerCase();
    return Boolean(serverApkShortSha && raw.includes(serverApkShortSha));
  });
  let apkVersionsLoaded = $state(false);
  let selectedApkId = $state('server');

  $effect(() => {
    if (editingFrame.native_app && !apkVersionsLoaded) {
      apkVersionsLoaded = true;
      void fetchAPKVersions().then((list) => {
        apkVersions = list;
        if (list.length > 0 && !list.some((x) => x.id === selectedApkId)) {
          selectedApkId = list[0].id;
        }
      });
    }
  });

  async function remoteCmd(action: 'view' | 'reload' | 'night' | 'wake' | 'update_app', view?: string) {
    cmdError = '';
    try {
      let chosenLabel = '';
      let updateOpts: { version?: string; apk_url?: string; sha256?: string } | undefined;
      if (action === 'update_app' && selectedApkId !== 'auto') {
        const opt = apkVersions.find((x) => x.id === selectedApkId);
        if (opt) {
          chosenLabel = opt.version + (opt.sha256 ? ` (${opt.sha256.slice(0, 8)})` : '');
          updateOpts = { version: opt.version, apk_url: opt.apk_url, sha256: opt.sha256 };
        }
      }
      await sendFrameCommand(editingFrame.id, action, view, undefined, updateOpts);
      cmdNote =
        action === 'update_app'
          ? `Woke ${editingFrame.name} and opened the ${chosenLabel || 'app update'} prompt on its screen — tap Install on the frame to confirm.`
          : `Sent "${view || action}" to ${editingFrame.name}`;
      if (cmdTimer) clearTimeout(cmdTimer);
      cmdTimer = setTimeout(() => (cmdNote = ''), action === 'update_app' ? 6500 : 2400);
    } catch (e) {
      cmdError = formatHardwareError(e, 'Command failed');
    }
  }

  async function applyBrightness(level: number) {
    brightnessVal = level;
    cmdError = '';
    try {
      await setFrameBrightness(editingFrame.id, level);
      const pct = Math.round((level / 255) * 100);
      cmdNote = `Set ${editingFrame.name} brightness to ${pct}%`;
      if (cmdTimer) clearTimeout(cmdTimer);
      cmdTimer = setTimeout(() => (cmdNote = ''), 2400);
    } catch (e) {
      cmdError = formatHardwareError(e, 'Brightness command failed');
    }
  }

  async function runHardware(action: 'screen_off' | 'wake' | 'volume', value = 0) {
    if (action === 'volume') volumeVal = value;
    cmdError = '';
    try {
      await controlFrameHardware(editingFrame.id, action, value);
      cmdNote =
        action === 'volume'
          ? `Set ${editingFrame.name} volume to ${value}%`
          : `Sent "${action === 'screen_off' ? 'Screen Off' : 'Wake'}" to ${editingFrame.name}`;
      if (cmdTimer) clearTimeout(cmdTimer);
      cmdTimer = setTimeout(() => (cmdNote = ''), 2400);
    } catch (e) {
      cmdError = formatHardwareError(e, 'Hardware command failed');
    }
  }

  async function handleUnlock() {
    if (!unlockInput.trim() || unlocking) return;
    unlocking = true;
    unlockErr = '';
    try {
      await unlockAdmin(unlockInput.trim());
      unlockInput = '';
      unlockNotice = '✓ Caretaker unlocked on this device for 30 days.';
      setTimeout(() => (unlockNotice = ''), 5000);
      onReload();
    } catch (e) {
      unlockErr = e instanceof Error ? e.message : 'Incorrect passcode';
    } finally {
      unlocking = false;
    }
  }

  async function handleLock() {
    unlockNotice = '';
    await lockAdmin();
    onReload();
  }

  async function handleSavePIN(pinVal: string) {
    pinBusy = true;
    pinMsg = '';
    pinErr = '';
    try {
      await setAdminPIN(pinVal);
      newPinInput = '';
      pinMsg = pinVal ? 'Admin passcode enabled' : 'Admin passcode removed';
      setTimeout(() => (pinMsg = ''), 2600);
      onReload();
    } catch (e) {
      pinErr = e instanceof Error ? e.message : 'Failed to update passcode';
    } finally {
      pinBusy = false;
    }
  }
</script>

<section class="yard">
  <div class="yard-shell">
    <header class="yard-hdr">
      <div class="yard-title">
        <h1>{data.title}</h1>
        <div class="yard-status">
          <span class="dot-sm" class:on={data.birdnet_online}></span>
          <span>{data.birdnet_online ? 'Listening to your backyard' : 'Backyard hub reconnecting'}</span>
          <span class="sep">·</span>
          <span>
            {#if pairedFrames.length > 0}
              {onlineFrameCount}/{pairedFrames.length} {pairedFrames.length === 1 ? 'display' : 'displays'} live
            {:else}
              No displays paired
            {/if}
          </span>
          {#if data.version}
            <span class="sep">·</span>
            <span>{data.version}</span>
          {/if}
          {#if data.has_pin && data.admin_unlocked}
            <span class="sep">·</span>
            <span style="color:var(--accent);font-weight:700">✓ Unlocked</span>
            <button type="button" class="link-btn" onclick={handleLock}>Lock</button>
          {/if}
        </div>
      </div>

      <div class="yard-nav-right">
        <div class="yard-tabs" role="tablist" aria-label="Yard sections">
          <button
            role="tab"
            aria-selected={activeTab === 'overview'}
            class:active={activeTab === 'overview'}
            onclick={() => setTab('overview')}
          >
            Today
          </button>
          <button
            role="tab"
            aria-selected={activeTab === 'badges'}
            class:active={activeTab === 'badges'}
            onclick={() => setTab('badges')}
          >
            Badges <span class="tab-count">{unlockedCount}/{badges.length || 12}</span>
          </button>
          <button
            role="tab"
            aria-selected={activeTab === 'frames'}
            class:active={activeTab === 'frames'}
            onclick={() => setTab('frames')}
          >
            {#if data.has_pin && !data.admin_unlocked}<svg viewBox="0 0 14 14" width="11" height="11" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-1px;margin-right:3px" aria-hidden="true"><rect x="3" y="6.2" width="8" height="6" rx="1.3"/><path d="M4.8 6.2V4.6a2.2 2.2 0 0 1 4.4 0v1.6"/></svg>{/if}Frames{#if pairedFrames.length > 0} <span class="tab-count">{pairedFrames.length}</span>{/if}
          </button>
          <button
            role="tab"
            aria-selected={activeTab === 'integrations'}
            class:active={activeTab === 'integrations'}
            onclick={() => setTab('integrations')}
          >
            {#if data.has_pin && !data.admin_unlocked}<svg viewBox="0 0 14 14" width="11" height="11" fill="none" stroke="currentColor" stroke-width="1.7" style="vertical-align:-1px;margin-right:3px" aria-hidden="true"><rect x="3" y="6.2" width="8" height="6" rx="1.3"/><path d="M4.8 6.2V4.6a2.2 2.2 0 0 1 4.4 0v1.6"/></svg>{/if}Settings
          </button>
        </div>

        <div class="theme-picker-wrap">
          <button
            type="button"
            class="theme-btn"
            aria-expanded={themeMenuOpen}
            aria-haspopup="menu"
            title={`Yard theme: ${activeYardThemeObj.label}`}
            onclick={() => (themeMenuOpen = !themeMenuOpen)}
          >
            <span class="swatch-dots" aria-hidden="true">
              <i style:background={activeYardThemeObj.swatches[0]}></i>
              <i style:background={activeYardThemeObj.swatches[2]}></i>
            </span>
            <span class="theme-btn-lbl">{activeYardThemeObj.label}</span>
          </button>
          {#if themeMenuOpen}
            <button
              type="button"
              class="theme-backdrop"
              aria-label="Close theme menu"
              onclick={() => (themeMenuOpen = false)}
            ></button>
            <div class="theme-popover" role="menu" aria-label="Choose Yard theme">
              <div class="theme-pop-hdr">
                <div class="st-title">Yard &amp; Settings Theme</div>
                <div class="st-sub">Saved to this browser · frames keep their own theme</div>
              </div>
              <div class="theme-list">
                {#each YARD_THEMES as t (t.id)}
                  <button
                    type="button"
                    role="menuitemradio"
                    aria-checked={yardTheme === t.id}
                    class="theme-opt"
                    class:active={yardTheme === t.id}
                    onclick={() => {
                      onYardThemeChange?.(t.id);
                      themeMenuOpen = false;
                    }}
                  >
                    <span class="swatch-dots" aria-hidden="true">
                      <i style:background={t.swatches[0]}></i>
                      <i style:background={t.swatches[1]}></i>
                      <i style:background={t.swatches[2]}></i>
                    </span>
                    <span class="theme-opt-text">
                      <span class="theme-opt-name">{t.label}</span>
                      <span class="theme-opt-desc">{t.desc}</span>
                    </span>
                    {#if yardTheme === t.id}
                      <span class="theme-check">✓</span>
                    {/if}
                  </button>
                {/each}
              </div>
            </div>
          {/if}
        </div>
      </div>
    </header>

    {#if serverUpdated}
      <div class="status-msg" style="display:flex;align-items:center;justify-content:space-between;gap:12px">
        <span>A newer version of PerchFrame is ready on your server. Reload when you finish editing.</span>
        <button type="button" class="action-btn sm-btn primary" onclick={() => onSafeReload?.()}>
          Reload Now
        </button>
      </div>
    {/if}

    {#if unlockNotice}
      <div class="status-msg" style="border-color:rgba(74,222,128,0.45);color:var(--accent);font-weight:700">
        {unlockNotice}
      </div>
    {/if}

    {#if data.has_pin && !data.admin_unlocked && (activeTab === 'frames' || activeTab === 'integrations')}
      <div class="lock-gate">
        <div class="card lock-card">
          <div class="kicker">Caretaker Settings</div>
          <h2>Unlock {data.title}</h2>
          <p class="st-sub">Keep frame layouts and backyard setup safe from accidental taps. Everyone can still enjoy Today, birds, badges, and audio without a passcode.</p>
          <form
            class="wp-group"
            onsubmit={(e) => {
              e.preventDefault();
              void handleUnlock();
            }}
          >
            <input
              class="wp-input"
              type="password"
              inputmode="numeric"
              pattern="[0-9]*"
              maxlength="12"
              enterkeyhint="go"
              autocomplete="one-time-code"
              placeholder="Enter PIN"
              value={unlockInput}
              oninput={(e) => {
                unlockInput = e.currentTarget.value.replace(/\D+/g, '');
              }}
            />
            <button type="submit" class="action-btn primary" disabled={unlocking || !unlockInput.trim()}>
              {unlocking ? 'Unlocking...' : 'Unlock'}
            </button>
          </form>
          {#if unlockErr}<div class="cmd-err">{unlockErr}</div>{/if}
        </div>
      </div>
    {:else}

    {#if activeTab === 'overview'}
      <div class="overview-grid">
        <div class="col">
          <div class="card">
            <div class="panel-hdr">
              <h2>Backyard Activity</h2>
              <span>{data.date_label}</span>
            </div>

            <div class="kpis kpis-4">
              <div class="kpi">
                <div class="num">{data.species_today}</div>
                <div class="lbl">Species Today</div>
              </div>
              <div class="kpi">
                <div class="num">{data.detections_today}</div>
                <div class="lbl">Calls Logged</div>
              </div>
              <div class="kpi">
                <div class="num">{peakHour}</div>
                <div class="lbl">Peak Hour</div>
              </div>
              <div class="kpi">
                <div class="num">{data.life_list_count}</div>
                <div class="lbl">Life List</div>
              </div>
            </div>

            <div class="sub-hdr">Hourly Dawn Chorus (5 AM – 9 PM)</div>
            <div class="chart" role="img" aria-label={`Hourly calls chart, peak at ${peakHour}`}>
              {#each Array.from({ length: 17 }, (_, i) => i + 5) as hr}
                {@const count = data.hourly[hr] ?? 0}
                {@const pct = Math.round((count / maxHourVal) * 100)}
                <div class="bar-col" title={`${hr % 12 || 12}${hr >= 12 ? ' PM' : ' AM'}: ${count} calls`}>
                  <div class="bar" style:height={`${Math.max(4, pct)}%`}></div>
                  <div class="bar-lbl">{hr % 3 === 0 ? `${hr % 12 || 12}${hr >= 12 ? 'p' : 'a'}` : ''}</div>
                </div>
              {/each}
            </div>
          </div>

          {#if data.streams.length > 0 || data.settings.go2rtc_url}
          <div class="card">
            <div class="panel-hdr">
              <h2>Live Microphones</h2>
              <div class="ctrl-group">
                <span>{activeStreamCount}/{data.streams.length} live</span>
                {#if go2rtcWebLink}
                  <a
                    class="action-btn sm-btn"
                    style="text-decoration:none"
                    href={go2rtcWebLink.url}
                    target="_blank"
                    rel="noopener noreferrer"
                  >
                    {go2rtcWebLink.label}
                  </a>
                {/if}
              </div>
            </div>
            <div class="streams">
              {#each data.streams as st}
                <div class="stream-row">
                  <span>{st.name}</span>
                  <span class="stream-state" style:color={st.active ? 'var(--accent)' : 'var(--danger)'}>
                    <span class="live-dot" style:background={st.active ? '#4ade80' : '#f87171'}></span>
                    {st.active ? 'Live' : 'Offline'}
                  </span>
                </div>
              {:else}
                <div class="empty-note">No active go2rtc microphone streams reported.</div>
              {/each}
            </div>
          </div>
          {/if}
        </div>

        <div class="col">
          <div class="card">
            <div class="panel-hdr">
              <h2>Quick Frame Control</h2>
              <button class="action-btn" onclick={() => setTab('frames')}>Configure →</button>
            </div>

            {#if pairedFrames.length === 0}
              <div class="empty-note">
                No physical frames paired yet.
                <a class="link-btn" style="text-decoration:none" href={localFlasherUrl} target="_blank" rel="noopener noreferrer">⚡ Flash an Android Frame in Browser ↗</a>
                or
                <button
                  type="button"
                  class="link-btn"
                  onclick={() => {
                    setTab('frames');
                    addingFrame = true;
                  }}
                >
                  + Add Frame →
                </button>
              </div>
            {:else}
            <div class="frame-tabs">
              {#each pairedFrames as f (f.id)}
                <button
                  class="frame-chip"
                  class:active={f.id === editingFrame.id}
                  onclick={() => selectFrame(f.id)}
                >
                  <span class="dot-sm" class:on={f.online}></span>
                  <span>{f.name}</span>
                  {#if f.id === data.frame_id}
                    <span class="this-tag">this</span>
                  {/if}
                </button>
              {/each}
            </div>

            {#if cmdError || cmdNote}
              <div class="status-msg" class:err={Boolean(cmdError)}>
                <span>{cmdError || cmdNote}</span>
                {#if cmdError && editingFrame.wallpanel_url}
                  <button type="button" class="link-inline" onclick={openFrameAdvanced}>Open Advanced →</button>
                {/if}
              </div>
            {/if}

            {#if editingFrame.device_type === 'eink'}
              <div class="hw-source-row">
                <span class="st-sub">E-Ink pull frame · {frameSummary(editingFrame)}</span>
                <a class="action-btn sm-btn" href={shareUrl(editingFrame.id)} target="_blank" rel="noreferrer">Open Image ↗</a>
              </div>
            {:else}
            <div class="remote-grid">
              <button class="action-btn" onclick={() => remoteCmd('view', 'gallery')}>Gallery</button>
              <button class="action-btn" onclick={() => remoteCmd('view', 'shadowbox')}>Shadowbox</button>
              <button class="action-btn" onclick={() => remoteCmd('view', 'journal')}>Journal</button>
              <button class="action-btn" onclick={() => remoteCmd('view', 'species')}>Species</button>
              <button class="action-btn" onclick={() => remoteCmd('night')}>Night</button>
              <button class="action-btn" onclick={() => remoteCmd('wake')}>Wake</button>
              <button class="action-btn" onclick={() => remoteCmd('reload')}>Reload</button>
            </div>
            {/if}

            {#if editingFrame.native_app || editingFrame.wallpanel_url}
              <div class="brt-box">
                <div class="hw-source-row">
                  <span class="st-sub">
                    {#if editingFrame.native_app}
                      PerchFrame Android App
                      {#if editingFrame.native_app_version}
                        · <strong style="color:var(--text)">v{editingFrame.native_app_version.replace(/^v/i, '')}</strong>
                      {/if}
                    {:else}
                      Hardware via WallPanel ({editingFrame.wallpanel_url?.replace(/^https?:\/\//i, '')})
                    {/if}
                  </span>
                  {#if editingFrame.native_app}
                    <div class="apk-ota-controls">
                      <select class="apk-ver-select" aria-label="Android app version to send" bind:value={selectedApkId}>
                        {#each apkVersions as opt (opt.id)}
                          <option value={opt.id}>{opt.label}{opt.sha256 ? ` · ${opt.sha256.slice(0, 8)}` : ''}</option>
                        {/each}
                        <option value="auto">Auto-Check Latest</option>
                      </select>
                      <button type="button" class="action-btn sm-btn" onclick={() => remoteCmd('update_app')}>
                        Send Update →
                      </button>
                    </div>
                  {:else if editingFrame.wallpanel_url}
                    <button type="button" class="link-inline" onclick={openFrameAdvanced}>Change / Clear →</button>
                  {/if}
                </div>
                {#if editingFrame.native_app && editingFrame.current?.ota_status}
                  <div class="ota-live-echo">
                    <strong>{editingFrame.name}:</strong> {editingFrame.current.ota_status}
                  </div>
                {/if}
                <div class="brt-hdr">
                  <span class="st-title">Screen Brightness</span>
                  <span class="st-sub">{Math.round((brightnessVal / 255) * 100)}%</span>
                </div>
                <input
                  class="brt-slider"
                  type="range"
                  min="10"
                  max="255"
                  step="5"
                  value={brightnessVal}
                  aria-label="Screen brightness"
                  oninput={(e) => (brightnessVal = Number((e.currentTarget as HTMLInputElement).value))}
                  onchange={(e) => applyBrightness(Number((e.currentTarget as HTMLInputElement).value))}
                />
                <div class="brt-presets">
                  <button class="action-btn" onclick={() => applyBrightness(12)}>Night</button>
                  <button class="action-btn" onclick={() => applyBrightness(75)}>Low</button>
                  <button class="action-btn" onclick={() => applyBrightness(180)}>Day</button>
                  <button class="action-btn" onclick={() => applyBrightness(255)}>Max</button>
                </div>
                <div class="brt-hdr" style="margin-top:4px">
                  <span class="st-title">Speaker Volume</span>
                  <span class="st-sub">{volumeVal}%</span>
                </div>
                <input
                  class="brt-slider"
                  type="range"
                  min="0"
                  max="100"
                  step="5"
                  value={volumeVal}
                  aria-label="Speaker volume"
                  oninput={(e) => (volumeVal = Number((e.currentTarget as HTMLInputElement).value))}
                  onchange={(e) => runHardware('volume', Number((e.currentTarget as HTMLInputElement).value))}
                />
                <div class="brt-presets" style="grid-template-columns: repeat(2, minmax(0, 1fr))">
                  <button class="action-btn" onclick={() => runHardware('screen_off')}>Screen Off</button>
                  <button class="action-btn" onclick={() => runHardware('wake')}>Screen On</button>
                </div>
              </div>
            {:else}
              <div class="empty-note">
                Hardware brightness, volume &amp; Screen Off work automatically with the PerchFrame Android Kiosk APK (or a WallPanel / Fully Kiosk address) —
                <button
                  type="button"
                  class="link-btn"
                  onclick={openFrameAdvanced}
                >
                  Set up →
                </button>
              </div>
            {/if}
            {/if}
          </div>

          {#if data.weather?.available}
            <div class="card">
              <div class="panel-hdr">
                <h2>Backyard Weather</h2>
                <span>{data.weather.condition}</span>
              </div>
              <div class="kpis">
                <div class="kpi">
                  <div class="num">{formatTemp(data.weather.temp_f, data.temp_unit, data.weather.temp_c)}</div>
                  <div class="lbl">Current</div>
                </div>
                <div class="kpi">
                  <div class="num">{data.weather.sunrise || '--'}</div>
                  <div class="lbl">Sunrise</div>
                </div>
                <div class="kpi">
                  <div class="num">{data.weather.sunset || '--'}</div>
                  <div class="lbl">Sunset</div>
                </div>
              </div>
            </div>
          {/if}
        </div>
      </div>
    {:else if activeTab === 'frames'}
      {#if !detailFrameId}
        <!-- OPTION B: Connected Frames Fleet Grid (/yard/frames) -->
        <div class="fleet-wrap">
          <div class="fleet-hdr">
            <div>
              <h2>Connected Frames</h2>
              <p>Click any frame to configure its settings, link it to another frame, or open its live preview.</p>
            </div>
            <button class="action-btn primary" onclick={() => (addingFrame = !addingFrame)}>+ Add Frame</button>
          </div>

          {#if addingFrame}
            <div class="card fleet-add-card">
              <div class="push-pull-grid">
                <button
                  type="button"
                  class="pp-card"
                  class:active={newFrameKind === 'push'}
                  onclick={() => (newFrameKind = 'push')}
                >
                  <svg class="pp-preview" viewBox="0 0 92 60" aria-hidden="true">
                    <rect x="2" y="2" width="88" height="56" rx="8" fill="#0d1412" stroke="#2c3a35" stroke-width="2" />
                    <rect x="6" y="6" width="80" height="48" rx="4" fill="#13221d" />
                    <circle cx="13" cy="12" r="2.2" fill="#4ade80" />
                    <rect x="18" y="10.5" width="22" height="3" rx="1.5" fill="#2d473e" />
                    <circle cx="46" cy="28" r="10" fill="#e03c31" />
                    <polygon points="36,27 31,29 36,31" fill="#f29e0b" />
                    <circle cx="42" cy="26" r="1.4" fill="#111" />
                    <rect x="26" y="45" width="40" height="5" rx="2.5" fill="#1e2d28" stroke="#364a43" stroke-width="0.8" />
                    <rect x="29" y="46.5" width="9" height="2" rx="1" fill="#4ade80" />
                    <rect x="41" y="46.5" width="9" height="2" rx="1" fill="#6b8078" />
                    <rect x="53" y="46.5" width="9" height="2" rx="1" fill="#6b8078" />
                  </svg>
                  <div class="pp-copy">
                    <div class="pp-title">Live Display</div>
                    <div class="pp-desc">Always-on screen that updates in real time as birds arrive (Android Kiosk, tablet, TV, or browser).</div>
                  </div>
                </button>
                <button
                  type="button"
                  class="pp-card"
                  class:active={newFrameKind === 'pull'}
                  onclick={() => (newFrameKind = 'pull')}
                >
                  <svg class="pp-preview" viewBox="0 0 92 60" aria-hidden="true">
                    <rect x="2" y="2" width="88" height="56" rx="6" fill="#242422" stroke="#474742" stroke-width="2" />
                    <rect x="6" y="6" width="80" height="48" rx="2" fill="#f4efe6" />
                    <rect x="9" y="9" width="74" height="42" fill="none" stroke="#b4aa98" stroke-width="1" />
                    <line x1="9" y1="42" x2="83" y2="42" stroke="#b4aa98" stroke-width="1" />
                    <circle cx="46" cy="25" r="9.5" fill="#22201e" />
                    <polygon points="36.5,24 32,26 36.5,28" fill="#524d46" />
                    <circle cx="42.5" cy="23.5" r="1.3" fill="#f4efe6" />
                    <rect x="13" y="45" width="32" height="2.8" rx="1" fill="#22201e" />
                    <rect x="63" y="45.5" width="16" height="2" rx="1" fill="#8b8375" />
                  </svg>
                  <div class="pp-copy">
                    <div class="pp-title">E-Ink &amp; Snapshot</div>
                    <div class="pp-desc">Any e-ink panel, e-reader, dashboard, or image pull — custom resolution PNG/BMP, or presets for TRMNL, Inky, ESP32 &amp; Kindle.</div>
                  </div>
                </button>
              </div>
              <div class="add-row">
                <input
                  type="text"
                  bind:value={newFrameName}
                  placeholder={newFrameKind === 'pull' ? 'e.g. Desk E-Ink, Hallway Panel, or Dashboard Snapshot' : 'e.g. Kitchen Frame, Office Tablet, or Living Room TV'}
                  onkeydown={(e) => e.key === 'Enter' && createNewFrame()}
                />
                <button class="action-btn primary" disabled={!newFrameName.trim()} onclick={createNewFrame}>Create →</button>
              </div>
              {#if newFrameKind === 'push'}
                <div class="st-sub" style="margin-top:8px">
                  Setting up an Android photo frame or tablet over USB?
                  <a class="link-btn" style="text-decoration:none" href={localFlasherUrl} target="_blank" rel="noopener noreferrer">⚡ Flash in Browser ↗</a>
                  — it discovers PerchFrame over Wi-Fi and registers itself here automatically.
                </div>
              {:else}
                <div class="st-sub" style="margin-top:8px">
                  Configure any custom pixel resolution (<code>200–1600px</code>), color depth (<code>1-bit</code> / <code>7-Color</code> / <code>Full Color</code>), format (<code>PNG</code> / <code>BMP</code>), or pick a hardware preset right after creating.
                </div>
              {/if}
            </div>
          {/if}

          {#if cmdError || cmdNote}
            <div class="status-msg" class:err={Boolean(cmdError)} style="margin-bottom:12px">{cmdError || cmdNote}</div>
          {/if}

          <div class="fleet-grid">
            {#each [...data.frames].sort((a, b) => Number(a.id === 'default') - Number(b.id === 'default') || Number(Boolean(b.native_app)) - Number(Boolean(a.native_app)) || Number(Boolean(b.online)) - Number(Boolean(a.online))) as f (f.id)}
              {@const followers = data.frames.filter((x) => x.sync_from === f.id)}
              {@const effView = f.current?.view && (f.current.view === 'gallery' || f.current.view === 'shadowbox' || f.current.view === 'journal' || f.current.view === 'species') ? f.current.view : f.default_view}
              {@const cardSrc = buildPreviewSrc(effView, f.id)}
              {@const isOnline = f.id !== 'default' && Boolean(f.online || f.id === data.frame_id)}
              <div class="fleet-card">
                <button type="button" class="fleet-card-top" aria-label={`Configure ${f.name}`} onclick={() => selectFrame(f.id)}>
                  <div class="fleet-mini-bezel">
                    <div class="fleet-mini-stage">
                      {#if f.device_type === 'eink'}
                        <img
                          class="fleet-eink-img"
                          src={einkPreviewUrl(f)}
                          alt={`E-Ink preview of ${f.name}`}
                          loading="lazy"
                        />
                      {:else}
                        <iframe
                          use:fitMiniIframe
                          title={`Preview of ${f.name}`}
                          src={cardSrc}
                          class="fleet-mini-iframe"
                          tabindex="-1"
                          loading="lazy"
                        ></iframe>
                      {/if}
                    </div>
                  </div>
                </button>
                <div class="fleet-card-body">
                  <div class="fleet-title-row">
                    <span class="fleet-name-wrap">
                      {#if f.id !== 'default'}
                        <span class="dot-sm" class:on={isOnline}></span>
                      {/if}
                      <strong class="fleet-name-text" title={f.name}>{f.name}</strong>
                      {#if f.id !== 'default'}
                        <button
                          type="button"
                          class="inline-rename-ico"
                          title={`Rename ${f.name}`}
                          aria-label={`Rename ${f.name}`}
                          onclick={() => openFrameRename(f.id)}
                        >
                          ✎
                        </button>
                      {/if}
                    </span>
                    <span class="fleet-badges">
                      <span class="fms-badge" class:kiosk={f.native_app} class:eink={f.device_type === 'eink'}>{frameKindLabel(f)}</span>
                      {#if f.id === data.frame_id && f.id !== 'default'}
                        <span class="this-tag">this</span>
                      {/if}
                    </span>
                  </div>
                  <div class="fleet-card-meta">
                    {#if f.current}
                      <span class="st-sub">Now: <strong>{frameNowLabel(f)}</strong></span>
                    {:else}
                      <span class="st-sub">{frameSummary(f)}</span>
                    {/if}
                    {#if f.sync_from}
                      <span class="sync-pill">Linked to {data.frames.find((x) => x.id === f.sync_from)?.name ?? f.sync_from}</span>
                    {:else if followers.length > 0}
                      <span class="sync-pill">Mirrored by {followers.map((x) => x.name).join(', ')}</span>
                    {/if}
                  </div>
                  <div class="fleet-card-actions">
                    <div class="ctrl-group">
                      {#if f.id !== 'default' && f.device_type !== 'eink'}
                        <button class="action-btn sm-btn" onclick={() => sendCardCmd(f.id, f.name, 'wake')}>Wake</button>
                        <button class="action-btn sm-btn" onclick={() => sendCardCmd(f.id, f.name, 'night')}>Night</button>
                      {/if}
                      <button class="action-btn sm-btn" onclick={() => cloneFrame(f)}>Clone</button>
                    </div>
                    <button class="action-btn primary sm-btn" onclick={() => selectFrame(f.id)}>{f.id === 'default' ? 'Edit Preset →' : 'Configure →'}</button>
                  </div>
                </div>
              </div>
            {/each}
          </div>
        </div>
      {:else}
        <!-- Frame Detail Page (/yard/frames/<id>) + Sticky Live Preview -->
        {@const linkedSource = editingFrame.sync_from ? data.frames.find((x) => x.id === editingFrame.sync_from) : null}
        {@const linkedFollowers = data.frames.filter((x) => x.sync_from === editingFrame.id)}
        <div class="frames-layout">
          <div class="frames-main">
            <div class="card">
              <div class="detail-top-bar">
                <div class="detail-left">
                  <button type="button" class="action-btn sm-btn desktop-fleet-back" onclick={backToFleet}>← All Frames</button>
                  {#if detailDrawer === 'rename'}
                    <div class="inline-name-edit">
                      <span class="dot-sm" class:on={editingFrame.online}></span>
                      <input
                        use:focusAndSelect
                        class="inline-name-input"
                        type="text"
                        bind:value={renameInput}
                        aria-label="Frame display name"
                        onkeydown={(e) => {
                          if (e.key === 'Enter') void saveFrameName();
                          else if (e.key === 'Escape') {
                            renameInput = editingFrame.name;
                            detailDrawer = '';
                          }
                        }}
                      />
                      <button
                        type="button"
                        class="action-btn sm-btn primary"
                        disabled={!renameInput.trim()}
                        onclick={saveFrameName}
                      >
                        Save
                      </button>
                      <button
                        type="button"
                        class="action-btn sm-btn"
                        onclick={() => {
                          renameInput = editingFrame.name;
                          detailDrawer = '';
                        }}
                      >
                        Cancel
                      </button>
                    </div>
                  {:else}
                    <div class="detail-ident">
                      {#if editingFrame.id !== 'default'}
                        <span class="dot-sm" class:on={editingFrame.online}></span>
                        <button
                          type="button"
                          class="title-rename-btn"
                          title="Click to rename frame"
                          onclick={() => {
                            renameInput = editingFrame.name;
                            detailDrawer = 'rename';
                          }}
                        >
                          <strong>{editingFrame.name}</strong>
                          <span class="edit-pen" aria-hidden="true">✎</span>
                        </button>
                      {:else}
                        <strong>{editingFrame.name}</strong>
                      {/if}
                      <span class="fms-badge" class:kiosk={editingFrame.native_app} class:eink={editingFrame.device_type === 'eink'}>{frameKindLabel(editingFrame)}</span>
                      {#if renameSaved}
                        <span class="saved-tag">Saved ✓</span>
                      {/if}
                    </div>
                  {/if}
                </div>
                <div class="ctrl-group">
                  {#if editingFrame.device_type !== 'eink' && editingFrame.id !== 'default'}
                    <button class="action-btn sm-btn" onclick={() => remoteCmd('wake')}>Wake</button>
                    <button class="action-btn sm-btn" onclick={() => remoteCmd('night')}>Night</button>
                    <button class="action-btn sm-btn" onclick={() => remoteCmd('reload')}>Reload</button>
                  {/if}
                  {#if editingFrame.id !== 'default'}
                    <button
                      class="action-btn sm-btn"
                      class:primary={detailDrawer === 'rename'}
                      onclick={() => {
                        renameInput = editingFrame.name;
                        detailDrawer = detailDrawer === 'rename' ? '' : 'rename';
                      }}
                    >
                      ✎ Rename
                    </button>
                    <button
                      class="action-btn sm-btn"
                      class:primary={detailDrawer === 'pair'}
                      onclick={() => {
                        detailDrawer = detailDrawer === 'pair' ? '' : 'pair';
                        qrOpen = detailDrawer === 'pair' && editingFrame.device_type !== 'eink';
                      }}
                    >
                      {editingFrame.device_type === 'eink' ? 'Setup & URL' : 'Pair / QR'}
                    </button>
                  {/if}
                  <button class="action-btn sm-btn" onclick={() => cloneFrame(editingFrame)}>Clone</button>
                </div>
              </div>

              {#if cmdError || cmdNote}
                <div class="status-msg" class:err={Boolean(cmdError)} style="margin-top:10px">{cmdError || cmdNote}</div>
              {/if}

              {#if detailDrawer === 'pair'}
                <div class="url-strip" style="margin-top:12px">
                  <span class="url-lbl">{editingFrame.device_type === 'eink' ? 'Pull URL:' : 'Pair:'}</span>
                  <input
                    bind:this={urlInputEl}
                    class="url-input"
                    type="text"
                    readonly
                    value={shareUrl(editingFrame.id)}
                    aria-label="Frame URL"
                    onclick={(e) => (e.currentTarget as HTMLInputElement).select()}
                  />
                  <button class="action-btn copy-btn primary" onclick={copyShareUrl}>
                    {copiedUrl ? 'Copied ✓' : 'Copy'}
                  </button>
                </div>
                {#if editingFrame.device_type === 'eink'}
                  <div class="eink-guide">
                    <div class="seg" style="margin-bottom:8px">
                      <button type="button" class:active={einkSetupTab === 'url'} onclick={() => (einkSetupTab = 'url')}>Any Panel / Direct URL</button>
                      <button type="button" class:active={einkSetupTab === 'trmnl'} onclick={() => (einkSetupTab = 'trmnl')}>TRMNL BYOS</button>
                      <button type="button" class:active={einkSetupTab === 'pi'} onclick={() => (einkSetupTab = 'pi')}>Raspberry Pi / Inky</button>
                      <button type="button" class:active={einkSetupTab === 'esphome'} onclick={() => (einkSetupTab = 'esphome')}>ESPHome</button>
                    </div>
                    {#if einkSetupTab === 'url'}
                      <p class="st-sub" style="margin:0 0 6px">
                        Fetch the Pull URL above on any schedule from a Kindle, Kobo, Boox, Home Assistant Picture Entity, or custom script (supports HTTP <code>ETag</code> / <code>304 Not Modified</code> so battery panels only redraw when the slide changes):
                      </p>
                      <pre class="eink-code"><code>curl -fsSL -o perchframe.{editingFrame.eink_format === 'bmp' ? 'bmp' : 'png'} "{shareUrl(editingFrame.id)}"</code></pre>
                    {:else if einkSetupTab === 'trmnl'}
                      <p class="st-sub" style="margin:0">
                        In TRMNL Wi-Fi setup → <strong>Advanced → Custom Server URI</strong>, enter <code>{originUrl}</code> (no trailing slash). Your TRMNL auto-registers via <code>/api/setup</code> and polls <code>/api/display</code>.
                      </p>
                    {:else if einkSetupTab === 'pi'}
                      <p class="st-sub" style="margin:0 0 6px">1-Click Raspberry Pi + Pimoroni Inky installer (ETag caching + {einkRefreshLabel(editingFrame.eink_refresh_sec)} cron):</p>
                      <pre class="eink-code"><code>curl -fsSL "{originUrl}/api/frames/{editingFrame.id}/setup.sh" | sudo bash</code></pre>
                    {:else}
                      <pre class="eink-code"><code>online_image:
  - url: "{shareUrl(editingFrame.id)}"
    id: perchframe_img
    format: {editingFrame.eink_format === 'bmp' ? 'BMP' : 'PNG'}
    type: {editingFrame.eink_dither === '1bit' ? 'BINARY' : 'RGB565'}
    update_interval: {einkEspHomeInterval(editingFrame.eink_refresh_sec)}</code></pre>
                    {/if}
                  </div>
                {:else}
                  <div class="qr-pair top-qr">
                    {#if qrDataUrl}
                      <img class="qr-img" src={qrDataUrl} alt={`QR code for ${editingFrame.name}`} />
                    {/if}
                    <div class="qr-meta">
                      <div class="st-title">Scan to open {editingFrame.name}</div>
                      <div class="st-sub">Point a tablet or phone camera at this code to pair it instantly — or <a class="link-btn" style="text-decoration:none" href={localFlasherUrl} target="_blank" rel="noopener noreferrer">⚡ Flash an Android Frame in Browser ↗</a>.</div>
                    </div>
                  </div>
                {/if}
              {/if}

              {#if editingFrame.device_type !== 'eink'}
              <div class="sync-row">
                <div>
                  <div class="st-title">{editingFrame.id === 'default' ? 'House Style Template' : 'Room Display Profile'}</div>
                  <div class="st-sub">
                    {#if linkedSource}
                      Mirroring <strong>{linkedSource.name}</strong> — Reel &amp; Bird Artwork follow {linkedSource.name} while Theme, UI Scale, Timezone, Night Schedule &amp; Kiosk stay independent.
                    {:else if linkedFollowers.length > 0}
                      Changes to Reel &amp; Bird Artwork here also update <strong>{linkedFollowers.map((x) => x.name).join(', ')}</strong>.
                    {:else if editingFrame.id === 'default'}
                      Shared starting style for browsers without a <code>?frame=</code> parameter and newly added displays.
                    {:else}
                      Independent room profile — customize Reel, Artwork, Theme, and Night Schedule strictly for {editingFrame.name}.
                    {/if}
                  </div>
                </div>
                <div class="ctrl-group">
                  {#if linkedSource}
                    <button type="button" class="action-btn sm-btn" onclick={() => linkFrameTo('')}>
                      Make Independent
                    </button>
                    <button type="button" class="action-btn primary sm-btn" onclick={() => selectFrame(linkedSource.id)}>
                      Edit {linkedSource.name} →
                    </button>
                  {:else if editingFrame.id !== 'default' && data.frames.filter((x) => x.id !== editingFrame.id && x.id !== 'default' && !x.sync_from && x.device_type !== 'eink').length > 0}
                    <select
                      class="hour-sel"
                      aria-label="Mirror another room frame"
                      value={editingFrame.sync_from ?? ''}
                      onchange={(e) => linkFrameTo((e.currentTarget as HTMLSelectElement).value)}
                    >
                      <option value="">Independent room</option>
                      {#each data.frames.filter((x) => x.id !== editingFrame.id && x.id !== 'default' && !x.sync_from && x.device_type !== 'eink') as src (src.id)}
                        <option value={src.id}>Mirror {src.name}</option>
                      {/each}
                    </select>
                  {/if}
                </div>
              </div>
              {/if}
            </div>

    {#if editingFrame.device_type === 'eink'}
    <div class="card">
      <button
        type="button"
        class="adv-toggle"
        aria-expanded={einkHardwareOpen}
        onclick={() => (einkHardwareOpen = !einkHardwareOpen)}
      >
        <span>E-Ink Hardware · {frameSummary(editingFrame)}</span>
        <span>{einkHardwareOpen ? '▾' : 'Change ▸'}</span>
      </button>

      {#if einkHardwareOpen}
      <div class="settings" style="margin-top:12px">
        <div class="setting-row">
          <div>
            <div class="st-title">Hardware Preset</div>
            <div class="st-sub">Loads recommended resolution, color mode, and pull setup for your panel</div>
          </div>
          <div class="ctrl-group">
            <select
              class="hour-sel"
              aria-label="E-Ink hardware preset"
              value={activeEInkPreset}
              onchange={(e) => {
                const val = (e.currentTarget as HTMLSelectElement).value as Exclude<EInkPresetId, ''>;
                if (val === 'custom') {
                  patchFrame({ eink_preset: 'custom' });
                  return;
                }
                const p = EINK_PRESETS.find((x) => x.id === val);
                if (p) {
                  einkSetupTab = p.setupTab;
                  patchFrame({
                    eink_preset: p.id,
                    eink_width: p.width,
                    eink_height: p.height,
                    eink_dither: p.dither,
                    eink_format: p.format,
                    eink_refresh_sec:
                      p.id === 'trmnl'
                        ? editingFrame.eink_refresh_sec && editingFrame.eink_refresh_sec > 0
                          ? editingFrame.eink_refresh_sec
                          : 900
                        : -1,
                    theme: p.theme
                  });
                }
              }}
            >
              <option value="custom">Custom Resolution / Any Panel ({editingFrame.eink_width || 800}×{editingFrame.eink_height || 480})</option>
              {#each EINK_PRESETS as p}
                <option value={p.id}>{p.label}</option>
              {/each}
            </select>
          </div>
        </div>
        <div class="setting-row">
          <div>
            <div class="st-title">Resolution (px)</div>
            <div class="st-sub">Match your panel's native pixel dimensions (200–1600)</div>
          </div>
          <div class="ctrl-group">
            <input
              type="number"
              class="hour-sel"
              style="width:86px"
              min="200"
              max="1600"
              aria-label="E-Ink width"
              value={editingFrame.eink_width || 800}
              onchange={(e) => {
                const nextW = Math.max(200, Math.min(1600, Number((e.currentTarget as HTMLInputElement).value) || 800));
                const nextH = editingFrame.eink_height || 480;
                const nextD = editingFrame.eink_dither || '';
                const nextF = editingFrame.eink_format || 'png';
                patchFrame({
                  eink_width: nextW,
                  eink_preset: presetForHardware(activeEInkPreset, nextW, nextH, nextD, nextF)
                });
              }}
            />
            <span class="st-sub">×</span>
            <input
              type="number"
              class="hour-sel"
              style="width:86px"
              min="200"
              max="1600"
              aria-label="E-Ink height"
              value={editingFrame.eink_height || 480}
              onchange={(e) => {
                const nextW = editingFrame.eink_width || 800;
                const nextH = Math.max(200, Math.min(1600, Number((e.currentTarget as HTMLInputElement).value) || 480));
                const nextD = editingFrame.eink_dither || '';
                const nextF = editingFrame.eink_format || 'png';
                patchFrame({
                  eink_height: nextH,
                  eink_preset: presetForHardware(activeEInkPreset, nextW, nextH, nextD, nextF)
                });
              }}
            />
          </div>
        </div>
        <div class="setting-row">
          <div>
            <div class="st-title">Color &amp; Dithering</div>
            <div class="st-sub">Use Full Color for Pimoroni Spectra 6 Python driver, or 1-bit / 7-Color for raw panels</div>
          </div>
          <div class="seg">
            <button
              type="button"
              class:active={editingFrame.eink_dither === '1bit'}
              onclick={() =>
                patchFrame({
                  eink_dither: '1bit',
                  eink_preset: presetForHardware(
                    activeEInkPreset,
                    editingFrame.eink_width || 800,
                    editingFrame.eink_height || 480,
                    '1bit',
                    editingFrame.eink_format || 'png'
                  )
                })}
            >
              1-bit B&amp;W
            </button>
            <button
              type="button"
              class:active={editingFrame.eink_dither === '7color'}
              onclick={() =>
                patchFrame({
                  eink_dither: '7color',
                  eink_preset: presetForHardware(
                    activeEInkPreset,
                    editingFrame.eink_width || 800,
                    editingFrame.eink_height || 480,
                    '7color',
                    editingFrame.eink_format || 'png'
                  )
                })}
            >
              7-Color
            </button>
            <button
              type="button"
              class:active={!editingFrame.eink_dither}
              onclick={() =>
                patchFrame({
                  eink_dither: '',
                  eink_preset: presetForHardware(
                    activeEInkPreset,
                    editingFrame.eink_width || 800,
                    editingFrame.eink_height || 480,
                    '',
                    editingFrame.eink_format || 'png'
                  )
                })}
            >
              Full Color
            </button>
          </div>
        </div>
        <div class="setting-row">
          <div>
            <div class="st-title">Image Format</div>
            <div class="st-sub">PNG for TRMNL / Inky / Pi; uncompressed BMP for lightweight ESP32 firmware</div>
          </div>
          <div class="seg">
            <button
              type="button"
              class:active={(editingFrame.eink_format || 'png') === 'png'}
              onclick={() =>
                patchFrame({
                  eink_format: 'png',
                  eink_preset: presetForHardware(
                    activeEInkPreset,
                    editingFrame.eink_width || 800,
                    editingFrame.eink_height || 480,
                    editingFrame.eink_dither || '',
                    'png'
                  )
                })}
            >
              PNG
            </button>
            <button
              type="button"
              class:active={editingFrame.eink_format === 'bmp'}
              onclick={() =>
                patchFrame({
                  eink_format: 'bmp',
                  eink_preset: presetForHardware(
                    activeEInkPreset,
                    editingFrame.eink_width || 800,
                    editingFrame.eink_height || 480,
                    editingFrame.eink_dither || '',
                    'bmp'
                  )
                })}
            >
              BMP
            </button>
          </div>
        </div>
        {#if activeEInkPreset === 'trmnl'}
        <div class="setting-row">
          <div>
            <div class="st-title">TRMNL Sleep Interval</div>
            <div class="st-sub">PerchFrame updates fresh on every pull (3s retry buffer). TRMNL has no on-device timer, so this tells its firmware how long to sleep between pulls (slows to 1h overnight).</div>
          </div>
          <div class="seg">
            <button type="button" class:active={(!editingFrame.eink_refresh_sec || editingFrame.eink_refresh_sec <= 0 || editingFrame.eink_refresh_sec === 900)} onclick={() => patchFrame({ eink_refresh_sec: 900 })}>15m</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 1800} onclick={() => patchFrame({ eink_refresh_sec: 1800 })}>30m</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 3600} onclick={() => patchFrame({ eink_refresh_sec: 3600 })}>1h</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 7200} onclick={() => patchFrame({ eink_refresh_sec: 7200 })}>2h</button>
          </div>
        </div>
        {:else if activeEInkPreset.startsWith('inky')}
        <div class="setting-row">
          <div>
            <div class="st-title">Pull Schedule</div>
            <div class="st-sub">
              {#if !editingFrame.eink_refresh_sec || editingFrame.eink_refresh_sec <= 0}
                PerchFrame renders fresh &amp; advances slides on every pull (3s duplicate-pull buffer) — your Raspberry Pi's own script or crontab controls when it fetches.
              {:else}
                PerchFrame renders fresh on every pull (3s retry buffer) — sets the {einkRefreshLabel(editingFrame.eink_refresh_sec)} cron schedule in the 1-click Raspberry Pi <code>setup.sh</code> installer.
              {/if}
            </div>
          </div>
          <div class="seg">
            <button type="button" class:active={!editingFrame.eink_refresh_sec || editingFrame.eink_refresh_sec <= 0} onclick={() => patchFrame({ eink_refresh_sec: -1 })}>Every Pull (Own Timer)</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 900} onclick={() => patchFrame({ eink_refresh_sec: 900 })}>15m cron</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 1800} onclick={() => patchFrame({ eink_refresh_sec: 1800 })}>30m cron</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 3600} onclick={() => patchFrame({ eink_refresh_sec: 3600 })}>1h cron</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 7200} onclick={() => patchFrame({ eink_refresh_sec: 7200 })}>2h cron</button>
          </div>
        </div>
        {:else}
        <div class="setting-row">
          <div>
            <div class="st-title">Pull Schedule</div>
            <div class="st-sub">
              {#if !editingFrame.eink_refresh_sec || editingFrame.eink_refresh_sec <= 0}
                PerchFrame renders fresh &amp; advances slides on every pull (3s duplicate-pull buffer) — your device's own timer (ESPHome <code>update_interval</code> or cron) controls when it fetches.
              {:else}
                PerchFrame renders fresh on every pull (3s retry buffer) — pre-fills <code>update_interval: {einkEspHomeInterval(editingFrame.eink_refresh_sec)}</code> in the ESPHome snippet.
              {/if}
            </div>
          </div>
          <div class="seg">
            <button type="button" class:active={!editingFrame.eink_refresh_sec || editingFrame.eink_refresh_sec <= 0} onclick={() => patchFrame({ eink_refresh_sec: -1 })}>Every Pull (Own Timer)</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 900} onclick={() => patchFrame({ eink_refresh_sec: 900 })}>15m</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 1800} onclick={() => patchFrame({ eink_refresh_sec: 1800 })}>30m</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 3600} onclick={() => patchFrame({ eink_refresh_sec: 3600 })}>1h</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 7200} onclick={() => patchFrame({ eink_refresh_sec: 7200 })}>2h</button>
          </div>
        </div>
        {/if}
      </div>
      {/if}
    </div>
    {/if}

    {#if !linkedSource}
    <FrameBuilder
      open={frameBuilderOpen}
      initialSlideIdx={frameBuilderSlideIdx}
      frame={editingFrame}
      state={data}
      onSaveLayout={(nextLayout: FrameLayout | null) => patchFrame({ layout: nextLayout })}
      onSlideChange={(idx: number) => {
        frameBuilderSlideIdx = idx;
        onStudioChange?.(true, idx, false);
      }}
      onDirtyChange={onStudioDirtyChange}
      onClose={closeStudio}
      {onReload}
    />
    {/if}

    <div class="card">
      <div class="panel-hdr">
        <h2>Appearance</h2>
        <span>{editingFrame.name}</span>
      </div>

      <div class="settings">
        {#if !linkedSource}
        {@const hasCustomReel = Boolean(editingFrame.layout && ((editingFrame.layout.slides?.length ?? 0) > 0 || editingFrame.layout.tiles.length > 0))}
        {@const reelSlides = editingFrame.layout?.slides?.length ? editingFrame.layout.slides : (editingFrame.layout?.tiles?.length ? [{ id: 's1', kind: 'custom' as const, name: 'Slide 1', duration_sec: 30, framed_mat: editingFrame.layout.framed_mat, overlay: editingFrame.layout.overlay, tiles: editingFrame.layout.tiles }] : [])}
        {@const activeReelCount = reelSlides.filter((sl) => !sl.disabled).length}
        {@const einkActiveCount = reelSlides.filter((sl) => (!sl.kind || sl.kind === 'custom') && !sl.disabled && sl.tiles.length > 0).length}
        {@const einkSkippedCount = reelSlides.filter((sl) => Boolean(sl.kind && sl.kind !== 'custom')).length}
        <div class="setting-row col-row">
          <div class="row-top">
            <div>
              <div class="st-title">Frame Reel &amp; Views</div>
              <div class="st-sub">
                {#if hasCustomReel}
                  {#if editingFrame.device_type === 'eink'}
                    {einkActiveCount} E-Ink {einkActiveCount === 1 ? 'slide' : 'slides'} · rotates on each wakeup{einkSkippedCount > 0 ? ` · ${einkSkippedCount} not on E-Ink` : ''}
                  {:else}
                    {activeReelCount} active {activeReelCount === 1 ? 'slide' : 'slides'}{activeReelCount < reelSlides.length ? ` (${reelSlides.length} total)` : ''}
                    {#if activeReelCount > 1}
                      {@const repeatingSlides = activeReelCount >= 3 ? reelSlides.filter((s) => !s.disabled && effectiveSlideRepeatEvery(s, editingFrame.layout) > 0) : []}
                      · {editingFrame.layout?.order === 'random' ? 'plays in random order' : 'plays in sequence'}
                      {#if repeatingSlides.length === 1}
                        {@const sp = repeatingSlides[0]}
                        {@const spIdx = reelSlides.findIndex((s) => s.id === sp.id)}
                        {@const spEv = effectiveSlideRepeatEvery(sp, editingFrame.layout)}
                        · #{spIdx + 1} {sp.name || `Slide ${spIdx + 1}`} repeats {spEv === 1 ? 'after every slide' : `every ${spEv} slides`}
                      {:else if repeatingSlides.length > 1}
                        · {repeatingSlides.length} slides set to repeat
                      {/if}
                    {:else}
                      · pinned to 1 custom slide
                    {/if}
                  {/if}
                {:else if editingFrame.device_type === 'eink'}
                  Classic E-Ink layout — open Studio to customize widgets &amp; multi-slide reels
                {:else if vMode === 'single'}
                  Classic mode · stays on one view until you tap the dock
                {:else}
                  Classic mode · cycles views every {editingFrame.view_cycle_min || 3}m · open Studio for custom reels
                {/if}
              </div>
            </div>
            <div class="ctrl-group">
              {#if hasCustomReel && editingFrame.device_type !== 'eink' && activeReelCount > 1}
                <div class="seg">
                  <button
                    class:active={(editingFrame.layout?.order ?? 'sequence') !== 'random'}
                    onclick={() => editingFrame.layout && patchFrame({ layout: { ...editingFrame.layout, order: 'sequence' } })}
                  >
                    In Order
                  </button>
                  <button
                    class:active={editingFrame.layout?.order === 'random'}
                    onclick={() => editingFrame.layout && patchFrame({ layout: { ...editingFrame.layout, order: 'random' } })}
                  >
                    Random
                  </button>
                </div>
              {/if}
              <button
                type="button"
                class="action-btn primary"
                onclick={() => openStudio(0)}
              >
                Open Studio
              </button>
            </div>
          </div>

          {#if hasCustomReel}
            <div class="view-panel">
              <div class="view-chips">
                {#each reelSlides as sl, idx (`${sl.id}-${idx}`)}
                  {@const isLiveOnly = editingFrame.device_type === 'eink' && Boolean(sl.kind && sl.kind !== 'custom')}
                  {@const repEv = !isLiveOnly && !sl.disabled && (editingFrame.device_type === 'eink' ? einkActiveCount >= 3 : activeReelCount >= 3) ? effectiveSlideRepeatEvery(sl, editingFrame.layout) : 0}
                  <button
                    type="button"
                    class="prop-chip reel-slide-chip"
                    class:active={!sl.disabled && !isLiveOnly}
                    class:live-only={isLiveOnly}
                    title={isLiveOnly ? 'Interactive views (Shadowbox, Journal, Species) are for web/tablet screens and are skipped on static E-Ink images' : `Edit Slide #${idx + 1} in Studio`}
                    onclick={() => openStudio(idx)}
                  >
                    {#if isLiveOnly}
                      — #{idx + 1} {sl.name || `Slide ${idx + 1}`} (not on E-Ink)
                    {:else}
                      {sl.disabled ? '○' : '●'} #{idx + 1} {sl.name || `Slide ${idx + 1}`}{!sl.disabled && editingFrame.device_type !== 'eink' ? ` · ${formatHoldSec(sl.duration_sec && sl.duration_sec > 0 ? sl.duration_sec : (editingFrame.rotate_sec || 30))}` : ''}{repEv > 0 ? ` · ${formatRepeatBadge(repEv)}` : ''}
                    {/if}
                  </button>
                {/each}
              </div>
              {#if editingFrame.device_type !== 'eink'}
                <div class="reel-hold-bar">
                  <span class="sub-opt-lbl">Default Slide Hold:</span>
                  <div class="seg seg-sm">
                    <button class:active={editingFrame.rotate_sec === 15} onclick={() => patchFrame({ rotate_sec: 15 })}>15s</button>
                    <button class:active={editingFrame.rotate_sec === 30} onclick={() => patchFrame({ rotate_sec: 30 })}>30s</button>
                    <button class:active={editingFrame.rotate_sec === 60} onclick={() => patchFrame({ rotate_sec: 60 })}>60s</button>
                    <button class:active={editingFrame.rotate_sec === 300} onclick={() => patchFrame({ rotate_sec: 300 })}>5m</button>
                  </div>
                </div>
              {/if}
            </div>
          {:else if editingFrame.device_type !== 'eink'}
            <div class="view-panel">
              <div class="view-chips">
                {#if vMode === 'single'}
                  {#each DISPLAY_VIEWS as dv}
                    <button
                      type="button"
                      class="prop-chip"
                      class:active={editingFrame.default_view === dv.id}
                      aria-pressed={editingFrame.default_view === dv.id}
                      onclick={() => {
                        previewView = dv.id;
                        void patchFrame({ default_view: dv.id });
                      }}
                    >
                      {editingFrame.default_view === dv.id ? '● ' : ''}{dv.label}
                    </button>
                  {/each}
                {:else}
                  {#each DISPLAY_VIEWS as dv}
                    {@const on = cViews.includes(dv.id)}
                    <button
                      type="button"
                      class="prop-chip"
                      class:active={on}
                      aria-pressed={on}
                      disabled={on && cViews.length <= 1}
                      onclick={() => toggleCycleView(dv.id)}
                    >
                      {on ? '✓ ' : ''}{dv.label}
                    </button>
                  {/each}
                {/if}
              </div>

              <div class="art-sub-opts">
                <div class="seg seg-sm">
                  <button class:active={vMode === 'single'} onclick={() => setViewMode('single')}>Single</button>
                  <button class:active={vMode === 'cycle'} onclick={() => setViewMode('cycle')}>Auto-Cycle</button>
                  <button class:active={vMode === 'random'} onclick={() => setViewMode('random')}>Random</button>
                </div>
                {#if vMode !== 'single'}
                  <select
                    class="hour-sel"
                    aria-label="View cycle interval"
                    value={editingFrame.view_cycle_min || 3}
                    onchange={(e) => patchFrame({ view_cycle_min: Number((e.currentTarget as HTMLSelectElement).value) })}
                  >
                    {#each VIEW_CYCLE_MINS as m}
                      <option value={m}>Every {m}m</option>
                    {/each}
                  </select>
                {/if}
              </div>
              {#if (curDimKind === 'sun' || curWakeKind === 'sun') && !hasAnyNightBounds}
                <div>
                  <button type="button" class="link-btn" onclick={() => (nightBoundsOpen = !nightBoundsOpen)}>
                    {nightBoundsOpen ? 'Hide time limits' : '+ Add earliest / latest time limits'}
                  </button>
                </div>
              {/if}
            </div>
          {/if}
        </div>
        {/if}

        <div class="setting-row col-row">
          <div>
            <div class="st-title">Theme</div>
            <div class="st-sub">
              {#if editingFrame.device_type === 'eink' && editingFrame.eink_dither === '1bit'}
                Speckle-free monochrome paper or inverted ink tailored for 1-bit B&amp;W E-Ink
              {:else if editingFrame.device_type === 'eink' && editingFrame.eink_dither === '7color'}
                Clean white or black surfaces with exact 7-color ACeP hardware pigment accents
              {:else}
                Choose a color palette for this display
              {/if}
            </div>
          </div>
          {#if editingFrame.device_type === 'eink' && editingFrame.eink_dither === '1bit'}
            {@const isPaperMono = isLightThemeMode(editingFrame.theme)}
            <div class="frame-theme-grid mono-theme-grid">
              <button
                type="button"
                class="theme-opt theme-opt-sm"
                class:active={isPaperMono}
                onclick={() => setTheme('paper')}
              >
                <span class="swatch-dots" aria-hidden="true">
                  <i style="background:#ffffff;border:1px solid #999"></i>
                  <i style="background:#111111"></i>
                </span>
                <span class="theme-opt-name">Paper White (Black Ink)</span>
                {#if isPaperMono}
                  <span class="theme-check">✓</span>
                {/if}
              </button>
              <button
                type="button"
                class="theme-opt theme-opt-sm"
                class:active={!isPaperMono}
                onclick={() => setTheme('dark')}
              >
                <span class="swatch-dots" aria-hidden="true">
                  <i style="background:#0a0a0a;border:1px solid #555"></i>
                  <i style="background:#f5f5f5"></i>
                </span>
                <span class="theme-opt-name">Ink Black (Inverted)</span>
                {#if !isPaperMono}
                  <span class="theme-check">✓</span>
                {/if}
              </button>
            </div>
          {:else if editingFrame.device_type === 'eink' && editingFrame.eink_dither === '7color'}
            {@const acepThemes = [
              { id: 'paper' as ThemeMode, label: 'Paper · Crimson', bg: '#ffffff', acc: '#ef4444' },
              { id: 'sage' as ThemeMode, label: 'Paper · Emerald', bg: '#ffffff', acc: '#22c55e' },
              { id: 'light' as ThemeMode, label: 'Paper · Cobalt', bg: '#ffffff', acc: '#3b82f6' },
              { id: 'dark' as ThemeMode, label: 'Ink · Emerald', bg: '#0b0b0b', acc: '#22c55e' },
              { id: 'slate' as ThemeMode, label: 'Ink · Cobalt', bg: '#0b0b0b', acc: '#3b82f6' },
              { id: 'dusk' as ThemeMode, label: 'Ink · Amber', bg: '#0b0b0b', acc: '#f97316' }
            ]}
            <div class="frame-theme-grid">
              {#each acepThemes as t (t.id)}
                <button
                  type="button"
                  class="theme-opt theme-opt-sm"
                  class:active={editingFrame.theme === t.id}
                  onclick={() => setTheme(t.id)}
                >
                  <span class="swatch-dots" aria-hidden="true">
                    <i style:background={t.bg}></i>
                    <i style:background={t.acc}></i>
                  </span>
                  <span class="theme-opt-name">{t.label}</span>
                  {#if editingFrame.theme === t.id}
                    <span class="theme-check">✓</span>
                  {/if}
                </button>
              {/each}
            </div>
          {:else}
            <div class="frame-theme-grid">
              {#each FRAME_THEMES as t (t.id)}
                <button
                  type="button"
                  class="theme-opt theme-opt-sm"
                  class:active={editingFrame.theme === t.id}
                  onclick={() => setTheme(t.id)}
                >
                  <span class="swatch-dots" aria-hidden="true">
                    <i style:background={t.swatches[0]}></i>
                    <i style:background={t.swatches[2]}></i>
                  </span>
                  <span class="theme-opt-name">{t.label}</span>
                  {#if editingFrame.theme === t.id}
                    <span class="theme-check">✓</span>
                  {/if}
                </button>
              {/each}
            </div>
          {/if}
        </div>

        {#if editingFrame.device_type !== 'eink'}
        <div class="setting-row">
          <div>
            <div class="st-title">UI Scale</div>
            <div class="st-sub">Make text and touch targets larger for frames or wall TVs</div>
          </div>
          <div class="seg">
            <button class:active={(editingFrame.ui_scale ?? 100) === 85} onclick={() => patchFrame({ ui_scale: 85 })}>85%</button>
            <button class:active={(editingFrame.ui_scale ?? 100) === 100} onclick={() => patchFrame({ ui_scale: 100 })}>100%</button>
            <button class:active={(editingFrame.ui_scale ?? 100) === 115} onclick={() => patchFrame({ ui_scale: 115 })}>115%</button>
            <button class:active={(editingFrame.ui_scale ?? 100) === 130} onclick={() => patchFrame({ ui_scale: 130 })}>130%</button>
          </div>
        </div>
        {/if}

        {#if !linkedSource}
        <div class="setting-row col-row">
          <div class="row-top">
            <div>
              <div class="st-title">
                Bird Artwork
                <a
                  class="inline-ext-link"
                  href={artworkUrl(editingFrame.theme || 'dark')}
                  target="_blank"
                  rel="noopener noreferrer"
                >
                  See examples ↗
                </a>
              </div>
              <div class="st-sub">
                {#if isInheritedArt}
                  Following Default Frame ({defaultEnabledPacks.filter((st) => editingFrame.device_type !== 'eink' || st !== 'classic').map((s) => shortStyleLabel(s)).join(', ')} · {defaultFrameObj.media_mode === 'random' ? 'Random' : defaultFrameObj.media_mode === 'rotate' ? `Every ${defaultFrameObj.media_rotate_hours || 4}h` : 'Ordered'})
                {:else if editingFrame.media_mode === 'rotate'}
                  {@const actStyle = editingFrame.active_media_style ?? (editingFrame.id === data.frame_id ? data.active_media_style : undefined)}
                  {@const rotMin = editingFrame.media_rotate_in_min ?? (editingFrame.id === data.frame_id ? data.media_rotate_in_min : undefined)}
                  {#if actStyle}
                    Now showing {styleLabel(actStyle)}{rotMin ? ` · switches in ${formatMins(rotMin)}` : ''} · drag to set fallback order
                  {:else}
                    Rotates enabled packs every {editingFrame.media_rotate_hours || 4}h · drag to set fallback order
                  {/if}
                {:else if editingFrame.media_mode === 'random'}
                  Picks a random enabled pack on every bird switch · drag to set fallback order
                {:else}
                  Drag to set your preferred style — missing birds fall back to the next one
                {/if}
              </div>
            </div>
            <div class="ctrl-group">
              {#if editingFrame.id !== 'default'}
                <div class="seg seg-sm">
                  <button class:active={isInheritedArt} onclick={() => patchFrame({ inherit_artwork: true })}>Follow Default</button>
                  <button class:active={!isInheritedArt} onclick={() => patchFrame({ inherit_artwork: false })}>Custom</button>
                </div>
                {#if isInheritedArt}
                  <button type="button" class="action-btn sm-btn" onclick={() => selectFrame('default')}>
                    Edit Default Frame →
                  </button>
                {/if}
              {/if}
              <button
                type="button"
                class="action-btn"
                disabled={cacheBusy}
                title="Clear cached bird art and pull the latest upstream releases"
                onclick={handleRefreshArtCache}
              >
                {cacheBusy ? 'Refreshing...' : cacheDone ? 'Refreshed ✓' : 'Refresh Art'}
              </button>
            </div>
          </div>

          {#if !isInheritedArt}
          <div class="art-body-wrap">
            <div class="ctrl-group" style="margin-top:8px">
              <div class="seg">
                <button disabled={isInheritedArt} class:active={dispArtMode !== 'rotate' && dispArtMode !== 'random'} onclick={() => patchFrame({ media_mode: 'priority' })}>Ordered</button>
                <button
                  disabled={isInheritedArt}
                  class:active={dispArtMode === 'rotate'}
                  onclick={() => patchFrame({ media_mode: 'rotate', media_rotate_hours: editingFrame.media_rotate_hours || 4 })}
                >
                  Auto-Rotate
                </button>
                <button
                  disabled={isInheritedArt}
                  class:active={dispArtMode === 'random'}
                  onclick={() => patchFrame({ media_mode: 'random' })}
                >
                  Random
                </button>
              </div>
              {#if dispArtMode === 'rotate'}
                <select
                  class="hour-sel"
                  aria-label="Theme rotation interval"
                  disabled={isInheritedArt}
                  value={dispRotateHrs}
                  onchange={(e) => patchFrame({ media_rotate_hours: Number((e.currentTarget as HTMLSelectElement).value) })}
                >
                  {#each ROTATE_HOURS as hr}
                    <option value={hr}>Every {hr}h</option>
                  {/each}
                </select>
                {#if !isInheritedArt}
                  <button
                    class="action-btn"
                    onclick={() => patchFrame({ media_rotate_offset: (editingFrame.media_rotate_offset ?? 0) + 1 })}
                  >
                    Shuffle
                  </button>
                {/if}
              {/if}
            </div>

            <div class="art-stack" role="list" aria-label="Bird artwork sources">
              {#each dispArtOrder as st (st)}
              {@const enabledList = (isInheritedArt ? defaultEnabledPacks : currentPriority(editingFrame)).filter((x) => editingFrame.device_type !== 'eink' || x !== 'classic')}
              {@const enabled = enabledList.includes(st)}
              {@const enabledIdx = enabledList.indexOf(st)}
              {@const isRotate = dispArtMode === 'rotate'}
              {@const actStyle = editingFrame.active_media_style ?? (editingFrame.id === data.frame_id ? data.active_media_style : undefined)}
              {@const isActiveNow = isRotate && actStyle === st}
              {@const canDrag = enabled && !isInheritedArt}
              <div
                class="art-row"
                class:off={!enabled}
                class:is-primary={(!isRotate && dispArtMode !== 'random' && enabledIdx === 0) || isActiveNow}
                class:dragging={dragIdx === enabledIdx && canDrag}
                class:drag-over={dragOverIdx === enabledIdx && dragIdx !== enabledIdx && canDrag}
                role="listitem"
                draggable={canDrag}
                ondragstart={(e) => {
                  if (!canDrag) return;
                  dragIdx = enabledIdx;
                  e.dataTransfer?.setData('text/plain', String(enabledIdx));
                  if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move';
                }}
                ondragover={(e) => {
                  if (!canDrag) return;
                  e.preventDefault();
                  dragOverIdx = enabledIdx;
                  if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
                }}
                ondragleave={() => {
                  if (dragOverIdx === enabledIdx) dragOverIdx = null;
                }}
                ondrop={(e) => {
                  if (!canDrag) return;
                  e.preventDefault();
                  if (dragIdx !== null) reorderPriority(dragIdx, enabledIdx);
                  dragIdx = null;
                  dragOverIdx = null;
                }}
                ondragend={() => {
                  dragIdx = null;
                  dragOverIdx = null;
                }}
              >
                <div class="art-main">
                  <div class="art-left">
                    {#if canDrag}
                      <span class="prio-grip" aria-hidden="true">
                        <svg viewBox="0 0 10 14" width="10" height="14" fill="currentColor">
                          <circle cx="3" cy="3" r="1.2" /><circle cx="7" cy="3" r="1.2" />
                          <circle cx="3" cy="7" r="1.2" /><circle cx="7" cy="7" r="1.2" />
                          <circle cx="3" cy="11" r="1.2" /><circle cx="7" cy="11" r="1.2" />
                        </svg>
                      </span>
                    {/if}
                    <div class="art-thumb" class:paper={st === 'classic' || st === 'illustrated'} class:cover={st === 'photo'}>
                      <img src={packThumbUrl(st)} alt={styleLabel(st)} loading="lazy" />
                    </div>
                    <div class="art-text">
                      <div class="art-title-line">
                        <span class="art-name">{styleLabel(st)}</span>
                        {#if packAbout(st)}
                          {@const abt = packAbout(st)!}
                          <a
                            class="art-about"
                            href={abt.url}
                            target="_blank"
                            rel="noreferrer"
                            onclick={(e) => e.stopPropagation()}
                          >
                            {abt.label}
                          </a>
                        {/if}
                        {#if !isRotate && dispArtMode !== 'random' && enabled}
                          <span class="art-badge" class:primary={enabledIdx === 0}>
                            {enabledIdx === 0 ? 'Primary' : `Fallback ${enabledIdx}`}
                          </span>
                        {:else if isActiveNow}
                          <span class="art-badge primary">Active Now</span>
                        {/if}
                      </div>
                      <div class="art-desc">{styleDesc(st)} · <span class="pack-hint">{packHint(st)}</span></div>
                    </div>
                  </div>

                  <div class="art-right">
                    {#if canDrag && enabledList.length > 1}
                      <button
                        type="button"
                        class="prio-mv"
                        disabled={enabledIdx === 0}
                        aria-label={`Move ${styleLabel(st)} up`}
                        onclick={() => movePriority(enabledIdx, -1)}
                      >
                        ▲
                      </button>
                      <button
                        type="button"
                        class="prio-mv"
                        disabled={enabledIdx === enabledList.length - 1}
                        aria-label={`Move ${styleLabel(st)} down`}
                        onclick={() => movePriority(enabledIdx, 1)}
                      >
                        ▼
                      </button>
                    {/if}
                    <button
                      type="button"
                      role="switch"
                      aria-checked={enabled}
                      aria-label={`${enabled ? 'Disable' : 'Enable'} ${styleLabel(st)}`}
                      class="switch"
                      class:on={enabled}
                      disabled={isInheritedArt || (enabled && enabledList.length <= 1)}
                      onclick={() => toggleStyle(st, !enabled)}
                    >
                      <span class="switch-knob"></span>
                    </button>
                  </div>
                </div>

                {#if st === 'paperbirb' && enabled}
                  <div class="art-sub-opts">
                    <span class="sub-opt-lbl">Props:</span>
                    <button
                      type="button"
                      class="prop-chip"
                      class:active={hasNaturalProps}
                      aria-pressed={hasNaturalProps}
                      disabled={isInheritedArt}
                      onclick={() => togglePropLayer('natural')}
                    >
                      {hasNaturalProps ? '✓ ' : ''}Natural &amp; Weather
                    </button>
                    <button
                      type="button"
                      class="prop-chip"
                      class:active={hasFunProps}
                      aria-pressed={hasFunProps}
                      disabled={isInheritedArt}
                      onclick={() => togglePropLayer('fun')}
                    >
                      {hasFunProps ? '✓ ' : ''}Fun &amp; Seasonal
                    </button>
                  </div>
                {/if}
              </div>
            {/each}
          </div>
          </div>
          {/if}
        </div>
        {/if}
        {#if editingFrame.device_type === 'eink'}
        <div class="setting-row">
          <div>
            <div class="st-title">Non-Bird Detections</div>
            <div class="st-sub">Coyotes, squirrels &amp; frogs heard by BirdNET-Go</div>
          </div>
          <div class="seg">
            <button class:active={editingFrame.critter_mode === 'hide'} onclick={() => patchFrame({ critter_mode: 'hide' })}>Hide</button>
            <button class:active={(editingFrame.critter_mode ?? 'badge') === 'badge'} onclick={() => patchFrame({ critter_mode: 'badge' })}>Badge</button>
            <button class:active={editingFrame.critter_mode === 'show'} onclick={() => patchFrame({ critter_mode: 'show' })}>Show</button>
          </div>
        </div>
        {/if}
      </div>
    </div>

    {#if editingFrame.device_type !== 'eink'}
    <div class="card">
      <div class="panel-hdr">
        <h2>Kiosk, Audio &amp; Critters</h2>
        <span>{editingFrame.name}</span>
      </div>

      <div class="settings">
        {#if editingFrame.native_app || editingFrame.wallpanel_url}
          <div class="setting-row col-row">
            <div class="row-top">
              <div>
                <div class="st-title">
                  Hardware Backlight &amp; Speaker
                  {#if editingFrame.native_app}
                    <span class="auto-hw-pill">✓ Auto-Linked over Wi-Fi</span>
                  {/if}
                </div>
                <div class="st-sub">
                  {#if editingFrame.native_app}
                    Connected automatically via PerchFrame Android Kiosk — physical brightness, volume, and overnight backlight sleep work over Wi-Fi (no IP needed).
                  {:else}
                    Connected via WallPanel / Fully Kiosk ({editingFrame.wallpanel_url?.replace(/^https?:\/\//i, '')})
                  {/if}
                </div>
              </div>
              <div class="ctrl-group">
                <button class="action-btn sm-btn" onclick={() => runHardware('screen_off')}>Screen Off</button>
                <button class="action-btn sm-btn" onclick={() => runHardware('wake')}>Screen On</button>
              </div>
            </div>

            {#if cmdError || cmdNote}
              <div class="status-msg" class:err={Boolean(cmdError)}>
                <span>{cmdError || cmdNote}</span>
              </div>
            {/if}

            <div class="detail-hw-grid">
              <div class="detail-hw-col">
                <div class="brt-hdr">
                  <span class="st-title" style="font-size:13px">Screen Brightness</span>
                  <span class="st-sub">{Math.round((brightnessVal / 255) * 100)}%</span>
                </div>
                <input
                  class="brt-slider"
                  type="range"
                  min="10"
                  max="255"
                  step="5"
                  value={brightnessVal}
                  aria-label="Screen brightness"
                  oninput={(e) => (brightnessVal = Number((e.currentTarget as HTMLInputElement).value))}
                  onchange={(e) => applyBrightness(Number((e.currentTarget as HTMLInputElement).value))}
                />
                <div class="brt-presets">
                  <button class="action-btn sm-btn" onclick={() => applyBrightness(12)}>Night</button>
                  <button class="action-btn sm-btn" onclick={() => applyBrightness(75)}>Low</button>
                  <button class="action-btn sm-btn" onclick={() => applyBrightness(180)}>Day</button>
                  <button class="action-btn sm-btn" onclick={() => applyBrightness(255)}>Max</button>
                </div>
              </div>
              <div class="detail-hw-col">
                <div class="brt-hdr">
                  <span class="st-title" style="font-size:13px">Speaker Volume</span>
                  <span class="st-sub">{volumeVal}%</span>
                </div>
                <input
                  class="brt-slider"
                  type="range"
                  min="0"
                  max="100"
                  step="5"
                  value={volumeVal}
                  aria-label="Speaker volume"
                  oninput={(e) => (volumeVal = Number((e.currentTarget as HTMLInputElement).value))}
                  onchange={(e) => runHardware('volume', Number((e.currentTarget as HTMLInputElement).value))}
                />
                <div class="brt-presets">
                  <button class="action-btn sm-btn" onclick={() => { volumeVal = 0; void runHardware('volume', 0); }}>Mute</button>
                  <button class="action-btn sm-btn" onclick={() => { volumeVal = 35; void runHardware('volume', 35); }}>35%</button>
                  <button class="action-btn sm-btn" onclick={() => { volumeVal = 70; void runHardware('volume', 70); }}>70%</button>
                  <button class="action-btn sm-btn" onclick={() => { volumeVal = 100; void runHardware('volume', 100); }}>100%</button>
                </div>
              </div>
            </div>

            {#if editingFrame.native_app}
              <div class="apk-shell-box">
                <div class="apk-shell-info">
                  <div class="st-title" style="font-size:13px">
                    Android Kiosk Shell (APK)
                    {#if editingFrame.native_app_version}
                      <span class="apk-ver-pill">Installed: v{editingFrame.native_app_version.replace(/^v/i, '')}</span>
                    {/if}
                    {#if installedApkMatchesServer}
                      <span class="auto-hw-pill">✓ Up to date</span>
                    {/if}
                  </div>
                  <div class="st-sub">
                    PerchFrame UI, Studio, and artwork updates load automatically when your server updates — no APK update needed. Only push a new Kiosk APK over Wi-Fi when upgrading the native Android hardware shell (wakes {editingFrame.name} and opens an <strong>Install</strong> confirmation on its touchscreen without needing a USB cable).
                  </div>
                </div>
                <div class="apk-ota-controls">
                  <select class="apk-ver-select" aria-label="Android Kiosk APK version" bind:value={selectedApkId}>
                    {#each apkVersions as opt (opt.id)}
                      <option value={opt.id}>{opt.label}{opt.sha256 ? ` · ${opt.sha256.slice(0, 8)}` : ''}</option>
                    {/each}
                    <option value="auto">Auto-Check Latest</option>
                  </select>
                  <button type="button" class="action-btn sm-btn" onclick={() => remoteCmd('update_app')}>
                    Push to Frame Screen →
                  </button>
                </div>
                {#if editingFrame.current?.ota_status}
                  <div class="ota-live-echo" style="flex-basis:100%">
                    <strong>Live reply from {editingFrame.name}:</strong> {editingFrame.current.ota_status}
                  </div>
                {/if}
              </div>
            {/if}
          </div>
        {/if}

        <div class="setting-row">
          <div>
            <div class="st-title">Speaker &amp; Arrival Chime</div>
            <div class="st-sub">Hide Play Call on speakerless frames, or play a soft chime when a new bird sings</div>
          </div>
          <div class="ctrl-group">
            <div class="seg">
              <button class:active={editingFrame.has_audio !== false} onclick={() => patchFrame({ has_audio: true })}>Has Audio</button>
              <button class:active={editingFrame.has_audio === false} onclick={() => patchFrame({ has_audio: false, chime: false })}>No Audio</button>
            </div>
            {#if editingFrame.has_audio !== false}
              <div class="seg">
                <button class:active={!editingFrame.chime} onclick={() => patchFrame({ chime: false })}>Mute</button>
                <button class:active={editingFrame.chime} onclick={() => patchFrame({ chime: true })}>Chime</button>
              </div>
            {/if}
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">Non-Bird Detections</div>
            <div class="st-sub">Coyotes, squirrels &amp; frogs heard by BirdNET-Go</div>
          </div>
          <div class="seg">
            <button class:active={editingFrame.critter_mode === 'hide'} onclick={() => patchFrame({ critter_mode: 'hide' })}>Hide</button>
            <button class:active={(editingFrame.critter_mode ?? 'badge') === 'badge'} onclick={() => patchFrame({ critter_mode: 'badge' })}>Badge</button>
            <button class:active={editingFrame.critter_mode === 'show'} onclick={() => patchFrame({ critter_mode: 'show' })}>Show</button>
          </div>
        </div>

        <div class="setting-row col-row">
          <div class="row-top">
            <div>
              <div class="st-title">Night Schedule</div>
              <div class="st-sub">
                {#if curNightMode === 'off'}
                  Disabled — stays awake all night
                {:else if curNightWindow.active}
                  Today: Dim at {formatClockMinutes(curNightWindow.dimMin)} · Wake at {formatClockMinutes(curNightWindow.wakeMin)}
                {:else}
                  Dim and wake times are identical — stays awake
                {/if}
              </div>
            </div>
            <div class="ctrl-group">
              <div class="seg">
                <button class:active={curNightMode === 'off'} onclick={() => setNightEnabled(false)}>Off</button>
                <button class:active={curNightMode !== 'off'} onclick={() => setNightEnabled(true)}>Scheduled</button>
              </div>
            </div>
          </div>
          {#if curNightMode !== 'off'}
            <div class="night-rules">
              <div class="night-rule-row">
                <span class="rule-lbl">Dim</span>
                <select
                  class="hour-sel"
                  aria-label="Dim trigger"
                  value={curDimKind}
                  onchange={(e) => setNightDimKind((e.currentTarget as HTMLSelectElement).value as 'sun' | 'fixed')}
                >
                  <option value="sun">Sunset</option>
                  <option value="fixed">Fixed time</option>
                </select>
                {#if curDimKind === 'sun'}
                  <select
                    class="hour-sel"
                    aria-label="Sunset offset"
                    value={editingFrame.sunset_offset_min ?? 0}
                    onchange={(e) => patchFrame({ night_mode: 'sun', night_dim_kind: 'sun', sunset_offset_min: Number((e.currentTarget as HTMLSelectElement).value) })}
                  >
                    {#each SUN_OFFSETS as o}
                      <option value={o.value}>{o.label}</option>
                    {/each}
                  </select>
                  {#if nightBoundsOpen || hasAnyNightBounds}
                  <label class="off-item">
                    <span>not before</span>
                    <select
                      class="hour-sel"
                      aria-label="Never dim before"
                      value={editingFrame.night_dim_not_before ?? ''}
                      onchange={(e) => patchFrame({ night_dim_not_before: (e.currentTarget as HTMLSelectElement).value })}
                    >
                      {#each DIM_BOUND_OPTIONS as o}
                        <option value={o.value}>{o.label}</option>
                      {/each}
                    </select>
                  </label>
                  <label class="off-item">
                    <span>not after</span>
                    <select
                      class="hour-sel"
                      aria-label="Never dim after"
                      value={editingFrame.night_dim_not_after ?? ''}
                      onchange={(e) => patchFrame({ night_dim_not_after: (e.currentTarget as HTMLSelectElement).value })}
                    >
                      {#each DIM_BOUND_OPTIONS as o}
                        <option value={o.value}>{o.label}</option>
                      {/each}
                    </select>
                  </label>
                  {/if}
                {:else}
                  <select
                    class="hour-sel"
                    aria-label="Fixed dim hour"
                    value={editingFrame.night_start}
                    onchange={(e) => patchFrame({ night_dim_kind: 'fixed', night_start: Number((e.currentTarget as HTMLSelectElement).value) })}
                  >
                    {#each HOURS as h}
                      <option value={h.value}>{h.label}</option>
                    {/each}
                  </select>
                {/if}
              </div>

              <div class="night-rule-row">
                <span class="rule-lbl">Wake</span>
                <select
                  class="hour-sel"
                  aria-label="Wake trigger"
                  value={curWakeKind}
                  onchange={(e) => setNightWakeKind((e.currentTarget as HTMLSelectElement).value as 'sun' | 'fixed')}
                >
                  <option value="sun">Sunrise</option>
                  <option value="fixed">Fixed time</option>
                </select>
                {#if curWakeKind === 'sun'}
                  <select
                    class="hour-sel"
                    aria-label="Sunrise offset"
                    value={editingFrame.sunrise_offset_min ?? 0}
                    onchange={(e) => patchFrame({ night_mode: 'sun', night_wake_kind: 'sun', sunrise_offset_min: Number((e.currentTarget as HTMLSelectElement).value) })}
                  >
                    {#each SUN_OFFSETS as o}
                      <option value={o.value}>{o.label}</option>
                    {/each}
                  </select>
                  {#if nightBoundsOpen || hasAnyNightBounds}
                  <label class="off-item">
                    <span>not before</span>
                    <select
                      class="hour-sel"
                      aria-label="Never wake before"
                      value={editingFrame.night_wake_not_before ?? ''}
                      onchange={(e) => patchFrame({ night_wake_not_before: (e.currentTarget as HTMLSelectElement).value })}
                    >
                      {#each WAKE_BOUND_OPTIONS as o}
                        <option value={o.value}>{o.label}</option>
                      {/each}
                    </select>
                  </label>
                  <label class="off-item">
                    <span>not after</span>
                    <select
                      class="hour-sel"
                      aria-label="Never wake after"
                      value={editingFrame.night_wake_not_after ?? ''}
                      onchange={(e) => patchFrame({ night_wake_not_after: (e.currentTarget as HTMLSelectElement).value })}
                    >
                      {#each WAKE_BOUND_OPTIONS as o}
                        <option value={o.value}>{o.label}</option>
                      {/each}
                    </select>
                  </label>
                  {/if}
                {:else}
                  <select
                    class="hour-sel"
                    aria-label="Fixed wake hour"
                    value={editingFrame.night_end}
                    onchange={(e) => patchFrame({ night_wake_kind: 'fixed', night_end: Number((e.currentTarget as HTMLSelectElement).value) })}
                  >
                    {#each HOURS as h}
                      <option value={h.value}>{h.label}</option>
                    {/each}
                  </select>
                {/if}
              </div>
              {#if (curDimKind === 'sun' || curWakeKind === 'sun') && !hasAnyNightBounds}
                <div>
                  <button type="button" class="link-btn" onclick={() => (nightBoundsOpen = !nightBoundsOpen)}>
                    {nightBoundsOpen ? 'Hide time limits' : '+ Add earliest / latest time limits'}
                  </button>
                </div>
              {/if}
            </div>
          {/if}
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">Non-Touch Kiosk (Hide Dock)</div>
            <div class="st-sub">Clean frameless mode for TVs &amp; monitors</div>
          </div>
          <div class="seg">
            <button class:active={!editingFrame.hide_dock} onclick={() => patchFrame({ hide_dock: false })}>Show</button>
            <button class:active={editingFrame.hide_dock} onclick={() => patchFrame({ hide_dock: true })}>Hide</button>
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">Display Lock (Guest Safe)</div>
            <div class="st-sub">Hides the Yard tab on this physical frame so guests cannot change settings</div>
          </div>
          <div class="seg">
            <button class:active={!editingFrame.lock_frame} onclick={() => patchFrame({ lock_frame: false })}>Unlocked</button>
            <button class:active={Boolean(editingFrame.lock_frame)} onclick={() => patchFrame({ lock_frame: true })}>Locked</button>
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">TV Art Mode (Museum Mat)</div>
            <div class="st-sub">Adds a framed gallery mat border around Gallery view</div>
          </div>
          <div class="seg">
            <button class:active={!editingFrame.tv_mat} onclick={() => patchFrame({ tv_mat: false })}>Off</button>
            <button class:active={Boolean(editingFrame.tv_mat)} onclick={() => patchFrame({ tv_mat: true })}>Framed Mat</button>
          </div>
        </div>

        <div class="setting-row">
          <div>
            <div class="st-title">Frame Timezone &amp; Units</div>
            <div class="st-sub">Optional local timezone and temperature override for remote family gift frames</div>
          </div>
          <div class="ctrl-group" style="flex-wrap:wrap">
            <input
              class="hour-sel"
              style="min-width:170px"
              type="text"
              list="pf-tz-list"
              placeholder={data.timezone || browserTz || 'Station timezone'}
              value={editingFrame.timezone ?? ''}
              aria-label="Frame IANA timezone"
              onchange={(e) => patchFrame({ timezone: (e.currentTarget as HTMLInputElement).value.trim() })}
            />
            <datalist id="pf-tz-list">
              {#each COMMON_TIMEZONES as tz}
                <option value={tz}></option>
              {/each}
            </datalist>
            {#if browserTz && editingFrame.timezone !== browserTz}
              <button type="button" class="action-btn sm-btn" onclick={() => patchFrame({ timezone: browserTz })}>
                Use {browserTz}
              </button>
            {/if}
            {#if editingFrame.timezone}
              <button type="button" class="action-btn sm-btn" onclick={() => patchFrame({ timezone: '' })}>
                Reset
              </button>
            {/if}
          </div>
        </div>
      </div>
    </div>
    {/if}

    {#if editingFrame.id !== 'default'}
    <div class="card">
      <button
        type="button"
        class="adv-toggle"
        aria-expanded={advancedOpen}
        onclick={() => (advancedOpen = !advancedOpen)}
      >
        <span>
          {#if editingFrame.device_type === 'eink' || editingFrame.native_app}
            Advanced · Delete Frame
          {:else}
            Advanced · Third-Party Kiosk App{editingFrame.id !== 'default' ? ', Delete' : ''}
          {/if}
        </span>
        <span>{advancedOpen ? '▾' : '▸'}</span>
      </button>

      {#if advancedOpen}
        <div class="settings">
          {#if editingFrame.device_type !== 'eink' && !editingFrame.native_app}
          <div class="setting-row col-row">
            <div>
              <div class="st-title">Third-Party Kiosk REST Address (WallPanel / Fully Kiosk Only)</div>
              <div class="st-sub">Not needed for the PerchFrame Android Kiosk APK (which pairs automatically over Wi-Fi). Only enter an address here if this tablet runs third-party WallPanel (<code>:2971</code>) or Fully Kiosk (<code>:2323/?password=...</code>).</div>
            </div>
            <div class="wp-group">
              <input
                class="wp-input"
                type="text"
                placeholder="http://tablet-ip:2971 or http://tablet-ip:2323/?password=..."
                bind:value={wallpanelInput}
                onkeydown={(e) => e.key === 'Enter' && saveWallPanel()}
              />
              <button
                class="action-btn"
                disabled={wallpanelInput.trim().replace(/\/+$/, '') === (editingFrame.wallpanel_url ?? '')}
                onclick={saveWallPanel}
              >
                {wallpanelSaved ? 'Saved ✓' : 'Save'}
              </button>
            </div>
          </div>
          {/if}

          {#if editingFrame.id !== 'default'}
            <div class="danger-zone">
              <div>
                <div class="st-title" style="color:var(--danger)">Delete {editingFrame.name}</div>
                <div class="st-sub">Removes this frame profile (never deletes BirdNET-Go detections)</div>
              </div>
              <button
                class="action-btn danger"
                class:armed={deleteArmed}
                onclick={handleDeleteClick}
              >
                {deleteArmed ? 'Confirm Delete' : 'Delete Frame'}
              </button>
            </div>
          {/if}
        </div>
      {/if}
    </div>
    {/if}
        </div>

        <aside class="preview-col" aria-label="Live Frame Preview">
          <div class="mobile-preview-back">
            <button type="button" class="action-btn sm-btn" onclick={backToFleet}>← All Frames</button>
            <strong>{editingFrame.name}</strong>
          </div>
          <div class="card preview-card">
            <div class="panel-hdr preview-hdr">
              <h2>Live Preview</h2>
              <div class="preview-hdr-right">
                {#if !linkedSource}
                  <button
                    type="button"
                    class="action-btn preview-open"
                    onclick={() => {
                      const allSlides = editingFrame.layout?.slides ?? [];
                      const enabledSlides = allSlides.filter((s) => !s.disabled);
                      const pool = enabledSlides.length > 0 ? enabledSlides : allSlides;
                      const steps = expandReelPlayback(pool, editingFrame.layout);
                      const cur = steps.length > 0 ? steps[livePreviewSlideIdx % steps.length]?.slide : undefined;
                      const rawIdx = cur ? allSlides.findIndex((s) => s.id === cur.id) : 0;
                      openStudio(rawIdx >= 0 ? rawIdx : 0);
                    }}
                  >
                    Studio
                  </button>
                {/if}
                <a class="action-btn preview-open" href={shareUrl(editingFrame.id)} target="_blank" rel="noreferrer">Open ↗</a>
              </div>
            </div>

            {#if editingFrame.device_type === 'eink'}
              {#if derivedEInkSteps.length > 1}
                {@const curEinkIdx = einkPreviewSlideIdx % derivedEInkSteps.length}
                {@const curEinkStep = derivedEInkSteps[curEinkIdx]}
                {@const curEinkSlide = curEinkStep?.slide}
                <div class="preview-stepper">
                  <button
                    type="button"
                    class="ps-arrow"
                    aria-label="Previous slide"
                    onclick={() => {
                      einkPreviewAuto = false;
                      einkPreviewSlideIdx = (curEinkIdx - 1 + derivedEInkSteps.length) % derivedEInkSteps.length;
                    }}
                  >
                    ‹
                  </button>
                  <button
                    type="button"
                    class="ps-label-btn"
                    title="Edit this slide in Studio"
                    onclick={() => {
                      const allSlides = editingFrame.layout?.slides ?? [];
                      const rawIdx = allSlides.findIndex((s) => s.id === curEinkSlide?.id);
                      openStudio(rawIdx >= 0 ? rawIdx : 0);
                    }}
                  >
                    <span class="ps-name">{curEinkStep?.isRepeat ? 'Repeat · ' : ''}#{(curEinkStep?.baseIndex ?? 0) + 1} {curEinkSlide?.name || `Slide ${(curEinkStep?.baseIndex ?? 0) + 1}`}</span>
                    <small>({curEinkIdx + 1}/{derivedEInkSteps.length})</small>
                  </button>
                  <button
                    type="button"
                    class="ps-arrow"
                    aria-label="Next slide"
                    onclick={() => {
                      einkPreviewAuto = false;
                      einkPreviewSlideIdx = (curEinkIdx + 1) % derivedEInkSteps.length;
                    }}
                  >
                    ›
                  </button>
                  <button
                    type="button"
                    class="ps-play"
                    class:active={einkPreviewAuto}
                    title={einkPreviewAuto ? 'Pause preview cycling' : 'Auto-cycle preview'}
                    onclick={() => (einkPreviewAuto = !einkPreviewAuto)}
                  >
                    {einkPreviewAuto ? '❚❚' : '▶'}
                  </button>
                </div>
              {/if}
              <div class="preview-bezel eink-bezel">
                <img
                  class="preview-eink-img"
                  src={einkPreviewUrl(editingFrame, derivedEInkSteps.length > 1 ? einkPreviewSlideIdx % derivedEInkSteps.length : undefined)}
                  alt={`E-Ink snapshot preview for ${editingFrame.name}`}
                />
              </div>
              <div class="preview-foot">
                <span>
                  {frameSummary(editingFrame)}
                  {#if editingFrame.eink_battery_v}
                    · Batt {editingFrame.eink_battery_v.toFixed(2)}V
                  {/if}
                  {#if editingFrame.eink_rssi}
                    · Wi-Fi {editingFrame.eink_rssi} dBm
                  {/if}
                  {#if editingFrame.eink_fw}
                    · fw {editingFrame.eink_fw}
                  {/if}
                  {#if editingFrame.last_poll_at}
                    · Polled {new Date(editingFrame.last_poll_at).toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })}
                  {:else}
                    · Waiting for first device pull
                  {/if}
                </span>
              </div>
            {:else}
            {@const effectiveLayout = linkedSource?.layout ?? editingFrame.layout}
            {@const allLiveSlides = effectiveLayout?.slides?.length ? effectiveLayout.slides : (effectiveLayout?.tiles?.length ? [{ id: 's1', kind: 'custom' as const, name: 'Slide 1', duration_sec: 30, framed_mat: effectiveLayout.framed_mat, overlay: effectiveLayout.overlay, tiles: effectiveLayout.tiles }] : [])}
            {@const enabledLiveSlides = allLiveSlides.filter((s) => !s.disabled)}
            {@const liveReelSlides = enabledLiveSlides.length > 0 ? enabledLiveSlides : allLiveSlides}
            {@const livePlaybackSteps = expandReelPlayback(liveReelSlides, effectiveLayout)}
            {#if livePlaybackSteps.length > 0}
              {@const curStepIdx = livePreviewSlideIdx % livePlaybackSteps.length}
              {@const curStep = livePlaybackSteps[curStepIdx]}
              {@const curSlide = curStep?.slide}
              <div class="preview-stepper">
                <button
                  type="button"
                  class="ps-arrow"
                  aria-label="Previous slide"
                  disabled={livePlaybackSteps.length <= 1}
                  onclick={() => {
                    followLivePreview = false;
                    previewView = 'gallery';
                    const nextIdx = (curStepIdx - 1 + livePlaybackSteps.length) % livePlaybackSteps.length;
                    livePreviewSlideIdx = nextIdx;
                    postPreview({ type: 'perchframe_preview_view', view: 'gallery', slide: nextIdx });
                  }}
                >
                  ‹
                </button>
                <button
                  type="button"
                  class="ps-label-btn"
                  class:readonly={Boolean(linkedSource)}
                  disabled={Boolean(linkedSource)}
                  title={!linkedSource ? 'Edit this slide in Studio' : undefined}
                  onclick={() => {
                    if (!linkedSource) {
                      const rawIdx = allLiveSlides.findIndex((s) => s.id === curSlide?.id);
                      openStudio(rawIdx >= 0 ? rawIdx : 0);
                    }
                  }}
                >
                  <span class="ps-name">{curStep?.isRepeat ? 'Repeat · ' : ''}#{(curStep?.baseIndex ?? 0) + 1} {curSlide?.name || `Slide ${(curStep?.baseIndex ?? 0) + 1}`}</span>
                  <small>({curStepIdx + 1}/{livePlaybackSteps.length})</small>
                </button>
                <button
                  type="button"
                  class="ps-arrow"
                  aria-label="Next slide"
                  disabled={livePlaybackSteps.length <= 1}
                  onclick={() => {
                    followLivePreview = false;
                    previewView = 'gallery';
                    const nextIdx = (curStepIdx + 1) % livePlaybackSteps.length;
                    livePreviewSlideIdx = nextIdx;
                    postPreview({ type: 'perchframe_preview_view', view: 'gallery', slide: nextIdx });
                  }}
                >
                  ›
                </button>
              </div>
            {:else}
              <div class="preview-tabs">
                {#each DISPLAY_VIEWS as dv}
                  <button
                    type="button"
                    class="preview-tab"
                    class:active={previewView === dv.id}
                    onclick={() => {
                      followLivePreview = false;
                      previewView = dv.id;
                    }}
                  >
                    {dv.label}
                  </button>
                {/each}
              </div>
            {/if}

            <div class="preview-bezel">
              <div class="preview-stage" bind:clientWidth={previewStageW}>
                {#if windowNestDepth >= 5}
                  <div class="yardception-max">
                    <span class="ym-ico" aria-hidden="true">✦</span>
                    <strong>Maximum Yard-ception (×{windowNestDepth + 1})!</strong>
                    <span>Even the backyard squirrels are dizzy.</span>
                  </div>
                {:else}
                  <iframe
                    bind:this={previewIframeEl}
                    title={`Live preview of ${editingFrame.name}`}
                    src={previewUrl}
                    class="preview-iframe"
                    style:transform={`scale(${Math.max(0.12, previewStageW / 1280)})`}
                    onload={() => {
                      const cur = editingFrame.current;
                      if (livePlaybackSteps.length > 0) {
                        postPreview({ type: 'perchframe_preview_view', view: 'gallery', slide: livePreviewSlideIdx % livePlaybackSteps.length });
                      } else {
                        const v = followLivePreview && cur && (cur.view === 'gallery' || cur.view === 'shadowbox' || cur.view === 'journal' || cur.view === 'species')
                          ? cur.view
                          : previewView;
                        postPreview({ type: 'perchframe_preview_view', view: v, bird: followLivePreview ? cur?.bird : undefined });
                      }
                      postPreview({ type: 'perchframe_preview_update', frame: $state.snapshot(editingFrame) });
                    }}
                  ></iframe>
                {/if}
              </div>
            </div>

            <div class="preview-foot">
              {#if editingFrame.current}
                <span>On {editingFrame.name} now: <strong>{frameNowLabel(editingFrame)}</strong></span>
                {#if !followLivePreview}
                  <button
                    type="button"
                    class="link-btn"
                    style="margin-left:8px"
                    onclick={() => {
                      followLivePreview = true;
                      const cur = editingFrame.current;
                      if (cur && (cur.view === 'gallery' || cur.view === 'shadowbox' || cur.view === 'journal' || cur.view === 'species')) {
                        previewView = cur.view;
                        postPreview({ type: 'perchframe_preview_view', view: cur.view, bird: cur.bird });
                      }
                    }}
                  >
                    Sync to live
                  </button>
                {/if}
              {:else}
                Updates live as you change settings · 1280×800 frame view
              {/if}
            </div>
            {/if}
          </div>
        </aside>
      </div>
      {/if}
    {:else if activeTab === 'badges'}
      <div class="single-col">
        <div class="card">
          <div class="panel-hdr">
            <h2>Backyard Achievements</h2>
            <div class="ctrl-group">
              <div class="seg seg-sm">
                <button class:active={badgeFilter === 'all'} onclick={() => (badgeFilter = 'all')}>All ({badges.length})</button>
                <button class:active={badgeFilter === 'unlocked'} onclick={() => (badgeFilter = 'unlocked')}>Unlocked ({unlockedCount})</button>
                <button class:active={badgeFilter === 'almost'} onclick={() => (badgeFilter = 'almost')}>Almost There</button>
              </div>
            </div>
          </div>
          <div class="badge-summary-bar">
            <div class="badge-prog-track">
              <div
                class="badge-prog-fill"
                style:width={`${badges.length ? Math.round((unlockedCount / badges.length) * 100) : 0}%`}
              ></div>
            </div>
          </div>
          <div class="badges-grid">
            {#each filteredBadges as b (b.id)}
              <div class={`badge-card tier-${b.tier}`} class:unlocked={b.unlocked}>
                <div class={`badge-patch tier-${b.tier}`} class:unlocked={b.unlocked} aria-hidden="true">
                  <svg viewBox="0 0 64 64" width="54" height="54">
                    <polygon
                      points="32,3 57,17 57,47 32,61 7,47 7,17"
                      class="patch-bg"
                    />
                    <polygon
                      points="32,8 52,19.5 52,44.5 32,56 12,44.5 12,19.5"
                      class="patch-stitch"
                    />
                    <g transform="translate(20 20)" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
                      {#if b.icon === 'feather'}
                        <path d="M20.24 12.24a6 6 0 0 0-8.49-8.49L5 10.5V19h8.5z" />
                        <line x1="16" y1="8" x2="2" y2="22" />
                      {:else if b.icon === 'tree'}
                        <path d="M12 3L5 12h4l-3 6h12l-3-6h4z" />
                        <line x1="12" y1="18" x2="12" y2="22" />
                      {:else if b.icon === 'sun'}
                        <circle cx="12" cy="12" r="4" />
                        <path d="M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2" />
                      {:else if b.icon === 'owl'}
                        <circle cx="9" cy="10" r="2.5" />
                        <circle cx="15" cy="10" r="2.5" />
                        <circle cx="9" cy="10" r="0.8" fill="currentColor" />
                        <circle cx="15" cy="10" r="0.8" fill="currentColor" />
                        <path d="M12 12.5l-1.5 2h3z" />
                        <path d="M5 7c1.5-2.5 4-3.5 7-3.5s5.5 1 7 3.5v9a6 6 0 0 1-14 0z" />
                      {:else if b.icon === 'crow'}
                        <path d="M18 7c-2.5 0-4.3 1.2-5.4 2.8-2.8-1.5-6.8-1.2-10.1 1.7l4.2 1c-1.5 1.6-3.2 3-5.2 3.8 4.8.4 9.2-.8 12.5-3.4.9 2.2.8 4.4.3 6.1h3.5c.1-2.2.7-4.5 1.9-6.5 2.4-1.4 3.8-3.4 3.8-5.5l-2.8-1.1z" />
                      {:else if b.icon === 'hawk'}
                        <path d="M2 9c4-3 7.5-3.2 10-.5 2.5-2.7 6-2.5 10 .5-3.5 1.2-6.2 3.2-8.2 6l-1.8 4-1.8-4C8.2 12.2 5.5 10.2 2 9z" />
                      {:else if b.icon === 'spark'}
                        <path d="M12 2l2.2 6.3L20.5 10.5l-6.3 2.2L12 19l-2.2-6.3L3.5 10.5l6.3-2.2z" />
                        <path d="M19 3v3M17.5 4.5h3M5 17v3M3.5 18.5h3" />
                      {:else if b.icon === 'mic'}
                        <rect x="9" y="2" width="6" height="11" rx="3" />
                        <path d="M5 10a7 7 0 0 0 14 0M12 17v5M8 22h8" />
                      {:else if b.icon === 'wave'}
                        <path d="M2 12h3l2-6 4 12 3-9 2 3h6" />
                      {:else if b.icon === 'trophy'}
                        <path d="M6 9H4.5a2.5 2.5 0 0 1 0-5H6M18 9h1.5a2.5 2.5 0 0 0 0-5H18M4 22h16M10 14.66V17c0 .55-.47.98-.97 1.21C7.85 18.75 7 20.24 7 22M14 14.66V17c0 .55.47.98.97 1.21C16.15 18.75 17 20.24 17 22M18 2H6v7a6 6 0 0 0 12 0V2Z" />
                      {:else}
                        <polygon points="12 2 15.09 8.26 22 9.27 17 14.14 18.18 21.02 12 17.77 5.82 21.02 7 14.14 2 9.27 8.91 8.26 12 2" />
                      {/if}
                    </g>
                  </svg>
                </div>
                <div class="badge-body">
                  <div class="badge-top">
                    <span class="badge-title">{b.title}</span>
                    <span class={`badge-tier tier-${b.tier}`}>{b.unlocked ? 'Unlocked' : b.tier}</span>
                  </div>
                  <div class="badge-desc">{b.description}</div>
                  {#if b.unlocked}
                    <div class="badge-meta">
                      {#if b.detail}<span>{b.detail}</span>{/if}
                      {#if b.unlocked_at}<span>· {b.unlocked_at}</span>{/if}
                    </div>
                  {:else}
                    <div class="badge-mini-bar">
                      <div class="badge-mini-fill" style:width={`${b.progress}%`}></div>
                    </div>
                    <div class="badge-meta">{b.detail || `${b.progress}%`}</div>
                  {/if}
                </div>
              </div>
            {/each}
          </div>
        </div>
      </div>
    {:else}
      <div class="single-col">
        <div class="card">
          <div class="panel-hdr">
            <h2>Yard &amp; Bird Source</h2>
            <button type="button" class="link-btn" onclick={onOpenSetup}>First-Run Setup Wizard…</button>
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div>
                <div class="st-title">Yard Title</div>
                <div class="st-sub">Displayed on your wall frames, status bar, and Yard header</div>
              </div>
              <div class="wp-group">
                <input
                  class="wp-input"
                  type="text"
                  placeholder="Backyard Birds"
                  bind:value={yardTitleInput}
                  onkeydown={(e) => e.key === 'Enter' && void saveYardTitle()}
                />
                <button
                  type="button"
                  class="action-btn primary"
                  disabled={yardTitleBusy || (yardTitleInput.trim() || 'Backyard Birds') === (data.settings.title || data.title || 'Backyard Birds')}
                  onclick={saveYardTitle}
                >
                  {yardTitleSaved ? 'Saved ✓' : 'Save'}
                </button>
              </div>
            </div>
            <div class="setting-row col-row">
              <div class="row-top">
                <div>
                  <div class="st-title">
                    Bird Source
                    {#if (data.birdnet_url || '').toLowerCase() === 'birdweather://demo'}
                      <span class="fms-badge" style="margin-left:6px">Demo Yard (Simulated)</span>
                    {/if}
                  </div>
                  <div class="st-sub"><code>{data.birdnet_url || 'Not configured'}</code></div>
                </div>
                <div class="ctrl-group">
                  <span class="stream-state" style:color={data.birdnet_online ? 'var(--accent)' : 'var(--danger)'}>
                    <span class="live-dot" style:background={data.birdnet_online ? '#4ade80' : '#f87171'}></span>
                    {data.birdnet_online ? 'Connected' : 'Offline'}
                  </span>
                  {#if birdnetWebLink}
                    <a
                      class="action-btn sm-btn"
                      style="text-decoration:none"
                      href={birdnetWebLink.url}
                      target="_blank"
                      rel="noopener noreferrer"
                    >
                      {birdnetWebLink.label}
                    </a>
                  {/if}
                  <button
                    type="button"
                    class="action-btn sm-btn"
                    disabled={sourceProbing}
                    onclick={() => testInlineSource(data.birdnet_url)}
                  >
                    {sourceProbing && !sourceEditOpen ? 'Testing...' : 'Test Connection'}
                  </button>
                  {#if !data.env_managed_birdnet}
                    <button
                      type="button"
                      class="action-btn sm-btn"
                      class:primary={sourceEditOpen}
                      onclick={() => {
                        sourceEditOpen = !sourceEditOpen;
                        sourceUrlInput = data.birdnet_url || 'http://127.0.0.1:8080';
                        sourceConfirmDemo = false;
                        sourceProbeMsg = null;
                      }}
                    >
                      {sourceEditOpen ? 'Close' : 'Change Source'}
                    </button>
                  {/if}
                </div>
              </div>
              {#if sourceEditOpen}
                <div class="wp-group" style="margin-top:6px">
                  <input
                    class="wp-input"
                    type="text"
                    placeholder="http://127.0.0.1:8080, birdnetpi://host, or birdweather://12345"
                    bind:value={sourceUrlInput}
                    oninput={() => {
                      sourceConfirmDemo = false;
                    }}
                    onkeydown={(e) => e.key === 'Enter' && void saveInlineSource()}
                  />
                  <button
                    type="button"
                    class="action-btn"
                    disabled={sourceProbing || !sourceUrlInput.trim()}
                    onclick={() => testInlineSource(sourceUrlInput)}
                  >
                    {sourceProbing ? 'Testing...' : 'Test'}
                  </button>
                  <button
                    type="button"
                    class="action-btn primary"
                    disabled={sourceSaving || !sourceUrlInput.trim() || sourceUrlInput.trim() === (data.birdnet_url || '')}
                    onclick={saveInlineSource}
                  >
                    {sourceSaving ? 'Saving...' : sourceConfirmDemo ? 'Confirm Demo Yard' : 'Save Source'}
                  </button>
                </div>
              {/if}
              {#if sourceProbeMsg}
                <div class="status-msg" class:err={!sourceProbeMsg.ok} style="margin-top:6px">
                  {sourceProbeMsg.ok ? '✓' : '✕'} {sourceProbeMsg.text}
                </div>
              {/if}
            </div>
            <div class="setting-row col-row">
              <div class="row-top">
                <div>
                  <div class="st-title">go2rtc Camera &amp; Mic Bridge</div>
                  <div class="st-sub">
                    {#if data.settings.go2rtc_url}
                      <code>{data.settings.go2rtc_url}</code> · {activeStreamCount}/{data.streams.length} live
                    {:else}
                      Optional RTSP / Google Nest / HomeKit camera microphone bridge
                    {/if}
                  </div>
                </div>
                <div class="ctrl-group">
                  {#if go2rtcWebLink}
                    <a
                      class="action-btn sm-btn"
                      style="text-decoration:none"
                      href={go2rtcWebLink.url}
                      target="_blank"
                      rel="noopener noreferrer"
                    >
                      {go2rtcWebLink.label}
                    </a>
                  {/if}
                  {#if !data.env_managed_go2rtc}
                    <button
                      type="button"
                      class="action-btn sm-btn"
                      class:primary={go2rtcEditOpen}
                      onclick={() => {
                        go2rtcEditOpen = !go2rtcEditOpen;
                        go2rtcUrlInput = data.settings.go2rtc_url || '';
                        go2rtcMsg = null;
                      }}
                    >
                      {go2rtcEditOpen ? 'Close' : data.settings.go2rtc_url ? 'Edit' : 'Configure'}
                    </button>
                  {/if}
                </div>
              </div>
              {#if go2rtcEditOpen}
                <div class="wp-group" style="margin-top:6px">
                  <input
                    class="wp-input"
                    type="text"
                    placeholder="http://127.0.0.1:1984 (leave blank to disable)"
                    bind:value={go2rtcUrlInput}
                    onkeydown={(e) => e.key === 'Enter' && void saveInlineGo2RTC()}
                  />
                  <button
                    type="button"
                    class="action-btn primary"
                    disabled={go2rtcSaving || go2rtcUrlInput.trim().replace(/\/+$/, '') === (data.settings.go2rtc_url || '')}
                    onclick={saveInlineGo2RTC}
                  >
                    {go2rtcSaving ? 'Saving...' : 'Save'}
                  </button>
                </div>
              {/if}
              {#if go2rtcMsg}
                <div class="status-msg" class:err={!go2rtcMsg.ok} style="margin-top:6px">
                  {go2rtcMsg.ok ? '✓' : '✕'} {go2rtcMsg.text}
                </div>
              {/if}
            </div>

            <div class="setting-row">
              <div>
                <div class="st-title">Temperature Unit</div>
                <div class="st-sub">Controls weather readouts across wall frames, E-Ink snapshots, and Yard</div>
              </div>
              <div class="seg">
                <button
                  type="button"
                  class:active={(data.settings.temp_unit || data.temp_unit || 'F') !== 'C'}
                  onclick={async () => {
                    await saveSettings({ ...data.settings, temp_unit: 'F' });
                    onReload();
                  }}
                >
                  °F
                </button>
                <button
                  type="button"
                  class:active={(data.settings.temp_unit || data.temp_unit || 'F') === 'C'}
                  onclick={async () => {
                    await saveSettings({ ...data.settings, temp_unit: 'C' });
                    onReload();
                  }}
                >
                  °C
                </button>
              </div>
            </div>

            <div class="setting-row">
              <div>
                <div class="st-title">Minimum Match Confidence</div>
                <div class="st-sub">Filters out low-confidence background noise before birds appear on wall frames</div>
              </div>
              <div class="seg">
                {#each [{ v: 0, l: 'All' }, { v: 60, l: '60%+' }, { v: 70, l: '70%+' }, { v: 80, l: '80%+' }] as opt (opt.v)}
                  <button
                    type="button"
                    class:active={(data.settings.min_confidence ?? 0) === opt.v}
                    onclick={async () => {
                      await saveSettings({ ...data.settings, min_confidence: opt.v });
                      onReload();
                    }}
                  >
                    {opt.l}
                  </button>
                {/each}
              </div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Artwork Cache &amp; Custom Packs</h2>
            <div class="ctrl-group">
              <button
                type="button"
                class="action-btn"
                disabled={Boolean(precacheStatus?.running)}
                title="Pre-download all enabled art packs for every species on your yard life list for offline use"
                onclick={handlePrecacheYardArt}
              >
                {#if precacheStatus?.running}
                  Caching {precacheStatus.done}/{precacheStatus.total}…
                {:else if precacheStatus?.finished_at}
                  Cached {precacheStatus.cached}/{precacheStatus.total} ✓
                {:else}
                  Pre-cache Yard Birds
                {/if}
              </button>
              <button
                type="button"
                class="action-btn"
                disabled={cacheBusy || Boolean(precacheStatus?.running)}
                onclick={handleRefreshArtCache}
              >
                {cacheBusy ? 'Refreshing...' : cacheDone ? 'Refreshed ✓' : 'Refresh Art Cache'}
              </button>
            </div>
          </div>
          <div class="settings">
            <div class="setting-row">
              <div>
                <div class="st-title">Default Bird Artwork</div>
                <div class="st-sub">
                  Active on Default Frame: <strong>{defaultEnabledPacks.map((s) => styleLabel(s)).join(', ')}</strong> ({defaultFrameObj.media_mode === 'random' ? 'Random' : defaultFrameObj.media_mode === 'rotate' ? `Every ${defaultFrameObj.media_rotate_hours || 4}h` : 'Ordered'}). Artwork is cached locally on disk on first visit, or ahead of time via <strong>Pre-cache Yard Birds</strong>.
                </div>
              </div>
              <button
                type="button"
                class="action-btn sm-btn"
                onclick={() => {
                  setTab('frames');
                  selectFrame('default');
                }}
              >
                Edit on Default Frame →
              </button>
            </div>

            <div class="setting-row col-row">
              <div>
                <div class="st-title">Custom Art Packs ({data.custom_packs?.length ?? 0})</div>
                <div class="st-sub">
                  Drop local bird art folders into <code>&lt;DATA_DIR&gt;/packs/&lt;pack-id&gt;/pack.json</code> (SVG, WebP, PNG, or JPEG).
                </div>
              </div>
              {#if data.custom_packs && data.custom_packs.length > 0}
                <div class="custom-pack-list">
                  {#each data.custom_packs as cp (cp.id)}
                    <div class="custom-pack-item">
                      <div class="cp-head">
                        <strong>{cp.name}</strong>
                        <span class="cp-meta">{cp.species_count} species{cp.license ? ` · ${cp.license}` : ''}{cp.author ? ` · ${cp.author}` : ''}</span>
                        {#if cp.url}
                          <a class="pack-about" href={cp.url} target="_blank" rel="noopener noreferrer">About ↗</a>
                        {/if}
                      </div>
                      {#if cp.description}
                        <div class="st-sub">{cp.description}</div>
                      {/if}
                    </div>
                  {/each}
                </div>
              {/if}
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Ignored Species ({data.settings.ignored_species?.length ?? 0})</h2>
            <span>False-positive filter</span>
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div class="st-sub">
                Species hidden from a bird's detail card are filtered out of Gallery, Shadowbox, Journal, Species, Badges, and live alerts. Click any chip below to restore it.
              </div>
              {#if data.settings.ignored_species && data.settings.ignored_species.length > 0}
                <div class="view-chips" style="margin-top:8px">
                  {#each data.settings.ignored_species as name (name)}
                    <button
                      type="button"
                      class="prop-chip ignored-chip"
                      title="Restore {name}"
                      onclick={async () => {
                        cmdError = '';
                        try {
                          const next = (data.settings.ignored_species ?? []).filter((n) => n !== name);
                          await saveSettings({ ...data.settings, ignored_species: next });
                          onReload();
                        } catch (e) {
                          cmdError = e instanceof Error ? e.message : 'Failed to restore species';
                        }
                      }}
                    >
                      <img class="ignored-thumb" src={speciesThumbUrl(name)} alt="" loading="lazy" onerror={handleBirdImgError} />
                      <span>{name}</span>
                      <span class="ignored-x">✕</span>
                    </button>
                  {/each}
                </div>
              {:else}
                <div class="st-sub" style="margin-top:6px; opacity:0.75">No species ignored yet. Open any bird card and click <strong>Hide Species</strong> to filter false detections.</div>
              {/if}
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Frigate NVR</h2>
            {#if integrationsDirty}
              <button class="action-btn primary sm-btn" disabled={intBusy} onclick={saveIntegrations}>
                {intSaved ? 'Saved ✓' : 'Save'}
              </button>
            {:else}
              <span>{frigateUrl.trim() ? 'Configured' : 'Optional'}</span>
            {/if}
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div>
                <div class="st-title">Feeder Camera Bird Events</div>
                <div class="st-sub">Polls Frigate <code>label=bird</code> events and proxies real feeder camera snapshots</div>
              </div>
              <div class="wp-group">
                <input class="wp-input" type="url" placeholder="http://frigate.lan:5000" bind:value={frigateUrl} />
                <input class="wp-input" type="text" placeholder="Cameras (optional, e.g. feeder,deck)" bind:value={frigateCameras} />
              </div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Life-Bird &amp; Rare-Bird Alerts</h2>
            {#if integrationsDirty}
              <button class="action-btn primary sm-btn" disabled={intBusy} onclick={saveIntegrations}>
                {intSaved ? 'Saved ✓' : 'Save'}
              </button>
            {:else}
              <span>6h cooldown</span>
            {/if}
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div class="row-top">
                <div>
                  <div class="st-title">Outbound Webhook</div>
                  <div class="st-sub">Works with <code>ntfy.sh</code>, Discord webhooks, or Home Assistant webhooks</div>
                </div>
                <div class="seg">
                  <button class:active={alertLifeBird} onclick={() => (alertLifeBird = !alertLifeBird)}>Life Birds</button>
                  <button class:active={alertRareBird} onclick={() => (alertRareBird = !alertRareBird)}>Uncommon</button>
                </div>
              </div>
              <div class="wp-group">
                <input class="wp-input" type="url" placeholder="https://ntfy.sh/my-birds or Discord / HA webhook" bind:value={alertWebhookUrl} />
                <button class="action-btn" disabled={intBusy || !alertWebhookUrl.trim()} onclick={runTestAlert}>Test Alert</button>
              </div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Webhook Ingest &amp; Smart Home</h2>
            <span>API Endpoints</span>
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div>
                <div class="st-title">Generic Sighting Ingest</div>
                <div class="st-sub">POST JSON sightings from Home Assistant, Bird Buddy, or custom scripts to <code>{originUrl}/api/ingest</code></div>
              </div>
              <div class="wp-group">
                <input class="wp-input" type="text" placeholder="Optional Bearer token (leave blank for LAN-open)" bind:value={ingestToken} />
              </div>
            </div>

            <div class="endpoint-list">
              <div class="ep-row">
                <span class="ep-lbl">Home Assistant Sensor</span>
                <code>{originUrl}/api/summary</code>
              </div>
              <div class="ep-row">
                <span class="ep-lbl">E-Ink / TRMNL Snapshot</span>
                <code>{originUrl}/api/render.png?w=800&amp;h=480&amp;theme=paper</code>
              </div>
              <div class="ep-row">
                <span class="ep-lbl">eBird CSV Export</span>
                <code>{originUrl}/api/export/ebird.csv?range=7d</code>
              </div>
            </div>

            <div class="save-bar">
              <div>
                {#if intMsg}<span class="cmd-ok">{intMsg}</span>{/if}
                {#if intErr}<span class="cmd-err">{intErr}</span>{/if}
              </div>
              <button class="action-btn primary" disabled={intBusy} onclick={saveIntegrations}>
                {intSaved ? 'Saved ✓' : 'Save Integrations'}
              </button>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Access Control &amp; Security</h2>
            <span>{data.has_pin ? 'Passcode Protected' : 'LAN Open'}</span>
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div>
                <div class="st-title">Admin Passcode</div>
                <div class="st-sub">
                  {data.env_managed_pin
                    ? 'Managed via PERCHFRAME_ADMIN_PIN environment variable.'
                    : 'Optional. Protects Yard settings, frame controls, backups, and Verify/Dismiss actions. Display views and paired frames stay open.'}
                </div>
              </div>
              {#if !data.env_managed_pin}
                <form
                  class="wp-group"
                  onsubmit={(e) => {
                    e.preventDefault();
                    if (!pinBusy && newPinInput.trim().length >= 4) {
                      void handleSavePIN(newPinInput.trim());
                    }
                  }}
                >
                  <input
                    class="wp-input"
                    type="password"
                    inputmode="numeric"
                    pattern="[0-9]*"
                    maxlength="12"
                    enterkeyhint="done"
                    autocomplete="new-password"
                    placeholder={data.has_pin ? 'New PIN (4+ digits)' : 'Set PIN (4+ digits)'}
                    value={newPinInput}
                    oninput={(e) => {
                      newPinInput = e.currentTarget.value.replace(/\D+/g, '');
                    }}
                  />
                  <button
                    type="submit"
                    class="action-btn primary"
                    disabled={pinBusy || newPinInput.trim().length < 4}
                  >
                    {data.has_pin ? 'Update Passcode' : 'Enable Passcode'}
                  </button>
                  {#if data.has_pin}
                    <button type="button" class="action-btn danger" disabled={pinBusy} onclick={() => handleSavePIN('')}>Remove</button>
                  {/if}
                </form>
              {/if}
              {#if pinMsg}<div class="cmd-ok">{pinMsg}</div>{/if}
              {#if pinErr}<div class="cmd-err">{pinErr}</div>{/if}
            </div>
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Backup &amp; Restore</h2>
            <span>Zero-Lock-In JSON</span>
          </div>
          <div class="settings">
            <div class="setting-row">
              <div>
                <div class="st-title">Yard Configuration &amp; Frame Layouts</div>
                <div class="st-sub">
                  Export all settings, custom multi-slide reels, room frame profiles, badges, and webhook sightings as a portable JSON bundle.
                </div>
              </div>
              <div class="ctrl-group">
                <a class="action-btn" href="/api/backup.json" download>
                  Download Backup
                </a>
                <input
                  bind:this={backupFileInput}
                  type="file"
                  accept="application/json,.json"
                  style="display:none"
                  onchange={handleRestoreFile}
                />
                <button
                  type="button"
                  class="action-btn"
                  disabled={backupBusy}
                  onclick={() => backupFileInput?.click()}
                >
                  {backupBusy ? 'Restoring...' : 'Restore Backup…'}
                </button>
              </div>
            </div>
            {#if backupMsg}<div class="cmd-ok">{backupMsg}</div>{/if}
            {#if backupErr}<div class="cmd-err">{backupErr}</div>{/if}
          </div>
        </div>
      </div>
    {/if}
    {/if}
  </div>
</section>

<style>
  .yard {
    position: absolute;
    inset: 0;
    padding: 20px 24px 96px;
    background: var(--bg);
    overflow-y: auto;
  }

  .yard-shell {
    max-width: 1080px;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    gap: 18px;
  }

  .yard-hdr {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 16px;
    flex-wrap: wrap;
    padding-bottom: 6px;
    border-bottom: 1px solid var(--border);
  }

  .yard-title h1 {
    margin: 0;
    font-family: var(--font-serif);
    font-size: 26px;
    font-weight: 700;
    line-height: 1.15;
    color: var(--text);
  }

  .yard-status {
    margin-top: 4px;
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--muted);
  }

  .yard-status .sep {
    opacity: 0.5;
  }

  .yard-nav-right {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .theme-picker-wrap {
    position: relative;
  }

  .theme-btn {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--text);
    border-radius: 12px;
    padding: 9px 12px;
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
    transition: border-color 0.15s ease, background 0.15s ease;
  }

  .theme-btn:hover {
    border-color: var(--accent);
    background: var(--surface-2);
  }

  .theme-backdrop {
    position: fixed;
    inset: 0;
    background: transparent;
    border: 0;
    z-index: 49;
    cursor: default;
  }

  .theme-popover {
    position: absolute;
    top: calc(100% + 8px);
    right: 0;
    width: 290px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 14px;
    padding: 12px;
    box-shadow: 0 18px 42px rgba(0, 0, 0, 0.32);
    z-index: 50;
  }

  .theme-pop-hdr {
    padding: 2px 4px 10px;
    border-bottom: 1px solid var(--border);
    margin-bottom: 8px;
  }

  .theme-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .theme-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
    gap: 8px;
  }

  .frame-theme-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
    width: 100%;
  }

  .frame-theme-grid.mono-theme-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  @media (max-width: 640px) {
    .frame-theme-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .theme-popover {
      position: fixed;
      top: 72px;
      left: 12px;
      right: 12px;
      width: auto;
    }
  }

  .theme-opt-sm {
    padding: 8px 10px;
    gap: 8px;
  }

  .theme-opt-sm .theme-opt-name {
    font-size: 12px;
    flex: 1;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .theme-opt {
    display: flex;
    align-items: center;
    gap: 10px;
    width: 100%;
    text-align: left;
    padding: 9px 11px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    cursor: pointer;
    transition: border-color 0.15s ease, background 0.15s ease;
  }

  .theme-opt:hover {
    border-color: var(--accent);
  }

  .theme-opt.active {
    border-color: var(--accent);
    background: color-mix(in srgb, var(--accent) 13%, var(--surface));
  }

  .swatch-dots {
    display: inline-flex;
    align-items: center;
    gap: 3px;
    flex-shrink: 0;
  }

  .swatch-dots i {
    width: 12px;
    height: 12px;
    border-radius: 50%;
    border: 1px solid rgba(128, 128, 128, 0.35);
    display: inline-block;
  }

  .theme-opt-text {
    display: flex;
    flex-direction: column;
    gap: 1px;
    min-width: 0;
    flex: 1;
  }

  .theme-opt-name {
    font-size: 13px;
    font-weight: 700;
    color: var(--text);
  }

  .theme-opt-desc {
    font-size: 11px;
    color: var(--muted);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .theme-check {
    color: var(--accent);
    font-weight: 800;
    font-size: 13px;
    flex-shrink: 0;
  }

  .yard-tabs {
    display: inline-flex;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 4px;
    gap: 4px;
  }

  .yard-tabs button {
    border: 0;
    background: transparent;
    color: var(--muted);
    font-size: 13px;
    font-weight: 600;
    padding: 7px 16px;
    border-radius: 9px;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    transition: background 0.15s ease, color 0.15s ease;
  }

  .yard-tabs button:hover {
    color: var(--text);
  }

  .yard-tabs button.active {
    background: var(--accent);
    color: var(--accent-ink);
  }

  .tab-count {
    font-size: 11px;
    padding: 1px 6px;
    border-radius: 999px;
    background: rgba(0, 0, 0, 0.16);
  }

  .yard-tabs button:not(.active) .tab-count {
    background: var(--surface-2);
    color: var(--muted);
  }

  .overview-grid {
    display: grid;
    grid-template-columns: minmax(0, 1.2fr) minmax(0, 1fr);
    gap: 18px;
    align-items: start;
  }

  .single-col {
    max-width: 820px;
    width: 100%;
    margin: 0 auto;
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .col {
    display: flex;
    flex-direction: column;
    gap: 16px;
    min-width: 0;
  }

  .kpis.kpis-4 {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }

  .endpoint-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px 12px;
    border-radius: 10px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .ep-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    flex-wrap: wrap;
    font-size: 12px;
  }

  .ep-lbl {
    color: var(--muted);
    font-weight: 600;
  }

  .ep-row code {
    font-size: 11px;
    color: var(--text);
    background: var(--surface);
    padding: 3px 8px;
    border-radius: 6px;
    border: 1px solid var(--border);
    word-break: break-all;
  }

  .save-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding-top: 4px;
  }

  .brt-box {
    margin-top: 6px;
    padding-top: 12px;
    border-top: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .hw-source-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    flex-wrap: wrap;
    padding: 6px 10px;
    border-radius: 8px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .apk-ota-controls {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }

  .apk-ver-select {
    padding: 5px 9px;
    border-radius: 7px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    font-size: 12px;
    font-family: inherit;
    max-width: 280px;
  }

  .apk-shell-box {
    margin-top: 10px;
    padding: 11px 13px;
    border-radius: 10px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    flex-wrap: wrap;
  }

  .apk-shell-info {
    flex: 1 1 320px;
    min-width: 0;
  }

  .apk-ver-pill {
    display: inline-block;
    margin-left: 6px;
    padding: 2px 8px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--text);
    vertical-align: middle;
  }

  .ota-live-echo {
    padding: 8px 11px;
    border-radius: 8px;
    background: color-mix(in srgb, var(--accent) 11%, var(--surface));
    border: 1px solid color-mix(in srgb, var(--accent) 38%, var(--border));
    color: var(--text);
    font-size: 12.5px;
    line-height: 1.45;
  }

  .link-inline {
    background: none;
    border: none;
    padding: 0;
    margin-left: 6px;
    color: var(--accent);
    font: inherit;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    text-decoration: underline;
    text-underline-offset: 2px;
  }

  .brt-hdr {
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  .brt-slider {
    width: 100%;
    accent-color: var(--accent);
    cursor: pointer;
  }

  .brt-presets {
    display: grid;
    grid-template-columns: repeat(4, minmax(0, 1fr));
    gap: 8px;
  }

  .night-rules {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 12px 14px;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .night-rule-row {
    display: flex;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .rule-lbl {
    width: 42px;
    font-size: 12px;
    font-weight: 700;
    color: var(--text);
    flex-shrink: 0;
  }

  .off-item {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
  }

  .lock-gate {
    min-height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 24px;
  }

  .lock-card {
    max-width: 440px;
    width: 100%;
  }

  .lock-card .kicker {
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.14em;
    color: var(--accent);
    font-weight: 700;
  }

  .lock-card h2 {
    margin: 2px 0 4px;
    font-family: var(--font-serif);
    font-size: 24px;
  }

  .link-btn {
    border: 0;
    background: transparent;
    color: var(--accent);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    padding: 0;
  }

  @media (max-width: 900px) {
    .yard {
      padding: 14px 14px 92px;
    }

    .overview-grid {
      grid-template-columns: 1fr;
    }

    .kpis.kpis-4 {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }

    .yard-nav-right {
      width: 100%;
    }

    .theme-btn-lbl {
      display: none;
    }

    .yard-tabs {
      flex: 1;
      justify-content: space-between;
    }

    .yard-tabs button {
      flex: 1;
      justify-content: center;
      padding: 8px 10px;
    }
  }

  .card {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 20px;
    padding: 16px 18px;
    display: flex;
    flex-direction: column;
    gap: 12px;
    min-width: 0;
  }

  .panel-hdr {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
    padding-bottom: 10px;
    border-bottom: 1px solid var(--border);
  }

  .panel-hdr h2 {
    margin: 0;
    font-size: 12px;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--accent);
  }

  .panel-hdr span {
    font-size: 13px;
    color: var(--muted);
    font-weight: 600;
  }

  .hdr-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }

  .kpis {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
  }

  .kpi {
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 14px;
    padding: 12px;
  }

  .num {
    font-family: var(--serif);
    font-size: clamp(20px, 2.1vw, 28px);
    font-weight: 700;
    line-height: 1.05;
    white-space: nowrap;
    color: var(--accent);
  }

  .lbl {
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--muted);
    font-weight: 700;
    margin-top: 5px;
  }

  .sub-hdr {
    font-size: 12px;
    font-weight: 700;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--muted);
  }

  .chart {
    min-height: 100px;
    display: flex;
    align-items: flex-end;
    gap: 5px;
    padding-top: 6px;
  }

  .bar-col {
    flex: 1;
    height: 100px;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: flex-end;
    gap: 4px;
  }

  .bar {
    width: 100%;
    min-height: 4px;
    border-radius: 5px 5px 2px 2px;
    background: linear-gradient(180deg, var(--accent), rgba(74, 222, 128, 0.25));
  }

  .bar-lbl {
    font-size: 11px;
    color: var(--muted);
    font-weight: 600;
    height: 13px;
  }

  .streams {
    display: flex;
    flex-direction: column;
    gap: 7px;
  }

  .stream-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    padding: 9px 12px;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    font-size: 13px;
    font-weight: 600;
  }

  .stream-state {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    font-size: 12px;
  }

  .empty-note {
    font-size: 13px;
    color: var(--muted);
    padding: 4px 0;
  }

  .status-msg {
    font-size: 13px;
    font-weight: 600;
    color: var(--accent);
  }

  .status-msg.err {
    color: var(--danger);
  }

  .remote-grid {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .add-row {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .add-row .hour-sel {
    max-width: 100%;
  }

  .add-row input {
    flex: 1;
    min-width: 0;
    padding: 8px 12px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
  }

  .frame-tabs {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .frame-chip {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    min-height: 40px;
    padding: 7px 13px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
  }

  .frame-chip.active {
    border-color: var(--accent);
    background: rgba(74, 222, 128, 0.14);
  }

  .dot-sm {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: var(--muted);
    opacity: 0.45;
  }

  .dot-sm.on {
    background: #4ade80;
    opacity: 1;
  }

  .this-tag {
    font-size: 10px;
    padding: 1px 6px;
    border-radius: 999px;
    background: var(--accent);
    color: var(--accent-ink);
    text-transform: uppercase;
  }

  .settings {
    display: flex;
    flex-direction: column;
  }

  .setting-row {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px;
    padding: 10px 0;
    border-bottom: 1px solid var(--border);
  }

  .setting-row:last-child {
    border-bottom: none;
    padding-bottom: 0;
  }

  .st-title {
    font-weight: 700;
    font-size: 14px;
  }

  .inline-ext-link {
    margin-left: 8px;
    font-size: 12px;
    font-weight: 600;
    color: var(--accent);
    text-decoration: none;
  }

  .inline-ext-link:hover {
    text-decoration: underline;
  }

  .st-sub {
    font-size: 12px;
    color: var(--muted);
    margin-top: 2px;
  }

  .ctrl-group {
    display: flex;
    align-items: center;
    gap: 6px;
    flex-wrap: wrap;
  }

  .hour-sel {
    min-height: 38px;
    padding: 5px 10px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
    font-weight: 600;
    cursor: pointer;
  }

  .to-lbl {
    font-size: 12px;
    color: var(--muted);
  }

  .adv-toggle {
    width: 100%;
    min-height: 44px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
    padding: 10px 14px;
    border-radius: 12px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 13px;
    font-weight: 700;
    cursor: pointer;
    text-align: left;
  }

  .setting-row.col-row {
    flex-direction: column;
    align-items: stretch;
  }

  .row-top {
    display: flex;
    justify-content: space-between;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px;
  }

  .art-stack {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 4px;
  }

  .art-row {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 10px 12px;
    border-radius: 14px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    transition: border-color 0.15s ease, opacity 0.15s ease, transform 0.14s ease;
  }

  .art-main {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 12px;
    width: 100%;
  }

  .art-sub-opts {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    padding-top: 8px;
    padding-left: 26px;
    border-top: 1px solid var(--border);
  }

  .sub-opt-lbl {
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
  }

  .prop-chip {
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--muted);
    font-size: 12px;
    font-weight: 600;
    padding: 5px 11px;
    border-radius: 999px;
    cursor: pointer;
    transition: border-color 0.15s ease, background 0.15s ease, color 0.15s ease;
  }

  .prop-chip:hover {
    color: var(--text);
    border-color: var(--accent);
  }

  .prop-chip.active {
    background: color-mix(in srgb, var(--accent) 14%, transparent);
    border-color: var(--accent);
    color: var(--accent);
  }

  .prop-chip.live-only {
    opacity: 0.55;
    border-style: dashed;
  }

  .art-row[draggable='true'] {
    cursor: grab;
  }

  .art-row[draggable='true']:active {
    cursor: grabbing;
  }

  .art-row.is-primary {
    border-color: rgba(74, 222, 128, 0.55);
    background: rgba(74, 222, 128, 0.08);
  }

  .art-row.off {
    opacity: 0.52;
  }

  .art-row.dragging {
    opacity: 0.4;
  }

  .art-row.drag-over {
    border-color: var(--accent);
    transform: scale(1.01);
  }

  .art-left {
    display: flex;
    align-items: center;
    gap: 10px;
    min-width: 0;
  }

  .art-text {
    min-width: 0;
  }

  .art-title-line {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
  }

  .art-name {
    font-size: 14px;
    font-weight: 700;
  }

  .art-desc {
    font-size: 12px;
    color: var(--muted);
    margin-top: 2px;
  }

  .art-badge {
    font-size: 11px;
    font-weight: 700;
    padding: 2px 8px;
    border-radius: 999px;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--muted);
  }

  .art-badge.primary {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--accent-ink);
  }

  .art-right {
    display: flex;
    align-items: center;
    gap: 4px;
    flex-shrink: 0;
  }

  .prio-grip {
    color: var(--muted);
    font-size: 14px;
    letter-spacing: -1px;
    opacity: 0.65;
  }

  .prio-mv {
    min-width: 32px;
    min-height: 32px;
    border: none;
    background: transparent;
    color: var(--muted);
    font-size: 11px;
    cursor: pointer;
    border-radius: 8px;
  }

  .prio-mv:hover:not(:disabled) {
    color: var(--text);
    background: rgba(255, 255, 255, 0.08);
  }

  .prio-mv:disabled {
    opacity: 0.22;
    cursor: default;
  }

  .switch {
    position: relative;
    width: 44px;
    height: 26px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface);
    padding: 0;
    cursor: pointer;
    margin-left: 6px;
    transition: background 0.18s ease, border-color 0.18s ease;
  }

  .switch.on {
    background: var(--accent);
    border-color: var(--accent);
  }

  .switch:disabled {
    opacity: 0.55;
    cursor: default;
  }

  .switch-knob {
    position: absolute;
    top: 2px;
    left: 2px;
    width: 20px;
    height: 20px;
    border-radius: 50%;
    background: #fff;
    box-shadow: 0 1px 4px rgba(0, 0, 0, 0.35);
    transition: transform 0.18s ease;
  }

  .switch.on .switch-knob {
    transform: translateX(18px);
  }

  .qr-pair {
    display: flex;
    align-items: center;
    gap: 14px;
    padding: 12px 0;
    border-bottom: 1px solid var(--border);
    flex-wrap: wrap;
  }

  .qr-pair.top-qr {
    border-bottom: none;
    padding: 4px 0 0;
  }

  .url-lbl {
    font-size: 12px;
    font-weight: 700;
    color: var(--muted);
    flex-shrink: 0;
  }

  .qr-img {
    width: 92px;
    height: 92px;
    border-radius: 12px;
    background: #fff;
    padding: 4px;
    flex-shrink: 0;
  }

  .qr-meta {
    flex: 1;
    min-width: 200px;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .url-strip {
    display: flex;
    align-items: center;
    gap: 8px;
    padding: 4px 6px 4px 10px;
    border-radius: 11px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    min-width: 0;
  }

  .url-input {
    flex: 1;
    min-width: 0;
    background: transparent;
    border: none;
    color: var(--accent);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 12px;
    font-weight: 700;
    user-select: text;
    -webkit-user-select: text;
    cursor: text;
  }

  .copy-btn {
    flex-shrink: 0;
    padding: 6px 12px;
    font-size: 12px;
  }

  .wp-group {
    display: flex;
    align-items: center;
    gap: 6px;
    flex: 1;
    max-width: 310px;
    min-width: 200px;
  }

  .setting-row.col-row .wp-group {
    max-width: 100%;
    width: 100%;
    flex-wrap: wrap;
  }

  .reel-hold-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 8px;
    padding-top: 8px;
    border-top: 1px solid var(--border);
  }

  .mobile-preview-back {
    display: none;
    align-items: center;
    gap: 10px;
    margin-bottom: 10px;
  }

  .wp-input {
    flex: 1;
    min-width: 0;
    min-height: 38px;
    padding: 6px 10px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 12px;
    user-select: text;
    -webkit-user-select: text;
  }

  .danger-zone {
    margin-top: 12px;
    padding: 12px 14px;
    border-radius: 14px;
    border: 1px solid rgba(248, 113, 113, 0.35);
    background: rgba(248, 113, 113, 0.08);
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 10px;
    flex-wrap: wrap;
  }

  .action-btn.danger.armed {
    background: #dc2626;
    border-color: #dc2626;
    color: #fff;
  }

  .view-panel {
    width: 100%;
    margin-top: 8px;
    padding: 12px 14px;
    border-radius: 14px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .view-chips {
    display: flex;
    flex-wrap: wrap;
    gap: 8px;
  }

  .seg.seg-sm button {
    padding: 5px 11px;
    font-size: 12px;
    min-height: 30px;
  }

  .frames-layout {
    display: grid;
    grid-template-columns: minmax(0, 1fr) 292px;
    gap: 18px;
    align-items: start;
    max-width: 100%;
  }

  .frames-main {
    display: flex;
    flex-direction: column;
    gap: 18px;
    min-width: 0;
  }

  .preview-col {
    position: sticky;
    top: 18px;
    min-width: 0;
    width: 100%;
    max-width: 292px;
  }

  .preview-card {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding: 14px;
  }

  .preview-hdr {
    margin-bottom: 0;
  }

  .preview-hdr-right {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .preview-open {
    padding: 3px 9px;
    font-size: 11px;
    min-height: 26px;
    text-decoration: none;
  }

  .preview-stepper {
    display: flex;
    align-items: center;
    gap: 4px;
    padding: 3px;
    border-radius: 10px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .ps-arrow,
  .ps-play {
    border: 0;
    background: transparent;
    color: var(--text);
    width: 26px;
    height: 26px;
    border-radius: 7px;
    font-size: 15px;
    font-weight: 700;
    cursor: pointer;
    flex-shrink: 0;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .ps-arrow:hover:not(:disabled),
  .ps-play:hover {
    background: var(--surface);
  }

  .ps-arrow:disabled {
    opacity: 0.35;
    cursor: default;
  }

  .ps-play {
    font-size: 11px;
  }

  .ps-play.active {
    background: var(--accent);
    color: var(--accent-ink);
  }

  .ps-label,
  .ps-label-btn {
    flex: 1;
    min-width: 0;
    display: flex;
    align-items: baseline;
    justify-content: center;
    gap: 5px;
    font-size: 11.5px;
    font-weight: 700;
    color: var(--text);
    text-align: center;
  }

  .ps-label-btn {
    border: 0;
    background: transparent;
    padding: 3px 4px;
    border-radius: 6px;
    cursor: pointer;
  }

  .ps-label-btn:hover:not(:disabled) {
    background: var(--surface);
  }

  .ps-label-btn.readonly {
    cursor: default;
  }

  .ps-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .ps-label-btn small {
    color: var(--muted);
    font-weight: 600;
    font-size: 10.5px;
    flex-shrink: 0;
  }

  .yardception-max {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 4px;
    padding: 14px;
    text-align: center;
    color: #e9f5ef;
    font-size: 11px;
  }

  .ym-ico {
    font-size: 24px;
  }

  .preview-tabs {
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    gap: 6px;
  }

  .preview-tab {
    padding: 6px 8px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--muted);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
  }

  .preview-tab.active {
    background: var(--accent);
    border-color: var(--accent);
    color: var(--accent-ink);
  }

  .preview-bezel {
    padding: 6px;
    border-radius: 14px;
    background: #101312;
    border: 2px solid rgba(255, 255, 255, 0.12);
    box-shadow: 0 12px 28px rgba(0, 0, 0, 0.42);
  }

  .preview-stage {
    position: relative;
    width: 100%;
    aspect-ratio: 16 / 10;
    border-radius: 8px;
    overflow: hidden;
    background: #080a0b;
  }

  .preview-iframe {
    position: absolute;
    top: 0;
    left: 0;
    width: 1280px;
    height: 800px;
    border: 0;
    transform-origin: top left;
  }

  .preview-foot {
    font-size: 11px;
    color: var(--muted);
    text-align: center;
  }

  @media (max-width: 1040px) {
    .frames-layout {
      grid-template-columns: 1fr;
    }

    .preview-col {
      position: static;
      order: -1;
      max-width: 340px;
      margin: 0 auto;
    }

    .mobile-preview-back {
      display: flex;
    }

    .desktop-fleet-back {
      display: none;
    }
  }

  .badge-summary-bar {
    margin: 4px 0 16px;
  }

  .badge-prog-track {
    height: 8px;
    border-radius: 999px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    overflow: hidden;
  }

  .badge-prog-fill {
    height: 100%;
    border-radius: 999px;
    background: linear-gradient(90deg, var(--accent), #f5c451);
    transition: width 0.35s ease;
  }

  .badges-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 12px;
  }

  @media (max-width: 960px) {
    .badges-grid {
      grid-template-columns: repeat(2, minmax(0, 1fr));
    }
  }

  @media (max-width: 600px) {
    .badges-grid {
      grid-template-columns: 1fr;
    }
  }

  .badge-card {
    display: flex;
    gap: 12px;
    padding: 14px;
    border-radius: 16px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    opacity: 0.72;
    transition: opacity 0.2s ease, border-color 0.2s ease;
  }

  .badge-card.unlocked {
    opacity: 1;
    border-color: rgba(88, 214, 141, 0.45);
    background: linear-gradient(155deg, rgba(88, 214, 141, 0.09), var(--surface-2));
  }

  .badge-card.unlocked.tier-gold {
    border-color: rgba(245, 196, 81, 0.55);
    background: linear-gradient(155deg, rgba(245, 196, 81, 0.12), var(--surface-2));
  }

  .badge-emblem {
    width: 44px;
    height: 44px;
    border-radius: 13px;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--surface);
    border: 1px solid var(--border);
    color: var(--muted);
  }

  .badge-card.unlocked .badge-emblem {
    color: var(--accent);
    border-color: rgba(88, 214, 141, 0.4);
  }

  .badge-card.unlocked.tier-gold .badge-emblem {
    color: var(--gold);
    border-color: rgba(245, 196, 81, 0.5);
  }

  .badge-body {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .badge-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .badge-title {
    font-family: var(--serif);
    font-size: 16px;
    font-weight: 700;
    color: var(--text);
  }

  .badge-tier {
    font-size: 10px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    padding: 2px 7px;
    border-radius: 999px;
    background: var(--surface);
    color: var(--muted);
    flex-shrink: 0;
  }

  .badge-card.unlocked .badge-tier {
    background: rgba(88, 214, 141, 0.18);
    color: var(--accent);
  }

  .badge-card.unlocked.tier-gold .badge-tier {
    background: rgba(245, 196, 81, 0.22);
    color: var(--gold);
  }

  .badge-desc {
    font-size: 12px;
    color: var(--muted);
    line-height: 1.35;
  }

  .badge-meta {
    margin-top: 2px;
    font-size: 11.5px;
    font-weight: 600;
    color: var(--text);
    opacity: 0.85;
  }

  .badge-mini-bar {
    height: 4px;
    margin-top: 4px;
    border-radius: 999px;
    background: var(--surface);
    overflow: hidden;
  }

  .badge-mini-fill {
    height: 100%;
    border-radius: 999px;
    background: var(--accent);
  }

  .view-matrix-wrap {
    width: 100%;
    margin-top: 10px;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }

  .matrix-toggle {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 2px;
    border: none;
    background: transparent;
    color: var(--muted);
    font-size: 12.5px;
    font-weight: 700;
    cursor: pointer;
  }

  .matrix-toggle:hover {
    color: var(--text);
  }

  .matrix-box {
    margin-top: 8px;
    padding: 12px;
    border-radius: 14px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .matrix-table {
    display: grid;
    grid-template-columns: 88px repeat(auto-fit, minmax(56px, 1fr)) 86px;
    gap: 6px;
    align-items: center;
  }

  .mx-hdr {
    font-size: 10.5px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--muted);
    text-align: center;
  }

  .mx-hdr.mx-view {
    text-align: left;
  }

  .mx-row-lbl {
    font-size: 12.5px;
    font-weight: 700;
    color: var(--text);
  }

  .mx-cell {
    height: 32px;
    border-radius: 9px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: transparent;
    font-size: 13px;
    font-weight: 800;
    cursor: pointer;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .mx-cell.on {
    background: rgba(88, 214, 141, 0.18);
    border-color: var(--accent);
    color: var(--accent);
  }

  .mx-cell:disabled {
    opacity: 0.6;
    cursor: default;
  }

  .mx-mode {
    height: 32px;
    padding: 0 6px;
    border-radius: 9px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    font-size: 11.5px;
    font-weight: 600;
  }

  .matrix-foot {
    margin-top: 8px;
    text-align: right;
  }

  .fleet-wrap {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .fleet-hdr {
    display: flex;
    justify-content: space-between;
    align-items: flex-end;
    gap: 14px;
    flex-wrap: wrap;
  }

  .fleet-hdr h2 {
    margin: 0;
    font-family: var(--serif);
    font-size: 24px;
  }

  .fleet-hdr p {
    margin: 4px 0 0;
    font-size: 13px;
    color: var(--muted);
  }

  .fleet-add-card {
    padding: 14px 16px;
  }

  .fleet-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
    gap: 16px;
  }

  .fleet-card {
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 20px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    transition: border-color 0.15s ease, transform 0.15s ease;
  }

  .fleet-card:hover {
    border-color: rgba(88, 214, 141, 0.55);
    transform: translateY(-2px);
  }

  .fleet-card-top {
    border: none;
    background: transparent;
    padding: 12px 12px 0;
    cursor: pointer;
    text-align: left;
    width: 100%;
  }

  .fleet-mini-bezel {
    padding: 6px;
    border-radius: 14px;
    background: #0d100f;
    border: 2px solid rgba(255, 255, 255, 0.1);
  }

  .fleet-mini-stage {
    position: relative;
    width: 100%;
    aspect-ratio: 16 / 10;
    border-radius: 9px;
    overflow: hidden;
    background: #080a0b;
    container-type: inline-size;
  }

  .fleet-mini-iframe {
    position: absolute;
    top: 0;
    left: 0;
    width: 1280px;
    height: 800px;
    border: 0;
    transform-origin: top left;
    pointer-events: none;
  }

  .fms-overlay {
    position: absolute;
    top: 8px;
    left: 8px;
    right: 8px;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 6px;
    pointer-events: none;
  }

  .fms-pill {
    display: inline-flex;
    align-items: center;
    gap: 5px;
    font-size: 10.5px;
    font-weight: 700;
    padding: 3px 8px;
    border-radius: 999px;
    background: rgba(10, 14, 15, 0.72);
    color: #f3f1ec;
    backdrop-filter: blur(8px);
  }

  .fleet-title-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    font-family: var(--serif);
    font-size: 18px;
    line-height: 1.25;
    min-height: 24px;
    color: var(--text);
  }

  .fleet-name-wrap {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    min-width: 0;
    flex: 1 1 auto;
  }

  .fleet-name-text {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .fleet-name-wrap .dot-sm,
  .fleet-name-wrap .inline-rename-ico {
    flex-shrink: 0;
  }

  .fleet-badges {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    flex-shrink: 0;
  }

  .art-thumb {
    width: 48px;
    height: 48px;
    border-radius: 11px;
    background: var(--surface);
    border: 1px solid var(--border);
    overflow: hidden;
    flex-shrink: 0;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .art-thumb.paper {
    background: #f4eee1;
  }

  .art-thumb img {
    width: 100%;
    height: 100%;
    object-fit: contain;
    padding: 3px;
    box-sizing: border-box;
  }

  .art-thumb.cover img {
    object-fit: cover;
    padding: 0;
  }

  .pack-hint {
    color: var(--accent);
    opacity: 0.85;
  }

  .art-about {
    font-size: 11px;
    font-weight: 600;
    color: var(--muted);
    text-decoration: none;
    padding: 1px 6px;
    border-radius: 6px;
    border: 1px solid var(--border);
  }

  .art-about:hover {
    color: var(--text);
    border-color: var(--accent);
  }

  .art-body-wrap {
    width: 100%;
  }

  .art-body-wrap.inherited {
    opacity: 0.56;
    filter: saturate(0.65);
    pointer-events: none;
  }

  .art-body-wrap.inherited .art-about {
    pointer-events: auto;
  }

  .badge-patch {
    flex-shrink: 0;
    width: 54px;
    height: 54px;
    color: var(--muted);
    filter: drop-shadow(0 4px 10px rgba(0, 0, 0, 0.25));
  }

  .badge-patch .patch-bg {
    fill: var(--surface);
    stroke: var(--border);
    stroke-width: 2;
  }

  .badge-patch .patch-stitch {
    fill: none;
    stroke: rgba(255, 255, 255, 0.14);
    stroke-width: 1.3;
    stroke-dasharray: 3 3;
  }

  .badge-patch.unlocked.tier-bronze {
    color: #f4b183;
  }
  .badge-patch.unlocked.tier-bronze .patch-bg {
    fill: #2a1d16;
    stroke: #cd7f32;
  }
  .badge-patch.unlocked.tier-bronze .patch-stitch {
    stroke: rgba(244, 177, 131, 0.55);
  }

  .badge-patch.unlocked.tier-silver {
    color: #9ae6b4;
  }
  .badge-patch.unlocked.tier-silver .patch-bg {
    fill: #152820;
    stroke: #58d68d;
  }
  .badge-patch.unlocked.tier-silver .patch-stitch {
    stroke: rgba(88, 214, 141, 0.6);
  }

  .badge-patch.unlocked.tier-gold {
    color: #fde68a;
  }
  .badge-patch.unlocked.tier-gold .patch-bg {
    fill: #2d230d;
    stroke: #f5c451;
  }
  .badge-patch.unlocked.tier-gold .patch-stitch {
    stroke: rgba(245, 196, 81, 0.72);
  }

  .fms-badge {
    font-size: 10px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    padding: 2px 8px;
    border-radius: 999px;
    background: rgba(128, 128, 128, 0.22);
  }

  .fms-badge.kiosk {
    background: color-mix(in srgb, var(--accent) 16%, transparent);
    color: var(--accent);
    border: 1px solid color-mix(in srgb, var(--accent) 35%, transparent);
  }

  .fleet-mini-screen.paper .fms-badge.kiosk {
    background: rgba(29, 122, 71, 0.16);
    color: #1d7a47;
  }

  .fms-name {
    font-family: var(--serif);
    font-size: 22px;
    font-weight: 700;
    line-height: 1.1;
  }

  .fms-sub {
    font-size: 11.5px;
    opacity: 0.78;
  }

  .fleet-card-body {
    padding: 12px 14px 14px;
    display: flex;
    flex-direction: column;
    flex: 1 1 auto;
    gap: 8px;
  }

  .fleet-card-meta {
    display: flex;
    align-items: center;
    gap: 6px;
    min-height: 22px;
    min-width: 0;
  }

  .fleet-card-meta .st-sub {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .sync-pill {
    font-size: 11px;
    font-weight: 700;
    padding: 3px 9px;
    border-radius: 999px;
    background: rgba(88, 214, 141, 0.15);
    color: var(--accent);
    border: 1px solid rgba(88, 214, 141, 0.35);
    flex-shrink: 0;
  }

  .fleet-card-actions {
    margin-top: auto;
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
    padding-top: 10px;
    border-top: 1px solid var(--border);
  }

  .sm-btn {
    padding: 5px 10px;
    font-size: 12px;
    min-height: 30px;
  }

  .detail-top-bar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 10px;
  }

  .detail-left {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 10px;
    min-width: 0;
  }

  .detail-ident {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 15px;
  }

  .title-rename-btn {
    border: 1px solid transparent;
    background: transparent;
    color: var(--text);
    padding: 3px 8px;
    margin: -3px -4px;
    border-radius: 8px;
    font: inherit;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    transition: background 0.15s ease, border-color 0.15s ease;
  }

  .title-rename-btn:hover {
    background: var(--surface-2);
    border-color: var(--border);
  }

  .edit-pen {
    font-size: 13px;
    color: var(--muted);
    opacity: 0.78;
  }

  .title-rename-btn:hover .edit-pen {
    color: var(--accent);
    opacity: 1;
  }

  .inline-rename-ico {
    border: 0;
    background: transparent;
    color: var(--muted);
    padding: 2px 5px;
    border-radius: 6px;
    font-size: 13px;
    line-height: 1;
    cursor: pointer;
    opacity: 0.72;
  }

  .inline-rename-ico:hover {
    color: var(--accent);
    background: var(--surface-2);
    opacity: 1;
  }

  .inline-name-edit {
    display: inline-flex;
    align-items: center;
    gap: 7px;
    flex-wrap: wrap;
  }

  .inline-name-input {
    padding: 5px 10px;
    border-radius: 8px;
    border: 1px solid var(--accent);
    background: var(--surface-2);
    color: var(--text);
    font-size: 14px;
    font-weight: 700;
    min-width: 180px;
  }

  .saved-tag {
    font-size: 12px;
    font-weight: 700;
    color: var(--accent);
  }

  .auto-hw-pill {
    display: inline-flex;
    align-items: center;
    margin-left: 8px;
    padding: 2px 9px;
    border-radius: 999px;
    font-size: 11px;
    font-weight: 700;
    background: color-mix(in srgb, var(--accent) 18%, var(--surface-2));
    border: 1px solid color-mix(in srgb, var(--accent) 42%, var(--border));
    color: var(--accent);
    vertical-align: middle;
  }

  .detail-hw-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 14px;
    margin-top: 8px;
  }

  .detail-hw-col {
    padding: 11px 13px;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  @media (max-width: 720px) {
    .detail-hw-grid {
      grid-template-columns: 1fr;
    }
  }

  .sync-row {
    margin-top: 14px;
    padding-top: 14px;
    border-top: 1px solid var(--border);
    display: flex;
    align-items: center;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 10px;
  }

  .custom-pack-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
    margin-top: 10px;
  }

  .custom-pack-item {
    padding: 10px 12px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
  }

  .cp-head {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 8px;
    font-size: 13px;
  }

  .cp-meta {
    color: var(--text-muted);
    font-size: 12px;
  }

  .ignored-chip {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    padding: 4px 10px 4px 4px;
  }

  .ignored-thumb {
    width: 26px;
    height: 26px;
    border-radius: 999px;
    object-fit: cover;
    background: var(--surface-2);
    border: 1px solid var(--border);
    flex-shrink: 0;
  }

  .ignored-x {
    opacity: 0.65;
    font-size: 11px;
  }

  .push-pull-grid {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 10px;
    margin-bottom: 12px;
  }

  .pp-card {
    display: flex;
    align-items: center;
    gap: 14px;
    text-align: left;
    padding: 12px 14px;
    border-radius: 12px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    cursor: pointer;
    font-family: inherit;
    transition: border-color 0.15s, background 0.15s;
  }

  .pp-preview {
    width: 88px;
    height: 58px;
    flex-shrink: 0;
    display: block;
  }

  .pp-copy {
    min-width: 0;
    flex: 1;
  }

  .pp-card:hover {
    border-color: var(--accent);
  }

  .pp-card.active {
    border-color: var(--accent);
    background: rgba(74, 222, 128, 0.1);
  }

  .pp-title {
    font-size: 14px;
    font-weight: 700;
  }

  .pp-desc {
    margin-top: 3px;
    font-size: 12px;
    line-height: 1.4;
    color: var(--muted);
  }

  @media (max-width: 640px) {
    .push-pull-grid {
      grid-template-columns: 1fr;
    }
  }

  .eink-presets {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .preset-pill {
    padding: 5px 11px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--muted);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
    font-family: inherit;
  }

  .preset-pill.active {
    background: var(--accent);
    color: var(--accent-ink);
    border-color: transparent;
  }

  .fleet-eink-img {
    width: 100%;
    height: 100%;
    object-fit: contain;
    display: block;
    background: #eae5dc;
  }

  .eink-bezel {
    display: flex;
    align-items: center;
    justify-content: center;
    background: #141716;
  }

  .preview-eink-img {
    width: 100%;
    max-height: 360px;
    object-fit: contain;
    display: block;
    border-radius: 6px;
  }

  .fms-badge.eink {
    background: var(--surface-2);
    color: var(--text);
    border: 1px solid var(--border);
  }

  .preview-card {
    overflow: hidden;
  }

  .preview-card .panel-hdr {
    flex-wrap: wrap;
    gap: 8px;
  }

  .preview-hdr-right {
    min-width: 0;
    flex-wrap: wrap;
    justify-content: flex-end;
  }

  .preview-name {
    max-width: 140px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .eink-guide {
    margin-top: 10px;
    padding: 10px 12px;
    border-radius: 10px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .eink-code {
    margin: 0;
    padding: 8px 10px;
    border-radius: 8px;
    background: var(--bg);
    border: 1px solid var(--border);
    font-size: 11px;
    line-height: 1.45;
    overflow-x: auto;
    color: var(--text);
  }
</style>
