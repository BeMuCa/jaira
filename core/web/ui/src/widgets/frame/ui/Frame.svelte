<script lang="ts">
  import type { Component, Snippet } from 'svelte';
  import InboxIcon from '@lucide/svelte/icons/inbox';
  import MessageSquareIcon from '@lucide/svelte/icons/message-square';
  import SquareKanbanIcon from '@lucide/svelte/icons/square-kanban';
  import LayoutDashboardIcon from '@lucide/svelte/icons/layout-dashboard';
  import { BoardSwitch, withBoard } from '@/entities/board';
  import { ProjectSwitch, withProject, type Project } from '@/entities/project';
  import { Badge } from '@/shared/ui/badge';
  import { countOf, PAGES, unreadOf, type Counted, type Page } from '../model/pages';

  // project is the key in the address; counted is countOf's, unread unreadOf's; boards are the
  // names of the project's and board the one chosen.
  let { projects, project, page, counted, unread, boards, board = $bindable(), children }: { projects: Project[]; project: string; page: Page; counted?: Counted; unread?: number; boards: string[]; board: string; children: Snippet } = $props();

  const ICONS: Record<Page, Component> = { waiting: InboxIcon, messages: MessageSquareIcon, overview: LayoutDashboardIcon, board: SquareKanbanIcon };
  // The entry of the open page loads nothing: a load would drop what was typed.
  // With a modifier key it still opens a tab of its own.
  const stay = (e: MouseEvent) => { if (!(e.ctrlKey || e.metaKey || e.shiftKey)) e.preventDefault(); };
  const counts = $derived<Partial<Record<Page, { text: string; label: string }>>>({ waiting: countOf(projects.find((p) => p.key === project), counted), messages: unreadOf(unread) });
</script>

<!-- One bar in the page: at the left of a computer's screen; on a phone the
     project stands on top and the pages at the bottom, where the thumb is. A page
     with data-fill in it gets the height of the screen to fill. -->
<div class="max-md:has-data-fill:flex max-md:has-data-fill:min-h-dvh max-md:has-data-fill:flex-col md:grid md:min-h-dvh md:grid-cols-[15rem_minmax(0,1fr)]">
  {#if projects.length > 0}
    <header class="bg-background md:bg-sidebar sticky top-0 z-10 border-b px-3 py-1.5 md:flex md:h-dvh md:flex-col md:gap-3 md:overflow-y-auto md:border-r md:border-b-0 md:p-3">
      <p class="hidden px-2 font-semibold md:block">jaira</p>
      <div class="flex items-center gap-1.5 md:flex-col md:items-stretch">
        <div class="min-w-0 flex-1"><ProjectSwitch {projects} current={project} /></div>
        <!-- Waiting and Overview are about every board: no choice there. -->
        {#if page === 'board'}<BoardSwitch {boards} bind:board class="w-2/5 shrink-0 md:w-full" />{/if}
      </div>
      {#if project !== ''}
        <nav aria-label="Pages" class="bg-background fixed inset-x-0 bottom-0 grid grid-cols-4 border-t px-2 pt-1 pb-[calc(0.25rem+env(safe-area-inset-bottom))] md:static md:flex md:flex-col md:gap-0.5 md:border-0 md:bg-transparent md:p-0">
          {#each PAGES as p (p.page)}
            {@const Icon = ICONS[p.page]}
            {@const count = counts[p.page]}
            <a
              href={p.path + withProject(withBoard('', board), project) + p.hash}
              aria-current={p.page === page ? 'page' : undefined}
              onclick={p.page === page ? stay : undefined}
              class="text-muted-foreground aria-[current]:bg-accent aria-[current]:text-foreground md:text-foreground md:hover:bg-accent relative flex h-13 flex-col items-center justify-center gap-0.5 rounded-lg text-xs font-medium aria-[current]:font-semibold md:h-9 md:touch:h-11 md:flex-row md:justify-start md:gap-2.5 md:px-2.5 md:text-sm"
            >
              <Icon class="size-5 md:size-4" aria-hidden="true" />
              {p.label}
              {#if count}
                <Badge class="absolute top-0.5 left-[calc(50%+0.4rem)] h-4.5 px-1.5 md:static md:ml-auto md:h-5"><span aria-hidden="true">{count.text}</span><span class="sr-only">{count.label}</span></Badge>
              {/if}
            </a>
          {/each}
        </nav>
      {/if}
    </header>
  {/if}
  <main class="min-w-0 has-data-fill:flex has-data-fill:flex-1 has-data-fill:flex-col px-3 pt-4 pb-[calc(5.5rem+env(safe-area-inset-bottom))] md:col-start-2 md:px-7 md:pt-5 md:pb-10">
    {@render children()}
  </main>
</div>
