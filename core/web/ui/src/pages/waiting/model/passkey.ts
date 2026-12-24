// The phone's side of core/phone: Face ID signs a session key once, and that
// key signs each decision. The key cannot be read out of the browser, not even
// by this page; "Lock" deletes it.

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

// expires is on the computer's clock, in seconds.
export async function open(host: string, phones: readonly string[], expires: number): Promise<Open> {
  const pair = await crypto.subtle.generateKey(ES256, false, ['sign', 'verify']);
  const key = base64(await crypto.subtle.exportKey('spki', pair.publicKey));
  const got = (await navigator.credentials.get({
    publicKey: {
      challenge: await sha256(`jaira-session-v1\n${expires}\n${key}`),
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

export async function sign(o: Open, payload: string) {
  const signature = base64(await crypto.subtle.sign(ES256, o.signer, utf8(`jaira-decision-v1\n${payload}`)));
  return { payload, signature, session: o.session };
}

// A new passkey made with a one-time code, as POST /api/phone takes it.
export async function register(host: string, code: string) {
  const made = (await navigator.credentials.create({
    publicKey: {
      rp: { id: host, name: 'jaira' },
      // A random user: a phone keeps one passkey per user and site, and a
      // second board behind the same name must not replace the first.
      user: { id: crypto.getRandomValues(new Uint8Array(16)), name: 'jaira', displayName: 'jaira' },
      challenge: await sha256(`jaira-register-v1\n${normalCode(code)}`),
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
    const opening = indexedDB.open('jaira-phone', 1);
    opening.onupgradeneeded = () => opening.result.createObjectStore('session');
    opening.onerror = () => failed(opening.error);
    opening.onsuccess = () => {
      const tx = opening.result.transaction('session', 'readwrite');
      const asked = work(tx.objectStore('session'));
      tx.oncomplete = () => { opening.result.close(); done(asked.result); };
      tx.onabort = tx.onerror = () => { opening.result.close(); failed(tx.error); };
    };
  });
}
export const keep = (o: Open) => db((s) => s.put(o, 'open'));
export const lock = () => db((s) => s.delete('open'));
export const kept = () => db<Open | undefined>((s) => s.get('open'));
