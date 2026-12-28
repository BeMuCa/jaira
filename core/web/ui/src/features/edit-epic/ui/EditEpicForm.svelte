<script lang="ts">
  import { untrack } from 'svelte';
  import { Button } from '@/shared/ui/button';
  import { Input } from '@/shared/ui/input';
  import { Textarea } from '@/shared/ui/textarea';
  import type { Epic } from '@/entities/epic';
  import type { EpicEdit, EpicFields } from '../api/set';
  import { editOf, heldAs, keysEdit, linkable, rebase, type KeyRow } from '../model/edit';

  let { epic, onsave, oncancel }: {
    epic: Epic;
    // Resolves when the epic is written; throws with the server's message,
    // after the page has reloaded the epics.
    onsave: (edit: EpicEdit) => Promise<void>;
    oncancel: () => void;
  } = $props();

  const fieldsOf = (e: Epic): EpicFields => ({ title: e.title, description: e.description, body: e.body });

  // What the editor opened on. The page reloads the epics on every change; the
  // form keeps this, so a save is checked against what the person read.
  const opened = untrack(() => fieldsOf(epic));
  let base = $state(opened);
  let title = $state(opened.title);
  let description = $state(opened.description);
  let body = $state(opened.body);
  // The keys as the form opened on them, and one row per key to edit, a blank
  // one at the end to add a key. A read row remembers its key (from), so a
  // rename that cannot be saved keeps the line it started from.
  const keysRead = untrack(() => epic.external ?? []);
  let keys: KeyRow[] = $state([...keysRead.map((x) => ({ key: x.key, url: x.url, from: x.key })), { key: '', url: '' }]);
  let error = $state('');
  let busy = $state(false);

  async function submit(e: SubmitEvent) {
    e.preventDefault();
    const k = keysEdit(keysRead, keys);
    const fields = editOf(base, { title, description, body });
    if (!fields && !k.add_external && !k.drop_external) return oncancel();
    const edit = { ...(fields ?? { base }), ...k };
    busy = true;
    try {
      await onsave(edit);
    } catch (err) {
      error = (err as Error).message;
      // The page has reloaded by now. When somebody else changed the epic,
      // the form takes that state as its base and keeps what was typed: a
      // second Save is then a decision made knowing it, and goes through.
      const r = rebase(base, { title, description, body }, fieldsOf(epic));
      if (r.changed.length) {
        base = r.base;
        ({ title, description, body } = r.mine);
        const now = r.changed.map((f) => (f === 'body' ? 'the text' : `the ${f} to "${r.base[f]}"`));
        error = `Somebody changed ${now.join(' and ')} meanwhile. What you typed is kept; Save again to write it over that.`;
      }
    } finally {
      busy = false;
    }
  }
</script>

<form class="grid gap-3" onsubmit={submit}>
  <label class="text-muted-foreground grid gap-1 text-sm">Title <Input class="text-foreground" bind:value={title} required /></label>
  <label class="text-muted-foreground grid gap-1 text-sm">Description <Input class="text-foreground" bind:value={description} placeholder="one line on what the feature is for" /></label>
  <label class="text-muted-foreground grid gap-1 text-sm">Text <Textarea class="text-foreground max-h-[60dvh] font-mono" bind:value={body} rows={12} placeholder="markdown" /></label>
  <fieldset class="grid gap-1.5">
    <legend class="text-muted-foreground mb-1 text-sm" title="The key of the task in another system this epic stands for, with its link. It stays on the epic, never on a ticket.">External keys</legend>
    {#each keys as row, i (i)}
      <!-- The link is plain text, not type="url": the browser would refuse the
           whole form over one hand-written line. A bad link marks its row
           and is left out of the save; everything else is written. -->
      <div class="flex gap-1.5">
        <Input bind:value={row.key} class="w-32 shrink-0" placeholder="JIRA-1234" aria-label="Key" />
        <Input bind:value={row.url} placeholder="https://…" aria-label="Link" aria-invalid={!linkable(row.url)} />
        {#if i < keys.length - 1}
          <Button variant="outline" size="icon" aria-label="Remove {row.key}" onclick={() => keys.splice(i, 1)}>×</Button>
        {:else}
          <Button variant="outline" size="icon" aria-label="Add another key" onclick={() => keys.push({ key: '', url: '' })}>+</Button>
        {/if}
      </div>
      {#if !linkable(row.url)}<p class="text-destructive text-sm">Not an http(s) link — this line is not saved{heldAs(row) ? ` and stays as ${heldAs(row)}` : ''}; the rest of the form is.</p>{/if}
    {/each}
  </fieldset>
  {#if error}<p class="text-destructive" role="alert">{error}</p>{/if}
  <div class="flex gap-2">
    <Button type="submit" disabled={busy}>Save</Button>
    <Button variant="outline" onclick={oncancel}>Cancel</Button>
  </div>
</form>
