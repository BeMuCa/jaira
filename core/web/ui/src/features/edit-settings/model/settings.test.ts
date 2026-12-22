import { test } from 'node:test';
import assert from 'node:assert/strict';
import { afterWrite, chatModelNote, parseDays, selection, withCurrent } from './settings.ts';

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

test('the default board selection is what is on', () => {
  const db = { lanes: [{ id: 'a', name: 'A', on: true }, { id: 'b', name: 'B', on: false }], options: [{ name: 'o', on: true }], warnings: [] };
  assert.deepEqual(selection(db), { lanes: ['a'], options: ['o'] });
});

test('the chat model note says what applies', () => {
  assert.match(chatModelNote({ chat_model: 'opus', chat_model_effective: 'opus', chat_model_source: 'x' }), /opus.*chat-model/);
  assert.match(chatModelNote({ chat_model: '', chat_model_effective: 'haiku', chat_model_source: 'from settings.json' }), /haiku from settings.json/);
  assert.match(chatModelNote({ chat_model: '', chat_model_effective: '', chat_model_source: '' }), /account default/);
});

test('afterWrite: another row keeps unsaved default-board ticks, the board row takes the server', () => {
  const mk = (on: boolean) => ({ dispatch: 'lanes', default_board: { lanes: [{ id: 'todo', name: '', on }], options: [], warnings: [] } }) as never;
  const local = mk(true), server = mk(false);
  assert.equal(afterWrite(local, server, { dispatch: 'worker' }).default_board, local.default_board);
  assert.equal(afterWrite(local, server, { default_board: { lanes: [], options: [] } }), server);
  assert.equal(afterWrite(null, server, { dispatch: 'worker' }), server);
});
