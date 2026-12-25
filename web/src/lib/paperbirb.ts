import type { WeatherInfo } from './types';

export type PaperActivity = 'diurnal' | 'nocturnal' | 'crepuscular';

export interface PaperPropDef {
  slug: string;
  name: string;
  layer: 'back' | 'front';
  category: string;
  anchor: string;
  contexts?: string[];
  triggers?: string[];
  compatible_archetypes?: string[];
  zones?: string[];
  biomes?: string[];
  regions?: string[];
  surface_y?: number;
  file: string;
}

export interface PaperCatalog {
  schema_version?: number;
  canonical_anchors: Record<string, [number, number]>;
  species_anchors: Record<string, Record<string, [number, number]>>;
  species_scales?: Record<string, number>;
  species_archetypes?: Record<string, string>;
  species_maori_names?: Record<string, string>;
  species_zones?: Record<string, string[]>;
  species_biomes?: Record<string, string[]>;
  species_activity?: Record<string, PaperActivity | string>;
  species_regions?: Record<string, string[]>;
  props: PaperPropDef[];
}

export interface RawPaperCatalogSpecies {
  slug?: string;
  common_name?: string;
  maori_name?: string;
  scientific_name?: string;
  relative_scale?: number;
  anchors?: Record<string, [number, number]>;
  archetype?: string;
  zones?: string[];
  biomes?: string[];
  activity?: string;
  regions?: string[];
}

export interface RawPaperCatalog {
  schema_version?: number;
  canonical_anchors?: Record<string, [number, number]>;
  species?: RawPaperCatalogSpecies[];
  props?: PaperPropDef[];
}

export const DEFAULT_FEET_ANCHOR: [number, number] = [265, 416];

export function projectRawPaperCatalog(idx: RawPaperCatalog): PaperCatalog {
  const species_anchors: Record<string, Record<string, [number, number]>> = {};
  const species_scales: Record<string, number> = {};
  const species_archetypes: Record<string, string> = {};
  const species_maori_names: Record<string, string> = {};
  const species_zones: Record<string, string[]> = {};
  const species_biomes: Record<string, string[]> = {};
  const species_activity: Record<string, string> = {};
  const species_regions: Record<string, string[]> = {};

  for (const sp of idx.species ?? []) {
    const maori = (sp.maori_name || '').trim();
    const commonKey = (sp.common_name || '').toLowerCase().trim();
    if (commonKey && maori) {
      species_maori_names[commonKey] = maori;
    }
    const activity = (sp.activity || '').trim();
    for (const rawKey of [sp.common_name, sp.maori_name, sp.scientific_name]) {
      const k = (rawKey || '').toLowerCase().trim();
      if (!k) continue;
      if (sp.anchors) species_anchors[k] = sp.anchors;
      if (sp.relative_scale && sp.relative_scale > 0) species_scales[k] = sp.relative_scale;
      if (sp.archetype) species_archetypes[k] = sp.archetype;
      if (Array.isArray(sp.zones) && sp.zones.length > 0) species_zones[k] = [...sp.zones];
      if (Array.isArray(sp.biomes) && sp.biomes.length > 0) species_biomes[k] = [...sp.biomes];
      if (activity) species_activity[k] = activity;
      if (Array.isArray(sp.regions) && sp.regions.length > 0) species_regions[k] = [...sp.regions];
    }
  }

  const props: PaperPropDef[] = (idx.props ?? []).map((p) => ({
    ...p,
    triggers: Array.isArray(p.triggers) ? p.triggers : []
  }));

  const out: PaperCatalog = {
    canonical_anchors: idx.canonical_anchors ?? {},
    species_anchors,
    species_scales,
    species_archetypes,
    species_maori_names,
    species_zones,
    species_biomes,
    species_activity,
    species_regions,
    props
  };
  if (typeof idx.schema_version === 'number' && idx.schema_version > 0) {
    out.schema_version = idx.schema_version;
  }
  return out;
}

let cachedCatalog: PaperCatalog | null = null;
let inflight: Promise<PaperCatalog | null> | null = null;

export function loadPaperCatalog(): Promise<PaperCatalog | null> {
  if (cachedCatalog) return Promise.resolve(cachedCatalog);
  if (inflight) return inflight;
  inflight = fetch('/api/paperbirb/catalog')
    .then((res) => (res.ok ? (res.json() as Promise<PaperCatalog>) : null))
    .then((data) => {
      if (data) cachedCatalog = data;
      return data;
    })
    .catch(() => null)
    .finally(() => {
      inflight = null;
    });
  return inflight;
}

export function anchorTransform(
  catalog: PaperCatalog | null,
  speciesName: string,
  anchor: string
): string | undefined {
  if (!catalog || !anchor || anchor === 'none') return undefined;
  const canonical = catalog.canonical_anchors?.[anchor];
  const spAnchors = catalog.species_anchors?.[speciesName.toLowerCase().trim()];
  const actual = spAnchors?.[anchor];
  if (!canonical || !actual) return undefined;
  const dx = actual[0] - canonical[0];
  const dy = actual[1] - canonical[1];
  if (dx === 0 && dy === 0) return undefined;
  return `translate(${(dx / 5.12).toFixed(2)}%, ${(dy / 5.12).toFixed(2)}%)`;
}

export function speciesFeetAnchor(catalog: PaperCatalog | null, speciesName: string): [number, number] {
  const spKey = speciesName.toLowerCase().trim();
  const spFeet = catalog?.species_anchors?.[spKey]?.feet;
  if (Array.isArray(spFeet) && spFeet.length === 2 && Number.isFinite(spFeet[0]) && Number.isFinite(spFeet[1])) {
    return spFeet;
  }
  const canonical = catalog?.canonical_anchors?.feet;
  if (Array.isArray(canonical) && canonical.length === 2 && Number.isFinite(canonical[0]) && Number.isFinite(canonical[1])) {
    return canonical;
  }
  return DEFAULT_FEET_ANCHOR;
}

// Maps PaperBIRB relative_scale (~0.42..1.0) into a tasteful perch multiplier (0.80..1.20)
// so smaller songbirds look petite next to crows/herons while staying crisp and legible.
export function speciesScale(catalog: PaperCatalog | null, speciesName: string): number {
  const raw = catalog?.species_scales?.[speciesName.toLowerCase().trim()];
  if (!raw || raw <= 0) return 1;
  const clamped = Math.max(0.4, Math.min(1.0, raw));
  return Number((0.8 + ((clamped - 0.4) / 0.6) * 0.4).toFixed(3));
}

export function isNewZealandTimezone(timezone?: string): boolean {
  const tz = (timezone || '').trim().toLowerCase();
  return tz === 'pacific/auckland' || tz === 'pacific/chatham' || tz === 'nz';
}

// Returns the Maori vernacular name when available for New Zealand stations (e.g. "Kererū (New Zealand Pigeon)").
export function displaySpeciesName(
  catalog: PaperCatalog | null,
  commonName: string,
  timezone?: string
): string {
  if (!commonName || !isNewZealandTimezone(timezone)) return commonName;
  const maori = catalog?.species_maori_names?.[commonName.toLowerCase().trim()];
  if (!maori || maori.toLowerCase() === commonName.toLowerCase().trim()) return commonName;
  return `${maori} (${commonName})`;
}

export interface PortraitPropContext {
  weather?: WeatherInfo;
  localHour?: number;
  month?: number;
}

function listOverlap(propValues: string[] | undefined, speciesValues: string[] | undefined): boolean {
  if (!propValues || propValues.length === 0) return true;
  if (!speciesValues || speciesValues.length === 0) return false;
  return propValues.some((v) => speciesValues.includes(v));
}

function seasonForMonth(month: number): 'winter' | 'spring' | 'summer' | 'autumn' {
  if (month === 11 || month <= 1) return 'winter';
  if (month <= 4) return 'spring';
  if (month <= 7) return 'summer';
  return 'autumn';
}

/**
 * Selects a portrait back perch for a species, keeping `category === "backdrop"`
 * (`bg-*`), `scenery`, and `scene` props strictly separated so birds never float midair.
 *
 * In v2 catalogs (species has `zones`), walks `species.zones` in priority order and
 * filters by `regions`, `biomes`, `activity`, and weather/season `triggers`.
 * Falls back to v1 `compatible_archetypes` only when the species has no `zones`.
 */
export function selectPortraitBackProp(
  catalog: PaperCatalog | null,
  speciesName: string,
  seed: number,
  ctx: PortraitPropContext = {}
): PaperPropDef | null {
  const allPerches = (catalog?.props ?? []).filter(
    (p) =>
      p.layer === 'back' &&
      p.category !== 'scenery' &&
      p.category !== 'scene' &&
      p.category !== 'backdrop' &&
      (!p.contexts || p.contexts.includes('portrait'))
  );
  if (allPerches.length === 0) return null;

  const spKey = speciesName.toLowerCase().trim();
  const spZones = catalog?.species_zones?.[spKey];

  if (Array.isArray(spZones) && spZones.length > 0) {
    const spBiomes = catalog?.species_biomes?.[spKey];
    const spRegions = catalog?.species_regions?.[spKey];
    const spActivity = (catalog?.species_activity?.[spKey] || '').toLowerCase();
    const cond = (ctx.weather?.condition || '').toLowerCase();
    const temp = ctx.weather?.temp_f;
    const isSnowy = cond.includes('snow') || (ctx.weather?.available === true && typeof temp === 'number' && temp <= 35);
    const isRainy = cond.includes('rain') || cond.includes('shower') || cond.includes('storm');
    const isHot = ctx.weather?.available === true && typeof temp === 'number' && temp >= 78;
    const hr = typeof ctx.localHour === 'number' ? ctx.localHour : 12;
    const isNightHour = hr >= 20 || hr < 5;
    const isNocturnal = spActivity === 'nocturnal' || spActivity === 'crepuscular';
    const season = seasonForMonth(typeof ctx.month === 'number' ? ctx.month : new Date().getMonth());

    for (const zone of spZones) {
      let candidates = allPerches.filter((p) => p.zones?.includes(zone));
      if (candidates.length === 0) continue;

      // Filter by region (empty/missing prop.regions means universal/global)
      const regionCompatible = candidates.filter((p) => listOverlap(p.regions, spRegions));
      if (regionCompatible.length > 0) {
        candidates = regionCompatible;
      } else {
        const universalRegion = candidates.filter((p) => !p.regions || p.regions.length === 0);
        if (universalRegion.length > 0) candidates = universalRegion;
      }

      // Filter by biome (empty/missing prop.biomes means universal/global)
      const biomeCompatible = candidates.filter((p) => listOverlap(p.biomes, spBiomes));
      if (biomeCompatible.length > 0) {
        candidates = biomeCompatible;
      } else {
        const universalBiome = candidates.filter((p) => !p.biomes || p.biomes.length === 0);
        if (universalBiome.length > 0) candidates = universalBiome;
      }

      // Filter out props whose triggers clash with activity or weather
      const triggerCompatible = candidates.filter((p) => {
        const tr = p.triggers ?? [];
        const nightOnly = (tr.includes('night') || tr.includes('evening')) && !tr.includes('natural');
        if (nightOnly && !isNocturnal && !isNightHour) return false;
        const snowOnly = tr.includes('snow') && !tr.includes('natural');
        if (snowOnly && !isSnowy && season !== 'winter') return false;
        return true;
      });
      if (triggerCompatible.length > 0) {
        candidates = triggerCompatible;
      }

      // Prefer biome-specific matches when available alongside universal props
      if (spBiomes && spBiomes.length > 0) {
        const specificBiome = candidates.filter(
          (p) => p.biomes && p.biomes.length > 0 && p.biomes.some((b) => spBiomes.includes(b))
        );
        if (specificBiome.length > 0) {
          candidates = specificBiome;
        }
      }

      // Prefer activity/weather-triggered props when active
      if (isNocturnal) {
        const nightMatches = candidates.filter((p) => p.triggers?.includes('night') || p.triggers?.includes('evening'));
        if (nightMatches.length > 0) candidates = nightMatches;
      } else if (isSnowy) {
        const snowMatches = candidates.filter((p) => p.triggers?.includes('snow'));
        if (snowMatches.length > 0) candidates = snowMatches;
      } else if (isRainy) {
        const rainMatches = candidates.filter((p) => p.triggers?.includes('rain'));
        if (rainMatches.length > 0) candidates = rainMatches;
      } else if (isHot) {
        const hotMatches = candidates.filter((p) => p.triggers?.includes('hot'));
        if (hotMatches.length > 0) candidates = hotMatches;
      }

      if (candidates.length > 0) {
        return candidates[Math.abs(seed) % candidates.length];
      }
    }

    const fallbackUniversal = allPerches.filter(
      (p) => (!p.zones || p.zones.length === 0) && (!p.regions || p.regions.length === 0)
    );
    const fallbackPool = fallbackUniversal.length > 0 ? fallbackUniversal : allPerches;
    return fallbackPool[Math.abs(seed) % fallbackPool.length];
  }

  // v1 catalog fallback: match by compatible_archetypes
  const arch = catalog?.species_archetypes?.[spKey];
  const matched = arch
    ? allPerches.filter((p) => p.compatible_archetypes && p.compatible_archetypes.includes(arch))
    : [];
  const pool =
    matched.length > 0
      ? matched
      : allPerches.filter((p) => !p.compatible_archetypes || p.compatible_archetypes.length === 0);
  if (pool.length === 0) return null;
  return pool[Math.abs(seed) % pool.length];
}

export type ShadowboxZone = 'canopy' | 'trunk' | 'ground' | 'shore' | 'water';
export type ShadowboxHabitatKind = 'pond' | 'coast' | 'ice' | 'log' | null;

export interface ShadowboxPlacement {
  speciesName: string;
  zone: ShadowboxZone;
  leftPct: number;
  topPct: number;
  widthPct: number;
  flip: boolean;
  transformOrigin: string;
  cx: number;
  anchorY: number;
  sizePx: number;
}

export interface ShadowboxLayoutOptions {
  /** Minimum stage-unit clearance required from baseSurfaceY (bird feet) to treeH. */
  minBaseFeetClearancePx?: number;
}

export interface ShadowboxLayoutResult {
  tierCount: number;
  baseTreeH: number;
  contentStageH: number;
  sceneProp: PaperPropDef | null;
  habitatKind: ShadowboxHabitatKind;
  baseSurfaceY: number;
  hasLeftWaterPool: boolean;
  hasLeftBaseBirds: boolean;
  hasRightBaseBirds: boolean;
  sceneBandHeightPx: number;
  sceneBandBottomPx: number;
  groundLiftPx: number;
  placements: Map<string, ShadowboxPlacement>;
}

const SB_STAGE_W = 1280;
const SB_TIER_STEP = 235;
export const SB_SCENE_BAND_H = 220;

const BASE_ZONE_SET = new Set(['ground', 'shore', 'water']);

function buildCanopySlots(tierCount: number): Array<{ cx: number; anchorY: number; sizePx: number; flip: boolean }> {
  const out = [
    // Tier 0: Upper canopy boughs (4 perches)
    { cx: 215, anchorY: 322, sizePx: 210, flip: false },
    { cx: 475, anchorY: 306, sizePx: 210, flip: false },
    { cx: 810, anchorY: 298, sizePx: 210, flip: true },
    { cx: 1075, anchorY: 318, sizePx: 210, flip: true }
  ];
  for (let t = 1; t < tierCount; t++) {
    const baseY = 540 + (t - 1) * SB_TIER_STEP;
    const sway = t % 2 === 1 ? 0 : 10;
    out.push(
      { cx: 175, anchorY: baseY + 20 - sway, sizePx: 204, flip: false },
      { cx: 445, anchorY: baseY - 2 + sway, sizePx: 204, flip: false },
      { cx: 835, anchorY: baseY - 2 - sway, sizePx: 204, flip: true },
      { cx: 1105, anchorY: baseY + 20 + sway, sizePx: 204, flip: true }
    );
  }
  return out;
}

// Trunk slots sit on the right/left bark edges well below the squirrel knot at (640, 438).
function buildTrunkSlots(tierCount: number): Array<{ barkX: number; anchorY: number; sizePx: number; flip: boolean }> {
  const out = [
    { barkX: 676, anchorY: 645, sizePx: 192, flip: false },
    { barkX: 604, anchorY: 695, sizePx: 192, flip: true }
  ];
  for (let t = 2; t < tierCount; t++) {
    const baseY = 540 + (t - 1) * SB_TIER_STEP;
    out.push(
      { barkX: 678, anchorY: baseY + 105, sizePx: 192, flip: false },
      { barkX: 602, anchorY: baseY + 150, sizePx: 192, flip: true }
    );
  }
  return out;
}

// Base habitat slots stay strictly clear of the draggable acorn at left: 15.2% (x ~ 195..241)
// and clear of the rooted central oak trunk (x ~ 552..732).
// Right cove (x ~ 742..1194) cradles water/shore habitats; left glade (x ~ 264..544) holds forest-floor ground birds.
function buildWaterCoveSlots(count: number): Array<{ cx: number; sizePx: number; flip: boolean; side: 'right' | 'left' }> {
  if (count <= 1) {
    return [{ cx: 964, sizePx: 196, flip: false, side: 'right' }];
  }
  if (count === 2) {
    return [
      { cx: 866, sizePx: 192, flip: true, side: 'right' },
      { cx: 1066, sizePx: 192, flip: false, side: 'right' }
    ];
  }
  const rightThree: Array<{ cx: number; sizePx: number; flip: boolean; side: 'right' | 'left' }> = [
    { cx: 820, sizePx: 184, flip: true, side: 'right' },
    { cx: 966, sizePx: 184, flip: false, side: 'right' },
    { cx: 1112, sizePx: 184, flip: false, side: 'right' }
  ];
  if (count === 3) return rightThree;
  if (count === 4) {
    return [...rightThree, { cx: 412, sizePx: 188, flip: true, side: 'left' }];
  }
  return [
    ...rightThree,
    { cx: 356, sizePx: 182, flip: true, side: 'left' },
    { cx: 496, sizePx: 182, flip: false, side: 'left' }
  ];
}

function buildGroundGladeSlots(
  groundCount: number,
  rightCoveOccupied: boolean
): Array<{ cx: number; sizePx: number; flip: boolean; side: 'left' | 'right' }> {
  if (groundCount <= 0) return [];
  if (groundCount === 1) {
    return [{ cx: 416, sizePx: 192, flip: true, side: 'left' }];
  }
  const leftTwo: Array<{ cx: number; sizePx: number; flip: boolean; side: 'left' | 'right' }> = [
    { cx: 356, sizePx: 184, flip: true, side: 'left' },
    { cx: 500, sizePx: 184, flip: false, side: 'left' }
  ];
  if (groundCount === 2 || rightCoveOccupied) {
    return leftTwo;
  }
  return [
    ...leftTwo,
    { cx: 876, sizePx: 188, flip: true, side: 'right' },
    { cx: 1064, sizePx: 188, flip: false, side: 'right' }
  ];
}

const MAX_BASE_SLOTS = 5;

export function selectShadowboxScene(
  catalog: PaperCatalog | null,
  speciesNames: string[]
): PaperPropDef | null {
  const sceneProps = (catalog?.props ?? []).filter(
    (p) => p.category === 'scene' && (!p.contexts || p.contexts.includes('shadowbox'))
  );
  if (sceneProps.length === 0 || speciesNames.length === 0) return null;

  const baseSpecies = speciesNames
    .map((name) => {
      const k = name.toLowerCase().trim();
      const zones = catalog?.species_zones?.[k] ?? [];
      const primaryIsBase = zones.length > 0 && BASE_ZONE_SET.has(zones[0]);
      const anyBase = zones.some((z) => BASE_ZONE_SET.has(z));
      return {
        key: k,
        zones,
        biomes: catalog?.species_biomes?.[k] ?? [],
        regions: catalog?.species_regions?.[k] ?? [],
        primaryIsBase,
        anyBase
      };
    })
    .filter((s) => s.primaryIsBase);

  if (baseSpecies.length === 0) return null;

  let best: PaperPropDef | null = null;
  let bestScore = 0;

  for (const prop of sceneProps) {
    let score = 0;
    for (const sp of baseSpecies) {
      const propZones = prop.zones ?? [];
      const zoneOverlap =
        propZones.length === 0 || sp.zones.some((z) => BASE_ZONE_SET.has(z) && propZones.includes(z));
      if (!zoneOverlap) continue;

      if (prop.regions && prop.regions.length > 0 && sp.regions.length > 0) {
        if (!prop.regions.some((r) => sp.regions.includes(r))) continue;
      }

      if (prop.biomes && prop.biomes.length > 0) {
        if (sp.biomes.length > 0 && !prop.biomes.some((b) => sp.biomes.includes(b))) {
          continue;
        }
        score += sp.biomes.length > 0 ? 4 : 1;
      } else {
        score += 1;
      }

      if (propZones.includes(sp.zones[0])) {
        score += 3;
      } else {
        score += 1;
      }
    }
    if (score > bestScore) {
      bestScore = score;
      best = prop;
    }
  }

  return best;
}

export function computeShadowboxLayout(
  catalog: PaperCatalog | null,
  speciesNames: string[],
  minViewportTreeH = 800,
  options: ShadowboxLayoutOptions = {}
): ShadowboxLayoutResult {
  const sceneProp = selectShadowboxScene(catalog, speciesNames);

  // First pass: assign each bird to a zone bucket (canopy / trunk / base) walking species.zones in priority order.
  type PendingAssignment = { name: string; zone: ShadowboxZone };
  const assignments: PendingAssignment[] = [];

  let canopyCount = 0;
  let trunkCount = 0;
  let waterShoreCount = 0;
  let groundCount = 0;

  // Estimate initial trunk capacity (grows if canopy tiers grow).
  const initialCanopyEstimate = Math.max(2, Math.ceil(speciesNames.length / 4));
  const maxTrunkSlots = buildTrunkSlots(initialCanopyEstimate).length;
  const maxBaseSlots = MAX_BASE_SLOTS;

  for (const name of speciesNames) {
    const spKey = name.toLowerCase().trim();
    const rawZones = catalog?.species_zones?.[spKey];
    const zones = Array.isArray(rawZones) && rawZones.length > 0 ? rawZones : ['canopy'];

    let chosen: ShadowboxZone | null = null;
    for (const z of zones) {
      if (z === 'canopy' || z === 'air') {
        chosen = 'canopy';
        canopyCount++;
        break;
      }
      if (z === 'trunk') {
        if (trunkCount < maxTrunkSlots) {
          chosen = 'trunk';
          trunkCount++;
          break;
        }
        continue;
      }
      if (z === 'water' || z === 'shore') {
        if (waterShoreCount + groundCount < maxBaseSlots) {
          chosen = z;
          waterShoreCount++;
          break;
        }
        continue;
      }
      if (z === 'ground') {
        const groundCap = waterShoreCount > 0 ? 2 : 4;
        if (groundCount < groundCap && waterShoreCount + groundCount < maxBaseSlots) {
          chosen = 'ground';
          groundCount++;
          break;
        }
        continue;
      }
    }
    if (!chosen) {
      chosen = 'canopy';
      canopyCount++;
    }
    assignments.push({ name, zone: chosen });
  }

  const baseCount = waterShoreCount + groundCount;
  const tierCount = Math.max(2, Math.ceil(canopyCount / 4));
  const canopySlots = buildCanopySlots(tierCount);
  const trunkSlots = buildTrunkSlots(tierCount);

  const minFeetClearance = Math.max(96, Math.round(options.minBaseFeetClearancePx ?? 96));
  const minBaseFromCanopy = 345 + tierCount * SB_TIER_STEP;
  const contentStageH =
    baseCount > 0 ? minBaseFromCanopy : 388 + tierCount * SB_TIER_STEP;
  const baseTreeH = Math.max(800, contentStageH + minFeetClearance);
  const treeH = Math.max(baseTreeH, minViewportTreeH);

  let sceneBandBottomPx = Math.max(0, minFeetClearance - 72);
  let baseSurfaceY = treeH - minFeetClearance;
  if (
    sceneProp &&
    typeof sceneProp.surface_y === 'number' &&
    sceneProp.surface_y >= 0 &&
    sceneProp.surface_y <= 1
  ) {
    const surfaceAboveBandBottom = (1 - sceneProp.surface_y) * SB_SCENE_BAND_H;
    sceneBandBottomPx = Math.max(0, Math.round(minFeetClearance - surfaceAboveBandBottom));
    const rawSurfaceY =
      treeH - sceneBandBottomPx - SB_SCENE_BAND_H + SB_SCENE_BAND_H * sceneProp.surface_y;
    baseSurfaceY = Math.max(
      treeH - sceneBandBottomPx - SB_SCENE_BAND_H + 24,
      Math.min(treeH - minFeetClearance, rawSurfaceY)
    );
  }
  const groundLiftPx = Math.max(0, Math.round(treeH - baseSurfaceY - 72));

  let habitatKind: ShadowboxHabitatKind = null;
  if (sceneProp?.slug === 'scene-ice-floe') {
    habitatKind = 'ice';
  } else if (sceneProp?.slug === 'scene-coastal-rock') {
    habitatKind = 'coast';
  } else if (waterShoreCount > 0 || sceneProp?.slug === 'scene-pond') {
    habitatKind = 'pond';
  } else if (groundCount > 0 || sceneProp?.slug === 'scene-fallen-log') {
    habitatKind = 'log';
  }

  const waterSlots = buildWaterCoveSlots(waterShoreCount);
  const groundSlots = buildGroundGladeSlots(groundCount, waterShoreCount > 0 || habitatKind === 'pond' || habitatKind === 'coast' || habitatKind === 'ice');

  let canopyIdx = 0;
  let trunkIdx = 0;
  let waterIdx = 0;
  let groundIdx = 0;
  let hasLeftWaterPool = false;
  let hasLeftBaseBirds = false;
  let hasRightBaseBirds = false;

  const placements = new Map<string, ShadowboxPlacement>();

  for (const item of assignments) {
    const [feetX, feetY] = speciesFeetAnchor(catalog, item.name);
    const feetXRatio = feetX / 512;
    const feetYRatio = feetY / 512;

    if (item.zone === 'trunk' && trunkIdx < trunkSlots.length) {
      const slot = trunkSlots[trunkIdx++];
      const effectiveFeetXRatio = slot.flip ? 1 - feetXRatio : feetXRatio;
      const leftPx = slot.barkX - slot.sizePx * effectiveFeetXRatio;
      const cx = leftPx + slot.sizePx / 2;
      placements.set(item.name, {
        speciesName: item.name,
        zone: 'trunk',
        leftPct: (leftPx / SB_STAGE_W) * 100,
        topPct: ((slot.anchorY - slot.sizePx * feetYRatio) / treeH) * 100,
        widthPct: (slot.sizePx / SB_STAGE_W) * 100,
        flip: slot.flip,
        transformOrigin: `${(effectiveFeetXRatio * 100).toFixed(2)}% ${(feetYRatio * 100).toFixed(2)}%`,
        cx,
        anchorY: slot.anchorY,
        sizePx: slot.sizePx
      });
      continue;
    }

    if ((item.zone === 'water' || item.zone === 'shore') && waterIdx < waterSlots.length) {
      const slot = waterSlots[waterIdx++];
      if (slot.side === 'left') {
        hasLeftWaterPool = true;
        hasLeftBaseBirds = true;
      } else {
        hasRightBaseBirds = true;
      }
      const effectiveFeetXRatio = slot.flip ? 1 - feetXRatio : feetXRatio;
      const leftPx = slot.cx - slot.sizePx / 2;
      placements.set(item.name, {
        speciesName: item.name,
        zone: item.zone,
        leftPct: (leftPx / SB_STAGE_W) * 100,
        topPct: ((baseSurfaceY - slot.sizePx * feetYRatio) / treeH) * 100,
        widthPct: (slot.sizePx / SB_STAGE_W) * 100,
        flip: slot.flip,
        transformOrigin: `${(effectiveFeetXRatio * 100).toFixed(2)}% ${(feetYRatio * 100).toFixed(2)}%`,
        cx: slot.cx,
        anchorY: baseSurfaceY,
        sizePx: slot.sizePx
      });
      continue;
    }

    if (item.zone === 'ground' && groundIdx < groundSlots.length) {
      const slot = groundSlots[groundIdx++];
      if (slot.side === 'left') {
        hasLeftBaseBirds = true;
      } else {
        hasRightBaseBirds = true;
      }
      const effectiveFeetXRatio = slot.flip ? 1 - feetXRatio : feetXRatio;
      const leftPx = slot.cx - slot.sizePx / 2;
      placements.set(item.name, {
        speciesName: item.name,
        zone: item.zone,
        leftPct: (leftPx / SB_STAGE_W) * 100,
        topPct: ((baseSurfaceY - slot.sizePx * feetYRatio) / treeH) * 100,
        widthPct: (slot.sizePx / SB_STAGE_W) * 100,
        flip: slot.flip,
        transformOrigin: `${(effectiveFeetXRatio * 100).toFixed(2)}% ${(feetYRatio * 100).toFixed(2)}%`,
        cx: slot.cx,
        anchorY: baseSurfaceY,
        sizePx: slot.sizePx
      });
      continue;
    }

    const slot = canopySlots[canopyIdx++];
    if (!slot) continue;
    const effectiveFeetXRatio = slot.flip ? 1 - feetXRatio : feetXRatio;
    const leftPx = slot.cx - slot.sizePx / 2;
    placements.set(item.name, {
      speciesName: item.name,
      zone: 'canopy',
      leftPct: (leftPx / SB_STAGE_W) * 100,
      topPct: ((slot.anchorY - slot.sizePx * feetYRatio) / treeH) * 100,
      widthPct: (slot.sizePx / SB_STAGE_W) * 100,
      flip: slot.flip,
      transformOrigin: `${(effectiveFeetXRatio * 100).toFixed(2)}% ${(feetYRatio * 100).toFixed(2)}%`,
      cx: slot.cx,
      anchorY: slot.anchorY,
      sizePx: slot.sizePx
    });
  }

  return {
    tierCount,
    baseTreeH,
    contentStageH,
    sceneProp,
    habitatKind,
    baseSurfaceY,
    hasLeftWaterPool,
    hasLeftBaseBirds,
    hasRightBaseBirds,
    sceneBandHeightPx: SB_SCENE_BAND_H,
    sceneBandBottomPx,
    groundLiftPx,
    placements
  };
}
