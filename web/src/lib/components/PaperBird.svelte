<script lang="ts">
  import { onMount } from 'svelte';
  import type { PropsMode, WeatherInfo } from '../types';
  import { anchorTransform, loadPaperCatalog, type PaperCatalog, type PaperPropDef } from '../paperbirb';

  interface Props {
    src: string;
    alt: string;
    speciesName: string;
    propsMode?: PropsMode;
    weather?: WeatherInfo;
    localHour?: number;
    propOffset?: number;
    compact?: boolean;
    hero?: boolean;
    showBackBranch?: boolean;
    medallionFallback?: boolean;
    flip?: boolean;
  }

  let {
    src,
    alt,
    speciesName,
    propsMode = 'fun',
    weather,
    localHour,
    propOffset = 0,
    compact = false,
    hero = false,
    showBackBranch = true,
    medallionFallback = false,
    flip = false
  }: Props = $props();

  const uid = $props.id();
  let catalog = $state<PaperCatalog | null>(null);

  onMount(() => {
    let active = true;
    void loadPaperCatalog().then((c) => {
      if (active && c) catalog = c;
    });
    return () => {
      active = false;
    };
  });

  function hashSeed(input: string): number {
    let h = 2166136261;
    for (let i = 0; i < input.length; i++) {
      h ^= input.charCodeAt(i);
      h = Math.imul(h, 16777619);
    }
    return Math.abs(h);
  }

  let dayKey = $derived.by(() => {
    const d = new Date();
    return `${speciesName.toLowerCase()}-${d.getFullYear()}-${d.getMonth()}-${d.getDate()}`;
  });

  let seed = $derived(hashSeed(dayKey));

  let hasRemoteProps = $derived(Boolean(catalog?.props && catalog.props.length > 0));
  let allowNatural = $derived(propsMode === 'natural' || propsMode === 'fun');
  let allowFun = $derived(propsMode === 'fun' || propsMode === 'fun_only');

  let backProp = $derived.by((): PaperPropDef | null => {
    if (!showBackBranch || !hasRemoteProps || !allowNatural) return null;
    const allBack = (catalog?.props ?? []).filter(
      (p) =>
        p.layer === 'back' &&
        p.category !== 'scenery' &&
        (!p.contexts || p.contexts.includes('portrait'))
    );
    if (allBack.length === 0) return null;
    const arch = catalog?.species_archetypes?.[speciesName.toLowerCase().trim()];
    const matched = arch
      ? allBack.filter((p) => p.compatible_archetypes && p.compatible_archetypes.includes(arch))
      : [];
    const pool = matched.length > 0 ? matched : allBack.filter((p) => !p.compatible_archetypes || p.compatible_archetypes.length === 0);
    if (pool.length === 0) return null;
    return pool[seed % pool.length];
  });

  let notesProp = $derived.by((): PaperPropDef | null => {
    if (!hasRemoteProps || !allowNatural || compact) return null;
    if (seed % 4 !== 0) return null;
    return (catalog?.props ?? []).find((p) => p.slug === 'music-notes') ?? null;
  });

  let frontFunProp = $derived.by((): PaperPropDef | null => {
    if (!hasRemoteProps || !allowFun) return null;
    const ctx = showBackBranch ? 'portrait' : 'shadowbox';
    const allFront = (catalog?.props ?? []).filter(
      (p) =>
        p.layer === 'front' &&
        p.category !== 'natural' &&
        (!p.contexts || p.contexts.includes(ctx))
    );
    if (allFront.length === 0) return null;

    // Tap-to-cycle Photo Booth override lets users playfully step through every front prop
    if (propOffset > 0) {
      return allFront[(seed + propOffset) % allFront.length];
    }

    const cond = (weather?.condition || '').toLowerCase();
    const temp = weather?.temp_f ?? 60;
    const hr = typeof localHour === 'number' ? localHour : new Date().getHours();
    const month = new Date().getMonth(); // 0=Jan .. 11=Dec
    const byTrigger = (t: string) => allFront.filter((p) => p.triggers?.includes(t));

    // Occasional seasonal flair (kept subtle so birds stay varied across a branch)
    if (month === 11 && seed % 5 === 0) {
      const holiday = allFront.filter((p) => /santa|scarf|beanie|winter|earmuff|candy/.test(p.slug));
      if (holiday.length > 0) return holiday[(seed >> 2) % holiday.length];
    }
    if (month === 9 && seed % 5 === 0) {
      const spooky = allFront.filter((p) => /witch|wizard|monocle|top-hat/.test(p.slug));
      if (spooky.length > 0) return spooky[(seed >> 2) % spooky.length];
    }

    if (cond.includes('rain') || cond.includes('shower') || cond.includes('storm')) {
      const rain = byTrigger('rain');
      if (rain.length > 0 && seed % 2 === 0) return rain[(seed >> 1) % rain.length];
    }
    if (weather?.available && (temp <= 42 || cond.includes('snow')) && seed % 3 === 0) {
      const cold = byTrigger('cold');
      if (cold.length > 0) return cold[(seed >> 2) % cold.length];
    }
    if (weather?.available && temp >= 78 && cond.includes('clear') && seed % 3 === 0) {
      const hot = byTrigger('hot');
      if (hot.length > 0) return hot[(seed >> 2) % hot.length];
    }
    if (hr >= 5 && hr < 10 && seed % 4 === 0) {
      const morning = byTrigger('morning');
      if (morning.length > 0) return morning[(seed >> 2) % morning.length];
    }

    const funPool = byTrigger('fun');
    if (funPool.length === 0) return null;
    const slot = (seed >> 3) % (funPool.length + 3);
    return slot < funPool.length ? funPool[slot] : null;
  });

  // Fallback selections when PaperPlume catalog on GitHub does not publish props yet
  let naturalAccent = $derived.by(() => {
    if (!allowNatural) return 'none';
    const pool = ['notes', 'berries', 'acorn', 'blossom'] as const;
    return pool[seed % pool.length];
  });

  let funProp = $derived.by(() => {
    if (!allowFun) return 'none';
    const cond = (weather?.condition || '').toLowerCase();
    const temp = weather?.temp_f ?? 60;
    const hr = new Date().getHours();

    if (cond.includes('rain') || cond.includes('shower') || cond.includes('storm')) {
      return 'umbrella';
    }
    if (weather?.available && (temp <= 42 || cond.includes('snow'))) {
      return seed % 2 === 0 ? 'scarf' : 'beanie';
    }
    if (weather?.available && temp >= 78 && cond.includes('clear')) {
      return 'sunglasses';
    }
    if (hr >= 5 && hr < 10 && seed % 3 === 0) {
      return 'coffee';
    }
    const pool = ['scarf', 'beret', 'coffee', 'sunglasses', 'beanie', 'none'] as const;
    return pool[(seed >> 3) % pool.length];
  });

  let imgEl = $state<HTMLImageElement | null>(null);
  let loadedSrc = $state('');
  let loadedIsSvg = $state(false);
  let loadedIsPortraitPlate = $state(false);
  let isPaperSvg = $derived(loadedSrc === src && loadedIsSvg);
  let isPortraitPlate = $derived(loadedSrc === src && loadedIsPortraitPlate);
  let showProps = $derived(propsMode !== 'off' && isPaperSvg);

  function syncImgKind(img: HTMLImageElement, forSrc: string) {
    // Canonical PaperBIRB SVGs are exact 512x512 square cutouts; Inky-Bird plates are portrait (h > w).
    loadedSrc = forSrc;
    loadedIsSvg = img.naturalWidth === 512 && img.naturalHeight === 512;
    loadedIsPortraitPlate = !loadedIsSvg && img.naturalHeight > img.naturalWidth;
  }

  import { handleBirdImgError } from '../api';

  function hideBrokenProp(e: Event) {
    const el = e.currentTarget as HTMLImageElement | null;
    if (el) el.style.display = 'none';
  }

  function handleLoad(e: Event) {
    syncImgKind(e.currentTarget as HTMLImageElement, src);
  }

  $effect(() => {
    const currentSrc = src;
    if (imgEl && imgEl.complete && imgEl.naturalWidth > 0) {
      syncImgKind(imgEl, currentSrc);
    }
  });
</script>

<div class="paper-bird" class:compact class:hero class:is-svg={isPaperSvg} class:is-plate={isPortraitPlate}>
  <div class="stage" class:flip>
    {#if showProps && showBackBranch}
    {#if hasRemoteProps}
      {#if backProp}
        <img
          class="layer back"
          src={`/api/paperbirb/prop/${backProp.slug}.svg`}
          alt=""
          aria-hidden="true"
          style:transform={anchorTransform(catalog, speciesName, backProp.anchor)}
          onerror={hideBrokenProp}
        />
      {/if}
    {:else}
      <!-- Fallback inline back layer until PaperPlume props/ are pushed -->
      <svg class="layer back" viewBox="0 0 512 512" aria-hidden="true">
        <defs>
          <filter id={`pb-shadow-${uid}`} x="-15%" y="-15%" width="135%" height="135%">
            <feDropShadow dx="2" dy="4" stdDeviation="3" flood-color="#000" flood-opacity="0.28" />
          </filter>
        </defs>
        <path
          d="M 88 426 Q 240 404 426 420 L 422 438 Q 240 422 84 442 Z"
          fill="#6D5543"
          filter={`url(#pb-shadow-${uid})`}
        />
        <path d="M 118 424 Q 82 396 106 376 Q 134 394 126 422 Z" fill="#4D7C5A" filter={`url(#pb-shadow-${uid})`} />
        <path d="M 382 418 Q 416 388 434 406 Q 412 430 384 424 Z" fill="#3D6B4A" filter={`url(#pb-shadow-${uid})`} />
        {#if naturalAccent === 'berries'}
          <circle cx="134" cy="406" r="8" fill="#D9382E" filter={`url(#pb-shadow-${uid})`} />
          <circle cx="148" cy="414" r="7" fill="#B82920" filter={`url(#pb-shadow-${uid})`} />
          <circle cx="122" cy="416" r="6.5" fill="#E03C31" filter={`url(#pb-shadow-${uid})`} />
        {:else if naturalAccent === 'acorn'}
          <g transform="translate(342 384)" filter={`url(#pb-shadow-${uid})`}>
            <ellipse cx="14" cy="22" rx="11" ry="13" fill="#B87A44" />
            <path d="M 2 14 Q 14 4 26 14 L 24 20 Q 14 15 4 20 Z" fill="#6E4726" />
            <line x1="14" y1="7" x2="17" y2="1" stroke="#5A391E" stroke-width="3" stroke-linecap="round" />
          </g>
        {:else if naturalAccent === 'blossom'}
          <g transform="translate(128 398)" filter={`url(#pb-shadow-${uid})`}>
            <circle cx="0" cy="-9" r="7" fill="#F9A8D4" />
            <circle cx="9" cy="-2" r="7" fill="#F472B6" />
            <circle cx="5" cy="8" r="7" fill="#F9A8D4" />
            <circle cx="-5" cy="8" r="7" fill="#F472B6" />
            <circle cx="-9" cy="-2" r="7" fill="#F9A8D4" />
            <circle cx="0" cy="1" r="5" fill="#FACC15" />
          </g>
        {/if}
      </svg>
    {/if}
  {/if}

  <!-- Middle layer: canonical PaperBIRB SVG bird (or fallback photo/plate/medallion) -->
  <img
    bind:this={imgEl}
    class="bird-img"
    class:cover-fallback={!isPaperSvg && !isPortraitPlate && !medallionFallback}
    class:plate-fallback={isPortraitPlate && !medallionFallback}
    class:medallion-fallback={!isPaperSvg && medallionFallback}
    {src}
    {alt}
    loading="lazy"
    onload={handleLoad}
    onerror={handleBirdImgError}
  />

  {#if showProps}
    {#if hasRemoteProps}
      {#if notesProp}
        <img
          class="layer front"
          src={`/api/paperbirb/prop/${notesProp.slug}.svg`}
          alt=""
          aria-hidden="true"
          style:transform={anchorTransform(catalog, speciesName, notesProp.anchor)}
          onerror={hideBrokenProp}
        />
      {/if}
      {#if frontFunProp}
        <img
          class="layer front"
          src={`/api/paperbirb/prop/${frontFunProp.slug}.svg`}
          alt=""
          aria-hidden="true"
          style:transform={anchorTransform(catalog, speciesName, frontFunProp.anchor)}
          onerror={hideBrokenProp}
        />
      {/if}
    {:else}
      <!-- Fallback inline front layer until PaperPlume props/ are pushed -->
      <svg class="layer front" viewBox="0 0 512 512" aria-hidden="true">
        <defs>
          <filter id={`pf-shadow-${uid}`} x="-20%" y="-20%" width="140%" height="140%">
            <feDropShadow dx="2" dy="3" stdDeviation="2.5" flood-color="#000" flood-opacity="0.3" />
          </filter>
        </defs>

        {#if naturalAccent === 'notes' && !compact}
          <g fill="#4ADE80" filter={`url(#pf-shadow-${uid})`} opacity="0.95">
            <circle cx="136" cy="206" r="7" />
            <rect x="141" y="176" width="4" height="30" rx="2" />
            <path d="M 141 176 L 164 170 L 164 177 L 141 183 Z" />
            <circle cx="159" cy="198" r="6.5" />
            <rect x="161" y="170" width="4" height="28" rx="2" />
            <circle cx="106" cy="240" r="5.5" />
            <rect x="110" y="218" width="3.5" height="22" rx="1.5" />
            <path d="M 110 218 L 122 214 L 122 220 L 110 224 Z" />
          </g>
        {/if}

        {#if funProp === 'scarf'}
          <g filter={`url(#pf-shadow-${uid})`}>
            <path d="M 192 268 Q 244 290 302 266 L 296 286 Q 244 308 190 286 Z" fill="#D9382E" />
            <path d="M 212 276 L 222 278 L 220 293 L 210 291 Z" fill="#F5C451" />
            <path d="M 248 282 L 258 282 L 258 297 L 248 297 Z" fill="#F5C451" />
            <path d="M 196 282 L 178 334 L 200 338 L 214 288 Z" fill="#B82920" />
          </g>
        {:else if funProp === 'beanie'}
          <g filter={`url(#pf-shadow-${uid})`}>
            <circle cx="256" cy="138" r="10" fill="#F4EFE6" />
            <path d="M 208 186 C 212 146, 292 142, 300 184 Z" fill="#2563EB" />
            <rect x="204" y="178" width="100" height="17" rx="8" fill="#EAB308" />
          </g>
        {:else if funProp === 'beret'}
          <g filter={`url(#pf-shadow-${uid})`}>
            <path d="M 198 176 C 204 142, 286 136, 306 168 C 312 178, 294 186, 250 184 C 218 184, 196 184, 198 176 Z" fill="#8B2635" />
            <path d="M 250 144 L 256 132" stroke="#5E1722" stroke-width="5" stroke-linecap="round" />
          </g>
        {:else if funProp === 'sunglasses'}
          <g filter={`url(#pf-shadow-${uid})`}>
            <rect x="210" y="222" width="34" height="20" rx="6" fill="#18181B" />
            <path d="M 216 226 L 226 226 L 220 238 L 214 238 Z" fill="#38BDF8" opacity="0.45" />
            <line x1="244" y1="229" x2="274" y2="225" stroke="#18181B" stroke-width="4" stroke-linecap="round" />
          </g>
        {:else if funProp === 'umbrella'}
          <g filter={`url(#pf-shadow-${uid})`}>
            <line x1="262" y1="112" x2="262" y2="262" stroke="#5A4636" stroke-width="5" stroke-linecap="round" />
            <path d="M 164 134 C 174 74, 350 74, 360 134 Q 312 118 262 134 Q 212 118 164 134 Z" fill="#E03C31" />
            <path d="M 224 128 C 232 82, 292 82, 300 128 Q 262 118 224 128 Z" fill="#F4EFE6" />
            <circle cx="136" cy="170" r="4" fill="#60A5FA" />
            <circle cx="384" cy="186" r="4" fill="#60A5FA" />
            <circle cx="150" cy="212" r="3.5" fill="#60A5FA" />
          </g>
        {:else if funProp === 'coffee'}
          <g transform="translate(132 368)" filter={`url(#pf-shadow-${uid})`}>
            <path d="M 10 -6 Q 6 -16 12 -24" stroke="#E5E0D5" stroke-width="3" fill="none" stroke-linecap="round" opacity="0.7" />
            <path d="M 22 -8 Q 18 -18 24 -26" stroke="#E5E0D5" stroke-width="3" fill="none" stroke-linecap="round" opacity="0.7" />
            <rect x="0" y="0" width="32" height="36" rx="6" fill="#F4EFE6" />
            <path d="M 32 7 C 44 7, 44 26, 32 26" stroke="#F4EFE6" stroke-width="5" fill="none" />
            <rect x="4" y="10" width="24" height="10" rx="2" fill="#D97736" />
          </g>
        {/if}
      </svg>
    {/if}
  {/if}
  </div>
</div>

<style>
  .paper-bird {
    position: relative;
    width: 100%;
    height: 100%;
    box-sizing: border-box;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .paper-bird.hero.is-svg {
    padding: 46px 0 130px;
  }

  .paper-bird.hero.is-plate {
    padding: 44px 24px 116px;
    background: radial-gradient(circle at 50% 45%, #232826 0%, #0f1213 78%);
  }

  :global(body.theme-paper) .paper-bird.hero.is-plate,
  :global([data-frame-theme='light']) .paper-bird.hero.is-plate,
  :global([data-frame-theme='paper']) .paper-bird.hero.is-plate,
  :global([data-frame-theme='sage']) .paper-bird.hero.is-plate {
    background: radial-gradient(circle at 50% 45%, #f5efe2 0%, #e5dcc9 80%);
  }

  .bird-img.plate-fallback {
    object-fit: contain;
    object-position: center;
    border-radius: 6px;
    filter: drop-shadow(0 18px 42px rgba(0, 0, 0, 0.55));
  }

  .stage {
    position: relative;
    width: 100%;
    height: 100%;
  }

  .stage.flip {
    transform: scaleX(-1);
  }

  .bird-img,
  .layer {
    position: absolute;
    inset: 0;
    width: 100%;
    height: 100%;
    object-fit: contain;
    object-position: center;
    pointer-events: none;
  }

  .bird-img.cover-fallback {
    object-fit: cover;
    object-position: center 22%;
  }

  .bird-img.medallion-fallback {
    inset: 14%;
    width: 72%;
    height: 72%;
    object-fit: cover;
    object-position: center 22%;
    border-radius: 50%;
    border: 4px solid rgba(244, 239, 230, 0.86);
    box-shadow: 0 8px 18px rgba(0, 0, 0, 0.42);
  }

  .layer.back {
    z-index: 1;
  }
  .bird-img {
    z-index: 2;
  }
  .layer.front {
    z-index: 3;
  }
</style>
