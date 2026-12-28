import { test } from 'node:test';
import assert from 'node:assert/strict';
import { VIEWS } from '../../shared/lib/route.ts';
import { CREATES, createLabel, createOf } from './create.ts';

test('every page creates what it shows, or nothing', () => {
  assert.deepEqual(
    VIEWS.map((v) => [v, createLabel(CREATES[v])]),
    [['board', 'Create ticket'], ['epics', 'Create epic'], ['roadmap', 'Create milestone'], ['logbook', ''], ['messages', ''], ['settings', ''], ['notes', '']],
  );
});

test('through --allow-host only the board creates', () => {
  assert.deepEqual(VIEWS.filter((v) => createOf(v, true)).map((v) => [v, createOf(v, true)]), [['board', 'ticket']]);
  assert.deepEqual(VIEWS.map((v) => createOf(v, false)), VIEWS.map((v) => CREATES[v]));
});
