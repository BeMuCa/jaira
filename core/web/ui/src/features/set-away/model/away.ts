import type { AwayProject, Where } from './types';

export const STATES: readonly [Where, string][] = [['here', 'At the computer'], ['phone', 'On the phone'], ['away', 'Away']];

export const labelOf = (state: Where) => STATES.find(([s]) => s === state)?.[1] ?? state;

// The state every project is in, undefined where they differ.
export const commonOf = (projects: readonly AwayProject[]): Where | undefined =>
  (projects.length > 0 && projects.every((p) => p.state === projects[0].state) ? projects[0].state : undefined);

// The head of the section: how it stands without opening it.
export function summaryOf(projects: readonly AwayProject[]): string {
  const common = commonOf(projects);
  if (common !== undefined) return projects.length === 1 ? labelOf(common) : `${labelOf(common)}, all projects`;
  return STATES.map(([s, label]) => [label, projects.filter((p) => p.state === s).length] as const)
    .filter(([, n]) => n > 0).map(([label, n]) => `${label}: ${n}`).join(' · ');
}

// What the mandate of a project does now.
export function mandateOf(p: AwayProject): string {
  if (!p.mandate) return 'The teamlead accepts nothing for you.';
  if (p.state !== 'away') return 'While you are away the teamlead accepts and merges your tickets.';
  return p.by_person ? 'The teamlead accepts and merges your tickets now.' : 'It does not count: away was not set by you on an unlocked device, in the cockpit or at a terminal.';
}

// When an "until" typed as a time of day is over: today, or tomorrow when that has
// passed. undefined for no time.
export function untilOf(time: string, now: Date): Date | undefined {
  const m = /^(\d{1,2}):(\d{2})$/.exec(time);
  if (!m) return undefined;
  const at = new Date(now);
  at.setHours(Number(m[1]), Number(m[2]), 0, 0);
  if (at <= now) at.setDate(at.getDate() + 1);
  return at;
}
