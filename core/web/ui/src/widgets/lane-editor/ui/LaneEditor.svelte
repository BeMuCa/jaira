<script lang="ts">
  import { tick, untrack } from 'svelte';
  import {
    addLane, adoptLane, fetchLaneEditor, fetchLaneFile, laneColour, laneIcon, moveLane, newLane, publishLane, refreshLane, removeLane, saveLaneFile,
    type LaneEditor, type LaneFile, type LaneRow,
  } from '@/entities/lane';
  import { HttpError } from '@/shared/api/http';
  import { createRefusals } from '@/shared/lib/refusals.svelte';
  import { createShown } from '@/shared/lib/shown';
  import Icon from '@/shared/ui/Icon.svelte';

  // The terminal's lane screen, in the browser: reorder, switch off (remove),
  // switch on (add from the catalogue), make a lane, edit its file, publish,
  // pull a drifted lane back from the catalogue and adopt a teammate's. Every
  // action names a lane by id; the server resolves it and refuses what the CLI
  // would refuse, and its message is shown as it said it. Lane edits work on
  // the default board's lanes.
  let { repo, board = '', onwrite, rev }: {
    repo: string;
    board?: string; // the board the page shows; '' is the default
    onwrite: () => void; // the page re-reads the board: settings.json and the catalogue are not watched
    rev: unknown; // changes whenever the live board reloads
  } = $props();

  type Edit = { mode: 'edit' | 'new'; id: string; content: string; version: string; builtin: boolean; path: string };

  let data = $state<LaneEditor | null>(null);
  let loadError = $state('');
  // lane: the row the answer is about; it is shown there while the row exists.
  let msg = $state<{ text: string; error: boolean; lane?: string } | null>(null);
  let busy = $state(false);
  let removing = $state(''); // the lane whose switch-off is awaiting a yes
  let adopting = $state(''); // folder/id of a shared lane whose overwrite is awaiting a yes
  let edit = $state<Edit | null>(null);
  let editError = $state('');
  let stale = $state(false); // the save was refused because the file changed meanwhile
  // Refusals of writes whose form or page is gone.
  const refusals = createRefusals();
  // Moves when the repo changes or the page is left: a late answer then leaves
  // the screen alone.
  let visit = 0;

  const shown = createShown(fetchLaneEditor, (x) => {
    data = x.data;
    loadError = x.error;
  });
  $effect(() => {
    const r = repo;
    untrack(() => {
      edit = null;
      editError = '';
      stale = false;
      removing = '';
      adopting = '';
      msg = null;
      refusals.clear();
      busy = false;
      void shown.load(r);
    });
    return () => {
      visit++;
    };
  });

  // A failed read is tried again, as on the Settings page.
  $effect(() => {
    void rev;
    untrack(() => loadError && void shown.load(repo));
  });

  // One action at a time: its answer is the editor as it reads now.
  // what names the whole change: it is what the page says and what tells two lines apart.
  // lane and control name the row and button pressed: the answer is shown there
  // and the focus goes back, as busy disables what was pressed.
  async function act(what: string, fn: () => Promise<LaneEditor>, lane = '', control = 'switch') {
    const mine = visit;
    const tell = refusals.send(`${repo}/${what}`);
    busy = true;
    msg = null;
    try {
      const d = await shown.write(fn);
      onwrite();
      if (!d || mine !== visit) return;
      if (d.message) msg = { text: d.message, error: !!d.message_error, lane };
    } catch (e) {
      if (mine === visit) msg = { text: (e as Error).message, error: true, lane };
      else tell(what, (e as Error).message);
    } finally {
      if (mine === visit) {
        busy = false;
        removing = '';
        adopting = '';
        if (lane) void refocus(lane, control);
      }
    }
  }

  // Only when the focus was lost: the person may have gone on meanwhile. A
  // button that moved to the other list, or cannot be pressed again, hands the
  // focus to the row's switch.
  async function refocus(lane: string, control: string) {
    await tick();
    if (document.activeElement !== document.body) return;
    const row = root?.querySelector(`li[data-lane="${CSS.escape(lane)}"]`);
    const pressed = row?.querySelector<HTMLButtonElement>(`[data-act="${control}"]:not(:disabled)`);
    (pressed ?? row?.querySelector<HTMLButtonElement>('[data-act="switch"]'))?.focus();
  }
  let root: HTMLElement;
  const rowShown = (id: string | undefined) => !!id && !!data && [...data.lanes, ...data.available].some((l) => l.id === id);

  const move = (l: LaneRow, delta: -1 | 1) => act(`Move ${l.id} ${delta < 0 ? 'up' : 'down'}`, () => moveLane(repo, l.id, delta), l.id, delta < 0 ? 'up' : 'down');

  async function openEdit(l: LaneRow) {
    const mine = visit;
    busy = true;
    msg = null;
    try {
      const f: LaneFile = await fetchLaneFile(repo, l.id);
      if (mine !== visit) return;
      edit = { mode: 'edit', id: l.id, content: f.content, version: f.version, builtin: f.builtin, path: f.path };
      editError = '';
      stale = false;
      void reveal();
    } catch (e) {
      if (mine === visit) msg = { text: (e as Error).message, error: true, lane: l.id };
    } finally {
      if (mine === visit) busy = false;
    }
  }

  // The file opens below the lists, which can be long: bring it into view.
  const reveal = async () => {
    await tick();
    const f = document.getElementById('lane-file');
    f?.scrollIntoView({ block: 'nearest' });
    f?.querySelector('textarea')?.focus();
  };

  const openNew = () => {
    if (!data) return;
    edit = { mode: 'new', id: '', content: data.template, version: '', builtin: false, path: '' };
    editError = '';
    stale = false;
    void reveal();
  };

  async function save(e: SubmitEvent) {
    e.preventDefault();
    if (!edit) return;
    const cur = edit;
    const mine = visit;
    const what = cur.mode === 'new' ? 'Create a new lane' : `Save ${cur.id}`;
    const tell = refusals.send(`${repo}/save/${cur.mode}/${cur.id}/${cur.content}`);
    busy = true;
    editError = '';
    stale = false;
    try {
      const d = await shown.write(() => (cur.mode === 'new' ? newLane(repo, cur.content) : saveLaneFile(repo, cur.id, cur.content, cur.version)));
      onwrite();
      if (!d || mine !== visit) return;
      msg = d.message ? { text: d.message, error: !!d.message_error } : null;
      // The file stays open on what was saved; a new lane becomes an edit of
      // itself. A file closed meanwhile stays closed.
      if (edit === cur) edit = { ...cur, mode: 'edit', id: d.id ?? cur.id, version: d.version ?? cur.version };
    } catch (err) {
      const why = (err as Error).message;
      const changed = err instanceof HttpError && err.stale;
      // Under the textarea, in the server's words; the file on disk is as it was.
      if (edit === cur) {
        editError = why;
        stale = changed;
      } else {
        // Closed, or another repo: the page says it and keeps the typed text.
        tell(what, why, () => {
          edit = cur;
          editError = why;
          stale = changed;
          void reveal();
        });
      }
    } finally {
      if (mine === visit) busy = false;
    }
  }

  async function reloadFile() {
    const cur = edit;
    if (!cur || cur.mode !== 'edit') return;
    try {
      const f = await fetchLaneFile(repo, cur.id);
      // Another repo, Close or another file since: not this one's answer.
      if (edit !== cur) return;
      edit = { ...cur, content: f.content, version: f.version, builtin: f.builtin, path: f.path };
      editError = '';
      stale = false;
    } catch (err) {
      if (edit === cur) editError = (err as Error).message;
    }
  }

  const sourceNote = (l: LaneRow) =>
    l.source === 'project' ? 'this board' : l.source === 'catalogue' ? 'your catalogue' : 'built in';
</script>

<section class="editor" aria-label="Lanes" bind:this={root}>
  {#if board}
    <p class="note">The lane editor changes the default board's lanes, not the lanes of "{board}".</p>
  {/if}
  {#if loadError}<p class="error" role="alert">{loadError}</p>{/if}
  {#each Object.entries(refusals.lines) as [key, { what, why, again }] (key)}
    <p class="error" role="alert">
      {what} failed: {why}
      {#if again}<button type="button" class="btn sm" disabled={!!edit || busy} title={edit ? 'A file is open: close it first' : undefined} onclick={() => { again(); refusals.dismiss(key); }}>Open again</button>{/if}
      <button type="button" class="btn sm" onclick={() => refusals.dismiss(key)}>Dismiss</button>
    </p>
  {/each}
  {#if msg && !rowShown(msg.lane)}<p class:error={msg.error} class="msg" role={msg.error ? 'alert' : 'status'}>{msg.text}</p>{/if}

  {#if !data && !loadError}
    <p class="muted">Loading…</p>
  {:else if data}
    {#snippet about(l: LaneRow)}
      <div class="what">
        <span class="mark" style:color={laneColour(l.id, data!.lanes)}><Icon name={laneIcon(l)} /></span>
        <div>
          <strong>{l.name || l.id}</strong> <code>{l.id}</code>
          <span class="badge">{sourceNote(l)}</span>
          {#if l.tier}<span class="badge">{l.tier}</span>{/if}
          {#if l.drifted}<span class="badge orange" title="The catalogue copy of this lane differs from the one on this board">drifted</span>{/if}
          {#if l.description}<div class="sub">{l.description}</div>{/if}
        </div>
      </div>
    {/snippet}
    {#snippet answer(l: LaneRow)}
      {#if msg && msg.lane === l.id}<p class:error={msg.error} class="msg" role={msg.error ? 'alert' : 'status'}>{msg.text}</p>{/if}
    {/snippet}

    {#if data.lanes.length === 0}
      <p class="muted">The board has no lanes yet.</p>
    {:else}
      <ol class="sheet">
        {#each data.lanes as l, i (l.id)}
          <li data-lane={l.id}>
            {@render about(l)}
            <div class="acts">
              <button type="button" class="btn ghost sm" disabled={busy} onclick={() => openEdit(l)}>Edit</button>
              <button type="button" class="btn ghost sm" data-act="publish" disabled={busy} title="Copy to .jaira/shared for teammates to adopt" onclick={() => act(`Publish ${l.id}`, () => publishLane(repo, l.id), l.id, 'publish')}>Publish</button>
              {#if l.drifted}
                <button type="button" class="btn ghost sm" data-act="refresh" disabled={busy} title="Pull the catalogue copy over this board's" onclick={() => act(`Refresh ${l.id}`, () => refreshLane(repo, l.id), l.id, 'refresh')}>Refresh</button>
              {/if}
              <button type="button" class="btn ghost ico sm" data-act="up" disabled={busy || i === 0} aria-label="Move {l.id} up" title="Move up" onclick={() => move(l, -1)}><Icon name="up" /></button>
              <button type="button" class="btn ghost ico sm" data-act="down" disabled={busy || i === data.lanes.length - 1} aria-label="Move {l.id} down" title="Move down" onclick={() => move(l, 1)}><Icon name="down" /></button>
              <button type="button" class="sw" data-act="switch" role="switch" aria-checked="true" aria-label={l.name || l.id} title="Switch off" disabled={busy} onclick={() => { msg = null; removing = l.id; }}></button>
            </div>
            {#if removing === l.id}
              <div class="confirm">
                <span>Switch off {l.id}? Its file is deleted from this board.</span>
                <button type="button" class="btn sm bad" disabled={busy} onclick={() => act(`Switch off ${l.id}`, () => removeLane(repo, l.id), l.id)}>Switch off</button>
                <button type="button" class="btn sm" onclick={() => { removing = ''; void refocus(l.id, 'switch'); }}>Keep</button>
              </div>
            {/if}
            {@render answer(l)}
          </li>
        {/each}
      </ol>
    {/if}

    <h3>Off: built in or in your catalogue</h3>
    {#if data.available.length === 0}
      <p class="muted">Every built-in and catalogue lane is on the board.</p>
    {:else}
      <ul class="sheet">
        {#each data.available as l (l.id)}
          <li data-lane={l.id}>
            {@render about(l)}
            <div class="acts">
              <button type="button" class="btn ghost sm" disabled={busy} onclick={() => openEdit(l)}>Edit</button>
              <button type="button" class="sw" data-act="switch" role="switch" aria-checked="false" aria-label={l.name || l.id} title="Switch on" disabled={busy} onclick={() => act(`Switch on ${l.id}`, () => addLane(repo, l.id), l.id)}></button>
            </div>
            {@render answer(l)}
          </li>
        {/each}
      </ul>
    {/if}
    <div><button type="button" class="btn" disabled={busy} onclick={openNew}>New lane…</button></div>

    {#if edit}
      <form id="lane-file" class="file" onsubmit={save}>
        <h3>{edit.mode === 'new' ? 'New lane' : `Edit ${edit.id}`}</h3>
        {#if edit.builtin}
          <p class="note">This lane lives inside the binary. Saving makes a copy in your catalogue that takes its place.</p>
        {:else if edit.path}
          <p class="muted path">{edit.path}</p>
        {/if}
        <textarea class="field" bind:value={edit.content} spellcheck="false" rows="22" aria-label="Lane file" aria-invalid={!!editError} aria-describedby={editError ? 'lane-file-error' : undefined}></textarea>
        {#if editError}<p id="lane-file-error" class="error" role="alert">{editError}</p>{/if}
        <div class="acts">
          <button type="submit" class="btn primary" disabled={busy}>{edit.mode === 'new' ? 'Create' : 'Save'}</button>
          {#if stale}<button type="button" class="btn" onclick={reloadFile}>Reload from disk</button>{/if}
          <button type="button" class="btn" onclick={() => (edit = null)}>Close</button>
        </div>
      </form>
    {/if}

    <h3>Shared by teammates</h3>
    {#if data.shared.length === 0}
      <p class="muted">Nothing under .jaira/shared. Publish a lane to hand it to teammates.</p>
    {:else}
      <ul class="sheet">
        {#each data.shared as s (s.folder + '/' + s.id)}
          <li class="shared">
            <div class="what">
              <div>
              <strong>{s.name || s.id}</strong> <code>{s.id}</code>
              <span class="badge">from {s.folder}</span>
              {#if s.creator}<span class="badge">by {s.creator}</span>{/if}
              <details>
                <summary>Prompt</summary>
                <pre>{s.prompt}</pre>
              </details>
              <p class="sub">Adopting means running this prompt at the model tier the file declares. Read it first.</p>
              </div>
            </div>
            <div class="acts">
              {#if adopting === s.folder + '/' + s.id}
                <span class="confirm">Replace {s.id} in your catalogue?
                  <button type="button" class="btn sm bad" disabled={busy} onclick={() => act(`Adopt ${s.folder}/${s.id} over yours`, () => adoptLane(repo, s.folder, s.id, true))}>Overwrite</button>
                  <button type="button" class="btn sm" onclick={() => (adopting = '')}>Cancel</button>
                </span>
              {:else if s.exists}
                <button type="button" class="btn sm" disabled={busy} onclick={() => (adopting = s.folder + '/' + s.id)}>Adopt…</button>
              {:else}
                <button type="button" class="btn sm primary" disabled={busy} onclick={() => act(`Adopt ${s.folder}/${s.id}`, () => adoptLane(repo, s.folder, s.id, false))}>Adopt</button>
              {/if}
            </div>
          </li>
        {/each}
      </ul>
    {/if}

    {#if data.warnings.length}
      <h3>Warnings</h3>
      <ul class="warnings">
        {#each data.warnings as w}<li>{w}</li>{/each}
      </ul>
    {/if}
  {/if}
</section>

<style>
  .editor { display: flex; flex-direction: column; gap: 8px; min-width: 0; }
  p, h3 { margin: 0; }
  h3 { margin-top: 8px; font-size: 12px; color: var(--text2); }
  .editor .sheet { list-style: none; margin: 0; padding: 4px 16px; }
  .sheet > li { display: flex; flex-wrap: wrap; align-items: center; gap: 4px 8px; min-height: 48px; padding: 6px 0; border-bottom: 1px solid var(--line); }
  .sheet > li:last-child { border: 0; }
  .what { display: flex; align-items: flex-start; gap: 8px; flex: 1 1 14rem; min-width: 0; overflow-wrap: anywhere; }
  .what > div { min-width: 0; }
  .what strong { font-weight: 500; }
  .mark { display: flex; padding-top: 2px; flex: none; }
  .badge { max-width: 100%; overflow: hidden; }
  .acts { display: flex; flex-wrap: wrap; gap: 4px; justify-content: flex-end; align-items: center; }
  .confirm { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; justify-content: flex-end; flex: 1 1 100%; }
  .msg { flex: 1 1 100%; overflow-wrap: anywhere; }
  code { font-family: var(--mono); font-size: 12px; color: var(--text2); }
  .muted { color: var(--text2); }
  .path { font-family: var(--mono); font-size: 12px; overflow-wrap: anywhere; }
  .note { padding: 6px 10px; border-radius: var(--r-el); background: var(--neutral); color: var(--text2); font-size: 12px; }
  .error { color: var(--err-t); overflow-wrap: anywhere; }
  .file { display: flex; flex-direction: column; gap: 8px; }
  textarea { width: 100%; font-family: var(--mono); font-size: 12px; line-height: 1.5; resize: vertical; tab-size: 2; }
  textarea[aria-invalid='true'] { border-color: var(--err); }
  pre { white-space: pre-wrap; overflow-wrap: anywhere; margin: 4px 0 0; padding: 8px; background: var(--neutral); border-radius: var(--r-el); font-family: var(--mono); font-size: 12px; max-height: 16rem; overflow: auto; }
  summary { cursor: pointer; color: var(--text2); font-size: 12px; margin-top: 4px; }
  .warnings { margin: 0; padding-left: 20px; color: var(--t-orange); font-size: 12px; overflow-wrap: anywhere; }
  @media (max-width: 759px) {
    .what { flex-basis: 100%; }
    .acts, .confirm { justify-content: flex-start; }
  }
</style>
