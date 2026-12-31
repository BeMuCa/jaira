<script lang="ts">
  import ChevronDownIcon from '@lucide/svelte/icons/chevron-down';
  import { Button } from '@/shared/ui/button';
  import { Input } from '@/shared/ui/input';
  import * as NativeSelect from '@/shared/ui/native-select';
  import { byBoardOrder, laneColour } from '@/entities/lane';
  import { WHERES, countSet, emptyFilter, narrows, openOnly, type Filter } from '../model/filter';
  import ChipSelect from './ChipSelect.svelte';

  let { filter = $bindable(), lanes, tags, people, assignees, keys, isOpenOnly = false }: {
    filter: Filter;
    lanes: string[];
    tags: string[];
    people: string[];
    assignees: string[];
    // The keys of tasks in other systems the epics carry.
    keys: string[];
    // Only open tickets are listed: nothing asks where a filed one lies.
    isOpenOnly?: boolean;
  } = $props();

  const counting = $derived(isOpenOnly ? openOnly(filter) : filter);
  const set = $derived(countSet(counting));
  // On a phone the filters are folded behind a button.
  let isUnfolded = $state(false);
  const id = $props.id();
</script>

<form class="mt-4 flex flex-wrap items-end gap-3" role="search" onsubmit={(e) => e.preventDefault()}>
  <label class="text-muted-foreground grid flex-[1_1_10rem] md:flex-[1_1_14rem] gap-1 text-sm">Search <Input class="text-foreground" type="search" bind:value={filter.q} placeholder="title, goal or id" /></label>
  <Button variant="outline" class="md:hidden" aria-expanded={isUnfolded} aria-controls={id} onclick={() => (isUnfolded = !isUnfolded)}>Filter{#if set}{` (${set})`}{/if}<ChevronDownIcon class={isUnfolded ? 'rotate-180' : ''} aria-hidden="true" /></Button>
  <div {id} class={['md:contents', isUnfolded ? 'order-last flex basis-full flex-wrap items-end gap-3' : 'hidden']}>
  <ChipSelect label="Lane" any="any" options={byBoardOrder(lanes)} bind:chips={filter.lane} colour={laneColour} />
  <ChipSelect label="Tag" any="any" options={tags} bind:chips={filter.tag} />
  {#if keys.length || filter.key.length}
    <ChipSelect label="Key" title="The key of a task in another system an epic carries: its tickets and their follow-ups" any="any" options={keys} bind:chips={filter.key} />
  {/if}
  {#if !isOpenOnly}
    <ChipSelect label="Where" title="Board, logbook, archive (put away unfinished or finished) or rejected" any="board" options={WHERES} bind:chips={filter.where} />
  {/if}
  <ChipSelect label="Person" title="Created it, is assigned it, or changed it last" any="anyone" options={people} bind:chips={filter.person} />
  <ChipSelect label="Assignee" title="Is assigned it" any="anyone" options={assignees} bind:chips={filter.assignee} />
  <div class="text-muted-foreground grid gap-1 text-sm" role="group" aria-label="Date">
    <span>Date</span>
    <div class="text-foreground flex flex-wrap items-center gap-1.5">
      <NativeSelect.Root bind:value={filter.date} aria-label="Which date">
        <NativeSelect.Option value="created">created</NativeSelect.Option>
        <NativeSelect.Option value="updated">last changed</NativeSelect.Option>
        {#if !isOpenOnly || filter.date === 'filed'}<NativeSelect.Option value="filed">filed away</NativeSelect.Option>{/if}
      </NativeSelect.Root>
      <Input class="w-auto" type="date" bind:value={filter.from} aria-label="From" />
      <span aria-hidden="true">–</span>
      <Input class="w-auto" type="date" bind:value={filter.to} aria-label="To" />
    </div>
  </div>
  </div>
  {#if narrows(counting)}
    <Button variant="outline" onclick={() => (filter = emptyFilter())}>Clear</Button>
  {/if}
</form>
