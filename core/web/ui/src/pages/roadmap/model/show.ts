// "Show on board" puts the milestone into the board filter the way the
// terminal's b does (setFilterTerm): the milestone: condition is replaced, every
// other condition stays as typed.
import { setTerm } from '../../../shared/lib/filterterm.ts';

export const withMilestone = (filter: string, label: string): string => setTerm(filter, 'milestone', [label]);
