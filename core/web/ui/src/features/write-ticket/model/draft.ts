import { emptyTicket } from './ticket.ts';
import type { Draft, NewTicket, TicketForm } from './types';

export const newDraft = (id: string): Draft => ({ id, ticket: emptyTicket() });

const isText = (v: unknown): v is string => typeof v === 'string';
const areTexts = (v: unknown): v is string[] => Array.isArray(v) && v.every(isText);

// What the browser keeps of a draft, undefined where nothing was typed.
export function keptAs({ id, ticket: t }: Draft): string | undefined {
  const isEmpty = [t.title, t.goal, t.context, t.assignee, ...t.dod].every((x) => x.trim() === '') && t.tags.length === 0;
  return isEmpty ? undefined : JSON.stringify({ id, ticket: t });
}

// The draft kept, or a new one under id: an older page, or a person, may have
// left anything there.
export function draftFrom(kept: string | null, id: string): Draft {
  try {
    const d = JSON.parse(kept ?? '') as Draft;
    const { title, goal, context, dod, tags, assignee } = d.ticket;
    if ([d.id, title, goal, context, assignee].every(isText) && areTexts(dod) && dod.length > 0 && areTexts(tags)) {
      return { id: d.id, ticket: { title, goal, context, dod, tags, assignee } };
    }
  } catch { /* nothing kept, or nothing that can be read */ }
  return newDraft(id);
}

// The draft in the browser's store, which every tab of the project shares. A tab
// writes only what changed in it, and takes over what another one wrote: so no
// tab puts its older copy over the text typed elsewhere.
export function keeper(key: string, store: () => Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>) {
  // What this tab last read or wrote there.
  let known: string | null = null;
  return {
    // What another tab, or this page before a reload, left there; undefined
    // where nothing is new. A browser that stores nothing has nothing new.
    news(): { kept: string | null } | undefined {
      try {
        const kept = store().getItem(key);
        if (kept === known) return undefined;
        known = kept;
        return { kept };
      } catch { return undefined; }
    },
    keep(d: Draft) {
      const text = keptAs(d) ?? null;
      if (text === known) return;
      try {
        if (text === null) store().removeItem(key);
        else store().setItem(key, text);
        known = text;
      } catch { /* the form then lasts as long as the page is open */ }
    },
  };
}

// The ticket without what the form does not offer (any more): the person would
// not see it, and send it all the same.
export function offeredOnly(t: NewTicket, form: TicketForm): NewTicket {
  return { ...t, tags: t.tags.filter((x) => form.tags.includes(x)), assignee: form.people.includes(t.assignee) ? t.assignee : '' };
}
