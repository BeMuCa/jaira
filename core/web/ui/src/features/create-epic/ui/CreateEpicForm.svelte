<script lang="ts">
  import { Button } from '@/shared/ui/button';
  import * as Card from '@/shared/ui/card';
  import { Input } from '@/shared/ui/input';
  import { Textarea } from '@/shared/ui/textarea';

  let { oncreate }: {
    // Resolves when the epic is written; throws with the server's message.
    oncreate: (name: string, title: string, description: string) => Promise<void>;
  } = $props();

  let open = $state(false);
  let name = $state('');
  let title = $state('');
  let description = $state('');
  let error = $state('');
  let busy = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    busy = true;
    try {
      await oncreate(name.trim(), title.trim(), description.trim());
      name = title = description = error = '';
      open = false;
    } catch (err) {
      error = (err as Error).message;
    } finally {
      busy = false;
    }
  }
</script>

{#if !open}
  <Button variant="outline" class="justify-self-start" onclick={() => (open = true)}>+ New epic</Button>
{:else}
  <Card.Root size="sm"><form class="grid gap-3 px-(--card-spacing)" onsubmit={submit}>
    <label class="text-muted-foreground grid gap-1 text-sm">Name <Input class="text-foreground" bind:value={name} required placeholder="pay-later" /></label>
    <label class="text-muted-foreground grid gap-1 text-sm">Title <Input class="text-foreground" bind:value={title} placeholder="what a person reads" /></label>
    <label class="text-muted-foreground grid gap-1 text-sm">Description <Textarea class="text-foreground" bind:value={description} rows={2} placeholder="what the feature is for" /></label>
    {#if error}<p class="text-destructive" role="alert">{error}</p>{/if}
    <div class="flex gap-2">
      <Button type="submit" disabled={busy}>Create</Button>
      <Button variant="outline" onclick={() => (open = false)}>Cancel</Button>
    </div>
  </form></Card.Root>
{/if}
