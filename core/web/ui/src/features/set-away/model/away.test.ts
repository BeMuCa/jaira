import assert from 'node:assert/strict';
import { test } from 'node:test';
import { commonOf, mandateOf, questionOf, summaryOf, untilOf } from './away.ts';
import type { AwayProject, Where } from './types.ts';

const all = (...states: Where[]): AwayProject[] => states.map((state, i) => ({ key: `p-${i}`, name: `p${i}`, state, all: false }));

test('the head says one state for all, or how many are in each', () => {
  assert.equal(summaryOf(all('away', 'away')), 'Away, all projects');
  assert.equal(summaryOf(all('here')), 'At the computer');
  assert.equal(summaryOf(all('away', 'here', 'away')), 'At the computer: 1 · Away: 2');
  assert.equal(summaryOf([]), '');
  assert.equal(commonOf(all('away', 'phone')), undefined);
});

test('a time that has passed today is tomorrow\'s', () => {
  const now = new Date(2026, 11, 31, 18, 0);
  assert.deepEqual(untilOf('18:30', now), new Date(2026, 11, 31, 18, 30));
  assert.deepEqual(untilOf('07:30', now), new Date(2027, 0, 1, 7, 30));
  assert.deepEqual(untilOf('18:00', now), new Date(2027, 0, 1, 18, 0));
  assert.equal(untilOf('', now), undefined);
});

test('the question names where they are away, in their language, and leaves out No once said for all', () => {
  assert.equal(questionOf(all('here', 'phone'), 'de'), undefined);
  assert.deepEqual(questionOf(all('away', 'phone', 'away'), 'de-AT'), { text: 'Bist du zurück? Weg in: p0, p2', yes: 'Ja, ich bin da', no: 'Nein, der Teamlead bleibt am Steuer', locked: 'Für Nein dieses Gerät entsperren.' });
  assert.match(questionOf(all('away', 'phone', 'away').reverse(), 'en')?.text ?? '', /p0, p2$/);
  assert.equal(questionOf(all('away', 'away'), 'ru')?.text, 'Ты снова здесь? Тебя нет во всех проектах');
  assert.equal(questionOf(all('away'), 'fr')?.text, 'Are you back? Away in: p0');
  const kept = all('away', 'away').map((p) => ({ ...p, kept: true }));
  assert.deepEqual(questionOf(kept, 'en-GB'), { text: 'The teamlead stays in charge. Are you back? Away in: all projects', yes: "Yes, I'm here", locked: 'Unlock this device to say No.' });
  assert.equal(questionOf(all('away').map((p) => ({ ...p, all: true })), 'en')?.text, 'Are you back? Away in: all projects');
  assert.ok(questionOf([kept[0], all('away')[0]], 'en')?.no);
});

test('the mandate says when it does not count', () => {
  const [p] = all('away');
  assert.match(mandateOf(p), /accepts nothing/);
  assert.match(mandateOf({ ...p, mandate: true }), /does not count/);
  assert.match(mandateOf({ ...p, mandate: true, by_person: true }), /merges your tickets now/);
  assert.match(mandateOf({ ...p, mandate: true, state: 'here' }), /^While you are away/);
});
