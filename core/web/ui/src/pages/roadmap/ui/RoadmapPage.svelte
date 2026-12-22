<script lang="ts" module>
  // Roadmap writes sent, and per milestone the last one answered: of two writes
  // of one milestone the one sent last decides about its not-queued warning.
  // Module state like the warnings' store, so it outlives the page too.
  const sends = { asked: 0, answered: {} as Record<string, number> };
</script>

<script lang="ts">
  import { tick, untrack } from 'svelte';
  import {
    connectMilestone, createMilestone, editMilestone, fetchConnectable, fetchRoadmap, nextColour, unplaceMilestone,
    type Connectable, type Milestone, type MilestoneFields, type Roadmap, type Written,
  } from '@/entities/milestone';
  import { controlOwns, keyTaken } from '@/shared/lib/keys';
  import { message } from '@/shared/lib/message';
  import { createShown } from '@/shared/lib/shown';
  import { dismissUnqueued, noteUnqueued, pushFailure, unqueuedOf } from '@/features/edit-ticket';
  import { ChoosePlus, ConfirmRemove, ConnectPicker, MilestoneForm } from '@/features/edit-milestone';
  import { picture, same, settle, slotOf, step, targets, RoadmapGraph, type Dir, type Target } from '@/widgets/roadmap-graph';

  // The terminal's milestone roadmap (L), in the browser. The server lays the
  // graph out with the function the terminal calls and counts done/total with
  // the same link index; this page draws it and takes the writes the terminal's
  // keys make. It reads again whenever the live board says something changed.
  let { repo, refresh, onticket, onshow }: {
    repo: string;
    refresh: unknown; // changes whenever the live board reloads
    onticket: (id: string) => void;
    onshow: (label: string) => void; // 'Show on board'
  } = $props();

  let data = $state<Roadmap | null>(null);
  let loadError = $state('');
  let notice = $state(''); // a write that stands although the remote could not be reached
  let refused = $state<Record<string, string>>({}); // refusals whose dialog was closed, by the change they are about
  let sel = $state<Target>({ kind: 'bubble', id: '' }); // settles on the first bubble once there is a roadmap
  let detail = $state(''); // the milestone whose tickets are listed
  let removing = $state(''); // the milestone x or the drawer asked to remove; the dialog and remove() both read this, never open or selected
  let stage = $state<'none' | 'choose' | 'form' | 'pick' | 'remove'>('none');
  let form = $state<{ mode: 'create' | 'edit'; id: string; placed: boolean; initial: { name: string; goal: string; after: string } }>({
    mode: 'create', id: '', placed: true, initial: { name: '', goal: '', after: '' },
  });
  let plus = $state<Connectable & { where: string }>({ after: [], choices: [], where: '' });
  let dialogError = $state('');
  let turn = 0; // moves when another dialog is asked for: a late answer leaves that one alone
  let dlg = $state<HTMLDialogElement>();
  let graph = $state<{ focusTarget(t: Target, keep?: boolean): void }>();
  let closing = false; // the dialog giving focus back must not move the selection

  // One native modal dialog holds whichever step is open; Escape closes it
  // (its close event runs close()), and focus goes to the step's first control.
  $effect(() => {
    if (!dlg) return;
    if (stage === 'none') {
      if (dlg.open) {
        closing = true;
        dlg.close();
        closing = false;
        graph?.focusTarget(sel, true);
      }
      return;
    }
    if (!dlg.open) dlg.showModal();
    dlg.querySelector<HTMLElement>('input, textarea, button')?.focus();
  });

  const byId = $derived(Object.fromEntries((data?.milestones ?? []).map((m) => [m.id, m])));
  const open = $derived<Milestone | undefined>(byId[detail]);
  const selected = $derived<Milestone | undefined>(sel.kind === 'bubble' ? byId[sel.id] : undefined);

  function take(d: Roadmap) {
    data = { grid: d.grid, milestones: d.milestones };
    sel = settle(d.grid, sel);
    if (detail && !d.milestones.some((m) => m.id === detail)) detail = ''; // taken off elsewhere
  }

  const shown = createShown(fetchRoadmap, (x) => {
    if (x.data) take(x.data);
    else data = null;
    loadError = x.error;
  });

  // Another repo: nothing selected, listed, said or asked about the last one stays.
  $effect(() => {
    void repo;
    untrack(() => {
      sel = { kind: 'bubble', id: '' };
      detail = '';
      notice = '';
      refused = {};
      close();
    });
  });

  // Read on open, and on every live change of the board.
  $effect(() => {
    void refresh;
    const r = repo;
    untrack(() => void shown.load(r));
  });

  // A write answers the fresh roadmap, or null when another repo is shown by
  // then. A refusal throws; the roadmap is read again either way, because a
  // rename can land while the rest is refused.
  async function write(fn: () => Promise<Written>): Promise<Written | null> {
    const r = repo;
    const n = ++sends.asked;
    // Noted inside: the warning is r's even when another repo is shown by then.
    const w = await shown.write(async () => {
      const a = await fn();
      if (a.id && n > (sends.answered[a.id] ?? 0)) {
        sends.answered[a.id] = n;
        noteUnqueued(r, a.id, a.not_queued);
      }
      return a;
    });
    if (w) {
      const failed = pushFailure(w);
      notice = failed ? `Saved here, but not pushed: ${failed}` : '';
    }
    return w;
  }

  const close = () => {
    turn++;
    stage = 'none';
    dialogError = '';
  };
  const labelOf = (id: string) => byId[id]?.label ?? id;
  // A write sent from a dialog. Null means there is no dialog left to act on: a
  // refusal is thrown only while its dialog is open, and told on the page else.
  async function dialogWrite(what: string, fn: () => Promise<Written>): Promise<Written | null> {
    const mine = turn;
    delete refused[what];
    try {
      const w = await write(fn);
      return mine === turn ? w : null;
    } catch (e) {
      if (mine === turn) throw e;
      refused[what] = message(e);
      return null;
    }
  }

  const whereText = (after: string[]) => (after.length ? `after ${labelOf(after[0])}` : 'as a swimlane of its own');

  // True when this [+] opened its dialog.
  async function activatePlus(t: Target) {
    const kind = slotOf(t);
    if (!kind) return false;
    const mine = ++turn;
    try {
      const c = await fetchConnectable(repo, kind, t.id);
      if (mine !== turn) return false;
      plus = { ...c, where: whereText(c.after) };
      dialogError = '';
      stage = 'choose';
      return true;
    } catch (e) {
      if (mine === turn) notice = (e as Error).message;
      return false;
    }
  }

  const openCreate = () => {
    form = { mode: 'create', id: '', placed: true, initial: { name: '', goal: '', after: '' } };
    stage = 'form';
  };

  function openEdit(m: Milestone | undefined) {
    if (!m) return;
    turn++;
    form = { mode: 'edit', id: m.id, placed: m.placed, initial: { name: m.name, goal: m.goal, after: m.after_labels.join(', ') } };
    stage = 'form';
  }

  async function submit(f: MilestoneFields) {
    const { mode, id } = form;
    const what = mode === 'create' ? `Create ${f.name}` : `Edit ${labelOf(id)}`;
    const w = await dialogWrite(what, () => (mode === 'create' ? createMilestone(repo, { ...f, after: plus.after }) : editMilestone(repo, id, f)));
    if (!w) return;
    const made = mode === 'create' ? w.id : id;
    if (made) sel = { kind: 'bubble', id: made };
    close();
  }

  async function pick(id: string) {
    const what = `Connect ${plus.choices.find((c) => c.id === id)?.label ?? labelOf(id)}`;
    try {
      if (!(await dialogWrite(what, () => connectMilestone(repo, id, plus.after)))) return;
      sel = { kind: 'bubble', id };
      close();
    } catch (e) {
      dialogError = message(e);
    }
  }

  async function recolour(m: Milestone | undefined) {
    if (!m) return;
    try {
      await write(() => nextColour(repo, m.id));
    } catch (e) {
      notice = (e as Error).message;
    }
  }

  async function remove() {
    const id = removing;
    if (!id) return;
    try {
      if (await dialogWrite(`Remove ${labelOf(id)}`, () => unplaceMilestone(repo, id))) close();
    } catch (e) {
      dialogError = message(e);
    }
  }

  const askRemove = (m: Milestone | undefined) => {
    if (!m) return;
    turn++;
    sel = { kind: 'bubble', id: m.id };
    removing = m.id;
    dialogError = '';
    stage = 'remove';
  };

  const DIRS: Record<string, Dir> = { ArrowLeft: 'left', ArrowRight: 'right', ArrowUp: 'up', ArrowDown: 'down' };

  // The terminal layer's keys, local to this page: arrows steer, enter opens a
  // bubble or a [+], e edits, c steps the colour, x removes, n starts a new
  // milestone at a [+], b shows the board narrowed to the open milestone, esc
  // closes what is open.
  function key(e: KeyboardEvent) {
    if (!data || stage !== 'none' || keyTaken(e) || controlOwns(e)) return;
    const dir = DIRS[e.key];
    if (dir) {
      const list = targets(data.grid, picture(data.grid), sel);
      sel = step(list, sel, dir);
      void tick().then(() => graph?.focusTarget(sel)); // a [+] exists once the selection is on its bubble
    } else if (e.key === 'Enter') {
      if (sel.kind === 'bubble') detail = sel.id;
      else void activatePlus(sel);
    } else if (e.key === 'e' && selected) openEdit(selected);
    else if (e.key === 'c' && selected) void recolour(selected);
    else if (e.key === 'x' && selected) askRemove(selected);
    else if (e.key === 'n' && sel.kind !== 'bubble') {
      void activatePlus(sel).then((opened) => opened && openCreate());
    } else if (e.key === 'b' && open) onshow(open.label);
    else if (e.key === 'Escape' && detail) detail = '';
    else return;
    e.preventDefault();
  }
</script>

<svelte:window onkeydown={key} />

<div class="page">
  <header>
    <h1>Milestone Roadmap</h1>
    <p class="keys">Arrows move, Enter opens, e edit, c colour, x remove, n new at a [+], b show on board.</p>
  </header>
  {#if loadError}<p class="mark error" role="alert">The roadmap could not be read: {loadError}</p>{/if}
  {#each Object.entries(refused) as [what, why] (what)}
    <div class="mark error" role="alert">{what} failed: {why} <button class="dismiss" onclick={() => delete refused[what]}>Dismiss</button></div>
  {/each}
  {#each unqueuedOf(repo, '') as [milestone, text] (milestone)}
    <div class="mark" role="status">{text} <button class="dismiss" onclick={() => dismissUnqueued(repo, '', milestone)}>Dismiss</button></div>
  {/each}
  {#if notice}<p class="mark" role="status">{notice}</p>{/if}

  {#if data}
    <div class="body">
      <div class="graph">
        <RoadmapGraph
          bind:this={graph} {data} {sel}
          onselect={(t) => { if (!closing) sel = t; }}
          onopen={(id) => (detail = id)}
          onplus={(t) => void activatePlus(t)}
        />
        {#if data.grid.bubbles.length === 0}
          <p class="empty">Nothing is on the roadmap yet. The + places the first milestone.</p>
        {/if}
      </div>

      {#if open}
        <aside class="detail" aria-label="Milestone {open.label}">
          <div class="bar">
            <h2>{open.label}</h2>
            <button class="x" aria-label="Close" title="Close (Esc)" onclick={() => (detail = '')}>×</button>
          </div>
          <p class="count">{open.done} of {open.total} tickets done</p>
          {#if open.goal}<p class="goal">{open.goal}</p>{/if}
          <p class="after">
            {open.placed ? (open.after_labels.length ? `After ${open.after_labels.join(', ')}` : 'A swimlane of its own') : 'Not on the roadmap'}
          </p>
          <div class="actions">
            <button onclick={() => onshow(open.label)}>Show on board</button>
            <button onclick={() => openEdit(open)}>Edit</button>
            <button onclick={() => void recolour(open)}>Next colour</button>
            {#if open.placed}<button onclick={() => askRemove(open)}>Remove from roadmap</button>{/if}
          </div>
          {#if open.members.length === 0}
            <p class="muted">No tickets yet.</p>
          {:else}
            <ul class="members">
              {#each open.members as t (t.id)}
                <li>
                  <button onclick={() => onticket(t.id)}>
                    <span class="handle">{t.handle}</span>
                    <span class="title">{t.title || 'not on this board'}</span>
                    <span class="where">{t.where}</span>
                  </button>
                </li>
              {/each}
            </ul>
          {/if}
        </aside>
      {/if}
    </div>
  {:else if !loadError}
    <p class="muted pad">Loading…</p>
  {/if}
</div>

<dialog class="modal" bind:this={dlg} onclose={close}>
  {#if stage === 'choose'}
    <ChoosePlus where={plus.where} onnew={openCreate} onconnect={() => (stage = 'pick')} oncancel={close} />
  {:else if stage === 'form'}
    <MilestoneForm mode={form.mode} placed={form.placed} where={plus.where} initial={form.initial} onsubmit={submit} oncancel={close} />
  {:else if stage === 'pick'}
    <ConnectPicker where={plus.where} choices={plus.choices} error={dialogError} onpick={(id) => void pick(id)} oncancel={close} />
  {:else if stage === 'remove'}
    <ConfirmRemove label={labelOf(removing)} error={dialogError} onconfirm={() => void remove()} oncancel={close} />
  {/if}
</dialog>

<style>
  dialog { width: min(30rem, calc(100vw - 2rem)); }
  .page { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  header { padding: 0.9rem 1.25rem 0.4rem; }
  h1 { font-size: 1.05rem; margin: 0; }
  .keys { margin: 0.15rem 0 0; font-size: 0.8rem; color: var(--muted); }
  .mark { margin: 0 1.25rem 0.5rem; padding: 0.35rem 0.7rem; border-radius: var(--radius-sm); font-size: 0.85rem; border: 1px solid var(--line); color: var(--waiting); overflow-wrap: anywhere; }
  .mark.error { color: var(--error); border-color: currentColor; }
  .dismiss { font: inherit; color: inherit; background: none; border: 1px solid var(--line); border-radius: 6px; padding: 0 0.5rem; cursor: pointer; }
  .body { flex: 1; min-height: 0; display: flex; }
  .graph { flex: 1; min-width: 0; overflow: auto; padding: 0.5rem 0.75rem; }
  .empty { color: var(--muted); margin: 0.5rem 1.25rem; }
  .muted { color: var(--muted); }
  .pad { padding: 0 1.25rem; }

  .detail { flex: none; width: 22rem; max-width: 45%; overflow: auto; padding: 0.9rem 1rem; border-left: 1px solid var(--line); background: var(--panel); }
  .bar { display: flex; align-items: start; gap: 0.5rem; }
  .bar h2 { flex: 1; margin: 0; font-size: 1rem; overflow-wrap: anywhere; }
  .x { border: 0; background: none; font-size: 1.3rem; line-height: 1; color: var(--muted); }
  .count { margin: 0.3rem 0; font-variant-numeric: tabular-nums; }
  .goal { margin: 0.3rem 0; overflow-wrap: anywhere; }
  .after { margin: 0.3rem 0 0.6rem; color: var(--muted); font-size: 0.85rem; overflow-wrap: anywhere; }
  .actions { display: flex; flex-wrap: wrap; gap: 0.4rem; margin-bottom: 0.8rem; }
  .actions button { font: inherit; color: inherit; background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.25rem 0.7rem; cursor: pointer; }
  .actions button:hover { border-color: var(--accent); }
  .members { list-style: none; margin: 0; padding: 0; display: grid; gap: 0.25rem; }
  .members button {
    width: 100%; display: grid; grid-template-columns: auto 1fr; gap: 0 0.6rem; text-align: left;
    background: var(--card); border: 1px solid var(--line); border-radius: 6px; padding: 0.35rem 0.6rem; color: inherit; font: inherit; cursor: pointer;
  }
  .members button:hover { border-color: var(--accent); }
  .handle { font-family: var(--mono); font-size: 0.8rem; color: var(--muted); }
  .title { overflow-wrap: anywhere; }
  .where { grid-column: 2; font-size: 0.78rem; color: var(--muted); }

  @media (max-width: 699px) {
    .body { flex-direction: column; }
    .detail { width: auto; max-width: none; border-left: 0; border-top: 1px solid var(--line); max-height: 55%; }
  }
</style>
