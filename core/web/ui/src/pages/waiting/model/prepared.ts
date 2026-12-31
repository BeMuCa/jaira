// What the cockpit made ready before anybody pressed (46EQD5): the page fetches
// it once unlocked, and a press on Translate or Explain shows it at once.
import { t } from '../../../../../../mod/builtin/jaira-cockpit/hooks/texts.ts';
import type { Card } from './waiting.ts';

// By the ticket's handle: its texts in the person's language, and the sentence
// on each review note.
export type Prepared = Readonly<Record<string, { texts: Record<string, string>; reasons: Record<string, string> }>>;

// The answer Translate would get; undefined where a text on the card is not in
// it: the ticket changed since, and the cockpit is asked.
export function translationOf(card: Card, prepared: Prepared): string | undefined {
  const texts = prepared[card.id]?.texts ?? {};
  let isWhole = true;
  const has = (text: string) => {
    if (text !== '' && !Object.hasOwn(texts, text)) isWhole = false;
    return text;
  };
  [card.title, card.goal, card.what, card.why, ...card.notes.map((n) => n.text)].forEach(has);
  // The cockpit keys the light's reason by its English words, whatever language the page speaks.
  const reason = card.light.reasons[0];
  if (reason !== undefined) has(t.lightReason(reason));
  return isWhole ? JSON.stringify(texts) : undefined;
}

export function reasonOn(card: Card, note: string, prepared: Prepared): string | undefined {
  const reasons = prepared[card.id]?.reasons ?? {};
  return Object.hasOwn(reasons, note) ? reasons[note] : undefined;
}
