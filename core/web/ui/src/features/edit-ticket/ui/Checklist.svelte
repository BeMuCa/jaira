<script lang="ts">
  import type { Item } from '@/entities/ticket';
  import { send } from '../api/write';
  import { itemSlot, locate, type Draft, type Section } from '../model/drafts';
  import { rowKeys, type Row } from '../model/keys';
  import NewText from './NewText.svelte';
  import SavedText from './SavedText.svelte';

  let { repo, id, section, title, items, edit, add, drafts }: {
    repo: string;
    id: string;
    section: Section;
    title: string;
    items: Item[];
    edit: boolean;
    add: boolean;
    // The ticket's drafts, to find the ones of these rows.
    drafts: Draft[];
  } = $props();

  let last: Row[] = [];
  const rows = $derived.by(() => {
    last = rowKeys(last, items.map((i) => i.text));
    return items.map((item, i) => ({ item, key: last[i].key }));
  });

  const STATES: [string, string][] = [['todo', 'todo'], ['doing', 'doing'], ['done', 'done'], ['superseded', 'superseded']];
  const settled = $derived(items.filter((i) => i.state === 'done').length);

  // The draft of a row: the one whose item now sits here, or, when its item was
  // reworded elsewhere, the one that was typed at this place.
  function draftFor(it: Item, part: 'text' | 'proof' | 'state') {
    return drafts.find((d) => {
      if (d.slot.kind !== 'item' || d.slot.section !== section || d.slot.part !== part) return false;
      const at = locate(items, d.slot.n, d.slot.item);
      return (at ?? d.slot.n) === it.n;
    });
  }
</script>

{#if items.length > 0 || add}
  <section>
    <h3>{title} <small>{#if items.length}{settled}/{items.length}{/if}</small></h3>
    <ul>
      {#each rows as { item, key } (key)}
        <li class={item.state}>
          <span class="state">
            <SavedText {repo} {id} label="{title} item {item.n} state" target={itemSlot(section, item.n, item.text, 'state')}
              value={item.state} options={STATES} readonly={!edit} draft={draftFor(item, 'state')} />
          </span>
          <div class="texts">
            <SavedText {repo} {id} label="{title} item {item.n} text" target={itemSlot(section, item.n, item.text, 'text')}
              value={item.text} multiline emptyReverts readonly={!edit} draft={draftFor(item, 'text')} />
            {#if edit || item.proof || draftFor(item, 'proof')}
              <span class="proof">
                <SavedText {repo} {id} label="{title} item {item.n} proof" target={itemSlot(section, item.n, item.text, 'proof')}
                  value={item.proof} placeholder="proof" emptyReverts readonly={!edit} draft={draftFor(item, 'proof')} />
              </span>
            {/if}
          </div>
        </li>
      {/each}
    </ul>
    {#if add}
      <NewText {repo} {id} name="item/{section}" label="New {title} item" placeholder="add item" button="Add"
        send={(r, i, text) => send(r, i, 'POST', '/dod', { section, items: [text] })} />
    {/if}
  </section>
{/if}

<style>
  h3 { margin: 1.1rem 0 0.35rem; font-size: 0.8rem; font-weight: 650; color: var(--muted); text-transform: uppercase; letter-spacing: 0.03em; }
  h3 small { text-transform: none; letter-spacing: 0; font-weight: normal; margin-left: 0.35rem; }
  ul { list-style: none; margin: 0 0 0.35rem; padding: 0; display: grid; gap: 0.4rem; }
  li { display: grid; grid-template-columns: 7.5rem minmax(0, 1fr); gap: 0 0.5rem; align-items: start; }
  .state { display: flex; font-size: 0.85rem; }
  .texts { display: grid; min-width: 0; }
  .proof { display: flex; font-size: 0.8rem; color: var(--muted); }
  li.done .state { color: var(--accent); }
  li.doing .state { color: var(--waiting); }
</style>
