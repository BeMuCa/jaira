<script lang="ts">
  import { tick } from 'svelte';
  import { slots, type BoardData } from '@/entities/board';
  import { addValue, conditionId, conditions, setTerm } from '@/shared/lib/filterterm';
  import { KEYS } from '@/shared/lib/keys';
  import Icon from '@/shared/ui/Icon.svelte';
  import Popover from '@/shared/ui/Popover.svelte';
  import { rows, type PickerKey } from '../model/rows';

  // The terminal board's three pickers in one menu. A tick applies at once.
  // `at` is the group it was opened for, '' while closed.
  let { data, q, at = $bindable(''), onquery }: {
    data: BoardData | null;
    q: string;
    at?: PickerKey | '';
    onquery: (q: string) => void;
  } = $props();

  // The key that opens a group closes it: read from the table that opens it.
  const keyOf = (name: string) => KEYS.find((k) => k.scope === 'board' && k.name === name)!.key;
  const GROUPS = [
    { key: 'user', title: 'People', own: keyOf('people') },
    { key: 'milestone', title: 'Milestones', own: keyOf('milestone') },
    { key: 'tag', title: 'Tags', own: keyOf('tags') },
  ] as const;

  let button = $state() as HTMLButtonElement;
  let list = $state<HTMLElement>();

  const boxes = () => [...(list?.querySelectorAll('input') ?? [])];

  $effect(() => {
    const group = at;
    if (group) void tick().then(() => (boxes().find((b) => b.dataset.key === group) ?? boxes()[0])?.focus());
  });

  // What is ticked, and the filter without it.
  const held = $derived(new Map(conditions(q).map((c) => [c.id, c.without])));

  // A tick adds or takes out that one value; every other condition stays as typed.
  function pick(key: PickerKey, value: string, on: boolean) {
    if (on) return onquery(addValue(q, key, value));
    const without = held.get(conditionId(key, value));
    if (without !== undefined) onquery(without);
  }

  function keydown(e: KeyboardEvent & { currentTarget: HTMLDialogElement }) {
    if (e.ctrlKey || e.metaKey || e.altKey) return;
    const all = boxes();
    const i = all.indexOf(document.activeElement as HTMLInputElement);
    const here = all[i]?.dataset.key ?? at;
    const step = e.key === 'j' || e.key === 'ArrowDown' ? i + 1 : e.key === 'k' || e.key === 'ArrowUp' ? i - 1 : null;
    const group = GROUPS.find((g) => g.own === e.key);
    if (step !== null) all[(step + all.length) % all.length]?.focus();
    else if (group && group.key !== here) {
      at = group.key;
      all.find((b) => b.dataset.key === group.key)?.focus();
    } else if (group || e.key === 'q' || e.key === 'Enter') e.currentTarget.close();
    else if (e.key === 'x') onquery(setTerm(q, here, []));
    else return;
    e.preventDefault();
  }
</script>

<button bind:this={button} class="btn filters" aria-expanded={!!at} disabled={!data} title="People, milestones, tags (u, M, t)" onclick={() => (at = 'user')}>
  Filters<Icon name="down" size={14} />
</button>

{#if at && data}
  <Popover label="Filters" anchor={button} onclose={() => (at = '')} onkeydown={keydown}>
    <div bind:this={list}>
      {#each GROUPS as g (g.key)}
        <h3>{g.title}</h3>
        {#each rows(data, g.key) as r (r.value)}
          {@const colour = slots([r.colour])[0]}
          <label class="item">
            <input type="checkbox" data-key={g.key} checked={held.has(conditionId(g.key, r.value))} onchange={(e) => pick(g.key, r.value, e.currentTarget.checked)} />
            <span class="box"><Icon name="check" size={12} /></span>
            {#if colour}<span class="dot" style:--d={colour.dark} style:--l={colour.light}></span>{/if}
            <span class="name">{r.value}</span>
            <span class="n">{r.count}</span>
          </label>
        {:else}
          <p class="none">Nothing to pick on this board.</p>
        {/each}
      {/each}
    </div>
    <p class="hint">space ticks · x clears a group · esc closes</p>
  </Popover>
{/if}

<style>
  label { position: relative; }
  input { position: absolute; left: 8px; width: 18px; height: 18px; margin: 0; opacity: 0; cursor: pointer; z-index: 1; }
  .box { display: grid; place-items: center; width: 18px; height: 18px; flex: none; border-radius: 5px; box-shadow: inset 0 0 0 1.5px var(--line2); color: transparent; }
  input:checked + .box { background: var(--accent); color: var(--on-accent); box-shadow: none; }
  input:focus-visible + .box { outline: 2px solid var(--accent); outline-offset: 2px; }
  .dot { width: 8px; height: 8px; border-radius: 99px; background: var(--d); flex: none; }
  :global([data-theme='light']) .dot { background: var(--l); }
  .name { flex: 1; min-width: 0; overflow-wrap: anywhere; }
  .n, .hint, .none { color: var(--text2); font-size: 12px; }
  .n { font-variant-numeric: tabular-nums; }
  .none, .hint { margin: 0; padding: 4px 8px; }
  @media (max-width: 759px) { .hint { display: none; } }
  @media (forced-colors: active) { input:checked + .box { forced-color-adjust: none; background: Highlight; color: HighlightText; } }
</style>
