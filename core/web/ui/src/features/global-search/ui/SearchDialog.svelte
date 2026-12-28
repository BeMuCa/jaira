<script lang="ts">
  import { closeBeside } from '@/shared/lib/beside';
  import { tick, untrack } from 'svelte';
  import { request } from '@/shared/api';
  import { byRepo, dialogKey, matching, newest, selected, stepped, type Answer, type Command, type Hit } from '../model/search';

  // Ctrl/Cmd-K: the board filter over every repository, and what the page can do.
  let { commands, recent, onopen, onrun, onclose }: {
    commands: Command[];
    recent: Hit[];
    onopen: (hit: Hit) => void;
    onrun: (command: Command) => void;
    onclose: () => void;
  } = $props();

  const keyOf = (h: Hit) => `t:${h.repo}/${h.id}`;
  // Which rows and their order are read once, from the first list that has any
  // (the board may still be loading), so a live update does not shift them under
  // the cursor. What a row says follows the board; a ticket that left it drops out.
  let touched = $state.raw<string[]>([]);
  const onBoard = $derived(new Map(recent.map((h) => [keyOf(h), h])));
  // A hit of the loaded board says what the board says now.
  const live = (h: Hit): Hit => {
    const now = h.place === 'board' ? onBoard.get(keyOf(h)) : undefined;
    return now ? { ...h, title: now.title, lane: now.lane, badge: now.badge, board: now.board } : h;
  };

  let text = $state('');
  let answer = $state<Answer | null>(null);
  let failed = $state('');
  let chosen = $state<string | null>(null);
  let list: HTMLElement;
  let input: HTMLInputElement;
  let timer: ReturnType<typeof setTimeout>;

  const latest = newest<{ a: Answer; error: string }>(({ a, error }) => {
    answer = a;
    failed = error;
  });

  type Row = { key: string; hit?: Hit; command?: Command };
  const hitRow = (h: Hit): Row => ({ key: keyOf(h), hit: h });
  const q = $derived(text.trim());
  const groups = $derived.by(() => {
    const found = q
      ? byRepo((answer?.results ?? []).map(live)).map((g) => ({ id: g.hits[0].repo, name: g.name, rows: g.hits.map(hitRow) }))
      : [{ id: 'recent', name: 'Recently touched', rows: touched.flatMap((k) => onBoard.get(k) ?? []).map(hitRow) }];
    const cmds = matching(commands, q).map((c): Row => ({ key: `c:${c.text}`, command: c }));
    return [...found, { id: 'commands', name: 'Commands', rows: cmds }].filter((g) => g.rows.length);
  });
  const rows = $derived(groups.flatMap((g) => g.rows));
  const sel = $derived(selected(rows.map((r) => r.key), chosen, !!q && !answer));
  const run = (r: Row) => (r.hit ? onopen(r.hit) : onrun(r.command!));

  // Rows that arrive late do not take the choice from the row that has it.
  let late = false;
  $effect.pre(() => {
    if (untrack(() => touched.length)) return;
    if (!recent.length) {
      late = true;
      return;
    }
    if (late) untrack(() => (chosen ??= sel));
    touched = recent.slice(0, 4).map(keyOf);
  });

  // The focused row is the chosen one. If it leaves, the focus would drop to
  // the page: hand it to the input while the row is still there.
  $effect.pre(() => {
    if (chosen !== null && sel === null && list?.contains(document.activeElement)) input.focus();
  });

  function typed() {
    clearTimeout(timer);
    latest.drop();
    answer = null;
    failed = '';
    chosen = null;
    const asked = text.trim();
    if (!asked) return;
    timer = setTimeout(() => {
      void latest(async () => {
        try {
          return { a: await request<Answer>(`/api/search?q=${encodeURIComponent(asked)}`), error: '' };
        } catch (e) {
          return { a: { results: [], more: false, errors: [] }, error: (e as Error).message };
        }
      });
    }, 200);
  }

  async function key(e: KeyboardEvent) {
    const onHit = e.target instanceof HTMLElement && e.target.getAttribute('role') === 'option';
    const act = dialogKey(e, onHit);
    if (!act) return;
    e.preventDefault();
    if (act === 'open') {
      const row = rows.find((r) => r.key === sel);
      if (row) run(row);
    }
    if (act !== 'up' && act !== 'down') return;
    chosen = stepped(rows.map((r) => r.key), sel, act === 'down' ? 1 : -1);
    await tick(); // the selection moves first
    const row = list.querySelector<HTMLElement>('[aria-selected="true"]');
    row?.scrollIntoView({ block: 'nearest' });
    // A focused row and the selected one are never two.
    if (onHit) row?.focus();
  }

  const open = (dlg: HTMLDialogElement) => {
    dlg.showModal();
    input.focus();
  };
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog class="modal" use:closeBeside use:open onclose={onclose} onkeydown={key} aria-label="Search all repositories">
  <input bind:this={input} bind:value={text} oninput={typed} placeholder="Search tickets in every repository, or type a command" aria-label="Search all repositories" />
  <div class="results" bind:this={list} role="listbox" aria-label="Results">
    {#each groups as g (g.id)}
      <h3>{g.name}</h3>
      {#each g.rows as r (r.key)}
        <button role="option" aria-selected={sel === r.key} onfocus={() => (chosen = r.key)} onclick={() => run(r)}>
          {#if r.hit}
            {@const h = r.hit}
            <span class="handle">{h.handle}</span>
            <span class="title">{h.title}</span>
            {#if h.badge}<span class="badge {h.badge.tone}" title={h.badge.title}>{h.badge.text}</span>{/if}
            <span class="where">{h.lane}{h.place === 'board' ? '' : ` · ${h.place}`}{h.board ? ` · ${h.board}` : ''}</span>
          {:else}
            <span class="title">{r.command!.text}</span>
            {#if r.command!.key}<span class="kbd">{r.command!.key}</span>{/if}
          {/if}
        </button>
      {/each}
    {/each}
    {#if failed}<p class="err" role="alert">The search failed: {failed}</p>{/if}
    {#each answer?.errors ?? [] as e}<p class="err">{e.repo}: {e.error}</p>{/each}
    {#if answer?.more}<p class="note">Only the newest 50 of a repository are shown.</p>{/if}
    {#if answer && !answer.results.length && !failed}<p class="note">{rows.length ? 'No ticket matches.' : 'No ticket or command matches.'}</p>{/if}
  </div>
</dialog>

<style>
  dialog.modal { width: min(640px, calc(100vw - 32px)); max-height: 80vh; margin-top: 12vh; padding: 0; overflow: hidden; }
  input { width: 100%; height: 52px; padding: 0 20px; border: 0; border-bottom: 1px solid var(--line); background: none; font-size: 17px; }
  input:focus-visible { outline: 2px solid transparent; outline-offset: -2px; border-bottom-color: var(--info); }
  .results { padding: 8px; max-height: min(420px, 56vh); overflow-y: auto; }
  h3 { margin: 0; padding: 8px 8px 4px; font-size: 12px; font-weight: 600; color: var(--text2); overflow-wrap: anywhere; }
  button { display: flex; align-items: center; gap: 10px; width: 100%; min-height: 32px; padding: 6px 8px; border: 0; border-radius: var(--r-in); background: none; text-align: left; }
  button:hover, button[aria-selected='true'] { background: var(--hover); }
  .handle { flex: none; font-family: var(--mono); font-size: 12px; color: var(--text2); }
  .title { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .where { max-width: 40%; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .where, .note, .err { color: var(--text2); font-size: 12px; }
  .note, .err { margin: 0; padding: 6px 8px; }
  .err { color: var(--err-t); overflow-wrap: anywhere; }
  @media (max-width: 759px) { button { min-height: 44px; } }
  @media (forced-colors: active) { button[aria-selected='true'] { forced-color-adjust: none; background: Highlight; color: HighlightText; } button[aria-selected='true'] * { color: inherit; } }
</style>
