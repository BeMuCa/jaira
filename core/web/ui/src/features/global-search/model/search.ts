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
