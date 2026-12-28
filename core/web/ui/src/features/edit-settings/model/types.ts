// What /api/repos/<repo>/settings answers: every setting the terminal's
// settings screen (S) edits. chat_model is the board's own (.jaira/chat-model);
// chat_model_effective is what chats start on and chat_model_source says why.
export interface DefaultLane {
  id: string;
  name: string;
  on: boolean;
}

export interface DefaultOption {
  name: string;
  on: boolean;
}

export interface Settings {
  logbook_days: number;
  dispatch: string;
  dispatch_choices: string[];
  chat_model: string;
  chat_model_choices: string[];
  chat_model_effective: string;
  chat_model_source: string;
  language: string;
  language_choices: string[];
  default_board: { lanes: DefaultLane[]; options: DefaultOption[]; warnings: string[]; version: string };
}

// A patch names only what changes; the server refuses what it does not know.
export type SettingsPatch = Partial<Pick<Settings, 'logbook_days' | 'dispatch' | 'chat_model' | 'language'>> & {
  default_board?: { lanes: string[]; options: string[]; version: string };
};
