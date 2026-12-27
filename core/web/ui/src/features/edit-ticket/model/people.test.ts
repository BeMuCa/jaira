import { test } from 'node:test';
import assert from 'node:assert/strict';
import { peopleOf } from './people.ts';

test('everybody on the board once, whatever the case, and nobody for an empty name', () => {
  assert.deepEqual(peopleOf([]), []);
  assert.deepEqual(peopleOf([{ assignee: '' }, {}, { creator: 7 }]), []);
  assert.deepEqual(
    peopleOf([{ assignee: 'grace', creator: 'Ada' }, { assignee: 'ada', creator: 'Grace' }, { creator: 'Jürgen "JJ"' }, { assignee: 'Änne' }]),
    ['Ada', 'Änne', 'grace', 'Jürgen "JJ"'],
  );
});
