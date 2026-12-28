import type { BoardData } from '@/entities/board';
import { counted } from './count.ts';

// The one File away question: the lane header and the header chip open it. It
// keeps what was counted when it was asked, so the server files those and no
// ticket that arrived since.
export const fileAway = $state<{ ask: ({ repo: string; board: string } & ReturnType<typeof counted>) | null }>({ ask: null });

export function askFileAway(repo: string, data: BoardData, needsMe: boolean) {
  const c = counted(data, needsMe);
  if (c.ids.length) fileAway.ask = { repo, board: data.board, ...c };
}
