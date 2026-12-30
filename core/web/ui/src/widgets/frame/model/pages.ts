import type { Project } from '@/entities/project';

export type Page = 'waiting' | 'messages' | 'overview' | 'board';

// Waiting and Overview are one page under two hashes, so what was typed and
// unlocked there stays when the person goes from one to the other.
export const pageOf = (path: string, hash: string): Page => (path === '/messages' ? 'messages' : path !== '/waiting' ? 'board' : hash === '#overview' ? 'overview' : 'waiting');

export const PAGES: readonly { page: Page; label: string; path: string; hash: string }[] = [
  { page: 'waiting', label: 'Waiting', path: '/waiting', hash: '#waiting' },
  { page: 'messages', label: 'Messages', path: '/messages', hash: '' },
  { page: 'overview', label: 'Overview', path: '/waiting', hash: '#overview' },
  { page: 'board', label: 'Board', path: '/', hash: '' },
];

// The number beside Waiting, and what it says to a screen reader; undefined
// where there is nothing to show. counted is what the open page has read
// itself, newer than the list of projects: number and wholeness come from the
// same read. A number that is not known, or not whole, never reads as one that is.
export type Counted = { n: number; isWhole: boolean };
export function countOf(project: Pick<Project, 'waiting' | 'problem' | 'error'> | undefined, counted?: Counted): { text: string; label: string } | undefined {
  if (!project || project.error) return undefined;
  const { n, isWhole } = counted ?? { n: project.waiting, isWhole: !project.problem };
  if (n === null) return { text: '?', label: 'not counted' };
  if (!isWhole) return n > 0 ? { text: `${Math.min(n, 99)}+`, label: `at least ${n} waiting` } : { text: '?', label: 'more may wait' };
  return n > 0 ? { text: n > 99 ? '99+' : `${n}`, label: `${n} waiting` } : undefined;
}

// The number beside Messages: what is not read there, and the questions nobody
// answered. undefined where there is none, or it is not known.
export const unreadOf = (n?: number): { text: string; label: string } | undefined => (n ? { text: n > 99 ? '99+' : `${n}`, label: `${n} unread` } : undefined);
