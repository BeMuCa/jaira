<script lang="ts">
  import Icon from '@/shared/ui/Icon.svelte';
  import { notifyState, type Permission } from '../model/notify.svelte';

  let { wanted, permission, ontoggle }: { wanted: boolean; permission: Permission; ontoggle: () => void } = $props();

  const bell = $derived(notifyState(wanted, permission));
</script>

<button class="btn ghost ico bell" class:on={bell.on} aria-pressed={bell.on} disabled={bell.disabled} title={bell.title} aria-label="Notifications" onclick={ontoggle}>
  <Icon name="bell" size={16} />
</button>

<style>
  .bell.on { color: var(--t-orange); }
</style>
