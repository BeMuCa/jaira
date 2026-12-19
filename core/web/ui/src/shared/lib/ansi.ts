// ANSI-256 colour numbers (what /board tags and milestones carry) to a hex
// string for CSS. 0-15 are the base colours, 16-231 a 6x6x6 cube, 232-255 greys.
const BASE = [
  '#000000', '#cd0000', '#00cd00', '#cdcd00', '#0000ee', '#cd00cd', '#00cdcd', '#e5e5e5',
  '#7f7f7f', '#ff0000', '#00ff00', '#ffff00', '#5c5cff', '#ff00ff', '#00ffff', '#ffffff',
];
const STEPS = [0, 95, 135, 175, 215, 255];

const hex = (n: number) => n.toString(16).padStart(2, '0');

// Out-of-range, fractional or missing input is null: the caller draws the
// neutral card shade instead of a wrong colour.
export function ansi256(n: unknown): string | null {
  if (typeof n !== 'number' || !Number.isInteger(n) || n < 0 || n > 255) return null;
  if (n < 16) return BASE[n];
  if (n < 232) {
    const i = n - 16;
    return '#' + hex(STEPS[Math.floor(i / 36)]) + hex(STEPS[Math.floor(i / 6) % 6]) + hex(STEPS[i % 6]);
  }
  const g = 8 + (n - 232) * 10;
  return '#' + hex(g) + hex(g) + hex(g);
}
