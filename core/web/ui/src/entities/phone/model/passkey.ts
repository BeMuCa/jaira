// The device's side of core/phone: its passkey (Face ID, Touch ID, Windows
// Hello, Android, a security key with a PIN) signs a session key once, and that
// key signs each press. No page can read the key, not even this one; "Lock"
// deletes it. A program of the same user can read it off the disk, for a while
// after Lock too (docs/PHONE.md).
//
// Safari asks for a passkey only straight inside a tap. So whatever takes time is
// made ready before it, and open and register call the browser before they wait
// for anything.

const utf8 = (s: string) => new TextEncoder().encode(s);
const sha256 = (s: string) => crypto.subtle.digest('SHA-256', utf8(s));
const ES256 = { name: 'ECDSA', namedCurve: 'P-256', hash: 'SHA-256' };

export function base64(b: ArrayBuffer | Uint8Array): string {
  let s = '';
  for (const x of new Uint8Array(b as ArrayBuffer)) s += String.fromCharCode(x);
  return btoa(s);
}
export const unbase64 = (s: string) => Uint8Array.from(atob(s), (c) => c.charCodeAt(0));

export interface Session { phone: string; key: string; expires: number; auth_data: string; client_data: string; signature: string }
export interface Open { session: Session; signer: CryptoKey }

// A session key and what the passkey will sign for it.
export interface Ready { pair: CryptoKeyPair; key: string; expires: number; challenge: ArrayBuffer }

// A key that checks nobody is refused, by the browser or here. The browser gives
// that, a cancel and a passkey it does not know the same name, so the text says
// what to do about each.
const notVerified = (why: string) => Object.assign(new Error(`${why} Press again. A security key needs a PIN: set one in the security key settings of your system or browser. A device that is not registered yet needs a code from 'jaira web device add' on the computer.`), { kind: 'notVerified' });

async function answerOf(asked: Promise<Credential | null>): Promise<PublicKeyCredential | null> {
  try {
    return (await asked) as PublicKeyCredential | null;
  } catch (e) {
    const { name, message } = e as Error;
    throw name === 'NotAllowedError' || name === 'ConstraintError' ? notVerified(`Nobody was confirmed (${message}).`) : e;
  }
}

const VERIFIED = 0x04;
function checkPerson(authData: ArrayBuffer) {
  if (!(new Uint8Array(authData)[32] & VERIFIED)) throw notVerified('The device did not check who holds it.');
}

// expires is on the computer's clock, in seconds.
export async function readyToOpen(expires: number): Promise<Ready> {
  const pair = await crypto.subtle.generateKey(ES256, false, ['sign', 'verify']);
  const key = base64(await crypto.subtle.exportKey('spki', pair.publicKey));
  return { pair, key, expires, challenge: await sha256(`jaira-session-v1\n${expires}\n${key}`) };
}

export async function open(host: string, phones: readonly string[], { pair, key, expires, challenge }: Ready): Promise<Open> {
  const got = await answerOf(navigator.credentials.get({
    publicKey: {
      challenge,
      rpId: host,
      allowCredentials: phones.map((id) => ({ type: 'public-key', id: unbase64(id) })),
      userVerification: 'required',
    },
  }));
  if (got === null) throw new Error('the device gave no answer');
  const r = got.response as AuthenticatorAssertionResponse;
  checkPerson(r.authenticatorData);
  const session = { phone: base64(got.rawId), key, expires, auth_data: base64(r.authenticatorData), client_data: base64(r.clientDataJSON), signature: base64(r.signature) };
  return { session, signer: pair.privateKey };
}

// as says what is signed and project where it holds, so that none passes for
// another: the same session signs in every project.
export async function sign(o: Open, as: 'decision' | 'ask' | 'look' | 'change', project: string, payload: string) {
  const signature = base64(await crypto.subtle.sign(ES256, o.signer, utf8(`jaira-${as}-v2\n${project}\n${payload}`)));
  return { payload, signature, session: o.session };
}

export const registerChallenge = (code: string) => sha256(`jaira-register-v1\n${normalCode(code)}`);

// A new passkey made with a one-time code and its registerChallenge, as POST
// /api/phone takes it.
export async function register(host: string, code: string, challenge: ArrayBuffer) {
  const made = await answerOf(navigator.credentials.create({
    publicKey: {
      rp: { id: host, name: 'jaira' },
      // A random user: a device keeps one passkey per user and site, and a
      // second registration must not replace the first.
      user: { id: crypto.getRandomValues(new Uint8Array(16)), name: 'jaira', displayName: 'jaira' },
      challenge,
      // ES256, and RS256 for a Windows Hello that has no other: what passkey
      // in core/phone/verify.go checks.
      pubKeyCredParams: [{ type: 'public-key', alg: -7 }, { type: 'public-key', alg: -257 }],
      authenticatorSelection: { userVerification: 'required' },
      attestation: 'none',
    },
  }));
  const r = made?.response as AuthenticatorAttestationResponse | undefined;
  const key = r?.getPublicKey?.();
  if (!made || !r || !key) throw new Error('this browser made no passkey jaira can read; update it');
  checkPerson(r.getAuthenticatorData());
  return { code, id: base64(made.rawId), key: base64(key), auth_data: base64(r.getAuthenticatorData()), client_data: base64(r.clientDataJSON) };
}

export const normalCode = (typed: string) => typed.replace(/[- ]/g, '').toUpperCase();

export const newId = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, '0')).join('');

// The open session is kept in IndexedDB, the one store that holds a key
// without ever showing it: a reload does not ask for the passkey again.
function db<T>(work: (s: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  return new Promise((done, failed) => {
    const opening = indexedDB.open('jaira-phone', 3);
    // Older versions kept sessions under names nothing asks for any more; they
    // go, or Lock would leave their keys behind.
    opening.onupgradeneeded = () => {
      if (opening.result.objectStoreNames.contains('session')) opening.result.deleteObjectStore('session');
      opening.result.createObjectStore('session');
    };
    opening.onerror = () => failed(opening.error);
    opening.onsuccess = () => {
      try {
        const tx = opening.result.transaction('session', 'readwrite');
        const asked = work(tx.objectStore('session'));
        tx.oncomplete = () => { opening.result.close(); done(asked.result); };
        tx.onabort = tx.onerror = () => { opening.result.close(); failed(tx.error); };
      } catch (e) {
        // Thrown in here it would reach nobody, and the promise never end.
        opening.result.close();
        failed(e);
      }
    };
  });
}
// One session for every project: what is unlocked or locked in one is in all.
export const store = {
  keep: (o: Open) => db((s) => s.put(o, 'open')),
  kept: () => db<Open | undefined>((s) => s.get('open')),
  drop: () => db((s) => s.delete('open')),
};

// The open session as this tab has it. The browser's store has the say: what
// one tab unlocks or locks there holds in all of them. A browser that stores
// nothing stays open until the page is reloaded.
export function sessionOf({ keep, kept, drop }: typeof store) {
  let opened: Open | undefined;
  let isStored = true;
  return {
    // The session, ended when its time or its phone is gone.
    async read(isValid: (s: Session) => boolean): Promise<Open | undefined> {
      if (isStored) opened = await kept().catch(() => opened);
      if (opened && !isValid(opened.session)) {
        opened = undefined;
        await drop().catch(() => undefined);
      }
      return opened;
    },
    async hold(o: Open) {
      isStored = await keep(o).then(() => true, () => false);
      opened = o;
    },
    // Throws when the key could not be deleted, and stays open when this tab
    // has it from there: a reload would find it again.
    async lock() {
      // Asked for even when this tab stored nothing: another may have.
      const failure = await drop().then(() => undefined, (e) => `${e?.message ?? e}`);
      if (failure !== undefined && isStored) throw new Error(`Still open: the browser did not delete the key (${failure}). Press Lock again, or run 'jaira web device rm' on the computer.`);
      // Only now: a read of the store under way would have put it back.
      opened = undefined;
      if (failure !== undefined) throw new Error(`Locked here, but another tab may still be open: the browser did not delete its key (${failure}). Lock it there, or run 'jaira web device rm' on the computer.`);
    },
  };
}
