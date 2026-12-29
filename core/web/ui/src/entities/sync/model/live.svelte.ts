import { untrack } from 'svelte';
import { follow, oneAtATime } from './follow';
import type { SyncState } from './types';

// The connection of the page at /waiting. The board has its own, for every
// repository at once (shared/lib/live.ts).
class Live {
  sync = $state.raw<SyncState>({});
  // When the page last lost 'jaira web'; null while it answers.
  lostSince = $state<string | null>(null);
  changes = $state(0);
}
export const live = new Live();

// Follows the project the page shows, until the returned function is called.
export const goLive = (project: string) =>
  follow(`/p/${encodeURIComponent(project)}/api/events`, {
    sync: (state) => { live.sync = state; live.lostSince = null; },
    changed: () => { live.changes++; },
    lost: () => { live.lostSince ??= new Date().toISOString(); },
  });

// Reads again on every change from here on, and once a minute; the first read is
// the caller's.
export function onChange(read: () => Promise<void>) {
  const again = oneAtATime(read);
  let seen = live.changes;
  $effect(() => {
    if (live.changes === seen) return;
    seen = live.changes;
    untrack(() => void again());
  });
}
