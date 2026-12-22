import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { setTerm, splitTerm } from './filterterm.ts';

// The table Go's core/filter runs too, so page and server cannot drift.
const table = JSON.parse(readFileSync(new URL('../../../../../filter/testdata/terms.json', import.meta.url), 'utf8'));

for (const c of table.split)
  test(`split: ${c.name}`, () => assert.deepEqual(splitTerm(c.filter, c.key), { rest: c.rest, values: c.values }));
for (const c of table.set)
  test(`set: ${c.name}`, () => assert.equal(setTerm(c.filter, c.key, c.values), c.out));
