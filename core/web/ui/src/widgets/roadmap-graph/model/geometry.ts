import type { Arrow, Bubble, Grid } from '@/entities/milestone';

// The roadmap picture. The server arranges the milestones on a grid
// (milestone.Layout, which the terminal's L view reads as well); everything
// here only maps grid cells to pixels, as the terminal maps them to terminal
// cells, so the two cannot draw different graphs. All of it is pure.
export const BW = 168; // a bubble
export const BH = 56;
export const CELL_W = 212; // a grid column: the bubble and the gap after it
export const CELL_H = 104; // a grid row: the bubble and the arrows' room
export const LANE_GAP = 36; // extra room between swimlanes
export const PAD_X = 28;
export const PAD_Y = 28;
export const PLUS = 28; // a [+] button
export const FAR_ROOM = 120; // right of the last lane, for the far [+]
export const FILL_CELLS = 14; // the terminal's bubble is 14 cells wide inside its border

export interface Box {
  x: number;
  y: number;
  w: number;
  h: number;
}

export interface Pictured {
  width: number;
  height: number;
  boxes: Record<string, Box>; // a bubble's, by milestone id
  far: Box; // where the far [+] stands
}

export function picture(grid: Grid): Pictured {
  const boxes: Record<string, Box> = {};
  let cols = 0;
  let rows = 1;
  for (const l of grid.lanes) cols = Math.max(cols, l.col + l.width);
  for (const b of grid.bubbles) {
    boxes[b.id] = { x: PAD_X + b.col * CELL_W + b.lane * LANE_GAP, y: PAD_Y + b.row * CELL_H, w: BW, h: BH };
    rows = Math.max(rows, b.row + 1);
  }
  const farX = PAD_X + cols * CELL_W + grid.lanes.length * LANE_GAP;
  return {
    width: farX + FAR_ROOM,
    height: PAD_Y * 2 + (rows - 1) * CELL_H + BH,
    boxes,
    far: { x: farX, y: PAD_Y + (BH - PLUS) / 2, w: PLUS, h: PLUS },
  };
}

// What the cursor rests on: a bubble, or one of the [+] targets. A [+] is named
// after the bubble it belongs to, so it survives a reload as the bubble does.
export type Kind = 'bubble' | 'right' | 'below' | 'far';
export interface Target {
  kind: Kind;
  id: string; // the bubble, or the bubble a [+] belongs to; '' for the far one
}
export interface Placed {
  target: Target;
  box: Box;
}

const hasChild = (grid: Grid, id: string) => grid.bubbles.some((b) => b.parent === id);
const bubbleOf = (grid: Grid, id: string): Bubble | undefined => grid.bubbles.find((b) => b.id === id);

// The cursor on something that exists: a bubble taken off elsewhere hands it to
// the first bubble (or the far [+] of an empty roadmap), and a [+] its bubble
// no longer offers hands it back to the bubble.
export function settle(grid: Grid, sel: Target | null): Target {
  if (sel?.kind === 'far') return sel;
  const b = sel && bubbleOf(grid, sel.id);
  if (!sel || !b) return grid.bubbles.length ? { kind: 'bubble', id: grid.bubbles[0].id } : { kind: 'far', id: '' };
  if ((sel.kind === 'right' && b.parent === '') || (sel.kind === 'below' && hasChild(grid, b.id))) {
    return { kind: 'bubble', id: b.id };
  }
  return sel;
}

// Every target the cursor can reach. Only the selected bubble offers its [+]:
// right of a bubble there is one when it has a parent (a sibling of a swimlane
// top is a swimlane of its own, which the far [+] makes), and below it one when
// it has no children (a further successor is a sibling of the children).
export function targets(grid: Grid, p: Pictured, sel: Target | null): Placed[] {
  const out: Placed[] = grid.bubbles.map((b) => ({ target: { kind: 'bubble', id: b.id }, box: p.boxes[b.id] }));
  const owner = sel && sel.kind !== 'far' ? bubbleOf(grid, sel.id) : undefined;
  if (owner) {
    const at = p.boxes[owner.id];
    if (owner.parent !== '') {
      out.push({
        target: { kind: 'right', id: owner.id },
        box: { x: at.x + BW + 8, y: at.y + (BH - PLUS) / 2, w: PLUS, h: PLUS },
      });
    }
    if (!hasChild(grid, owner.id)) {
      out.push({
        target: { kind: 'below', id: owner.id },
        box: { x: at.x + (BW - PLUS) / 2, y: at.y + BH + 10, w: PLUS, h: PLUS },
      });
    }
  }
  out.push({ target: { kind: 'far', id: '' }, box: p.far });
  return out;
}

// The one name of a target for the DOM: the graph writes it on the element, the
// page looks the selected element up by it, so focus and selection are one cursor.
export const targetKey = (t: Target) => `${t.kind}:${t.id}`;

export const same = (a: Target | null, b: Target | null) => !!a && !!b && a.kind === b.kind && a.id === b.id;

export type Dir = 'left' | 'right' | 'up' | 'down';

// The nearest target in a direction: of those whose centre lies that way, the
// one closest along it, the distance across counting double, so down reaches
// what is under the cursor before what is merely lower somewhere else.
// Distances are in grid steps, a column and a row weighing the same.
export function step(list: Placed[], from: Target, dir: Dir): Target {
  const cur = list.find((t) => same(t.target, from));
  if (!cur) return from;
  const cx = cur.box.x + cur.box.w / 2;
  const cy = cur.box.y + cur.box.h / 2;
  let best = from;
  let bestScore = Infinity;
  for (const t of list) {
    if (same(t.target, from)) continue;
    const dx = (t.box.x + t.box.w / 2 - cx) / CELL_W;
    const dy = (t.box.y + t.box.h / 2 - cy) / CELL_H;
    const [along, across] =
      dir === 'right' ? [dx, dy] : dir === 'left' ? [-dx, dy] : dir === 'down' ? [dy, dx] : [-dy, dx];
    if (along <= 0) continue;
    const score = along + 2 * Math.abs(across);
    if (score < bestScore) {
      best = t.target;
      bestScore = score;
    }
  }
  return best;
}

// What a [+] puts: the slot the server's placement rule takes. A bubble itself
// is not one.
export const slotOf = (t: Target) => (t.kind === 'bubble' ? null : t.kind);

// An arrow runs from the bottom of a predecessor to the top of its successor.
// The parent arrow is an elbow (a parent always stands one row above its
// child); an extra one, which can join any two bubbles, is a curve that enters
// a little left of the middle so it never lands on the parent arrow's end.
export function arrowPath(p: Pictured, a: Arrow): string {
  const from = p.boxes[a.from];
  const to = p.boxes[a.to];
  if (!from || !to) return '';
  const sx = from.x + from.w / 2;
  const sy = from.y + from.h;
  if (!a.extra) {
    const tx = to.x + to.w / 2;
    const mid = Math.round((sy + to.y) / 2);
    return `M${sx} ${sy}V${mid}H${tx}V${to.y}`;
  }
  const tx = to.x + to.w / 2 - 28;
  const lift = Math.max(40, Math.abs(to.y - sy) / 2);
  return `M${sx} ${sy}C${sx} ${sy + lift} ${tx} ${to.y - lift} ${tx} ${to.y}`;
}

// How many of a bubble's inner cells are filled for done of total, the
// terminal's rule (filledCells in internal/tui/layerdraw.go): halfway work
// never looks untouched or finished — one ticket done of forty is one cell, and
// one open ticket of forty leaves one cell empty.
export function filledCells(done: number, total: number): number {
  if (total <= 0) return 0;
  let n = Math.round((FILL_CELLS * done) / total);
  if (done > 0 && done < total) n = Math.min(Math.max(n, 1), FILL_CELLS - 1);
  return n;
}

// The width of the fill inside a bubble of this inner width.
export const fillWidth = (done: number, total: number, inner: number) =>
  (filledCells(done, total) / FILL_CELLS) * inner;

// Where a bubble's name is cut: a long one keeps its start and says so; the
// full name is on the bubble's label and in its detail.
export const NAME_MAX = 18;
export const shortName = (label: string) => {
  const chars = [...label];
  return chars.length > NAME_MAX ? chars.slice(0, NAME_MAX - 1).join('') + '…' : label;
};
