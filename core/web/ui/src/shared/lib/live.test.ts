import { test } from 'node:test';
import assert from 'node:assert/strict';
import { backoff, CLOSED, correction, correctionNotice, createLive, initialState, repoListState, type Deps, type LiveState, type RepoInfo, type Stream } from './live.ts';
import { request } from '../api/http.ts';

class FakeStream implements Stream {
  readyState = 1;
  onopen: ((e: unknown) => void) | null = null;
  onerror: ((e: unknown) => void) | null = null;
  closed = false;
  handlers = new Map<string, (e: { data?: string }) => void>();
  addEventListener(t: string, fn: (e: { data?: string }) => void) {
    this.handlers.set(t, fn);
  }
  close() {
    this.closed = true;
  }
  emit(t: string, data?: string) {
    this.handlers.get(t)?.({ data });
  }
  fail(state = CLOSED) {
    this.readyState = state;
    this.onerror?.({});
  }
}

interface Pending {
  path: string;
  ok: (v: unknown) => void;
  err: (e: unknown) => void;
}

function rig() {
  const pending: Pending[] = [];
  const streams: FakeStream[] = [];
  const timers: { fn: () => void; ms: number; live: boolean }[] = [];
  const log: string[] = [];
  const deps: Deps = {
    get(path) {
      log.push(path);
      return new Promise((ok, err) => pending.push({ path, ok, err }));
    },
    open() {
      const s = new FakeStream();
      streams.push(s);
      return s;
    },
    after(fn, ms) {
      const t = { fn, ms, live: true };
      timers.push(t);
      return () => void (t.live = false);
    },
  };
  let state!: LiveState<{ n: number }>;
  const live = createLive<{ n: number }>(deps, (s) => (state = s));
  const tick = () => new Promise((r) => setImmediate(r));
  // Answer the oldest pending request for path.
  const answer = async (path: string, v: unknown) => {
    const i = pending.findIndex((p) => p.path === path);
    assert.ok(i >= 0, `no pending ${path}; have ${pending.map((p) => p.path)}`);
    pending.splice(i, 1)[0].ok(v);
    await tick();
  };
  const fail = async (path: string, status: number, msg = 'x') => {
    const i = pending.findIndex((p) => p.path === path);
    assert.ok(i >= 0, `no pending ${path}`);
    pending.splice(i, 1)[0].err(Object.assign(new Error(msg), { status }));
    await tick();
  };
  return { live, pending, streams, timers, log, answer, fail, tick, get state() { return state; } };
}

const repo = (key: string, extra: Partial<RepoInfo> = {}): RepoInfo => ({ key, name: key, root: '/' + key, open: 1, ...extra });
const B = (key: string, board = '') => `/api/repos/${key}/board?board=${encodeURIComponent(board)}`;

async function started(repos: RepoInfo[], want: [string, string] = ['', '']) {
  const r = rig();
  r.live.select(...want);
  r.live.start();
  await r.answer('/api/repos', repos);
  return r;
}

test('empty repo list: nothing selected, no board fetched', async () => {
  const r = await started([]);
  assert.equal(r.state.reposLoaded, true);
  assert.equal(r.state.repo, '');
  assert.equal(r.state.data, null);
  assert.deepEqual(r.pending.map((p) => p.path), []);
});

test('loads the wanted repo and board', async () => {
  const r = await started([repo('a'), repo('b')], ['b', 'x y']);
  assert.equal(r.state.repo, 'b');
  await r.answer(B('b', 'x y'), { n: 1 });
  assert.deepEqual(r.state.data, { n: 1 });
});

test('a repo with an error shows the error and fetches no board', async () => {
  const r = await started([repo('a', { error: 'cannot open' })], ['a', '']);
  assert.equal(r.state.boardError, 'cannot open');
  assert.equal(r.state.data, null);
  assert.deepEqual(r.pending.map((p) => p.path), []);
});

test('a selected repo removed from /api/repos falls back to the first', async () => {
  const r = await started([repo('a'), repo('b')], ['b', 'x']);
  await r.answer(B('b', 'x'), { n: 1 });
  r.streams[0].emit('repos', '{"paths":null}');
  await r.answer('/api/repos', [repo('a')]);
  assert.equal(r.state.repo, 'a');
  assert.equal(r.state.board, '');
  assert.equal(r.state.data, null);
  await r.answer(B('a'), { n: 2 });
  assert.deepEqual(r.state.data, { n: 2 });
});

test('every repo gone: back to the empty state', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 1 });
  r.streams[0].emit('repos');
  await r.answer('/api/repos', []);
  assert.equal(r.state.repo, '');
  assert.equal(r.state.data, null);
});

test('an unknown board (404) falls back to the default board', async () => {
  const r = await started([repo('a')], ['a', 'nope']);
  await r.fail(B('a', 'nope'), 404, 'no such board');
  assert.equal(r.state.board, '');
  await r.answer(B('a'), { n: 3 });
  assert.deepEqual(r.state.data, { n: 3 });
  assert.equal(r.state.boardError, '');
});

test('a board name the server refuses (400) falls back to the default board too', async () => {
  const r = await started([repo('a')], ['a', 'n\u00f6pe']);
  await r.fail(B('a', 'n\u00f6pe'), 400, 'invalid');
  assert.equal(r.state.board, '');
  await r.answer(B('a'), { n: 4 });
  assert.deepEqual(r.state.data, { n: 4 });
});

test('a board failing with another status keeps what was shown and says why', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 1 });
  r.streams[0].emit('change', '{"repo":"a"}');
  await r.answer('/api/repos', [repo('a')]);
  await r.fail(B('a'), 500, 'boom');
  assert.deepEqual(r.state.data, { n: 1 });
  assert.equal(r.state.boardError, 'boom');
});

test('a board answer that breaks off leaves the board on screen and marks it stale', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 1 });
  r.streams[0].emit('change', '{"repo":"a"}');
  await r.answer('/api/repos', [repo('a')]);
  // What the real request() makes of such an answer, handed to the store.
  globalThis.fetch = async () => new Response('{"lanes":[', { status: 200 });
  const e = await request(B('a')).catch((e) => e);
  await r.fail(B('a'), e.status, e.message);
  assert.deepEqual(r.state.data, { n: 1 });
  assert.match(r.state.boardError, /broke off/);
});

test('a burst of change events: one load in flight and one queued', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.log.length = 0;
  for (let i = 0; i < 20; i++) r.streams[0].emit('change', '{"repo":"a"}');
  await r.tick();
  assert.equal(r.log.filter((p) => p === B('a')).length, 1);
  assert.equal(r.log.filter((p) => p === '/api/repos').length, 1);
  await r.answer(B('a'), { n: 1 });
  assert.equal(r.log.filter((p) => p === B('a')).length, 2);
  await r.answer(B('a'), { n: 2 });
  assert.equal(r.log.filter((p) => p === B('a')).length, 2);
  assert.deepEqual(r.state.data, { n: 2 });
});

test('a change in another repo does not reload this board', async () => {
  const r = await started([repo('a'), repo('b')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.log.length = 0;
  r.streams[0].emit('change', '{"repo":"b"}');
  await r.tick();
  assert.equal(r.log.includes(B('a')), false);
  assert.equal(r.log.includes('/api/repos'), true);
});

test('a garbled event rereads everything', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.log.length = 0;
  r.streams[0].emit('change', '{nope');
  await r.tick();
  assert.deepEqual(r.log.sort(), ['/api/repos', B('a')].sort());
});

test('an answer for a repo no longer selected is dropped', async () => {
  const r = await started([repo('a'), repo('b')], ['a', '']);
  assert.equal(r.pending.some((p) => p.path === B('a')), true);
  r.live.select('b', '');
  await r.tick();
  await r.answer(B('a'), { n: 'stale' }); // arrives late
  assert.equal(r.state.data, null);
  await r.answer(B('b'), { n: 7 });
  assert.deepEqual(r.state.data, { n: 7 });
});

test('the stream dying: backoff 1s doubling to 30s, reset on open, full reload on reconnect', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.streams[0].fail();
  assert.equal(r.state.offline, true);
  assert.equal(r.streams[0].closed, true);
  assert.equal(r.timers.at(-1)!.ms, 1000);
  r.timers.at(-1)!.fn();
  r.streams[1].fail();
  assert.equal(r.timers.at(-1)!.ms, 2000);
  for (const want of [4000, 8000, 16000, 30000, 30000]) {
    r.timers.at(-1)!.fn();
    r.streams.at(-1)!.fail();
    assert.equal(r.timers.at(-1)!.ms, want);
  }
  assert.equal(backoff(99), 30000);
  r.timers.at(-1)!.fn();
  r.log.length = 0;
  r.streams.at(-1)!.onopen!({});
  assert.equal(r.state.offline, false);
  await r.tick();
  assert.deepEqual(r.log.sort(), ['/api/repos', B('a')].sort());
  // success reset the backoff
  r.streams.at(-1)!.fail();
  assert.equal(r.timers.at(-1)!.ms, 1000);
});

test('every open rereads, the first one too, and a browser-side reconnect', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.log.length = 0;
  r.streams[0].onopen!({});
  await r.tick();
  assert.deepEqual(r.log.sort(), ['/api/repos', B('a')].sort());
  await r.answer('/api/repos', [repo('a')]);
  await r.answer(B('a'), { n: 1 });
  r.log.length = 0;
  r.streams[0].fail(0); // CONNECTING: the browser retries itself
  assert.equal(r.timers.length, 0);
  r.streams[0].onopen!({});
  await r.tick();
  assert.deepEqual(r.log.sort(), ['/api/repos', B('a')].sort());
});

test('a change between the first board read and the stream opening is shown', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 'before the change' });
  r.streams[0].onopen!({}); // no event is replayed for what happened meanwhile
  await r.tick();
  await r.answer(B('a'), { n: 'after the change' });
  assert.deepEqual(r.state.data, { n: 'after the change' });
});

test('a stream open before the repo list is answered reads the board once', async () => {
  const r = rig();
  r.live.select('a', '');
  r.live.start();
  r.streams[0].onopen!({});
  await r.answer('/api/repos', [repo('a')]);
  await r.answer('/api/repos', [repo('a')]);
  await r.answer(B('a'), { n: 1 });
  assert.equal(r.log.filter((p) => p === B('a')).length, 1);
  assert.deepEqual(r.pending, []);
});

test('an open while paused loads nothing until resume', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.log.length = 0;
  r.live.pause();
  r.streams[0].onopen!({});
  await r.tick();
  assert.deepEqual(r.log, []);
  r.live.resume();
  await r.tick();
  assert.deepEqual(r.log.sort(), ['/api/repos', B('a')].sort());
});

test('events while paused: nothing loads, one reload on resume', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.log.length = 0;
  r.live.pause();
  for (let i = 0; i < 5; i++) r.streams[0].emit('change', '{"repo":"a"}');
  r.streams[0].emit('repos');
  await r.tick();
  assert.deepEqual(r.log, []);
  r.live.resume();
  await r.tick();
  assert.deepEqual(r.log.sort(), ['/api/repos', B('a')].sort());
  r.live.resume(); // a second resume is a no-op
  await r.tick();
  assert.equal(r.log.length, 2);
});

test('an answer arriving while paused is held back and reloaded on resume', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.streams[0].emit('change', '{"repo":"a"}');
  await r.tick();
  r.live.pause();
  await r.answer(B('a'), { n: 'during drag' });
  assert.deepEqual(r.state.data, { n: 0 });
  r.live.resume();
  await r.tick();
  await r.answer(B('a'), { n: 5 });
  assert.deepEqual(r.state.data, { n: 5 });
});

test('resume without anything missed loads nothing', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.log.length = 0;
  r.live.pause();
  r.live.resume();
  await r.tick();
  assert.deepEqual(r.log, []);
});

test('/api/repos failing or answering junk shows an error and keeps the page alive', async () => {
  const r = rig();
  r.live.start();
  await r.fail('/api/repos', 500, 'down');
  assert.equal(r.state.reposError, 'down');
  assert.equal(r.state.reposLoaded, true);
  r.streams[0].emit('repos');
  await r.answer('/api/repos', { not: 'an array' });
  assert.match(r.state.reposError, /unexpected/);
  r.streams[0].emit('repos');
  await r.answer('/api/repos', [repo('a')]);
  assert.equal(r.state.reposError, '');
  assert.equal(r.state.repo, 'a');
});

test('stop closes the stream, cancels the retry and drops late answers', async () => {
  const r = await started([repo('a')], ['a', '']);
  r.streams[0].fail();
  r.live.stop();
  assert.equal(r.timers.at(-1)!.live, false);
  await r.answer(B('a'), { n: 1 });
  assert.equal(r.state.data, null);
});

test('a failed first /api/repos does not correct the address; the wanted repo and board survive until it answers', async () => {
  const r = rig();
  r.live.select('b', 'x');
  r.live.start();
  await r.fail('/api/repos', 500, 'down');
  const want = { repo: 'b', board: 'x' };
  assert.equal(correction(r.state, want), null);
  r.streams[0].emit('repos');
  await r.answer('/api/repos', [repo('a'), repo('b')]);
  assert.equal(correction(r.state, want), null);
  assert.deepEqual([r.state.repo, r.state.board], ['b', 'x']);
});

test('a loaded list that lacks the wanted repo or board corrects the address to what is shown', async () => {
  const r = await started([repo('a')], ['gone', 'x']);
  assert.deepEqual(correction(r.state, { repo: 'gone', board: 'x' }), { repo: 'a', board: '' });
  assert.equal(correction(r.state, { repo: 'a', board: '' }), null);
});

test('an empty loaded list corrects the address to no repo', async () => {
  const r = await started([], ['b', '']);
  assert.deepEqual(correction(r.state, { repo: 'b', board: '' }), { repo: '', board: '' });
});

test('/api/repos tells which repo jaira web was started in, and it survives a reload', async () => {
  const r = await started([repo('a', { start: true }), repo('b')], ['b', '']);
  assert.deepEqual(r.state.repos.map((x) => x.start ?? false), [true, false]);
  r.streams[0].emit('repos');
  await r.answer('/api/repos', [repo('a', { start: true }), repo('b')]);
  assert.equal(r.state.repos.find((x) => x.start)?.key, 'a');
});

test('a hidden start repo is not listed', async () => {
  const r = await started([repo('a'), repo('w', { start: true, hidden: true })], ['a', '']);
  assert.deepEqual(r.state.repos.map((x) => x.key), ['a']);
});

test('a failed /api/repos is an error state, not an empty list', async () => {
  const r = rig();
  r.live.select('', '');
  r.live.start();
  assert.equal(repoListState(initialState()), 'loading');
  await r.fail('/api/repos', 500, 'boom');
  assert.equal(repoListState(r.state), 'error');
});

test('an empty answer is the empty state', async () => {
  assert.equal(repoListState((await started([])).state), 'empty');
});

test('a correction names the repository when that is what is gone, else the board', () => {
  assert.match(correctionNotice({ repo: 'a', board: '' }, { repo: 'gone', board: 'ops' }), /repository "gone"/);
  assert.match(correctionNotice({ repo: 'a', board: '' }, { repo: 'a', board: 'ops' }), /board "ops"/);
  assert.equal(correctionNotice({ repo: 'a', board: 'ops' }, { repo: 'a', board: 'ops' }), '');
  assert.equal(correctionNotice({ repo: 'a', board: '' }, { repo: '', board: '' }), '');
  assert.match(correctionNotice({ repo: 'a', board: '' }, { repo: '', board: 'ops' }), /board "ops"/);
  assert.equal(correctionNotice({ repo: 'a', board: 'ops' }, { repo: '', board: 'ops' }), '');
});

test('an answer for an older filter is dropped and the old board stays until the new one is there', async () => {
  const r = await started([repo('a')]);
  await r.answer(B('a'), { n: 1 });
  r.live.select('a', '', 'one');
  assert.equal(r.state.data?.n, 1);
  r.live.select('a', '', 't w&');
  await r.answer(`${B('a')}&q=one`, { n: 2 });
  assert.equal(r.state.data?.n, 1);
  await r.answer(`${B('a')}&q=${encodeURIComponent('t w&')}`, { n: 3 });
  assert.equal(r.state.data?.n, 3);
  r.live.select('a', '', '');
  await r.answer(B('a'), { n: 4 });
  assert.equal(r.state.data?.n, 4);
});

const broken = () => [repo('a', { error: 'cannot open' })];
const boardReads = (r: ReturnType<typeof rig>) => r.log.filter((p) => p === B('a')).length;

// The ways a repair reaches the page. Each answers the list after the store has
// already looked at the old, broken entry.
const repairs: [string, (r: ReturnType<typeof rig>) => void][] = [
  ['a repos event', (r) => r.streams[0].emit('repos')],
  ['r', (r) => r.live.refresh()],
  ['a reconnect', (r) => {
    r.streams[0].fail(0);
    r.streams[0].onopen!({});
  }],
  ['a change event', (r) => r.streams[0].emit('change', '{"repo":"a"}')],
  ['a garbled event', (r) => r.streams[0].emit('change', '{nope')],
];
for (const [name, repair] of repairs) {
  test(`a repaired repo shows its board again, seen through ${name}`, async () => {
    const r = await started(broken(), ['a', '']);
    repair(r);
    await r.answer('/api/repos', [repo('a')]);
    await r.answer(B('a'), { n: 1 });
    assert.deepEqual(r.state.data, { n: 1 });
    assert.equal(r.state.boardError, '');
  });
}

test('a board read that failed is read again after a repos event', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.fail(B('a'), 500, 'boom');
  r.streams[0].emit('repos');
  await r.answer('/api/repos', [repo('a')]);
  await r.answer(B('a'), { n: 1 });
  assert.equal(r.state.boardError, '');
});

test('a repo that breaks while shown says so, and its board comes back when repaired', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 1 });
  r.streams[0].emit('repos');
  await r.answer('/api/repos', broken());
  assert.equal(r.state.boardError, 'cannot open');
  assert.equal(r.state.data, null);
  r.streams[0].emit('repos');
  await r.answer('/api/repos', [repo('a')]);
  await r.answer(B('a'), { n: 2 });
  assert.deepEqual(r.state.data, { n: 2 });
});

test('a 404 for a repo still listed reads the board once per event, not in a loop', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.fail(B('a'), 404, 'gone');
  await r.answer('/api/repos', [repo('a')]);
  assert.equal(boardReads(r), 1);
  r.streams[0].emit('repos');
  await r.answer('/api/repos', [repo('a')]);
  await r.fail(B('a'), 404, 'gone');
  await r.answer('/api/repos', [repo('a')]);
  assert.equal(boardReads(r), 2);
  assert.deepEqual(r.pending, []);
});

test('a repos event while the failing board read is in flight leads to one more read', async () => {
  const r = await started([repo('a')], ['a', '']);
  r.streams[0].emit('repos');
  await r.answer('/api/repos', [repo('a')]);
  await r.fail(B('a'), 500, 'boom');
  await r.answer(B('a'), { n: 1 });
  assert.equal(boardReads(r), 2);
  assert.deepEqual(r.state.data, { n: 1 });
});

test('a repos event while an older list answer is in flight leads to one more read', async () => {
  const r = await started([repo('a')], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.log.length = 0;
  r.streams[0].emit('repos');
  r.streams[0].emit('repos'); // queued behind the first
  await r.answer('/api/repos', broken());
  await r.answer('/api/repos', [repo('a')]);
  await r.answer(B('a'), { n: 1 });
  assert.equal(boardReads(r), 1);
  assert.deepEqual(r.state.data, { n: 1 });
});

test('a broken repo selected while the list that repairs it is in flight gets its board', async () => {
  const r = await started([repo('a'), repo('b', { error: 'cannot open' })], ['a', '']);
  await r.answer(B('a'), { n: 0 });
  r.live.refresh();
  await r.answer(B('a'), { n: 0 });
  r.live.select('b', '');
  await r.answer('/api/repos', [repo('a'), repo('b')]);
  await r.answer(B('b'), { n: 1 });
  assert.deepEqual(r.state.data, { n: 1 });
  assert.equal(r.state.boardError, '');
});

test('a board without a repository opens that board of the first repo', async () => {
  const r = await started([repo('a'), repo('b')], ['', 'ops']);
  assert.deepEqual([r.state.repo, r.state.board], ['a', 'ops']);
  assert.equal(correctionNotice(correction(r.state, { repo: '', board: 'ops' })!, { repo: '', board: 'ops' }), '');
  await r.answer(B('a', 'ops'), { n: 1 });
  assert.deepEqual(r.state.data, { n: 1 });
});

test('a board without a repository that the first repo lacks is named in the notice', async () => {
  const r = await started([repo('a')], ['', 'ops']);
  r.live.select('a', 'ops'); // the address, corrected to the repo shown
  await r.fail(B('a', 'ops'), 404, 'no such board');
  const want = { repo: 'a', board: 'ops' };
  assert.match(correctionNotice(correction(r.state, want)!, want), /board "ops" does not exist/);
});

const waiting = (r: ReturnType<typeof rig>) => r.timers.filter((t) => t.live).length;
const fire = (t: { fn: () => void; live: boolean }) => ((t.live = false), t.fn());
const openStreams = (r: ReturnType<typeof rig>) => r.streams.filter((s) => !s.closed).length;

test('a page load that connects is never offline; an error is, an open ends it', async () => {
  const r = await started([repo('a')]);
  assert.equal(r.state.offline, false);
  r.streams[0].onopen!({});
  assert.equal(r.state.offline, false);
  r.streams[0].fail();
  assert.equal(r.state.offline, true);
  r.timers[0].fn();
  r.streams[1].onopen!({});
  assert.equal(r.state.offline, false);
});

test('reconnect during the backoff leaves one open stream, no timer, and reads again', async () => {
  const r = await started([repo('a')]);
  await r.answer(B('a'), { n: 1 });
  r.streams[0].fail();
  const reads = r.log.length;
  r.live.reconnect();
  assert.equal(r.state.retrying, true);
  assert.equal(waiting(r), 0);
  assert.equal(openStreams(r), 1);
  assert.deepEqual(r.log.slice(reads), ['/api/repos', B('a')]);
  r.streams[1].onopen!({});
  assert.equal(r.state.retrying, false);
});

test('reconnect pressed twice closes the first; a failed one ends retrying and backs off from 1s', async () => {
  const r = await started([repo('a')]);
  r.streams[0].fail();
  fire(r.timers[0]);
  r.streams[1].fail(); // second wait, 2 s
  r.live.reconnect();
  r.live.reconnect();
  assert.equal(openStreams(r), 1);
  assert.equal(waiting(r), 0);
  r.streams.at(-1)!.fail();
  assert.equal(r.state.retrying, false);
  assert.equal(r.timers.at(-1)!.ms, 1000);
  assert.equal(waiting(r), 1);
});

test('a closed stream changes nothing any more: no open, error or event of it', async () => {
  const r = await started([repo('a')]);
  r.streams[0].fail();
  r.live.reconnect();
  r.streams[1].onopen!({});
  const reads = r.log.length;
  r.streams[0].onopen!({});
  r.streams[0].emit('repos');
  r.streams[0].fail();
  assert.equal(r.state.offline, false);
  assert.equal(r.log.length, reads);
  assert.equal(waiting(r), 0);
  assert.equal(openStreams(r), 1);
});

test('reconnect while paused reads only on resume; before start it does nothing', async () => {
  const idle = rig();
  idle.live.reconnect();
  assert.equal(idle.streams.length, 0);
  const r = await started([repo('a')]);
  await r.answer(B('a'), { n: 1 });
  r.live.pause();
  const reads = r.log.length;
  r.live.reconnect();
  r.streams[1].onopen!({});
  await r.tick();
  assert.deepEqual(r.state.data, { n: 1 });
  r.live.resume();
  assert.ok(r.log.length > reads);
});

test('refresh resolves once both reads have answered', async () => {
  const r = await started([repo('a')]);
  await r.answer(B('a'), { n: 1 });
  let done = false;
  void r.live.refresh().then(() => (done = true));
  await r.answer('/api/repos', [repo('a')]);
  assert.equal(done, false);
  await r.answer(B('a'), { n: 2 });
  assert.equal(done, true);
});
