import { test } from 'node:test';
import assert from 'node:assert/strict';
import { body, missing } from './ticket.ts';

const full = { title: 't', goal: 'g', context: 'c', dod: 'd', assignee: 'a', tags: [] };

test('a blank field is missing, whatever makes it blank', () => {
  assert.deepEqual(missing(full), []);
  const names = { title: 'title', goal: 'goal', context: 'context', dod: "a 'Done when' line", assignee: 'assignee' };
  for (const [field, name] of Object.entries(names))
    for (const blank of ['', '  ', '\n\n', ' \t\r\n '])
      assert.deepEqual(missing({ ...full, [field]: blank }), [name], `${field} = ${JSON.stringify(blank)}`);
});

test('blank done-when lines are dropped, everything else goes as typed', () => {
  const f = { ...full, context: 'Grüße "q"\n\nlast', dod: '\none\n  \ntwo "2"\n' };
  assert.deepEqual(body(f, 'default'), { ...f, dod: ['one', 'two "2"'], board: 'default' });
});
