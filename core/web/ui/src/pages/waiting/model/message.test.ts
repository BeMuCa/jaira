import assert from 'node:assert/strict';
import { readdirSync, readFileSync } from 'node:fs';
import { test } from 'node:test';
import { HEADS, inWords, NOTES, saidOf, SIGNS } from '../../../../../../mod/builtin/jaira-cockpit/hooks/phone-words.ts';
import { askedMessage, settled, unsent, type Asked } from './ask.ts';
import type { Decided } from '../../../entities/phone/model/types.ts';
import { decidedMessage } from './decide.ts';
import { kindOf, listFailed, messageOf } from './message.ts';

const root = new URL('../../../../../../../', import.meta.url);
const read = (path: string) => readFileSync(new URL(path, root), 'utf8');
const words = (text: string) => text.split(/\s+/).filter((x) => x !== '');
const LONG = 'the size of the export is missing in the header, and nobody can see that anywhere';

// What Alex agreed on 2026-12-24, kind by kind: the head and the line.
const AGREED: Record<keyof typeof HEADS, [string, string]> = {
  sent: ['Sent', ''], sentNoCockpit: ['Sent', 'Open a cockpit in shop'], working: ['Working on it', ''],
  accepted: ['Accepted', ''], givenBack: ['Given back', ''], answerSent: ['Answer sent', ''], chatOpened: ['Chat opened', ''], goesOnHere: ['Goes on here', ''], goesOnThere: ['Goes on there', ''], moved: ['Ticket moved', ''],
  busy: ['Busy', 'Press again in a moment'], again: ['Not done', 'Press again'], locked: ['Locked', 'Unlock the page first'], notVerified: ['Not confirmed', 'Press again; a security key needs a PIN'],
  noLanguage: ['No language set', 'Set your language on the computer'], cockpitOld: ['Cockpit too old', 'Restart its session on the computer'], noBoard: ['Board not read', 'Press again'], notRead: ['Not read', 'Press Reload to try again'],
  decided: ['Already decided', 'Now in shop'], textChanged: ['Text has changed', 'Reload and look again'], lookAgain: ['Text has changed', 'Look again, your input is kept'], answerLeft: ['Question has changed', 'Your answer may not have arrived'],
  refused: ['Not accepted', 'shop'], needWhy: ['Not accepted', 'A blocker needs a reason'], nothingToFix: ['Not accepted', 'Nothing marked to fix'], needAnswer: ['Not sent', 'Type your answer first'],
  notYet: ['Not yet', 'Pull request review still open'], phoneUnknown: ['Device unknown', 'Register it again'], wrongCode: ['Code not taken', 'Check the code on the computer'], keyKept: ['Maybe still open', 'Press Lock again'],
  unclear: ['Unclear', 'Look at the ticket first'],
  offline: ['No connection', 'This page may be out of date'], remoteGone: ['Remote not reached', 'News from others may be missing'], incomplete: ['List incomplete', 'A ticket may be missing here'],
  cannotDecide: ['Only reading works', 'Deciding here fails right now'], questionsUnread: ['Questions not read', 'They may be missing or old'], noCockpit: ['No cockpit running', 'Open a cockpit in shop'], notRegistered: ['Only reading here', 'Register this device to decide'],
};

test('every kind has a sign, at most three words and at most one line of eight', () => {
  assert.deepEqual(Object.keys(HEADS).sort(), Object.keys(AGREED).sort());
  for (const [kind, [head, line]] of Object.entries(AGREED)) {
    const said = saidOf({ kind, what: 'shop' });
    assert.deepEqual([said.head, said.line], [head, line], kind);
    assert.equal(said.sign, SIGNS[said.look], kind);
    // A refused gate's own text and a list of tickets are cut to fit.
    for (const what of ['', LONG]) {
      const { head: h, line: l } = saidOf({ kind, what });
      assert.ok(words(h).length <= 3, h);
      if (!['sentNoCockpit', 'noCockpit', 'decided'].includes(kind)) assert.ok(words(l).length <= 8 && !l.includes('\n'), l);
    }
  }
  for (const kind of Object.keys(NOTES)) {
    const { head, line } = saidOf({ kind: 'accepted', notes: [{ kind, what: 'AAAAAA, BBBBBB, CCCCCC, DDDDDD, EEEEEE' }] });
    assert.equal(head, 'Accepted');
    assert.ok(line !== '' && words(line.replace(/: .*/, '')).length <= 8 && words(line).length <= 8, line);
  }
});

test('the signs differ, so nobody has to tell colours apart', () => {
  assert.equal(new Set(Object.values(SIGNS)).size, Object.keys(SIGNS).length);
  assert.deepEqual([saidOf({ kind: 'unclear' }).sign, saidOf({ kind: 'refused', what: 'x' }).sign], ['?', '✕']);
});

test('one line only: what matters most, and how many more', () => {
  const line = (...kinds: string[]) => { const s = saidOf({ kind: 'givenBack', notes: kinds.map((kind) => ({ kind })) }); return [s.line, s.isWarning]; };
  assert.deepEqual(line('newWorker'), ['New worker started', false]);
  assert.deepEqual(line('newWorker', 'noteLost'), ['Note not saved', true]);
  assert.deepEqual(line('noteLost', 'noWorker', 'noteLost'), ['No worker started (+1 more)', true]);
});

test('what the page does not know is unclear, never done', () => {
  for (const kind of ['', 'fromTheFuture', 'toString', '__proto__']) assert.equal(saidOf({ kind }).head, 'Unclear');
  assert.deepEqual([saidOf({ kind: 'accepted', notes: [{ kind: 'fromTheFuture' }] }).line, saidOf({ kind: 'accepted', notes: null }).line], ['Something failed, see the details', '']);
});

test('a longer text is cut after its first words', () => {
  assert.equal(inWords('- one two  three'), 'one two three');
  assert.equal(inWords('one two three four five six seven eight nine'), 'one two three four five six seven eight');
  // Never on a colon or dots; what follows stands under the details.
  assert.equal(inWords('definition of done item 3 is not ticked: readable at 390 px'), 'definition of done item 3 is not ticked');
  assert.equal(inWords('the definition of done is not met: criterion 3 is open'), 'the definition of done is not met');
  assert.equal(inWords('refused: one two three four five six seven, eight'), 'refused: one two three four five six seven');
});

const decided = (over: Partial<Decided>): Decided => ({ ticket: '01MAMHS19TA0PY979EXJRQ4TKC', state: 'done', received: '2026-12-24T17:00:00Z', moved: true, text: 'the whole text', ...over });
test('a refusal says its reason, not the heading over it', () => {
  const line = (what: string) => saidOf({ kind: 'refused', what }).line;
  assert.equal(line('cannot move RQ4TKC to in-progress:\n  - the ticket changed on its ref'), 'the ticket changed on its ref');
  assert.equal(line('cannot move RQ4TKC to done: an item is open'), 'an item is open');
  assert.equal(line('2 gates refuse:\n- an item is open\n- no commit names it'), 'an item is open');
  assert.equal(line('the definition of done is not met: criterion 3 is open'), 'the definition of done is not met');
  assert.equal(line('cannot move RQ4TKC to done:'), 'cannot move RQ4TKC to done');
});

test('a list that failed: out of reach, or answered that the board cannot be read', () => {
  const said = (isAnswer: boolean) => { const m = listFailed('why', isAnswer, true, ''); return [m.said.head, m.details]; };
  assert.deepEqual(said(false), ['No connection', 'jaira web did not answer: why. The list below may be out of date.']);
  assert.deepEqual(said(true), ['Board not read', 'jaira web cannot read the board: why. The list below may be out of date.']);
});

test('a decision: head, way, time and the whole text for the details', () => {
  const m = decidedMessage(decided({ ended: '2026-12-24T17:01:00Z', outcome: { kind: 'givenBack', from: 'signoff', to: 'in-progress', round: 2, notes: [{ kind: 'noWorker' }] } }), false, 'shop', 3);
  assert.deepEqual([m.ticket, m.round, m.said.head, m.said.line, m.from, m.to, m.at, m.details], ['RQ4TKC', 2, 'Given back', 'No worker started', 'signoff', 'in-progress', '2026-12-24T17:01:00Z', 'the whole text']);
  // On its way, and from a cockpit that gives no parts.
  const head = (over: Partial<Decided>, isGone = false) => { const { said, round } = decidedMessage(decided(over), isGone, 'shop', 3); return [said.look, said.head, said.line, round]; };
  assert.deepEqual(head({ state: 'waiting' }), ['way', 'Sent', '', 3]);
  assert.deepEqual(head({ state: 'waiting' }, true), ['way', 'Sent', 'Open a cockpit in shop', 3]);
  assert.deepEqual(head({ state: 'taken' }), ['way', 'Working on it', '', 3]);
  // Over, perhaps in a round before the card's: no round is better than a wrong one.
  assert.deepEqual(head({ state: 'unclear' }), ['unsure', 'Unclear', 'Look at the ticket first', undefined]);
  assert.deepEqual(head({}), ['good', 'Ticket moved', '', undefined]);
  assert.deepEqual(head({ moved: false }), ['unsure', 'Unclear', 'Look at the ticket first', undefined]);
});

test('a press that got lost is unclear where it starts something, else pressed again', () => {
  const a = (kind: Asked['kind']): Asked => ({ id: 'x', kind, at: 0, isSent: true, state: 'asking', answer: '' });
  const head = (x: Asked) => askedMessage(x, 'RQ4TKC').said.head;
  for (const [kind, lost] of [['answer', 'Unclear'], ['discuss', 'Unclear'], ['translate', 'Not done'], ['explain', 'Not done']] as const) {
    assert.equal(head(unsent(a(kind), new Error('Load failed'), false)), lost);
    assert.equal(head(settled(a(kind), [], 1, 'shop')), lost);
    assert.equal(head(settled(a(kind), [{ id: 'x', state: 'taken', ok: false, answer: '' }], 999, 'shop')), lost);
    assert.equal(head(settled(a(kind), [{ id: 'x', state: 'waiting', ok: false, answer: '' }], 999, 'shop')), 'Not done');
    assert.equal(head(settled(a(kind), [{ id: 'x', state: 'done', ok: false, answer: 'why', outcome: { kind: 'busy' } }], 1, 'shop')), 'Busy');
  }
  assert.equal(head(a('answer')), 'Sent');
  assert.equal(head({ ...a('answer'), isTaken: true }), 'Working on it');
  assert.equal(head(settled(a('answer'), [{ id: 'x', state: 'done', ok: true, answer: 'sent' }], 1, 'shop')), 'Answer sent');
  assert.equal(head(settled(a('discuss'), [{ id: 'x', state: 'done', ok: true, answer: 'opened' }], 1, 'shop')), 'Chat opened');
});

test('an error of jaira web brings its kind, any other the fallback', () => {
  assert.equal(kindOf({ kind: 'locked' }, 'unclear'), 'locked');
  assert.equal(kindOf(new Error('x'), 'unclear'), 'unclear');
  assert.equal(messageOf({ kind: 'locked' }, 'long').details, 'long');
});

// A new message without short words turns these red.
test('every kind named in the sources is in the table', () => {
  const known = new Set([...Object.keys(HEADS), ...Object.keys(NOTES)]);
  const go = [...readdirSync(new URL('core/phone/', root)).filter((f) => f.endsWith('.go') && !f.endsWith('_test.go')).map((f) => `core/phone/${f}`), 'core/web/waiting.go'].map(read).join('\n');
  const kinds = [...go.matchAll(/\b[rR]efuse\("([^"]*)"/g)].map((m) => m[1]!);
  assert.ok(kinds.length > 20);
  const ui = readdirSync(new URL('../ui/', import.meta.url)).map((f) => readFileSync(new URL(`../ui/${f}`, import.meta.url), 'utf8')).join('\n');
  for (const kind of [...kinds, ...[...ui.matchAll(/messageOf\(\{ kind: '(\w+)'/g)].map((m) => m[1]!)]) assert.ok(known.has(kind), kind);
  assert.doesNotMatch(ui, /class="error"|class:error/, 'a message outside MessageCard');
});

// Every say and fail a decision on the phone can reach names its kind: the
// functions are found from carryOutForPhone on, so a new one is seen too.
test('nothing the cockpit says of a phone decision lacks its kind', () => {
  const src = read('core/mod/builtin/jaira-cockpit/hooks/register.tsx');
  const bodies = new Map([...src.matchAll(/^(?:async )?function (\w+)[^]*?^\}/gm)].map((m) => [m[1]!, m[0]]));
  const seen = new Set<string>();
  const visit = (name: string) => {
    if (seen.has(name) || !bodies.has(name)) return;
    seen.add(name);
    for (const [, next] of bodies.get(name)!.matchAll(/\b(\w+)\(/g)) visit(next!);
  };
  visit('carryOutForPhone');
  assert.ok(seen.has('heldInSignoff') && seen.has('prAfterAccept') && seen.has('givingBack'));
  // Said without a reason on purpose: a step on the way, the
  // head says it, or it is about no ticket.
  const PLAIN = [/^say\(\$, t\.(?:phoneDecided|moveUnknown|moveWent)\(/, /^say\(\$, late\.text\)/, /^say\(\$, t\.tooOld\(/];
  // Not the phone's: what ends these is said to nobody waiting for a decision.
  const OTHERS = new Set(['say', 'fail', 'show']);
  const bare: string[] = [];
  for (const name of seen) {
    if (OTHERS.has(name)) continue;
    const body = bodies.get(name)!;
    for (const m of body.matchAll(/\b(?:say|fail)\(\$, /g)) {
      let depth = 0, end = m.index;
      do { const c = body[end++]; if (c === '(') depth++; if (c === ')') depth--; } while (depth > 0 || end <= m.index + 4);
      const call = body.slice(m.index, end);
      if (!/kind: '|reason|note\)|\.note/.test(call) && !PLAIN.some((p) => p.test(call))) bare.push(`${name}: ${call.slice(0, 120)}`);
    }
  }
  assert.deepEqual(bare, []);
});
