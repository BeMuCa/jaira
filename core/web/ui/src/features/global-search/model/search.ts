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
// what comes back unless another question was asked meanwhile.
export function newest<T>(apply: (value: T) => void) {
  let asked = 0;
  return async (ask: () => Promise<T>) => {
    const mine = ++asked;
    const value = await ask();
    if (mine === asked) apply(value);
  };
}
