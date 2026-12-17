import type {
  Achievement,
  Detection,
  FrameLayout,
  FrameNow,
  FrameProfile,
  MediaStyle,
  RangeMode,
  SpeciesFacts,
  SpeciesSummary,
  StateResponse,
  UISettings,
  WidgetManifest
} from './types';
import type { PaperCatalog } from './paperbirb';

const STORAGE_KEY = 'perchframe_demo_sandbox_v3';
const PAPERBIRB_RAW_BASE = 'https://raw.githubusercontent.com/ahze/PaperBIRB/main/';
const FUGLE_BASE =
  'https://raw.githubusercontent.com/arnegiacomo/fugleramme/7f5e73e8a225128c9572aa8e820395881d26473a/assets/artwork/classic/';
const INKY_BASE =
  'https://raw.githubusercontent.com/veteranbv/inky-bird/97884f2ad47d035dcec9f04627be0660200c16c1/catalog/species/';

interface DemoBirdSeed {
  slug: string;
  common_name: string;
  scientific_name: string;
  species_code: string;
  classic_file: string;
  inky_file: string;
  photo_url: string;
  blurb: string;
  facts: SpeciesFacts;
  call_hz: [number, number, number];
  is_rare?: boolean;
}

const DEMO_BIRDS: DemoBirdSeed[] = [
  {
    slug: 'northern-cardinal',
    common_name: 'Northern Cardinal',
    scientific_name: 'Cardinalis cardinalis',
    species_code: 'norcar',
    classic_file: 'birds/cardinalis-cardinalis-2.webp',
    inky_file: '9083-northern-cardinal/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/5/5c/Male_northern_cardinal_in_Central_Park_%2852612%29.jpg/960px-Male_northern_cardinal_in_Central_Park_%2852612%29.jpg',
    blurb:
      'A brilliant crimson songbird whose clear whistling phrases carry across hedges at dawn. Mated pairs stay together year-round and often duet from neighboring branches.',
    facts: {
      family: 'Cardinals & Grosbeaks',
      habitat: 'Woodland edges, hedgerows & backyard feeders',
      diet: 'Sunflower seeds, berries & beetles',
      size: '8.3–9.1 in · 1.5 oz',
      season: 'Year-round resident',
      song: 'Clear whistled "cheer-cheer-cheer, purty-purty-purty"',
      note: 'Both male and female cardinals sing — females often whistle from the nest to signal their mate.',
      conservation: 'Least Concern'
    },
    call_hz: [2450, 1750, 2650]
  },
  {
    slug: 'blue-jay',
    common_name: 'Blue Jay',
    scientific_name: 'Cyanocitta cristata',
    species_code: 'blujay',
    classic_file: 'birds/cyanocitta-cristata-2.webp',
    inky_file: '8229-blue-jay/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/f/f4/Blue_jay_in_PP_%2830960%29.jpg/960px-Blue_jay_in_PP_%2830960%29.jpg',
    blurb:
      'Bold, crested, and fiercely intelligent, Blue Jays cache thousands of acorns every autumn and act as the neighborhood watch whenever a hawk flies over.',
    facts: {
      family: 'Crows & Jays',
      habitat: 'Oak forests, parks & shaded neighborhoods',
      diet: 'Acorns, peanuts, seeds & insects',
      size: '9.8–11.8 in · 3.0 oz',
      season: 'Year-round resident',
      song: 'Ringing "jeer-jeer" call plus bell-like flute notes',
      note: 'Their feathers contain zero blue pigment — microscopic air pockets scatter light into vivid cobalt blue.',
      conservation: 'Least Concern'
    },
    call_hz: [1650, 1480, 1720]
  },
  {
    slug: 'american-goldfinch',
    common_name: 'American Goldfinch',
    scientific_name: 'Spinus tristis',
    species_code: 'amegfi',
    classic_file: 'birds/spinus-tristis.webp',
    inky_file: '145310-american-goldfinch/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/d/d9/Carduelis_tristis_-Michigan%2C_USA_-male-8.jpg/960px-Carduelis_tristis_-Michigan%2C_USA_-male-8.jpg',
    blurb:
      'Acrobatic yellow finches that bounce across the sky calling "po-ta-to-chip" on every wingbeat and cling upside-down to coneflower and thistle seedheads.',
    facts: {
      family: 'Finches',
      habitat: 'Weedy meadows, gardens & nyjer feeders',
      diet: 'Thistle, coneflower & sunflower seeds',
      size: '4.3–5.1 in · 0.5 oz',
      season: 'Year-round',
      song: 'Bouncy "po-ta-to-chip" flight call and sweet canary warble',
      note: 'One of the strictest vegetarians in the bird world, waiting until late summer thistles bloom to nest.',
      conservation: 'Least Concern'
    },
    call_hz: [3300, 3950, 3550]
  },
  {
    slug: 'eastern-bluebird',
    common_name: 'Eastern Bluebird',
    scientific_name: 'Sialia sialis',
    species_code: 'easblu',
    classic_file: 'birds/sialia-sialis-2.webp',
    inky_file: '12942-eastern-bluebird/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/0/00/Sialia_sialis_-Michigan%2C_USA_-pair-8c.jpg/960px-Sialia_sialis_-Michigan%2C_USA_-pair-8c.jpg',
    blurb:
      'Royal-blue above and warm rust below, Eastern Bluebirds scan lawns from low fenceposts and drop down gracefully to pluck crickets and winter berries.',
    facts: {
      family: 'Thrushes',
      habitat: 'Open lawns, orchards & nest-box meadows',
      diet: 'Caterpillars, beetles & winter berries',
      size: '6.3–8.3 in · 1.1 oz',
      season: 'Year-round',
      song: 'Soft, liquid "tu-a-wee" warble',
      note: 'Can spot a tiny caterpillar moving in tall grass from more than 60 feet away.',
      conservation: 'Least Concern'
    },
    call_hz: [2100, 2480, 1950]
  },
  {
    slug: 'carolina-wren',
    common_name: 'Carolina Wren',
    scientific_name: 'Thryothorus ludovicianus',
    species_code: 'carwre',
    classic_file: 'birds/thryothorus-ludovicianus-2.webp',
    inky_file: '7513-carolina-wren/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/d/d3/Carolina_wren_%2814391%29.jpg/960px-Carolina_wren_%2814391%29.jpg',
    blurb:
      'Barely heavier than three quarters, this cinnamon wren with a bold white eyebrow packs enough volume to echo across an entire block with its rolling "teakettle" song.',
    facts: {
      family: 'Wrens',
      habitat: 'Porches, brush piles & tangled vine thickets',
      diet: 'Spiders, beetles & suet crumbs',
      size: '4.7–5.5 in · 0.7 oz',
      season: 'Year-round resident',
      song: 'Loud ringing "teakettle-teakettle-teakettle!"',
      note: 'Famous for nesting in hanging flowerpots, watering cans, and forgotten porch boots.',
      conservation: 'Least Concern'
    },
    call_hz: [2900, 3600, 2750]
  },
  {
    slug: 'black-capped-chickadee',
    common_name: 'Black-capped Chickadee',
    scientific_name: 'Poecile atricapillus',
    species_code: 'bkcchi',
    classic_file: 'birds/poecile-atricapillus-2.webp',
    inky_file: '144815-black-capped-chickadee/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/4/4a/Poecile-atricapilla-001.jpg/960px-Poecile-atricapilla-001.jpg',
    blurb:
      'Curious and fearless, chickadees dart in one at a time to grab a single sunflower seed, tuck it under their toes on a twig, and hammer it open.',
    facts: {
      family: 'Tits & Chickadees',
      habitat: 'Mixed woods, birches & backyard feeders',
      diet: 'Insects, spiders & black-oil sunflower seeds',
      size: '4.7–5.9 in · 0.4 oz',
      season: 'Year-round resident',
      song: 'Pure two-note whistle "fee-bee" and "chicka-dee-dee-dee"',
      note: 'Grows fresh memory neurons every autumn to remember thousands of hidden winter seed caches.',
      conservation: 'Least Concern'
    },
    call_hz: [3650, 3150, 3150]
  },
  {
    slug: 'dark-eyed-junco',
    common_name: 'Dark-eyed Junco',
    scientific_name: 'Junco hyemalis',
    species_code: 'daejun',
    classic_file: 'birds/junco-hyemalis-2.webp',
    inky_file: '10094-dark-eyed-junco/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/5/55/Junco_hyemalis_hyemalis_CT1_%28cropped%29.jpg/960px-Junco_hyemalis_hyemalis_CT1_%28cropped%29.jpg',
    blurb:
      'Crisp slate-gray "snowbirds" that hop beneath feeders in lively winter flocks, flashing bright white outer tail feathers whenever they lift into nearby evergreens.',
    facts: {
      family: 'New World Sparrows',
      habitat: 'Conifer edges & ground beneath feeders',
      diet: 'Millet, weed seeds & small insects',
      size: '5.5–6.3 in · 0.7 oz',
      season: 'Winter & cool-season visitor',
      song: 'Musical silver bell trill and sharp "smack" chips',
      note: 'Nicknamed the "snowbird" across North America for arriving right ahead of the first cold snap.',
      conservation: 'Least Concern'
    },
    call_hz: [3800, 3850, 3900]
  },
  {
    slug: 'pileated-woodpecker',
    common_name: 'Pileated Woodpecker',
    scientific_name: 'Dryocopus pileatus',
    species_code: 'pilwoo',
    classic_file: 'birds/dryocopus-pileatus.webp',
    inky_file: '17855-pileated-woodpecker/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/1/12/PileatedWoodpeckerFeedingonTree%2C_crop.jpg/960px-PileatedWoodpeckerFeedingonTree%2C_crop.jpg',
    blurb:
      'Crow-sized and flaming-crested, North America’s largest woodpecker announces itself with wild jungle-like laughter and deep rectangular excavations in old oaks.',
    facts: {
      family: 'Woodpeckers',
      habitat: 'Mature hardwoods & tall backyard oaks',
      diet: 'Carpenter ants, wood-boring larvae & wild berries',
      size: '15.8–19.3 in · 10.5 oz',
      season: 'Year-round resident',
      song: 'Resonant "wuk-wuk-wuk-wuk" laughter and booming drum',
      note: 'Abandoned Pileated nest cavities shelter owls, wood ducks, bats, and flying squirrels.',
      conservation: 'Least Concern'
    },
    call_hz: [1850, 1920, 1780],
    is_rare: true
  },
  {
    slug: 'ruby-throated-hummingbird',
    common_name: 'Ruby-throated Hummingbird',
    scientific_name: 'Archilochus colubris',
    species_code: 'rthhum',
    classic_file: 'birds/archilochus-colubris.webp',
    inky_file: '6432-ruby-throated-hummingbird/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/7/7c/Archilochus_colubris_-flying_-male-8.jpg/960px-Archilochus_colubris_-flying_-male-8.jpg',
    blurb:
      'An emerald jewel weighing less than a nickel that beats its wings 53 times per second, hovering backward and sideways between salvia blossoms.',
    facts: {
      family: 'Hummingbirds',
      habitat: 'Flower gardens, woodland clearings & nectar feeders',
      diet: 'Floral nectar, gnats & tree sap',
      size: '2.8–3.5 in · 0.12 oz',
      season: 'Spring & summer migrant',
      song: 'Rapid high-pitched "chew-dit" chatter',
      note: 'Flies 500 miles nonstop across the Gulf of Mexico twice a year in a single 18-hour flight.',
      conservation: 'Least Concern'
    },
    call_hz: [4400, 4700, 4250],
    is_rare: true
  },
  {
    slug: 'american-robin',
    common_name: 'American Robin',
    scientific_name: 'Turdus migratorius',
    species_code: 'amerob',
    classic_file: 'birds/turdus-migratorius.webp',
    inky_file: '12727-american-robin/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/9/97/American_robin_%2871307%29.jpg/960px-American_robin_%2871307%29.jpg',
    blurb:
      'Warm brick-red breasted thrushes whose liquid caroling starts before sunrise and carries through dewy lawns and berry-laden dogwoods.',
    facts: {
      family: 'Thrushes',
      habitat: 'Lawns, gardens & fruiting trees',
      diet: 'Earthworms, cherries, holly & dogwood berries',
      size: '9.1–11.0 in · 2.7 oz',
      season: 'Year-round',
      song: 'Rolling carol "cheerily, cheer-up, cheer-up, cheerily"',
      note: 'Often one of the very first voices in the dawn chorus, starting 45 minutes before sunrise.',
      conservation: 'Least Concern'
    },
    call_hz: [2200, 2550, 2050]
  },
  {
    slug: 'red-bellied-woodpecker',
    common_name: 'Red-bellied Woodpecker',
    scientific_name: 'Melanerpes carolinus',
    species_code: 'rebwoo',
    classic_file: 'birds/melanerpes-carolinus.webp',
    inky_file: '18205-red-bellied-woodpecker/portrait.png',
    photo_url:
      'https://thumb.wikimedia.org/wikipedia/commons/thumb/1/12/Red-bellied_Woodpecker-27527.jpg/960px-Red-bellied_Woodpecker-27527.jpg',
    blurb:
      'Zebra-backed with a bright scarlet hood, Red-bellied Woodpeckers give a rolling "kwirr" call from high branches before swooping down to suet cakes.',
    facts: {
      family: 'Woodpeckers',
      habitat: 'Deciduous woods, shade trees & suet feeders',
      diet: 'Beetles, acorns, fruit & suet',
      size: '9.4 in · 2.2 oz',
      season: 'Year-round resident',
      song: 'Rolling "kwirr" trill and sharp "churr" calls',
      note: 'Can extend its barbed tongue nearly two inches past its beak tip to snare wood-boring grubs.',
      conservation: 'Least Concern'
    },
    call_hz: [2000, 2150, 1980]
  }
];

const BUILTIN_WIDGETS: WidgetManifest[] = [
  {
    id: 'bird_hero',
    name: 'Bird Hero',
    author: 'PerchFrame',
    version: '1.0.0',
    description: 'Bird artwork with name, scientific name & auto-unique slot',
    builtin: true,
    has_header: false,
    default_frameless: true,
    default_size: { w: 6, h: 6 },
    min_size: { w: 2, h: 3 },
    config_fields: [
      { key: 'slot', label: 'Bird Slot', type: 'select', options: ['auto', '1', '2', '3', '4', '5', '6'], default: 'auto' },
      { key: 'show_name', label: 'Show Name', type: 'bool', default: true },
      { key: 'show_sci', label: 'Show Scientific Name', type: 'bool', default: true },
      { key: 'show_badge', label: 'Show Match & Time', type: 'bool', default: true }
    ]
  },
  {
    id: 'bird_strip',
    name: 'Recent Birds Strip',
    author: 'PerchFrame',
    version: '1.0.0',
    description: 'Compact strip of the last 3-6 unique species seen today',
    builtin: true,
    has_header: true,
    default_frameless: false,
    default_size: { w: 12, h: 3 },
    min_size: { w: 4, h: 2 },
    config_fields: [
      { key: 'start_at', label: 'Start At Bird', type: 'select', options: ['auto', '1', '2', '3', '4', '5', '6'], default: 'auto' },
      { key: 'count', label: 'Bird Count', type: 'select', options: ['3', '4', '5', '6'], default: '4' },
      { key: 'show_time', label: 'Show Time', type: 'bool', default: true }
    ]
  },
  {
    id: 'clock',
    name: 'Clock & Date',
    author: 'PerchFrame',
    version: '1.0.0',
    description: 'Local time and formatted date',
    builtin: true,
    has_header: true,
    default_size: { w: 3, h: 2 },
    min_size: { w: 2, h: 1 },
    config_fields: [
      { key: 'hour24', label: '24-Hour Clock', type: 'bool', default: false },
      { key: 'show_date', label: 'Show Date', type: 'bool', default: true }
    ]
  },
  {
    id: 'weather',
    name: 'Local Weather',
    author: 'PerchFrame',
    version: '1.0.0',
    description: 'Current temperature, condition, and sunrise/sunset',
    builtin: true,
    has_header: true,
    default_size: { w: 3, h: 2 },
    min_size: { w: 2, h: 1 },
    config_fields: [
      { key: 'unit', label: 'Temperature Unit', type: 'select', options: ['F', 'C'], default: 'F' },
      { key: 'show_sun', label: 'Show Sunrise/Sunset', type: 'bool', default: true }
    ]
  },
  {
    id: 'field_guide',
    name: 'Field Guide',
    author: 'PerchFrame',
    version: '1.0.0',
    description: 'Habitat, diet, size, and curated bird note',
    builtin: true,
    has_header: true,
    default_size: { w: 6, h: 3 },
    min_size: { w: 3, h: 2 },
    config_fields: [
      { key: 'show_traits', label: 'Show Traits', type: 'bool', default: true },
      { key: 'show_note', label: 'Show Curated Note', type: 'bool', default: true }
    ]
  },
  {
    id: 'recent_log',
    name: 'Last Seen Log',
    author: 'PerchFrame',
    version: '1.0.0',
    description: 'Timestamped list of recent backyard sightings',
    builtin: true,
    has_header: true,
    default_size: { w: 6, h: 3 },
    min_size: { w: 3, h: 2 },
    config_fields: [
      { key: 'limit', label: 'Max Rows', type: 'select', options: ['3', '5', '8', '10'], default: '5' },
      { key: 'show_time', label: 'Show Time', type: 'bool', default: true }
    ]
  },
  {
    id: 'hourly_chart',
    name: 'Hourly Activity',
    author: 'PerchFrame',
    version: '1.0.0',
    description: "Today's hourly call activity bar chart",
    builtin: true,
    has_header: true,
    default_size: { w: 6, h: 2 },
    min_size: { w: 3, h: 1 },
    config_fields: [{ key: 'show_labels', label: 'Show Hour Labels', type: 'bool', default: false }]
  },
  {
    id: 'yard_tally',
    name: 'Yard Tally',
    author: 'PerchFrame',
    version: '1.0.0',
    description: "Today's species and total call count",
    builtin: true,
    has_header: false,
    default_size: { w: 6, h: 1 },
    min_size: { w: 3, h: 1 },
    config_fields: [{ key: 'show_brand', label: 'Show Brand Stamp', type: 'bool', default: true }]
  },
  {
    id: 'yard_title',
    name: 'Yard Header',
    author: 'PerchFrame',
    version: '1.0.0',
    description: 'Yard title and live source status indicator',
    builtin: true,
    has_header: false,
    default_size: { w: 6, h: 1 },
    min_size: { w: 3, h: 1 },
    config_fields: [{ key: 'show_status', label: 'Show Source Status', type: 'bool', default: true }]
  }
];

function defaultLiveLayout(): FrameLayout {
  return {
    cols: 12,
    rows: 8,
    order: 'sequence',
    framed_mat: false,
    overlay: { enabled: true, floating: true, show_title: true, show_time: true, show_weather: true, show_controls: true },
    tiles: [
      {
        id: 't1',
        type: 'bird_hero',
        x: 0,
        y: 0,
        w: 12,
        h: 8,
        z: 1,
        surface: 'frameless',
        frameless: true,
        config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true }
      }
    ],
    slides: [
      {
        id: 's1',
        kind: 'custom',
        name: 'Gallery',
        repeat_every: 1,
        framed_mat: false,
        overlay: { enabled: true, floating: true, show_title: true, show_time: true, show_weather: true, show_controls: true },
        tiles: [
          {
            id: 't1',
            type: 'bird_hero',
            x: 0,
            y: 0,
            w: 12,
            h: 8,
            z: 1,
            surface: 'frameless',
            frameless: true,
            config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true }
          }
        ]
      },
      {
        id: 's2',
        kind: 'custom',
        name: 'Field Guide',
        media_style: 'illustrated',
        framed_mat: true,
        overlay: { enabled: true, show_title: true, show_time: true, show_weather: true, show_controls: true },
        tiles: [
          {
            id: 't3',
            type: 'bird_hero',
            x: 0,
            y: 0,
            w: 6,
            h: 8,
            z: 1,
            surface: 'frameless',
            frameless: true,
            config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true }
          },
          {
            id: 't4',
            type: 'field_guide',
            x: 6,
            y: 0,
            w: 6,
            h: 5,
            z: 2,
            surface: 'card',
            show_header: true,
            config: { show_traits: true, show_note: true }
          },
          {
            id: 't5',
            type: 'recent_log',
            x: 6,
            y: 5,
            w: 6,
            h: 3,
            z: 2,
            surface: 'card',
            show_header: true,
            config: { limit: '4', show_time: true }
          }
        ]
      },
      {
        id: 's3',
        kind: 'custom',
        name: 'Recent Quartet',
        min_birds: 2,
        framed_mat: true,
        overlay: { enabled: true, show_title: true, show_time: true, show_weather: true, show_controls: true },
        tiles: [
          { id: 't6', type: 'bird_hero', x: 0, y: 0, w: 6, h: 4, z: 1, surface: 'frameless', frameless: true, config: { slot: 'auto', show_name: true, show_sci: false, show_badge: true } },
          { id: 't7', type: 'bird_hero', x: 6, y: 0, w: 6, h: 4, z: 1, surface: 'frameless', frameless: true, config: { slot: 'auto', show_name: true, show_sci: false, show_badge: true } },
          { id: 't8', type: 'bird_hero', x: 0, y: 4, w: 6, h: 4, z: 1, surface: 'frameless', frameless: true, config: { slot: 'auto', show_name: true, show_sci: false, show_badge: true } },
          { id: 't9', type: 'bird_hero', x: 6, y: 4, w: 6, h: 4, z: 1, surface: 'frameless', frameless: true, config: { slot: 'auto', show_name: true, show_sci: false, show_badge: true } }
        ]
      },
      { id: 's4', kind: 'shadowbox', name: 'Shadowbox', framed_mat: false, overlay: { enabled: true, show_title: true, show_time: true, show_weather: true, show_controls: true }, tiles: [] }
    ]
  };
}

function defaultEInkLayout(): FrameLayout {
  return {
    cols: 12,
    rows: 8,
    order: 'sequence',
    framed_mat: true,
    overlay: { enabled: true, show_title: true, show_time: false, show_weather: true, show_controls: false },
    tiles: [],
    slides: [
      {
        id: 's1',
        kind: 'custom',
        name: 'Field Guide',
        duration_sec: 0,
        media_style: 'illustrated',
        framed_mat: true,
        overlay: { enabled: true, show_title: true, show_time: false, show_weather: true, show_controls: false },
        tiles: [
          { id: 't1', type: 'bird_hero', x: 0, y: 0, w: 6, h: 8, z: 1, surface: 'frameless', frameless: true, config: { slot: 'auto', show_name: true, show_sci: true, show_badge: true } },
          { id: 't2', type: 'field_guide', x: 6, y: 0, w: 6, h: 5, z: 2, surface: 'card', show_header: true, config: { show_traits: true, show_note: true } },
          { id: 't3', type: 'recent_log', x: 6, y: 5, w: 6, h: 3, z: 2, surface: 'card', show_header: true, config: { limit: '4', show_time: true } }
        ]
      },
      {
        id: 's2',
        kind: 'custom',
        name: 'Yard Snapshot',
        min_birds: 2,
        duration_sec: 0,
        media_style: 'illustrated',
        framed_mat: true,
        overlay: { enabled: true, show_title: true, show_time: false, show_weather: true, show_controls: false },
        tiles: [
          { id: 't4', type: 'bird_hero', x: 0, y: 0, w: 6, h: 5, z: 1, surface: 'frameless', frameless: true, config: { slot: '1', show_name: true, show_sci: false, show_badge: true } },
          { id: 't5', type: 'bird_hero', x: 6, y: 0, w: 6, h: 5, z: 1, surface: 'frameless', frameless: true, config: { slot: '2', show_name: true, show_sci: false, show_badge: true } },
          { id: 't6', type: 'hourly_chart', x: 0, y: 5, w: 8, h: 3, z: 2, surface: 'card', show_header: true, config: { show_labels: true } },
          { id: 't7', type: 'yard_tally', x: 8, y: 5, w: 4, h: 3, z: 2, surface: 'card', config: { show_brand: true } }
        ]
      }
    ]
  };
}

function slugify(name: string): string {
  return name.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-+|-+$/g, '');
}

let sandboxRouteBase = '';

// CC0 (Public Domain Dedication) research-grade field recordings from iNaturalist:
// northern-cardinal (#382288848), blue-jay (#349599336), american-goldfinch (#401302736),
// eastern-bluebird (#202192628), carolina-wren (#239677398), black-capped-chickadee (#158157282),
// dark-eyed-junco (#113490722), pileated-woodpecker (#350338979), ruby-throated-hummingbird (#184530932),
// american-robin (#174369919), red-bellied-woodpecker (#145578098).
function synthesizeBirdCallWav(slug: string): string {
  const cleanSlug = slugify(slug);
  const seed = DEMO_BIRDS.find((b) => b.slug === cleanSlug) ?? DEMO_BIRDS[0];
  return `${sandboxRouteBase}/demo-audio/${seed.slug}.mp3`;
}

export function resolveDemoPhotoUrl(slug: string, style: MediaStyle | string): string {
  const cleanSlug = slugify(slug.replace(/\.(jpg|jpeg|png|webp|svg)$/i, ''));
  const bird = DEMO_BIRDS.find((b) => b.slug === cleanSlug) ?? DEMO_BIRDS[0];
  const st = (style || 'paperbirb').toLowerCase();
  if (st === 'classic') {
    return `${FUGLE_BASE}${bird.classic_file}`;
  }
  if (st === 'illustrated') {
    return `${INKY_BASE}${bird.inky_file}`;
  }
  if (st === 'photo') {
    return bird.photo_url;
  }
  return `${PAPERBIRB_RAW_BASE}birds/${bird.slug}.svg`;
}

interface SandboxPersistence {
  settings: UISettings;
  frames: FrameProfile[];
  detections: Detection[];
  nextDetId: number;
}

function formatDateYMD(d: Date): string {
  const y = d.getFullYear();
  const m = String(d.getMonth() + 1).padStart(2, '0');
  const day = String(d.getDate()).padStart(2, '0');
  return `${y}-${m}-${day}`;
}

function formatTimeHMS(d: Date): string {
  return [d.getHours(), d.getMinutes(), d.getSeconds()].map((v) => String(v).padStart(2, '0')).join(':');
}

function createInitialSandbox(): SandboxPersistence {
  const settings: UISettings = {
    setup_completed: true,
    title: 'Backyard Birds',
    birdnet_url: 'birdweather://demo',
    theme: 'dark',
    media_style: 'paperbirb',
    enabled_media: ['paperbirb', 'classic', 'illustrated', 'photo'],
    default_media_mode: 'priority',
    default_media_rotate_hours: 2,
    props_mode: 'fun',
    gallery_layout: 'centered',
    view_mode: 'single',
    rotate_sec: 16,
    night_mode: 'off',
    night_start: 21,
    night_end: 6,
    sunset_offset_min: 30,
    sunrise_offset_min: -15,
    critter_mode: 'show',
    has_audio: true,
    chime: true
  };

  const baseFrame = (overrides: Partial<FrameProfile> & { id: string; name: string }): FrameProfile => ({
    default_view: 'gallery',
    view_mode: 'single',
    cycle_views: ['gallery', 'shadowbox'],
    view_cycle_min: 5,
    gallery_layout: 'centered',
    layout: defaultLiveLayout(),
    theme: 'dark',
    inherit_artwork: true,
    media_style: 'paperbirb',
    media_mode: 'priority',
    media_priority: ['paperbirb', 'classic', 'illustrated', 'photo'],
    media_rotate_hours: 2,
    media_rotate_offset: 0,
    props_mode: 'fun',
    critter_mode: 'show',
    rotate_sec: 16,
    night_mode: 'off',
    night_start: 21,
    night_end: 6,
    chime: true,
    has_audio: true,
    hide_dock: false,
    ui_scale: 100,
    active_media_style: 'paperbirb',
    ...overrides
  });

  const frames: FrameProfile[] = [
    baseFrame({ id: 'default', name: 'House Style', inherit_artwork: false }),
    baseFrame({
      id: 'frame-kitchen',
      name: 'Kitchen Frame (Onn 10.1")',
      theme: 'paper',
      online: true,
      native_app: true,
      ui_scale: 115,
      current: { view: 'gallery', bird: 'Northern Cardinal', night: false }
    }),
    baseFrame({
      id: 'study-trmnl',
      name: 'Study Desk TRMNL',
      device_type: 'eink',
      eink_preset: 'trmnl',
      eink_width: 800,
      eink_height: 480,
      eink_dither: '1bit',
      eink_format: 'png',
      eink_battery_v: 4.12,
      eink_rssi: -58,
      eink_fw: '1.5.2',
      theme: 'paper',
      inherit_artwork: false,
      media_style: 'illustrated',
      media_priority: ['illustrated', 'classic'],
      active_media_style: 'illustrated',
      layout: defaultEInkLayout(),
      online: true
    })
  ];

  const now = new Date();
  const sources = ['Cedar Feeder Mic', 'Garden Pergola Mic', 'Oak Canopy Mic'];
  const scheduleOffsetsMin = [3, 9, 17, 26, 38, 52, 67, 84, 105, 128, 152, 180, 210, 245, 290, 340];
  const birdIndices = [0, 1, 2, 0, 4, 3, 5, 7, 6, 8, 1, 9, 2, 0, 5, 10];

  const detections: Detection[] = scheduleOffsetsMin.map((minsAgo, idx) => {
    const dt = new Date(now.getTime() - minsAgo * 60 * 1000);
    const b = DEMO_BIRDS[birdIndices[idx % birdIndices.length] % DEMO_BIRDS.length];
    const id = 200 - idx;
    const conf = 83 + ((idx * 7) % 16);
    return {
      id,
      date: formatDateYMD(dt),
      time: formatTimeHMS(dt),
      timestamp: dt.toISOString(),
      common_name: b.common_name,
      scientific_name: b.scientific_name,
      species_code: b.species_code,
      confidence: conf,
      source: sources[idx % sources.length],
      verified: idx === 0 || idx === 3 ? 'confirmed' : '',
      locked: false,
      audio_url: synthesizeBirdCallWav(b.slug),
      photo_url: resolveDemoPhotoUrl(b.slug, 'paperbirb'),
      is_life_bird: b.slug === 'pileated-woodpecker'
    };
  });

  return {
    settings,
    frames,
    detections,
    nextDetId: 201
  };
}

let storeState: SandboxPersistence | null = null;

function loadStore(): SandboxPersistence {
  if (storeState) {
    for (const d of storeState.detections) {
      const slug = slugify(d.common_name);
      d.audio_url = synthesizeBirdCallWav(slug);
    }
    return storeState;
  }
  try {
    const raw = localStorage.getItem(STORAGE_KEY);
    if (raw) {
      const parsed = JSON.parse(raw) as SandboxPersistence;
      if (parsed && Array.isArray(parsed.frames) && Array.isArray(parsed.detections) && parsed.settings) {
        for (const d of parsed.detections) {
          if (d.confidence <= 1.5) d.confidence = Math.round(d.confidence * 100);
          d.audio_url = synthesizeBirdCallWav(slugify(d.common_name));
        }
        storeState = parsed;
        return parsed;
      }
    }
  } catch {
    // Ignore storage errors in private mode
  }
  storeState = createInitialSandbox();
  return storeState;
}

function persistStore() {
  if (!storeState) return;
  try {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(storeState));
  } catch {
    // Ignore quota errors
  }
}

function effectiveStyleForFrame(fp: FrameProfile, settings: UISettings): MediaStyle {
  if (!fp.inherit_artwork && fp.media_style) return fp.media_style;
  if (fp.media_priority?.length && !fp.inherit_artwork) return fp.media_priority[0];
  return settings.media_style || 'paperbirb';
}

function buildStateResponse(range: RangeMode, frameId: string): StateResponse {
  const st = loadStore();
  const now = new Date();
  const todayStr = formatDateYMD(now);
  const frame =
    st.frames.find((f) => f.id.toLowerCase() === frameId.toLowerCase()) ??
    st.frames[0];
  const style = effectiveStyleForFrame(frame, st.settings);
  const activeFrame: FrameProfile = {
    ...frame,
    active_media_style: style
  };

  const filteredDets = st.detections.filter((d) => {
    if (range === 'today') return d.date === todayStr || st.detections.indexOf(d) < 12;
    return true;
  });

  const hourly = new Array<number>(24).fill(0);
  const fallbackHours = [0, 0, 0, 0, 0, 2, 6, 11, 14, 12, 8, 5, 4, 3, 4, 6, 7, 5, 2, 0, 0, 0, 0, 0];
  for (let h = 0; h < 24; h++) {
    hourly[h] = h <= now.getHours() ? fallbackHours[h] : 0;
  }
  for (const d of filteredDets) {
    const hh = Number(d.time.split(':')[0]);
    if (Number.isFinite(hh) && hh >= 0 && hh < 24) {
      hourly[hh] = Math.max(hourly[hh], 1);
    }
  }

  const bySpecies = new Map<string, SpeciesSummary>();
  for (const d of filteredDets) {
    const seed = DEMO_BIRDS.find((b) => b.common_name === d.common_name);
    const slug = seed?.slug ?? slugify(d.common_name);
    const existing = bySpecies.get(d.common_name);
    const photoUrl = `/api/photo/${slug}.jpg?style=${encodeURIComponent(style)}&order=${encodeURIComponent(style)}`;
    if (!existing) {
      bySpecies.set(d.common_name, {
        common_name: d.common_name,
        scientific_name: d.scientific_name,
        species_code: d.species_code,
        count: 1,
        first_heard: d.time,
        last_heard: d.time,
        avg_confidence: d.confidence,
        max_confidence: d.confidence,
        last_source: d.source,
        last_time: d.time,
        latest_id: d.id,
        audio_url: synthesizeBirdCallWav(slug),
        photo_url: photoUrl,
        blurb: seed?.blurb ?? '',
        is_life_bird: Boolean(d.is_life_bird),
        is_rare: Boolean(seed?.is_rare)
      });
    } else {
      existing.count += 1;
      existing.first_heard = d.time;
      existing.max_confidence = Math.max(existing.max_confidence, d.confidence);
      existing.avg_confidence = Math.round((existing.avg_confidence + d.confidence) / 2);
    }
  }

  const species = Array.from(bySpecies.values());
  const detsWithStyle = filteredDets.map((d) => {
    const slug = slugify(d.common_name);
    return {
      ...d,
      audio_url: synthesizeBirdCallWav(slug),
      photo_url: `/api/photo/${slug}.jpg?style=${encodeURIComponent(style)}&order=${encodeURIComponent(style)}`
    };
  });

  const achievements: Achievement[] = [
    { id: 'dawn-chorus', title: 'Dawn Chorus', description: '5+ species heard before 9 AM', icon: 'sun', tier: 'gold', unlocked: true, detail: '8 species at 7:42 AM', progress: 100 },
    { id: 'woodpecker-knock', title: 'Timber Drummer', description: 'Spot a Pileated Woodpecker', icon: 'tree', tier: 'gold', unlocked: true, detail: 'Pileated Woodpecker verified', progress: 100 },
    { id: 'corvid-watch', title: 'Neighborhood Watch', description: 'Hear Blue Jays on 3 microphones', icon: 'crow', tier: 'silver', unlocked: true, detail: '3/3 microphones', progress: 100 },
    { id: 'winter-flock', title: 'Snowbird Flock', description: 'Welcome Dark-eyed Juncos & Chickadees', icon: 'spark', tier: 'silver', unlocked: true, progress: 100 },
    { id: 'life-25', title: 'Quarter Century Yard', description: 'Reach 25 species on your Life List', icon: 'trophy', tier: 'gold', unlocked: false, detail: `${Math.max(18, species.length + 9)} / 25 species`, progress: 76 }
  ];

  return {
    version: 'Demo Mode',
    title: st.settings.title || 'Backyard Birds (Demo)',
    updated_at: now.toISOString(),
    date_label: now.toLocaleDateString('en-US', { weekday: 'long', month: 'long', day: 'numeric' }),
    local_hour: now.getHours(),
    timezone: Intl.DateTimeFormat().resolvedOptions().timeZone || 'America/New_York',
    range,
    frame_id: activeFrame.id,
    frame: activeFrame,
    frames: st.frames.map((f) => ({ ...f, active_media_style: effectiveStyleForFrame(f, st.settings) })),
    active_media_style: style,
    birdnet_url: st.settings.birdnet_url || 'birdweather://demo',
    birdnet_online: true,
    has_pin: false,
    admin_unlocked: true,
    wallpanel_enabled: false,
    settings: st.settings,
    weather: {
      available: true,
      temp_f: 58,
      condition: 'Crisp & Sunny',
      icon: 'clear',
      sunrise: '7:12 AM',
      sunset: '5:18 PM',
      is_day: true,
      updated_at: now.toISOString()
    },
    streams: [
      { name: 'Cedar Feeder Mic', active: true },
      { name: 'Garden Pergola Mic', active: true },
      { name: 'Oak Canopy Mic', active: true }
    ],
    hourly,
    detections_today: detsWithStyle.length,
    species_today: species.length,
    life_list_count: Math.max(19, species.length + 9),
    detections: detsWithStyle,
    species,
    achievements,
    widgets: BUILTIN_WIDGETS,
    custom_widgets: {}
  };
}

async function renderDemoEInkBlob(width = 800, height = 480, theme = 'paper', dither = '1bit'): Promise<Blob> {
  const st = loadStore();
  const topDet = st.detections[0];
  const bird = DEMO_BIRDS.find((b) => b.common_name === topDet?.common_name) ?? DEMO_BIRDS[0];
  const canvas = document.createElement('canvas');
  canvas.width = Math.max(200, Math.min(1600, width || 800));
  canvas.height = Math.max(200, Math.min(1200, height || 480));
  const ctx = canvas.getContext('2d')!;
  const isMono = dither === '1bit';
  const darkTheme = theme === 'dark' || theme === 'slate' || theme === 'dusk';
  const bg = isMono ? '#f7f5ef' : darkTheme ? '#121815' : '#f4efe4';
  const fg = isMono ? '#111111' : darkTheme ? '#eef3ef' : '#1b221e';
  const accent = isMono ? '#111111' : '#2b7a4b';

  ctx.fillStyle = bg;
  ctx.fillRect(0, 0, canvas.width, canvas.height);
  ctx.strokeStyle = fg;
  ctx.lineWidth = 3;
  ctx.strokeRect(14, 14, canvas.width - 28, canvas.height - 28);

  ctx.fillStyle = fg;
  ctx.font = 'bold 18px Georgia, serif';
  ctx.fillText(st.settings.title || 'BACKYARD BIRDS', 34, 48);
  ctx.font = '15px ui-monospace, monospace';
  ctx.fillText('58°F · Crisp & Sunny', canvas.width - 220, 48);

  ctx.beginPath();
  ctx.moveTo(28, 64);
  ctx.lineTo(canvas.width - 28, 64);
  ctx.lineWidth = 1.5;
  ctx.stroke();

  ctx.fillStyle = accent;
  ctx.font = 'bold 36px Georgia, serif';
  ctx.fillText(bird.common_name, 38, 132);
  ctx.fillStyle = fg;
  ctx.font = 'italic 20px Georgia, serif';
  ctx.fillText(bird.scientific_name, 38, 162);

  ctx.font = '16px -apple-system, BlinkMacSystemFont, sans-serif';
  const lines = [
    `Habitat: ${bird.facts.habitat || ''}`,
    `Diet: ${bird.facts.diet || ''}`,
    `Song: ${bird.facts.song || ''}`,
    '',
    bird.facts.note || bird.blurb
  ];
  let y = 212;
  for (const line of lines) {
    const words = line.split(' ');
    let cur = '';
    for (const w of words) {
      const test = cur ? `${cur} ${w}` : w;
      if (ctx.measureText(test).width > canvas.width - 84) {
        ctx.fillText(cur, 38, y);
        y += 24;
        cur = w;
      } else {
        cur = test;
      }
    }
    if (cur) ctx.fillText(cur, 38, y);
    y += 26;
  }

  ctx.fillStyle = fg;
  ctx.font = 'bold 14px ui-monospace, monospace';
  ctx.fillText(`${st.detections.length} calls today · E-Ink ${canvas.width}×${canvas.height} (${dither || 'color'})`, 38, canvas.height - 32);

  return new Promise<Blob>((resolve) => {
    canvas.toBlob((b) => resolve(b || new Blob([], { type: 'image/png' })), 'image/png');
  });
}

type SSEListener = (ev: MessageEvent) => void;
const sseInstances = new Set<DemoEventSource>();

class DemoEventSource {
  static readonly CONNECTING = 0;
  static readonly OPEN = 1;
  static readonly CLOSED = 2;
  readonly CONNECTING = 0;
  readonly OPEN = 1;
  readonly CLOSED = 2;
  readyState = 1;
  url: string;
  withCredentials = false;
  onopen: ((ev: Event) => void) | null = null;
  onmessage: ((ev: MessageEvent) => void) | null = null;
  onerror: ((ev: Event) => void) | null = null;
  private listeners = new Map<string, Set<SSEListener>>();

  constructor(url: string | URL) {
    this.url = String(url);
    sseInstances.add(this);
    setTimeout(() => {
      if (this.readyState === 1) {
        this.onopen?.(new Event('open'));
        this.emit('version', { ui: 'demo-sandbox-v1' });
      }
    }, 20);
  }

  addEventListener(type: string, cb: EventListenerOrEventListenerObject) {
    const fn: SSEListener = typeof cb === 'function' ? (cb as SSEListener) : (e) => cb.handleEvent(e);
    if (!this.listeners.has(type)) this.listeners.set(type, new Set());
    this.listeners.get(type)!.add(fn);
  }

  removeEventListener(type: string, cb: EventListenerOrEventListenerObject) {
    const set = this.listeners.get(type);
    if (!set || typeof cb !== 'function') return;
    set.delete(cb as SSEListener);
  }

  dispatchEvent(): boolean {
    return true;
  }

  emit(type: string, payload: unknown) {
    if (this.readyState !== 1) return;
    const ev = new MessageEvent(type, { data: JSON.stringify(payload) });
    if (type === 'message') this.onmessage?.(ev);
    const set = this.listeners.get(type);
    if (set) {
      for (const fn of set) fn(ev);
    }
  }

  close() {
    this.readyState = 2;
    sseInstances.delete(this);
  }
}

function broadcastSSE(type: string, payload: unknown) {
  for (const es of sseInstances) {
    es.emit(type, payload);
  }
}

let cachedPaperCatalogPromise: Promise<PaperCatalog> | null = null;

async function fetchPaperCatalogDirect(realFetch: typeof window.fetch): Promise<PaperCatalog> {
  if (cachedPaperCatalogPromise) return cachedPaperCatalogPromise;
  cachedPaperCatalogPromise = realFetch(`${PAPERBIRB_RAW_BASE}catalog.json`)
    .then((r) => r.json())
    .then((idx: {
      canonical_anchors?: Record<string, [number, number]>;
      species?: Array<{
        common_name?: string;
        scientific_name?: string;
        relative_scale?: number;
        anchors?: Record<string, [number, number]>;
        archetype?: string;
      }>;
      props?: PaperCatalog['props'];
    }) => {
      const species_anchors: Record<string, Record<string, [number, number]>> = {};
      const species_scales: Record<string, number> = {};
      const species_archetypes: Record<string, string> = {};
      for (const sp of idx.species ?? []) {
        for (const rawKey of [sp.common_name, sp.scientific_name]) {
          const k = (rawKey || '').toLowerCase().trim();
          if (!k) continue;
          if (sp.anchors) species_anchors[k] = sp.anchors;
          if (sp.relative_scale) species_scales[k] = sp.relative_scale;
          if (sp.archetype) species_archetypes[k] = sp.archetype;
        }
      }
      return {
        canonical_anchors: idx.canonical_anchors ?? {},
        species_anchors,
        species_scales,
        species_archetypes,
        props: idx.props ?? []
      };
    })
    .catch(() => ({
      canonical_anchors: {},
      species_anchors: {},
      species_scales: {},
      species_archetypes: {},
      props: []
    }));
  return cachedPaperCatalogPromise;
}

function jsonResponse(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' }
  });
}

let arrivalCursor = 0;

export function triggerSimulatedArrival(lifeBird = false) {
  const st = loadStore();
  const pick = lifeBird
    ? DEMO_BIRDS.find((b) => b.slug === 'ruby-throated-hummingbird') ?? DEMO_BIRDS[8]
    : DEMO_BIRDS[arrivalCursor++ % DEMO_BIRDS.length];
  const now = new Date();
  const sources = ['Cedar Feeder Mic', 'Garden Pergola Mic', 'Oak Canopy Mic'];
  const det: Detection = {
    id: st.nextDetId++,
    date: formatDateYMD(now),
    time: formatTimeHMS(now),
    timestamp: now.toISOString(),
    common_name: pick.common_name,
    scientific_name: pick.scientific_name,
    species_code: pick.species_code,
    confidence: 89 + (st.nextDetId % 10),
    source: sources[st.nextDetId % sources.length],
    verified: '',
    locked: false,
    audio_url: synthesizeBirdCallWav(pick.slug),
    photo_url: `/api/photo/${pick.slug}.jpg?style=${encodeURIComponent(st.settings.media_style)}`,
    is_life_bird: lifeBird
  };
  st.detections.unshift(det);
  if (st.detections.length > 60) st.detections.length = 60;
  persistStore();
  broadcastSSE('detection', det);
}

export function resetDemoSandbox() {
  try {
    localStorage.removeItem(STORAGE_KEY);
  } catch {
    // Ignore
  }
  storeState = createInitialSandbox();
  persistStore();
  window.location.reload();
}

function rewriteSandboxDomUrl(rawAttr: string, routeBase: string): string | null {
  if (!rawAttr) return null;
  if (
    rawAttr === '/flash/' ||
    rawAttr.startsWith('/flash/?') ||
    rawAttr === `https://${window.location.host}/flash/` ||
    rawAttr.startsWith(`https://${window.location.host}/flash/?`)
  ) {
    return routeBase ? '/flash/' : 'https://perchframe.org/flash/';
  }
  if (rawAttr.startsWith('/api/paperbirb/prop/')) {
    const file = rawAttr.replace('/api/paperbirb/prop/', '').split('?')[0];
    return `${PAPERBIRB_RAW_BASE}props/${file}`;
  }
  if (rawAttr.startsWith('/api/photo/')) {
    const u = new URL(rawAttr, window.location.origin);
    const slug = u.pathname.replace('/api/photo/', '').replace(/\.(jpg|jpeg|png|webp|svg)$/i, '');
    const style = u.searchParams.get('order')?.split(',')[0] || u.searchParams.get('style') || 'paperbirb';
    return resolveDemoPhotoUrl(slug, style);
  }
  if (rawAttr === '/artwork' || rawAttr.startsWith('/artwork?')) {
    const qs = rawAttr.includes('?') ? `&${rawAttr.slice(rawAttr.indexOf('?') + 1)}` : '';
    return `${routeBase}/?view=artwork${qs}`;
  }
  if (rawAttr === '/api/backup.json' || rawAttr.startsWith('/api/backup.json?')) {
    const st = loadStore();
    const bundle = {
      schema_version: 1,
      version: '0.1.0-demo',
      exported_at: new Date().toISOString(),
      settings: st.settings,
      frames: st.frames,
      detections: st.detections
    };
    return `data:application/json;charset=utf-8,${encodeURIComponent(JSON.stringify(bundle, null, 2))}`;
  }
  if (rawAttr.startsWith('/api/export/ebird.csv')) {
    const st = loadStore();
    const header = 'Common Name,Genus,Species,Number,Location Name,Date,Start Time,Protocol,Submission Comments\n';
    const rows = st.detections
      .slice(0, 20)
      .map((d) => {
        const [genus = '', sp = ''] = d.scientific_name.split(' ');
        return `"${d.common_name}",${genus},${sp},1,"PerchFrame Demo Yard",${d.date},${d.time.slice(0, 5)},Incidental,"Confidence ${Math.round(d.confidence)}%"`;
      })
      .join('\n');
    return `data:text/csv;charset=utf-8,${encodeURIComponent(header + rows)}`;
  }
  return null;
}

function installDomRewriter(routeBase: string) {
  const processElement = (el: Element) => {
    if (el instanceof HTMLImageElement) {
      const attr = el.getAttribute('src') || '';
      if (attr.startsWith('/api/render.')) {
        void renderDemoEInkBlob(800, 480, 'paper', '1bit').then((blob) => {
          const prevBlob = el.dataset.prevBlobUrl;
          if (prevBlob) {
            URL.revokeObjectURL(prevBlob);
          }
          const nextBlobUrl = URL.createObjectURL(blob);
          el.dataset.prevBlobUrl = nextBlobUrl;
          el.src = nextBlobUrl;
        });
        return;
      }
      const mapped = rewriteSandboxDomUrl(attr, routeBase);
      if (mapped && mapped !== attr) {
        el.setAttribute('src', mapped);
      }
    } else if (el instanceof HTMLAnchorElement) {
      const href = el.getAttribute('href') || '';
      if (href.startsWith('/api/render.')) {
        const u = new URL(href, window.location.origin);
        const w = Number(u.searchParams.get('w')) || 800;
        const h = Number(u.searchParams.get('h')) || 480;
        const th = u.searchParams.get('theme') || 'paper';
        const depth = u.searchParams.get('dither') || u.searchParams.get('depth') || '1bit';
        void renderDemoEInkBlob(w, h, th, depth).then((blob) => {
          const prevBlob = el.dataset.prevBlobUrl;
          if (prevBlob) {
            URL.revokeObjectURL(prevBlob);
          }
          const nextBlobUrl = URL.createObjectURL(blob);
          el.dataset.prevBlobUrl = nextBlobUrl;
          el.setAttribute('href', nextBlobUrl);
        });
        return;
      }
      const mapped = rewriteSandboxDomUrl(href, routeBase);
      if (mapped && mapped !== href) {
        el.setAttribute('href', mapped);
      }
    } else if (el instanceof HTMLIFrameElement) {
      const src = el.getAttribute('src') || '';
      if ((src.startsWith('/') || src.startsWith('./')) && src.includes('preview=1') && !src.startsWith(`${routeBase}/?`)) {
        const cleanSrc = src.startsWith('./') ? src.slice(1) : src;
        const u = new URL(cleanSrc, window.location.origin);
        const seg = u.pathname.replace(/^\/+|\/+$/g, '').split('/')[0];
        if (seg && seg !== 'demo') {
          u.searchParams.set('view', seg);
        }
        el.setAttribute('src', `${routeBase}/?${u.searchParams.toString()}`);
      }
    }
  };

  const scanTree = (root: ParentNode) => {
    root.querySelectorAll?.('img, a, iframe').forEach(processElement);
  };

  const obs = new MutationObserver((mutations) => {
    for (const m of mutations) {
      if (m.type === 'attributes' && m.target instanceof Element) {
        processElement(m.target);
      } else if (m.type === 'childList') {
        m.addedNodes.forEach((n) => {
          if (n instanceof Element) {
            processElement(n);
            scanTree(n);
          }
        });
      }
    }
  });

  obs.observe(document.documentElement, {
    subtree: true,
    childList: true,
    attributes: true,
    attributeFilter: ['src', 'href']
  });
  scanTree(document);
}

let demoNoticeTimer: ReturnType<typeof setTimeout> | null = null;

function showDemoNotice(message: string) {
  let el = document.getElementById('pf-demo-toast');
  if (!el) {
    el = document.createElement('div');
    el.id = 'pf-demo-toast';
    el.style.cssText = [
      'position:fixed',
      'top:50px',
      'left:50%',
      'transform:translateX(-50%)',
      'z-index:10050',
      'max-width:min(540px, calc(100vw - 24px))',
      'padding:10px 16px',
      'border-radius:12px',
      'background:rgba(14, 21, 18, 0.96)',
      'border:1px solid rgba(245, 184, 75, 0.65)',
      'box-shadow:0 16px 40px rgba(0, 0, 0, 0.5)',
      'color:#f5f3ec',
      'font-family:-apple-system,BlinkMacSystemFont,"Segoe UI",Inter,sans-serif',
      'font-size:13px',
      'line-height:1.4',
      'display:flex',
      'align-items:center',
      'gap:10px',
      'transition:opacity 0.2s ease'
    ].join(';');
    document.body.appendChild(el);
  }
  el.innerHTML = `<span style="background:#f5b84b;color:#1b1202;font-weight:800;font-size:10.5px;padding:2px 7px;border-radius:999px;letter-spacing:0.04em;flex-shrink:0">DEMO MODE</span><span>${message}</span>`;
  el.style.opacity = '1';
  if (demoNoticeTimer) clearTimeout(demoNoticeTimer);
  demoNoticeTimer = setTimeout(() => {
    if (el) el.style.opacity = '0';
  }, 4200);
}

function navigateDemoRoute(subpath: string) {
  const target = `${sandboxRouteBase}${subpath}`;
  window.history.pushState({}, '', target);
  window.dispatchEvent(new PopStateEvent('popstate'));
}

const SHORT_DEMO_ART_NAMES: Record<MediaStyle, string> = {
  paperbirb: 'PaperBIRB',
  classic: 'Classic',
  illustrated: 'Inky',
  photo: 'Photos'
};

let syncDemoBarFn: (() => void) | null = null;

function currentDemoArtStyle(): MediaStyle {
  const st = loadStore();
  const defFrame = st.frames.find((f) => f.id === 'default') ?? st.frames[0];
  return ((defFrame?.media_style || st.settings.media_style || 'paperbirb') as MediaStyle);
}

function cycleDemoArtStyle() {
  const st = loadStore();
  const order: MediaStyle[] = ['paperbirb', 'classic', 'illustrated', 'photo'];
  const labels: Record<MediaStyle, string> = {
    paperbirb: 'PaperBIRB (Cut-Paper + Weather Props)',
    classic: 'Classic Cuts (1800s Engravings)',
    illustrated: 'Inky Plates (Museum Lithographs)',
    photo: 'HD Wildlife Photos (iNaturalist)'
  };
  const cur = currentDemoArtStyle();
  const next = order[(order.indexOf(cur) + 1) % order.length];
  st.settings.media_style = next;
  st.settings.default_media_mode = 'priority';
  st.settings.enabled_media = [next, ...order.filter((x) => x !== next)];
  for (const f of st.frames) {
    if (f.device_type === 'eink') continue;
    f.media_style = next;
    f.media_mode = 'priority';
    f.media_priority = [next, ...order.filter((x) => x !== next)];
    f.active_media_style = next;
    if (f.layout?.slides) {
      f.layout.slides = f.layout.slides.map((sl) => ({ ...sl, media_style: '' }));
    }
    broadcastSSE('frame_updated', f);
  }
  persistStore();
  broadcastSSE('settings', st.settings);
  syncDemoBarFn?.();
  showDemoNotice(`Switched artwork to ${labels[next]}.`);
}

function openDemoSquirrelTree() {
  const st = loadStore();
  let changed = false;
  for (const f of st.frames) {
    if (f.device_type === 'eink') continue;
    const prio = f.media_priority ?? [];
    if (!prio.includes('paperbirb')) {
      f.media_priority = [...prio, 'paperbirb'];
      broadcastSSE('frame_updated', f);
      changed = true;
    }
  }
  if (changed) persistStore();
  navigateDemoRoute('/shadowbox');
  setTimeout(() => {
    const sc = document.querySelector('.tree-scroll');
    if (sc instanceof HTMLElement && sc.scrollHeight > sc.clientHeight + 20) {
      sc.scrollTo({ top: sc.scrollHeight, behavior: 'smooth' });
    }
  }, 120);
  showDemoNotice('Tip: Pick up the acorn on the left hillside (between the mushrooms and pine tree) and drag it to the squirrel!');
}

function mountDemoBanner() {
  const isPreview = new URLSearchParams(window.location.search).get('preview') === '1';
  if (isPreview) return;

  const installHref = sandboxRouteBase.endsWith('/demo')
    ? `${sandboxRouteBase.slice(0, -5)}/getting-started/`
    : 'https://perchframe.org/getting-started/';

  document.body.classList.add('pf-demo-has-bar');
  const bar = document.createElement('div');
  bar.id = 'pf-demo-bar';
  bar.innerHTML = `
    <style>
      body.pf-demo-has-bar {
        display: flex;
        flex-direction: column;
      }
      body.pf-demo-has-bar #app {
        flex: 1 1 auto;
        height: auto;
        min-height: 0;
      }
      body.pf-demo-has-bar .studio-workspace {
        top: var(--pf-demo-bar-h, 38px) !important;
        height: calc(100dvh - var(--pf-demo-bar-h, 38px)) !important;
      }
      #pf-demo-bar {
        flex: 0 0 auto;
        min-height: 38px;
        width: 100%;
        box-sizing: border-box;
        z-index: 120;
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        justify-content: space-between;
        gap: 5px 10px;
        padding: 5px 12px;
        background: #0c120f;
        border-bottom: 1px solid rgba(245, 184, 75, 0.32);
        font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Inter, sans-serif;
        font-size: 12px;
        color: #eef3ef;
        overflow: hidden;
      }
      .pf-db-left {
        display: inline-flex;
        align-items: center;
        gap: 8px;
        min-width: 0;
        flex: 1 1 auto;
      }
      .pf-db-right {
        display: flex;
        flex-wrap: wrap;
        align-items: center;
        gap: 5px;
      }
      .pf-db-badge {
        display: inline-flex;
        align-items: center;
        gap: 5px;
        padding: 2px 8px;
        border-radius: 999px;
        background: rgba(245, 184, 75, 0.18);
        border: 1px solid rgba(245, 184, 75, 0.55);
        color: #f7c66a;
        font-size: 10.5px;
        font-weight: 800;
        letter-spacing: 0.05em;
        text-transform: uppercase;
        flex-shrink: 0;
      }
      .pf-db-sub {
        color: #a3b3aa;
        font-size: 11.5px;
        min-width: 0;
        overflow: hidden;
        text-overflow: ellipsis;
        white-space: nowrap;
      }
      @media (max-width: 1220px) {
        .pf-db-sub { display: none; }
      }
      #pf-demo-bar button,
      #pf-demo-bar a {
        border: 1px solid rgba(255, 255, 255, 0.14);
        background: rgba(255, 255, 255, 0.07);
        color: #eef3ef;
        border-radius: 999px;
        padding: 3px 9px;
        font-size: 11.5px;
        font-weight: 700;
        cursor: pointer;
        text-decoration: none;
        font-family: inherit;
        transition: background 0.15s ease;
        white-space: nowrap;
      }
      #pf-demo-bar button:hover,
      #pf-demo-bar a:hover {
        background: rgba(255, 255, 255, 0.16);
      }
      #pf-demo-bar a.pf-db-cta {
        background: #58d68d;
        color: #09130d;
        border-color: transparent;
      }
      #pf-demo-bar a.pf-db-cta:hover {
        background: #6ee29e;
      }
      #pf-demo-bar button.pf-db-close {
        padding: 3px 8px;
        color: #93a59b;
        border-color: transparent;
        background: transparent;
        font-size: 13px;
        line-height: 1;
      }
      #pf-demo-bar button.pf-db-close:hover {
        color: #ffffff;
        background: rgba(255, 255, 255, 0.1);
      }
      #pf-demo-mini-tab {
        position: fixed;
        top: 0;
        left: 50%;
        transform: translateX(-50%);
        z-index: 120;
        padding: 2px 10px 3px;
        border-radius: 0 0 9px 9px;
        background: rgba(14, 21, 18, 0.92);
        border: 1px solid rgba(245, 184, 75, 0.48);
        border-top: 0;
        color: #f7c66a;
        font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Inter, sans-serif;
        font-size: 10.5px;
        font-weight: 800;
        letter-spacing: 0.05em;
        cursor: pointer;
      }
      #pf-demo-mini-tab[hidden],
      #pf-demo-bar [hidden] {
        display: none !important;
      }
    </style>
    <div class="pf-db-left">
      <span class="pf-db-badge">Interactive Demo</span>
      <span class="pf-db-sub">Browser sandbox — try arrivals, art styles, the squirrel &amp; Studio</span>
    </div>
    <div class="pf-db-right">
      <button type="button" data-demo-act="bird" title="Simulate a live backyard bird detection">🐦 Arrival</button>
      <button type="button" data-demo-act="life" title="Simulate a brand-new Life Bird celebration">✨ Life Bird</button>
      <button type="button" data-demo-act="art" title="Cycle through PaperBIRB, Classic Cuts, Inky Plates & HD Photos">🎨 Cycle Art</button>
      <button type="button" data-demo-act="tree" title="Jump to the PaperBIRB Shadowbox oak tree and feed the squirrel">🌳 Squirrel</button>
      <button type="button" data-demo-act="studio" title="Open the 12x8 multi-slide Frame Studio editor">🎬 Studio</button>
      <button type="button" data-demo-act="reset" title="Reset local demo edits">↺ Reset</button>
      <a class="pf-db-cta" href="${installHref}">Build Your Own →</a>
      <button type="button" class="pf-db-close" data-demo-act="close" title="Minimize demo bar" aria-label="Minimize demo bar">✕</button>
    </div>
  `;

  const miniTab = document.createElement('button');
  miniTab.id = 'pf-demo-mini-tab';
  miniTab.type = 'button';
  miniTab.hidden = true;
  miniTab.textContent = 'DEMO TOUR ▾';

  bar.querySelector('[data-demo-act="bird"]')?.addEventListener('click', () => triggerSimulatedArrival(false));
  bar.querySelector('[data-demo-act="life"]')?.addEventListener('click', () => triggerSimulatedArrival(true));
  bar.querySelector('[data-demo-act="art"]')?.addEventListener('click', () => cycleDemoArtStyle());
  bar.querySelector('[data-demo-act="tree"]')?.addEventListener('click', () => openDemoSquirrelTree());
  bar.querySelector('[data-demo-act="studio"]')?.addEventListener('click', () => navigateDemoRoute('/yard/frames/default/studio'));
  bar.querySelector('[data-demo-act="reset"]')?.addEventListener('click', () => resetDemoSandbox());
  bar.querySelector('[data-demo-act="close"]')?.addEventListener('click', () => {
    document.body.classList.remove('pf-demo-has-bar');
    bar.style.display = 'none';
    miniTab.hidden = false;
  });
  miniTab.addEventListener('click', () => {
    miniTab.hidden = true;
    bar.style.display = 'flex';
    document.body.classList.add('pf-demo-has-bar');
  });

  const appRoot = document.getElementById('app');
  if (appRoot && appRoot.parentNode) {
    appRoot.parentNode.insertBefore(bar, appRoot);
  } else {
    document.body.prepend(bar);
  }
  document.body.appendChild(miniTab);

  const birdBtn = bar.querySelector<HTMLButtonElement>('[data-demo-act="bird"]');
  const lifeBtn = bar.querySelector<HTMLButtonElement>('[data-demo-act="life"]');
  const artBtn = bar.querySelector<HTMLButtonElement>('[data-demo-act="art"]');
  const treeBtn = bar.querySelector<HTMLButtonElement>('[data-demo-act="tree"]');
  const studioBtn = bar.querySelector<HTMLButtonElement>('[data-demo-act="studio"]');

  let rafPending = false;
  const syncBarContext = () => {
    rafPending = false;
    const root = appRoot ?? document.body;
    const path = window.location.pathname;
    const qView = (new URLSearchParams(window.location.search).get('view') || '').toLowerCase();
    const inStudio = Boolean(root.querySelector('.studio-workspace')) || /\/yard\/frames\/[^/]+\/studio\/?$/.test(path);
    const inYard = Boolean(root.querySelector('section.yard')) || /\/yard(\/|$)/.test(path) || qView === 'yard';
    const inShadowbox = Boolean(root.querySelector('section.shadowbox')) || path.endsWith('/shadowbox') || qView === 'shadowbox';
    const inArtwork = path.endsWith('/artwork') || qView === 'artwork';

    if (artBtn) {
      artBtn.hidden = inShadowbox || inYard || inStudio || inArtwork;
      const curName = SHORT_DEMO_ART_NAMES[currentDemoArtStyle()] || 'PaperBIRB';
      artBtn.textContent = `🎨 Art: ${curName}`;
    }
    if (treeBtn) {
      treeBtn.hidden = inShadowbox;
    }
    if (studioBtn) {
      studioBtn.hidden = inStudio;
    }
    if (birdBtn) {
      birdBtn.hidden = inStudio || inArtwork;
    }
    if (lifeBtn) {
      lifeBtn.hidden = inStudio || inArtwork;
    }
  };
  const scheduleSyncBarContext = () => {
    if (rafPending) return;
    rafPending = true;
    requestAnimationFrame(syncBarContext);
  };
  syncDemoBarFn = scheduleSyncBarContext;
  syncBarContext();

  window.addEventListener('popstate', scheduleSyncBarContext);
  if (appRoot && typeof MutationObserver !== 'undefined') {
    new MutationObserver(scheduleSyncBarContext).observe(appRoot, { childList: true, subtree: true });
  }
  if (typeof ResizeObserver !== 'undefined') {
    const syncBarH = () => {
      const h = Math.round(bar.getBoundingClientRect().height);
      if (h > 0) document.documentElement.style.setProperty('--pf-demo-bar-h', `${h}px`);
    };
    syncBarH();
    new ResizeObserver(syncBarH).observe(bar);
  }
}

export function installDemoSandbox(routeBase = '') {
  sandboxRouteBase = routeBase;
  const realFetch = window.fetch.bind(window);
  (window as unknown as { EventSource: typeof DemoEventSource }).EventSource = DemoEventSource;

  window.fetch = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    const rawUrl = typeof input === 'string' ? input : input instanceof URL ? input.toString() : input.url;
    const u = new URL(rawUrl, window.location.origin);
    if (u.origin !== window.location.origin) {
      return realFetch(input, init);
    }

    const path = u.pathname;
    const method = (init?.method || (input instanceof Request ? input.method : 'GET')).toUpperCase();

    if (path === '/healthz') {
      return jsonResponse({ status: 'ok', version: 'v0.1.0-demo' });
    }
    if (path === '/api/paperbirb/catalog') {
      const cat = await fetchPaperCatalogDirect(realFetch);
      return jsonResponse(cat);
    }
    if (path === '/api/state') {
      const r = (u.searchParams.get('range') || 'today') as RangeMode;
      const fid = u.searchParams.get('frame') || 'default';
      return jsonResponse(buildStateResponse(r, fid));
    }
    if (path === '/api/species-facts') {
      const name = (u.searchParams.get('name') || '').toLowerCase();
      const sci = (u.searchParams.get('sci') || '').toLowerCase();
      const b =
        DEMO_BIRDS.find((x) => x.common_name.toLowerCase() === name || x.scientific_name.toLowerCase() === sci) ??
        DEMO_BIRDS[0];
      return jsonResponse({ name: b.common_name, sci: b.scientific_name, ebird: b.species_code, ...b.facts });
    }
    if (path === '/api/settings' && (method === 'POST' || method === 'PUT')) {
      const st = loadStore();
      const next = JSON.parse(String(init?.body || '{}')) as UISettings;
      if (next.birdnet_url && next.birdnet_url !== 'birdweather://demo') {
        showDemoNotice('Live BirdNET & BirdWeather connections require running PerchFrame locally — keeping Demo Yard sample birds.');
        next.birdnet_url = 'birdweather://demo';
      }
      st.settings = { ...st.settings, ...next, setup_completed: true };
      persistStore();
      broadcastSSE('settings', st.settings);
      return jsonResponse(st.settings);
    }
    if (path === '/api/frames' && method === 'POST') {
      const st = loadStore();
      const incoming = JSON.parse(String(init?.body || '{}')) as FrameProfile;
      const createOnly = u.searchParams.get('create') === '1';
      const id = (incoming.id || slugify(incoming.name || 'frame')).toLowerCase();
      const existingIdx = st.frames.findIndex((f) => f.id.toLowerCase() === id);
      if (createOnly && existingIdx >= 0) {
        return jsonResponse({ error: 'A frame with that ID already exists' }, 409);
      }
      const normalized: FrameProfile = {
        ...incoming,
        id,
        wallpanel_url: id === 'default' ? '' : incoming.wallpanel_url,
        layout: incoming.layout ?? (incoming.device_type === 'eink' ? defaultEInkLayout() : defaultLiveLayout())
      };
      if (existingIdx >= 0) {
        st.frames[existingIdx] = { ...st.frames[existingIdx], ...normalized };
      } else {
        st.frames.push(normalized);
      }
      persistStore();
      broadcastSSE('frame_updated', normalized);
      return jsonResponse(normalized);
    }
    if (path.startsWith('/api/frames/')) {
      const st = loadStore();
      const rest = path.slice('/api/frames/'.length).split('/');
      const id = decodeURIComponent(rest[0] || '');
      if (rest.length === 1 && method === 'DELETE') {
        if (id === 'default') return jsonResponse({ error: 'cannot delete default frame' }, 400);
        st.frames = st.frames.filter((f) => f.id !== id);
        persistStore();
        return jsonResponse({ ok: true });
      }
      if (rest[1] === 'now' && method === 'POST') {
        const nowState = JSON.parse(String(init?.body || '{}')) as FrameNow;
        const fp = st.frames.find((f) => f.id === id);
        if (fp) {
          fp.current = { ...nowState, updated_at: new Date().toISOString() };
          broadcastSSE('frame_now', { frame_id: id, current: fp.current });
        }
        return jsonResponse({ ok: true });
      }
      if (rest[1] === 'command' && method === 'POST') {
        const cmd = JSON.parse(String(init?.body || '{}')) as Record<string, unknown>;
        if (cmd.action === 'update_app' || cmd.action === 'night' || cmd.action === 'wake') {
          showDemoNotice('Hardware frame commands are simulated here — run PerchFrame locally to control physical screens.');
        }
        broadcastSSE('frame_command', cmd);
        return jsonResponse({ ok: true, frame_id: id, action: cmd.action });
      }
    }
    if (path === '/api/probe' && method === 'POST') {
      const body = JSON.parse(String(init?.body || '{}')) as { birdnet_url?: string; url?: string };
      const target = (body.birdnet_url ?? body.url ?? '').trim();
      if (!target || target.toLowerCase() !== 'birdweather://demo') {
        showDemoNotice('Live BirdNET & BirdWeather connections require running PerchFrame on your own network.');
        return jsonResponse({
          ok: false,
          error: 'In Demo Mode: Run PerchFrame locally to connect a live BirdNET-Go, BirdNET-Pi, or BirdWeather station.'
        });
      }
      return jsonResponse({
        ok: true,
        species_count: DEMO_BIRDS.length,
        latest_species: 'Northern Cardinal (Demo Yard)'
      });
    }
    if (path === '/api/notify/test' && method === 'POST') {
      showDemoNotice('Webhook alerts are disabled in Demo Mode — install PerchFrame locally to send ntfy or Discord notifications.');
      return jsonResponse({ ok: false, error: 'In Demo Mode: Webhook notifications require a local PerchFrame server.' });
    }
    if (path === '/api/cache/precache') {
      if (method === 'POST') {
        showDemoNotice('Disk artwork precaching runs on a local PerchFrame server.');
      }
      return jsonResponse({ running: false, done: DEMO_BIRDS.length, total: DEMO_BIRDS.length, cached: DEMO_BIRDS.length * 4, packs: 4 });
    }
    if (path === '/api/cache/refresh') {
      showDemoNotice('Artwork cache is read-only in Demo Mode.');
      return jsonResponse({ ok: true, removed: 0, rev: 'demo' });
    }
    if (path === '/api/wallpanel/brightness' || path === '/api/wallpanel/control') {
      showDemoNotice('Physical backlight & speaker controls work when paired to a real Android frame on your LAN.');
      return jsonResponse({ ok: true });
    }
    if (path === '/api/auth/pin' || path === '/api/widgets/install') {
      showDemoNotice('Caretaker Passcode & external widget plugins require a local PerchFrame server.');
      return jsonResponse({ error: 'Disabled in Demo Mode — run PerchFrame locally.' }, 400);
    }
    if (path.startsWith('/api/detections/') && method === 'POST') {
      const st = loadStore();
      const [, , , idStr, action] = path.split('/');
      const detId = Number(idStr);
      const d = st.detections.find((x) => x.id === detId);
      if (d) {
        if (action === 'verify') d.verified = 'confirmed';
        else if (action === 'unverify') d.verified = '';
        else if (action === 'dismiss') st.detections = st.detections.filter((x) => x.id !== detId);
        persistStore();
      }
      return jsonResponse({ ok: true });
    }
    if (path === '/api/apk/versions' && method === 'GET') {
      return jsonResponse({
        versions: [
          {
            id: 'server',
            source: 'server',
            label: 'This Server — v0.1.0 (build 100)',
            version: 'v0.1.0',
            version_code: 100,
            apk_url: '/flash/perchframe-kiosk.apk',
            sha256: '3856d3c7b5ef55e3b168927f76991ab307606dcd37b36c32364d9ba8d94833a3'
          },
          {
            id: 'github:v0.1.0',
            source: 'github',
            label: 'GitHub Release — v0.1.0',
            version: 'v0.1.0',
            version_code: 100,
            apk_url: '/flash/apk?tag=v0.1.0'
          }
        ]
      });
    }
    if (path === '/api/backup.json' && method === 'GET') {
      const st = loadStore();
      return jsonResponse({
        schema_version: 1,
        version: '0.1.0-demo',
        exported_at: new Date().toISOString(),
        settings: st.settings,
        frames: st.frames,
        detections: st.detections
      });
    }
    if (path === '/api/restore' && method === 'POST') {
      showDemoNotice('Backup restore is simulated in Demo Mode — run PerchFrame locally to restore your Yard configuration.');
      const st = loadStore();
      return jsonResponse({ ok: true, frames_restored: st.frames.length, detections_restored: st.detections.length });
    }
    if (path === '/api/render/preview' && method === 'POST') {
      const body = JSON.parse(String(init?.body || '{}')) as { width?: number; height?: number; theme?: string; dither?: string };
      const blob = await renderDemoEInkBlob(body.width, body.height, body.theme, body.dither);
      return new Response(blob, { status: 200, headers: { 'Content-Type': 'image/png' } });
    }
    if (path.startsWith('/api/')) {
      return jsonResponse({ ok: true });
    }

    return realFetch(input, init);
  };

  installDomRewriter(routeBase);
  if (document.readyState === 'loading') {
    document.addEventListener('DOMContentLoaded', mountDemoBanner, { once: true });
  } else {
    mountDemoBanner();
  }
}
