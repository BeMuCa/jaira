import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Grid } from '@/entities/milestone';
import {
  BH, BW, CELL_X, CELL_Y, LANE_GAP, PAD_X, PAD_Y, arrowPath, picture, settle,
  step, targetKey, targets, type Box, type Dir, type Target,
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

test('a chain runs left to right: x from the row, y from the column', () => {
  const g: Grid = {
    bubbles: [b('a', 0, 0, 0), b('b', 0, 0, 1, 'a')],
    lanes: [{ top: 'a', col: 0, width: 1 }],
    arrows: [{ from: 'a', to: 'b', extra: false }],
  };
  const p = picture(g);
  assert.deepEqual(p.boxes.a, { x: PAD_X, y: PAD_Y, w: BW, h: BH });
  assert.deepEqual(p.boxes.b, { x: PAD_X + CELL_X, y: PAD_Y, w: BW, h: BH });
  assert.equal(p.far.x, PAD_X);
  assert.equal(p.far.y, PAD_Y + CELL_Y + LANE_GAP);
});

test('swimlanes are stacked with a line between them, and everything fits the canvas', () => {
  const p = picture(two);
  assert.equal(p.boxes.c.y, PAD_Y + CELL_Y);
  assert.equal(p.boxes.d.y, PAD_Y + 2 * CELL_Y + LANE_GAP);
  assert.equal(p.far.y, PAD_Y + 3 * CELL_Y + 2 * LANE_GAP);
  assert.equal(p.lines.length, 1);
  assert.ok(p.lines[0] > p.boxes.c.y + BH && p.lines[0] < p.boxes.d.y);
  for (const t of targets(two, p, { kind: 'bubble', id: 'b' })) {
    assert.ok(t.box.x >= 0 && t.box.x + t.box.w <= p.width, targetKey(t.target) + ' within the width');
    assert.ok(t.box.y >= 0 && t.box.y + t.box.h <= p.height, targetKey(t.target) + ' within the height');
  }
});

test('every leaf offers Next to its right, the selected one with a parent a sibling below it', () => {
  const p = picture(two);
  const plus = (id: string) => targets(two, p, { kind: 'bubble', id }).map((t) => targetKey(t.target)).filter((s) => !s.startsWith('bubble')).sort();
  const next = ['below:b', 'below:c', 'below:d', 'far:'];
  assert.deepEqual(plus('a'), next); // a top has no sibling [+], a parent no Next
  assert.deepEqual(plus('b'), [...next, 'right:b'].sort());
  assert.deepEqual(plus('d'), next);
  const at = targets(two, p, { kind: 'bubble', id: 'b' });
  const box = (key: string) => at.find((t) => targetKey(t.target) === key)!.box;
  assert.ok(box('below:b').x > p.boxes.b.x + BW);
  assert.equal(box('below:b').y + box('below:b').h / 2, p.boxes.b.y + BH / 2);
  assert.ok(box('right:b').y > p.boxes.b.y + BH && box('right:b').y + box('right:b').h < p.boxes.c.y);
  assert.equal(box('right:b').x + box('right:b').w / 2, p.boxes.b.x + BW / 2);
});

test('the cursor settles on what exists', () => {
  assert.deepEqual(settle(two, { kind: 'bubble', id: 'gone' }), { kind: 'bubble', id: 'a' });
  assert.deepEqual(settle(two, { kind: 'right', id: 'a' }), { kind: 'bubble', id: 'a' });
  assert.deepEqual(settle(two, { kind: 'below', id: 'a' }), { kind: 'bubble', id: 'a' });
  assert.deepEqual(settle(two, { kind: 'right', id: 'b' }), { kind: 'right', id: 'b' });
  assert.deepEqual(settle(two, { kind: 'far', id: '' }), { kind: 'far', id: '' });
});

test('the parent arrow runs right and bends once in the gap before the child', () => {
  const p = picture(two);
  const [from, to] = [p.boxes.a, p.boxes.c];
  assert.equal(
    arrowPath(p, { from: 'a', to: 'c', extra: false }),
    `M${from.x + BW + 6} ${from.y + BH / 2}H${to.x - 24}V${to.y + BH / 2}H${to.x - 6}`,
  );
  assert.equal(arrowPath(p, { from: 'a', to: 'nope', extra: true }), '');
});

// The points a path of M, H and V passes, one per pixel.
function points(d: string): [number, number][] {
  const out: [number, number][] = [];
  let [x, y] = [0, 0];
  for (const [, cmd, args] of d.matchAll(/([A-Z])([^A-Z]*)/g)) {
    assert.ok('MHV'.includes(cmd), 'a path command the sampler does not know: ' + d);
    const n = args.trim().split(/[ ,]+/).map(Number);
    const [tx, ty] = cmd === 'M' ? [n[0], n[1]] : cmd === 'H' ? [n[0], y] : [x, n[0]];
    const steps = cmd === 'M' ? 1 : Math.max(1, Math.ceil(Math.abs(tx - x) + Math.abs(ty - y)));
    for (let i = 1; i <= steps; i++) out.push([x + ((tx - x) * i) / steps, y + ((ty - y) * i) / steps]);
    [x, y] = [tx, ty];
  }
  return out;
}

test('no arrow between any two milestones touches a box or a [+], or leaves the picture', () => {
  // Every cell of two swimlanes taken, so there is a box wherever one can be; a
  // parent off the grid, so every box offers Next and, selected, a sibling [+].
  const bubbles = [0, 1, 2, 3].flatMap((row) => [0, 1, 2, 3].map((col) => b(`${col}-${row}`, col >> 1, col, row, 'off')));
  const full: Grid = { bubbles, lanes: [{ top: '0-0', col: 0, width: 2 }, { top: '2-0', col: 2, width: 2 }], arrows: [] };
  const p = picture(full);
  const taken = new Map<string, Box>();
  for (const s of bubbles) {
    for (const t of targets(full, p, { kind: 'bubble', id: s.id })) taken.set(targetKey(t.target), t.box);
  }
  assert.equal(taken.size, 3 * bubbles.length + 1);
  const inside = ([x, y]: [number, number], r: Box) => x >= r.x && x <= r.x + r.w && y >= r.y && y <= r.y + r.h;
  for (const from of bubbles) {
    for (const to of bubbles) {
      if (from === to) continue;
      const d = arrowPath(p, { from: from.id, to: to.id, extra: true });
      const pts = points(d);
      const name = `${from.id} to ${to.id}: ${d}`;
      for (const [key, r] of taken) assert.ok(!pts.some((at) => inside(at, r)), `on ${key}, ${name}`);
      assert.ok(pts.every(([x, y]) => x >= 0 && x <= p.width && y >= 0 && y <= p.height), 'outside, ' + name);
      const [x, y] = pts[pts.length - 1];
      const box = p.boxes[to.id];
      assert.ok(x === box.x - 6 && y > box.y && y < box.y + BH, 'ends at the target, ' + name);
    }
  }
});

test('a join that skips a milestone on its line runs below the boxes', () => {
  const g: Grid = { bubbles: [b('a', 0, 0, 0), b('b', 0, 0, 1, 'a'), b('c', 0, 0, 2, 'b')], lanes: [{ top: 'a', col: 0, width: 1 }], arrows: [] };
  const p = picture(g);
  const under = points(arrowPath(p, { from: 'a', to: 'c', extra: true })).filter(([x]) => x > p.boxes.b.x && x < p.boxes.b.x + BW);
  assert.ok(under.length > 0 && under.every(([, y]) => y > p.boxes.b.y + BH && y < p.height));
});

const bubble = (id: string): Target => ({ kind: 'bubble', id });
const press = (g: Grid, from: Target, dir: Dir) => step(targets(g, picture(g), from), from, dir);

test('arrow keys follow the picture: right to the successor, down to the sibling or the next swimlane', () => {
  assert.deepEqual(press(two, bubble('a'), 'right'), bubble('b'));
  assert.deepEqual(press(two, bubble('b'), 'left'), bubble('a'));
  assert.deepEqual(press(two, bubble('b'), 'right'), { kind: 'below', id: 'b' }, 'right of a leaf is its Next');
  assert.deepEqual(press(two, bubble('b'), 'down'), { kind: 'right', id: 'b' }, 'under the selected box is its sibling [+]');
  assert.deepEqual(press(two, { kind: 'right', id: 'b' }, 'down'), bubble('c'));
  assert.deepEqual(press(two, bubble('c'), 'up'), bubble('b'));
  assert.deepEqual(press(two, bubble('a'), 'down'), bubble('d'), 'down from a top is the next swimlane');
  assert.deepEqual(press(two, bubble('d'), 'down'), { kind: 'far', id: '' });
  assert.deepEqual(press(two, bubble('a'), 'up'), bubble('a'), 'up on the first line stays');
  assert.deepEqual(press(two, bubble('a'), 'left'), bubble('a'), 'left from a top stays');
  assert.deepEqual(press(two, bubble('d'), 'left'), bubble('d'), 'the wider far [+] under it is not left of it');
  assert.deepEqual(press(two, { kind: 'far', id: '' }, 'up'), bubble('d'));
});

test('the arrow keys reach every box and every [+]', () => {
  const seen = new Map<string, Target>();
  const todo: Target[] = [settle(two, null)];
  while (todo.length) {
    const from = todo.pop()!;
    if (seen.has(targetKey(from))) continue;
    seen.set(targetKey(from), from);
    for (const dir of ['left', 'right', 'up', 'down'] as const) todo.push(press(two, from, dir));
  }
  assert.deepEqual([...seen.keys()].sort(), [
    'below:b', 'below:c', 'below:d', 'bubble:a', 'bubble:b', 'bubble:c', 'bubble:d', 'far:', 'right:b', 'right:c',
  ]);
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
