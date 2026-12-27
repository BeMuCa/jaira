import type { View } from '@/shared/lib/route';

export type Kind = 'ticket' | 'epic' | 'milestone';

// What the create button, the key n and the command list make on each page. A
// page without an entry has nothing of its own to create and offers nothing.
export const CREATES: Partial<Record<View, Kind>> = { board: 'ticket', epics: 'epic', roadmap: 'milestone' };

export const createLabel = (kind: Kind | undefined) => (kind ? `Create ${kind}` : '');
