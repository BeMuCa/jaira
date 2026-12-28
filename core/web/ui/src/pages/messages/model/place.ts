export type Tab = 'notifications' | 'chat';

// Where the page is, as the address says (Route.at): 'chat/<person>' is the
// conversation with them, 'chat' the people, and anything else the notifications.
export function placeOf(at: string): { tab: Tab; person: string } {
  const [tab, person = ''] = at.split('/');
  return tab === 'chat' ? { tab, person } : { tab: 'notifications', person: '' };
}
export const atOf = (tab: Tab, person = '') => (tab === 'chat' ? `chat${person ? `/${person}` : ''}` : '');
