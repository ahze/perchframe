import { describe, expect, it } from 'vitest';
import {
  anchorTransform,
  computeShadowboxLayout,
  displaySpeciesName,
  projectRawPaperCatalog,
  selectPortraitBackProp,
  selectShadowboxScene,
  speciesFeetAnchor,
  speciesScale,
  type PaperCatalog
} from '../paperbirb';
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

  it('projects v2 raw catalog with full parity including maori names and normalized triggers', () => {
    const projected = projectRawPaperCatalog({
      schema_version: 2,
      canonical_anchors: { feet: [265, 416] },
      species: [
        {
          common_name: 'New Zealand Pigeon',
          maori_name: 'Kererū',
          scientific_name: 'Hemiphaga novaeseelandiae',
          archetype: 'pigeon',
          relative_scale: 0.78,
          zones: ['canopy', 'ground'],
          biomes: ['forest', 'bush'],
          activity: 'diurnal',
          regions: ['nz'],
          anchors: { feet: [262, 420] }
        }
      ],
      props: [
        {
          slug: 'scene-pond',
          name: 'Woodland Pond',
          layer: 'back',
          category: 'scene',
          anchor: 'none',
          contexts: ['shadowbox'],
          zones: ['water', 'shore'],
          biomes: ['wetland'],
          regions: [],
          surface_y: 0.6,
          file: 'props/scene-pond.svg'
        }
      ]
    });

    expect(projected.schema_version).toBe(2);
    expect(projected.species_maori_names?.['new zealand pigeon']).toBe('Kererū');
    expect(projected.species_zones?.['new zealand pigeon']).toEqual(['canopy', 'ground']);
    expect(projected.species_biomes?.['kererū']).toEqual(['forest', 'bush']);
    expect(projected.species_activity?.['hemiphaga novaeseelandiae']).toBe('diurnal');
    expect(projected.species_regions?.['new zealand pigeon']).toEqual(['nz']);
    expect(projected.props[0].triggers).toEqual([]);
    expect(projected.props[0].surface_y).toBe(0.6);
  });

  it('matches portrait perches by v2 zones/biomes/regions/activity and separates backdrops', () => {
    const v2Catalog = projectRawPaperCatalog({
      schema_version: 2,
      canonical_anchors: { feet: [265, 416] },
      species: [
        {
          common_name: 'Emperor Penguin',
          archetype: 'penguin',
          zones: ['shore', 'ground'],
          biomes: ['polar', 'coastal'],
          activity: 'diurnal',
          regions: ['polar'],
          anchors: { feet: [256, 468] }
        },
        {
          common_name: 'Mallard',
          archetype: 'duck',
          zones: ['water', 'shore'],
          biomes: ['wetland'],
          activity: 'diurnal',
          regions: ['na', 'eu'],
          anchors: { feet: [260, 444] }
        },
        {
          common_name: 'Pileated Woodpecker',
          archetype: 'woodpecker',
          zones: ['trunk', 'canopy'],
          biomes: ['forest'],
          activity: 'diurnal',
          regions: ['na'],
          anchors: { feet: [212, 348] }
        },
        {
          common_name: 'Northern Cardinal',
          archetype: 'crested',
          zones: ['canopy', 'ground'],
          biomes: ['forest'],
          activity: 'diurnal',
          regions: ['na'],
          anchors: { feet: [265, 416] }
        },
        {
          common_name: 'Barn Owl',
          archetype: 'owl',
          zones: ['canopy'],
          biomes: ['forest'],
          activity: 'nocturnal',
          regions: ['na', 'eu'],
          anchors: { feet: [260, 416] }
        }
      ],
      props: [
        {
          slug: 'bg-oak-canopy',
          name: 'Oak Canopy Backdrop',
          layer: 'back',
          category: 'backdrop',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['natural'],
          zones: ['canopy', 'shore', 'water', 'trunk'],
          biomes: [],
          regions: [],
          file: 'props/bg-oak-canopy.svg'
        },
        {
          slug: 'branch-twig',
          name: 'Leafy Perch Branch',
          layer: 'back',
          category: 'natural',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['natural'],
          zones: ['canopy'],
          biomes: ['forest'],
          regions: [],
          file: 'props/branch-twig.svg'
        },
        {
          slug: 'branch-kowhai',
          name: 'Kowhai Branch',
          layer: 'back',
          category: 'natural',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['natural'],
          zones: ['canopy'],
          biomes: ['forest'],
          regions: ['nz'],
          file: 'props/branch-kowhai.svg'
        },
        {
          slug: 'branch-lights',
          name: 'Moonlit Branch',
          layer: 'back',
          category: 'natural',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['night'],
          zones: ['canopy'],
          biomes: ['forest'],
          regions: [],
          file: 'props/branch-lights.svg'
        },
        {
          slug: 'trunk-bark',
          name: 'Oak Trunk Bark',
          layer: 'back',
          category: 'natural',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['natural'],
          zones: ['trunk'],
          biomes: ['forest'],
          regions: [],
          file: 'props/trunk-bark.svg'
        },
        {
          slug: 'water-ripples',
          name: 'Water Ripples',
          layer: 'back',
          category: 'natural',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['natural'],
          zones: ['water'],
          biomes: ['wetland'],
          regions: [],
          file: 'props/water-ripples.svg'
        },
        {
          slug: 'ground-ice',
          name: 'Polar Ice Ledge',
          layer: 'back',
          category: 'natural',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['natural'],
          zones: ['shore', 'ground'],
          biomes: ['polar'],
          regions: ['polar'],
          file: 'props/ground-ice.svg'
        }
      ]
    });

    expect(selectPortraitBackProp(v2Catalog, 'Emperor Penguin', 0)?.slug).toBe('ground-ice');
    expect(selectPortraitBackProp(v2Catalog, 'Mallard', 0)?.slug).toBe('water-ripples');
    expect(selectPortraitBackProp(v2Catalog, 'Pileated Woodpecker', 0)?.slug).toBe('trunk-bark');
    // NA cardinal must never get NZ-only branch-kowhai or bg-oak-canopy backdrop
    for (let seed = 0; seed < 10; seed++) {
      const picked = selectPortraitBackProp(v2Catalog, 'Northern Cardinal', seed, { localHour: 13 });
      expect(picked?.slug).toBe('branch-twig');
      expect(picked?.category).not.toBe('backdrop');
    }
    expect(selectPortraitBackProp(v2Catalog, 'Barn Owl', 0, { localHour: 13 })?.slug).toBe('branch-lights');
  });

  it('falls back cleanly to compatible_archetypes for v1 catalogs while excluding backdrops', () => {
    const v1Catalog = projectRawPaperCatalog({
      canonical_anchors: { feet: [265, 416] },
      species: [
        { common_name: 'Mallard', archetype: 'duck' },
        { common_name: 'Northern Cardinal', archetype: 'crested' }
      ],
      props: [
        {
          slug: 'bg-pine-grove',
          name: 'Pine Grove',
          layer: 'back',
          category: 'backdrop',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['natural'],
          file: 'props/bg-pine-grove.svg'
        },
        {
          slug: 'branch-twig',
          name: 'Leafy Perch',
          layer: 'back',
          category: 'natural',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['natural'],
          file: 'props/branch-twig.svg'
        },
        {
          slug: 'water-ripples',
          name: 'Water Ripples',
          layer: 'back',
          category: 'natural',
          anchor: 'feet',
          contexts: ['portrait'],
          triggers: ['natural'],
          compatible_archetypes: ['duck'],
          file: 'props/water-ripples.svg'
        }
      ]
    });

    expect(selectPortraitBackProp(v1Catalog, 'Mallard', 0)?.slug).toBe('water-ripples');
    for (let seed = 0; seed < 8; seed++) {
      expect(selectPortraitBackProp(v1Catalog, 'Northern Cardinal', seed)?.slug).toBe('branch-twig');
    }
    const v1Layout = computeShadowboxLayout(v1Catalog, ['Mallard', 'Northern Cardinal'], 800);
    expect(v1Layout.sceneProp).toBeNull();
    expect(v1Layout.placements.get('Mallard')?.zone).toBe('canopy');
    expect(v1Layout.placements.get('Northern Cardinal')?.zone).toBe('canopy');
  });

  it('routes Shadowbox birds across canopy/trunk/shore/water, auto-selects scenes, and avoids acorn and squirrel knot', () => {
    const v2Catalog = projectRawPaperCatalog({
      schema_version: 2,
      canonical_anchors: { feet: [265, 416] },
      species: [
        {
          common_name: 'Northern Cardinal',
          zones: ['canopy', 'ground'],
          biomes: ['forest'],
          anchors: { feet: [265, 416] }
        },
        {
          common_name: 'Pileated Woodpecker',
          zones: ['trunk', 'canopy'],
          biomes: ['forest'],
          anchors: { feet: [212, 348] }
        },
        {
          common_name: 'Downy Woodpecker',
          zones: ['trunk', 'canopy'],
          biomes: ['forest'],
          anchors: { feet: [218, 356] }
        },
        {
          common_name: 'Red-bellied Woodpecker',
          zones: ['trunk', 'canopy'],
          biomes: ['forest'],
          anchors: { feet: [220, 360] }
        },
        {
          common_name: 'Emperor Penguin',
          zones: ['shore', 'ground'],
          biomes: ['polar', 'coastal'],
          regions: ['polar'],
          anchors: { feet: [256, 468] }
        },
        {
          common_name: 'Mallard',
          zones: ['water', 'shore'],
          biomes: ['wetland'],
          anchors: { feet: [260, 444] }
        }
      ],
      props: [
        {
          slug: 'scene-pond',
          name: 'Woodland Pond',
          layer: 'back',
          category: 'scene',
          anchor: 'none',
          contexts: ['shadowbox'],
          zones: ['water', 'shore'],
          biomes: ['wetland'],
          surface_y: 0.58,
          file: 'props/scene-pond.svg'
        },
        {
          slug: 'scene-ice-floe',
          name: 'Polar Ice Floe',
          layer: 'back',
          category: 'scene',
          anchor: 'none',
          contexts: ['shadowbox'],
          zones: ['shore', 'ground'],
          biomes: ['polar'],
          regions: ['polar'],
          surface_y: 0.48,
          file: 'props/scene-ice-floe.svg'
        },
        {
          slug: 'scene-pine-tree',
          name: 'Hillside Pine',
          layer: 'back',
          category: 'scenery',
          anchor: 'none',
          contexts: ['shadowbox'],
          triggers: ['ground'],
          file: 'props/scene-pine-tree.svg'
        }
      ]
    });

    // Polar penguin flock auto-selects scene-ice-floe
    expect(selectShadowboxScene(v2Catalog, ['Emperor Penguin', 'Northern Cardinal'])?.slug).toBe('scene-ice-floe');
    // Duck flock auto-selects scene-pond
    expect(selectShadowboxScene(v2Catalog, ['Mallard', 'Northern Cardinal'])?.slug).toBe('scene-pond');
    // Pure canopy flock mounts no full-zone scene
    expect(selectShadowboxScene(v2Catalog, ['Northern Cardinal'])).toBeNull();

    const layout = computeShadowboxLayout(
      v2Catalog,
      [
        'Northern Cardinal',
        'Pileated Woodpecker',
        'Downy Woodpecker',
        'Red-bellied Woodpecker',
        'Emperor Penguin',
        'Mallard'
      ],
      800
    );

    const cardinal = layout.placements.get('Northern Cardinal')!;
    const pileated = layout.placements.get('Pileated Woodpecker')!;
    const downy = layout.placements.get('Downy Woodpecker')!;
    const redBellied = layout.placements.get('Red-bellied Woodpecker')!;
    const penguin = layout.placements.get('Emperor Penguin')!;
    const mallard = layout.placements.get('Mallard')!;

    expect(cardinal.zone).toBe('canopy');
    expect(pileated.zone).toBe('trunk');
    expect(downy.zone).toBe('trunk');
    // 3rd woodpecker overflows cleanly to secondary zone (canopy)
    expect(redBellied.zone).toBe('canopy');
    expect(penguin.zone).toBe('shore');
    expect(mallard.zone).toBe('water');

    // Trunk birds avoid squirrel knot at (640, 438) and use anchors.feet[0] for bark contact
    for (const tb of [pileated, downy]) {
      const birdTopY = tb.anchorY - tb.sizePx * (speciesFeetAnchor(v2Catalog, tb.speciesName)[1] / 512);
      expect(birdTopY).toBeGreaterThan(470);
    }
    expect(pileated.transformOrigin).toBe('41.41% 67.97%');
    expect(penguin.transformOrigin).toBe('50.00% 91.41%');

    // Base birds stay strictly clear of draggable acorn at left: 15.2% (x ~ 195..241 in 1280px stage)
    for (const bb of [penguin, mallard]) {
      const leftPx = (bb.leftPct / 100) * 1280;
      expect(leftPx).toBeGreaterThan(260);
    }
  });

  it('lifts Shadowbox base birds, labels, and Details pill above the floating navigation dock', () => {
    const pondCatalog = projectRawPaperCatalog({
      schema_version: 2,
      canonical_anchors: { feet: [265, 416] },
      species: [
        { common_name: 'Mourning Dove', zones: ['canopy'] },
        { common_name: 'American Crow', zones: ['canopy'] },
        { common_name: 'Dark-eyed Junco', zones: ['canopy'] },
        { common_name: 'Carolina Wren', zones: ['canopy'] },
        { common_name: 'Eastern Bluebird', zones: ['canopy'] },
        { common_name: 'Northern Cardinal', zones: ['canopy'] },
        { common_name: 'American Robin', zones: ['canopy'] },
        { common_name: 'House Finch', zones: ['canopy'] },
        {
          common_name: 'Black-crowned Night Heron',
          zones: ['water', 'shore'],
          biomes: ['wetland'],
          anchors: { feet: [268, 434] }
        }
      ],
      props: [
        {
          slug: 'scene-pond',
          name: 'Woodland Pond',
          layer: 'back',
          category: 'scene',
          anchor: 'none',
          contexts: ['shadowbox'],
          zones: ['water', 'shore'],
          biomes: ['wetland'],
          surface_y: 0.72,
          file: 'props/scene-pond.svg'
        }
      ]
    });

    const species = [
      'Mourning Dove',
      'American Crow',
      'Dark-eyed Junco',
      'Carolina Wren',
      'Eastern Bluebird',
      'Northern Cardinal',
      'American Robin',
      'House Finch',
      'Black-crowned Night Heron'
    ];

    // Visible dock reserves 168 stage units below base bird feet (42 bird tail/feet pad + 50 pill/details + 76 dock)
    const layout = computeShadowboxLayout(pondCatalog, species, 1000, { minBaseFeetClearancePx: 168 });
    const heron = layout.placements.get('Black-crowned Night Heron')!;
    const robin = layout.placements.get('American Robin')!;

    expect(heron.zone).toBe('water');
    expect(layout.sceneProp?.slug).toBe('scene-pond');
    expect(layout.habitatKind).toBe('pond');
    expect(layout.hasRightBaseBirds).toBe(true);
    // Heron stands directly inside the right-side woodland pond cove (x ~ 744..1186), never over the oak trunk (x ~ 552..734)
    expect(heron.cx).toBeGreaterThan(760);
    expect(heron.cx).toBeLessThan(1170);
    expect(layout.sceneBandBottomPx).toBeGreaterThanOrEqual(100);
    expect(layout.groundLiftPx).toBeGreaterThanOrEqual(90);

    // Heron feet + bottom box padding (30px) + species pill & Details button (48px) stay strictly above the 76px dock
    const treeH = Math.max(layout.baseTreeH, 1000);
    const heronBottomWithDetails = heron.anchorY + heron.sizePx * (1 - 434 / 512) + 48;
    expect(heronBottomWithDetails).toBeLessThanOrEqual(treeH - 76);

    // Heron crown stays cleanly below Tier 1 canopy bird species pill
    const heronTopY = heron.anchorY - heron.sizePx * (434 / 512);
    const robinPillBottomY = robin.anchorY + robin.sizePx * (1 - 416 / 512) + 24;
    expect(heronTopY).toBeGreaterThan(robinPillBottomY);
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
