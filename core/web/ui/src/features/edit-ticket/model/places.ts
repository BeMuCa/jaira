// Where a ticket lies decides what can be done with it. The table is what the
// API takes, place by place; TestWebPlacesTableMatchesTheAPI writes every
// cell of it against the server.
import table from './places.json' with { type: 'json' };
import { placeOf, type FullTicket } from '../../../entities/ticket/model/full.ts';

export type Where = keyof typeof table;
export type Action =
  | 'fields' | 'assignee' | 'items' | 'add-item' | 'note' | 'tags' | 'milestones' | 'epics' | 'claim'
  | 'follow-up' | 'reject' | 'archive' | 'delete' | 'restore' | 'move';

type Placed = Pick<FullTicket, 'on-ref-only' | 'filed_away' | 'behind-ref' | 'handle' | 'status'> & {
  panel: { unknown_lane: boolean };
};

export function whereOf(t: Placed): Where {
  const place = placeOf(t);
  if (place === 'logbook' || place === 'archive') return place;
  // Before the ref: an unknown lane is read only wherever the ticket lies.
  if (t.panel.unknown_lane) return 'unknown-lane';
  if (place === 'ref') return place;
  return t['behind-ref'] ? 'behind' : 'board';
}

export const takes = (t: Placed, a: Action) => (table[whereOf(t)] as string[]).includes(a);

type Waits = Placed & { question: string; panel: { waiting: string; accept_to: string; lanes: { id: string; kind: string }[] } };

// The box under the title offers Accept and Give back, or an answer field, only
// where the ticket can be moved.
export const signsOff = (t: Waits) => t.panel.waiting === 'sign-off' && !!t.panel.accept_to && takes(t, 'move');
// A question left on a finished ticket is not open, and answering it would pull
// the ticket back.
const over = (t: Waits) => t.panel.lanes.some((l) => l.id === t.status && l.kind === 'terminal');
export const asks = (t: Waits) => t.panel.waiting !== 'sign-off' && !!t.question.trim() && takes(t, 'move') && !over(t);

// Where a change goes, or what cannot be edited; '' where the file takes it.
export function readOnly(t: Placed): string {
  switch (whereOf(t)) {
    case 'board':
      return '';
    case 'ref':
      return 'No file in this checkout: changes go to the ticket on its ref and are sent at once.';
    case 'behind':
      return 'The file in this checkout is older and stays as it is; changes go to the newer ticket on its ref.';
    case 'logbook':
      return 'Read only: filed away in the logbook. Restore brings it back to the board.';
    case 'archive':
      return 'Read only: filed away in the archive. Restore brings it back to the board.';
    case 'unknown-lane':
      return `Read only: this board has no lane '${t.status}'. Install its lane file to edit the ticket.`;
  }
}
