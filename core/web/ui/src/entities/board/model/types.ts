import type { Lane } from '@/entities/lane';
import type { RepoInfo } from '@/shared/lib/live';
import type { Mark } from '@/shared/lib/marks';

export type { RepoInfo };

export type LaneKind = 'work' | 'human' | 'terminal' | 'parking';

export interface BoardLane {
  id: string;
  name: string;
  kind: LaneKind;
  // What a card flags by its lane (the server reads them off the lane file).
  requires_question?: boolean;
  requires_human_exit?: boolean;
  // A lane the board has no file for: shown after the others, read-only.
  unknown?: boolean;
  // An agent runs the lane.
  agentic?: boolean;
}

export type Band = '' | 'agent' | 'review' | 'human';

// What the server worked out for a card with a rule the page must not repeat:
// the gate's, the claim's and the identity's (internal/cli/web_card.go).
export interface CardInfo {
  blocked: boolean;
  unworked: boolean;
  band: Band;
  assignee_me: boolean;
  updated_by_me: boolean;
  plan_done: number;
  plan_total: number;
  dod_done: number;
  dod_total: number;
  // The board filter does not match this ticket.
  hidden?: boolean;
}

// A ticket as 'jaira list --json' prints it; the board and panel tickets read
// the fields they need, the shell only these.
export interface BoardTicket {
  id: string;
  handle: string;
  title: string;
  status: string;
  tags?: string[] | null;
  goal?: string;
  assignee?: string;
  updated_at?: string;
  ready?: boolean;
  'on-ref-only'?: boolean;
  'behind-ref'?: boolean;
  // Set on a card without a current file: a move of it names it.
  version?: string;
  card?: CardInfo;
  // The day a logbook card was filed, 'YYYY-MM-DD'.
  filed?: string;
  dod_items?: { state: string }[] | null;
  round?: number;
  question?: string;
  blocked_by?: string[] | null;
  blocked_reason?: string;
  // The short path it is on, "bugfix" or '', and what nobody checks on it.
  short_path?: string;
  not_checked?: string[] | null;
  [field: string]: unknown;
}

export interface BoardSession {
  id: string;
  ticket_id?: string;
  focus: string;
  reasoning?: string;
  model?: string;
  updated_at: string;
}

interface BoardMilestone {
  id: string;
  name: string;
  colour: number;
  status?: string;
  members?: string[] | null;
}

export interface BoardData {
  board: string;
  boards: string[];
  lanes: BoardLane[];
  me: string; // who writes from this page
  tickets: Record<string, BoardTicket[]>;
  tags: Record<string, number>;
  milestones: BoardMilestone[];
  sessions: BoardSession[];
  unsent: string[];
  warnings: string[];
  // How long a session may go without a checkpoint before it is dimmed.
  stale_after_ms: number;
  // What the filter asked for that a card may highlight.
  marks?: Mark[];
  logbook: BoardTicket[];
  to_file: number;
}

// One board of the project, as GET /api/boards lists them: today's first, which
// is called 'default'.
export interface BoardLanes {
  name: string;
  lanes: Lane[];
}
