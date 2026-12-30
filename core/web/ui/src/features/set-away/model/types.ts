// Where the person is: at the computer, on the phone or away.
export type Where = 'here' | 'phone' | 'away';

// by_person: they set it themselves, and no agent for them. mandate: the teamlead may
// accept and merge for them while they are away by their own word.
// kept: asked whether they are back they said no, so writing does not end it.
// since, until: when it was set and when it ends by itself; all: set for every
// project at once.
export interface AwayProject { key: string; name: string; state: Where; since?: string; until?: string; all: boolean; by_person?: boolean; mandate?: boolean; kept?: boolean }

// GET and POST /api/away. read_only, and no projects: this address shows it only to
// an unlocked device.
export interface AwayProjects { projects?: AwayProject[]; read_only?: boolean }

// What a press asks for: one project, or all of them; the mandate is one project's, and
// back answers "are you back?" for all they are away in.
export type AwayChange = { key: string; state: Where; until?: string } | { all: true; state: Where; until?: string } | { key: string; mandate: boolean } | { back: boolean };
