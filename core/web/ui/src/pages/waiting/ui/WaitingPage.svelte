<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import type { Project } from '@/entities/project';
  import { fetchSync } from '@/entities/sync';
  import { Refused } from '@/shared/api';
  import { clock } from '@/shared/lib';
  import { fetchAnswers, fetchPhone, sendAsk, sendDecision } from '../api/phone';
  import { fetchSummary } from '../api/summary';
  import { fetchWaiting } from '../api/waiting';
  import { answered, askedMessage, askPayload, inReach, keyOf, lookPayload, ofKey, readerOf, settled, unsent, type Answer, type Asked, type Kind } from '../model/ask';
  import { carried, decidedMessage, isCockpitGone, isMovedSince, isOnItsWay, marksOf, outcomeOf, payloadOf, type Marked, type PhoneInfo } from '../model/decide';
  import { listFailed, messageOf } from '../model/message';
  import { isFresh, isView, withAnswer, type OverviewKind, type Stands, VIEWS } from '../model/overview';
  import * as passkey from '../model/passkey';
  import { reasonOn, translationOf, type Prepared } from '../model/prepared';
  import { draftOf, leftOver, NO_TICKET, questionKey, questionsIn, replyText, type Draft, type Question } from '../model/question';
  import type { Summary } from '../model/summary';
  import { visit, type Seen } from '../model/visit';
  import { cardsOf, passes, type Card, type Show } from '../model/waiting';
  import { Button } from '@/shared/ui/button';
  import * as Tabs from '@/shared/ui/tabs';
  import DecideForm from './DecideForm.svelte';
  import MessageCard from './MessageCard.svelte';
  import OverviewView from './OverviewView.svelte';
  import PhoneBar from './PhoneBar.svelte';
  import QuestionCard from './QuestionCard.svelte';
  import SummaryView from './SummaryView.svelte';
  import WaitingCard from './WaitingCard.svelte';

  // isOverview: the cockpit's Overview, under #overview: a bookmark opens it,
  // and Back leaves it. oncounted hears how many tickets the list holds
  // and whether all of it was read.
  let { project, isOverview, oncounted }: { project: Project; isOverview: boolean; oncounted: (counted: { n: number; isWhole: boolean }) => void } = $props();

  const REFRESH_MS = 60_000;
  // While a decision is on its way, what became of it is asked for sooner.
  const DECIDED_MS = 1_500;
  const DECIDED_SHOWN = 5;
  const TABS: [Show, string][] = [['all', 'All'], ['acceptance', 'Acceptance'], ['questions', 'Questions']];

  let cards = $state<Card[]>([]);
  let me = $state('');
  let problems = $state<string[]>([]);
  let error = $state('');
  // Why the command last failed to fetch: the list is then only as new as
  // this clone, however often it is read.
  let fetchError = $state('');
  // When the list on screen was read; undefined until the first answer.
  let readAt = $state<string>();
  let now = $state(Date.now());
  let show = $state<Show>('all');
  // The one card that is unfolded; the first until the person chose.
  let chosen = $state<string | null>();

  const shown = $derived(cards.filter((c) => passes(c, show)));
  const open = $derived(chosen === undefined ? shown[0]?.key : chosen);

  // Only the load started last may write the page: a slow older answer would
  // put back what the newer one replaced.
  let loads = 0;
  // Whether the error is jaira web's own answer.
  let isAnswer = $state(false);
  async function load() {
    const n = ++loads;
    const from = Date.now() / 1000;
    try {
      const [answer, sync] = await Promise.all([fetchWaiting(), fetchSync(), readPhone()]);
      if (n !== loads) return;
      // The open card stays the open one: another sliding into its place would
      // sit under a finger on its way to Execute.
      if (open !== undefined) chosen = open;
      cards = cardsOf(answer);
      oncounted({ n: cards.length, isWhole: answer.problems.length === 0 });
      listedAt = from + ahead;
      for (const c of cards) marks[c.key] = carried(marks[c.key], c, open === c.key || !!typed[c.key]?.trim());
      // Marks and words stay through a refusal and a change, and go with the ticket.
      for (const key of Object.keys(marks)) if (!cards.some((c) => c.key === key)) { delete marks[key]; delete typed[key]; }
      me = answer.me;
      problems = answer.problems;
      fetchError = sync.fetch_error ?? '';
      readAt = new Date().toISOString();
      error = '';
    } catch (e) {
      if (n === loads) { error = (e as Error).message; isAnswer = e instanceof Refused; }
    }
    now = Date.now();
    // Not behind a locked screen: nobody would fetch the answer.
    if (until !== undefined && document.visibilityState === 'visible') {
      askAhead();
      void readSummary();
    }
  }

  // Deciding on this phone. phone stays undefined where nobody can: the page
  // is not open under the name --allow-host gives.
  let phone = $state<PhoneInfo>();
  // The computer's clock less this phone's, in seconds: signatures go by it.
  let ahead = 0;
  // When the list on screen was asked for, on the computer's clock.
  let listedAt = $state(0);
  const session = passkey.sessionOf(passkey.store);
  // The next session's key, made before the tap that asks for Face ID.
  let ready = $state.raw<passkey.Ready>();
  let until = $state<number>();
  let marks = $state<Record<string, Marked>>({});
  let typed = $state<Record<string, string>>({});
  // What was sent about a ticket and when, until it is known what became of it.
  const sent: Record<string, { at: number; typed: string }> = {};
  const here = () => Math.floor(Date.now() / 1000 + ahead);

  const decided = $derived([...(phone?.decisions ?? [])].reverse());
  const lastOn = (key: string) => decided.find((d) => d.ticket === key);

  async function loadPhone() {
    const info = await fetchPhone();
    if (info.host !== location.hostname || !window.PublicKeyCredential) return;
    ahead = info.now - Date.now() / 1000;
    phone = info;
    clearCarriedOut(info);
    await readSession();
  }

  // What was carried out is not sent a second time should the ticket return.
  function clearCarriedOut(info: PhoneInfo) {
    for (const [key, was] of Object.entries(sent)) {
      const moved = outcomeOf(info.decisions, key, was.at);
      if (moved === undefined) continue;
      delete sent[key];
      if (!moved) continue;
      if (typed[key] === was.typed) delete typed[key];
      const m = marks[key];
      if (m) marks[key] = { ...m, ...marksOf(m.card) };
    }
  }

  // Beside the list, never instead of it: without this one can still read.
  let phoneError = $state('');
  const readPhone = () => loadPhone().then(() => { phoneError = ''; }, (e: Error) => { phoneError = e.message; });

  async function unlock() {
    if (!phone || !ready) return;
    await session.hold(await passkey.open(phone.host, phone.phones, ready));
    ready = undefined;
    await readSession();
  }

  async function readSession() {
    const o = await session.read((s) => here() < s.expires && !!phone?.phones.includes(s.phone));
    until = o?.session.expires;
    // What the cockpit answered is read only with Face ID.
    if (!o) { asks = {}; questions = undefined; sentAnswers = {}; prepared = {}; stands = {}; hasLast = false; summary = undefined; }
    // Whoever finds the session over makes the next key: Unlock works at once.
    if (!o && phone) ready = await passkey.readyToOpen(here() + phone.session_seconds);
    return o;
  }

  async function lock() {
    try {
      await session.lock();
    } finally {
      // Whether it is locked, the session says: a Lock may fail in part.
      await readSession();
    }
    await readPhone();
  }

  async function execute(card: Card) {
    const m = marks[card.key];
    if (!m || m.isChanged) return;
    // Put together before anything is waited for: what is signed is what the
    // person pressed on, whatever is read meanwhile.
    const was = { at: here(), typed: typed[card.key] ?? '' };
    const payload = payloadOf(card, m, was.typed, passkey.newId(), was.at);
    const o = await readSession();
    if (!o) {
      void readPhone();
      throw new Refused('The page is locked; unlock it with Face ID and press Execute again.', 'locked');
    }
    try {
      await sendDecision(await passkey.sign(o, 'decision', project.key, payload));
      sent[card.key] = was;
    } catch (e) {
      // Refused because the ticket changed, mostly: show it as it is now.
      void load();
      throw e;
    }
    await readPhone();
  }

  // What the cockpit is asked for on this page, by keyOf.
  let asks = $state<Record<string, Asked>>({});
  const isAsking = $derived(Object.values(asks).some((a) => a.state === 'asking'));
  const seconds = () => Date.now() / 1000;

  // Why a press did nothing: the session was over.
  let isLockedOut = $state(false);

  async function ask(kind: Kind, ticket: string, of: string, text: string) {
    const key = keyOf(kind, ticket, of);
    if (asks[key]?.state === 'asking') return;
    const a: Asked = { id: passkey.newId(), kind, at: seconds(), isSent: false, state: 'asking', answer: '' };
    asks[key] = a;
    let next: Asked;
    try {
      const o = await readSession();
      if (!o) { isLockedOut = kind !== 'questions' && kind !== 'prepared' && !isView(kind); return; }
      await sendAsk(await passkey.sign(o, 'ask', project.key, askPayload(kind, ticket, text, a.id, here(), isView(kind) && of === '')));
      next = { ...a, isSent: true };
    } catch (e) {
      next = unsent(a, e as Error, e instanceof Refused);
    }
    // Gone when the page was locked meanwhile.
    if (asks[key]?.id === a.id) put(key, next);
  }

  // An ask as it stands now, and what follows once it is over.
  function put(key: string, a: Asked) {
    asks[key] = a;
    if (a.state === 'asking') return;
    if (isView(a.kind) && a.state === 'done') standFrom(a.kind, a.answer, beforeOf(key));
    if (a.kind === 'questions' && a.state === 'done') {
      questions = questionsIn(a.answer);
      for (const q of questions) drafts[questionKey(q)] ??= draftOf(q);
      for (const { key, kept } of leftOver(drafts, questions)) if (kept.length === 0) delete drafts[key];
    }
    // Without it, an older cockpit for one, each press asks as before.
    if (a.kind === 'prepared' && a.state === 'done') prepared = JSON.parse(a.answer) as Prepared;
    // What arrived is no draft any more.
    const sent = sentAnswers[key];
    if (a.kind === 'answer' && a.state === 'done' && sent) drafts[questionKey(sent)] = draftOf(sent);
    // The list says whether the question is still open.
    if (a.kind === 'answer') void askQuestions();
  }

  // The open questions of the chats, undefined until the cockpit named them:
  // the last ones stay while it is asked again.
  let questions = $state.raw<Question[]>();
  // What the person picked and typed, by questionKey; it outlives a Lock.
  let drafts = $state<Record<string, Draft>>({});
  const QUESTIONS = keyOf('questions', '', '');
  const PREPARED = keyOf('prepared', '', '');
  const askQuestions = () => ask('questions', '', '', '');
  // What the cockpit made ready for Translate and Explain.
  let prepared = $state.raw<Prepared>({});
  function askAhead() {
    void askQuestions();
    void ask('prepared', '', '', '');
  }
  // What was answered here, for the outcome of one that left the list.
  let sentAnswers = $state<Record<string, Question>>({});
  const answerKey = (q: Question) => keyOf('answer', '', questionKey(q));
  const gone = $derived(Object.entries(sentAnswers).filter(([key]) => asks[key] && !questions?.some((q) => answerKey(q) === key)).reverse());
  const left = $derived(questions ? leftOver(drafts, questions).filter((x) => x.kept.length > 0 && asks[keyOf('answer', '', x.key)]?.state !== 'asking') : []);
  function send(q: Question, answer: string) {
    sentAnswers[answerKey(q)] = q;
    void ask('answer', '', questionKey(q), replyText(q, answer));
  }

  // What the cockpit last said of each view; raw, for the lists are long.
  let stands = $state.raw<Stands>({});
  // Whether jaira was asked for the last stands it kept, once per unlocking:
  // they show while no cockpit answers.
  let hasLast = false;
  const KINDS = [...new Set(VIEWS.map(([, , kind]) => kind))];
  // before: a press for reports older than that time.
  const viewKey = (kind: OverviewKind, before = '') => keyOf(kind, '', before);
  const beforeOf = (key: string) => ofKey(key) || undefined;
  function standFrom(kind: OverviewKind, answer: string, before?: string) {
    stands = withAnswer(stands, kind, answer, before);
    now = Date.now();
  }
  const readView = (kind: OverviewKind, before = '') => void ask(kind, '', before, before);
  function openView(kind: OverviewKind) {
    now = Date.now();
    const at = stands[kind]?.at;
    if (at === undefined || !isFresh(at, now + ahead * 1000)) readView(kind);
  }

  // The Summary, read while it is on screen: a look at it is a visit, and what
  // came since the one before is marked.
  let summary = $state.raw<Summary>();
  let summaryError = $state('');
  let before = $state.raw<Seen>();
  let isSummaryShown = $state(false);
  let summaryReads = 0;
  async function readSummary() {
    if (!isOverview || !isSummaryShown) return;
    const n = ++summaryReads;
    try {
      const o = await readSession();
      if (!o) return;
      const got = await fetchSummary(await passkey.sign(o, 'look', project.key, lookPayload([], here())));
      // Not into a page locked meanwhile, nor over a newer one.
      if (n !== summaryReads || until === undefined) return;
      summary = got;
      summaryError = '';
      now = Date.now();
      if (isOverview && isSummaryShown && document.visibilityState === 'visible') before = visit(project.key, { at: Date.parse(got.at), lines: got.lines });
    } catch (e) {
      if (n === summaryReads) summaryError = (e as Error).message;
    }
  }
  $effect(() => {
    if (until !== undefined && isOverview && isSummaryShown) untrack(() => void readSummary());
  });

  const translate = (card: Card) => {
    const key = keyOf('translate', card.key, card.stand);
    if (asks[key]?.state === 'done') { delete asks[key]; return; }
    const ready = translationOf(card, prepared);
    if (ready !== undefined) asks[key] = answered('translate', key, seconds(), ready);
    else void ask('translate', card.key, card.stand, '');
  };
  const explain = (card: Card, note: string) => {
    const ready = reasonOn(card, note, prepared);
    const key = keyOf('explain', card.key, note);
    if (ready !== undefined) asks[key] = answered('explain', key, seconds(), ready);
    else void ask('explain', card.key, note, note);
  };

  // Tells the cockpit that an unlocked page is open, so that it takes an ask
  // at once, and fetches what it answered.
  const LOOK_MS = 5_000;
  const ASKING_MS = 1_000;
  let looking = false;
  async function look() {
    if (looking || document.visibilityState !== 'visible') return;
    looking = true;
    try {
      const o = await readSession();
      if (!o) return;
      const open = Object.entries(asks).filter(([, a]) => a.state === 'asking' && a.isSent);
      const last = isOverview && !hasLast ? KINDS : [];
      let got: Answer[] | string;
      try {
        got = (await fetchAnswers(await passkey.sign(o, 'look', project.key, lookPayload(open.map(([, a]) => a.id), here(), last)))).answers;
      } catch (e) {
        got = (e as Error).message;
      }
      // Not into a page locked meanwhile.
      if (typeof got !== 'string' && last.length > 0 && until !== undefined) {
        hasLast = true;
        for (const x of got) if (x.kind !== undefined && isView(x.kind)) standFrom(x.kind, x.answer);
      }
      // As the press is now: back() may have changed it meanwhile.
      for (const [key, { id }] of open) if (asks[key]?.id === id) put(key, settled(asks[key], got, seconds(), project.name));
    } finally {
      looking = false;
    }
  }
  $effect(() => {
    if (until === undefined) return;
    const t = setInterval(look, isAsking ? ASKING_MS : LOOK_MS);
    untrack(() => void look());
    return () => clearInterval(t);
  });
  // At once when the page is unlocked, then with every load. Apart from the
  // looks, which start anew with each ask: it would ask without end.
  $effect(() => {
    if (until === undefined) return;
    isLockedOut = false;
    untrack(askAhead);
  });

  // Asks what became of what was sent, and reads the list again once it is over.
  $effect(() => {
    if (!decided.some(isOnItsWay)) return;
    const t = setInterval(async () => {
      await readPhone();
      if (!decided.some(isOnItsWay)) void load();
    }, DECIDED_MS);
    return () => clearInterval(t);
  });

  onMount(() => {
    void load();
    const t = setInterval(load, REFRESH_MS);
    // A phone stops the timer while the page is in the background.
    const back = () => {
      if (document.visibilityState !== 'visible') return;
      for (const [key, a] of Object.entries(asks)) if (a.state === 'asking') asks[key] = inReach(a);
      // A view is only read: asked for again rather than given up.
      for (const [key, a] of Object.entries(asks)) if (isView(a.kind) && a.state === 'asking') { delete asks[key]; readView(a.kind, beforeOf(key)); }
      // What was asked before the screen went dark is too old for a cockpit.
      for (const key of [QUESTIONS, PREPARED]) if (asks[key]?.state === 'asking') delete asks[key];
      void load();
    };
    document.addEventListener('visibilitychange', back);
    return () => {
      clearInterval(t);
      document.removeEventListener('visibilitychange', back);
    };
  });
</script>

<div class="mx-auto max-w-3xl">
  <h1>{isOverview ? 'Overview' : 'Waiting for me'}</h1>
  {#if readAt && !isOverview}<p class="text-muted-foreground">{me} · read {clock(readAt)}</p>{/if}
  {#if error}
    <MessageCard message={listFailed(error, isAnswer, !!readAt, new Date(now).toISOString())} isAlert />
  {/if}
  {#if fetchError && !isOverview}
    <MessageCard message={messageOf({ kind: 'remoteGone' }, `The remote was not reached, so what others wrote since is missing here: ${fetchError}`)} isAlert />
  {/if}
  {#if problems.length > 0 && !isOverview}<MessageCard message={messageOf({ kind: 'incomplete' }, ['This list may be incomplete:', ...problems].join('\n'))} isAlert />{/if}

  {#if phoneError}<MessageCard message={messageOf({ kind: 'cannotDecide' }, `Deciding on this phone does not work right now: ${phoneError}`)} isAlert />{/if}
  {#if phone}
    <PhoneBar project={project.name} info={phone} {until} isReady={ready !== undefined} onunlock={unlock} onlock={lock} onregistered={readPhone} />
    {#each isOverview ? [] : decided.slice(0, DECIDED_SHOWN) as d (d.ticket + d.received)}
      <MessageCard message={decidedMessage(d, isCockpitGone(phone), project.name, cards.find((c) => c.key === d.ticket)?.round)} />
    {/each}
  {/if}

  {#if isOverview}
    {#if until !== undefined}
      <OverviewView {stands} now={now + ahead * 1000} askOf={(kind, before) => asks[viewKey(kind, before)]} onread={readView} onopen={openView} onsummary={(isShown) => (isSummaryShown = isShown)}>
        {#snippet summaryTab()}<SummaryView {summary} tickets={readAt ? cards : undefined} unread={problems} now={now + ahead * 1000} {before} error={summaryError} />{/snippet}
      </OverviewView>
    {:else if phone}<p class="text-muted-foreground px-4 py-12 text-center">Unlock with Face ID to see what runs on the computer.</p>
    {:else if readAt}<p class="text-muted-foreground px-4 py-12 text-center">The Overview is shown only on a registered phone, under the name jaira web was given with --allow-host.</p>{/if}
  {:else}
  {#if isLockedOut}<MessageCard message={messageOf({ kind: 'locked' }, 'Nothing was sent: the page is locked. Unlock it with Face ID and press again; what you typed is kept.')} isAlert />{/if}
  {#if until !== undefined}
    <section class="mt-3" aria-label="Questions from the chats">
      {#each gone.slice(0, DECIDED_SHOWN) as [key, q] (key)}
        <MessageCard message={askedMessage(asks[key]!, q.ask.ticket ?? NO_TICKET, q.ask.question)} />
      {/each}
      {#each left as { key, ask, kept } (key)}
        <MessageCard message={messageOf({ kind: 'answerLeft' }, `${ask.question}\nThis question is no longer open in these words. Your answer to it is not known to have arrived:\n${kept.join('\n')}`, { ticket: ask.ticket ?? NO_TICKET })} />
        <Button variant="outline" class="mb-3" onclick={() => delete drafts[key]}>Discard my answer</Button>
      {/each}
      {#if asks[QUESTIONS]?.state === 'failed'}
        <MessageCard message={messageOf({ kind: 'questionsUnread' }, `${questions ? 'The questions below may be out of date.' : 'The open questions of the chats are not known.'} ${asks[QUESTIONS].answer}`, { at: new Date(asks[QUESTIONS].at * 1000).toISOString() })} isAlert />
        <Button variant="outline" class="mb-3" onclick={askQuestions}>Read the questions again</Button>
      {:else if questions === undefined}<p class="text-muted-foreground">Asking the cockpit for the open questions of the chats…</p>
      {:else if questions.length === 0}<p class="text-muted-foreground">No question from the chats is open.</p>{/if}
      {#each questions ?? [] as q (questionKey(q))}
        <QuestionCard question={q} {now} asked={asks[answerKey(q)]} bind:draft={drafts[questionKey(q)]!} onsend={(answer) => send(q, answer)} />
      {/each}
    </section>
  {/if}

  <Tabs.Root bind:value={() => show, (v) => { show = v as Show; chosen = undefined; }} class="mt-4 gap-3">
  <Tabs.List aria-label="Filter" class="w-full">
    {#each TABS as [key, label] (key)}
      <Tabs.Trigger value={key}>{label} {cards.filter((c) => passes(c, key)).length}</Tabs.Trigger>
    {/each}
  </Tabs.List>

  <Tabs.Content tabindex={-1} value={show} class="text-[length:inherit]">
    {#each shown as card (card.key)}
      {@const translation = asks[keyOf('translate', card.key, card.stand)]}
      {@const tr = readerOf(translation)}
      <WaitingCard {card} {tr} {translation} ontranslate={until !== undefined ? () => translate(card) : undefined}
        chatOf={(kind) => asks[keyOf(kind, card.key, '')]} onchat={(kind) => void ask(kind, card.key, '', '')} {now} open={open === card.key} ontoggle={() => (chosen = open === card.key ? null : card.key)}
        decide={until !== undefined && marks[card.key] ? form : undefined} />
      {#snippet form()}
        {@const last = lastOn(card.key)}
        {@const isOver = !!isMovedSince(last, listedAt)}
        <DecideForm {card} bind:marks={marks[card.key]!} bind:typed={() => typed[card.key] ?? '', (v) => (typed[card.key] = v)}
          {last} {isOver} blocked={isOnItsWay(last) || isOver} onexecute={() => execute(card)}
          {tr} explained={(note) => asks[keyOf('explain', card.key, note)]} onexplain={(note) => explain(card, note)} />
      {/snippet}
    {:else}
      {#if readAt}<p class="text-muted-foreground px-4 py-12 text-center">{cards.length === 0 ? 'Nothing waits for you.' : 'Nothing of this kind.'}</p>{:else if !error}<p class="text-muted-foreground px-4 py-12 text-center">Loading…</p>{/if}
    {/each}
  </Tabs.Content>
  </Tabs.Root>
  {/if}
</div>
