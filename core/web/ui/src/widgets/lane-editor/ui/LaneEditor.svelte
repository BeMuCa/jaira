<script lang="ts">
  import { tick, untrack } from 'svelte';
  import {
    addLane, adoptLane, fetchLaneEditor, fetchLaneFile, moveLane, newLane, publishLane, refreshLane, removeLane, saveLaneFile,
    type LaneEditor, type LaneFile, type LaneRow,
  } from '@/entities/lane';
  import { HttpError } from '@/shared/api/http';
  import { createRefusals } from '@/shared/lib/refusals.svelte';
  import { createShown } from '@/shared/lib/shown';

  // The terminal's lane screen, in the browser: reorder, remove, add from the
  // catalogue, make a lane, edit its file, publish, pull a drifted lane back from
  // the catalogue and adopt a teammate's. Every action names a lane by id; the
  // server resolves it and refuses what the CLI would refuse, and its message is
  // shown as it said it. Lane edits work on the default board's lanes.
  let { repo, board = '', onwrite }: {
    repo: string;
    board?: string; // the board the page shows; '' is the default
    onwrite: () => void; // the page re-reads the board: settings.json and the catalogue are not watched
  } = $props();

  type Edit = { mode: 'edit' | 'new'; id: string; content: string; version: string; builtin: boolean; path: string };

  let data = $state<LaneEditor | null>(null);
  let loadError = $state('');
  let msg = $state<{ text: string; error: boolean } | null>(null);
  let busy = $state(false);
  let removing = $state(''); // the lane whose remove is awaiting a yes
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

  // One action at a time: its answer is the editor as it reads now.
  // what names the whole change: it is what the page says and what tells two lines apart.
  async function act(what: string, fn: () => Promise<LaneEditor>) {
    const mine = visit;
    const tell = refusals.send(`${repo}/${what}`);
    busy = true;
    msg = null;
    try {
      const d = await shown.write(fn);
      onwrite();
      if (!d || mine !== visit) return;
      if (d.message) msg = { text: d.message, error: !!d.message_error };
    } catch (e) {
      if (mine === visit) msg = { text: (e as Error).message, error: true };
      else tell(what, (e as Error).message);
    } finally {
      if (mine === visit) {
        busy = false;
        removing = '';
        adopting = '';
      }
    }
  }

  const move = (l: LaneRow, delta: -1 | 1) => act(`Move ${l.id} ${delta < 0 ? 'left' : 'right'}`, () => moveLane(repo, l.id, delta));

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
      if (mine === visit) msg = { text: (e as Error).message, error: true };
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

<section class="editor" aria-label="Lanes">
  {#if board}
    <p class="note">The lane editor changes the default board's lanes, not the lanes of "{board}".</p>
  {/if}
  {#if loadError}<p class="error" role="alert">{loadError}</p>{/if}
  {#each Object.entries(refusals.lines) as [key, { what, why, again }] (key)}
    <p class="error" role="alert">
      {what} failed: {why}
      {#if again}<button disabled={!!edit || busy} title={edit ? 'A file is open: close it first' : undefined} onclick={() => { again(); refusals.dismiss(key); }}>Open again</button>{/if}
      <button onclick={() => refusals.dismiss(key)}>Dismiss</button>
    </p>
  {/each}
  {#if msg}<p class:error={msg.error} class="msg" role={msg.error ? 'alert' : 'status'}>{msg.text}</p>{/if}

  {#if !data && !loadError}
    <p class="muted">Loading…</p>
  {:else if data}
    <h3>On this board</h3>
    {#if data.lanes.length === 0}
      <p class="muted">The board has no lanes yet.</p>
    {:else}
      <ol class="lanes">
        {#each data.lanes as l, i (l.id)}
          <li>
            <div class="what">
              <strong>{l.name || l.id}</strong> <code>{l.id}</code>
              <span class="tag">{sourceNote(l)}</span>
              {#if l.tier}<span class="tag">{l.tier}</span>{/if}
              {#if l.drifted}<span class="tag warn" title="The catalogue copy of this lane differs from the one on this board">drifted</span>{/if}
              {#if l.description}<div class="muted desc">{l.description}</div>{/if}
            </div>
            <div class="acts">
              <button disabled={busy || i === 0} aria-label="Move {l.id} left" title="Move left" onclick={() => move(l, -1)}>←</button>
              <button disabled={busy || i === data.lanes.length - 1} aria-label="Move {l.id} right" title="Move right" onclick={() => move(l, 1)}>→</button>
              <button disabled={busy} onclick={() => openEdit(l)}>Edit</button>
              <button disabled={busy} title="Copy to .jaira/shared for teammates to adopt" onclick={() => act(`Publish ${l.id}`, () => publishLane(repo, l.id))}>Publish</button>
              {#if l.drifted}
                <button disabled={busy} title="Pull the catalogue copy over this board's" onclick={() => act(`Refresh ${l.id}`, () => refreshLane(repo, l.id))}>Refresh</button>
              {/if}
              {#if removing === l.id}
                <span class="confirm">Remove {l.id}?
                  <button class="danger" disabled={busy} onclick={() => act(`Remove ${l.id}`, () => removeLane(repo, l.id))}>Remove</button>
                  <button onclick={() => (removing = '')}>Keep</button>
                </span>
              {:else}
                <button disabled={busy} onclick={() => (removing = l.id)}>Remove</button>
              {/if}
            </div>
          </li>
        {/each}
      </ol>
    {/if}

    <h3>Add from the catalogue</h3>
    {#if data.available.length === 0}
      <p class="muted">Every built-in and catalogue lane is on the board.</p>
    {:else}
      <ul class="lanes">
        {#each data.available as l (l.id)}
          <li>
            <div class="what">
              <strong>{l.name || l.id}</strong> <code>{l.id}</code>
              <span class="tag">{sourceNote(l)}</span>
              {#if l.description}<div class="muted desc">{l.description}</div>{/if}
            </div>
            <div class="acts">
              <button disabled={busy} onclick={() => openEdit(l)}>Edit</button>
              <button class="primary" disabled={busy} onclick={() => act(`Add ${l.id}`, () => addLane(repo, l.id))}>Add</button>
            </div>
          </li>
        {/each}
      </ul>
    {/if}
    <p><button disabled={busy} onclick={openNew}>New lane…</button></p>

    {#if edit}
      <form id="lane-file" class="file" onsubmit={save}>
        <h3>{edit.mode === 'new' ? 'New lane' : `Edit ${edit.id}`}</h3>
        {#if edit.builtin}
          <p class="note">This lane lives inside the binary. Saving makes a copy in your catalogue that takes its place.</p>
        {:else if edit.path}
          <p class="muted path">{edit.path}</p>
        {/if}
        <textarea bind:value={edit.content} spellcheck="false" rows="22" aria-label="Lane file" aria-invalid={!!editError} aria-describedby={editError ? 'lane-file-error' : undefined}></textarea>
        {#if editError}<p id="lane-file-error" class="error" role="alert">{editError}</p>{/if}
        <div class="acts">
          <button type="submit" class="primary" disabled={busy}>{edit.mode === 'new' ? 'Create' : 'Save'}</button>
          {#if stale}<button type="button" onclick={reloadFile}>Reload from disk</button>{/if}
          <button type="button" onclick={() => (edit = null)}>Close</button>
        </div>
      </form>
    {/if}

    <h3>Shared by teammates</h3>
    {#if data.shared.length === 0}
      <p class="muted">Nothing under .jaira/shared. Publish a lane to hand it to teammates.</p>
    {:else}
      <ul class="lanes">
        {#each data.shared as s (s.folder + '/' + s.id)}
          <li class="shared">
            <div class="what">
              <strong>{s.name || s.id}</strong> <code>{s.id}</code>
              <span class="tag">from {s.folder}</span>
              {#if s.creator}<span class="tag">by {s.creator}</span>{/if}
              <details>
                <summary>Prompt</summary>
                <pre>{s.prompt}</pre>
              </details>
              <p class="muted desc">Adopting means running this prompt at the model tier the file declares. Read it first.</p>
            </div>
            <div class="acts">
              {#if adopting === s.folder + '/' + s.id}
                <span class="confirm">Replace {s.id} in your catalogue?
                  <button class="danger" disabled={busy} onclick={() => act(`Adopt ${s.folder}/${s.id} over yours`, () => adoptLane(repo, s.folder, s.id, true))}>Overwrite</button>
                  <button onclick={() => (adopting = '')}>Cancel</button>
                </span>
              {:else if s.exists}
                <button disabled={busy} onclick={() => (adopting = s.folder + '/' + s.id)}>Adopt…</button>
              {:else}
                <button class="primary" disabled={busy} onclick={() => act(`Adopt ${s.folder}/${s.id}`, () => adoptLane(repo, s.folder, s.id, false))}>Adopt</button>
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
  .editor { display: grid; gap: 0.5rem; }
  h3 { margin: 0.8rem 0 0.2rem; font-size: 0.85rem; color: var(--muted); font-weight: 600; }
  .lanes { list-style: none; margin: 0; padding: 0; display: grid; gap: 0.4rem; }
  li { display: flex; gap: 0.75rem; justify-content: space-between; align-items: flex-start; padding: 0.55rem 0.7rem; border: 1px solid var(--line); border-radius: var(--radius-sm); background: var(--card); }
  .what { min-width: 0; }
  .desc { font-size: 0.85rem; margin-top: 0.15rem; }
  .acts { display: flex; flex-wrap: wrap; gap: 0.35rem; justify-content: flex-end; align-items: center; }
  .confirm { display: inline-flex; gap: 0.35rem; align-items: center; font-size: 0.85rem; }
  .tag { font-size: 0.75rem; color: var(--muted); border: 1px solid var(--line); border-radius: 999px; padding: 0 0.45rem; margin-left: 0.25rem; }
  .tag.warn { color: var(--waiting); border-color: var(--waiting); }
  code { font-family: var(--mono); font-size: 0.85em; color: var(--muted); }
  .muted { color: var(--muted); margin: 0; }
  .path { font-family: var(--mono); font-size: 0.8rem; overflow-wrap: anywhere; }
  .note { margin: 0; padding: 0.4rem 0.6rem; border-radius: var(--radius-sm); background: var(--well); color: var(--muted); font-size: 0.85rem; }
  .msg { margin: 0; font-size: 0.9rem; }
  .error { margin: 0; color: var(--error); overflow-wrap: anywhere; }
  .file { display: grid; gap: 0.5rem; margin-top: 0.5rem; }
  textarea { width: 100%; font-family: var(--mono); font-size: 0.85rem; line-height: 1.4; color: var(--text); background: var(--card); border: 1px solid var(--line); border-radius: var(--radius-sm); padding: 0.6rem; resize: vertical; tab-size: 2; }
  textarea[aria-invalid='true'] { border-color: var(--error); }
  pre { white-space: pre-wrap; overflow-wrap: anywhere; margin: 0.3rem 0 0; padding: 0.5rem; background: var(--well); border-radius: var(--radius-sm); font-family: var(--mono); font-size: 0.8rem; max-height: 16rem; overflow: auto; }
  summary { cursor: pointer; color: var(--muted); font-size: 0.85rem; margin-top: 0.25rem; }
  .warnings { list-style: disc; padding-left: 1.2rem; display: block; }
  .warnings li { display: list-item; border: 0; padding: 0.1rem 0; background: none; color: var(--waiting); font-size: 0.85rem; }
  button { font: inherit; color: inherit; background: var(--card); border: 1px solid var(--line); border-radius: var(--radius-sm); padding: 0.25rem 0.7rem; cursor: pointer; }
  button:hover:not(:disabled) { background: var(--hover); }
  button:disabled { opacity: 0.5; cursor: default; }
  button.primary { border-color: var(--accent); color: var(--accent); }
  button.danger { border-color: var(--error); color: var(--error); }
  @media (max-width: 699px) {
    li { flex-direction: column; }
    .acts { justify-content: flex-start; }
  }
</style>
