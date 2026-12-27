import { usePhone } from '@/entities/phone';
import { Refused } from '@/shared/api';
import type { Signing } from '../api/write';
import type { TicketForm } from './types';

// What stands between this page and a write. open: nothing. locked: Face ID.
// unregistered: this computer knows no phone. never: nobody can sign here.
type Access = 'open' | 'locked' | 'unregistered' | 'never';

// The right to write from this page: given on the computer itself, a phone's
// signature elsewhere.
export function useWriter() {
  const phone = usePhone();
  // undefined until it is known.
  let isSigned = $state<boolean>();

  const access = $derived.by((): Access | undefined => {
    if (isSigned === undefined) return undefined;
    if (!isSigned) return 'open';
    if (!phone.info) return 'never';
    if (phone.info.phones.length === 0) return 'unregistered';
    return phone.until === undefined ? 'locked' : 'open';
  });

  return {
    get access() { return access; },
    get isReady() { return phone.isReady; },
    unlock: phone.unlock,
    // Asked again each time the page is looked at: the session may have ended,
    // or been opened on another page.
    async look(form: TicketForm) {
      if (form.read_only) {
        await phone.load();
        await phone.read();
      }
      isSigned = !!form.read_only;
    },
    // How the write under this number is signed, undefined where it needs none.
    async signing(id: string): Promise<Signing | undefined> {
      if (!isSigned) return undefined;
      const open = await phone.read();
      if (!open) throw new Refused('The page is locked. Unlock it with Face ID and press again; what you typed is kept.', 'locked');
      return { open, id, at: phone.here() };
    },
  };
}
export type Writer = ReturnType<typeof useWriter>;
