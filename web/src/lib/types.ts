export type ViewName = 'gallery' | 'shadowbox' | 'journal' | 'species' | 'yard';
export type RangeMode = 'today' | '7d' | 'all';
export type ThemeMode = 'dark' | 'light' | 'paper' | 'sage' | 'slate' | 'dusk';
export type MediaStyle = 'photo' | 'illustrated' | 'paperbirb' | 'classic';
export type MediaMode = 'priority' | 'rotate' | 'random';
export type PropsMode = 'off' | 'natural' | 'fun_only' | 'fun';
export type CritterMode = 'hide' | 'badge' | 'show';
export type NightMode = 'off' | 'sun' | 'custom';
export type ViewMode = 'single' | 'cycle' | 'random';
export type DisplayView = 'gallery' | 'shadowbox' | 'journal' | 'species';
export type GalleryLayout = 'centered' | 'field_guide' | 'yard_stats' | 'random';

export interface SpeciesFacts {
  name?: string;
  sci?: string;
  family?: string;
  ebird?: string;
  habitat?: string;
  diet?: string;
  size?: string;
  season?: string;
  song?: string;
  note?: string;
  conservation?: string;
  source?: string;
}

export interface UISettings {
  schema?: number;
  setup_completed?: boolean;
  title?: string;
  timezone?: string;
  temp_unit?: '' | 'F' | 'C';
  time_format?: '' | '12h' | '24h';
  date_format?: '' | 'mdy' | 'dmy' | 'iso';
  min_confidence?: number;
  birdnet_url?: string;
  go2rtc_url?: string;
  wallpanel_url?: string;
  theme: ThemeMode;
  media_style: MediaStyle;
  enabled_media?: MediaStyle[];
  default_media_mode?: MediaMode;
  default_media_rotate_hours?: number;
  props_mode: PropsMode;
  gallery_layout?: GalleryLayout;
  view_mode?: ViewMode;
  rotate_sec: number;
  night_mode?: NightMode;
  night_start: number;
  night_end: number;
  sunset_offset_min?: number;
  sunrise_offset_min?: number;
  night_dim_kind?: 'sun' | 'fixed';
  night_wake_kind?: 'sun' | 'fixed';
  night_dim_not_before?: string;
  night_dim_not_after?: string;
  night_wake_not_before?: string;
  night_wake_not_after?: string;
  critter_mode?: CritterMode;
  has_audio?: boolean;
  chime: boolean;
  frigate_url?: string;
  frigate_cameras?: string;
  ingest_token?: string;
  alert_webhook_url?: string;
  alert_on_life_bird?: boolean;
  alert_on_rare?: boolean;
  ignored_species?: string[];
}

export interface WeatherInfo {
  available: boolean;
  temp_f: number;
  temp_c?: number;
  condition: string;
  icon: string;
  sunrise: string;
  sunset: string;
  is_day: boolean;
  updated_at: string;
}

export interface StreamStatus {
  name: string;
  active: boolean;
}

export interface Detection {
  id: number;
  date: string;
  time: string;
  timestamp: string;
  common_name: string;
  scientific_name: string;
  species_code: string;
  confidence: number;
  source: string;
  verified: string;
  locked: boolean;
  clip_name?: string;
  audio_url?: string;
  photo_url: string;
  is_life_bird?: boolean;
  is_critter?: boolean;
  should_chime?: boolean;
}

export interface SpeciesSummary {
  common_name: string;
  scientific_name: string;
  species_code: string;
  count: number;
  first_heard: string;
  last_heard: string;
  avg_confidence: number;
  max_confidence: number;
  last_source?: string;
  last_time?: string;
  latest_id?: number;
  audio_url?: string;
  photo_url: string;
  blurb?: string;
  is_life_bird?: boolean;
  is_rare?: boolean;
  is_critter?: boolean;
  from_yesterday?: boolean;
}

export interface ViewArtRule {
  packs?: MediaStyle[];
  mode?: '' | MediaMode;
}

export interface FrameNow {
  view?: string;
  bird?: string;
  style?: string;
  layout?: string;
  night?: boolean;
  clear_manual_night?: boolean;
  ip?: string;
  has_rear_light?: boolean;
  ota_status?: string;
  ota_at?: string;
  updated_at?: string;
}

export type FrameDeviceType = '' | 'eink';
export type EInkPresetId = '' | 'trmnl' | 'inky73s6' | 'inky133s6' | 'inky73' | 'esp32' | 'kindle' | 'custom';
export type EInkDither = '' | '1bit' | '7color';
export type EInkFormat = 'png' | 'bmp';

export interface OverlayConfig {
  enabled: boolean;
  floating?: boolean;
  show_title: boolean;
  show_time: boolean;
  show_weather: boolean;
  show_controls: boolean;
}

export type TileSurface = 'card' | 'glass' | 'frameless';

export interface GridTile {
  id: string;
  type: string;
  x: number;
  y: number;
  w: number;
  h: number;
  z?: number;
  surface?: TileSurface;
  frameless?: boolean;
  show_header?: boolean;
  config?: Record<string, unknown>;
}

export type SlideKind = 'custom' | 'shadowbox' | 'journal' | 'species';

export interface FrameSlide {
  id: string;
  kind?: SlideKind;
  name?: string;
  disabled?: boolean;
  duration_sec?: number;
  repeat_every?: number;
  min_birds?: number;
  media_style?: MediaStyle | '';
  framed_mat: boolean;
  overlay: OverlayConfig;
  tiles: GridTile[];
}

export interface FrameLayout {
  cols: number;
  rows: number;
  order?: 'sequence' | 'random';
  spotlight_slide_id?: string;
  spotlight_every?: number;
  framed_mat: boolean;
  overlay: OverlayConfig;
  tiles: GridTile[];
  slides?: FrameSlide[];
}

export interface WidgetConfigField {
  key: string;
  label: string;
  type: 'bool' | 'string' | 'number' | 'url' | 'secret' | 'select';
  options?: string[];
  default?: unknown;
}

export interface WidgetManifest {
  id: string;
  name: string;
  author?: string;
  version?: string;
  description?: string;
  builtin?: boolean;
  has_header: boolean;
  default_frameless?: boolean;
  default_size: { w: number; h: number };
  min_size: { w: number; h: number };
  config_fields?: WidgetConfigField[];
}

export interface RenderedCustomWidget {
  kicker?: string;
  value?: string;
  subtitle?: string;
  rows?: string[];
}

export interface FrameProfile {
  schema?: number;
  id: string;
  name: string;
  timezone?: string;
  temp_unit?: '' | 'F' | 'C';
  sync_from?: string;
  current?: FrameNow;
  default_view: DisplayView;
  view_mode?: ViewMode;
  cycle_views?: DisplayView[];
  view_cycle_min?: number;
  gallery_layout?: GalleryLayout;
  layout?: FrameLayout | null;
  auto_cycle_views?: boolean;
  theme: ThemeMode;
  custom_overrides?: boolean;
  inherit_artwork?: boolean;
  media_style: MediaStyle;
  media_mode: MediaMode;
  view_media_style?: Partial<Record<DisplayView, MediaStyle>>;
  view_artwork?: Partial<Record<DisplayView, ViewArtRule>>;
  media_priority: MediaStyle[];
  media_rotate_hours: number;
  media_rotate_offset: number;
  props_mode: PropsMode;
  critter_mode?: CritterMode;
  rotate_sec: number;
  night_mode?: NightMode;
  night_start: number;
  night_end: number;
  sunset_offset_min?: number;
  sunrise_offset_min?: number;
  night_dim_kind?: 'sun' | 'fixed';
  night_wake_kind?: 'sun' | 'fixed';
  night_dim_not_before?: string;
  night_dim_not_after?: string;
  night_wake_not_before?: string;
  night_wake_not_after?: string;
  night_use_bounds?: boolean;
  night_screen_off?: boolean;
  manual_night?: boolean;
  day_brightness?: number;
  night_brightness?: number;
  chime: boolean;
  has_audio: boolean;
  hide_dock: boolean;
  lock_frame?: boolean;
  rear_light?: boolean;
  rear_light_night?: boolean;
  tv_mat?: boolean;
  ui_scale?: number;
  wallpanel_url?: string;
  device_type?: FrameDeviceType;
  eink_preset?: EInkPresetId;
  eink_width?: number;
  eink_height?: number;
  eink_dither?: EInkDither;
  eink_format?: EInkFormat;
  eink_refresh_sec?: number;
  eink_rotate_mode?: '' | 'smart' | 'every_poll';
  eink_battery_v?: number;
  eink_rssi?: number;
  eink_fw?: string;
  last_poll_at?: string;
  online?: boolean;
  native_app?: boolean;
  native_app_version?: string;
  active_media_style?: MediaStyle;
  media_rotate_in_min?: number;
}

export interface APKVersionOption {
  id: string;
  source: 'server' | 'github';
  label: string;
  version: string;
  version_code?: number;
  apk_url: string;
  direct_url?: string;
  sha256?: string;
  bytes?: number;
  published_at?: string;
  prerelease?: boolean;
}

export interface Achievement {
  id: string;
  title: string;
  description: string;
  icon: string;
  tier: 'bronze' | 'silver' | 'gold';
  unlocked: boolean;
  unlocked_at?: string;
  detail?: string;
  progress: number;
}

export interface CustomPackInfo {
  id: string;
  style_key: string;
  name: string;
  description?: string;
  author?: string;
  license?: string;
  url?: string;
  fit: string;
  background: string;
  recommended_views?: string[];
  species_count: number;
  sample_species?: string;
}

export interface StateResponse {
  version?: string;
  title: string;
  updated_at: string;
  date_label: string;
  today_date?: string;
  local_hour: number;
  timezone?: string;
  tz_offset_min?: number;
  temp_unit?: string;
  range: RangeMode;
  is_yesterday_fallback?: boolean;
  env_managed_birdnet?: boolean;
  env_managed_go2rtc?: boolean;
  birdnet_host_port?: number;
  go2rtc_host_port?: number;
  frame_id: string;
  frame: FrameProfile;
  frames: FrameProfile[];
  active_media_style?: MediaStyle;
  media_rotate_in_min?: number;
  birdnet_url: string;
  birdnet_online: boolean;
  has_pin: boolean;
  admin_unlocked?: boolean;
  env_managed_pin?: boolean;
  wallpanel_enabled: boolean;
  settings: UISettings;
  weather: WeatherInfo;
  streams: StreamStatus[];
  hourly: number[];
  detections_today: number;
  species_today: number;
  life_list_count: number;
  detections: Detection[];
  species: SpeciesSummary[];
  log_birds?: SpeciesSummary[];
  achievements?: Achievement[];
  custom_packs?: CustomPackInfo[];
  widgets?: WidgetManifest[];
  custom_widgets?: Record<string, RenderedCustomWidget>;
}
