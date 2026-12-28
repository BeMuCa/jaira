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

// What the bell and the Settings switch say about where notifications stand.
export function notifyState(wanted: boolean, permission: Permission) {
  const on = wanted && permission === 'granted';
  const blocked = permission === 'denied' || permission === 'unsupported';
  const title =
    permission === 'unsupported'
      ? 'This browser has no notifications'
      : blocked
        ? 'Notifications are blocked for this site in the browser settings'
        : on
          ? 'Notifications on: a ticket that needs you raises one. Click to turn off'
          : 'Notify me when a ticket needs me. Click to turn on';
  return { on, disabled: blocked, title };
}

export async function toggle() {
  // Off only what shows on: wanted before the permission was reset asks again.
  if (notifyState(notify.wanted, notify.permission).on) {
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
  if (notify.wanted && notify.permission === 'granted') {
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
