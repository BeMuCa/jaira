export type Tab = 'tickets' | 'epics' | 'new';

export const TABS: readonly { tab: Tab; label: string }[] = [
  { tab: 'tickets', label: 'All tickets' },
  { tab: 'epics', label: 'Epics' },
  { tab: 'new', label: 'New ticket' },
];

// The tab stands in the address as its hash. Without one it is Epics: that is
// what a link from before the tabs opens.
export const tabOf = (hash: string): Tab => TABS.find((t) => `#${t.tab}` === hash)?.tab ?? 'epics';
