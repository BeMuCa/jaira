<script lang="ts">
  import { tick } from 'svelte';
  import { Badge } from '@/shared/ui/badge';
  import { Button } from '@/shared/ui/button';
  import * as NativeSelect from '@/shared/ui/native-select';
  import { addChip, removeChip, toggleChip, type Chip } from '../model/filter';

  // A dropdown that adds what is picked as a chip beside it. A click on the
  // chip turns 'X' into 'not X' and back; × takes it away.
  let { label, title, any, options, chips = $bindable(), colour }: {
    label: string;
    title?: string;
    any: string;
    options: string[];
    chips: Chip[];
    colour?: (value: string) => string;
  } = $props();

  const left = $derived(options.filter((o) => !chips.some((c) => c.value === o)));

  // A value of any length wraps inside its chip instead of widening the page.
  const VALUE = 'h-auto min-h-7 touch:h-auto touch:min-h-11 min-w-0 shrink text-left whitespace-normal';

  let picked = $state('');

  // Back on its first line only once Svelte has drawn the pick: in the same
  // turn it leaves a select that has the focus alone, and it would stay blank.
  async function pick() {
    if (picked) chips = addChip(chips, picked);
    await tick();
    picked = '';
  }
</script>

<div class="text-muted-foreground grid gap-1 text-sm" role="group" aria-label={label} {title}>
  <span>{label}</span>
  <div class="text-foreground flex flex-wrap items-center gap-1.5">
    <NativeSelect.Root class="max-w-full" bind:value={picked} onchange={pick} aria-label="Add {/^[aeiou]/i.test(label) ? 'an' : 'a'} {label.toLowerCase()}">
      <NativeSelect.Option value="">{chips.length ? '+ add' : any}</NativeSelect.Option>
      {#each left as o (o)}<NativeSelect.Option value={o} style={colour ? `color: ${colour(o)}` : undefined}>{colour ? '● ' : ''}{o}</NativeSelect.Option>{/each}
    </NativeSelect.Root>
    {#each chips as c (c.value)}
      <Badge variant="outline" class={['border-input h-auto max-w-full shrink gap-0 rounded-lg p-0', c.not && 'border-dashed']} style={colour ? `border-left: 4px solid ${colour(c.value)}` : undefined}>
        <Button variant="ghost" size="sm" class={[VALUE, c.not && 'text-muted-foreground']} title={c.not ? 'Click to keep only this' : 'Click to leave this out'} onclick={() => (chips = toggleChip(chips, c.value))}>{c.not ? `not ${c.value}` : c.value}</Button>
        <Button variant="ghost" size="sm" class="text-muted-foreground" aria-label="Remove {c.value}" onclick={() => (chips = removeChip(chips, c.value))}>×</Button>
      </Badge>
    {/each}
  </div>
</div>
