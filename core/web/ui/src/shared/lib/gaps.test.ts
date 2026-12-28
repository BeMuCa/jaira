import { test } from 'node:test';
import assert from 'node:assert/strict';
import { gapOf, gapsOf } from './gaps.ts';

test('each of the four classes is read from its head', () => {
  assert.deepEqual(gapOf('blocker: DoD 2 is broken'), { cls: 'blocker', text: 'DoD 2 is broken' });
  assert.deepEqual(gapOf('note: edge: add a guard'), { cls: 'edge', text: 'add a guard' });
  assert.deepEqual(gapOf('note: limit: only 1MB'), { cls: 'limit', text: 'only 1MB' });
  assert.deepEqual(gapOf('note: elsewhere: load.go:41'), { cls: 'elsewhere', text: 'load.go:41' });
});

test('case and spacing do not matter; fix-now stays in the text', () => {
  assert.equal(gapOf('Blocker : x').cls, 'blocker');
  assert.equal(gapOf('NOTE:   Limit: x').cls, 'limit');
  assert.equal(gapOf('note: edge: fix-now: close it').text, 'fix-now: close it');
});

test('an unmarked line is an edge, none is no gap, a class word alone keeps its text', () => {
  assert.equal(gapOf('the test covers 1MB').cls, 'edge');
  assert.equal(gapOf('none').cls, '');
  assert.equal(gapOf('blockers are bad').cls, 'edge'); // blocker followed by a letter is prose
  assert.equal(gapOf('blocker:').text, 'blocker:');
});

test('lines split on LF and CRLF, blank ones dropped', () => {
  assert.deepEqual(gapsOf('blocker: a\r\n\r\nnote: limit: b\n').map((g) => g.cls), ['blocker', 'limit']);
  assert.deepEqual(gapsOf(''), []);
});
