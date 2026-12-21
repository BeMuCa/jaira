import type { BoardData } from '@/entities/board';
import { postMove } from '../api/move';
import { retries, worthTelling, type MoveResult, type Pendings, type Values } from './moves';
import { draggable } from './select';

// What one move still has to say, and what it was asked for so far.
export interface Dialog {
  to: string;
  lane: string;
  names: Record<string, string>;
  results: MoveResult[];
  asked: Record<string, string[]>;
  values: Values;
  pushError: string;
  failed: string;
  busy: boolean;
}

export const move = $state({
  picked: [] as string[],
  // The range of a Shift-click starts here.
  anchor: '',
  // The ids of the drag under way.
  dragging: null as string[] | null,
  pending: {} as Pendings,
  dialogs: [] as Dialog[],
  // The ids the lane picker is open for.
  picking: null as string[] | null,
});

interface Board {
  repo: string;
  board: string;
  hold: (on: boolean) => void;
  refresh: () => void;
}

let at: Board | null = null;
let generation = 0;

// The page says which board is on screen. Another repo or board drops the
// selection, the overlay and the dialogs: none of them belong to it.
export function scope(next: Board) {
  const same = at && at.repo === next.repo && at.board === next.board;
  if (!same) {
    endDrag();
    generation++;
    Object.assign(move, { picked: [], anchor: '', pending: {}, dialogs: [], picking: null });
  }
  at = next;
}

// Refreshing is held while a card is dragged, so the board cannot change under
// the pointer. Ending twice is nothing: drop, dragend and unmount all call it.
export function beginDrag(ids: string[]) {
  move.dragging = ids;
  at?.hold(true);
}

export function endDrag() {
  if (!move.dragging) return;
  move.dragging = null;
  at?.hold(false);
}

export async function moveTo(data: BoardData, ids: string[], to: string) {
  const lane = data.lanes.find((l) => l.id === to);
  if (!lane || lane.unknown) return;
  const here = new Set((data.tickets[to] ?? []).map((t) => t.id));
  const free = draggable(data, move.pending);
  const going = ids.filter((id) => free.has(id) && !here.has(id));
  if (!going.length) return;
  const names: Record<string, string> = {};
  for (const t of Object.values(data.tickets).flat()) if (going.includes(t.id)) names[t.id] = `${t.handle} ${t.title}`;
  const d: Dialog = $state({ to, lane: lane.name, names, results: [], asked: {}, values: {}, pushError: '', failed: '', busy: false });
  await send(d, [{ ids: going, body: {} }], true);
}

export function retry(d: Dialog, force: boolean) {
  const groups = retries(d.results, d.asked, d.values, force);
  if (groups.length && !d.busy) void send(d, groups, false);
}

export function close(d: Dialog) {
  move.dialogs = move.dialogs.filter((x) => x !== d);
}

async function send(d: Dialog, groups: { ids: string[]; body: Record<string, string | boolean> }[], first: boolean) {
  if (!at) return;
  const { repo } = at;
  const gen = generation;
  d.busy = true;
  d.failed = '';
  d.pushError = '';
  for (const g of groups) for (const id of g.ids) move.pending[id] = { to: d.to, seen: 0 };
  for (const g of groups) {
    let results: MoveResult[];
    try {
      const answer = await postMove(repo, { ...g.body, ids: g.ids, to: d.to });
      results = answer.results;
      d.pushError = answer.push_error ?? d.pushError;
    } catch (e) {
      // A retry that never arrived keeps the refusals, to be tried again.
      d.failed = (e as Error).message;
      results = first ? g.ids.map((id) => ({ id, moved: false, error: d.failed })) : [];
    }
    // The board was switched meanwhile: the other groups were still asked for
    // and are still sent, but none of the answers is this page's any more.
    if (gen !== generation) continue;
    for (const id of g.ids) {
      const updated = results.find((r) => r.id === id && r.moved)?.ticket?.updated_at;
      if (updated) move.pending[id] = { to: d.to, at: updated, seen: 0 };
      else delete move.pending[id];
    }
    for (const r of results) {
      const i = d.results.findIndex((x) => x.id === r.id);
      if (i < 0) d.results.push(r);
      else d.results[i] = r;
    }
  }
  if (gen !== generation) return;
  d.busy = false;
  if (!worthTelling(d.results, d.pushError) && !d.failed) close(d);
  else if (!move.dialogs.includes(d)) move.dialogs.push(d);
  at?.refresh();
}
