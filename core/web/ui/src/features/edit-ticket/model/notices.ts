// "not pushed yet", one per ticket under `${repo}/${id}`. A push sends the
// whole repository's queue, so one that goes through answers for all of them.
export function notePush(notices: Record<string, string>, repo: string, id: string, error?: string) {
  if (error) notices[`${repo}/${id}`] = `Saved here, not pushed yet: ${error}`;
  else for (const k of Object.keys(notices)) if (k.startsWith(`${repo}/`)) delete notices[k];
}

export { pushFailure } from '../../../shared/lib/push.ts';

// What could not be queued, under `${repo}/${id}/${milestone}`. Nothing sends it
// later, so only a write of that milestone on that ticket that goes through (it
// queues the whole file) or a dismiss, both with no message, clears it.
// The id is empty for a write of the roadmap page, which is of no ticket; the
// milestone is empty for a write of the ticket itself.
export function noteQueue(queued: Record<string, string>, repo: string, id: string, milestone: string, message?: string) {
  if (message) queued[`${repo}/${id}/${milestone}`] = message;
  else delete queued[`${repo}/${id}/${milestone}`];
}

// What a write put into the remote's queue, by ticket or milestone ID, and what
// it could not.
export interface Recorded {
  queued?: string[];
  unqueued?: Record<string, string>; // ID to what to do about it
}

// Files the answer of the write sent as the nth: the warning of each queued ID
// goes, each unqueued ID gets its own. A write that changed nothing may name no
// ID and then clears nothing. Of two writes of one ID the one sent last decides,
// so an ID a later write has spoken for is left alone.
//
// under says whose IDs the answer names. Left out, tickets: each warning stands
// at its ticket. For a milestone write it is the ticket whose panel made it, or
// '' for the roadmap page. The panel's queued milestone write sends the whole
// file, so it ends the roadmap's warning too.
export function noteRecorded(
  queued: Record<string, string>, answered: Record<string, number>, repo: string, n: number, a: Recorded, under?: string,
) {
  const outcomes = [...(a.queued ?? []).map((id) => [id, '']), ...Object.entries(a.unqueued ?? {})];
  for (const [id, message] of outcomes) {
    const k = `${repo}/${id}`;
    if (n < (answered[k] ?? 0)) continue;
    answered[k] = n;
    if (under === undefined) noteQueue(queued, repo, id, '', message);
    else {
      noteQueue(queued, repo, under, id, message);
      if (under && !message) noteQueue(queued, repo, '', id);
    }
  }
}

// A ticket's not-queued warnings, as [milestone, message], its own under the
// milestone ''; the roadmap page's are under the id ''.
export function queuedOf(queued: Record<string, string>, repo: string, id: string): [string, string][] {
  const under = `${repo}/${id}/`;
  return Object.entries(queued).flatMap(([k, v]) => (k.startsWith(under) ? [[k.slice(under.length), v]] : []));
}

// What a move that landed still has to say: the lane's filing that failed, and
// a definition of done none of which is ticked. '' when it has nothing.
export function moveNote(t: { trim_error?: string; dod_unticked?: number }) {
  const said = [];
  if (t.trim_error) said.push(`Moved, but not filed away: ${t.trim_error}`);
  if (t.dod_unticked) said.push(`Moved with none of its ${t.dod_unticked} Done when items ticked.`);
  return said.join(' ');
}
