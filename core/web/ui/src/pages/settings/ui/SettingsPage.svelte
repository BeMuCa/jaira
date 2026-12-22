<script lang="ts">
  import { untrack } from 'svelte';
  import {
    chatModelNote, choiceLabel, fetchSettings, boardTicks, parseDays, patchSettings, selection, settle, unsent, withCurrent, withTicks,
    type Settings, type SettingsPatch, type Ticks,
  } from '@/features/edit-settings';
  import { LaneEditor } from '@/widgets/lane-editor';
  import type { Mode } from '@/shared/lib/theme';
  import { createShown } from '@/shared/lib/shown';

  // The terminal's settings screen (S), in the browser: logbook days, agents per
  // ticket, chat model, notes language and the default board, written through
  // core/settings as the terminal writes them, plus the theme (this browser's
  // own) and the lane editor. A row saves when it changes and shows the server's
  // refusal under itself. Notifications are the bell in the header.
  let { repo, board = '', mode, onmode, onwrite }: {
    repo: string;
    board?: string;
    mode: Mode;
    onmode: (m: Mode) => void;
    onwrite: () => void; // a write that changes what the board shows: the page re-reads it
  } = $props();

  // s holds only what the server said; what is typed or ticked and not saved
  // is in days (null: none) and ticks. A value put back to the server's is
  // neither (settle).
  let s = $state<Settings | null>(null);
  let loadError = $state('');
  let errors = $state<Record<string, string>>({});
  let saved = $state('');
  let days = $state<string | null>(null);
  let ticks = $state<Ticks>({});
  // What a select was set to while its save is out. Without it Svelte sees no
  // change after a refusal and leaves the refused value on screen.
  let picks = $state<Record<string, string>>({});
  const shownDays = $derived(days ?? String(s?.logbook_days ?? ''));
  const db = $derived(s && withTicks(s.default_board, ticks));
  const saving = $state<Record<string, number>>({}); // writes out, by row
  const putBack = () => s && ({ days, ticks } = settle(days, ticks, s, saving));

  const shown = createShown(fetchSettings, (x) => {
    s = x.data;
    loadError = x.error;
    if (!x.error) putBack();
  });
  $effect(() => {
    const r = repo;
    untrack(() => {
      days = null;
      ticks = {};
      picks = {};
      errors = {};
      saved = '';
      void shown.load(r);
    });
  });

  // Of the saves of a row that were answered, the newest speaks for it: an older
  // one answered late says nothing. Each repository counts its own rows, under a
  // key read when the save is sent; a switch leaves the counters running, so an
  // answer from before stays older.
  const sent: Record<string, number> = {};
  const told: Record<string, number> = {};
  const next = (k: string) => (sent[k] = (sent[k] ?? 0) + 1);
  function tell(k: string, row: string, n: number, error: string) {
    if (n <= (told[k] ?? 0)) return false;
    told[k] = n;
    errors[row] = error;
    return true;
  }

  // One row's write. A refusal stays under the row; what was typed or ticked
  // stays too.
  async function write(row: string, p: SettingsPatch) {
    const k = `${repo}/${row}`;
    const n = next(k);
    errors[row] = '';
    saved = '';
    const typed = days;
    const ticked = db ? boardTicks(db) : {}; // what a board save sends
    saving[row] = (saving[row] ?? 0) + 1;
    try {
      const answer = await shown.write(() => patchSettings(repo, p)).finally(() => saving[row]--);
      onwrite(); // also for a repo left behind: the logbook window is the person's
      if (!answer) {
        told[k] = Math.max(told[k] ?? 0, n); // another repo is shown: said nowhere, but answered
        return;
      }
      if (tell(k, row, n, '')) saved = 'Saved';
      if (row === 'days' && days === typed) days = null;
      if (row === 'board') ticks = unsent(ticks, ticked);
    } catch (e) {
      tell(k, row, n, (e as Error).message);
    }
  }

  function saveDays(e: SubmitEvent) {
    e.preventDefault();
    const r = parseDays(shownDays);
    if ('error' in r) {
      const k = `${repo}/days`;
      tell(k, 'days', next(k), r.error); // an attempt too
      return;
    }
    void write('days', { logbook_days: r.days });
  }

  async function pick(row: 'dispatch' | 'chat_model' | 'language', e: Event) {
    const v = (e.currentTarget as HTMLSelectElement).value;
    picks[row] = v;
    await write(row, { [row]: v } as SettingsPatch);
    if (picks[row] === v) delete picks[row];
  }
  function toggle(key: string, on: boolean) {
    ticks[key] = on;
    putBack();
  }
  // A valid value ends the message under the days, a refusal included: that was
  // about another value. Only Save puts one there.
  function typeDays(v: string) {
    days = v;
    putBack();
    if (!('error' in parseDays(v))) errors.days = '';
  }
</script>

<div class="page">
  <h2>Settings</h2>
  {#if loadError}<p class="error" role="alert">{loadError}</p>{/if}
  <p class="saved" role="status">{saved}</p>

  <section>
    <h3>This browser</h3>
    <div class="row">
      <label for="set-theme">Theme</label>
      <select id="set-theme" value={mode} onchange={(e) => onmode(e.currentTarget.value as Mode)}>
        <option value="system">system</option>
        <option value="light">light</option>
        <option value="dark">dark</option>
      </select>
      <p class="hint">Follows the system, or stays light or dark. Remembered by this browser only.</p>
    </div>
  </section>

  {#if !s && !loadError}
    <p class="muted">Loading…</p>
  {:else if s}
    <section>
      <h3>Board and agents</h3>
      <form class="row" onsubmit={saveDays}>
        <label for="set-days">Logbook on the board</label>
        <div class="control">
          <input id="set-days" inputmode="numeric" value={shownDays} oninput={(e) => typeDays(e.currentTarget.value)} aria-invalid={!!errors.days} aria-describedby={errors.days ? 'err-days' : undefined} autocomplete="off" />
          <button type="submit" disabled={shownDays.trim() === String(s.logbook_days)}>Save</button>
        </div>
        <p class="hint">Days of the logbook the last lane shows below its tickets, and 'jaira logbook' lists. 0 hides them.</p>
        {#if errors.days}<p id="err-days" class="error" role="alert">{errors.days}</p>{/if}
      </form>

      <div class="row">
        <label for="set-dispatch">Agents per ticket</label>
        <select id="set-dispatch" value={picks.dispatch ?? s.dispatch} onchange={(e) => pick('dispatch', e)}>
          {#each s.dispatch_choices as c}<option value={c}>{c}</option>{/each}
        </select>
        <p class="hint">lanes: one new agent per lane (jaira-dispatcher). worker: one agent carries the ticket, only a fresh-context lane such as review gets a new one (jaira-worker).</p>
        {#if errors.dispatch}<p class="error" role="alert">{errors.dispatch}</p>{/if}
      </div>

      <div class="row">
        <label for="set-model">Chat model</label>
        <select id="set-model" value={picks.chat_model ?? s.chat_model} onchange={(e) => pick('chat_model', e)}>
          {#each withCurrent(s.chat_model_choices, s.chat_model) as c}<option value={c}>{choiceLabel(c)}</option>{/each}
        </select>
        <p class="hint">The model the cockpit's explain and discuss chats start on, for everybody on this board (.jaira/chat-model). {chatModelNote(s)}</p>
        {#if errors.chat_model}<p class="error" role="alert">{errors.chat_model}</p>{/if}
      </div>

      <div class="row">
        <label for="set-lang">Notes language</label>
        <select id="set-lang" value={picks.language ?? s.language} onchange={(e) => pick('language', e)}>
          {#each withCurrent(s.language_choices, s.language) as c}<option value={c}>{choiceLabel(c)}</option>{/each}
        </select>
        <p class="hint">The language the cockpit shows a review's notes in, rewritten short by a cheap model, for you only. none shows them as the ticket has them.</p>
        {#if errors.language}<p class="error" role="alert">{errors.language}</p>{/if}
      </div>
    </section>

    <section>
      <h3>Default board</h3>
      <p class="hint">Which lanes and options a new project starts with. With no lane ticked a new board gets the built-ins.</p>
      <div class="boxes">
        <fieldset>
          <legend>Lanes</legend>
          {#each db!.lanes as l (l.id)}
            <label class="box"><input type="checkbox" checked={l.on} onchange={(e) => toggle(`lanes:${l.id}`, e.currentTarget.checked)} /> {l.name || l.id} <code>{l.id}</code></label>
          {/each}
        </fieldset>
        <fieldset>
          <legend>Options ticked on a new ticket</legend>
          {#each db!.options as o (o.name)}
            <label class="box"><input type="checkbox" checked={o.on} onchange={(e) => toggle(`options:${o.name}`, e.currentTarget.checked)} /> {o.name}</label>
          {:else}
            <p class="muted">No lane asks for an option.</p>
          {/each}
        </fieldset>
      </div>
      {#each s.default_board.warnings as w}<p class="warn">{w}</p>{/each}
      <p><button disabled={!!saving.board} onclick={() => db && write('board', { default_board: selection(db) })}>Save default board</button></p>
      {#if errors.board}<p class="error" role="alert">{errors.board}</p>{/if}
    </section>
  {/if}

  <section>
    <h3>Lanes</h3>
    <LaneEditor {repo} {board} {onwrite} />
  </section>
</div>

<style>
  .page { max-width: 52rem; padding: 1rem 1.25rem 2rem; }
  h2 { font-size: 1.15rem; margin: 0 0 0.25rem; }
  section { margin-top: 1.4rem; }
  h3 { font-size: 0.8rem; color: var(--muted); font-weight: 600; margin: 0 0 0.5rem; text-transform: uppercase; letter-spacing: 0.04em; }
  .row { display: grid; gap: 0.25rem; padding: 0.7rem 0; border-top: 1px solid var(--line); }
  .row > label { font-weight: 600; }
  .control { display: flex; gap: 0.4rem; }
  .hint { margin: 0; font-size: 0.82rem; color: var(--muted); }
  .saved { margin: 0; min-height: 1.2em; font-size: 0.85rem; color: var(--accent); }
  .muted { color: var(--muted); margin: 0; }
  .error { margin: 0; color: var(--error); overflow-wrap: anywhere; }
  .warn { margin: 0.2rem 0; color: var(--waiting); font-size: 0.85rem; }
  select, input:not([type='checkbox']) { font: inherit; color: var(--text); background: var(--card); border: 1px solid var(--line); border-radius: var(--radius-sm); padding: 0.35rem 0.5rem; justify-self: start; }
  input[aria-invalid='true'] { border-color: var(--error); }
  input:not([type='checkbox']) { width: 7rem; }
  .boxes { display: grid; grid-template-columns: repeat(auto-fit, minmax(16rem, 1fr)); gap: 1rem; }
  fieldset { border: 1px solid var(--line); border-radius: var(--radius-sm); padding: 0.4rem 0.7rem 0.6rem; margin: 0; }
  legend { font-size: 0.8rem; color: var(--muted); padding: 0 0.3rem; }
  .box { display: flex; align-items: center; gap: 0.45rem; padding: 0.15rem 0; }
  code { font-family: var(--mono); font-size: 0.85em; color: var(--muted); }
  button { font: inherit; color: inherit; background: var(--card); border: 1px solid var(--line); border-radius: var(--radius-sm); padding: 0.3rem 0.8rem; cursor: pointer; }
  button:hover:not(:disabled) { background: var(--hover); }
  button:disabled { opacity: 0.5; cursor: default; }
</style>
