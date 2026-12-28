import assert from 'node:assert/strict';
import { test } from 'node:test';
import { open, readyToOpen, register, registerChallenge, sessionOf, type Open } from './passkey.ts';

test('the passkey is asked for before anything is waited for, as Safari wants it', async () => {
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

const answering = (get: () => Promise<unknown>, create = get) => Object.defineProperty(navigator, 'credentials', { configurable: true, value: { get, create } });
const kindIs = (kind: string, text: RegExp) => (e: Error & { kind?: string }) => e.kind === kind && text.test(e.message);

test('ES256 and RS256 are offered, and always with the person checked', async () => {
  const asked: any[] = [];
  answering((async (o: unknown) => { asked.push(o); return null; }) as () => Promise<unknown>);
  await assert.rejects(register('phone.test', 'ABCDEFGH', await registerChallenge('ABCDEFGH')));
  await assert.rejects(open('phone.test', [], await readyToOpen(100)));
  assert.deepEqual(asked[0].publicKey.pubKeyCredParams.map((p: { alg: number }) => p.alg), [-7, -257]);
  assert.deepEqual([asked[0].publicKey.authenticatorSelection.userVerification, asked[1].publicKey.userVerification], ['required', 'required']);
});

test('a key without a PIN is told what to do, whoever notices it', async () => {
  const [ready, challenge] = [await readyToOpen(100), await registerChallenge('ABCDEFGH')];
  const both = async (check: (e: Error) => boolean) => {
    await assert.rejects(open('phone.test', [], ready), check);
    await assert.rejects(register('phone.test', 'ABCDEFGH', challenge), check);
  };
  for (const name of ['NotAllowedError', 'ConstraintError']) {
    answering(async () => { throw new DOMException('no', name); });
    await both(kindIs('notVerified', /security key needs a PIN: set one/));
  }
  // Another failure keeps its own words.
  answering(async () => { throw new DOMException('bad site', 'SecurityError'); });
  await both((e) => e.name === 'SecurityError');
  // Touched only: present (1), key data (0x40), but not verified (4).
  const authenticatorData = new Uint8Array(37).fill(0x41, 32, 33).buffer;
  const some = new ArrayBuffer(1);
  const response = { authenticatorData, getAuthenticatorData: () => authenticatorData, getPublicKey: () => some, clientDataJSON: some, signature: some };
  answering(async () => ({ rawId: some, response }));
  await both(kindIs('notVerified', /did not check who holds it/));
  new Uint8Array(authenticatorData)[32] = 0x45;
  assert.equal((await open('phone.test', [], ready)).session.expires, 100);
  assert.equal((await register('phone.test', 'ABCDEFGH', challenge)).code, 'ABCDEFGH');
});

const held = (key: string) => ({ session: { key } }) as Open;
const valid = () => true;

test('Lock: a key that could not be deleted is said, and the page stays open', async () => {
  let kept: Open | undefined;
  let isBroken = true;
  const s = sessionOf({
    keep: async (o) => { kept = o; return 'open'; },
    kept: async () => kept,
    drop: async () => { if (isBroken) throw new Error('disk full'); kept = undefined; },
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
  const store = { keep: async (o: Open) => { kept = o; return 'open'; }, kept: async () => kept, drop: gone };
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
  const s = sessionOf({ keep: no, kept: no, drop: no });
  assert.equal(await s.read(valid), undefined);
  await s.hold(held('a'));
  assert.equal((await s.read(valid))?.session.key, 'a');
  await assert.rejects(s.lock(), /Locked here, but another tab may still be open: .*no store/);
  assert.equal(await s.read(valid), undefined);
});

test('Lock ends the session another tab stored, also when this one could store none', async () => {
  let kept: Open | undefined;
  let isFull = false;
  const store = {
    keep: async (o: Open) => { if (isFull) throw new Error('disk full'); kept = o; return 'open'; },
    kept: async () => kept,
    drop: async () => { kept = undefined; },
  };
  const [shop, tool] = [sessionOf(store), sessionOf(store)];
  await shop.hold(held('a'));
  isFull = true;
  await tool.hold(held('b'));
  await tool.lock();
  assert.equal(await tool.read(valid), undefined);
  assert.equal(await shop.read(valid), undefined);
});
