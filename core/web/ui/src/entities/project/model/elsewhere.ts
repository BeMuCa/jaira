import type { Project } from './types';

// What waits in the projects not shown, '' for nothing. A project that could
// not be counted is said, not left out; one that cannot be opened says so in
// the list.
export function elsewhereText(projects: readonly Project[], current: string): string {
  const others = projects.filter((p) => p.key !== current && !p.error);
  const waiting = others.reduce((n, p) => n + (p.waiting ?? 0), 0);
  const unknown = others.filter((p) => p.waiting === null).length;
  return [waiting > 0 && `${waiting} waiting elsewhere`, unknown > 0 && `${unknown} not counted`].filter(Boolean).join(', ');
}
