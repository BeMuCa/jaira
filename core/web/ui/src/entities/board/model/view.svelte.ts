import { readSetting, writeSetting } from '@/shared/lib/theme';

// What the reader chose for this browser: z widens the empty lanes, c turns
// the band round a worked card on and off. Settings has both, and compact
// cards, which leave the goal line out. Remembered like the sidebar is.
const WIDEN_KEY = 'jaira-board-widen';
const BAND_KEY = 'jaira-board-band';
const CARDS_KEY = 'jaira-board-cards';

export const boardView = $state({
  widen: readSetting(WIDEN_KEY) === '1',
  band: readSetting(BAND_KEY) !== '0',
  compact: readSetting(CARDS_KEY) === 'compact',
});

export function toggleWiden() {
  boardView.widen = !boardView.widen;
  writeSetting(WIDEN_KEY, boardView.widen ? '1' : '0');
}

export function toggleBand() {
  boardView.band = !boardView.band;
  writeSetting(BAND_KEY, boardView.band ? '1' : '0');
}

export function setCompact(compact: boolean) {
  boardView.compact = compact;
  writeSetting(CARDS_KEY, compact ? 'compact' : 'detailed');
}

// The card j, k and the arrows are on; the lane picker reads it too.
export const cursor = $state({ id: '' });
