// "not pushed yet", one per ticket under `${repo}/${id}`. A push sends the
// whole repository's queue, so one that goes through answers for all of them.
export function notePush(notices: Record<string, string>, repo: string, id: string, error?: string) {
  if (error) notices[`${repo}/${id}`] = `Saved here, not pushed yet: ${error}`;
  else for (const k of Object.keys(notices)) if (k.startsWith(`${repo}/`)) delete notices[k];
}

// What a move that landed still has to say: the lane's filing that failed, and
// a definition of done none of which is ticked. '' when it has nothing.
export function moveNote(t: { trim_error?: string; dod_unticked?: number }) {
  const said = [];
  if (t.trim_error) said.push(`Moved, but not filed away: ${t.trim_error}`);
  if (t.dod_unticked) said.push(`Moved with none of its ${t.dod_unticked} Done when items ticked.`);
  return said.join(' ');
}
