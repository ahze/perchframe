<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { fade } from 'svelte/transition';
  import { handleBirdImgError } from '../lib/api';
  import type { MediaStyle, SpeciesSummary, StateResponse } from '../lib/types';
  import { photoUrlForStyle, resolveViewArtwork, skyPhase, thumbUrl } from '../lib/sky';
  import {
    computeShadowboxLayout,
    displaySpeciesName,
    loadPaperCatalog,
    speciesScale,
    type PaperCatalog,
    type PaperPropDef
  } from '../lib/paperbirb';
  import PaperBird from '../lib/components/PaperBird.svelte';

  interface Props {
    state: StateResponse;
    styleOverride?: MediaStyle;
    frameTheme?: string;
    inReel?: boolean;
    dockHidden?: boolean;
    paused?: boolean;
    playingUrl?: string;
    isPlaying?: boolean;
    onPlay?: (url: string) => void;
    onOpenModal: (sp: SpeciesSummary) => void;
  }

  let {
    state: data,
    styleOverride,
    frameTheme,
    inReel = false,
    dockHidden = false,
    paused = false,
    playingUrl = '',
    isPlaying = false,
    onPlay,
    onOpenModal
  }: Props = $props();
  let effectiveFrameTheme = $derived(frameTheme || data.frame?.theme || 'dark');
  let isLightPalette = $derived(
    effectiveFrameTheme === 'light' || effectiveFrameTheme === 'paper' || effectiveFrameTheme === 'sage'
  );

  const STAGE_W = 1280;
  const TIER_STEP = 235;

  let resolvedArt = $derived(resolveViewArtwork(data, 'shadowbox'));
  let activeStyle = $derived(styleOverride ?? resolvedArt.primary);
  let isPaperTree = $derived(
    activeStyle === 'paperbirb' ||
      (String(activeStyle).startsWith('pack:') && resolvedArt.packs.includes('paperbirb'))
  );
  let treeViewW = $state(0);
  let treeViewH = $state(0);
  let sectionEl = $state<HTMLElement | null>(null);
  let knotEl = $state<SVGGElement | null>(null);
  let squirrelHidden = $state(false);
  let squirrelPeekTimer: ReturnType<typeof setTimeout> | null = null;
  let acornState = $state<'ground' | 'held' | 'munching'>('ground');
  let acornXPct = $state(50);
  let acornYPct = $state(80);
  let acornNearKnot = $state(false);
  let acornPickedAt = 0;
  let acornRespawnTimer: ReturnType<typeof setTimeout> | null = null;
  let activePerchBird = $state('');
  let pageSize = 8;
  let page = $state(0);
  let catalog = $state<PaperCatalog | null>(null);
  let totalPages = $derived(isPaperTree ? 1 : Math.max(1, Math.ceil(data.species.length / pageSize)));
  let safePage = $derived(page % totalPages);
  let birds = $derived(
    isPaperTree ? data.species : data.species.slice(safePage * pageSize, (safePage + 1) * pageSize)
  );
  let speciesNames = $derived(birds.map((sp) => sp.common_name));
  let reserveBottomVpPx = $derived(dockHidden ? 60 : 126);
  let layoutSizing = $derived(computeShadowboxLayout(catalog, speciesNames, 800));
  let tierCount = $derived(layoutSizing.tierCount);
  let contentStageH = $derived(layoutSizing.contentStageH);
  let stageWidthPx = $derived.by(() => {
    const maxW = treeViewW > 0 ? Math.min(treeViewW, STAGE_W) : STAGE_W;
    if (tierCount <= 2 && treeViewH > 0) {
      const availH = Math.max(180, treeViewH - reserveBottomVpPx);
      const fitW = Math.floor((availH * STAGE_W) / (contentStageH + 42));
      return Math.max(320, Math.min(maxW, fitW));
    }
    return maxW;
  });
  let minFeetClearanceStagePx = $derived.by(() => {
    const pxToStage = stageWidthPx > 0 ? STAGE_W / stageWidthPx : 1;
    return Math.max(96, 42 + Math.ceil(reserveBottomVpPx * pxToStage));
  });
  let baseTreeH = $derived(Math.max(800, contentStageH + minFeetClearanceStagePx));
  let minViewportTreeH = $derived(
    stageWidthPx > 0 && treeViewH > 0 ? Math.ceil((treeViewH / stageWidthPx) * STAGE_W) : 800
  );
  let treeH = $derived(Math.max(baseTreeH, minViewportTreeH));
  let lowerTiers = $derived(Array.from({ length: Math.max(1, tierCount - 1) }, (_, idx) => idx + 1));
  let shadowboxLayout = $derived(
    computeShadowboxLayout(catalog, speciesNames, treeH, {
      minBaseFeetClearancePx: minFeetClearanceStagePx
    })
  );
  let groundLiftPct = $derived((shadowboxLayout.groundLiftPx / treeH) * 100);
  let meadowY = $derived(shadowboxLayout.baseSurfaceY);
  let rootY = $derived(Math.round(shadowboxLayout.baseSurfaceY + 12));
  let groundPropBottomPct = $derived(
    Math.max(0, ((treeH - (shadowboxLayout.baseSurfaceY + 22)) / treeH) * 100)
  );
  let waterBirdRipples = $derived.by(() => {
    const out: Array<{ cx: number; cy: number }> = [];
    for (const pl of shadowboxLayout.placements.values()) {
      if (pl.zone === 'water') {
        out.push({ cx: pl.cx, cy: pl.anchorY + 2 });
      }
    }
    return out;
  });
  let sky = $derived(skyPhase(data.local_hour, data.weather));

  let shadowboxScenery = $derived.by(() => {
    const props = (catalog?.props ?? []).filter(
      (p) => p.category === 'scenery' && (!p.contexts || p.contexts.includes('shadowbox'))
    );
    if (props.length === 0) {
      return {
        skyProp: null as PaperPropDef | null,
        groundSlots: [null, null, null, null] as Array<PaperPropDef | null>
      };
    }

    const month = new Date().getMonth();
    const season =
      month === 11 || month <= 1 ? 'winter' : month <= 4 ? 'spring' : month <= 7 ? 'summer' : 'autumn';
    const isNight = sky === 'twilight';

    const skyPool = props.filter((p) => p.triggers?.includes('sky'));
    const skyProp =
      skyPool.find((p) => p.triggers?.includes(isNight ? 'night' : 'day')) ?? skyPool[0] ?? null;

    const groundPool = props.filter((p) => p.triggers?.includes('ground'));
    const seasonal = groundPool.filter((p) => p.triggers?.includes(season));
    const evergreen = groundPool.filter((p) => !p.triggers?.includes(season));
    const ordered = [...seasonal, ...evergreen];
    const dayOffset = new Date().getDate() % Math.max(1, ordered.length);
    const rotated = [...ordered.slice(dayOffset), ...ordered.slice(0, dayOffset)];

    const isTallTree = (p: PaperPropDef) => /tree|birch|pine|oak/.test(p.slug);
    const tallPool = rotated.filter(isTallTree);
    const lowPool = rotated.filter((p) => !isTallTree(p));

    const leftOuter = tallPool[0] ?? rotated[0] ?? null;
    const rightOuter =
      lowPool.find((p) => p.slug !== leftOuter?.slug) ??
      rotated.find((p) => p.slug !== leftOuter?.slug) ??
      null;
    const usedSlugs = new Set([leftOuter?.slug, rightOuter?.slug].filter(Boolean));
    const innerCandidates = lowPool.filter((p) => !usedSlugs.has(p.slug));

    const leftOccupied =
      shadowboxLayout.hasLeftBaseBirds ||
      shadowboxLayout.hasLeftWaterPool ||
      shadowboxLayout.habitatKind === 'log';
    const rightOccupied =
      shadowboxLayout.hasRightBaseBirds ||
      shadowboxLayout.habitatKind === 'pond' ||
      shadowboxLayout.habitatKind === 'coast' ||
      shadowboxLayout.habitatKind === 'ice';

    const leftInner = leftOccupied ? null : (innerCandidates[0] ?? null);
    const rightInner = rightOccupied ? null : (innerCandidates[1] ?? null);

    return {
      skyProp,
      groundSlots: [leftOuter, leftInner, rightInner, rightOuter] as Array<PaperPropDef | null>
    };
  });

  let treeScrollEl = $state<HTMLDivElement | null>(null);
  let lastTreeTouch = 0;
  let pageTimer: ReturnType<typeof setInterval> | null = null;
  let rafId: number | null = null;

  function syncTreeViewport() {
    if (!treeScrollEl || typeof window === 'undefined') return;
    const cs = window.getComputedStyle(treeScrollEl);
    const w = parseFloat(cs.width);
    const h = parseFloat(cs.height);
    if (Number.isFinite(w) && w > 0) treeViewW = w;
    if (Number.isFinite(h) && h > 0) treeViewH = h;
  }

  $effect(() => {
    const el = treeScrollEl;
    const _scale = data.frame?.ui_scale;
    void _scale;
    if (!el || typeof ResizeObserver === 'undefined') return;
    syncTreeViewport();
    const ro = new ResizeObserver(() => syncTreeViewport());
    ro.observe(el);
    return () => ro.disconnect();
  });

  function markTreeTouch() {
    lastTreeTouch = Date.now();
  }

  function stepPage(delta: number) {
    if (totalPages <= 1) return;
    page = (safePage + delta + totalPages) % totalPages;
  }

  onMount(() => {
    void loadPaperCatalog().then((c) => {
      if (c) catalog = c;
    });
    const sec = Math.max(12, data.frame.rotate_sec || 20);
    pageTimer = setInterval(() => {
      if (!paused && !isPaperTree && totalPages > 1) {
        page = (page + 1) % totalPages;
      }
    }, sec * 1000);
  });

  // Only run requestAnimationFrame when the tall PaperBIRB oak tree actually needs vertical panning and isn't paused
  $effect(() => {
    const shouldAnimate = isPaperTree && tierCount > 2 && !paused;
    if (!shouldAnimate || typeof window === 'undefined') {
      if (rafId !== null) {
        cancelAnimationFrame(rafId);
        rafId = null;
      }
      return;
    }
    const PAUSE_MS = 2500;
    let phase: 'top' | 'down' | 'bottom' | 'up' = 'top';
    let phaseElapsed = 0;
    let lastFrameTs = performance.now();

    const tick = (now: number) => {
      const dt = Math.min(100, now - lastFrameTs);
      lastFrameTs = now;
      if (treeScrollEl && Date.now() - lastTreeTouch >= 15000) {
        const maxScroll = treeScrollEl.scrollHeight - treeScrollEl.clientHeight;
        if (maxScroll > 20) {
          const panMs = Math.max(8, data.frame.rotate_sec || 20) * 1000;
          phaseElapsed += dt;
          if (phase === 'top') {
            if (phaseElapsed >= PAUSE_MS) {
              phase = 'down';
              phaseElapsed = 0;
            }
          } else if (phase === 'down') {
            const p = Math.min(1, phaseElapsed / panMs);
            treeScrollEl.scrollTop = maxScroll * p;
            if (p >= 1) {
              phase = 'bottom';
              phaseElapsed = 0;
            }
          } else if (phase === 'bottom') {
            if (phaseElapsed >= PAUSE_MS) {
              phase = 'up';
              phaseElapsed = 0;
            }
          } else {
            const p = Math.min(1, phaseElapsed / panMs);
            treeScrollEl.scrollTop = maxScroll * (1 - p);
            if (p >= 1) {
              phase = 'top';
              phaseElapsed = 0;
            }
          }
        }
      } else {
        phaseElapsed = 0;
      }
      rafId = requestAnimationFrame(tick);
    };
    rafId = requestAnimationFrame(tick);
    return () => {
      if (rafId !== null) {
        cancelAnimationFrame(rafId);
        rafId = null;
      }
    };
  });

  onDestroy(() => {
    if (pageTimer) clearInterval(pageTimer);
    if (rafId !== null) cancelAnimationFrame(rafId);
    if (squirrelPeekTimer) clearTimeout(squirrelPeekTimer);
    if (acornRespawnTimer) clearTimeout(acornRespawnTimer);
  });

  function updateAcornPos(clientX: number, clientY: number) {
    if (!sectionEl) return;
    const sr = sectionEl.getBoundingClientRect();
    if (sr.width <= 0 || sr.height <= 0) return;
    acornXPct = Math.max(0, Math.min(100, ((clientX - sr.left) / sr.width) * 100));
    acornYPct = Math.max(0, Math.min(100, ((clientY - sr.top) / sr.height) * 100));
  }

  function distToKnot(clientX: number, clientY: number): { dist: number; radius: number } | null {
    if (!knotEl) return null;
    const r = knotEl.getBoundingClientRect();
    if (r.width === 0 && r.height === 0) return null;
    const zoomScale =
      sectionEl && sectionEl.offsetWidth > 0
        ? sectionEl.getBoundingClientRect().width / sectionEl.offsetWidth
        : 1;
    // Normalize if engine returns unzoomed rect under CSS zoom while clientX/Y are viewport px
    const scale = zoomScale > 0.1 && Math.abs(zoomScale - 1) > 0.02 ? 1 : 1;
    void scale;
    const cx = r.left + r.width / 2;
    const cy = r.top + r.height / 2;
    return {
      dist: Math.hypot(clientX - cx, clientY - cy),
      radius: Math.max(95, r.width * 2.6)
    };
  }

  function feedSquirrel() {
    acornState = 'munching';
    acornNearKnot = false;
    squirrelHidden = false;
    if (squirrelPeekTimer) {
      clearTimeout(squirrelPeekTimer);
      squirrelPeekTimer = null;
    }
    if (acornRespawnTimer) clearTimeout(acornRespawnTimer);
    // Munch happily, then duck inside to stash it, then pop back out with a fresh acorn on the ground
    acornRespawnTimer = setTimeout(() => {
      squirrelHidden = true;
      acornRespawnTimer = setTimeout(() => {
        squirrelHidden = false;
        acornState = 'ground';
        acornRespawnTimer = null;
      }, 1500);
    }, 1800);
  }

  function pickUpAcorn(e: PointerEvent) {
    if (acornState !== 'ground') return;
    e.stopPropagation();
    acornState = 'held';
    updateAcornPos(e.clientX, e.clientY);
    acornPickedAt = Date.now();
    squirrelHidden = false;
    if (squirrelPeekTimer) {
      clearTimeout(squirrelPeekTimer);
      squirrelPeekTimer = null;
    }
    const d = distToKnot(e.clientX, e.clientY);
    acornNearKnot = Boolean(d && d.dist <= d.radius * 1.35);
  }

  function handleTreePointerMove(e: PointerEvent) {
    if (acornState === 'held') {
      updateAcornPos(e.clientX, e.clientY);
      const d = distToKnot(e.clientX, e.clientY);
      acornNearKnot = Boolean(d && d.dist <= d.radius * 1.35);
      return;
    }
    if (acornState === 'munching') return;
    const d = distToKnot(e.clientX, e.clientY);
    if (!d) return;
    if (d.dist <= d.radius) {
      if (squirrelPeekTimer) {
        clearTimeout(squirrelPeekTimer);
        squirrelPeekTimer = null;
      }
      squirrelHidden = true;
    } else if (squirrelHidden && !squirrelPeekTimer) {
      squirrelPeekTimer = setTimeout(() => {
        squirrelHidden = false;
        squirrelPeekTimer = null;
      }, 650);
    }
  }

  function handleTreePointerUp(e: PointerEvent) {
    if (acornState !== 'held') return;
    const d = distToKnot(e.clientX, e.clientY);
    if (d && d.dist <= d.radius * 1.25) {
      feedSquirrel();
      return;
    }
    // If dragged and released away from the hole (not a quick click-to-hold), drop back to ground
    if (Date.now() - acornPickedAt > 240) {
      acornState = 'ground';
      acornNearKnot = false;
    }
  }

  function handleTreePointerLeave() {
    acornNearKnot = false;
    if (acornState !== 'ground' || !squirrelHidden) return;
    if (squirrelPeekTimer) clearTimeout(squirrelPeekTimer);
    squirrelPeekTimer = setTimeout(() => {
      squirrelHidden = false;
      squirrelPeekTimer = null;
    }, 450);
  }

  function handleWindowKeyDown(e: KeyboardEvent) {
    if (e.key === 'Escape' && acornState === 'held') {
      acornState = 'ground';
      acornNearKnot = false;
    }
  }

  function paperUrl(sp: SpeciesSummary): string {
    const primary = styleOverride ?? resolvedArt.packs[0] ?? 'paperbirb';
    const fallbacks: MediaStyle[] = [...resolvedArt.packs, 'paperbirb', 'photo'];
    return photoUrlForStyle(sp.photo_url, primary, fallbacks);
  }

  function handlePerchTap(sp: SpeciesSummary) {
    if (sp.audio_url && data.frame.has_audio !== false && onPlay) {
      activePerchBird = sp.common_name;
      onPlay(sp.audio_url);
      return;
    }
    onOpenModal(sp);
  }
</script>

<svelte:window
  onkeydown={handleWindowKeyDown}
  onpointermove={handleTreePointerMove}
  onpointerup={handleTreePointerUp}
/>

<section
  bind:this={sectionEl}
  class={`shadowbox sky-${sky} mode-${activeStyle}`}
  class:light-palette={isLightPalette}
  class:dock-hidden={dockHidden}
>
  <header class="sb-top" class:tree-pinned={isPaperTree}>
    <div>
      <h1>{data.title}</h1>
      <p>
        {#if data.is_yesterday_fallback}
          {data.species.length} recent species (from yesterday)
        {:else}
          {data.species_today} species today
        {/if}
        {#if isPaperTree}
          {#if tierCount > 2}
            · scroll tree
          {/if}
        {:else if totalPages > 1}
          · showing {safePage * pageSize + 1}–{Math.min((safePage + 1) * pageSize, data.species.length)} of {data.species.length}
        {/if}
        · tap any bird {data.frame.has_audio !== false ? 'to listen' : 'for details'}
      </p>
    </div>
    <div class="sb-right">
      {#if !isPaperTree && totalPages > 1}
        <div class="pager">
          <button type="button" onclick={() => stepPage(-1)} aria-label="Previous flock">‹</button>
          <span>{safePage + 1} / {totalPages}</span>
          <button type="button" onclick={() => stepPage(1)} aria-label="Next flock">›</button>
        </div>
      {/if}
      <div class="sb-date">{data.date_label}</div>
    </div>
  </header>

  {#if isPaperTree}
    <!-- PAPERBIRB MODE: Tall Growing Cut-Paper Oak Tree (vertical scroll) -->
    <svg class="sky-svg" viewBox="0 0 1280 800" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <rect width="1280" height="800" class="sb-bg" />
    </svg>

    <div
      class="tree-scroll"
      class:single-screen={isPaperTree && tierCount <= 2}
      class:holding-acorn={acornState === 'held'}
      role="region"
      aria-label="Scrollable bird tree"
      bind:this={treeScrollEl}
      onpointerdown={markTreeTouch}
      onpointerleave={handleTreePointerLeave}
      onwheel={markTreeTouch}
      ontouchstart={markTreeTouch}
    >
      <div
        class="tree-stage"
        style:width={treeViewW > 0 ? `${stageWidthPx}px` : undefined}
        style:aspect-ratio={`${STAGE_W} / ${treeH}`}
      >
        <svg class="tree-svg" viewBox={`0 0 ${STAGE_W} ${treeH}`} preserveAspectRatio="none" aria-hidden="true">
          <defs>
            <filter id="sb-tree-drop" x="-10%" y="-5%" width="120%" height="112%">
              <feDropShadow dx="3" dy="7" stdDeviation="5" flood-color="#000" flood-opacity="0.28" />
            </filter>
            <clipPath id="sb-knot-clip">
              <path d="M -30 -30 H 30 V 4 A 17 21 0 0 1 -17 4 H -30 Z" />
            </clipPath>
          </defs>

          <!-- Smooth C1-continuous cut-paper woodland hills bleeding edge-to-edge on widescreen displays -->
          <path
            d={`M -720 ${treeH + 10} L -720 ${meadowY - 36} C -470 ${meadowY - 82}, -210 ${meadowY - 22}, 50 ${meadowY - 56} S 430 ${meadowY - 98}, 670 ${meadowY - 48} S 1050 ${meadowY - 18}, 1330 ${meadowY - 66} S 1730 ${meadowY - 92}, 2040 ${meadowY - 38} L 2040 ${treeH + 10} Z`}
            class="sb-hill-back"
          />
          <path
            d={`M -720 ${treeH + 10} L -720 ${meadowY + 8} C -450 ${meadowY - 28}, -170 ${meadowY + 14}, 90 ${meadowY - 10} S 390 ${meadowY - 26}, 640 ${meadowY + 2} S 975 ${meadowY + 16}, 1275 ${meadowY - 12} S 1675 ${meadowY - 36}, 2040 ${meadowY + 4} L 2040 ${treeH + 10} Z`}
            class="sb-hill"
          />

          <!-- Unified organic cut-paper canopy silhouette at the crown -->
          <path
            d="M 100 325 C 80 230, 175 155, 285 168 C 345 92, 485 68, 595 104 C 685 54, 845 68, 920 142 C 1035 128, 1175 190, 1185 305 C 1210 375, 1145 435, 1045 425 C 940 448, 790 432, 650 436 C 510 432, 355 446, 235 426 C 145 432, 82 385, 100 325 Z"
            class="sb-canopy-back"
            filter="url(#sb-tree-drop)"
          />
          <path
            d="M 155 345 C 148 268, 228 212, 330 226 C 398 164, 515 148, 620 176 C 722 140, 856 164, 932 224 C 1028 216, 1126 266, 1126 342 C 1124 398, 1052 426, 956 416 C 842 430, 738 418, 638 422 C 538 418, 422 430, 315 416 C 218 424, 154 395, 155 345 Z"
            class="sb-canopy-front"
          />

          <!-- Oak trunk growing from the canopy and rooting organically into the hillside crest -->
          <path
            d={`M 548 ${rootY + 4} C 578 ${rootY - 8}, 596 ${rootY - 32}, 602 ${rootY - 72} C 608 ${Math.round(rootY * 0.58)}, 611 430, 612 365 C 612 340, 618 322, 640 318 C 662 322, 668 340, 670 365 C 673 430, 676 ${Math.round(rootY * 0.58)}, 682 ${rootY - 72} C 688 ${rootY - 32}, 706 ${rootY - 8}, 734 ${rootY + 4} Q 696 ${rootY + 13} 670 ${rootY + 3} Q 641 ${rootY + 17} 612 ${rootY + 3} Q 586 ${rootY + 13} 548 ${rootY + 4} Z`}
            class="sb-trunk"
            filter="url(#sb-tree-drop)"
          />
          <path
            d={`M 618 ${rootY - 12} L 632 375 L 646 375 L 658 ${rootY - 12} Q 638 ${rootY + 2} 618 ${rootY - 12} Z`}
            class="sb-trunk-hl"
          />
          <!-- Foreground mossy earth collar tucking the oak roots into the hill -->
          <path
            d={`M 526 ${rootY + 9} Q 586 ${rootY - 3} 641 ${rootY + 4} Q 696 ${rootY - 3} 756 ${rootY + 9} Q 641 ${rootY + 24} 526 ${rootY + 9} Z`}
            class="sb-root-turf"
          />

          <!-- Cut-paper base habitat cove nestled beside the oak roots (never overlapping the trunk) -->
          {#if shadowboxLayout.habitatKind === 'pond'}
            <g class="sb-habitat-pond" filter="url(#sb-tree-drop)">
              <!-- Mossy pond bank cradle in the right hillside hollow (x ~ 744..1186) -->
              <path
                d={`M 744 ${meadowY + 4} C 742 ${meadowY - 22}, 834 ${meadowY - 32}, 962 ${meadowY - 28} C 1088 ${meadowY - 24}, 1188 ${meadowY - 16}, 1186 ${meadowY + 8} C 1184 ${meadowY + 30}, 1084 ${meadowY + 36}, 958 ${meadowY + 34} C 836 ${meadowY + 32}, 746 ${meadowY + 26}, 744 ${meadowY + 4} Z`}
                class="sb-pond-bank"
              />
              <!-- Deep woodland water basin -->
              <path
                d={`M 762 ${meadowY + 4} C 762 ${meadowY - 16}, 846 ${meadowY - 24}, 964 ${meadowY - 20} C 1078 ${meadowY - 17}, 1168 ${meadowY - 10}, 1168 ${meadowY + 7} C 1168 ${meadowY + 23}, 1076 ${meadowY + 28}, 960 ${meadowY + 26} C 846 ${meadowY + 25}, 762 ${meadowY + 20}, 762 ${meadowY + 4} Z`}
                class="sb-pond-deep"
              />
              <!-- Stepped inner sky-reflection paper layer -->
              <path
                d={`M 792 ${meadowY + 4} C 794 ${meadowY - 10}, 866 ${meadowY - 15}, 966 ${meadowY - 13} C 1062 ${meadowY - 11}, 1138 ${meadowY - 6}, 1138 ${meadowY + 6} C 1138 ${meadowY + 17}, 1060 ${meadowY + 20}, 962 ${meadowY + 19} C 866 ${meadowY + 18}, 790 ${meadowY + 14}, 792 ${meadowY + 4} Z`}
                class="sb-pond-mid"
              />
              <!-- Gentle cut-paper surface shimmer lines -->
              <path
                d={`M 832 ${meadowY + 1} Q 896 ${meadowY - 5} 962 ${meadowY + 1} T 1094 ${meadowY}`}
                class="sb-pond-ripple"
              />
              <path
                d={`M 874 ${meadowY + 11} Q 942 ${meadowY + 7} 1012 ${meadowY + 11}`}
                class="sb-pond-ripple"
              />
              <!-- Wading concentric water rings around each water-zone bird's feet -->
              {#each waterBirdRipples as wr, wi (wi)}
                {#if wr.cx > 700}
                  <ellipse cx={wr.cx} cy={wr.cy} rx="44" ry="7.5" class="sb-wading-ring" />
                  <ellipse cx={wr.cx} cy={wr.cy} rx="24" ry="4" class="sb-wading-ring-inner" />
                {/if}
              {/each}
              <!-- Left pond bank river stones & swaying cattails -->
              <ellipse cx="776" cy={meadowY + 15} rx="18" ry="7" class="sb-pond-stone" />
              <ellipse cx="796" cy={meadowY + 19} rx="12" ry="5" class="sb-pond-stone-hl" />
              <path
                d={`M 762 ${meadowY + 10} Q 752 ${meadowY - 28} 744 ${meadowY - 62} M 774 ${meadowY + 12} Q 774 ${meadowY - 24} 782 ${meadowY - 54}`}
                class="sb-reed-stem"
              />
              <rect
                x="741"
                y={meadowY - 58}
                width="7.5"
                height="21"
                rx="3.75"
                transform={`rotate(-10 745 ${meadowY - 48})`}
                class="sb-cattail-head"
              />
              <!-- Right pond bank floating lilypads, water-lily blossom & marsh reeds -->
              <path
                d={`M 1106 ${meadowY + 9} A 20 8 0 1 1 1126 ${meadowY + 15} L 1114 ${meadowY + 9} Z`}
                class="sb-lilypad"
              />
              <ellipse cx="1080" cy={meadowY + 15} rx="13" ry="5" class="sb-lilypad-dark" />
              <circle cx="1114" cy={meadowY + 4} r="5.5" fill="#f472b6" />
              <circle cx="1114" cy={meadowY + 4} r="2.6" fill="#facc15" />
              <path
                d={`M 1160 ${meadowY + 8} Q 1170 ${meadowY - 26} 1180 ${meadowY - 56} M 1148 ${meadowY + 11} Q 1150 ${meadowY - 18} 1143 ${meadowY - 44}`}
                class="sb-reed-stem"
              />
              <rect
                x="1173"
                y={meadowY - 52}
                width="7.5"
                height="20"
                rx="3.75"
                transform={`rotate(12 1177 ${meadowY - 42})`}
                class="sb-cattail-head"
              />
            </g>
            {#if shadowboxLayout.hasLeftWaterPool}
              <!-- Overflow left creek bend when 4+ water/shore birds visit at once -->
              <g class="sb-habitat-pond" filter="url(#sb-tree-drop)">
                <path
                  d={`M 262 ${meadowY + 5} C 262 ${meadowY - 18}, 334 ${meadowY - 24}, 418 ${meadowY - 22} C 500 ${meadowY - 20}, 556 ${meadowY - 12}, 556 ${meadowY + 6} C 556 ${meadowY + 24}, 496 ${meadowY + 28}, 414 ${meadowY + 27} C 332 ${meadowY + 26}, 262 ${meadowY + 21}, 262 ${meadowY + 5} Z`}
                  class="sb-pond-bank"
                />
                <path
                  d={`M 278 ${meadowY + 5} C 278 ${meadowY - 12}, 342 ${meadowY - 17}, 418 ${meadowY - 15} C 490 ${meadowY - 13}, 540 ${meadowY - 7}, 540 ${meadowY + 6} C 540 ${meadowY + 18}, 488 ${meadowY + 22}, 414 ${meadowY + 21} C 340 ${meadowY + 20}, 278 ${meadowY + 16}, 278 ${meadowY + 5} Z`}
                  class="sb-pond-deep"
                />
                <path
                  d={`M 304 ${meadowY + 5} C 306 ${meadowY - 6}, 356 ${meadowY - 10}, 418 ${meadowY - 9} C 478 ${meadowY - 8}, 516 ${meadowY - 3}, 516 ${meadowY + 5} C 516 ${meadowY + 13}, 476 ${meadowY + 15}, 416 ${meadowY + 14} C 356 ${meadowY + 14}, 304 ${meadowY + 11}, 304 ${meadowY + 5} Z`}
                  class="sb-pond-mid"
                />
                {#each waterBirdRipples as wr, wi (wi)}
                  {#if wr.cx < 600}
                    <ellipse cx={wr.cx} cy={wr.cy} rx="38" ry="6.5" class="sb-wading-ring" />
                  {/if}
                {/each}
              </g>
            {/if}
          {:else if shadowboxLayout.habitatKind === 'coast'}
            <g class="sb-habitat-coast" filter="url(#sb-tree-drop)">
              <path
                d={`M 744 ${meadowY + 8} C 744 ${meadowY - 14}, 842 ${meadowY - 20}, 966 ${meadowY - 18} C 1090 ${meadowY - 16}, 1188 ${meadowY - 8}, 1188 ${meadowY + 10} C 1188 ${meadowY + 28}, 1088 ${meadowY + 33}, 964 ${meadowY + 32} C 842 ${meadowY + 30}, 744 ${meadowY + 24}, 744 ${meadowY + 8} Z`}
                class="sb-pond-deep"
              />
              <path
                d={`M 776 ${meadowY + 14} L 802 ${meadowY - 10} Q 884 ${meadowY - 18} 972 ${meadowY - 12} Q 1062 ${meadowY - 18} 1138 ${meadowY - 6} L 1160 ${meadowY + 16} Q 968 ${meadowY + 24} 776 ${meadowY + 14} Z`}
                class="sb-pond-stone"
              />
              <path
                d={`M 812 ${meadowY + 12} L 834 ${meadowY - 6} Q 920 ${meadowY - 12} 1042 ${meadowY - 8} L 1114 ${meadowY - 1} L 1130 ${meadowY + 13} Z`}
                class="sb-pond-stone-hl"
              />
              <path
                d={`M 792 ${meadowY + 20} Q 880 ${meadowY + 15} 968 ${meadowY + 20} T 1142 ${meadowY + 19}`}
                class="sb-pond-ripple"
              />
            </g>
          {:else if shadowboxLayout.habitatKind === 'ice'}
            <g class="sb-habitat-ice" filter="url(#sb-tree-drop)">
              <ellipse cx="966" cy={meadowY + 12} rx="220" ry="24" class="sb-pond-deep" />
              <polygon
                points={`776,${meadowY + 4} 814,${meadowY - 10} 966,${meadowY - 13} 1122,${meadowY - 10} 1158,${meadowY + 4} 1144,${meadowY + 18} 966,${meadowY + 22} 790,${meadowY + 18}`}
                fill="#9bc3da"
              />
              <polygon
                points={`788,${meadowY} 820,${meadowY - 11} 966,${meadowY - 14} 1114,${meadowY - 11} 1146,${meadowY} 1112,${meadowY + 8} 966,${meadowY + 10} 822,${meadowY + 8}`}
                fill="#e8f3f8"
              />
            </g>
          {:else if shadowboxLayout.habitatKind === 'log'}
            <g class="sb-habitat-log" filter="url(#sb-tree-drop)">
              <path
                d={`M 304 ${meadowY - 4} Q 418 ${meadowY - 14} 532 ${meadowY - 5} L 530 ${meadowY + 16} Q 418 ${meadowY + 9} 306 ${meadowY + 15} Z`}
                fill="#5c4433"
              />
              <ellipse cx="306" cy={meadowY + 5} rx="8" ry="10" fill="#8c6e52" />
              <path
                d={`M 336 ${meadowY - 7} Q 388 ${meadowY - 13} 442 ${meadowY - 8} Q 486 ${meadowY - 12} 510 ${meadowY - 5} Q 450 ${meadowY - 1} 336 ${meadowY - 7} Z`}
                class="sb-lilypad"
              />
            </g>
          {/if}

          <!-- Cut-paper oak knot hollow with a curious little squirrel peeking out -->
          <g class="sb-knot" bind:this={knotEl} transform="translate(640 438)">
            <!-- Bark rim & hollow shadow -->
            <ellipse cx="0" cy="4" rx="22" ry="26" class="sb-knot-rim" />
            <ellipse cx="0" cy="4" rx="17" ry="21" class="sb-knot-hole" />
            <!-- Peeking cut-paper squirrel (ducks into hollow when pointer nears, begs for acorns!) -->
            <g clip-path="url(#sb-knot-clip)">
              <g
                class="sb-squirrel-wrap"
                class:hidden={squirrelHidden}
                class:eager={acornState === 'held'}
                class:near={acornNearKnot}
                class:munching={acornState === 'munching'}
              >
                <g class="sb-squirrel">
              <!-- Fluffy tail curl peeking behind -->
              <path d="M 10 10 C 26 2, 26 -14, 14 -16 C 9 -17, 7 -11, 11 -6 Z" class="sb-sq-tail" />
              <!-- Perky ears -->
              <path d="M -10 -7 L -13 -19 L -3 -12 Z" class="sb-sq-fur" />
              <path d="M 10 -7 L 13 -19 L 3 -12 Z" class="sb-sq-fur" />
              <path d="M -9 -9 L -11 -16 L -5 -12 Z" class="sb-sq-ear-in" />
              <path d="M 9 -9 L 11 -16 L 5 -12 Z" class="sb-sq-ear-in" />
              <!-- Head & muzzle -->
              <ellipse cx="0" cy="-1" rx="13" ry="12" class="sb-sq-fur" />
              <ellipse cx="0" cy="3" rx="9" ry="7" class="sb-sq-belly" />
              <!-- Eyes & nose -->
              <circle cx="-5" cy="-3" r="2.4" fill="#171412" />
              <circle cx="5" cy="-3" r="2.4" fill="#171412" />
              <circle cx="-5.7" cy="-3.8" r="0.85" fill="#ffffff" />
              <circle cx="4.3" cy="-3.8" r="0.85" fill="#ffffff" />
              <ellipse cx="0" cy="1.5" rx="2.3" ry="1.6" fill="#2a1d17" />
              {#if acornState === 'munching'}
                <!-- Tiny acorn held in paws while munching -->
                <g transform="translate(0 10) scale(0.75)">
                  <ellipse cx="0" cy="3" rx="6" ry="7.5" fill="#c68642" />
                  <path d="M -7 -1 Q 0 -7 7 -1 Q 0 2 -7 -1 Z" fill="#6b4423" />
                  <path d="M 0 -5 L 1 -8" stroke="#5a381d" stroke-width="2" stroke-linecap="round" />
                </g>
              {/if}
              <!-- Tiny paws resting on the knot lip -->
              <ellipse cx="-8" cy="15" rx="4.2" ry="3" class="sb-sq-fur" />
              <ellipse cx="8" cy="15" rx="4.2" ry="3" class="sb-sq-fur" />
                </g>
              </g>
            </g>
            <!-- Lower bark lip overlapping squirrel base -->
            <path d="M -19 16 Q 0 24 19 16 L 19 28 Q 0 34 -19 28 Z" class="sb-trunk" />
            {#if acornState === 'held'}
              <g transform="translate(26 -30)">
                <g class="sb-sq-bubble">
                  <ellipse cx="0" cy="0" rx="16" ry="12" fill="#fbf8f1" stroke="#5a4435" stroke-width="1.5" />
                  <circle cx="-12" cy="10" r="2.5" fill="#fbf8f1" stroke="#5a4435" stroke-width="1.2" />
                  <ellipse cx="-2" cy="2" rx="4.2" ry="5" fill="#c68642" />
                  <path d="M -7 -1 Q -2 -5 3 -1 Q -2 1 -7 -1 Z" fill="#6b4423" />
                  <text x="6.5" y="4" font-size="11" font-weight="800" fill="#a85c32">!</text>
                </g>
              </g>
            {:else if acornState === 'munching'}
              <g transform="translate(0 -30)">
                <g class="sb-sq-heart">
                  <path
                    d="M 0 5 C -8 -1 -10 -8 -4 -10 C -1 -11 0 -8 0 -7 C 0 -8 1 -11 4 -10 C 10 -8 8 -1 0 5 Z"
                    fill="#e56b6f"
                  />
                </g>
              </g>
            {/if}
          </g>

          <!-- Tier 0: Upper-left & upper-right canopy boughs -->
          <path
            d="M 632 332 Q 545 304 475 304 Q 345 304 215 320 Q 130 330 70 342 L 76 364 Q 140 352 220 344 Q 350 330 475 332 Q 550 334 628 364 Z"
            class="sb-branch-back"
            filter="url(#sb-tree-drop)"
          />
          <path
            d="M 648 332 Q 730 296 810 296 Q 940 296 1075 316 Q 1155 328 1212 340 L 1206 362 Q 1150 350 1070 340 Q 940 324 810 324 Q 735 324 654 362 Z"
            class="sb-branch-back"
            filter="url(#sb-tree-drop)"
          />

          <!-- Tier 1..N: Repeating sweeping boughs down the trunk -->
          {#each lowerTiers as t (t)}
            {@const y = 540 + (t - 1) * TIER_STEP}
            {@const sway = t % 2 === 1 ? 0 : 10}
            <path
              d={`M 624 ${y - 22} Q 520 ${y - 12 + sway} 445 ${y - 4 + sway} Q 305 ${y + 6} 175 ${y + 18 - sway} Q 95 ${y + 28 - sway} 42 ${y + 42 - sway} L 48 ${y + 66 - sway} Q 102 ${y + 52 - sway} 180 ${y + 42 - sway} Q 310 ${y + 32} 448 ${y + 24 + sway} Q 530 ${y + 18 + sway} 624 ${y + 14} Z`}
              class={t % 2 === 1 ? 'sb-branch-front' : 'sb-branch-back'}
              filter="url(#sb-tree-drop)"
            />
            <path
              d={`M 656 ${y - 22} Q 760 ${y - 12 - sway} 835 ${y - 4 - sway} Q 975 ${y + 6} 1105 ${y + 18 + sway} Q 1185 ${y + 28 + sway} 1238 ${y + 42 + sway} L 1232 ${y + 66 + sway} Q 1178 ${y + 52 + sway} 1100 ${y + 42 + sway} Q 970 ${y + 32} 832 ${y + 24 - sway} Q 750 ${y + 18 - sway} 656 ${y + 14} Z`}
              class={t % 2 === 1 ? 'sb-branch-front' : 'sb-branch-back'}
              filter="url(#sb-tree-drop)"
            />
            <g class="sb-leaf" filter="url(#sb-tree-drop)">
              <path d={`M 68 ${y + 44 - sway} Q 36 ${y + 14 - sway} 60 ${y - 4 - sway} Q 86 ${y + 14 - sway} 76 ${y + 42 - sway} Z`} />
              <path d={`M 1212 ${y + 44 + sway} Q 1244 ${y + 14 + sway} 1220 ${y - 4 + sway} Q 1194 ${y + 14 + sway} 1204 ${y + 42 + sway} Z`} />
            </g>
          {/each}

          <!-- Canopy tip leaf sprigs -->
          <g class="sb-leaf" filter="url(#sb-tree-drop)">
            <path d="M 92 346 Q 58 318 82 300 Q 108 318 98 344 Z" />
            <path d="M 1184 342 Q 1218 314 1194 296 Q 1168 314 1178 340 Z" />
          </g>
        </svg>

        {#if shadowboxScenery.skyProp || shadowboxScenery.groundSlots.some(Boolean)}
          <div class="sb-scenery" aria-hidden="true">
            {#if shadowboxScenery.skyProp}
              <img
                class="sb-scene-sky"
                src={`/api/paperbirb/prop/${encodeURIComponent(shadowboxScenery.skyProp.slug)}.svg`}
                alt=""
                loading="lazy"
              />
            {/if}
            {#each shadowboxScenery.groundSlots as gp, gi (gi)}
              {#if gp}
                <img
                  class={`sb-scene-ground sb-ground-${gi}`}
                  class:beside-cove={gi === 3 && Boolean(shadowboxLayout.habitatKind && shadowboxLayout.habitatKind !== 'log')}
                  style:bottom={`${groundPropBottomPct.toFixed(2)}%`}
                  src={`/api/paperbirb/prop/${encodeURIComponent(gp.slug)}.svg`}
                  alt=""
                  loading="lazy"
                />
              {/if}
            {/each}
          </div>
        {/if}

        {#if acornState === 'ground'}
          <button
            type="button"
            class="acorn-btn"
            style:bottom={`calc(${groundPropBottomPct.toFixed(2)}% + 4px)`}
            aria-label="Pick up acorn and drag to the squirrel"
            title="Pick up acorn and drag it to the squirrel"
            onpointerdown={pickUpAcorn}
          >
            <svg viewBox="0 0 36 42" width="34" height="40" aria-hidden="true">
              <ellipse cx="18" cy="38" rx="11" ry="3.2" fill="rgba(0,0,0,0.32)" />
              <path d="M 18 5 C 18 2 21 1 23 2" stroke="#7a4e2a" stroke-width="2.6" stroke-linecap="round" fill="none" />
              <ellipse cx="18" cy="24" rx="9.8" ry="11.6" fill="#d4934a" stroke="#f7e2bc" stroke-width="0.8" />
              <path d="M 14 19 Q 12 25 14 31" stroke="#eec07f" stroke-width="2.1" stroke-linecap="round" fill="none" opacity="0.8" />
              <path d="M 6.5 16 C 6.5 8 29.5 8 29.5 16 C 24 19 12 19 6.5 16 Z" fill="#7a4d28" stroke="#c89662" stroke-width="0.7" />
              <path d="M 8 15 Q 18 18 28 15" stroke="#4f3118" stroke-width="1.4" fill="none" />
            </svg>
          </button>
        {/if}

        <div class="perches">
          {#each birds as sp (sp.common_name)}
            {@const slot = shadowboxLayout.placements.get(sp.common_name)}
            {#if slot}
              {@const singing = Boolean(sp.audio_url && playingUrl === sp.audio_url && isPlaying)}
              <div
                class={`perched-wrap zone-${slot.zone}`}
                class:active={activePerchBird === sp.common_name}
                class:singing={singing}
                style:left={`${slot.leftPct.toFixed(2)}%`}
                style:top={`${slot.topPct.toFixed(2)}%`}
                style:width={`${slot.widthPct.toFixed(2)}%`}
              >
                <button
                  type="button"
                  class="perched"
                  onclick={() => handlePerchTap(sp)}
                  title={`${sp.common_name} (${sp.count}×)`}
                >
                  <div
                    class="perched-bird"
                    style:transform-origin={slot.transformOrigin}
                    style:transform={`scale(${speciesScale(catalog, sp.common_name)})`}
                  >
                    <PaperBird
                      src={paperUrl(sp)}
                      alt={sp.common_name}
                      speciesName={sp.common_name}
                      propsMode={data.frame.props_mode}
                      weather={data.weather}
                      localHour={data.local_hour}
                      compact={true}
                      showBackBranch={false}
                      medallionFallback={true}
                      flip={slot.flip}
                    />
                  </div>
                  <span class="pill">{singing ? '♪ ' : ''}{displaySpeciesName(catalog, sp.common_name, data.timezone)} · {sp.count}×</span>
                </button>
                {#if activePerchBird === sp.common_name || singing}
                  <button
                    type="button"
                    class="perch-details-btn"
                    onclick={(e) => {
                      e.stopPropagation();
                      onOpenModal(sp);
                    }}
                  >
                    Details →
                  </button>
                {/if}
              </div>
            {/if}
          {:else}
            <div class="sb-empty">
              <h2>Quiet tree for now</h2>
              <p>Listening to the yard. Birds will perch on these branches as they arrive.</p>
            </div>
          {/each}
        </div>
      </div>
    </div>
  {:else}
    <!-- CLASSIC CUTS (Specimen Collage) / INKY PLATES (Print Wall) / HD PHOTOS (Photo Wall) -->
    {#key `${activeStyle}-${safePage}`}
      <div
        class={`wall-grid wall-${activeStyle}`}
        class:few-1={birds.length === 1}
        class:few-2={birds.length === 2}
        transition:fade={{ duration: 320 }}
      >
        {#each birds as sp (sp.common_name)}
          <button class="wall-item" onclick={() => onOpenModal(sp)}>
            <div class="wall-art">
              <img
                src={activeStyle === 'classic'
                  ? photoUrlForStyle(sp.photo_url, activeStyle, resolvedArt.packs)
                  : thumbUrl(photoUrlForStyle(sp.photo_url, activeStyle, resolvedArt.packs), 480)}
                alt={sp.common_name}
                loading="lazy"
                onerror={handleBirdImgError}
              />
            </div>
            <div class="wall-caption">
              <span class="wall-name">{sp.common_name}</span>
              <span class="wall-count">{sp.count}×</span>
            </div>
          </button>
        {:else}
          <div class="sb-empty">
            <h2>Listening to the yard</h2>
            <p>Visitors will appear on your gallery wall as they arrive.</p>
          </div>
        {/each}
      </div>
    {/key}
  {/if}
  {#if acornState === 'held'}
    <div
      class="acorn-cursor"
      style:left={`${acornXPct}%`}
      style:top={`${acornYPct}%`}
      aria-hidden="true"
    >
      <svg viewBox="0 0 36 42" width="34" height="40">
        <path d="M 18 5 C 18 2 21 1 23 2" stroke="#5a381d" stroke-width="2.6" stroke-linecap="round" fill="none" />
        <ellipse cx="18" cy="24" rx="9.5" ry="11.5" fill="#c68642" />
        <path d="M 14 19 Q 12 25 14 31" stroke="#dfaa67" stroke-width="2" stroke-linecap="round" fill="none" opacity="0.65" />
        <path d="M 6.5 16 C 6.5 8 29.5 8 29.5 16 C 24 19 12 19 6.5 16 Z" fill="#6b4423" />
        <path d="M 8 15 Q 18 18 28 15" stroke="#4f3118" stroke-width="1.4" fill="none" />
      </svg>
    </div>
  {/if}
</section>

<style>
  .shadowbox {
    position: absolute;
    inset: 0;
    overflow: hidden;
    background: var(--bg);
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .shadowbox.mode-classic {
    background: radial-gradient(circle at 50% 45%, #232a26 0%, #101413 80%);
  }

  .shadowbox.light-palette.mode-classic {
    background: radial-gradient(circle at 50% 45%, #f6f1e4 0%, #e5dcc8 82%);
  }

  .shadowbox.mode-illustrated {
    background: radial-gradient(circle at 50% 45%, #222625 0%, #101314 80%);
  }

  .shadowbox.light-palette.mode-illustrated {
    background: radial-gradient(circle at 50% 45%, #f5efe2 0%, #e6ddcb 82%);
  }

  .sky-svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    z-index: 1;
  }

  .tree-scroll {
    position: absolute;
    inset: 0;
    z-index: 3;
    overflow-y: auto;
    overflow-x: hidden;
    -webkit-overflow-scrolling: touch;
    scrollbar-width: none;
  }

  .tree-scroll.single-screen {
    overscroll-behavior: contain;
  }

  .tree-scroll.holding-acorn {
    touch-action: none;
    user-select: none;
  }

  .tree-scroll::-webkit-scrollbar {
    display: none;
  }

  .tree-stage {
    position: relative;
    width: min(100%, 1280px);
    margin: 0 auto;
    flex-shrink: 0;
    container-type: inline-size;
  }

  .tree-svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    overflow: visible;
  }

  .sb-scenery {
    position: absolute;
    inset: 0;
    pointer-events: none;
    z-index: 1;
  }

  .sb-scene-sky {
    position: absolute;
    top: 2%;
    right: 4%;
    width: 13%;
    opacity: 0.85;
  }

  .sb-scene-ground {
    position: absolute;
    bottom: 0;
    opacity: 0.92;
  }

  .sb-ground-0 {
    left: 1.5%;
    width: 15.5%;
  }

  .sb-ground-1 {
    left: 22%;
    width: 11%;
  }

  .sb-ground-2 {
    right: 22%;
    width: 11%;
  }

  .sb-ground-3 {
    right: 1.5%;
    width: 14%;
  }

  .sb-ground-3.beside-cove {
    right: -0.8%;
    width: 10.5%;
  }

  .sb-root-turf {
    fill: #24362d;
  }
  .sb-pond-bank {
    fill: #2d4638;
  }
  .sb-pond-deep {
    fill: #214a60;
  }
  .sb-pond-mid {
    fill: #316987;
  }
  .sb-pond-ripple {
    fill: none;
    stroke: #cbe4f2;
    stroke-width: 2.6;
    stroke-linecap: round;
    opacity: 0.46;
  }
  .sb-wading-ring {
    fill: none;
    stroke: #d6ecf7;
    stroke-width: 2.2;
    opacity: 0.55;
  }
  .sb-wading-ring-inner {
    fill: none;
    stroke: #d6ecf7;
    stroke-width: 1.6;
    opacity: 0.35;
  }
  .sb-pond-stone {
    fill: #515f66;
  }
  .sb-pond-stone-hl {
    fill: #6d7c84;
  }
  .sb-reed-stem {
    fill: none;
    stroke: #3f704e;
    stroke-width: 4.2;
    stroke-linecap: round;
  }
  .sb-cattail-head {
    fill: #6d472b;
  }
  .sb-lilypad {
    fill: #497f57;
  }
  .sb-lilypad-dark {
    fill: #396646;
  }

  .sb-bg {
    fill: #161f1c;
    transition: fill 0.8s ease;
  }
  .shadowbox.sky-dawn .sb-bg {
    fill: #271e26;
  }
  .shadowbox.sky-golden .sb-bg {
    fill: #292018;
  }
  .shadowbox.sky-twilight .sb-bg {
    fill: #151828;
  }
  .sb-hill-back {
    fill: #1a2621;
  }
  .sb-hill {
    fill: #1f2e27;
  }
  .sb-canopy-back {
    fill: #1b2c25;
  }
  .sb-canopy-front {
    fill: #22382e;
  }
  .sb-trunk {
    fill: #3b2d23;
  }
  .sb-trunk-hl {
    fill: #49382c;
    opacity: 0.6;
  }
  .sb-branch-back {
    fill: #44352a;
  }
  .sb-branch-front {
    fill: #524033;
  }
  .sb-leaf {
    fill: #3a6b4c;
  }
  .sb-knot-rim {
    fill: #5a4435;
  }
  .sb-knot-hole {
    fill: #1b130e;
  }
  .sb-sq-fur {
    fill: #a85c32;
  }
  .sb-sq-tail {
    fill: #8f4a26;
  }
  .sb-sq-ear-in {
    fill: #d9a07e;
  }
  .sb-sq-belly {
    fill: #e8cfa9;
  }
  .sb-squirrel-wrap {
    transform: translateY(0) scale(1);
    opacity: 1;
    transition:
      transform 0.45s cubic-bezier(0.22, 1, 0.36, 1),
      opacity 0.35s ease;
  }
  .sb-squirrel-wrap.hidden {
    transform: translateY(34px) scale(0.84);
    opacity: 0;
    transition:
      transform 0.18s cubic-bezier(0.32, 0.94, 0.6, 1),
      opacity 0.15s ease;
  }
  .sb-squirrel-wrap.eager {
    transform: translateY(-3px) scale(1.06);
  }
  .sb-squirrel-wrap.eager.near {
    transform: translateY(-6px) scale(1.12);
  }
  .sb-squirrel-wrap.eager .sb-squirrel {
    animation: sq-beg 0.55s ease-in-out infinite;
  }
  .sb-squirrel-wrap.munching .sb-squirrel {
    animation: sq-munch 0.28s ease-in-out infinite;
  }
  .sb-squirrel {
    animation: sq-peek 7.5s ease-in-out infinite;
  }
  @keyframes sq-beg {
    0%, 100% {
      transform: translateY(0) rotate(-2deg);
    }
    50% {
      transform: translateY(-3px) rotate(2deg);
    }
  }
  @keyframes sq-munch {
    0%, 100% {
      transform: translateY(0) scale(1);
    }
    50% {
      transform: translateY(2px) scale(1.04, 0.96);
    }
  }
  .sb-sq-bubble {
    transform-box: fill-box;
    transform-origin: center;
    animation: sq-pop 0.3s cubic-bezier(0.22, 1, 0.36, 1) forwards;
  }
  .sb-sq-heart {
    transform-box: fill-box;
    transform-origin: center;
    animation: sq-heart-float 1.8s ease-out forwards;
  }
  @keyframes sq-pop {
    from {
      opacity: 0;
      transform: translateY(8px) scale(0.5);
    }
    to {
      opacity: 1;
      transform: translateY(0) scale(1);
    }
  }
  @keyframes sq-heart-float {
    0% {
      opacity: 0;
      transform: translateY(8px) scale(0.5);
    }
    20% {
      opacity: 1;
      transform: translateY(-2px) scale(1.15);
    }
    100% {
      opacity: 0;
      transform: translateY(-26px) scale(0.95);
    }
  }

  .acorn-btn {
    position: absolute;
    left: 15.2%;
    bottom: 12px;
    z-index: 6;
    background: none;
    border: none;
    padding: 6px;
    cursor: grab;
    touch-action: none;
    transform: rotate(14deg);
    filter: drop-shadow(0 4px 7px rgba(0, 0, 0, 0.36));
    transition: transform 0.2s cubic-bezier(0.22, 1, 0.36, 1);
  }
  .acorn-btn:hover {
    transform: translateY(-3px) rotate(4deg) scale(1.14);
  }
  .acorn-cursor {
    position: absolute;
    z-index: 80;
    pointer-events: none;
    transform: translate(-50%, -50%) rotate(-14deg) scale(1.12);
    filter: drop-shadow(0 8px 14px rgba(0, 0, 0, 0.38));
  }
  @keyframes sq-peek {
    0%, 72%, 100% {
      transform: translateY(0px);
    }
    80%, 88% {
      transform: translateY(6px);
    }
  }

  .shadowbox.light-palette .sb-bg {
    fill: #f0e8da;
  }
  .shadowbox.light-palette.sky-dawn .sb-bg {
    fill: #f5e2d9;
  }
  .shadowbox.light-palette.sky-golden .sb-bg {
    fill: #f3e0c2;
  }
  .shadowbox.light-palette.sky-twilight .sb-bg {
    fill: #d4d9e8;
  }
  .shadowbox.light-palette .sb-hill-back {
    fill: #e7decb;
  }
  .shadowbox.light-palette .sb-hill {
    fill: #dcd1bc;
  }
  .shadowbox.light-palette .sb-canopy-back {
    fill: #cdd6c4;
  }
  .shadowbox.light-palette .sb-canopy-front {
    fill: #becab3;
  }
  .shadowbox.light-palette .sb-trunk {
    fill: #7d6552;
  }
  .shadowbox.light-palette .sb-trunk-hl {
    fill: #917660;
  }
  .shadowbox.light-palette .sb-branch-back {
    fill: #8c735f;
  }
  .shadowbox.light-palette .sb-branch-front {
    fill: #78604d;
  }
  .shadowbox.light-palette .sb-leaf {
    fill: #5b8a66;
  }
  .shadowbox.light-palette .sb-root-turf {
    fill: #cfc3ab;
  }
  .shadowbox.light-palette .sb-pond-bank {
    fill: #a5bc9e;
  }
  .shadowbox.light-palette .sb-pond-deep {
    fill: #4d83a3;
  }
  .shadowbox.light-palette .sb-pond-mid {
    fill: #6ca1c0;
  }
  .shadowbox.light-palette .sb-pond-stone {
    fill: #7d8991;
  }
  .shadowbox.light-palette .sb-pond-stone-hl {
    fill: #98a4ac;
  }

  .sb-top {
    position: absolute;
    top: 20px;
    left: 28px;
    right: 28px;
    z-index: 6;
    display: flex;
    justify-content: space-between;
    align-items: baseline;
    gap: 12px;
    pointer-events: none;
  }

  .sb-top.tree-pinned {
    top: 0;
    left: 0;
    right: 0;
    padding: 18px 28px 26px;
    background: linear-gradient(to bottom, color-mix(in srgb, var(--bg) 78%, transparent) 0%, transparent 100%);
  }

  :global(body.native-kiosk) .sb-top:not(.tree-pinned) {
    left: 44px;
  }

  :global(body.native-kiosk) .sb-top.tree-pinned {
    padding-left: 44px;
  }

  .sb-right {
    display: flex;
    align-items: center;
    gap: 14px;
  }

  .pager {
    pointer-events: auto;
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 3px 8px;
    border-radius: 999px;
    background: var(--glass);
    border: 1px solid var(--glass-border);
    backdrop-filter: blur(10px);
    font-size: 13px;
    font-weight: 700;
    color: var(--text);
  }

  .pager button {
    border: none;
    background: transparent;
    color: var(--text);
    width: 28px;
    height: 28px;
    border-radius: 50%;
    font-size: 18px;
    line-height: 1;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
  }

  .pager button:hover {
    background: rgba(255, 255, 255, 0.12);
  }

  h1 {
    margin: 0;
    font-family: var(--serif);
    font-size: 28px;
  }

  p {
    margin: 3px 0 0;
    font-size: 13px;
    color: var(--muted);
  }

  .sb-date {
    font-family: var(--serif);
    font-style: italic;
    font-size: 17px;
    color: var(--muted);
  }

  .perches {
    position: absolute;
    inset: 0;
    z-index: 5;
  }

  .perched-wrap {
    position: absolute;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 4px;
  }

  .perched-wrap:hover,
  .perched-wrap.active,
  .perched-wrap.singing {
    z-index: 12;
  }

  .perched {
    width: 100%;
    border: none;
    background: transparent;
    padding: 0;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    align-items: center;
    transition: transform 0.18s ease;
  }

  .perched:hover {
    transform: translateY(-4px) scale(1.03);
  }

  .perched-wrap.singing .pill {
    border-color: var(--accent);
    box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 32%, transparent);
  }

  .perch-details-btn {
    padding: 2px 9px;
    border-radius: 999px;
    border: 1px solid var(--accent);
    background: color-mix(in srgb, var(--surface) 92%, transparent);
    color: var(--accent);
    font-size: clamp(9px, 0.95cqw, 11.5px);
    font-weight: 700;
    cursor: pointer;
    white-space: nowrap;
  }

  .perched-bird {
    width: 100%;
    aspect-ratio: 1 / 1;
    transform-origin: 50% 81.25%;
    filter: drop-shadow(0 8px 14px rgba(0, 0, 0, 0.34));
  }

  .pill {
    margin-top: -6px;
    padding: 3px clamp(6px, 0.8cqw, 10px);
    border-radius: 999px;
    background: var(--glass);
    border: 1px solid var(--glass-border);
    backdrop-filter: blur(8px);
    color: var(--text);
    font-size: clamp(9px, 1.05cqw, 12.5px);
    font-weight: 700;
    white-space: nowrap;
    max-width: 132%;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  /* ===== ART-MATCHED SHADOWBOX WALLS (Classic / Plates / Photos) ===== */
  .wall-grid {
    position: relative;
    z-index: 4;
    width: 100%;
    height: 100%;
    padding: 96px 34px 92px;
    display: grid;
    gap: 20px;
    align-content: center;
    justify-items: center;
  }

  .wall-classic {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }

  .wall-illustrated {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }

  .wall-photo {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }

  .wall-grid.few-1 {
    grid-template-columns: minmax(0, 420px);
    justify-content: center;
  }

  .wall-grid.few-2 {
    grid-template-columns: repeat(2, minmax(0, 380px));
    justify-content: center;
  }

  .wall-item {
    width: 100%;
    height: 100%;
    max-height: 290px;
    border: none;
    background: transparent;
    padding: 0;
    cursor: pointer;
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 8px;
    color: var(--text);
    transition: transform 0.18s ease;
  }

  .wall-item:hover {
    transform: translateY(-4px) scale(1.02);
  }

  .wall-art {
    width: 100%;
    flex: 1;
    min-height: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    overflow: hidden;
  }

  .wall-classic .wall-art img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
    filter: drop-shadow(0 12px 24px rgba(0, 0, 0, 0.38));
  }

  .wall-illustrated .wall-art {
    padding: 8px;
    border-radius: 10px;
    background: #f5efe2;
    border: 1px solid rgba(0, 0, 0, 0.16);
    box-shadow: 0 14px 32px rgba(0, 0, 0, 0.36);
  }

  .wall-illustrated .wall-art img {
    max-width: 100%;
    max-height: 100%;
    object-fit: contain;
  }

  .wall-photo .wall-art {
    border-radius: 18px;
    border: 1px solid var(--border);
    box-shadow: 0 12px 28px rgba(0, 0, 0, 0.38);
  }

  .wall-photo .wall-art img {
    width: 100%;
    height: 100%;
    object-fit: cover;
    object-position: center 22%;
  }

  .wall-caption {
    display: inline-flex;
    align-items: center;
    gap: 6px;
    padding: 3px 10px;
    border-radius: 999px;
    background: var(--glass);
    border: 1px solid var(--glass-border);
    backdrop-filter: blur(8px);
    font-size: 12px;
    font-weight: 700;
    max-width: 100%;
  }

  .wall-name {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .wall-count {
    color: var(--accent);
    flex-shrink: 0;
  }

  .sb-empty {
    position: absolute;
    inset: 0;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    text-align: center;
    padding: 24px;
    color: var(--muted);
  }

  .sb-empty h2 {
    margin: 0 0 6px;
    font-family: var(--serif);
    color: var(--text);
  }

  @media (max-width: 600px) {
    .shadowbox:not(.mode-paperbirb) {
      display: flex;
      flex-direction: column;
      align-items: stretch;
      justify-content: flex-start;
      overflow-y: auto;
    }

    .sb-top:not(.tree-pinned) {
      position: relative;
      top: auto;
      left: auto;
      right: auto;
      width: 100%;
      box-sizing: border-box;
      padding: 16px 16px 8px;
      flex-direction: column;
      gap: 4px;
      flex-shrink: 0;
    }

    .sb-top.tree-pinned {
      padding: 14px 16px 18px;
      flex-direction: column;
      gap: 4px;
    }

    .wall-grid {
      position: relative;
      inset: auto;
      width: 100%;
      height: auto;
      box-sizing: border-box;
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 12px;
      padding: 8px 14px 86px;
    }

    .pill {
      font-size: clamp(9.5px, 2.4vw, 12px);
    }
  }
</style>
