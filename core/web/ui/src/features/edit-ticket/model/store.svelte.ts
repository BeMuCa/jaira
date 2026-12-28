// The one draft store of the page, made reactive: every change bumps rev, and
// a reader of draftOf or draftsOf is told. It lives as long as the page, so a
// closed panel or another ticket keeps what was typed.
import { handleOf, putPanel } from '@/entities/ticket';
import { send, server, type Answer } from '../api/write';
import { createDrafts, message, type Draft } from './drafts';
import { pushFailure, watchSends, type Recorded } from '@/shared/lib/push';
import { restoredText } from './restore';
import { say, type ToastAction } from '@/shared/lib/toast.svelte';
import { moveNote, notePush, noteQueue, noteRecorded, queuedOf } from './notices';

let rev = $state(0);

// What the last write of a ticket had to say beside succeeding.
const notices = $state<Record<string, string>>({});
// Writes that could not be queued, per ticket and milestone (noteQueue).
const queued = $state<Record<string, string>>({});
// What its last move still had to say; not about the push, so only that ticket's
// next write replaces it.
const moved = $state<Record<string, string>>({});
// Why the last button of a ticket was refused.
const refusals = $state<Record<string, string>>({});
const under = $state<Record<string, boolean>>({});

const at = (repo: string, id: string) => `${repo}/${id}`;

// The writes sent, and per repo and ID the last one that spoke for it.
let sends = 0;
const spoke: Record<string, number> = {};
// Called as a write is sent; what it returns files that write's answer
// (noteRecorded, which says what under is). Every writer of the page goes
// through it.
function sending(repo: string, under?: string) {
  const n = ++sends;
  return (a: Recorded) => noteRecorded(queued, spoke, repo, n, a, under);
}
watchSends(sending);

// What an answer says about the push.
function sent(repo: string, id: string, t: { push_error?: string; not_queued?: string }) {
  notePush(notices, repo, id, pushFailure(t));
}

function landed(repo: string, t: Answer) {
  sent(repo, t.id, t);
  moved[at(repo, t.id)] = moveNote(t);
  putPanel(repo, t);
}

// Where the page shows why a write failed: the panel its ticket's, the Delete
// dialog its own. Returns the way out, for an $effect.
const onScreen = new Set<string>();
export function showing(repo: string, id: string, only: '' | 'delete' = '') {
  const k = `${at(repo, id)}/${only}`;
  onScreen.add(k);
  return () => void onScreen.delete(k);
}

// What did not happen, by the button's name or the typed text's key.
const LOST: Record<string, string> = {
  accept: 'not accepted', 'new/answer': 'answer not sent', 'new/give-back': 'not given back', 'new/reject': 'not rejected',
  delete: 'not deleted', logbook: 'not filed away', archive: 'not archived', restore: 'not restored',
  'new/follow-up:open': 'follow-up not saved',
};

// A failure whose reason is not on screen is told in a toast that stays.
function tellLost(repo: string, id: string, name: string, why: string) {
  if (onScreen.has(`${at(repo, id)}/${name === 'delete' ? 'delete' : ''}`)) return;
  say(`${handleOf(id)} ${LOST[name] ?? 'change not saved'}: ${why}`, [], true);
}

// The lane picked for an answer or a Give back stays with the typed text: a
// closed dialog or another ticket loses neither. It was picked for one question:
// another one in its place starts afresh, and so does a text that is gone:
// discarded, emptied by hand or sent.
const lanes = $state<Record<string, { lane: string; question: string }>>({});
export const pickedLane = (repo: string, id: string, name: string, question: string) => {
  const p = lanes[`${at(repo, id)}/${name}`];
  return p?.question === question ? p.lane : undefined;
};
export const pickLane = (repo: string, id: string, name: string, question: string, lane: string) =>
  (lanes[`${at(repo, id)}/${name}`] = { lane, question });
const forgetLane = (repo: string, id: string, name: string) => delete lanes[`${at(repo, id)}/${name}`];

export const drafts = createDrafts(server, () => rev++, (repo, t, written) => (written ? landed : putPanel)(repo, t), tellLost, forgetLane);

export function draftOf(repo: string, id: string, key: string): Draft | undefined {
  void rev;
  const d = drafts.get(repo, id, key);
  return d && { ...d };
}

export function draftsOf(repo: string, id: string): Draft[] {
  void rev;
  return drafts.list(repo, id).map((d) => ({ ...d }));
}

// A button's write: in the ticket's line behind the saves, its refusal kept
// beside the button, a second press while it runs ignored. quiet: the caller
// tells the refusal itself.
export async function act(repo: string, id: string, name: string, fn: () => Promise<Answer | { push_error?: string; not_queued?: string }>, quiet = false): Promise<boolean> {
  const k = `${at(repo, id)}/${name}`;
  if (under[k]) return false;
  under[k] = true;
  delete refusals[k];
  try {
    await drafts.run(repo, id, async () => {
      const t = await fn();
      // A delete or an epic answers without the ticket, yet its push counts.
      if ('version' in t) landed(repo, t);
      else sent(repo, id, t);
    });
    return true;
  } catch (e) {
    refusals[k] = message(e);
    if (!quiet) tellLost(repo, id, name, refusals[k]);
    return false;
  } finally {
    under[k] = false;
  }
}

// A button that posts to the ticket. repo and id are the ones at the click: the
// write runs in line, maybe after another ticket is open.
export const post = (repo: string, id: string, name: string, path: string, body?: unknown) =>
  act(repo, id, name, () => send(repo, id, 'POST', path, body));

// The toast after tickets left the board, with the way back.
export function offerRestore(repo: string, tickets: { id: string; handle: string }[], text: string, before: ToastAction[] = []) {
  say(text, [...before, { label: 'Restore', run: () => void restore(repo, tickets) }]);
}

// One ticket after the other: the server restores one at a time.
async function restore(repo: string, tickets: { id: string; handle: string }[]) {
  const back: typeof tickets = [];
  const stayed: { handle: string; why: string }[] = [];
  for (const t of tickets) {
    if (await act(repo, t.id, 'restore', () => send(repo, t.id, 'POST', '/restore'), true)) back.push(t);
    else stayed.push({ handle: t.handle, why: refusalOf(repo, t.id, 'restore') || 'a restore of it is already running' });
  }
  // Read after the loop: a later push sends the whole queue and ends a warning.
  const warnings = back.flatMap((t) => [noticeOf(repo, t.id), ...unqueuedOf(repo, t.id).map(([, m]) => m)]).filter(Boolean);
  say(restoredText(back.map((t) => t.handle), stayed, warnings), [], stayed.length + warnings.length > 0);
}

export const busyOf = (repo: string, id: string, name: string) => !!under[`${at(repo, id)}/${name}`];
export const refusalOf = (repo: string, id: string, name: string) => refusals[`${at(repo, id)}/${name}`] ?? '';
export const noticeOf = (repo: string, id: string) => [moved[at(repo, id)], notices[at(repo, id)]].filter(Boolean).join(' ');

export const unqueuedOf = (repo: string, id: string) => queuedOf(queued, repo, id);
export const dismissUnqueued = (repo: string, id: string, milestone: string) => noteQueue(queued, repo, id, milestone);

// Typed text does not survive the page: ask before it is left.
window.addEventListener('beforeunload', (e) => {
  if (drafts.any()) e.preventDefault();
});
