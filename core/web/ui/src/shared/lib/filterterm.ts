// The two things the page does to a filter itself: read one key's values out
// of it and write them back. What matches is the server's (core/filter); these
// follow its Split and Set, and both run core/filter/testdata/terms.json.

// Cut s at every character sep matches outside double quotes, keeping the
// quotes on the parts and dropping empty ones.
function splitOutsideQuotes(s: string, sep: RegExp): string[] {
  const out: string[] = [];
  let cur = '';
  let quoted = false;
  for (const ch of s) {
    if (ch === '"') quoted = !quoted;
    if (!quoted && sep.test(ch)) {
      if (cur) out.push(cur);
      cur = '';
    } else cur += ch;
  }
  if (cur) out.push(cur);
  return out;
}

// "key:" then a space is one term whose value follows.
function terms(filter: string): string[] {
  const out: string[] = [];
  for (const t of splitOutsideQuotes(filter, /\s/)) {
    if (out.length && out[out.length - 1].endsWith(':')) out[out.length - 1] += ' ' + t;
    else out.push(t);
  }
  return out;
}

const bare = (s: string) => s.replaceAll('"', '').trim();

export function splitTerm(filter: string, key: string): { rest: string[]; values: string[] } {
  const rest: string[] = [];
  const values: string[] = [];
  for (const term of terms(filter)) {
    const at = term.indexOf(':');
    if (at < 0 || term.slice(0, at).toLowerCase() !== key) {
      rest.push(term);
      continue;
    }
    for (const v of splitOutsideQuotes(term.slice(at + 1), /,/).map(bare)) if (v) values.push(v.toLowerCase());
  }
  return { rest, values };
}

// Quoted where bare it would not stay one value: a blank or a comma splits it,
// a closing colon takes the next word as its own. A double quote cannot be part
// of a value (the server drops them all), and one left in would open a quote.
const quote = (value: string) => {
  const v = bare(value);
  return /[\s,]|:$/.test(v) ? `"${v}"` : v;
};

const openQuote = (term: string) => term.split('"').length % 2 === 0;

// Put key's condition into filter with values as its alternatives, or take it
// out when there are none; every other condition stays as typed.
export function setTerm(filter: string, key: string, values: string[]): string {
  const { rest } = splitTerm(filter, key);
  const quoted = values.map(quote);
  if (quoted.length) {
    // Before a last condition still waiting for its value or its closing
    // quote, which would take anything behind it as its own.
    const last = rest.at(-1) ?? '';
    const open = last.endsWith(':') || openQuote(last);
    rest.splice(rest.length - (open ? 1 : 0), 0, `${key}:${quoted.join(',')}`);
  }
  return rest.join(' ');
}

// The keys core/filter's matchField knows; any other "a:b" is a word. Held
// equal to it by core/filter/testdata/terms.json.
export const KNOWN = ['id', 'ticket', 'title', 'goal', 'context', 'assignee', 'user', 'tag', 'tags', 'milestone', 'epic', 'lane', 'status', 'body'];

// One term, taken apart: a known key's values as typed, or a word.
function parse(term: string) {
  const at = term.indexOf(':');
  const key = at < 0 ? '' : term.slice(0, at).toLowerCase();
  return KNOWN.includes(key)
    ? { key, head: term.slice(0, at + 1), parts: splitOutsideQuotes(term.slice(at + 1), /,/) }
    : { key: '', head: '', parts: [term] };
}

// What makes two conditions one: the same key and value, whatever the case.
export const conditionId = (key: string, value: string) => `${key}\0${bare(value).toLowerCase()}`;

// Add value as one more alternative to the last term of key; every other term
// stays as typed. setTerm, which merges, only writes a key the filter lacks.
export function addValue(filter: string, key: string, value: string): string {
  const all = terms(filter);
  const i = all.map((t) => parse(t).key).lastIndexOf(key);
  if (i < 0) return setTerm(filter, key, [value]);
  const { head, parts } = parse(all[i]);
  // Before a value still open, which would take the new one as its own; a
  // space after the colon would then stand behind the comma and split the term.
  if (openQuote(all[i])) parts.splice(-1, 1, quote(value), parts[parts.length - 1].trimStart());
  else parts.push(quote(value));
  all[i] = head + parts.join(',');
  return all.join(' ');
}

// Every condition the filter holds, one per chip, and the filter without it.
// Unlike setTerm it never merges terms: "tag:a tag:b" asks for both.
export function conditions(filter: string): { id: string; key: string; value: string; without: string }[] {
  const all = terms(filter);
  const found = new Map<string, { key: string; value: string }>();
  for (const { key, parts } of all.map(parse))
    for (const value of parts.map(bare)) {
      const id = conditionId(key, value);
      if (value && !found.has(id)) found.set(id, { key, value });
    }
  return [...found].map(([id, c]) => {
    const rest = all.flatMap((term, i) => {
      const { key, head, parts } = parse(term);
      const left = parts.filter((p) => conditionId(key, p) !== id);
      if (left.length === parts.length) return [term];
      if (!left.some(bare)) return [];
      // A value ending in a colon, blanks behind it or not, would take the
      // next word as its own.
      const last = bare(left[left.length - 1]);
      if (i < all.length - 1 && last.endsWith(':')) left[left.length - 1] = `"${last}"`;
      return [head + left.join(',')];
    });
    return { id, ...c, without: rest.join(' ') };
  });
}
