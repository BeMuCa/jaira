// What the filter asked for, marked in a card's text. The words come from the
// server (Board.marks); the page never parses the filter for them.
export interface Mark {
  field: string; // '' is anywhere, else title, goal, id or assignee
  text: string;
}

export const wordsFor = (marks: Mark[] | undefined, field: string) =>
  (marks ?? []).filter((m) => m.field === '' || m.field === field).map((m) => m.text);

// text cut at every occurrence of a word, ignoring case: the odd parts are the
// hits. The parts joined are always the text, so marking never alters it.
export function parts(text: string, words: string[]): string[] {
  const escaped = words
    .filter(Boolean)
    .sort((a, b) => b.length - a.length)
    .map((w) => w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'));
  return escaped.length ? text.split(new RegExp(`(${escaped.join('|')})`, 'giu')) : [text];
}
