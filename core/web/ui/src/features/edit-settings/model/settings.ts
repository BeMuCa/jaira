import type { Settings } from './types';

export const MAX_DAYS = 9999;

// The logbook window is typed: whole days, 0 hides the logbook. Refused here
// with the words the row shows; the server refuses the same.
export function parseDays(text: string): { days: number } | { error: string } {
  const t = text.trim();
  if (!/^\d+$/.test(t)) return { error: `A number of days, 0 to ${MAX_DAYS}` };
  const days = Number(t);
  return days > MAX_DAYS ? { error: `A number of days, 0 to ${MAX_DAYS}` } : { days };
}

// A select's options: the server's choices, plus the value the file holds when
// it is none of them (written by hand), so the row never shows a lie.
export const withCurrent = (choices: string[], current: string) =>
  current === '' || choices.includes(current) ? choices : [...choices, current];

// The words for the values the server offers; any other value is shown as it is.
const CHOICE_LABELS = new Map([['', 'None'], ['none', 'None'], ['lanes', 'One per lane'], ['worker', 'One worker'], ['sonnet', 'Sonnet'], ['haiku', 'Haiku'], ['opus', 'Opus']]);
export const choiceLabel = (v: string) => CHOICE_LABELS.get(v) ?? v;

// The default board selection as the PATCH sends it: the ids and names that are
// on, and the version that was read.
export const selection = (db: Settings['default_board']) => ({
  lanes: db.lanes.filter((l) => l.on).map((l) => l.id),
  options: db.options.filter((o) => o.on).map((o) => o.name),
  version: db.version,
});

// The chat model row's second line: what applies, and where from.
export const chatModelNote = (s: Pick<Settings, 'chat_model' | 'chat_model_effective' | 'chat_model_source'>) =>
  s.chat_model
    ? `Chats start on ${s.chat_model}, from .jaira/chat-model, shared with the board.`
    : s.chat_model_effective
      ? `None set for the board: chats start on ${s.chat_model_effective} ${s.chat_model_source}.`
      : 'None set: chats start on the account default.';

// Ticks not saved yet, by 'lanes:<id>' or 'options:<name>'.
export type Ticks = Record<string, boolean>;

export const withTicks = (db: Settings['default_board'], ticks: Ticks): Settings['default_board'] => ({
  ...db,
  lanes: db.lanes.map((l) => ({ ...l, on: ticks[`lanes:${l.id}`] ?? l.on })),
  options: db.options.map((o) => ({ ...o, on: ticks[`options:${o.name}`] ?? o.on })),
});

// What stays unsaved after a board save: all but what was sent and not ticked
// again since.
export const unsent = (ticks: Ticks, sent: Ticks): Ticks =>
  Object.fromEntries(Object.entries(ticks).filter(([k, on]) => sent[k] !== on));

export const boardTicks = (db: Settings['default_board']): Ticks =>
  Object.fromEntries([
    ...db.lanes.map((l) => [`lanes:${l.id}`, l.on]),
    ...db.options.map((o) => [`options:${o.name}`, o.on]),
  ]);

// A value put back to what the server holds is not unsaved, unless that row's
// save is out: then it is a change the answer must not take away.
export const settle = (
  days: string | null,
  ticks: Ticks,
  s: Pick<Settings, 'logbook_days' | 'default_board'>,
  saving: { days?: number; board?: number },
) => ({
  days: !saving.days && days === String(s.logbook_days) ? null : days,
  ticks: saving.board ? ticks : unsent(ticks, boardTicks(s.default_board)),
});
