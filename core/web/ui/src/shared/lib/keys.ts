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
// turns the band round a worked card off, b goes to the next board, m moves a
// card. Never while typing, and never with a modifier (Ctrl-C is copy).
export interface BoardKeyLike extends KeyLike {
  ctrlKey: boolean;
  metaKey: boolean;
  altKey: boolean;
}

// A key a page leaves alone: one with a modifier, one already handled, one
// typed into an input or a dialog.
export const keyTaken = (e: BoardKeyLike) =>
  e.ctrlKey || e.metaKey || e.altKey || e.defaultPrevented || !!e.target?.closest?.(EDITABLE);

export function boardKey(e: BoardKeyLike): 'widen' | 'band' | 'board' | 'move' | null {
  if (keyTaken(e)) return null;
  return e.key === 'z' ? 'widen' : e.key === 'c' ? 'band' : e.key === 'b' ? 'board' : e.key === 'm' ? 'move' : null;
}

// The keys that work on every page, the terminal board's: L opens the
// milestone roadmap, S the settings. Never while typing, and never with Ctrl,
// Alt or Meta; the Shift that makes the capital is the key.
export function globalKey(e: BoardKeyLike): 'roadmap' | 'settings' | null {
  if (keyTaken(e)) return null;
  return e.key === 'L' ? 'roadmap' : e.key === 'S' ? 'settings' : null;
}

// Enter on a focused button or link presses it, and an arrow in a list scrolls
// it: a page's own key for either must leave the key to the control.
export const controlOwns = (e: KeyLike) =>
  (e.key === 'Enter' && !!e.target?.closest?.('button, a[href], summary, [role="button"]')) ||
  (e.key.startsWith('Arrow') && !!e.target?.closest?.('ul, ol, select, [data-scroll]'));

// The panel's own keys: y copies the id, j and k step to the next and previous
// ticket, b follows the first blocker, l goes to the links. Typing in a field
// or holding a modifier is never one of them.
export type PanelKey = 'y' | 'j' | 'k' | 'b' | 'l';

export function panelKey(e: KeyLike & { ctrlKey?: boolean; metaKey?: boolean; altKey?: boolean }): PanelKey | null {
  if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return null;
  if (e.target?.closest?.(EDITABLE)) return null;
  return e.key === 'y' || e.key === 'j' || e.key === 'k' || e.key === 'b' || e.key === 'l' ? e.key : null;
}
