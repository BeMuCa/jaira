// When the person last looked at the Summary, kept in this browser for each
// project, so that the page can mark what came since.

// How far the person had read: when, on the computer's clock, and how many
// lines the journal had. The lines tell what is new: a change made on another
// machine is written long after it happened, under its old time.
export interface Seen { at: number; lines: number }
// before: the end of the visit before this one, absent on the first.
interface Kept { before?: Seen; last: Seen }

// Away for longer than this, the next look is a new visit. Below it what was
// new stays marked: a glance at another page is no reason to lose it.
export const AWAY_MS = 30 * 60_000;

export function visited(kept: Kept | undefined, now: Seen): Kept {
  if (kept === undefined) return { last: now };
  if (now.at - kept.last.at > AWAY_MS) return { before: kept.last, last: now };
  return { ...kept, last: now };
}

const keyOf = (project: string) => `jaira.summary.seen:${project}`;

// Notes this look and answers with what was seen before this visit, undefined
// on the first or where the browser keeps nothing. lines is null where the
// journal could not be read: that look has seen nothing and is not noted.
export function visit(project: string, now: { at: number; lines: number | null }, storage = () => localStorage): Seen | undefined {
  try {
    const next = visited(read(storage().getItem(keyOf(project))), { at: now.at, lines: now.lines ?? 0 });
    if (now.lines !== null) storage().setItem(keyOf(project), JSON.stringify(next));
    return next.before;
  } catch {
    return undefined;
  }
}

const isSeen = (x: unknown): x is Seen => typeof (x as Seen | null)?.at === 'number' && typeof (x as Seen).lines === 'number';
function read(text: string | null): Kept | undefined {
  try {
    const { before, last } = JSON.parse(text ?? '{}') as Partial<Kept>;
    return isSeen(last) ? { last, ...(isSeen(before) ? { before } : {}) } : undefined;
  } catch {
    return undefined;
  }
}
