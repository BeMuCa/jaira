// An error answer keeps its status, so a caller can tell a 404 from a crash.
export class HttpError extends Error {
  status: number;
  stale: boolean; // the file changed on disk since it was read
  constructor(message: string, status: number, stale = false) {
    super(message);
    this.status = status;
    this.stale = stale;
  }
}

// What 'jaira web' itself says no to: it did nothing. Any other failure may have
// come after it did. kind names the refusal where there are short words for it.
export class Refused extends HttpError {
  readonly kind?: string;
  // What became of the very same signed change, sent before: it went through.
  readonly made?: unknown;
  // What became of another change sent before under the same number.
  readonly before?: unknown;
  constructor(message: string, kind?: string, status = 0, stale = false, made?: unknown, before?: unknown) {
    super(message, status, stale);
    this.kind = kind;
    this.made = made;
    this.before = before;
  }
}

// A read whose answer never comes, after a sleep or on another network, is given
// up, or it would keep one of the six connections a browser has to one address.
// Longer than the list of projects takes at the most (answerWithin in hub.go). A
// write has no limit here: it may have been done.
export const READ_MS = 15_000;

// The one place the page talks to 'jaira web'. Every endpoint answers JSON, and
// an error answers {"error": "..."} with a non-2xx status.
export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    // no-store: a browser lets a second read of one address wait for the first.
    ...(init?.method === undefined && { signal: AbortSignal.timeout(READ_MS), cache: 'no-store' }),
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  });
  // Only an error answer may lack JSON. A 2xx body that cannot be read broke
  // off on the way, and handing it on as {} would replace what is on screen.
  const body = await res.json().catch(() => {
    if (res.ok) throw new HttpError('the answer from jaira web broke off or is not JSON', res.status);
    return {};
  });
  if (!res.ok) {
    if (body.error !== undefined) throw new Refused(body.error, body.kind || undefined, res.status, body.stale === true, body.made, body.before);
    throw new HttpError(`${res.status} ${res.statusText}`, res.status);
  }
  return body as T;
}

// The project the page at /waiting shows. Set once, before anything is asked
// for: another project is another load of the page, so no answer and no press
// of one can land in the other.
let project: string | undefined;
export const useProject = (key: string) => { project = key; };

export function projectKey(): string {
  if (project === undefined) throw new Error('no project is chosen');
  return project;
}

export async function projectRequest<T>(path: string, init?: RequestInit): Promise<T> {
  return request(`/p/${encodeURIComponent(projectKey())}${path}`, init);
}
