import { isShown } from '../../../entities/board/model/columns.ts';
import type { BoardData } from '../../../entities/board/model/types.ts';

// What File away asks about: every ticket of the last lane this clone has a
// file for, whatever the filter shows. hidden is how many of those the filter
// and Needs me take off the board.
export function counted(data: Pick<BoardData, 'lanes' | 'tickets'>, needsMe: boolean) {
  const lane = data.lanes.find((l) => l.kind === 'terminal');
  const own = (lane ? (data.tickets?.[lane.id] ?? []) : []).filter((t) => !t['on-ref-only']);
  return {
    lane: lane?.id ?? '',
    name: lane?.name ?? '',
    ids: own.map((t) => t.id),
    hidden: own.filter((t) => !isShown(lane!, t, { needsMe })).length,
  };
}
