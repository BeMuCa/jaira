import type { Settings, SettingsPatch } from './types';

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

export const choiceLabel = (v: string) => (v === '' ? 'none' : v);

// The default board selection as the PATCH sends it: the ids and names that are on.
export const selection = (db: Settings['default_board']) => ({
  lanes: db.lanes.filter((l) => l.on).map((l) => l.id),
  options: db.options.filter((o) => o.on).map((o) => o.name),
});

// The chat model row's second line: what applies, and where from.
export const chatModelNote = (s: Pick<Settings, 'chat_model' | 'chat_model_effective' | 'chat_model_source'>) =>
  s.chat_model
    ? `Chats start on ${s.chat_model}, from .jaira/chat-model, shared with the board.`
    : s.chat_model_effective
      ? `None set for the board: chats start on ${s.chat_model_effective} ${s.chat_model_source}.`
      : 'None set: chats start on the account default.';

// The server's answer after one row's write. Ticks in the default board are
// local until that row is saved, so another row's answer keeps them.
export const afterWrite = (local: Settings | null, server: Settings, p: SettingsPatch): Settings =>
  local && !p.default_board ? { ...server, default_board: local.default_board } : server;
