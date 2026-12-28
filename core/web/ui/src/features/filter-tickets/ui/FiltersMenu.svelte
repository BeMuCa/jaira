<script lang="ts">
  import { tick } from 'svelte';
  import { byBoardOrder, laneColour } from '@/entities/lane';
  import Icon from '@/shared/ui/Icon.svelte';
  import Popover from '@/shared/ui/Popover.svelte';
  import { DATE_WORDS, WHERES, conditions, emptyFilter, type Filter } from '../model/filter';
  import ChipSelect from './ChipSelect.svelte';

  let { filter = $bindable(), lanes, tags, people, keys }: {
    filter: Filter;
    lanes: string[];
    tags: string[];
    people: string[];
    // The keys of tasks in other systems the epics carry.
    keys: string[];
  } = $props();

  let button = $state<HTMLButtonElement>();
  let open = $state(false);
  const active = $derived(conditions(filter));
  let row = $state<HTMLElement>();

  // A control that removes itself drops the focus to the page, where the page
  // keys would work: from a chip it goes to the one that moved up, else Clear
  // all, else Filters; inside the menu to the search field.
  async function remove(i: number) {
    filter = active[i].without;
    await tick();
    (row?.querySelectorAll<HTMLElement>('.chip button')[i] ?? row?.querySelector<HTMLElement>('.clear') ?? button)?.focus();
  }
  async function clear() {
    filter = emptyFilter();
    await tick();
    button?.focus();
  }
  async function stay(e: MouseEvent & { currentTarget: HTMLFormElement }) {
    const form = e.currentTarget;
    if (!(e.target as Element).closest('button')) return;
    await tick();
    if (!form.contains(document.activeElement)) form.querySelector('input')?.focus();
  }
</script>

<div class="filters-row" bind:this={row}>
  <button bind:this={button} class="btn" aria-haspopup="dialog" aria-expanded={open} onclick={() => (open = true)}>
    <Icon name="filter" />Filters{#if active.length}<span class="cnt">{active.length}</span>{/if}<Icon name="down" size={12} />
  </button>
  {#each active as c, i (c.id)}
    <span class="chip">{c.text}<button type="button" aria-label="Remove {c.text}" onclick={() => remove(i)}><Icon name="close" size={12} /></button></span>
  {/each}
  {#if active.length}<button class="btn ghost sm clear" onclick={clear}>Clear all</button>{/if}
</div>

{#if open && button}
  <Popover label="Filters" anchor={button} width={360} align="left" onclose={() => (open = false)}>
    <!-- svelte-ignore a11y_click_events_have_key_events, a11y_no_noninteractive_element_interactions -->
    <form class="filters" role="search" onclick={stay} onsubmit={(e) => e.preventDefault()}>
      <label>Search <input class="field" type="search" bind:value={filter.q} placeholder="title, goal or id" /></label>
      <ChipSelect label="Lane" any="any" options={byBoardOrder(lanes)} bind:chips={filter.lane} colour={laneColour} />
      <ChipSelect label="Tag" any="any" options={tags} bind:chips={filter.tag} />
      {#if keys.length || filter.key.length}
        <ChipSelect label="Key" title="The key of a task in another system an epic carries: its tickets and their follow-ups" any="any" options={keys} bind:chips={filter.key} />
      {/if}
      <ChipSelect label="Where" title="Board, logbook, archive (put away unfinished or finished) or rejected" any="board" options={WHERES} bind:chips={filter.where} />
      <ChipSelect label="Person" title="Created it, is assigned it, or changed it last" any="anyone" options={people} bind:chips={filter.person} />
      <div class="range" role="group" aria-label="Date">
        <span>Date</span>
        <select class="field" bind:value={filter.date} aria-label="Which date">
          {#each Object.entries(DATE_WORDS) as [value, words] (value)}<option {value}>{words}</option>{/each}
        </select>
        <div class="row">
          <input class="field" type="date" bind:value={filter.from} aria-label="From" />
          <span aria-hidden="true">–</span>
          <input class="field" type="date" bind:value={filter.to} aria-label="To" />
        </div>
      </div>
      {#if active.length}
        <button class="btn" type="button" onclick={() => (filter = emptyFilter())}>Clear</button>
      {/if}
    </form>
  </Popover>
{/if}

<style>
  .filters-row { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; min-width: 0; }
  .chip { max-width: 100%; min-width: 0; overflow-wrap: anywhere; height: auto; min-height: 24px; }
  .cnt {
    display: inline-grid; place-items: center; min-width: 18px; height: 18px; padding: 0 5px; border-radius: 99px;
    background: var(--accent); color: var(--on-accent); font-size: 12px; font-weight: 600; font-variant-numeric: tabular-nums;
  }
  .filters { display: grid; gap: 10px; padding: 4px; }
  label, .range { display: grid; gap: 4px; font-size: 12px; color: var(--text2); }
  .field { width: 100%; min-width: 0; font-size: 14px; }
  .filters :global(select) { width: 100%; }
  .row { display: flex; gap: 6px; align-items: center; }
</style>
