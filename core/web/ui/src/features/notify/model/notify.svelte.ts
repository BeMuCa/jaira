import type { BoardData } from '@/entities/board';
import { readSetting, writeSetting } from '@/shared/lib/theme';
import { arrivals, snapshot, type Seen } from './arrivals';

const KEY = 'jaira-notify';

export type Permission = NotificationPermission | 'unsupported';
const permission = (): Permission => (typeof Notification === 'undefined' ? 'unsupported' : Notification.permission);

// Off until the person turns it on, and then only while the browser allows it.
export const notify = $state<{ wanted: boolean; permission: Permission }>({
  wanted: readSetting(KEY) === 'on',
  permission: permission(),
});

export const active = () => notify.wanted && notify.permission === 'granted';

export async function toggle() {
  if (notify.wanted) {
    notify.wanted = false;
    writeSetting(KEY, 'off');
    return;
  }
  if (notify.permission === 'unsupported' || notify.permission === 'denied') return;
  if (notify.permission === 'default') notify.permission = await Notification.requestPermission();
  if (notify.permission !== 'granted') return;
  notify.wanted = true;
  writeSetting(KEY, 'on');
}

// What the last look at the board showed, kept even while notifications are
// off so that turning them on does not announce what was already waiting.
let key = '';
let seen: Seen | null = null;

// Called with every board answer. Raises one notification per ticket that came
// to need a person; clicking one calls open with where the ticket is.
export function watch(repo: string, board: string, data: BoardData | null, open: (repo: string, board: string, id: string) => void) {
  const k = `${repo}\n${board}`;
  if (k !== key) {
    key = k;
    seen = null;
  }
  if (!data) return;
  if (active()) {
    for (const a of arrivals(seen, data)) {
      try {
        const n = new Notification(`${a.handle}: ${a.title}`, {
          body: a.question ? `Question: ${a.question}` : `Waiting in ${a.lane}`,
          tag: a.id,
        });
        n.onclick = () => {
          n.close();
          window.focus();
          open(repo, board, a.id);
        };
      } catch {
        // shortcut: some mobile browsers refuse `new Notification` outside a service worker; the tab just stays silent there.
      }
    }
  }
  seen = snapshot(data);
}
