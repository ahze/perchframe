import type { DisplayView, MediaMode, MediaStyle, StateResponse, WeatherInfo } from './types';

export const ALL_MEDIA_STYLES: MediaStyle[] = ['paperbirb', 'classic', 'illustrated', 'photo'];

export interface ResolvedViewArt {
  packs: MediaStyle[];
  mode: MediaMode;
  primary: MediaStyle;
}

/**
 * Resolves the effective artwork packs and mode for one display view using the 3-layer hierarchy:
 * 1. Global Yard Art Library (`settings.enabled_media` & `settings.default_media_mode`)
 * 2. Per-Frame (`frame.inherit_artwork` or `frame.media_priority` & `frame.media_mode`)
 * 3. Per-Section Matrix (`frame.view_artwork[view]`, with Shadowbox defaulting to PaperBIRB Tree)
 */
export function resolveViewArtwork(data: StateResponse, view: DisplayView): ResolvedViewArt {
  const globalPacks: MediaStyle[] =
    data.settings?.enabled_media && data.settings.enabled_media.length > 0
      ? data.settings.enabled_media
      : ALL_MEDIA_STYLES;
  const globalSet = new Set<MediaStyle>(globalPacks);

  const frame = data.frame;
  const frameMode: MediaMode = frame.inherit_artwork
    ? (data.settings?.default_media_mode ?? 'priority')
    : (frame.media_mode ?? 'priority');

  let framePacks: MediaStyle[];
  if (frame.inherit_artwork) {
    framePacks = [...globalPacks];
  } else {
    const raw = frame.media_priority?.length ? frame.media_priority : [frame.media_style];
    const filtered = raw.filter((s) => globalSet.has(s));
    framePacks = filtered.length > 0 ? filtered : [...globalPacks];
  }

  const frameSet = new Set<MediaStyle>(framePacks);
  const rule = frame.view_artwork?.[view];
  let packs: MediaStyle[];
  if (rule?.packs && rule.packs.length > 0) {
    const filtered = rule.packs.filter((s) => frameSet.has(s));
    packs = filtered.length > 0 ? filtered : framePacks;
  } else if (view === 'shadowbox') {
    packs = frameSet.has('paperbirb') ? ['paperbirb'] : framePacks;
  } else {
    packs = framePacks;
  }

  const mode: MediaMode = rule?.mode ? rule.mode : frameMode;

  let primary: MediaStyle = packs[0] ?? 'paperbirb';
  if (mode === 'rotate' && packs.length > 1) {
    const hrs = Math.max(1, (frame.inherit_artwork ? data.settings?.default_media_rotate_hours : frame.media_rotate_hours) || 4);
    const bucket = Math.floor(Date.now() / (hrs * 3600_000));
    const off = frame.media_rotate_offset ?? 0;
    primary = packs[(bucket + off) % packs.length];
  } else if (mode === 'priority' && !rule?.packs?.length && !frame.inherit_artwork && data.active_media_style && packs.includes(data.active_media_style)) {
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
