<script lang="ts">
  import type { ChatQuestion } from '@/entities/message';
  import { askerText } from '../model/close';

  let { question }: { question: ChatQuestion } = $props();
  const text = $derived(askerText(question));
</script>

{#if text}<p class:gone={question.asker === 'gone'}>{text}</p>{/if}

<style>
  p { margin: 0; font-size: 12px; color: var(--text2); }
  .gone { color: var(--t-orange); }
</style>
