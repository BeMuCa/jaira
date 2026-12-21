// "not pushed yet", one per ticket under `${repo}/${id}`. A push sends the
// whole repository's queue, so one that goes through answers for all of them.
export function notePush(notices: Record<string, string>, repo: string, id: string, error?: string) {
  if (error) notices[`${repo}/${id}`] = `Saved here, not pushed yet: ${error}`;
  else for (const k of Object.keys(notices)) if (k.startsWith(`${repo}/`)) delete notices[k];
}
