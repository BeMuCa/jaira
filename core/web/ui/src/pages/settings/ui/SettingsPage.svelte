<script lang="ts">
  import { untrack } from 'svelte';
  import {
    chatModelNote, choiceLabel, fetchSettings, boardTicks, parseDays, patchSettings, selection, settle, unsent, withCurrent, withTicks,
    type Settings, type SettingsPatch, type Ticks,
  } from '@/features/edit-settings';
  import { boardView, setCompact, toggleBand, toggleWiden } from '@/entities/board';
  import { notify, notifyState, toggle as toggleNotify } from '@/features/notify';
  import { LaneEditor } from '@/widgets/lane-editor';
  import Choice from '@/shared/ui/Choice.svelte';
  import type { Mode } from '@/shared/lib/theme';
  import { createShown } from '@/shared/lib/shown';

  // The terminal's settings screen (S), in the browser: logbook days, agents per
  // ticket, chat model, notes language and the default board, written through
  // core/settings as the terminal writes them, plus the lane editor and what is
  // this browser's own: theme, cards, ring (c), empty lanes (z) and the bell's
  // notifications. A row saves when it changes and shows the server's refusal
  // under itself.
  let { repo, board = '', mode, onmode, onwrite, rev }: {
    repo: string;
    board?: string;
    mode: Mode;
    onmode: (m: Mode) => void;
    onwrite: () => void; // a write that changes what the board shows: the page re-reads it
    rev: unknown; // changes whenever the live board reloads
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

  // A read that failed is tried again on the next board change, which a
  // reconnect brings too. What is typed lives apart from s and stays.
  $effect(() => {
    void rev;
    untrack(() => loadError && void shown.load(repo));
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

  const bell = $derived(notifyState(notify.wanted, notify.permission));
  const options = (values: string[]) => values.map((value) => ({ value, text: choiceLabel(value) }));
  const THEMES = [{ value: 'system', text: 'System' }, { value: 'light', text: 'Light' }, { value: 'dark', text: 'Dark' }];
  const DENSITIES = [{ value: 'detailed', text: 'Detailed' }, { value: 'compact', text: 'Compact' }];

  async function pick(row: 'dispatch' | 'chat_model' | 'language', v: string) {
    picks[row] = v;
    await write(row, { [row]: v } as SettingsPatch);
    if (picks[row] === v) delete picks[row];
  }
  function tickBox(key: string, on: boolean) {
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

{#snippet choiceRow(id: string, name: string, options: { value: string; text: string }[], value: string, onpick: (v: string) => void, hint: string, error = '')}
  <div class="set">
    <strong id="{id}-label">{name}</strong>
    <Choice {id} labelledby="{id}-label" {options} {value} {onpick} />
    <span class="sub">{hint}</span>
    {#if error}<p class="error wide" role="alert">{error}</p>{/if}
  </div>
{/snippet}

{#snippet toggleRow(id: string, name: string, on: boolean, flip: () => void, hint: string, disabled = false)}
  <div class="set">
    <strong id="{id}-label">{name}</strong>
    <button type="button" class="sw" {id} role="switch" aria-checked={on} aria-labelledby="{id}-label" aria-describedby="{id}-hint" {disabled} onclick={flip}></button>
    <span class="sub" id="{id}-hint">{hint}</span>
  </div>
{/snippet}

<div class="page">
  <div class="narrow">
    {#if loadError}<p class="error" role="alert">{loadError}</p>{/if}

    <section>
      <h2>This browser</h2>
      <div class="sheet">
        {@render choiceRow('set-theme', 'Theme', THEMES, mode, (v) => onmode(v as Mode), 'Follows the system, or stays light or dark. Remembered by this browser only, like the other rows here.')}
        {@render choiceRow('set-cards', 'Cards', DENSITIES, boardView.compact ? 'compact' : 'detailed', (v) => setCompact(v === 'compact'), 'Detailed adds the goal line under each title.')}
        {@render toggleRow('set-ring', 'Ring around worked cards', boardView.band, toggleBand, 'A moving ring marks each card an agent is on or that waits for you. On the board: c.')}
        {@render toggleRow('set-widen', 'Keep empty lanes wide', boardView.widen, toggleWiden, 'Off, an empty lane shrinks to a strip that still takes a drop. On the board: z.')}
        {@render toggleRow('set-notify', 'Notify me', bell.on, () => void toggleNotify(), bell.title, bell.disabled)}
      </div>
    </section>

    {#if !s && !loadError}
      <p class="muted">Loading…</p>
    {:else if s}
      <section>
        <div class="head">
          <h2>Board and agents</h2>
          <p class="saved" role="status">{saved}</p>
        </div>
        <div class="sheet">
          {@render choiceRow('set-dispatch', 'Agents per ticket', options(s.dispatch_choices), picks.dispatch ?? s.dispatch, (v) => pick('dispatch', v),
            'One per lane: a new agent for each (jaira-dispatcher). One worker: one agent carries the ticket, only a fresh-context lane such as review gets a new one (jaira-worker).', errors.dispatch)}
          {@render choiceRow('set-model', 'Chat model', options(withCurrent(s.chat_model_choices, s.chat_model)), picks.chat_model ?? s.chat_model, (v) => pick('chat_model', v),
            `The model the cockpit's explain and discuss chats start on, for everybody on this board (.jaira/chat-model). ${chatModelNote(s)}`, errors.chat_model)}
          {@render choiceRow('set-lang', 'Notes language', options(withCurrent(s.language_choices, s.language)), picks.language ?? s.language, (v) => pick('language', v),
            "The language the cockpit shows a review's notes in, rewritten short by a cheap model, for you only. None shows them as the ticket has them.", errors.language)}

          <form class="set" onsubmit={saveDays}>
            <label for="set-days"><strong>Logbook on the board</strong></label>
            <div class="days">
              <input class="field" id="set-days" inputmode="numeric" value={shownDays} oninput={(e) => typeDays(e.currentTarget.value)} aria-invalid={!!errors.days} aria-describedby={errors.days ? 'err-days' : undefined} autocomplete="off" />
              <span>days</span>
              <button class="btn sm" type="submit" disabled={shownDays.trim() === String(s.logbook_days)}>Save</button>
            </div>
            <span class="sub">Days of the logbook the last lane shows below its tickets, and 'jaira logbook' lists. 0 hides them.</span>
            {#if errors.days}<p id="err-days" class="error wide" role="alert">{errors.days}</p>{/if}
          </form>
        </div>
      </section>

      <section>
        <h2>Default board</h2>
        <div class="sheet">
          <p class="sub">Which lanes and options a new project starts with. With no lane ticked a new board gets the built-ins.</p>
          <div class="boxes">
            <fieldset>
              <legend>Lanes</legend>
              {#each db!.lanes as l (l.id)}
                <label class="box"><input type="checkbox" checked={l.on} onchange={(e) => tickBox(`lanes:${l.id}`, e.currentTarget.checked)} /> <span>{l.name || l.id} <code>{l.id}</code></span></label>
              {/each}
            </fieldset>
            <fieldset>
              <legend>Options ticked on a new ticket</legend>
              {#each db!.options as o (o.name)}
                <label class="box"><input type="checkbox" checked={o.on} onchange={(e) => tickBox(`options:${o.name}`, e.currentTarget.checked)} /> <span>{o.name}</span></label>
              {:else}
                <p class="muted">No lane asks for an option.</p>
              {/each}
            </fieldset>
          </div>
          {#each s.default_board.warnings as w}<p class="warn">{w}</p>{/each}
          <button type="button" class="btn" disabled={!!saving.board} onclick={() => db && write('board', { default_board: selection(db) })}>Save default board</button>
          {#if errors.board}<p class="error" role="alert">{errors.board}</p>{/if}
        </div>
      </section>
    {/if}

    <section>
      <h2>Lanes</h2>
      <p class="muted">The order here is the order on the board. A lane that holds tickets cannot be switched off.</p>
      <LaneEditor {repo} {board} {onwrite} {rev} />
    </section>
  </div>
</div>

<style>
  h2 { margin: 0; }
  p { margin: 0; }
  .head { display: flex; align-items: baseline; gap: 12px; }
  .saved { min-height: 1.2em; font-size: 12px; color: var(--ok-t); }
  .muted { color: var(--text2); }
  .error { color: var(--err-t); overflow-wrap: anywhere; }
  .wide { grid-column: 1 / -1; }
  .warn { color: var(--t-orange); font-size: 12px; overflow-wrap: anywhere; }
  .days { display: flex; align-items: center; gap: 8px; }
  .days input { width: 72px; font-variant-numeric: tabular-nums; }
  .days input[aria-invalid='true'] { border-color: var(--err); }
  .sheet > .boxes, .sheet > .sub { margin-bottom: 12px; }
  .boxes { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(16rem, 100%), 1fr)); gap: 12px; }
  fieldset { border: 1px solid var(--line); border-radius: var(--r-el); padding: 4px 12px 10px; margin: 0; min-width: 0; }
  legend { font-size: 12px; color: var(--text2); padding: 0 4px; }
  .box { display: flex; align-items: center; gap: 8px; padding: 3px 0; overflow-wrap: anywhere; }
  .box span { min-width: 0; }
  code { font-family: var(--mono); font-size: 12px; color: var(--text2); }
</style>
