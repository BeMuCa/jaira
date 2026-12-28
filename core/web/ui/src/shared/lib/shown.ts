import { message } from './message.ts';

export interface Shown<T> {
  data: T | null;
  error: string;
}

// What a page shows of one repo, when answers can come late. The rules of
// entities/ticket/model/loader.ts for data with no id and no stamp:
//  - another repo clears the data at once;
//  - a read's answer is shown only while it is the newest ask;
//  - a write's answer is shown unless a write sent later has answered, or
//    another repo is shown; then the repo shown is read again, which also
//    drops the reads already out.
export function createShown<T>(get: (repo: string) => Promise<T>, onState: (s: Shown<T>) => void) {
  let repo = '';
  let s: Shown<T> = { data: null, error: '' };
  let reading = 0;
  let sent = 0;
  let landed = 0; // the newest sent write that was answered
  const set = (next: Shown<T>) => onState((s = next));

  async function load(r: string) {
    if (r !== repo) {
      repo = r;
      set({ data: null, error: '' });
    }
    const mine = ++reading;
    try {
      const data = await get(r);
      if (mine === reading) set({ data, error: '' });
    } catch (e) {
      // A read that failed leaves the last good answer on screen.
      if (mine === reading) set({ data: s.data, error: message(e) });
    }
  }

  return {
    load,
    // Resolves to the answer, or to null when another repo is shown by then:
    // the caller then has nothing to say about it. Throws a refusal at once.
    // The repo shown is read again either way, not waited for.
    async write<W extends T>(fn: () => Promise<W>): Promise<W | null> {
      const r = repo;
      const n = ++sent;
      let data: W;
      try {
        data = await fn();
      } catch (e) {
        void load(repo);
        if (r !== repo) return null;
        throw e;
      }
      if (r === repo && n > landed) {
        landed = n;
        set({ data, error: '' });
      }
      // Also after a switch: what was saved may belong to the person, not to r.
      void load(repo);
      return r === repo ? data : null;
    },
  };
}
