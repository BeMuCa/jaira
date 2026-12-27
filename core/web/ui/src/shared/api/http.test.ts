import { test } from 'node:test';
import assert from 'node:assert/strict';
import { request } from './http.ts';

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
