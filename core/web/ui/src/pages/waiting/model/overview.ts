// The cockpit's Overview, read only: what an open cockpit last said of each
// view, and how old that is. The rows and the words are the cockpit's own.
import { withBoard } from '../../../../../../mod/builtin/jaira-cockpit/hooks/board.ts';
import { clockOf, daysOf, HISTORY_DAYS, PR_GROUPS } from '../../../../../../mod/builtin/jaira-cockpit/hooks/overview.ts';
import type { OverviewKind, ReportRow, ReportsView, Stand, Views, WorkerRow } from '../../../../../../mod/builtin/jaira-cockpit/hooks/phone-overview.ts';
import { overviewWords, t } from '../../../../../../mod/builtin/jaira-cockpit/hooks/texts.ts';

export type { OverviewKind, WorkerRow } from '../../../../../../mod/builtin/jaira-cockpit/hooks/phone-overview.ts';
export type { Row } from '../../../../../../mod/builtin/jaira-cockpit/hooks/overview.ts';
export { clockOf, daysOf, HISTORY_DAYS, overviewWords as words, PR_GROUPS, withBoard };
export const theirsTitle = t.theirs;

export type Tab = 'summary' | 'workers' | 'queue' | 'prs' | 'log' | 'reports';
// What the cockpit answers; Queue and Log are two views of one read, as in the
// pane.
export const VIEWS: readonly [Tab, string, OverviewKind][] = [
  ['workers', overviewWords.tabWorkers, 'overview-workers'],
  ['queue', overviewWords.tabQueue, 'overview-board'],
  // Short, or six tabs are wider than a phone.
  ['prs', 'PRs', 'overview-prs'],
  ['log', overviewWords.tabLog, 'overview-board'],
  ['reports', t.paneReports, 'overview-reports'],
];
// The Summary first: jaira web reads it itself, so no cockpit is asked.
export const TABS: readonly (readonly [Tab, string, OverviewKind?])[] = [['summary', 'Summary'], ...VIEWS];
export const isView = (kind: string): kind is OverviewKind => VIEWS.some(([, , k]) => k === kind);

// What stands on the page of each view.
export type Stands = { [K in OverviewKind]?: Stand<Views[K]> };

// The stands with one more answer in them. before: the time of the last report
// the page had when it asked for older ones; undefined for a view read anew. One that
// cannot be read, one older than what stands there, and older reports to a list
// that was read anew since change nothing.
export function withAnswer(stands: Stands, kind: OverviewKind, answer: string, before?: string): Stands {
  let next: Stand<Views[OverviewKind]>;
  try {
    next = JSON.parse(answer) as typeof next;
  } catch {
    return stands;
  }
  if (typeof next?.at !== 'number' || typeof next.data !== 'object' || next.data === null) return stands;
  if (before === undefined) return (stands[kind]?.at ?? 0) > next.at ? stands : { ...stands, [kind]: next };
  const was = stands['overview-reports'];
  if (was === undefined || lastAt(was.data) !== before) return stands;
  // Those of that very time came again.
  const has = new Set(was.data.reports.map(reportKey));
  const { reports, older } = next.data as ReportsView;
  return { ...stands, 'overview-reports': { ...was, data: { reports: [...was.data.reports, ...reports.filter((r) => !has.has(reportKey(r)))], older } } };
}

export const lastAt = ({ reports }: ReportsView) => reports.at(-1)?.at;
export const reportKey = (r: ReportRow) => `${r.ticket} ${r.at} ${r.session} ${r.text}`;

// Older than this, a view is read anew when it is opened.
const FRESH_MS = 60_000;
export const isFresh = (at: number, now: number) => now - at < FRESH_MS;

// How old a stand is. now is on the computer's clock, as at is.
export function ageOf(at: number, now: number): string {
  const min = Math.floor((now - at) / 60_000);
  if (min < 1) return 'just now';
  if (min < 60) return `${min} min ago`;
  const hours = Math.floor(min / 60);
  return hours < 24 ? `${hours} h ${min % 60} min ago` : `${Math.floor(hours / 24)} d ${hours % 24} h ago`;
}

// Who waits for the person stands first, the dialog before the question; the
// rest as the pane has them.
const HELD = { blocked: 0, question: 1, working: 2, idle: 2 };
export const heldFirst = (workers: readonly WorkerRow[]) => [...workers].sort((a, b) => HELD[a.state] - HELD[b.state]);
