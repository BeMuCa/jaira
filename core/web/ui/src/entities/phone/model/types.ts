import type { Outcome } from '../../../../../../mod/builtin/jaira-cockpit/hooks/phone-words.ts';

// GET /api/phone.
export interface Decided { ticket: string; state: 'waiting' | 'taken' | 'unclear' | 'done'; received: string; ended?: string; moved: boolean; text: string; outcome?: Outcome }
export interface PhoneInfo {
  host: string;
  now: number;
  session_seconds: number;
  enrolling: boolean;
  phones: string[];
  cockpit?: string;
  decisions: Decided[];
}
