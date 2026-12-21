// Random runs of the new-ticket form against a ticket somebody else writes to.
// Every request may be preceded and followed by a CLI write, fail before it
// lands or lose its answer. DRAFT_RUNS=400000 runs it for longer, DRAFT_SEED
// picks another sequence.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { dirty, leave, noValues, PLACEHOLDER, save, type Api, type Draft } from './draft.ts';

const SEED = Number(process.env.DRAFT_SEED ?? 1);
const RUNS = Number(process.env.DRAFT_RUNS ?? 10000);

const FIELDS = ['goal', 'context', 'assignee'] as const;
type Field = (typeof FIELDS)[number];
const LINES = ['a', 'b', 'c', 'B'];
const TAGS = ['ui', 'api'];
const fresh = () => ({ own: { line: { has: [], sent: [], dropped: [], asked: [], told: [] }, tag: { has: [], sent: [], dropped: [], asked: [], told: [] } }, retired: [], basis: '' });
const TEMPLATE = '<A checkable statement, readable by someone who was not here>';

// mulberry32: the seed only ever has a constant added, so the draws do not
// fall into a short cycle.
let seed = SEED;
function random(n: number): number {
  seed = (seed + 0x6d2b79f5) | 0;
  let t = Math.imul(seed ^ (seed >>> 15), 1 | seed);
  t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
  return Math.floor((((t ^ (t >>> 14)) >>> 0) / 4294967296) * n);
}

const occurs = (list: string[], t: string) => list.filter((x) => x === t).length;
const typedLines = (dod: string) => dod.split('\n').filter(Boolean);
const typedTags = (tags: string) => tags.split(' ').filter(Boolean);

interface Line {
  text: string;
  state: string;
  theirs: boolean;
}

// The ticket as the server holds it, and what the person has seen of it.
function world(run: number) {
  // What the board's template presets on a new ticket.
  const preset = (text: string) => (random(5) ? '' : text);
  const fields: Record<Field, string> = { goal: preset('tpl goal'), context: preset('tpl context'), assignee: preset('Template Person') };
  const created = { ...fields };
  const theirs = new Set<Field>(); // fields last written by the CLI
  const presets = new Set<Field>(FIELDS.filter((k) => fields[k])); // and never written since
  const lines: Line[] = [{ text: TEMPLATE, state: 'todo', theirs: false }];
  // Lines and tags of the form the CLI took away, with how often each was typed then.
  const taken = { line: new Map<string, number>(), tag: new Map<string, number>() };
  // In a run that types one text twice, which copy was taken away has no answer,
  // so only the other runs check that nothing comes back.
  const twice = !random(4);
  const lost = new Set<string>(); // taken away by the CLI at any time
  const told = { line: new Set<string>(), tag: new Set<string>() };
  const approved = { line: new Set<string>(), tag: new Set<string>() }; // Save pressed after it was said
  const shown: Record<Field, Set<string>> = { goal: new Set(), context: new Set(), assignee: new Set() };
  const agreed: Record<Field, Set<string>> = { goal: new Set(), context: new Set(), assignee: new Set() };
  const log: string[] = [];
  let tags: string[] = random(5) ? [] : ['tpl-tag'];
  let version = 1;
  let writes = 0; // by the CLI
  let quiet = false; // nothing fails, nobody else writes
  let press = false;
  let gone = false;
  let n = 0;

  // Kept, not thrown: a throw inside a request reads to the form as a failed
  // request, and it would carry on.
  let broken = '';
  const check = (ok: boolean, what: string) => {
    if (!ok) broken ||= `${what} (seed ${SEED}, run ${run})\n  ${log.join('\n  ')}`;
  };
  const report = () => {
    if (broken) assert.fail(broken);
  };
  // The server answers an assignee by the person's name.
  const stored = (s: string) => (s === 'alias' ? 'Person' : s);

  // The CLI takes away a line or tag the form put there.
  function took(kind: 'line' | 'tag', text: string) {
    const typed = kind === 'line' ? typedLines(draft.typed.dod) : typedTags(draft.typed.tags);
    lost.add(text);
    // Unless the form had itself asked for it to be taken off, with no answer:
    // then nobody can tell whose removal it was.
    if (draft.own?.[kind].asked.includes(text)) taken[kind].delete(text);
    else taken[kind].set(text, occurs(typed, text));
    told[kind].delete(text);
    approved[kind].delete(text);
  }

  function cli() {
    if (quiet || random(12)) return;
    const own = lines.filter((l) => !l.theirs && l.state !== 'superseded' && !PLACEHOLDER.test(l.text));
    const line = own[random(own.length || 1)];
    const what = random(10);
    if (what < 3) {
      const k = FIELDS[what];
      fields[k] = random(4) ? `cli${n++}` : '';
      theirs.add(k);
      presets.delete(k);
      shown[k].clear(); // what was shown is history once the field is written again
      log.push(`CLI ${k}=${fields[k]}`);
    } else if (what === 3) {
      lines.push({ text: `theirs${n++}`, state: 'todo', theirs: true });
      log.push('CLI adds a line');
    } else if (what === 4 && line?.state === 'todo') {
      line.state = random(2) ? 'done' : 'doing';
      log.push(`CLI: ${line.text} is ${line.state}`);
    } else if (what === 5 && line) {
      line.state = 'superseded';
      took('line', line.text);
      log.push(`CLI retires ${line.text}`);
    } else if (what === 6 && line) {
      lines.splice(lines.indexOf(line), 1); // by hand: the numbers after it move
      took('line', line.text);
      log.push(`CLI deletes ${line.text}`);
    } else if (what === 7 && tags.length) {
      const tag = tags[random(tags.length)];
      tags = tags.filter((t) => t !== tag);
      took('tag', tag);
      log.push(`CLI removes tag ${tag}`);
    } else if (what > 7) log.push('CLI adds a note'); // only the version moves
    else return;
    version++;
    writes++;
  }

  // The form puts a line or tag on the ticket: not one the CLI took away,
  // unless that was said and Save pressed.
  function puts(kind: 'line' | 'tag', text: string) {
    if (!taken[kind].has(text)) return;
    if (!(twice && kind === 'line')) check(approved[kind].has(text), `${kind} ${text}: back though removed elsewhere, and not saved again after that was said`);
    taken[kind].delete(text);
  }

  async function request<T>(name: string, run: () => T): Promise<T> {
    cli();
    await 0;
    const fate = quiet ? 99 : random(100);
    if (fate < 8) {
      // No connection, or the server saying no.
      log.push(`${name}: fails`);
      throw fate < 4 || name.startsWith('GET') ? new Error('net') : Object.assign(new Error('net'), { status: 400 });
    }
    const answer = run();
    log.push(`${name}: ${fate < 16 ? 'answer lost' : 'ok'}`);
    cli();
    if (fate < 16) throw new Error('net');
    return answer;
  }

  const refuse = () => {
    log.push('409');
    throw Object.assign(new Error('stale'), { status: 409 });
  };

  const names = () => (fields.assignee === 'Person' ? ['Person', 'alias'] : fields.assignee ? [fields.assignee] : []);
  const items = () => lines.map(({ text, state }) => ({ text, state }));
  // 'read' is what the form asks today; 'fields' and 'dod' are kept so that the
  // test runs against an older form too.
  const api = {
    read: () => request('GET', () => ({ ...fields, assignee_names: names(), version: String(version), dod_items: items(), tags: [...tags] })),
    fields: () => request('GET', () => ({ ...fields, version: String(version) })),
    dod: () => request('GET dod', items),
    patch: (_: Draft, write: Partial<Record<Field, string>>, ifVersion: string) =>
      request(`PATCH ${JSON.stringify(write)}`, () => {
        if (ifVersion !== String(version)) refuse();
        for (const k of FIELDS) {
          const text = write[k];
          if (text === undefined) continue;
          if (theirs.has(k) && fields[k] !== '' && fields[k] !== text) {
            check(shown[k].has(fields[k]) || agreed[k].has(fields[k]), `${k}: somebody's text replaced unseen`);
            check(press || agreed[k].has(fields[k]), `${k}: somebody's text replaced without a press`);
          }
          fields[k] = k === 'assignee' ? stored(text) : text;
          theirs.delete(k);
          presets.delete(k);
          shown[k].clear();
        }
        version++;
        return { ...fields };
      }),
    setDod: (_: Draft, at: number, edit: { text?: string; state?: string }, ifVersion?: string) =>
      request(`SET line ${at} ${JSON.stringify(edit)}`, () => {
        if (ifVersion !== undefined && ifVersion !== String(version)) refuse();
        const line = lines[at - 1];
        if (!line) return refuse();
        check(!line.theirs, "somebody's line touched");
        check(line.state !== 'done' && line.state !== 'doing', 'a ticked or started line touched');
        if (edit.text !== undefined || edit.state === 'todo') puts('line', edit.text ?? line.text);
        if (edit.text !== undefined) line.text = edit.text;
        if (edit.state) line.state = edit.state;
        version++;
      }),
    addDod: (_: Draft, texts: string[]) =>
      request(`ADD ${texts}`, () => {
        for (const t of texts) puts('line', t);
        lines.push(...texts.map((text) => ({ text, state: 'todo', theirs: false })));
        version++;
      }),
    tags: (_: Draft, add: string[], remove: string[]) =>
      request(`TAGS +${add} -${remove}`, () => {
        for (const t of add) if (!tags.includes(t)) puts('tag', t);
        tags = [...new Set([...tags.filter((t) => !remove.includes(t)), ...add])];
        version++;
      }),
    remove: (d: Draft) =>
      request('DELETE', () => {
        if (d.version !== String(version)) refuse();
        check(version === 1, 'a ticket somebody wrote to was deleted');
        gone = true;
      }),
    typedElsewhere: () => false,
  } as unknown as Api;

  const draft: Draft = {
    repo: 'r', board: '', lane: 'todo', id: 'ID', handle: 'H', title: 't', version: '1',
    typed: noValues(), saved: noValues(), sent: [], sentTags: [], known: { ...created }, unsure: {}, shown: {}, shownAt: 0,
    ...(fresh() as object),
  } as unknown as Draft;

  function type() {
    const d = draft.typed;
    if (random(2)) {
      const typed = Array.from({ length: random(4) }, () => LINES[random(4)]);
      d.dod = (twice ? typed : [...new Set(typed)]).join('\n');
    }
    if (!random(3)) d.tags = TAGS.slice(0, random(3)).join(' ');
    for (const k of FIELDS)
      if (!random(3)) d[k] = ['', 'g', 'h', k === 'assignee' ? 'alias' : 'i', fields[k]][random(5)];
    log.push(`TYPE ${JSON.stringify(d)}`);
    // A removed line the person types more or less often than before is theirs again.
    for (const kind of ['line', 'tag'] as const) {
      const typed = kind === 'line' ? typedLines(draft.typed.dod) : typedTags(draft.typed.tags);
      for (const [t, had] of taken[kind]) if (occurs(typed, t) !== had) taken[kind].delete(t);
    }
  }

  // The form's claim "saved", held against the ticket.
  function checkSaved() {
    const typed = draft.typed;
    // What the CLI took away stays typed and unsaid while the person leaves that box alone.
    const same = (a: string[], b: string[]) => {
      const rest = (l: string[]) => JSON.stringify(l.filter((t) => !lost.has(t)).sort());
      return rest(a) === rest(b);
    };
    const own = lines.filter((l) => !l.theirs && l.state !== 'superseded' && !PLACEHOLDER.test(l.text));
    check(same(typedLines(typed.dod), own.map((l) => l.text)), 'saved, but the DoD differs');
    check(same(typedTags(typed.tags), tags.filter((t) => t !== 'tpl-tag')), 'saved, but the tags differ');
    for (const k of FIELDS) {
      const want = stored(typed[k]);
      if (fields[k] === want) continue;
      check(!shown[k].has(fields[k]), `${k}: saved, but the ticket holds the text that was shown`);
      if (want) check(theirs.has(k), `${k}: saved, but the ticket holds another text`);
      else check(theirs.has(k) || presets.has(k) || fields[k] === '', `${k}: saved, but the emptied text is still there`);
    }
  }

  // One press of Save, or one leaving of the form; '' when it said all is saved.
  async function act(pressed: boolean): Promise<string> {
    press = pressed;
    if (pressed) for (const kind of ['line', 'tag'] as const) for (const t of told[kind]) approved[kind].add(t);
    const before = { ...draft.typed };
    const at = writes;
    log.push(press ? 'SAVE' : 'LEAVE');
    let error = '';
    try {
      if (press) await save(draft, api, true);
      else await leave(draft, api);
    } catch (e) {
      error = (e as Error).message;
    }
    log.push(error || 'OK');
    check(writes > 0 || !/elsewhere|ticked/.test(error), 'a conflict though nobody else wrote');
    for (const [, part, list] of error.matchAll(/the (definition of done|tags) \(((?:"[^"]*"(?:, )?)+) removed elsewhere/g))
      for (const [, text] of list.matchAll(/"([^"]*)"/g)) told[part === 'tags' ? 'tag' : 'line'].add(text);
    for (const k of FIELDS) {
      check(draft.typed[k] === before[k], `${k}: the typed text was changed`);
      const other = error.match(new RegExp(`${k} \\(changed elsewhere, now "([^"]*)"`));
      if (other) shown[k].add(other[1]);
      if (before[k] === fields[k]) agreed[k].add(fields[k]);
    }
    if (!error && !gone) {
      check(!dirty(draft), 'saved, but still dirty');
      if (writes === at) checkSaved();
    }
    report();
    return error;
  }

  return {
    async play() {
      for (let step = 0, steps = 2 + random(5); step < steps && !gone; step++) {
        type();
        await act(random(3) > 0); // Save twice as often as leaving
      }
      if (gone) return;
      quiet = true;
      let error = 'not tried';
      for (let i = 0; error && i < 5; i++) error = await act(true);
      check(!error, 'the form cannot be saved');
      report();
    },
  };
}

test(`${RUNS} random runs against CLI writes, failures and lost answers`, async () => {
  for (let run = 0; run < RUNS; run++) await world(run).play();
});
