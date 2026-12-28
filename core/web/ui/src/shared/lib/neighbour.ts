// j and k step through the tickets of the open ticket's lane, in the order the
// board shows them; the ends stay where they are. A ticket the board does not
// hold (filed, or on another board) has no neighbours.
export function neighbour(
  lanes: Record<string, { id: string; handle: string }[]>,
  open: string,
  dir: 1 | -1,
): string | null {
  for (const list of Object.values(lanes)) {
    const i = list.findIndex((t) => t.id === open || t.handle === open);
    if (i < 0) continue;
    return list[Math.min(list.length - 1, Math.max(0, i + dir))].id;
  }
  return null;
}
