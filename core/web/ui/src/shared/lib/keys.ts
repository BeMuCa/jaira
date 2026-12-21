// Escape closes the ticket panel only when nothing closer took it: not a key
// an input or dialog already used (a search box clears itself on Escape).
export interface KeyLike {
  key: string;
  defaultPrevented: boolean;
  target: { closest?(sel: string): unknown } | null;
}

const EDITABLE = 'input, textarea, select, dialog, [role="dialog"], [contenteditable]';

export const closesPanel = (e: KeyLike) =>
  e.key === 'Escape' &&
  !e.defaultPrevented &&
  !e.target?.closest?.(EDITABLE);

// The board's own keys, the terminal board's: z widens the empty lanes, c
// turns the band round a worked card off, b goes to the next board. Never
// while typing, and never with a modifier (Ctrl-C is copy).
export interface BoardKeyLike extends KeyLike {
  ctrlKey: boolean;
  metaKey: boolean;
  altKey: boolean;
}

export function boardKey(e: BoardKeyLike): 'widen' | 'band' | 'board' | null {
  if (e.ctrlKey || e.metaKey || e.altKey || e.defaultPrevented) return null;
  if (e.target?.closest?.(EDITABLE)) {
    return null;
  }
  return e.key === 'z' ? 'widen' : e.key === 'c' ? 'band' : e.key === 'b' ? 'board' : null;
}

// The keys that work on every page, the terminal board's: L opens the
// milestone roadmap. Never while typing, and never with Ctrl, Alt or Meta; the
// Shift that makes the capital is the key.
export function globalKey(e: BoardKeyLike): 'roadmap' | null {
  if (e.ctrlKey || e.metaKey || e.altKey || e.defaultPrevented) return null;
  if (e.target?.closest?.(EDITABLE)) return null;
  return e.key === 'L' ? 'roadmap' : null;
}
