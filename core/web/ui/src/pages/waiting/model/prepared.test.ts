import { test } from 'node:test';
import assert from 'node:assert/strict';
import { reasonOn, translationOf } from './prepared.ts';
import { pageWords } from '../../../shared/lang/words.ts';
import { lightText, type Card } from './waiting.ts';

const NOTE = 'note: edge: no test';
const card = { id: 'AAAAAA', title: 'Login', goal: 'one key', what: '', why: '', notes: [{ text: NOTE, cls: 'edge', choice: 'accept' }], light: { color: 'yellow', reasons: [{ kind: 'notes', n: 1 }] } } as unknown as Card;
const reasons: string[] = [];
lightText(card.light, pageWords('en'), (x) => (reasons.push(x), x));
const texts = Object.fromEntries(['Login', 'one key', NOTE, ...reasons].map((x) => [x, `de ${x}`]));

test('a translation made ahead is shown only when it holds every text of the card', () => {
  assert.ok(reasons.length > 0);
  assert.deepEqual(JSON.parse(translationOf(card, { AAAAAA: { texts, reasons: {} } })!), texts);
  for (const missing of Object.keys(texts)) {
    const { [missing]: _, ...rest } = texts;
    assert.equal(translationOf(card, { AAAAAA: { texts: rest, reasons: {} } }), undefined, missing);
  }
  assert.equal(translationOf(card, {}), undefined);
});

test('an explanation made ahead belongs to its note', () => {
  const prepared = { AAAAAA: { texts: {}, reasons: { [NOTE]: 'why' } } };
  assert.equal(reasonOn(card, NOTE, prepared), 'why');
  for (const other of ['note: edge: other', 'constructor']) assert.equal(reasonOn(card, other, prepared), undefined);
  assert.equal(reasonOn(card, NOTE, {}), undefined);
});
