import { test } from 'node:test';
import assert from 'node:assert/strict';
import { wordsFor } from '../../../../../mod/builtin/jaira-cockpit/hooks/words.ts';
import { pageWords, pickLang } from './words.ts';

test('the page speaks the cockpit’s words in every language, and adds only its own', () => {
  for (const language of ['English', 'Deutsch', 'Русский']) {
    const page = pageWords(language) as unknown as Record<string, unknown>;
    const cockpit = wordsFor(language) as unknown as Record<string, unknown>;
    for (const [key, word] of Object.entries(cockpit)) assert.equal(page[key], word, `${language} ${key}`);
  }
});

test('German and Russian have every word of the page’s own', () => {
  const en = pageWords('en') as unknown as Record<string, unknown>;
  for (const language of ['de', 'ru']) {
    const other = pageWords(language) as unknown as Record<string, unknown>;
    assert.deepEqual(Object.keys(other).sort(), Object.keys(en).sort());
    for (const [key, word] of Object.entries(other)) if (typeof word === 'string') assert.notEqual(word, en[key], `${language} ${key}`);
  }
});

test('the switch beats the setting, and the setting the browser', () => {
  assert.equal(pickLang('ru', 'Deutsch', 'en-GB'), 'ru');
  assert.equal(pickLang('', 'Deutsch', 'ru-RU'), 'de');
  assert.equal(pickLang('', '', 'ru-RU'), 'ru');
  assert.equal(pickLang('', 'English', 'de-DE'), 'en');
});
