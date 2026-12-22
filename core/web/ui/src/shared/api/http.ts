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

// The one place the page talks to 'jaira web'. Every endpoint answers JSON, and
// an error answers {"error": "..."} with a non-2xx status.
export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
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
    throw new HttpError(body.error ?? `${res.status} ${res.statusText}`, res.status, body.stale === true);
  }
  return body as T;
}
