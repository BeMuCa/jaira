import { cut } from './card.ts';

// A card has room for a short name: at most this many characters, the
// ellipsis included. The full name goes into the tooltip.
export const ASSIGNEE_MAX = 20;

// Counted in code points, so a name with an umlaut or an emoji is not cut in
// the middle of a character.
export const shortAssignee = (name: string) => cut(name, ASSIGNEE_MAX);
