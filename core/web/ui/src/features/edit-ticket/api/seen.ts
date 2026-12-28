// What this page's own writes made of a ticket's version. A decision names the
// version the person began it on; a write of their own since then is not a
// change they have not seen.
const own = new Map<string, [string, string][]>();

export function wrote(repo: string, id: string, before: string, after: string) {
  const k = `${repo}/${id}`;
  if (before !== after) own.set(k, [...(own.get(k) ?? []), [before, after]]);
}

// In the order written. A write on top of somebody else's does not start at the
// version carried, so it carries nothing and the decision is refused.
export const carried = (repo: string, id: string, version: string) =>
  (own.get(`${repo}/${id}`) ?? []).reduce((v, [before, after]) => (v === before ? after : v), version);
