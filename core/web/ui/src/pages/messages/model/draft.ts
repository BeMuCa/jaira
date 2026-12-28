import type { Line, Person } from '@/entities/message';

// What is written to one person and not sent. tried is the last press of Send: its
// number, its text, and how many messages of that text there were before it.
export interface Draft { text: string; tried?: { id: string; text: string; before: number } }

type Store = Pick<Storage, 'getItem' | 'setItem' | 'removeItem'>;

// The drafts of a project in the browser's store, each under the person it is
// for and nowhere else: whatever conversation is open, a text cannot change to
// another one. gone holds them where the browser stores nothing.
export function draftsOf(project: string, store: () => Store) {
  const gone = new Map<string, string>();
  const keyOf = (person: string) => `jaira-chat:${project}:${person}`;
  const raw = (key: string): string | null => {
    try { return gone.get(key) ?? store().getItem(key); } catch { return gone.get(key) ?? null; }
  };
  function read(person: string): Draft {
    try {
      const { text, tried } = JSON.parse(raw(keyOf(person)) ?? '') as Draft;
      if (typeof text === 'string') return typeof tried?.id === 'string' && typeof tried.text === 'string' && typeof tried.before === 'number' ? { text, tried } : { text };
    } catch { /* nothing kept, or nothing that can be read */ }
    return { text: '' };
  }
  function keep(person: string, d: Draft) {
    const key = keyOf(person);
    gone.delete(key);
    try {
      if (d.text === '') store().removeItem(key);
      else store().setItem(key, JSON.stringify(d));
    } catch { gone.set(key, JSON.stringify(d)); }
  }
  return {
    keyOf, read, keep,
    // Takes over what was written to this person under another of their names.
    adopt({ id, was = [] }: Person) {
      for (const old of was) {
        const { text } = read(old);
        if (text === '') continue;
        keep(id, { text: [read(id).text, text].filter((x) => x !== '').join('\n') });
        keep(old, { text: '' });
      }
    },
    // The text went out: it goes, unless something else was typed since.
    sent(person: string, text: string) {
      if (read(person).text === text) keep(person, { text: '' });
    },
  };
}
export type Drafts = ReturnType<typeof draftsOf>;

// jaira cleans what it shows, so only the words are compared.
const words = (s: string) => s.split(/\s+/).filter(Boolean).join(' ');
export const sentAlready = (text: string, lines: readonly Line[]) => lines.filter((l) => l.out && words(l.text) === words(text)).length;

// The press that sends d. The same text pressed again keeps its number, by which
// jaira sends it once.
export const pressOf = (d: Draft, lines: readonly Line[], newId: () => string): NonNullable<Draft['tried']> =>
  d.tried?.text === d.text ? d.tried : { id: newId(), text: d.text, before: sentAlready(d.text, lines) };

// Whether the text of d went out although nobody heard so: the answer was lost, or
// the page was reloaded meanwhile.
export const hasArrived = (d: Draft, lines: readonly Line[]) => d.tried !== undefined && d.tried.text === d.text && sentAlready(d.text, lines) > d.tried.before;
