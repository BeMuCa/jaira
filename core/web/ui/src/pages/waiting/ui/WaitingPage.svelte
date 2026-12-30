<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import type { OpenQuestion } from '@/entities/message';
  import { newId, sign, usePhone, type PhoneInfo } from '@/entities/phone';
  import type { Project } from '@/entities/project';
  import { live, onChange } from '@/entities/sync';
  import { closeQuestions, CloseSeveral, fetchQuestions } from '@/features/close-questions';
  import { AwayPanel } from '@/features/set-away';
  import { Refused } from '@/shared/api';
  import { choose, lang, words, type Lang } from '@/shared/lang';
  import { clock } from '@/shared/lib';
  import { fetchAnswers, sendAsk, sendDecision } from '../api/phone';
  import { fetchSummary } from '../api/summary';
  import { fetchWaiting } from '../api/waiting';
  import { fetchWorkers } from '../api/workers';
  import { answered, askedMessage, askPayload, inReach, keyOf, labelsOf, lookPayload, ofKey, readerOf, settled, stepText, unsent, type Answer, type Asked, type Kind } from '../model/ask';
  import { carried, decidedMessage, isCockpitGone, isLeftSilent, isMovedSince, isOnItsWay, marksOf, outcomeOf, payloadOf, type Marked } from '../model/decide';
  import { listFailed, messageOf } from '../model/message';
  import { isFresh, isView, withAnswer, type OverviewKind, type Stands, type Tab, VIEWS } from '../model/overview';
  import { reasonOn, translationOf, type Prepared } from '../model/prepared';
  import { draftOf, leftOver, NO_TICKET, questionKey, questionsIn, recordIn, replyText, stillOpen, type Draft, type Question } from '../model/question';
  import type { Summary } from '../model/summary';
  import { visit, type Seen } from '../model/visit';
  import { cardsOf, passes, type Card, type Show } from '../model/waiting';
  import type { Workers } from '../model/workers';
  import { Button } from '@/shared/ui/button';
  import * as Tabs from '@/shared/ui/tabs';
  import DecideForm from './DecideForm.svelte';
  import MessageCard from './MessageCard.svelte';
  import OverviewView from './OverviewView.svelte';
  import PhoneBar from './PhoneBar.svelte';
  import QuestionCard from './QuestionCard.svelte';
  import SummaryView from './SummaryView.svelte';
  import WaitingCard from './WaitingCard.svelte';
  import WorkersView from './WorkersView.svelte';

  // isOverview: the cockpit's Overview, under #overview: a bookmark opens it,
  // and Back leaves it. oncounted hears how many tickets the list holds
  // and whether all of it was read.
  let { project, isOverview, oncounted }: { project: Project; isOverview: boolean; oncounted: (counted: { n: number; isWhole: boolean }) => void } = $props();

  const REFRESH_MS = 60_000;
  // While a decision is on its way, what became of it is asked for sooner.
  const DECIDED_MS = 1_500;
  const DECIDED_SHOWN = 5;
  const tabs = $derived<[Show, string][]>([['all', words().all], ['acceptance', words().acceptance], ['questions', words().questions]]);
  const LANGUAGES: [Lang, string][] = [['en', 'English'], ['de', 'Deutsch'], ['ru', 'Русский']];

  let cards = $state<Card[]>([]);
  let me = $state('');
  let problems = $state<string[]>([]);
  let error = $state('');
  // Why the command last failed to fetch: the list is then only as new as
  // this clone, however often it is read.
  const fetchError = $derived(live.sync.fetch_error ?? '');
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
      const [answer] = await Promise.all([fetchWaiting(), readPhone()]);
      if (n !== loads) return;
      // The open card stays the open one: another sliding into its place would
      // sit under a finger on its way to Execute.
      if (open !== undefined) chosen = open;
      cards = cardsOf(answer);
      oncounted({ n: cards.length, isWhole: answer.problems.length === 0 });
      listedAt = from + phone.ahead;
      for (const c of cards) marks[c.key] = carried(marks[c.key], c, open === c.key || !!typed[c.key]?.trim());
      // Marks and words stay through a refusal and a change, and go with the ticket.
      for (const key of Object.keys(marks)) if (!cards.some((c) => c.key === key)) { delete marks[key]; delete typed[key]; }
      me = answer.me;
      problems = answer.problems;
      readAt = new Date().toISOString();
      error = '';
    } catch (e) {
      if (n === loads) { error = (e as Error).message; isAnswer = e instanceof Refused; }
    }
    now = Date.now();
    // Not behind a locked screen: nobody would fetch the answer.
    if (until !== undefined && document.visibilityState === 'visible') {
      await Promise.all([readRecords(), readSummary()]);
    }
  }

  // Deciding on this device.
  const phone = usePhone();
  const until = $derived(phone.until);
  // When the list on screen was asked for, on the computer's clock.
  let listedAt = $state(0);
  let marks = $state<Record<string, Marked>>({});
  let typed = $state<Record<string, string>>({});
  // What was sent about a ticket and when, until it is known what became of it.
  const sent: Record<string, { at: number; typed: string }> = {};

  const decided = $derived([...(phone.info?.decisions ?? [])].reverse());
  const lastOn = (key: string) => decided.find((d) => d.ticket === key);

  async function loadPhone() {
    const info = await phone.load();
    if (!info) return;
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

  async function readSession() {
    const o = await phone.read();
    // What the cockpit answered is read only while the page is unlocked.
    if (!o) { asks = {}; questions = undefined; records = []; recordsError = ''; closeError = ''; sentAnswers = {}; prepared = {}; stands = {}; hasLast = false; summary = undefined; workers = undefined; }
    return o;
  }

  async function lock() {
    try {
      await phone.lock();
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
    const was = { at: phone.here(), typed: typed[card.key] ?? '' };
    const payload = payloadOf(card, m, was.typed, newId(), was.at);
    const o = await readSession();
    if (!o) {
      void readPhone();
      throw new Refused('The page is locked; unlock it and press the button again.', 'locked');
    }
    try {
      await sendDecision(await sign(o, 'decision', project.key, payload));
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
    const a: Asked = { id: newId(), kind, at: seconds(), isSent: false, state: 'asking', answer: '' };
    asks[key] = a;
    let next: Asked;
    try {
      const o = await readSession();
      if (!o) { isLockedOut = kind !== 'questions' && kind !== 'prepared' && !isView(kind); return; }
      await sendAsk(await sign(o, 'ask', project.key, askPayload(kind, ticket, text, a.id, phone.here(), isView(kind) && of === '')));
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

  // The same questions as jaira web reads them from their records, with those no
  // cockpit lists any more: what Close works on.
  let records = $state.raw<OpenQuestion[]>([]);
  let recordsError = $state('');
  // The files of what was closed here, until its record is open again.
  let closedHere = $state.raw<string[]>([]);
  const listed = $derived(questions && stillOpen(questions, closedHere));
  let recordReads = 0;
  async function readRecords() {
    if (isOverview) return;
    const n = ++recordReads;
    try {
      const o = await readSession();
      if (!o) return;
      const got = await fetchQuestions({ open: o, id: '', at: phone.here() });
      // As for the Summary, nor over what was closed meanwhile.
      if (n !== recordReads || until === undefined) return;
      records = got.questions;
      recordsError = got.problem;
      closedHere = closedHere.filter((file) => !records.some((r) => r.file === file));
    } catch (e) {
      if (n === recordReads) recordsError = (e as Error).message;
    }
  }
  $effect(() => {
    if (until !== undefined && !isOverview) untrack(() => void readRecords());
  });

  let isClosing = $state(false);
  let closeError = $state('');
  async function close(all: OpenQuestion[]) {
    if (isClosing) return;
    isClosing = true;
    closeError = '';
    try {
      const o = await readSession();
      if (!o) { isLockedOut = true; return; }
      const { problems: left } = await closeQuestions(all, { open: o, id: newId(), at: phone.here() });
      recordReads++;
      // Which ones were not is in words alone: the records say it below.
      if (left.length === 0) {
        const files = all.map((q) => q.file);
        for (const q of questions ?? []) if (recordIn(q, all)) drafts[questionKey(q)] = draftOf(q);
        closedHere = [...closedHere, ...files];
        records = records.filter((r) => !files.includes(r.file));
      } else closeError = left.join('\n');
    } catch (e) {
      closeError = (e as Error).message;
    } finally {
      isClosing = false;
    }
    await readRecords();
    void askQuestions();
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
    if (at === undefined || !isFresh(at, now + phone.ahead * 1000)) readView(kind);
  }

  // The Summary, read while it is on screen: a look at it is a visit, and what
  // came since the one before is marked.
  let summary = $state.raw<Summary>();
  let summaryError = $state('');
  let before = $state.raw<Seen>();
  // The tab of the Overview on screen.
  let tab = $state<Tab>();
  const isSummaryShown = $derived(tab === 'summary');
  let summaryReads = 0;
  async function readSummary() {
    if (!isOverview || !isSummaryShown) return;
    const n = ++summaryReads;
    try {
      const o = await readSession();
      if (!o) return;
      const got = await fetchSummary(await sign(o, 'look', project.key, lookPayload([], phone.here())));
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

  // The workers everywhere, read while their tab is on screen.
  let workers = $state.raw<Workers>();
  let workersError = $state('');
  let workerReads = 0;
  async function readWorkers() {
    if (!isOverview || tab !== 'workers') return;
    const n = ++workerReads;
    try {
      const o = await readSession();
      if (!o) return;
      const got = await fetchWorkers(await sign(o, 'look', project.key, lookPayload([], phone.here())));
      // As for the Summary.
      if (n !== workerReads || until === undefined) return;
      workers = got;
      workersError = '';
      now = Date.now();
    } catch (e) {
      if (n === workerReads) workersError = (e as Error).message;
    }
  }
  $effect(() => {
    if (until !== undefined && isOverview && tab === 'workers') untrack(() => void readWorkers());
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
        got = (await fetchAnswers(await sign(o, 'look', project.key, lookPayload(open.map(([, a]) => a.id), phone.here(), last)))).answers;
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
      if (document.visibilityState !== 'visible') return;
      await readPhone();
      if (!decided.some(isOnItsWay)) { void load(); beat(); }
    }, DECIDED_MS);
    return () => clearInterval(t);
  });

  onChange(load);
  // What no change on the board tells of: the cockpit and the workers.
  function beat() {
    if (document.visibilityState !== 'visible' || until === undefined) return;
    askAhead();
    void readWorkers();
  }

  onMount(() => {
    void load();
    const t = setInterval(beat, REFRESH_MS);
    // A phone stops the timer while the page is in the background.
    const back = () => {
      if (document.visibilityState !== 'visible') return;
      for (const [key, a] of Object.entries(asks)) if (a.state === 'asking') asks[key] = inReach(a);
      // A view is only read: asked for again rather than given up.
      for (const [key, a] of Object.entries(asks)) if (isView(a.kind) && a.state === 'asking') { delete asks[key]; readView(a.kind, beforeOf(key)); }
      // What was asked before the screen went dark is too old for a cockpit.
      for (const key of [QUESTIONS, PREPARED]) if (asks[key]?.state === 'asking') delete asks[key];
      // The list comes with the connection.
      beat();
    };
    document.addEventListener('visibilitychange', back);
    return () => {
      clearInterval(t);
      document.removeEventListener('visibilitychange', back);
    };
  });
</script>

<div class="mx-auto max-w-3xl">
  <div class="flex flex-wrap items-center justify-between gap-2">
    <h1>{isOverview ? 'Overview' : 'Waiting for me'}</h1>
    <select class="bg-background touch:min-h-11 h-9 rounded-lg border px-2 text-sm" aria-label={words().language} value={lang()} onchange={(e) => choose(e.currentTarget.value as Lang)}>
      {#each LANGUAGES as [value, name] (value)}<option {value}>{name}</option>{/each}
    </select>
  </div>
  {#if readAt && !isOverview}<p class="text-muted-foreground">{me} · read {clock(readAt)}</p>{/if}
  {#if error}
    <MessageCard message={listFailed(error, isAnswer, !!readAt, new Date(now).toISOString())} isAlert />
  {/if}
  {#if fetchError && !isOverview}
    <MessageCard message={messageOf({ kind: 'remoteGone' }, `The remote was not reached, so what others wrote since is missing here: ${fetchError}`)} isAlert />
  {/if}
  {#if problems.length > 0 && !isOverview}<MessageCard message={messageOf({ kind: 'incomplete' }, ['This list may be incomplete:', ...problems].join('\n'))} isAlert />{/if}

  {#if phoneError}<MessageCard message={messageOf({ kind: 'cannotDecide' }, `Deciding on this device does not work right now: ${phoneError}`)} isAlert />{/if}
  {#if phone.info}
    <PhoneBar project={project.name} info={phone.info} {until} isReady={phone.isReady} onunlock={phone.unlock} onlock={lock} onregistered={readPhone} />
    {#each isOverview ? [] : decided.slice(0, DECIDED_SHOWN) as d (d.ticket + d.received)}
      <MessageCard message={decidedMessage(d, isCockpitGone(phone.info), project.name, cards.find((c) => c.key === d.ticket)?.round)} />
      {#if until !== undefined && isLeftSilent(d, lastOn(d.ticket), cards.some((c) => c.key === d.ticket))}
        {@const goesOn = asks[keyOf('continue-here', d.ticket, d.received)]}
        {#if goesOn && goesOn.state !== 'asking'}<MessageCard message={askedMessage(goesOn, d.ticket.slice(-6))} />{/if}
        {#if goesOn?.state !== 'done'}
          <Button variant="outline" disabled={goesOn?.state === 'asking'} onclick={() => void ask('continue-here', d.ticket, d.received, '')}>{goesOn?.state === 'asking' ? stepText(goesOn, words().starting, words()) : labelsOf(words()).goOnHere}</Button>
        {/if}
      {/if}
    {/each}
  {/if}

  {#if isOverview}
    <AwayPanel isUnlocked={until !== undefined} />
    {#if until !== undefined}
      <OverviewView {stands} now={now + phone.ahead * 1000} askOf={(kind, before) => asks[viewKey(kind, before)]} onread={readView} onopen={openView} ontab={(shown) => (tab = shown)}>
        {#snippet summaryTab()}<SummaryView {summary} tickets={readAt ? cards : undefined} unread={problems} now={now + phone.ahead * 1000} {before} error={summaryError} />{/snippet}
        {#snippet workersTab()}<WorkersView all={workers} now={now + phone.ahead * 1000} error={workersError} />{/snippet}
      </OverviewView>
    {:else if phone.info}<p class="text-muted-foreground px-4 py-12 text-center">Unlock the page to see what runs on the computer.</p>
    {:else if readAt}<p class="text-muted-foreground px-4 py-12 text-center">The Overview is shown only on a registered device, under the name jaira web was given with --allow-host.</p>{/if}
  {:else}
  {#if isLockedOut}<MessageCard message={messageOf({ kind: 'locked' }, 'Nothing was sent: the page is locked. Unlock it and press again; what you typed is kept.')} isAlert />{/if}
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
      {:else if listed === undefined}<p class="text-muted-foreground">Asking the cockpit for the open questions of the chats…</p>
      {:else if listed.length === 0}<p class="text-muted-foreground">{records.length === 0 ? 'No question from the chats is open.' : 'The cockpit lists no open question. Those still on record can be closed here:'}</p>{/if}
      {#if closeError}<p class="text-destructive my-2 whitespace-pre-line" role="alert">Not closed: {closeError}</p>{/if}
      {#if recordsError}<p class="text-destructive my-2" role="alert">Not every question can be closed here: {recordsError}</p>{/if}
      {#if records.length > 0}<div class="my-3"><CloseSeveral questions={records} now={now + phone.ahead * 1000} isBusy={isClosing} onclose={close} /></div>{/if}
      {#each listed ?? [] as q (questionKey(q))}
        <QuestionCard question={q} record={recordIn(q, records)} {isClosing} onclose={(r) => close([r])} {now} asked={asks[answerKey(q)]} bind:draft={drafts[questionKey(q)]!} onsend={(answer) => send(q, answer)} />
      {/each}
    </section>
  {/if}

  <Tabs.Root bind:value={() => show, (v) => { show = v as Show; chosen = undefined; }} class="mt-4 gap-3">
  <Tabs.List aria-label="Filter" class="w-full">
    {#each tabs as [key, label] (key)}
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
