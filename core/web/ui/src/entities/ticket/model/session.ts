import type { BoardSession } from '@/entities/board';

interface SessionLine {
  id: string;
  quiet: boolean;
  focus: string;
  ticket: string; // the whole id, '' with none
  handle: string;
  model: string;
  reasoning: string;
  // "quiet 25m" for a dimmed one.
  note: string;
}

export function roughAge(ms: number): string {
  const m = Math.floor(ms / 60_000);
  if (m < 1) return 'moments';
  if (m < 60) return `${m}m`;
  if (m < 1440) return `${Math.floor(m / 60)}h`;
  return `${Math.floor(m / 1440)}d`;
}

// The one rule for "an agent is at work", for cards, panel and agents menu: a
// session that has gone quiet, or whose time cannot be read, names no agent.
const atWork = (s: BoardSession, staleAfterMs: number, now: number) => now - Date.parse(s.updated_at) <= staleAfterMs;

// One line per session that has a focus or a ticket; the others say nothing.
// One that has not checkpointed for staleAfterMs (the server's rule) is dimmed,
// not removed: a crashed session's last focus is still the most useful thing.
export function sessionLines(sessions: BoardSession[], staleAfterMs: number, now = Date.now()): SessionLine[] {
  return (sessions ?? [])
    .filter((s) => s.focus || s.ticket_id)
    .map((s) => {
      const t = Date.parse(s.updated_at);
      const quiet = !atWork(s, staleAfterMs, now);
      return {
        id: s.id,
        quiet,
        focus: s.focus ?? '',
        ticket: s.ticket_id ?? '',
        handle: s.ticket_id ? s.ticket_id.slice(-6) : '',
        model: s.model ?? '',
        reasoning: s.reasoning ?? '',
        note: !quiet ? '' : Number.isNaN(t) ? 'quiet' : `quiet ${roughAge(now - t)}`,
      };
    });
}

// How many are at work: the quiet ones are listed but not counted.
export const live = (lines: SessionLine[]) => lines.filter((l) => !l.quiet).length;

// What the agent on a ticket is doing, by ticket id; of two on one ticket the
// newest counts.
export function workOf(sessions: BoardSession[], staleAfterMs: number, now = Date.now()): Map<string, { doing: string; model: string }> {
  const working = (sessions ?? [])
    .filter((s) => s.ticket_id && atWork(s, staleAfterMs, now))
    .sort((a, b) => Date.parse(a.updated_at) - Date.parse(b.updated_at));
  return new Map(working.map((s) => [s.ticket_id!, { doing: s.focus ?? '', model: s.model ?? '' }]));
}
