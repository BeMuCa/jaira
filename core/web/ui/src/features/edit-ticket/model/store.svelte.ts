// The one draft store of the page, made reactive: every change bumps rev, and
// a reader of draftOf or draftsOf is told. It lives as long as the page, so a
// closed panel or another ticket keeps what was typed.
import { putPanel } from '@/entities/ticket';
import { server, type Answer } from '../api/write';
import { createDrafts, type Draft } from './drafts';
import { notePush } from './notices';

let rev = $state(0);

// What the last write of a ticket had to say beside succeeding.
export const notices = $state<Record<string, string>>({});
// Why the last button of a ticket was refused.
export const refusals = $state<Record<string, string>>({});
export const under = $state<Record<string, boolean>>({});

const at = (repo: string, id: string) => `${repo}/${id}`;

export function landed(repo: string, t: Answer) {
  notePush(notices, repo, t.id, t.push_error);
  putPanel(repo, t);
}

export const drafts = createDrafts(server, () => rev++, landed);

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
// beside the button, a second press while it runs ignored.
export async function act(repo: string, id: string, name: string, fn: () => Promise<Answer | void>): Promise<boolean> {
  const k = `${at(repo, id)}/${name}`;
  if (under[k]) return false;
  under[k] = true;
  delete refusals[k];
  try {
    await drafts.run(repo, id, async () => {
      const t = await fn();
      // A removed ticket answers without one, yet its push counts.
      if (t?.version) landed(repo, t);
      else if (t) notePush(notices, repo, id, t.push_error);
    });
    return true;
  } catch (e) {
    refusals[k] = e instanceof Error ? e.message : String(e);
    return false;
  } finally {
    under[k] = false;
  }
}

export const refusalOf = (repo: string, id: string, name: string) => refusals[`${at(repo, id)}/${name}`] ?? '';
export const noticeOf = (repo: string, id: string) => notices[at(repo, id)] ?? '';

// Typed text does not survive the page: ask before it is left.
window.addEventListener('beforeunload', (e) => {
  if (drafts.any()) e.preventDefault();
});
