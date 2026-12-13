export type ViewName = 'gallery' | 'shadowbox' | 'journal' | 'species' | 'yard';
export type RangeMode = 'today' | '7d' | 'all';
export type ThemeMode = 'dark' | 'paper';
export type MediaStyle = 'photo' | 'illustrated' | 'paperbirb' | 'classic';
export type MediaMode = 'priority' | 'rotate';
export type PropsMode = 'off' | 'natural' | 'fun_only' | 'fun';
export type CritterMode = 'hide' | 'badge' | 'show';
export type NightMode = 'off' | 'sun' | 'custom';

export interface UISettings {
  setup_completed?: boolean;
  title?: string;
  birdnet_url?: string;
  go2rtc_url?: string;
  wallpanel_url?: string;
  theme: ThemeMode;
  media_style: MediaStyle;
  props_mode: PropsMode;
  rotate_sec: number;
  night_mode?: NightMode;
  night_start: number;
  night_end: number;
  sunset_offset_min?: number;
  sunrise_offset_min?: number;
  chime: boolean;
  frigate_url?: string;
  frigate_cameras?: string;
  ingest_token?: string;
  alert_webhook_url?: string;
  alert_on_life_bird?: boolean;
  alert_on_rare?: boolean;
}

export interface WeatherInfo {
  available: boolean;
  temp_f: number;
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
}

export interface FrameProfile {
  id: string;
  name: string;
  default_view: 'gallery' | 'shadowbox' | 'journal' | 'species';
  theme: ThemeMode;
  media_style: MediaStyle;
  media_mode: MediaMode;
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
  chime: boolean;
  has_audio: boolean;
  hide_dock: boolean;
  lock_frame?: boolean;
  tv_mat?: boolean;
  ui_scale?: number;
  wallpanel_url?: string;
  online?: boolean;
  native_app?: boolean;
  active_media_style?: MediaStyle;
  media_rotate_in_min?: number;
}

export interface StateResponse {
  title: string;
  updated_at: string;
  date_label: string;
  local_hour: number;
  timezone?: string;
  tz_offset_min?: number;
  range: RangeMode;
  is_yesterday_fallback?: boolean;
  env_managed_birdnet?: boolean;
  env_managed_go2rtc?: boolean;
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
}
