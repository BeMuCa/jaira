import type { BoardData } from '@/entities/board';
import { request } from '@/shared/api';
import { createLive, type LiveState, type Stream } from '@/shared/lib/live';

const initial: LiveState<BoardData> = {
  repos: [], reposLoaded: false, reposError: '', repo: '', board: '', data: null,
  boardError: '', connected: false, paused: false,
};

// The one reactive copy of what the page shows. Components read it; drag and
// drop calls pause()/resume() around a drag so a refresh cannot replace the
// cards under the pointer.
export const live = $state<LiveState<BoardData>>({ ...initial });

const controller = createLive<BoardData>(
  {
    get: (path) => request(path),
    open: (url) => new EventSource(url) as unknown as Stream,
    after(fn, ms) {
      const t = setTimeout(fn, ms);
      return () => clearTimeout(t);
    },
  },
  (s) => Object.assign(live, s),
);

export const start = () => controller.start();
export const select = (repo: string, board: string) => controller.select(repo, board);
export const pause = () => controller.pause();
export const resume = () => controller.resume();
