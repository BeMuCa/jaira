<script lang="ts">
  import { LaneBadge } from '@/entities/lane';
  import type { Milestone } from '@/entities/message';
  import { closeBeside } from '@/shared/lib/beside';

  let { milestone: m, onopen, onclose }: { milestone: Milestone; onopen: (id: string) => void; onclose: () => void } = $props();
  const open = (dlg: HTMLDialogElement) => dlg.showModal();
</script>

<dialog class="modal" use:closeBeside use:open {onclose} aria-label={m.name}>
  <h2>{m.name}</h2>
  <p class="sub">Milestone · {m.tickets.filter((t) => t.done).length} of {m.tickets.length} done</p>
  {#if m.goal}<p>{m.goal}</p>{/if}
  <ul>
    {#each m.tickets as t (t.id)}
      <li><button class="ticket" onclick={() => onopen(t.id)}>
        <span class="handle">{t.handle}</span><span class="title">{t.title}</span>{#if t.lane}<LaneBadge lane={t.lane} />{/if}
      </button></li>
    {:else}<li class="sub">No ticket is in it.</li>{/each}
  </ul>
  <button class="btn" onclick={onclose}>Close</button>
</dialog>

<style>
  dialog.modal { width: min(36rem, calc(100vw - 32px)); overflow-wrap: anywhere; }
  h2 { margin: 0; }
  p { margin: 4px 0; }
  .sub { color: var(--text2); }
  ul { list-style: none; margin: 8px 0 12px; padding: 0; }
  .ticket { display: flex; align-items: center; gap: 8px; width: 100%; min-height: 36px; padding: 4px 8px; border: 0; border-radius: var(--r-el); background: none; text-align: start; }
  .ticket:hover { background: var(--hover); }
  .handle { flex: none; font-family: var(--mono); font-size: 12px; color: var(--text2); }
  .title { flex: 1; min-width: 0; }
  @media (max-width: 759px) { .ticket { min-height: 44px; } }
</style>
