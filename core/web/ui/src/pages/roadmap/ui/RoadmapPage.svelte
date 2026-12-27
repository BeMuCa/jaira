<script lang="ts">
  import { tick, untrack } from 'svelte';
  import {
    connectMilestone, createMilestone, editMilestone, fetchConnectable, fetchRoadmap, nextColour, unplaceMilestone,
    MilestoneBox, MilestoneMeter, type Connectable, type Milestone, type MilestoneFields, type Roadmap, type Written,
  } from '@/entities/milestone';
  import { slots } from '@/entities/board';
  import { isLocalHost } from '@/shared/lib/host';
  import { controlOwns, keyTaken } from '@/shared/lib/keys';
  import { message } from '@/shared/lib/message';
  import { noted, pushFailure } from '@/shared/lib/push';
  import { createRefusals } from '@/shared/lib/refusals.svelte';
  import { createShown } from '@/shared/lib/shown';
  import Icon from '@/shared/ui/Icon.svelte';
  import { dismissUnqueued, unqueuedOf } from '@/features/edit-ticket';
  import { ChoosePlus, ConfirmRemove, ConnectPicker, MilestoneForm } from '@/features/edit-milestone';
  import { picture, same, settle, slotOf, step, targets, RoadmapGraph, type Dir, type Target } from '@/widgets/roadmap-graph';

  // The terminal's milestone roadmap (L), in the browser. The server lays the
  // graph out with the function the terminal calls and counts done/total with
  // the same link index; this page draws it and takes the writes the terminal's
  // keys make. It reads again whenever the live board says something changed.
  let { repo, refresh, onticket, onshow, ready = $bindable(false) }: {
    repo: string;
    refresh: unknown; // changes whenever the live board reloads
    onticket: (id: string) => void;
    onshow: (label: string) => void; // 'Show on board'
    ready?: boolean; // the roadmap is read, so create() can offer its places
  } = $props();

  let data = $state<Roadmap | null>(null);
  let loadError = $state('');
  let notice = $state(''); // a write that stands although the remote could not be reached
  // Refusals whose dialog was closed. A key has the milestone ID, not its name,
  // which can change in between.
  const refusals = createRefusals();
  let sel = $state<Target>({ kind: 'bubble', id: '' }); // settles on the first bubble once there is a roadmap
  let detail = $state(''); // the milestone whose tickets are listed
  let removing = $state(''); // the milestone x or the drawer asked to remove; the dialog and remove() both read this, never open or selected
  let stage = $state<'none' | 'choose' | 'form' | 'pick' | 'remove'>('none');
  let form = $state<{ mode: 'create' | 'edit'; id: string; placed: boolean; initial: { name: string; goal: string; after: string } }>({
    mode: 'create', id: '', placed: true, initial: { name: '', goal: '', after: '' },
  });
  let plus = $state<Connectable & { where: string }>({ after: [], choices: [], where: '' });
  let dialogError = $state('');
  // Set for a form opened without a [+]: what it can come after.
  let places = $state<{ id: string; label: string }[] | undefined>();
  let turn = 0; // moves when another dialog is asked for: a late answer leaves that one alone
  let dlg = $state<HTMLDialogElement>();
  let graph = $state<{ focusTarget(t: Target, keep?: boolean): void }>();
  let sheet = $state<HTMLElement>(); // the open milestone's side sheet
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
  const tint = $derived(slots([open?.colour])[0]);
  const unplaced = $derived((data?.milestones ?? []).filter((m) => !m.placed));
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
      refusals.clear();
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
    // Noted inside: the warning is this repo's even when another is shown by then.
    const w = await shown.write(() => noted(repo, fn, ''));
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
  async function dialogWrite(key: string, what: string, fn: () => Promise<Written>): Promise<Written | null> {
    const mine = turn;
    const tell = refusals.send(`${repo}/${key}`);
    try {
      const w = await write(fn);
      return mine === turn ? w : null;
    } catch (e) {
      if (mine === turn) throw e;
      tell(what, message(e));
      return null;
    }
  }

  const whereText = (after: string[]) => (after.length ? `after ${labelOf(after[0])}` : 'as a swimlane of its own');

  // At phone width the sheet stands under the picture and the unplaced list.
  function openSheet(id: string) {
    detail = id;
    void tick().then(() => sheet?.scrollIntoView({ block: 'nearest' }));
  }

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
    places = undefined;
    form = { mode: 'create', id: '', placed: true, initial: { name: '', goal: '', after: '' } };
    stage = 'form';
  };

  // The header's button and the app's n: no [+] has said where it goes.
  export function create() {
    if (!data) return;
    turn++;
    plus = { after: [], choices: [], where: '' };
    dialogError = '';
    openCreate();
    places = data.milestones.filter((m) => m.placed).map(({ id, label }) => ({ id, label }));
  }
  $effect(() => {
    ready = !!data;
    return () => void (ready = false);
  });

  function openEdit(m: Milestone | undefined) {
    if (!m) return;
    turn++;
    places = undefined;
    form = { mode: 'edit', id: m.id, placed: m.placed, initial: { name: m.name, goal: m.goal, after: m.after_labels.join(', ') } };
    stage = 'form';
  }

  // The [+] that opened the dialog can be gone by now, and the focus with it.
  const focusNew = () => void tick().then(() => graph?.focusTarget(sel));

  async function submit(f: MilestoneFields) {
    const { mode, id, initial } = form;
    const sent = mode === 'create' ? { ...f, after: f.after ?? plus.after } : f;
    // What tells two lines apart: of an edit, the fields that differ from what the form showed.
    const changed = [
      f.name !== initial.name && `name ${f.name}`,
      f.goal !== initial.goal && `goal "${f.goal}"`,
      f.after && f.after.join(', ') !== initial.after && `after "${f.after.join(', ')}"`,
    ].filter(Boolean).join(', ');
    const what = mode === 'create'
      ? `Create ${f.name} ${whereText(sent.after ?? [])}${f.goal ? `, goal "${f.goal}"` : ''}`
      : `Edit ${labelOf(id)}${changed ? ` (${changed})` : ''}`;
    const key = `${mode}/${id}/${JSON.stringify(sent)}`;
    const w = await dialogWrite(key, what, () => (mode === 'create' ? createMilestone(repo, sent) : editMilestone(repo, id, sent)));
    if (!w) return;
    const made = mode === 'create' ? w.id : id;
    if (byId[made]?.placed) sel = { kind: 'bubble', id: made };
    close();
    if (mode === 'create') focusNew();
  }

  async function pick(id: string) {
    const what = `Connect ${plus.choices.find((c) => c.id === id)?.label ?? labelOf(id)} ${whereText(plus.after)}`;
    try {
      if (!(await dialogWrite(`connect/${id}/${JSON.stringify(plus.after)}`, what, () => connectMilestone(repo, id, plus.after)))) return;
      sel = { kind: 'bubble', id };
      close();
      focusNew();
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
      if (await dialogWrite(`remove/${id}`, `Remove ${labelOf(id)}`, () => unplaceMilestone(repo, id))) close();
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

  // What e, c and x act on: the row with the focus, the open milestone from its
  // drawer, else the selected bubble. With the focus nowhere an open milestone
  // the graph cannot highlight goes before the bubble.
  function acted(e: KeyboardEvent): Milestone | undefined {
    const at = e.target instanceof Element ? e.target : null;
    const row = at?.closest('[data-unplaced]')?.getAttribute('data-unplaced');
    if (row) return byId[row];
    if (at?.closest('aside.detail')) return open;
    return open && !open.placed && !at?.closest('[data-graph]') ? open : selected;
  }

  const DIRS: Record<string, Dir> = { ArrowLeft: 'left', ArrowRight: 'right', ArrowUp: 'up', ArrowDown: 'down' };

  // The terminal layer's keys, local to this page: arrows steer, enter opens a
  // bubble or a [+], e edits, c steps the colour, x removes, n starts a new
  // milestone at a [+], b shows the board narrowed to the open milestone, esc
  // closes what is open.
  function key(e: KeyboardEvent) {
    if (!data || stage !== 'none' || keyTaken(e) || controlOwns(e)) return;
    const dir = DIRS[e.key];
    const on = acted(e);
    if (dir) {
      const list = targets(data.grid, picture(data.grid), sel);
      sel = step(list, sel, dir);
      void tick().then(() => graph?.focusTarget(sel)); // a [+] exists once the selection is on its bubble
    } else if (e.key === 'Enter') {
      if (sel.kind === 'bubble') openSheet(sel.id);
      else void activatePlus(sel);
    } else if (e.key === 'e' && on) openEdit(on);
    else if (e.key === 'c' && on) void recolour(on);
    else if (e.key === 'x' && on?.placed) askRemove(on);
    else if (e.key === 'n' && sel.kind !== 'bubble' && isLocalHost()) {
      void activatePlus(sel).then((opened) => opened && openCreate());
    } else if (e.key === 'b' && open) onshow(open.label);
    else if (e.key === 'Escape' && detail) detail = '';
    else return;
    e.preventDefault();
  }
</script>

<!-- n at a [+] is this page's new milestone at that place, not the app's: claimed
     in the capture phase, before the app's handler looks. -->
<svelte:window onkeydown={key} onkeydowncapture={(e) => e.key === 'n' && key(e)} />

<div class="page">
  <header>
    <h1>Milestone Roadmap</h1>
    <p class="keys">Arrows move, Enter opens, e edit, c colour, x remove, n new at a [+], b show on board.</p>
  </header>
  {#if loadError}<p class="mark error" role="alert">The roadmap could not be read: {loadError}</p>{/if}
  {#each Object.entries(refusals.lines) as [key, { what, why }] (key)}
    <div class="mark error" role="alert">{what} failed: {why} <button class="btn sm" onclick={() => refusals.dismiss(key)}>Dismiss</button></div>
  {/each}
  {#each unqueuedOf(repo, '') as [milestone, text] (milestone)}
    <div class="mark" role="status">{text} <button class="btn sm" onclick={() => dismissUnqueued(repo, '', milestone)}>Dismiss</button></div>
  {/each}
  {#if notice}<p class="mark" role="status">{notice}</p>{/if}

  {#if data}
    <div class="body">
      <div class="graph">
        <RoadmapGraph
          bind:this={graph} {data} {sel}
          onselect={(t) => { if (!closing) sel = t; }}
          onopen={openSheet}
          onplus={(t) => void activatePlus(t)}
        />
        {#if data.grid.bubbles.length === 0}
          <p class="empty">Nothing is on the roadmap yet. The + places the first milestone.</p>
        {/if}
        {#if unplaced.length}
          <section class="unplaced" aria-label="Not on the roadmap">
            <h2>Not on the roadmap</h2>
            <p class="muted">A + connects one of these.</p>
            <ul>
              {#each unplaced as m (m.id)}
                <li>
                  <MilestoneBox
                    milestone={m} on={detail === m.id} data-unplaced={m.id}
                    aria-current={detail === m.id ? 'true' : undefined} onclick={() => openSheet(m.id)}
                  />
                </li>
              {/each}
            </ul>
          </section>
        {/if}
      </div>

      {#if open}
        <aside class="detail" bind:this={sheet} aria-label="Milestone {open.label}" style:--l={tint?.light} style:--d={tint?.dark}>
          <div class="bar">
            <span class="dot"></span>
            <h2>{open.label}</h2>
            <button class="btn ghost ico sm" aria-label="Close" title="Close (Esc)" onclick={() => (detail = '')}><Icon name="close" /></button>
          </div>
          {#if open.goal}<p class="goal">{open.goal}</p>{/if}
          <div class="progress">
            <span class="grow"><MilestoneMeter done={open.done} total={open.total} /></span>
            <span class="count">{open.done} of {open.total} tickets done</span>
          </div>
          <p class="after">
            {open.placed ? (open.after_labels.length ? `After ${open.after_labels.join(', ')}` : 'A swimlane of its own') : 'Not on the roadmap'}
          </p>
          <div class="actions">
            <button class="btn sm primary" onclick={() => onshow(open.label)}>Show on board</button>
            <button class="btn sm" onclick={() => openEdit(open)}>Edit</button>
            <button class="btn sm" onclick={() => void recolour(open)}>Next colour</button>
            {#if open.placed}<button class="btn sm ghost" onclick={() => askRemove(open)}>Remove from roadmap</button>{/if}
          </div>
          {#if open.members.length === 0}
            <p class="muted">No tickets yet.</p>
          {:else}
            <ul class="members">
              {#each open.members as t (t.id)}
                <li>
                  <button title={t.title} onclick={() => onticket(t.id)}>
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
    <MilestoneForm mode={form.mode} placed={form.placed} where={plus.where} initial={form.initial} {places} onsubmit={submit} oncancel={close} />
  {:else if stage === 'pick'}
    <ConnectPicker where={plus.where} choices={plus.choices} error={dialogError} onpick={(id) => void pick(id)} oncancel={close} />
  {:else if stage === 'remove'}
    <ConfirmRemove label={labelOf(removing)} error={dialogError} onconfirm={() => void remove()} oncancel={close} />
  {/if}
</dialog>

<style>
  dialog { width: min(30rem, calc(100vw - 2rem)); }
  .page { display: flex; flex-direction: column; height: 100%; min-height: 0; }
  header { padding: 12px 20px 4px; }
  h1 { margin: 0; }
  .keys { margin: 2px 0 0; font-size: 12px; color: var(--text2); }
  .mark { display: flex; flex-wrap: wrap; align-items: center; gap: 8px; margin: 0 20px 8px; padding: 6px 6px 6px 12px; border-radius: var(--r-el); background: var(--b-yellow); color: var(--t-yellow); overflow-wrap: anywhere; }
  .mark.error { background: var(--b-red); color: var(--t-red); }
  .body { flex: 1; min-height: 0; display: flex; align-items: flex-start; gap: 20px; padding: 4px 20px 20px; }
  .graph { flex: 1; min-width: 0; align-self: stretch; overflow: auto; } /* a height the frame can be bounded by */
  .empty, .muted { color: var(--text2); }
  .unplaced { margin-top: 16px; }
  .unplaced h2 { margin: 0; }
  .unplaced .muted { margin: 2px 0 10px; font-size: 12px; }
  .unplaced ul { list-style: none; margin: 0; padding: 2px; display: flex; flex-wrap: wrap; gap: 12px; }
  .unplaced li { width: 208px; }
  .pad { padding: 0 20px; }

  .detail {
    --c: light-dark(var(--l, var(--text2)), var(--d, var(--text2)));
    flex: none; width: 320px; max-width: 45%; max-height: 100%; overflow: auto; display: flex; flex-direction: column; gap: 16px;
    padding: 16px; margin: 1px; background: var(--surface); border-radius: var(--r-box); box-shadow: 0 0 0 1px var(--line);
  }
  .detail > * { flex: none; }
  .detail p { margin: 0; }
  .bar { display: flex; align-items: center; gap: 8px; }
  .dot { flex: none; width: 8px; height: 8px; border-radius: 99px; background: var(--c); }
  .bar h2 { flex: 1; min-width: 0; margin: 0; overflow-wrap: anywhere; }
  .goal { overflow-wrap: anywhere; }
  .progress { display: flex; align-items: center; gap: 8px; }
  .grow { flex: 1; }
  .count { font-size: 12px; color: var(--text2); font-variant-numeric: tabular-nums; }
  .after { font-size: 12px; color: var(--text2); overflow-wrap: anywhere; }
  .actions { display: flex; flex-wrap: wrap; gap: 8px; }
  .members { list-style: none; margin: 0; padding: 0; }
  .members button {
    display: flex; align-items: center; gap: 10px; width: calc(100% + 16px); min-height: 36px; margin: 0 -8px; padding: 6px 8px;
    text-align: left; background: none; border: 0; border-radius: var(--r-in);
  }
  .members button:hover { background: var(--hover); }
  .handle { flex: none; font-family: var(--mono); font-size: 12px; color: var(--text2); }
  .title { flex: 1; min-width: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
  .where { flex: none; font-size: 12px; color: var(--text2); }

  @media (max-width: 759px) {
    .body { flex-direction: column; align-items: stretch; overflow: auto; }
    .graph { flex: none; }
    .unplaced li { width: 100%; }
    .detail { width: auto; max-width: none; max-height: none; }
  }
</style>
