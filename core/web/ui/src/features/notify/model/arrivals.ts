import type { BoardData, BoardTicket } from '@/entities/board';

// What a ticket looked like when last seen: the lane it was in and the
// question it carried.
export type Seen = Map<string, { lane: string; question: string }>;

export interface Arrival {
  id: string;
  handle: string;
  title: string;
  lane: string; // the lane's name
  question: string;
}

const questionOf = (t: BoardTicket) => (typeof t.question === 'string' ? t.question : '');

export const snapshot = (data: BoardData): Seen => {
  const out: Seen = new Map();
  for (const [lane, tickets] of Object.entries(data.tickets)) {
    for (const t of tickets) out.set(t.id, { lane, question: questionOf(t) });
  }
  return out;
};

// The tickets that came to need a person since prev: they entered a human lane
// or carry a question they did not carry before. One entry per ticket however
// many reasons it has. No prev (first look at this board) says nothing: what
// was waiting already is not an arrival.
export function arrivals(prev: Seen | null, data: BoardData): Arrival[] {
  if (!prev) return [];
  const human = new Map(data.lanes.filter((l) => l.kind === 'human').map((l) => [l.id, l.name]));
  const out: Arrival[] = [];
  for (const [lane, tickets] of Object.entries(data.tickets)) {
    for (const t of tickets) {
      const before = prev.get(t.id);
      const question = questionOf(t);
      const entered = human.has(lane) && before?.lane !== lane;
      const asked = question !== '' && question !== (before?.question ?? '');
      if (entered || asked) out.push({ id: t.id, handle: t.handle, title: t.title, lane: human.get(lane) ?? lane, question });
    }
  }
  return out;
}
