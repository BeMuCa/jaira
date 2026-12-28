// The page's address: #/<repo>/<view>?board=<name>&ticket=<id>. Repo, board,
// view and open ticket all live in the hash, so a reload or a pasted link
// opens the same place. wide=1 is the panel's wide toggle. Everything here is pure; app/model/route.svelte.ts
// owns the browser.
export const VIEWS = ['board', 'epics', 'roadmap', 'logbook', 'messages', 'settings', 'notes'] as const;
export type View = (typeof VIEWS)[number];

export const DEFAULT_VIEW: View = 'board';

export interface Route {
  repo: string; // repo key; '' until the first /api/repos answer picks one
  view: View;
  board: string; // '' is the default board
  ticket: string; // '' is no panel
  wide: boolean; // the panel covers the main area
  q: string; // the board filter, as typed
  me: boolean; // only what needs a person
  at: string; // where in Messages: '' the notifications, 'chat' or 'chat/<person>'
}

export const emptyRoute: Route = { repo: '', view: DEFAULT_VIEW, board: '', ticket: '', wide: false, q: '', me: false, at: '' };

const isView = (v: string): v is View => (VIEWS as readonly string[]).includes(v);

function decode(s: string): string {
  try {
    return decodeURIComponent(s);
  } catch {
    return s; // a hand-typed '%' must not crash the page
  }
}

export function parse(hash: string, search = ''): Route {
  const h = hash.replace(/^#\/?/, '');
  const q = h.indexOf('?');
  const path = q < 0 ? h : h.slice(0, q);
  const params = new URLSearchParams(q < 0 ? '' : h.slice(q + 1));
  const [repo = '', view = ''] = path.split('/');
  return {
    // ?repo=<key> is what 'jaira web' opens; the hash wins once there is one.
    repo: decode(repo) || new URLSearchParams(search).get('repo') || '',
    view: isView(view) ? view : DEFAULT_VIEW,
    board: params.get('board') ?? '',
    ticket: params.get('ticket') ?? '',
    wide: params.get('wide') === '1',
    q: params.get('q') ?? '',
    me: params.get('me') === '1',
    at: params.get('at') ?? '',
  };
}

export function format(r: Route): string {
  const p = new URLSearchParams();
  if (r.board) p.set('board', r.board);
  if (r.ticket) p.set('ticket', r.ticket);
  if (r.ticket && r.wide) p.set('wide', '1'); // wide is a way of showing a ticket: without one it is nothing
  if (r.q) p.set('q', r.q);
  if (r.me) p.set('me', '1');
  if (r.at && r.view === 'messages') p.set('at', r.at);
  const q = p.toString();
  return `#/${encodeURIComponent(r.repo)}/${r.view}${q ? '?' + q : ''}`;
}

// The search without ?repo=, so the portal's own filter query survives.
export function stripRepo(search: string): string {
  const p = new URLSearchParams(search);
  p.delete('repo');
  const s = p.toString();
  return s ? '?' + s : '';
}

// Whether moving from a to b is a step in history (back goes there) or only a
// refinement that replaces the entry: opening a ticket must not fill the
// back button.
export function pushes(a: Route, b: Route): boolean {
  return a.repo !== b.repo || a.board !== b.board || a.view !== b.view || a.at !== b.at;
}

// What a step leads to. Another repository starts unfiltered, as the terminal
// board does when it opens one; another board keeps the filter. An address that
// named no repository keeps its filter when one is picked.
export function step(cur: Route, next: Partial<Route>): Route {
  const cleared = cur.repo && next.repo !== undefined && next.repo !== cur.repo ? { q: '', me: false, at: '' } : {};
  return { ...cur, ...cleared, ...next };
}
