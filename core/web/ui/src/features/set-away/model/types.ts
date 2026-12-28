// Where the person is: at the computer, on the phone or away.
export type Where = 'here' | 'phone' | 'away';

// since, until: when it was set and when it ends by itself; all: set for every
// project at once.
export interface AwayProject { key: string; name: string; state: Where; since?: string; until?: string; all: boolean }

// GET and POST /api/away. read_only, and no projects: this address shows it only to
// an unlocked device.
export interface AwayProjects { at?: string; projects?: AwayProject[]; read_only?: boolean }

// What a press asks for: one project, or all of them.
export type AwayChange = { key: string; state: Where; until?: string } | { all: true; state: Where; until?: string };
