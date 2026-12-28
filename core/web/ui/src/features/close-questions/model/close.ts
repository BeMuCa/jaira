import type { ChatQuestion, OpenQuestion } from '@/entities/message';

const DAY_MS = 24 * 60 * 60 * 1000;

// The files of those asked more than a day ago: what one mostly wants to clear away.
// One that does not say when is left to the person.
export const olderThanADay = (all: readonly OpenQuestion[], now: number) =>
  all.filter((q) => q.asked !== undefined && now - Date.parse(q.asked) > DAY_MS).map((q) => q.file);

// What to say of who asked; '' while that session runs.
export const askerText = ({ asker }: Pick<ChatQuestion, 'asker'>) =>
  (asker === 'gone' ? 'The session that asked has ended: nobody waits for the answer.'
    : asker === 'unknown' ? 'It is not known which session asked, or whether it still runs.' : '');
