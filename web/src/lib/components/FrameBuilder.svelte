<script lang="ts">
  import { deleteWidget, fetchSpeciesFacts, installWidget, renderPreviewImage, weatherGlyph } from '../api';
  import type {
    FrameLayout,
    FrameProfile,
    FrameSlide,
    GridTile,
    MediaStyle,
    SlideKind,
    SpeciesFacts,
    SpeciesSummary,
    StateResponse,
    TileSurface,
    WidgetManifest
  } from '../types';
  import PaperBird from './PaperBird.svelte';
  import { photoUrlForStyle } from '../sky';
  import { isLightThemeMode } from '../yardTheme';

  interface Props {
    open: boolean;
    initialSlideIdx?: number;
    frame: FrameProfile;
    state: StateResponse;
    onSaveLayout: (layout: FrameLayout | null) => Promise<boolean> | void;
    onSlideChange?: (idx: number) => void;
    onClose: () => void;
    onReload: () => void;
  }

  let { open, initialSlideIdx = 0, frame, state: data, onSaveLayout, onSlideChange, onClose, onReload }: Props = $props();

  const COLS = 12;
  const ROWS = 8;

  function uid(prefix: string): string {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
      return `${prefix}${crypto.randomUUID().replace(/-/g, '').slice(0, 8)}`;
    }
    return `${prefix}${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;
  }

  function makeSlide(name: string, tiles: GridTile[], overlayOn = true, dur = 30, floatingOverlay = false): FrameSlide {
    return {
      id: uid('s'),
      kind: 'custom',
      name,
      duration_sec: dur,
      framed_mat: !floatingOverlay,
      overlay: { enabled: overlayOn, floating: floatingOverlay, show_title: true, show_time: true, show_weather: true, show_controls: true },
      tiles: tiles.map((t) => ({ ...t, id: uid('t') }))
    };
  }

  function makeBuiltinSlide(kind: Exclude<SlideKind, 'custom'>, dur = 60): FrameSlide {
    const names: Record<Exclude<SlideKind, 'custom'>, string> = {
      shadowbox: 'Shadowbox',
      journal: 'Journal',
      species: 'Species'
    };
    return {
      id: uid('s'),
      kind,
      name: names[kind],
      duration_sec: dur,
      framed_mat: false,
      overlay: { enabled: false, show_title: true, show_time: true, show_weather: true, show_controls: true },
      tiles: []
    };
  }

  const BUILTIN_VIEW_META: Record<Exclude<SlideKind, 'custom'>, { icon: string; title: string; desc: string }> = {
    shadowbox: {
      icon: '🌳',
      title: 'Shadowbox Tree View',
      desc: "Animated backyard tree with today's birds perched on branches. Tap any bird to hear its call."
    },
    journal: {
      icon: '📋',
      title: 'Live Detection Journal',
      desc: 'Chronological stream of every bird heard today with confidence, audio playback, and quick actions.'
    },
    species: {
      icon: '🦜',
      title: 'Species Field Guide Grid',
      desc: 'Interactive grid of all backyard species with artwork, visit counts, and detailed field notes.'
    }
  };

  const PRESETS: Record<string, { label: string; build: () => FrameSlide }> = {
    og_fullbleed: {
      label: 'Gallery',
      build: () =>
        makeSlide(
          'Gallery',
          [
            { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 12, h: 8, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } }
          ],
          true,
          30,
          true
        )
    },
    field_guide: {
      label: 'Field Guide',
      build: () =>
        makeSlide('Field Guide', [
          { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 6, h: 7, z: 1, frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
          { id: 't2', type: 'field_guide', x: 6, y: 0, w: 6, h: 4, z: 2, frameless: false, show_header: true, config: { show_traits: true, show_note: true } },
          { id: 't3', type: 'recent_log', x: 6, y: 4, w: 6, h: 3, z: 2, frameless: false, show_header: true, config: { limit: '5', show_time: true } },
          { id: 't4', type: 'yard_tally', x: 0, y: 7, w: 12, h: 1, z: 2, frameless: false, show_header: false, config: { show_brand: true } }
        ])
    },
    dashboard: {
      label: 'Dashboard',
      build: () =>
        makeSlide(
          'Dashboard',
          [
            { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 6, h: 7, z: 1, frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
            { id: 't2', type: 'clock', x: 6, y: 0, w: 3, h: 2, z: 2, frameless: false, show_header: true, config: { hour24: false, show_date: true } },
            { id: 't3', type: 'weather', x: 9, y: 0, w: 3, h: 2, z: 2, frameless: false, show_header: true, config: { unit: 'F', show_sun: true } },
            { id: 't4', type: 'recent_log', x: 6, y: 2, w: 6, h: 3, z: 2, frameless: false, show_header: true, config: { limit: '5', show_time: true } },
            { id: 't5', type: 'hourly_chart', x: 6, y: 5, w: 6, h: 2, z: 2, frameless: false, show_header: true, config: { show_labels: false } },
            { id: 't6', type: 'yard_tally', x: 0, y: 7, w: 12, h: 1, z: 2, frameless: false, show_header: false, config: { show_brand: true } }
          ],
          false
        )
    },
    last4: {
      label: 'Last 4 Birds',
      build: () =>
        makeSlide('Last 4 Birds', [
          { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 3, h: 7, z: 1, frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
          { id: 't2', type: 'bird_hero', x: 3, y: 0, w: 3, h: 7, z: 1, frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
          { id: 't3', type: 'bird_hero', x: 6, y: 0, w: 3, h: 7, z: 1, frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
          { id: 't4', type: 'bird_hero', x: 9, y: 0, w: 3, h: 7, z: 1, frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
          { id: 't5', type: 'yard_tally', x: 0, y: 7, w: 12, h: 1, z: 2, frameless: false, show_header: false, config: { show_brand: true } }
        ])
    },
    wall13: {
      label: '13.3" Wall Art',
      build: () =>
        makeSlide('13.3" Wall Art', [
          { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 6, h: 6, z: 1, frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
          { id: 't2', type: 'field_guide', x: 6, y: 0, w: 6, h: 3, z: 2, frameless: false, show_header: true, config: { show_traits: true, show_note: true } },
          { id: 't3', type: 'recent_log', x: 6, y: 3, w: 6, h: 3, z: 2, frameless: false, show_header: true, config: { limit: '5', show_time: true } },
          { id: 't4', type: 'hourly_chart', x: 0, y: 6, w: 12, h: 2, z: 3, frameless: true, show_header: false, config: { show_labels: true } }
        ])
    }
  };

  const REEL_PACKS: Array<{ id: string; label: string; einkOk: boolean; build: () => FrameSlide[] }> = [
    {
      id: 'classic_mix',
      label: 'Default Mix (6)',
      einkOk: false,
      build: () => [
        { ...PRESETS.og_fullbleed.build(), duration_sec: 60 },
        { ...PRESETS.field_guide.build(), duration_sec: 60 },
        { ...PRESETS.last4.build(), duration_sec: 60 },
        makeBuiltinSlide('shadowbox', 60),
        makeBuiltinSlide('journal', 60),
        makeBuiltinSlide('species', 60)
      ]
    },
    {
      id: 'eink_trio',
      label: 'E-Ink Trio (3)',
      einkOk: true,
      build: () => [PRESETS.field_guide.build(), PRESETS.last4.build(), PRESETS.dashboard.build()]
    },
    {
      id: 'art_showcase',
      label: 'Art Showcase (3)',
      einkOk: true,
      build: () => [PRESETS.og_fullbleed.build(), PRESETS.last4.build(), PRESETS.wall13.build()]
    },
    {
      id: 'yard_ops',
      label: 'Dashboard + Views',
      einkOk: false,
      build: () => [
        { ...PRESETS.dashboard.build(), duration_sec: 60 },
        makeBuiltinSlide('shadowbox', 60),
        makeBuiltinSlide('species', 60)
      ]
    }
  ];

  type StudioMode = 'gallery' | 'edit' | 'preview' | 'eink';

  let slides = $state<FrameSlide[]>([]);
  let reelOrder = $state<'sequence' | 'random'>('sequence');
  let initialSnap = $state('');
  let undoStack = $state<string[]>([]);
  let redoStack = $state<string[]>([]);
  let slideIdx = $state(0);
  let selectedId = $state('');
  let mode = $state<StudioMode>('gallery');
  let leftTab = $state<'slides' | 'widgets' | 'templates'>('widgets');
  let addSlideMenuOpen = $state(false);
  let mobileDrawerOpen = $state(false);
  let inspectorDrawerOpen = $state(false);
  let boardEl: HTMLDivElement | undefined = $state();
  let activeDrag = $state<{
    kind: 'move' | 'resize';
    id: string;
    pointerId: number;
    offX: number;
    offY: number;
    snapBefore: string;
    moved: boolean;
  } | null>(null);
  let topFacts = $state<SpeciesFacts | null>(null);
  let nowDate = $state(new Date());

  let saving = $state(false);
  let saveErr = $state('');
  let toastMsg = $state('');
  let toastTimer: ReturnType<typeof setTimeout> | null = null;

  let einkBlobUrl = $state('');
  let einkLoading = $state(false);
  let einkErr = $state('');

  let pluginUrl = $state('');
  let pluginBusy = $state(false);
  let pluginMsg = $state('');
  let pluginErr = $state('');
  let wasOpen = false;

  function showToast(msg: string) {
    toastMsg = msg;
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      toastMsg = '';
    }, 2600);
  }

  function snapshotSlides(): string {
    return JSON.stringify($state.snapshot(slides));
  }

  function pushUndo(prevSnap?: string) {
    const snap = prevSnap ?? snapshotSlides();
    if (undoStack[undoStack.length - 1] === snap) return;
    undoStack = [...undoStack.slice(-39), snap];
    redoStack = [];
  }

  function undo() {
    if (undoStack.length === 0) return;
    const prev = undoStack[undoStack.length - 1];
    redoStack = [...redoStack.slice(-39), snapshotSlides()];
    undoStack = undoStack.slice(0, -1);
    slides = JSON.parse(prev) as FrameSlide[];
    slideIdx = Math.max(0, Math.min(slideIdx, slides.length - 1));
    if (!slides[slideIdx]?.tiles.some((t) => t.id === selectedId)) {
      selectedId = slides[slideIdx]?.tiles[0]?.id ?? '';
    }
  }

  function redo() {
    if (redoStack.length === 0) return;
    const next = redoStack[redoStack.length - 1];
    undoStack = [...undoStack.slice(-39), snapshotSlides()];
    redoStack = redoStack.slice(0, -1);
    slides = JSON.parse(next) as FrameSlide[];
    slideIdx = Math.max(0, Math.min(slideIdx, slides.length - 1));
    if (!slides[slideIdx]?.tiles.some((t) => t.id === selectedId)) {
      selectedId = slides[slideIdx]?.tiles[0]?.id ?? '';
    }
  }

  $effect(() => {
    const nowOpen = open;
    if (nowOpen && !wasOpen) {
      const existing = frame.layout;
      if (existing?.slides && existing.slides.length > 0) {
        slides = structuredClone($state.snapshot(existing.slides));
      } else if (existing?.tiles && existing.tiles.length > 0) {
        slides = [
          {
            id: uid('s'),
            kind: 'custom',
            name: 'Slide 1',
            duration_sec: 30,
            framed_mat: existing.framed_mat,
            overlay: existing.overlay ?? { enabled: true, show_title: true, show_time: true, show_weather: true, show_controls: true },
            tiles: structuredClone($state.snapshot(existing.tiles))
          }
        ];
      } else {
        const pack = frame.device_type === 'eink' ? REEL_PACKS[1] : REEL_PACKS[0];
        slides = pack.build();
      }
      reelOrder = existing?.order === 'random' ? 'random' : 'sequence';
      initialSnap = JSON.stringify({ slides: $state.snapshot(slides), order: reelOrder });
      undoStack = [];
      redoStack = [];
      const startIdx = Math.max(0, Math.min(initialSlideIdx, slides.length - 1));
      slideIdx = startIdx;
      selectedId = slides[startIdx]?.tiles[0]?.id ?? '';
      mode = 'gallery';
      mobileDrawerOpen = false;
      inspectorDrawerOpen = false;
      saveErr = '';
      toastMsg = '';
    }
    wasOpen = nowOpen;
  });

  $effect(() => {
    if (!open) return;
    onSlideChange?.(slideIdx);
  });

  $effect(() => {
    if (!open) return;
    nowDate = new Date();
    const id = setInterval(() => {
      nowDate = new Date();
    }, 15000);
    return () => clearInterval(id);
  });

  let isDirty = $derived(open && initialSnap !== '' && JSON.stringify({ slides, order: reelOrder }) !== initialSnap);
  let previewMode = $derived(mode !== 'edit');
  let manifests = $derived<WidgetManifest[]>(data.widgets ?? []);
  let activeSlide = $derived<FrameSlide | null>(slides[slideIdx] ?? slides[0] ?? null);
  let isCustomSlide = $derived(!activeSlide?.kind || activeSlide.kind === 'custom');
  let selectedTile = $derived(activeSlide?.tiles.find((t) => t.id === selectedId) ?? null);
  let selectedManifest = $derived(selectedTile ? manifests.find((m) => m.id === selectedTile.type) ?? null : null);
  let activeStyle = $derived<MediaStyle>((activeSlide?.media_style || frame.active_media_style || frame.media_style || 'paperbirb') as MediaStyle);
  let maxHour = $derived(Math.max(1, ...(data.hourly ?? [1])));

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

  $effect(() => {
    const first = uniqueBirds[0];
    if (!open || !first) return;
    fetchSpeciesFacts(first.common_name, first.scientific_name)
      .then((f) => (topFacts = f))
      .catch(() => {});
  });

  // Live server-rendered E-Ink draft preview when mode === 'eink'
  $effect(() => {
    if (!open || mode !== 'eink' || !activeSlide) return;
    const layoutPayload: FrameLayout = {
      cols: COLS,
      rows: ROWS,
      framed_mat: activeSlide.framed_mat,
      overlay: activeSlide.overlay,
      tiles: $state.snapshot(activeSlide.tiles),
      slides: $state.snapshot(slides)
    };
    const idx = slideIdx;
    let cancelled = false;
    einkLoading = true;
    einkErr = '';
    renderPreviewImage({
      frame_id: frame.id,
      width: frame.eink_width || 800,
      height: frame.eink_height || 480,
      theme: frame.theme || 'paper',
      dither: frame.eink_dither || 'none',
      layout: layoutPayload,
      slide_idx: idx
    })
      .then((blob) => {
        if (cancelled) return;
        const nextUrl = URL.createObjectURL(blob);
        if (einkBlobUrl) URL.revokeObjectURL(einkBlobUrl);
        einkBlobUrl = nextUrl;
      })
      .catch((e) => {
        if (cancelled) return;
        einkErr = e instanceof Error ? e.message : 'Preview render failed';
      })
      .finally(() => {
        if (!cancelled) einkLoading = false;
      });
    return () => {
      cancelled = true;
    };
  });

  $effect(() => {
    return () => {
      if (einkBlobUrl) URL.revokeObjectURL(einkBlobUrl);
    };
  });

  let heroSlots = $derived.by(() => {
    const heroes = (activeSlide?.tiles ?? [])
      .filter((t) => t.type === 'bird_hero')
      .sort((a, b) => a.y - b.y || a.x - b.x || a.id.localeCompare(b.id));
    const m = new Map<string, number>();
    heroes.forEach((h, i) => m.set(h.id, i));
    return m;
  });

  let sortedTiles = $derived([...(activeSlide?.tiles ?? [])].sort((a, b) => (a.z ?? 1) - (b.z ?? 1)));
  let layersTopDown = $derived([...sortedTiles].reverse());

  function tileSurface(t: GridTile): TileSurface {
    if (t.surface === 'card' || t.surface === 'glass' || t.surface === 'frameless') return t.surface;
    return t.frameless ? 'frameless' : 'card';
  }

  function setTileSurface(surf: TileSurface) {
    updateSelected((t) => {
      t.surface = surf;
      t.frameless = surf === 'frameless';
    });
  }

  function nudgeLayer(id: string, dir: 1 | -1) {
    mutateActiveSlide((sl) => {
      const ordered = [...sl.tiles].sort((a, b) => (a.z ?? 1) - (b.z ?? 1));
      const idx = ordered.findIndex((t) => t.id === id);
      if (idx < 0) return;
      const targetIdx = idx + dir;
      if (targetIdx < 0 || targetIdx >= ordered.length) return;
      [ordered[idx], ordered[targetIdx]] = [ordered[targetIdx], ordered[idx]];
      ordered.forEach((t, i) => {
        t.z = i + 1;
      });
    });
  }

  let bezelAspect = $derived.by(() => {
    if (frame.device_type === 'eink') {
      const w = frame.eink_width || 800;
      const h = frame.eink_height || 480;
      return `${w} / ${h}`;
    }
    return '16 / 10';
  });

  function manifestFor(type: string): WidgetManifest | undefined {
    return manifests.find((m) => m.id === type);
  }

  function pickBird(t: GridTile): SpeciesSummary | null {
    if (uniqueBirds.length === 0) return null;
    const rawSlot = String(t.config?.slot ?? 'auto');
    let idx = heroSlots.get(t.id) ?? 0;
    if (rawSlot !== 'auto') {
      const n = Number(rawSlot);
      if (Number.isFinite(n) && n >= 1) idx = n - 1;
    }
    return uniqueBirds[idx % uniqueBirds.length] ?? uniqueBirds[0];
  }

  function stripBirds(t: GridTile): SpeciesSummary[] {
    const count = cfgInt(t, 'count', 4);
    const rawStart = String(t.config?.start_at ?? 'auto').trim().toLowerCase();
    let startIdx = heroSlots.size;
    if (rawStart !== '' && rawStart !== 'auto') {
      const n = Number(rawStart);
      if (Number.isFinite(n) && n >= 1) startIdx = n - 1;
    }
    return uniqueBirds.slice(startIdx, startIdx + count);
  }

  function tileSlotBadge(t: GridTile): string {
    if (t.type === 'bird_hero') {
      const raw = String(t.config?.slot ?? 'auto').trim().toLowerCase();
      if (raw === '' || raw === 'auto') {
        const n = (heroSlots.get(t.id) ?? 0) + 1;
        return `Auto #${n}`;
      }
      return `Pinned #${raw}`;
    }
    if (t.type === 'bird_strip') {
      const count = cfgInt(t, 'count', 4);
      const rawStart = String(t.config?.start_at ?? 'auto').trim().toLowerCase();
      if (rawStart === '' || rawStart === 'auto') {
        const start = heroSlots.size + 1;
        return `Auto #${start}–#${start + count - 1}`;
      }
      const start = Math.max(1, Number(rawStart) || 1);
      return `#${start}–#${start + count - 1}`;
    }
    return '';
  }

  function formatOptionLabel(fieldKey: string, opt: string): string {
    if (opt === 'auto') {
      return fieldKey === 'start_at' ? 'Auto (After Hero Birds)' : 'Auto (Unique #1, #2...)';
    }
    if (fieldKey === 'start_at') {
      return opt === '1' ? '#1 (Latest)' : `#${opt}`;
    }
    return opt;
  }

  function cfgBool(t: GridTile, key: string, def: boolean): boolean {
    const v = t.config?.[key];
    return typeof v === 'boolean' ? v : def;
  }

  function cfgInt(t: GridTile, key: string, def: number): number {
    const v = Number(t.config?.[key]);
    return Number.isFinite(v) && v > 0 ? v : def;
  }

  function mutateActiveSlide(fn: (sl: FrameSlide) => void, recordUndo = true) {
    if (!slides[slideIdx]) return;
    if (recordUndo) pushUndo();
    fn(slides[slideIdx]);
    slides = [...slides];
  }

  function applyPreset(key: string) {
    const p = PRESETS[key];
    if (!p || !slides[slideIdx]) return;
    pushUndo();
    const built = p.build();
    slides[slideIdx] = {
      ...built,
      id: slides[slideIdx].id,
      duration_sec: slides[slideIdx].duration_sec || 30
    };
    slides = [...slides];
    selectedId = slides[slideIdx].tiles[0]?.id ?? '';
    showToast(`Applied ${p.label} template`);
  }

  function applyReelPack(packId: string) {
    const pack = REEL_PACKS.find((p) => p.id === packId);
    if (!pack) return;
    pushUndo();
    slides = pack.build();
    slideIdx = 0;
    selectedId = slides[0]?.tiles[0]?.id ?? '';
    showToast(`Loaded ${pack.label} reel`);
  }

  function addSlide() {
    pushUndo();
    const next = PRESETS.last4.build();
    next.name = `Slide ${slides.length + 1}`;
    slides = [...slides, next];
    slideIdx = slides.length - 1;
    selectedId = next.tiles[0]?.id ?? '';
  }

  function addBuiltinSlide(kind: Exclude<SlideKind, 'custom'>) {
    pushUndo();
    const next = makeBuiltinSlide(kind, 60);
    slides = [...slides, next];
    slideIdx = slides.length - 1;
    selectedId = '';
  }

  function duplicateSlide() {
    if (!activeSlide) return;
    pushUndo();
    const copy = structuredClone($state.snapshot(activeSlide));
    copy.id = uid('s');
    copy.name = `${copy.name || 'Slide'} Copy`;
    copy.tiles = copy.tiles.map((t) => ({ ...t, id: uid('t') }));
    slides = [...slides.slice(0, slideIdx + 1), copy, ...slides.slice(slideIdx + 1)];
    slideIdx = slideIdx + 1;
    selectedId = copy.tiles[0]?.id ?? '';
  }

  function deleteSlide(i: number) {
    if (slides.length <= 1) return;
    const sl = slides[i];
    if (sl && sl.tiles.length > 0 && typeof window !== 'undefined') {
      if (!window.confirm(`Delete "${sl.name || `Slide ${i + 1}`}" (${sl.tiles.length} widgets)?`)) {
        return;
      }
    }
    pushUndo();
    slides = slides.filter((_, idx) => idx !== i);
    slideIdx = Math.max(0, Math.min(slideIdx, slides.length - 1));
    selectedId = slides[slideIdx]?.tiles[0]?.id ?? '';
  }

  function toggleSlideEnabled(i: number) {
    if (!slides[i]) return;
    pushUndo();
    slides[i].disabled = !slides[i].disabled;
    slides = [...slides];
  }

  function moveSlide(i: number, dir: -1 | 1) {
    const target = i + dir;
    if (target < 0 || target >= slides.length) return;
    pushUndo();
    const next = [...slides];
    [next[i], next[target]] = [next[target], next[i]];
    slides = next;
    slideIdx = target;
  }

  function addTile(m: WidgetManifest, dropCell?: { x: number; y: number }) {
    let stackedOnTop = false;
    mutateActiveSlide((sl) => {
      const w = Math.max(1, Math.min(COLS, m.default_size?.w || 4));
      const h = Math.max(1, Math.min(ROWS, m.default_size?.h || 2));
      let x = 0;
      let y = 0;
      if (dropCell) {
        x = Math.max(0, Math.min(COLS - w, dropCell.x));
        y = Math.max(0, Math.min(ROWS - h, dropCell.y));
      } else {
        let placed = false;
        for (let cy = 0; cy <= ROWS - h && !placed; cy++) {
          for (let cx = 0; cx <= COLS - w && !placed; cx++) {
            const hit = sl.tiles.some((t) => cx < t.x + t.w && cx + w > t.x && cy < t.y + t.h && cy + h > t.y);
            if (!hit) {
              x = cx;
              y = cy;
              placed = true;
            }
          }
        }
        if (!placed) stackedOnTop = true;
      }
      const cfg: Record<string, unknown> = {};
      for (const f of m.config_fields ?? []) {
        if (f.default !== undefined) cfg[f.key] = f.default;
      }
      const maxZ = sl.tiles.reduce((acc, t) => Math.max(acc, t.z ?? 1), 1);
      const id = uid('t');
      sl.tiles.push({
        id,
        type: m.id,
        x,
        y,
        w,
        h,
        z: maxZ + 1,
        frameless: Boolean(m.default_frameless),
        show_header: Boolean(m.has_header),
        config: cfg
      });
      selectedId = id;
    });
    if (stackedOnTop) {
      showToast('Grid full — placed on top layer');
    }
  }

  function duplicateSelectedTile() {
    if (!selectedTile) return;
    mutateActiveSlide((sl) => {
      const orig = sl.tiles.find((t) => t.id === selectedId);
      if (!orig) return;
      const copy = structuredClone($state.snapshot(orig));
      copy.id = uid('t');
      copy.x = Math.min(COLS - copy.w, copy.x + 1);
      copy.y = Math.min(ROWS - copy.h, copy.y + 1);
      copy.z = sl.tiles.reduce((acc, t) => Math.max(acc, t.z ?? 1), 1) + 1;
      sl.tiles.push(copy);
      selectedId = copy.id;
    });
    showToast('Duplicated widget');
  }

  function removeTile(id: string) {
    mutateActiveSlide((sl) => {
      sl.tiles = sl.tiles.filter((t) => t.id !== id);
      if (selectedId === id) selectedId = sl.tiles[0]?.id ?? '';
    });
  }

  function updateSelected(fn: (t: GridTile, all: GridTile[]) => void) {
    mutateActiveSlide((sl) => {
      const target = sl.tiles.find((t) => t.id === selectedId);
      if (target) fn(target, sl.tiles);
    });
  }

  function pointToCell(clientX: number, clientY: number) {
    if (!boardEl) return { x: 0, y: 0 };
    const rect = boardEl.getBoundingClientRect();
    const cx = Math.floor(((clientX - rect.left) / rect.width) * COLS);
    const cy = Math.floor(((clientY - rect.top) / rect.height) * ROWS);
    return { x: Math.max(0, Math.min(COLS - 1, cx)), y: Math.max(0, Math.min(ROWS - 1, cy)) };
  }

  function startPointerDrag(e: PointerEvent, kind: 'move' | 'resize', t: GridTile) {
    if (previewMode) return;
    if (kind === 'move' && (e.target as HTMLElement).closest('.tx, .rh')) return;
    e.preventDefault();
    e.stopPropagation();
    selectedId = t.id;
    const c = pointToCell(e.clientX, e.clientY);
    (e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId);
    activeDrag = {
      kind,
      id: t.id,
      pointerId: e.pointerId,
      offX: kind === 'move' ? c.x - t.x : 0,
      offY: kind === 'move' ? c.y - t.y : 0,
      snapBefore: snapshotSlides(),
      moved: false
    };
  }

  function handleWindowPointerMove(e: PointerEvent) {
    if (!activeDrag || !activeSlide || e.pointerId !== activeDrag.pointerId) return;
    const t = activeSlide.tiles.find((x) => x.id === activeDrag!.id);
    if (!t) return;
    const c = pointToCell(e.clientX, e.clientY);
    if (activeDrag.kind === 'move') {
      const nx = Math.max(0, Math.min(COLS - t.w, c.x - activeDrag.offX));
      const ny = Math.max(0, Math.min(ROWS - t.h, c.y - activeDrag.offY));
      if (nx !== t.x || ny !== t.y) {
        t.x = nx;
        t.y = ny;
        activeDrag.moved = true;
        slides = [...slides];
      }
    } else {
      const m = manifestFor(t.type);
      const minW = m?.min_size?.w || 2;
      const minH = m?.min_size?.h || 1;
      const nw = Math.max(minW, Math.min(COLS - t.x, c.x - t.x + 1));
      const nh = Math.max(minH, Math.min(ROWS - t.y, c.y - t.y + 1));
      if (nw !== t.w || nh !== t.h) {
        t.w = nw;
        t.h = nh;
        activeDrag.moved = true;
        slides = [...slides];
      }
    }
  }

  function handleWindowPointerUp(e: PointerEvent) {
    if (!activeDrag || e.pointerId !== activeDrag.pointerId) return;
    if (activeDrag.moved) {
      pushUndo(activeDrag.snapBefore);
    }
    activeDrag = null;
  }

  function handleWindowKeyDown(e: KeyboardEvent) {
    if (!open) return;
    const tag = (e.target as HTMLElement | null)?.tagName?.toLowerCase();
    const editingField = tag === 'input' || tag === 'textarea' || tag === 'select';

    if ((e.metaKey || e.ctrlKey) && !editingField) {
      const k = e.key.toLowerCase();
      if (k === 'z' && e.shiftKey) {
        e.preventDefault();
        redo();
        return;
      }
      if (k === 'z') {
        e.preventDefault();
        undo();
        return;
      }
      if (k === 'y') {
        e.preventDefault();
        redo();
        return;
      }
      if (k === 'd' && !previewMode && selectedTile) {
        e.preventDefault();
        duplicateSelectedTile();
        return;
      }
    }

    if (editingField || previewMode) return;

    if (e.key === 'Escape') {
      if (selectedId) {
        e.preventDefault();
        selectedId = '';
      }
      return;
    }

    if (!selectedTile) return;

    if (e.key === 'Delete' || e.key === 'Backspace') {
      e.preventDefault();
      removeTile(selectedTile.id);
      return;
    }

    const deltas: Record<string, [number, number]> = {
      ArrowLeft: [-1, 0],
      ArrowRight: [1, 0],
      ArrowUp: [0, -1],
      ArrowDown: [0, 1]
    };
    const d = deltas[e.key];
    if (!d) return;
    e.preventDefault();
    const [dx, dy] = d;
    if (e.shiftKey) {
      const m = manifestFor(selectedTile.type);
      const minW = m?.min_size?.w || 2;
      const minH = m?.min_size?.h || 1;
      updateSelected((t) => {
        t.w = Math.max(minW, Math.min(COLS - t.x, t.w + dx));
        t.h = Math.max(minH, Math.min(ROWS - t.y, t.h + dy));
      });
    } else {
      updateSelected((t) => {
        t.x = Math.max(0, Math.min(COLS - t.w, t.x + dx));
        t.y = Math.max(0, Math.min(ROWS - t.h, t.y + dy));
      });
    }
  }

  function handleCancel() {
    if (isDirty && typeof window !== 'undefined') {
      if (!window.confirm('Discard unsaved changes to this reel?')) {
        return;
      }
    }
    onClose();
  }

  async function saveAndClose() {
    saving = true;
    saveErr = '';
    try {
      const clean = structuredClone($state.snapshot(slides));
      const firstCustom = clean.find((s) => (!s.kind || s.kind === 'custom') && s.tiles.length > 0) ?? clean[0];
      const payload: FrameLayout | null = clean.length > 0 && firstCustom
        ? {
            cols: COLS,
            rows: ROWS,
            order: reelOrder,
            framed_mat: firstCustom.framed_mat,
            overlay: firstCustom.overlay,
            tiles: firstCustom.tiles,
            slides: clean
          }
        : null;
      const res = await onSaveLayout(payload);
      if (res === false) {
        saveErr = 'Could not save reel. Check your Admin passcode or network and try again.';
        return;
      }
      initialSnap = JSON.stringify({ slides: $state.snapshot(slides), order: reelOrder });
      onClose();
    } catch (e) {
      saveErr = e instanceof Error ? e.message : 'Save failed';
    } finally {
      saving = false;
    }
  }

  async function resetToClassic() {
    if (typeof window !== 'undefined') {
      if (!window.confirm('Reset this frame back to the Classic layout? All custom slides will be removed.')) {
        return;
      }
    }
    saving = true;
    saveErr = '';
    try {
      const res = await onSaveLayout(null);
      if (res === false) {
        saveErr = 'Could not reset frame layout. Check your Admin passcode and try again.';
        return;
      }
      onClose();
    } catch (e) {
      saveErr = e instanceof Error ? e.message : 'Reset failed';
    } finally {
      saving = false;
    }
  }

  async function handleInstallPlugin() {
    const url = pluginUrl.trim();
    if (!url) return;
    pluginBusy = true;
    pluginErr = '';
    pluginMsg = '';
    try {
      const res = await installWidget(url);
      if (!res.ok) {
        pluginErr = res.error || 'Failed to install widget plugin';
      } else {
        pluginUrl = '';
        pluginMsg = 'Widget plugin installed!';
        onReload();
      }
    } catch (e) {
      pluginErr = e instanceof Error ? e.message : 'Install failed';
    } finally {
      pluginBusy = false;
    }
  }

  async function handleUninstallPlugin(id: string) {
    if (typeof window !== 'undefined' && !window.confirm(`Uninstall widget plugin "${id}"?`)) {
      return;
    }
    try {
      await deleteWidget(id);
      onReload();
    } catch (e) {
      pluginErr = e instanceof Error ? e.message : 'Delete failed';
    }
  }
</script>

<svelte:window
  onpointermove={handleWindowPointerMove}
  onpointerup={handleWindowPointerUp}
  onpointercancel={handleWindowPointerUp}
  onkeydown={handleWindowKeyDown}
/>

{#if open && activeSlide}
  <div class="studio-backdrop" role="dialog" aria-modal="true" aria-label="Frame Builder Studio">
    <div class="studio">
      <header class="st-top">
        <div class="st-left">
          <button
            type="button"
            class="st-btn sm drawer-toggle"
            onclick={() => (mobileDrawerOpen = !mobileDrawerOpen)}
            aria-label="Toggle tools panel"
          >
            {mobileDrawerOpen ? 'Hide Tools' : 'Tools'}
          </button>
          <strong>Frame Builder Studio</strong>
          <span class="st-badge">{frame.name}</span>
          {#if isDirty}
            <span class="st-dirty">Unsaved</span>
          {/if}
        </div>

        <div class="st-mid">
          <div class="seg">
            <button type="button" class:active={mode === 'gallery'} onclick={() => (mode = 'gallery')}>✨ Gallery</button>
            <button type="button" class:active={mode === 'edit'} onclick={() => (mode = 'edit')}>⊞ Customize Grid</button>
            <button type="button" class:active={mode === 'preview'} onclick={() => (mode = 'preview')}>Clean Preview</button>
            {#if frame.device_type === 'eink'}
              <button type="button" class:active={mode === 'eink'} onclick={() => (mode = 'eink')}>E-Ink Render</button>
            {/if}
          </div>
        </div>

        <div class="st-right">
          {#if mode === 'edit' && isCustomSlide}
            <button
              type="button"
              class="st-btn sm drawer-toggle"
              onclick={() => (inspectorDrawerOpen = !inspectorDrawerOpen)}
            >
              {inspectorDrawerOpen ? 'Close Insp' : 'Inspect'}
            </button>
          {/if}
          <button type="button" class="st-btn sm" title="Undo (Ctrl+Z)" disabled={undoStack.length === 0} onclick={undo}>↶</button>
          <button type="button" class="st-btn sm" title="Redo (Ctrl+Shift+Z)" disabled={redoStack.length === 0} onclick={redo}>↷</button>
          <button type="button" class="st-btn" disabled={saving} onclick={handleCancel}>Cancel</button>
          <button type="button" class="st-btn primary" disabled={saving} onclick={saveAndClose}>
            {saving ? 'Saving...' : 'Save Reel'}
          </button>
        </div>
      </header>

      {#if saveErr}
        <div class="st-err-banner" role="alert">{saveErr}</div>
      {/if}

      <div class="st-body" class:preview-wide={mode === 'preview' || mode === 'eink'} class:no-inspector={mode === 'gallery' || !isCustomSlide}>
        {#snippet slideNavigator()}
          <div class="side-card slides-card">
            <div class="insp-hdr">
              <h3>Slides ({slides.length})</h3>
              <div class="add-slide-wrap">
                <button
                  type="button"
                  class="st-btn primary sm"
                  onclick={() => (addSlideMenuOpen = !addSlideMenuOpen)}
                >
                  + Add ▾
                </button>
                {#if addSlideMenuOpen}
                  <div class="add-slide-menu" role="menu">
                    <button type="button" role="menuitem" onclick={() => { addSlide(); addSlideMenuOpen = false; }}>⊞ New Grid Slide</button>
                    {#if frame.device_type !== 'eink'}
                      <button type="button" role="menuitem" onclick={() => { addBuiltinSlide('shadowbox'); addSlideMenuOpen = false; }}>🌳 Shadowbox Tree</button>
                      <button type="button" role="menuitem" onclick={() => { addBuiltinSlide('journal'); addSlideMenuOpen = false; }}>📋 Live Journal</button>
                      <button type="button" role="menuitem" onclick={() => { addBuiltinSlide('species'); addSlideMenuOpen = false; }}>🦜 Species Guide</button>
                    {/if}
                    <button type="button" role="menuitem" onclick={() => { duplicateSlide(); addSlideMenuOpen = false; }}>⧉ Duplicate Current</button>
                  </div>
                {/if}
              </div>
            </div>
            <div class="kn-list">
              {#each slides as sl, i (`${sl.id}-${i}`)}
                <div class="kn-card" class:active={i === slideIdx} class:disabled={Boolean(sl.disabled)}>
                  <button
                    type="button"
                    class="kn-pick"
                    onclick={() => {
                      slideIdx = i;
                      selectedId = sl.tiles[0]?.id ?? '';
                      addSlideMenuOpen = false;
                    }}
                  >
                    <div class="mini-grid" aria-hidden="true">
                      {#if sl.kind && sl.kind !== 'custom'}
                        <span class="mini-builtin">{BUILTIN_VIEW_META[sl.kind].icon}</span>
                      {:else}
                        {#each sl.tiles as mt (mt.id)}
                          <i style={`grid-column:${mt.x + 1} / span ${mt.w}; grid-row:${mt.y + 1} / span ${mt.h}`}></i>
                        {/each}
                      {/if}
                    </div>
                    <div class="reel-info">
                      <span class="reel-name">#{i + 1} {sl.name || `Slide ${i + 1}`}</span>
                      <span class="reel-meta">{sl.disabled ? 'Off' : sl.kind && sl.kind !== 'custom' ? 'Built-in' : `${sl.tiles.length}w`}{!sl.disabled && frame.device_type !== 'eink' ? ` · ${sl.duration_sec || 30}s` : ''}</span>
                    </div>
                  </button>
                  <div class="kn-acts">
                    <button
                      type="button"
                      class:off={Boolean(sl.disabled)}
                      title={sl.disabled ? 'Enable slide' : 'Disable slide'}
                      onclick={() => toggleSlideEnabled(i)}
                    >
                      {sl.disabled ? 'Off' : 'On'}
                    </button>
                    <button type="button" title="Move up" disabled={i === 0} onclick={() => moveSlide(i, -1)}>↑</button>
                    <button type="button" title="Move down" disabled={i === slides.length - 1} onclick={() => moveSlide(i, 1)}>↓</button>
                    {#if slides.length > 1}
                      <button type="button" title="Delete slide" onclick={() => deleteSlide(i)}>✕</button>
                    {/if}
                  </div>
                </div>
              {/each}
            </div>
          </div>
        {/snippet}

        {#if mode === 'gallery'}
        <aside class="st-side st-left-panel" class:drawer-open={mobileDrawerOpen}>
          {@render slideNavigator()}

          <div class="side-card">
            <h3>Starter Reels</h3>
            <div class="tpl-grid">
              {#each REEL_PACKS.filter((p) => frame.device_type !== 'eink' || p.einkOk) as rp (rp.id)}
                <button type="button" class="st-btn" onclick={() => applyReelPack(rp.id)}>{rp.label}</button>
              {/each}
            </div>
          </div>

          {#if isCustomSlide}
            <div class="side-card">
              <h3>Slide Look</h3>
              <div class="tpl-grid">
                {#each Object.entries(PRESETS) as [key, p]}
                  <button type="button" class="st-btn" onclick={() => applyPreset(key)}>{p.label}</button>
                {/each}
              </div>
            </div>
          {/if}

          <div class="side-card">
            <button type="button" class="st-btn primary" style="width:100%" onclick={() => (mode = 'edit')}>
              ⊞ Customize 12×8 Grid →
            </button>
            <button type="button" class="st-btn" style="width:100%;margin-top:6px" disabled={saving} onclick={resetToClassic}>
              Use Classic Layout
            </button>
          </div>
        </aside>
        {:else if mode === 'edit'}
        <aside class="st-side st-left-panel" class:drawer-open={mobileDrawerOpen}>
          <div class="seg full-seg">
            <button type="button" class:active={leftTab === 'slides'} onclick={() => (leftTab = 'slides')}>Slides</button>
            <button type="button" class:active={leftTab === 'widgets'} onclick={() => (leftTab = 'widgets')}>Widgets</button>
            <button type="button" class:active={leftTab === 'templates'} onclick={() => (leftTab = 'templates')}>Looks</button>
          </div>

          {#if leftTab === 'slides'}
            {@render slideNavigator()}
          {:else if leftTab === 'templates' || !isCustomSlide}
            <div class="side-card">
              <h3>Starter Reel Packs</h3>
              <div class="tpl-grid">
                {#each REEL_PACKS.filter((p) => frame.device_type !== 'eink' || p.einkOk) as rp (rp.id)}
                  <button type="button" class="st-btn" onclick={() => applyReelPack(rp.id)}>{rp.label}</button>
                {/each}
              </div>
            </div>

            {#if isCustomSlide}
              <div class="side-card">
                <h3>Slide Templates</h3>
                <div class="tpl-grid">
                  {#each Object.entries(PRESETS) as [key, p]}
                    <button type="button" class="st-btn" onclick={() => applyPreset(key)}>{p.label}</button>
                  {/each}
                  <button
                    type="button"
                    class="st-btn danger"
                    onclick={() => mutateActiveSlide((sl) => { sl.tiles = []; selectedId = ''; })}
                  >
                    Clear Slide
                  </button>
                  <button type="button" class="st-btn" disabled={saving} onclick={resetToClassic}>
                    Use Classic
                  </button>
                </div>
              </div>
            {/if}
          {:else}
            <div class="side-card pal-card">
              <h3>Add Widgets (Drag or +)</h3>
              <div class="pal-list">
                {#each manifests as m (m.id)}
                  <div
                    class="pal-row"
                    role="button"
                    tabindex="0"
                    draggable="true"
                    ondragstart={(e) => e.dataTransfer?.setData('text/widget', m.id)}
                    onclick={() => addTile(m)}
                    onkeydown={(e) => e.key === 'Enter' && addTile(m)}
                  >
                    <div>
                      <div class="pal-t">{m.name}</div>
                      <div class="pal-s">{m.default_size.w}×{m.default_size.h}{!m.builtin ? ' · plugin' : ''}</div>
                    </div>
                    {#if !m.builtin}
                      <button type="button" class="del-x" onclick={(e) => { e.stopPropagation(); handleUninstallPlugin(m.id); }}>✕</button>
                    {:else}
                      <span class="add-plus">+</span>
                    {/if}
                  </div>
                {/each}
              </div>
              <div class="plug-box">
                <input
                  type="text"
                  bind:value={pluginUrl}
                  placeholder="GitHub or widget.json URL..."
                  onkeydown={(e) => e.key === 'Enter' && handleInstallPlugin()}
                />
                <button type="button" class="st-btn primary sm" disabled={pluginBusy || !pluginUrl.trim()} onclick={handleInstallPlugin}>
                  {pluginBusy ? '...' : 'Install'}
                </button>
              </div>
              {#if pluginErr || pluginMsg}
                <div class="plug-msg" class:err={Boolean(pluginErr)}>{pluginErr || pluginMsg}</div>
              {/if}
            </div>
          {/if}
        </aside>
        {/if}

        <section class="st-stage">
          <div class="slide-opts">
            <input
              class="slide-name-in"
              type="text"
              value={activeSlide.name || ''}
              placeholder="Slide name"
              oninput={(e) => mutateActiveSlide((sl) => { sl.name = (e.currentTarget as HTMLInputElement).value; }, false)}
            />
            <label class="chk">
              <input
                type="checkbox"
                checked={!activeSlide.disabled}
                onchange={(e) => mutateActiveSlide((sl) => { sl.disabled = !(e.currentTarget as HTMLInputElement).checked; })}
              />
              Enabled
            </label>
            {#if frame.device_type === 'eink'}
              <span class="eink-hint">Advances on each E-Ink wakeup</span>
            {:else}
              <label class="fld-inline">
                <span>Hold</span>
                <select
                  value={String(activeSlide.duration_sec || 30)}
                  onchange={(e) => mutateActiveSlide((sl) => { sl.duration_sec = Number((e.currentTarget as HTMLSelectElement).value) || 30; })}
                >
                  <option value="15">15s</option>
                  <option value="30">30s</option>
                  <option value="60">60s</option>
                  <option value="300">5m</option>
                  <option value="900">15m</option>
                </select>
              </label>
              {#if slides.length > 1}
                <div class="seg">
                  <button type="button" class:active={reelOrder === 'sequence'} onclick={() => (reelOrder = 'sequence')}>In Order</button>
                  <button type="button" class:active={reelOrder === 'random'} onclick={() => (reelOrder = 'random')}>Random</button>
                </div>
              {/if}
            {/if}
            {#if isCustomSlide}
            <label class="fld-inline">
              <span>Art</span>
              <select
                aria-label="Slide artwork style"
                value={activeSlide.media_style || ''}
                onchange={(e) => mutateActiveSlide((sl) => { sl.media_style = (e.currentTarget as HTMLSelectElement).value as MediaStyle | ''; })}
              >
                <option value="">Follow Frame</option>
                <option value="paperbirb">PaperBIRB</option>
                <option value="illustrated">Inky Plates</option>
                {#if frame.device_type !== 'eink'}
                  <option value="classic">Classic Cuts</option>
                {/if}
                <option value="photo">HD Photos</option>
              </select>
            </label>
            <label class="chk">
              <input type="checkbox" checked={activeSlide.framed_mat} onchange={(e) => mutateActiveSlide((sl) => { sl.framed_mat = (e.currentTarget as HTMLInputElement).checked; })} />
              Mat
            </label>
            <label class="chk">
              <input type="checkbox" checked={activeSlide.overlay.enabled} onchange={(e) => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, enabled: (e.currentTarget as HTMLInputElement).checked }; })} />
              Top Bar
            </label>
            {#if activeSlide.overlay.enabled}
              <label class="chk"><input type="checkbox" checked={Boolean(activeSlide.overlay.floating)} onchange={(e) => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, floating: (e.currentTarget as HTMLInputElement).checked }; })} /> Float (OG)</label>
              <label class="chk"><input type="checkbox" checked={activeSlide.overlay.show_title} onchange={(e) => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, show_title: (e.currentTarget as HTMLInputElement).checked }; })} /> Title</label>
              <label class="chk"><input type="checkbox" checked={activeSlide.overlay.show_time} onchange={(e) => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, show_time: (e.currentTarget as HTMLInputElement).checked }; })} /> Time</label>
              <label class="chk"><input type="checkbox" checked={activeSlide.overlay.show_weather} onchange={(e) => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, show_weather: (e.currentTarget as HTMLInputElement).checked }; })} /> Weather</label>
            {/if}
            {/if}
          </div>

          <div class="canvas-wrap">
            {#if toastMsg}
              <div class="st-toast" role="status">{toastMsg}</div>
            {/if}

            {#if !isCustomSlide && activeSlide.kind && activeSlide.kind !== 'custom'}
              {@const meta = BUILTIN_VIEW_META[activeSlide.kind]}
              <div class="bezel builtin-bezel" class:paper={isLightThemeMode(frame.theme)} style={`aspect-ratio:${bezelAspect}`}>
                <div class="builtin-card">
                  <div class="builtin-ico">{meta.icon}</div>
                  <h2>{meta.title}</h2>
                  <p>{meta.desc}</p>
                  <span class="st-badge">Built-in Interactive View · Hold {activeSlide.duration_sec || 60}s</span>
                </div>
              </div>
            {:else if mode === 'eink'}
              <div class="bezel eink-render-box" style={`aspect-ratio:${bezelAspect}`}>
                {#if einkLoading}
                  <div class="eink-status">Rendering E-Ink bitmap...</div>
                {:else if einkErr}
                  <div class="eink-status err">{einkErr}</div>
                {:else if einkBlobUrl}
                  <img class="eink-img" src={einkBlobUrl} alt="Server-rendered E-Ink preview" draggable={false} />
                {/if}
              </div>
            {:else}
              <div
                class="bezel"
                class:paper={isLightThemeMode(frame.theme)}
                class:mono={frame.device_type === 'eink' && frame.eink_dither === '1bit'}
                class:preview-mode={previewMode}
                style={`aspect-ratio:${bezelAspect}`}
              >
                <div class="bezel-inner" class:mat={activeSlide.framed_mat}>
                  {#if activeSlide.overlay.enabled && (activeSlide.overlay.show_title || activeSlide.overlay.show_time || activeSlide.overlay.show_weather)}
                    <div class="ov-bar" class:floating={Boolean(activeSlide.overlay.floating)}>
                      <div class="ov-l">
                        {#if activeSlide.overlay.show_title}
                          <span class="ov-pill">
                            <span class="ov-dot" class:on={data.birdnet_online}></span>
                            <span>{data.settings.title || 'BACKYARD BIRDS'}</span>
                            {#if activeSlide.overlay.floating}
                              <span class="ov-meta">· {data.species_today} species · {data.detections_today} calls</span>
                            {/if}
                          </span>
                        {/if}
                      </div>
                      {#if activeSlide.overlay.show_time || activeSlide.overlay.show_weather}
                        <div class="ov-clock">
                          <div class="ov-clock-top">
                            {#if activeSlide.overlay.show_weather && data.weather?.available}
                              <span class="ov-wx">{weatherGlyph(data.weather.icon)} <strong>{Math.round(data.weather.temp_f)}°</strong> {data.weather.condition}</span>
                            {/if}
                            {#if activeSlide.overlay.show_time}
                              <span class="ov-time">{nowDate.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })}</span>
                            {/if}
                          </div>
                          <div class="ov-clock-sub">
                            {nowDate.toLocaleDateString([], { weekday: 'short', month: 'short', day: 'numeric' })}
                            {#if activeSlide.overlay.show_weather && data.weather?.available && data.weather.sunrise && data.weather.sunset}
                              · ☀ {data.weather.sunrise} / {data.weather.sunset}
                            {/if}
                          </div>
                        </div>
                      {/if}
                    </div>
                  {/if}

                  <div
                    bind:this={boardEl}
                    class="board"
                    role="application"
                    aria-label="WYSIWYG 12 by 8 frame canvas"
                    ondragover={(e) => e.preventDefault()}
                    ondrop={(e) => {
                      e.preventDefault();
                      const type = e.dataTransfer?.getData('text/widget');
                      const m = type ? manifestFor(type) : undefined;
                      if (m) addTile(m, pointToCell(e.clientX, e.clientY));
                    }}
                  >
                    {#if !previewMode}
                      <div class="guides" aria-hidden="true">
                        {#each Array(COLS * ROWS) as _}<i></i>{/each}
                      </div>
                    {/if}

                    {#each sortedTiles as t (t.id)}
                      {@const surf = tileSurface(t)}
                      <div
                        class="w-tile"
                        class:frameless={surf === 'frameless'}
                        class:glass={surf === 'glass'}
                        class:selected={!previewMode && t.id === selectedId}
                        style={`grid-column:${t.x + 1} / span ${t.w}; grid-row:${t.y + 1} / span ${t.h}; z-index:${t.z ?? 1}`}
                        role="button"
                        tabindex="0"
                        onpointerdown={(e) => startPointerDrag(e, 'move', t)}
                        onkeydown={(e) => e.key === 'Enter' && (selectedId = t.id)}
                      >
                        {#if !previewMode}
                          {@const badge = tileSlotBadge(t)}
                          {#if badge}
                            <span class="slot-pill">{badge}</span>
                          {/if}
                          <button type="button" class="tx" onclick={() => removeTile(t.id)} aria-label="Remove widget">✕</button>
                        {/if}

                        {#if t.type === 'bird_hero'}
                          {@const bird = pickBird(t)}
                          {#if bird}
                            {@const birdSrc = photoUrlForStyle(bird.photo_url, activeStyle, frame.media_priority)}
                            <div class="w-hero">
                              <div class="w-art">
                                {#if activeStyle === 'paperbirb'}
                                  <PaperBird src={birdSrc} alt={bird.common_name} speciesName={bird.common_name} propsMode={frame.props_mode} weather={data.weather} localHour={data.local_hour} hero />
                                {:else}
                                  <img src={birdSrc} alt={bird.common_name} draggable={false} />
                                {/if}
                              </div>
                              {#if cfgBool(t, 'show_name', true)}<div class="w-hname">{bird.common_name}</div>{/if}
                              {#if cfgBool(t, 'show_sci', true) || cfgBool(t, 'show_badge', true)}
                                <div class="w-sub">
                                  {[cfgBool(t, 'show_sci', true) ? bird.scientific_name : '', cfgBool(t, 'show_badge', true) ? `${bird.max_confidence}% · ${bird.last_time || ''}`.replace(/ · $/, '') : ''].filter(Boolean).join(' · ')}
                                </div>
                              {/if}
                            </div>
                          {:else}
                            <div class="w-sub" style="margin:auto">Bird Hero</div>
                          {/if}
                        {:else if t.type === 'bird_strip'}
                          {#if t.show_header}<div class="wk">Recent Birds</div>{/if}
                          <div class="w-strip">
                            {#each stripBirds(t) as b (b.common_name)}
                              {@const stripSrc = photoUrlForStyle(b.photo_url, activeStyle, frame.media_priority)}
                              <div class="ws-item">
                                <div class="w-art">
                                  {#if activeStyle === 'paperbirb'}
                                    <PaperBird src={stripSrc} alt={b.common_name} speciesName={b.common_name} propsMode={frame.props_mode} weather={data.weather} localHour={data.local_hour} compact />
                                  {:else}
                                    <img src={stripSrc} alt={b.common_name} draggable={false} />
                                  {/if}
                                </div>
                                <div class="ws-n">{b.common_name}</div>
                              </div>
                            {/each}
                          </div>
                        {:else if t.type === 'clock'}
                          {#if t.show_header}<div class="wk">Local Time</div>{/if}
                          <div class="w-big">{nowDate.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit', hour12: !cfgBool(t, 'hour24', false) })}</div>
                          {#if cfgBool(t, 'show_date', true)}<div class="w-sub">{nowDate.toLocaleDateString([], { weekday: 'short', month: 'short', day: 'numeric' })}</div>{/if}
                        {:else if t.type === 'weather'}
                          {#if t.show_header}<div class="wk">Weather</div>{/if}
                          {@const useC = String(t.config?.unit ?? 'F').toUpperCase() === 'C'}
                          <div class="w-big">
                            {#if data.weather?.available}
                              {useC ? `${Math.round(((data.weather.temp_f - 32) * 5) / 9)}°C` : `${Math.round(data.weather.temp_f)}°F`} {data.weather.condition}
                            {:else}
                              {useC ? '14°C Clear' : '58°F Clear'}
                            {/if}
                          </div>
                          {#if cfgBool(t, 'show_sun', true) && data.weather?.sunrise}<div class="w-sub">Sun {data.weather.sunrise} · {data.weather.sunset}</div>{/if}
                        {:else if t.type === 'field_guide'}
                          {#if t.show_header}<div class="wk">Field Guide</div>{/if}
                          <div class="w-traits">
                            {#if cfgBool(t, 'show_traits', true)}
                              <div><b>Habitat:</b> {topFacts?.habitat || 'Woodlands & yards'}</div>
                              <div><b>Diet:</b> {topFacts?.diet || 'Seeds, berries & insects'}</div>
                            {/if}
                            {#if cfgBool(t, 'show_note', true)}
                              <div style="margin-top:4px">{topFacts?.note || 'Curated backyard field guide note.'}</div>
                            {/if}
                          </div>
                        {:else if t.type === 'recent_log'}
                          {#if t.show_header}<div class="wk">Last Seen</div>{/if}
                          <div class="w-log">
                            {#each uniqueBirds.slice(0, cfgInt(t, 'limit', 5)) as b (b.common_name)}
                              <div class="wl-r">
                                <span>{b.common_name}{b.count > 1 ? ` (${b.count}×)` : ''}</span>
                                {#if cfgBool(t, 'show_time', true)}<span>{b.last_time || ''}</span>{/if}
                              </div>
                            {/each}
                          </div>
                        {:else if t.type === 'hourly_chart'}
                          {#if t.show_header}<div class="wk">Today's Activity</div>{/if}
                          <div class="w-bars">
                            {#each data.hourly ?? [2,5,8,4,3,6,2,1,4,7,3,1] as v}
                              <i style={`height:${Math.max(8, Math.round((v / maxHour) * 100))}%`} class:z={v === 0}></i>
                            {/each}
                          </div>
                          {#if cfgBool(t, 'show_labels', false)}<div class="w-bl"><span>12a</span><span>12p</span><span>11p</span></div>{/if}
                        {:else if t.type === 'yard_tally'}
                          <div class="w-bar-row"><strong class="w-acc">{data.species_today} species today · {data.detections_today} calls</strong>{#if cfgBool(t, 'show_brand', true)}<span class="w-sub">PERCHFRAME</span>{/if}</div>
                        {:else if t.type === 'yard_title'}
                          <div class="w-bar-row"><strong>{data.settings.title || 'Backyard Birds'}</strong>{#if cfgBool(t, 'show_status', true)}<span class="w-sub">{data.birdnet_online ? '● Live' : '○ Offline'}</span>{/if}</div>
                        {:else}
                          {@const cw = data.custom_widgets?.[`${activeSlide.id}:${t.id}`] ?? data.custom_widgets?.[t.id]}
                          {#if t.show_header}<div class="wk">{cw?.kicker || manifestFor(t.type)?.name || t.type}</div>{/if}
                          <div class="w-big">{cw?.value || 'Plugin'}</div>
                          {#if cw?.subtitle}<div class="w-sub">{cw.subtitle}</div>{/if}
                          {#if cw?.rows && cw.rows.length > 0}
                            <div class="w-log">
                              {#each cw.rows as row}<div class="w-sub">{row}</div>{/each}
                            </div>
                          {/if}
                        {/if}

                        {#if !previewMode}
                          <div
                            class="rh"
                            role="presentation"
                            onpointerdown={(e) => startPointerDrag(e, 'resize', t)}
                          ></div>
                        {/if}
                      </div>
                    {/each}
                  </div>
                </div>
              </div>
            {/if}
          </div>
        </section>

        {#if mode === 'edit' && isCustomSlide}
        <aside class="st-side st-right-panel" class:drawer-open={inspectorDrawerOpen}>
          {#if selectedTile}
            <div class="side-card">
              <div class="insp-hdr">
                <h3>{selectedManifest?.name || selectedTile.type}</h3>
                <div style="display:flex;gap:4px">
                  <button type="button" class="st-btn sm" title="Duplicate (Ctrl+D)" onclick={duplicateSelectedTile}>Dup</button>
                  <button type="button" class="st-btn danger sm" onclick={() => removeTile(selectedTile.id)}>Remove</button>
                </div>
              </div>
              <div class="insp-list">
                <div class="fld">
                  <span>Surface</span>
                  <div class="seg full-seg">
                    <button type="button" class:active={tileSurface(selectedTile) === 'card'} onclick={() => setTileSurface('card')}>Card</button>
                    <button type="button" class:active={tileSurface(selectedTile) === 'glass'} onclick={() => setTileSurface('glass')}>Glass</button>
                    <button type="button" class:active={tileSurface(selectedTile) === 'frameless'} onclick={() => setTileSurface('frameless')}>Clear</button>
                  </div>
                </div>
                {#if selectedManifest?.has_header}
                  <label class="chk">
                    <input
                      type="checkbox"
                      checked={Boolean(selectedTile.show_header)}
                      onchange={(e) => updateSelected((t) => { t.show_header = (e.currentTarget as HTMLInputElement).checked; })}
                    />
                    Show Widget Header
                  </label>
                {/if}
                {#each selectedManifest?.config_fields ?? [] as field (field.key)}
                  {@const curVal = selectedTile.config?.[field.key] ?? field.default}
                  {#if field.type === 'bool'}
                    <label class="chk">
                      <input
                        type="checkbox"
                        checked={Boolean(curVal)}
                        onchange={(e) => updateSelected((t) => {
                          t.config = { ...(t.config ?? {}), [field.key]: (e.currentTarget as HTMLInputElement).checked };
                        })}
                      />
                      {field.label}
                    </label>
                  {:else if field.type === 'select'}
                    <label class="fld">
                      <span>{field.label}</span>
                      <select
                        value={String(curVal ?? '')}
                        onchange={(e) => updateSelected((t) => {
                          t.config = { ...(t.config ?? {}), [field.key]: (e.currentTarget as HTMLSelectElement).value };
                        })}
                      >
                        {#each field.options ?? [] as opt}
                          <option value={opt}>{formatOptionLabel(field.key, opt)}</option>
                        {/each}
                      </select>
                    </label>
                  {:else}
                    <label class="fld">
                      <span>{field.label}</span>
                      <input
                        type={field.type === 'secret' ? 'password' : 'text'}
                        value={String(curVal ?? '')}
                        onchange={(e) => updateSelected((t) => {
                          t.config = { ...(t.config ?? {}), [field.key]: (e.currentTarget as HTMLInputElement).value };
                        })}
                      />
                    </label>
                  {/if}
                {/each}
                <div class="z-row">
                  <button
                    type="button"
                    class="st-btn sm"
                    onclick={() => updateSelected((t, all) => { t.z = all.reduce((a, x) => Math.max(a, x.z ?? 1), 1) + 1; })}
                  >
                    Bring Forward
                  </button>
                  <button
                    type="button"
                    class="st-btn sm"
                    onclick={() => updateSelected((t, all) => { t.z = Math.max(1, all.reduce((a, x) => Math.min(a, x.z ?? 1), 99) - 1); })}
                  >
                    Send Back
                  </button>
                </div>
                <div class="kbd-hint">Arrows nudge · Shift+Arrows resize · Del remove</div>
              </div>
            </div>
          {:else}
            <div class="side-card empty-insp">
              <h3>Widget Inspector</h3>
              <p>Click any widget on the canvas to adjust its surface, options, or layer order.</p>
            </div>
          {/if}

          {#if layersTopDown.length > 1}
            <div class="side-card">
              <h3>Layers (Top to Bottom)</h3>
              <div class="layer-list">
                {#each layersTopDown as lt, li (lt.id)}
                  <div
                    class="layer-row"
                    class:active={lt.id === selectedId}
                    role="button"
                    tabindex="0"
                    onclick={() => (selectedId = lt.id)}
                    onkeydown={(e) => e.key === 'Enter' && (selectedId = lt.id)}
                  >
                    <span class="layer-name">
                      {manifestFor(lt.type)?.name || lt.type}{#if tileSlotBadge(lt)} <span class="layer-slot">({tileSlotBadge(lt)})</span>{/if}
                      <em class="layer-surf">{tileSurface(lt) === 'frameless' ? 'clear' : tileSurface(lt)}</em>
                    </span>
                    <span class="layer-acts">
                      <button type="button" title="Bring up" disabled={li === 0} onclick={(e) => { e.stopPropagation(); nudgeLayer(lt.id, 1); }}>↑</button>
                      <button type="button" title="Send down" disabled={li === layersTopDown.length - 1} onclick={(e) => { e.stopPropagation(); nudgeLayer(lt.id, -1); }}>↓</button>
                    </span>
                  </div>
                {/each}
              </div>
            </div>
          {/if}
        </aside>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .studio-backdrop {
    position: fixed;
    inset: 0;
    z-index: 95;
    background: rgba(4, 7, 6, 0.88);
    backdrop-filter: blur(12px);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 16px;
  }

  .studio {
    width: min(1540px, 97vw);
    height: min(940px, 94vh);
    background: var(--bg);
    border: 1px solid var(--border);
    border-radius: 20px;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    box-shadow: 0 30px 90px rgba(0, 0, 0, 0.7);
  }

  .st-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 12px;
    padding: 12px 18px;
    border-bottom: 1px solid var(--border);
    background: var(--surface);
    flex-wrap: wrap;
  }

  .st-left,
  .st-right {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .drawer-toggle {
    display: none;
  }

  .st-badge {
    font-size: 11px;
    font-weight: 700;
    padding: 3px 8px;
    border-radius: 999px;
    background: rgba(74, 222, 128, 0.14);
    color: var(--accent);
  }

  .st-dirty {
    font-size: 11px;
    font-weight: 700;
    padding: 3px 8px;
    border-radius: 999px;
    background: rgba(251, 191, 36, 0.16);
    color: #fbbf24;
  }

  .st-err-banner {
    padding: 8px 18px;
    background: rgba(248, 113, 113, 0.15);
    border-bottom: 1px solid rgba(248, 113, 113, 0.4);
    color: #fca5a5;
    font-size: 12px;
    font-weight: 600;
  }

  .st-body {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: 235px minmax(0, 1fr) 260px;
    overflow: hidden;
    position: relative;
  }

  .st-body.no-inspector {
    grid-template-columns: 235px minmax(0, 1fr);
  }

  .st-body.preview-wide {
    grid-template-columns: minmax(0, 1fr);
  }

  .st-side {
    border-right: 1px solid var(--border);
    background: var(--surface);
    padding: 12px;
    overflow-y: auto;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .st-right-panel {
    border-right: 0;
    border-left: 1px solid var(--border);
  }

  .empty-insp p {
    margin: 0 0 8px;
    font-size: 12px;
    color: var(--muted);
    line-height: 1.45;
  }

  .side-card {
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 12px;
    padding: 12px;
  }

  .side-card h3 {
    margin: 0 0 8px;
    font-size: 11px;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--accent);
  }

  .tpl-grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
  }

  .seg {
    display: inline-flex;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 3px;
    gap: 3px;
  }

  .seg button {
    border: 0;
    background: transparent;
    color: var(--muted);
    padding: 5px 11px;
    border-radius: 7px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
  }

  .seg button.active {
    background: var(--accent);
    color: #06110a;
  }

  .st-btn {
    padding: 6px 12px;
    border-radius: 8px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--fg);
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
  }

  .st-btn:disabled {
    opacity: 0.45;
    cursor: not-allowed;
  }

  .st-btn.sm {
    padding: 4px 8px;
    font-size: 11px;
  }

  .st-btn.primary {
    background: var(--accent);
    color: #06110a;
    border-color: var(--accent);
  }

  .st-btn.danger {
    color: #f87171;
    border-color: rgba(248, 113, 113, 0.35);
  }

  .insp-hdr {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 8px;
  }

  .insp-hdr h3 {
    margin: 0;
  }

  .insp-list {
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .chk {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    cursor: pointer;
    user-select: none;
  }

  .fld {
    display: flex;
    flex-direction: column;
    gap: 3px;
    font-size: 11px;
    color: var(--muted);
  }

  .fld input,
  .fld select,
  .fld-inline select,
  .slide-name-in,
  .plug-box input {
    padding: 6px 8px;
    border-radius: 7px;
    border: 1px solid var(--border);
    background: var(--bg);
    color: var(--fg);
    font-size: 12px;
  }

  .z-row {
    display: flex;
    gap: 6px;
  }

  .kbd-hint {
    font-size: 10px;
    color: var(--muted);
    padding-top: 2px;
  }

  .full-seg {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    width: 100%;
    box-sizing: border-box;
  }

  .layer-list {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  .layer-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
    padding: 5px 8px;
    border-radius: 7px;
    border: 1px solid var(--border);
    background: var(--bg);
    font-size: 11px;
    cursor: pointer;
  }

  .layer-row.active {
    border-color: var(--accent);
    background: rgba(74, 222, 128, 0.08);
  }

  .layer-name {
    display: flex;
    align-items: center;
    gap: 6px;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .layer-surf {
    font-style: normal;
    font-size: 9px;
    text-transform: uppercase;
    color: var(--muted);
  }

  .layer-slot {
    font-size: 10px;
    color: var(--accent);
    font-weight: 700;
  }

  .slot-pill {
    position: absolute;
    top: 5px;
    left: 6px;
    z-index: 6;
    font-size: 9px;
    font-weight: 800;
    letter-spacing: 0.04em;
    padding: 2px 6px;
    border-radius: 999px;
    background: rgba(10, 16, 13, 0.78);
    border: 1px solid rgba(74, 222, 128, 0.45);
    color: var(--accent);
    pointer-events: none;
  }

  .bezel.paper .slot-pill {
    background: rgba(255, 255, 255, 0.9);
    border-color: rgba(22, 101, 52, 0.4);
    color: #166534;
  }

  .layer-acts {
    display: flex;
    gap: 3px;
    flex-shrink: 0;
  }

  .layer-acts button {
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--fg);
    border-radius: 5px;
    padding: 1px 5px;
    font-size: 10px;
    cursor: pointer;
  }

  .layer-acts button:disabled {
    opacity: 0.35;
  }

  .pal-list {
    display: flex;
    flex-direction: column;
    gap: 5px;
    margin-bottom: 10px;
  }

  .pal-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 5px 8px;
    border-radius: 7px;
    border: 1px solid var(--border);
    background: var(--bg);
    cursor: grab;
  }

  .pal-row:hover {
    border-color: var(--accent);
  }

  .pal-t {
    font-size: 12px;
    font-weight: 700;
  }

  .pal-s {
    font-size: 10px;
    color: var(--muted);
  }

  .add-plus {
    font-weight: 800;
    color: var(--accent);
  }

  .del-x {
    border: 0;
    background: transparent;
    color: #f87171;
    cursor: pointer;
    font-size: 11px;
  }

  .plug-box {
    display: flex;
    gap: 6px;
  }

  .plug-box input {
    flex: 1;
    min-width: 0;
  }

  .plug-msg {
    margin-top: 6px;
    font-size: 11px;
    color: var(--accent);
  }

  .plug-msg.err {
    color: #f87171;
  }

  .st-stage {
    display: flex;
    flex-direction: column;
    min-height: 0;
    min-width: 0;
    background: #070b09;
  }

  .slide-opts {
    display: flex;
    align-items: center;
    gap: 12px;
    flex-wrap: wrap;
    padding: 10px 16px;
    border-bottom: 1px solid var(--border);
    background: var(--surface);
  }

  .slide-name-in {
    width: 170px;
    font-weight: 600;
  }

  .fld-inline {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    font-size: 12px;
    color: var(--muted);
  }

  .eink-hint {
    font-size: 11px;
    color: var(--muted);
    padding: 3px 8px;
    border-radius: 6px;
    background: var(--surface-2);
  }

  .canvas-wrap {
    flex: 1;
    min-height: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 18px;
    overflow: hidden;
    position: relative;
  }

  .st-toast {
    position: absolute;
    top: 12px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 40;
    padding: 6px 14px;
    border-radius: 999px;
    background: rgba(15, 23, 18, 0.94);
    border: 1px solid var(--accent);
    color: var(--fg);
    font-size: 12px;
    font-weight: 600;
    pointer-events: none;
  }

  .bezel {
    width: 100%;
    max-width: 1060px;
    max-height: 100%;
    background: #0d1310;
    border: 8px solid #1e2923;
    border-radius: 16px;
    padding: 10px;
    display: flex;
    box-shadow: 0 20px 60px rgba(0, 0, 0, 0.65);
    box-sizing: border-box;
  }

  .eink-render-box {
    align-items: center;
    justify-content: center;
    background: #141916;
  }

  .eink-img {
    width: 100%;
    height: 100%;
    object-fit: contain;
    border-radius: 6px;
    image-rendering: pixelated;
  }

  .eink-status {
    font-size: 13px;
    color: var(--muted);
  }

  .eink-status.err {
    color: #f87171;
  }

  .bezel.paper {
    background: #f8f5ee;
    color: #161816;
    border-color: #d6cfc0;
  }

  .bezel.mono {
    filter: grayscale(1) contrast(1.25);
  }

  .bezel-inner {
    position: relative;
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .bezel-inner.mat {
    border: 1.5px solid rgba(255, 255, 255, 0.14);
    border-radius: 10px;
    padding: 8px;
  }

  .bezel.paper .bezel-inner.mat {
    border-color: rgba(22, 24, 22, 0.18);
  }

  .ov-bar {
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 11px;
    font-weight: 700;
    padding-bottom: 5px;
    border-bottom: 1px solid rgba(255, 255, 255, 0.12);
  }

  .ov-bar.floating {
    position: absolute;
    top: 10px;
    left: 12px;
    right: 12px;
    z-index: 25;
    padding-bottom: 0;
    border-bottom: 0;
    pointer-events: none;
    align-items: flex-start;
  }

  .bezel.paper .ov-bar {
    border-bottom-color: rgba(22, 24, 22, 0.14);
  }

  .ov-pill {
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .ov-bar.floating .ov-pill {
    padding: 4px 10px;
    border-radius: 999px;
    background: rgba(15, 23, 19, 0.72);
    border: 1px solid rgba(255, 255, 255, 0.16);
    backdrop-filter: blur(10px);
  }

  .bezel.paper .ov-bar.floating .ov-pill {
    background: rgba(255, 255, 255, 0.78);
    border-color: rgba(22, 24, 22, 0.14);
  }

  .ov-dot {
    width: 7px;
    height: 7px;
    border-radius: 50%;
    background: #f59e0b;
  }

  .ov-dot.on {
    background: #4ade80;
  }

  .ov-meta {
    font-weight: 500;
    opacity: 0.72;
    font-size: 10px;
  }

  .ov-clock {
    text-align: right;
    display: flex;
    flex-direction: column;
    align-items: flex-end;
    gap: 1px;
  }

  .ov-clock-top {
    display: flex;
    align-items: baseline;
    gap: 8px;
  }

  .ov-wx {
    font-size: 11px;
    font-weight: 600;
  }

  .ov-time {
    font-size: 16px;
    font-weight: 800;
    line-height: 1;
  }

  .ov-bar:not(.floating) .ov-time {
    font-size: 12px;
  }

  .ov-clock-sub {
    font-size: 9px;
    font-weight: 500;
    opacity: 0.7;
  }

  .board {
    position: relative;
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    grid-template-rows: repeat(8, minmax(0, 1fr));
    gap: 5px;
  }

  .guides {
    position: absolute;
    inset: 0;
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    grid-template-rows: repeat(8, minmax(0, 1fr));
    gap: 5px;
    pointer-events: none;
  }

  .guides i {
    border: 1px dashed rgba(255, 255, 255, 0.08);
    border-radius: 5px;
  }

  .bezel.paper .guides i {
    border-color: rgba(22, 24, 22, 0.08);
  }

  .w-tile {
    position: relative;
    border-radius: 9px;
    border: 1px solid rgba(255, 255, 255, 0.14);
    background: rgba(22, 30, 26, 0.88);
    padding: 8px 10px;
    display: flex;
    flex-direction: column;
    overflow: hidden;
    cursor: grab;
    user-select: none;
    touch-action: none;
    min-width: 0;
    min-height: 0;
  }

  .w-tile:focus-visible {
    outline: 2px solid var(--accent);
    outline-offset: 2px;
  }

  .bezel.paper .w-tile {
    background: rgba(255, 255, 255, 0.92);
    border-color: rgba(22, 24, 22, 0.16);
  }

  .w-tile.glass {
    background: rgba(16, 24, 20, 0.62) !important;
    border: 1px solid rgba(255, 255, 255, 0.18) !important;
    backdrop-filter: blur(12px);
    -webkit-backdrop-filter: blur(12px);
    box-shadow: 0 8px 24px rgba(0, 0, 0, 0.28);
  }

  .bezel.paper .w-tile.glass {
    background: rgba(255, 255, 255, 0.72) !important;
    border-color: rgba(22, 24, 22, 0.18) !important;
  }

  .w-tile.frameless {
    background: transparent !important;
    border-color: transparent !important;
  }

  .bezel:not(.preview-mode) .w-tile.frameless {
    border: 1px dashed rgba(255, 255, 255, 0.22) !important;
  }

  .bezel.paper:not(.preview-mode) .w-tile.frameless {
    border: 1px dashed rgba(22, 24, 22, 0.22) !important;
  }

  .w-tile.selected {
    border: 2px solid var(--accent) !important;
    box-shadow: 0 0 0 2px rgba(74, 222, 128, 0.25);
  }

  .tx {
    position: absolute;
    top: 4px;
    right: 4px;
    width: 18px;
    height: 18px;
    border-radius: 50%;
    border: 0;
    background: rgba(0, 0, 0, 0.65);
    color: #fff;
    font-size: 10px;
    cursor: pointer;
    opacity: 0;
    z-index: 6;
  }

  .w-tile:hover .tx,
  .w-tile.selected .tx {
    opacity: 1;
  }

  .rh {
    position: absolute;
    right: 0;
    bottom: 0;
    width: 18px;
    height: 18px;
    cursor: nwse-resize;
    background: linear-gradient(135deg, transparent 50%, var(--accent) 50%);
    border-bottom-right-radius: 7px;
    opacity: 0.75;
    z-index: 6;
    touch-action: none;
  }

  .wk {
    font-size: 9px;
    font-weight: 800;
    letter-spacing: 0.08em;
    text-transform: uppercase;
    color: var(--accent);
    margin-bottom: 3px;
  }

  .bezel.paper .wk {
    color: #166534;
  }

  .w-hero {
    flex: 1;
    min-height: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    gap: 2px;
  }

  .w-art {
    flex: 1;
    min-height: 0;
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
  }

  .w-art img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    pointer-events: none;
  }

  .w-hname {
    font-family: Georgia, serif;
    font-size: clamp(13px, 1.5vw, 22px);
    font-weight: 700;
    line-height: 1.1;
  }

  .w-big {
    font-size: clamp(14px, 1.4vw, 20px);
    font-weight: 800;
    line-height: 1.1;
  }

  .w-sub {
    font-size: 10px;
    opacity: 0.72;
  }

  .w-strip {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: minmax(0, 1fr);
    gap: 6px;
  }

  .ws-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    min-height: 0;
  }

  .ws-n {
    font-size: 10px;
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
    max-width: 100%;
  }

  .w-traits {
    font-size: 11px;
    line-height: 1.35;
    overflow: hidden;
  }

  .w-log {
    display: flex;
    flex-direction: column;
    gap: 3px;
    font-size: 11px;
    overflow: hidden;
  }

  .wl-r {
    display: flex;
    justify-content: space-between;
    gap: 6px;
  }

  .w-bars {
    flex: 1;
    min-height: 22px;
    display: grid;
    grid-template-columns: repeat(24, minmax(0, 1fr));
    align-items: end;
    gap: 2px;
  }

  .w-bars i {
    background: var(--accent);
    border-radius: 2px 2px 0 0;
    display: block;
  }

  .w-bars i.z {
    background: rgba(128, 128, 128, 0.25);
  }

  .w-bl {
    display: flex;
    justify-content: space-between;
    font-size: 9px;
    opacity: 0.65;
  }

  .w-bar-row {
    margin: auto 0;
    display: flex;
    justify-content: space-between;
    align-items: center;
    font-size: 11px;
  }

  .w-acc {
    color: var(--accent);
  }

  .bezel.paper .w-acc {
    color: #166534;
  }

  .add-slide-wrap {
    position: relative;
  }

  .add-slide-menu {
    position: absolute;
    top: calc(100% + 6px);
    right: 0;
    z-index: 50;
    min-width: 175px;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 10px;
    padding: 4px;
    display: flex;
    flex-direction: column;
    gap: 2px;
    box-shadow: 0 14px 36px rgba(0, 0, 0, 0.55);
  }

  .add-slide-menu button {
    border: 0;
    background: transparent;
    color: var(--fg);
    text-align: left;
    padding: 7px 10px;
    border-radius: 7px;
    font-size: 12px;
    font-weight: 600;
    cursor: pointer;
  }

  .add-slide-menu button:hover {
    background: var(--surface-2);
    color: var(--accent);
  }

  .kn-list {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .kn-card {
    display: flex;
    flex-direction: column;
    gap: 6px;
    padding: 7px 8px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--bg);
  }

  .kn-card.active {
    border-color: var(--accent);
    box-shadow: 0 0 0 1px rgba(82, 199, 136, 0.25);
  }

  .kn-card.disabled {
    opacity: 0.48;
  }

  .kn-pick {
    border: 0;
    background: transparent;
    color: var(--fg);
    display: flex;
    align-items: center;
    gap: 8px;
    text-align: left;
    cursor: pointer;
    padding: 0;
    width: 100%;
  }

  .kn-acts {
    display: flex;
    gap: 4px;
    justify-content: flex-end;
  }

  .kn-acts button {
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--muted);
    border-radius: 6px;
    padding: 2px 6px;
    font-size: 10px;
    cursor: pointer;
  }

  .kn-acts button.off {
    color: #f87171;
  }

  .kn-acts button:disabled {
    opacity: 0.35;
  }

  .mini-grid {
    width: 44px;
    height: 28px;
    border-radius: 4px;
    border: 1px solid var(--border);
    background: var(--bg);
    padding: 2px;
    display: grid;
    grid-template-columns: repeat(12, 1fr);
    grid-template-rows: repeat(8, 1fr);
    gap: 1px;
    flex-shrink: 0;
  }

  .mini-grid i {
    background: rgba(74, 222, 128, 0.55);
    border-radius: 1px;
    display: block;
  }

  .mini-builtin {
    grid-column: 1 / -1;
    grid-row: 1 / -1;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 13px;
  }

  .builtin-bezel {
    align-items: center;
    justify-content: center;
  }

  .builtin-card {
    max-width: 420px;
    text-align: center;
    padding: 28px 24px;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 10px;
  }

  .builtin-ico {
    font-size: 46px;
    line-height: 1;
  }

  .builtin-card h2 {
    margin: 0;
    font-size: 22px;
  }

  .builtin-card p {
    margin: 0;
    font-size: 13px;
    opacity: 0.78;
    line-height: 1.5;
  }

  .reel-info {
    display: flex;
    flex-direction: column;
    gap: 1px;
  }

  .reel-name {
    font-size: 12px;
    font-weight: 700;
  }

  .reel-meta {
    font-size: 10px;
    color: var(--muted);
  }

  @media (max-width: 1120px) {
    .studio-backdrop {
      padding: 6px;
    }

    .studio {
      width: 100vw;
      height: 100vh;
      border-radius: 12px;
    }

    .drawer-toggle {
      display: inline-flex;
    }

    .st-body,
    .st-body.no-inspector {
      grid-template-columns: minmax(0, 1fr);
    }

    .st-left-panel {
      display: none;
      position: absolute;
      inset: 0 auto 0 0;
      width: min(300px, 86vw);
      z-index: 30;
      box-shadow: 12px 0 40px rgba(0, 0, 0, 0.7);
    }

    .st-left-panel.drawer-open {
      display: flex;
    }

    .st-right-panel {
      display: none;
      position: absolute;
      inset: 0 0 0 auto;
      width: min(300px, 86vw);
      z-index: 30;
      box-shadow: -12px 0 40px rgba(0, 0, 0, 0.7);
    }

    .st-right-panel.drawer-open {
      display: flex;
    }
  }
</style>
