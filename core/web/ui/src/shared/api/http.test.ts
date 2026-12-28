import { test } from 'node:test';
import assert from 'node:assert/strict';
import { READ_MS, requestAny } from './http.ts';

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
  assert.ok((await sent(json, () => requestAny('/api/x'))).signal);
  assert.deepEqual(limits, [READ_MS]);
  assert.equal((await sent(json, () => requestAny('/api/x', { method: 'POST' }))).signal, undefined);
  const own = new AbortController().signal;
  assert.equal((await sent(json, () => requestAny('/api/x', { method: 'POST', signal: own }))).signal, own);
});

test('an answer cut off halfway is an error, not an empty one', async () => {
  await assert.rejects(sent(() => new Response('{"a":'), () => requestAny('/api/x')));
  await assert.rejects(sent(() => new Response('gone', { status: 502, statusText: 'Bad Gateway' }), () => requestAny('/api/x')), /502 Bad Gateway/);
  await assert.rejects(sent(() => new Response('{"error":"no"}', { status: 409 }), () => requestAny('/api/x')), /^Error: no$/);
});
