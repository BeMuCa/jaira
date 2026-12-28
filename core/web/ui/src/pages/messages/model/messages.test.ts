import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Notice } from '@/entities/message';
import { draftsOf, pressOf } from './draft.ts';
import { hashOf, placeOf } from './place.ts';
import { piecesOf, sectionsOf } from './text.ts';

function memory() {
  const m = new Map<string, string>();
  return { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v), removeItem: (k: string) => void m.delete(k) };
}

test('the address says the tab and the conversation', () => {
  for (const [tab, person] of [['notifications', ''], ['chat', ''], ['chat', 'grace-0a1b2c3d']] as const) assert.deepEqual(placeOf(hashOf(tab, person)), { tab, person });
  assert.deepEqual(placeOf(''), { tab: 'notifications', person: '' });
  assert.deepEqual(placeOf('#else/x'), { tab: 'notifications', person: '' });
});

test('a message is cut at what it names, and nothing of it is lost', () => {
  const refs = [{ name: 'A3K9QP', ticket: 't', label: '' }, { name: 'runde-ä', milestone: 'm', label: '' }];
  for (const [text, named] of [
    ['see @A3K9QP. and @runde-ä, not @nobody', ['@A3K9QP', '@runde-ä']],
    ['@A3K9QP@A3K9QP', ['@A3K9QP', '@A3K9QP']],
    ['<img src=x onerror=alert(1)> @A3K9QP\n<b>', ['@A3K9QP']],
    ['no name', []],
    ['', []],
  ] as const) {
    const pieces = piecesOf(text, refs);
    assert.equal(pieces.map((p) => p.text).join(''), text);
    assert.deepEqual(pieces.filter((p) => p.ref).map((p) => p.text), named);
  }
});

test('a person is named with spaces and in any case, but not in an email address', () => {
  const refs = [{ name: 'Alex', person: 'a', label: '' }, { name: 'Alex Berg', person: 'b', label: '' }, { name: 'A3K9QP', ticket: 't', label: '' }];
  for (const [text, named] of [
    ['hi @alex berg, and @Alex.', ['b', 'a']],
    ['https://x.test/@alex and @alex', ['a']],
    ['x@alex.de, x@alex, @alexander, @alex.berg, @alex__dev and @Alex_1', []],
    ['_@Alex_ and -@alex, @alex...no', ['a', 'a', 'a']],
    ['`@alex` ```\n```\n@alex\n```\n@Alex\n~~~\n@alex berg', ['a', 'b']],
    ['@Alex @A3K9QP', ['a', undefined]],
  ] as const) {
    const pieces = piecesOf(text, refs);
    assert.equal(pieces.map((p) => p.text).join(''), text);
    assert.deepEqual(pieces.filter((p) => p.ref).map((p) => p.ref?.person), named);
  }
});

test('a message made of URLs and @ is cut at once', () => {
  const text = `${'://'.repeat(660)} ${'@'.repeat(2000)} @alex`;
  const start = performance.now();
  assert.equal(piecesOf(text, [{ name: 'alex', person: 'a', label: '' }]).filter((p) => p.ref).length, 1);
  assert.ok(performance.now() - start < 1500);
});

test('the sections keep the order of the notices', () => {
  const n = (key: string, section: string) => ({ key, section }) as Notice;
  assert.deepEqual(sectionsOf([n('a', 'Q'), n('b', 'Q'), n('c', 'PR')]).map((s) => [s.title, s.notices.length]), [['Q', 2], ['PR', 1]]);
});

test('a draft stays with its person, over a reload and in another project', () => {
  const store = memory();
  const drafts = draftsOf('app', () => store);
  drafts.keep('grace', { text: 'for grace' });
  drafts.keep('linus', { text: 'for linus' });
  const reloaded = draftsOf('app', () => store);
  assert.equal(reloaded.read('grace').text, 'for grace');
  assert.equal(reloaded.read('linus').text, 'for linus');
  assert.equal(reloaded.read('ada').text, '');
  assert.equal(draftsOf('other', () => store).read('grace').text, '');
  // Sent, it goes; but not what was typed since, nor another one's.
  reloaded.sent('grace', 'an older text');
  assert.equal(reloaded.read('grace').text, 'for grace');
  reloaded.sent('grace', 'for grace');
  assert.equal(reloaded.read('grace').text, '');
  assert.equal(reloaded.read('linus').text, 'for linus');
});

test('a draft follows its person to a new name', () => {
  const drafts = draftsOf('app', () => store);
  const store = memory();
  drafts.keep('old', { text: 'one' });
  drafts.adopt({ id: 'new', name: 'New', was: ['old'], unread: 0, talked: false });
  assert.equal(drafts.read('new').text, 'one');
  assert.equal(drafts.read('old').text, '');
});

test('a browser that stores nothing keeps the draft while the page is open', () => {
  const drafts = draftsOf('app', () => { throw new Error('no store'); });
  drafts.keep('grace', { text: 'hi' });
  assert.equal(drafts.read('grace').text, 'hi');
  assert.equal(drafts.read('linus').text, '');
});

test('what cannot be read as a draft is none', () => {
  const store = memory();
  const drafts = draftsOf('app', () => store);
  for (const bad of ['', 'x', 'null', '{"text":3}', '[]']) {
    store.setItem(drafts.keyOf('grace'), bad);
    assert.equal(drafts.read('grace').text, '');
  }
});

test('one text pressed twice has one number, another text a new one', () => {
  let n = 0;
  const id = () => `${++n}`;
  const first = pressOf({ text: 'ok' }, id);
  const store = memory();
  const kept = draftsOf('app', () => store);
  kept.keep('grace', { text: 'ok', tried: first });
  assert.deepEqual(pressOf(draftsOf('app', () => store).read('grace'), id), first); // after a reload too
  assert.notEqual(pressOf({ text: 'ok!', tried: first }, id).id, first.id);
});
