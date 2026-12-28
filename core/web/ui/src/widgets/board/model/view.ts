// How a phone shows the lanes: one at a time to swipe, or all below each other
// to unfold.
export type View = 'swipe' | 'list';

interface Kept {
  view: View;
  // The lanes unfolded in the list, by id.
  open: string[];
}

const VIEW = 'jaira.board.view';
const openKey = (project: string) => `jaira.board.open:${project}`;

// What this browser kept: the view for every project, the open lanes for this
// one. A browser may refuse its storage, already on naming it: then the page
// starts as on the first visit, and again whenever the board comes back.
export function recall(project: string, storage = () => localStorage): Kept {
  try {
    return { view: storage().getItem(VIEW) === 'list' ? 'list' : 'swipe', open: ids(storage().getItem(openKey(project))) };
  } catch {
    return { view: 'swipe', open: [] };
  }
}

// Only what was tapped is written, over what the storage holds by now: another
// tab may have kept lanes since this one read them.
export const keepView = (view: View, storage = () => localStorage) => write(VIEW, view, storage);
export function keepLane(project: string, id: string, isOpen: boolean, storage = () => localStorage) {
  const others = recall(project, storage).open.filter((x) => x !== id);
  write(openKey(project), JSON.stringify(isOpen ? [...others, id] : others), storage);
}

function write(key: string, value: string, storage: () => Storage) {
  try {
    storage().setItem(key, value);
  } catch {
    // Refused or full: the page goes on without.
  }
}

function ids(text: string | null): string[] {
  try {
    const v: unknown = JSON.parse(text ?? '[]');
    return Array.isArray(v) ? v.filter((id) => typeof id === 'string') : [];
  } catch {
    return [];
  }
}

export const toggled = (list: string[], id: string) => (list.includes(id) ? list.filter((x) => x !== id) : [...list, id]);
