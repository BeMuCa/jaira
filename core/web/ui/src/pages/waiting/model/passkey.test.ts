import assert from 'node:assert/strict';
import { test } from 'node:test';
import { open, readyToOpen, register, registerChallenge, sessionOf, type Open } from './passkey.ts';

test('Face ID is asked for before anything is waited for, as Safari wants it', async () => {
  const asked: { kind: string; challenge: ArrayBuffer }[] = [];
  const ask = (kind: string) => ({ publicKey }: { publicKey: { challenge: ArrayBuffer } }) => {
    asked.push({ kind, challenge: publicKey.challenge });
    return Promise.resolve(null);
  };
  Object.defineProperty(navigator, 'credentials', { configurable: true, value: { get: ask('get'), create: ask('create') } });
  const ready = await readyToOpen(100);
  const challenge = await registerChallenge('abcd-efgh');
  assert.deepEqual(new Uint8Array(challenge), new Uint8Array(await registerChallenge('ABCDEFGH')));

  // No await between the calls and the checks: a tap ends with its first wait.
  const opening = open('phone.test', [], ready);
  assert.deepEqual(asked, [{ kind: 'get', challenge: ready.challenge }]);
  const registering = register('phone.test', 'ABCD-EFGH', challenge);
  assert.deepEqual(asked.slice(1), [{ kind: 'create', challenge }]);
  await assert.rejects(opening, /gave no answer/);
  await assert.rejects(registering, /no passkey/);
});

const held = (key: string) => ({ session: { key } }) as Open;
const valid = () => true;

test('Lock: a key that could not be deleted is said, and the page stays open', async () => {
  let kept: Open | undefined;
  let isBroken = true;
  const s = sessionOf({
    keep: async (o) => { kept = o; return 'open'; },
    kept: async () => kept,
    drop: async () => { kept = undefined; },
    clear: async () => { if (isBroken) throw new Error('disk full'); kept = undefined; },
  });
  await s.hold(held('a'));
  await assert.rejects(s.lock(), /Still open: .*disk full/);
  assert.equal((await s.read(valid))?.session.key, 'a');
  isBroken = false;
  await s.lock();
  assert.equal(await s.read(valid), undefined);
});

test('a session is the one in the store, whichever tab wrote it, and ends when it is not valid', async () => {
  let kept: Open | undefined;
  const gone = async () => { kept = undefined; };
  const store = { keep: async (o: Open) => { kept = o; return 'open'; }, kept: async () => kept, drop: gone, clear: gone };
  const [one, two] = [sessionOf(store), sessionOf(store)];
  await one.hold(held('a'));
  assert.equal((await two.read(valid))?.session.key, 'a');
  await two.lock();
  assert.equal(await one.read(valid), undefined);
  await two.hold(held('b'));
  assert.equal(await one.read(() => false), undefined);
  assert.equal(kept, undefined);
});

test('a browser that stores nothing is open until Lock', async () => {
  const no = () => Promise.reject(new Error('no store'));
  const s = sessionOf({ keep: no, kept: no, drop: no, clear: no });
  assert.equal(await s.read(valid), undefined);
  await s.hold(held('a'));
  assert.equal((await s.read(valid))?.session.key, 'a');
  await assert.rejects(s.lock(), /Locked here, but other projects may still be open: .*no store/);
  assert.equal(await s.read(valid), undefined);
});

test('Lock drops the keys of every project, also when this one could not be stored', async () => {
  const kept = new Map<string, Open>();
  let isFull = false;
  const store = (project: string) => sessionOf({
    keep: async (o) => { if (isFull) throw new Error('disk full'); kept.set(project, o); return 'open'; },
    kept: async () => kept.get(project),
    drop: async () => { kept.delete(project); },
    clear: async () => kept.clear(),
  });
  const [shop, tool] = [store('shop'), store('tool')];
  await shop.hold(held('a'));
  isFull = true;
  await tool.hold(held('b'));
  await tool.lock();
  assert.equal(await tool.read(valid), undefined);
  assert.equal(await shop.read(valid), undefined);
});
