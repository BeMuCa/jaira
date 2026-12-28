import type { Lane } from './types';

// What /api/repos/<repo>/lane-editor answers: the board's lanes in order, the
// lanes it could add, the lanes teammates published, and what the loader warned
// about. A write answers the same, with a message and the lane it concerned.
export interface LaneRow {
  id: string;
  name: string;
  description: string;
  source: 'project' | 'catalogue' | 'built-in';
  tier: string;
  drifted: boolean;
  kind: Lane['kind'];
  agentic: boolean;
}

export interface SharedRow {
  folder: string;
  id: string;
  name: string;
  creator: string;
  prompt: string;
  exists: boolean; // the catalogue holds a lane of this id: adopting overwrites it
}

export interface LaneEditor {
  lanes: LaneRow[];
  available: LaneRow[];
  shared: SharedRow[];
  warnings: string[];
  template: string;
  placeholder: string;
  message?: string;
  message_error?: boolean; // the write stands; the message is a warning
  id?: string;
  version?: string; // of the file just saved
}

// The file as the textarea edits it. A save names the version it read.
export interface LaneFile {
  id: string;
  content: string;
  version: string;
  path: string;
  builtin: boolean; // no file of its own: a save makes a catalogue override
}
