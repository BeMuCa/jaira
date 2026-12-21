import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Grid } from '@/entities/milestone';
import {
  BH, BW, CELL_H, CELL_W, LANE_GAP, PAD_X, PAD_Y, PLUS, arrowPath, filledCells, fillWidth, picture, settle, shortName,
  step, targetKey, targets,
} from './geometry.ts';

const b = (id: string, lane: number, col: number, row: number, parent = '') => ({ id, lane, col, row, parent });
const empty: Grid = { bubbles: [], lanes: [], arrows: [] };
// lane 0: a with children b, c; lane 1: d
const two: Grid = {
  bubbles: [b('a', 0, 0, 0), b('b', 0, 0, 1, 'a'), b('c', 0, 1, 1, 'a'), b('d', 1, 2, 0)],
  lanes: [{ top: 'a', col: 0, width: 2 }, { top: 'd', col: 2, width: 1 }],
  arrows: [{ from: 'a', to: 'b', extra: false }, { from: 'a', to: 'c', extra: false }],
};

test('an empty roadmap has the far [+] and nothing else', () => {
  const p = picture(empty);
  const list = targets(empty, p, null);
  assert.equal(list.length, 1);
  assert.deepEqual(list[0].target, { kind: 'far', id: '' });
  assert.equal(list[0].box.x, PAD_X);
  assert.deepEqual(settle(empty, null), { kind: 'far', id: '' });
});

test('one lane is a column of rows under its top', () => {
  const g: Grid = {
    bubbles: [b('a', 0, 0, 0), b('b', 0, 0, 1, 'a')],
    lanes: [{ top: 'a', col: 0, width: 1 }],
    arrows: [{ from: 'a', to: 'b', extra: false }],
  };
  const p = picture(g);
  assert.deepEqual(p.boxes.a, { x: PAD_X, y: PAD_Y, w: BW, h: BH });
  assert.equal(p.boxes.b.y, PAD_Y + CELL_H);
  assert.equal(p.boxes.b.x, PAD_X);
  assert.equal(p.far.x, PAD_X + CELL_W + LANE_GAP);
});

test('lanes are spaced apart and columns are absolute across them', () => {
  const p = picture(two);
  assert.equal(p.boxes.c.x, PAD_X + CELL_W);
  assert.equal(p.boxes.d.x, PAD_X + 2 * CELL_W + LANE_GAP);
  assert.equal(p.far.x, PAD_X + 3 * CELL_W + 2 * LANE_GAP);
  assert.ok(p.width > p.far.x + PLUS);
});

test('only the selected bubble offers [+], right with a parent, below without children', () => {
  const p = picture(two);
  const kinds = (id: string) => targets(two, p, { kind: 'bubble', id }).map((t) => t.target.kind + ':' + t.target.id).filter((s) => !s.startsWith('bubble'));
  assert.deepEqual(kinds('a'), ['far:']); // a top has no right [+], a parent no below [+]
  assert.deepEqual(kinds('b'), ['right:b', 'below:b', 'far:']);
  assert.deepEqual(kinds('d'), ['below:d', 'far:']);
});

test('the cursor settles on what exists', () => {
  assert.deepEqual(settle(two, { kind: 'bubble', id: 'gone' }), { kind: 'bubble', id: 'a' });
  assert.deepEqual(settle(two, { kind: 'right', id: 'a' }), { kind: 'bubble', id: 'a' });
  assert.deepEqual(settle(two, { kind: 'below', id: 'a' }), { kind: 'bubble', id: 'a' });
  assert.deepEqual(settle(two, { kind: 'right', id: 'b' }), { kind: 'right', id: 'b' });
  assert.deepEqual(settle(two, { kind: 'far', id: '' }), { kind: 'far', id: '' });
});

test('arrows: the parent arrow is an elbow, an extra one a curve, across lanes too', () => {
  const p = picture(two);
  const sx = p.boxes.a.x + BW / 2;
  assert.equal(arrowPath(p, { from: 'a', to: 'c', extra: false }), `M${sx} ${PAD_Y + BH}V${PAD_Y + BH + 24}H${p.boxes.c.x + BW / 2}V${p.boxes.c.y}`);
  const cross = arrowPath(p, { from: 'c', to: 'd', extra: true });
  assert.match(cross, /^M\d+ \d+C/);
  assert.equal(arrowPath(p, { from: 'a', to: 'nope', extra: true }), '');
});

test('the fill follows the terminal rule', () => {
  assert.equal(filledCells(0, 0), 0);
  assert.equal(filledCells(0, 5), 0);
  assert.equal(filledCells(5, 5), 14);
  assert.equal(filledCells(1, 40), 1, 'one of forty is never empty');
  assert.equal(filledCells(39, 40), 13, 'all but one is never full');
  assert.equal(filledCells(1, 2), 7);
  assert.equal(fillWidth(5, 5, 140), 140);
  assert.equal(fillWidth(0, 0, 140), 0);
});

test('arrow keys steer to the nearest target in that direction', () => {
  const p = picture(two);
  const list = targets(two, p, { kind: 'bubble', id: 'a' });
  const at = (id: string) => ({ kind: 'bubble' as const, id });
  assert.deepEqual(step(list, at('a'), 'down'), at('b'));
  assert.deepEqual(step(list, at('b'), 'right'), at('c'));
  assert.deepEqual(step(list, at('c'), 'right'), at('d'));
  assert.deepEqual(step(list, at('a'), 'up'), at('a'), 'up on the top row stays');
  assert.deepEqual(step(list, at('d'), 'right'), { kind: 'far', id: '' });
});

test('a long name is cut and says so, a short one is whole', () => {
  assert.equal(shortName('q4'), 'q4');
  assert.equal(shortName('x'.repeat(40)), 'x'.repeat(17) + '…');
});

// One cursor: the page focuses the element named by targetKey(sel) after every
// arrow, so Enter on the focused element acts on the highlighted one. That holds
// only if each reachable target has a key of its own.
test('every target the arrows reach has its own DOM key, and the cursor stays on it', () => {
  let sel = settle(two, null);
  const seen = new Set<string>();
  for (const dir of ['down', 'right', 'down', 'left', 'up', 'right'] as const) {
    const list = targets(two, picture(two), sel);
    const keys = list.map((l) => targetKey(l.target));
    assert.equal(new Set(keys).size, keys.length);
    sel = step(list, sel, dir);
    assert.ok(keys.includes(targetKey(sel)), `${dir} leaves the cursor on an element that exists`);
    seen.add(targetKey(sel));
  }
  assert.ok(seen.size > 2);
  assert.notEqual(targetKey({ kind: 'bubble', id: 'a' }), targetKey({ kind: 'below', id: 'a' }));
});
