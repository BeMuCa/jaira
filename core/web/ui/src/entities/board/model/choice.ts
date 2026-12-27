import type { Lane } from '@/entities/lane';
import type { Ticket } from '@/entities/ticket';
import type { Board } from './types';

// The board chosen is its name, '' for all of them. It stands in the address as
// ?board=<name>, so a reload and a shared link show the same one.
export const boardIn = (search: string) => new URLSearchParams(search).get('board') ?? '';

// search with the board in front of what else it holds.
export function withBoard(search: string, board: string): string {
  const p = new URLSearchParams(search);
  p.delete('board');
  const s = new URLSearchParams([...(board ? [['board', board]] : []), ...p]).toString();
  return s ? `?${s}` : '';
}

// What there is to choose from: nothing where the project has one board.
export const choices = (boards: string[]): { value: string; label: string }[] =>
  boards.length > 1 ? [{ value: '', label: 'All boards' }, ...boards.map((b) => ({ value: b, label: b }))] : [];

// The choice as far as it can be made: a board that is not there (any more) is
// all of them.
export const settled = (board: string, boards: string[]) => (choices(boards).some((c) => c.value === board) ? board : '');

// The lanes the page shows: with all boards, those of the first, today's.
export const lanesOf = (boards: Board[], board: string): Lane[] => (boards.find((b) => b.name === board) ?? boards[0])?.lanes ?? [];

// The tickets of the board, which then do not name it: its lanes are the ones
// shown. A ticket names no board where it runs on today's.
export const onBoard = (tickets: Ticket[], board: string): Ticket[] =>
  board === '' ? tickets : tickets.filter((t) => (t.board || 'default') === board).map((t) => ({ ...t, board: undefined }));
