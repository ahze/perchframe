<script lang="ts">
  import { deleteWidget, fetchSpeciesFacts, installWidget, renderPreviewImage, weatherGlyph } from '../api';
  import type {
    FrameLayout,
    FrameProfile,
    FrameSlide,
    GridTile,
    MediaStyle,
    RangeMode,
    SlideKind,
    SpeciesFacts,
    SpeciesSummary,
    StateResponse,
    TileSurface,
    WidgetManifest
  } from '../types';
  import PaperBird from './PaperBird.svelte';
  import ShadowboxView from '../../views/ShadowboxView.svelte';
  import JournalView from '../../views/JournalView.svelte';
  import SpeciesView from '../../views/SpeciesView.svelte';
  import { computeReelReturns, effectiveSlideRepeatEvery, formatRepeatBadge, photoUrlForStyle, slideHasAutoBirdHero } from '../sky';

  interface Props {
    open: boolean;
    initialSlideIdx?: number;
    frame: FrameProfile;
    state: StateResponse;
    onSaveLayout: (layout: FrameLayout | null) => Promise<boolean> | void;
    onSlideChange?: (idx: number) => void;
    onDirtyChange?: (dirty: boolean) => void;
    onClose: () => void;
    onReload: () => void;
  }

  let { open, initialSlideIdx = 0, frame, state: data, onSaveLayout, onSlideChange, onDirtyChange, onClose, onReload }: Props = $props();

  const modUndoLabel =
    typeof navigator !== 'undefined' && /Mac|iPhone|iPad/.test(navigator.platform || '') ? 'Cmd+Z' : 'Ctrl+Z';

  const COLS = 12;
  const ROWS = 8;

  type ResizeDir = 'n' | 's' | 'e' | 'w' | 'ne' | 'nw' | 'se' | 'sw';
  const RESIZE_DIRS: ResizeDir[] = ['nw', 'n', 'ne', 'e', 'se', 's', 'sw', 'w'];

  function uid(prefix: string): string {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function') {
      return `${prefix}${crypto.randomUUID().replace(/-/g, '').slice(0, 8)}`;
    }
    return `${prefix}${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;
  }

  function formatHoldSec(sec: number): string {
    return sec >= 60 && sec % 60 === 0 ? `${sec / 60}m` : `${sec}s`;
  }

  function makeSlide(
    name: string,
    tiles: GridTile[],
    overlayOn = true,
    dur = 0,
    floatingOverlay = false,
    showTime?: boolean
  ): FrameSlide {
    const timeOn = showTime ?? frame.device_type !== 'eink';
    return {
      id: uid('s'),
      kind: 'custom',
      name,
      duration_sec: dur,
      framed_mat: !floatingOverlay,
      overlay: { enabled: overlayOn, floating: floatingOverlay, show_title: true, show_time: timeOn, show_weather: true, show_controls: true },
      tiles: tiles.map((t) => ({ ...t, id: uid('t') }))
    };
  }

  function makeBuiltinSlide(kind: Exclude<SlideKind, 'custom'>, dur = 0): FrameSlide {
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

  const BUILTIN_VIEW_META: Record<Exclude<SlideKind, 'custom'>, { title: string; desc: string }> = {
    shadowbox: {
      title: 'Shadowbox Tree',
      desc: "Animated backyard oak tree with today's birds perched on branches and seasonal scenery."
    },
    journal: {
      title: 'Live Journal',
      desc: 'Chronological stream of every bird heard today with match confidence, facts, and call playback.'
    },
    species: {
      title: 'Species Guide',
      desc: 'Full grid of backyard visitors with artwork cards, visit counts, and field notes.'
    }
  };

  interface PresetDef {
    label: string;
    desc: string;
    previewBoxes: Array<{ x: number; y: number; w: number; h: number }>;
    build: () => FrameSlide;
  }

  const PRESETS: Record<string, PresetDef> = {
    og_fullbleed: {
      label: 'Gallery Hero',
      desc: 'Full-bleed bird artwork with floating overlay',
      previewBoxes: [{ x: 0, y: 0, w: 12, h: 8 }],
      build: () =>
        makeSlide(
          'Gallery',
          [
            { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 12, h: 8, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } }
          ],
          true,
          0,
          true
        )
    },
    field_guide: {
      label: 'Field Guide',
      desc: 'Full-height hero portrait paired with species traits & recent log',
      previewBoxes: [
        { x: 0, y: 0, w: 6, h: 8 },
        { x: 6, y: 0, w: 6, h: 5 },
        { x: 6, y: 5, w: 6, h: 3 }
      ],
      build: () =>
        makeSlide('Field Guide', [
          { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 6, h: 8, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
          { id: 't2', type: 'field_guide', x: 6, y: 0, w: 6, h: 5, z: 2, surface: 'card', frameless: false, show_header: true, config: { show_traits: true, show_note: true } },
          { id: 't3', type: 'recent_log', x: 6, y: 5, w: 6, h: 3, z: 2, surface: 'card', frameless: false, show_header: true, config: { limit: '4', show_time: true } }
        ])
    },
    last4: {
      label: 'Recent Quartet (2×2)',
      desc: 'Four unique recent visitors in a roomy 2×2 showcase',
      previewBoxes: [
        { x: 0, y: 0, w: 6, h: 4 },
        { x: 6, y: 0, w: 6, h: 4 },
        { x: 0, y: 4, w: 6, h: 4 },
        { x: 6, y: 4, w: 6, h: 4 }
      ],
      build: () => ({
        ...makeSlide('Recent Quartet', [
          { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 6, h: 4, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: false, show_badge: true } },
          { id: 't2', type: 'bird_hero', x: 6, y: 0, w: 6, h: 4, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: false, show_badge: true } },
          { id: 't3', type: 'bird_hero', x: 0, y: 4, w: 6, h: 4, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: false, show_badge: true } },
          { id: 't4', type: 'bird_hero', x: 6, y: 4, w: 6, h: 4, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: false, show_badge: true } }
        ]),
        min_birds: 2
      })
    },
    eink_snapshot: {
      label: 'Yard Snapshot (2-Up)',
      desc: 'Top two visitors paired with dawn chorus chart & yard tally',
      previewBoxes: [
        { x: 0, y: 0, w: 6, h: 5 },
        { x: 6, y: 0, w: 6, h: 5 },
        { x: 0, y: 5, w: 8, h: 3 },
        { x: 8, y: 5, w: 4, h: 3 }
      ],
      build: () => ({
        ...makeSlide('Yard Snapshot', [
          { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 6, h: 5, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: '1', show_name: true, show_sci: false, show_badge: true } },
          { id: 't2', type: 'bird_hero', x: 6, y: 0, w: 6, h: 5, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: '2', show_name: true, show_sci: false, show_badge: true } },
          { id: 't3', type: 'hourly_chart', x: 0, y: 5, w: 8, h: 3, z: 2, surface: 'card', frameless: false, show_header: true, config: { show_labels: true } },
          { id: 't4', type: 'yard_tally', x: 8, y: 5, w: 4, h: 3, z: 2, surface: 'card', frameless: false, show_header: false, config: { show_brand: true } }
        ]),
        min_birds: 2
      })
    },
    dashboard: {
      label: 'Yard Dashboard',
      desc: 'Hero bird with clock, weather, log & activity chart',
      previewBoxes: [
        { x: 0, y: 0, w: 6, h: 7 },
        { x: 6, y: 0, w: 3, h: 2 },
        { x: 9, y: 0, w: 3, h: 2 },
        { x: 6, y: 2, w: 6, h: 3 },
        { x: 6, y: 5, w: 6, h: 2 },
        { x: 0, y: 7, w: 12, h: 1 }
      ],
      build: () =>
        makeSlide(
          'Dashboard',
          [
            { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 6, h: 7, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
            { id: 't2', type: 'clock', x: 6, y: 0, w: 3, h: 2, z: 2, surface: 'card', frameless: false, show_header: true, config: { hour24: false, show_date: true } },
            { id: 't3', type: 'weather', x: 9, y: 0, w: 3, h: 2, z: 2, surface: 'card', frameless: false, show_header: true, config: { unit: 'F', show_sun: true } },
            { id: 't4', type: 'recent_log', x: 6, y: 2, w: 6, h: 3, z: 2, surface: 'card', frameless: false, show_header: true, config: { limit: '5', show_time: true } },
            { id: 't5', type: 'hourly_chart', x: 6, y: 5, w: 6, h: 2, z: 2, surface: 'card', frameless: false, show_header: true, config: { show_labels: false } },
            { id: 't6', type: 'yard_tally', x: 0, y: 7, w: 12, h: 1, z: 2, surface: 'card', frameless: false, show_header: false, config: { show_brand: true } }
          ],
          false
        )
    },
    wall13: {
      label: '13.3" Wall Art',
      desc: 'Balanced split with full-width dawn chorus bars',
      previewBoxes: [
        { x: 0, y: 0, w: 6, h: 6 },
        { x: 6, y: 0, w: 6, h: 3 },
        { x: 6, y: 3, w: 6, h: 3 },
        { x: 0, y: 6, w: 12, h: 2 }
      ],
      build: () =>
        makeSlide('13.3" Wall Art', [
          { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 6, h: 6, z: 1, surface: 'frameless', frameless: true, show_header: false, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
          { id: 't2', type: 'field_guide', x: 6, y: 0, w: 6, h: 3, z: 2, surface: 'card', frameless: false, show_header: true, config: { show_traits: true, show_note: true } },
          { id: 't3', type: 'recent_log', x: 6, y: 3, w: 6, h: 3, z: 2, surface: 'card', frameless: false, show_header: true, config: { limit: '5', show_time: true } },
          { id: 't4', type: 'hourly_chart', x: 0, y: 6, w: 12, h: 2, z: 3, surface: 'frameless', frameless: true, show_header: false, config: { show_labels: true } }
        ])
    },
    blank: {
      label: 'Blank 12×8 Grid',
      desc: 'Empty canvas ready for custom widget layout',
      previewBoxes: [],
      build: () => makeSlide('Custom Slide', [], true, 0, false)
    }
  };

  const REEL_PACKS: Array<{ id: string; label: string; desc: string; einkOk: boolean; build: () => FrameSlide[] }> = [
    {
      id: 'classic_mix',
      label: 'Default 4-Slide Ambient Reel',
      desc: 'Gallery (repeats), Field Guide, Recent Quartet & Shadowbox',
      einkOk: false,
      build: () => [
        { ...PRESETS.og_fullbleed.build(), repeat_every: 1 },
        PRESETS.field_guide.build(),
        PRESETS.last4.build(),
        makeBuiltinSlide('shadowbox')
      ]
    },
    {
      id: 'eink_trio',
      label: 'E-Ink Duo (Battery Smart)',
      desc: 'Field Guide & 2-up Yard Snapshot without live clocks',
      einkOk: true,
      build: () =>
        [PRESETS.field_guide.build(), PRESETS.eink_snapshot.build()].map((s) => ({
          ...s,
          duration_sec: 0,
          overlay: { ...s.overlay, floating: false, show_time: false }
        }))
    },
    {
      id: 'art_showcase',
      label: 'Art Showcase (3 Slides)',
      desc: 'Gallery Hero, Recent Quartet & 13.3" Wall Art',
      einkOk: true,
      build: () =>
        [PRESETS.og_fullbleed.build(), PRESETS.last4.build(), PRESETS.wall13.build()].map((s) =>
          frame.device_type === 'eink' ? { ...s, overlay: { ...s.overlay, floating: false, show_time: false } } : s
        )
    },
    {
      id: 'yard_ops',
      label: 'Dashboard & Live Views (3 Slides)',
      desc: 'Yard Dashboard, Shadowbox Tree & Species Guide',
      einkOk: false,
      build: () => [
        PRESETS.dashboard.build(),
        makeBuiltinSlide('shadowbox'),
        makeBuiltinSlide('species')
      ]
    }
  ];

  const SHORT_ART_LABELS: Record<string, string> = {
    paperbirb: 'PaperBIRB',
    classic: 'Classic',
    illustrated: 'Inky',
    photo: 'Photos'
  };

  function shortArtLabel(style: string | undefined): string {
    if (!style) return 'Follow Frame';
    if (SHORT_ART_LABELS[style]) return SHORT_ART_LABELS[style];
    if (style.startsWith('pack:')) {
      const slug = style.slice(5);
      const found = (data.custom_packs ?? []).find((p) => p.id === slug);
      return found?.name || slug;
    }
    return style;
  }

  type StudioMode = 'edit' | 'preview' | 'eink';
  type OpenMenu = '' | 'add_slide' | 'add_widget' | 'layout' | 'starter_reels';

  let slides = $state<FrameSlide[]>([]);
  let reelOrder = $state<'sequence' | 'random'>('sequence');
  let initialSnap = $state('');
  let undoStack = $state<string[]>([]);
  let redoStack = $state<string[]>([]);
  let slideIdx = $state(0);
  let selectedId = $state('');
  let inspectorTab = $state<'slide' | 'widget'>('slide');
  let mode = $state<StudioMode>('edit');
  let gridEditMode = $state(false);
  let showGridChrome = $derived(mode === 'edit' && gridEditMode);
  let openMenu = $state<OpenMenu>('');
  let mobileDrawerOpen = $state(false);
  let inspectorDrawerOpen = $state(false);
  let boardEl: HTMLDivElement | undefined = $state();
  let builtinStageW = $state(960);
  let builtinStageH = $state(600);
  let bezelClientW = $state(960);
  let builtinRange = $state<RangeMode>('today');
  let titleUndoSnap = $state<string | null>(null);
  let lastEinkRenderKey = '';

  let slideDragIdx = $state<number | null>(null);
  let slideDropIdx = $state<number | null>(null);
  let paletteDragManifest = $state<WidgetManifest | null>(null);
  let paletteHoverCell = $state<{ x: number; y: number } | null>(null);

  let activeDrag = $state<{
    kind: 'move' | 'resize';
    dir?: ResizeDir;
    id: string;
    pointerId: number;
    offX: number;
    offY: number;
    orig: { x: number; y: number; w: number; h: number };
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

  const noop = () => {};

  function showToast(msg: string) {
    toastMsg = msg;
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(() => {
      toastMsg = '';
    }, 2600);
  }

  function snapshotSlides(): string {
    return JSON.stringify({
      slides: $state.snapshot(slides),
      order: reelOrder
    });
  }

  function restoreSnapshot(raw: string) {
    const parsed = JSON.parse(raw) as { slides: FrameSlide[]; order?: 'sequence' | 'random' } | FrameSlide[];
    if (Array.isArray(parsed)) {
      slides = parsed;
    } else {
      slides = parsed.slides;
      if (parsed.order) reelOrder = parsed.order;
    }
    slideIdx = Math.max(0, Math.min(slideIdx, slides.length - 1));
    if (!slides[slideIdx]?.tiles.some((t) => t.id === selectedId)) {
      selectedId = '';
      inspectorTab = 'slide';
    }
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
    restoreSnapshot(prev);
  }

  function redo() {
    if (redoStack.length === 0) return;
    const next = redoStack[redoStack.length - 1];
    undoStack = [...undoStack.slice(-39), snapshotSlides()];
    redoStack = redoStack.slice(0, -1);
    restoreSnapshot(next);
  }

  $effect(() => {
    const nowOpen = open;
    if (nowOpen && !wasOpen) {
      const existing = frame.layout;
      if (existing?.slides && existing.slides.length > 0) {
        const cloned = structuredClone($state.snapshot(existing.slides));
        if (existing.spotlight_slide_id && (existing.spotlight_every ?? 0) > 0) {
          for (const sl of cloned) {
            if (sl.id === existing.spotlight_slide_id && !(sl.repeat_every && sl.repeat_every > 0)) {
              sl.repeat_every = existing.spotlight_every;
              break;
            }
          }
        }
        slides = cloned;
      } else if (existing?.tiles && existing.tiles.length > 0) {
        slides = [
          {
            id: uid('s'),
            kind: 'custom',
            name: 'Slide 1',
            duration_sec: 0,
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
      initialSnap = snapshotSlides();
      undoStack = [];
      redoStack = [];
      const startIdx = Math.max(0, Math.min(initialSlideIdx, slides.length - 1));
      slideIdx = startIdx;
      selectedId = '';
      inspectorTab = 'slide';
      mode = 'edit';
      openMenu = '';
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

  let isDirty = $derived(open && initialSnap !== '' && snapshotSlides() !== initialSnap);
  let enabledSlidesCount = $derived(slides.filter((s) => !s.disabled).length);
  let activePoolEntries = $derived.by(() =>
    slides
      .map((slide, rawIdx) => ({ slide, rawIdx }))
      .filter((x) => {
        if (x.slide.disabled) return false;
        if (frame.device_type === 'eink') {
          return (!x.slide.kind || x.slide.kind === 'custom') && x.slide.tiles.length > 0;
        }
        return true;
      })
  );
  let activePoolCount = $derived(activePoolEntries.length);

  $effect(() => {
    onDirtyChange?.(Boolean(open && isDirty));
  });

  function handleBeforeUnload(e: BeforeUnloadEvent) {
    if (open && isDirty) {
      e.preventDefault();
      e.returnValue = '';
    }
  }

  let reelReturnsByRawIdx = $derived.by(() => {
    const out = new Map<number, Array<{ rawIdx: number; slide: FrameSlide; hasAutoBird: boolean }>>();
    if (activePoolEntries.length < 3) return out;
    const returnsMap = computeReelReturns(activePoolEntries.map((x) => x.slide));
    for (const [enIdx, targets] of returnsMap.entries()) {
      const afterEntry = activePoolEntries[enIdx];
      if (!afterEntry) continue;
      out.set(
        afterEntry.rawIdx,
        targets.map((t) => {
          const targetRawIdx = activePoolEntries[t.baseIndex]?.rawIdx ?? t.baseIndex;
          return {
            rawIdx: targetRawIdx,
            slide: t.slide,
            hasAutoBird: slideHasAutoBirdHero(t.slide)
          };
        })
      );
    }
    return out;
  });
  let previewMode = $derived(mode !== 'edit');
  let manifests = $derived<WidgetManifest[]>(data.widgets ?? []);
  let activeSlide = $derived<FrameSlide | null>(slides[slideIdx] ?? slides[0] ?? null);
  let isCustomSlide = $derived(!activeSlide?.kind || activeSlide.kind === 'custom');
  let selectedTile = $derived(activeSlide?.tiles.find((t) => t.id === selectedId) ?? null);
  let selectedManifest = $derived(selectedTile ? manifests.find((m) => m.id === selectedTile.type) ?? null : null);
  let activeStyle = $derived<MediaStyle>((activeSlide?.media_style || frame.active_media_style || frame.media_style || 'paperbirb') as MediaStyle);
  let maxHour = $derived(Math.max(1, ...(data.hourly ?? [1])));

  let widgetGroups = $derived.by(() => {
    const birds: WidgetManifest[] = [];
    const yard: WidgetManifest[] = [];
    const env: WidgetManifest[] = [];
    const plugins: WidgetManifest[] = [];
    for (const m of manifests) {
      if (!m.builtin) plugins.push(m);
      else if (m.id === 'bird_hero' || m.id === 'bird_strip' || m.id === 'field_guide') birds.push(m);
      else if (m.id === 'clock' || m.id === 'weather') env.push(m);
      else yard.push(m);
    }
    return [
      { label: 'Birds & Field Guide', items: birds },
      { label: 'Yard & Activity', items: yard },
      { label: 'Time & Weather', items: env },
      ...(plugins.length > 0 ? [{ label: 'Installed Plugins', items: plugins }] : [])
    ].filter((g) => g.items.length > 0);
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

  function pickBird(t: GridTile): SpeciesSummary | null {
    if (uniqueBirds.length === 0) return null;
    const rawSlot = String(t.config?.slot ?? 'auto');
    let idx = heroSlots.get(t.id) ?? 0;
    if (rawSlot !== 'auto') {
      const n = Number(rawSlot);
      if (Number.isFinite(n) && n >= 1) idx = n - 1;
    }
    if (idx < 0 || idx >= uniqueBirds.length) return null;
    return uniqueBirds[idx];
  }

  let leadHeroBird = $derived.by(() => {
    const firstHero = (activeSlide?.tiles ?? [])
      .filter((t) => t.type === 'bird_hero')
      .sort((a, b) => a.y - b.y || a.x - b.x || a.id.localeCompare(b.id))[0];
    if (firstHero) return pickBird(firstHero) ?? uniqueBirds[0] ?? null;
    return uniqueBirds[0] ?? null;
  });

  $effect(() => {
    const target = leadHeroBird;
    if (!open || !target) return;
    fetchSpeciesFacts(target.common_name, target.scientific_name)
      .then((f) => (topFacts = f))
      .catch(() => {});
  });

  // Live server-rendered E-Ink draft preview when mode === 'eink' (keyed on draft layout + hardware config so SSE background ticks don't flash)
  let einkRenderKey = $derived.by(() => {
    if (!open || mode !== 'eink' || !activeSlide) return '';
    return JSON.stringify({
      f: frame.id,
      w: frame.eink_width || 800,
      h: frame.eink_height || 480,
      th: frame.theme || 'paper',
      d: frame.eink_dither || 'none',
      mp: frame.media_priority ?? [],
      ms: frame.active_media_style || frame.media_style || '',
      idx: slideIdx,
      sl: $state.snapshot(activeSlide)
    });
  });

  $effect(() => {
    const key = einkRenderKey;
    if (!key) {
      lastEinkRenderKey = '';
      return;
    }
    if (key === lastEinkRenderKey && einkBlobUrl) return;
    lastEinkRenderKey = key;
    if (!activeSlide) return;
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

  let sortedTiles = $derived([...(activeSlide?.tiles ?? [])].sort((a, b) => (a.z ?? 1) - (b.z ?? 1)));
  let layersTopDown = $derived([...sortedTiles].reverse());

  let dragGhostRect = $derived.by((): { x: number; y: number; w: number; h: number } | null => {
    if (activeDrag && activeSlide) {
      const t = activeSlide.tiles.find((x) => x.id === activeDrag!.id);
      if (t) return { x: t.x, y: t.y, w: t.w, h: t.h };
    }
    if (paletteDragManifest && paletteHoverCell) {
      const w = Math.max(1, Math.min(COLS, paletteDragManifest.default_size?.w || 4));
      const h = Math.max(1, Math.min(ROWS, paletteDragManifest.default_size?.h || 2));
      return {
        x: Math.max(0, Math.min(COLS - w, paletteHoverCell.x)),
        y: Math.max(0, Math.min(ROWS - h, paletteHoverCell.y)),
        w,
        h
      };
    }
    return null;
  });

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

  let bezelRatioNum = $derived.by(() => {
    if (frame.device_type === 'eink') {
      const w = frame.eink_width || 800;
      const h = frame.eink_height || 480;
      return w / h;
    }
    return 16 / 10;
  });

  let builtinScale = $derived(
    Math.max(0.15, Math.min((builtinStageW || 960) / 1280, (builtinStageH || 600) / 800))
  );
  let customCanvasScale = $derived(
    bezelClientW > 0 && bezelClientW < 840 ? Math.max(0.28, bezelClientW / 880) : 1
  );

  function manifestFor(type: string): WidgetManifest | undefined {
    return manifests.find((m) => m.id === type);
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
        if (heroSlots.size === 1) {
          return frame.device_type === 'eink' ? 'Auto Visitor' : 'Random Today';
        }
        return `Auto #${n}`;
      }
      return `Bird #${raw}`;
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
      if (fieldKey === 'start_at') return 'Auto (After Hero Birds)';
      if (fieldKey === 'slot') {
        if (heroSlots.size <= 1) {
          return frame.device_type === 'eink'
            ? "Auto (Rotate Today's Birds)"
            : "Auto (Shuffle Today's Birds)";
        }
        return 'Auto (Next Unique Bird)';
      }
      return 'Auto';
    }
    if (fieldKey === 'slot') {
      if (opt === '1') return '#1 (Most Recent Bird)';
      if (opt === '2') return '#2 (2nd Most Recent)';
      if (opt === '3') return '#3 (3rd Most Recent)';
      return `#${opt} (${opt}th Most Recent)`;
    }
    if (fieldKey === 'start_at') {
      return opt === '1' ? '#1 (Most Recent Bird)' : `Bird #${opt}`;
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

  function selectSlide(idx: number) {
    slideIdx = idx;
    selectedId = '';
    inspectorTab = 'slide';
    openMenu = '';
  }

  function selectTile(id: string) {
    selectedId = id;
    inspectorTab = id ? 'widget' : 'slide';
  }

  function mutateActiveSlide(fn: (sl: FrameSlide) => void, recordUndo = true) {
    if (!slides[slideIdx]) return;
    if (recordUndo) pushUndo();
    fn(slides[slideIdx]);
    slides = [...slides];
  }

  const DEFAULT_SLIDE_TITLES = new Set([
    '',
    'Gallery',
    'Gallery Hero',
    'Field Guide',
    'Last 4 Birds',
    'Dashboard',
    'Yard Dashboard',
    '13.3" Wall Art',
    'Custom Slide',
    'Shadowbox',
    'Shadowbox Tree',
    'Journal',
    'Live Journal',
    'Species',
    'Species Guide'
  ]);

  function isDefaultSlideTitle(name: string | undefined): boolean {
    const t = (name ?? '').trim();
    return DEFAULT_SLIDE_TITLES.has(t) || /^Slide \d+$/.test(t);
  }

  function applyLayoutToCurrentSlide(presetKey: string) {
    const p = PRESETS[presetKey];
    if (!p || !slides[slideIdx]) return;
    pushUndo();
    const cur = slides[slideIdx];
    const built = p.build();
    const keepName = !isDefaultSlideTitle(cur.name) ? cur.name : built.name;
    slides[slideIdx] = {
      ...built,
      id: cur.id,
      name: keepName,
      duration_sec: cur.duration_sec ?? 0,
      repeat_every: cur.repeat_every,
      media_style: cur.media_style,
      disabled: cur.disabled
    };
    slides = [...slides];
    selectedId = '';
    inspectorTab = 'slide';
    openMenu = '';
    showToast(`Switched layout to ${p.label} (${modUndoLabel} to undo)`);
  }

  function convertCurrentSlideToBuiltin(kind: Exclude<SlideKind, 'custom'>) {
    if (!slides[slideIdx]) return;
    pushUndo();
    const cur = slides[slideIdx];
    const built = makeBuiltinSlide(kind, cur.duration_sec ?? 0);
    const keepName = !isDefaultSlideTitle(cur.name) ? cur.name : built.name;
    slides[slideIdx] = {
      ...built,
      id: cur.id,
      name: keepName,
      repeat_every: cur.repeat_every,
      media_style: cur.media_style,
      disabled: cur.disabled
    };
    slides = [...slides];
    selectedId = '';
    inspectorTab = 'slide';
    openMenu = '';
    showToast(`Switched slide to ${BUILTIN_VIEW_META[kind].title} (${modUndoLabel} to undo)`);
  }

  function applyReelPack(packId: string) {
    const pack = REEL_PACKS.find((p) => p.id === packId);
    if (!pack) return;
    pushUndo();
    slides = pack.build();
    slideIdx = 0;
    selectedId = '';
    inspectorTab = 'slide';
    openMenu = '';
    showToast(`Loaded ${pack.label} (${modUndoLabel} to undo)`);
  }

  function addSlideFromPreset(presetKey: string) {
    const p = PRESETS[presetKey];
    if (!p) return;
    pushUndo();
    const next = p.build();
    slides = [...slides.slice(0, slideIdx + 1), next, ...slides.slice(slideIdx + 1)];
    slideIdx = slideIdx + 1;
    selectedId = '';
    inspectorTab = 'slide';
    openMenu = '';
  }

  function addBuiltinSlide(kind: Exclude<SlideKind, 'custom'>) {
    pushUndo();
    const next = makeBuiltinSlide(kind, 0);
    slides = [...slides.slice(0, slideIdx + 1), next, ...slides.slice(slideIdx + 1)];
    slideIdx = slideIdx + 1;
    selectedId = '';
    inspectorTab = 'slide';
    openMenu = '';
  }

  function duplicateSlideAt(idx = slideIdx) {
    const src = slides[idx];
    if (!src) return;
    pushUndo();
    const copy = structuredClone($state.snapshot(src));
    copy.id = uid('s');
    copy.name = `${copy.name || 'Slide'} Copy`;
    copy.repeat_every = undefined;
    copy.tiles = copy.tiles.map((t) => ({ ...t, id: uid('t') }));
    slides = [...slides.slice(0, idx + 1), copy, ...slides.slice(idx + 1)];
    slideIdx = idx + 1;
    selectedId = '';
    inspectorTab = 'slide';
    openMenu = '';
    showToast('Duplicated slide');
  }

  function deleteSlide(i: number) {
    if (slides.length <= 1) return;
    pushUndo();
    slides = slides.filter((_, idx) => idx !== i);
    slideIdx = Math.max(0, Math.min(slideIdx >= i ? slideIdx - (slideIdx > i ? 1 : 0) : slideIdx, slides.length - 1));
    selectedId = '';
    inspectorTab = 'slide';
    showToast(`Deleted slide (${modUndoLabel} to undo)`);
  }

  function toggleSlideEnabled(i: number) {
    if (!slides[i]) return;
    if (!slides[i].disabled && enabledSlidesCount <= 1) {
      showToast('At least one slide must stay active in the reel');
      return;
    }
    pushUndo();
    slides[i].disabled = !slides[i].disabled;
    slides = [...slides];
  }

  function setReelOrder(nextOrder: 'sequence' | 'random') {
    if (reelOrder === nextOrder) return;
    pushUndo();
    reelOrder = nextOrder;
  }

  function reorderSlides(fromIdx: number, toIdx: number) {
    if (fromIdx === toIdx || fromIdx < 0 || toIdx < 0 || fromIdx >= slides.length || toIdx >= slides.length) return;
    pushUndo();
    const next = [...slides];
    const [moved] = next.splice(fromIdx, 1);
    next.splice(toIdx, 0, moved);
    slides = next;
    slideIdx = toIdx;
  }

  function addTile(m: WidgetManifest, dropCell?: { x: number; y: number }) {
    if (!isCustomSlide) return;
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
      const frameless = Boolean(m.default_frameless);
      sl.tiles.push({
        id,
        type: m.id,
        x,
        y,
        w,
        h,
        z: maxZ + 1,
        surface: frameless ? 'frameless' : 'card',
        frameless,
        show_header: Boolean(m.has_header),
        config: cfg
      });
      selectedId = id;
      inspectorTab = 'widget';
    });
    openMenu = '';
    if (stackedOnTop) {
      showToast('Placed widget on top layer');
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
      inspectorTab = 'widget';
    });
    showToast('Duplicated widget');
  }

  function removeTile(id: string) {
    mutateActiveSlide((sl) => {
      sl.tiles = sl.tiles.filter((t) => t.id !== id);
      if (selectedId === id) {
        selectedId = '';
        inspectorTab = 'slide';
      }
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

  function startPointerDrag(e: PointerEvent, kind: 'move' | 'resize', t: GridTile, dir?: ResizeDir) {
    if (previewMode) return;
    if (kind === 'move' && (e.target as HTMLElement).closest('.tx, .kh')) return;
    e.preventDefault();
    e.stopPropagation();
    openMenu = '';
    selectTile(t.id);
    const c = pointToCell(e.clientX, e.clientY);
    (e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId);
    activeDrag = {
      kind,
      dir,
      id: t.id,
      pointerId: e.pointerId,
      offX: kind === 'move' ? c.x - t.x : 0,
      offY: kind === 'move' ? c.y - t.y : 0,
      orig: { x: t.x, y: t.y, w: t.w, h: t.h },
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
      const dir = activeDrag.dir || 'se';
      const orig = activeDrag.orig;
      const right = orig.x + orig.w;
      const bottom = orig.y + orig.h;

      let nx = orig.x;
      let ny = orig.y;
      let nw = orig.w;
      let nh = orig.h;

      if (dir.includes('e')) {
        nw = Math.max(minW, Math.min(COLS - orig.x, c.x - orig.x + 1));
      } else if (dir.includes('w')) {
        nx = Math.max(0, Math.min(right - minW, c.x));
        nw = right - nx;
      }

      if (dir.includes('s')) {
        nh = Math.max(minH, Math.min(ROWS - orig.y, c.y - orig.y + 1));
      } else if (dir.includes('n')) {
        ny = Math.max(0, Math.min(bottom - minH, c.y));
        nh = bottom - ny;
      }

      if (nx !== t.x || ny !== t.y || nw !== t.w || nh !== t.h) {
        t.x = nx;
        t.y = ny;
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

    if (e.key === 'Escape' && openMenu) {
      e.preventDefault();
      openMenu = '';
      return;
    }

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

    if (editingField) return;

    if (e.key === 'Escape') {
      if (mode !== 'edit') {
        e.preventDefault();
        mode = 'edit';
        return;
      }
      if (selectedId) {
        e.preventDefault();
        selectedId = '';
        inspectorTab = 'slide';
      }
      return;
    }

    if (previewMode || !selectedTile) return;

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
      initialSnap = snapshotSlides();
      onClose();
    } catch (e) {
      saveErr = e instanceof Error ? e.message : 'Save failed';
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
  onbeforeunload={handleBeforeUnload}
/>

{#snippet builtinGlyph(kind: Exclude<SlideKind, 'custom'>, size = 20)}
  {#if kind === 'shadowbox'}
    <svg viewBox="0 0 24 24" width={size} height={size} fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d="M12 21v-7" />
      <path d="M9 21h6" />
      <path d="M12 3a6.5 6.5 0 0 0-5.4 10.1A4.5 4.5 0 0 0 9.5 15h5a4.5 4.5 0 0 0 2.9-1.9A6.5 6.5 0 0 0 12 3Z" />
    </svg>
  {:else if kind === 'journal'}
    <svg viewBox="0 0 24 24" width={size} height={size} fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <rect x="4" y="3.5" width="16" height="17" rx="2.5" />
      <path d="M8 8.5h8M8 12.5h8M8 16.5h5" />
    </svg>
  {:else}
    <svg viewBox="0 0 24 24" width={size} height={size} fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <rect x="3.5" y="4" width="7" height="7" rx="1.6" />
      <rect x="13.5" y="4" width="7" height="7" rx="1.6" />
      <rect x="3.5" y="13" width="7" height="7" rx="1.6" />
      <rect x="13.5" y="13" width="7" height="7" rx="1.6" />
    </svg>
  {/if}
{/snippet}

{#if open && activeSlide}
  <div class="studio-workspace" role="dialog" aria-modal="true" aria-label="Frame Studio">
    {#if openMenu}
      <button
        type="button"
        class="menu-catcher"
        aria-label="Close menu"
        onclick={() => (openMenu = '')}
      ></button>
    {/if}

    <header class="st-top">
      <div class="st-left">
        <button type="button" class="st-btn" disabled={saving} onclick={handleCancel}>
          ← Back
        </button>
        {#if mode === 'edit'}
          <button
            type="button"
            class="st-btn sm drawer-toggle"
            onclick={() => {
              mobileDrawerOpen = !mobileDrawerOpen;
              if (mobileDrawerOpen) inspectorDrawerOpen = false;
            }}
          >
            {mobileDrawerOpen ? 'Hide Slides' : `Slides (${slides.length})`}
          </button>
        {/if}
        <div class="st-title-group">
          <strong>Studio</strong>
          <span class="st-badge">{frame.name}</span>
          {#if isDirty}
            <span class="st-dirty">Edited</span>
          {/if}
        </div>
      </div>

      <div class="st-mid">
        {#if mode === 'edit'}
          {#if isCustomSlide}
            <div class="seg seg-sm" role="group" aria-label="Studio editing mode">
              <button
                type="button"
                class:active={!gridEditMode}
                onclick={() => {
                  gridEditMode = false;
                  selectedId = '';
                  inspectorTab = 'slide';
                  if (openMenu === 'add_widget') openMenu = '';
                }}
              >
                Slides
              </button>
              <button
                type="button"
                class:active={gridEditMode}
                onclick={() => (gridEditMode = true)}
              >
                Customize Grid
              </button>
            </div>
          {/if}

          {#if isCustomSlide && gridEditMode}
          <div class="tb-pop-wrap">
            <button
              type="button"
              class="tb-tool"
              class:active={openMenu === 'add_widget'}
              onclick={() => (openMenu = openMenu === 'add_widget' ? '' : 'add_widget')}
            >
              <svg class="tb-svg-ico" viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" aria-hidden="true">
                <path d="M8 3v10M3 8h10" />
              </svg>
              <span>Widget</span>
              <span class="tb-caret">▾</span>
            </button>

            {#if openMenu === 'add_widget' && isCustomSlide}
              <div class="kn-popover widget-popover" role="menu" aria-label="Add widget">
                <div class="pop-hdr">
                  <strong>Add Widget</strong>
                  <span>Click or drag onto canvas</span>
                </div>
                <div class="pop-scroll">
                  {#each widgetGroups as grp (grp.label)}
                    <div class="pop-sec-lbl">{grp.label}</div>
                    <div class="w-grid-menu">
                      {#each grp.items as m (m.id)}
                        <div
                          class="w-menu-card"
                          role="menuitem"
                          tabindex="0"
                          draggable="true"
                          ondragstart={(e) => {
                            e.dataTransfer?.setData('text/widget', m.id);
                            paletteDragManifest = m;
                            requestAnimationFrame(() => {
                              openMenu = '';
                            });
                          }}
                          ondragend={() => {
                            paletteDragManifest = null;
                            paletteHoverCell = null;
                          }}
                          onclick={() => addTile(m)}
                          onkeydown={(e) => e.key === 'Enter' && addTile(m)}
                        >
                          <div class="wmc-top">
                            <span class="wmc-name">{m.name}</span>
                            {#if !m.builtin}
                              <button
                                type="button"
                                class="del-x"
                                title="Uninstall plugin"
                                onclick={(e) => {
                                  e.stopPropagation();
                                  handleUninstallPlugin(m.id);
                                }}
                              >
                                ✕
                              </button>
                            {:else}
                              <span class="wmc-size">{m.default_size.w}×{m.default_size.h}</span>
                            {/if}
                          </div>
                          {#if m.description}
                            <div class="wmc-desc">{m.description}</div>
                          {/if}
                        </div>
                      {/each}
                    </div>
                  {/each}
                </div>
                <div class="plug-footer">
                  <input
                    type="text"
                    bind:value={pluginUrl}
                    placeholder="Install plugin from GitHub or widget.json URL..."
                    onkeydown={(e) => e.key === 'Enter' && handleInstallPlugin()}
                  />
                  <button
                    type="button"
                    class="st-btn primary sm"
                    disabled={pluginBusy || !pluginUrl.trim()}
                    onclick={handleInstallPlugin}
                  >
                    {pluginBusy ? '...' : 'Install'}
                  </button>
                </div>
                {#if pluginErr || pluginMsg}
                  <div class="plug-msg" class:err={Boolean(pluginErr)}>{pluginErr || pluginMsg}</div>
                {/if}
              </div>
            {/if}
          </div>
          {:else if !isCustomSlide}
            <span class="tb-view-tag" title="Full-screen live view. Click Layout to switch to a custom widget grid.">
              {#if activeSlide.kind && activeSlide.kind !== 'custom'}
                {@render builtinGlyph(activeSlide.kind, 14)}
              {/if}
              <span>Full-Screen View</span>
            </span>
          {/if}

          <div class="tb-pop-wrap">
            <button
              type="button"
              class="tb-tool"
              class:active={openMenu === 'layout'}
              onclick={() => (openMenu = openMenu === 'layout' ? '' : 'layout')}
            >
              <svg class="tb-svg-ico" viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                <rect x="2" y="2.5" width="5" height="4.8" rx="1" />
                <rect x="9" y="2.5" width="5" height="4.8" rx="1" />
                <rect x="2" y="9" width="5" height="4.5" rx="1" />
                <rect x="9" y="9" width="5" height="4.5" rx="1" />
              </svg>
              <span>Layout</span>
              <span class="tb-caret">▾</span>
            </button>

            {#if openMenu === 'layout'}
              <div class="kn-popover layout-popover" role="menu" aria-label="Change slide layout">
                <div class="pop-hdr">
                  <strong>Change Slide Layout</strong>
                  <span>Replaces #{slideIdx + 1} {activeSlide.name || 'Slide'}</span>
                </div>
                <div class="pop-scroll">
                  <div class="pop-sec-lbl">12×8 Widget Grid Layouts</div>
                  <div class="layout-picker-grid">
                    {#each Object.entries(PRESETS) as [key, p] (key)}
                      <button type="button" class="lp-card" role="menuitem" onclick={() => applyLayoutToCurrentSlide(key)}>
                        <div class="lp-thumb" aria-hidden="true">
                          {#each p.previewBoxes as bx}
                            <i style={`grid-column:${bx.x + 1} / span ${bx.w}; grid-row:${bx.y + 1} / span ${bx.h}`}></i>
                          {/each}
                        </div>
                        <span class="lp-name">{p.label}</span>
                        <span class="lp-desc">{p.desc}</span>
                      </button>
                    {/each}
                  </div>

                  {#if frame.device_type !== 'eink'}
                    <div class="pop-sec-lbl">Full-Screen Interactive Views</div>
                    <div class="layout-picker-grid">
                      {#each (['shadowbox', 'journal', 'species'] as const) as kind (kind)}
                        {@const meta = BUILTIN_VIEW_META[kind]}
                        <button
                          type="button"
                          class="lp-card"
                          class:current={activeSlide.kind === kind}
                          role="menuitem"
                          onclick={() => convertCurrentSlideToBuiltin(kind)}
                        >
                          <div class="lp-thumb builtin" aria-hidden="true">
                            {@render builtinGlyph(kind, 22)}
                          </div>
                          <span class="lp-name">{meta.title}</span>
                          <span class="lp-desc">{meta.desc}</span>
                        </button>
                      {/each}
                    </div>
                  {/if}
                </div>
              </div>
            {/if}
          </div>
        {:else}
          <div class="preview-pill-bar">
            <button
              type="button"
              class="st-btn sm"
              disabled={slides.length <= 1}
              onclick={() => selectSlide((slideIdx - 1 + slides.length) % slides.length)}
            >
              ‹
            </button>
            <span class="pv-title">#{slideIdx + 1} {activeSlide.name || `Slide ${slideIdx + 1}`} ({slideIdx + 1}/{slides.length})</span>
            <button
              type="button"
              class="st-btn sm"
              disabled={slides.length <= 1}
              onclick={() => selectSlide((slideIdx + 1) % slides.length)}
            >
              ›
            </button>
          </div>
        {/if}
      </div>

      <div class="st-right">
        {#if mode === 'edit'}
          <button
            type="button"
            class="st-btn sm drawer-toggle"
            onclick={() => {
              inspectorDrawerOpen = !inspectorDrawerOpen;
              if (inspectorDrawerOpen) mobileDrawerOpen = false;
            }}
          >
            {inspectorDrawerOpen ? 'Close Format' : 'Format'}
          </button>
        {/if}
        <div class="undo-grp">
          <button type="button" class="st-btn sm icon-btn" aria-label="Undo" title={`Undo (${modUndoLabel})`} disabled={undoStack.length === 0} onclick={undo}>
            <svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="M6 4 2.5 7.5 6 11" />
              <path d="M3 7.5h6.5a3.75 3.75 0 0 1 0 7.5H8" />
            </svg>
          </button>
          <button type="button" class="st-btn sm icon-btn" aria-label="Redo" title="Redo (Shift+Ctrl+Z)" disabled={redoStack.length === 0} onclick={redo}>
            <svg viewBox="0 0 16 16" width="13" height="13" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="m10 4 3.5 3.5L10 11" />
              <path d="M13 7.5H6.5a3.75 3.75 0 0 0 0 7.5H8" />
            </svg>
          </button>
        </div>

        <button
          type="button"
          class="st-btn"
          class:active-toggle={mode === 'preview'}
          onclick={() => (mode = mode === 'preview' ? 'edit' : 'preview')}
        >
          {mode === 'preview' ? '■ Edit' : '▶ Preview'}
        </button>

        {#if frame.device_type === 'eink'}
          <button
            type="button"
            class="st-btn"
            class:active-toggle={mode === 'eink'}
            onclick={() => (mode = mode === 'eink' ? 'edit' : 'eink')}
          >
            {mode === 'eink' ? '■ Edit' : 'E-Ink'}
          </button>
        {/if}

        <button type="button" class="st-btn primary" disabled={saving} onclick={saveAndClose}>
          {saving ? 'Saving...' : 'Save & Done'}
        </button>
      </div>
    </header>

    {#if saveErr}
      <div class="st-err-banner" role="alert">{saveErr}</div>
    {/if}

    <div class="st-body" class:preview-wide={previewMode}>
      {#if !previewMode && (mobileDrawerOpen || inspectorDrawerOpen)}
        <button
          type="button"
          class="drawer-backdrop"
          aria-label="Close drawer"
          onclick={() => {
            mobileDrawerOpen = false;
            inspectorDrawerOpen = false;
            openMenu = '';
          }}
        ></button>
      {/if}
      <!-- LEFT RAIL: ALWAYS-VISIBLE FRAME STUDIO SLIDE NAVIGATOR -->
      {#if !previewMode}
        <aside
          class="st-rail"
          class:drawer-open={mobileDrawerOpen}
          class:menu-elevated={openMenu === 'add_slide' || openMenu === 'starter_reels'}
        >
          <div class="rail-hdr">
            <div class="rail-hdr-top">
              <span class="rail-title">Slides <span class="rail-cnt">{slides.length}</span></span>
              <div class="tb-pop-wrap">
                <button
                  type="button"
                  class="st-btn primary sm"
                  onclick={() => (openMenu = openMenu === 'add_slide' ? '' : 'add_slide')}
                >
                  + Add Slide ▾
                </button>
                {#if openMenu === 'add_slide'}
                  <div class="kn-popover add-slide-pop" role="menu" aria-label="Add new slide">
                    <div class="pop-hdr">
                      <strong>Add Slide</strong>
                      <span>Inserts after #{slideIdx + 1}</span>
                    </div>
                    <div class="pop-scroll">
                      <div class="pop-sec-lbl">Grid Layouts</div>
                      <div class="layout-picker-grid compact">
                        {#each Object.entries(PRESETS) as [key, p] (key)}
                          <button type="button" class="lp-card" role="menuitem" onclick={() => addSlideFromPreset(key)}>
                            <div class="lp-thumb" aria-hidden="true">
                              {#each p.previewBoxes as bx}
                                <i style={`grid-column:${bx.x + 1} / span ${bx.w}; grid-row:${bx.y + 1} / span ${bx.h}`}></i>
                              {/each}
                            </div>
                            <span class="lp-name">{p.label}</span>
                          </button>
                        {/each}
                      </div>
                      {#if frame.device_type !== 'eink'}
                        <div class="pop-sec-lbl">Full-Screen Views</div>
                        <div class="layout-picker-grid compact">
                          {#each (['shadowbox', 'journal', 'species'] as const) as kind (kind)}
                            {@const meta = BUILTIN_VIEW_META[kind]}
                            <button type="button" class="lp-card" role="menuitem" onclick={() => addBuiltinSlide(kind)}>
                              <div class="lp-thumb builtin" aria-hidden="true">{@render builtinGlyph(kind, 20)}</div>
                              <span class="lp-name">{meta.title}</span>
                            </button>
                          {/each}
                        </div>
                      {/if}
                      <div class="pop-foot-act">
                        <button type="button" class="st-btn sm" style="width:100%" onclick={() => duplicateSlideAt(slideIdx)}>
                          Duplicate Current Slide
                        </button>
                      </div>
                    </div>
                  </div>
                {/if}
              </div>
            </div>

            {#if slides.length > 1 && frame.device_type !== 'eink'}
              <div class="rail-order-row">
                <span>Playback</span>
                <div class="seg sm-seg">
                  <button type="button" class:active={reelOrder === 'sequence'} onclick={() => setReelOrder('sequence')}>In Order</button>
                  <button type="button" class:active={reelOrder === 'random'} onclick={() => setReelOrder('random')}>Random</button>
                </div>
              </div>
            {/if}
          </div>

          <div class="rail-slides" role="list">
            {#each slides as sl, i (`${sl.id}-${i}`)}
              {@const holdLabel = formatHoldSec(sl.duration_sec && sl.duration_sec > 0 ? sl.duration_sec : (frame.rotate_sec || 30))}
              <div
                class="kn-slide-row"
                class:active={i === slideIdx}
                class:skipped={Boolean(sl.disabled)}
                class:dragging={slideDragIdx === i}
                class:drop-target={slideDropIdx === i && slideDragIdx !== null && slideDragIdx !== i}
                role="listitem"
                draggable="true"
                ondragstart={(e) => {
                  slideDragIdx = i;
                  e.dataTransfer?.setData('text/slide', String(i));
                  if (e.dataTransfer) e.dataTransfer.effectAllowed = 'move';
                }}
                ondragover={(e) => {
                  if (slideDragIdx === null) return;
                  e.preventDefault();
                  slideDropIdx = i;
                }}
                ondragleave={() => {
                  if (slideDropIdx === i) slideDropIdx = null;
                }}
                ondrop={(e) => {
                  if (slideDragIdx === null) return;
                  e.preventDefault();
                  reorderSlides(slideDragIdx, i);
                  slideDragIdx = null;
                  slideDropIdx = null;
                }}
                ondragend={() => {
                  slideDragIdx = null;
                  slideDropIdx = null;
                }}
              >
                <span class="kn-num">{i + 1}</span>
                <div class="kn-thumb-col">
                  <button
                    type="button"
                    class="kn-thumb-btn"
                    onclick={() => selectSlide(i)}
                  >
                    <div class="kn-mini-stage" aria-hidden="true">
                      {#if sl.kind && sl.kind !== 'custom'}
                        <div class="kn-mini-view">
                          <span class="kn-mini-ico">{@render builtinGlyph(sl.kind, 20)}</span>
                          <span class="kn-mini-kind">{BUILTIN_VIEW_META[sl.kind].title}</span>
                        </div>
                      {:else if sl.tiles.length === 0}
                        <div class="kn-mini-empty">Blank Grid</div>
                      {:else}
                        <div class="kn-mini-grid">
                          {#each sl.tiles as mt (mt.id)}
                            <i
                              class:hero={mt.type === 'bird_hero'}
                              style={`grid-column:${mt.x + 1} / span ${mt.w}; grid-row:${mt.y + 1} / span ${mt.h}`}
                            ></i>
                          {/each}
                        </div>
                      {/if}
                      {#if sl.disabled}
                        <span class="kn-skip-pill">Skipped</span>
                      {:else if (sl.repeat_every ?? 0) > 0 && activePoolCount >= 3 && !(frame.device_type === 'eink' && sl.kind && sl.kind !== 'custom')}
                        <span class="kn-spot-pill">{formatRepeatBadge(sl.repeat_every ?? 0)}</span>
                      {/if}
                    </div>
                    <div class="kn-meta-row">
                      <span class="kn-sname">{sl.name || `Slide ${i + 1}`}</span>
                      <span class="kn-ssub">
                        {#if frame.device_type !== 'eink'}{holdLabel}{/if}
                        {#if sl.media_style}{frame.device_type !== 'eink' ? ' · ' : ''}{shortArtLabel(sl.media_style)}{/if}
                      </span>
                    </div>
                  </button>

                  <div class="kn-quick-acts">
                    <button
                      type="button"
                      class="qa-btn"
                      class:is-off={Boolean(sl.disabled)}
                      title={sl.disabled ? 'Include slide in reel' : 'Skip slide in reel'}
                      onclick={(e) => {
                        e.stopPropagation();
                        toggleSlideEnabled(i);
                      }}
                    >
                      {sl.disabled ? 'Show' : 'Skip'}
                    </button>
                    <button
                      type="button"
                      class="qa-btn icon-qa"
                      aria-label="Duplicate slide"
                      title="Duplicate slide"
                      onclick={(e) => {
                        e.stopPropagation();
                        duplicateSlideAt(i);
                      }}
                    >
                      <svg viewBox="0 0 16 16" width="11" height="11" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
                        <rect x="5.5" y="5.5" width="8" height="8" rx="1.5" />
                        <path d="M10.5 3H3.8A1.3 1.3 0 0 0 2.5 4.3V11" />
                      </svg>
                    </button>
                    {#if slides.length > 1}
                      <button
                        type="button"
                        class="qa-btn danger"
                        title="Delete slide"
                        onclick={(e) => {
                          e.stopPropagation();
                          deleteSlide(i);
                        }}
                      >
                        ✕
                      </button>
                    {/if}
                  </div>
                </div>
              </div>
              {#each reelReturnsByRawIdx.get(i) ?? [] as ret, ri (`${i}-ret-${ret.slide.id}-${ri}`)}
                <button
                  type="button"
                  class="kn-return-connector"
                  title={`Returns to #${ret.rawIdx + 1} ${ret.slide.name || `Slide ${ret.rawIdx + 1}`}${ret.hasAutoBird ? ' with the next unseen bird' : ''}`}
                  onclick={() => selectSlide(ret.rawIdx)}
                >
                  <span class="krc-arrow" aria-hidden="true">
                    <svg viewBox="0 0 14 14" width="11" height="11" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" style="vertical-align:-1px">
                      <path d="M3 2.5v6h8" />
                      <path d="m8.5 6 2.5 2.5L8.5 11" />
                    </svg>
                  </span>
                  <span class="krc-text">#{ret.rawIdx + 1} {ret.slide.name || `Slide ${ret.rawIdx + 1}`}</span>
                  {#if ret.hasAutoBird}
                    <span class="krc-tag">next bird</span>
                  {/if}
                </button>
              {/each}
            {/each}
          </div>

          <div class="rail-footer">
            <div class="tb-pop-wrap" style="width:100%">
              <button
                type="button"
                class="st-btn sm rail-pack-btn"
                onclick={() => (openMenu = openMenu === 'starter_reels' ? '' : 'starter_reels')}
              >
                <span>Starter Reels…</span>
                <span>▴</span>
              </button>
              {#if openMenu === 'starter_reels'}
                <div class="kn-popover starter-pop" role="menu" aria-label="Load starter reel">
                  <div class="pop-hdr">
                    <strong>Load Starter Reel</strong>
                    <span>Replaces slides ({modUndoLabel} to undo)</span>
                  </div>
                  <div class="starter-list">
                    {#each REEL_PACKS.filter((p) => frame.device_type !== 'eink' || p.einkOk) as rp (rp.id)}
                      <button type="button" class="starter-item" role="menuitem" onclick={() => applyReelPack(rp.id)}>
                        <strong>{rp.label}</strong>
                        <span>{rp.desc}</span>
                      </button>
                    {/each}
                  </div>
                </div>
              {/if}
            </div>
          </div>
        </aside>
      {/if}

      <!-- CENTER STAGE: LIVE WYSIWYG DISPLAY CANVAS -->
      <section
        class="st-stage"
        role="presentation"
        onclick={(e) => {
          if (e.target === e.currentTarget && selectedId) {
            selectedId = '';
            inspectorTab = 'slide';
          }
        }}
      >
        <div class="canvas-wrap" style={`--bezel-ratio:${bezelRatioNum}`}>
          {#if toastMsg}
            <div class="st-toast" role="status">{toastMsg}</div>
          {/if}

          {#if mode === 'eink'}
            <div class="bezel eink-render-box" style={`aspect-ratio:${bezelAspect}`}>
              {#if einkErr}
                <div class="eink-status err">{einkErr}</div>
              {:else if einkBlobUrl}
                <img class="eink-img" src={einkBlobUrl} alt="Server-rendered E-Ink preview" draggable={false} />
                {#if einkLoading}
                  <span class="eink-updating-pill">Updating…</span>
                {/if}
              {:else if einkLoading}
                <div class="eink-status">Rendering E-Ink bitmap...</div>
              {/if}
            </div>
          {:else if !isCustomSlide && activeSlide.kind && activeSlide.kind !== 'custom'}
            <div
              class="bezel builtin-live-bezel"
              data-frame-theme={frame.theme || 'dark'}
              style={`aspect-ratio:${bezelAspect}`}
              role="presentation"
              onclick={() => {
                if (!previewMode) {
                  selectedId = '';
                  inspectorTab = 'slide';
                }
              }}
            >
              <div class="builtin-stage-wrap" bind:clientWidth={builtinStageW} bind:clientHeight={builtinStageH}>
                <div
                  class="builtin-virtual"
                  class:interactive={previewMode}
                  style:transform={`scale(${builtinScale})`}
                >
                  {#if activeSlide.kind === 'shadowbox'}
                    <ShadowboxView
                      state={data}
                      styleOverride={(activeSlide.media_style || undefined) as MediaStyle | undefined}
                      frameTheme={frame.theme || 'dark'}
                      onOpenModal={noop}
                    />
                  {:else if activeSlide.kind === 'journal'}
                    <JournalView
                      state={data}
                      styleOverride={(activeSlide.media_style || undefined) as MediaStyle | undefined}
                      playingUrl=""
                      isPlaying={false}
                      audioProgress={0}
                      onPlay={noop}
                      onOpenModal={noop}
                    />
                  {:else if activeSlide.kind === 'species'}
                    <SpeciesView
                      state={data}
                      styleOverride={(activeSlide.media_style || undefined) as MediaStyle | undefined}
                      range={builtinRange}
                      onRangeChange={(r) => (builtinRange = r)}
                      onOpenModal={noop}
                    />
                  {/if}
                </div>
              </div>
            </div>
          {:else}
            <div
              class="bezel"
              bind:clientWidth={bezelClientW}
              data-frame-theme={frame.theme || 'dark'}
              class:mono={frame.device_type === 'eink' && frame.eink_dither === '1bit'}
              class:preview-mode={previewMode}
              style={`aspect-ratio:${bezelAspect}; --inv-canvas-scale:${1 / customCanvasScale}`}
            >
              <div
                class="bezel-scale-frame"
                style={customCanvasScale < 1
                  ? `width:${100 / customCanvasScale}%;height:${100 / customCanvasScale}%;transform:scale(${customCanvasScale});`
                  : ''}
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
                  onpointerdown={(e) => {
                    if (e.target === e.currentTarget || (e.target as HTMLElement).closest('.guides')) {
                      selectedId = '';
                      inspectorTab = 'slide';
                      openMenu = '';
                    }
                  }}
                  ondragover={(e) => {
                    e.preventDefault();
                    if (paletteDragManifest) {
                      paletteHoverCell = pointToCell(e.clientX, e.clientY);
                    }
                  }}
                  ondragleave={(e) => {
                    if (e.currentTarget === e.target) paletteHoverCell = null;
                  }}
                  ondrop={(e) => {
                    e.preventDefault();
                    const type = e.dataTransfer?.getData('text/widget');
                    const m = (type ? manifestFor(type) : undefined) ?? paletteDragManifest ?? undefined;
                    paletteDragManifest = null;
                    paletteHoverCell = null;
                    if (m) addTile(m, pointToCell(e.clientX, e.clientY));
                  }}
                >
                  {#if showGridChrome}
                    <div class="guides" aria-hidden="true">
                      {#each Array(COLS * ROWS) as _}<i></i>{/each}
                    </div>
                  {/if}

                  {#if showGridChrome && dragGhostRect}
                    <div
                      class="drag-ghost"
                      aria-hidden="true"
                      style={`grid-column:${dragGhostRect.x + 1} / span ${dragGhostRect.w}; grid-row:${dragGhostRect.y + 1} / span ${dragGhostRect.h}`}
                    ></div>
                  {/if}

                  {#if !previewMode && sortedTiles.length === 0}
                    <div class="empty-canvas-cta">
                      <strong>Blank 12×8 Canvas</strong>
                      <span>Pick a <b>Layout</b> above, or switch to <b>Customize Grid</b> to drop widgets</span>
                    </div>
                  {/if}

                  {#each sortedTiles as t (t.id)}
                    {@const surf = tileSurface(t)}
                    {@const isSelected = showGridChrome && t.id === selectedId}
                    <div
                      class="w-tile"
                      class:grid-editable={showGridChrome}
                      class:frameless={surf === 'frameless'}
                      class:glass={surf === 'glass'}
                      class:selected={isSelected}
                      style={`grid-column:${t.x + 1} / span ${t.w}; grid-row:${t.y + 1} / span ${t.h}; z-index:${t.z ?? 1}`}
                      role="button"
                      tabindex={showGridChrome ? 0 : -1}
                      onpointerdown={(e) => { if (showGridChrome) startPointerDrag(e, 'move', t); }}
                      onkeydown={(e) => { if (showGridChrome && e.key === 'Enter') selectTile(t.id); }}
                    >
                      {#if showGridChrome}
                        {@const badge = tileSlotBadge(t)}
                        {#if badge}
                          <span class="slot-pill">{badge}</span>
                        {/if}
                        {#if isSelected}
                          <button type="button" class="tx" onclick={() => removeTile(t.id)} aria-label="Remove widget">✕</button>
                        {/if}
                      {/if}

                      {#if t.type === 'bird_hero'}
                        {@const bird = pickBird(t)}
                        {#if bird}
                          {@const birdSrc = photoUrlForStyle(bird.photo_url, activeStyle, frame.media_priority)}
                          {@const isFullBleedPhoto = activeStyle === 'photo' && t.w >= 10 && t.h >= 7}
                          {@const isColumnHero = t.w <= 4}
                          {@const underFloat = Boolean(activeSlide.overlay.enabled && activeSlide.overlay.floating && t.y === 0)}
                          <div
                            class="w-hero"
                            class:full-bleed-photo={isFullBleedPhoto}
                            class:col-hero={isColumnHero}
                            class:under-float={underFloat && !isFullBleedPhoto}
                            class:is-photo={activeStyle === 'photo'}
                            class:is-classic={activeStyle === 'classic'}
                          >
                            <div class="w-art">
                              {#if activeStyle === 'paperbirb'}
                                <PaperBird src={birdSrc} alt={bird.common_name} speciesName={bird.common_name} propsMode={frame.props_mode} weather={data.weather} localHour={data.local_hour} />
                              {:else}
                                <img src={birdSrc} alt={bird.common_name} draggable={false} />
                              {/if}
                            </div>
                            {#if cfgBool(t, 'show_name', true) || cfgBool(t, 'show_sci', true) || cfgBool(t, 'show_badge', true)}
                              <div class="w-hero-cap">
                                {#if cfgBool(t, 'show_name', true)}<div class="w-hname">{bird.common_name}</div>{/if}
                                {#if cfgBool(t, 'show_sci', true) || cfgBool(t, 'show_badge', true)}
                                  <div class="w-sub">
                                    {[cfgBool(t, 'show_sci', true) ? bird.scientific_name : '', cfgBool(t, 'show_badge', true) ? `${bird.max_confidence}% · ${bird.last_time || ''}`.replace(/ · $/, '') : ''].filter(Boolean).join(' · ')}
                                  </div>
                                {/if}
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
                              {#if cfgBool(t, 'show_time', false) && b.last_time}
                                <div class="ws-t">{b.last_time}</div>
                              {/if}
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
                        {@const fgBird = leadHeroBird}
                        {#if t.show_header}<div class="wk">Field Guide</div>{/if}
                        <div class="w-traits">
                          {#if fgBird}
                            <div class="w-fg-name">{fgBird.common_name}</div>
                          {/if}
                          {#if cfgBool(t, 'show_traits', true)}
                            <div><b>Habitat:</b> {topFacts?.habitat || 'Woodlands & yards'}</div>
                            <div><b>Diet:</b> {topFacts?.diet || 'Seeds, berries & insects'}</div>
                          {/if}
                          {#if cfgBool(t, 'show_note', true)}
                            <div class="w-fg-note">{topFacts?.note || 'Backyard field guide note.'}</div>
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
                          {#each data.hourly ?? [2, 5, 8, 4, 3, 6, 2, 1, 4, 7, 3, 1] as v}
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

                      {#if isSelected}
                        {#each RESIZE_DIRS as dir (dir)}
                          <div
                            class={`kh kh-${dir}`}
                            role="presentation"
                            onpointerdown={(e) => startPointerDrag(e, 'resize', t, dir)}
                          ></div>
                        {/each}
                      {/if}
                    </div>
                  {/each}
                </div>
              </div>
              </div>
            </div>
          {/if}
        </div>
      </section>

      <!-- RIGHT RAIL: CONTEXT-AWARE FRAME STUDIO FORMAT INSPECTOR (SLIDE vs WIDGET) -->
      {#if !previewMode}
        <aside class="st-inspector" class:drawer-open={inspectorDrawerOpen}>
          {#if isCustomSlide && gridEditMode}
            <div class="insp-tabs">
              <div class="seg full-seg">
                <button
                  type="button"
                  class:active={inspectorTab === 'slide'}
                  onclick={() => (inspectorTab = 'slide')}
                >
                  Slide
                </button>
                <button
                  type="button"
                  class:active={inspectorTab === 'widget'}
                  onclick={() => (inspectorTab = 'widget')}
                >
                  Widget{#if selectedTile} · 1{/if}
                </button>
              </div>
            </div>
          {:else}
            <div class="insp-tabs single-hdr">
              <span>Slide Format</span>
            </div>
          {/if}

          <div class="insp-scroll">
            {#if !isCustomSlide || !gridEditMode || inspectorTab === 'slide'}
              <div class="insp-section">
                <div class="insp-sec-title">Slide #{slideIdx + 1}</div>
                <label class="fld">
                  <span>Title</span>
                  <input
                    type="text"
                    value={activeSlide.name || ''}
                    placeholder={`Slide ${slideIdx + 1}`}
                    onfocus={() => {
                      titleUndoSnap = snapshotSlides();
                    }}
                    oninput={(e) => mutateActiveSlide((sl) => { sl.name = (e.currentTarget as HTMLInputElement).value; }, false)}
                    onblur={() => {
                      if (titleUndoSnap && titleUndoSnap !== snapshotSlides()) {
                        pushUndo(titleUndoSnap);
                      }
                      titleUndoSnap = null;
                    }}
                  />
                </label>

                <div class="insp-row">
                  <span>Include in Reel</span>
                  <button
                    type="button"
                    role="switch"
                    aria-checked={!activeSlide.disabled}
                    aria-label="Include slide in reel"
                    class="kn-switch"
                    class:on={!activeSlide.disabled}
                    onclick={() => toggleSlideEnabled(slideIdx)}
                  >
                    <i></i>
                  </button>
                </div>

                {#if frame.device_type === 'eink'}
                  <div class="insp-note">Smart wake: advances on new bird arrivals (HTTP 304 when quiet) to save battery.</div>
                {:else}
                  <label class="fld">
                    <span>Hold Duration</span>
                    <select
                      value={String(activeSlide.duration_sec || 0)}
                      onchange={(e) => mutateActiveSlide((sl) => { sl.duration_sec = Number((e.currentTarget as HTMLSelectElement).value) || 0; })}
                    >
                      <option value="0">Follow Frame ({formatHoldSec(frame.rotate_sec || 30)})</option>
                      <option value="15">15 seconds</option>
                      <option value="30">30 seconds</option>
                      <option value="60">1 minute</option>
                      <option value="300">5 minutes</option>
                      <option value="900">15 minutes</option>
                    </select>
                  </label>
                {/if}

                <label class="fld">
                  <span>Bird Artwork</span>
                  <select
                    aria-label="Slide artwork style"
                    value={activeSlide.media_style || ''}
                    onchange={(e) => mutateActiveSlide((sl) => { sl.media_style = (e.currentTarget as HTMLSelectElement).value as MediaStyle | ''; })}
                  >
                    <option value="">Follow Frame</option>
                    <option value="paperbirb">PaperBIRB (Cut-Paper)</option>
                    <option value="illustrated">Inky Plates</option>
                    {#if frame.device_type !== 'eink'}
                      <option value="classic">Classic Cuts (1800s)</option>
                    {/if}
                    <option value="photo">HD Photos</option>
                    {#each data.custom_packs ?? [] as cp (cp.id)}
                      <option value={cp.style_key}>{cp.name} ({cp.species_count})</option>
                    {/each}
                  </select>
                </label>

                {#if gridEditMode && !(frame.device_type === 'eink' && !isCustomSlide)}
                  <label class="fld">
                    <span>Frequency</span>
                    <select
                      aria-label="Slide repeat frequency"
                      value={String(activeSlide.repeat_every || 0)}
                      onchange={(e) =>
                        mutateActiveSlide((sl) => {
                          const v = Number((e.currentTarget as HTMLSelectElement).value) || 0;
                          sl.repeat_every = v > 0 ? v : undefined;
                        })}
                    >
                      <option value="0">Once per loop</option>
                      <option value="1">After every slide</option>
                      <option value="2">Every 2 slides</option>
                      <option value="3">Every 3 slides</option>
                    </select>
                  </label>

                  {#if (activeSlide.repeat_every ?? 0) > 0}
                    <div class="insp-note">
                      {#if activeSlide.disabled}
                        Turn on Include in Reel for this slide to repeat.
                      {:else if activePoolCount < 3}
                        Add at least 3 active slides for mid-loop repeats to take effect.
                      {:else if slideHasAutoBirdHero(activeSlide)}
                        Returns between other slides with a fresh bird from today's visitors each time.
                      {:else}
                        Returns between other slides during each pass through the reel.
                      {/if}
                    </div>
                  {/if}
                {/if}
              </div>

              {#if isCustomSlide}
                <div class="insp-section">
                  <div class="insp-sec-title">Canvas &amp; Status Bar</div>
                  <div class="insp-row">
                    <span>Framed Mat</span>
                    <button
                      type="button"
                      role="switch"
                      aria-checked={activeSlide.framed_mat}
                      aria-label="Framed mat border"
                      class="kn-switch"
                      class:on={activeSlide.framed_mat}
                      onclick={() => mutateActiveSlide((sl) => { sl.framed_mat = !sl.framed_mat; })}
                    >
                      <i></i>
                    </button>
                  </div>

                  <div class="insp-row">
                    <span>Top Status Bar</span>
                    <button
                      type="button"
                      role="switch"
                      aria-checked={activeSlide.overlay.enabled}
                      aria-label="Top status bar"
                      class="kn-switch"
                      class:on={activeSlide.overlay.enabled}
                      onclick={() => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, enabled: !sl.overlay.enabled }; })}
                    >
                      <i></i>
                    </button>
                  </div>

                  {#if activeSlide.overlay.enabled}
                    {#if frame.device_type !== 'eink'}
                      <div class="fld">
                        <span>Bar Style</span>
                        <div class="seg full-seg">
                          <button
                            type="button"
                            class:active={!activeSlide.overlay.floating}
                            onclick={() => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, floating: false }; })}
                          >
                            Docked
                          </button>
                          <button
                            type="button"
                            class:active={Boolean(activeSlide.overlay.floating)}
                            onclick={() => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, floating: true }; })}
                          >
                            Floating
                          </button>
                        </div>
                      </div>
                    {/if}

                    <div class="pill-toggles">
                      <button
                        type="button"
                        class="pill-tog"
                        class:on={activeSlide.overlay.show_title}
                        onclick={() => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, show_title: !sl.overlay.show_title }; })}
                      >
                        {activeSlide.overlay.show_title ? '✓ ' : ''}Title
                      </button>
                      <button
                        type="button"
                        class="pill-tog"
                        class:on={activeSlide.overlay.show_time}
                        onclick={() => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, show_time: !sl.overlay.show_time }; })}
                      >
                        {activeSlide.overlay.show_time ? '✓ ' : ''}Time
                      </button>
                      <button
                        type="button"
                        class="pill-tog"
                        class:on={activeSlide.overlay.show_weather}
                        onclick={() => mutateActiveSlide((sl) => { sl.overlay = { ...sl.overlay, show_weather: !sl.overlay.show_weather }; })}
                      >
                        {activeSlide.overlay.show_weather ? '✓ ' : ''}Weather
                      </button>
                    </div>
                  {/if}
                </div>

                {#if layersTopDown.length > 0}
                  <div class="insp-section">
                    <div class="insp-sec-hdr">
                      <span class="insp-sec-title">Widgets on Slide ({layersTopDown.length})</span>
                      <button
                        type="button"
                        class="link-danger"
                        onclick={() => mutateActiveSlide((sl) => { sl.tiles = []; selectedId = ''; })}
                      >
                        Clear
                      </button>
                    </div>
                    <div class="layer-list">
                      {#each layersTopDown as lt, li (lt.id)}
                        <div
                          class="layer-row"
                          class:active={lt.id === selectedId}
                          role="button"
                          tabindex="0"
                          onclick={() => selectTile(lt.id)}
                          onkeydown={(e) => e.key === 'Enter' && selectTile(lt.id)}
                        >
                          <span class="layer-name">
                            {manifestFor(lt.type)?.name || lt.type}{#if tileSlotBadge(lt)} <span class="layer-slot">({tileSlotBadge(lt)})</span>{/if}
                          </span>
                          <span class="layer-acts">
                            <button type="button" title="Bring forward" disabled={li === 0} onclick={(e) => { e.stopPropagation(); nudgeLayer(lt.id, 1); }}>↑</button>
                            <button type="button" title="Send backward" disabled={li === layersTopDown.length - 1} onclick={(e) => { e.stopPropagation(); nudgeLayer(lt.id, -1); }}>↓</button>
                          </span>
                        </div>
                      {/each}
                    </div>
                  </div>
                {/if}
              {:else if activeSlide.kind && activeSlide.kind !== 'custom'}
                {@const meta = BUILTIN_VIEW_META[activeSlide.kind]}
                <div class="insp-section">
                  <div class="insp-sec-title">Live View</div>
                  <div class="builtin-insp-card">
                    <div class="bic-top">
                      <span class="bic-ico">{@render builtinGlyph(activeSlide.kind, 20)}</span>
                      <strong>{meta.title}</strong>
                    </div>
                    <p>{meta.desc}</p>
                    <button
                      type="button"
                      class="st-btn sm"
                      style="width:100%"
                      onclick={() => (openMenu = 'layout')}
                    >
                      Switch to Custom Grid Layout…
                    </button>
                  </div>
                </div>
              {/if}
            {:else if selectedTile}
              <div class="insp-section">
                <div class="insp-sec-hdr">
                  <span class="insp-sec-title">{selectedManifest?.name || selectedTile.type}</span>
                  <span class="geom-badge">{selectedTile.w}×{selectedTile.h} at ({selectedTile.x + 1},{selectedTile.y + 1})</span>
                </div>

                <div class="fld">
                  <span>Surface</span>
                  <div class="seg full-seg">
                    <button type="button" class:active={tileSurface(selectedTile) === 'card'} onclick={() => setTileSurface('card')}>Card</button>
                    {#if frame.device_type !== 'eink'}
                      <button type="button" class:active={tileSurface(selectedTile) === 'glass'} onclick={() => setTileSurface('glass')}>Glass</button>
                    {/if}
                    <button type="button" class:active={tileSurface(selectedTile) === 'frameless'} onclick={() => setTileSurface('frameless')}>Clear</button>
                  </div>
                </div>

                {#if selectedManifest?.has_header}
                  <div class="insp-row">
                    <span>Widget Header</span>
                    <button
                      type="button"
                      role="switch"
                      aria-checked={Boolean(selectedTile.show_header)}
                      aria-label="Show widget header"
                      class="kn-switch"
                      class:on={Boolean(selectedTile.show_header)}
                      onclick={() => updateSelected((t) => { t.show_header = !t.show_header; })}
                    >
                      <i></i>
                    </button>
                  </div>
                {/if}

                {#if selectedTile.type === 'bird_hero' || selectedTile.type === 'bird_strip'}
                  <div class="insp-row">
                    <span>Artwork ({shortArtLabel(activeSlide.media_style || activeStyle)})</span>
                    <button
                      type="button"
                      class="link-accent"
                      onclick={() => (inspectorTab = 'slide')}
                    >
                      Change on Slide →
                    </button>
                  </div>
                {/if}

                {#each selectedManifest?.config_fields ?? [] as field (field.key)}
                  {@const curVal = selectedTile.config?.[field.key] ?? field.default}
                  {#if field.type === 'bool'}
                    <div class="insp-row">
                      <span>{field.label}</span>
                      <button
                        type="button"
                        role="switch"
                        aria-checked={Boolean(curVal)}
                        aria-label={field.label}
                        class="kn-switch"
                        class:on={Boolean(curVal)}
                        onclick={() => updateSelected((t) => {
                          t.config = { ...(t.config ?? {}), [field.key]: !curVal };
                        })}
                      >
                        <i></i>
                      </button>
                    </div>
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
                  {:else if field.type === 'number'}
                    <label class="fld">
                      <span>{field.label}</span>
                      <input
                        type="number"
                        value={String(curVal ?? '')}
                        onchange={(e) => {
                          const n = Number((e.currentTarget as HTMLInputElement).value);
                          updateSelected((t) => {
                            t.config = { ...(t.config ?? {}), [field.key]: Number.isFinite(n) ? n : field.default };
                          });
                        }}
                      />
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
              </div>

              <div class="insp-section">
                <div class="insp-sec-title">Arrange</div>
                <div class="z-row">
                  <button
                    type="button"
                    class="st-btn sm"
                    onclick={() => updateSelected((t, all) => { t.z = all.reduce((a, x) => Math.max(a, x.z ?? 1), 1) + 1; })}
                  >
                    Bring to Front
                  </button>
                  <button
                    type="button"
                    class="st-btn sm"
                    onclick={() => updateSelected((t, all) => { t.z = Math.max(1, all.reduce((a, x) => Math.min(a, x.z ?? 1), 99) - 1); })}
                  >
                    Send to Back
                  </button>
                </div>
                <div class="z-row">
                  <button type="button" class="st-btn sm" title="Duplicate (Ctrl+D)" onclick={duplicateSelectedTile}>
                    Duplicate
                  </button>
                  <button type="button" class="st-btn danger sm" onclick={() => removeTile(selectedTile.id)}>
                    ✕ Remove
                  </button>
                </div>
                <div class="kbd-hint">Drag any edge or corner to resize · Arrows nudge · Shift+Arrows resize</div>
              </div>
            {:else}
              <div class="empty-insp">
                <strong>No Widget Selected</strong>
                <p>Click any widget on the canvas to edit its style, options, or layer order, or click <b>+ Widget</b> above to add one.</p>
                {#if sortedTiles.length > 0}
                  <div class="layer-list" style="margin-top:8px">
                    {#each layersTopDown as lt (lt.id)}
                      <button type="button" class="layer-pick-btn" onclick={() => selectTile(lt.id)}>
                        <span>{manifestFor(lt.type)?.name || lt.type}</span>
                        <span class="geom-badge">{lt.w}×{lt.h}</span>
                      </button>
                    {/each}
                  </div>
                {/if}
              </div>
            {/if}
          </div>
        </aside>
      {/if}
    </div>
  </div>
{/if}

<style>
  .studio-workspace {
    position: fixed;
    inset: 0;
    z-index: 95;
    width: 100vw;
    height: 100dvh;
    background: var(--bg);
    color: var(--text);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .menu-catcher {
    position: fixed;
    inset: 0;
    z-index: 105;
    background: transparent;
    border: 0;
    padding: 0;
    cursor: default;
  }

  /* TOP FRAME STUDIO TOOLBAR */
  .st-top {
    position: relative;
    z-index: 110;
    display: grid;
    grid-template-columns: 1fr auto 1fr;
    align-items: center;
    gap: 12px;
    padding: 10px 16px;
    border-bottom: 1px solid var(--border);
    background: var(--surface);
    min-height: 54px;
  }

  .st-left,
  .st-mid,
  .st-right {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .st-mid {
    justify-content: center;
  }

  .st-right {
    justify-content: flex-end;
  }

  .st-title-group {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-left: 4px;
  }

  .st-badge {
    font-size: 11px;
    font-weight: 700;
    padding: 3px 9px;
    border-radius: 999px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    color: var(--muted);
  }

  .st-dirty {
    font-size: 11px;
    font-weight: 700;
    padding: 3px 8px;
    border-radius: 999px;
    background: rgba(251, 191, 36, 0.14);
    border: 1px solid rgba(251, 191, 36, 0.35);
    color: #fbbf24;
  }

  .undo-grp {
    display: flex;
    gap: 4px;
  }

  .icon-btn {
    min-width: 32px;
    font-size: 14px;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .tb-svg-ico {
    color: var(--accent);
    flex-shrink: 0;
  }

  .tb-pop-wrap {
    position: relative;
  }

  .tb-tool {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 7px 14px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 12.5px;
    font-weight: 700;
    cursor: pointer;
    transition: border-color 120ms, background 120ms;
  }

  .tb-tool:hover,
  .tb-tool.active {
    border-color: var(--accent);
    background: color-mix(in srgb, var(--accent) 12%, var(--surface-2));
  }

  .tb-ico {
    color: var(--accent);
    font-weight: 800;
  }

  .tb-caret {
    font-size: 10px;
    color: var(--muted);
  }

  .tb-view-tag {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 6px 12px;
    border-radius: 999px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    font-size: 12px;
    font-weight: 600;
    color: var(--muted);
  }

  .preview-pill-bar {
    display: inline-flex;
    align-items: center;
    gap: 10px;
    padding: 4px 8px;
    border-radius: 999px;
    background: var(--surface-2);
    border: 1px solid var(--border);
  }

  .pv-title {
    font-size: 12.5px;
    font-weight: 700;
    padding: 0 6px;
  }

  /* POPOVERS */
  .kn-popover {
    position: absolute;
    top: calc(100% + 8px);
    left: 50%;
    transform: translateX(-50%);
    z-index: 120;
    background: var(--surface);
    border: 1px solid var(--border);
    border-radius: 16px;
    box-shadow: 0 24px 64px rgba(0, 0, 0, 0.55);
    display: flex;
    flex-direction: column;
    overflow: hidden;
  }

  .widget-popover {
    width: min(440px, 92vw);
    max-height: min(560px, 78vh);
  }

  .layout-popover {
    width: min(480px, 92vw);
    max-height: min(580px, 80vh);
  }

  .add-slide-pop {
    left: 0;
    right: auto;
    transform: none;
    width: min(360px, calc(100vw - 24px));
    max-height: min(680px, calc(100dvh - 120px));
  }

  .starter-pop {
    top: auto;
    bottom: calc(100% + 8px);
    left: 0;
    transform: none;
    width: min(320px, 88vw);
  }

  .pop-hdr {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 10px;
    padding: 12px 14px 10px;
    border-bottom: 1px solid var(--border);
  }

  .pop-hdr strong {
    font-size: 13px;
  }

  .pop-hdr span {
    font-size: 11px;
    color: var(--muted);
  }

  .pop-scroll {
    overflow-y: auto;
    padding: 10px 14px 14px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .pop-sec-lbl {
    font-size: 10px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--muted);
    margin-top: 2px;
  }

  .w-grid-menu {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
  }

  .w-menu-card {
    padding: 9px 11px;
    border-radius: 11px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    cursor: grab;
    display: flex;
    flex-direction: column;
    gap: 3px;
    transition: border-color 120ms, transform 120ms;
  }

  .w-menu-card:hover {
    border-color: var(--accent);
    transform: translateY(-1px);
  }

  .wmc-top {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
  }

  .wmc-name {
    font-size: 12.5px;
    font-weight: 700;
  }

  .wmc-size {
    font-size: 10.5px;
    font-weight: 700;
    color: var(--accent);
  }

  .wmc-desc {
    font-size: 11px;
    color: var(--muted);
    line-height: 1.3;
  }

  .plug-footer {
    display: flex;
    gap: 6px;
    padding: 10px 14px;
    border-top: 1px solid var(--border);
    background: var(--surface-2);
  }

  .plug-footer input {
    flex: 1;
    min-width: 0;
    padding: 6px 9px;
    border-radius: 8px;
    border: 1px solid var(--border);
    background: var(--bg);
    color: var(--text);
    font-size: 12px;
  }

  .plug-msg {
    padding: 6px 14px 10px;
    font-size: 11.5px;
    color: var(--accent);
  }

  .plug-msg.err {
    color: #f87171;
  }

  .layout-picker-grid {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px;
  }

  .layout-picker-grid.compact {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .lp-card {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 5px;
    padding: 8px;
    border-radius: 11px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    text-align: left;
    cursor: pointer;
    transition: border-color 120ms, transform 120ms;
  }

  .lp-card:hover,
  .lp-card.current {
    border-color: var(--accent);
    transform: translateY(-1px);
  }

  .lp-thumb {
    width: 100%;
    aspect-ratio: 16 / 10;
    border-radius: 7px;
    background: var(--bg);
    border: 1px solid var(--border);
    padding: 4px;
    box-sizing: border-box;
    display: grid;
    grid-template-columns: repeat(12, 1fr);
    grid-template-rows: repeat(8, 1fr);
    gap: 2px;
  }

  .lp-thumb i {
    display: block;
    border-radius: 2px;
    background: color-mix(in srgb, var(--accent) 45%, transparent);
    border: 1px solid color-mix(in srgb, var(--accent) 60%, transparent);
  }

  .lp-thumb.builtin {
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 22px;
  }

  .lp-name {
    font-size: 12px;
    font-weight: 700;
  }

  .lp-desc {
    font-size: 10.5px;
    color: var(--muted);
    line-height: 1.25;
  }

  .pop-foot-act {
    padding-top: 6px;
    border-top: 1px solid var(--border);
  }

  .starter-list {
    padding: 8px;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .starter-item {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 2px;
    padding: 9px 11px;
    border-radius: 10px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    text-align: left;
    cursor: pointer;
  }

  .starter-item:hover {
    border-color: var(--accent);
  }

  .starter-item strong {
    font-size: 12.5px;
  }

  .starter-item span {
    font-size: 11px;
    color: var(--muted);
  }

  /* 3-PANE FRAME STUDIO WORKSPACE BODY */
  .st-body {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: 232px minmax(0, 1fr) 276px;
  }

  .st-body.preview-wide {
    grid-template-columns: minmax(0, 1fr);
  }

  /* LEFT SLIDE NAVIGATOR RAIL */
  .st-rail {
    display: flex;
    flex-direction: column;
    min-height: 0;
    background: var(--surface);
    border-right: 1px solid var(--border);
  }

  .st-rail.menu-elevated {
    position: relative;
    z-index: 115;
  }

  .rail-hdr {
    padding: 12px 12px 10px;
    border-bottom: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .rail-hdr-top {
    position: relative;
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .rail-hdr-top > .tb-pop-wrap {
    position: static;
  }

  .rail-title {
    font-size: 12px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--muted);
    display: inline-flex;
    align-items: center;
    gap: 6px;
  }

  .rail-cnt {
    padding: 1px 7px;
    border-radius: 999px;
    background: var(--surface-2);
    color: var(--text);
    font-size: 11px;
  }

  .rail-order-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    font-size: 11.5px;
    color: var(--muted);
  }

  .rail-slides {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 10px 10px 14px;
    display: flex;
    flex-direction: column;
    gap: 10px;
  }

  .kn-slide-row {
    display: grid;
    grid-template-columns: 18px minmax(0, 1fr);
    gap: 7px;
    align-items: start;
    padding: 4px;
    border-radius: 12px;
    transition: background 120ms, opacity 120ms;
  }

  .kn-slide-row.skipped {
    opacity: 0.52;
  }

  .kn-slide-row.dragging {
    opacity: 0.4;
  }

  .kn-slide-row.drop-target {
    box-shadow: 0 -2px 0 0 var(--accent);
  }

  .kn-num {
    font-size: 11px;
    font-weight: 700;
    color: var(--muted);
    text-align: right;
    padding-top: 8px;
    user-select: none;
  }

  .kn-slide-row.active .kn-num {
    color: var(--accent);
    font-weight: 800;
  }

  .kn-thumb-col {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
  }

  .kn-thumb-btn {
    border: 0;
    padding: 0;
    background: transparent;
    color: inherit;
    text-align: left;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .kn-mini-stage {
    position: relative;
    width: 100%;
    aspect-ratio: 16 / 10;
    border-radius: 10px;
    background: var(--bg);
    border: 2px solid var(--border);
    overflow: hidden;
    transition: border-color 120ms, box-shadow 120ms;
  }

  .kn-slide-row:hover .kn-mini-stage {
    border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
  }

  .kn-slide-row.active .kn-mini-stage {
    border-color: var(--accent);
    box-shadow: 0 0 0 3px color-mix(in srgb, var(--accent) 22%, transparent);
  }

  .kn-mini-grid {
    width: 100%;
    height: 100%;
    padding: 6px;
    box-sizing: border-box;
    display: grid;
    grid-template-columns: repeat(12, 1fr);
    grid-template-rows: repeat(8, 1fr);
    gap: 2px;
  }

  .kn-mini-grid i {
    display: block;
    border-radius: 2px;
    background: color-mix(in srgb, var(--muted) 32%, transparent);
    border: 1px solid color-mix(in srgb, var(--muted) 45%, transparent);
  }

  .kn-mini-grid i.hero {
    background: color-mix(in srgb, var(--accent) 38%, transparent);
    border-color: color-mix(in srgb, var(--accent) 62%, transparent);
  }

  .kn-mini-view {
    width: 100%;
    height: 100%;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 3px;
    background: radial-gradient(circle at 50% 35%, color-mix(in srgb, var(--accent) 16%, var(--bg)), var(--bg));
  }

  .kn-mini-ico {
    font-size: 22px;
    line-height: 1;
  }

  .kn-mini-kind {
    font-size: 10px;
    font-weight: 700;
    color: var(--muted);
  }

  .kn-mini-empty {
    width: 100%;
    height: 100%;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 10.5px;
    color: var(--muted);
  }

  .kn-skip-pill {
    position: absolute;
    top: 5px;
    right: 5px;
    padding: 2px 6px;
    border-radius: 999px;
    background: rgba(0, 0, 0, 0.72);
    color: #fca5a5;
    font-size: 9.5px;
    font-weight: 800;
    text-transform: uppercase;
  }

  .kn-spot-pill {
    position: absolute;
    top: 5px;
    left: 5px;
    padding: 2px 7px;
    border-radius: 999px;
    background: rgba(15, 20, 18, 0.84);
    border: 1px solid rgba(251, 191, 36, 0.5);
    color: #fbbf24;
    font-size: 9.5px;
    font-weight: 800;
  }

  .kn-meta-row {
    display: flex;
    align-items: baseline;
    justify-content: space-between;
    gap: 6px;
    padding: 0 2px;
  }

  .kn-sname {
    font-size: 12px;
    font-weight: 700;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .kn-ssub {
    font-size: 10.5px;
    color: var(--muted);
    flex-shrink: 0;
  }

  .kn-quick-acts {
    display: flex;
    gap: 4px;
    opacity: 0;
    pointer-events: none;
    transition: opacity 120ms;
  }

  .kn-slide-row.active .kn-quick-acts,
  .kn-slide-row:hover .kn-quick-acts,
  .kn-slide-row:focus-within .kn-quick-acts {
    opacity: 1;
    pointer-events: auto;
  }

  .qa-btn {
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--muted);
    border-radius: 6px;
    padding: 2px 7px;
    font-size: 10.5px;
    font-weight: 700;
    cursor: pointer;
  }

  .qa-btn:hover {
    color: var(--text);
    border-color: var(--accent);
  }

  .qa-btn.is-off {
    color: var(--accent);
  }

  .kn-return-connector {
    margin-left: 25px;
    padding: 4px 9px;
    border-radius: 8px;
    border: 1px dashed rgba(251, 191, 36, 0.32);
    background: rgba(251, 191, 36, 0.06);
    color: var(--muted);
    display: flex;
    align-items: center;
    gap: 6px;
    font-size: 10.5px;
    text-align: left;
    cursor: pointer;
    transition: border-color 120ms, background 120ms;
  }

  .kn-return-connector:hover {
    border-color: rgba(251, 191, 36, 0.65);
    background: rgba(251, 191, 36, 0.12);
    color: var(--text);
  }

  .krc-arrow {
    color: #fbbf24;
    font-weight: 800;
    flex-shrink: 0;
  }

  .krc-text {
    flex: 1;
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .krc-tag {
    font-size: 9.5px;
    font-weight: 700;
    padding: 1px 5px;
    border-radius: 999px;
    background: rgba(251, 191, 36, 0.14);
    color: #fbbf24;
    flex-shrink: 0;
  }

  .qa-btn.danger:hover {
    color: #f87171;
    border-color: rgba(248, 113, 113, 0.45);
  }

  .rail-footer {
    padding: 10px 12px;
    border-top: 1px solid var(--border);
    background: var(--surface);
  }

  .rail-pack-btn {
    width: 100%;
    display: flex;
    align-items: center;
    justify-content: space-between;
  }

  /* CENTER CANVAS STAGE */
  .st-stage {
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    padding: 12px 18px;
    background: color-mix(in srgb, var(--bg) 82%, #000 18%);
  }

  .canvas-wrap {
    position: relative;
    flex: 1;
    min-height: 0;
    container-type: size;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .st-toast {
    position: absolute;
    top: 8px;
    left: 50%;
    transform: translateX(-50%);
    z-index: 30;
    padding: 7px 15px;
    border-radius: 999px;
    background: rgba(12, 20, 17, 0.94);
    border: 1px solid var(--accent);
    color: #e9f5ef;
    font-size: 12px;
    font-weight: 700;
    box-shadow: 0 10px 28px rgba(0, 0, 0, 0.45);
    pointer-events: none;
  }

  /* FRAME BEZEL WITH EXACT 6-PALETTE FRAME THEME PREVIEW */
  .bezel {
    --bg: #0b0e0d;
    --surface: #131816;
    --surface-2: #19211e;
    --border: rgba(255, 255, 255, 0.09);
    --glass: rgba(16, 22, 20, 0.78);
    --glass-border: rgba(255, 255, 255, 0.12);
    --text: #eef3f0;
    --muted: #8ea098;
    --accent: #52c788;
    --accent-ink: #08120d;
    width: min(100cqw, calc(100cqh * var(--bezel-ratio, 1.6)), 1440px);
    max-height: 100%;
    background: var(--bg);
    color: var(--text);
    border-radius: 18px;
    border: 10px solid #1c2220;
    box-shadow: 0 26px 70px rgba(0, 0, 0, 0.55);
    overflow: hidden;
    display: flex;
  }

  .bezel[data-frame-theme='light'] {
    --bg: #f5f7f9;
    --surface: #ffffff;
    --surface-2: #eef2f5;
    --border: rgba(15, 23, 42, 0.1);
    --glass: rgba(255, 255, 255, 0.84);
    --glass-border: rgba(15, 23, 42, 0.12);
    --text: #111827;
    --muted: #5b6677;
    --accent: #16794c;
    --accent-ink: #ffffff;
  }

  .bezel[data-frame-theme='paper'] {
    --bg: #f4efe4;
    --surface: #fbf8f1;
    --surface-2: #ebe4d4;
    --border: rgba(42, 36, 26, 0.12);
    --glass: rgba(251, 248, 241, 0.86);
    --glass-border: rgba(42, 36, 26, 0.14);
    --text: #1e1b16;
    --muted: #6e6556;
    --accent: #1f6b48;
    --accent-ink: #ffffff;
  }

  .bezel[data-frame-theme='sage'] {
    --bg: #ecf2ec;
    --surface: #f8fbf8;
    --surface-2: #e1ebe1;
    --border: rgba(25, 48, 36, 0.12);
    --glass: rgba(248, 251, 248, 0.86);
    --glass-border: rgba(25, 48, 36, 0.14);
    --text: #15241c;
    --muted: #566e60;
    --accent: #2d6a4f;
    --accent-ink: #ffffff;
  }

  .bezel[data-frame-theme='slate'] {
    --bg: #0d1117;
    --surface: #161b22;
    --surface-2: #1f2630;
    --border: rgba(240, 246, 252, 0.1);
    --text: #e6edf3;
    --muted: #8b949e;
    --accent: #58a6ff;
  }

  .bezel[data-frame-theme='dusk'] {
    --bg: #15110e;
    --surface: #201a16;
    --surface-2: #2a221d;
    --border: rgba(255, 238, 220, 0.1);
    --text: #f5ebe1;
    --muted: #a89686;
    --accent: #e89c54;
  }

  .bezel.mono {
    --bg: #000000;
    --surface: #000000;
    --surface-2: #000000;
    --border: #ffffff;
    --text: #ffffff;
    --muted: #ffffff;
    --accent: #ffffff;
  }

  .bezel.mono[data-frame-theme='light'],
  .bezel.mono[data-frame-theme='paper'],
  .bezel.mono[data-frame-theme='sage'] {
    --bg: #ffffff;
    --surface: #ffffff;
    --surface-2: #ffffff;
    --border: #000000;
    --text: #000000;
    --muted: #000000;
    --accent: #000000;
  }

  .bezel.mono .w-art {
    filter: grayscale(1) contrast(1.35);
  }

  .builtin-live-bezel {
    cursor: pointer;
  }

  .builtin-stage-wrap {
    position: relative;
    width: 100%;
    height: 100%;
    overflow: hidden;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .builtin-virtual {
    width: 1280px;
    height: 800px;
    flex-shrink: 0;
    position: relative;
    transform-origin: center center;
    pointer-events: none;
  }

  .builtin-virtual.interactive {
    pointer-events: auto;
  }

  .eink-render-box {
    position: relative;
    background: #111615;
    align-items: center;
    justify-content: center;
  }

  .eink-updating-pill {
    position: absolute;
    bottom: 10px;
    right: 12px;
    padding: 4px 10px;
    border-radius: 999px;
    background: rgba(12, 18, 16, 0.85);
    border: 1px solid rgba(255, 255, 255, 0.16);
    color: #e2ede8;
    font-size: 11px;
    font-weight: 700;
    pointer-events: none;
  }

  .eink-img {
    width: 100%;
    height: 100%;
    object-fit: contain;
    image-rendering: pixelated;
  }

  .eink-status {
    font-size: 13px;
    color: var(--muted);
  }

  .eink-status.err {
    color: #f87171;
  }

  .bezel-scale-frame {
    width: 100%;
    height: 100%;
    display: flex;
    flex-shrink: 0;
    transform-origin: top left;
  }

  .bezel-inner {
    position: relative;
    flex: 1;
    display: flex;
    flex-direction: column;
    padding: 12px;
    gap: 8px;
    min-width: 0;
    min-height: 0;
  }

  .bezel-inner.mat {
    margin: 12px;
    border-radius: 12px;
    border: 1px solid var(--border);
  }

  .ov-bar {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    font-size: 11px;
    font-weight: 600;
    padding: 2px 4px 6px;
    border-bottom: 1px solid var(--border);
    flex-shrink: 0;
  }

  .ov-bar.floating {
    position: absolute;
    top: 12px;
    left: 14px;
    right: 14px;
    padding-bottom: 2px;
    border-bottom: 0;
    z-index: 25;
    pointer-events: none;
  }

  .ov-l {
    display: flex;
    align-items: center;
    gap: 6px;
  }

  .ov-pill {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 5px 11px;
    border-radius: 999px;
    background: color-mix(in srgb, var(--surface) 78%, transparent);
    border: 1px solid var(--border);
    backdrop-filter: blur(10px);
    font-size: 10px;
    font-weight: 800;
    letter-spacing: 0.06em;
    text-transform: uppercase;
  }

  .ov-meta {
    font-weight: 600;
    text-transform: none;
    letter-spacing: 0;
    opacity: 0.8;
  }

  .ov-clock {
    text-align: right;
    padding: 4px 10px;
    border-radius: 11px;
    background: color-mix(in srgb, var(--surface) 72%, transparent);
    border: 1px solid var(--border);
    backdrop-filter: blur(10px);
  }

  .ov-clock-top {
    display: flex;
    align-items: baseline;
    justify-content: flex-end;
    gap: 8px;
  }

  .ov-wx {
    font-size: 11px;
    opacity: 0.88;
  }

  .ov-time {
    font-size: 16px;
    font-weight: 700;
    font-variant-numeric: tabular-nums;
  }

  .ov-clock-sub {
    font-size: 9.5px;
    opacity: 0.68;
  }

  .ov-dot {
    width: 7px;
    height: 7px;
    border-radius: 999px;
    background: #888;
  }

  .ov-dot.on {
    background: #35c47c;
  }

  .board {
    position: relative;
    flex: 1;
    min-height: 0;
    display: grid;
    grid-template-columns: repeat(12, minmax(0, 1fr));
    grid-template-rows: repeat(8, minmax(0, 1fr));
    gap: 8px;
  }

  .guides {
    position: absolute;
    inset: 0;
    display: grid;
    grid-template-columns: repeat(12, 1fr);
    grid-template-rows: repeat(8, 1fr);
    gap: 8px;
    pointer-events: none;
  }

  .guides i {
    border: 1px dashed color-mix(in srgb, var(--text) 9%, transparent);
    border-radius: 7px;
  }

  .drag-ghost {
    border-radius: 12px;
    background: color-mix(in srgb, var(--accent) 16%, transparent);
    border: 2px dashed var(--accent);
    z-index: 40;
    pointer-events: none;
  }

  .empty-canvas-cta {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 6px;
    pointer-events: none;
    text-align: center;
  }

  .empty-canvas-cta strong {
    font-size: 15px;
  }

  .empty-canvas-cta span {
    font-size: 12.5px;
    color: var(--muted);
  }

  .w-tile {
    position: relative;
    border-radius: 12px;
    background: var(--surface);
    border: 1px solid var(--border);
    padding: 10px 12px;
    display: flex;
    flex-direction: column;
    min-width: 0;
    min-height: 0;
    overflow: hidden;
    cursor: default;
    user-select: none;
    touch-action: none;
  }

  .w-tile.grid-editable {
    cursor: grab;
  }

  .preview-mode .w-tile {
    cursor: default;
  }

  .w-tile.glass {
    background: color-mix(in srgb, var(--surface) 58%, transparent);
    backdrop-filter: blur(14px);
  }

  .w-tile.frameless {
    background: transparent;
    border-color: transparent;
    padding: 4px;
  }

  .w-tile.selected {
    overflow: visible;
    outline: 2px solid var(--accent);
    outline-offset: 1px;
    z-index: 35 !important;
  }

  /* FRAME STUDIO 8-HANDLE SELECTION FRAME */
  .kh {
    position: absolute;
    width: 10px;
    height: 10px;
    border-radius: 999px;
    background: #ffffff;
    border: 2px solid var(--accent);
    box-shadow: 0 2px 6px rgba(0, 0, 0, 0.4);
    z-index: 36;
    touch-action: none;
    transform: scale(var(--inv-canvas-scale, 1));
  }

  .kh::after {
    content: '';
    position: absolute;
    inset: -10px;
  }

  .kh-nw { top: -6px; left: -6px; cursor: nwse-resize; }
  .kh-n { top: -6px; left: calc(50% - 5px); cursor: ns-resize; }
  .kh-ne { top: -6px; right: -6px; cursor: nesw-resize; }
  .kh-e { top: calc(50% - 5px); right: -6px; cursor: ew-resize; }
  .kh-se { bottom: -6px; right: -6px; cursor: nwse-resize; }
  .kh-s { bottom: -6px; left: calc(50% - 5px); cursor: ns-resize; }
  .kh-sw { bottom: -6px; left: -6px; cursor: nesw-resize; }
  .kh-w { top: calc(50% - 5px); left: -6px; cursor: ew-resize; }

  .tx {
    position: absolute;
    top: 6px;
    right: 6px;
    width: 22px;
    height: 22px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    font-size: 10px;
    cursor: pointer;
    z-index: 37;
    box-shadow: 0 3px 8px rgba(0, 0, 0, 0.35);
    transform: scale(var(--inv-canvas-scale, 1));
    transform-origin: top right;
  }

  .tx:hover {
    background: #dc2626;
    color: #fff;
  }

  .slot-pill {
    position: absolute;
    top: 6px;
    left: 6px;
    padding: 2px 7px;
    border-radius: 999px;
    background: rgba(11, 16, 14, 0.78);
    border: 1px solid rgba(255, 255, 255, 0.16);
    color: #a7f3d0;
    font-size: 9.5px;
    font-weight: 700;
    z-index: 5;
    pointer-events: none;
  }

  .wk {
    font-size: 9px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.08em;
    color: var(--muted);
    margin-bottom: 4px;
    flex-shrink: 0;
  }

  .w-hero {
    position: relative;
    flex: 1;
    width: 100%;
    height: 100%;
    min-height: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    overflow: hidden;
    border-radius: 10px;
    box-sizing: border-box;
  }

  .w-hero.under-float {
    padding-top: 4.5%;
  }

  .w-art {
    position: relative;
    flex: 1;
    min-height: 0;
    width: 100%;
    display: flex;
    align-items: stretch;
    justify-content: center;
    overflow: hidden;
  }

  .w-art img {
    margin: auto;
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    border-radius: 10px;
  }

  .w-hero.full-bleed-photo .w-art {
    width: 100%;
    height: 100%;
  }

  .w-hero.full-bleed-photo .w-art img {
    width: 100%;
    height: 100%;
    max-width: none;
    max-height: none;
    object-fit: cover;
    border-radius: 0;
  }

  .w-hero.full-bleed-photo .w-hero-cap {
    position: absolute;
    left: 0;
    right: 0;
    bottom: 0;
    padding: 36px 18px 16px;
    background: linear-gradient(to top, rgba(6, 10, 9, 0.84) 0%, rgba(6, 10, 9, 0.36) 58%, transparent 100%);
    color: #f6f4ee;
  }

  .w-hero.full-bleed-photo .w-sub {
    color: rgba(246, 244, 238, 0.82);
  }

  .w-hero.col-hero.is-photo .w-art {
    flex: 0 1 auto;
    max-height: 75%;
    aspect-ratio: 4 / 3;
    width: 100%;
  }

  .w-hero.col-hero.is-photo .w-art img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    border-radius: 10px;
  }

  .w-hero.is-classic .w-art img {
    background: #f4efe4;
    padding: 10px;
    border-radius: 11px;
    box-shadow: 0 8px 22px rgba(0, 0, 0, 0.22);
  }

  .w-hero-cap {
    margin-top: 6px;
    flex-shrink: 0;
  }

  .w-hname {
    font-family: var(--serif, Georgia, serif);
    font-size: clamp(13px, 1.5vw, 22px);
    font-weight: 700;
  }

  .w-big {
    font-size: clamp(15px, 1.8vw, 26px);
    font-weight: 700;
    margin-top: auto;
  }

  .w-sub {
    font-size: 11px;
    color: var(--muted);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .w-strip {
    flex: 1;
    min-height: 0;
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    gap: 6px;
  }

  .ws-item {
    display: flex;
    flex-direction: column;
    align-items: center;
    min-width: 0;
    min-height: 0;
  }

  .ws-n {
    font-size: 10px;
    font-weight: 600;
    max-width: 100%;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .ws-t {
    font-size: 9px;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .w-traits {
    font-size: 11px;
    line-height: 1.4;
    overflow: hidden;
    display: flex;
    flex-direction: column;
    gap: 3px;
  }

  .w-fg-name {
    font-family: var(--serif, Georgia, serif);
    font-size: 15px;
    font-weight: 700;
    margin-bottom: 2px;
  }

  .w-fg-note {
    margin-top: 3px;
    padding-left: 8px;
    border-left: 2px solid var(--accent);
    font-family: var(--serif, Georgia, serif);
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

  .wl-r span:last-child {
    color: var(--muted);
  }

  .w-bars {
    flex: 1;
    min-height: 20px;
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
    align-items: end;
    gap: 2px;
  }

  .w-bars i {
    display: block;
    background: var(--accent);
    border-radius: 2px 2px 0 0;
  }

  .w-bars i.z {
    opacity: 0.2;
  }

  .w-bl {
    display: flex;
    justify-content: space-between;
    font-size: 9px;
    color: var(--muted);
  }

  .w-bar-row {
    margin: auto 0;
    display: flex;
    align-items: center;
    justify-content: space-between;
    font-size: 12px;
  }

  .w-acc {
    color: var(--accent);
  }

  /* RIGHT FRAME STUDIO FORMAT INSPECTOR */
  .st-inspector {
    display: flex;
    flex-direction: column;
    min-height: 0;
    background: var(--surface);
    border-left: 1px solid var(--border);
  }

  .insp-tabs {
    padding: 12px 14px 10px;
    border-bottom: 1px solid var(--border);
  }

  .insp-tabs.single-hdr {
    font-size: 12px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.06em;
    color: var(--muted);
  }

  .insp-scroll {
    flex: 1;
    min-height: 0;
    overflow-y: auto;
    padding: 12px 14px 20px;
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .insp-section {
    display: flex;
    flex-direction: column;
    gap: 10px;
    padding-bottom: 14px;
    border-bottom: 1px solid var(--border);
  }

  .insp-section:last-child {
    border-bottom: 0;
    padding-bottom: 0;
  }

  .insp-sec-hdr {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .insp-sec-title {
    font-size: 11px;
    font-weight: 800;
    text-transform: uppercase;
    letter-spacing: 0.07em;
    color: var(--muted);
  }

  .geom-badge {
    font-size: 10.5px;
    font-weight: 700;
    color: var(--muted);
    font-variant-numeric: tabular-nums;
  }

  .insp-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 10px;
    font-size: 12.5px;
  }

  .insp-note {
    font-size: 11.5px;
    color: var(--muted);
    line-height: 1.4;
  }

  .kn-switch {
    position: relative;
    width: 38px;
    height: 22px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    padding: 0;
    cursor: pointer;
    transition: background 140ms, border-color 140ms;
    flex-shrink: 0;
  }

  .kn-switch i {
    position: absolute;
    top: 2px;
    left: 2px;
    width: 16px;
    height: 16px;
    border-radius: 999px;
    background: #fff;
    transition: transform 140ms;
  }

  .kn-switch.on {
    background: var(--accent);
    border-color: var(--accent);
  }

  .kn-switch.on i {
    transform: translateX(16px);
  }

  .fld {
    display: flex;
    flex-direction: column;
    gap: 5px;
    font-size: 12px;
  }

  .fld > span {
    color: var(--muted);
    font-size: 11.5px;
  }

  .fld select,
  .fld input {
    padding: 7px 9px;
    border-radius: 8px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 12.5px;
  }

  .pill-toggles {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
  }

  .pill-tog {
    padding: 5px 10px;
    border-radius: 999px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--muted);
    font-size: 11.5px;
    font-weight: 700;
    cursor: pointer;
  }

  .pill-tog.on {
    border-color: var(--accent);
    color: var(--accent);
    background: color-mix(in srgb, var(--accent) 12%, var(--surface-2));
  }

  .builtin-insp-card {
    padding: 12px;
    border-radius: 12px;
    background: var(--surface-2);
    border: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    gap: 8px;
  }

  .bic-top {
    display: flex;
    align-items: center;
    gap: 8px;
  }

  .bic-ico {
    font-size: 20px;
  }

  .builtin-insp-card p {
    margin: 0;
    font-size: 12px;
    color: var(--muted);
    line-height: 1.45;
  }

  .link-danger {
    border: 0;
    background: transparent;
    color: #f87171;
    font-size: 11px;
    font-weight: 700;
    cursor: pointer;
    padding: 0;
  }

  .link-accent {
    border: 0;
    background: transparent;
    color: var(--accent);
    font-size: 11.5px;
    font-weight: 700;
    cursor: pointer;
    padding: 0;
  }

  .layer-list {
    display: flex;
    flex-direction: column;
    gap: 5px;
  }

  .layer-row {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 6px;
    padding: 6px 8px;
    border-radius: 8px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    font-size: 12px;
    cursor: pointer;
  }

  .layer-row.active {
    border-color: var(--accent);
  }

  .layer-name {
    min-width: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .layer-slot {
    font-size: 10.5px;
    color: var(--accent);
    font-weight: 700;
  }

  .layer-acts {
    display: flex;
    gap: 3px;
  }

  .layer-acts button {
    border: 1px solid var(--border);
    background: var(--surface);
    color: var(--text);
    border-radius: 5px;
    padding: 2px 6px;
    font-size: 11px;
    cursor: pointer;
  }

  .layer-acts button:disabled {
    opacity: 0.35;
    cursor: default;
  }

  .layer-pick-btn {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 7px 10px;
    border-radius: 8px;
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    font-size: 12px;
    cursor: pointer;
  }

  .layer-pick-btn:hover {
    border-color: var(--accent);
  }

  .empty-insp {
    display: flex;
    flex-direction: column;
    gap: 6px;
  }

  .empty-insp strong {
    font-size: 13px;
  }

  .empty-insp p {
    margin: 0;
    font-size: 12px;
    color: var(--muted);
    line-height: 1.45;
  }

  .z-row {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 6px;
  }

  .kbd-hint {
    font-size: 11px;
    color: var(--muted);
    line-height: 1.35;
  }

  /* SHARED CONTROLS */
  .st-btn {
    border: 1px solid var(--border);
    background: var(--surface-2);
    color: var(--text);
    border-radius: 9px;
    padding: 7px 12px;
    font-size: 12.5px;
    font-weight: 600;
    cursor: pointer;
  }

  .st-btn:hover:not(:disabled) {
    border-color: color-mix(in srgb, var(--accent) 55%, var(--border));
  }

  .st-btn:disabled {
    opacity: 0.4;
    cursor: default;
  }

  .st-btn.sm {
    padding: 5px 9px;
    font-size: 11.5px;
  }

  .st-btn.primary {
    background: var(--accent);
    color: var(--accent-ink, #08120d);
    border-color: transparent;
    font-weight: 700;
  }

  .st-btn.active-toggle {
    border-color: var(--accent);
    color: var(--accent);
    background: color-mix(in srgb, var(--accent) 14%, var(--surface-2));
  }

  .st-btn.danger {
    color: #f87171;
  }

  .del-x {
    border: none;
    background: transparent;
    color: #f87171;
    cursor: pointer;
    padding: 0 3px;
  }

  .seg {
    display: inline-flex;
    background: var(--surface-2);
    border: 1px solid var(--border);
    border-radius: 9px;
    padding: 2px;
  }

  .seg.full-seg {
    display: grid;
    grid-auto-flow: column;
    grid-auto-columns: 1fr;
  }

  .seg button {
    border: none;
    background: transparent;
    color: var(--muted);
    padding: 5px 11px;
    border-radius: 7px;
    font-size: 12px;
    font-weight: 700;
    cursor: pointer;
  }

  .seg.sm-seg button {
    padding: 3px 8px;
    font-size: 11px;
  }

  .seg button.active {
    background: var(--accent);
    color: var(--accent-ink, #08120d);
  }

  .drawer-backdrop {
    display: none;
  }

  .st-err-banner {
    padding: 8px 18px;
    background: rgba(239, 68, 68, 0.14);
    border-bottom: 1px solid rgba(239, 68, 68, 0.35);
    color: #fca5a5;
    font-size: 12.5px;
  }

  .drawer-toggle {
    display: none;
  }

  @media (max-width: 1080px) {
    .drawer-toggle {
      display: inline-flex;
    }

    .drawer-backdrop {
      display: block;
      position: absolute;
      inset: 0;
      z-index: 55;
      background: rgba(0, 0, 0, 0.45);
      border: 0;
      padding: 0;
      cursor: default;
    }

    .st-top {
      display: flex;
      flex-wrap: wrap;
      justify-content: space-between;
    }

    .st-body {
      position: relative;
      grid-template-columns: minmax(0, 1fr);
    }

    .st-rail {
      display: none;
      position: absolute;
      top: 0;
      bottom: 0;
      left: 0;
      width: min(280px, 86vw);
      z-index: 60;
      box-shadow: 16px 0 40px rgba(0, 0, 0, 0.65);
    }

    .st-rail.drawer-open {
      display: flex;
    }

    .st-rail.drawer-open.menu-elevated {
      position: absolute;
      z-index: 115;
    }

    .add-slide-pop {
      left: 0;
      right: auto;
      width: min(340px, calc(100vw - 24px));
    }

    .st-inspector {
      display: none;
      position: absolute;
      top: 0;
      bottom: 0;
      right: 0;
      width: min(300px, 88vw);
      z-index: 60;
      box-shadow: -16px 0 40px rgba(0, 0, 0, 0.65);
    }

    .st-inspector.drawer-open {
      display: flex;
    }

    .kn-quick-acts {
      opacity: 1;
      pointer-events: auto;
    }
  }

  @media (max-width: 720px) {
    .st-mid > .tb-pop-wrap {
      position: static;
    }

    .widget-popover,
    .layout-popover {
      left: 12px;
      right: 12px;
      width: auto;
      transform: none;
    }
  }
</style>
