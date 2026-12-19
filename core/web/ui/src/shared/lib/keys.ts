// Escape closes the ticket panel only when nothing closer took it: not a key
// an input or dialog already used (a search box clears itself on Escape).
export interface KeyLike {
  key: string;
  defaultPrevented: boolean;
  target: { closest?(sel: string): unknown } | null;
}

export const closesPanel = (e: KeyLike) =>
  e.key === 'Escape' &&
  !e.defaultPrevented &&
  !e.target?.closest?.('input, textarea, select, dialog, [role="dialog"], [contenteditable]');
