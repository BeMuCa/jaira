<script lang="ts">
  import { countdown } from '@/shared/lib/toast';
  import { drop, toasts, type Toast, type ToastAction } from '@/shared/lib/toast.svelte';

  let box = $state<HTMLElement>();
  // What the live region says: empty first, so the same text is read twice,
  // and filled only while no modal dialog makes the page inert.
  let said = $state('');

  $effect(() => {
    void toasts.newest;
    said = '';
  });

  $effect(() => {
    if (!toasts.list.length) return;
    const beat = setInterval(() => {
      const blocked = !!document.querySelector('dialog:modal');
      if (!blocked) said = toasts.newest?.text ?? '';
      // Asked of the page each time: a flag stays set when its button goes.
      toasts.list.forEach((t, i) => {
        t.left = countdown(t.left, 250, { held: t.pointed || box?.children[i]?.matches(':hover, :focus-within'), blocked });
      });
      for (const t of toasts.list.filter((x) => !x.left)) drop(t);
    }, 250);
    return () => clearInterval(beat);
  });

  function press(t: Toast, a: ToastAction) {
    drop(t);
    a.run();
  }
</script>

<div class="said" role="status" aria-live="polite">{said}</div>
{#if toasts.list.length}
  <div class="toasts" bind:this={box}>
    {#each toasts.list as t (t)}
      <!-- Both: after a drag, Firefox can drop :hover under a resting pointer without any leave. -->
      <div class="toast" role="presentation" onpointerenter={() => (t.pointed = true)} onpointerleave={() => (t.pointed = false)}>
        <span class="text">{t.text}</span>
        {#each t.actions as a}
          <button class="btn sm" onclick={() => press(t, a)}>{a.label}</button>
        {/each}
      </div>
    {/each}
  </div>
{/if}

<style>
  /* Both stay shown over the board a wide panel hides. */
  .said { position: absolute; visibility: visible; width: 1px; height: 1px; overflow: hidden; clip-path: inset(50%); white-space: nowrap; }
  .toasts {
    position: absolute; visibility: visible; left: 50%; bottom: 20px; z-index: 50; translate: -50%;
    display: flex; flex-direction: column; align-items: center; gap: 8px;
    width: max-content; max-width: min(40rem, calc(100% - 32px)); max-height: 40vh; overflow: auto;
  }
  .toast {
    display: flex; flex-wrap: wrap; justify-content: flex-end; align-items: center; gap: 12px;
    flex: none; max-width: 100%; box-sizing: border-box; padding: 8px 8px 8px 16px;
    border-radius: var(--r-box); background: light-dark(#1b1b1b, #fff); color: light-dark(#fff, #111); box-shadow: var(--sh-high);
    animation: up var(--med) var(--curve);
  }
  .text { flex: 1 1 auto; min-width: 0; overflow-wrap: anywhere; }
  .btn { color: inherit; background-color: light-dark(#ffffff26, #00000014); }
  /* At phone width the panel covers the page and its buttons sit low: the top is free. */
  @media (max-width: 759px) { .toasts { top: 64px; bottom: auto; } }
  @keyframes up { from { opacity: 0; transform: translateY(16px); } }
  @media (forced-colors: active) { .toast { outline: 1px solid transparent; } }
</style>
