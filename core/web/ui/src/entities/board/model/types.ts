import type { RepoInfo } from '@/shared/lib/live';

export type { RepoInfo };

export type LaneKind = 'work' | 'human' | 'terminal' | 'parking';

export interface BoardLane {
  id: string;
  name: string;
  kind: LaneKind;
}

// A ticket as 'jaira list --json' prints it; the board and panel tickets read
// the fields they need, the shell only these.
export interface BoardTicket {
  id: string;
  handle: string;
  title: string;
  status: string;
  tags?: string[];
  [field: string]: unknown;
}

export interface BoardData {
  board: string;
  boards: string[];
  lanes: BoardLane[];
  tickets: Record<string, BoardTicket[]>;
  tags: Record<string, number>;
  milestones: { id: string; name: string; colour: number; status?: string; members?: string[] }[];
  sessions: unknown[];
  unsent: string[];
  warnings: string[];
}
