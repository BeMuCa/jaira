import type { BoardData, BoardTicket } from '@/entities/board';
import { fetchFull, handleOf, panel } from '@/entities/ticket';
import { say } from '@/shared/lib/toast.svelte';
import { noted, pushFailure } from '@/shared/lib/push';
import { postMove } from '../api/move';
import { merge, movedText, reread, rereads, retries, split, worthTelling, type Group, type MoveResult, type Pendings, type Values } from './moves';
import { draggable, lanesOf, questionsOf, versionsOf } from './select';

// What one move still has to say, and what it was asked for so far.
export interface Dialog {
  to: string;
  lane: string;
  // The lane each ticket was shown in, the question it showed and, without a
  // current file, its version; a retry names them again.
  from: Record<string, string>;
  shown: Record<string, string>;
  version: Record<string, string>;
  // Answered for a repo or board no longer on screen: to read, not to act on.
  stale: boolean;
  // Shown to the person since its last answer.
  seen: boolean;
  // Handle and title; a card gone from the board has none.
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
  // What the cards picked or dragged asked at that moment, and their versions.
  shown: {} as Record<string, string>,
  version: {} as Record<string, string>,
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

type Tickets = Record<string, BoardTicket[]>;

function look(tickets: Tickets, ids: string[]) {
  const open = panel.ticket ?? undefined;
  move.shown = questionsOf(tickets, ids, open);
  move.version = versionsOf(tickets, ids, open);
}

export function openPicker(tickets: Tickets, ids: string[]) {
  look(tickets, ids);
  move.picking = lanesOf(tickets, ids);
}

// Refreshing is held while a card is dragged, so the board cannot change under
// the pointer. Ending twice is nothing: drop, dragend and unmount all call it.
export function beginDrag(from: Record<string, string>, tickets: Tickets) {
  look(tickets, Object.keys(from));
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
  const { going, left } = split(from, lanesOf(data.tickets, Object.keys(from)), to, draggable(data, move.pending));
  const why = 'Not moved: the board changed meanwhile';
  if (!going.length) {
    // Asked to go elsewhere, yet none may: a move of it is out, or it left.
    if (left.length) say(`${why} (${left.map(handleOf).join(', ')})`);
    return;
  }
  const names: Record<string, string> = {};
  for (const t of Object.values(data.tickets).flat()) if (t.id in from) names[t.id] = `${t.handle} ${t.title}`;
  // Those left out are answered already, so the dialog opens and names them.
  const results = left.map((id) => ({ id, moved: false, error: why }));
  const d: Dialog = $state({ to, lane: lane.name, from, shown: { ...move.shown }, version: { ...move.version }, stale: false, seen: false, names, results, asked: {}, values: {}, pushError: '', failed: '', busy: false });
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
  const answered: MoveResult[] = [];
  for (const g of groups) for (const id of g.ids) move.pending[id] = { to: d.to, seen: 0 };
  for (const g of groups) {
    let results: MoveResult[];
    try {
      const answer = await noted(repo, () => postMove(repo, { ...g.body, ids: g.ids, to: d.to, from: Object.fromEntries(g.ids.map((id) => [id, d.from[id]])), shown: Object.fromEntries(g.ids.map((id) => [id, d.shown[id]])), version: Object.fromEntries(g.ids.flatMap((id) => (d.version[id] ? [[id, d.version[id]]] : []))) }));
      results = answer.results;
      d.pushError = pushFailure(answer) || d.pushError;
    } catch (e) {
      // A retry that never arrived keeps the refusals, to be tried again.
      d.failed = (e as Error).message;
      results = d.results.some((r) => g.ids.includes(r.id)) ? [] : g.ids.map((id) => ({ id, moved: false, error: d.failed }));
    }
    // After a switch the other groups are still sent and every answer is still
    // kept for the person; only the overlay is not this board's any more.
    for (const id of gen === generation ? g.ids : []) {
      const updated = results.find((r) => r.id === id && r.moved)?.ticket?.updated_at;
      if (updated) move.pending[id] = { to: d.to, at: updated, seen: 0 };
      else delete move.pending[id];
    }
    answered.push(...results);
    for (const r of results) {
      const i = d.results.findIndex((x) => x.id === r.id);
      if (i < 0) d.results.push(r);
      else d.results[i] = merge(d.results[i], r);
    }
  }
  // Before the buttons are back, so the next press names what is there now.
  await Promise.all(rereads(answered).map((id) => fetchFull(repo, id).then((t) => {
    const version = t['on-ref-only'] || t['behind-ref'] ? t.version : undefined;
    const i = d.results.findIndex((r) => r.id === id);
    d.results[i] = reread(d.results[i], d.version[id], version);
    if (version) d.version[id] = version;
    else delete d.version[id];
  }, () => {})));
  d.busy = false;
  d.stale = gen !== generation;
  d.seen = false;
  if (!worthTelling(d.results, d.pushError) && !d.failed) {
    close(d);
    const text = movedText(answered, d.lane, handleOf);
    if (text) say(text);
  }
  else if (!move.dialogs.includes(d)) move.dialogs.push(d);
  at?.refresh();
}
