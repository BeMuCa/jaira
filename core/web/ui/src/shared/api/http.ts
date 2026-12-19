// An error answer keeps its status, so a caller can tell a 404 from a crash.
export class HttpError extends Error {
  status: number;
  constructor(message: string, status: number) {
    super(message);
    this.status = status;
  }
}

// The one place the page talks to 'jaira web'. Every endpoint answers JSON, and
// an error answers {"error": "..."} with a non-2xx status.
export async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(path, {
    ...init,
    headers: { 'Content-Type': 'application/json', ...init?.headers },
  });
  const body = await res.json().catch(() => ({}));
  if (!res.ok) {
    throw new HttpError(body.error ?? `${res.status} ${res.statusText}`, res.status);
  }
  return body as T;
}
