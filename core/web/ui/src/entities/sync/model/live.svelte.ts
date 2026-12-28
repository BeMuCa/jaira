import { untrack } from 'svelte';
import { projectKey } from '@/shared/api';
import { follow, oneAtATime } from './follow';
import type { SyncState } from './types';

// The page's one connection to 'jaira web', for whatever page is shown.
class Live {
  sync = $state.raw<SyncState>({});
  // When the page last lost 'jaira web'; null while it answers.
  lostSince = $state<string | null>(null);
  changes = $state(0);
}
export const live = new Live();

// Follows the project the page shows, until the returned function is called.
export const goLive = () =>
  follow(`/p/${encodeURIComponent(projectKey())}/api/events`, {
    sync: (state) => { live.sync = state; live.lostSince = null; },
    changed: () => { live.changes++; },
    lost: () => { live.lostSince ??= new Date().toISOString(); },
  });

// Reads again on every change from here on, and once a minute; the first read is
// the caller's. read has to drop an answer that a newer one overtook.
export function onChange(read: () => Promise<void>) {
  const again = oneAtATime(read);
  let seen = live.changes;
  $effect(() => {
    if (live.changes === seen) return;
    seen = live.changes;
    untrack(() => void again());
  });
}
