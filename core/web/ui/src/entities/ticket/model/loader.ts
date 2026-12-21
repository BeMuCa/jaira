import type { FullTicket } from './full';

export interface PanelState {
  repo: string;
  id: string;
  ticket: FullTicket | null;
  loading: boolean;
  notFound: boolean;
  error: string;
}

export const emptyPanel: PanelState = { repo: '', id: '', ticket: null, loading: false, notFound: false, error: '' };

const statusOf = (e: unknown) => (e as { status?: number })?.status;
const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

// Loads the ticket the panel shows. Two rules, both tested:
//  - asking for another ticket (or repo) clears the old one at once, so the
//    panel never shows a ticket other than the one in the address;
//  - an answer that arrives after a newer ask is dropped, however late.
// Asking again for the same ticket (a live change) keeps what is shown until
// the new answer is in.
export function createLoader(get: (repo: string, id: string) => Promise<FullTicket>, onState: (s: PanelState) => void) {
  let s: PanelState = emptyPanel;
  let seq = 0;
  const set = (p: Partial<PanelState>) => {
    s = { ...s, ...p };
    onState(s);
  };
  return {
    // A write's answer: show it, and drop a read of the same ticket that was
    // asked for before the write. It is the state the write left, taken before
    // the push, so what came after it (another writer, what the push merged in)
    // is read again.
    put(repo: string, ticket: FullTicket) {
      if (repo !== s.repo || ticket.id !== s.ticket?.id) return;
      // A live read during the push may already show more than this answer: then
      // only read again. Stamps have a resolution of one second, and equal ones
      // show the answer, or the box would fall back to the text before the save.
      const older = Date.parse(ticket.updated_at) < Date.parse(s.ticket.updated_at);
      if (!older) set({ ticket, notFound: false, error: '' });
      void this.load(repo, s.id);
    },
    async load(repo: string, id: string) {
      const mine = ++seq;
      if (!repo || !id) return set({ ...emptyPanel });
      if (repo !== s.repo || id !== s.id) set({ ...emptyPanel, repo, id, loading: true });
      else set({ loading: true });
      try {
        const ticket = await get(repo, id);
        if (mine !== seq) return;
        set({ ticket, loading: false, notFound: false, error: '' });
      } catch (e) {
        if (mine !== seq) return;
        // A refetch that failed leaves the last good answer on screen.
        set({ loading: false, notFound: statusOf(e) === 404, error: statusOf(e) === 404 ? '' : message(e), ticket: statusOf(e) === 404 ? null : s.ticket });
      }
    },
  };
}
