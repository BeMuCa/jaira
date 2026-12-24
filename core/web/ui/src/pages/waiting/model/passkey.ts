// The phone's side of core/phone: Face ID signs a session key once, and that
// key signs each press. The key cannot be read out of the browser, not even
// by this page; "Lock" deletes it.
//
// Safari asks for Face ID only straight inside a tap. So whatever takes time is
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

// A session key and what Face ID will sign for it.
export interface Ready { pair: CryptoKeyPair; key: string; expires: number; challenge: ArrayBuffer }

// expires is on the computer's clock, in seconds.
export async function readyToOpen(expires: number): Promise<Ready> {
  const pair = await crypto.subtle.generateKey(ES256, false, ['sign', 'verify']);
  const key = base64(await crypto.subtle.exportKey('spki', pair.publicKey));
  return { pair, key, expires, challenge: await sha256(`jaira-session-v1\n${expires}\n${key}`) };
}

export async function open(host: string, phones: readonly string[], { pair, key, expires, challenge }: Ready): Promise<Open> {
  const got = (await navigator.credentials.get({
    publicKey: {
      challenge,
      rpId: host,
      allowCredentials: phones.map((id) => ({ type: 'public-key', id: unbase64(id) })),
      userVerification: 'required',
    },
  })) as PublicKeyCredential | null;
  if (got === null) throw new Error('the phone gave no answer');
  const r = got.response as AuthenticatorAssertionResponse;
  const session = { phone: base64(got.rawId), key, expires, auth_data: base64(r.authenticatorData), client_data: base64(r.clientDataJSON), signature: base64(r.signature) };
  return { session, signer: pair.privateKey };
}

// as says what is signed, so that none passes for another.
export async function sign(o: Open, as: 'decision' | 'ask' | 'look', payload: string) {
  const signature = base64(await crypto.subtle.sign(ES256, o.signer, utf8(`jaira-${as}-v1\n${payload}`)));
  return { payload, signature, session: o.session };
}

export const registerChallenge = (code: string) => sha256(`jaira-register-v1\n${normalCode(code)}`);

// A new passkey made with a one-time code and its registerChallenge, as POST
// /api/phone takes it.
export async function register(host: string, code: string, challenge: ArrayBuffer) {
  const made = (await navigator.credentials.create({
    publicKey: {
      rp: { id: host, name: 'jaira' },
      // A random user: a phone keeps one passkey per user and site, and a
      // second board behind the same name must not replace the first.
      user: { id: crypto.getRandomValues(new Uint8Array(16)), name: 'jaira', displayName: 'jaira' },
      challenge,
      pubKeyCredParams: [{ type: 'public-key', alg: -7 }],
      authenticatorSelection: { userVerification: 'required' },
      attestation: 'none',
    },
  })) as PublicKeyCredential | null;
  const r = made?.response as AuthenticatorAttestationResponse | undefined;
  const key = r?.getPublicKey?.();
  if (!made || !r || !key) throw new Error('this browser made no passkey jaira can read; update it');
  return { code, id: base64(made.rawId), key: base64(key), auth_data: base64(r.getAuthenticatorData()), client_data: base64(r.clientDataJSON) };
}

export const normalCode = (typed: string) => typed.replace(/[- ]/g, '').toUpperCase();

export const newId = () => Array.from(crypto.getRandomValues(new Uint8Array(16)), (b) => b.toString(16).padStart(2, '0')).join('');

// The open session is kept in IndexedDB, the one store that holds a key
// without ever showing it: a reload does not ask for Face ID again.
function db<T>(work: (s: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  return new Promise((done, failed) => {
    const opening = indexedDB.open('jaira-phone', 2);
    // Version 1 kept one session under a name nothing asks for any more; it
    // goes, or Lock would leave its key behind.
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
// Each project has a session of its own: a phone is registered per project, and
// a look at another one must not lock this one. clear drops them all.
export const storeOf = (project: string) => ({
  keep: (o: Open) => db((s) => s.put(o, project)),
  kept: () => db<Open | undefined>((s) => s.get(project)),
  drop: () => db((s) => s.delete(project)),
  clear: () => db((s) => s.clear()),
});

// The open session as this tab has it. The browser's store has the say: what
// one tab unlocks or locks there holds in all of them. A browser that stores
// nothing stays open until the page is reloaded.
export function sessionOf({ keep, kept, drop, clear }: ReturnType<typeof storeOf>) {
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
    // Locks every project: the phone may be on its way into other hands.
    // Throws when the keys could not be deleted, and stays open when its own is
    // among them: a reload would find it again.
    async lock() {
      // Asked for even when this tab stored nothing: other projects may have.
      const failure = await clear().then(() => undefined, (e) => `${e?.message ?? e}`);
      if (failure !== undefined && isStored) throw new Error(`Still open: the browser did not delete the key (${failure}). Press Lock again, or run 'jaira web phone rm' on the computer.`);
      // Only now: a read of the store under way would have put it back.
      opened = undefined;
      if (failure !== undefined) throw new Error(`Locked here, but other projects may still be open: the browser did not delete their keys (${failure}). Open one of them and lock it there, or run 'jaira web phone rm' on the computer.`);
    },
  };
}
