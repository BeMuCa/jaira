import { test } from 'node:test';
import assert from 'node:assert/strict';
import { listedAsks, phoneReplyOf, recordOf } from '../../../../../../mod/builtin/jaira-cockpit/hooks/asks.ts';
import { answerOf, drafted, draftOf, isChanged, leftOver, looked, questionKey, questionsIn, recommendedOf, recordIn, replyText, stillOpen } from './question.ts';

const ASK = { thread: 1, title: 'cache key', ticket: 'MG677R', question: 'Merge "today"?', body: 'CI is green.\nOne note.', options: ['Yes (Recommended)', 'No'], askedAt: 900_000, askedBy: 'session' };
const BARE = { thread: 2, title: 'Logo', question: 'Welches Logo — да?', options: [] };
// As they arrive: through the file the cockpit's answer is kept in.
const [merge, logo] = questionsIn(JSON.stringify(listedAsks([ASK, BARE])));

test('a question arrives with all the pane shows of it, the recommended option told apart', () => {
  assert.deepEqual(merge, { title: 'cache key', ask: { thread: 1, question: 'Merge "today"?', askedAt: 900_000, ticket: 'MG677R', body: 'CI is green.\nOne note.', options: ['Yes (Recommended)', 'No'] } });
  assert.deepEqual([recommendedOf(merge!.ask.options), recommendedOf(logo!.ask.options)], ['Yes (Recommended)', undefined]);
});

test('the option picked is sent, else the words typed; an option gone since is not', () => {
  assert.deepEqual([answerOf(merge!, { picked: 'No', typed: 'later', on: '' }), answerOf(merge!, { typed: ' later\n', on: '' }), answerOf(merge!, { picked: 'Maybe', typed: '', on: '' }), answerOf(logo!, { typed: ' ', on: '' })], ['No', 'later', '', '']);
});

test('a question that reads differently under an answer begun stops it until the person looked', () => {
  const red = { ...merge!, ask: { ...merge!.ask, body: 'CI is red.' } };
  assert.equal(questionKey(red), questionKey(merge!));
  const begun = drafted(merge!, draftOf(merge!), { picked: 'No', typed: '' });
  // Going on with it does not hide the change; an answer begun on the new text has none.
  const on = drafted(red, begun, { typed: 'later' });
  assert.deepEqual([isChanged(merge!, begun), isChanged(red, begun), isChanged(red, on), isChanged(red, looked(red, on)), isChanged(red, drafted(red, draftOf(merge!), { typed: 'x' }))], [false, true, true, false, false]);
});

test('an answer begun is kept when its question is answered elsewhere or asked in other words', () => {
  const key = questionKey(merge!);
  const reworded = { ...merge!, ask: { ...merge!.ask, question: 'Merge now, CI is red?' } };
  for (const to of [{ typed: ' a long answer ' }, { picked: 'No', typed: '' }, { picked: 'No', typed: 'typed first' }]) {
    const drafts = { [key]: drafted(merge!, draftOf(merge!), to), [questionKey(logo!)]: draftOf(logo!) };
    for (const open of [[logo!], [logo!, reworded]]) assert.deepEqual(leftOver(drafts, open), [{ key, ask: merge!.ask, kept: [to.picked, to.typed.trim()].filter(Boolean) }]);
    assert.deepEqual(leftOver(drafts, [merge!, logo!]), []);
  }
  assert.deepEqual(leftOver({ [key]: draftOf(merge!) }, []).map((x) => x.kept), [[]]);
});

test('what is signed is the question as shown, and the cockpit reads it back the same', () => {
  for (const q of [merge!, logo!]) assert.deepEqual(phoneReplyOf(replyText(q, 'No\n"x"')), { ask: q.ask, answer: 'No\n"x"' });
  assert.notEqual(questionKey(merge!), questionKey({ ...merge!, ask: { ...merge!.ask, askedAt: 1 } }));
});

test('a question finds its record, and one closed here leaves the list before the cockpit hears of it', () => {
  const file = recordOf({ ...ASK, written: true }, '/home/a/my repo').path;
  const record = { file, text: 'x', question: 'x' };
  assert.equal(recordIn(merge!, [{ file: '2026-12/20261228T100000000Z-my_repo-1.json', text: '', question: '' }, record]), record);
  assert.equal(recordIn(logo!, [record]), undefined);
  assert.deepEqual(stillOpen([merge!, logo!], [file]), [logo]);
  assert.deepEqual(stillOpen([merge!, logo!], []), [merge, logo]);
});
