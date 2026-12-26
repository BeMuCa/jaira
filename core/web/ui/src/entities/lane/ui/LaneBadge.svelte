<script lang="ts">
  import { Badge } from '@/shared/ui/badge';
  import { laneColour } from '../model/colour.svelte';

  let { lane }: { lane: string } = $props();
</script>

<Badge variant="outline" class="max-w-40 border-current bg-[color-mix(in_oklab,currentColor_12%,transparent)]" style="color: {laneColour(lane)}" title={lane}><span class="truncate">{lane}</span></Badge>
