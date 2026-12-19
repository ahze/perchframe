import type { DisplayView, FrameLayout, FrameSlide, MediaMode, MediaStyle, StateResponse, WeatherInfo } from './types';

export interface ReelPlaybackStep {
  slide: FrameSlide;
  baseIndex: number;
  isRepeat: boolean;
  stepKey: string;
}

export interface ReelReturnTarget {
  slide: FrameSlide;
  baseIndex: number;
}

export function effectiveSlideRepeatEvery(
  slide: FrameSlide,
  layout?: Pick<FrameLayout, 'spotlight_slide_id' | 'spotlight_every'> | null
): number {
  let ev = slide.repeat_every ?? 0;
  if (ev <= 0 && layout?.spotlight_slide_id && (layout.spotlight_every ?? 0) > 0 && slide.id === layout.spotlight_slide_id) {
    ev = layout.spotlight_every ?? 0;
  }
  if (ev <= 0) return 0;
  return Math.min(5, Math.floor(ev));
}

export function slideHasAutoBirdHero(slide: FrameSlide): boolean {
  if (slide.kind && slide.kind !== 'custom') return false;
  const heroes = (slide.tiles ?? []).filter((t) => t.type === 'bird_hero');
  if (heroes.length !== 1) return false;
  const slot = String(heroes[0].config?.slot ?? 'auto').trim().toLowerCase();
  return slot === '' || slot === 'auto';
}

export function formatRepeatBadge(every: number): string {
  if (every <= 0) return '';
  if (every === 1) return 'Every slide';
  return `Every ${every} slides`;
}

/**
 * Computes which repeating slides return after each enabled slide index (0..n-1),
 * supporting per-slide repeat_every on ANY number of slides without ever placing
 * the same slide twice in a row or immediately before its own wrap-around turn.
 */
export function computeReelReturns(
  enabledSlides: FrameSlide[],
  layout?: Pick<FrameLayout, 'spotlight_slide_id' | 'spotlight_every'> | null
): Map<number, ReelReturnTarget[]> {
  const map = new Map<number, ReelReturnTarget[]>();
  const n = enabledSlides.length;
  if (n < 3) return map;

  const scheduledAfter: number[][] = Array.from({ length: n }, () => []);
  let hasAny = false;
  for (let every = 1; every <= 5; every++) {
    for (let r = 0; r < n; r++) {
      if (effectiveSlideRepeatEvery(enabledSlides[r], layout) !== every) continue;
      for (let k = 1; k <= n - 2; k++) {
        if (k % every === 0) {
          const idx = (r + k) % n;
          scheduledAfter[idx].push(r);
          hasAny = true;
        }
      }
    }
  }
  if (!hasAny) return map;

  for (let i = 0; i < n; i++) {
    const cands = scheduledAfter[i];
    if (cands.length === 0) continue;
    let lastId = enabledSlides[i].id;
    const kept: number[] = [];
    for (const r of cands) {
      if (enabledSlides[r].id !== lastId) {
        kept.push(r);
        lastId = enabledSlides[r].id;
      }
    }
    const nextBaseId = enabledSlides[(i + 1) % n].id;
    while (kept.length > 0 && enabledSlides[kept[kept.length - 1]].id === nextBaseId) {
      kept.pop();
    }
    if (kept.length > 0) {
      map.set(
        i,
        kept.map((r) => ({ slide: enabledSlides[r], baseIndex: r }))
      );
    }
  }
  return map;
}

/**
 * Expands an enabled slide list with per-slide repeat_every interleaving
 * in the user's exact slide order without back-to-back or wrap-around duplicates.
 */
export function expandReelPlayback(
  enabledSlides: FrameSlide[],
  layout?: Pick<FrameLayout, 'spotlight_slide_id' | 'spotlight_every'> | null,
  opts?: { speciesCount?: number; hideInteractive?: boolean }
): ReelPlaybackStep[] {
  let eligible = enabledSlides;
  if (opts && typeof opts.speciesCount === 'number' && opts.speciesCount > 0) {
    const byMin = eligible.filter((s) => !s.min_birds || opts.speciesCount! >= s.min_birds);
    if (byMin.length > 0) eligible = byMin;
  }
  if (opts?.hideInteractive) {
    const passiveOnly = eligible.filter((s) => s.kind !== 'journal' && s.kind !== 'species');
    if (passiveOnly.length > 0) eligible = passiveOnly;
  }
  const returnsAfter = computeReelReturns(eligible, layout);
  if (returnsAfter.size === 0) {
    return eligible.map((slide, baseIndex) => ({
      slide,
      baseIndex,
      isRepeat: false,
      stepKey: `${slide.id}@${baseIndex}`
    }));
  }
  const out: ReelPlaybackStep[] = [];
  for (let i = 0; i < eligible.length; i++) {
    const slide = eligible[i];
    out.push({
      slide,
      baseIndex: i,
      isRepeat: false,
      stepKey: `${slide.id}@${i}`
    });
    const reps = returnsAfter.get(i);
    if (reps) {
      reps.forEach((rep, ri) => {
        out.push({
          slide: rep.slide,
          baseIndex: rep.baseIndex,
          isRepeat: true,
          stepKey: `${rep.slide.id}@rep${i}_${ri}`
        });
      });
    }
  }
  return out;
}

export const ALL_MEDIA_STYLES: MediaStyle[] = ['paperbirb', 'classic', 'illustrated', 'photo'];

export interface ResolvedViewArt {
  packs: MediaStyle[];
  mode: MediaMode;
  primary: MediaStyle;
}

/**
 * Resolves the effective artwork packs and mode for one display view:
 * 1. Default Frame (`frames.default`) or per-room override (`frame.media_priority` & `frame.media_mode`, already resolved on `data.frame`)
 * 2. Shadowbox defaults to the cut-paper Oak Tree whenever `paperbirb` is enabled
 */
export function resolveViewArtwork(data: StateResponse, view: DisplayView): ResolvedViewArt {
  const frame = data.frame;
  const frameMode: MediaMode = frame.media_mode ?? 'priority';
  const raw = frame.media_priority?.length ? frame.media_priority : [frame.media_style || 'paperbirb'];
  const framePacks: MediaStyle[] = raw.length > 0 ? [...raw] : [...ALL_MEDIA_STYLES];

  const frameSet = new Set<MediaStyle>(framePacks);
  let packs: MediaStyle[] = framePacks;
  if (view === 'shadowbox' && frameSet.has('paperbirb')) {
    const pbIdx = framePacks.indexOf('paperbirb');
    const customAhead = framePacks.slice(0, pbIdx).filter((p) => String(p).startsWith('pack:'));
    packs = [...customAhead, 'paperbirb'];
  }
  const mode: MediaMode = frameMode;

  let primary: MediaStyle = packs[0] ?? 'paperbirb';
  if (mode === 'rotate' && packs.length > 1) {
    const hrs = Math.max(1, frame.media_rotate_hours || 4);
    const bucket = Math.floor(Date.now() / (hrs * 3600_000));
    const off = frame.media_rotate_offset ?? 0;
    primary = packs[(bucket + off) % packs.length];
  } else if (mode === 'priority' && data.active_media_style && packs.includes(data.active_media_style)) {
    primary = data.active_media_style;
  }

  return { packs, mode, primary };
}

export type SkyPhase = 'dawn' | 'day' | 'golden' | 'twilight';

function parseClockMinutes(clock?: string): number | null {
  if (!clock) return null;
  const m = clock.trim().match(/^(\d{1,2}):(\d{2})\s*(AM|PM)?$/i);
  if (!m) return null;
  let hr = Number(m[1]);
  const min = Number(m[2]);
  const ap = (m[3] || '').toUpperCase();
  if (ap === 'PM' && hr < 12) hr += 12;
  if (ap === 'AM' && hr === 12) hr = 0;
  return hr * 60 + min;
}

export function skyPhase(localHour: number, weather?: WeatherInfo): SkyPhase {
  const nowMin = ((localHour % 24) + 24) % 24 * 60 + 30;
  const sunrise = parseClockMinutes(weather?.sunrise) ?? 6 * 60 + 45;
  const sunset = parseClockMinutes(weather?.sunset) ?? 17 * 60 + 30;

  if (nowMin >= sunrise - 60 && nowMin < sunrise + 90) return 'dawn';
  if (nowMin >= sunrise + 90 && nowMin < sunset - 90) return 'day';
  if (nowMin >= sunset - 90 && nowMin < sunset + 45) return 'golden';
  return 'twilight';
}

export function thumbUrl(photoUrl: string, width = 480): string {
  if (!photoUrl || photoUrl.includes('w=')) return photoUrl;
  return `${photoUrl}${photoUrl.includes('?') ? '&' : '?'}w=${width}`;
}

export function photoUrlForStyle(rawUrl: string, chosen: MediaStyle, fallbackOrder?: MediaStyle[]): string {
  if (!rawUrl) return rawUrl;
  try {
    const u = new URL(rawUrl, typeof window !== 'undefined' ? window.location.origin : 'http://localhost');
    const rest = (fallbackOrder ?? []).filter((s) => s !== chosen);
    const ordered = [chosen, ...rest];
    u.searchParams.set('style', chosen);
    u.searchParams.set('order', ordered.join(','));
    return `${u.pathname}${u.search}`;
  } catch {
    return rawUrl;
  }
}

export interface ExternalServiceLink {
  url: string;
  label: string;
}

const INTERNAL_SERVICE_HOSTS = new Set([
  'localhost',
  '127.0.0.1',
  '::1',
  '[::1]',
  'birdnet-go',
  'birdnet',
  'go2rtc'
]);

/**
 * Builds a browser-reachable Web UI link for BirdNET-Go, BirdNET-Pi, BirdWeather, or go2rtc,
 * rewriting container-internal hostnames (birdnet-go, go2rtc, 127.0.0.1) to the host the user's
 * browser is currently talking to.
 */
export function resolveExternalServiceUrl(
  rawUrl?: string,
  kind: 'birdnet' | 'go2rtc' = 'birdnet',
  browserHostname?: string,
  hostPortOverride?: number
): ExternalServiceLink | null {
  const raw = (rawUrl || '').trim();
  if (!raw) return null;

  const lower = raw.toLowerCase();
  if (lower.startsWith('birdweather://')) {
    const station = raw.slice('birdweather://'.length).replace(/^\/+|\/+$/g, '');
    if (!station || station.toLowerCase() === 'demo') return null;
    if (/^\d+$/.test(station)) {
      return { url: `https://app.birdweather.com/stations/${station}`, label: 'Open BirdWeather ↗' };
    }
    return { url: 'https://app.birdweather.com', label: 'Open BirdWeather ↗' };
  }

  let normalized = raw;
  let label = kind === 'go2rtc' ? 'Open go2rtc ↗' : 'Open BirdNET-Go ↗';
  if (lower.startsWith('birdnetpi+https://')) {
    normalized = 'https://' + raw.slice('birdnetpi+https://'.length);
    label = 'Open BirdNET-Pi ↗';
  } else if (lower.startsWith('birdnetpi://')) {
    normalized = 'http://' + raw.slice('birdnetpi://'.length);
    label = 'Open BirdNET-Pi ↗';
  } else if (!/^https?:\/\//i.test(raw)) {
    normalized = 'http://' + raw;
  }

  try {
    const u = new URL(normalized);
    const hostLow = u.hostname.toLowerCase();
    const effBrowserHost =
      (browserHostname ?? (typeof window !== 'undefined' ? window.location.hostname : '')).trim();
    const isInternalHost =
      INTERNAL_SERVICE_HOSTS.has(hostLow) ||
      (!hostLow.includes('.') && !hostLow.includes(':') && hostLow !== effBrowserHost.toLowerCase());

    if (isInternalHost && effBrowserHost) {
      const defaultPort = kind === 'go2rtc' ? '1984' : '8080';
      const port =
        hostPortOverride && hostPortOverride > 0 ? String(hostPortOverride) : u.port || defaultPort;
      u.protocol = 'http:';
      u.hostname = effBrowserHost;
      u.port = port;
    }
    return { url: u.toString().replace(/\/$/, ''), label };
  } catch {
    return null;
  }
}
