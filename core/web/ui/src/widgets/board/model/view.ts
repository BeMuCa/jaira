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
// starts as on the first visit and forgets on a reload.
export function recall(project: string, storage = () => localStorage): Kept {
  try {
    return { view: storage().getItem(VIEW) === 'list' ? 'list' : 'swipe', open: ids(storage().getItem(openKey(project))) };
  } catch {
    return { view: 'swipe', open: [] };
  }
}

export function keep(project: string, { view, open }: Kept, storage = () => localStorage) {
  try {
    storage().setItem(VIEW, view);
    storage().setItem(openKey(project), JSON.stringify(open));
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
