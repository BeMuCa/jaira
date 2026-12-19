// Theme choice: 'system' follows the OS, 'dark' and 'light' override it. The
// choice lives in localStorage under one key; a browser that throws on access
// (private mode, storage off) just never remembers it.
export type Mode = 'system' | 'dark' | 'light';
export type Theme = 'dark' | 'light';

export const THEME_KEY = 'jaira-theme';

export function parseMode(raw: unknown): Mode {
  return raw === 'dark' || raw === 'light' ? raw : 'system';
}

export function resolve(mode: Mode, prefersDark: boolean): Theme {
  if (mode === 'system') return prefersDark ? 'dark' : 'light';
  return mode;
}

type Store = Pick<Storage, 'getItem' | 'setItem'>;

export function readMode(store: () => Store = () => localStorage): Mode {
  try {
    return parseMode(store().getItem(THEME_KEY));
  } catch {
    return 'system';
  }
}

export function writeMode(mode: Mode, store: () => Store = () => localStorage): void {
  try {
    store().setItem(THEME_KEY, mode);
  } catch {
    // Not remembered; the page still switches for this visit.
  }
}

// Setting that must hold the same way for layout state (sidebar, panel width).
export function readSetting(key: string, store: () => Store = () => localStorage): string | null {
  try {
    return store().getItem(key);
  } catch {
    return null;
  }
}

export function writeSetting(key: string, value: string, store: () => Store = () => localStorage): void {
  try {
    store().setItem(key, value);
  } catch {
    // see writeMode
  }
}
