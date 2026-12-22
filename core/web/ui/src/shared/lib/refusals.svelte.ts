// Refusals told on the page because nothing else is left to show them, by the
// change: the key names the action and everything the request sends. Only the
// same change sent again ends a line: one line too many is better than a change
// that failed in silence. what and why are what the page says; again, where
// set, brings back what was typed.
type Line = { what: string; why: string; again?: () => void };

export function createRefusals() {
  let lines = $state<Record<string, Line>>({});
  const asked: Record<string, number> = {}; // sends per change: the newest one decides what the page says
  return {
    get lines() {
      return lines;
    },
    // Leaves asked: a send from before must not outrank a later one.
    clear() {
      lines = {};
    },
    dismiss(key: string) {
      delete lines[key];
    },
    // Called when the change is sent; the answer's refusal, if it has nowhere
    // else to go, is told with the function returned.
    send(key: string) {
      const n = (asked[key] = (asked[key] ?? 0) + 1);
      delete lines[key];
      return (what: string, why: string, again?: () => void) => {
        if (n === asked[key]) lines[key] = { what, why, again };
      };
    },
  };
}
