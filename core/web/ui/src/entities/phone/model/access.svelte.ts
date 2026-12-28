import { onMount } from 'svelte';
import { message } from '@/shared/lib/message';
import { usePhone } from './phone.svelte';

// What a form that signs needs of this browser: whether it may, read on mount
// and again when the page comes back, and Unlock. access is '' until read.
// repo is the board shown, project its main checkout.
export function usePhoneAccess(repo: () => string, project: () => string) {
  const phone = usePhone();
  let isRead = $state(false);
  let unread = $state('');
  // A linked worktree: what a phone signs for it would be written in the main
  // checkout, not on the board shown.
  const isWorktree = () => project() !== repo();

  async function load() {
    try {
      // read only after load: before, no phone counts and it would lock.
      if (!isWorktree() && (await phone.load(repo()))) await phone.read();
      isRead = true;
      unread = '';
    } catch (e) {
      unread = message(e);
    }
  }
  onMount(() => {
    void load();
    const back = () => { if (document.visibilityState === 'visible') void load(); };
    document.addEventListener('visibilitychange', back);
    return () => document.removeEventListener('visibilitychange', back);
  });

  return {
    phone,
    get access(): '' | 'worktree' | 'unregistered' | 'locked' | 'open' {
      if (!isRead) return '';
      if (isWorktree()) return 'worktree';
      if (!phone.info?.phones.length) return 'unregistered';
      return phone.until === undefined ? 'locked' : 'open';
    },
    get unread() { return unread; },
    // Called straight inside a tap, for Safari.
    unlock: () => phone.unlock().then(() => { unread = ''; }, (e) => { unread = message(e); }),
  };
}
