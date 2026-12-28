<script lang="ts">
  import Icon from '@/shared/ui/Icon.svelte';

  // What is wrong with what is on screen, above every view. It never says a
  // change was pushed: nothing here pushes.
  let { offline, waiting, error, retrying, onreconnect, onretry }: {
    offline: boolean;
    waiting: number; // tickets with a write still queued
    error: string;
    retrying: boolean;
    onreconnect: () => void;
    onretry: () => void;
  } = $props();
</script>

{#if offline || error}
  <div class="notice-bar" role="status">
    <Icon name="warn" />
    <span>
      {#if offline}
        Live updates are offline. {waiting ? `${waiting} ${waiting === 1 ? 'change waits' : 'changes wait'} to be pushed.` : 'What you see may be behind.'}
      {:else}
        The board could not be read again: {error}. What you see may be behind.
      {/if}
    </span>
    <button class="btn sm" disabled={offline && retrying} onclick={offline ? onreconnect : onretry}>Retry now</button>
  </div>
{/if}

<style>
  .notice-bar {
    display: flex; align-items: center; gap: 10px; margin: 0 20px 8px; padding: 6px 6px 6px 12px;
    border-radius: var(--r-el); background: var(--b-yellow); color: var(--t-yellow); animation: rise var(--med) var(--curve);
  }
  span { flex: 1; min-width: 0; overflow-wrap: anywhere; }
  .btn { background: light-dark(#0000001a, #ffffff26); color: inherit; }
  @keyframes rise { from { opacity: 0; transform: translateY(6px); } }
  @media (max-width: 759px) { .notice-bar { margin: 0 12px 8px; } }
  @media (forced-colors: active) { .notice-bar { outline: 1px solid transparent; } }
</style>
