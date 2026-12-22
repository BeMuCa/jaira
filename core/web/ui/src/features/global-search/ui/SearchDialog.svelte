<script lang="ts">
  import { tick } from 'svelte';
  import { request } from '@/shared/api';
  import { byRepo, dialogKey, newest, type Answer, type Hit } from '../model/search';

  // Ctrl/Cmd-K: the board filter over every repository.
  let { onopen, onclose }: { onopen: (hit: Hit) => void; onclose: () => void } = $props();

  let text = $state('');
  let answer = $state<Answer | null>(null);
  let failed = $state('');
  let at = $state(0);
  let list: HTMLElement;
  let timer: ReturnType<typeof setTimeout>;

  const empty: Answer = { results: [], more: false, errors: [] };
  const latest = newest<{ a: Answer; error: string }>(({ a, error }) => {
    answer = a;
    failed = error;
    at = 0;
  });
  const groups = $derived(byRepo(answer?.results ?? []));
  const hits = $derived(groups.flatMap((g) => g.hits));

  function typed() {
    clearTimeout(timer);
    latest.drop();
    answer = null;
    failed = '';
    timer = setTimeout(() => {
      const q = text.trim();
      void latest(async () => {
        try {
          return { a: q ? await request<Answer>(`/api/search?q=${encodeURIComponent(q)}`) : empty, error: '' };
        } catch (e) {
          return { a: empty, error: (e as Error).message };
        }
      });
    }, 200);
  }

  async function key(e: KeyboardEvent) {
    const onHit = e.target instanceof HTMLElement && e.target.getAttribute('role') === 'option';
    const act = dialogKey(e, onHit);
    if (!act) return;
    e.preventDefault();
    if (act === 'down') at = Math.max(0, Math.min(hits.length - 1, at + 1));
    else if (act === 'up') at = Math.max(0, at - 1);
    else if (act === 'open' && hits[at]) onopen(hits[at]);
    if (act !== 'up' && act !== 'down') return;
    await tick(); // the selection moves first
    const hit = list.querySelector<HTMLElement>('[aria-selected="true"]');
    hit?.scrollIntoView({ block: 'nearest' });
    // A focused hit and the selected one are never two.
    if (onHit) hit?.focus();
  }

  const open = (dlg: HTMLDialogElement) => {
    dlg.showModal();
    dlg.querySelector('input')?.focus();
  };
</script>

<!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
<dialog use:open onclose={onclose} onkeydown={key} aria-label="Search all repositories">
  <input bind:value={text} oninput={typed} placeholder="Search all repositories" aria-label="Search all repositories" />
  <div class="results" bind:this={list} role="listbox" aria-label="Results">
    {#each groups as g (g.hits[0].repo)}
      <h3>{g.name}</h3>
      {#each g.hits as h (h.id)}
        <button role="option" aria-selected={hits[at] === h} onfocus={() => (at = hits.indexOf(h))} onclick={() => onopen(h)}>
          <span class="handle">{h.handle}</span>
          <span class="title">{h.title}</span>
          <span class="where">{h.lane}{h.place === 'board' ? '' : ` · ${h.place}`}{h.board ? ` · ${h.board}` : ''}</span>
        </button>
      {/each}
    {/each}
    {#if failed}<p class="err">The search failed: {failed}</p>{/if}
    {#each answer?.errors ?? [] as e}<p class="err">{e.repo}: {e.error}</p>{/each}
    {#if answer?.more}<p class="note">Only the newest 50 of a repository are shown.</p>{/if}
    {#if answer && text.trim() && hits.length === 0 && !failed}<p class="note">No ticket matches.</p>{/if}
  </div>
</dialog>

<style>
  dialog { width: min(40rem, 94vw); max-height: 80vh; margin-top: 8vh; padding: 0.75rem; border: 1px solid var(--line); border-radius: 10px; background: var(--panel); color: var(--text); box-shadow: var(--shadow); }
  dialog::backdrop { background: #0006; }
  input { width: 100%; padding: 0.5rem 0.65rem; border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--bg); }
  .results { max-height: 60vh; overflow-y: auto; }
  h3 { margin: 0.75rem 0 0.25rem; font-size: 0.75rem; color: var(--muted); text-transform: uppercase; letter-spacing: 0.05em; }
  button { display: flex; gap: 0.6rem; width: 100%; padding: 0.35rem 0.5rem; border: 0; border-radius: var(--radius-sm); background: none; text-align: left; }
  button:hover, button[aria-selected='true'] { background: var(--hover); outline: 1px solid var(--line); }
  .handle { font-family: var(--mono); font-size: 0.75rem; color: var(--muted); }
  .title { flex: 1; min-width: 0; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
  .where, .note, .err { color: var(--muted); font-size: 0.8rem; }
  .err { color: var(--error); overflow-wrap: anywhere; }
</style>
