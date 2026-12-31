<script lang="ts">
  import { register, registerChallenge, type PhoneInfo } from '@/entities/phone';
  import { words } from '@/shared/lang';
  import { clock } from '@/shared/lib';
  import { Button } from '@/shared/ui/button';
  import { Input } from '@/shared/ui/input';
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
  <section class="my-3 flex items-center justify-between gap-3">
    {#if until === undefined}
      <Button size="lg" class="flex-1" disabled={busy || !isReady} onclick={() => press(onunlock)}>{words().unlock}</Button>
    {:else}
      <p>Open until {clock(new Date(until * 1000).toISOString())}</p>
      <Button variant="outline" disabled={busy} onclick={() => press(onlock, 'keyKept')}>{words().lock}</Button>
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
  <section class="my-3 flex flex-col gap-2">
    <Button size="lg" disabled={busy} onclick={() => press(enrol)}>Register this device</Button>
    <p class="text-muted-foreground text-sm">It asks for your face, your finger or a PIN: Face ID, Touch ID, Windows Hello, Android, or a security key with a PIN.</p>
  </section>
{:else if info.enrolling}
  <form class="my-3" onsubmit={check}>
    <label class="mb-1 block" for="code">Register this device for every project: the code from the computer</label>
    <div class="flex gap-2">
      <Input class="font-mono" id="code" bind:value={code} required autocomplete="one-time-code" autocapitalize="characters" spellcheck={false} placeholder="ABCD-EFGH" />
      <Button type="submit" disabled={busy}>Check code</Button>
    </div>
  </form>
{/if}
{#if error}<MessageCard message={error} isAlert />{/if}
