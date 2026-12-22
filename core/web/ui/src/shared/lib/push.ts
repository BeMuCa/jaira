// The failed-push part of an answer: push_error without the not-queued text
// joined in front of it, which is shown on its own.
export function pushFailure({ push_error, not_queued }: { push_error?: string; not_queued?: string }) {
  return not_queued ? push_error?.slice(not_queued.length + 2) : push_error;
}
