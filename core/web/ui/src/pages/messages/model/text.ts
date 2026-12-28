import type { Notice, Ref } from '@/entities/message';

export interface Piece { text: string; ref?: Ref }

// text with its code replaced, letter for letter, as withoutCode in
// core/inbox/mention.go does it: between two lines that start with the same fence,
// and between two backticks in one line.
function codeless(text: string): string {
  const lines = text.split('\n');
  const kinds = lines.map((l) => /^[ \t]*(```|~~~)`*[^`]*$/.exec(l)?.[1]);
  const blank = (s: string) => '\0'.repeat(s.length);
  let open: string | undefined;
  return lines.map((l, i) => {
    const kind = kinds[i];
    if (open) {
      if (kind !== open) return blank(l);
      open = undefined;
    } else if (kind && kinds.lastIndexOf(kind) > i) open = kind;
    else return l.replace(/`[^`]*`/g, blank);
    return l;
  }).join('\n');
}

// The person's name text has right after the @ at index at, the longest of them,
// as inbox.NamedPeople finds it: in any case, with its spaces, as whole words, and
// not after an @ inside a word. text is without its code and the @ of its URLs.
function personAt(text: string, at: number, refs: readonly Ref[]): Ref | undefined {
  if (text[at] !== '@' || /[\p{L}\p{N}\p{M}][_+%-]*$/u.test(text.slice(0, at))) return undefined;
  let best: Ref | undefined;
  for (const r of refs) {
    const end = at + 1 + r.name.length;
    if (!r.person || r.name.length <= (best?.name.length ?? 0)) continue;
    if (text.slice(at + 1, end).toLowerCase() !== r.name.toLowerCase()) continue;
    if (!/^(@|\.?[_-]*)[\p{L}\p{N}\p{M}]/u.test(text.slice(end))) best = r;
  }
  return best;
}

// A message cut where it names a ticket, a milestone or a person: the pieces
// together are the text again, letter for letter. The names of the first two are
// found as inbox.Mentions finds them; which of them mean something, refs says.
export function piecesOf(text: string, refs: readonly Ref[] = []): Piece[] {
  const out: Piece[] = [];
  const prose = codeless(text).replace(/:\/\/\S*/g, (url) => url.replaceAll('@', '\0'));
  let at = 0;
  for (const m of text.matchAll(/@([\p{L}\p{N}_.-]*)/gu)) {
    const word = m[1].replace(/\.+$/, '');
    const ref = refs.find((r) => !r.person && r.name === word) ?? personAt(prose, m.index, refs);
    if (!ref || m.index < at) continue;
    const { name } = ref;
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
