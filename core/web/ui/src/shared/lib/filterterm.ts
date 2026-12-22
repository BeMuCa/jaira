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

export function splitTerm(filter: string, key: string): { rest: string[]; values: string[] } {
  const rest: string[] = [];
  const values: string[] = [];
  for (const term of terms(filter)) {
    const at = term.indexOf(':');
    if (at < 0 || term.slice(0, at).toLowerCase() !== key) {
      rest.push(term);
      continue;
    }
    for (let v of splitOutsideQuotes(term.slice(at + 1), /,/)) {
      v = v.replaceAll('"', '').trim();
      if (v) values.push(v.toLowerCase());
    }
  }
  return { rest, values };
}

// Put key's condition into filter with values as its alternatives, or take it
// out when there are none; every other condition stays as typed.
export function setTerm(filter: string, key: string, values: string[]): string {
  const { rest } = splitTerm(filter, key);
  const quoted = values.map((v) => (/[\s,]/.test(v) ? `"${v}"` : v));
  if (quoted.length) {
    // Before a last condition still waiting for its value or its closing
    // quote, which would take anything behind it as its own.
    const last = rest.at(-1) ?? '';
    const open = last.endsWith(':') || last.split('"').length % 2 === 0;
    rest.splice(rest.length - (open ? 1 : 0), 0, `${key}:${quoted.join(',')}`);
  }
  return rest.join(' ');
}
