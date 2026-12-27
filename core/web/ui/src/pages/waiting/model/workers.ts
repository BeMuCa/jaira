// Every worker of the person, over all projects and computers. jaira web reads
// them itself, so no cockpit has to be open.
export interface WorkerRow {
  computer: string; this_computer: boolean; project: string;
  ticket: string; title: string; lane: string; role: string;
  since: string; state: string; question: string; waits_for_person: boolean;
  heard: string; quiet: boolean;
}
export interface Computer { computer: string; fingerprint: string; project: string; heard?: string; quiet: boolean }
// POST /api/workers.
export interface Workers {
  at: string;
  quiet_after_minutes: number;
  workers: WorkerRow[];
  computers: Computer[];
  problems: string[];
}

const STATES: Record<string, string> = {
  starting: 'starting', working: 'working', idle: 'resting', done: 'finished its turn',
  question: 'waits for an answer', dialog: 'waits at a dialog, on its computer', gone: 'ended', unknown: 'state not known',
};
// On a quiet computer the state is only what it was.
export const stateOf = (w: WorkerRow) => (w.quiet ? 'was: ' : '') + (STATES[w.state] ?? w.state);

export interface Group { title: string; rows: WorkerRow[] }

// Each worker once, in the first group that fits; an empty group is left out.
export function groupsOf(workers: readonly WorkerRow[]): Group[] {
  const groups: [string, (w: WorkerRow) => boolean][] = [
    ['Waiting for you', (w) => w.waits_for_person],
    ['Last heard a while ago', (w) => w.quiet],
    ['Ended before the ticket was finished', (w) => w.state === 'gone'],
    ['State not known', (w) => w.state === 'unknown'],
    ['Running', () => true],
  ];
  const of = (w: WorkerRow) => groups.findIndex(([, fits]) => fits(w));
  // What runs is shown before what may not run any more.
  return [0, 4, 3, 2, 1].map((i) => ({ title: groups[i]![0], rows: workers.filter((w) => of(w) === i) })).filter((g) => g.rows.length > 0);
}

// The computers there is something to say about, a line each.
export const silent = (computers: readonly Computer[]) => computers.filter((c) => c.quiet);
