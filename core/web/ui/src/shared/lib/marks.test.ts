import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parts, wordsFor } from './marks.ts';

const hits = (text: string, words: string[]) => parts(text, words).filter((_, i) => i % 2 === 1);

for (const [text, words, want] of [
  ['Fix the Login', ['login'], ['Login']],
  ['a <b>bold</b> a', ['<b>'], ['<b>']],
  ['a.*b (x) axxb', ['a.*b', '(x)'], ['a.*b', '(x)']],
  ['party 🎉🎉', ['🎉'], ['🎉', '🎉']],
  ['İstanbul istanbul', ['İstanbul'], ['İstanbul']],
  ['loginpage', ['login', 'loginpage'], ['loginpage']],
  ['nothing here', ['zzz'], []],
  ['as-is [x] \\ -', ['[x]', '\\', '-'], ['-', '[x]', '\\', '-']],
  ['anything', [], []],
  ['anything', [''], []],
] as [string, string[], string[]][])
  test(`marks ${words.join(' ')} in ${text}`, () => {
    assert.deepEqual(hits(text, words), want);
    assert.equal(parts(text, words).join(''), text);
  });

test('a field takes its own words and the plain ones', () => {
  const marks = [{ field: '', text: 'a' }, { field: 'title', text: 'b' }, { field: 'goal', text: 'c' }];
  assert.deepEqual(wordsFor(marks, 'title'), ['a', 'b']);
  assert.deepEqual(wordsFor(undefined, 'title'), []);
});
