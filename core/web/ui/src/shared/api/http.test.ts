import { test } from 'node:test';
import assert from 'node:assert/strict';
import { READ_MS, request } from './http.ts';

const answering = (body: BodyInit | null, status: number) => {
  globalThis.fetch = async () => new Response(body, { status });
};
const brokenOff = () =>
  new ReadableStream({
    start(c) {
      c.enqueue(new TextEncoder().encode('{"lanes":['));
    },
    pull(c) {
      c.error(new TypeError('network error'));
    },
  });

const unreadable: [string, () => BodyInit | null][] = [
  ['broken off', brokenOff],
  ['cut short', () => '{"lanes":['],
  ['empty', () => ''],
  ['no body', () => null],
  ['not JSON', () => '<html>'],
];

for (const [name, body] of unreadable) {
  test(`a 2xx answer that is ${name} rejects`, async () => {
    answering(body(), 200);
    await assert.rejects(request('/x'), { status: 200, message: /broke off or is not JSON/ });
  });
  test(`an error answer that is ${name} still reports its status`, async () => {
    answering(body(), 502);
    await assert.rejects(request('/x'), { status: 502, message: /^502/ });
  });
}

test('a readable answer is handed over, and an error answer keeps the server message', async () => {
  answering('{"n":1}', 200);
  assert.deepEqual(await request('/x'), { n: 1 });
  answering('{"error":"no such ticket"}', 404);
  await assert.rejects(request('/x'), { status: 404, message: 'no such ticket' });
});

test('a 409 says whether the file changed on disk', async () => {
  answering('{"error":"changed","stale":true}', 409);
  await assert.rejects(request('/x'), { status: 409, stale: true });
  answering('{"error":"keeps its id"}', 409);
  await assert.rejects(request('/x'), { status: 409, stale: false });
});

test('a signed change sent before says what became of it: the same one, or another', async () => {
  answering('{"error":"sent before","made":{"id":"N"}}', 409);
  await assert.rejects(request('/x'), { made: { id: 'N' }, before: undefined });
  answering('{"error":"sent before","before":{"id":"N"}}', 409);
  await assert.rejects(request('/x'), { made: undefined, before: { id: 'N' } });
});

// Runs act with a fetch that notes what it was called with and answers as given.
async function sent(answer: () => Response, act: () => Promise<unknown>): Promise<RequestInit> {
  const real = globalThis.fetch;
  let init: RequestInit = {};
  globalThis.fetch = async (_, i) => { init = i ?? {}; return answer(); };
  try { await act(); } finally { globalThis.fetch = real; }
  return init;
}
const json = () => new Response('{"a":1}');

test('a read has a time limit, a write has none but its own', async (t) => {
  const limits: number[] = [];
  t.mock.method(AbortSignal, 'timeout', (ms: number) => { limits.push(ms); return new AbortController().signal; });
  assert.ok((await sent(json, () => request('/api/x'))).signal);
  assert.deepEqual(limits, [READ_MS]);
  assert.equal((await sent(json, () => request('/api/x', { method: 'POST' }))).signal, undefined);
  const own = new AbortController().signal;
  assert.equal((await sent(json, () => request('/api/x', { method: 'POST', signal: own }))).signal, own);
});
