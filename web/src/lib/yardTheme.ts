import type { ThemeMode } from './types';

export type YardThemeId = 'system' | ThemeMode;
export type ResolvedYardTheme = ThemeMode;

export interface YardThemeOption {
  id: YardThemeId;
  label: string;
  desc: string;
  swatches: [string, string, string];
}

export interface FrameThemeOption {
  id: ThemeMode;
  label: string;
  desc: string;
  swatches: [string, string, string];
}

export const YARD_THEMES: YardThemeOption[] = [
  {
    id: 'system',
    label: 'Auto (System)',
    desc: 'Follows your device light or dark mode',
    swatches: ['#f6f7f9', '#0b0e0d', '#52c788']
  },
  {
    id: 'light',
    label: 'Clean Light',
    desc: 'Crisp daylight white & emerald',
    swatches: ['#f5f7f9', '#ffffff', '#16794c']
  },
  {
    id: 'paper',
    label: 'Museum Paper',
    desc: 'Warm cotton rag & Audubon forest',
    swatches: ['#f4efe4', '#fbf8f1', '#1f6b48']
  },
  {
    id: 'sage',
    label: 'Botanical Sage',
    desc: 'Soft misty garden green',
    swatches: ['#ecf2ec', '#f8fbf8', '#2d6a4f']
  },
  {
    id: 'dark',
    label: 'Forest Dark',
    desc: 'Classic obsidian moss & lichen',
    swatches: ['#0b0e0d', '#131816', '#52c788']
  },
  {
    id: 'slate',
    label: 'Midnight Slate',
    desc: 'Cool charcoal & crisp sky blue',
    swatches: ['#0d1117', '#161b22', '#58a6ff']
  },
  {
    id: 'dusk',
    label: 'Warm Dusk',
    desc: 'Cozy espresso & golden amber',
    swatches: ['#15110e', '#201a16', '#e89c54']
  }
];

export const FRAME_THEMES: FrameThemeOption[] = YARD_THEMES.filter(
  (t): t is FrameThemeOption => t.id !== 'system'
);

export function isLightThemeMode(t?: string): boolean {
  return t === 'light' || t === 'paper' || t === 'sage';
}

const STORAGE_KEY = 'pf_yard_theme';
const VALID_IDS = new Set<string>(YARD_THEMES.map((t) => t.id));

export function loadYardTheme(): YardThemeId {
  if (typeof window === 'undefined') return 'system';
  try {
    const raw = window.localStorage.getItem(STORAGE_KEY);
    if (raw && VALID_IDS.has(raw)) return raw as YardThemeId;
  } catch {
    // Ignore storage errors
  }
  return 'system';
}

export function saveYardTheme(id: YardThemeId): void {
  if (typeof window === 'undefined') return;
  try {
    window.localStorage.setItem(STORAGE_KEY, id);
  } catch {
    // Ignore storage errors
  }
}

export function resolveYardTheme(id: YardThemeId): ResolvedYardTheme {
  if (id !== 'system') return id;
  if (typeof window !== 'undefined' && window.matchMedia?.('(prefers-color-scheme: light)').matches) {
    return 'light';
  }
  return 'dark';
}

export function applyYardThemeToBody(active: boolean, id: YardThemeId): void {
  if (typeof document === 'undefined') return;
  if (!active) {
    delete document.body.dataset.yardTheme;
    return;
  }
  const resolved = resolveYardTheme(id);
  document.body.dataset.yardTheme = resolved;
  document.body.classList.toggle('theme-paper', isLightThemeMode(resolved));
}
