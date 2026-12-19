// Escape closes the ticket panel only when nothing closer took it: not a key
// an input or dialog already used (a search box clears itself on Escape).
export interface KeyLike {
  key: string;
  defaultPrevented: boolean;
  target: { closest?(sel: string): unknown } | null;
}

const TAKEN = 'input, textarea, select, dialog, [role="dialog"], [contenteditable]';

export const closesPanel = (e: KeyLike) => e.key === 'Escape' && !e.defaultPrevented && !e.target?.closest?.(TAKEN);

// The panel's own keys: y copies the id, j and k step to the next and previous
// ticket, b follows the first blocker, l goes to the links. Typing in a field
// or holding a modifier is never one of them.
export type PanelKey = 'y' | 'j' | 'k' | 'b' | 'l';

export function panelKey(e: KeyLike & { ctrlKey?: boolean; metaKey?: boolean; altKey?: boolean }): PanelKey | null {
  if (e.defaultPrevented || e.ctrlKey || e.metaKey || e.altKey) return null;
  if (e.target?.closest?.(TAKEN)) return null;
  return e.key === 'y' || e.key === 'j' || e.key === 'k' || e.key === 'b' || e.key === 'l' ? e.key : null;
}
