import type { FrameProfile, WeatherInfo } from './types';

export type NightRuleKind = 'sun' | 'fixed';

export function parseClockMinutes(raw?: string): number | null {
  if (!raw) return null;
  const s = raw.trim();
  const m12 = s.match(/^(\d{1,2}):(\d{2})\s*(AM|PM)$/i);
  if (m12) {
    let h = Number(m12[1]);
    const min = Number(m12[2]);
    const ap = m12[3].toUpperCase();
    if (ap === 'PM' && h < 12) h += 12;
    if (ap === 'AM' && h === 12) h = 0;
    return h * 60 + min;
  }
  const m24 = s.match(/^(\d{1,2}):(\d{2})$/);
  if (m24) {
    const h = Number(m24[1]);
    const min = Number(m24[2]);
    if (h >= 0 && h <= 23 && min >= 0 && min <= 59) {
      return h * 60 + min;
    }
  }
  return null;
}

export function formatClockMinutes(totalMin: number, use24h = false): string {
  const m = ((totalMin % 1440) + 1440) % 1440;
  const h24 = Math.floor(m / 60);
  const mm = m % 60;
  if (use24h) {
    return `${String(h24).padStart(2, '0')}:${String(mm).padStart(2, '0')}`;
  }
  const ap = h24 >= 12 ? 'PM' : 'AM';
  const h12 = h24 % 12 === 0 ? 12 : h24 % 12;
  return `${h12}:${String(mm).padStart(2, '0')} ${ap}`;
}

export function effectiveNightMode(f: Pick<FrameProfile, 'night_mode' | 'night_start' | 'night_end'>): 'off' | 'sun' | 'custom' {
  if (f.night_mode === 'off' || f.night_mode === 'sun' || f.night_mode === 'custom') {
    return f.night_mode;
  }
  return f.night_start === f.night_end ? 'off' : 'custom';
}

export function effectiveDimKind(f: Pick<FrameProfile, 'night_mode' | 'night_start' | 'night_end' | 'night_dim_kind'>): NightRuleKind {
  if (f.night_dim_kind === 'sun' || f.night_dim_kind === 'fixed') return f.night_dim_kind;
  return effectiveNightMode(f) === 'sun' ? 'sun' : 'fixed';
}

export function effectiveWakeKind(f: Pick<FrameProfile, 'night_mode' | 'night_start' | 'night_end' | 'night_wake_kind'>): NightRuleKind {
  if (f.night_wake_kind === 'sun' || f.night_wake_kind === 'fixed') return f.night_wake_kind;
  return effectiveNightMode(f) === 'sun' ? 'sun' : 'fixed';
}

export interface ResolvedNightWindow {
  active: boolean;
  dimMin: number;
  wakeMin: number;
  dimClamped: boolean;
  wakeClamped: boolean;
}

export function resolveNightWindow(
  f: Pick<
    FrameProfile,
    | 'night_mode'
    | 'night_start'
    | 'night_end'
    | 'sunset_offset_min'
    | 'sunrise_offset_min'
    | 'night_dim_kind'
    | 'night_wake_kind'
    | 'night_dim_not_before'
    | 'night_dim_not_after'
    | 'night_wake_not_before'
    | 'night_wake_not_after'
    | 'night_use_bounds'
  >,
  weather?: WeatherInfo
): ResolvedNightWindow {
  if (effectiveNightMode(f) === 'off') {
    return { active: false, dimMin: 0, wakeMin: 0, dimClamped: false, wakeClamped: false };
  }

  const dimKind = effectiveDimKind(f);
  const wakeKind = effectiveWakeKind(f);
  const useBounds = f.night_use_bounds !== false;

  let dimMin = (((f.night_start ?? 21) * 60) % 1440 + 1440) % 1440;
  let dimClamped = false;
  if (dimKind === 'sun') {
    let ss = weather?.available ? parseClockMinutes(weather.sunset) : null;
    if (ss !== null) {
      if (ss < 360) ss += 1440;
      let raw = ss + (f.sunset_offset_min ?? 0);
      const beforeClamp = raw;
      if (useBounds) {
        const minRaw = parseClockMinutes(f.night_dim_not_before);
        const maxRaw = parseClockMinutes(f.night_dim_not_after);
        let minM = minRaw !== null ? (minRaw < 360 ? minRaw + 1440 : minRaw) : null;
        let maxM = maxRaw !== null ? (maxRaw < 360 ? maxRaw + 1440 : maxRaw) : null;
        if (minM !== null && maxM !== null && minM > maxM) {
          [minM, maxM] = [maxM, minM];
        }
        if (minM !== null && raw < minM) raw = minM;
        if (maxM !== null && raw > maxM) raw = maxM;
      }
      dimClamped = raw !== beforeClamp;
      dimMin = ((raw % 1440) + 1440) % 1440;
    } else {
      dimMin = 21 * 60;
    }
  }

  let wakeMin = (((f.night_end ?? 6) * 60) % 1440 + 1440) % 1440;
  let wakeClamped = false;
  if (wakeKind === 'sun') {
    const sr = weather?.available ? parseClockMinutes(weather.sunrise) : null;
    if (sr !== null) {
      let raw = sr + (f.sunrise_offset_min ?? 0);
      const beforeClamp = raw;
      if (useBounds) {
        let minM = parseClockMinutes(f.night_wake_not_before);
        let maxM = parseClockMinutes(f.night_wake_not_after);
        if (minM !== null && maxM !== null && minM > maxM) {
          [minM, maxM] = [maxM, minM];
        }
        if (minM !== null && raw < minM) raw = minM;
        if (maxM !== null && raw > maxM) raw = maxM;
      }
      wakeClamped = raw !== beforeClamp;
      wakeMin = ((raw % 1440) + 1440) % 1440;
    } else {
      wakeMin = 6 * 60;
    }
  }

  if (dimMin === wakeMin) {
    return { active: false, dimMin, wakeMin, dimClamped, wakeClamped };
  }
  return { active: true, dimMin, wakeMin, dimClamped, wakeClamped };
}

export function isFrameNightNow(
  f: FrameProfile | null | undefined,
  weather?: WeatherInfo,
  localHour?: number,
  localMinutesTotal?: number
): boolean {
  if (!f) return false;
  const win = resolveNightWindow(f, weather);
  if (!win.active) return false;
  const cur =
    typeof localMinutesTotal === 'number' && Number.isFinite(localMinutesTotal)
      ? ((Math.floor(localMinutesTotal) % 1440) + 1440) % 1440
      : (localHour ?? new Date().getHours()) * 60 + new Date().getMinutes();
  return win.dimMin > win.wakeMin
    ? cur >= win.dimMin || cur < win.wakeMin
    : cur >= win.dimMin && cur < win.wakeMin;
}
