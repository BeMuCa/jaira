import type { BoardData } from '@/entities/board';
import { request } from '@/shared/api';
import { createLive, initialState, type LiveState, type Stream } from '@/shared/lib/live';

// The one reactive copy of what the page shows. Components read it; drag and
// drop calls pause()/resume() around a drag so a refresh cannot replace the
// cards under the pointer.
export const live = $state<LiveState<BoardData>>(initialState<BoardData>());

// Only what changed is assigned: live is a proxy, and the same board assigned
// again would count as a new board answer.
let last = initialState<BoardData>();

const controller = createLive<BoardData>(
  {
    get: (path) => request(path),
    open: (url) => new EventSource(url) as unknown as Stream,
    after(fn, ms) {
      const t = setTimeout(fn, ms);
      return () => clearTimeout(t);
    },
  },
  (s) => {
    Object.assign(live, Object.fromEntries(Object.entries(s).filter(([k, v]) => v !== last[k as keyof typeof s])));
    last = s;
  },
);

export const start = () => controller.start();
export const select = (repo: string, board: string, q: string) => controller.select(repo, board, q);
export const refresh = () => controller.refresh();
export const reconnect = () => controller.reconnect();
export const pause = () => controller.pause();
export const resume = () => controller.resume();
