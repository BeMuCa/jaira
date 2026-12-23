<script lang="ts">
  import { ReviewPage } from '@/pages/review';
  import { WaitingPage } from '@/pages/waiting';
</script>

<!-- 'jaira web' answers both addresses with this one build. -->
{#if location.pathname === '/waiting'}<WaitingPage />{:else}<ReviewPage />{/if}
