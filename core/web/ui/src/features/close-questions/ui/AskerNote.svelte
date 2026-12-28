<script lang="ts">
  import type { ChatQuestion } from '@/entities/message';
  import { askerText } from '../model/close';

  let { question }: { question: ChatQuestion } = $props();
  const text = $derived(askerText(question));
</script>

{#if text}<p class={['text-sm', question.asker === 'gone' ? 'text-look' : 'text-muted-foreground']}>{text}</p>{/if}
