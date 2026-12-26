// The one place the page talks to 'jaira web'. Every endpoint answers JSON, and
// an error answers {"error": "..."} with a non-2xx status.
// What 'jaira web' itself says no to: it did nothing. Any other failure may have
// come after it did.
// kind names the refusal where there are short words for it; missing are the
// fields a form was sent without.
export class Refused extends Error {
  readonly kind?: string;
  readonly missing: string[];
  constructor(message: string, kind?: string, missing: string[] = []) {
    super(message);
    this.kind = kind;
    this.missing = missing;
  }
}

export async function requestAny<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    if (body.error !== undefined) throw new Refused(body.error, body.kind || undefined, body.missing);
    throw new Error(`${res.status} ${res.statusText}`);
  }
  return body as T;
}

// The project this page shows. Set once, before anything is asked for: another
// project is another load of the page, so no answer and no press of one can
// land in the other.
let project: string | undefined;
export const useProject = (key: string) => { project = key; };

export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  if (project === undefined) throw new Error('no project is chosen');
  return requestAny(`/p/${encodeURIComponent(project)}${path}`, init);
}
