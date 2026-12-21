// "Show on board" puts the milestone into the board filter the way the
// terminal's b does (setFilterTerm): the milestone: condition is replaced, every
// other condition stays as typed. A label is a kebab name, or <name>-<ID> for
// twins, so it needs no quoting.
function terms(filter: string): string[] {
  const out: string[] = [];
  let cur = '';
  let quoted = false;
  for (const ch of filter) {
    if (ch === '"') quoted = !quoted;
    if (!quoted && /\s/.test(ch)) {
      if (cur) out.push(cur);
      cur = '';
    } else cur += ch;
  }
  if (cur) out.push(cur);
  // "key:" then a space is one term whose value follows, as the terminal reads it.
  const joined: string[] = [];
  for (const t of out) {
    if (joined.length && joined[joined.length - 1].endsWith(':')) joined[joined.length - 1] += ' ' + t;
    else joined.push(t);
  }
  return joined;
}

export function withMilestone(filter: string, label: string): string {
  const rest = terms(filter).filter((t) => !/^milestone:/i.test(t));
  return [...rest, `milestone:${label}`].join(' ');
}
