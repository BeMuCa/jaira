// The failed-push part of an answer: push_error without the not-queued text
// joined in front of it, which is shown on its own.
export function pushFailure({ push_error, not_queued }: { push_error?: string; not_queued?: string }) {
  return not_queued ? push_error?.slice(not_queued.length + 2) : push_error;
}

// What a write put into the remote's queue, by ticket or milestone ID, and what
// it could not.
export interface Recorded {
  queued?: string[];
  unqueued?: Record<string, string>; // ID to what to do about it
}

// Told when a write is sent; what it returns is told the answer. The ticket
// store registers it, to order the warnings of overlapping writes.
// under is the ticket of a milestone write (noteRecorded).
let sending = (_repo: string, _under?: string) => (_a: Recorded) => {};
export const watchSends = (f: typeof sending) => (sending = f);

// Every write of the page goes through this: it takes the send number before
// fn and tells the answer after it.
export function noted<T>(repo: string, fn: () => Promise<T>, under?: string): Promise<T> {
  const note = sending(repo, under);
  return fn().then((a) => (note(a as Recorded), a));
}
