// The words of the page's main buttons and of its acceptance cards: the
// cockpit's own (hooks/words.ts, F99985), so that one thing has one name, and
// below them those of buttons only the page has.
import { langOf, wordsFor, type Lang, type Words } from '../../../../../mod/builtin/jaira-cockpit/hooks/words.ts';

export { langOf, type Lang };

const EN = {
  unlock: 'Unlock to decide',
  lock: 'Lock',
  looked: 'I have looked',
  goOnHere: 'Go on on this computer',
  all: 'All',
  acceptance: 'Acceptance',
  questions: 'Questions',
  sending: 'sending…',
  waitingCockpit: 'waiting for the cockpit…',
  sentWaiting: 'sent, waiting for the cockpit…',
  carrying: 'the cockpit is carrying it out…',
  starting: 'starting…',
  passing: 'passing it on…',
  pressed: 'done',
  waits: (time: string) => `waits ${time}`,
  recommendation: 'Recommendation:',
  language: 'Language',
  noDod: 'no DoD checklist',
};
type Own = typeof EN;

const DE: Own = {
  unlock: 'Zum Entscheiden entsperren',
  lock: 'Sperren',
  looked: 'Habe nachgesehen',
  goOnHere: 'Auf diesem Rechner weiter',
  all: 'Alle',
  acceptance: 'Abnahme',
  questions: 'Fragen',
  sending: 'sendet…',
  waitingCockpit: 'wartet aufs Cockpit…',
  sentWaiting: 'gesendet, wartet aufs Cockpit…',
  carrying: 'das Cockpit führt es aus…',
  starting: 'startet…',
  passing: 'wird weitergegeben…',
  pressed: 'erledigt',
  waits: time => `wartet ${time}`,
  recommendation: 'Empfehlung:',
  language: 'Sprache',
  noDod: 'keine DoD-Liste',
};

const RU: Own = {
  unlock: 'Разблокировать для решения',
  lock: 'Заблокировать',
  looked: 'Всё просмотрено',
  goOnHere: 'Продолжить на этом компьютере',
  all: 'Все',
  acceptance: 'Приёмка',
  questions: 'Вопросы',
  sending: 'отправляю…',
  waitingCockpit: 'жду кокпит…',
  sentWaiting: 'отправлено, жду кокпит…',
  carrying: 'кокпит выполняет…',
  starting: 'запускаю…',
  passing: 'передаю…',
  pressed: 'готово',
  waits: time => `ждёт ${time}`,
  recommendation: 'Рекомендация:',
  language: 'Язык',
  noDod: 'нет списка DoD',
};

const OWN: Record<Lang, Own> = { en: EN, de: DE, ru: RU };

export type PageWords = Words & Own;

// The first that says something: the switch of this browser, the computer's
// "language" setting, the browser's own.
export const pickLang = (chosen: string, setting: string, browser: string): Lang => langOf(chosen || setting || browser);

export const pageWords = (language: string | undefined): PageWords => ({ ...wordsFor(language), ...OWN[langOf(language)] });
