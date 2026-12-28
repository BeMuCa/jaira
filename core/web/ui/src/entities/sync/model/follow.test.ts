import { test } from 'node:test';
import assert from 'node:assert/strict';
import { follow, HELD_MS, oneAtATime, REREAD_MS, RETRY_MS, SILENCE_MS, type Stream, type World } from './follow.ts';

// A browser by hand: what was opened, one clock, and whether the page is on screen.
function world() {
  const opened: { say: (name: string, data?: unknown) => void; isClosed: boolean }[] = [];
  let timers: { at: number; act: () => void }[] = [];
  let now = 0;
  let isVisible = true;
  let hear: (() => void) | undefined;
  const w: World = {
    open: () => {
      const on: Record<string, (e: { data?: string }) => void> = {};
      const s = { isClosed: false, say: (name: string, data: unknown = {}) => on[name]?.({ data: JSON.stringify(data) }) };
      opened.push(s);
      const stream: Stream = { addEventListener: (name, f) => { on[name] = f; }, close: () => { s.isClosed = true; } };
      return stream;
    },
    isVisible: () => isVisible,
    onVisibility: (f) => { hear = f; return () => { hear = undefined; }; },
    now: () => now,
    after: (ms, act) => {
      const t = { at: now + ms, act };
      timers.push(t);
      return () => { timers = timers.filter((x) => x !== t); };
    },
  };
  return {
    w,
    opened,
    last: () => opened[opened.length - 1]!,
    pass: (ms: number) => {
      for (const end = now + ms; ; ) {
        const t = timers.filter((x) => x.at <= end).sort((a, b) => a.at - b.at)[0];
        if (!t) { now = end; return; }
        now = t.at;
        timers = timers.filter((x) => x !== t);
        t.act();
      }
    },
    show: (v: boolean) => { isVisible = v; hear?.(); },
    pending: () => timers.length,
  };
}

function listener() {
  const log: string[] = [];
  return { log, heard: { sync: () => log.push('sync'), changed: () => log.push('changed'), lost: () => log.push('lost') } };
}

test('a page reads everything once connected, and again on every change', () => {
  const b = world();
  const { log, heard } = listener();
  follow('/events', heard, b.w);
  b.last().say('sync');
  b.last().say('sync');
  b.last().say('change');
  assert.deepEqual(log, ['sync', 'changed', 'sync', 'changed']);
});

test('without any change everything is read once a minute', () => {
  const b = world();
  const { log, heard } = listener();
  follow('/events', heard, b.w);
  b.last().say('sync');
  const beats = (ms: number) => { for (let t = 0; t < ms; t += 10_000) { b.pass(10_000); b.last().say('sync'); } };
  beats(REREAD_MS - 10_000);
  assert.equal(log.filter((x) => x === 'changed').length, 1);
  beats(10_000);
  assert.equal(log.filter((x) => x === 'changed').length, 2);
});

test('a lost connection is said, tried again until it is back, and then everything is read', () => {
  const b = world();
  const { log, heard } = listener();
  follow('/events', heard, b.w);
  b.last().say('sync');
  log.length = 0;
  b.last().say('error');
  assert.deepEqual(log, ['lost']);
  assert.equal(b.last().isClosed, true, 'the browser does not reconnect beside us');
  for (let i = 2; i < 5; i++) {
    b.pass(RETRY_MS);
    assert.equal(b.opened.length, i);
    b.last().say('error');
  }
  b.pass(RETRY_MS);
  log.length = 0;
  b.last().say('sync');
  assert.deepEqual(log, ['sync', 'changed']);
});

test('a silent connection counts as lost', () => {
  const b = world();
  const { log, heard } = listener();
  follow('/events', heard, b.w);
  b.last().say('sync');
  b.pass(SILENCE_MS - 1);
  b.last().say('sync');
  b.pass(SILENCE_MS - 1);
  assert.equal(log.includes('lost'), false);
  b.pass(1);
  assert.equal(log.at(-1), 'lost');
  // One that never says a word, too.
  b.pass(RETRY_MS);
  log.length = 0;
  b.pass(SILENCE_MS);
  assert.deepEqual(log, ['lost']);
});

test('a page in the background holds no connection and no timer; back on screen it reads everything', () => {
  const b = world();
  const { log, heard } = listener();
  const end = follow('/events', heard, b.w);
  b.last().say('sync');
  b.show(false);
  assert.equal(b.last().isClosed, true);
  assert.equal(b.pending(), 0);
  log.length = 0;
  b.last().say('error');
  b.pass(60 * 60_000);
  assert.deepEqual(log, []);
  assert.equal(b.opened.length, 1);
  b.show(true);
  assert.equal(b.opened.length, 2);
  b.last().say('sync');
  assert.deepEqual(log, ['sync', 'changed']);
  end();
  assert.equal(b.last().isClosed, true);
  assert.equal(b.pending(), 0);
});

test('reads run one at a time, and once more for all that was asked meanwhile', async () => {
  let runs = 0;
  let finish = () => {};
  const read = oneAtATime(() => { runs++; return new Promise((r) => { finish = r; }); });
  const all = read();
  void read();
  void read();
  assert.equal(runs, 1);
  finish();
  await new Promise((r) => setTimeout(r));
  assert.equal(runs, 2);
  finish();
  await all;
  assert.equal(runs, 2);
});

test('a read that never answers, or fails, does not hold up the next one', async () => {
  const b = world();
  let runs = 0;
  const read = oneAtATime(() => (++runs === 1 ? new Promise(() => {}) : Promise.reject(new Error('no'))), b.w.after);
  void read();
  void read();
  b.pass(HELD_MS - 1);
  await new Promise((r) => setTimeout(r));
  assert.equal(runs, 1);
  b.pass(1);
  await new Promise((r) => setTimeout(r));
  assert.equal(runs, 2);
  await read();
  assert.equal(runs, 3);
  assert.equal(b.pending(), 0);
});
