export type Tab = 'notifications' | 'chat';

// Where the page is, as its address says: '#chat/<person>' is the conversation with
// them, '#chat' the people, and anything else the notifications.
export function placeOf(hash: string): { tab: Tab; person: string } {
  const [tab, person = ''] = hash.replace(/^#/, '').split('/');
  return tab === 'chat' ? { tab, person } : { tab: 'notifications', person: '' };
}
export const hashOf = (tab: Tab, person = '') => `#${tab}${person ? `/${person}` : ''}`;
