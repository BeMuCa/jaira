// How long a toast has left after ms more. Pure.
// held: the pointer or the focus is on it. blocked: a modal dialog is open, so
// nobody can press it or hear it.
export function countdown(left: number, ms: number, { held, blocked }: { held?: boolean; blocked?: boolean }): number {
  if (held) return Math.max(left, 3000);
  return blocked ? left : Math.max(0, left - ms);
}

// The messages after a new one. One that stays reports a failure and is kept;
// one that runs out by itself is replaced.
export const added = <T extends { left: number }>(list: T[], next: T) => [...list.filter((t) => t.left === Infinity), next];
