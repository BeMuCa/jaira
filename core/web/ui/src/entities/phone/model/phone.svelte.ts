import { fetchPhone } from '../api/phone';
import * as passkey from './passkey';
import type { PhoneInfo } from './types';

// This browser as a device that decides, a phone or a computer: what jaira web
// says about it, and the session its passkey opened. info stays undefined where nobody can sign: the page is not open
// under the name --allow-host gives.
export function usePhone() {
  let info = $state<PhoneInfo>();
  let until = $state<number>();
  // The next session's key, made before the tap that asks for the passkey.
  let ready = $state.raw<passkey.Ready>();
  // The computer's clock less this phone's, in seconds: signatures go by it.
  let ahead = 0;
  const session = passkey.sessionOf(passkey.store);
  const here = () => Math.floor(Date.now() / 1000 + ahead);

  // The open session, undefined when there is none (any more).
  async function read(): Promise<passkey.Open | undefined> {
    const o = await session.read((s) => here() < s.expires && !!info?.phones.includes(s.phone));
    until = o?.session.expires;
    // Whoever finds the session over makes the next key: Unlock works at once.
    if (!o && info) ready = await passkey.readyToOpen(here() + info.session_seconds);
    return o;
  }

  return {
    get info() { return info; },
    // When the open session ends, undefined while the page is locked.
    get until() { return until; },
    // Whether the passkey can be asked for at once.
    get isReady() { return ready !== undefined; },
    get ahead() { return ahead; },
    here,
    read,
    async load(project?: string): Promise<PhoneInfo | undefined> {
      const got = await fetchPhone(project);
      if (got.host !== location.hostname || !window.PublicKeyCredential) return undefined;
      ahead = got.now - Date.now() / 1000;
      info = got;
      return got;
    },
    // Called straight inside a tap, for Safari.
    async unlock() {
      if (!info || !ready) return;
      await session.hold(await passkey.open(info.host, info.phones, ready));
      ready = undefined;
      await read();
    },
    lock: () => session.lock(),
  };
}
