<script lang="ts">
  import type { Item } from '@/entities/ticket';
  import { send } from '../api/write';
  import { itemSlot, keyOf, rowDraft, type Draft, type Section } from '../model/drafts';
  import { drafts as store } from '../model/store.svelte';
  import { rowKeys, type Row } from '../model/keys';
  import { nextState } from '../model/panel';
  import Icon from '@/shared/ui/Icon.svelte';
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

  const texts = $derived(items.map((i) => i.text));
  let last: Row[] = [];
  const rows = $derived.by(() => {
    last = rowKeys(last, texts);
    return items.map((item, i) => ({ item, key: last[i].key }));
  });

  const settled = $derived(items.filter((i) => i.state === 'done').length);

  const draftFor = (it: Item, part: 'text' | 'proof' | 'state') => rowDraft(drafts, items, section, part, it.n);

  // The state on screen: a press not yet saved counts.
  const stateOf = (it: Item) => draftFor(it, 'state')?.text ?? it.state;

  // Through the same state draft as the box, so conflict and not-saved show.
  function supersede(it: Item) {
    const slot = itemSlot(section, it.n, it.text, 'state', texts);
    const key = draftFor(it, 'state')?.key ?? keyOf(slot);
    store.type(repo, id, slot, stateOf(it) === 'superseded' ? 'todo' : 'superseded', it.state, key);
    void store.save(repo, id, key);
  }
</script>

{#if items.length > 0 || add}
  <section>
    <h3>{title} <small>{#if items.length}{settled}/{items.length}{/if}</small></h3>
    <ul>
      {#each rows as { item, key } (key)}
        <li class={stateOf(item)}>
          <span class="state">
            <SavedText {repo} {id} label="{title} item {item.n} state" target={itemSlot(section, item.n, item.text, 'state', texts)}
              value={item.state} readonly={!edit} draft={draftFor(item, 'state')}>
              {#snippet control(state: string, pick: (text: string) => void)}
                <button class="step" role="checkbox" aria-checked={state === 'done' ? 'true' : state === 'doing' ? 'mixed' : 'false'}
                  aria-label="{title} item {item.n} state" title="{state}: press for {nextState(state)}" disabled={!edit}
                  onclick={() => pick(nextState(state))}>
                  <span class="box {state}">{#if state === 'done'}<Icon name="check" size={12} />{/if}</span>
                </button>
              {/snippet}
            </SavedText>
          </span>
          <div class="texts">
            <SavedText {repo} {id} label="{title} item {item.n} text" target={itemSlot(section, item.n, item.text, 'text', texts)}
              value={item.text} multiline oneLine emptyReverts readonly={!edit} draft={draftFor(item, 'text')} />
            {#if edit || item.proof || draftFor(item, 'proof')}
              <span class="proof">
                <SavedText {repo} {id} label="{title} item {item.n} proof" target={itemSlot(section, item.n, item.text, 'proof', texts)}
                  value={item.proof} placeholder="proof" emptyReverts readonly={!edit} draft={draftFor(item, 'proof')} />
              </span>
            {/if}
          </div>
          {#if edit}
            <button class="over" aria-pressed={stateOf(item) === 'superseded'} aria-label="Superseded: {title} item {item.n}"
              title="Superseded: no longer asked for" onclick={() => supersede(item)}><Icon name="close" size={12} /></button>
          {:else if item.state === 'superseded'}<span class="over">superseded</span>{/if}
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
  h3 { display: flex; align-items: baseline; gap: 0.35rem; margin: 0 0 0.35rem; }
  h3 small { font-weight: normal; color: var(--text2); font-variant-numeric: tabular-nums; }
  ul { list-style: none; margin: 0 0 0.35rem; padding: 0; display: grid; gap: 0.25rem; }
  li { display: grid; grid-template-columns: auto minmax(0, 1fr) auto; gap: 0 0.5rem; align-items: start; }
  .state { display: flex; }
  .texts { display: grid; min-width: 0; }
  .proof { display: flex; font: 12px/18px var(--mono); color: var(--ok-t); }
  .step { display: grid; place-items: center; width: 24px; height: 24px; padding: 0; border: 0; border-radius: var(--r-in); background: none; }
  .step:hover:enabled { background: var(--hover); }
  .step:disabled { cursor: default; }
  .box { display: grid; place-items: center; width: 18px; height: 18px; border-radius: 5px; box-shadow: inset 0 0 0 1.5px var(--line2); }
  .box.done { background: var(--ok); color: light-dark(#fff, #111); box-shadow: none; }
  .box.doing { box-shadow: inset 0 0 0 5px var(--info); }
  .box.superseded { background: var(--line2); box-shadow: none; }
  li.done .texts, li.superseded .texts { color: var(--text2); }
  li.superseded .texts :global(textarea) { text-decoration: line-through; }
  button.over { display: grid; place-items: center; width: 24px; height: 24px; padding: 0; border: 0; border-radius: var(--r-in); background: none; color: var(--icon2); }
  button.over:hover { background: var(--hover); }
  button.over[aria-pressed='true'] { background: var(--neutral); color: var(--text); }
  span.over { font-size: 12px; color: var(--text2); }
  @media (max-width: 759px) {
    .step, button.over { width: 44px; height: 44px; }
  }
  /* Forced colours drop fills: the box keeps an edge and says its state. */
  @media (forced-colors: active) {
    .box { outline: 1px solid CanvasText; }
    .box.doing, .box.superseded { forced-color-adjust: none; background: GrayText; }
  }
</style>
