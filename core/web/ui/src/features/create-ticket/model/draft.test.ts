import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirty, drafts, leave, noState, noValues, oneLine, PLACEHOLDER, save, untouched, type Api, type Draft, type Values } from './draft.ts';

const draft = (typed: Partial<Values> = {}): Draft => ({
  repo: 'r', board: '', lane: 'todo', id: 'ID', handle: 'H', title: 't', version: 'v1',
  typed: { ...noValues(), ...typed }, saved: noValues(), sent: [], sentTags: [],
});

// A ticket in memory; `broken` names the call that fails, after it landed when
// `lost` says the answer alone went missing.
function rig() {
  const r = { dod: [] as string[], dropped: new Set<number>(), tags: [] as string[], fields: {} as object, calls: [] as string[], removed: false, broken: '', lost: false };
  const run = async (name: string, write: () => void) => {
    r.calls.push(name);
    if (r.broken === name && !r.lost) throw new Error('boom');
    write();
    if (r.broken === name) throw new Error('boom');
  };
  const api: Api = {
    dod: async () => r.dod.map((text, i) => ({ text, state: r.dropped.has(i) ? 'superseded' : 'todo' })),
    patch: (_, f) => run('patch', () => Object.assign(r.fields, f)),
    // As the server has it: a rewrite collapses runs of blanks, an add does not.
    setDod: (_, n, e) => run('dod', () => {
      if (e.text !== undefined) r.dod[n - 1] = e.text.trim().split(/\s+/).join(' ');
      if (e.state === 'superseded') r.dropped.add(n - 1);
      if (e.state === 'todo') r.dropped.delete(n - 1);
    }),
    addDod: (_, items) => run('dod', () => r.dod.push(...items)),
    tags: (_, add, remove) => run('tags', () => {
      r.tags = [...new Set([...r.tags.filter((t) => !remove.includes(t)), ...add])];
    }),
    remove: () => run('remove', () => (r.removed = true)),
  };
  return Object.assign(r, { api });
}

const all = { goal: 'g', context: 'c', dod: 'one\n\n two ', assignee: 'ada', tags: 'ui, api' };

for (const broken of ['patch', 'dod', 'tags'])
  for (const lost of [false, true])
    test(`a save failing at ${broken}${lost ? ' with the answer lost' : ''} keeps the text and a retry adds nothing twice`, async () => {
      const r = rig();
      Object.assign(r, { broken, lost });
      const d = draft(all);
      await assert.rejects(save(d, r.api), /^Error: Not saved: .* \(boom\)$/);
      assert.deepEqual(d.typed, all);
      assert.equal(dirty(d), true);
      r.broken = '';
      await save(d, r.api);
      assert.deepEqual(r.dod, ['one', 'two']);
      assert.deepEqual(r.fields, { goal: 'g', context: 'c', assignee: 'ada' });
      assert.deepEqual([...new Set(r.tags)], ['ui', 'api']);
      assert.equal(dirty(d), false);
    });

test('the first typed item takes the place of the template line', async () => {
  const r = rig();
  r.dod.push('<A checkable statement, readable by someone who was not here>');
  await save(draft({ dod: 'one\ntwo' }), r.api);
  assert.deepEqual(r.dod, ['one', 'two']);
});

test('leaving: nothing typed removes, typed text is saved, saved text stays, a refused delete keeps', async () => {
  const empty = rig();
  assert.equal(await leave(draft({ goal: '   ', dod: '\n' }), empty.api), true);
  assert.deepEqual(empty.calls, ['remove']);

  const typed = rig();
  const d = draft({ context: 'why' });
  assert.equal(await leave(d, typed.api), false);
  assert.equal(await leave(d, typed.api), false);
  assert.deepEqual(typed.calls, ['patch']);
  assert.equal(untouched(d), false);

  const changed = rig();
  changed.broken = 'remove';
  assert.equal(await leave(draft(), changed.api), false);
  assert.equal(changed.removed, false);

  const failing = rig();
  failing.broken = 'patch';
  await assert.rejects(leave(draft({ goal: 'g' }), failing.api));
  assert.equal(failing.removed, false);
});

test('a pasted multi-line title is one line', () => assert.equal(oneLine('a \r\n\r\n b\nc'), 'a b c'));

test('the template line the form replaces is the one core writes', () => {
  const go = readFileSync(new URL('../../../../../../ticket/body.go', import.meta.url), 'utf8');
  const line = /b\.WriteString\("- \[ \] (<[^"\\]*>)\\n"\)/.exec(go)?.[1];
  assert.ok(line, 'body.go writes no placeholder line any more');
  assert.match(line, PLACEHOLDER);
});

test('a line reworded after a partly failed save replaces the old one, lost answer or not', async () => {
  for (const [broken, lost] of [['tags', false], ['dod', true]] as const) {
    const r = rig();
    Object.assign(r, { broken, lost });
    r.dod.push('from the command line');
    const d = draft({ dod: 'one\ntwo', tags: 'ui' });
    await assert.rejects(save(d, r.api));
    r.broken = '';
    d.typed.dod = 'one\ntwo, reworded\nthree';
    await save(d, r.api);
    assert.deepEqual(r.dod, ['from the command line', 'one', 'two, reworded', 'three'], broken);
  }
});

// The sequence behind the title box and the Undo notice.
function page() {
  const s = noState();
  const r = rig();
  let n = 0;
  let down = false;
  const posted: string[] = [];
  const q = drafts(s, r.api, async (_repo, _board, _lane, title) => {
    if (down) throw new Error('disk full');
    posted.push(title);
    return { id: `id${++n}`, handle: `h${n}`, title, version: 'v' };
  });
  const enter = (title: string) => {
    s.box = { repo: 'r', board: '', lane: 'todo', title, error: '', busy: false };
    return q.submit();
  };
  return Object.assign(q, { s, r, enter, posted, fail: (v: boolean) => (down = v) });
}
const titles = (ds: Draft[]) => ds.map((d) => d.title);

test('a new ticket over an open empty one keeps the notice for the one removed', async () => {
  const p = page();
  await p.enter('A');
  await p.enter('B');
  assert.deepEqual([titles(p.s.removed), p.s.draft?.title], [['A'], 'B']);
});

test('Undo beside an open empty draft brings the one back and offers the other', async () => {
  const p = page();
  await p.enter('A');
  await p.enter('B');
  assert.equal((await p.undo())?.title, 'A');
  assert.deepEqual(titles(p.s.removed), ['B']);
});

test('Undo beside a draft whose text cannot be saved creates nothing and keeps both', async () => {
  const p = page();
  await p.enter('A');
  await p.enter('B');
  p.s.draft!.typed.goal = 'typed';
  p.r.broken = 'patch';
  assert.equal(await p.undo(), null);
  assert.deepEqual([titles(p.s.removed), p.s.draft?.title, p.s.draft?.typed.goal, p.posted], [['A'], 'B', 'typed', ['A', 'B']]);
  assert.match(p.s.error, /not saved yet.*boom/);
});

test('a failed Undo stays on offer and says why; two presses create one ticket', async () => {
  const p = page();
  const a = (await p.enter('A'))!;
  await p.settle(a);
  p.fail(true);
  assert.equal(await p.undo(), null);
  assert.deepEqual([titles(p.s.removed), p.s.error], [['A'], 'disk full']);
  p.fail(false);
  await Promise.all([p.undo(), p.undo()]);
  assert.deepEqual(p.posted, ['A', 'A']);
});

test('leaving the draft that was replaced does not touch the new one', async () => {
  const p = page();
  const a = (await p.enter('A'))!;
  await p.enter('B');
  await p.settle(a);
  assert.equal(p.s.draft?.title, 'B');
});

test('Save pressed on A while B is being created does not touch B', async () => {
  const p = page();
  await p.enter('A');
  p.s.draft!.typed.goal = 'typed';
  const b = p.enter('B');
  await p.saveDraft();
  await b;
  assert.equal(p.s.draft?.title, 'B');
});

test('the form is read-only while its ticket is deleted, and gone after a refused delete', async () => {
  for (const refused of [false, true]) {
    const p = page();
    await p.enter('A');
    let during: boolean | undefined;
    const run = p.r.api.remove;
    p.r.api.remove = async (d) => {
      during = d.removing;
      if (refused) throw new Error('409');
      return run(d);
    };
    p.fail(true); // the next ticket is not created
    assert.equal(await p.enter('B'), null);
    assert.equal(during, true);
    assert.equal(p.s.draft, null);
  }
});

test('no form takes text while the request for the next ticket is out', async () => {
  for (const refused of [false, true]) {
    const s = noState();
    const r = rig();
    if (refused) r.broken = 'remove';
    const seen: (Draft | null)[] = [];
    let n = 0;
    const q = drafts(s, r.api, async (_repo, _board, _lane, title) => {
      seen.push(s.draft);
      return { id: `id${++n}`, handle: `h${n}`, title, version: 'v' };
    });
    for (const title of ['A', 'B']) {
      s.box = { repo: 'r', board: '', lane: 'todo', title, error: '', busy: false };
      await q.submit();
    }
    assert.deepEqual(seen, [null, null]);
  }
});

// What the ticket holds once the form says it is saved.
const held = (r: ReturnType<typeof rig>) => r.dod.filter((_, i) => !r.dropped.has(i));

const edits: [string, Partial<Values>, Partial<Values>, string[], string[]][] = [
  ['a removed line', { dod: 'a\nb' }, { dod: 'a' }, ['a'], []],
  ['every line removed', { dod: 'a\nb' }, { dod: '' }, [], []],
  ['one of two equal lines removed', { dod: 'a\na' }, { dod: 'a' }, ['a'], []],
  ['a line repeated', { dod: 'a' }, { dod: 'a\na' }, ['a', 'a'], []],
  ['a blank run changed', { dod: 'x  y' }, { dod: 'x y\nz' }, ['x y', 'z'], []],
  ['a line reworded and one removed', { dod: 'a\nb\nc' }, { dod: 'a\nB' }, ['a', 'B'], []],
  ['a removed tag', { tags: 'ui, api' }, { tags: 'api' }, [], ['api']],
  ['every tag removed', { tags: 'ui api' }, { tags: '' }, [], []],
];

for (const [name, first, then, dod, tags] of edits)
  test(`after a save the ticket holds ${name} as typed`, async () => {
    const r = rig();
    const d = draft(first);
    await save(d, r.api);
    Object.assign(d.typed, then);
    await save(d, r.api);
    await save(d, r.api);
    assert.deepEqual(held(r), dod);
    assert.deepEqual(r.tags, tags);
    assert.equal(dirty(d), false);
  });

test('a removed line typed again is live again, not added twice', async () => {
  const r = rig();
  const d = draft({ dod: 'a\nb' });
  await save(d, r.api);
  d.typed.dod = 'a';
  await save(d, r.api);
  d.typed.dod = 'a\nb';
  await save(d, r.api);
  assert.deepEqual(r.dod, ['a', 'b']);
  assert.deepEqual(held(r), ['a', 'b']);
});

test('a line somebody else added is never retired', async () => {
  const r = rig();
  const d = draft({ dod: 'a' });
  await save(d, r.api);
  r.dod.push('theirs');
  d.typed.dod = '';
  await save(d, r.api);
  assert.deepEqual(held(r), ['theirs']);
});

for (const broken of ['patch', 'dod', 'tags'])
  test(`text taken back after a lost answer at ${broken} leaves the ticket too`, async () => {
    const r = rig();
    Object.assign(r, { broken, lost: true });
    const d = draft({ goal: 'g', dod: 'a', tags: 'ui' });
    await assert.rejects(save(d, r.api));
    Object.assign(r, { broken: '' });
    Object.assign(d.typed, noValues());
    assert.equal(dirty(d), true);
    await save(d, r.api);
    assert.deepEqual(held(r), []);
    assert.deepEqual(r.tags, []);
    assert.equal((r.fields as Values).goal || '', '');
    assert.equal(dirty(d), false);
  });

test('a box whose create is out is left alone', async () => {
  const s = noState();
  let answer!: () => void;
  const posted: string[] = [];
  const d = drafts(s, rig().api, (_, __, ___, title) => new Promise((ok) => {
    posted.push(title);
    answer = () => ok({ id: 'ID', handle: 'H', title, version: 'v' });
  }));
  d.openBox('r', '', 'todo');
  s.box!.title = 'A';
  const first = d.submit();
  await new Promise((ok) => setImmediate(ok));
  d.openBox('r', '', 'ideas');
  const second = d.submit();
  await new Promise((ok) => setImmediate(ok));
  answer();
  await Promise.all([first, second]);
  assert.deepEqual(posted, ['A']);
  assert.equal(s.box, null);
});
