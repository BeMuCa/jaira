<script lang="ts">
  import { blockers, handleOf, linkFor, placeLabel, type FullTicket } from '@/entities/ticket';

  let { ticket, onopen }: { ticket: FullTicket; onopen: (id: string) => void } = $props();

  const p = $derived(ticket.panel);
  const blocked = $derived(blockers(ticket));
  const followed = $derived(linkFor(p.links.follows, ticket.follows));
  const groups = $derived(Object.entries(p.links).filter(([, l]) => l.length > 0));
</script>

{#if blocked.length > 0}
  <section>
    <h3>Blocked by</h3>
    <p class="refs">
      {#each blocked as b}
        {#if b.id}
          <button class="ref" onclick={() => onopen(b.id!)}>{b.text}</button>
        {:else}
          <span class="ref plain">{b.text}</span>
        {/if}
      {/each}
    </p>
  </section>
{/if}
{#if ticket.follows}
  <section>
    <h3>Follows</h3>
    <p class="refs">
      {#if followed}
        <button class="ref" onclick={() => onopen(followed.id)}>{handleOf(followed.id)}</button>
      {:else}<span class="ref plain">{handleOf(ticket.follows)}</span>{/if}
    </p>
  </section>
{/if}

<section>
  <h3>Links</h3>
  {#if groups.length === 0}
    <p class="muted">Nothing is linked to this ticket.</p>
  {/if}
  {#each groups as [kind, list]}
    <h4>{kind}</h4>
    <ul class="links">
      {#each list as l}
        <li style:padding-left="{l.depth * 1}rem">
          <button class="ref" onclick={() => onopen(l.id)}>{l.handle}</button>
          <span class="ltitle">{l.title}</span>
          <span class="muted">{l.lane}{l.place !== 'board' ? ` · ${placeLabel(l.place)}` : ''}{l.done ? ' · done' : ''}</span>
        </li>
      {/each}
    </ul>
  {/each}
</section>

<style>
  h3 { margin: 0 0 0.35rem; }
  h4 { margin: 0.5rem 0 0.15rem; font-size: 0.8rem; font-weight: 600; }
  p { margin: 0; }
  .muted { color: var(--text2); }
  .refs { display: flex; flex-wrap: wrap; gap: 0.4rem; }
  .ref { font-family: var(--mono); font-size: 0.85rem; padding: 0 0.35rem; border: 1px solid var(--line2); border-radius: 4px; background: none; min-height: 24px; }
  button.ref { color: var(--info-t); }
  button.ref:hover { background: var(--hover); }
  .ref.plain { color: var(--text2); }
  .links { list-style: none; margin: 0; padding: 0; display: grid; gap: 0.25rem; }
  .links li { display: flex; flex-wrap: wrap; gap: 0.1rem 0.5rem; align-items: center; }
  .ltitle { overflow-wrap: anywhere; }
  @media (max-width: 759px) { .ref { min-height: 44px; min-width: 44px; } }
</style>
