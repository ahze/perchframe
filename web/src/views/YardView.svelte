<script lang="ts">
  import { onDestroy } from 'svelte';
  import QRCode from 'qrcode';
  import {
    controlFrameHardware,
    deleteFrame,
    getPrecacheStatus,
    lockAdmin,
    refreshArtCache,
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
  import type { DisplayView, EInkDither, EInkFormat, FrameLayout, FrameProfile, MediaStyle, StateResponse, ThemeMode, ViewMode } from '../lib/types';
  import FrameBuilder from '../lib/components/FrameBuilder.svelte';
  import {
    effectiveDimKind,
    effectiveNightMode,
    effectiveWakeKind,
    formatClockMinutes,
    resolveNightWindow
  } from '../lib/night';
  import { FRAME_THEMES, YARD_THEMES, type YardThemeId } from '../lib/yardTheme';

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
    id: string;
    label: string;
    width: number;
    height: number;
    dither: EInkDither;
    format: EInkFormat;
    theme: ThemeMode;
  }> = [
    { id: 'trmnl', label: 'TRMNL 7.5" (800×480 · 1-bit PNG)', width: 800, height: 480, dither: '1bit', format: 'png', theme: 'paper' },
    { id: 'inky73s6', label: 'Inky 7.3" Spectra 6 (800×480 · Full Color PNG)', width: 800, height: 480, dither: '', format: 'png', theme: 'paper' },
    { id: 'inky133s6', label: 'Inky 13.3" Spectra 6 (1600×1200 · Full Color PNG)', width: 1600, height: 1200, dither: '', format: 'png', theme: 'paper' },
    { id: 'inky73', label: 'Inky 7.3" Legacy 7-Color (800×480 · Dithered)', width: 800, height: 480, dither: '7color', format: 'png', theme: 'paper' },
    { id: 'esp32', label: 'ESP32 / Waveshare (800×480 · 1-bit BMP)', width: 800, height: 480, dither: '1bit', format: 'bmp', theme: 'paper' },
    { id: 'kindle', label: 'Kindle / Portrait (800×1066 · 1-bit PNG)', width: 800, height: 1066, dither: '1bit', format: 'png', theme: 'paper' }
  ];

  type YardTab = 'overview' | 'frames' | 'badges' | 'integrations';

  interface Props {
    state: StateResponse;
    activeTab?: YardTab;
    selectedFrameId?: string;
    studioOpen?: boolean;
    studioSlideIdx?: number;
    yardTheme?: YardThemeId;
    onYardThemeChange?: (id: YardThemeId) => void;
    onTabChange?: (tab: YardTab) => void;
    onSelectFrame?: (id: string) => void;
    onStudioChange?: (open: boolean, slideIdx: number, push?: boolean) => void;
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
    onYardThemeChange,
    onTabChange,
    onSelectFrame,
    onStudioChange,
    onUpdateFrame,
    onReload,
    onOpenSetup
  }: Props = $props();

  let activeTab = $state<YardTab>('overview');
  let selectedFrameId = $state('');
  let detailFrameId = $state('');
  let detailDrawer = $state<'' | 'rename' | 'pair'>('');
  let einkSetupTab = $state<'trmnl' | 'pi' | 'esphome'>('trmnl');
  let einkHardwareOpen = $state(false);
  let frameBuilderOpen = $state(false);
  let frameBuilderSlideIdx = $state(0);
  let livePreviewSlideIdx = $state(0);
  let einkPreviewSlideIdx = $state(0);
  let einkPreviewAuto = $state(false);
  let selectedEInkPreset = $state('trmnl');
  let newFrameKind = $state<'push' | 'pull'>('push');
  let newFrameSyncFrom = $state('default');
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

  $effect(() => {
    detailFrameId = routeFrameId;
    if (routeFrameId) {
      selectedFrameId = routeFrameId;
      livePreviewSlideIdx = 0;
      einkPreviewSlideIdx = 0;
      einkPreviewAuto = false;
    }
  });

  $effect(() => {
    if (!einkPreviewAuto || editingFrame.device_type !== 'eink') return;
    const count = editingFrame.layout?.slides?.length ?? 0;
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

  $effect(() => {
    const cur = editingFrame.current;
    if (activeTab === 'frames' && detailFrameId && followLivePreview && cur && !cur.night) {
      if (cur.view === 'gallery' || cur.view === 'shadowbox' || cur.view === 'journal' || cur.view === 'species') {
        previewView = cur.view;
        postPreview({ type: 'perchframe_preview_view', view: cur.view, bird: cur.bird });
      }
    }
  });

  function frameKindLabel(f: FrameProfile): string {
    if (f.device_type === 'eink') return 'E-Ink';
    if (f.native_app) return 'Android Kiosk';
    if (f.id === 'default') return 'Default Fallback';
    return 'Live Display';
  }

  function frameSummary(f: FrameProfile): string {
    if (f.device_type === 'eink') {
      const dims = `${f.eink_width || 800}×${f.eink_height || 480}`;
      const d = f.eink_dither === '1bit' ? '1-bit B&W' : f.eink_dither === '7color' ? '7-color' : 'Full color';
      const fmt = (f.eink_format || 'png').toUpperCase();
      return `${dims} · ${d} · ${fmt}`;
    }
    const src = f.sync_from ? data.frames.find((x) => x.id === f.sync_from) : null;
    if (src) return `Synced with ${src.name}`;
    const th = FRAME_THEMES.find((t) => t.id === f.theme)?.label ?? 'Forest Dark';
    const vm = f.view_mode ?? (f.auto_cycle_views ? 'cycle' : 'single');
    const vw = vm === 'single' ? f.default_view : vm === 'random' ? 'Random Views' : 'Auto-Cycle';
    const art = f.inherit_artwork
      ? 'Yard Art'
      : f.media_mode === 'random'
        ? 'Random Art'
        : f.media_mode === 'rotate'
          ? `Rotate ${f.media_rotate_hours || 4}h`
          : STYLE_LABELS[f.media_style] ?? f.media_style;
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
          wallpanel_url: ''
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
    if (!targetId) {
      // Unlink: copy current effective settings from the linked source into this frame so nothing changes visually
      const src = editingFrame.sync_from ? data.frames.find((x) => x.id === editingFrame.sync_from) : null;
      if (src) {
        await patchFrame({
          ...src,
          id: editingFrame.id,
          name: editingFrame.name,
          wallpanel_url: editingFrame.wallpanel_url,
          sync_from: ''
        });
      } else {
        await patchFrame({ sync_from: '' });
      }
      return;
    }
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
  let brightnessVal = $state(200);
  let volumeVal = $state(50);
  let unlockInput = $state('');
  let unlockErr = $state('');
  let unlocking = $state(false);
  let newPinInput = $state('');
  let pinBusy = $state(false);
  let pinMsg = $state('');
  let pinErr = $state('');
  let qrDataUrl = $state('');
  let dragIdx = $state<number | null>(null);
  let dragOverIdx = $state<number | null>(null);
  let previewView = $state<DisplayView>('gallery');
  let previewStageW = $state(400);
  let previewIframeEl = $state<HTMLIFrameElement | null>(null);
  let cacheBusy = $state(false);
  let cacheDone = $state(false);
  let precacheStatus = $state<PrecacheStatus | null>(null);
  let precacheTimer: ReturnType<typeof setInterval> | null = null;
  let viewArtOpen = $state(false);
  let globalArtBusy = $state(false);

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
    const sample = data.species.find((s) => !s.is_critter);
    const name = sample?.common_name || 'Northern Cardinal';
    const sci = sample?.scientific_name || 'Cardinalis cardinalis';
    const slug = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '') || 'northern-cardinal';
    const q = new URLSearchParams({ name, sci, style: st, order: `${st},photo`, w: '160' });
    return `/api/photo/${slug}.jpg?${q.toString()}`;
  }

  function speciesThumbUrl(name: string): string {
    const slug = name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '') || 'bird';
    const order = [...globalEnabledPacks, 'photo'].join(',');
    const q = new URLSearchParams({ name, style: globalEnabledPacks[0] ?? 'photo', order, w: '96' });
    return `/api/photo/${slug}.jpg?${q.toString()}`;
  }

  let globalEnabledPacks = $derived<MediaStyle[]>(
    data.settings.enabled_media && data.settings.enabled_media.length > 0
      ? data.settings.enabled_media
      : ['paperbirb', 'classic', 'illustrated', 'photo']
  );

  async function updateGlobalArtwork(partial: Partial<typeof data.settings>) {
    globalArtBusy = true;
    cmdError = '';
    try {
      await saveSettings({ ...data.settings, ...partial });
      onReload();
    } catch (e) {
      cmdError = e instanceof Error ? e.message : 'Failed to save global artwork setting';
    } finally {
      globalArtBusy = false;
    }
  }

  function toggleGlobalPack(st: MediaStyle) {
    const cur = [...globalEnabledPacks];
    const has = cur.includes(st);
    if (has && cur.length <= 1) return;
    const next = has ? cur.filter((x) => x !== st) : [...cur, st];
    void updateGlobalArtwork({ enabled_media: next, media_style: next[0] });
  }

  function moveGlobalPack(idx: number, delta: -1 | 1) {
    const cur = [...globalEnabledPacks];
    const target = idx + delta;
    if (target < 0 || target >= cur.length) return;
    [cur[idx], cur[target]] = [cur[target], cur[idx]];
    void updateGlobalArtwork({ enabled_media: cur, media_style: cur[0] });
  }

  let globalOrderedPacks = $derived<MediaStyle[]>([
    ...globalEnabledPacks,
    ...(['paperbirb', 'classic', 'illustrated', 'photo'] as MediaStyle[]).filter((s) => !globalEnabledPacks.includes(s))
  ]);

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
    if (activeTab === 'frames' && previewIframeEl) {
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

  function allOrderedStyles(f: FrameProfile): MediaStyle[] {
    const enabled = currentPriority(f);
    const rest = ALL_STYLES.filter((st) => !enabled.includes(st));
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

  let effectiveFrameId = $derived(
    selectedFrameId && data.frames.some((f) => f.id === selectedFrameId) ? selectedFrameId : data.frame_id
  );

  let serverFrame = $derived<FrameProfile>(
    data.frames.find((f) => f.id === effectiveFrameId) ?? data.frame
  );

  let editingFrame = $derived<FrameProfile>(
    draftFrame && draftFrame.id === serverFrame.id ? draftFrame : serverFrame
  );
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
  let onlineFrameCount = $derived(data.frames.filter((f) => f.online).length);
  let originUrl = $derived(typeof window !== 'undefined' ? window.location.origin : 'http://perchframe:8082');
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
    const key = `${st.frigate_url ?? ''}|${st.frigate_cameras ?? ''}|${st.ingest_token ?? ''}|${st.alert_webhook_url ?? ''}|${st.alert_on_life_bird ?? true}|${st.alert_on_rare ?? true}`;
    if (key !== lastIntKey) {
      lastIntKey = key;
      frigateUrl = st.frigate_url ?? '';
      frigateCameras = st.frigate_cameras ?? '';
      ingestToken = st.ingest_token ?? '';
      alertWebhookUrl = st.alert_webhook_url ?? '';
      alertLifeBird = st.alert_on_life_bird ?? true;
      alertRareBird = st.alert_on_rare ?? true;
    }
  });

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
    return id === 'default' ? origin : `${origin}/?frame=${encodeURIComponent(id)}`;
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
  let previewUrl = $derived(`/gallery?frame=${encodeURIComponent(editingFrame.id)}&preview=1`);
  let isInheritedArt = $derived(Boolean(editingFrame.inherit_artwork));
  let dispArtMode = $derived(isInheritedArt ? (data.settings.default_media_mode ?? 'priority') : editingFrame.media_mode);
  let dispRotateHrs = $derived(isInheritedArt ? (data.settings.default_media_rotate_hours || 4) : (editingFrame.media_rotate_hours || 4));
  let dispArtOrder = $derived(
    isInheritedArt ? globalEnabledPacks : allOrderedStyles(editingFrame).filter((st) => globalEnabledPacks.includes(st))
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
    const dimK = editingFrame.night_dim_kind ?? 'sun';
    const wakeK = editingFrame.night_wake_kind ?? 'sun';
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
    if (!trimmed || trimmed === editingFrame.name) return;
    const ok = await patchFrame({ name: trimmed });
    if (ok) {
      renameSaved = true;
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
      const payload: FrameProfile = isPull
        ? {
            ...data.frame,
            id: name,
            name,
            sync_from: '',
            wallpanel_url: '',
            device_type: 'eink',
            eink_width: 800,
            eink_height: 480,
            eink_dither: '1bit',
            eink_format: 'png',
            theme: 'paper',
            media_style: 'paperbirb',
            media_priority: ['paperbirb', 'illustrated', 'photo'],
            inherit_artwork: true,
            has_audio: false,
            chime: false
          }
        : {
            ...data.frame,
            id: name,
            name,
            sync_from: newFrameSyncFrom || '',
            wallpanel_url: '',
            device_type: ''
          };
      const created = await saveFrame(payload, true);
      newFrameName = '';
      newFrameSyncFrom = '';
      newFrameKind = 'push';
      addingFrame = false;
      selectFrame(created.id);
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

  async function remoteCmd(action: 'view' | 'reload' | 'night' | 'wake', view?: string) {
    cmdError = '';
    try {
      await sendFrameCommand(editingFrame.id, action, view);
      cmdNote = `Sent "${view || action}" to ${editingFrame.name}`;
      if (cmdTimer) clearTimeout(cmdTimer);
      cmdTimer = setTimeout(() => (cmdNote = ''), 2400);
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
    unlocking = true;
    unlockErr = '';
    try {
      await unlockAdmin(unlockInput);
      unlockInput = '';
      onReload();
    } catch (e) {
      unlockErr = e instanceof Error ? e.message : 'Incorrect passcode';
    } finally {
      unlocking = false;
    }
  }

  async function handleLock() {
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
          <span>{onlineFrameCount}/{data.frames.length} {data.frames.length === 1 ? 'display' : 'displays'} live</span>
          {#if data.has_pin && data.admin_unlocked}
            <span class="sep">·</span>
            <button type="button" class="link-btn" onclick={handleLock}>Lock Caretaker</button>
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
            {#if data.has_pin && !data.admin_unlocked}🔒 {/if}Frames <span class="tab-count">{data.frames.length}</span>
          </button>
          <button
            role="tab"
            aria-selected={activeTab === 'integrations'}
            class:active={activeTab === 'integrations'}
            onclick={() => setTab('integrations')}
          >
            {#if data.has_pin && !data.admin_unlocked}🔒 {/if}Settings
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

    {#if data.has_pin && !data.admin_unlocked && (activeTab === 'frames' || activeTab === 'integrations')}
      <div class="lock-gate">
        <div class="card lock-card">
          <div class="kicker">Caretaker Settings</div>
          <h2>Unlock {data.title}</h2>
          <p class="st-sub">Keep frame layouts and backyard setup safe from accidental taps. Everyone can still enjoy Today, birds, badges, and audio without a passcode.</p>
          <div class="wp-group">
            <input
              class="wp-input"
              type="password"
              placeholder="Caretaker passcode"
              bind:value={unlockInput}
              onkeydown={(e) => e.key === 'Enter' && handleUnlock()}
            />
            <button class="action-btn primary" disabled={unlocking || !unlockInput.trim()} onclick={handleUnlock}>
              {unlocking ? 'Unlocking...' : 'Unlock'}
            </button>
          </div>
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

          <div class="card">
            <div class="panel-hdr">
              <h2>Live Microphones</h2>
              <span>{activeStreamCount}/{data.streams.length} live</span>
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
                <div class="empty-note">No go2rtc microphone streams configured yet.</div>
              {/each}
            </div>
          </div>
        </div>

        <div class="col">
          <div class="card">
            <div class="panel-hdr">
              <h2>Quick Frame Control</h2>
              <button class="action-btn" onclick={() => setTab('frames')}>Configure →</button>
            </div>

            <div class="frame-tabs">
              {#each data.frames as f (f.id)}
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
                      Hardware via PerchFrame Android App
                    {:else}
                      Hardware via WallPanel ({editingFrame.wallpanel_url?.replace(/^https?:\/\//i, '')})
                    {/if}
                  </span>
                  {#if !editingFrame.native_app && editingFrame.wallpanel_url}
                    <button type="button" class="link-inline" onclick={openFrameAdvanced}>Change / Clear →</button>
                  {/if}
                </div>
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
                Brightness, volume &amp; Screen Off require an Android WallPanel or Fully Kiosk address on this frame —
                <button
                  type="button"
                  class="link-btn"
                  onclick={() => {
                    setTab('frames');
                    advancedOpen = true;
                  }}
                >
                  Set up →
                </button>
              </div>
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
                  <div class="num">{Math.round(data.weather.temp_f)}°F</div>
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
                    <div class="pp-desc">Low-power display that wakes up periodically to fetch a static bird image (TRMNL, Inky, ESP32, Kindle).</div>
                  </div>
                </button>
              </div>
              <div class="add-row">
                <input
                  type="text"
                  bind:value={newFrameName}
                  placeholder={newFrameKind === 'pull' ? 'e.g. Desk TRMNL or Hallway Inky' : "e.g. Kitchen Frame or Living Room TV"}
                  onkeydown={(e) => e.key === 'Enter' && createNewFrame()}
                />
                {#if newFrameKind === 'push'}
                  <select class="hour-sel" aria-label="Link settings to existing frame" bind:value={newFrameSyncFrom}>
                    <option value="">Independent settings</option>
                    {#each data.frames.filter((x) => !x.sync_from && x.device_type !== 'eink') as src (src.id)}
                      <option value={src.id}>Link to {src.name}</option>
                    {/each}
                  </select>
                {/if}
                <button class="action-btn primary" onclick={createNewFrame}>Create</button>
              </div>
            </div>
          {/if}

          {#if cmdError || cmdNote}
            <div class="status-msg" class:err={Boolean(cmdError)} style="margin-bottom:12px">{cmdError || cmdNote}</div>
          {/if}

          <div class="fleet-grid">
            {#each [...data.frames].sort((a, b) => Number(Boolean(b.native_app)) - Number(Boolean(a.native_app)) || Number(Boolean(b.online)) - Number(Boolean(a.online))) as f (f.id)}
              {@const followers = data.frames.filter((x) => x.sync_from === f.id)}
              {@const effView = f.current?.view && (f.current.view === 'gallery' || f.current.view === 'shadowbox' || f.current.view === 'journal' || f.current.view === 'species') ? f.current.view : f.default_view}
              {@const cardSrc = `/${effView}?frame=${encodeURIComponent(f.id)}&preview=1${f.current?.bird ? `&bird=${encodeURIComponent(f.current.bird)}` : ''}`}
              {@const isOnline = Boolean(f.online || f.id === data.frame_id)}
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
                      <span class="dot-sm" class:on={isOnline}></span>
                      <strong>{f.name}</strong>
                    </span>
                    <span class="fleet-badges">
                      <span class="fms-badge" class:kiosk={f.native_app} class:eink={f.device_type === 'eink'}>{frameKindLabel(f)}</span>
                      {#if f.id === data.frame_id}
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
                      <button class="action-btn sm-btn" onclick={() => sendCardCmd(f.id, f.name, 'wake')}>Wake</button>
                      <button class="action-btn sm-btn" onclick={() => sendCardCmd(f.id, f.name, 'night')}>Night</button>
                      <button class="action-btn sm-btn" onclick={() => cloneFrame(f)}>Clone</button>
                    </div>
                    <button class="action-btn primary sm-btn" onclick={() => selectFrame(f.id)}>Configure →</button>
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
                <button type="button" class="action-btn sm-btn" onclick={backToFleet}>← All Frames</button>
                <div class="detail-ident">
                  <span class="dot-sm" class:on={editingFrame.online}></span>
                  <strong>{editingFrame.name}</strong>
                  <span class="fms-badge" class:kiosk={editingFrame.native_app} class:eink={editingFrame.device_type === 'eink'}>{frameKindLabel(editingFrame)}</span>
                </div>
                <div class="ctrl-group">
                  {#if editingFrame.device_type !== 'eink'}
                    <button class="action-btn sm-btn" onclick={() => remoteCmd('wake')}>Wake</button>
                    <button class="action-btn sm-btn" onclick={() => remoteCmd('night')}>Night</button>
                    <button class="action-btn sm-btn" onclick={() => remoteCmd('reload')}>Reload</button>
                  {/if}
                  <button
                    class="action-btn sm-btn"
                    class:primary={detailDrawer === 'rename'}
                    onclick={() => (detailDrawer = detailDrawer === 'rename' ? '' : 'rename')}
                  >
                    Rename
                  </button>
                  <button
                    class="action-btn sm-btn"
                    class:primary={detailDrawer === 'pair'}
                    onclick={() => {
                      detailDrawer = detailDrawer === 'pair' ? '' : 'pair';
                      qrOpen = detailDrawer === 'pair' && editingFrame.device_type !== 'eink';
                    }}
                  >
                    {editingFrame.device_type === 'eink' ? 'Pull URL' : 'Pair / QR'}
                  </button>
                  <button class="action-btn sm-btn" onclick={() => cloneFrame(editingFrame)}>Clone</button>
                </div>
              </div>

              {#if cmdError || cmdNote}
                <div class="status-msg" class:err={Boolean(cmdError)} style="margin-top:10px">{cmdError || cmdNote}</div>
              {/if}

              {#if detailDrawer === 'rename'}
                <div class="url-strip" style="margin-top:12px">
                  <span class="url-lbl">Name:</span>
                  <input
                    class="url-input"
                    type="text"
                    bind:value={renameInput}
                    aria-label="Frame display name"
                    onkeydown={(e) => e.key === 'Enter' && saveFrameName()}
                  />
                  <button
                    class="action-btn copy-btn primary"
                    disabled={!renameInput.trim() || renameInput.trim() === editingFrame.name}
                    onclick={saveFrameName}
                  >
                    {renameSaved ? 'Saved ✓' : 'Save'}
                  </button>
                </div>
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
                      <button type="button" class:active={einkSetupTab === 'trmnl'} onclick={() => (einkSetupTab = 'trmnl')}>TRMNL BYOS</button>
                      <button type="button" class:active={einkSetupTab === 'pi'} onclick={() => (einkSetupTab = 'pi')}>Raspberry Pi / Inky</button>
                      <button type="button" class:active={einkSetupTab === 'esphome'} onclick={() => (einkSetupTab = 'esphome')}>ESPHome</button>
                    </div>
                    {#if einkSetupTab === 'trmnl'}
                      <p class="st-sub" style="margin:0">
                        In TRMNL Wi-Fi setup → <strong>Advanced → Custom Server URI</strong>, enter <code>{originUrl}</code> (no trailing slash). Your TRMNL auto-registers via <code>/api/setup</code> and polls <code>/api/display</code>.
                      </p>
                    {:else if einkSetupTab === 'pi'}
                      <p class="st-sub" style="margin:0 0 6px">1-Click Raspberry Pi + Pimoroni Inky installer (ETag caching + 15m cron):</p>
                      <pre class="eink-code"><code>curl -fsSL "{originUrl}/api/frames/{editingFrame.id}/setup.sh" | sudo bash</code></pre>
                    {:else}
                      <pre class="eink-code"><code>online_image:
  - url: "{shareUrl(editingFrame.id)}"
    id: perchframe_img
    format: {editingFrame.eink_format === 'bmp' ? 'BMP' : 'PNG'}
    type: {editingFrame.eink_dither === '1bit' ? 'BINARY' : 'RGB565'}
    update_interval: 15min</code></pre>
                    {/if}
                  </div>
                {:else}
                  <div class="qr-pair top-qr">
                    {#if qrDataUrl}
                      <img class="qr-img" src={qrDataUrl} alt={`QR code for ${editingFrame.name}`} />
                    {/if}
                    <div class="qr-meta">
                      <div class="st-title">Scan to open {editingFrame.name}</div>
                      <div class="st-sub">Point a tablet or phone camera at this code to pair it instantly.</div>
                    </div>
                  </div>
                {/if}
              {/if}

              <div class="sync-row">
                <div>
                  <div class="st-title">Display Settings Source</div>
                  <div class="st-sub">
                    {#if linkedSource}
                      Following <strong>{linkedSource.name}</strong> — Reel &amp; Bird Artwork stay in sync while Theme, UI Scale, Critters, Night Schedule &amp; Kiosk stay independent.
                    {:else if linkedFollowers.length > 0}
                      Changes to Reel &amp; Bird Artwork here automatically sync to <strong>{linkedFollowers.map((x) => x.name).join(', ')}</strong>.
                    {:else if editingFrame.id === 'default'}
                      This is your Yard's Default Frame — other room displays can follow it.
                    {:else}
                      Follow Default Frame so you only design your Reel once, or switch to Custom for this room.
                    {/if}
                  </div>
                </div>
                <div class="ctrl-group">
                  {#if editingFrame.id !== 'default'}
                    <div class="seg">
                      <button
                        type="button"
                        class:active={Boolean(linkedSource)}
                        onclick={() => !linkedSource && linkFrameTo('default')}
                      >
                        Follow Default
                      </button>
                      <button
                        type="button"
                        class:active={!linkedSource}
                        onclick={() => linkedSource && linkFrameTo('')}
                      >
                        Custom
                      </button>
                    </div>
                  {/if}
                  {#if linkedSource}
                    <button type="button" class="action-btn primary sm-btn" onclick={() => selectFrame(linkedSource.id)}>
                      Edit {linkedSource.name} →
                    </button>
                  {:else if editingFrame.id !== 'default' && data.frames.filter((x) => x.id !== editingFrame.id && x.id !== 'default' && !x.sync_from).length > 0}
                    <select
                      class="hour-sel"
                      aria-label="Follow another frame"
                      value={editingFrame.sync_from ?? ''}
                      onchange={(e) => linkFrameTo((e.currentTarget as HTMLSelectElement).value)}
                    >
                      <option value="">Custom for this room</option>
                      {#each data.frames.filter((x) => x.id !== editingFrame.id && !x.sync_from) as src (src.id)}
                        <option value={src.id}>Follow {src.name}</option>
                      {/each}
                    </select>
                  {/if}
                </div>
              </div>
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
            <div class="st-sub">Pick a panel and click Apply to load recommended settings</div>
          </div>
          <div class="ctrl-group">
            <select class="hour-sel" aria-label="E-Ink hardware preset" bind:value={selectedEInkPreset}>
              {#each EINK_PRESETS as p}
                <option value={p.id}>{p.label}</option>
              {/each}
            </select>
            <button
              type="button"
              class="action-btn primary sm-btn"
              onclick={() => {
                const p = EINK_PRESETS.find((x) => x.id === selectedEInkPreset);
                if (p) {
                  patchFrame({
                    eink_width: p.width,
                    eink_height: p.height,
                    eink_dither: p.dither,
                    eink_format: p.format,
                    theme: p.theme
                  });
                }
              }}
            >
              Apply
            </button>
          </div>
        </div>
        <div class="setting-row">
          <div>
            <div class="st-title">Resolution (px)</div>
            <div class="st-sub">Match your panel's native pixel dimensions (200–1600)</div>
          </div>
          <div class="ctrl-group">
            <input type="number" class="hour-sel" style="width:86px" min="200" max="1600" aria-label="E-Ink width" value={editingFrame.eink_width || 800} onchange={(e) => patchFrame({ eink_width: Math.max(200, Math.min(1600, Number((e.currentTarget as HTMLInputElement).value) || 800)) })} />
            <span class="st-sub">×</span>
            <input type="number" class="hour-sel" style="width:86px" min="200" max="1600" aria-label="E-Ink height" value={editingFrame.eink_height || 480} onchange={(e) => patchFrame({ eink_height: Math.max(200, Math.min(1600, Number((e.currentTarget as HTMLInputElement).value) || 480)) })} />
          </div>
        </div>
        <div class="setting-row">
          <div>
            <div class="st-title">Color &amp; Dithering</div>
            <div class="st-sub">Use Full Color for Pimoroni Spectra 6 Python driver, or 1-bit / 7-Color for raw panels</div>
          </div>
          <div class="seg">
            <button type="button" class:active={editingFrame.eink_dither === '1bit'} onclick={() => patchFrame({ eink_dither: '1bit' })}>1-bit B&amp;W</button>
            <button type="button" class:active={editingFrame.eink_dither === '7color'} onclick={() => patchFrame({ eink_dither: '7color' })}>7-Color</button>
            <button type="button" class:active={!editingFrame.eink_dither} onclick={() => patchFrame({ eink_dither: '' })}>Full Color</button>
          </div>
        </div>
        <div class="setting-row">
          <div>
            <div class="st-title">Image Format</div>
            <div class="st-sub">PNG for TRMNL / Inky / Pi; uncompressed BMP for lightweight ESP32 firmware</div>
          </div>
          <div class="seg">
            <button type="button" class:active={(editingFrame.eink_format || 'png') === 'png'} onclick={() => patchFrame({ eink_format: 'png' })}>PNG</button>
            <button type="button" class:active={editingFrame.eink_format === 'bmp'} onclick={() => patchFrame({ eink_format: 'bmp' })}>BMP</button>
          </div>
        </div>
        <div class="setting-row">
          <div>
            <div class="st-title">Refresh Interval</div>
            <div class="st-sub">How often TRMNL or Raspberry Pi pulls a fresh image (slows to 1h during Night Schedule)</div>
          </div>
          <div class="seg">
            <button type="button" class:active={(editingFrame.eink_refresh_sec || 900) === 900} onclick={() => patchFrame({ eink_refresh_sec: 900 })}>15m</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 1800} onclick={() => patchFrame({ eink_refresh_sec: 1800 })}>30m</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 3600} onclick={() => patchFrame({ eink_refresh_sec: 3600 })}>1h</button>
            <button type="button" class:active={editingFrame.eink_refresh_sec === 7200} onclick={() => patchFrame({ eink_refresh_sec: 7200 })}>2h</button>
          </div>
        </div>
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
        {@const einkActiveCount = reelSlides.filter((sl) => (!sl.kind || sl.kind === 'custom') && !sl.disabled).length}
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
                    {reelSlides.length} {reelSlides.length === 1 ? 'slide' : 'slides'}
                    {#if reelSlides.length > 1}
                      · {editingFrame.layout?.order === 'random' ? 'plays in random order' : 'plays in sequence'}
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
              {#if hasCustomReel && editingFrame.device_type !== 'eink' && reelSlides.length > 1}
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
                  <button
                    type="button"
                    class="prop-chip"
                    class:active={!sl.disabled && !isLiveOnly}
                    class:live-only={isLiveOnly}
                    title={isLiveOnly ? 'Interactive views (Shadowbox, Journal, Species) are for web/tablet screens and are skipped on static E-Ink images' : undefined}
                    onclick={() => openStudio(idx)}
                  >
                    {#if isLiveOnly}
                      — #{idx + 1} {sl.name || `Slide ${idx + 1}`} (not on E-Ink)
                    {:else}
                      {sl.disabled ? '○' : '✓'} #{idx + 1} {sl.name || `Slide ${idx + 1}`}{!sl.disabled && editingFrame.device_type !== 'eink' ? ` · ${sl.duration_sec || 30}s` : ''}
                    {/if}
                  </button>
                {/each}
              </div>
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
            </div>
          {/if}
        </div>
        {/if}

        <div class="setting-row col-row">
          <div>
            <div class="st-title">Theme</div>
            <div class="st-sub">
              {editingFrame.device_type === 'eink'
                ? 'Light palettes render with crisp paper backgrounds on E-Ink; dark palettes invert'
                : 'Choose a color palette for this display'}
            </div>
          </div>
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
              <div class="st-title">Bird Artwork</div>
              <div class="st-sub">
                {#if editingFrame.inherit_artwork}
                  Following Yard Library ({globalEnabledPacks.map((s) => SHORT_STYLE_LABELS[s]).join(', ')} · {data.settings.default_media_mode === 'random' ? 'Random' : data.settings.default_media_mode === 'rotate' ? `Every ${data.settings.default_media_rotate_hours || 4}h` : 'Ordered'})
                {:else if editingFrame.media_mode === 'rotate'}
                  {@const actStyle = editingFrame.active_media_style ?? (editingFrame.id === data.frame_id ? data.active_media_style : undefined)}
                  {@const rotMin = editingFrame.media_rotate_in_min ?? (editingFrame.id === data.frame_id ? data.media_rotate_in_min : undefined)}
                  {#if actStyle}
                    Now showing {STYLE_LABELS[actStyle]}{rotMin ? ` · switches in ${formatMins(rotMin)}` : ''} · drag to set fallback order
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
              <div class="seg seg-sm">
                <button class:active={Boolean(editingFrame.inherit_artwork)} onclick={() => patchFrame({ inherit_artwork: true })}>Follow Yard</button>
                <button class:active={!editingFrame.inherit_artwork} onclick={() => patchFrame({ inherit_artwork: false })}>Custom</button>
              </div>
              {#if editingFrame.inherit_artwork}
                <button type="button" class="action-btn sm-btn" onclick={() => setTab('integrations')}>
                  Edit Yard Defaults →
                </button>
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

          <div class="art-body-wrap" class:inherited={isInheritedArt} aria-disabled={isInheritedArt}>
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
              {@const enabledList = isInheritedArt ? globalEnabledPacks : currentPriority(editingFrame)}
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
                      <span class="prio-grip" aria-hidden="true">⋮⋮</span>
                    {/if}
                    <div class="art-thumb" class:paper={st === 'classic' || st === 'illustrated'} class:cover={st === 'photo'}>
                      <img src={packThumbUrl(st)} alt={STYLE_LABELS[st]} loading="lazy" />
                    </div>
                    <div class="art-text">
                      <div class="art-title-line">
                        <span class="art-name">{STYLE_LABELS[st]}</span>
                        <a
                          class="art-about"
                          href={PACK_ABOUT[st].url}
                          target="_blank"
                          rel="noreferrer"
                          onclick={(e) => e.stopPropagation()}
                        >
                          {PACK_ABOUT[st].label}
                        </a>
                        {#if !isRotate && dispArtMode !== 'random' && enabled}
                          <span class="art-badge" class:primary={enabledIdx === 0}>
                            {enabledIdx === 0 ? 'Primary' : `Fallback ${enabledIdx}`}
                          </span>
                        {:else if isActiveNow}
                          <span class="art-badge primary">Active Now</span>
                        {/if}
                      </div>
                      <div class="art-desc">{STYLE_DESCS[st]} · <span class="pack-hint">{PACK_HINT[st]}</span></div>
                    </div>
                  </div>

                  <div class="art-right">
                    {#if canDrag && enabledList.length > 1}
                      <button
                        type="button"
                        class="prio-mv"
                        disabled={enabledIdx === 0}
                        aria-label={`Move ${STYLE_LABELS[st]} up`}
                        onclick={() => movePriority(enabledIdx, -1)}
                      >
                        ▲
                      </button>
                      <button
                        type="button"
                        class="prio-mv"
                        disabled={enabledIdx === enabledList.length - 1}
                        aria-label={`Move ${STYLE_LABELS[st]} down`}
                        onclick={() => movePriority(enabledIdx, 1)}
                      >
                        ▼
                      </button>
                    {/if}
                    <button
                      type="button"
                      role="switch"
                      aria-checked={enabled}
                      aria-label={`${enabled ? 'Disable' : 'Enable'} ${STYLE_LABELS[st]}`}
                      class="switch"
                      class:on={enabled}
                      disabled={enabled && enabledList.length <= 1}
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
                      onclick={() => togglePropLayer('natural')}
                    >
                      {hasNaturalProps ? '✓ ' : ''}Natural &amp; Weather
                    </button>
                    <button
                      type="button"
                      class="prop-chip"
                      class:active={hasFunProps}
                      aria-pressed={hasFunProps}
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
        </div>
        {/if}
      </div>
    </div>

    <div class="card">
      <div class="panel-hdr">
        <h2>{editingFrame.device_type === 'eink' ? 'Critters' : 'Kiosk, Audio & Critters'}</h2>
        <span>{editingFrame.name}</span>
      </div>

      <div class="settings">
        {#if editingFrame.device_type !== 'eink'}
        <div class="setting-row">
          <div>
            <div class="st-title">Speaker / Audio</div>
            <div class="st-sub">Hide Play Call &amp; chime controls on speakerless frames</div>
          </div>
          <div class="seg">
            <button class:active={editingFrame.has_audio !== false} onclick={() => patchFrame({ has_audio: true })}>Has Audio</button>
            <button class:active={editingFrame.has_audio === false} onclick={() => patchFrame({ has_audio: false, chime: false })}>No Audio</button>
          </div>
        </div>
        {/if}

        <div class="setting-row">
          <div>
            <div class="st-title">Non-Bird Detections</div>
            <div class="st-sub">Coyotes, squirrels &amp; frogs heard by BirdNET-Go</div>
          </div>
          <div class="seg">
            <button class:active={editingFrame.critter_mode === 'hide'} onclick={() => patchFrame({ critter_mode: 'hide' })}>Hide</button>
            <button class:active={(editingFrame.critter_mode ?? 'badge') === 'badge'} onclick={() => patchFrame({ critter_mode: 'badge' })}>🐾 Badge</button>
            <button class:active={editingFrame.critter_mode === 'show'} onclick={() => patchFrame({ critter_mode: 'show' })}>Show</button>
          </div>
        </div>

        {#if editingFrame.device_type !== 'eink'}
        <div class="setting-row">
          <div>
            <div class="st-title">{editingFrame.has_audio !== false ? 'Slide Rotate & Chime' : 'Slide Rotate'}</div>
            <div class="st-sub">Gallery interval (sec){editingFrame.has_audio !== false ? ' & soft arrival chime' : ''}</div>
          </div>
          <div class="ctrl-group">
            <div class="seg">
              <button class:active={editingFrame.rotate_sec === 12} onclick={() => patchFrame({ rotate_sec: 12 })}>12s</button>
              <button class:active={editingFrame.rotate_sec === 20} onclick={() => patchFrame({ rotate_sec: 20 })}>20s</button>
              <button class:active={editingFrame.rotate_sec === 45} onclick={() => patchFrame({ rotate_sec: 45 })}>45s</button>
            </div>
            {#if editingFrame.has_audio !== false}
              <div class="seg">
                <button class:active={!editingFrame.chime} onclick={() => patchFrame({ chime: false })}>Mute</button>
                <button class:active={editingFrame.chime} onclick={() => patchFrame({ chime: true })}>Chime</button>
              </div>
            {/if}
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
        {/if}
      </div>
    </div>

    {#if editingFrame.device_type !== 'eink' || editingFrame.id !== 'default'}
    <div class="card">
      <button
        type="button"
        class="adv-toggle"
        aria-expanded={advancedOpen}
        onclick={() => (advancedOpen = !advancedOpen)}
      >
        <span>
          {#if editingFrame.device_type === 'eink'}
            Advanced · Delete Frame
          {:else}
            Advanced · Android Backlight Dimming{editingFrame.id !== 'default' ? ', Delete' : ''}
          {/if}
        </span>
        <span>{advancedOpen ? '▾' : '▸'}</span>
      </button>

      {#if advancedOpen}
        <div class="settings">
          {#if editingFrame.device_type !== 'eink'}
          <div class="setting-row col-row">
            <div>
              <div class="st-title">Auto-Dim Android Screen (WallPanel / Fully Kiosk)</div>
              <div class="st-sub">Optional. Enter this Android frame's WallPanel (<code>:2971</code>) or Fully Kiosk (<code>:2323/?password=...</code>) address so PerchFrame can dim and wake the physical backlight at night.</div>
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
          <div class="card preview-card">
            <div class="panel-hdr">
              <h2>Live Preview</h2>
              <div class="preview-hdr-right">
                <span class="preview-name">{editingFrame.name}</span>
                <a class="action-btn preview-open" href={shareUrl(editingFrame.id)} target="_blank" rel="noreferrer">Open ↗</a>
              </div>
            </div>

            {#if editingFrame.device_type === 'eink'}
              {@const allCustomSlides = (editingFrame.layout?.slides ?? []).filter((s) => (!s.kind || s.kind === 'custom') && s.tiles.length > 0)}
              {@const enabledCustomSlides = allCustomSlides.filter((s) => !s.disabled)}
              {@const einkSlides = enabledCustomSlides.length > 0 ? enabledCustomSlides : allCustomSlides}
              {#if einkSlides.length > 1}
                <div class="preview-tabs">
                  {#each einkSlides as sl, idx (`${sl.id}-${idx}`)}
                    <button
                      type="button"
                      class="preview-tab"
                      class:active={einkPreviewSlideIdx % einkSlides.length === idx}
                      onclick={() => {
                        einkPreviewAuto = false;
                        einkPreviewSlideIdx = idx;
                      }}
                    >
                      #{idx + 1} {sl.name || `Slide ${idx + 1}`}
                    </button>
                  {/each}
                  <button
                    type="button"
                    class="preview-tab"
                    class:active={einkPreviewAuto}
                    onclick={() => (einkPreviewAuto = !einkPreviewAuto)}
                  >
                    {einkPreviewAuto ? '⏸ Pause' : '▶ Play Reel'}
                  </button>
                </div>
              {/if}
              <div class="preview-bezel eink-bezel">
                <img
                  class="preview-eink-img"
                  src={einkPreviewUrl(editingFrame, einkSlides.length > 1 ? einkPreviewSlideIdx % einkSlides.length : undefined)}
                  alt={`E-Ink snapshot preview for ${editingFrame.name}`}
                />
              </div>
              <div class="preview-foot">
                <span>
                  {frameSummary(editingFrame)}
                  {#if editingFrame.eink_battery_v}
                    · 🔋 {editingFrame.eink_battery_v.toFixed(2)}V
                  {/if}
                  {#if editingFrame.eink_rssi}
                    · 📶 {editingFrame.eink_rssi} dBm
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
            {#if liveReelSlides.length > 0}
              <div class="preview-tabs">
                {#each liveReelSlides as sl, idx (`${sl.id}-${idx}`)}
                  <button
                    type="button"
                    class="preview-tab"
                    class:active={livePreviewSlideIdx % liveReelSlides.length === idx}
                    onclick={() => {
                      followLivePreview = false;
                      previewView = 'gallery';
                      livePreviewSlideIdx = idx;
                      postPreview({ type: 'perchframe_preview_view', view: 'gallery', slide: idx });
                    }}
                  >
                    #{idx + 1} {sl.name || `Slide ${idx + 1}`}
                  </button>
                {/each}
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
                <iframe
                  bind:this={previewIframeEl}
                  title={`Live preview of ${editingFrame.name}`}
                  src={previewUrl}
                  class="preview-iframe"
                  style:transform={`scale(${Math.max(0.15, previewStageW / 1280)})`}
                  onload={() => {
                    const cur = editingFrame.current;
                    if (liveReelSlides.length > 0) {
                      postPreview({ type: 'perchframe_preview_view', view: 'gallery', slide: livePreviewSlideIdx % liveReelSlides.length });
                    } else {
                      const v = followLivePreview && cur && (cur.view === 'gallery' || cur.view === 'shadowbox' || cur.view === 'journal' || cur.view === 'species')
                        ? cur.view
                        : previewView;
                      postPreview({ type: 'perchframe_preview_view', view: v, bird: followLivePreview ? cur?.bird : undefined });
                    }
                    postPreview({ type: 'perchframe_preview_update', frame: $state.snapshot(editingFrame) });
                  }}
                ></iframe>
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
                        <path d="M12 3a9 9 0 1 0 9 9 7 7 0 0 1-9-9z" />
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
            <h2>Yard &amp; Settings Theme</h2>
            <span>Saved to this browser</span>
          </div>
          <p class="st-sub" style="margin:0 0 12px">Choose how Yard, Badges, Frames, and Settings look on this device. Each wall frame keeps its own display theme.</p>
          <div class="theme-grid">
            {#each YARD_THEMES as t (t.id)}
              <button
                type="button"
                class="theme-opt"
                class:active={yardTheme === t.id}
                onclick={() => onYardThemeChange?.(t.id)}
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

        <div class="card">
          <div class="panel-hdr">
            <h2>Primary Bird Source</h2>
            <button class="action-btn" onclick={onOpenSetup}>Change Source (Setup)</button>
          </div>
          <div class="settings">
            <div class="setting-row">
              <div>
                <div class="st-title">BirdNET-Go / BirdNET-Pi / BirdWeather</div>
                <div class="st-sub"><code>{data.birdnet_url || 'Not configured'}</code></div>
              </div>
              <span class="stream-state" style:color={data.birdnet_online ? 'var(--accent)' : 'var(--danger)'}>
                <span class="live-dot" style:background={data.birdnet_online ? '#4ade80' : '#f87171'}></span>
                {data.birdnet_online ? 'Connected' : 'Offline'}
              </span>
            </div>
            {#if data.settings.go2rtc_url}
              <div class="setting-row">
                <div>
                  <div class="st-title">go2rtc Streams</div>
                  <div class="st-sub"><code>{data.settings.go2rtc_url}</code></div>
                </div>
                <span class="st-sub">{activeStreamCount}/{data.streams.length} live</span>
              </div>
            {/if}
          </div>
        </div>

        <div class="card">
          <div class="panel-hdr">
            <h2>Yard Art Library (Global)</h2>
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
            <div class="setting-row col-row">
              <div class="row-top">
                <div>
                  <div class="st-title">Enabled Artwork Packs</div>
                  <div class="st-sub">Artwork is fetched on demand as birds visit your yard and cached locally on disk. Use <strong>Pre-cache Yard Birds</strong> to download enabled packs ahead of time for offline use.</div>
                </div>
                <div class="seg seg-sm">
                  <button
                    class:active={(data.settings.default_media_mode ?? 'priority') === 'priority'}
                    disabled={globalArtBusy}
                    onclick={() => updateGlobalArtwork({ default_media_mode: 'priority' })}
                  >
                    Ordered
                  </button>
                  <button
                    class:active={data.settings.default_media_mode === 'rotate'}
                    disabled={globalArtBusy}
                    onclick={() => updateGlobalArtwork({ default_media_mode: 'rotate' })}
                  >
                    Auto-Rotate
                  </button>
                  <button
                    class:active={data.settings.default_media_mode === 'random'}
                    disabled={globalArtBusy}
                    onclick={() => updateGlobalArtwork({ default_media_mode: 'random' })}
                  >
                    Random
                  </button>
                </div>
              </div>
              <div class="art-stack" style="margin-top:12px">
                {#each globalOrderedPacks as st (st)}
                  {@const enabledIdx = globalEnabledPacks.indexOf(st)}
                  {@const on = enabledIdx >= 0}
                  <div class="art-row" class:disabled={!on}>
                    <div class="art-main">
                      <div class="art-left">
                        <div class="art-thumb" class:paper={st === 'classic' || st === 'illustrated'} class:cover={st === 'photo'}>
                          <img src={packThumbUrl(st)} alt={STYLE_LABELS[st]} loading="lazy" />
                        </div>
                        <div class="art-text">
                          <div class="art-title-line">
                            <span class="art-name">{STYLE_LABELS[st]}</span>
                            <a
                              class="art-about"
                              href={PACK_ABOUT[st].url}
                              target="_blank"
                              rel="noreferrer"
                              onclick={(e) => e.stopPropagation()}
                            >
                              {PACK_ABOUT[st].label}
                            </a>
                            {#if (data.settings.default_media_mode ?? 'priority') === 'priority' && on}
                              <span class="art-badge" class:primary={enabledIdx === 0}>
                                {enabledIdx === 0 ? 'Primary' : `Fallback ${enabledIdx}`}
                              </span>
                            {/if}
                          </div>
                          <div class="art-desc">{STYLE_DESCS[st]}</div>
                        </div>
                      </div>

                      <div class="art-right">
                        {#if on && globalEnabledPacks.length > 1}
                          <button
                            type="button"
                            class="prio-mv"
                            disabled={globalArtBusy || enabledIdx === 0}
                            aria-label={`Move ${STYLE_LABELS[st]} up`}
                            onclick={() => moveGlobalPack(enabledIdx, -1)}
                          >
                            ▲
                          </button>
                          <button
                            type="button"
                            class="prio-mv"
                            disabled={globalArtBusy || enabledIdx === globalEnabledPacks.length - 1}
                            aria-label={`Move ${STYLE_LABELS[st]} down`}
                            onclick={() => moveGlobalPack(enabledIdx, 1)}
                          >
                            ▼
                          </button>
                        {/if}
                        <button
                          type="button"
                          role="switch"
                          aria-checked={on}
                          aria-label={`${on ? 'Disable' : 'Enable'} ${STYLE_LABELS[st]}`}
                          class="switch"
                          class:on
                          disabled={globalArtBusy || (on && globalEnabledPacks.length <= 1)}
                          onclick={() => toggleGlobalPack(st)}
                        >
                          <span class="switch-knob"></span>
                        </button>
                      </div>
                    </div>
                  </div>
                {/each}
              </div>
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
                      <img class="ignored-thumb" src={speciesThumbUrl(name)} alt="" loading="lazy" />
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
            <span>{frigateUrl.trim() ? 'Configured' : 'Optional'}</span>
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
            <span>6h cooldown</span>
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
            <span>{data.has_pin ? 'PIN Protected' : 'LAN Open'}</span>
          </div>
          <div class="settings">
            <div class="setting-row col-row">
              <div>
                <div class="st-title">Admin Passcode</div>
                <div class="st-sub">
                  {data.env_managed_pin
                    ? 'Managed via PERCHFRAME_ADMIN_PIN environment variable.'
                    : 'Optional. Protects Yard settings, frame controls, and Verify/Dismiss actions. Display views and paired frames stay open.'}
                </div>
              </div>
              {#if !data.env_managed_pin}
                <div class="wp-group">
                  <input
                    class="wp-input"
                    type="password"
                    placeholder={data.has_pin ? 'New passcode (4+ chars)' : 'Set passcode (4+ chars)'}
                    bind:value={newPinInput}
                    onkeydown={(e) => e.key === 'Enter' && newPinInput.trim().length >= 4 && handleSavePIN(newPinInput.trim())}
                  />
                  <button
                    class="action-btn primary"
                    disabled={pinBusy || newPinInput.trim().length < 4}
                    onclick={() => handleSavePIN(newPinInput.trim())}
                  >
                    {data.has_pin ? 'Update PIN' : 'Enable PIN'}
                  </button>
                  {#if data.has_pin}
                    <button class="action-btn danger" disabled={pinBusy} onclick={() => handleSavePIN('')}>Remove</button>
                  {/if}
                </div>
              {/if}
              {#if pinMsg}<div class="cmd-ok">{pinMsg}</div>{/if}
              {#if pinErr}<div class="cmd-err">{pinErr}</div>{/if}
            </div>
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
    gap: 8px;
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
    grid-template-columns: minmax(0, 1fr) minmax(300px, 400px);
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
  }

  .preview-card {
    display: flex;
    flex-direction: column;
    gap: 12px;
  }

  .preview-hdr-right {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .preview-name {
    font-size: 12px;
    color: var(--muted);
    font-weight: 600;
  }

  .preview-open {
    padding: 4px 10px;
    font-size: 11.5px;
    min-height: 28px;
    text-decoration: none;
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
    color: #09170e;
  }

  .preview-bezel {
    padding: 8px;
    border-radius: 16px;
    background: #101312;
    border: 2px solid rgba(255, 255, 255, 0.12);
    box-shadow: 0 14px 32px rgba(0, 0, 0, 0.45);
  }

  .preview-stage {
    position: relative;
    width: 100%;
    aspect-ratio: 16 / 10;
    border-radius: 10px;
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
    font-size: 11.5px;
    color: var(--muted);
    text-align: center;
  }

  @media (max-width: 1180px) {
    .frames-layout {
      grid-template-columns: 1fr;
    }

    .preview-col {
      position: static;
      order: -1;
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
    color: #f5c451;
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
    color: #f5c451;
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
    gap: 8px;
    font-family: var(--serif);
    font-size: 20px;
    color: var(--text);
  }

  .fleet-name-wrap {
    display: inline-flex;
    align-items: center;
    gap: 8px;
    min-width: 0;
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
    background: rgba(88, 214, 141, 0.2);
    color: #58d68d;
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
    gap: 10px;
  }

  .fleet-card-meta {
    display: flex;
    align-items: center;
    gap: 6px;
    min-height: 22px;
  }

  .sync-pill {
    font-size: 11px;
    font-weight: 700;
    padding: 3px 9px;
    border-radius: 999px;
    background: rgba(88, 214, 141, 0.15);
    color: var(--accent);
    border: 1px solid rgba(88, 214, 141, 0.35);
  }

  .fleet-card-actions {
    display: flex;
    justify-content: space-between;
    align-items: center;
    gap: 8px;
    padding-top: 8px;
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

  .detail-ident {
    display: flex;
    align-items: center;
    gap: 8px;
    font-size: 15px;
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
    background: rgba(244, 239, 230, 0.14);
    color: #f4efe6;
    border-color: rgba(244, 239, 230, 0.35);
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
    background: rgba(0, 0, 0, 0.35);
    font-size: 11px;
    line-height: 1.45;
    overflow-x: auto;
    color: var(--text);
  }
</style>
