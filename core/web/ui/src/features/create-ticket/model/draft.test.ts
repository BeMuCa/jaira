import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { dirty, drafts, leave, noState, noValues, oneLine, PLACEHOLDER, save, untouched, type Api, type Draft, type Ticket, type Values } from './draft.ts';

const draft = (typed: Partial<Values> = {}): Draft => ({
  repo: 'r', board: '', lane: 'todo', id: 'ID', handle: 'H', title: 't', version: 'v1',
  typed: { ...noValues(), ...typed }, saved: noValues(),
  own: { line: { has: [], sent: [], dropped: [], asked: [], told: [] }, tag: { has: [], sent: [], dropped: [], asked: [], told: [] } },
  retired: [], basis: '', known: noValues(), unsure: {}, shown: {}, shownAt: 0,
});

// A ticket in memory; `broken` names the call that fails, after it landed when
// `lost` says the answer alone went missing.
function rig() {
  const r = { dod: [] as string[], state: [] as string[], version: 1, tags: [] as string[], fields: {} as object, names: [] as string[], typedElsewhere: false, calls: [] as string[], removed: false, broken: '', lost: false };
  const run = async (name: string, write: () => void) => {
    r.calls.push(name);
    if (r.broken === name && !r.lost) throw Object.assign(new Error('boom'), { status: 400 });
    write();
    if (r.broken === name) throw new Error('boom');
  };
  const api: Api = {
    read: async () => ({
      ...r.fields, assignee_names: r.names, version: String(r.version), tags: [...r.tags],
      dod_items: r.dod.map((text, i) => ({ text, state: r.state[i] ?? 'todo' })),
    }),
    patch: async (_, f, version) => {
      stale(version);
      await run('patch', () => (Object.assign(r.fields, f), r.version++));
    },
    // As the server has it: a rewrite collapses runs of blanks, an add does not.
    setDod: async (_, n, e, version) => {
      stale(version);
      await run('dod', () => {
        if (e.text !== undefined) r.dod[n - 1] = e.text.trim().split(/\s+/).join(' ');
        if (e.state) r.state[n - 1] = e.state;
        r.version++;
      });
    },
    addDod: (_, items) => run('dod', () => (r.dod.push(...items), r.version++)),
    tags: (_, add, remove) => run('tags', () => {
      r.tags = [...new Set([...r.tags.filter((t) => !remove.includes(t)), ...add])];
      r.version++;
    }),
    typedElsewhere: () => r.typedElsewhere,
    remove: () => run('remove', () => (r.removed = true)),
  };
  const stale = (version: string) => {
    if (version !== String(r.version)) throw Object.assign(new Error('stale'), { status: 409 });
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

test('the form is read-only while its ticket is deleted', async () => {
  const p = page();
  await p.enter('A');
  let during: boolean | undefined;
  const run = p.r.api.remove;
  p.r.api.remove = async (d) => {
    during = d.removing;
    return run(d);
  };
  await p.enter('B');
  assert.equal(during, true);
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
const held = (r: ReturnType<typeof rig>) => r.dod.filter((_, i) => r.state[i] !== 'superseded');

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

for (const broken of ['dod', 'tags'])
  test(`text taken back after a lost answer at ${broken} leaves the ticket too`, async () => {
    const r = rig();
    Object.assign(r, { broken, lost: true });
    const d = draft({ dod: 'a', tags: 'ui' });
    await assert.rejects(save(d, r.api));
    Object.assign(r, { broken: '' });
    Object.assign(d.typed, noValues());
    assert.equal(dirty(d), true);
    await save(d, r.api);
    assert.deepEqual(held(r), []);
    assert.deepEqual(r.tags, []);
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

// Somebody else's write, as the CLI makes it.
const cli = (r: ReturnType<typeof rig>, fields: Partial<Values>) => {
  Object.assign(r.fields, fields);
  r.version++;
};
const on = (r: ReturnType<typeof rig>, k: keyof Values) => (r.fields as Values)[k] ?? '';

// Every way the form can have got to a field it has something new for.
const histories: [string, (r: ReturnType<typeof rig>, d: Draft, k: 'goal' | 'context' | 'assignee') => Promise<void>][] = [
  ['never saved', async () => {}],
  ['saved, then the tags refused', async (r, d, k) => {
    Object.assign(d.typed, { [k]: 'mine', tags: 'ui' });
    r.broken = 'tags';
    await assert.rejects(save(d, r.api));
  }],
  ['refused', async (r, d, k) => {
    d.typed[k] = 'mine';
    r.broken = 'patch';
    await assert.rejects(save(d, r.api));
  }],
  ['answer lost', async (r, d, k) => {
    d.typed[k] = 'mine';
    Object.assign(r, { broken: 'patch', lost: true });
    await assert.rejects(save(d, r.api));
  }],
];

for (const k of ['goal', 'context', 'assignee'] as const)
  for (const [history, first] of histories)
    for (const [what, next] of [['emptied', ''], ['reworded', 'other'], ['kept', 'mine']]) {
      const name = `${k} ${history}, then ${what}`;
      const start = async () => {
        const r = rig();
        const d = draft();
        await first(r, d, k);
        Object.assign(r, { broken: '', lost: false });
        d.typed[k] = next;
        return { r, d };
      };

      test(`${name}: nobody else wrote, so it is written`, async () => {
        const { r, d } = await start();
        await save(d, r.api);
        assert.equal(on(r, k), next);
        assert.equal(dirty(d), false);
      });

      // No change in the form, so it writes nothing over theirs.
      const written = history.startsWith('saved') ? what === 'kept' : history === 'never saved' && what === 'emptied';
      test(`${name}: a CLI write is never replaced unseen`, async () => {
        const { r, d } = await start();
        cli(r, { [k]: 'theirs' });
        if (written) {
          await save(d, r.api);
          assert.equal(on(r, k), 'theirs');
          return;
        }
        const shown = new RegExp(`Not saved: ${k} \\(changed elsewhere, now "theirs"`);
        await assert.rejects(save(d, r.api, true), shown);
        assert.deepEqual([on(r, k), d.typed[k], dirty(d)], ['theirs', next, true]);
        // Leaving is not the second save.
        await assert.rejects(leave(d, r.api), shown);
        assert.equal(on(r, k), 'theirs');
        await save(d, r.api, true);
        assert.deepEqual([on(r, k), dirty(d)], [next, false]);
      });

      if (!written)
        test(`${name}: a second CLI write is asked about again`, async () => {
          const { r, d } = await start();
          cli(r, { [k]: 'theirs' });
          await assert.rejects(save(d, r.api, true));
          cli(r, { [k]: 'newer' });
          await assert.rejects(save(d, r.api, true), /now "newer"/);
          assert.equal(on(r, k), 'newer');
          await save(d, r.api, true);
          assert.equal(on(r, k), next);
        });
    }

test('the CLI writing what was typed is no conflict', async () => {
  const r = rig();
  cli(r, { goal: 'same' });
  const d = draft({ goal: 'same' });
  await save(d, r.api);
  assert.deepEqual([r.calls, dirty(d)], [[], false]);
});

test('a 409 for a change to something else is read again and written', async () => {
  const r = rig();
  const read = r.api.read;
  let once = true;
  r.api.read = async (d) => {
    const t = await read(d);
    if (once) r.version++; // a note lands between the read and the write
    once = false;
    return t;
  };
  const d = draft({ goal: 'g' });
  await save(d, r.api);
  assert.deepEqual([on(r, 'goal'), dirty(d)], ['g', false]);
});

test('a conflict shown beside a part that failed is asked about again', async () => {
  const r = rig();
  cli(r, { goal: 'theirs' });
  r.broken = 'tags';
  const d = draft({ goal: 'mine', tags: 'ui' });
  await assert.rejects(save(d, r.api, true), /the tags/);
  r.broken = '';
  await assert.rejects(save(d, r.api, true), /now "theirs"/);
  assert.equal(on(r, 'goal'), 'theirs');
});

test('the Save button is the second save', async () => {
  const r = rig();
  const s = noState();
  const d = drafts(s, r.api, async () => ({ id: 'ID', handle: 'H', title: 't', version: '1' }));
  d.openBox('r', '', 'todo');
  s.box!.title = 't';
  await d.submit();
  cli(r, { goal: 'theirs' });
  s.draft!.typed.goal = 'mine';
  await d.saveDraft();
  assert.match(s.error, /now "theirs"/);
  s.draft!.shownAt -= 1000;
  await d.saveDraft();
  assert.deepEqual([on(r, 'goal'), s.draft], ['mine', null]);
});

for (const state of ['doing', 'done', 'superseded'])
  for (const [what, then] of [['reworded', 'b'], ['removed', '']]) {
    test(`a line ${state} from the CLI and then ${what} keeps its text and state`, async () => {
      const r = rig();
      r.broken = 'tags';
      const d = draft({ dod: 'a', tags: 'ui' });
      await assert.rejects(save(d, r.api));
      r.broken = '';
      r.state[0] = state;
      d.typed.dod = then;
      if (state === 'superseded') await save(d, r.api);
      else {
        // It stays, so the form says so and shows it again.
        await assert.rejects(save(d, r.api), /Not saved: the definition of done \(.*"a"/);
        assert.deepEqual(d.typed.dod.split('\n'), then ? [then, 'a'] : ['a']);
        await save(d, r.api);
      }
      assert.equal(r.dod[0], 'a');
      assert.equal(r.state[0], state);
      assert.deepEqual(r.dod.slice(1), then ? [then] : []);
      assert.deepEqual(r.tags, ['ui']);
      assert.equal(dirty(d), false);
    });
  }


const FIELD = ['goal', 'context', 'assignee'] as const;

// The page's own way: one ticket, its form open, then a CLI write to k.
async function clash(k: (typeof FIELD)[number], typed = 'mine') {
  const p = page();
  await p.enter('A');
  cli(p.r, { [k]: 'theirs' });
  p.s.draft!.typed[k] = typed;
  return p;
}

for (const k of FIELD) {
  test(`${k}: a double click is not the second press`, async () => {
    const p = await clash(k);
    // Both clicks before the first answer.
    await Promise.all([p.saveDraft(), p.saveDraft()]);
    // The second click after it.
    await p.saveDraft();
    assert.equal(on(p.r, k), 'theirs');
    p.s.draft!.shownAt -= 1000;
    await p.saveDraft();
    assert.deepEqual([on(p.r, k), p.s.draft], ['mine', null]);
  });

  test(`${k}: a press while another save runs does not confirm what that one finds`, async () => {
    const p = await clash(k);
    const d = p.s.draft!;
    const leaving = p.settle(d);
    await Promise.all([leaving, p.saveDraft()]);
    assert.equal(on(p.r, k), 'theirs');
  });
}

test('an assignee the server answers by name is not taken for a change', async () => {
  const r = rig();
  const patch = r.api.patch;
  r.api.patch = async (d, fields, version) => {
    await patch(d, fields, version);
    if (fields.assignee === 'ada@x') (Object.assign(r.fields, { assignee: 'Ada' }), (r.names = ['Ada', 'ada@x']));
  };
  const d = draft({ assignee: 'ada@x' });
  await save(d, r.api);
  d.typed.assignee = 'bob';
  await save(d, r.api);
  assert.equal(on(r, 'assignee'), 'bob');
});

test('an alias whose answer was lost is not changed elsewhere', async () => {
  const r = rig();
  const patch = r.api.patch;
  r.api.patch = async (d, fields, version) => {
    await patch(d, fields, version);
    Object.assign(r.fields, { assignee: 'Ada' });
    r.names = ['Ada', 'ada@x'];
    throw new Error('lost');
  };
  const d = draft({ assignee: 'ada@x' });
  await assert.rejects(save(d, r.api));
  r.api.patch = patch;
  d.typed.assignee = 'bob';
  await save(d, r.api);
  assert.equal(on(r, 'assignee'), 'bob');
});

test('what the board template preset is not changed elsewhere', async () => {
  const r = rig();
  cli(r, { goal: 'preset goal', assignee: 'Ada' });
  const s = noState();
  const q = drafts(s, r.api, async () => ({ id: 'ID', handle: 'H', title: 't', version: '2', goal: 'preset goal', assignee: 'Ada' }));
  q.openBox('r', '', 'todo');
  s.box!.title = 't';
  await q.submit();
  Object.assign(s.draft!.typed, { goal: 'mine', assignee: 'bob' });
  await q.saveDraft();
  assert.deepEqual([s.error, on(r, 'goal'), on(r, 'assignee')], ['', 'mine', 'bob']);
});

// One press, and the next one long enough after what it showed.
const again = (d: Draft, r: ReturnType<typeof rig>) => save(d, r.api, true);

for (const [how, take] of [
  ['retired', (r: ReturnType<typeof rig>) => (r.state[1] = 'superseded')],
  ['deleted by hand', (r: ReturnType<typeof rig>) => r.dod.splice(1, 1)],
] as const)
  test(`a line ${how} by the CLI and a tag removed there do not come back with the next save`, async () => {
    const r = rig();
    const d = draft({ dod: 'a\nb', tags: 'ui api' });
    await again(d, r);
    take(r);
    r.tags = ['ui'];
    r.version++;
    Object.assign(d.typed, { dod: 'a\nb\nc', tags: 'ui api db' });
    await assert.rejects(again(d, r), /"b" removed elsewhere.*"api" removed elsewhere/);
    assert.deepEqual([held(r), r.tags], [['a', 'c'], ['ui', 'db']]);
    assert.deepEqual([d.typed.dod, d.typed.tags, dirty(d)], ['a\nb\nc', 'ui api db', true]);
    // Leaving is not the second press.
    await assert.rejects(leave(d, r.api), /removed elsewhere/);
    assert.deepEqual([held(r), r.tags], [['a', 'c'], ['ui', 'db']]);
    await again(d, r);
    assert.deepEqual([held(r).sort(), r.tags, dirty(d)], [['a', 'b', 'c'], ['ui', 'db', 'api'], false]);
  });

test('a line ticked between the read and the reword is not reworded', async () => {
  const r = rig();
  const d = draft({ dod: 'a' });
  await again(d, r);
  const read = r.api.read;
  let once = true;
  r.api.read = async (x) => {
    const t = await read(x);
    if (once) (r.state[0] = 'done'), r.version++; // the CLI, before the write
    once = false;
    return t;
  };
  d.typed.dod = 'z';
  await assert.rejects(again(d, r), /"a" ticked or started/);
  assert.deepEqual([r.dod, r.state[0]], [['a', 'z'], 'done']);
});

test('a ticket with text typed into its own fields is not deleted', async () => {
  const r = rig();
  r.typedElsewhere = true;
  assert.equal(await leave(draft(), r.api), false);
  assert.equal(r.removed, false);
});

test('a value the server stores differently from what was sent does not trap the form', async () => {
  for (const lost of [false, true]) {
    const r = rig();
    const patch = r.api.patch;
    let drop = lost;
    r.api.patch = async (d, fields, version) => {
      await patch(d, fields.context ? { ...fields, context: fields.context.replace('\t', '') } : fields, version);
      if (drop) throw ((drop = false), new Error('lost'));
      return { ...r.fields };
    };
    const d = draft({ context: 'a\tb' });
    if (lost) {
      await assert.rejects(save(d, r.api, true), /lost/);
      // Nobody can tell that text from somebody else's: asked once, not for ever.
      await assert.rejects(save(d, r.api, true), /now "ab"/);
    }
    await save(d, r.api, true);
    assert.deepEqual([on(r, 'context'), dirty(d)], ['ab', false]);
    assert.equal(await leave(d, r.api), false);
  }
});

// request() rejects a 2xx answer that broke off with that 2xx: the write may
// have landed, so it is not one the server refused.
const brokenOff = () => Object.assign(new Error('broke off'), { status: 200 });

test('a broken-off answer: a field write that landed is not sent or asked about again', async () => {
  const r = rig();
  const patch = r.api.patch;
  r.api.patch = async (d, fields, version) => {
    await patch(d, fields, version);
    throw brokenOff();
  };
  const d = draft({ goal: 'g' });
  await assert.rejects(save(d, r.api, true), /Not saved: goal \(broke off\)/);
  await save(d, r.api, true);
  assert.deepEqual([r.calls, on(r, 'goal'), dirty(d)], [['patch'], 'g', false]);
});

test('a broken-off answer: a create keeps the title and says so, and opens no form', async () => {
  const s = noState();
  const q = drafts(s, rig().api, async () => Promise.reject(brokenOff()));
  q.openBox('r', '', 'todo');
  s.box!.title = 'A';
  assert.equal(await q.submit(), null);
  assert.deepEqual([s.box?.title, s.box?.error, s.box?.busy, s.draft], ['A', 'broke off', false, null]);
});

test('a broken-off answer: the delete of an untouched ticket offers Undo only when it is gone', async () => {
  for (const landed of [true, false]) {
    const r = rig();
    r.api.remove = async () => Promise.reject(brokenOff());
    if (landed) r.api.read = async () => Promise.reject(Object.assign(new Error('no such ticket'), { status: 404 }));
    assert.equal(await leave(draft(), r.api), landed);
  }
});

const GONE = 'Not saved: the ticket was deleted elsewhere. Copy your text if you need it, then press Discard.';
const fault = (status?: number) => Object.assign(new Error('boom'), { status });
const writes = ['patch', 'setDod', 'addDod', 'tags', 'remove'] as const;

// The named calls fail with this status (none: no connection) until the answer.
function breakCalls(r: ReturnType<typeof rig>, names: readonly (keyof Api)[], status?: number) {
  const api = r.api as unknown as Record<string, (...a: unknown[]) => unknown>;
  const real = names.map((n) => [n, api[n]] as const);
  for (const n of names)
    api[n] = async () => {
      r.calls.push(`${n} fails`);
      throw fault(status);
    };
  return () => real.forEach(([n, f]) => (api[n] = f));
}
const deleteTicket = (r: ReturnType<typeof rig>) => breakCalls(r, ['read', ...writes], 404);

// A draft whose goal is in an unsettled conflict.
async function conflicted() {
  const p = page();
  await p.enter('A');
  p.r.fields = { goal: 'theirs' };
  p.s.draft!.typed.goal = 'mine';
  await p.saveDraft();
  assert.match(p.s.error, /changed elsewhere/);
  p.s.draft!.shownAt = 0; // the conflict has been read
  return p;
}

test('a deleted ticket: the form says so, keeps the text, and Discard frees the next one', async () => {
  for (const cleared of [false, true]) {
    const p = await conflicted();
    const d = p.s.draft!;
    deleteTicket(p.r);
    if (cleared) d.typed.goal = '';
    await p.saveDraft();
    assert.deepEqual([d.gone, p.s.error, p.s.draft, d.typed.goal], ['deleted', GONE, d, cleared ? '' : 'mine']);

    assert.equal(await p.enter('B'), null);
    assert.equal(p.s.box?.error, `The ticket before this one is not saved yet. ${GONE}`);
    assert.deepEqual(p.posted, ['A']);

    const calls = p.r.calls.length;
    await p.discard();
    assert.deepEqual([p.s.draft, p.s.error, p.s.removed], [null, '', []]);
    await p.settle(d); // the panel closing
    assert.equal(p.r.calls.length, calls, 'a request to the deleted ticket');
    assert.equal((await p.enter('B'))?.title, 'B');
    assert.equal(p.r.calls.length, calls);
  }
});

test('a write answered 404 before a read that answers 404 is a deleted ticket', async () => {
  const p = page();
  await p.enter('A');
  p.s.draft!.typed.goal = 'mine';
  p.r.api.patch = async () => {
    deleteTicket(p.r);
    throw fault(404);
  };
  await p.saveDraft();
  assert.deepEqual([p.s.draft?.gone, p.s.error], ['deleted', GONE]);
});

// A write's 404 beside a read that answers is a ticket still on the board.
for (const [call, names] of [['read', ['read']], ['write', writes]] as const)
  for (const status of [undefined, 409, 500, ...(call === 'write' ? [404] : [])])
    test(`a ${call} failing with ${status ?? 'no connection'}: no Discard, the text stays, a retry saves it`, async () => {
      const p = page();
      await p.enter('A');
      Object.assign(p.s.draft!.typed, all);
      const mend = breakCalls(p.r, names, status);
      await p.saveDraft();
      const d = p.s.draft!;
      assert.equal(d.gone, undefined);
      assert.match(p.s.error, /^Not saved: .* \(boom\)$/);
      await p.discard();
      assert.deepEqual([p.s.draft, d.typed], [d, all]);
      mend();
      await p.saveDraft();
      assert.deepEqual([p.s.draft, p.s.error, p.r.fields], [null, '', { goal: 'g', context: 'c', assignee: 'ada' }]);
    });

test('a later read takes the deleted state back: another failure, or a restored ticket', async () => {
  const p = page();
  await p.enter('A');
  const d = p.s.draft!;
  d.typed.goal = 'mine';
  let mend = deleteTicket(p.r);
  await p.saveDraft();
  assert.equal(d.gone, 'deleted');
  mend();
  mend = breakCalls(p.r, ['read'], 500);
  await p.saveDraft();
  assert.equal(d.gone, undefined);
  await p.discard();
  assert.equal(p.s.draft, d);
  mend();
  await p.saveDraft();
  assert.deepEqual([p.s.draft, p.r.fields], [null, { goal: 'mine' }]);
});

test('Discard pressed while a save is out waits for its answer', async () => {
  for (const found of [false, true]) {
    const p = await conflicted();
    const d = p.s.draft!;
    const mend = deleteTicket(p.r);
    await p.saveDraft(); // Discard is on screen
    mend();
    const read = p.r.api.read;
    let answer = () => {};
    const held = new Promise<void>((done) => (answer = done));
    p.r.api.read = async (x) => {
      await held;
      if (!found) throw fault(404);
      return read(x);
    };
    p.r.fields = { goal: 'newer' }; // found again, it is a conflict: the draft stays
    const saving = p.saveDraft();
    const discarding = p.discard();
    answer();
    await Promise.all([saving, discarding]);
    assert.equal(p.s.draft, found ? d : null);
  }
});

test('Discard pressed on A does not drop B', async () => {
  const p = page();
  await p.enter('A');
  const a = p.s.draft!;
  a.typed.goal = 'mine';
  deleteTicket(p.r);
  await p.saveDraft();
  const pressed = p.discard();
  p.s.draft = { ...draft(), id: 'B', gone: 'deleted' };
  await pressed;
  assert.equal(p.s.draft?.id, 'B');
});

const OFF = 'Not saved: the ticket is off the board (filed away, archived or rejected). Copy your text if you need it, then press Discard.';

type Off = Pick<Ticket, 'filed_away' | 'rejected'>;
const filed: Off = { filed_away: '/r/.jaira/archive/x.md', rejected: { kind: '' } };
const offs: [string, Off][] = [
  ['filed away', filed],
  ['rejected, the file still in tickets/ or only on its ref', { filed_away: '', rejected: { kind: 'wontfix' } }],
  ['rejected and filed away', { ...filed, rejected: { kind: 'wontfix' } }],
];

// Off the board: it still reads. Every write is made to fail, so none may be tried.
function takeOff(r: ReturnType<typeof rig>, answer: Off = filed) {
  const read = r.api.read;
  const mend = breakCalls(r, writes, 404);
  r.api.read = async (d) => ({ ...(await read(d)), ...answer });
  return () => (mend(), (r.api.read = read));
}

for (const [how, answer] of offs)
  test(`a ticket ${how}: the form says so without writing, Discard drops it, a restored one saves`, async () => {
    for (const restored of [false, true]) {
      const p = await conflicted();
      const d = p.s.draft!;
      const mend = takeOff(p.r, answer);
      const calls = p.r.calls.length;
      await p.saveDraft();
      assert.deepEqual([d.gone, p.s.error, p.s.draft, d.typed.goal, p.r.calls.length], ['off', OFF, d, 'mine', calls]);
      assert.equal(await p.enter('B'), null);
      assert.equal(p.s.box?.error, `The ticket before this one is not saved yet. ${OFF}`);
      if (restored) {
        mend();
        d.shownAt = 0;
        await p.saveDraft();
        assert.deepEqual([d.gone, p.s.draft, p.r.fields], [undefined, null, { goal: 'mine' }]);
        continue;
      }
      await p.discard();
      await p.settle(d);
      assert.deepEqual([p.s.draft, p.s.error, p.s.removed, p.r.calls.length], [null, '', [], calls]);
      assert.equal((await p.enter('B'))?.title, 'B');
    }
  });

test('a ticket on the board is not off it for an empty or missing rejection', async () => {
  for (const answer of [{ filed_away: '', rejected: { kind: '' } }, { rejected: null }, {}] satisfies Off[]) {
    const p = page();
    await p.enter('A');
    const read = p.r.api.read;
    p.r.api.read = async (d) => ({ ...(await read(d)), ...answer });
    p.s.draft!.typed.goal = 'mine';
    await p.saveDraft();
    assert.deepEqual([p.s.draft, p.s.error, p.r.fields], [null, '', { goal: 'mine' }]);
  }
});

test('a ticket filed away between the read and the write is off the board', async () => {
  const p = page();
  await p.enter('A');
  p.s.draft!.typed.goal = 'mine';
  p.r.api.patch = async () => {
    takeOff(p.r);
    throw fault(404);
  };
  await p.saveDraft();
  assert.deepEqual([p.s.draft?.gone, p.s.error], ['off', OFF]);
});
