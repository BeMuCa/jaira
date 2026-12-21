<script lang="ts">
  import { untrack } from 'svelte';
  import {
    afterWrite, chatModelNote, choiceLabel, fetchSettings, parseDays, patchSettings, selection, withCurrent,
    type Settings, type SettingsPatch,
  } from '@/features/edit-settings';
  import { LaneEditor } from '@/widgets/lane-editor';
  import type { Mode } from '@/shared/lib/theme';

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

  let s = $state<Settings | null>(null);
  let loadError = $state('');
  let errors = $state<Record<string, string>>({});
  let saved = $state('');
  let days = $state('');
  let reading = 0;

  async function load() {
    const mine = ++reading;
    try {
      const d = await fetchSettings(repo);
      if (mine !== reading) return;
      s = d;
      days = String(d.logbook_days);
      loadError = '';
    } catch (e) {
      if (mine === reading) loadError = (e as Error).message;
    }
  }
  $effect(() => {
    void repo;
    untrack(load);
  });

  // One row's write. A refusal stays under the row and the row shows what the
  // file holds, not what was typed.
  async function write(row: string, p: SettingsPatch) {
    errors[row] = '';
    saved = '';
    try {
      const d = await patchSettings(repo, p);
      reading++;
      s = afterWrite(s, d, p);
      days = String(d.logbook_days);
      saved = 'Saved';
      onwrite();
    } catch (e) {
      errors[row] = (e as Error).message;
      if (s) days = String(s.logbook_days);
    }
  }

  function saveDays(e: SubmitEvent) {
    e.preventDefault();
    const r = parseDays(days);
    if ('error' in r) {
      errors.days = r.error;
      return;
    }
    void write('days', { logbook_days: r.days });
  }

  const pickValue = (e: Event) => (e.currentTarget as HTMLSelectElement).value;
  const toggle = (kind: 'lanes' | 'options', i: number, on: boolean) => {
    if (!s) return;
    s.default_board[kind][i].on = on;
  };
</script>

<div class="page">
  <h2>Settings</h2>
  {#if loadError}<p class="error" role="alert">{loadError}</p>{/if}
  <p class="saved" role="status">{saved}</p>

  <section>
    <h3>This browser</h3>
    <div class="row">
      <label for="set-theme">Theme</label>
      <select id="set-theme" value={mode} onchange={(e) => onmode(pickValue(e) as Mode)}>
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
          <input id="set-days" inputmode="numeric" bind:value={days} aria-invalid={!!errors.days} aria-describedby={errors.days ? 'err-days' : undefined} autocomplete="off" />
          <button type="submit" disabled={days.trim() === String(s.logbook_days)}>Save</button>
        </div>
        <p class="hint">Days of the logbook the last lane shows below its tickets, and 'jaira logbook' lists. 0 hides them.</p>
        {#if errors.days}<p id="err-days" class="error" role="alert">{errors.days}</p>{/if}
      </form>

      <div class="row">
        <label for="set-dispatch">Agents per ticket</label>
        <select id="set-dispatch" value={s.dispatch} onchange={(e) => write('dispatch', { dispatch: pickValue(e) })}>
          {#each s.dispatch_choices as c}<option value={c}>{c}</option>{/each}
        </select>
        <p class="hint">lanes: one new agent per lane (jaira-dispatcher). worker: one agent carries the ticket, only a fresh-context lane such as review gets a new one (jaira-worker).</p>
        {#if errors.dispatch}<p class="error" role="alert">{errors.dispatch}</p>{/if}
      </div>

      <div class="row">
        <label for="set-model">Chat model</label>
        <select id="set-model" value={s.chat_model} onchange={(e) => write('model', { chat_model: pickValue(e) })}>
          {#each withCurrent(s.chat_model_choices, s.chat_model) as c}<option value={c}>{choiceLabel(c)}</option>{/each}
        </select>
        <p class="hint">The model the cockpit's explain and discuss chats start on, for everybody on this board (.jaira/chat-model). {chatModelNote(s)}</p>
        {#if errors.model}<p class="error" role="alert">{errors.model}</p>{/if}
      </div>

      <div class="row">
        <label for="set-lang">Notes language</label>
        <select id="set-lang" value={s.language} onchange={(e) => write('language', { language: pickValue(e) })}>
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
          {#each s.default_board.lanes as l, i (l.id)}
            <label class="box"><input type="checkbox" checked={l.on} onchange={(e) => toggle('lanes', i, e.currentTarget.checked)} /> {l.name || l.id} <code>{l.id}</code></label>
          {/each}
        </fieldset>
        <fieldset>
          <legend>Options ticked on a new ticket</legend>
          {#each s.default_board.options as o, i (o.name)}
            <label class="box"><input type="checkbox" checked={o.on} onchange={(e) => toggle('options', i, e.currentTarget.checked)} /> {o.name}</label>
          {:else}
            <p class="muted">No lane asks for an option.</p>
          {/each}
        </fieldset>
      </div>
      {#each s.default_board.warnings as w}<p class="warn">{w}</p>{/each}
      <p><button onclick={() => s && write('board', { default_board: selection(s.default_board) })}>Save default board</button></p>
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
