// The one place the page talks to 'jaira web'. Every endpoint answers JSON, and
// an error answers {"error": "..."} with a non-2xx status.
// What 'jaira web' itself says no to: it did nothing. Any other failure may have
// come after it did.
// kind names the refusal where there are short words for it; missing are the
// fields a form was sent without. made is what became of the very same press
// when it was sent before, before that of another one under its number.
export class Refused extends Error {
  readonly kind?: string;
  readonly missing: string[];
  readonly made?: unknown;
  readonly before?: unknown;
  constructor(message: string, kind?: string, { missing = [], made, before }: { missing?: string[]; made?: unknown; before?: unknown } = {}) {
    super(message);
    this.kind = kind;
    this.missing = missing;
    this.made = made;
    this.before = before;
  }
}

// A read whose answer never comes, after a sleep or on another network, is given
// up, or it would keep one of the six connections a browser has to one address.
// Longer than the list of projects takes at the most (answerWithin in hub.go). A
// write has no limit here: it may have been done.
export const READ_MS = 15_000;

export async function requestAny<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    // no-store: a browser lets a second read of one address wait for the first.
    ...(init?.method === undefined && { signal: AbortSignal.timeout(READ_MS), cache: 'no-store' }),
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  });
  // One cut off halfway is no answer.
  if (res.ok) return (await res.json()) as T;
  const body = await res.json().catch(() => ({}));
  if (body.error !== undefined) throw new Refused(body.error, body.kind || undefined, body);
  throw new Error(`${res.status} ${res.statusText}`);
}

// The project this page shows. Set once, before anything is asked for: another
// project is another load of the page, so no answer and no press of one can
// land in the other.
let project: string | undefined;
export const useProject = (key: string) => { project = key; };
export function projectKey(): string {
  if (project === undefined) throw new Error('no project is chosen');
  return project;
}

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  return requestAny(`/p/${encodeURIComponent(projectKey())}${path}`, init);
}
