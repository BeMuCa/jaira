// The names the assignee box proposes: whoever holds or wrote one of the
// tickets, each once whatever its case, in the alphabet's order.
export function peopleOf(tickets: { assignee?: string; creator?: unknown }[]): string[] {
  const seen = new Map<string, string>();
  for (const t of tickets) {
    for (const name of [t.assignee, t.creator]) {
      if (typeof name === 'string' && name && !seen.has(name.toLowerCase())) seen.set(name.toLowerCase(), name);
    }
  }
  return [...seen.values()].sort((a, b) => a.localeCompare(b));
}
