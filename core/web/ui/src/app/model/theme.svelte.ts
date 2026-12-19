import { parseMode, readSetting, resolve, THEME_KEY, writeSetting, type Mode } from '@/shared/lib/theme';

const dark = matchMedia('(prefers-color-scheme: dark)');

export const theme = $state<{ mode: Mode }>({ mode: parseMode(readSetting(THEME_KEY)) });

function apply() {
  document.documentElement.dataset.theme = resolve(theme.mode, dark.matches);
}

export function setMode(mode: Mode) {
  theme.mode = mode;
  writeSetting(THEME_KEY, mode);
  apply();
}

// In 'system' mode the page follows the OS while it is open.
dark.addEventListener('change', apply);
apply();
