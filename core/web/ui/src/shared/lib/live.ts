// The live store's brain: which repo and board are shown, the answers for
// them, and the event stream that says when to ask again. Pure of the
// browser: fetch, EventSource and timers come in through Deps, so the tests
// drive it with fakes.
//
// Rules, each with a test:
//  - one load in flight per kind, a burst queues exactly one more;
//  - an answer for a repo or board no longer selected is dropped;
//  - the stream dying is retried with backoff 1s..30s;
//  - every open of the stream rereads everything, the first one too: what
//    changed before it was open is never sent again;
//  - an event, r or an open of the stream that finds the shown repo or its
//    board in error reads the board once more, also when it arrives before the
//    error does; a 404's own list reread does not, so it cannot loop;
//  - so does the list alone calling the shown repo broken: a newer one that
//    says repaired reads its board;
//  - while paused (a drag is on) nothing is applied; one reload on resume.

import { message } from './message.ts';

export interface RepoInfo {
  key: string;
  name: string;
  root: string;
  // The key /waiting knows it under: a linked worktree's is its main checkout's.
  project?: string;
  open: number;
  error?: string;
  // The repo 'jaira web' was started in; the server says so.
  start?: boolean;
  // The start repo when the project list does not hold it: only said so the UI
  // knows it; never listed or selectable.
  hidden?: boolean;
}

export interface LiveState<B> {
  repos: RepoInfo[];
  reposLoaded: boolean;
  reposError: string;
  // The repo and board actually shown. They differ from what was asked for
  // when that repo is gone or that board unknown.
  repo: string;
  board: string;
  data: B | null;
  boardError: string;
  // The stream reported an error and has not opened since. Not "never opened":
  // a page load that connects is never offline.
  offline: boolean;
  // A reconnect() whose stream has neither opened nor failed yet.
  retrying: boolean;
  paused: boolean;
}

export interface Stream {
  readyState: number;
  onopen: ((e: unknown) => void) | null;
  onerror: ((e: unknown) => void) | null;
  addEventListener(type: string, fn: (e: { data?: string }) => void): void;
  close(): void;
}

export interface Deps {
  get(path: string): Promise<unknown>;
  open(url: string): Stream;
  after(fn: () => void, ms: number): () => void;
}

export const CLOSED = 2; // EventSource.CLOSED
const BACKOFF_MIN = 1000;
const BACKOFF_MAX = 30000;

export const backoff = (attempt: number) => Math.min(BACKOFF_MAX, BACKOFF_MIN * 2 ** attempt);

const enc = encodeURIComponent;
const statusOf = (e: unknown) => (e as { status?: number })?.status;

export const initialState = <B>(): LiveState<B> => ({
  repos: [], reposLoaded: false, reposError: '', repo: '', board: '', data: null,
  boardError: '', offline: false, retrying: false, paused: false,
});

// The address is corrected to what the store shows, but only once the repo
// list has really been read: a failed answer shows no repos, and correcting
// then would erase the repo and board the address asked for.
export function correction<B>(s: LiveState<B>, want: { repo: string; board: string }) {
  const ready = s.reposLoaded && !s.reposError;
  return ready && (s.repo !== want.repo || s.board !== want.board) ? { repo: s.repo, board: s.board } : null;
}

// What a correction tells the reader: the repo is named when it is the one
// that is gone (the board is dropped with it), the board only when it alone is.
export function correctionNotice(fix: { repo: string; board: string }, want: { repo: string; board: string }): string {
  if (want.repo !== '' && fix.repo !== want.repo) return `The repository "${want.repo}" does not exist; showing the first repository.`;
  if (want.board !== '' && fix.board === '') return `The board "${want.board}" does not exist; showing the default board.`;
  return '';
}

// What the repo list shows: a failed answer is an error, not an empty list.
export const repoListState = <B>(s: LiveState<B>): 'loading' | 'error' | 'empty' | 'ready' =>
  !s.reposLoaded ? 'loading' : s.repos.length > 0 ? 'ready' : s.reposError ? 'error' : 'empty';

export function createLive<B>(deps: Deps, onState: (s: LiveState<B>) => void) {
  let s = initialState<B>();
  let wantRepo = '';
  let wantBoard = '';
  // The board filter. A changed one keeps the board on screen until the
  // answer for it is there.
  let wantQ = '';
  let running = false;
  let dirty = false; // something happened while paused
  let recheck = false; // asked to look again, or the list alone decided; no board read started since
  let stream: Stream | null = null;
  let cancelRetry: (() => void) | null = null;
  let attempt = 0;

  const set = (p: Partial<LiveState<B>>) => {
    s = { ...s, ...p };
    onState(s);
  };

  // One load in flight, a burst of triggers leaves one queued behind it. The
  // promise resolves when the load and the queued one have answered.
  function coalesced(run: () => Promise<void>) {
    let current: Promise<void> | null = null;
    let queued = false;
    return (): Promise<void> => {
      if (current) {
        queued = true;
        return current;
      }
      let done!: () => void;
      // Set before the first run: one that returns at once must not leave it set.
      const p = (current = new Promise<void>((r) => (done = r)));
      void (async () => {
        try {
          do {
            queued = false;
            await run();
          } while (queued && running);
        } finally {
          current = null;
          done();
        }
      })();
      return p;
    };
  }

  const loadRepos = coalesced(async () => {
    let list: unknown;
    try {
      list = await deps.get('/api/repos');
    } catch (e) {
      if (!running) return;
      if (s.paused) return void (dirty = true);
      set({ reposError: message(e), reposLoaded: true });
      return;
    }
    if (!running) return;
    if (s.paused) return void (dirty = true);
    if (!Array.isArray(list)) {
      set({ reposError: 'unexpected answer from /api/repos', reposLoaded: true });
      return;
    }
    set({ repos: (list as RepoInfo[]).filter((r) => !r.hidden), reposError: '', reposLoaded: true });
    reconcile();
    // The board read may have looked at the list this one replaces.
    if (recheck && (s.boardError || s.repos.find((r) => r.key === s.repo)?.error)) void loadBoard();
  });

  const loadBoard = coalesced(async () => {
    const repo = s.repo;
    const board = s.board;
    const q = wantQ;
    const stale = () => !running || repo !== s.repo || board !== s.board || q !== wantQ;
    const info = s.repos.find((r) => r.key === repo);
    if (!repo || !info) return;
    if (info.error) {
      // Nothing was read, the list alone decided: a newer one may say repaired.
      recheck = true;
      set({ data: null, boardError: info.error });
      return;
    }
    let data: unknown;
    recheck = false;
    try {
      data = await deps.get(`/api/repos/${enc(repo)}/board?board=${enc(board)}${q ? `&q=${enc(q)}` : ''}`);
    } catch (e) {
      if (stale()) return;
      if (s.paused) return void (dirty = true);
      if ((statusOf(e) === 404 || statusOf(e) === 400) && board !== '') {
        // An unknown board (404) or a name the server refuses (400: a typed
        // address with a space or an umlaut) falls back to the default
        // board, which always exists.
        wantBoard = '';
        set({ board: '', data: null, boardError: '' });
        void loadBoard();
        return;
      }
      if (statusOf(e) === 404) void loadRepos(); // the repo itself went
      set({ boardError: message(e) });
      if (recheck) void loadBoard();
      return;
    }
    if (stale()) return; // an older answer arriving after a newer question
    if (s.paused) return void (dirty = true);
    set({ data: data as B, boardError: '' });
  });

  // Settle which repo and board are shown from what is wanted and what exists.
  function reconcile() {
    const repo = s.repos.some((r) => r.key === wantRepo) ? wantRepo : (s.repos[0]?.key ?? '');
    // No repo asked for keeps the board asked for; a repo that is gone does not.
    const board = wantRepo === '' || repo === wantRepo ? wantBoard : '';
    if (repo === s.repo && board === s.board) return;
    wantRepo = repo;
    wantBoard = board;
    set({ repo, board, data: null, boardError: '' });
    if (repo) void loadBoard();
  }

  const reloadAll = async () => {
    recheck = true;
    await Promise.all([loadRepos(), loadBoard()]);
  };
  // As reloadAll, but a pause puts it off until resume.
  const reread = () => {
    if (s.paused) dirty = true;
    else void reloadAll();
  };

  function onEvent(kind: string, data?: string) {
    if (s.paused) {
      dirty = true;
      return;
    }
    if (kind === 'repos') {
      recheck = true;
      return void loadRepos();
    }
    let repo = '';
    try {
      repo = JSON.parse(data ?? '{}').repo ?? '';
    } catch {
      // A garbled event still means something changed: reread everything.
      return void reloadAll();
    }
    void loadRepos(); // the open counts in the sidebar
    if (repo !== s.repo) return;
    recheck = true;
    void loadBoard();
  }

  function connect() {
    cancelRetry = null;
    if (!running) return;
    const es = deps.open('/api/events');
    stream = es;
    // A stream reconnect() replaced may still speak; only the current one counts.
    es.onopen = () => {
      if (es !== stream) return;
      attempt = 0;
      set({ offline: false, retrying: false });
      reread();
    };
    es.onerror = () => {
      if (es !== stream) return;
      set({ offline: true, retrying: false });
      if (es.readyState === CLOSED && running) {
        es.close();
        cancelRetry = deps.after(connect, backoff(attempt++));
      } // otherwise the browser reconnects by itself
    };
    for (const kind of ['change', 'repos']) es.addEventListener(kind, (e) => es === stream && onEvent(kind, e.data));
  }

  return {
    get state() {
      return s;
    },
    start() {
      if (running) return;
      running = true;
      connect();
      void reloadAll();
    },
    // Try the stream now instead of waiting out the backoff, and read again.
    reconnect() {
      if (!running) return;
      cancelRetry?.();
      stream?.close();
      attempt = 0;
      set({ retrying: true });
      connect();
      reread();
    },
    stop() {
      running = false;
      cancelRetry?.();
      stream?.close();
      stream = null;
    },
    select(repo: string, board: string, q = '') {
      const refiltered = q !== wantQ;
      wantRepo = repo;
      wantBoard = board;
      wantQ = q;
      if (!s.reposLoaded) return;
      const before = `${s.repo} ${s.board}`;
      reconcile(); // loads by itself when the repo or board moved
      if (refiltered && before === `${s.repo} ${s.board}`) void loadBoard();
    },
    // Read everything again now: a write the watcher does not see (settings.json,
    // the catalogue) changes what the board shows.
    refresh: () => reloadAll(),
    pause() {
      if (!s.paused) set({ paused: true });
    },
    resume() {
      if (!s.paused) return;
      set({ paused: false });
      if (dirty) {
        dirty = false;
        void reloadAll();
      }
    },
  };
}
