// Random runs of the new-ticket form against a ticket somebody else writes to.
// Every request may be preceded and followed by a CLI write, fail before it
// lands or lose its answer. DRAFT_RUNS=400000 runs it for longer.
import { test } from 'node:test';
import assert from 'node:assert/strict';
import { dirty, leave, noValues, PLACEHOLDER, save, type Api, type Draft } from './draft.ts';

const SEED = 1;
const RUNS = Number(process.env.DRAFT_RUNS ?? 10000);

const FIELDS = ['goal', 'context', 'assignee'] as const;
type Field = (typeof FIELDS)[number];
const LINES = ['a', 'b', 'c', 'B'];
const TAGS = ['ui', 'api'];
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

interface Line {
  text: string;
  state: string;
  theirs: boolean;
}

// The ticket as the server holds it, and what the person has seen of it.
function world(run: number) {
  const fields: Record<Field, string> = { goal: '', context: '', assignee: '' };
  const theirs = new Set<Field>(); // fields last written by the CLI
  const lines: Line[] = [{ text: TEMPLATE, state: 'todo', theirs: false }];
  const shown: Record<Field, Set<string>> = { goal: new Set(), context: new Set(), assignee: new Set() };
  const agreed: Record<Field, Set<string>> = { goal: new Set(), context: new Set(), assignee: new Set() };
  const log: string[] = [];
  let tags: string[] = [];
  let version = 1;
  let writes = 0; // by the CLI
  let quiet = false; // nothing fails, nobody else writes
  let press = false;
  let read: string[] = []; // the line states of the last DoD read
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

  function cli() {
    if (quiet || random(12)) return;
    version++;
    writes++;
    const what = random(6);
    if (what < 3) {
      const k = FIELDS[what];
      fields[k] = random(4) ? `cli${n++}` : '';
      theirs.add(k);
      shown[k].clear(); // what was shown is history once the field is written again
      log.push(`CLI ${k}=${fields[k]}`);
    } else if (what === 3) {
      lines.push({ text: `theirs${n++}`, state: 'todo', theirs: true });
      log.push('CLI adds a line');
    } else if (what === 4) {
      const line = lines.find((l) => !l.theirs && l.state === 'todo' && !PLACEHOLDER.test(l.text));
      if (line) {
        line.state = 'done';
        log.push(`CLI ticks ${line.text}`);
      }
    } else log.push('CLI adds a note'); // only the version moves
  }

  async function request<T>(name: string, run: () => T): Promise<T> {
    cli();
    await 0;
    const fate = quiet ? 99 : random(100);
    if (fate < 8) {
      log.push(`${name}: fails`);
      throw new Error('net');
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

  const api: Api = {
    fields: () => request('GET', () => ({ ...fields, version: String(version) })),
    dod: () =>
      request('GET dod', () => {
        read = lines.map((l) => l.state);
        return lines.map(({ text, state }) => ({ text, state }));
      }),
    patch: (_, write, ifVersion) =>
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
          shown[k].clear();
        }
        version++;
        return { ...fields };
      }),
    setDod: (_, at, edit) =>
      request(`SET line ${at} ${JSON.stringify(edit)}`, () => {
        const line = lines[at - 1];
        check(!line.theirs, "somebody's line touched");
        check(read[at - 1] !== 'done', 'a ticked line touched');
        if (edit.text !== undefined) line.text = edit.text;
        if (edit.state) line.state = edit.state;
        version++;
      }),
    addDod: (_, texts) =>
      request(`ADD ${texts}`, () => {
        lines.push(...texts.map((text) => ({ text, state: 'todo', theirs: false })));
        version++;
      }),
    tags: (_, add, remove) =>
      request('TAGS', () => {
        tags = [...new Set([...tags.filter((t) => !remove.includes(t)), ...add])];
        version++;
      }),
    remove: (d) =>
      request('DELETE', () => {
        if (d.version !== String(version)) refuse();
        check(version === 1, 'a ticket somebody wrote to was deleted');
        gone = true;
      }),
  };

  const draft: Draft = {
    repo: 'r', board: '', lane: 'todo', id: 'ID', handle: 'H', title: 't', version: '1',
    typed: noValues(), saved: noValues(), sent: [], sentTags: [], known: {}, unsure: {}, shown: {}, shownAt: 0,
  };

  function type() {
    const d = draft.typed;
    if (random(2)) d.dod = Array.from({ length: random(4) }, () => LINES[random(4)]).join('\n');
    if (!random(3)) d.tags = TAGS.slice(0, random(3)).join(' ');
    for (const k of FIELDS)
      if (!random(3)) d[k] = ['', 'g', 'h', k === 'assignee' ? 'alias' : 'i', fields[k]][random(5)];
    log.push(`TYPE ${JSON.stringify(d)}`);
  }

  // The form's claim "saved", held against the ticket.
  function checkSaved() {
    const sorted = (a: string[]) => JSON.stringify([...a].sort());
    const typed = draft.typed;
    const own = lines.filter((l) => !l.theirs && l.state !== 'superseded' && !PLACEHOLDER.test(l.text));
    check(sorted(typed.dod.split('\n').filter(Boolean)) === sorted(own.map((l) => l.text)), 'saved, but the DoD differs');
    check(sorted(typed.tags.split(' ').filter(Boolean)) === sorted(tags), 'saved, but the tags differ');
    for (const k of FIELDS) {
      const want = stored(typed[k]);
      if (fields[k] === want) continue;
      check(!shown[k].has(fields[k]), `${k}: saved, but the ticket holds the text that was shown`);
      if (want) check(theirs.has(k), `${k}: saved, but the ticket holds another text`);
      else check(theirs.has(k) || fields[k] === '', `${k}: saved, but the emptied text is still there`);
    }
  }

  // One press of Save, or one leaving of the form; '' when it said all is saved.
  async function act(pressed: boolean): Promise<string> {
    press = pressed;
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
