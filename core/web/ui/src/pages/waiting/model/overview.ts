// The cockpit's Overview, read only: what an open cockpit last said of each
// view, and how old that is. The rows and the words are the cockpit's own.
import { withBoard } from '../../../../../../mod/builtin/jaira-cockpit/hooks/board.ts';
import { stamp } from '../../../../../../mod/builtin/jaira-cockpit/hooks/filter.ts';
import { clockOf, HISTORY_DAYS, PR_GROUPS } from '../../../../../../mod/builtin/jaira-cockpit/hooks/overview.ts';
import type { OverviewKind, ReportRow, ReportsView, Stand, Views, WorkerRow } from '../../../../../../mod/builtin/jaira-cockpit/hooks/phone-overview.ts';
import { overviewWords, t } from '../../../../../../mod/builtin/jaira-cockpit/hooks/texts.ts';

export type { BoardView, OverviewKind, ReportsView, Stand, WorkerRow } from '../../../../../../mod/builtin/jaira-cockpit/hooks/phone-overview.ts';
export type { Prs, Row } from '../../../../../../mod/builtin/jaira-cockpit/hooks/overview.ts';
export { clockOf, HISTORY_DAYS, overviewWords as words, PR_GROUPS, stamp, withBoard };
export const theirsTitle = t.theirs;

export type Tab = 'workers' | 'queue' | 'prs' | 'log' | 'reports';
// Queue and Log are two views of one read, as in the pane.
export const TABS: readonly [Tab, string, OverviewKind][] = [
  ['workers', overviewWords.tabWorkers, 'overview-workers'],
  ['queue', overviewWords.tabQueue, 'overview-board'],
  ['prs', overviewWords.prs, 'overview-prs'],
  ['log', overviewWords.tabLog, 'overview-board'],
  ['reports', t.paneReports, 'overview-reports'],
];
export const isView = (kind: string): kind is OverviewKind => TABS.some(([, , k]) => k === kind);

// What stands on the page of each view. got: how many reports were fetched,
// from where the next ones are asked for.
export type Stands = { [K in OverviewKind]?: Stand<Views[K]> & { got: number } };

// The stands with one more answer in them, asked for from the from-th report.
// One that cannot be read, one older than what stands there, and older reports
// to a list that was read anew since change nothing.
export function withAnswer(stands: Stands, kind: OverviewKind, answer: string, from = 0): Stands {
  let next: Stand<Views[OverviewKind]>;
  try {
    next = JSON.parse(answer) as typeof next;
  } catch {
    return stands;
  }
  if (typeof next?.at !== 'number' || typeof next.data !== 'object' || next.data === null) return stands;
  const was = stands[kind];
  const reports = (next.data as Partial<ReportsView>).reports ?? [];
  if (from === 0) return was !== undefined && was.at > next.at ? stands : { ...stands, [kind]: { ...next, got: reports.length } };
  if (was?.got !== from) return stands;
  // A report that came in meanwhile moved the others on by one.
  const before = (was.data as ReportsView).reports;
  const has = new Set(before.map(reportKey));
  const data = { ...(next.data as ReportsView), reports: [...before, ...reports.filter((r) => !has.has(reportKey(r)))] };
  return { ...stands, [kind]: { ...was, data, got: from + reports.length } };
}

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
