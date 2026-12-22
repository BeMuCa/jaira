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

// Every key the page knows, once: the handlers look them up here and the ?
// overlay lists them. `board` is the board page without an open ticket (with
// one, z and c too while focus is outside its panel, and m wherever it is),
// `panel` an open ticket, `global` every page. A row whose
// name no handler takes (force, open, back, search) is there to be listed.
export type Scope = 'board' | 'panel' | 'global';
export interface KeyRow {
  name: string;
  key: string;
  text: string;
  scope: Scope;
}

export const KEYS = [
  { scope: 'global', key: 'Ctrl/Cmd-K', name: 'search', text: 'search all repos' },
  { scope: 'global', key: '?', name: 'help', text: 'this key map' },
  { scope: 'global', key: 'r', name: 'refresh', text: 'reload' },
  { scope: 'global', key: 'L', name: 'roadmap', text: 'milestone roadmap' },
  { scope: 'global', key: 'S', name: 'settings', text: 'settings' },
  { scope: 'global', key: 'Escape', name: 'back', text: 'close the dialog, title box or panel, then clear the picked cards, then the filter' },
  { scope: 'board', key: 'n', name: 'new', text: 'new ticket' },
  { scope: 'board', key: '/', name: 'filter', text: 'filter' },
  { scope: 'board', key: 'u', name: 'people', text: 'pick people' },
  { scope: 'board', key: 'M', name: 'milestone', text: 'pick milestones' },
  { scope: 'board', key: 't', name: 'tags', text: 'pick tags' },
  { scope: 'board', key: 'h', name: 'needs-me', text: 'only tickets that need a person' },
  { scope: 'board', key: 'j', name: 'down', text: 'next card' },
  { scope: 'board', key: 'ArrowDown', name: 'down', text: 'next card' },
  { scope: 'board', key: 'k', name: 'up', text: 'previous card' },
  { scope: 'board', key: 'ArrowUp', name: 'up', text: 'previous card' },
  { scope: 'board', key: 'ArrowLeft', name: 'left', text: 'lane to the left' },
  { scope: 'board', key: 'ArrowRight', name: 'right', text: 'lane to the right' },
  { scope: 'board', key: 'g', name: 'first', text: 'first card' },
  { scope: 'board', key: 'G', name: 'last', text: 'last card' },
  { scope: 'board', key: 'Enter', name: 'open', text: 'open the card' },
  { scope: 'board', key: 'm', name: 'move', text: 'move the picked cards, else the open or current ticket' },
  { scope: 'board', key: 'f', name: 'force', text: 'force a refused move, in its dialog' },
  { scope: 'board', key: 'z', name: 'widen', text: 'widen empty lanes' },
  { scope: 'board', key: 'c', name: 'band', text: 'worked band on or off' },
  { scope: 'board', key: 'b', name: 'board', text: 'next board' },
  { scope: 'panel', key: 'y', name: 'y', text: 'copy the id' },
  { scope: 'panel', key: 'j', name: 'j', text: 'next ticket of the lane' },
  { scope: 'panel', key: 'k', name: 'k', text: 'previous ticket of the lane' },
  { scope: 'panel', key: 'b', name: 'b', text: 'first blocker' },
  { scope: 'panel', key: 'l', name: 'l', text: 'links' },
] as const satisfies readonly KeyRow[];

type Name<S extends Scope> = Extract<(typeof KEYS)[number], { scope: S }>['name'];

const named = <S extends Scope>(scope: S, key: string) =>
  (KEYS.find((r) => r.scope === scope && r.key === key)?.name ?? null) as Name<S> | null;

// With focus inside the ticket panel only m is the board's: it moves that ticket.
export const boardKey = (e: BoardKeyLike) => {
  if (keyTaken(e)) return null;
  const name = named('board', e.key);
  return name !== 'move' && e.target?.closest?.('[data-ticket-panel]') ? null : name;
};

// The keys that work on every page, the terminal board's. Never while typing,
// and never with Ctrl, Alt or Meta; the Shift that makes a capital is the key.
export const globalKey = (e: BoardKeyLike) => (keyTaken(e) ? null : named('global', e.key));

// Ctrl-K or Cmd-K, the one key with a modifier. It also works from inside a
// field (the filter box), but never over a dialog.
export const searchKey = (e: BoardKeyLike) =>
  (e.ctrlKey || e.metaKey) && !e.altKey && !(e as { shiftKey?: boolean }).shiftKey && !e.defaultPrevented &&
  e.key.toLowerCase() === 'k' && !e.target?.closest?.('dialog, [role="dialog"]');

// Enter on a focused button or link presses it, and an arrow in a list scrolls
// it: a page's own key for either must leave the key to the control.
export const controlOwns = (e: KeyLike) =>
  (e.key === 'Enter' && !!e.target?.closest?.('button, a[href], summary, [role="button"]')) ||
  (e.key.startsWith('Arrow') && !!e.target?.closest?.('ul, ol, select, [data-scroll]'));

// The panel's own keys. Typing in a field or holding a modifier is never one of
// them.
export type PanelKey = Name<'panel'>;

export function panelKey(e: KeyLike & { ctrlKey?: boolean; metaKey?: boolean; altKey?: boolean }): PanelKey | null {
  if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return null;
  if (e.target?.closest?.(EDITABLE)) return null;
  return named('panel', e.key);
}
