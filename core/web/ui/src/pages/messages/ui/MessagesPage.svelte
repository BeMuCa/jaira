<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import { fetchBoards } from '@/entities/board';
  import { setLanes } from '@/entities/lane';
  import { fetchMessages, fetchMilestone, fetchUnread, markNotices, sendMessage, CHAT_QUESTION, type Messages, type Milestone, type Notice, type Ref, type SeenQuestion } from '@/entities/message';
  import { newId, UnlockButton, useWriter } from '@/entities/phone';
  import { withProject, type Project } from '@/entities/project';
  import { onChange } from '@/entities/sync';
  import { fetchTicket, type TicketDetail } from '@/entities/ticket';
  import { closeQuestions, CloseSeveral } from '@/features/close-questions';
  import { Refused } from '@/shared/api';
  import { clock } from '@/shared/lib';
  import * as Dialog from '@/shared/ui/dialog';
  import * as Tabs from '@/shared/ui/tabs';
  import { TicketDetails } from '@/widgets/ticket-details';
  import { draftsOf, pressOf } from '../model/draft';
  import { hashOf, placeOf } from '../model/place';
  import ChatView from './ChatView.svelte';
  import MilestoneView from './MilestoneView.svelte';
  import NoticeList from './NoticeList.svelte';

  // onunread hears how much is not read, each time it was counted.
  let { project, onunread }: { project: Project; onunread: (n: number) => void } = $props();

  // A change on the board shows at once; what another page or Comms did is no
  // change of the board.
  const REFRESH_MS = 15_000;

  let place = $state.raw(placeOf(location.hash));
  let data = $state.raw<Messages>();
  let error = $state('');
  // Why something pressed here did not happen; the next press clears it.
  let failure = $state('');
  let said = $state('');
  let readAt = $state('');
  // Whether only an unlocked device sees the messages here.
  let isSigned = $state(false);
  const writer = useWriter();

  // svelte-ignore state_referenced_locally
  const drafts = draftsOf(project.key, () => localStorage);
  // What is typed to the person whose conversation is open. It is that person's
  // own: with another one it is read anew.
  let typed = $state(untrack(() => (place.person ? drafts.read(place.person).text : '')));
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
      const { unread, read_only } = await fetchUnread();
      await writer.look({ read_only });
      if (n !== loads) return;
      isSigned = !!read_only;
      if (writer.access !== 'open') { data = undefined; error = ''; onunread(unread); return; }
      const got = await fetchMessages(person, await writer.signing(newId()));
      if (n !== loads) return;
      data = got;
      if (got.said) said = `${got.said[0].toUpperCase()}${got.said.slice(1)}.`;
      error = '';
      readAt = new Date().toISOString();
      settle(got);
      onunread(unreadOf(got));
    } catch (e) {
      if (n !== loads) return;
      error = (e as Error).message;
      if (e instanceof Refused && e.kind === 'locked') { data = undefined; await writer.look({ read_only: true }).catch(() => undefined); }
    }
  }

  // What follows from a fresh answer: a person renamed meanwhile keeps their draft
  // and their conversation, and the conversation on screen is read.
  function settle(got: Messages) {
    for (const p of got.people) {
      drafts.adopt(p);
      if (p.was?.includes(place.person)) go('chat', p.id, true);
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
      await markNotices(keys, as, await writer.signing(newId()));
    } catch (e) {
      failure = `${as === 'done' ? 'It is still on the list' : 'It is not marked as read'}: ${(e as Error).message}`;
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
      why = (await closeQuestions(all, await writer.signing(newId()))).problems.join('\n');
    } catch (e) {
      why = (e as Error).message;
    }
    await load();
    isClosing = false;
    if (why) failure = `Not closed: ${why}`;
  }

  function go(tab: string, person = '', isReplaced = false) {
    const hash = hashOf(tab === 'chat' ? 'chat' : 'notifications', person);
    if (isReplaced) history.replaceState(null, '', hash);
    else if (location.hash !== hash) history.pushState(null, '', hash);
    arrive();
  }
  function arrive() {
    const next = placeOf(location.hash);
    if (next.tab === place.tab && next.person === place.person) return;
    place = next;
    typed = next.person ? drafts.read(next.person).text : '';
    failure = '';
    void load();
  }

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
      const { warning } = await sendMessage(to, press.text, await writer.signing(press.id));
      drafts.sent(to, press.text);
      outcome[to] = { text: warning ?? 'Sent.', isProblem: false };
    } catch (e) {
      const kept = 'What you typed is kept.';
      outcome[to] = { text: e instanceof Refused ? `${e.message} ${kept}` : `jaira web did not answer (${(e as Error).message}). The message may have gone out all the same: it then appears above. ${kept}`, isProblem: true };
      // Its number is used up: the next press is a message of its own.
      if (e instanceof Refused && e.kind === 'unclear') drafts.keep(to, { text: drafts.read(to).text });
    }
    sending[to] = false;
    if (place.person === to) typed = drafts.read(to).text;
    await load();
  }

  let ticket = $state.raw<TicketDetail>();
  let milestone = $state.raw<Milestone>();
  let isOpen = $state(false);
  async function show(what: { ticket?: string; milestone?: string }) {
    failure = '';
    try {
      const [t, m] = [what.ticket ? await fetchTicket(what.ticket) : undefined, what.milestone ? await fetchMilestone(what.milestone) : undefined];
      ticket = t;
      milestone = m;
      isOpen = true;
    } catch (e) {
      failure = `It cannot be opened: ${(e as Error).message}`;
    }
  }

  // As enter does in Comms: a message opens the chat, anything about a ticket the
  // ticket. The rest unfolds where it stands.
  function open(n: Notice) {
    if (n.person) { go('chat', n.person); return; }
    if (n.ticket) void show({ ticket: n.ticket });
    if (!n.read && n.kind !== CHAT_QUESTION) void mark([n.key], 'read');
  }

  // As on the page Board.
  async function reread() {
    const id = isOpen ? ticket?.id : undefined;
    const [now] = await Promise.all([id && fetchTicket(id).catch(() => undefined), load()]);
    if (now && isOpen && ticket?.id === now.id) ticket = now;
  }
  onChange(reread);

  onMount(() => {
    void load();
    // The lanes give a ticket's badge its colour, and nothing else.
    void fetchBoards().then((b) => setLanes(b[0]?.lanes ?? []), () => undefined);
    const t = setInterval(() => { if (document.visibilityState === 'visible') void load(); }, REFRESH_MS);
    addEventListener('popstate', arrive);
    return () => {
      clearInterval(t);
      removeEventListener('popstate', arrive);
    };
  });
  // Unlocked just now, here or on another page: read at once.
  $effect(() => { if (writer.access === 'open' && !data) untrack(() => void load()); });
</script>

<!-- Another tab wrote on: one draft for all of them. -->
<svelte:window onstorage={(e) => { if (place.person && e.key === drafts.keyOf(place.person)) typed = drafts.read(place.person).text; }} />

<div class="mx-auto max-w-4xl">
  <h1>Messages</h1>
  {#if readAt && data}<p class="text-muted-foreground">read {clock(readAt)}</p>{/if}
  {#if error}<p class="text-destructive my-2" role="alert">{data ? `Not read again, so this may be out of date: ${error}` : error}</p>{/if}
  {#if failure}<p class="text-destructive my-2 whitespace-pre-line" role="alert">{failure}</p>{/if}
  {#if said}<p class="text-muted-foreground my-2" role="status">{said}</p>{/if}

  {#if writer.access === 'never'}
    <p class="text-muted-foreground mt-3">Messages are private. Open this page on the computer where <code>jaira web</code> runs, or over HTTPS under the name given with <code>--allow-host</code> on a registered device.</p>
  {:else if writer.access === 'unregistered'}
    <p class="text-muted-foreground mt-3">No device is registered yet. Run <code>jaira web device add</code> on the computer where <code>jaira web</code> runs and type its code under Waiting; then you can read and write messages here.</p>
  {:else if writer.access === 'locked'}
    <div class="mt-3 grid justify-items-start gap-2"><p class="text-muted-foreground">Messages are shown only while the page is unlocked. What you typed is kept.</p><UnlockButton {writer} label="Unlock to read" /></div>
  {:else if data}
    {#if data.problems.length > 0}
      <details class="text-destructive my-2 text-sm"><summary>Not everything could be read: {data.problems.length}</summary><ul>{#each data.problems as p, i (i)}<li>{p}</li>{/each}</ul></details>
    {/if}
    <Tabs.Root bind:value={() => place.tab, (v) => go(v)} class="mt-3 gap-3">
      <Tabs.List aria-label="Messages" class="w-full">
        <Tabs.Trigger value="notifications">Notifications {others}</Tabs.Trigger>
        <Tabs.Trigger value="chat">Chat {chats}</Tabs.Trigger>
      </Tabs.List>
      <Tabs.Content tabindex={-1} value="notifications" class="text-[length:inherit]">
        {#if questions.length > 1}<div class="mb-3"><CloseSeveral {questions} now={Date.now()} isBusy={isClosing} onclose={close} /></div>{/if}
        <NoticeList notices={data.notices} {isClosing} onclose={(n) => n.chat && close([n.chat])} answerAt={isSigned ? `/waiting${withProject('', project.key)}#waiting` : undefined} onopen={open} ondone={(n) => mark([n.key], 'done')} />
      </Tabs.Content>
      <Tabs.Content tabindex={-1} value="chat" class="text-[length:inherit]">
        <ChatView people={data.people} person={place.person} {talk} {typed} isSending={!!sending[place.person]} outcome={outcome[place.person]}
          onchoose={(id) => go('chat', id)} ontype={type} onsend={send} onref={(r: Ref) => (r.person ? go('chat', r.person) : void show(r))} />
      </Tabs.Content>
    </Tabs.Root>
  {:else if !error}<p class="text-muted-foreground px-4 py-12 text-center">Loading…</p>{/if}
</div>

<Dialog.Root bind:open={isOpen}>
  {#if ticket}
    <Dialog.Content showCloseButton={false} class="grid-cols-1 pt-0 sm:max-w-3xl">
      {#key ticket.id}<TicketDetails {ticket} onclose={() => (isOpen = false)} onchanged={reread} />{/key}
    </Dialog.Content>
  {:else if milestone}
    <Dialog.Content class="grid-cols-1 sm:max-w-xl"><MilestoneView {milestone} onopen={(id) => show({ ticket: id })} /></Dialog.Content>
  {/if}
</Dialog.Root>
