import { fetchUnread } from '../api/messages';

const REFRESH_MS = 60_000;

// Tells the number beside Messages now, each minute and when the page comes
// back; undefined while nobody knows it. Returns what stops it.
export function watchUnread(project: string, on: (n?: number) => void) {
  let isOver = false;
  const load = () => {
    if (document.visibilityState !== 'visible') return;
    void fetchUnread(project).then((u) => u.unread, () => undefined).then((n) => { if (!isOver) on(n); });
  };
  load();
  const t = setInterval(load, REFRESH_MS);
  document.addEventListener('visibilitychange', load);
  return () => {
    isOver = true;
    clearInterval(t);
    document.removeEventListener('visibilitychange', load);
  };
}
