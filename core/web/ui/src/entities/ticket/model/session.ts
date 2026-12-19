import type { BoardSession } from '@/entities/board';

export interface SessionLine {
  id: string;
  quiet: boolean;
  focus: string;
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

// One line per session that has a focus or a ticket; the others say nothing.
// One that has not checkpointed for staleAfterMs (the server's rule) is dimmed,
// not removed: a crashed session's last focus is still the most useful thing.
export function sessionLines(sessions: BoardSession[], staleAfterMs: number, now = Date.now()): SessionLine[] {
  return (sessions ?? [])
    .filter((s) => s.focus || s.ticket_id)
    .map((s) => {
      const t = Date.parse(s.updated_at);
      const age = Number.isNaN(t) ? 0 : now - t;
      const quiet = age > staleAfterMs;
      return {
        id: s.id,
        quiet,
        focus: s.focus ?? '',
        handle: s.ticket_id ? s.ticket_id.slice(-6) : '',
        model: s.model ?? '',
        reasoning: s.reasoning ?? '',
        note: quiet ? `quiet ${roughAge(age)}` : '',
      };
    });
}
