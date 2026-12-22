// "not pushed yet", one per ticket under `${repo}/${id}`. A push sends the
// whole repository's queue, so one that goes through answers for all of them.
export function notePush(notices: Record<string, string>, repo: string, id: string, error?: string) {
  if (error) notices[`${repo}/${id}`] = `Saved here, not pushed yet: ${error}`;
  else for (const k of Object.keys(notices)) if (k.startsWith(`${repo}/`)) delete notices[k];
}

// The failed-push part of an answer: push_error without the not-queued text
// joined in front of it, which queuedOf shows.
export function pushFailure({ push_error, not_queued }: { push_error?: string; not_queued?: string }) {
  return not_queued ? push_error?.slice(not_queued.length + 2) : push_error;
}

// What could not be queued, under `${repo}/${id}/${milestone}`. Nothing sends it
// later, so only a write of that milestone on that ticket that goes through (it
// queues the whole file) or a dismiss, both with no message, clears it.
// The id is empty for a write of the roadmap page, which is of no ticket.
export function noteQueue(queued: Record<string, string>, repo: string, id: string, milestone: string, message?: string) {
  if (message) queued[`${repo}/${id}/${milestone}`] = message;
  else delete queued[`${repo}/${id}/${milestone}`];
}

// A ticket's not-queued warnings, as [milestone, message]; the roadmap page's under the id ''.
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
