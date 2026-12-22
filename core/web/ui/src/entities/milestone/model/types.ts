import type { Recorded } from '@/shared/lib/push';

// What /api/repos/<repo>/roadmap answers: the grid milestone.Layout arranges
// the placed milestones on (the terminal's L view reads the same one) and every
// milestone on the board.
export interface Bubble {
  id: string;
  lane: number;
  col: number;
  row: number;
  parent: string; // '' for the top of a swimlane
}

export interface Lane {
  top: string;
  col: number;
  width: number;
}

export interface Arrow {
  from: string;
  to: string;
  extra: boolean; // a join or an arrow across lanes; the parent arrow is not
}

export interface Grid {
  bubbles: Bubble[];
  lanes: Lane[];
  arrows: Arrow[];
}

export interface Member {
  id: string;
  handle: string;
  title: string;
  where: string; // the lane's name, 'logbook', 'archived', 'rejected' or 'not on this board'
  place: string;
}

export interface Milestone {
  id: string;
  name: string;
  label: string; // the name, or <name>-<ID> where another milestone has the same one
  colour: number; // ANSI-256
  goal: string;
  after_labels: string[];
  placed: boolean;
  done: number;
  total: number;
  members: Member[];
}

export interface Roadmap {
  grid: Grid;
  milestones: Milestone[];
}

// What every write answers: the fresh roadmap, the id the write was about, and
// push_error when the remote could not be reached (the write stands).
// queued names the milestones the write put into the remote's queue, unqueued
// the ones it could not, with what to do; not_queued is those texts, which
// push_error holds too, in front of a push failure.
export interface Written extends Roadmap, Recorded {
  id?: string;
  push_error?: string;
  not_queued?: string;
}

export type Slot = 'right' | 'below' | 'far';

export interface Connectable {
  after: string[];
  choices: { id: string; label: string }[];
}

export interface MilestoneFields {
  name: string;
  goal: string;
  // Left out, the server keeps the predecessors (and an unplaced milestone
  // unplaced); [] is "none": a swimlane of its own.
  after?: string[];
}
