import { newId } from '../../../entities/phone/model/passkey.ts';
import { readSetting, writeSetting } from '../../../shared/lib/theme.ts';

// What was typed into Create ticket, one for each repository, kept until the
// ticket is made or the form is emptied. id is the number a phone signs it
// under, the same however it is edited, so that it makes one ticket. sent says
// that it went off and no answer came.
export interface Draft {
  id: string;
  title: string;
  goal: string;
  context: string;
  dod: string;
  assignee: string;
  tags: string[];
  epic: string;
  sent: boolean;
}

type Store = Parameters<typeof readSetting>[1];
const key = (repo: string) => `jaira.new-ticket:${repo}`;

export const fresh = (me: string): Draft =>
  ({ id: newId(), title: '', goal: '', context: '', dod: '', assignee: me, tags: [], epic: '', sent: false });

// tags: those the board has now.
export function readDraft(repo: string, me: string, tags: readonly string[], store?: Store): Draft {
  try {
    const d = JSON.parse(readSetting(key(repo), store) || 'null') as Draft;
    const texts = [d.id, d.title, d.goal, d.context, d.dod, d.assignee, d.epic];
    if (texts.every((t) => typeof t === 'string') && /^[0-9a-f]{32}$/.test(d.id) && Array.isArray(d.tags)) {
      return { ...d, tags: d.tags.filter((t) => tags.includes(t)), sent: d.sent === true };
    }
  } catch {
    // Unreadable, or nothing kept: a fresh one.
  }
  return fresh(me);
}

export const dropDraft = (repo: string, store?: Store) => writeSetting(key(repo), '', store);

// A form as it opened, or as it was emptied again.
export const isUntouched = (d: Draft, me: string) =>
  !d.title && !d.goal && !d.context && !d.dod && d.assignee === me && !d.tags.length && !d.epic;

// A form as it opened keeps nothing.
export function keepDraft(repo: string, d: Draft, me: string, store?: Store) {
  if (isUntouched(d, me)) dropDraft(repo, store);
  else writeSetting(key(repo), JSON.stringify(d), store);
}
