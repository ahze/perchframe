import type { WeatherInfo } from './types';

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
