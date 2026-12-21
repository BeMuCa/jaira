import { fetchRelease, markReleaseSeen, type ReleaseInfo } from '@/entities/release';

// The release answer of the repo shown, and how many versions were unread when
// the page first asked: the server counts none once the notes were read, but
// this visit keeps marking them as new.
export const release = $state<{ info: ReleaseInfo | null; unread: number; error: string }>({ info: null, unread: 0, error: '' });

const EVERY = 30 * 60 * 1000; // the server reads an hourly cache; no need to ask faster

let current = '';

export async function loadRelease(repo: string): Promise<ReleaseInfo | null> {
  try {
    const info = await fetchRelease(repo);
    if (repo !== current) return null; // the board moved to another repo while this was in flight
    release.info = info;
    release.unread = Math.max(release.unread, info.unread);
    release.error = '';
    return info;
  } catch (e) {
    if (repo !== current) return null;
    release.error = e instanceof Error ? e.message : String(e);
    return null;
  }
}

// Reading the notes is reading them everywhere: the server writes the record
// the terminal board shares.
export async function markSeen(repo: string) {
  try {
    await markReleaseSeen(repo);
  } catch {
    // Failing to remember shows the notes once more, nothing worse.
  }
}

// Asks once now and then every half hour; an unread answer to the first ask
// is handed to onunread, which is how the notes open by themselves once.
export function watchRelease(repo: string, onunread: () => void): () => void {
  // Another repo's answer and its unread count are not this repo's.
  current = repo;
  release.info = null;
  release.unread = 0;
  release.error = '';
  void loadRelease(repo).then((i) => i && i.unread > 0 && onunread());
  const t = setInterval(() => void loadRelease(repo), EVERY);
  return () => clearInterval(t);
}
