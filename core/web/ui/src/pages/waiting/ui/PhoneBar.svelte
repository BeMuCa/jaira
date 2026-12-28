<script lang="ts">
  import { register, registerChallenge, type PhoneInfo } from '@/entities/phone';
  import { clock } from '@/shared/lib';
  import MessageCard from './MessageCard.svelte';
  import { checkCode, sendPhone } from '../api/phone';
  import { isCockpitGone } from '../model/decide';
  import { kindOf, messageOf, type HeadKind, type Message } from '../model/message';

  // until is when the open session ends, undefined while the page is locked.
  // isReady: the passkey can be asked for at once.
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
  // a passkey only when nothing was waited for since the tap.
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
      <button class="btn primary grow" disabled={busy || !isReady} onclick={() => press(onunlock)}>Unlock to decide</button>
    {:else}
      <p>Open until {clock(new Date(until * 1000).toISOString())}</p>
      <button class="btn" disabled={busy} onclick={() => press(onlock, 'keyKept')}>Lock</button>
    {/if}
  </section>
  {#if until !== undefined && isCockpitGone(info)}
    <MessageCard message={messageOf({ kind: 'noCockpit', what: project }, `No cockpit is running in ${project} on the computer: what you decide waits until one is opened.`)} />
  {/if}
{/if}
{#if info.phones.length === 0 && !info.enrolling}
  <MessageCard message={messageOf({ kind: 'notRegistered' }, "This device cannot decide yet, only read. To register it for every project, run 'jaira web device add' on the computer.")} />
{/if}
{#if info.enrolling && checked}
  <section class="enrol">
    <button class="btn primary" disabled={busy} onclick={() => press(enrol)}>Register this device</button>
    <p class="muted">It asks for your face, your finger or a PIN: Face ID, Touch ID, Windows Hello, Android, or a security key with a PIN.</p>
  </section>
{:else if info.enrolling}
  <form onsubmit={check}>
    <label for="code">Register this device for every project: the code from the computer</label>
    <div>
      <input id="code" class="field mono" bind:value={code} required autocomplete="one-time-code" autocapitalize="characters" spellcheck="false" placeholder="ABCD-EFGH" />
      <button type="submit" class="btn primary" disabled={busy}>Check code</button>
    </div>
  </form>
{/if}
{#if error}<MessageCard message={error} isAlert />{/if}

<style>
  section, form div { display: flex; align-items: center; justify-content: space-between; gap: 0.75rem; }
  section, form { margin: 0.75rem 0; }
  label { display: block; margin-bottom: 0.3rem; }
  input { flex: 1 1 auto; min-width: 0; }
  .grow { flex: 1 1 auto; }
  .enrol { flex-direction: column; align-items: stretch; }
</style>
