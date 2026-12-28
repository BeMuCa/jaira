<script lang="ts" module>
  export interface PickRow {
    id: string;
    label: string;
    on: boolean;
    // CSS colour of the chip.
    colour?: string;
    // Ticked and not to be unticked here; why, as its title.
    fixed?: string;
  }
</script>

<script lang="ts">
  // What is chosen as chips, and a list with a filter box to change it. With
  // create, a filter that matches no row can be added as a new one.
  let { label, rows, readonly = false, create = false, busy = false, onpick }: {
    label: string;
    rows: PickRow[];
    readonly?: boolean;
    create?: boolean;
    busy?: boolean;
    // Answers whether the pick was taken.
    onpick: (id: string, on: boolean) => Promise<boolean>;
  } = $props();

  let open = $state(false);
  let filter = $state('');
  const q = $derived(filter.trim().toLowerCase());
  // The order stays as it was when the list opened: a row that moves (a tick
  // changes what is most used) takes the focus with it, off the list.
  let order = $state<string[]>([]);
  const place = (id: string) => (order.indexOf(id) + 1 || order.length + 1);
  const shown = $derived(rows.filter((r) => r.label.toLowerCase().includes(q)).sort((a, b) => place(a.id) - place(b.id)));
  function toggle() {
    order = rows.map((r) => r.id);
    open = !open;
  }
  const fresh = $derived(create && q !== '' && !rows.some((r) => r.label.toLowerCase() === q));

  let box = $state<HTMLInputElement>();
  // While a pick runs the controls are only marked busy, not disabled: a
  // disabled one drops the focus to the page, and Escape then closes the panel.
  const hold = (e: Event) => busy && e.preventDefault();

  // A refused name stays in the box.
  async function add() {
    if (!fresh || busy) return;
    // The create button goes once the name is a row.
    box?.focus();
    const name = filter.trim();
    if ((await onpick(name, true)) && filter.trim() === name) filter = '';
  }
  // Svelte does not set `checked` again when the row did not change, so a
  // refused pick is put back by hand.
  async function tick(box: HTMLInputElement, id: string) {
    const on = box.checked;
    // A box that left the page has no rows to read any more.
    if (!(await onpick(id, on)) && box.isConnected) box.checked = rows.find((r) => r.id === id)?.on ?? !on;
  }
  function key(e: KeyboardEvent) {
    if (e.key === 'Escape' && open) {
      e.preventDefault();
      e.stopPropagation();
      open = false;
    }
  }
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="picker" onkeydown={key}>
  <span class="chips">
    {#each rows.filter((r) => r.on) as r (r.id)}
      <span class="picked-value" style:border-color={r.colour} title={r.fixed}>
        {#if r.colour}<span class="dot" style:background={r.colour}></span>{/if}{r.label}
      </span>
    {:else}<span class="muted">none</span>{/each}
    {#if !readonly}
      <button onclick={toggle} aria-expanded={open} aria-label="Change {label}">{open ? 'done' : 'change'}</button>
    {/if}
  </span>
  {#if open && !readonly}
    <div class="list">
      <input aria-label="Filter {label}" placeholder={create ? 'filter or new name' : 'filter'} bind:value={filter} bind:this={box}
        onkeydown={(e) => e.key === 'Enter' && add()} />
      <ul>
        {#each shown as r (r.id)}
          <li>
            <label title={r.fixed}>
              <input type="checkbox" checked={r.on} disabled={!!r.fixed} aria-disabled={busy} onclick={hold} onchange={(e) => tick(e.currentTarget, r.id)} />
              {#if r.colour}<span class="dot" style:background={r.colour}></span>{/if}{r.label}
            </label>
          </li>
        {:else}
          {#if !fresh}<li class="muted">nothing to pick</li>{/if}
        {/each}
        {#if fresh}<li><button onclick={add} aria-disabled={busy}>create '{filter.trim()}'</button></li>{/if}
      </ul>
    </div>
  {/if}
</div>

<style>
  .picker { flex: 1; min-width: 0; }
  .chips { display: flex; flex-wrap: wrap; gap: 0.35rem; align-items: center; }
  .picked-value { display: inline-flex; gap: 0.3rem; align-items: center; padding: 0 0.5rem; border: 1px solid var(--line); border-radius: 999px; font-size: 0.85rem; overflow-wrap: anywhere; }
  .dot { width: 0.55rem; height: 0.55rem; border-radius: 50%; display: inline-block; flex: none; }
  .muted { color: var(--text2); font-size: 0.85rem; }
  button { border: 1px solid var(--line); border-radius: 4px; background: none; padding: 0 0.45rem; font-size: 0.8rem; }
  button:hover { background: var(--hover); }
  .list { margin-top: 0.35rem; border: 1px solid var(--line); border-radius: var(--r-in); padding: 0.35rem; }
  .list > input { width: 100%; font: inherit; color: inherit; background: var(--body); border: 1px solid var(--line); border-radius: 4px; padding: 0.15rem 0.35rem; }
  ul { list-style: none; margin: 0.25rem 0 0; padding: 0; max-height: 12rem; overflow: auto; }
  label { display: flex; gap: 0.4rem; align-items: center; padding: 0.1rem 0; cursor: pointer; }
</style>
