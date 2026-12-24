<script lang="ts">
  import { clock } from '@/shared/lib';
  import MessageCard from './MessageCard.svelte';
  import { checkCode, sendPhone } from '../api/phone';
  import { isCockpitGone, type PhoneInfo } from '../model/decide';
  import { kindOf, messageOf, type HeadKind, type Message } from '../model/message';
  import { register, registerChallenge } from '../model/passkey';

  // until is when the open session ends, undefined while the page is locked.
  // isReady: Face ID can be asked for at once.
  let { project, info, until, isReady, onunlock, onlock, onregistered }: {
    project: string; info: PhoneInfo; until?: number; isReady: boolean; onunlock: () => Promise<void>; onlock: () => Promise<void>; onregistered: () => void;
  } = $props();

  let code = $state('');
  let error = $state.raw<Message>();
  let busy = $state(false);

  // failed: what it comes to where jaira web gave the failure no kind.
  async function press(work: () => Promise<void>, failed: HeadKind = 'again') {
    busy = true;
    error = undefined;
    try {
      await work();
    } catch (e) {
      error = messageOf({ kind: kindOf(e, failed) }, (e as Error).message, { at: new Date().toISOString() });
    }
    busy = false;
  }

  // The code once the computer took it. Checked before the passkey is made, so
  // a wrong one leaves none behind, and by a tap of its own: Safari asks for
  // Face ID only when nothing was waited for since the tap.
  let checked = $state.raw<{ code: string; challenge: ArrayBuffer }>();
  // A code that is over leaves its button with it: the next one is typed anew.
  $effect(() => { if (!info.enrolling) checked = undefined; });
  const check = (e: SubmitEvent) => {
    e.preventDefault();
    void press(async () => {
      await checkCode(code);
      checked = { code, challenge: await registerChallenge(code) };
    });
  };
  const enrol = async () => {
    const made = await register(info.host, checked!.code, checked!.challenge);
    checked = undefined;
    await sendPhone(made);
    code = '';
    onregistered();
  };
</script>

{#if info.phones.length > 0}
  <section>
    {#if until === undefined}
      <button class="main" disabled={busy || !isReady} onclick={() => press(onunlock)}>Unlock with Face ID to decide</button>
    {:else}
      <p>Open until {clock(new Date(until * 1000).toISOString())}</p>
      <button disabled={busy} onclick={() => press(onlock, 'keyKept')}>Lock</button>
    {/if}
  </section>
  {#if until !== undefined && isCockpitGone(info)}
    <MessageCard message={messageOf({ kind: 'noCockpit', what: project }, `No cockpit is running in ${project} on the computer: what you decide waits until one is opened.`)} />
  {/if}
{/if}
{#if info.phones.length === 0 && !info.enrolling}
  <MessageCard message={messageOf({ kind: 'notRegistered' }, "This phone cannot decide yet, only read. To register it for every project, run 'jaira web phone add' on the computer.")} />
{/if}
{#if info.enrolling && checked}
  <section>
    <button class="main" disabled={busy} onclick={() => press(enrol)}>Register with Face ID</button>
  </section>
{:else if info.enrolling}
  <form onsubmit={check}>
    <label for="code">Register this phone for every project: the code from the computer</label>
    <div>
      <input id="code" bind:value={code} required autocomplete="one-time-code" autocapitalize="characters" spellcheck="false" placeholder="ABCD-EFGH" />
      <button class="main" disabled={busy}>Check code</button>
    </div>
  </form>
{/if}
{#if error}<MessageCard message={error} isAlert />{/if}

<style>
  section, form div { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; }
  form { margin: 0.75rem 0; }
  label { display: block; margin-bottom: 0.3rem; }
  p { margin: 0.25rem 0; }
  input {
    flex: 1 1 auto; min-width: 0; min-height: 44px; padding: 0.4rem 0.7rem; box-sizing: border-box; font: inherit;
    font-family: ui-monospace, monospace; color: inherit; background: var(--panel); border: 1px solid var(--line); border-radius: 10px;
  }
  button { min-height: 44px; padding: 0.4rem 1rem; font: inherit; color: inherit; background: var(--panel); border: 1px solid var(--line); border-radius: 10px; cursor: pointer; }
  button.main { background: var(--text); border-color: var(--text); color: var(--bg); }
  section button.main { flex: 1 1 auto; }
  button:disabled { opacity: 0.5; }
  button:focus-visible, input:focus-visible { outline: 3px solid var(--accent); outline-offset: 2px; }
</style>
