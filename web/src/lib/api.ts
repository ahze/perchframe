import type { FrameProfile, RangeMode, StateResponse, UISettings } from './types';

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
  const res = await fetch('/api/probe', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ birdnet_url: birdnetUrl })
  });
  return res.json();
}

export async function testAlertWebhook(url?: string): Promise<{ ok?: boolean; error?: string }> {
  const res = await fetch('/api/notify/test', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ url: url ?? '' })
  });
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
