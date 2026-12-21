<script lang="ts">
  import Icon from '@/shared/ui/Icon.svelte';
  import type { Permission } from '../model/notify.svelte';

  let { wanted, permission, ontoggle }: { wanted: boolean; permission: Permission; ontoggle: () => void } = $props();

  const on = $derived(wanted && permission === 'granted');
  const blocked = $derived(permission === 'denied' || permission === 'unsupported');
  const title = $derived(
    permission === 'unsupported'
      ? 'This browser has no notifications'
      : blocked
        ? 'Notifications are blocked for this site in the browser settings'
        : on
          ? 'Notifications on: a ticket that needs you raises one. Click to turn off'
          : 'Notify me when a ticket needs me. Click to turn on',
  );
</script>

<button class="bell" class:on class:blocked aria-pressed={on} disabled={blocked && !on} {title} aria-label="Notifications" onclick={ontoggle}>
  <Icon name="bell" size={16} />
</button>

<style>
  .bell {
    display: grid; place-items: center; padding: 0.4rem; border: 1px solid var(--line);
    border-radius: var(--radius-sm); background: var(--panel); color: var(--muted);
    transition: background var(--ease), border-color var(--ease);
  }
  .bell:hover:not(:disabled) { background: var(--hover); }
  .bell.on { border-color: var(--waiting); color: var(--waiting); }
  .bell.blocked { opacity: 0.4; cursor: not-allowed; }
</style>
