import type { Notice, Ref } from '@/entities/message';

export interface Piece { text: string; ref?: Ref }

// A message cut where it names a ticket or a milestone: the pieces together are
// the text again, letter for letter. The names are found as inbox.Mentions finds
// them; which of them mean something, refs says.
export function piecesOf(text: string, refs: readonly Ref[] = []): Piece[] {
  const out: Piece[] = [];
  let at = 0;
  for (const m of text.matchAll(/@([\p{L}\p{N}_.-]+)/gu)) {
    const name = m[1].replace(/\.+$/, '');
    const ref = refs.find((r) => r.name === name);
    if (!ref) continue;
    if (m.index > at) out.push({ text: text.slice(at, m.index) });
    at = m.index + 1 + name.length;
    out.push({ text: text.slice(m.index, at), ref });
  }
  if (at < text.length) out.push({ text: text.slice(at) });
  return out;
}

// The notices under their headings, in the order they come.
export function sectionsOf(notices: readonly Notice[]): { title: string; notices: Notice[] }[] {
  const out: { title: string; notices: Notice[] }[] = [];
  for (const n of notices) {
    const last = out.at(-1);
    if (last?.title === n.section) last.notices.push(n);
    else out.push({ title: n.section, notices: [n] });
  }
  return out;
}
