import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { addValue, conditionId, conditions, KNOWN, setTerm, splitTerm } from './filterterm.ts';

// The table Go's core/filter runs too, so page and server cannot drift.
const table = JSON.parse(readFileSync(new URL('../../../../../filter/testdata/terms.json', import.meta.url), 'utf8'));

for (const c of table.split)
  test(`split: ${c.name}`, () => assert.deepEqual(splitTerm(c.filter, c.key), { rest: c.rest, values: c.values }));
for (const c of table.set)
  test(`set: ${c.name}`, () => assert.equal(setTerm(c.filter, c.key, c.values), c.out));

test('the chips know the keys the server matches', () => assert.deepEqual(KNOWN, table.keys));

// Ticking a value: [name, filter, key, value, the filter after].
const added: [string, string, string, string, string][] = [
  ['two terms of one key stay two', 'tag:a tag:b', 'tag', 'c', 'tag:a tag:b,c'],
  ['the others stay as typed', 'Tag:UI,c  fix', 'tag', 'd', 'Tag:UI,c,d fix'],
  ['no term of the key yet', 'fix user:', 'tag', 'a', 'fix tag:a user:'],
  ['a name with a comma', 'user:sam', 'user', 'Doe, John', 'user:sam,"Doe, John"'],
  ['beside a name with a comma', 'user:"Doe, John"', 'user', 'sam', 'user:"Doe, John",sam'],
  ['a trailing comma', 'tag:a,', 'tag', 'b', 'tag:a,b'],
  ['an open quote stays open and last', 'x tag:a,"b c', 'tag', 'd', 'x tag:a,d,"b c'],
  ['an open quote behind a space after the colon', 'tag: "b c', 'tag', 'd', 'tag:d,"b c'],
  ['a key without a value', 'fix tag:', 'tag', 'a', 'fix tag:a'],
  ['a value ending in a colon may not take the next word', 'tag:a fix', 'tag', 'x:', 'tag:a,"x:" fix'],
  ['a name with double quotes is written without them', 'fix', 'user', 'Sam "Bob" Doe', 'fix user:"Sam Bob Doe"'],
  ['a single double quote may not open a quote', 'fix', 'tag', '5"', 'fix tag:5'],
];
for (const [name, filter, key, value, want] of added)
  test(`add: ${name}`, () => assert.equal(addValue(filter, key, value), want));

// One chip per entry: [key, value, the filter once that chip is removed].
const chips: [string, string, [string, string, string][]][] = [
  ['nothing', '  ', []],
  ['a word that reads like a chip is still another condition', 'tag:a "tag: a"', [['tag', 'a', '"tag: a"'], ['', 'tag: a', 'tag:a']]],
  ['several words', 'export  csv', [['', 'export', 'csv'], ['', 'csv', 'export']]],
  ['a quoted phrase', '"two words" tag:ui', [['', 'two words', 'tag:ui'], ['tag', 'ui', '"two words"']]],
  ['alternatives', 'user:a,b', [['user', 'a', 'user:b'], ['user', 'b', 'user:a']]],
  ['the last value takes the term out', 'fix tag:a,', [['', 'fix', 'tag:a,'], ['tag', 'a', 'fix']]],
  ['the same key three times stays "all"', 'tag:a tag:b tag:c', [['tag', 'a', 'tag:b tag:c'], ['tag', 'b', 'tag:a tag:c'], ['tag', 'c', 'tag:a tag:b']]],
  ['upper case stays as typed', 'Tag:UI Fix', [['tag', 'UI', 'Fix'], ['', 'Fix', 'Tag:UI']]],
  ['a name with a comma', 'user:"Doe, John",sam', [['user', 'Doe, John', 'user:sam'], ['user', 'sam', 'user:"Doe, John"']]],
  ['a key without a value', 'fix tag:', [['', 'fix', 'tag:']]],
  ['a key with its value after a space', 'tag: ui fix', [['tag', 'ui', 'fix'], ['', 'fix', 'tag: ui']]],
  ['an open quote', 'tag:ui user:"Doe John', [['tag', 'ui', 'user:"Doe John'], ['user', 'Doe John', 'tag:ui']]],
  ['epic and lane are keys', 'epic:"Magic Login" lane:todo', [['epic', 'Magic Login', 'lane:todo'], ['lane', 'todo', 'epic:"Magic Login"']]],
  ['an unknown key is a word', 'http:x tag:a', [['', 'http:x', 'tag:a'], ['tag', 'a', 'http:x']]],
  ['a word ending in a colon', 'fix: crash', [['', 'fix: crash', '']]],
  ['equal entries are one and go together', 'tag:a Tag:A,b a A', [['tag', 'a', 'Tag:b a A'], ['tag', 'b', 'tag:a Tag:A a A'], ['', 'a', 'tag:a Tag:A,b']]],
  ['what is left may not swallow the next word', 'title:x:,y fix', [['title', 'x:', 'title:y fix'], ['title', 'y', 'title:"x:" fix'], ['', 'fix', 'title:x:,y']]],
];
for (const [name, filter, want] of chips)
  test(`conditions: ${name}`, () => assert.deepEqual(conditions(filter).map((c) => [c.key, c.value, c.without]), want));

test('a value with double quotes is found again in the filter it was ticked into', () => {
  for (const value of ['Sam "Bob" Doe', '5"', '"x:"']) {
    const [held] = conditions(addValue('', 'user', value));
    assert.equal(held.id, conditionId('user', value), value);
  }
});

// Every way a value ending in a colon can stand before a comma, blanks included:
// removing one chip leaves exactly the others.
test('removing a chip never changes another condition beside a value ending in a colon', () => {
  const ends = ['x:', 'x: ', 'x:  ', ' x: ', 'user:x: '];
  const filters = ['Tag:', 'title:', 'tag: '].flatMap((head) =>
    ends.flatMap((v) => [`${head}${v},y aa`, `${head}y,${v},z aa`, `${head}${v},y,z tag:b`, `b ${head}y,${v},${v},z fix:`]),
  );
  filters.push('tag:a,",,"x:, user:', 'tag:a,x":" fix', 'tag:a,"x y": fix');
  for (const filter of filters) {
    const all = conditions(filter);
    for (const c of all)
      assert.deepEqual(
        conditions(c.without).map((o) => o.id),
        all.map((o) => o.id).filter((id) => id !== c.id),
        `${JSON.stringify(filter)} minus ${JSON.stringify(c.value)} gave ${JSON.stringify(c.without)}`,
      );
  }
});
