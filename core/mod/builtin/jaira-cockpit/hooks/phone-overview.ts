// What the cockpit hands the page on a phone for its Overview (WKMZ1K): the
// Overview pane's own reads, the Reports window's, and the figures of the
// workers tool, each with the session that answered and when it read them.
// Shared with that page, which only draws them. Pure; register.tsx reads.

import type { Missing, Waiting } from './board.ts'
import { heldLabel, isUnread, type Reports } from './filter.ts'
import { body } from './frame.ts'
import { durationOf, workerKey, type Overview, type Prs, type Worker } from './overview.ts'
import type { WorkerStand } from './sessions.ts'

// One ask for each, so that a forge that answers late holds up no other.
export type OverviewKind = 'overview-workers' | 'overview-board' | 'overview-prs' | 'overview-reports'

// session: which cockpit answered. at: when it had read this, in milliseconds.
export type Stand<T> = { session: string; at: number; data: T }

// seen: how long the agent has been seen, as the Workers tab says it. stands:
// its context, its cache and its next round, as the workers tool says them,
// which knows only who carries a ticket as a whole; '' for any other. report:
// the first line of its ticket's last report.
export type WorkerRow = Worker & { seen: string; stands: string; report: string }
export type WorkersView = { workers: WorkerRow[]; missing: Missing[] }

export type TheirRow = Pick<Waiting, 'id' | 'lane' | 'board' | 'assignee' | 'verdict' | 'question'>
export type BoardView = Overview & { theirs: TheirRow[] }

// session: the one the report reached. held: who held it back from it, ''
// for one that was not.
export type ReportRow = { ticket: string; at: string; origin: string; session: string; held: string; isNew: boolean; text: string }
export type ReportsView = { reports: ReportRow[]; older: number }

export type Views = { 'overview-workers': WorkersView; 'overview-board': BoardView; 'overview-prs': Prs; 'overview-reports': ReportsView }

export function workerRows(workers: readonly Worker[], since: Readonly<Record<string, number>>, reports: Readonly<Record<string, string>>, found: readonly WorkerStand[], now: number): WorkerRow[] {
  return workers.map(w => ({
    ...w,
    seen: durationOf(now - (since[workerKey(w)] ?? now)),
    stands: found.find(c => c.ticket === w.id && c.role === w.role)?.stands ?? '',
    report: reports[w.id] ?? '',
  }))
}

export const theirRows = (theirs: readonly Waiting[]): TheirRow[] =>
  theirs.map(({ id, lane, board, assignee, verdict, question }) => ({ id, lane, ...(board === undefined ? {} : { board }), assignee, verdict, question }))

export const reportRows = (reports: Reports): ReportRow[] =>
  reports.map(({ ticket, report: r }) => ({ ticket, at: r.at, origin: r.origin, session: r.session, held: heldLabel(r), isNew: isUnread(r), text: body(r.text) }))
