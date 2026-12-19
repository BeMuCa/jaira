import { readSetting, writeSetting } from '@/shared/lib/theme';

const RAIL_KEY = 'jaira-rail';
const PANEL_KEY = 'jaira-panel-w';
export const PANEL_MIN = 320;
export const NARROW = 700;

// Clamp to 320px..60% of the window; a stored or dragged value outside that
// (a smaller window than last time) is pulled back in.
export function clampPanel(w: number, vw: number): number {
  const max = Math.max(PANEL_MIN, Math.floor(vw * 0.6));
  return Math.min(max, Math.max(PANEL_MIN, Math.round(Number.isFinite(w) ? w : 480)));
}

const narrow = matchMedia(`(max-width: ${NARROW - 1}px)`);

export const layout = $state({
  rail: readSetting(RAIL_KEY) === '1', // sidebar collapsed to icons
  drawer: false, // narrow screens: sidebar open over the page
  narrow: narrow.matches,
  panelW: clampPanel(Number(readSetting(PANEL_KEY)) || 480, innerWidth),
});

narrow.addEventListener('change', () => {
  layout.narrow = narrow.matches;
  layout.drawer = false;
});

export function toggleRail() {
  layout.rail = !layout.rail;
  writeSetting(RAIL_KEY, layout.rail ? '1' : '0');
}

export function setPanelW(w: number) {
  layout.panelW = clampPanel(w, innerWidth);
  writeSetting(PANEL_KEY, String(layout.panelW));
}
