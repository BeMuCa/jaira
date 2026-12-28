import type { Badge } from '@/entities/ticket';
// The answers of GET /api/search. Pure.
export interface Hit {
  repo: string;
  repo_name: string;
  board: string; // '' is the default board
  id: string;
  handle: string;
  title: string;
  lane: string;
  place: string;
  badge?: Badge | null; // only a ticket of the loaded board has one
}

export interface Command {
  text: string;
  key?: string;
  run: () => void;
}

export interface Answer {
  results: Hit[];
  more: boolean;
  errors: { repo: string; error: string }[];
}

// The hits by repository, the repository with the newest hit first.
export function byRepo(hits: Hit[]): { name: string; hits: Hit[] }[] {
  const out = new Map<string, { name: string; hits: Hit[] }>();
  for (const h of hits) {
    if (!out.has(h.repo)) out.set(h.repo, { name: h.repo_name, hits: [] });
    out.get(h.repo)!.hits.push(h);
  }
  return [...out.values()];
}

// Only the answer to the newest question is applied: run asks, and passes on
// what comes back unless another question was asked meanwhile, or drop said
// that the old one no longer stands.
export function newest<T>(apply: (value: T) => void) {
  let asked = 0;
  const run = async (ask: () => Promise<T>) => {
    const mine = ++asked;
    const value = await ask();
    if (mine === asked) apply(value);
  };
  return Object.assign(run, { drop: () => void asked++ });
}

interface Press {
  key: string;
  isComposing: boolean;
  ctrlKey: boolean;
  metaKey: boolean;
}

// What a press means to the dialog; null leaves it to what has the focus.
// onHit: a result's button has it, and Enter is that button's own press.
export function dialogKey(e: Press, onHit: boolean): 'up' | 'down' | 'open' | 'keep' | null {
  if (e.isComposing) return null;
  if (e.key === 'ArrowDown') return 'down';
  if (e.key === 'ArrowUp') return 'up';
  if (e.key === 'Enter') return onHit ? null : 'open';
  // Already open: the browser's own search must not take over.
  return (e.ctrlKey || e.metaKey) && e.key.toLowerCase() === 'k' ? 'keep' : null;
}

// The ticket written last first, a ticket with no readable date after the rest.
export function recent<T extends { updated_at?: unknown }>(tickets: T[]): T[] {
  const at = (t: T) => Date.parse(String(t.updated_at)) || 0;
  return [...tickets].sort((a, b) => at(b) - at(a));
}

export function matching<T extends { text: string }>(commands: T[], q: string): T[] {
  const word = q.trim().toLowerCase();
  return commands.filter((c) => c.text.toLowerCase().includes(word));
}

// The selected row, by key and not by place, so rows that arrive do not slide
// another one under the cursor. While the answer is out (pending) nothing is
// selected that the person did not choose: Enter must not run an unseen row.
// A chosen row that left selects nothing, for the same reason.
export function selected(keys: string[], chosen: string | null, pending: boolean): string | null {
  if (chosen !== null) return keys.includes(chosen) ? chosen : null;
  return pending ? null : (keys[0] ?? null);
}

export function stepped(keys: string[], current: string | null, dir: 1 | -1): string | null {
  const i = current === null ? -1 : keys.indexOf(current);
  if (i < 0) return keys[dir === 1 ? 0 : keys.length - 1] ?? null;
  return keys[(i + dir + keys.length) % keys.length];
}
