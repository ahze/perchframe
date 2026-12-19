export interface PaperPropDef {
  slug: string;
  name: string;
  layer: 'back' | 'front';
  category: string;
  anchor: string;
  contexts?: string[];
  triggers: string[];
  compatible_archetypes?: string[];
  file: string;
}

export interface PaperCatalog {
  canonical_anchors: Record<string, [number, number]>;
  species_anchors: Record<string, Record<string, [number, number]>>;
  species_scales?: Record<string, number>;
  species_archetypes?: Record<string, string>;
  species_maori_names?: Record<string, string>;
  props: PaperPropDef[];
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
