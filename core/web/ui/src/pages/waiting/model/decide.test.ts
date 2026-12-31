import { test } from 'node:test';
import assert from 'node:assert/strict';
import { executeLabelOf, wordsFor } from '../../../../../../mod/builtin/jaira-cockpit/hooks/words.ts';
import { labelsOf } from './ask.ts';
import { carried, choiceWords, choicesOf, executeText, isCockpitGone, isLeftSilent, isMovedSince, marksOf, outcomeOf, payloadOf, planOf, type Choice } from './decide.ts';
import type { Decided } from '../../../entities/phone/model/types.ts';
import { normalCode } from '../../../entities/phone/model/passkey.ts';
import { pageWords } from '../../../shared/lang/words.ts';
import { cardsOf, type Answer } from './waiting.ts';

const LANES = [
  { id: 'in-progress', agentic: true, context: 'shared', human_exit: false, requires_question: false },
  { id: 'human', agentic: false, context: 'shared', human_exit: false, requires_question: true },
  { id: 'review', agentic: true, context: 'fresh', human_exit: false, requires_question: false },
  { id: 'signoff', agentic: false, context: 'shared', human_exit: true, requires_question: false },
  { id: 'done', agentic: false, terminal: true, context: 'shared', human_exit: false, requires_question: false },
];
function card(over: Record<string, unknown> = {}, gaps = 'none') {
  const ticket = {
    id: '01AAAAAA', handle: 'AAAAAA', title: 'Login', status: 'signoff', assignee: 'ada', question: '', dod_complete: true, dod_items: [],
    next_lane: 'done', next_lanes: ['done'], review: { verdict: 'approve', gaps, verdict_gaps: '' }, round: 1, review_round: 1, body: '', ...over,
  };
  const answer: Answer = { me: 'ada', lanes: { '': LANES }, tickets: [{ board: '', commit: 'c1', stand: 's1', ticket }], problems: [] };
  return cardsOf(answer)[0]!;
}
const ASKING = { status: 'human', question: 'A or B?', next_lane: 'review', next_lanes: ['review', 'signoff', 'done'] };
const SEEN = { dod_items: [{ n: 2, text: 'seen by a person: the page', state: 'todo', done: false }] };

// The examples of the cockpit's own test of executionOf, through the page.
const EN = pageWords('en');
const EXAMPLES: [string, ReturnType<typeof card>, Choice[] | undefined, string, string, RegExp | undefined][] = [
  ['nothing open', card(), undefined, '', 'Accepts it: done', undefined],
  ['words typed beside no note', card(), undefined, 'no tests', 'Gives it back with what you typed', undefined],
  ['an edge as preselected', card({}, 'note: edge: a'), undefined, '', 'Accepts it: done', undefined],
  ['a note to fix', card({}, 'note: edge: a'), ['now'], '', 'Gives it back with 1 note to fix', undefined],
  ['a note into a ticket', card({}, 'note: edge: a\nnote: elsewhere: b'), ['accept', 'later'], '', 'Accepts it: done + 1 follow-up ticket', undefined],
  ['a blocker accepted without a word', card({}, 'blocker: a'), ['accept'], '', 'Type why the blocker is accepted', /a blocker is not marked 'fix now'/],
  ['a blocker accepted with a reason', card({}, 'blocker: a'), ['accept'], 'known', 'Accepts it: done', undefined],
  ['a question without an answer', card(ASKING), undefined, '', "Type your answer to the question first - or mark a note 'fix now'", /for the answer to its question/],
  ['a question answered', card(ASKING), undefined, 'A', 'Sends your answer back to the worker', undefined],
  ['an item not ticked', card(SEEN), undefined, '', 'Tick what you checked above first, then accept into done', /- seen by a person: the page/],
  ['no lane after this one', card({ next_lane: '', next_lanes: [] }), undefined, '', "Nothing to accept in this lane - mark a note 'fix now', or type what is missing", /names no lane after it/],
];
for (const [name, c, choices, typed, summary, refusal] of EXAMPLES) {
  test(`Execute: ${name}`, () => {
    const marks = marksOf(c);
    const plan = planOf(c, { ...marks, choices: choices ?? marks.choices }, typed, EN);
    assert.equal(plan.summary, summary);
    if (refusal === undefined) assert.equal(plan.refusal, undefined);
    else assert.match(plan.refusal?.text ?? '', refusal);
  });
}

test('each class of note is preselected as in the cockpit', () => {
  const c = card({}, 'note: elsewhere: d\nnote: limit: c\nnote: edge: b\nblocker: a');
  assert.deepEqual(c.notes.map((n, i) => [n.cls, choicesOf(c, marksOf(c))[i]]), c.notes.map((n) => [n.cls, n.choice]));
  assert.equal(choicesOf(c, marksOf(c))[0], 'now');
});

test('a ticked item lets it through', () => {
  const c = card(SEEN);
  assert.equal(planOf(c, { choices: [], seen: [2] }, '', EN).refusal, undefined);
});

test('a ticket that changes under the marks: they stay with their notes, and nothing goes until the person looked', () => {
  const at = (stand: string, gaps: string, over = {}) => ({ ...card({ ...SEEN, ...over }, gaps), stand });
  const first = at('s1', 'note: edge: a\nnote: edge: b');
  const marked = { ...carried(undefined, first, true), choices: ['accept', 'now'] as Choice[], seen: [2] };
  assert.equal(marked.isChanged, false);
  assert.equal(carried(marked, at('s1', 'note: edge: a\nnote: edge: b'), true), marked, 'read again, unchanged');

  // A note written, and nothing else; then a review with other notes, in another order.
  const noted = carried(marked, at('s2', 'note: edge: a\nnote: edge: b'), false);
  assert.deepEqual([noted.choices, noted.seen, noted.isChanged], [['accept', 'now'], [2], true]);
  const reviewed = carried(marked, at('s3', 'blocker: c\nnote: edge: b'), true);
  assert.deepEqual([reviewed.choices, choicesOf(reviewed.card, reviewed), reviewed.isChanged], [[undefined, 'now'], ['now', 'now'], true]);
  // The same words twice are two notes.
  const twice = at('s1', 'note: edge: a\nnote: edge: a');
  assert.deepEqual(carried({ ...carried(undefined, twice, true), choices: ['now', 'accept'] }, { ...twice, stand: 's2' }, true).choices, ['now', 'accept']);
  // An item reworded under the same number is another item.
  const reworded = { dod_items: [{ n: 2, text: 'seen by a person: the other page', state: 'todo', done: false }] };
  assert.deepEqual(carried(marked, at('s2', 'none', reworded), true).seen, []);

  // A commit alone counts too, a second change does not clear the first, and a
  // card nobody had before them is simply new.
  const untouched = carried(undefined, first, false);
  assert.equal(carried(untouched, { ...first, commit: 'c2' }, true).isChanged, true);
  assert.equal(carried(noted, at('s4', 'none'), false).isChanged, true);
  assert.equal(carried(untouched, at('s2', 'none'), false).isChanged, false);
});

test('a preselection is not a mark: what changes it shows, unless the person chose otherwise', () => {
  const gaps = 'note: edge: a\nnote: edge: b';
  const old = card({}, gaps);
  // The same words, preselected another way: a class or a decision written meanwhile.
  const now = { ...card({}, gaps), stand: 's2' };
  now.notes = now.notes.map((n, i) => ({ ...n, choice: (['now', 'later'] as Choice[])[i]! }));
  const shown = (m: ReturnType<typeof carried>) => choicesOf(m.card, m);
  assert.deepEqual(shown(carried(carried(undefined, old, true), now, true)), ['now', 'later']);
  const pressed = { ...carried(undefined, old, true), choices: ['accept', 'now'] as Choice[] };
  assert.deepEqual(shown(carried(pressed, now, true)), ['accept', 'now'], 'pressed on what was preselected');

  // A press holds however often the preselection comes and goes under it.
  const first = carried({ ...carried(undefined, old, true), choices: ['now', undefined] }, now, true);
  const back = carried({ ...first, isChanged: false }, { ...card({}, gaps), stand: 's3' }, false);
  assert.deepEqual([shown(back), back.isChanged], [['now', 'accept'], true]);

  // Two items in the same words are two items; one closed meanwhile hands its tick to nobody.
  const item = (n: number) => ({ n, text: 'seen by a person: the page', state: 'todo', done: false });
  const two = carried(undefined, card({ dod_items: [item(3), item(5)] }), true);
  const at = (...ns: number[]) => ({ ...card({ dod_items: ns.map(item) }), stand: 's2' });
  assert.deepEqual(carried({ ...two, seen: [3] }, at(3, 5), true).seen, [3]);
  assert.deepEqual(carried({ ...two, seen: [3] }, at(5), true).seen, []);
});

test('the field asks for what its words will be', () => {
  const label = (c: ReturnType<typeof card>, choices: Choice[]) => planOf(c, { choices, seen: [] }, '', EN).field.label;
  assert.deepEqual(
    [label(card(), []), label(card({}, 'note: edge: a'), ['accept']), label(card({}, 'blocker: a'), ['accept']), label(card(ASKING), [])],
    ['What is missing?', 'Anything else?', 'Why accept it with the blocker?', 'Your answer'],
  );
});

test('what is signed names the ticket, its commit and stand, and every choice', () => {
  const c = card(SEEN, 'note: edge: a');
  assert.deepEqual(JSON.parse(payloadOf(c, { choices: ['now'], seen: [2] }, 'x', 'id1', 7)), {
    id: 'id1', ticket: '01AAAAAA', commit: 'c1', stand: 's1', at: 7, choices: [{ text: 'note: edge: a', choice: 'now' }], seen: [2], typed: 'x',
  });
});

test('a cockpit that is not there', () => {
  const info = (cockpit?: string) => ({ host: '', now: Date.parse('2026-12-24T12:00:00Z') / 1000, session_seconds: 0, enrolling: false, phones: [], decisions: [], cockpit });
  assert.deepEqual([undefined, '2026-12-24T11:50:00Z', '2026-12-24T11:59:00Z'].map((at) => isCockpitGone(info(at))), [true, true, false]);
});

test('a code however it is typed', () => {
  assert.equal(normalCode(' abcd-ef gh'), 'ABCDEFGH');
});

test('what was sent about a ticket is over once its own decision is, not an older one', () => {
  const at = Date.parse('2026-01-02T10:00:00Z') / 1000;
  const d = (ticket: string, received: string, state: Decided['state'], moved: boolean): Decided => ({ ticket, received, state, moved, text: '' });
  const older = d('A', '2026-01-02T09:59:00Z', 'done', true);
  assert.equal(outcomeOf([older], 'A', at), undefined);
  assert.equal(outcomeOf([older, d('B', '2026-01-02T10:00:01Z', 'done', true), d('A', '2026-01-02T10:00:00.5Z', 'taken', false)], 'A', at), undefined);
  assert.equal(outcomeOf([older, d('A', '2026-01-02T10:00:00.5Z', 'done', true)], 'A', at), true);
  // Refused, then decided from elsewhere: what was typed here was not carried out.
  assert.equal(outcomeOf([d('A', '2026-01-02T10:00:00.5Z', 'done', false), d('A', '2026-01-02T10:05:00Z', 'done', true)], 'A', at), false);
});

test('Execute names its step from the press on, and is not offered again while the list still shows the ticket', () => {
  const last = (over: Partial<Decided>): Decided => ({ ticket: 'A', state: 'waiting', received: '2026-12-24T12:00:10Z', moved: false, text: '', ...over });
  const at = Date.parse('2026-12-24T12:00:00Z') / 1000;
  const label = (d: Decided | undefined, isSending = false, readAt = at) => executeText(isSending, d, isMovedSince(d, readAt), 'Execute', EN);
  assert.equal(label(undefined), 'Execute');
  assert.equal(label(undefined, true), 'sending…');
  assert.match(label(last({})), /waiting for the cockpit/);
  assert.match(label(last({ state: 'taken' })), /carrying it out/);
  assert.equal(label(last({ state: 'done', moved: true })), 'done');
  // Not moved, or back on a list read since: it may be decided again.
  assert.equal(label(last({ state: 'done' })), 'Execute');
  assert.equal(label(last({ state: 'done', moved: true }), false, at + 20), 'Execute');
  // The list was asked for while the cockpit was at it, then after it was over.
  const slow = last({ state: 'done', moved: true, ended: '2026-12-24T12:00:30Z' });
  assert.equal(label(slow, false, at + 20), 'done');
  assert.equal(label(slow, false, at + 31), 'Execute');
  // Right after it, by a clock that lags by less than a second.
  assert.equal(label(slow, false, at + 29.5), 'Execute');
});

test('a give-back whose computer did not answer offers to go on here, until something newer is known', () => {
  const d: Decided = { ticket: 'AAAAAA', state: 'done', received: '2026-12-28T10:00:00Z', moved: true, text: '', outcome: { kind: 'givenBack', notes: [{ kind: 'computerSilent', what: 'box' }] } };
  assert.equal(isLeftSilent(d, d, false), true);
  assert.equal(isLeftSilent(d, { ...d }, false), false);
  assert.equal(isLeftSilent(d, d, true), false);
  const other: Decided = { ...d, outcome: { kind: 'givenBack', notes: [{ kind: 'sameWorker' }] } };
  assert.equal(isLeftSilent(other, other, false), false);
});

// Cockpit and page call one thing by one name, in every language.
test('the page’s buttons and lines are the cockpit’s words', () => {
  for (const language of ['English', 'Deutsch', 'Русский']) {
    const w = pageWords(language);
    const cockpit = wordsFor(language);
    const c = card({}, 'note: edge: a');
    const accepted = planOf(c, marksOf(c), '', w);
    assert.equal(accepted.label, executeLabelOf(cockpit, 'accept', 'done', c.backTo));
    assert.equal(accepted.summary, cockpit.summary('accept', 0, 0, 'done', true));
    assert.equal(accepted.field.label, cockpit.moreLabel);
    const back = planOf(c, { choices: ['now'], seen: [] }, '', w);
    assert.equal(back.label, executeLabelOf(cockpit, 'giveBack', 'done', c.backTo));
    const blocked = card({}, 'blocker: a');
    assert.equal(planOf(blocked, { choices: ['accept'], seen: [] }, '', w).refusal?.text, cockpit.needWhy(blocked.id));
    assert.deepEqual(choiceWords(w).map(([, label]) => label), [cockpit.choiceOk, cockpit.choiceFix, cockpit.choiceTicket]);
    assert.deepEqual(Object.values(labelsOf(w)), [cockpit.translate, cockpit.translating, cockpit.original, cockpit.whyNote, cockpit.explaining, cockpit.explainAll, cockpit.discuss, w.goOnHere]);
  }
});
