import type { View } from '@/shared/lib/route';

type Kind = 'ticket' | 'epic' | 'milestone';

// What the create button, the key n and the command list make on each page. A
// page without an entry has nothing of its own to create and offers nothing.
export const CREATES: Partial<Record<View, Kind>> = { board: 'ticket', epics: 'epic', roadmap: 'milestone' };

// From outside only the board creates: a ticket, which a phone signs.
export const createOf = (view: View, readOnly: boolean): Kind | undefined =>
  readOnly && view !== 'board' ? undefined : CREATES[view];

export const createLabel = (kind: Kind | undefined) => (kind ? `Create ${kind}` : '');
