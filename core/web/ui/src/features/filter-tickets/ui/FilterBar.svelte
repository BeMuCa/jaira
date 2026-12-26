<script lang="ts">
  import { Button } from '@/shared/ui/button';
  import { Input } from '@/shared/ui/input';
  import * as NativeSelect from '@/shared/ui/native-select';
  import { byBoardOrder, laneColour } from '@/entities/lane';
  import { WHERES, emptyFilter, narrows, type Filter } from '../model/filter';
  import ChipSelect from './ChipSelect.svelte';

  let { filter = $bindable(), lanes, tags, people, keys }: {
    filter: Filter;
    lanes: string[];
    tags: string[];
    people: string[];
    // The keys of tasks in other systems the epics carry.
    keys: string[];
  } = $props();
</script>

<form class="mt-4 flex flex-wrap items-end gap-3" role="search" onsubmit={(e) => e.preventDefault()}>
  <label class="text-muted-foreground grid flex-[1_1_14rem] gap-1 text-sm">Search <Input class="text-foreground" type="search" bind:value={filter.q} placeholder="title, goal or id" /></label>
  <ChipSelect label="Lane" any="any" options={byBoardOrder(lanes)} bind:chips={filter.lane} colour={laneColour} />
  <ChipSelect label="Tag" any="any" options={tags} bind:chips={filter.tag} />
  {#if keys.length || filter.key.length}
    <ChipSelect label="Key" title="The key of a task in another system an epic carries: its tickets and their follow-ups" any="any" options={keys} bind:chips={filter.key} />
  {/if}
  <ChipSelect label="Where" title="Board, logbook, archive (put away unfinished or finished) or rejected" any="board" options={WHERES} bind:chips={filter.where} />
  <ChipSelect label="Person" title="Created it, is assigned it, or changed it last" any="anyone" options={people} bind:chips={filter.person} />
  <div class="text-muted-foreground grid gap-1 text-sm" role="group" aria-label="Date">
    <span>Date</span>
    <div class="text-foreground flex flex-wrap items-center gap-1.5">
      <NativeSelect.Root bind:value={filter.date} aria-label="Which date">
        <NativeSelect.Option value="created">created</NativeSelect.Option>
        <NativeSelect.Option value="updated">last changed</NativeSelect.Option>
        <NativeSelect.Option value="filed">filed away</NativeSelect.Option>
      </NativeSelect.Root>
      <Input class="w-auto" type="date" bind:value={filter.from} aria-label="From" />
      <span aria-hidden="true">–</span>
      <Input class="w-auto" type="date" bind:value={filter.to} aria-label="To" />
    </div>
  </div>
  {#if narrows(filter)}
    <Button variant="outline" onclick={() => (filter = emptyFilter())}>Clear</Button>
  {/if}
</form>
