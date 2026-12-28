// Escape closes the ticket panel only when nothing closer took it: not a key
// an input or dialog already used (a search box clears itself on Escape).
export interface KeyLike {
  key: string;
  defaultPrevented: boolean;
  target: object | null; // the browser says EventTarget
}

const within = (e: KeyLike, sel: string) => !!(e.target as { closest?(sel: string): unknown } | null)?.closest?.(sel);

const EDITABLE = 'input, textarea, select, dialog, [role="dialog"], [contenteditable]';

// A modal dialog owns every key. The target alone does not say one is open: a
// box disabled while it writes drops the focus to the page.
const modal = () => !!globalThis.document?.querySelector('dialog:modal');
// The key belongs to a field or a dialog, not to the page.
const owned = (e: KeyLike) => within(e, EDITABLE) || modal();

export const closesPanel = (e: KeyLike) => e.key === 'Escape' && !e.defaultPrevented && !owned(e);

// A repeating Enter would press a button or submit a field of a dialog the
// person has not read: the press that opened it is still down.
export const heldPress = (e: KeyLike & { repeat?: boolean }) =>
  e.key === 'Enter' && !!e.repeat && within(e, 'dialog :is(button, input)');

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
  e.ctrlKey || e.metaKey || e.altKey || e.defaultPrevented || owned(e);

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
  { scope: 'global', key: 'n', name: 'new', text: 'create what the page shows' },
  { scope: 'global', key: 'L', name: 'roadmap', text: 'milestone roadmap' },
  { scope: 'global', key: 'S', name: 'settings', text: 'settings' },
  { scope: 'global', key: 'E', name: 'epics', text: 'epics' },
  { scope: 'global', key: 'B', name: 'board', text: 'board' },
  { scope: 'global', key: 'Escape', name: 'back', text: 'close the dialog or panel, then clear the picked cards, then the filter' },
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
  { scope: 'panel', key: 'a', name: 'accept', text: 'accept the sign-off' },
  { scope: 'panel', key: 'R', name: 'reject', text: 'reject the ticket' },
  { scope: 'panel', key: 'X', name: 'delete', text: 'delete the ticket' },
] as const satisfies readonly KeyRow[];

type Name<S extends Scope> = Extract<(typeof KEYS)[number], { scope: S }>['name'];

const named = <S extends Scope>(scope: S, key: string) =>
  (KEYS.find((r) => r.scope === scope && r.key === key)?.name ?? null) as Name<S> | null;

// With focus inside the ticket panel only m is the board's: it moves that ticket.
export const boardKey = (e: BoardKeyLike) => {
  if (keyTaken(e)) return null;
  const name = named('board', e.key);
  return name !== 'move' && within(e, '[data-ticket-panel]') ? null : name;
};

// The keys that work on every page, the terminal board's. Never while typing,
// and never with Ctrl, Alt or Meta; the Shift that makes a capital is the key.
export const globalKey = (e: BoardKeyLike) => (keyTaken(e) ? null : named('global', e.key));

// Ctrl-K or Cmd-K, the one key with a modifier. It also works from inside a
// field (the filter box), but never over a dialog.
export const searchKey = (e: BoardKeyLike) =>
  (e.ctrlKey || e.metaKey) && !e.altKey && !(e as { shiftKey?: boolean }).shiftKey && !e.defaultPrevented &&
  e.key.toLowerCase() === 'k' && !within(e, 'dialog, [role="dialog"]') && !modal();

// Enter on a focused button or link presses it, and an arrow in a list scrolls
// it: a page's own key for either must leave the key to the control.
export const controlOwns = (e: KeyLike) =>
  (e.key === 'Enter' && within(e, 'button, a[href], summary, [role="button"]')) ||
  (e.key.startsWith('Arrow') && within(e, 'ul, ol, select, [data-scroll]'));

// The panel's own keys. Typing in a field or holding a modifier is never one of
// them.
export type PanelKey = Name<'panel'>;

// The keys that decide about a ticket: never from a held key.
const DECIDES: readonly string[] = ['accept', 'reject', 'delete'];

export function panelKey(e: BoardKeyLike & { repeat?: boolean }): PanelKey | null {
  if (keyTaken(e)) return null;
  const name = named('panel', e.key);
  return name && DECIDES.includes(name) && e.repeat ? null : name;
}
