// The tag and milestone colours are ANSI-256 numbers, what the terminal board
// paints. The page draws them as hex, in both themes: a colour too close to
// the page (black on dark, white on light) is pulled toward the text colour,
// so a bar never disappears.
const BASE16 = [
  '#000000', '#cd0000', '#00cd00', '#cdcd00', '#0000ee', '#cd00cd', '#00cdcd', '#e5e5e5',
  '#7f7f7f', '#ff0000', '#00ff00', '#ffff00', '#5c5cff', '#ff00ff', '#00ffff', '#ffffff',
];
const CUBE = [0, 95, 135, 175, 215, 255];

export type ThemeName = 'dark' | 'light';

// The xterm value of an ANSI-256 index; null for anything outside 0..255.
export function ansiHex(n: number): string | null {
  if (!Number.isInteger(n) || n < 0 || n > 255) return null;
  if (n < 16) return BASE16[n];
  let rgb: number[];
  if (n >= 232) {
    const g = 8 + 10 * (n - 232);
    rgb = [g, g, g];
  } else {
    const c = n - 16;
    rgb = [CUBE[Math.floor(c / 36)], CUBE[Math.floor(c / 6) % 6], CUBE[c % 6]];
  }
  return '#' + rgb.map((v) => v.toString(16).padStart(2, '0')).join('');
}

const channel = (v: number) => {
  const s = v / 255;
  return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4;
};

function luminance(hex: string): number {
  const [r, g, b] = [1, 3, 5].map((i) => parseInt(hex.slice(i, i + 2), 16));
  return 0.2126 * channel(r) + 0.7152 * channel(g) + 0.0722 * channel(b);
}

function mix(hex: string, toward: number, part: number): string {
  return (
    '#' +
    [1, 3, 5]
      .map((i) => Math.round(parseInt(hex.slice(i, i + 2), 16) * (1 - part) + toward * part))
      .map((v) => v.toString(16).padStart(2, '0'))
      .join('')
  );
}

// The colour of a bar in a theme, or null for a value that is no ANSI colour
// (the card then draws its own shade).
export function barColour(n: number | undefined, theme: ThemeName): string | null {
  if (n === undefined) return null;
  const hex = ansiHex(n);
  if (!hex) return null;
  const l = luminance(hex);
  if (theme === 'dark' && l < 0.05) return mix(hex, 255, 0.45);
  if (theme === 'light' && l > 0.7) return mix(hex, 0, 0.45);
  return hex;
}

// Up to three slots in the order given, so the second tag is always the
// second slot; one without a colour is null and draws the card's own shade.
export interface Slot {
  dark: string;
  light: string;
}

export function slots(colours: (number | undefined)[]): (Slot | null)[] {
  return colours.slice(0, 3).map((c) => {
    const dark = barColour(c, 'dark');
    const light = barColour(c, 'light');
    return dark && light ? { dark, light } : null;
  });
}
