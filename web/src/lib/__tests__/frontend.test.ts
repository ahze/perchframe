import { describe, expect, it } from 'vitest';
import { anchorTransform, displaySpeciesName, speciesScale, type PaperCatalog } from '../paperbirb';
import {
  effectiveNightMode,
  formatClockMinutes,
  isFrameNightNow,
  parseClockMinutes,
  resolveNightWindow
} from '../night';
import {
  computeReelReturns,
  effectiveSlideRepeatEvery,
  expandReelPlayback,
  formatRepeatBadge,
  photoUrlForStyle,
  resolveExternalServiceUrl,
  resolveViewArtwork,
  skyPhase,
  slideHasAutoBirdHero,
  thumbUrl
} from '../sky';
import { FRAME_THEMES, isLightThemeMode, resolveYardTheme, YARD_THEMES } from '../yardTheme';
import { resolveDemoPhotoUrl } from '../demoSandbox';
import type { FrameProfile, FrameSlide, StateResponse } from '../types';

describe('paperbirb helpers', () => {
  const catalog: PaperCatalog = {
    canonical_anchors: { crown: [254, 168], feet: [265, 416] },
    species_anchors: {
      'northern cardinal': { crown: [254, 142], feet: [265, 416] }
    },
    species_scales: {
      'black-capped chickadee': 0.42,
      'great blue heron': 1.0
    },
    species_maori_names: {
      'new zealand pigeon': 'Kererū',
      'tui': 'Tūī'
    },
    props: []
  };

  it('computes percentage translate only when anchor differs from canonical', () => {
    expect(anchorTransform(catalog, 'Northern Cardinal', 'feet')).toBeUndefined();
    expect(anchorTransform(catalog, 'Northern Cardinal', 'none')).toBeUndefined();
    expect(anchorTransform(catalog, 'Northern Cardinal', 'crown')).toBe('translate(0.00%, -5.08%)');
  });

  it('clamps and maps relative species scale into 0.80..1.20 range', () => {
    expect(speciesScale(catalog, 'Unknown Warbler')).toBe(1);
    expect(speciesScale(catalog, 'Black-capped Chickadee')).toBeCloseTo(0.813, 3);
    expect(speciesScale(catalog, 'Great Blue Heron')).toBe(1.2);
  });

  it('formats Maori species names only for New Zealand timezones', () => {
    expect(displaySpeciesName(catalog, 'New Zealand Pigeon', 'Pacific/Auckland')).toBe(
      'Kererū (New Zealand Pigeon)'
    );
    expect(displaySpeciesName(catalog, 'New Zealand Pigeon', 'America/New_York')).toBe(
      'New Zealand Pigeon'
    );
  });
});

describe('night schedule math', () => {
  it('parses and formats 12h and 24h clock times', () => {
    expect(parseClockMinutes('12:00 AM')).toBe(0);
    expect(parseClockMinutes('12:30 PM')).toBe(750);
    expect(parseClockMinutes('9:15 PM')).toBe(21 * 60 + 15);
    expect(parseClockMinutes('06:45')).toBe(6 * 60 + 45);
    expect(parseClockMinutes('25:00')).toBeNull();
    expect(formatClockMinutes(0)).toBe('12:00 AM');
    expect(formatClockMinutes(21 * 60 + 5)).toBe('9:05 PM');
  });

  it('resolves sun-based night windows with offsets and earliest/latest clamps', () => {
    const win = resolveNightWindow(
      {
        night_mode: 'sun',
        night_start: 21,
        night_end: 6,
        sunset_offset_min: 30,
        sunrise_offset_min: -15,
        night_dim_not_after: '8:00 PM',
        night_wake_not_before: '6:30 AM'
      },
      {
        available: true,
        temp_f: 55,
        condition: 'Clear',
        icon: 'clear',
        sunrise: '6:15 AM',
        sunset: '8:10 PM',
        is_day: true,
        updated_at: '2026-12-18T12:00:00Z'
      }
    );
    expect(win.active).toBe(true);
    expect(win.dimClamped).toBe(true);
    expect(win.dimMin).toBe(20 * 60);
    expect(win.wakeClamped).toBe(true);
    expect(win.wakeMin).toBe(6 * 60 + 30);
  });

  it('evaluates overnight and disabled night windows accurately', () => {
    const frame = {
      id: 'default',
      name: 'Living Room',
      night_mode: 'custom',
      night_start: 22,
      night_end: 6
    } as FrameProfile;
    expect(effectiveNightMode(frame)).toBe('custom');
    expect(isFrameNightNow(frame, undefined, undefined, 23 * 60)).toBe(true);
    expect(isFrameNightNow(frame, undefined, undefined, 2 * 60)).toBe(true);
    expect(isFrameNightNow(frame, undefined, undefined, 6 * 60)).toBe(false);
    expect(isFrameNightNow(frame, undefined, undefined, 14 * 60)).toBe(false);
  });
});

describe('sky, reel interleaving, and artwork resolution', () => {
  const mkSlide = (id: string, extra: Partial<FrameSlide> = {}): FrameSlide => ({
    id,
    name: id,
    duration_sec: 15,
    framed_mat: false,
    overlay: {
      enabled: true,
      show_title: true,
      show_time: true,
      show_weather: true,
      show_controls: true
    },
    tiles: [],
    ...extra
  });

  it('interleaves repeating slides without consecutive or wrap-around duplicates', () => {
    const slides: FrameSlide[] = [
      mkSlide('hero', { repeat_every: 1 }),
      mkSlide('weather'),
      mkSlide('journal', { kind: 'journal' }),
      mkSlide('stats', { min_birds: 5 })
    ];
    expect(effectiveSlideRepeatEvery(slides[0])).toBe(1);
    expect(formatRepeatBadge(1)).toBe('Every slide');
    expect(formatRepeatBadge(3)).toBe('Every 3 slides');

    const returns = computeReelReturns(slides);
    expect(returns.size).toBeGreaterThan(0);

    const steps = expandReelPlayback(slides, null, { speciesCount: 3, hideInteractive: true });
    // stats (min_birds=5) and journal (hideInteractive=true) filtered out -> 2 slides left -> no repeat duplicates
    expect(steps.map((s) => s.slide.id)).toEqual(['hero', 'weather']);

    const full = expandReelPlayback(slides);
    for (let i = 0; i < full.length; i++) {
      const next = full[(i + 1) % full.length];
      expect(full[i].slide.id).not.toBe(next.slide.id);
    }
  });

  it('detects auto bird_hero tiles and resolves Shadowbox paperbirb preference', () => {
    expect(
      slideHasAutoBirdHero(
        mkSlide('hero', { tiles: [{ id: 't1', type: 'bird_hero', x: 0, y: 0, w: 12, h: 8, config: {} }] })
      )
    ).toBe(true);
    expect(
      slideHasAutoBirdHero(
        mkSlide('fixed', { tiles: [{ id: 't1', type: 'bird_hero', x: 0, y: 0, w: 12, h: 8, config: { slot: '2' } }] })
      )
    ).toBe(false);

    const state = {
      frame: {
        id: 'default',
        media_mode: 'priority',
        media_style: 'photo',
        media_priority: ['photo', 'paperbirb']
      },
      active_media_style: 'photo'
    } as unknown as StateResponse;

    expect(resolveViewArtwork(state, 'gallery').primary).toBe('photo');
    expect(resolveViewArtwork(state, 'shadowbox')).toEqual({
      packs: ['paperbirb'],
      mode: 'priority',
      primary: 'paperbirb'
    });

    const customPackState = {
      frame: {
        id: 'default',
        media_mode: 'priority',
        media_style: 'pack:paperbirb-nz' as never,
        media_priority: ['pack:paperbirb-nz', 'classic', 'paperbirb'] as never
      }
    } as unknown as StateResponse;
    expect(resolveViewArtwork(customPackState, 'shadowbox').packs).toEqual([
      'pack:paperbirb-nz',
      'paperbirb'
    ]);
  });

  it('rewrites internal BirdNET-Go and go2rtc URLs to browser LAN hostnames', () => {
    expect(resolveExternalServiceUrl('http://birdnet-go:8080', 'birdnet', 'perchframe.lan')).toEqual({
      url: 'http://perchframe.lan:8080',
      label: 'Open BirdNET-Go ↗'
    });
    expect(resolveExternalServiceUrl('http://go2rtc:1984', 'go2rtc', 'perchframe.lan', 11984)).toEqual({
      url: 'http://perchframe.lan:11984',
      label: 'Open go2rtc ↗'
    });
    expect(resolveExternalServiceUrl('birdnetpi://192.168.1.40', 'birdnet', 'perchframe.lan')).toEqual({
      url: 'http://192.168.1.40',
      label: 'Open BirdNET-Pi ↗'
    });
    expect(resolveExternalServiceUrl('birdweather://18711', 'birdnet', 'perchframe.lan')).toEqual({
      url: 'https://app.birdweather.com/stations/18711',
      label: 'Open BirdWeather ↗'
    });
    expect(resolveExternalServiceUrl('birdweather://demo', 'birdnet', 'perchframe.lan')).toBeNull();
  });

  it('computes sky phases and rewrites photo URLs cleanly', () => {
    expect(skyPhase(7)).toBe('dawn');
    expect(skyPhase(12)).toBe('day');
    expect(skyPhase(17)).toBe('golden');
    expect(skyPhase(22)).toBe('twilight');

    expect(thumbUrl('/api/photo/norcar.jpg?v=1', 320)).toBe('/api/photo/norcar.jpg?v=1&w=320');
    expect(thumbUrl('/api/photo/norcar.jpg?w=200', 320)).toBe('/api/photo/norcar.jpg?w=200');
    expect(photoUrlForStyle('/api/photo/norcar.jpg?name=Northern+Cardinal', 'classic', ['paperbirb', 'classic', 'photo'])).toBe(
      '/api/photo/norcar.jpg?name=Northern+Cardinal&style=classic&order=classic%2Cpaperbirb%2Cphoto'
    );
  });
});

describe('yardTheme and demoSandbox helpers', () => {
  it('classifies light vs dark yard themes and omits system from frame themes', () => {
    expect(YARD_THEMES.some((t) => t.id === 'system')).toBe(true);
    expect(FRAME_THEMES.some((t) => (t.id as string) === 'system')).toBe(false);
    expect(isLightThemeMode('paper')).toBe(true);
    expect(isLightThemeMode('sage')).toBe(true);
    expect(isLightThemeMode('dark')).toBe(false);
    expect(resolveYardTheme('slate')).toBe('slate');
  });

  it('resolves demo photo URLs across all four built-in art packs', () => {
    expect(resolveDemoPhotoUrl('northern-cardinal', 'paperbirb')).toContain('northern-cardinal.svg');
    expect(resolveDemoPhotoUrl('northern-cardinal', 'classic')).toContain('.webp');
    expect(resolveDemoPhotoUrl('northern-cardinal', 'illustrated')).toContain('.png');
    expect(resolveDemoPhotoUrl('northern-cardinal', 'photo')).toMatch(/^https:\/\//);
  });
});
