// GET /api/messages. Every text in it is somebody else's.
export interface Notice {
  key: string;
  kind: string;
  label: string;
  section: string;
  your_move: boolean;
  read: boolean;
  at?: string;
  from?: string;
  // The whole id of the ticket it is about, and its short one.
  ticket?: string;
  handle?: string;
  title?: string;
  about?: string;
  branch?: string;
  commit?: string;
  text?: string;
  // What a question of a chat offers to answer.
  options?: string[];
  // Who wrote it, a Person's id, where it is a message.
  person?: string;
}
export const CHAT_QUESTION = 'chat_question';

// was: the ids of their other names.
export interface Person { id: string; name: string; was?: string[]; unread: number; talked: boolean }

// A ticket, a milestone or a person (a Person's id), one of the three, that a
// message names with @.
export interface Ref { name: string; ticket?: string; milestone?: string; person?: string; label: string }
export interface Line { out: boolean; from: string; at?: string; about?: string; text: string; refs?: Ref[] }

// blocked: why nothing can be sent to them, and what they have to do about it.
export interface Talk { with: string; lines: Line[]; unread: string[]; blocked?: string }

export interface Messages { notices: Notice[]; people: Person[]; talk: Talk | null; problems: string[]; said?: string }

export interface Milestone { id: string; name: string; goal: string; tickets: { id: string; handle: string; title: string; lane: string; done: boolean }[] }
