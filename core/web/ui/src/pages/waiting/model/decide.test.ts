import { test } from 'node:test';
import assert from 'node:assert/strict';
import { decidedText, isCockpitGone, marksOf, payloadOf, planOf, type Choice, type Decided } from './decide.ts';
import { normalCode } from './passkey.ts';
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
const EXAMPLES: [string, ReturnType<typeof card>, Choice[] | undefined, string, string, RegExp | undefined][] = [
  ['nothing open', card(), undefined, '', 'Execute: done', undefined],
  ['words typed beside no note', card(), undefined, 'no tests', 'Execute: give back with what you typed', undefined],
  ['an edge as preselected', card({}, 'note: edge: a'), undefined, '', 'Execute: done', undefined],
  ['a note to fix', card({}, 'note: edge: a'), ['now'], '', 'Execute: give back with 1 note to fix', undefined],
  ['a note into a ticket', card({}, 'note: edge: a\nnote: elsewhere: b'), ['accept', 'later'], '', 'Execute: done + 1 follow-up ticket', undefined],
  ['a blocker accepted without a word', card({}, 'blocker: a'), ['accept'], '', 'Execute: type why the blocker is accepted', /a blocker is not marked fix/],
  ['a blocker accepted with a reason', card({}, 'blocker: a'), ['accept'], 'known', 'Execute: done', undefined],
  ['a question without an answer', card(ASKING), undefined, '', 'Execute: type your answer to the question first - or mark a note fix', /for the answer to its question/],
  ['a question answered', card(ASKING), undefined, 'A', 'Execute: send your answer back to the worker', undefined],
  ['an item not ticked', card(SEEN), undefined, '', 'Execute: tick what you checked above first, then done', /- seen by a person: the page/],
  ['no lane after this one', card({ next_lane: '', next_lanes: [] }), undefined, '', 'Execute: nothing to accept in this lane - mark a note fix, or type what is missing', /names no lane after it/],
];
for (const [name, c, choices, typed, summary, refusal] of EXAMPLES) {
  test(`Execute: ${name}`, () => {
    const marks = marksOf(c);
    const plan = planOf(c, { ...marks, choices: choices ?? marks.choices }, typed);
    assert.equal(plan.summary, summary);
    if (refusal === undefined) assert.equal(plan.refusal, undefined);
    else assert.match(plan.refusal ?? '', refusal);
  });
}

test('each class of note is preselected as in the cockpit', () => {
  const c = card({}, 'note: elsewhere: d\nnote: limit: c\nnote: edge: b\nblocker: a');
  assert.deepEqual(c.notes.map((n, i) => [n.cls, marksOf(c).choices[i]]), c.notes.map((n) => [n.cls, n.choice]));
  assert.equal(marksOf(c).choices[0], 'now');
});

test('a ticked item lets it through', () => {
  const c = card(SEEN);
  assert.equal(planOf(c, { choices: [], seen: [2] }, '').refusal, undefined);
});

test('the field asks for what its words will be', () => {
  const label = (c: ReturnType<typeof card>, choices: Choice[]) => planOf(c, { choices, seen: [] }, '').field.label;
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

test('what became of a decision, and a cockpit that is not there', () => {
  const d = (over: Partial<Decided>): Decided => ({ ticket: 'x', state: 'waiting', received: '', moved: false, text: 'why', ...over });
  assert.match(decidedText(d({}), true), /No cockpit is running/);
  assert.doesNotMatch(decidedText(d({}), false), /No cockpit/);
  assert.equal(decidedText(d({ state: 'done' }), false), 'The ticket is not through: why');
  assert.equal(decidedText(d({ state: 'done', moved: true }), false), 'Done: why');
  assert.match(decidedText(d({ state: 'unclear' }), false), /look at the ticket/);
  const info = (cockpit?: string) => ({ host: '', now: Date.parse('2026-12-24T12:00:00Z') / 1000, session_seconds: 0, enrolling: false, phones: [], decisions: [], cockpit });
  assert.deepEqual([undefined, '2026-12-24T11:50:00Z', '2026-12-24T11:59:00Z'].map((at) => isCockpitGone(info(at))), [true, true, false]);
});

test('a code however it is typed', () => {
  assert.equal(normalCode(' abcd-ef gh'), 'ABCDEFGH');
});
