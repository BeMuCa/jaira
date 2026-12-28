// What Restore out of a toast says. Pure. back are handles that are on the
// board again, stayed the ones that are not, warnings what the server said of
// those that are.
export function restoredText(back: string[], stayed: { handle: string; why: string }[], warnings: string[]): string {
  const said = [];
  if (back.length) said.push(back.length === 1 ? `${back[0]} is back on the board` : `${back.length} tickets are back on the board`);
  if (stayed.length) said.push(`Not restored: ${stayed.map((s) => `${s.handle} (${s.why})`).join('; ')}`);
  return [...said, ...new Set(warnings)].join('. ');
}
