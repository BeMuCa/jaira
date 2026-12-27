// The writes that decide about a ticket: accept, answer, give back, reject,
// delete. Each names the lane the person was shown (from), and none goes while
// typed text would be left behind.
import { loadPanel, panel, type FullTicket } from '@/entities/ticket';
import { say } from '@/shared/lib/toast.svelte';
import { send, server } from '../api/write';
import { keyOf, norm } from './drafts';
import { answerNote } from './panel';
import { act, drafts, unqueuedOf } from './store.svelte';

export const ANSWER = keyOf({ kind: 'new', name: 'answer' });
const GIVE_BACK = keyOf({ kind: 'new', name: 'give-back' });
const REJECT = keyOf({ kind: 'new', name: 'reject' });

// A decision on a ticket with no current file here names the version the page
// holds when the write goes, so a save queued ahead of it does not refuse it.
function held(t: FullTicket) {
  const now = panel.ticket?.id === t.id ? panel.ticket : t;
  return now['on-ref-only'] || now['behind-ref'] ? { version: now.version } : {};
}

// A refused decision reads the ticket again: the next press is made on what the
// page shows then.
function decide(repo: string, id: string, path: '/move' | '/notes' | '/reject', body: object) {
  return send(repo, id, 'POST', path, body).catch((e) => {
    if ((e as { status?: number }).status === 409 && panel.repo === repo && panel.ticket?.id === id) void loadPanel(repo, panel.id);
    throw e;
  });
}

// Accept, File away and Archive: repo and id are the ones at the click.
export const closing = (repo: string, id: string, name: string, path: string, body?: unknown) =>
  act(repo, id, name, () => {
    drafts.requireSaved(repo, id);
    return send(repo, id, 'POST', path, body);
  });

// The toast of a move, said only once the write landed. t is the ticket at the
// click: the one on screen may be another, or gone, by then.
const told = async (t: FullTicket, to: string, sent: Promise<boolean>) => {
  const said = `${t.handle} moved to ${t.panel.lanes.find((l) => l.id === to)?.name ?? to}`;
  const ok = await sent;
  if (ok) say(said);
  return ok;
};

export const accept = (repo: string, t: FullTicket) =>
  told(t, t.panel.accept_to, act(repo, t.id, 'accept', () => {
    drafts.requireSaved(repo, t.id);
    return decide(repo, t.id, '/move', { to: t.panel.accept_to, from: t.status, shown: t.question, ...held(t) });
  }));

// The answer is one write: the move carries the note and empties the question it
// answers. A lane the ticket stays in moves nothing, so there the note is posted
// by itself, and not twice when an answer was lost on its way back.
export function sendAnswer(repo: string, t: FullTicket, to: string) {
  const { id, status: from, question } = t;
  const sent = drafts.submit(repo, id, ANSWER, async (text) => {
    drafts.requireSaved(repo, id, ANSWER);
    const note = answerNote(text, question);
    if (to !== from) return decide(repo, id, '/move', { to, from, note, answers: question, ...held(t) });
    const cur = await server.read(repo, id);
    const last = cur.panel.notes.at(-1)?.text;
    if (cur.question !== question && last && norm(last).trim() === note) return cur;
    return decide(repo, id, '/notes', { text: note, from, answers: question, ...held(t) });
  });
  return to === from ? sent : told(t, to, sent);
}

export function giveBack(repo: string, t: FullTicket, to: string, from: string, shown: string) {
  const { id } = t;
  return told(t, to, drafts.submit(repo, id, GIVE_BACK, (note) => {
    drafts.requireSaved(repo, id, GIVE_BACK);
    return decide(repo, id, '/move', { to, from, note, shown, ...held(t) });
  }));
}

export const reject = (repo: string, t: FullTicket, from: string) =>
  drafts.submit(repo, t.id, REJECT, (why) => {
    drafts.requireSaved(repo, t.id, REJECT);
    return decide(repo, t.id, '/reject', { why, from, ...held(t) });
  });

// gone: the ticket left the page with it. A delete that could not be queued
// leaves the ticket on its ref: the panel stays and says why.
export async function remove(repo: string, id: string, from: string, confirm: string) {
  const ok = await act(repo, id, 'delete', () => send(repo, id, 'DELETE', '', { confirm, from }));
  if (!ok) return { ok, gone: false };
  for (const d of drafts.list(repo, id)) drafts.discard(repo, id, d.key);
  return { ok, gone: !unqueuedOf(repo, id).some(([milestone]) => !milestone) };
}
