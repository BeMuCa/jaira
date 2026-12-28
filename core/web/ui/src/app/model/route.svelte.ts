import { emptyRoute, format, parse, pushes, step, stripRepo, type Route } from '@/shared/lib/route';

// ?repo=<key> is what 'jaira web' opens. It moves into the hash and leaves
// the search, so the portal's own filter query (?q=...) is not clobbered.

function fromAddress(): Route {
  // 'jaira web' answers /messages?project=<key>#chat/<person> too.
  if (location.pathname === '/messages') {
    const project = new URLSearchParams(location.search).get('project') ?? '';
    const r = parse(`#/${encodeURIComponent(project)}/messages?at=${location.hash.slice(1)}`);
    history.replaceState(null, '', '/' + format(r));
    return r;
  }
  const r = parse(location.hash, location.search);
  if (new URLSearchParams(location.search).has('repo')) {
    const hash = r.repo ? format(r) : location.hash;
    history.replaceState(null, '', location.pathname + stripRepo(location.search) + hash);
  }
  return r;
}

export const route = $state<Route>({ ...emptyRoute, ...fromAddress() });

function sync(r: Route) {
  route.repo = r.repo;
  route.view = r.view;
  route.board = r.board;
  route.ticket = r.ticket;
  route.wide = r.wide;
  route.q = r.q;
  route.me = r.me;
  route.at = r.at;
}

// A step the back button should return to (repo, board, view) pushes; opening
// a ticket or a fallback correction replaces the entry.
export function go(next: Partial<Route>, replace = false) {
  const cur = { ...route };
  const r = step(cur, next);
  if (format(r) === format(cur)) return;
  sync(r);
  const url = location.pathname + location.search + format(r);
  if (replace || !pushes(cur, r)) history.replaceState(null, '', url);
  else history.pushState(null, '', url);
}

addEventListener('hashchange', () => sync(parse(location.hash, location.search)));
