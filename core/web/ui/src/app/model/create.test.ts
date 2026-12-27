import { test } from 'node:test';
import assert from 'node:assert/strict';
import { VIEWS } from '../../shared/lib/route.ts';
import { CREATES, createLabel } from './create.ts';

test('every page creates what it shows, or nothing', () => {
  assert.deepEqual(
    VIEWS.map((v) => [v, createLabel(CREATES[v])]),
    [['board', 'Create ticket'], ['epics', 'Create epic'], ['roadmap', 'Create milestone'], ['logbook', ''], ['settings', ''], ['notes', '']],
  );
});
