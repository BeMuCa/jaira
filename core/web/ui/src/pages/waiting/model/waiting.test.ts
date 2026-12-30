import { test } from 'node:test';
import assert from 'node:assert/strict';
import { explanationNotes, gapItems, huntOf, lightOf, NOTE_MARK, snapshotOf } from '../../../../../../mod/builtin/jaira-cockpit/hooks/board.ts';
import { t } from '../../../../../../mod/builtin/jaira-cockpit/hooks/texts.ts';
import { pageWords } from '../../../shared/lang/words.ts';
const EN = pageWords('en');
import { cardsOf, dodText, lightText, passes, recommendationOf, waited, type Answer } from './waiting.ts';

const LANES = [
  { id: 'in-progress', agentic: true, context: 'shared', human_exit: false, requires_question: false },
  { id: 'human', agentic: false, context: 'shared', human_exit: false, requires_question: true },
  { id: 'review', agentic: true, context: 'fresh', human_exit: false, requires_question: false, verdicts: { accept: ['approve'], send_back: ['request-changes'] } },
  { id: 'signoff', agentic: false, context: 'shared', human_exit: true, requires_question: false },
  { id: 'done', agentic: false, terminal: true, context: 'shared', human_exit: false, requires_question: false },
];
const note = (text: string) => `- **2026-12-20 10:00 · ada** — ${text}\n`;
const done = { n: 1, text: 'works', state: 'done', done: true };
const HUNTED = { state: 'ok', at: 'abc1234' };

function ticket(over: Record<string, unknown> = {}) {
  return {
    id: '01AAAAAA', handle: 'AAAAAA', title: 'Login', goal: 'Sign in', status: 'signoff', assignee: 'ada', question: '',
    dod_complete: true, dod_items: [done], next_lane: 'done', next_lanes: ['done'],
    outcome: { what: 'a form', why: 'nobody could sign in' }, review: { verdict: 'approve', gaps: 'none', verdict_gaps: '' },
    round: 1, review_round: 1, updated_at: '2026-12-20T10:00:00Z', body: '## Progress\n', bughunt: HUNTED, ...over,
  };
}
const answer = (...tickets: ReturnType<typeof ticket>[]): Answer =>
  ({ me: 'ada', lanes: { '': LANES }, tickets: tickets.map((x) => ({ board: '', ticket: x })), problems: [] });
const review = (gaps: string, verdict = 'approve') => ({ review: { verdict, gaps, verdict_gaps: '' } });

const EXAMPLES: [string, Record<string, unknown>, string][] = [
  ['nothing open', {}, 'green: accept'],
  ['a limit and a note for another ticket colour nothing', review('note: limit: no IE\nnote: elsewhere: load.go'), 'green: accept'],
  ['an edge', review('note: edge: no test'), 'yellow: 1 review note to weigh'],
  ['a note without a class is an edge', review('note: no test\nnote: slow'), 'yellow: 2 review notes to weigh'],
  ['a blocker before the edges', review('note: edge: no test\nblocker: loses data'), 'red: 1 blocker in the review (+1 more)'],
  ['a refusal', review('none', 'request-changes'), 'red: the review gives it back'],
  ['an open item', { dod_complete: false, dod_items: [done, { n: 2, text: 'x', state: 'todo', done: false }] }, 'red: 1 DoD item open'],
  ['an item only a person ticks', { dod_complete: false, dod_items: [{ n: 1, text: 'seen by a person: the page', state: 'todo', done: false }] }, "yellow: 1 'seen by a person' item open"],
  ['a hunt older than the code', { bughunt: { state: 'fail', at: 'abc1234' } }, 'red: bughunt not on HEAD'],
  ['no hunt', { bughunt: null }, 'yellow: no bughunt yet'],
  ['a hunt this checkout cannot judge', { bughunt: undefined }, 'yellow: bughunt unknown'],
  ['no review', { review: { verdict: '', gaps: '', verdict_gaps: '' }, review_round: 0 }, 'yellow: not reviewed yet'],
  ['a question decides, whatever is red', { ...review('blocker: x'), status: 'human', question: 'A or B?', next_lane: 'review', next_lanes: ['review', 'signoff', 'done'] }, 'yellow: an open question (+1 more)'],
  ['the verdict of an earlier round', { round: 2, review: { verdict: 'approve', gaps: 'rewritten', verdict_gaps: 'note: edge: kept' } }, 'yellow: review of pass 1, changed since (+1 more)'],
];

// The two rules side by side: what the page says, and what the cockpit's own
// functions say about what 'jaira lanes', 'list' and 'show' print.
for (const [name, over, want] of EXAMPLES) {
  test(`light: ${name}`, () => {
    const x = ticket(over);
    const [card] = cardsOf(answer(x));
    const show = JSON.stringify(x);
    const w = snapshotOf(JSON.stringify({ lanes: LANES }), JSON.stringify({ tickets: [x] }), [], [], ['ada']).waiting[0]!;
    const items = w.gaps === '' ? [] : gapItems(w.gaps, explanationNotes(show)?.text);
    const light = lightOf(w, huntOf(show), items.map((i) => i.cls));
    const first = light.reasons[0];
    const cockpit = `${t.light[light.color]}: ${first === undefined ? t.lightAccept : t.lightReason(first)}${light.reasons.length > 1 ? t.lightMore(light.reasons.length - 1) : ''}`;
    assert.equal(lightText(card.light, EN), want);
    assert.equal(cockpit, want);
  });
}

test('notes: the four classes, marked as in the cockpit, what stops the ticket first', () => {
  const [card] = cardsOf(answer(ticket(review('note: elsewhere: d\nnote: limit: c\nnote: edge: b\nblocker: a'))));
  assert.deepEqual(card.notes.map((n) => `${NOTE_MARK[n.cls]} ${n.text}`), ['🔴 blocker: a', '🟡 note: edge: b', '⚪ note: limit: c', '🔵 note: elsewhere: d']);
});

test('a card carries goal, what, why, question, board and state', () => {
  const x = ticket({ question: 'Ship it?', body: `## Progress\n${note('explain: Status: DoD 1/1 ok | tests ok\n1) take it [accept]\n2) fix it [give back]\nRecommendation: 1 - nothing is open')}` });
  const [card] = cardsOf({ ...answer(), lanes: { video: LANES }, tickets: [{ board: 'video', ticket: x }] });
  assert.equal(card.board, 'video');
  assert.deepEqual([card.goal, card.what, card.why, card.question, card.isAsking], ['Sign in', 'a form', 'nobody could sign in', 'Ship it?', false]);
  assert.equal(card.recommendation, 'take it — nothing is open');
  assert.equal(dodText(card.dod, EN), 'DoD 1/1');
});

test('the filter: a question is no acceptance', () => {
  const cards = cardsOf(answer(ticket({ handle: 'AAAAAA' }), ticket({ handle: 'BBBBBB', status: 'human', question: 'A or B?' })));
  const ids = (show: 'all' | 'acceptance' | 'questions') => cards.filter((c) => passes(c, show)).map((c) => c.id);
  assert.deepEqual([ids('all'), ids('acceptance'), ids('questions')], [['AAAAAA', 'BBBBBB'], ['AAAAAA'], ['BBBBBB']]);
});

test('a ticket on the short path says what nobody checked, and its missing hunt is no fault', () => {
  const [card] = cardsOf(answer(ticket({ short_path: 'bugfix', short_path_why: 'one word', not_checked: ['critique', 'bug hunt'], bughunt: { state: 'skipped', at: '' } })));
  assert.deepEqual([card!.shortPath, card!.light.color], [{ name: 'bugfix', notChecked: ['critique', 'bug hunt'], why: 'one word' }, 'green']);
  assert.equal(cardsOf(answer(ticket({ short_path: '', not_checked: [] })))[0]!.shortPath, null);
});

// Round: how often a person had it for acceptance. The number of the agents' own
// loops (round in jaira show) is another one.
const GIVEN = 'Given back from signoff: beheben:\n- note: edge: no test\ndazu: and the size\nangenommen:\n- note: limit: slow';
const ROUNDS: [string, string[], number, string][] = [
  ['never given back', [], 1, ''],
  ['given back in the cockpit or on the phone', [GIVEN], 2, 'no test; and the size'],
  ['given back by hand, with words', ['Given back from signoff (Alex 2026-12-24): fix all open notes'], 2, 'fix all open notes'],
  ['given back by hand, with a time in the brackets', ['Given back from signoff (Alex 2026-12-24 17:30): fix it'], 2, 'fix it'],
  ['given back by hand, with a dash', ['Given back from signoff - the size is missing'], 2, 'the size is missing'],
  ['given back by hand, the lane alone', ['Given back from signoff'], 2, ''],
  ['given back at a terminal, without a word', ['Given back from signoff: no reason was typed'], 2, 'no reason was typed'],
  ['given back on the board', ['sent back to in-progress from signoff: the size is missing'], 2, 'the size is missing'],
  ['given back every way', [GIVEN, 'decision: fine', 'sent back to in-progress from signoff: a', 'Given back from signoff: b'], 4, 'b'],
  ['taken back by an agent', ['worker: pulled it back from signoff, the build was red', 'cockpit: given back to a new worker - x'], 1, ''],
  ['a question answered', ['Given back from human: answer to "A or B?": B', 'Given back from human: beheben:\n- answer to "A or B?": B'], 1, ''],
  ['a question answered in any words, on the board or by hand', ['sent back to in-progress from human: take option A', 'Given back from human: take B', 'Given back from human (Alex): C'], 1, ''],
  ['a note that only quotes one', ['critique: the note says "Given back from signoff: x"'], 1, ''],
];
for (const [name, notes, round, lastBack] of ROUNDS) {
  test(`the round of a ticket ${name}`, () => {
    const [card] = cardsOf(answer(ticket({ round: 9, body: `## Progress\n${notes.map(note).join('\n')}\n` })));
    assert.deepEqual([card!.round, card!.lastBack], [round, lastBack]);
  });
}

test('the recommendation, in every shape an explain note has', () => {
  assert.equal(recommendationOf(undefined), '');
  assert.equal(recommendationOf('just words'), '');
  assert.equal(recommendationOf('Recommendation: accept, nothing is open'), 'accept, nothing is open');
  assert.equal(recommendationOf('1) so\n2) anders [give back]\nEmpfehlung: 2 - zu früh'), 'anders — zu früh');
  assert.equal(recommendationOf('1) so\n2) anders\nRecommendation: 2'), 'anders');
});

test('waited', () => {
  const now = Date.parse('2026-12-24T12:00:00Z');
  const at = (iso?: string) => waited(iso, now);
  assert.deepEqual(['2026-12-24T12:00:30Z', '2026-12-24T11:20:00Z', '2026-12-24T09:30:00Z', '2026-12-21T11:00:00Z', undefined].map(at), ['0 min', '40 min', '2 h', '3 d', '']);
});
