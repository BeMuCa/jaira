import { test } from 'node:test';
import assert from 'node:assert/strict';
import { TABS, tabOf } from './tab.ts';

test('the hash says the tab, and an address without one opens Epics', () => {
  for (const { tab } of TABS) assert.equal(tabOf(`#${tab}`), tab);
  for (const hash of ['', '#', '#overview', '#Tickets']) assert.equal(tabOf(hash), 'epics');
});
