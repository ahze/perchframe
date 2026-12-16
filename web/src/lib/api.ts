import type { FrameLayout, FrameNow, FrameProfile, RangeMode, SpeciesFacts, StateResponse, UISettings } from './types';

const factsCache = new Map<string, SpeciesFacts>();

export async function fetchSpeciesFacts(name: string, sci = ''): Promise<SpeciesFacts> {
  const key = `${name.toLowerCase().trim()}|${sci.toLowerCase().trim()}`;
  const hit = factsCache.get(key);
  if (hit) return hit;
  const q = new URLSearchParams();
  if (name) q.set('name', name);
  if (sci) q.set('sci', sci);
  const res = await fetch(`/api/species-facts?${q.toString()}`);
  if (!res.ok) {
    return { name, sci };
  }
  const data: SpeciesFacts = await res.json();
  factsCache.set(key, data);
  return data;
}

export async function fetchState(range: RangeMode, frameId = 'default'): Promise<StateResponse> {
  const q = new URLSearchParams({ range, frame: frameId });
  const res = await fetch(`/api/state?${q.toString()}`, { cache: 'no-store' });
  if (!res.ok) {
    throw new Error(`state failed: ${res.status}`);
  }
  return res.json();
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
  action: 'view' | 'reload' | 'night' | 'wake' | 'show_bird',
  view?: string,
  bird?: string
): Promise<void> {
  const payload: Record<string, string> = { action };
  if (view) payload.view = view;
  if (bird) payload.bird = bird;
  const res = await fetch(`/api/frames/${encodeURIComponent(id)}/command`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(payload)
  });
  if (!res.ok) {
    throw new Error(`frame command failed: ${res.status}`);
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
    throw new Error(`save settings failed: ${res.status}`);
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
      return { ok: false, error: 'Connection test timed out after 8s — check server address and network routing.' };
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
