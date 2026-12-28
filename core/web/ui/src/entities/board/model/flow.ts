import type { TicketState } from './columns.ts';

// Fewer with many lanes, whose stages are narrow; the map's stage width follows.
export const markCap = (lanes: number) => (lanes > 10 ? 3 : 5);

// The flow map draws one mark per ticket, few enough to fit a stage: the rest
// is a number.
export function marks(states: TicketState[], lanes: number): { shown: TicketState[]; more: number } {
  const cap = markCap(lanes);
  return { shown: states.slice(0, cap), more: Math.max(0, states.length - cap) };
}

interface Span {
  left: number;
  width: number;
}

// The bar under the flow map: where the lanes between left and right of the
// board lie on the stages above them.
export function visibleRange(lanes: Span[], stages: Span[], left: number, right: number): { start: number; width: number } {
  if (!lanes.length || lanes.length !== stages.length) return { start: 0, width: 0 };
  const map = (x: number) => {
    const at = lanes.findIndex((l) => x <= l.left + l.width);
    const i = at < 0 ? lanes.length - 1 : at;
    const part = Math.min(1, Math.max(0, (x - lanes[i].left) / lanes[i].width));
    return stages[i].left + part * stages[i].width;
  };
  const start = map(left);
  return { start, width: Math.max(0, map(right) - start) };
}
