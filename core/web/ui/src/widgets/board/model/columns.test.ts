import { test } from 'node:test';
import assert from 'node:assert/strict';
import type { Lane } from '@/entities/lane';
import type { Ticket } from '@/entities/ticket';
import { columns } from './columns.ts';

const lane = (id: string, kind: Lane['kind'] = 'work'): Lane => ({ id, name: `The ${id}`, kind });
const ticket = (id: string, lane: string): Ticket => ({ id, handle: id, title: id, lane, done: false, direct: true, place: 'board' });
const LANES = [lane('todo'), lane('review'), lane('done', 'terminal'), lane('blocked', 'parking')];
const shape = (lanes: Lane[], tickets: Ticket[]) => columns(lanes, tickets).map((c) => [c.title, c.tickets.map((t) => t.id).join('')]);

test('columns come in the order of the board, each ticket in its lane, an empty lane too', () => {
  assert.deepEqual(shape(LANES, [ticket('A', 'blocked'), ticket('B', 'todo'), ticket('C', 'todo')]), [['todo', 'BC'], ['review', ''], ['blocked', 'A']]);
});

test('a lane the board does not have comes last and keeps its tickets', () => {
  assert.deepEqual(shape(LANES, [ticket('A', 'old'), ticket('B', ''), ticket('C', 'todo'), ticket('D', 'old')]).slice(3), [['? no lane', 'B'], ['? old', 'AD']]);
  assert.deepEqual(shape([], [ticket('A', 'todo')]), [['? todo', 'A']]);
  assert.deepEqual(shape([], []), []);
});

test('no ticket is lost or shown twice, the terminal lane included', () => {
  const many = Array.from({ length: 300 }, (_, i) => ticket(`T${i}`, ['todo', 'review', 'done', 'blocked', 'old'][i % 5]));
  const shown = columns(LANES, many).flatMap((c) => c.tickets.map((t) => t.id));
  assert.equal(shown.length, 300);
  assert.equal(new Set(shown).size, 300);
});

test('a lane of another board names that board, and a lane both have is one column', () => {
  const on = (t: Ticket, board: string): Ticket => ({ ...t, board });
  assert.deepEqual(shape(LANES, [on(ticket('A', 'fixing'), 'bugs'), on(ticket('B', 'todo'), 'bugs'), on(ticket('C', 'fixing'), 'art'), ticket('D', 'todo')]), [
    ['todo', 'BD'], ['review', ''], ['blocked', ''], ['fixing (art, bugs)', 'AC'],
  ]);
  assert.deepEqual(shape([], [on(ticket('A', 'x'), 'bugs'), ticket('B', 'x')]), [['? x', 'AB']]);
});
