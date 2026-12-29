import type { BoardLane } from '@/entities/board';
import type { Note, Place } from './types';
import { handleOf } from './handle.ts';

// One checklist item as 'jaira show --json' prints it.
export interface Item {
  n: number;
  text: string;
  done: boolean;
  state: string; // todo | doing | done
  proof: string;
}

export interface LinkRef {
  id: string;
  handle: string;
  title: string;
  lane: string;
  place: Place;
  done: boolean;
  depth: number;
}

// What the server works out for the panel beyond 'jaira show --json'
// (GET /api/repos/{repo}/tickets/{id}, key panel).
export interface PanelData {
  // The lanes of the ticket's own board, which may not be the board on screen.
  lanes: BoardLane[];
  notes: Note[];
  rest: string;
  waiting: 'answer' | 'sign-off' | '';
  owed: Record<string, string>;
  sources: Record<string, string[]>;
  lane_fields: { field: string; value: string }[];
  missing: string[];
  commits: { shas: string[]; source: string; stat: string };
  links: Record<string, LinkRef[]>;
  // Where Accept moves the ticket; '' outside a lane a person has to leave.
  accept_to: string;
  // That lane asks for the definition of done: Accept offers to tick what is open.
  accept_confirms: boolean;
  // The lane 'jaira logbook' files from.
  terminal: boolean;
  // The board has no file for the ticket's lane: read-only.
  unknown_lane: boolean;
  // What Raise follow-up starts with; null where it is not offered.
  follow_up: { title: string; context: string; assignee: string } | null;
  claim: { by: string; live: boolean; mine: boolean };
}

// The ticket in the panel: 'jaira show --json' plus panel. Only the keys the
// panel reads are typed.
export interface FullTicket {
  id: string;
  handle: string;
  // Changes with every write of the file; a write names the one it was made against.
  version: string;
  // '' is today's board.
  board: string;
  // The whole markdown body, checklists and notes included.
  body: string;
  title: string;
  status: string;
  assignee: string;
  creator: string;
  created_at: string;
  updated_at: string;
  executed_by: string;
  updated_by: string;
  model_tier: string;
  mode: string;
  tags: string[] | null;
  goal: string;
  context: string;
  definition_of_done: string;
  blocked_by: string[] | null;
  blocked_reason: string;
  follows: string;
  question: string;
  outcome: { what: string; why: string; resolves: string };
  short_path?: string;
  short_path_why?: string;
  not_checked?: string[] | null;
  review: { summary: string; gaps: string; verdict: string; check: string };
  plan_items: Item[] | null;
  dod_items: Item[] | null;
  after_done_items: Item[] | null;
  'on-ref-only': boolean;
  'behind-ref': boolean;
  filed_away: string;
  rejected: { kind: string; why: string; by: string; at: string } | null;
  panel: PanelData;
}

// Where the ticket lies, as show --json says it: a file in the logbook or the
// archive, only on its ref, or on the board.
export function placeOf(t: Pick<FullTicket, 'on-ref-only' | 'filed_away'>): Place {
  if (t['on-ref-only']) return 'ref';
  if (!t.filed_away) return 'board';
  return t.filed_away.replaceAll('\\', '/').includes('/archive/') ? 'archive' : 'logbook';
}

export const isPR = (s: string) => /^pr#/i.test(s.trim());

// The resolved link a hand-written entry names. link.Relations builds one link
// per entry: under the entry's own text when nothing matched or the handle was
// ambiguous (place 'unknown': text, never a link), under the full id when it
// resolved or its handle widened to one unique ticket. So the entry's own text
// is looked up first, and only when no link carries it was it widened: that
// suffix fallback reads resolved links only, since an unknown link's raw text
// can itself end in the handle ('ZZQ6VCHH') without being the ticket it names.
export function linkFor(links: LinkRef[] | undefined, entry: string): LinkRef | undefined {
  const e = entry.trim().toUpperCase();
  const ls = links ?? [];
  const own = ls.find((l) => l.id.trim().toUpperCase() === e);
  const hit = e ? (own ?? ls.find((l) => l.place !== 'unknown' && l.id.toUpperCase().endsWith(e))) : undefined;
  return hit && hit.place !== 'unknown' ? hit : undefined;
}

// A blocked-by entry as the panel shows it: a button only when it names a
// ticket the links window resolved; a pull request ref or a handle that
// matches nothing is text.
export function blockers(t: FullTicket): { text: string; id: string | null }[] {
  return (t.blocked_by ?? []).map((entry) => {
    const hit = !isPR(entry) ? linkFor(t.panel.links['blocked-by'], entry) : undefined;
    return { text: isPR(entry) ? entry : handleOf(hit ? hit.id : entry), id: hit ? hit.id : null };
  });
}

// b: the first blocker that is a ticket.
export const firstBlocker = (t: FullTicket) => blockers(t).find((b) => b.id)?.id ?? null;

// The words over the commit list.
export function commitsLabel(source: string): string {
  switch (source) {
    case 'git':
      return 'derived from git';
    case 'ticket':
      return 'recorded on the ticket';
    case 'git+ticket':
      return 'derived from git, plus shas only the ticket records';
    default:
      return '';
  }
}
