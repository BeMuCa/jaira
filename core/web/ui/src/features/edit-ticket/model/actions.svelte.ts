// The writes that decide about a ticket: accept, answer, give back, reject,
// delete. Each names the lane the person was shown (from), and none goes while
// typed text would be left behind.
import { panel, putPanel, type FullTicket } from '@/entities/ticket';
import { say } from '@/shared/lib/toast.svelte';
import { carried } from '../api/seen';
import { send, server } from '../api/write';
import { keyOf, norm } from './drafts';
import { answerNote } from './panel';
import { act, drafts, unqueuedOf } from './store.svelte';

export const ANSWER = keyOf({ kind: 'new', name: 'answer' });
const GIVE_BACK = keyOf({ kind: 'new', name: 'give-back' });
const REJECT = keyOf({ kind: 'new', name: 'reject' });

// What the person began a decision on: the ticket's version when they pressed
// Accept, opened the dialog or typed the first character of an answer.
export interface Seen { version?: string }

// The write names that version, carried over this page's own writes. A refused
// decision reads the ticket again and, where the panel shows it, takes that as
// seen: the next press is made on what the page shows then.
// '' with DELETE is the ticket itself.
async function decide(repo: string, id: string, path: '/move' | '/notes' | '/reject' | '/archive' | '/logbook' | '', body: object, seen: Seen, method = 'POST') {
  try {
    return await send(repo, id, method, path, { ...body, version: carried(repo, id, seen.version ?? '') });
  } catch (e) {
    if ((e as { status?: number }).status === 409) {
      const now = await server.read(repo, id).catch(() => undefined);
      if (now && panel.repo === repo && panel.ticket?.id === id) {
        putPanel(repo, now);
        seen.version = now.version;
      }
    }
    throw e;
  }
}

// File away and Archive: repo, t and the version seen are the ones at the click.
export const closing = (repo: string, t: { id: string; status: string; version: string }, name: 'logbook' | 'archive') => {
  const [id, from, seen] = [t.id, t.status, { version: t.version }];
  return act(repo, id, name, () => {
    drafts.requireSaved(repo, id);
    return decide(repo, id, `/${name}`, { from }, seen);
  });
};

// The toast of a move, said only once the write landed. t is the ticket at the
// click: the one on screen may be another, or gone, by then.
const told = async (t: FullTicket, to: string, sent: Promise<boolean>) => {
  const said = `${t.handle} moved to ${t.panel.lanes.find((l) => l.id === to)?.name ?? to}`;
  const ok = await sent;
  if (ok) say(said);
  return ok;
};

// confirm are the criteria ticked in the Accept dialog, and from, shown and
// seen what it opened on; without one, what the panel shows at the click.
export function accept(
  repo: string, t: FullTicket, confirm: { n: number; text: string }[] = [],
  from = t.status, shown = t.question, seen: Seen = { version: t.version },
) {
  return told(t, t.panel.accept_to, act(repo, t.id, 'accept', () => {
    drafts.requireSaved(repo, t.id);
    return decide(repo, t.id, '/move', { to: t.panel.accept_to, from, shown, confirm }, seen);
  }));
}

// The answer is one write: the move carries the note and empties the question it
// answers. A lane the ticket stays in moves nothing, so there the note is posted
// by itself, and not twice when an answer was lost on its way back.
export function sendAnswer(repo: string, t: FullTicket, to: string) {
  const { id, status: from, question } = t;
  const sent = drafts.submit(repo, id, ANSWER, async (text) => {
    drafts.requireSaved(repo, id, ANSWER);
    const note = answerNote(text, question);
    const seen = drafts.get(repo, id, ANSWER)!;
    if (to !== from) return decide(repo, id, '/move', { to, from, note, answers: question }, seen);
    const cur = await server.read(repo, id);
    const last = cur.panel.notes.at(-1)?.text;
    if (cur.question !== question && last && norm(last).trim() === note) return cur;
    return decide(repo, id, '/notes', { text: note, from, answers: question }, seen);
  });
  return to === from ? sent : told(t, to, sent);
}

export function giveBack(repo: string, t: FullTicket, to: string, from: string, shown: string, seen: Seen) {
  const { id } = t;
  return told(t, to, drafts.submit(repo, id, GIVE_BACK, (note) => {
    drafts.requireSaved(repo, id, GIVE_BACK);
    return decide(repo, id, '/move', { to, from, note, shown }, seen);
  }));
}

export const reject = (repo: string, t: FullTicket, from: string, seen: Seen) =>
  drafts.submit(repo, t.id, REJECT, (why) => {
    drafts.requireSaved(repo, t.id, REJECT);
    return decide(repo, t.id, '/reject', { why, from }, seen);
  });

// gone: the ticket left the page with it. A delete that could not be queued
// leaves the ticket on its ref: the panel stays and says why.
export async function remove(repo: string, id: string, from: string, confirm: string, seen: Seen) {
  const ok = await act(repo, id, 'delete', () => decide(repo, id, '', { confirm, from }, seen, 'DELETE'));
  if (!ok) return { ok, gone: false };
  for (const d of drafts.list(repo, id)) drafts.discard(repo, id, d.key);
  return { ok, gone: !unqueuedOf(repo, id).some(([milestone]) => !milestone) };
}
