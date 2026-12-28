// The epics created here, by repository and name: the Epics view shows them
// although a filter would hide them, until the person changes the filter. Kept
// for the tab, so a reload of the page does not hide them.
const KEY = 'jaira.fresh-epics';

type Made = { repo: string; name: string };

function read(): Made[] {
  try {
    const f = JSON.parse(sessionStorage.getItem(KEY) ?? '');
    if (Array.isArray(f)) return f.filter((m) => typeof m?.repo === 'string' && typeof m?.name === 'string');
  } catch {
    // nothing kept
  }
  return [];
}

// scroll: the epic the Epics view has yet to bring into sight.
export const fresh = $state({ made: read(), scroll: null as Made | null });

function keep(made: Made[]) {
  fresh.made = made;
  try {
    sessionStorage.setItem(KEY, JSON.stringify(made));
  } catch {
    // private mode: the list lives as long as the page
  }
}

export function addFresh(repo: string, name: string) {
  keep([...fresh.made, { repo, name }]);
  fresh.scroll = { repo, name };
}

export const forgetFresh = () => keep([]);
