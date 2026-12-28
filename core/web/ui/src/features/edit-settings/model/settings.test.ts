import { test } from 'node:test';
import assert from 'node:assert/strict';
import { boardTicks, chatModelNote, choiceLabel, parseDays, selection, settle, unsent, withCurrent, withTicks } from './settings.ts';
import type { Settings, SettingsPatch } from './types.ts';
import { createShown } from '../../../shared/lib/shown.ts';

test('days: whole numbers 0 to 9999', () => {
  assert.deepEqual(parseDays(' 28 '), { days: 28 });
  assert.deepEqual(parseDays('0'), { days: 0 });
  assert.deepEqual(parseDays('9999'), { days: 9999 });
  for (const bad of ['', '-1', '1.5', 'abc', '10000', '1e3', '٣'])
    assert.ok('error' in parseDays(bad), bad);
});

test('a value written by hand stays in the choices', () => {
  assert.deepEqual(withCurrent(['', 'opus'], 'opus'), ['', 'opus']);
  assert.deepEqual(withCurrent(['', 'opus'], ''), ['', 'opus']);
  assert.deepEqual(withCurrent(['', 'opus'], 'claude-x'), ['', 'opus', 'claude-x']);
});

test('a known choice reads as words, a hand-written one as it is', () => {
  for (const [v, text] of [['', 'None'], ['none', 'None'], ['lanes', 'One per lane'], ['worker', 'One worker'], ['sonnet', 'Sonnet'], ['haiku', 'Haiku'], ['opus', 'Opus'], ['Deutsch', 'Deutsch'], ['Русский', 'Русский'], ['claude-x', 'claude-x'], ['constructor', 'constructor']])
    assert.equal(choiceLabel(v), text, v);
});

test('the default board selection is what is on', () => {
  const db = { lanes: [{ id: 'a', name: 'A', on: true }, { id: 'b', name: 'B', on: false }], options: [{ name: 'o', on: true }], warnings: [], version: 'v1' };
  assert.deepEqual(selection(db), { lanes: ['a'], options: ['o'], version: 'v1' });
});

test('a selection with ticks over it names the version that was read', () => {
  const db = { lanes: [{ id: 'a', name: 'A', on: true }], options: [], warnings: [], version: 'v1' };
  assert.deepEqual(selection(withTicks(db, { 'lanes:a': false })), { lanes: [], options: [], version: 'v1' });
});

test('the chat model note says what applies', () => {
  assert.match(chatModelNote({ chat_model: 'opus', chat_model_effective: 'opus', chat_model_source: 'x' }), /opus.*chat-model/);
  assert.match(chatModelNote({ chat_model: '', chat_model_effective: 'haiku', chat_model_source: 'from settings.json' }), /haiku from settings.json/);
  assert.match(chatModelNote({ chat_model: '', chat_model_effective: '', chat_model_source: '' }), /account default/);
});

const settings = (p: Partial<Settings> = {}) =>
  ({
    dispatch: 'lanes',
    chat_model: '',
    default_board: { lanes: [{ id: 'todo', name: '', on: true }], options: [{ name: 'o', on: false }], warnings: [], version: 'v1' },
    ...p,
  }) as Settings;

// The page's wiring: createShown over the settings, PATCH answers given by hand.
function page() {
  const reads: ((s: Settings) => void)[] = [];
  const patches: ((s: Settings) => void)[] = [];
  let s: Settings | null = null;
  const shown = createShown<Settings>(() => new Promise((res) => reads.push(res)), (x) => (s = x.data));
  // The fake patchSettings.
  const patch = (_p: SettingsPatch) => new Promise<Settings>((res) => patches.push(res));
  const save = (p: SettingsPatch) => shown.write(() => patch(p));
  const tick = () => new Promise((r) => setTimeout(r, 0));
  const open = async (repo: string, data: Settings) => {
    void shown.load(repo);
    reads.at(-1)!(data);
    await tick();
  };
  return { shown, reads, patches, save, open, tick, state: () => s };
}

test('a PATCH answer for a repo other than the one shown is dropped', async () => {
  const p = page();
  await p.open('A', settings());
  const saving = p.save({ dispatch: 'worker' });
  await p.open('B', settings({ chat_model: 'b' }));
  p.patches[0](settings({ dispatch: 'worker', chat_model: 'a' }));
  assert.equal(await saving, null);
  assert.deepEqual([p.state()?.chat_model, p.state()?.dispatch], ['b', 'lanes']);
});

for (const [name, first, second] of [
  ['the same row', { dispatch: 'worker' }, { dispatch: 'lanes' }],
  ['two rows', { dispatch: 'worker' }, { chat_model: 'opus' }],
] as const) {
  test(`an older PATCH answer after a newer one is dropped: ${name}`, async () => {
    const p = page();
    await p.open('A', settings());
    void p.save(first);
    void p.save(second);
    const both = settings({ ...first, ...second });
    p.patches[1](both);
    await p.tick();
    p.patches[0](settings(first));
    await p.tick();
    assert.deepEqual(p.state(), both);
    p.reads.at(-1)!(both);
    await p.tick();
    assert.deepEqual(p.state(), both);
  });
}

const on = (db: Settings['default_board']) => [db.lanes.map((l) => l.on), db.options.map((o) => o.on)];

test('unsaved default-board ticks lie over every answer', async () => {
  const p = page();
  await p.open('A', settings());
  const ticks = { 'lanes:todo': false, 'options:o': true, 'lanes:gone': true };
  void p.save({ dispatch: 'worker' });
  p.patches[0](settings({ dispatch: 'worker' }));
  await p.tick();
  assert.deepEqual(on(withTicks(p.state()!.default_board, ticks)), [[false], [true]]);
  assert.deepEqual(on(p.state()!.default_board), [[true], [false]], 'the server rows are not changed');
});

test('a board save lets go of what it sent, not of what was ticked meanwhile', () => {
  const sent = { 'lanes:todo': false, 'options:o': true };
  assert.deepEqual(unsent({ ...sent }, sent), {});
  assert.deepEqual(unsent({ 'lanes:todo': true, 'options:o': true, 'lanes:new': true }, sent), { 'lanes:todo': true, 'lanes:new': true });
});

// Saved for the person, not for the repo: the repo now shown has them too.
for (const [row, patch] of Object.entries({
  logbook_days: { logbook_days: 7 },
  dispatch: { dispatch: 'worker' },
  language: { language: 'de' },
  default_board: { default_board: { lanes: [], options: [], warnings: [], version: 'v2' } },
})) {
  test(`${row} saved in a repo left behind reaches the one shown`, async () => {
    const p = page();
    await p.open('A', settings());
    const saving = p.save({});
    await p.open('B', settings({ chat_model: 'b' }));
    p.patches[0](settings(patch as Partial<Settings>));
    assert.equal(await saving, null);
    p.reads.at(-1)!(settings({ chat_model: 'b', ...(patch as Partial<Settings>) }));
    await p.tick();
    assert.deepEqual(p.state(), settings({ chat_model: 'b', ...(patch as Partial<Settings>) }));
  });
}

const server = settings({ logbook_days: 28 });
const putBack = { 'lanes:todo': true, 'options:o': false }; // what the server holds
const changed = { 'lanes:todo': false, 'options:o': true, 'lanes:gone': true };

test('a value put back to what the server holds is not unsaved', () => {
  assert.deepEqual(boardTicks(server.default_board), putBack);
  assert.deepEqual(settle('28', { ...putBack }, server, {}), { days: null, ticks: {} });
  assert.deepEqual(settle('5', { ...changed }, server, {}), { days: '5', ticks: changed });
  assert.deepEqual(settle(null, {}, server, { days: 0, board: 0 }), { days: null, ticks: {} });
});

test('while its own row is being saved, a value put back is a change', () => {
  assert.deepEqual(settle('28', { ...putBack }, server, { days: 1 }), { days: '28', ticks: {} });
  assert.deepEqual(settle('28', { ...putBack }, server, { board: 1 }), { days: null, ticks: putBack });
});
