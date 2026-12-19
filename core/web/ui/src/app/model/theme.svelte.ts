import { parseMode, readSetting, resolve, THEME_KEY, writeSetting, type Mode, type Theme } from '@/shared/lib/theme';

const dark = matchMedia('(prefers-color-scheme: dark)');

export const theme = $state<{ mode: Mode; theme: Theme }>({ mode: parseMode(readSetting(THEME_KEY)), theme: 'light' });

function apply() {
  theme.theme = resolve(theme.mode, dark.matches);
  document.documentElement.dataset.theme = theme.theme;
}

export function setMode(mode: Mode) {
  theme.mode = mode;
  writeSetting(THEME_KEY, mode);
  apply();
}

// In 'system' mode the page follows the OS while it is open.
dark.addEventListener('change', apply);
apply();
