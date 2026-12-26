<script lang="ts">
  import ChevronsUpDownIcon from '@lucide/svelte/icons/chevrons-up-down';
  import { buttonVariants } from '@/shared/ui/button';
  import * as Popover from '@/shared/ui/popover';
  import { projectHref } from '../model/address';
  import { elsewhereText } from '../model/elsewhere';
  import type { Project } from '../model/types';

  let { projects, current }: { projects: Project[]; current: string } = $props();

  const here = $derived(projects.find((p) => p.key === current));
  const elsewhere = $derived(elsewhereText(projects, current));
</script>

<Popover.Root>
  <Popover.Trigger class={buttonVariants({ variant: 'outline', class: 'h-auto min-h-11 w-full justify-between px-3 py-1.5 text-left whitespace-normal' })}>
    <span class="min-w-0">
      <span class="sr-only">Project:</span>
      <span class="block truncate font-semibold">{here?.name ?? 'Choose a project'}</span>
      {#if elsewhere}<span class="text-muted-foreground block text-xs font-normal">{elsewhere}</span>{/if}
    </span>
    <ChevronsUpDownIcon class="text-muted-foreground" aria-hidden="true" />
  </Popover.Trigger>
  <Popover.Content align="start" class="max-h-[70dvh] w-(--bits-popover-anchor-width) overflow-y-auto p-1 md:w-96">
    <!-- Links, not buttons: another project is another page, which can be shared. -->
    <ul class="text-base md:text-sm">
      {#each projects as p (p.key)}
        <li>
          <a class="hover:bg-accent aria-[current]:bg-accent flex min-h-11 items-center justify-between gap-3 rounded-md px-2.5 py-1.5 aria-[current]:font-semibold" href={projectHref(location.pathname, p.key) + location.hash} aria-current={p.key === current ? 'page' : undefined}>
            <span class="min-w-0">{p.name}</span>
            {#if !p.error}<span class={['shrink-0 text-xs', p.waiting ? 'text-look' : 'text-muted-foreground']}>{p.waiting === null ? 'not counted' : `${p.waiting} waiting`}</span>{/if}
          </a>
          {#if p.error}<p class="text-destructive px-2.5 pb-2 text-sm whitespace-pre-line">Cannot be opened: {p.error}</p>{/if}
          {#if p.problem}<p class="text-destructive px-2.5 pb-2 text-sm whitespace-pre-line">{p.waiting === null ? 'Not counted' : 'More may wait here'}: {p.problem}</p>{/if}
        </li>
      {/each}
    </ul>
  </Popover.Content>
</Popover.Root>
