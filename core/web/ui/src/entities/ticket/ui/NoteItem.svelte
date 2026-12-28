<script lang="ts">
  import { dateTime, renderMarkdown } from '@/shared/lib';
  import type { Note } from '../model/types';

  let { note }: { note: Note } = $props();

  // renderMarkdown escapes raw HTML and sanitises what is left, which is what
  // makes {@html} safe here.
  const html = $derived(renderMarkdown(note.text));
</script>

<li class="border-t py-2">
  <header class="text-muted-foreground text-xs"><time datetime={note.at}>{dateTime(note.at)}</time> · <span class="font-semibold">{note.author}</span></header>
  <div class="md">{@html html}</div>
</li>
