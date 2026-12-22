import type { APKVersionOption, FrameLayout, FrameNow, FrameProfile, RangeMode, SpeciesFacts, StateResponse, UISettings } from './types';

const factsCache = new Map<string, SpeciesFacts>();
const MAX_FACTS_CACHE = 256;

export const FALLBACK_BIRD_SVG =
  "data:image/svg+xml;utf8,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 240 180' fill='none'%3E%3Ccircle cx='120' cy='90' r='64' fill='%2352c788' fill-opacity='0.08'/%3E%3Cpath d='M162 72c-7 0-12 4-15 8-9-6-23-7-36 1-14 9-25 25-39 33l16 3c-5 5-12 10-20 13 18 2 35-2 48-11 4 8 3 16 1 21h14c0-7 2-15 6-22 14-7 24-20 25-34l12-5-10-4c-1-2-1-3-2-3z' fill='%23789688' fill-opacity='0.52'/%3E%3Ccircle cx='155' cy='79' r='2.3' fill='%23e5ece8' fill-opacity='0.8'/%3E%3C/svg%3E";

export function handleBirdImgError(e: Event): void {
  const img = e.currentTarget as HTMLImageElement | null;
  if (!img || img.dataset.fallbackApplied === '1') return;
  img.dataset.fallbackApplied = '1';
  img.src = FALLBACK_BIRD_SVG;
}

export function formatTemp(tempF: number, unit?: string, tempC?: number): string {
  if ((unit || '').trim().toUpperCase() === 'C') {
    const c = typeof tempC === 'number' ? tempC : Math.round(((tempF - 32) * 5) / 9);
    return `${c}°C`;
  }
  return `${Math.round(tempF)}°F`;
}

export async function fetchSpeciesFacts(name: string, sci = ''): Promise<SpeciesFacts> {
  const key = `${name.toLowerCase().trim()}|${sci.toLowerCase().trim()}`;
  const hit = factsCache.get(key);
  if (hit) {
    factsCache.delete(key);
    factsCache.set(key, hit);
    return hit;
  }
  const q = new URLSearchParams();
  if (name) q.set('name', name);
  if (sci) q.set('sci', sci);
  const res = await fetch(`/api/species-facts?${q.toString()}`);
  if (!res.ok) {
    return { name, sci };
  }
  const data: SpeciesFacts = await res.json();
  if (factsCache.size >= MAX_FACTS_CACHE) {
    const oldest = factsCache.keys().next().value;
    if (oldest !== undefined) factsCache.delete(oldest);
  }
  factsCache.set(key, data);
  return data;
}

let activeStateAbort: AbortController | null = null;

export async function fetchState(range: RangeMode, frameId = 'default'): Promise<StateResponse> {
  if (activeStateAbort) {
    activeStateAbort.abort();
  }
  const ctrl = new AbortController();
  activeStateAbort = ctrl;
  let timedOut = false;
  const timer = setTimeout(() => {
    timedOut = true;
    ctrl.abort();
  }, 10000);
  try {
    const q = new URLSearchParams({ range, frame: frameId });
    const res = await fetch(`/api/state?${q.toString()}`, {
      cache: 'no-store',
      signal: ctrl.signal
    });
    if (!res.ok) {
      throw new Error(`state failed: ${res.status}`);
    }
    return await res.json();
  } catch (e) {
    if (timedOut) {
      throw new Error('Request timed out');
    }
    throw e;
  } finally {
    clearTimeout(timer);
    if (activeStateAbort === ctrl) {
      activeStateAbort = null;
    }
  }
}

export async function saveFrame(fp: FrameProfile, createOnly = false): Promise<FrameProfile> {
  const url = createOnly ? '/api/frames?create=1' : '/api/frames';
  const res = await fetch(url, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(fp)
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || `save frame failed: ${res.status}`);
  }
  return res.json();
}

export async function deleteFrame(id: string): Promise<void> {
  const res = await fetch(`/api/frames/${encodeURIComponent(id)}`, { method: 'DELETE' });
  if (!res.ok) {
    throw new Error(`delete frame failed: ${res.status}`);
  }
}

export async function sendFrameCommand(
  id: string,
  action: 'view' | 'reload' | 'night' | 'wake' | 'show_bird' | 'update_app',
  view?: string,
  bird?: string,
  updateOpts?: { version?: string; apk_url?: string; sha256?: string }
): Promise<void> {
  const payload: Record<string, string> = { action };
  if (view) payload.view = view;
  if (bird) payload.bird = bird;
  if (updateOpts?.version) payload.version = updateOpts.version;
  if (updateOpts?.apk_url) payload.apk_url = updateOpts.apk_url;
  if (updateOpts?.sha256) payload.sha256 = updateOpts.sha256;
  const res = await fetch(`/api/frames/${encodeURIComponent(id)}/command`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  });
  if (!res.ok) {
    throw new Error(`frame command failed: ${res.status}`);
  }
}

export async function fetchAPKVersions(): Promise<APKVersionOption[]> {
  try {
    const res = await fetch('/api/apk/versions', { cache: 'no-store' });
    if (!res.ok) return [];
    const data = (await res.json()) as { versions?: APKVersionOption[] };
    return Array.isArray(data.versions) ? data.versions : [];
  } catch {
    return [];
  }
}

export async function reportFrameNow(id: string, nowState: FrameNow): Promise<void> {
  try {
    await fetch(`/api/frames/${encodeURIComponent(id)}/now`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(nowState)
    });
  } catch {
    // Best-effort live telemetry
  }
}

export async function saveSettings(next: UISettings): Promise<UISettings> {
  const res = await fetch('/api/settings', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(next)
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || `save settings failed: ${res.status}`);
  }
  return res.json();
}

export async function restoreYardBackup(bundle: unknown): Promise<{ ok: boolean; restored_frames?: number }> {
  const res = await fetch('/api/restore', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(bundle)
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || `restore failed: ${res.status}`);
  }
  return res.json();
}

export async function probeBirdNET(
  birdnetUrl: string
): Promise<{ ok: boolean; species_count?: number; latitude?: number; longitude?: number; error?: string }> {
  const ctrl = new AbortController();
  const timer = setTimeout(() => ctrl.abort(), 8000);
  try {
    const res = await fetch('/api/probe', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ birdnet_url: birdnetUrl }),
      signal: ctrl.signal
    });
    const data = await res.json().catch(() => null);
    if (!res.ok) {
      return { ok: false, error: data?.error || `Server returned HTTP ${res.status}` };
    }
    return data ?? { ok: false, error: 'Empty response from server' };
  } catch (e) {
    if (e instanceof DOMException && e.name === 'AbortError') {
      return { ok: false, error: 'Connection test timed out after 8s. Check server address and network routing.' };
    }
    return { ok: false, error: e instanceof Error ? e.message : 'Could not reach PerchFrame server.' };
  } finally {
    clearTimeout(timer);
  }
}

export async function testAlertWebhook(url?: string): Promise<{ ok?: boolean; error?: string }> {
  const res = await fetch('/api/notify/test', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url: url ?? '' })
  });
  return res.json();
}

export interface PrecacheStatus {
  running: boolean;
  total: number;
  done: number;
  cached: number;
  packs: number;
  finished_at?: string;
}

export async function startPrecacheYardArt(): Promise<PrecacheStatus> {
  const res = await fetch('/api/cache/precache', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: '{}'
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || `pre-cache failed: ${res.status}`);
  }
  return res.json();
}

export async function getPrecacheStatus(): Promise<PrecacheStatus> {
  const res = await fetch('/api/cache/precache');
  if (!res.ok) throw new Error(`pre-cache status failed: ${res.status}`);
  return res.json();
}

export async function refreshArtCache(pack = 'all'): Promise<{ ok: boolean; removed: number; rev: string }> {
  const res = await fetch('/api/cache/refresh', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ pack })
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || `refresh cache failed: ${res.status}`);
  }
  return res.json();
}

export async function setFrameBrightness(frameId: string, brightness: number): Promise<void> {
  const res = await fetch('/api/wallpanel/brightness', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ frame_id: frameId, brightness })
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || `brightness failed: ${res.status}`);
  }
}

export async function controlFrameHardware(
  frameId: string,
  action: 'brightness' | 'screen_off' | 'wake' | 'volume' | 'reload',
  value = 0
): Promise<void> {
  const res = await fetch('/api/wallpanel/control', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ frame_id: frameId, action, value })
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || `control failed: ${res.status}`);
  }
}

export async function unlockAdmin(pin: string): Promise<void> {
  const res = await fetch('/api/auth/unlock', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ pin })
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || 'Incorrect passcode');
  }
}

export async function lockAdmin(): Promise<void> {
  await fetch('/api/auth/lock', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: '{}'
  });
}

export async function setAdminPIN(pin: string): Promise<void> {
  const res = await fetch('/api/auth/pin', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ pin })
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }
}

export async function detectionAction(id: number, action: 'verify' | 'dismiss', pin?: string): Promise<void> {
  const res = await fetch(`/api/detections/${id}/${action}`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(pin ? { pin } : {})
  });
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: `HTTP ${res.status}` }));
    throw new Error(err.error || `HTTP ${res.status}`);
  }
}

export async function installWidget(url: string): Promise<{ ok: boolean; widget?: unknown; error?: string }> {
  const res = await fetch('/api/widgets/install', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url })
  });
  return res.json();
}

export async function deleteWidget(id: string): Promise<void> {
  const res = await fetch(`/api/widgets/${encodeURIComponent(id)}`, { method: 'DELETE' });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
}

let sharedAudioCtx: AudioContext | null = null;

export function playGentleChime(): void {
  try {
    const Ctx = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext;
    if (!Ctx) return;
    if (!sharedAudioCtx || sharedAudioCtx.state === 'closed') {
      sharedAudioCtx = new Ctx();
    }
    if (sharedAudioCtx.state === 'suspended') {
      void sharedAudioCtx.resume();
    }
    const ctx = sharedAudioCtx;
    const now = ctx.currentTime;
    const notes = [587.33, 880.0]; // Soft D5 -> A5 interval
    notes.forEach((freq, i) => {
      const osc = ctx.createOscillator();
      const gain = ctx.createGain();
      osc.type = 'sine';
      osc.frequency.setValueAtTime(freq, now + i * 0.14);
      gain.gain.setValueAtTime(0.0001, now + i * 0.14);
      gain.gain.exponentialRampToValueAtTime(0.08, now + i * 0.14 + 0.03);
      gain.gain.exponentialRampToValueAtTime(0.0001, now + i * 0.14 + 0.45);
      osc.connect(gain);
      gain.connect(ctx.destination);
      osc.start(now + i * 0.14);
      osc.stop(now + i * 0.14 + 0.5);
    });
  } catch {
    // Ignore autoplay restrictions
  }
}

export function weatherGlyph(icon: string): string {
  switch (icon) {
    case 'sun':
      return '☀';
    case 'moon':
      return '☾';
    case 'cloud-sun':
      return '⛅';
    case 'cloud':
    case 'fog':
      return '☁';
    case 'rain':
      return '☂';
    case 'snow':
      return '❄';
    case 'storm':
      return '⚡';
    default:
      return '⛅';
  }
}

export async function renderPreviewImage(payload: {
  frame_id: string;
  width: number;
  height: number;
  theme: string;
  dither: string;
  layout: FrameLayout;
  slide_idx: number;
}): Promise<Blob> {
  const res = await fetch('/api/render/preview', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  });
  if (!res.ok) {
    throw new Error(`Preview render failed (${res.status})`);
  }
  return res.blob();
}
