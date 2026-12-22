// A stable key per checklist row, so the box a person is typing in stays the
// same element while items are added around it or the item is reworded: a row
// keeps the key of the item reading the same, else of the one it replaced.
export interface Row {
  key: number;
  text: string;
}

export function rowKeys(prev: Row[], texts: string[]): Row[] {
  const free = [...prev];
  const taken: (number | undefined)[] = texts.map((text, i) => {
    let j = free.findIndex((r, k) => r && r.text === text && k === i);
    if (j < 0) j = free.findIndex((r) => r && r.text === text);
    if (j < 0) return undefined;
    const { key } = free[j];
    delete free[j];
    return key;
  });
  let next = Math.max(0, ...prev.map((r) => r.key));
  return texts.map((text, i) => {
    let key = taken[i];
    if (key === undefined && free[i]) {
      key = free[i].key;
      delete free[i];
    }
    return { key: key ?? ++next, text };
  });
}
