<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { fetchMessages, fetchMilestone, markNotices, sendMessage, CHAT_QUESTION, type Messages, type Milestone, type Notice, type Ref, type SeenQuestion } from '@/entities/message';
  import { newId, usePhoneAccess, type Signing } from '@/entities/phone';
  import { projectHref } from '@/entities/project';
  import { closeQuestions, CloseSeveral } from '@/features/close-questions';
  import { Refused } from '@/shared/api';
  import { clock } from '@/shared/lib';
  import { isLocalHost } from '@/shared/lib/host';
  import { message } from '@/shared/lib/message';
  import { draftsOf, pressOf } from '../model/draft';
  import { atOf, placeOf, type Tab } from '../model/place';
  import ChatView from './ChatView.svelte';
  import MilestoneView from './MilestoneView.svelte';
  import NoticeList from './NoticeList.svelte';

  // The notifications and the chat of one project; App mounts one for each. at
  // is where in the page, as the address says. onunread hears how much is not
  // read, each time it was counted.
  let { project, rev, at, onat, onopen, onunread }: {
    project: string;
    // Another one each time the board was read again.
    rev: unknown;
    at: string;
    onat: (at: string, replace?: boolean) => void;
    onopen: (ticket: string) => void;
    onunread: (n: number) => void;
  } = $props();

  // A change on the board shows at once; what another page or Comms did is no
  // change of the board.
  const REFRESH_MS = 15_000;

  // From outside only an unlocked device reads and writes: it signs both.
  const signing = isLocalHost() ? undefined : usePhoneAccess(() => project, () => project);
  const access = $derived(signing ? signing.access : 'open');
  // Undefined where the page is locked.
  async function signed(id: string): Promise<Signing | undefined> {
    const open = await signing!.phone.read();
    return open && { open, id, at: signing!.phone.here() };
  }
  async function byFor(id: string): Promise<Signing | undefined> {
    if (!signing) return undefined;
    const by = await signed(id);
    if (!by) throw new Refused('The page is locked. Unlock it and press again; what you typed is kept.', 'locked');
    return by;
  }

  const place = $derived(placeOf(at));
  let data = $state.raw<Messages>();
  let error = $state('');
  // Why something pressed here did not happen; the next press clears it.
  let failure = $state('');
  let said = $state('');
  let readAt = $state('');

  // svelte-ignore state_referenced_locally
  const drafts = draftsOf(project, () => localStorage);
  // What is typed to the person whose conversation is open. It is that person's
  // own: with another one it is read anew.
  let typed = $state('');
  // Whom a message is on its way to, and what the last one came to, by person.
  let sending = $state<Record<string, boolean>>({});
  let outcome = $state<Record<string, { text: string; isProblem: boolean }>>({});

  const talk = $derived(data?.talk?.with === place.person ? data.talk : undefined);
  const unreadOf = (m: Messages) => m.notices.filter((n) => !n.read).length;
  const chats = $derived(data?.people.reduce((n, p) => n + p.unread, 0) ?? 0);
  const questions = $derived((data?.notices ?? []).flatMap((n) => (n.chat ? [{ ...n.chat, ticket: n.about, question: n.title ?? '', asked: n.at }] : [])));
  const others = $derived(data ? unreadOf(data) - chats : 0);

  // Only the load started last may write the page: a slower one is older, or of
  // another conversation.
  let loads = 0;
  async function load() {
    const n = ++loads;
    const { person } = place;
    try {
      const by = signing ? await signed(newId()) : undefined;
      if (n !== loads) return;
      if (signing && !by) { data = undefined; error = ''; return; }
      const got = await fetchMessages(project, person, by);
      if (n !== loads) return;
      data = got;
      if (got.said) said = `${got.said[0].toUpperCase()}${got.said.slice(1)}.`;
      error = '';
      readAt = new Date().toISOString();
      settle(got);
      onunread(unreadOf(got));
    } catch (e) {
      if (n !== loads) return;
      error = message(e);
      if (e instanceof Refused && e.kind === 'locked') data = undefined;
    }
  }

  // What follows from a fresh answer: a person renamed meanwhile keeps their draft
  // and their conversation, and the conversation on screen is read.
  function settle(got: Messages) {
    for (const p of got.people) {
      drafts.adopt(p);
      if (p.was?.includes(place.person)) onat(atOf('chat', p.id), true);
    }
    const t = got.talk;
    if (!t || t.with !== place.person) return;
    // Not over what is being typed: every letter is in the store already.
    typed = drafts.read(t.with).text;
    if (t.unread.length > 0 && document.visibilityState === 'visible') void mark(t.unread, 'read');
  }

  async function mark(keys: string[], as: 'read' | 'done') {
    failure = '';
    try {
      await markNotices(project, keys, as, await byFor(newId()));
    } catch (e) {
      failure = `${as === 'done' ? 'It is still on the list' : 'It is not marked as read'}: ${message(e)}`;
      return;
    }
    await load();
  }

  let isClosing = $state(false);
  async function close(all: SeenQuestion[]) {
    if (isClosing) return;
    isClosing = true;
    failure = '';
    let why = '';
    try {
      why = (await closeQuestions(project, all, await byFor(newId()))).problems.join('\n');
    } catch (e) {
      why = message(e);
    }
    await load();
    isClosing = false;
    if (why) failure = `Not closed: ${why}`;
  }

  const go = (tab: Tab, person = '') => onat(atOf(tab, person));
  // Another place, or unlocked just now, here or on another page: read at once.
  $effect(() => {
    void [at, access];
    untrack(() => {
      typed = place.person ? drafts.read(place.person).text : '';
      failure = '';
      void load();
    });
  });

  function type(text: string) {
    typed = text;
    const { tried } = drafts.read(place.person);
    drafts.keep(place.person, { text, tried });
    delete outcome[place.person];
  }

  // To whom and what is settled by the press: neither another conversation opened
  // meanwhile nor another text changes it.
  async function send() {
    const to = place.person;
    const d = drafts.read(to);
    if (!talk || sending[to] || d.text.trim() === '') return;
    const press = pressOf(d, newId);
    drafts.keep(to, { ...d, tried: press });
    sending[to] = true;
    delete outcome[to];
    try {
      const { warning } = await sendMessage(project, to, press.text, await byFor(press.id));
      drafts.sent(to, press.text);
      outcome[to] = { text: warning ?? 'Sent.', isProblem: false };
    } catch (e) {
      const kept = 'What you typed is kept.';
      outcome[to] = { text: e instanceof Refused ? `${e.message} ${kept}` : `jaira web did not answer (${message(e)}). The message may have gone out all the same: it then appears above. ${kept}`, isProblem: true };
      // Its number is used up: the next press is a message of its own.
      if (e instanceof Refused && e.kind === 'unclear') drafts.keep(to, { text: drafts.read(to).text });
    }
    sending[to] = false;
    if (place.person === to) typed = drafts.read(to).text;
    await load();
  }

  let milestone = $state.raw<Milestone>();
  async function show(r: Ref) {
    failure = '';
    if (r.person) go('chat', r.person);
    else if (r.ticket) onopen(r.ticket);
    else if (r.milestone) {
      try {
        milestone = await fetchMilestone(project, r.milestone);
      } catch (e) {
        failure = `It cannot be opened: ${message(e)}`;
      }
    }
  }

  // As enter does in Comms: a message opens the chat, anything about a ticket the
  // ticket. The rest unfolds where it stands.
  function open(n: Notice) {
    if (n.person) { go('chat', n.person); return; }
    if (n.ticket) onopen(n.ticket);
    if (!n.read && n.kind !== CHAT_QUESTION) void mark([n.key], 'read');
  }

  let seen = untrack(() => rev);
  $effect(() => {
    if (rev === seen) return;
    seen = rev;
    untrack(() => void load());
  });

  onMount(() => {
    const t = setInterval(() => { if (document.visibilityState === 'visible') void load(); }, REFRESH_MS);
    return () => clearInterval(t);
  });
</script>

<svelte:document onvisibilitychange={() => { if (document.visibilityState === 'visible') void load(); }} />
<!-- Another tab wrote on: one draft for all of them. -->
<svelte:window onstorage={(e) => { if (place.person && e.key === drafts.keyOf(place.person)) typed = drafts.read(place.person).text; }} />

<section class="messages" aria-label="Messages">
  {#if error}<p class="error" role="alert">{data ? `Not read again, so this may be out of date: ${error}` : error}</p>{/if}
  {#if signing?.unread}<p class="error" role="alert">{signing.unread}</p>{/if}
  {#if failure}<p class="error lines" role="alert">{failure}</p>{/if}
  {#if said}<p class="muted" role="status">{said}</p>{/if}

  {#if access === 'unregistered'}
    <p class="muted">Messages are private: from here only a registered device reads and writes them. Run 'jaira web device add' on the computer, and type the code at <a href={projectHref('/waiting', project)}>/waiting</a> over HTTPS.</p>
  {:else if access === 'locked'}
    <p class="muted">Messages are shown only while the page is unlocked. What you typed is kept.</p>
    <button class="btn primary" onclick={signing!.unlock} disabled={!signing!.phone.isReady}>Unlock to read</button>
  {:else if data}
    {#if data.problems.length > 0}
      <details class="error"><summary>Not everything could be read: {data.problems.length}</summary><ul>{#each data.problems as p, i (i)}<li>{p}</li>{/each}</ul></details>
    {/if}
    <div class="top">
      <div class="seg" role="group" aria-label="Show">
        <button aria-pressed={place.tab === 'notifications'} onclick={() => go('notifications')}>Notifications {others}</button>
        <button aria-pressed={place.tab === 'chat'} onclick={() => go('chat')}>Chat {chats}</button>
      </div>
      <span class="muted">read {clock(readAt)}</span>
    </div>
    {#if place.tab === 'chat'}
      <ChatView people={data.people} person={place.person} {talk} {typed} isSending={!!sending[place.person]} outcome={outcome[place.person]}
        onchoose={(id) => go('chat', id)} ontype={type} onsend={send} onref={show} />
    {:else}
      {#if questions.length > 1}<CloseSeveral {questions} now={Date.now()} isBusy={isClosing} onclose={close} />{/if}
      <NoticeList notices={data.notices} {isClosing} onclose={(n) => n.chat && close([n.chat])} answerAt={signing ? `${projectHref('/waiting', project)}#waiting` : undefined} onopen={open} ondone={(n) => mark([n.key], 'done')} />
    {/if}
  {:else if !error && !signing?.unread}<p class="muted">Loading…</p>{/if}
</section>

{#if milestone}
  <MilestoneView {milestone} onopen={(id) => { milestone = undefined; onopen(id); }} onclose={() => (milestone = undefined)} />
{/if}

<style>
  .messages { max-width: 880px; padding: 4px 20px 40px; display: flex; flex-direction: column; align-items: flex-start; gap: 12px; overflow-wrap: anywhere; }
  .messages > :global(*) { max-width: 100%; }
  .messages :global(p) { margin: 0; }
  .messages :global(.muted) { color: var(--text2); }
  .messages :global(.error) { color: var(--err-t); }
  .lines { white-space: pre-line; }
  .top { display: flex; flex-wrap: wrap; align-items: center; gap: 12px; }
  @media (max-width: 759px) {
    .messages { padding: 4px 12px 32px; }
    .top, .seg { width: 100%; }
    .seg button { flex: 1; min-height: 44px; }
  }
</style>
