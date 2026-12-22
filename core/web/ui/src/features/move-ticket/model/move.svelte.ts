import type { BoardData } from '@/entities/board';
import { pushFailure } from '@/shared/lib/push';
import { postMove } from '../api/move';
import { merge, retries, worthTelling, type Group, type MoveResult, type Pendings, type Values } from './moves';
import { draggable } from './select';

// What one move still has to say, and what it was asked for so far.
export interface Dialog {
  to: string;
  lane: string;
  // The lane each ticket was shown in; a retry names it again.
  from: Record<string, string>;
  // Answered for a repo or board no longer on screen: to read, not to act on.
  stale: boolean;
  // Shown to the person since its last answer.
  seen: boolean;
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
  // The drag under way: each card's lane when it began.
  dragging: null as Record<string, string> | null,
  pending: {} as Pendings,
  dialogs: [] as Dialog[],
  // The cards the lane picker is open for, each with its lane when m was pressed.
  picking: null as Record<string, string> | null,
});

interface Board {
  repo: string;
  board: string;
  hold: (on: boolean) => void;
  refresh: () => void;
}

// Told when a move is sent; what it returns is told the answer. The app says
// who shows what could not be queued.
type Recorded = { queued?: string[]; unqueued?: Record<string, string> };
let sending = (_repo: string) => (_a: Recorded) => {};
export const watchSends = (f: typeof sending) => (sending = f);

let at: Board | null = null;
let generation = 0;

// The page says which board is on screen. Another repo or board drops the
// selection, the overlay and the dialogs already seen: none of them belong to
// it. An answer nobody has read stays, with nothing to act on.
export function scope(next: Board) {
  const same = at && at.repo === next.repo && at.board === next.board;
  if (!same) {
    endDrag();
    generation++;
    const unread = move.dialogs.filter((d) => !d.seen);
    for (const d of unread) d.stale = true;
    Object.assign(move, { picked: [], anchor: '', pending: {}, dialogs: unread, picking: null });
  }
  at = next;
}

// Refreshing is held while a card is dragged, so the board cannot change under
// the pointer. Ending twice is nothing: drop, dragend and unmount all call it.
export function beginDrag(from: Record<string, string>) {
  move.dragging = from;
  at?.hold(true);
}

export function endDrag() {
  if (!move.dragging) return;
  move.dragging = null;
  at?.hold(false);
}

export async function moveTo(data: BoardData, from: Record<string, string>, to: string) {
  const lane = data.lanes.find((l) => l.id === to);
  if (!lane || lane.unknown) return;
  const free = draggable(data, move.pending);
  const going = Object.keys(from).filter((id) => free.has(id) && from[id] !== to);
  if (!going.length) return;
  const names: Record<string, string> = {};
  for (const t of Object.values(data.tickets).flat()) if (going.includes(t.id)) names[t.id] = `${t.handle} ${t.title}`;
  const d: Dialog = $state({ to, lane: lane.name, from, stale: false, seen: false, names, results: [], asked: {}, values: {}, pushError: '', failed: '', busy: false });
  await send(d, [{ ids: going, body: {} }]);
}

export function retry(d: Dialog, force: boolean) {
  const groups = retries(d.results, d.asked, d.values, force);
  if (groups.length && !d.busy) void send(d, groups);
}

export function close(d: Dialog) {
  move.dialogs = move.dialogs.filter((x) => x !== d);
}

async function send(d: Dialog, groups: Group[]) {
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
      const note = sending(repo);
      const answer = await postMove(repo, { ...g.body, ids: g.ids, to: d.to, from: Object.fromEntries(g.ids.map((id) => [id, d.from[id]])) });
      note(answer);
      results = answer.results;
      d.pushError = pushFailure(answer) || d.pushError;
    } catch (e) {
      // A retry that never arrived keeps the refusals, to be tried again.
      d.failed = (e as Error).message;
      results = d.results.length ? [] : g.ids.map((id) => ({ id, moved: false, error: d.failed }));
    }
    // After a switch the other groups are still sent and every answer is still
    // kept for the person; only the overlay is not this board's any more.
    for (const id of gen === generation ? g.ids : []) {
      const updated = results.find((r) => r.id === id && r.moved)?.ticket?.updated_at;
      if (updated) move.pending[id] = { to: d.to, at: updated, seen: 0 };
      else delete move.pending[id];
    }
    for (const r of results) {
      const i = d.results.findIndex((x) => x.id === r.id);
      if (i < 0) d.results.push(r);
      else d.results[i] = merge(d.results[i], r);
    }
  }
  d.busy = false;
  d.stale = gen !== generation;
  d.seen = false;
  if (!worthTelling(d.results, d.pushError) && !d.failed) close(d);
  else if (!move.dialogs.includes(d)) move.dialogs.push(d);
  at?.refresh();
}
