import { test } from 'node:test';
import assert from 'node:assert/strict';
import { inReach, askPayload, keyOf, readerOf, settled, stepText, unsent, type Answer, type Asked } from './ask.ts';
import { pageWords } from '../../../shared/lang/words.ts';
const EN = pageWords('en');
import { sign, type Open } from '../../../entities/phone/model/passkey.ts';

const pressed: Asked = { id: 'a', kind: 'explain', at: 100, isSent: true, state: 'asking', answer: '' };
const got = (over: Partial<Answer>): Answer[] => [{ id: 'a', state: 'waiting', ok: false, answer: '', ...over }];

// Every way it can end, and that it always does: the button works again.
const ENDS: [string, Answer[] | string, number, Asked['state'], RegExp][] = [
  ['answered', got({ state: 'done', ok: true, answer: 'why' }), 102, 'done', /^why$/],
  ['answered after the page slept', got({ state: 'done', ok: true, answer: 'why' }), 900, 'done', /^why$/],
  ['the cockpit says why not', got({ state: 'done', answer: 'No language is set.' }), 102, 'failed', /No language/],
  ['just sent', got({}), 119, 'asking', /^$/],
  ['no cockpit takes it', got({}), 120, 'failed', /No cockpit took it.* in shop,/],
  ['being answered', got({ state: 'taken' }), 219, 'asking', /^$/],
  ['no answer comes', got({ state: 'taken' }), 220, 'failed', /gave no answer/],
  ['gone from the file', [], 102, 'failed', /not on file/],
  ['another press answered', got({ id: 'b', state: 'done', ok: true }), 102, 'failed', /not on file/],
];
for (const [name, answers, now, state, answer] of ENDS) {
  test(`a press: ${name}`, () => {
    const a = settled(pressed, answers, now, 'shop');
    assert.equal(a.state, state);
    assert.match(a.answer, answer);
  });
}

// What it starts goes on without the page: never 'nobody took it' while jaira
// may still hand it out, and never a plain 'press again' once it was taken.
for (const kind of ['answer', 'explain-ticket', 'discuss'] as const) {
  test(`${kind}: given up only when nobody can take it any more, and then with what may have happened`, () => {
    const at = (answers: Answer[] | string, now: number) => settled({ ...pressed, kind }, answers, now, 'shop');
    assert.equal(at(got({}), 174).state, 'asking');
    assert.match(at(got({}), 175).answer, /No cockpit took it/);
    assert.equal(at(got({ state: 'taken' }), 279).state, 'asking');
    for (const a of [at(got({ state: 'taken' }), 280), at([], 102), settled(at('Failed to fetch', 100), 'Failed to fetch', 120, 'shop'), unsent({ ...pressed, kind }, new Error('signal timed out'), false)]) assert.match(a.answer, /may have been done all the same/);
  });
}

test('a press jaira web refused says so and nothing else', () => {
  assert.equal(unsent({ ...pressed, kind: 'answer' }, new Error('this was sent already'), true).answer, 'this was sent already');
});

test('a press outlives a network that is gone for a moment, however old it is, and ends when it stays gone', () => {
  let a = settled(pressed, got({ state: 'taken' }), 129, 'shop');
  a = settled(a, 'Failed to fetch', 130, 'shop');
  a = settled(a, 'Failed to fetch', 149, 'shop');
  assert.equal(a.state, 'asking');
  a = settled(a, got({ state: 'taken' }), 150, 'shop');
  a = settled(a, 'Failed to fetch', 151, 'shop');
  assert.equal(settled(a, 'Failed to fetch', 170, 'shop').state, 'asking');
  assert.equal(settled(a, got({ state: 'done', ok: true, answer: 'why' }), 170, 'shop').answer, 'why');
  assert.match(settled(a, 'Failed to fetch', 171, 'shop').answer, /did not answer \(Failed to fetch\); press again/);
});

test('time the page did not look is no time without network', () => {
  const lost = settled(settled(pressed, got({ state: 'taken' }), 110, 'shop'), 'Failed to fetch', 111, 'shop');
  const back = settled(inReach(lost), 'Failed to fetch', 140, 'shop');
  assert.equal(back.state, 'asking');
  assert.equal(settled(back, got({ state: 'done', ok: true, answer: 'why' }), 141, 'shop').answer, 'why');
  assert.equal(settled(back, 'Failed to fetch', 160, 'shop').state, 'failed');
});

test('texts are read in the translation once it is there, others and the original as written', () => {
  const done: Asked = { ...pressed, state: 'done', answer: JSON.stringify({ Login: 'Anmeldung' }) };
  assert.deepEqual(['Login', 'constructor'].map(readerOf(done)), ['Anmeldung', 'constructor']);
  for (const a of [undefined, pressed, { ...pressed, state: 'failed' as const, answer: 'x' }]) assert.equal(readerOf(a)('Login'), 'Login');
});

test('two notes, two tickets and a ticket that changed are presses of their own', () => {
  assert.equal(new Set([keyOf('explain', 'T', 'a'), keyOf('explain', 'T', 'b'), keyOf('explain', 'U', 'a'), keyOf('translate', 'T', 's1'), keyOf('translate', 'T', 's2')]).size, 5);
});

// core/phone reads exactly these fields and refuses any other.
test('what is signed names what it is and its project', async () => {
  const pair = await crypto.subtle.generateKey({ name: 'ECDSA', namedCurve: 'P-256' }, false, ['sign', 'verify']);
  const payload = askPayload('explain', 'T', 'note: a', 'a', 5);
  assert.deepEqual(JSON.parse(payload), { id: 'a', kind: 'explain', ticket: 'T', text: 'note: a', keep: false, at: 5 });
  const signed = await sign({ session: {}, signer: pair.privateKey } as Open, 'ask', 'shop-1a2b3c', payload);
  const holds = (as: string, project = 'shop-1a2b3c') => crypto.subtle.verify({ name: 'ECDSA', hash: 'SHA-256' }, pair.publicKey, Uint8Array.from(atob(signed.signature), (c) => c.charCodeAt(0)), new TextEncoder().encode(`jaira-${as}-v2\n${project}\n${payload}`));
  assert.deepEqual([await holds('ask'), await holds('decision'), await holds('ask', 'tool-1a2b3c')], [true, false, false]);
});

test('a button names its step from the press on, before anything answered', () => {
  const now = { ...pressed, isSent: false };
  assert.equal(stepText(now, 'explaining…', EN), 'sending…');
  const sent = settled({ ...now, isSent: true }, got({}), 101, 'shop');
  assert.equal(stepText(sent, 'explaining…', EN), 'waiting for the cockpit…');
  assert.equal(stepText(settled(sent, got({ state: 'taken' }), 102, 'shop'), 'explaining…', EN), 'explaining…');
});

// It asks the other computer before it takes over, which is longer than opening a chat.
test('continue-here: waited for as long as both steps may take', () => {
  const at = (now: number) => settled({ ...pressed, kind: 'continue-here' }, got({ state: 'taken' }), now, 'shop').state;
  assert.equal(at(580), 'asking');
  assert.equal(at(700), 'failed');
});
