import { readSetting, writeSetting } from '@/shared/lib/theme';

// What the reader chose for this browser: z widens the empty lanes, c turns
// the band round a worked card on and off. Remembered like the sidebar is.
const WIDEN_KEY = 'jaira-board-widen';
const BAND_KEY = 'jaira-board-band';

export const boardView = $state({
  widen: readSetting(WIDEN_KEY) === '1',
  band: readSetting(BAND_KEY) !== '0',
});

export function toggleWiden() {
  boardView.widen = !boardView.widen;
  writeSetting(WIDEN_KEY, boardView.widen ? '1' : '0');
}

export function toggleBand() {
  boardView.band = !boardView.band;
  writeSetting(BAND_KEY, boardView.band ? '1' : '0');
}

// The card j, k and the arrows are on; the lane picker reads it too.
export const cursor = $state({ id: '' });
