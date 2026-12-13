<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { fade } from 'svelte/transition';
  import type { SpeciesSummary, StateResponse } from '../lib/types';
  import { skyPhase, thumbUrl } from '../lib/sky';
  import { loadPaperCatalog, speciesScale, type PaperCatalog } from '../lib/paperbirb';
  import PaperBird from '../lib/components/PaperBird.svelte';

  interface Props {
    state: StateResponse;
    onOpenModal: (sp: SpeciesSummary) => void;
  }

  let { state: data, onOpenModal }: Props = $props();

  const STAGE_W = 1280;
  const STAGE_H = 800;
  const FEET_RATIO = 0.8125;

  const SLOTS = [
    // Upper canopy boughs (4 perches)
    { cx: 215, branchY: 322, sizePx: 215, flip: false },
    { cx: 475, branchY: 306, sizePx: 215, flip: false },
    { cx: 810, branchY: 298, sizePx: 215, flip: true },
    { cx: 1075, branchY: 318, sizePx: 215, flip: true },
    // Lower sweeping boughs (5 perches)
    { cx: 145, branchY: 562, sizePx: 205, flip: false },
    { cx: 365, branchY: 536, sizePx: 205, flip: false },
    { cx: 640, branchY: 504, sizePx: 205, flip: false },
    { cx: 915, branchY: 540, sizePx: 205, flip: true },
    { cx: 1135, branchY: 564, sizePx: 205, flip: true }
  ];

  let activeStyle = $derived(data.active_media_style ?? data.frame.media_style);
  let pageSize = $derived(activeStyle === 'paperbirb' ? SLOTS.length : activeStyle === 'illustrated' ? 6 : 8);
  let page = $state(0);
  let catalog = $state<PaperCatalog | null>(null);
  let totalPages = $derived(Math.max(1, Math.ceil(data.species.length / pageSize)));
  let safePage = $derived(page % totalPages);
  let birds = $derived(data.species.slice(safePage * pageSize, (safePage + 1) * pageSize));
  let sky = $derived(skyPhase(data.local_hour, data.weather));

  let pageTimer: ReturnType<typeof setInterval> | null = null;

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
      if (totalPages > 1) {
        page = (page + 1) % totalPages;
      }
    }, sec * 1000);
  });

  onDestroy(() => {
    if (pageTimer) clearInterval(pageTimer);
  });

  function paperUrl(sp: SpeciesSummary): string {
    const base = sp.photo_url.replace(/([?&])(style|order)=[^&]*/g, '$1').replace(/[?&]+$/, '').replace(/\?&/, '?');
    return `${base}${base.includes('?') ? '&' : '?'}style=paperbirb`;
  }
</script>

<section class={`shadowbox sky-${sky} mode-${activeStyle}`}>
  <header class="sb-top">
    <div>
      <h1>{data.title}</h1>
      <p>
        {#if data.is_yesterday_fallback}
          {data.species.length} recent species (from yesterday)
        {:else}
          {data.species_today} species today
        {/if}
        {#if totalPages > 1}
          · showing {safePage * pageSize + 1}–{Math.min((safePage + 1) * pageSize, data.species.length)} of {data.species.length}
        {/if}
        · tap any bird {data.frame.has_audio !== false ? 'to listen' : 'for details'}
      </p>
    </div>
    <div class="sb-right">
      {#if totalPages > 1}
        <div class="pager">
          <button type="button" onclick={() => stepPage(-1)} aria-label="Previous flock">‹</button>
          <span>{safePage + 1} / {totalPages}</span>
          <button type="button" onclick={() => stepPage(1)} aria-label="Next flock">›</button>
        </div>
      {/if}
      <div class="sb-date">{data.date_label}</div>
    </div>
  </header>

  {#if activeStyle === 'paperbirb'}
    <!-- PAPERBIRB MODE: Cut-Paper Oak Tree -->
    <svg class="sky-svg" viewBox="0 0 1280 800" preserveAspectRatio="xMidYMid slice" aria-hidden="true">
      <defs>
        <filter id="sb-hill-drop" x="-10%" y="-10%" width="120%" height="140%">
          <feDropShadow dx="0" dy="-4" stdDeviation="8" flood-color="#000" flood-opacity="0.22" />
        </filter>
      </defs>
      <rect width="1280" height="800" class="sb-bg" />
      <path d="M -40 820 Q 260 675 610 745 Q 980 810 1320 695 L 1320 820 Z" class="sb-hill-back" />
      <path d="M -40 820 Q 340 725 690 770 Q 1020 815 1320 735 L 1320 820 Z" class="sb-hill" filter="url(#sb-hill-drop)" />
    </svg>

    <div class="tree-stage">
      <svg class="tree-svg" viewBox="0 0 1280 800" preserveAspectRatio="none" aria-hidden="true">
        <defs>
          <filter id="sb-tree-drop" x="-10%" y="-10%" width="120%" height="130%">
            <feDropShadow dx="3" dy="7" stdDeviation="5" flood-color="#000" flood-opacity="0.28" />
          </filter>
        </defs>

        <!-- Unified organic cut-paper canopy silhouette (two layered paper clouds, no Venn edges) -->
        <path
          d="M 100 325 C 80 230, 175 155, 285 168 C 345 92, 485 68, 595 104 C 685 54, 845 68, 920 142 C 1035 128, 1175 190, 1185 305 C 1210 375, 1145 435, 1045 425 C 940 448, 790 432, 650 436 C 510 432, 355 446, 235 426 C 145 432, 82 385, 100 325 Z"
          class="sb-canopy-back"
          filter="url(#sb-tree-drop)"
        />
        <path
          d="M 155 345 C 148 268, 228 212, 330 226 C 398 164, 515 148, 620 176 C 722 140, 856 164, 932 224 C 1028 216, 1126 266, 1126 342 C 1124 398, 1052 426, 956 416 C 842 430, 738 418, 638 422 C 538 418, 422 430, 315 416 C 218 424, 154 395, 155 345 Z"
          class="sb-canopy-front"
        />

        <!-- Central oak trunk smoothly merging into upper bough Y-fork -->
        <path
          d="M 596 810 C 604 680, 610 530, 612 365 C 612 340, 618 322, 640 318 C 662 322, 668 340, 670 365 C 674 530, 682 680, 702 810 Z"
          class="sb-trunk"
          filter="url(#sb-tree-drop)"
        />
        <path
          d="M 624 805 C 628 680, 632 530, 632 375 L 646 375 C 646 530, 648 680, 654 805 Z"
          class="sb-trunk-hl"
        />

        <!-- Upper-left & upper-right boughs -->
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

        <!-- Lower sweeping boughs + center fork -->
        <path
          d="M 625 516 Q 495 524 365 534 Q 250 544 145 560 Q 75 570 28 584 L 34 610 Q 85 596 152 586 Q 258 570 370 562 Q 500 554 625 552 Z"
          class="sb-branch-front"
          filter="url(#sb-tree-drop)"
        />
        <path
          d="M 550 508 Q 640 498 730 510 L 726 538 Q 640 526 554 536 Z"
          class="sb-branch-front"
          filter="url(#sb-tree-drop)"
        />
        <path
          d="M 658 516 Q 785 526 915 538 Q 1030 548 1135 562 Q 1205 572 1252 586 L 1246 612 Q 1195 598 1128 588 Q 1022 574 910 566 Q 780 556 658 552 Z"
          class="sb-branch-front"
          filter="url(#sb-tree-drop)"
        />

        <!-- Cut-paper leaf sprigs along branch tips -->
        <g class="sb-leaf" filter="url(#sb-tree-drop)">
          <path d="M 92 346 Q 58 318 82 300 Q 108 318 98 344 Z" />
          <path d="M 1184 342 Q 1218 314 1194 296 Q 1168 314 1178 340 Z" />
          <path d="M 58 586 Q 26 556 50 538 Q 76 556 66 584 Z" />
          <path d="M 1222 588 Q 1254 558 1230 540 Q 1204 558 1214 586 Z" />
        </g>
      </svg>

      {#key safePage}
        <div class="perches" transition:fade={{ duration: 320 }}>
          {#each birds as sp, i (sp.common_name)}
            {@const slot = SLOTS[i]}
            {@const leftPct = ((slot.cx - slot.sizePx / 2) / STAGE_W) * 100}
            {@const topPct = ((slot.branchY - slot.sizePx * FEET_RATIO) / STAGE_H) * 100}
            {@const widthPct = (slot.sizePx / STAGE_W) * 100}
            <button
              class="perched"
              style:left={`${leftPct.toFixed(2)}%`}
              style:top={`${topPct.toFixed(2)}%`}
              style:width={`${widthPct.toFixed(2)}%`}
              onclick={() => onOpenModal(sp)}
              title={`${sp.common_name} (${sp.count}×)`}
            >
              <div
                class="perched-bird"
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
              <span class="pill">{sp.common_name} · {sp.count}×</span>
            </button>
          {:else}
            <div class="sb-empty">
              <h2>Quiet tree for now</h2>
              <p>Listening to the yard — birds will perch on these branches as they arrive.</p>
            </div>
          {/each}
        </div>
      {/key}
    </div>
  {:else}
    <!-- CLASSIC CUTS (Specimen Collage) / INKY PLATES (Print Wall) / HD PHOTOS (Photo Wall) -->
    {#key `${activeStyle}-${safePage}`}
      <div class={`wall-grid wall-${activeStyle}`} transition:fade={{ duration: 320 }}>
        {#each birds as sp (sp.common_name)}
          <button class="wall-item" onclick={() => onOpenModal(sp)}>
            <div class="wall-art">
              <img
                src={activeStyle === 'classic' ? sp.photo_url : thumbUrl(sp.photo_url, 480)}
                alt={sp.common_name}
                loading="lazy"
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

  :global(body.theme-paper) .shadowbox.mode-classic {
    background: radial-gradient(circle at 50% 45%, #f6f1e4 0%, #e5dcc8 82%);
  }

  .shadowbox.mode-illustrated {
    background: radial-gradient(circle at 50% 45%, #222625 0%, #101314 80%);
  }

  :global(body.theme-paper) .shadowbox.mode-illustrated {
    background: radial-gradient(circle at 50% 45%, #f5efe2 0%, #e6ddcb 82%);
  }

  .sky-svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    z-index: 1;
  }

  .tree-stage {
    position: relative;
    z-index: 3;
    width: min(100vw, 160vh);
    height: min(100vh, 62.5vw);
    flex-shrink: 0;
  }

  .tree-svg {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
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

  :global(body.theme-paper) .sb-bg {
    fill: #f0e8da;
  }
  :global(body.theme-paper) .shadowbox.sky-dawn .sb-bg {
    fill: #f5e2d9;
  }
  :global(body.theme-paper) .shadowbox.sky-golden .sb-bg {
    fill: #f3e0c2;
  }
  :global(body.theme-paper) .shadowbox.sky-twilight .sb-bg {
    fill: #d4d9e8;
  }
  :global(body.theme-paper) .sb-hill-back {
    fill: #e7decb;
  }
  :global(body.theme-paper) .sb-hill {
    fill: #dcd1bc;
  }
  :global(body.theme-paper) .sb-canopy-back {
    fill: #cdd6c4;
  }
  :global(body.theme-paper) .sb-canopy-front {
    fill: #becab3;
  }
  :global(body.theme-paper) .sb-trunk {
    fill: #7d6552;
  }
  :global(body.theme-paper) .sb-trunk-hl {
    fill: #917660;
  }
  :global(body.theme-paper) .sb-branch-back {
    fill: #8c735f;
  }
  :global(body.theme-paper) .sb-branch-front {
    fill: #78604d;
  }
  :global(body.theme-paper) .sb-leaf {
    fill: #5b8a66;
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
  }

  .sb-right {
    display: flex;
    align-items: center;
    gap: 14px;
  }

  .pager {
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

  .perched {
    position: absolute;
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
    z-index: 10;
  }

  .perched-bird {
    width: 100%;
    aspect-ratio: 1 / 1;
    transform-origin: 50% 81.25%;
    filter: drop-shadow(0 8px 14px rgba(0, 0, 0, 0.34));
  }

  .pill {
    margin-top: -6px;
    padding: 3px 10px;
    border-radius: 999px;
    background: var(--glass);
    border: 1px solid var(--glass-border);
    backdrop-filter: blur(8px);
    color: var(--text);
    font-size: 12px;
    font-weight: 700;
    white-space: nowrap;
    max-width: 125%;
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

  @media (max-width: 760px) {
    .shadowbox {
      display: block;
      overflow-y: auto;
    }

    .sb-top {
      position: relative;
      top: auto;
      left: auto;
      right: auto;
      padding: 16px 16px 8px;
      flex-direction: column;
      gap: 4px;
    }

    .tree-stage {
      width: 100%;
      height: auto;
    }

    .tree-svg {
      display: none;
    }

    .perches,
    .wall-grid {
      position: relative;
      inset: auto;
      height: auto;
      display: grid;
      grid-template-columns: repeat(2, minmax(0, 1fr));
      gap: 12px;
      padding: 8px 14px 86px;
    }

    .perched {
      position: static;
      width: 100% !important;
      left: auto !important;
      top: auto !important;
      background: var(--glass);
      border: 1px solid var(--glass-border);
      border-radius: 18px;
      padding: 10px 8px;
    }

    .pill {
      margin-top: 4px;
      max-width: 100%;
    }
  }
</style>
