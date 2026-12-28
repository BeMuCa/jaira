import test from 'node:test';
import assert from 'node:assert/strict';
import { choicesFor, outcome } from './ticket.ts';

test('what became of a new ticket is said, and a refused push never reads as done', () => {
  const c = { id: '01A', handle: 'ABC123' };
  assert.deepEqual(outcome(c), { text: 'ABC123 is created and sent.', reason: '', isProblem: false });
  assert.equal(outcome({ ...c, local: true }).isProblem, false);
  const refused = outcome({ ...c, unsent: 'you may only read here' });
  assert.ok(refused.isProblem);
  assert.match(refused.text, /saved on this computer.*nobody else sees it yet/);
  assert.equal(refused.reason, 'you may only read here');
  const both = outcome({ ...c, unsent: 'no', warning: 'no tag' });
  assert.match(both.text, /A step after that failed/);
  assert.equal(both.reason, 'no\nno tag');
});

test('the one who holds the ticket is always among the choices, once', () => {
  assert.deepEqual(choicesFor(['ada', 'grace'], 'ada'), ['ada', 'grace']);
  assert.deepEqual(choicesFor(['ada'], 'linus'), ['linus', 'ada']);
  assert.deepEqual(choicesFor(['ada'], ''), ['ada']);
});
