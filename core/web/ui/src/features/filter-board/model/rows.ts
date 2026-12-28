// The rows of the three pickers, read off every ticket of the board and its
// logbook, the filtered ones too: what is filtered out has to be there to be
// ticked back in.
import type { BoardData } from '@/entities/board';

export interface Row {
  value: string; // what goes into the filter
  count: number;
  colour?: number;
}

export type PickerKey = 'user' | 'milestone' | 'tag';

type Data = Pick<BoardData, 'tickets' | 'logbook' | 'tags' | 'milestones'>;

const byCount = (a: Row, b: Row) => b.count - a.count || a.value.localeCompare(b.value);

export function rows(d: Data, key: PickerKey): Row[] {
  const tickets = [...Object.values(d.tickets ?? {}).flat(), ...(d.logbook ?? [])];
  if (key === 'milestone') {
    const ids = new Set(tickets.map((t) => t.id));
    const names = new Map<string, number>();
    for (const m of d.milestones ?? []) names.set(m.name, (names.get(m.name) ?? 0) + 1);
    // A twin is addressed as <name>-<ID>, as the terminal board labels it.
    return (d.milestones ?? []).map((m) => ({
      value: names.get(m.name)! > 1 ? `${m.name}-${m.id}` : m.name,
      count: (m.members ?? []).filter((id) => ids.has(id)).length,
      colour: m.colour || undefined,
    }));
  }
  // One row per name whatever its case, counted once per ticket.
  const found = new Map<string, Row>();
  const add = (value: string, count: number, colour?: number) => {
    const at = value.toLowerCase();
    const row = found.get(at);
    if (row) row.count += count;
    else found.set(at, { value, count, colour });
  };
  if (key === 'tag') {
    for (const [name, colour] of Object.entries(d.tags ?? {})) add(name, 0, colour);
    for (const t of tickets) for (const name of t.tags ?? []) add(name, 1);
  } else {
    for (const t of tickets) {
      const people = [t.assignee, t.creator].filter((n): n is string => typeof n === 'string' && n !== '');
      for (const name of new Map(people.reverse().map((n) => [n.toLowerCase(), n])).values()) add(name, 1);
    }
  }
  return [...found.values()].sort(byCount);
}
