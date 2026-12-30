import { atom, read, update } from 'claude-code'
import type { ElementTable, EngineInterface, PromptSubmitInput, PromptSubmitResult, Register } from 'claude-code'
import type { BoardView, CacheState, Presence, ThreadTally } from '../types'
import {
  acceptTreeFor, asksOfTicket, type Board, type Boards, boardArgs, errorOf, inLogbook, type Missing, withBoard, type Asks, questionsOf, runningOf, branchesFor, carrierFor, type Carrier, commitNaming, defaultBranchOf, remoteFor, type Forge, newWorktreeFor, worktreeOfBranch, pendingOf, ticketsNamed, originOf, hasPullRequest, onHost, repoViewCommand, targetRepoOf,
  aliveIn, diedOf, ticketsIn, explanationNotes, explanationOf, huntOf, isOlder, lightOf, lanesOf, MIN_JAIRA, otherBoardsOf, owedOf, STALLED_MS, stalledOf, isWaitingNoted, WAITS_MS, unblockedBy, pullRequestsCommand, stepAfterAccept, type StepAfterAccept, groupsOf, hasRunOut, KILLS_SCRIPT, killsOf, type Kills, noteOf, whoOf, mainRepoOf, otherRefusal, ownTreeFor, questionChoices, diskOf, snapshotOf, versionOf, withoutWarnings, upwards, worktreeFor,
  offeredRelease, parse, upgradeCheckOf, lanesBetween, prWhenOf, pullRequestsIn, pullRequestsOf, sameAddress,
  clipLines, commitsOf, titleOf, createdHandle, DIFF_LINES, notePaths, decisionLines, executionOf, chosenItems, decisionWaits, phoneAskOf, phoneDecisionOf, type PhoneAsk, type PhoneDecision, waitsForAnswer, oneLine, decisionsOf, followTitle, gapItems, answered, isSeenLimit, markNew, returnedOf, turnOf, languageOf, NOTE_MARK, reasonOf, reasonPrompt, releaseLines, rephrasedOf, seenItemsOf, seenProof, seenToTick, type SeenItem, standOf, storyOf, translatePrompt,
  IN_TURN, type Action, type Agent, type Reached, type GapItem, type Hunt, type HuntState, type Returned, type Story, type NoteClass, type Option, type Waiting, WORKING,
} from './board.ts'
import { cacheView, DEFAULT_NUDGES, dollars, guard, isPersonsPrompt, nudgeDue, ttlMs, windowsUsed } from './cache.ts'
import { digest, reportLine, statusLineOf, ticketOf } from './digest.ts'
import {
  agentName, AGENT_ORIGINS, asideOf, capped, clipReport, fitTranslations, heldLabel, heldOf, DIGESTED, isAgentReport, isAside, isUnread, isUnscoped, keyOf, listReports, NOTIFICATION,
  ALL_REPORTS, projectKeys, reportArgs, reportId, REPORTS_SHOWN, reportsIn, reportTickets, reportTranslatePrompt, rewriteRow, showReport, stamp, ticketOfKey, TICKETS, VIEW_START, type Report, type Reports, type ViewAt,
} from './filter.ts'
import { awayWhere, returnWords } from './return-words.ts'
import { AT_COMPUTER, BY_PERSON, isWriting, leaveOf, presenceOf, returnOf, SILENT_MS } from './presence.ts'
import { type Repeated, intervalsOf, RUNS_FILE, runsWith } from './intervals.ts'
import { handedOf, isTeamleadStart, mailLine, orderLine, TEAMLEAD_SKILL } from './mail.ts'
import { body, peerAddress, peerName, peerText, source } from './frame.ts'
import { add, appended, emptyTotals, row, rowsOf, type Totals } from './metrics.ts'
import { COLORS, cycled, HATS, NO_FILTER, overviewOf, pickOf, prsOf, stoneOf, workerKey, workersOf, type Overview } from './overview.ts'
import { cpuOf, inTurn, lookOf, progressWords, type Run, runOf, RUNS_SCRIPT, type RunsLook, toHear, waitingAgents, standing, type Watch, withRun } from './progress.ts'
import { bandRows, handlesIn, isDocument, missingOf, talkedOf, talkWords, type Talked } from './talk.ts'
import { HAIKU, HAIKU_ANSWER_TOKENS, HAIKU_RULES, HAIKU_TIMEOUT_MS, fitsHaiku, haikuPrompt, isFiled, isHaikuOn, isMeasured } from './haiku.ts'
import { drawOverview, headRow, type OverviewTab } from './overview-pane.tsx'
import {
  acceptedMessage, backMessage, carrierOf, carrierTab, chooseWorker, claudeIn, DEFAULT_CONTEXT_SHARE, workerStands, isExpired, RECORD_PREFIX, selfLine, startOf, tabsOf, ticketAt,
  workerLines, type Who, type Role, type SessionRecord, type Tab,
} from './sessions.ts'
import { executeRefusal, fieldTexts, filterWords, type Lost, overviewWords, t } from './texts.ts'
import { kindOf, kindOfPress, type Outcome, ROUTE } from './triage.ts'
import { HEADS, type HeadKind, type Note, NOTES, type NoteKind, type Outcome as PhoneOutcome } from './phone-words.ts'
import { reportRows, theirRows, workerRows, type OverviewKind, type Views } from './phone-overview.ts'
import { answerNote, askOfRecord, boardAnswersIn, chosen, dialogAnswers, dialogQuestions, isAsShown, isRecordedAt, listedAsks, openLine, phoneReplyOf, questionsIn, readsAs, recordOf, type BoardAnswer, type Written } from './asks.ts'
import { answer as answerThread, answeredBy, answeredLate, answerLine, askKey, askTexts, asksOf, asksTranslatePrompt, classifyPrompt, file, filed, isSame, listThreads, moved, parseFiling, recent, seenBy, settled, tally, titled, untitled, watched, whenOf, type Ask, type Settled, type Thread } from './threads.ts'

// The engine follows `$` only into functions declared in this same file, and
// a module hooks each event once: so every call on `$` is here, one hook per
// event, and the other files are rules and words that take plain values.
//
// The parts: the noise filter (an agent's interim report held back, a long
// one shortened, /cockpit report);
// the band above the prompt (tickets waiting for a person with Accept / Give
// back / Explain / Discuss, context and cache, conversation threads); the
// cache guard; the status line; the Overview and its Reports tab; the message
// pane for an error or an explanation; metrics per session. Whatever needs a board — a
// .jaira/ and jaira on PATH — stays out of sight without one; the rest works
// in any project.
//
// A session that carries a ticket — a worker, a lane, the dispatcher, started
// by the line spawn.sh types — is an agent's, not a person's: there the mod
// writes the session record Give back reads and its metrics, and nothing
// else. An instruction to it arrives as it was written, and it has no band,
// no status line, no threads and no cache guard.

const boardAtom = atom({ plugin: 'jaira-cockpit', key: 'board' } as const, null)
const cacheAtom = atom({ plugin: 'jaira-cockpit', key: 'cache' } as const, { tokens: 0, lastAnswerAt: null, ttl: 0 })
const threadsAtom = atom({ plugin: 'jaira-cockpit', key: 'threads' } as const, { questions: 0, stale: 0 })
const asksAtom = atom({ plugin: 'jaira-cockpit', key: 'asks' } as const, [])
const askedAtom = atom({ plugin: 'jaira-cockpit', key: 'asked' } as const, [])
const asksShownAtom = atom({ plugin: 'jaira-cockpit', key: 'asksShown' } as const, { on: false, busy: false, texts: {} })
const givingAtom = atom({ plugin: 'jaira-cockpit', key: 'giving' } as const, null)
const choosingAtom = atom({ plugin: 'jaira-cockpit', key: 'choosing' } as const, null)
const seenAtom = atom({ plugin: 'jaira-cockpit', key: 'seen' } as const, null)
const runsAtom = atom({ plugin: 'jaira-cockpit', key: 'runs' } as const, {})
const talkAtom = atom({ plugin: 'jaira-cockpit', key: 'talk' } as const, { prompt: [], answer: [], rows: [] })
const talkOpenAtom = atom({ plugin: 'jaira-cockpit', key: 'talkOpen' } as const, false)
const paneAtom = atom({ plugin: 'jaira-cockpit', key: 'paneTicket' } as const, null)
const reportsViewAtom = atom({ plugin: 'jaira-cockpit', key: 'reportsView' } as const, { ...VIEW_START, fresh: [], drawn: 0 })
const reportsShownAtom = atom({ plugin: 'jaira-cockpit', key: 'reportsShown' } as const, { on: false, busy: false, failed: 0 })
const minuteAtom = atom({ plugin: 'jaira-cockpit', key: 'minute' } as const, 0)
const unreadReportsAtom = atom({ plugin: 'jaira-cockpit', key: 'unreadReports' } as const, 0)
const heldAtom = atom({ plugin: 'jaira-cockpit', key: 'held' } as const, [])
const noticeAtom = atom({ plugin: 'jaira-cockpit', key: 'notice' } as const, null)
const noticeOfAtom = atom({ plugin: 'jaira-cockpit', key: 'noticeOf' } as const, null)
const messageAtom = atom({ plugin: 'jaira-cockpit', key: 'message' } as const, null)
const explainedAtom = atom({ plugin: 'jaira-cockpit', key: 'explained' } as const, {})
const decidedAtom = atom({ plugin: 'jaira-cockpit', key: 'decided' } as const, {})
const storyAtom = atom({ plugin: 'jaira-cockpit', key: 'story' } as const, null)
const typedAtom = atom({ plugin: 'jaira-cockpit', key: 'typed' } as const, '')
const refusalAtom = atom({ plugin: 'jaira-cockpit', key: 'refusal' } as const, null)
const reasonsAtom = atom({ plugin: 'jaira-cockpit', key: 'reasons' } as const, {})
const rephrasedAtom = atom({ plugin: 'jaira-cockpit', key: 'rephrased' } as const, {})
const translatingAtom = atom({ plugin: 'jaira-cockpit', key: 'translating' } as const, null)
const huntsAtom = atom({ plugin: 'jaira-cockpit', key: 'hunts' } as const, {})
const explainingAtom = atom({ plugin: 'jaira-cockpit', key: 'explaining' } as const, null)
const answeringAtom = atom({ plugin: 'jaira-cockpit', key: 'answering' } as const, null)
const usedAtom = atom({ plugin: 'jaira-cockpit', key: 'used' } as const, '')
const expandedAtom = atom({ plugin: 'jaira-cockpit', key: 'expanded' } as const, false)
const theirsOpenAtom = atom({ plugin: 'jaira-cockpit', key: 'theirsOpen' } as const, false)
const busyAtom = atom({ plugin: 'jaira-cockpit', key: 'busy' } as const, {})
const overviewAtom = atom({ plugin: 'jaira-cockpit', key: 'overview' } as const, null)
const overviewPrsAtom = atom({ plugin: 'jaira-cockpit', key: 'overviewPrs' } as const, null)
const overviewReadingAtom = atom({ plugin: 'jaira-cockpit', key: 'overviewReading' } as const, false)
const overviewTabAtom = atom({ plugin: 'jaira-cockpit', key: 'overviewTab' } as const, 'queue')
const overviewFoldedAtom = atom({ plugin: 'jaira-cockpit', key: 'overviewFolded' } as const, {})
const overviewPeopleAtom = atom({ plugin: 'jaira-cockpit', key: 'overviewPeopleFilter' } as const, NO_FILTER)
const overviewLanesAtom = atom({ plugin: 'jaira-cockpit', key: 'overviewLanesFilter' } as const, NO_FILTER)
const overviewKindsAtom = atom({ plugin: 'jaira-cockpit', key: 'overviewKindsFilter' } as const, NO_FILTER)
const releaseAtom = atom({ plugin: 'jaira-cockpit', key: 'release' } as const, null)
const upgradeAtom = atom({ plugin: 'jaira-cockpit', key: 'upgrade' } as const, null)
const workersAtom = atom({ plugin: 'jaira-cockpit', key: 'workers' } as const, null)
const workersMissingAtom = atom({ plugin: 'jaira-cockpit', key: 'workersMissing' } as const, [])
const workersUnlistedAtom = atom({ plugin: 'jaira-cockpit', key: 'workersUnlisted' } as const, null)
const workersSinceAtom = atom({ plugin: 'jaira-cockpit', key: 'workersSince' } as const, {})
const workersReportsAtom = atom({ plugin: 'jaira-cockpit', key: 'workersReports' } as const, {})
const workersFellAtom = atom({ plugin: 'jaira-cockpit', key: 'workersFell' } as const, -1)
const workersColorsAtom = atom({ plugin: 'jaira-cockpit', key: 'workersColors' } as const, {})
const workersHatsAtom = atom({ plugin: 'jaira-cockpit', key: 'workersHats' } as const, {})
const workersFrameAtom = atom({ plugin: 'jaira-cockpit', key: 'workersFrame' } as const, 0)

const presenceAtom = atom({ plugin: 'jaira-cockpit', key: 'presence' } as const, AT_COMPUTER)

const MESSAGE = 'cockpit-message'
const ACCEPTANCE = 'cockpit-acceptance'
const EXPLANATION = 'cockpit-explanation'
// The Acceptance pane's light in the theme's colours.
const LIGHT_COLOUR = { green: 'success', yellow: 'warning', red: 'error' } as const
const ANSWER = 'cockpit-answer'
const OVERVIEW = 'cockpit-overview'
const ASKS = 'cockpit-asks'
const UPGRADE = 'cockpit-upgrade'
// The store key of the release the person dismissed: kept across sessions,
// so that release is never offered again, and a newer one is.
const DISMISSED_RELEASE = 'dismissed-release'
// The release row's key among the pressed rows: Update and the yes in its
// pane lock it as a ticket's buttons lock its row.
const RELEASE = 'release'
const BAND_TICKETS = 3
// How long a pressed row stays locked when its action has not ended by then.
const BUSY_MS = 20_000
// The Workers tab's frame: the figures hammer each frame, and the board is
// read again every READ_FRAMES, so an agent that came or went shows without
// a reopening.
const FRAME_MS = 250
const READ_FRAMES = 20
// The Overview pane's own rows, beside the Workers tab's picture: its head,
// the tabs and Close on one line.
const OVERVIEW_ROWS = 1
// Between the parts of a line: the band's one separator.
const SEP = ' | '
// The Acceptance pane's block rule, longer than any pane is wide and cut at
// its edge, and the bar before each head field (MK8HD2).
const RULE = '─'.repeat(240)
const BAR = '┃ '
// A pane left with nothing to show (its ticket gone from the board, its state
// cleared) keeps its head: [ Close ] closes it as in every other state.
const nothingPane = ({ Box, Button, Text }: Pick<ElementTable, 'Box' | 'Button' | 'Text'>, head: string, close: { key: string; onPress: () => void }) => (
  <Box flexDirection="column">{headRow({ Box, Button }, head, { ...close, label: t.close })}<Text dimColor>{t.paneNothing}</Text></Box>
)

// ── what this module keeps between events (a reload starts it over) ──────

// The board this session's directory belongs to: undefined until looked
// for, null when there is none.
let board: { dir: string; repo: string } | null | undefined
// Who the person in this session is, by `jaira whoami`: their name and
// aliases; undefined until asked, and when jaira could not say.
let me: string[] | undefined
let askingMe: Promise<void> | undefined
// The jaira on PATH, by `jaira --version`: read once a session and again
// after an update from the band; undefined for a dev build.
let installed: string | undefined
// The ticket this session carries, read off the line that started it.
let carrying: { ticket: string; role: Role; lane: string } | undefined
let lastAnswerAt: number | undefined
// Whether a line of the cockpit's own woke the session since its last answer:
// one is enough to keep its cache warm. And the wakes sent for the cache alone
// since a turn of any other kind, with whether the next turn to end is one.
let woken = false
let nudges = 0
let nudging = false
let startedAt = 0
let totals: Totals = emptyTotals()
let turn = 0
// The person's message of the turn running, for the threads.
// saw: the threads as they stood when it was sent - a question asked later
// is none it can answer.
let personSaid: { text: string; saw: Thread[] } | undefined
// The project's list as last read or written, as this session sees it
// (seenBy), and the questions settled in the last 24 hours, kept with it.
let threads: Thread[] = []
let done: Ask[] = []
// The open questions as the model was last told them ('' for none), and the
// session it was told in: /clear starts another one without a session.start.
let toldAsks = { session: '', line: '' }
// Whether the model of that session was told that the person is not at the
// computer; what `jaira back` said of an absence until the model has it; and when
// the person last wrote here.
let toldAway = ''
let returning = ''
let wroteAt: number | undefined
// The Explain and Discuss chats this session opened, by their tab's label
// (`<id>/explain`), with when: the tab goes once the chat has done its part.
// copy is the ticket file pulled into the main checkout for the chat
// (ticketHere), which the chat removes itself as its last step; a minute
// after the chat is done (doneAt) the band names it if it is still there.
const chats = new Map<string, { since: number; copy?: string; doneAt?: number }>()
const COPY_CHECK_MS = 60_000
// The Workers tab's frames, running while it is open and shown, and the
// board the Overview was opened on.
let frames: { cancel: () => void } | undefined
let overviewDir: string | undefined
// Whether the Overview pane is on screen: placed by its open, until it closes.
let overviewOpen = false
// Whether the forge is being asked for the open pull requests right now, and
// when it last was: it is asked when the Overview opens and, while it stays
// open, every cockpit-pull-requests - beside the board, never before it.
let readingPrs: Promise<void> | undefined
let prsReadAt = 0
// Whether the Workers tab is reading the board right now: a read that takes
// longer than READ_FRAMES is not started a second time beside it.
let reading: Promise<WorkersRead> | undefined
// What a read of the Workers tab went by; undefined where no board was read.
type WorkersRead = { boards: Board[]; tabs: Tab[] | undefined; unlisted: string | undefined } | undefined
// When reap.sh last ran from here: it asks the forge about every ticket that
// has a tab, so it runs at most every cockpit-cleanup, not with each refresh.
let reapedAt: number | undefined
// What refreshBoard last read, for wakeForStalled: each board's lanes and
// tickets as jaira printed them, and the Herdr tabs.
// isWhole: no board was left out for a read that failed. at, asked: when it
// was taken, and which questions were marked as told by then - what came after
// it, it says nothing about.
let lastLook: { boards: Board[]; isWhole: boolean; tabs: Tab[]; listed: boolean; bin: string | undefined; kills: { before: Kills; after: Kills } | undefined; at: number; asked: string[] } | undefined
// The look wakeForDied judged last, as judged below.
let judgedAlive: typeof lastLook
// The look wakeForQuestions judged last: where the board is no longer read, an
// old one says nothing new about what is still asked.
let judged: typeof lastLook
const STALLED_PREFIX = 'stalled:'
// How each waiting subagent of this session stood at the last look, by its id.
let watches = new Map<string, Watch>()
let isWatching = false
const ALIVE_PREFIX = 'alive:'
const DIED_PREFIX = 'died:'
const ASKED_PREFIX = 'asked:'
const TEAMLEAD_PREFIX = 'teamlead:'
// Whether everything jaira gave this session was heard here: not at its start, nor after
// an answer or a wake that failed. Then jaira is asked for what it has not read again.
let isMailHeard = false
let isAskingMail = false
// The messages this session was woken for, or will be once it is idle.
let mailTold = { session: '', keys: new Set<string>() }
// Questions seen on the board and not told yet, and since when: the worker
// that set one is given a moment to send it.
const unasked = new Map<string, { question: string; since: number }>()
const ASK_GRACE_MS = 2 * 60_000

// ── shared helpers ───────────────────────────────────────────────────────

// The project a report belongs to: the repository's main working tree, so
// every worktree of one repository shares its reports; else the directory.
async function project($: EngineInterface): Promise<string> {
  try {
    const repo = await $.session.repo()
    if (repo !== null) return repo.root
  } catch {}
  try {
    return await $.session.cwd()
  } catch {
    return ''
  }
}

// The session's whole id, which $.session.send takes; undefined where unread.
async function fullId($: EngineInterface): Promise<string | undefined> {
  try {
    return (await $.session.id()) || undefined
  } catch {
    return undefined
  }
}

const sessionId = async ($: EngineInterface): Promise<string> => (await fullId($))?.slice(0, 8) ?? ''

// Whether this session carries a ticket. The line that started it comes once;
// a reload of the mod — a new install, a hot reload — starts the module over,
// so what that line said is kept in the store under the session's id and
// read back once. Until that read worked the session counts as carrying one:
// taken for a person's, a worker would have its reports held back and be
// woken; a person's session only waits for the next look (J5PZMF).
const CARRYING_PREFIX = 'carrying:'
let carryingRead = false

async function carries($: EngineInterface): Promise<boolean> {
  if (!carryingRead) {
    try {
      const id = await sessionId($)
      if (id === '') return true
      const kept = (await $.store.get(CARRYING_PREFIX + id)) as typeof carrying
      if (carrying === undefined && kept !== undefined) carrying = kept
      carryingRead = true
    } catch {
      return true
    }
  }
  return carrying !== undefined
}

// Whether a start line sets what the session carries: the first one at
// once - what arrives for a worker must not find a person's session -, a later
// one for another ticket only when jaira shows that ticket ("/jaira-worker
// resume" names none), and one for the same ticket unless it is a single lane
// of what a worker carries whole.
async function isTakenUp($: EngineInterface, start: NonNullable<typeof carrying>): Promise<boolean> {
  const { ticket, role } = start
  if (carrying?.ticket === ticket) return role !== 'lane' || carrying.role === 'lane'
  return carrying === undefined || await isTicket($, await $.session.cwd(), ticket)
}

async function run($: EngineInterface, argv: string[], cwd: string, timeoutMs = 15_000, env?: Record<string, string>) {
  try {
    return await $.process.run(argv, { cwd, timeoutMs, ...(env === undefined ? {} : { env }) })
  } catch {
    return undefined
  }
}

// Native Windows often has no HOME, only USERPROFILE, and spells it with
// backslashes: forward ones are read alike by Windows and by Git Bash.
async function home($: EngineInterface): Promise<string> {
  return ((await $.env.get('HOME')) || (await $.env.get('USERPROFILE')) || '').replaceAll('\\', '/')
}

// Where jaira keeps the person's own files, as jaira finds it: JAIRA_HOME,
// else ~/.jaira.
async function jairaHome($: EngineInterface): Promise<string> {
  return (await $.env.get('JAIRA_HOME')) || `${await home($)}/.jaira`
}

// ── the noise filter ─────────────────────────────────────────────────────

// Every read-modify-write of the kept reports runs one after the other:
// keep() deletes a key before it sets it again, and a reader between the two
// sees nothing — a writer there writes that nothing back, and the reports are
// gone. Other processes sharing the store are beyond this lock.
let reportsLock: Promise<unknown> = Promise.resolve()
function locked<T>(work: () => Promise<T>): Promise<T> {
  const run = reportsLock.then(work, work)
  reportsLock = run.catch(() => undefined)
  return run
}

// Sets key and moves it to the end of the store's insertion order, so that the
// first keys are the ones heard from longest ago. Set before it is deleted: a
// store that refuses the new value then still holds the old one.
async function setLast($: EngineInterface, key: string, value: unknown): Promise<void> {
  await $.store.set(key, value)
  await $.store.delete(key)
  await $.store.set(key, value)
}

async function keep($: EngineInterface, ticket: string, report: Report): Promise<void> {
  await locked(async () => {
    const root = await project($)
    const key = keyOf(root, ticket)
    const before = await stored($, key)
    // By the time each came: one that waited for Haiku is kept after a later one.
    const older = before.findIndex(r => r.at <= report.at)
    const at = older < 0 ? before.length : older
    await setLast($, key, capped([...before.slice(0, at), { ...report, text: clipReport(report.text) }, ...before.slice(at)]))
    const tickets = projectKeys(await $.store.keys(), root)
    for (const old of tickets.slice(0, Math.max(0, tickets.length - TICKETS))) await $.store.delete(old)
  })
  if (overviewOpen) $.clock.after(0, () => void readShown($).then(() => refreshHeld($)))
}

// What becomes of an agent's message: `held` names its ticket, and the message
// is kept without reaching the conversation (triage.ts says which); `text` is
// what the conversation gets instead; neither, and it passes on as it came.
// Whatever names a ticket is kept. A held message is kept before it is taken
// away: where the store refuses it, this throws and the hook's .catch lets it
// through.
async function sorted($: EngineInterface, text: string, origin: string, agent?: string): Promise<{ held?: string; text?: string }> {
  if (DIGESTED.test(text)) return {}
  const report = (origin === 'task-notification' ? NOTIFICATION.exec(text)?.[0] : undefined) ?? text
  const said = peerText(report) ?? report
  // A peer's words are out of their frame: whatever frame they hold is a quote.
  const words = peerText(report) ?? body(report)
  // Without a status line it is the sender's own ticket: a worker writes about
  // others too, and the one it names most is often not its own (WNVF8M). Its
  // words decide only where the sender carries none that is known, and a
  // handle anywhere in its name where they name none either.
  const ticket = statusLineOf(said)?.ticket ?? await senderTicket($, report) ?? ticketOf(said) ?? ticketOf(peerName(report))
  if (ticket === undefined) return {}
  const row = { at: new Date().toISOString(), origin: source(report, origin, agent), session: await sessionId($), text: report }
  const follow = () => {
    const named = pullRequestsIn(said)
    if (named.length > 0) $.clock.after(0, () => void followNamed($, named, ticket))
  }
  const asks = await asksOn($, ticket)
  // A background task that ended is no worker reporting on its way.
  const kind = origin === 'task-notification' || asks === 'unread' ? 'needed' : kindOf(words, asks !== undefined)
  const by = kind === 'unclear' ? await filedBy($, words) : undefined
  if (by !== undefined || ROUTE[kind] === 'keep') {
    await keep($, ticket, { ...row, held: true, ...(by === undefined ? {} : { by }) })
    await refreshHeld($)
    follow()
    return { held: ticket }
  }
  const short = digest(said, words, ticket)
  // One that passes whole is kept too, for the ticket pane and the Workers tab;
  // the conversation has read it, so it is not news.
  await keep($, ticket, short === undefined ? { ...row, seen: true } : row)
  follow()
  if (typeof asks === 'object' && asks.question !== '') await mark($, await askedKey($, ticket), asks.question)
  // Where the ticket waits for somebody the message says so first, unless it
  // arrives whole and says it itself.
  const saysIt = typeof asks !== 'object' || (short === undefined && (asks.question !== '' ? oneLine(said).includes(asks.question) : kindOf(words) === 'needed'))
  if (saysIt) return short === undefined ? {} : { text: text.replace(said, () => short.line) }
  const { question, lane } = asks as Asks
  const line = short?.line ?? said
  // What the worker itself wrote after "needs you:" says more than the lane.
  const own = question === '' ? /^needs you: .*$/m.exec(line)?.[0] : undefined
  const rest = own === undefined ? line : line.replace(`${own}\n`, () => '')
  return { text: text.replace(said, () => `${own ?? t.asksFirst(ticket, { question, lane })}\n${rest}`) }
}

// Whether jaira shows this ticket; false also where it cannot say.
async function isTicket($: EngineInterface, dir: string, id: string): Promise<boolean> {
  return parse<{ handle?: string }>((await run($, ['jaira', 'show', id, '--json'], dir))?.stdout ?? '')?.handle === id
}

// The ticket the sending session carries, by the record it keeps about itself,
// where that is a ticket of this board. Otherwise nothing, and the words of the
// report decide: which other session sent it is not guessed at.
async function senderTicket($: EngineInterface, report: string): Promise<string | undefined> {
  const address = peerAddress(report)
  if (address === '' || !board) return undefined
  const { dir } = board
  const kept = ticketAt(await readRecords($).catch(() => []), address)
  return kept !== undefined && await isTicket($, dir, kept) ? kept : undefined
}

// Haiku's word on a message the rules leave unclear: the model that said to
// file it, by the name the answer carries; undefined for anything else - not
// switched on, too long, unsure, no answer in time, no network - and the message wakes.
async function filedBy($: EngineInterface, said: string): Promise<string | undefined> {
  if (!fitsHaiku(said) || !isHaikuOn(await settingsJson($))) return undefined
  try {
    const r = await $.model.complete({ model: HAIKU, system: HAIKU_RULES, prompt: haikuPrompt(said), maxTokens: HAIKU_ANSWER_TOKENS, timeoutMs: HAIKU_TIMEOUT_MS })
    return r.isAnswered && isMeasured(r.model ?? '') && isFiled(r.text) ? r.model : undefined
  } catch {
    return undefined
  }
}

// What the ticket a message is about waits for by itself; undefined: nothing,
// or no board here to ask. 'unread': there is a board and it gave no answer -
// then nothing is held back on the wording alone.
async function asksOn($: EngineInterface, id: string): Promise<Asks | 'unread' | undefined> {
  if (!board) return undefined
  const shown = await run($, ['jaira', 'show', id, '--json'], board.dir)
  const asks = shown?.exitCode === 0 ? asksOfTicket(shown.stdout, (lastLook?.boards ?? []).map(b => b.lanes)) : undefined
  if (asks === undefined) return 'unread'
  return asks.question !== '' || asks.lane !== undefined ? asks : undefined
}

// The question of a ticket this project's teamlead was last told, by whatever
// line: one entry for every session, so each is told once.
const askedKey = async ($: EngineInterface, id: string) => `${ASKED_PREFIX}${await project($)}:${id}`

// What was said already, so that it is said once: in the store for every
// session, and in this one's memory where the store refuses the write. A store
// that fails costs a line said twice, never one not said.
const unstored = new Map<string, unknown>()
async function mark($: EngineInterface, key: string, value: unknown): Promise<void> {
  try {
    await $.store.set(key, value)
    unstored.delete(key)
  } catch {
    unstored.set(key, value)
  }
}
async function isMarked($: EngineInterface, key: string, is: (value: unknown) => boolean): Promise<boolean> {
  return is(unstored.get(key)) || is(await $.store.get(key).catch(() => undefined))
}
async function unmark($: EngineInterface, key: string): Promise<void> {
  unstored.delete(key)
  await $.store.delete(key).catch(() => undefined)
}
async function markedKeys($: EngineInterface, prefix: string): Promise<string[]> {
  const kept = await $.store.keys().catch(() => [])
  return [...new Set([...kept, ...unstored.keys()])].filter(k => k.startsWith(prefix))
}

// What went by without waking this session, taken for the message about to
// reach it: the line, and what puts it back where that message did not. Marked
// told under the lock, so of two messages at once one carries it. Best-effort:
// a store that fails leaves the message without it.
let asides = 0
async function takeAside($: EngineInterface): Promise<{ line: string; undo: () => Promise<void> } | undefined> {
  try {
    const me = await sessionId($)
    const root = await project($)
    const rowsNow = async () => Promise.all(projectKeys(await $.store.keys(), root).map(async k => [k, await stored($, k)] as const))
    // The mark names this taking, so that undo finds its own rows again.
    const mark = `${me}:${Date.now()}:${asides++}`
    return await locked(async () => {
      const rows = await rowsNow()
      const line = asideOf(rows, me)
      if (line === undefined) return undefined
      for (const [k, kept] of rows) {
        if (kept.some(r => isAside(r, me))) await $.store.set(k, kept.map(r => (isAside(r, me) ? { ...r, told: mark } : r)))
      }
      return {
        line,
        undo: () => locked(async () => {
          for (const [k, kept] of await rowsNow()) {
            if (kept.some(r => r.told === mark)) await $.store.set(k, kept.map(({ told, ...r }) => (told === mark || told === undefined ? r : { ...r, told })))
          }
        }).catch(() => undefined),
      }
    })
  } catch {
    return undefined
  }
}

// A line of the cockpit's own that starts a turn. The engine runs no hook of
// this mod on it, so what went by meanwhile is added here.
// undo: what was marked as said for this line, taken back where it never entered.
async function wake($: EngineInterface, text: string, undo?: () => Promise<void>): Promise<boolean> {
  // Before any wait, so that keepWarm sends none beside it.
  const before = woken
  woken = true
  const aside = await takeAside($)
  try {
    const r = await $.prompt.submit({ text: aside === undefined ? text : `${text}\n${aside.line}` })
    if (r.drop === undefined) return true
  } catch {}
  woken = before
  await aside?.undo()
  await undo?.().catch(() => undefined)
  return false
}

// What the person's press came to, for this session, the teamlead's: a line
// that wakes it where it has something to do, else kept like a held report
// and told in passing (triage.ts decides both). Kept nowhere, it wakes.
async function tell($: EngineInterface, id: string, line: string, brief: string, outcome: Outcome): Promise<void> {
  if (ROUTE[kindOfPress(outcome)] === 'keep') {
    try {
      return await keep($, id, { at: new Date().toISOString(), origin: 'cockpit', session: await sessionId($), text: line, held: true, brief })
    } catch {}
  }
  void wake($, line)
}

// The held messages nobody has read yet, for the band, and how many reports
// are new, for the Reports tab. Best-effort: a store that cannot be read
// leaves both as they are.
async function refreshHeld($: EngineInterface): Promise<void> {
  try {
    const now = await $.clock.now()
    const rows = await locked(async () => keptRows($, await project($)))
    await update($, heldAtom, () => heldOf(rows, now))
    await update($, unreadReportsAtom, () => rows.reduce((n, [, kept]) => n + kept.filter(isUnread).length, 0))
  } catch {}
}

// A view of the Reports tab: the list of tickets (null), one ticket's reports,
// held ones too, or every ticket's (ALL_REPORTS). What it shows in full counts
// as read, as after report; the list alone marks nothing. Every view starts on
// the original.
async function setReportsView($: EngineInterface, view: string | null): Promise<void> {
  const language = languageOf(await settingsJson($))
  await update($, reportsViewAtom, v => ({ ...VIEW_START, fresh: [], drawn: v.drawn + 1 }))
  await update($, reportsShownAtom, () => ({ ...(language !== undefined ? { language } : {}), on: false, busy: false, failed: 0 }))
  reportsPress++
  await update($, paneAtom, () => view)
}

async function showReports($: EngineInterface, view: string | null): Promise<void> {
  await setReportsView($, view)
  await readShown($)
}

// The Overview on its Reports tab, from anywhere else; false where there is no
// room for the pane. Works without a board too: reports are kept in any project.
async function openReports($: EngineInterface, view: string | null): Promise<boolean> {
  // A session that carries a ticket never looked for the board.
  if (board === undefined) board = await findBoard($)
  return openOverview($, board?.dir, { tab: 'reports', view })
}

// More of the view that stands, or the next ones where no more fit beside
// them: a Translate at work or failed is left alone.
async function olderReports($: EngineInterface): Promise<void> {
  const view = await read($, paneAtom)
  const { from, shown } = await read($, reportsViewAtom)
  const more = { from, shown: shown + REPORTS_SHOWN }
  const now = (await reportsOf($, view, { from, shown })).reports.length
  const grows = (await reportsOf($, view, more)).reports.length > now
  await update($, reportsViewAtom, v => ({ ...v, ...(grows ? more : { ...VIEW_START, from: from + now }) }))
  await readShown($)
}

// What the tab shows is read, and marked new for as long as this view stands.
// Run as it opens and, while it is on screen, for a report that comes in: at
// once where this session kept it, at the next minute where another did.
async function readShown($: EngineInterface): Promise<void> {
  if (!overviewOpen || (await read($, overviewTabAtom)) !== 'reports') return
  const { reports } = await reportsOf($, await read($, paneAtom), await read($, reportsViewAtom))
  const unread = reports.filter(x => x.report.seen !== true)
  const fresh = unread.filter(x => isUnread(x.report)).map(x => reportId(x.ticket, x.report))
  await update($, reportsViewAtom, v => ({ ...v, fresh: [...new Set([...v.fresh, ...fresh])], drawn: v.drawn + 1 }))
  if (unread.length === 0) return
  const ids = new Set(unread.map(x => reportId(x.ticket, x.report)))
  await changeReports($, (ticket, r) => (ids.has(reportId(ticket, r)) ? { ...r, seen: true } : r))
  await refreshHeld($)
}

// Best-effort: a store that cannot be read shows no reports.
async function reportsOf($: EngineInterface, view: string | null, at: ViewAt): Promise<{ reports: Reports; older: number; tickets: ReturnType<typeof reportTickets> }> {
  try {
    const rows = await locked(async () => keptRows($, await project($)))
    return { ...(view === null ? { reports: [], older: 0 } : reportsIn(rows, view, at)), tickets: reportTickets(rows) }
  } catch {
    return { reports: [], older: 0, tickets: [] }
  }
}

// Writes over kept reports, each ticket's in its place, and lets go of the
// translations there is no room for; false where the store refused one.
async function changeReports($: EngineInterface, change: (ticket: string, r: Report) => Report): Promise<boolean> {
  try {
    await locked(async () => {
      const rows = await keptRows($, await project($))
      const next = fitTranslations(rows.map(([key, kept]) => [key, kept.map(r => change(ticketOfKey(key), r))] as const))
      const changed = next.flatMap(([key, reports], i) => {
        const kept = rows[i]![1]
        return reports.some((r, j) => r !== kept[j]) ? [{ key, reports, grows: JSON.stringify(reports).length - JSON.stringify(kept).length }] : []
      })
      // What makes room first: a store nearly full takes the new one after it.
      for (const { key, reports } of changed.sort((a, b) => a.grows - b.grows)) await $.store.set(key, reports)
    })
    return true
  } catch {
    return false
  }
}

// Translate in the Reports tab: every report shown, one call of the cheap
// model each - together they do not fit one answer - a few at a time, and
// each shown as it comes. Never without a press: one that comes in later
// stands as written, and Translate stays beside Original for it. What was
// translated before is read off the report; one still out is waited for, not
// asked twice. A report whose call failed stays as written, and a line says so.
let reportsPress = 0
const TRANSLATE_AT_ONCE = 4
const translatingReports = new Map<string, Promise<boolean>>()

async function showOriginals($: EngineInterface): Promise<void> {
  reportsPress++
  await update($, reportsShownAtom, s => ({ ...s, on: false, busy: false, failed: 0 }))
}

async function translateReports($: EngineInterface): Promise<void> {
  const mine = ++reportsPress
  await update($, reportsShownAtom, s => ({ ...s, on: true, busy: false, failed: 0 }))
  const { language } = await read($, reportsShownAtom)
  if (language === undefined) return
  const { reports } = await reportsOf($, await read($, paneAtom), await read($, reportsViewAtom))
  const todo = reports.filter(x => x.report.translated?.language !== language)
  if (todo.length === 0) return
  await update($, reportsShownAtom, s => ({ ...s, busy: true }))
  let failed = 0
  for (let i = 0; i < todo.length && mine === reportsPress; i += TRANSLATE_AT_ONCE) {
    const said = await Promise.all(todo.slice(i, i + TRANSLATE_AT_ONCE).map(x => translateReport($, language, x.ticket, x.report)))
    failed += said.filter(ok => !ok).length
    // A later press, or another view, has its own state.
    if (mine === reportsPress) await update($, reportsShownAtom, s => ({ ...s, failed }))
  }
  if (mine === reportsPress) await update($, reportsShownAtom, s => ({ ...s, busy: false, on: failed < reports.length }))
}

// One report into that language, kept on it; false where the call failed, its
// answer does not fit, or the store refused it.
function translateReport($: EngineInterface, language: string, ticket: string, report: Report): Promise<boolean> {
  const key = `${language} ${reportId(ticket, report)}`
  const out = translatingReports.get(key)
  if (out !== undefined) return out
  const call = (async () => {
    const text = (await askHaiku($, reportTranslatePrompt(language, body(report.text)), 1, 8000, true))?.[0]
    const id = reportId(ticket, report)
    return text !== undefined && changeReports($, (of, r) => (reportId(of, r) === id ? { ...r, translated: { language, text, at: new Date().toISOString() } } : r))
  })().finally(() => translatingReports.delete(key))
  translatingReports.set(key, call)
  return call
}

// Every ticket's kept reports, the one written last first. Under the lock.
async function keptRows($: EngineInterface, root: string): Promise<(readonly [string, Report[]])[]> {
  const keys = projectKeys(await $.store.keys(), root).reverse()
  return Promise.all(keys.map(async k => [k, await stored($, k)] as const))
}

async function stored($: EngineInterface, key: string): Promise<Report[]> {
  return ((await $.store.get(key)) as Report[] | undefined) ?? []
}

// Read under the lock too, or a read between keep()'s delete and set finds
// the ticket empty. The project is taken inside it: read and write one key.
async function reports($: EngineInterface, args: string): Promise<string> {
  const { ticket, all } = reportArgs(args)
  const shown = await locked(async () => {
    const root = await project($)
    if (ticket === '') return listReports(await keptRows($, root))
    return showReport(ticket, await readReports($, keyOf(root, ticket), await toldBy($, all)), all)
  })
  await refreshHeld($)
  return shown
}

// What a report call tells this conversation: its own rows, and of those only
// the ones it prints.
async function toldBy($: EngineInterface, all: boolean): Promise<(r: Report) => boolean> {
  const me = await sessionId($)
  return r => isAside(r, me) && (all || r.seen !== true)
}

// A ticket's kept reports, marked read: shown once, the next report call
// brings only what arrived after it. Call it under the lock. The mark is
// best-effort: a store that refuses the write (full, I/O) still shows the
// reports, which then come again on the next read.
// isTold: which of them this conversation reads here, so that no later message
// tells of them.
async function readReports($: EngineInterface, key: string, isTold: (r: Report) => boolean): Promise<Report[]> {
  const kept = await stored($, key)
  if (kept.some(r => r.seen !== true || isTold(r))) {
    try {
      await $.store.set(key, kept.map(r => ({ ...r, seen: true, ...(isTold(r) ? { told: 'read' } : {}) })))
    } catch {}
  }
  return kept
}

// What session.receive left alone on purpose — a comment on an artifact, a
// pull request's event — reaches prompt.submit next, under the same origin a
// report has; it must not be shortened there either.
const untouched = new Set<string>()

// What prompt.submit shortened, by the text it was handed, until the row
// carrying it is appended. A subagent's SendMessage to the main conversation
// reaches prompt.submit alone (origin peer, no session.receive), and the
// engine stores that row with the text as it arrived, wrapped in its own
// lead-in, whatever the hook answered: the row the model reads and the chat
// shows is rewritten at session.append too.
const shortened = new Map<string, string>()

// ── the board ────────────────────────────────────────────────────────────

async function findBoard($: EngineInterface): Promise<{ dir: string; repo: string } | null> {
  let cwd = ''
  try {
    cwd = await $.session.cwd()
  } catch {
    return null
  }
  for (const dir of upwards(cwd)) {
    let has = false
    try {
      has = await $.fs.exists(`${dir}/.jaira`)
    } catch {
      return null
    }
    if (!has) continue
    // jaira itself must answer too: a board with no binary is no board here.
    const lanes = await run($, ['jaira', 'lanes', '--json'], dir)
    if (lanes === undefined || lanes.exitCode !== 0) return null
    const common = await run($, ['git', 'rev-parse', '--path-format=absolute', '--git-common-dir'], dir)
    return { dir, repo: common?.exitCode === 0 ? mainRepoOf(common.stdout, dir) : dir }
  }
  return null
}

// Workers and reviews are the agents that run: Herdr tabs (none where there
// is no Herdr or its list failed), and this session's own subagents.
// unlisted: why the list of a Herdr that is there failed: agents are missing.
async function agentsOf($: EngineInterface, dir: string): Promise<{ bin: string | undefined; tabs: Tab[]; listed: boolean; unlisted?: string; agents: Agent[] }> {
  const bin = await herdr($)
  const listed = bin === undefined ? undefined : await run($, [bin, 'tab', 'list'], dir)
  let agents: Agent[] = []
  try {
    agents = await $.agent.list()
  } catch {}
  return { bin, tabs: listed?.exitCode === 0 ? tabsOf(listed.stdout) : [], listed: listed?.exitCode === 0, ...(bin === undefined || listed?.exitCode === 0 ? {} : { unlisted: oneLine(output(listed)) }), agents }
}

// Every board of the repository, the default one first, each with its own
// lanes: a ticket on another board waits in a lane the default one may not
// have. The one way the cockpit reads boards. A board whose read fails is
// named in missing and left out, not the others with it. One missing under ''
// says that jaira could not list the boards; a jaira too old for the command
// has only the default one.
async function readBoards($: EngineInterface, dir: string, o: { next?: boolean; timeoutMs?: number } = {}): Promise<Boards> {
  const missing: Missing[] = []
  const readOne = async (name?: string): Promise<Board | undefined> => {
    const on = [...boardArgs(name), '--json']
    const reads = await Promise.all([['lanes'], ['list'], ...(o.next ? [['next', '--all']] : [])].map(async cmd => ({ cmd, r: await run($, ['jaira', ...cmd, ...on], dir, o.timeoutMs) })))
    const failed = reads.find(({ r }) => r?.exitCode !== 0)
    if (failed !== undefined) {
      missing.push({ name: name ?? 'default', why: `jaira ${failed.cmd[0]}: ${saidBy(failed.r)}` })
      return undefined
    }
    const [lanes = '', list = '', next = ''] = reads.map(({ r }) => r!.stdout)
    return { ...(name === undefined ? {} : { name }), lanes, list, next }
  }
  const [first, listed] = await Promise.all([readOne(), run($, ['jaira', 'boards', '--json'], dir, o.timeoutMs)])
  // jaira answers a command it does not know as a wrong use of itself.
  const isUnknown = listed?.exitCode === 2 && errorOf(output(listed)).reason === 'usage'
  if (listed?.exitCode !== 0 && !isUnknown) missing.push({ name: '', why: `jaira boards: ${saidBy(listed)}` })
  const others = await Promise.all((listed?.exitCode === 0 ? otherBoardsOf(listed.stdout) : []).map(readOne))
  return { boards: [first, ...others].filter(b => b !== undefined), missing }
}

const unread = (m: Missing) => overviewWords.boardUnread(m.name, m.why)

// What a failed jaira said, in one line.
const saidBy = (r: Awaited<ReturnType<typeof run>>) => errorOf(output(r)).message || 'no reason given'

// The newest bug hunt of a ticket judged against the checkout dir; undefined
// where nothing is known of one.
async function huntIn($: EngineInterface, id: string, dir: string): Promise<HuntState | undefined> {
  const brief = await run($, ['jaira', 'show', id, '--brief', '--json'], dir)
  const hunt = brief?.exitCode === 0 ? huntOf(brief.stdout) : undefined
  // jaira says fail, too, for a checkout without the hunt's commit — the
  // main one, where the ticket's worktree is gone or named otherwise. That
  // fail says nothing about the code: '?', not a red cross.
  if (hunt?.state === 'fail' && hunt.at !== '') {
    const held = await run($, ['git', 'merge-base', '--is-ancestor', hunt.at, 'HEAD'], dir)
    if (held?.exitCode !== 0) return undefined
  }
  return hunt
}

// Who the person is, asked of jaira until it answered once; undefined where it
// does not say.
async function askMe($: EngineInterface, dir: string): Promise<string[] | undefined> {
  await (askingMe ??= run($, ['jaira', 'whoami', '--json'], dir).then(who => {
    if (who?.exitCode === 0) me = whoOf(who.stdout)
    else askingMe = undefined
  }))
  return me
}

// The marks and explanations of the tickets that wait for the person and are on
// show: read wherever the rows change, not only with the board. Whichever read
// started last counts.
let markLooks = 0
async function readMarks($: EngineInterface): Promise<void> {
  if (!board) return
  const look = ++markLooks
  const { dir, repo } = board
  // What an Explain chat wrote back onto the tickets the band shows, Explain
  // or not: an explanation stays readable after a later round, only asking
  // for a new one waits for that round's verdict.
  const waiting = (await read($, boardAtom))?.waiting ?? []
  const band = bandRows((await read($, talkAtom)).rows, waiting, BAND_TICKETS, { talk: await read($, talkOpenAtom), waiting: await read($, expandedAtom) })
  // The one in the Acceptance pane too: what is accepted by must not go with its row.
  const giving = await read($, givingAtom)
  const ids = new Set([...band.talked, ...band.waiting].map(x => x.id).concat(giving ?? []))
  const shownIds = waiting.filter(w => ids.has(w.id))
  const explained: Record<string, { text: string; decided?: string }> = {}
  // The newest bug hunt of each, as jaira works it out against the checkout
  // the ticket's code is in: its own worktree, where there is one.
  const hunts: Record<string, HuntState> = {}
  const trees = shownIds.length > 0 ? await run($, ['git', 'worktree', 'list', '--porcelain'], dir) : undefined
  for (const w of shownIds) {
    const shown = await run($, ['jaira', 'show', w.id, '--json'], dir)
    const notes = shown?.exitCode === 0 ? explanationNotes(shown.stdout) : undefined
    if (notes !== undefined) explained[w.id] = notes
    const hunt = await huntIn($, w.id, trees?.exitCode === 0 ? worktreeFor(trees.stdout, w.id, repo) : repo)
    if (hunt !== undefined) hunts[w.id] = hunt
  }
  if (look !== markLooks) return
  // A decision picked since this read began is kept, where it answers the same text.
  await update($, explainedAtom, now => Object.fromEntries(Object.entries(explained).map(([id, x]) => {
    const picked = now[id]?.text === x.text ? now[id].decided : undefined
    return [id, x.decided === undefined && picked !== undefined ? { ...x, decided: picked } : x]
  })))
  await update($, huntsAtom, () => hunts)
}

async function refreshBoard($: EngineInterface): Promise<void> {
  if (await carries($)) return
  if (board === undefined) {
    board = await findBoard($)
    if (board !== null) await checkVersion($, board.dir)
  }
  if (board === null) {
    await update($, boardAtom, () => null)
    return
  }
  await refreshRelease($)
  const at = await $.clock.now()
  const asked = await markedKeys($, await askedKey($, ''))
  const { boards, missing } = await readBoards($, board.dir)
  // Without the default board the band keeps what it last showed.
  if (missing.some(m => m.name === 'default')) return
  // Before the tabs and after: one ended between the two is in either.
  const before = await killsNow($)
  const { bin, tabs, listed, agents } = await agentsOf($, board.dir)
  const after = await killsNow($)
  const kills = before && after && { before, after }
  await askMe($, board.dir)
  const view: BoardView = { waiting: [], theirs: [], counts: { worker: 0, review: 0, person: 0 } }
  const isWhole = missing.length === 0
  for (const b of boards) {
    const other = snapshotOf(b.lanes, b.list, tabs, agents, me, b.name)
    view.waiting.push(...other.waiting)
    view.theirs.push(...other.theirs)
    view.counts.worker += other.counts.worker
    view.counts.review += other.counts.review
    view.counts.person += other.counts.person
  }
  lastLook = { boards, isWhole, tabs, listed, bin, kills, at, asked }
  await update($, boardAtom, () => view)
  await settleNotice($, boards, isWhole)
  await settleMoved($, board.dir, boards.map(b => b.list))
  await showTalk($)
  await readMarks($)
  // A chat has done its part once its note is on the ticket — stamped to the
  // minute, so from the minute it was opened: an Explain chat's explanation,
  // a Discuss chat's decision, which the band then offers to read. A Discuss
  // chat whose question went away without one is done too. Its tab goes, but
  // only once its agent stopped working: a Discuss chat notes the decision
  // first and then still moves the ticket and tells this session.
  const open = tabs
  const now = await $.clock.now()
  for (const [label, { since, copy, doneAt }] of chats) {
    const [id = '', kind] = label.split('/')
    if (doneAt !== undefined) {
      if (now - doneAt < COPY_CHECK_MS) continue
      chats.delete(label)
      if (copy !== undefined && await $.fs.exists(copy).catch(() => false)) await say($, t.copyLeft(id, copy), { kind: 'copyStays' })
      continue
    }
    const tab = open.find(x => x.label === label)
    if (IN_TURN.has(tab?.agent_status ?? '')) continue
    const from = since - (since % 60_000)
    const note = await noteOn($, board.dir, id, kind === 'explain' ? 'explain' : 'decision')
    const fresh = note !== undefined && note.at >= from ? note : undefined
    // A teammate's ticket can be talked through too, and sits in theirs.
    const w = [...view.waiting, ...view.theirs].find(x => x.id === id)
    const done = fresh !== undefined || (kind === 'discuss' && (w === undefined || w.question === ''))
    if (!done) continue
    // The chat removes its copy itself; whether it did is looked at a
    // minute later, when even a chat without a tab has written its last line.
    if (copy === undefined) chats.delete(label)
    else chats.set(label, { since, copy, doneAt: now })
    if (kind === 'discuss' && fresh !== undefined) await update($, decidedAtom, d => ({ ...d, [id]: fresh.text }))
    if (tab !== undefined) await run($, [bin!, 'tab', 'close', tab.tab_id], board.dir)
  }
}

// What spawn.sh opened for a ticket whose pull request is merged — its tabs,
// worktree and branch — goes without a teamlead session: a teamlead runs
// reap.sh every round, a person's session runs it here, from its first minute
// on and then every cockpit-cleanup — not at the start itself: a
// tab spawn.sh opens comes up before its role line is typed, and only that
// line says the session carries a ticket. Only with Herdr: without it reap.sh
// keeps everything.
// Its lines say nothing a person has to act on, so none is shown.
async function reapMerged($: EngineInterface): Promise<void> {
  if (await carries($)) return
  if (!board || (await herdr($)) === undefined) return
  const now = await $.clock.now()
  if (reapedAt !== undefined && now - reapedAt < intervals['cockpit-cleanup'] - HALF_A_LOOK_MS) return
  reapedAt = now
  const script = await spawnScript($)
  if (script === undefined) return
  ran.set('cockpit-cleanup', now)
  const [sh = 'bash', spawn = ''] = script
  await run($, [sh, spawn.replace(/spawn\.sh$/, 'reap.sh'), board.repo], board.repo, 120_000)
}

// A worker that stands still wakes the teamlead, once per standstill: what is
// held back above costs nothing, so nobody would notice one that stopped. Run
// from the minute timer, not at the start, as reapMerged. One session says it
// - the ticket's parent session while that listens, else whichever looks
// first: the store all sessions share holds the last sign it was said for,
// and only a later one makes a new standstill.
async function wakeForStalled($: EngineInterface): Promise<void> {
  if (await carries($)) return
  if (!board || lastLook === undefined) return
  const { boards, tabs, at: now } = lastLook
  const records = await readRecords($).catch(() => [])
  const answeredAt = (id: string) => carrierOf(records, id)?.lastAnswerAt
  const root = await project($)
  for (const { id, lane, status, since } of boards.flatMap(b => stalledOf(b.lanes, b.list, tabs, now, answeredAt))) {
    const key = `${STALLED_PREFIX}${root}:${id}`
    if (await isMarked($, key, said => typeof said === 'number' && said >= since)) continue
    if (await mayStillWait($, id, now - since)) continue
    if (await othersToTell($, board.dir, id)) continue
    await mark($, key, since)
    void wake($, t.toSessionStalled(id, lane, t.stalledHow(status), Math.floor((now - since) / 60_000)), () => unmark($, key))
  }
  const keys = await markedKeys($, STALLED_PREFIX)
  for (const old of keys.slice(0, Math.max(0, keys.length - 100))) await unmark($, old)
}

// One look at the processes and at the output files of these runs; undefined
// where it could not be taken.
async function lookAtRuns($: EngineInterface, paths: string[]): Promise<RunsLook | undefined> {
  const r = await run($, ['sh', '-c', RUNS_SCRIPT, 'sh', ...paths], board!.dir)
  return r?.exitCode === 0 ? lookOf(r.stdout) : undefined
}

// A background agent of this session has no tab to look at. One that ended its
// turn to wait is looked at once a minute, by what it waits for and not by how
// long: without any progress for STILL_MS it is told what it waits for and since
// when, and where that changes nothing for as long again, the person is. No
// model is asked before that.
async function wakeForWaiting($: EngineInterface): Promise<void> {
  // A minute that takes longer than one meets the next: told twice otherwise.
  if (isWatching) return
  isWatching = true
  try {
    if (!(await carries($)) && board && lastLook !== undefined) await watchAgents($, lastLook)
  } finally {
    isWatching = false
  }
}

async function watchAgents($: EngineInterface, { boards, isWhole }: { boards: Board[]; isWhole: boolean }): Promise<void> {
  const agents = await $.agent.list()
  const runs = await read($, runsAtom)
  if (Object.keys(runs).some(id => !agents.some(a => a.id === id))) {
    await update($, runsAtom, all => Object.fromEntries(Object.entries(all).filter(([id]) => agents.some(a => a.id === id))))
  }
  const now = await $.clock.now()
  const next = new Map(agents.flatMap(a => {
    const w = watches.get(a.id)
    return w !== undefined && WORKING.has(a.status) ? [[a.id, inTurn(w, now)] as const] : []
  }))
  const waiting = waitingAgents(agents)
  if (waiting.length === 0) {
    watches = next
    return
  }
  const files = waiting.flatMap(a => (runs[a.id] ?? []).flatMap(r => (r.path === undefined ? [] : [r.path])))
  const look = await lookAtRuns($, files)
  // Without a look nothing is known of the runs: neither progress nor none.
  if (look === undefined) return
  const isCpuKnown = look.procs.length > 0
  const tickets = boards.flatMap(b => ticketsIn(b.list))
  // Sent once `watches` holds this look, or a refused one would undo the last.
  const wakes: (() => void)[] = []
  for (const a of waiting) {
    const said = `${a.description} ${a.name ?? ''}`
    const own = tickets.filter(x => said.includes(x.id))
    const holders = (r: Run) => look.holders.get(files.indexOf(r.path ?? '')) ?? []
    const live = (runs[a.id] ?? []).filter(r => (r.until === undefined ? !isCpuKnown || r.path === undefined || holders(r).length > 0 : r.until > now))
    const w = standing(watches.get(a.id), {
      at: now,
      // Judged only where a run is alive whose output is known, and none beside it whose
      // output nobody knows: rather silent than disturbed at work.
      ends: live.some(r => r.path === undefined && r.until === undefined) || live.every(r => r.until !== undefined),
      work: live.map(r => `${r.id}:${look.sizes.get(files.indexOf(r.path ?? '')) ?? ''}`).join(' '),
      // A board that could not be read says nothing about its tickets.
      ticket: (isWhole ? undefined : watches.get(a.id)?.ticket) ?? own.map(x => x.updated).join(' '),
      cpu: cpuOf(look, live.flatMap(holders)),
    })
    next.set(a.id, w)
    const who = toHear(w)
    // One that asked is told of by its question.
    if (who === undefined || own.some(x => x.question !== '')) continue
    const name = own[0]?.id ?? oneLine(a.description)
    const facts = { on: live.map(r => ({ what: r.what, since: whenOf(r.at, now) })), since: whenOf(w.movedAt, now), minutes: Math.floor(w.still / 60_000), isCpuKnown }
    let why: string | undefined
    if (who === 'agent') {
      const sent = await $.session.send({ to: { agentId: a.id }, text: progressWords.toAgent(facts) }).catch(() => undefined)
      if (sent?.isDelivered) {
        next.set(a.id, { ...w, still: 0, told: 1 })
        continue
      }
      why = oneLine(sent?.reason ?? 'no answer')
    }
    next.set(a.id, { ...w, told: 2 })
    await say($, progressWords.notice(name, facts))
    const undo = async () => {
      const at = watches.get(a.id)
      if (at !== undefined) watches.set(a.id, { ...at, told: w.told })
    }
    wakes.push(() => void wake($, progressWords.toSession(name, a.name ?? a.id, facts, why), undo))
  }
  watches = next
  for (const send of wakes) send()
}

// Whether a worker that stands still for so long said it would wait: then it
// has until WAITS_MS. A ticket that cannot be read counts as one that did not.
async function mayStillWait($: EngineInterface, id: string, still: number): Promise<boolean> {
  if (!board || still >= WAITS_MS) return false
  const shown = await run($, ['jaira', 'show', id, '--json'], await ticketDir($, board, id))
  return shown?.exitCode === 0 && isWaitingNoted(shown.stdout)
}

type Alive = { labels: string[]; kills: Kills }
async function kept<T>($: EngineInterface, key: string): Promise<T | undefined> {
  return (unstored.get(key) ?? (await $.store.get(key).catch(() => undefined))) as T | undefined
}
// One for each Herdr: a session sees the tabs of its own alone.
async function aliveKeyOf($: EngineInterface, bin: string | undefined): Promise<string> {
  return `${ALIVE_PREFIX}${await project($)}:${bin ?? ''}`
}
// undefined: it could not be counted, as on a machine out of memory.
async function killsNow($: EngineInterface): Promise<Kills | undefined> {
  const known = await kept<Alive>($, await aliveKeyOf($, await herdr($)))
  const counted = await run($, ['sh', '-c', KILLS_SCRIPT, 'sh', ...groupsOf(known?.kills ?? {})], board!.dir)
  return counted?.exitCode === 0 ? killsOf(counted.stdout) : undefined
}

// An agent that ended in the middle of its ticket wakes the teamlead within two
// minutes, with the reason where Linux ended it for lack of memory: nothing
// else says so, and the 20 minutes of a standstill are long for a ticket nobody
// works. Who was alive is kept in the store all sessions share, so one that was
// ended along with its workers, and starts again, still learns of them. Whose it
// is to say goes as for a worker that stands still.
async function wakeForDied($: EngineInterface): Promise<void> {
  if (await carries($)) return
  // An old look, where the board could not be read since, says nothing new.
  if (!board || lastLook === undefined || !lastLook.listed || lastLook === judgedAlive) return
  judgedAlive = lastLook
  const { boards, tabs, at: now, isWhole, kills } = lastLook
  const root = await project($)
  const aliveKey = await aliveKeyOf($, lastLook.bin)
  const before = await kept<Alive>($, aliveKey)
  // Counted before and not this time: the next look that can says who ended and
  // why. Never counted, as on Windows: said without a reason.
  if (kills === undefined && before?.kills.all !== undefined) return
  const oom = hasRunOut(before?.kills, kills?.after)
  const died = boards.flatMap(b => diedOf(b.lanes, b.list, tabs, before?.labels ?? [], oom === true))
  const prefix = `${DIED_PREFIX}${root}:`
  for (const { label, id, lane } of died) {
    // Another session may have seen it in the same minute, and told it.
    if (await isMarked($, `${prefix}${label}`, x => now - ((x as { at?: number } | undefined)?.at ?? -Infinity) < STALLED_MS)) continue
    await mark($, `${prefix}${label}`, { at: now, id, lane, ...(oom === undefined ? {} : { oom }), told: false })
  }
  // After the marks: a session that ends between the two says it twice, never
  // not at all. A board that could not be read keeps its agents for later.
  const alive = aliveIn(tabs)
  const unread = isWhole ? [] : (before?.labels ?? []).filter(l => !alive.includes(l) && !died.some(d => d.label === l))
  await mark($, aliveKey, { labels: [...alive, ...unread], kills: kills?.before ?? {} } satisfies Alive)
  for (const key of await markedKeys($, prefix)) {
    const label = key.slice(prefix.length)
    const x = await kept<{ at: number; id: string; lane: string; oom?: boolean; told: boolean }>($, key)
    // Started again, or too long ago to be news to anybody.
    if (x === undefined || alive.includes(label) || now - x.at > 24 * 60 * 60_000) {
      await unmark($, key)
      continue
    }
    if (x.told || (await othersToTell($, board.dir, x.id))) continue
    await mark($, key, { ...x, told: true })
    void wake($, t.toSessionDied(x.id, label, x.lane, x.oom), () => mark($, key, { ...x, told: false }))
  }
}

// A question on the board nobody told this session of - its message lost, or
// never sent - wakes it, once per question, all of them in one line. Whose it
// is to say goes as for a worker that stands still.
async function wakeForQuestions($: EngineInterface): Promise<void> {
  if (await carries($)) return
  if (!board || lastLook === undefined || lastLook === judged) return
  judged = lastLook
  const now = await $.clock.now()
  const open = lastLook.boards.flatMap(b => questionsOf(b.list, me))
  // Answered: the same question asked again later is a new one.
  const prefix = await askedKey($, '')
  for (const k of lastLook.isWhole ? lastLook.asked : []) {
    if (!open.some(a => k === `${prefix}${a.id}`)) await unmark($, k)
  }
  for (const id of [...unasked.keys()]) if (!open.some(a => a.id === id)) unasked.delete(id)
  const late: { id: string; question: string }[] = []
  for (const a of open) {
    if (await isMarked($, `${prefix}${a.id}`, told => told === a.question)) {
      unasked.delete(a.id)
      continue
    }
    const seen = unasked.get(a.id)
    if (seen?.question !== a.question) unasked.set(a.id, { question: a.question, since: now })
    else if (now - seen.since >= ASK_GRACE_MS && !(await othersToTell($, board.dir, a.id))) late.push(a)
  }
  if (late.length === 0) return
  for (const a of late) await mark($, `${prefix}${a.id}`, a.question)
  void wake($, t.toSessionAsked(late), async () => {
    for (const a of late) await unmark($, `${prefix}${a.id}`)
  })
}

// Wakes the teamlead shortly before its prompt cache runs out, while a ticket
// it is the parent session of is worked on or waits with a question: reading
// the cache once more costs far less than writing it anew. Only an idle
// session: a turn that runs reads the cache itself, and an open dialog is the
// person's.
async function keepWarm($: EngineInterface, threshold: number, limit: number): Promise<void> {
  if (await carries($)) return
  const look = lastLook
  const at = await $.clock.now()
  // A board that could not be read says nothing about what runs now.
  if (!board || look === undefined || at - look.at > 2 * 60_000 || !(await isNudgeDue($, threshold, limit))) return
  const { dir } = board
  const own = `uds:${await $.env.get('CLAUDE_CODE_MESSAGING_SOCKET')}`
  const mine = async <T extends { id: string }>(rows: T[]) => {
    const parents = await Promise.all(rows.map(x => parentOf($, dir, x.id)))
    return rows.filter((_, i) => parents[i] === own)
  }
  const running = await mine(look.boards.flatMap(b => runningOf(b.list, look.tabs)))
  // Only a question told here before: a new one comes by its own line.
  const asked: { id: string; question: string }[] = []
  for (const a of await mine(look.boards.flatMap(b => questionsOf(b.list, me)))) {
    if (await isMarked($, await askedKey($, a.id), told => told === a.question)) asked.push(a)
  }
  if (running.length + asked.length === 0) return
  const records = await readRecords($).catch(() => [])
  const quiet = await mine(look.boards.flatMap(b => stalledOf(b.lanes, b.list, look.tabs, at, id => carrierOf(records, id)?.lastAnswerAt)))
  const waits = await Promise.all(quiet.map(x => mayStillWait($, x.id, at - x.since)))
  const still = quiet.filter((_, i) => !waits[i])
  // Asked again last, with no wait between it and the sending: meanwhile the
  // person may have started a turn, or another line may have woken the session.
  if (!(await isNudgeDue($, threshold, limit))) return
  const before = woken
  woken = true
  nudges++
  nudging = true
  const r = await $.prompt.submit({ text: t.toSessionWarm({ running, still, asked }) }).catch(() => undefined)
  if (r !== undefined && r.drop === undefined) return
  woken = before
  nudges--
  nudging = false
}

async function isNudgeDue($: EngineInterface, threshold: number, limit: number): Promise<boolean> {
  const usage = await $.session.usage()
  const now = await $.clock.now()
  const { state } = await $.session.info()
  return state?.status === 'idle' && !woken && nudgeDue({
    now, cache: usage.promptCache, threshold, limit, sent: nudges,
    tokens: usage.context.tokens ?? 0, percentUsed: usage.rateLimits.map(w => w.percentUsed),
  })
}

// How often each of these is done, as the person has it in their settings.json. Read
// again every minute, so a change counts in a session that runs.
let intervals = intervalsOf(undefined)
// What is asked for once a minute is due half a minute early: a look that comes a few
// milliseconds before the interval is over would otherwise wait for the next one.
const HALF_A_LOOK_MS = 30_000
// The timers that run, each with the interval it was started for.
const repeats = new Map<Repeated, { ms: number; timer: { cancel: () => void } }>()
// When each task ran last here, and which of that is not on file yet.
const ran = new Map<string, number>()

async function repeatAll($: EngineInterface, share: number): Promise<void> {
  intervals = intervalsOf(await settingsJson($))
  repeat($, 'cockpit-messages', () => void wakeForMail($).catch(() => undefined))
  repeat($, 'cockpit-phone', () => {
    if (asksOf(threads).length > 0 || done.some(a => a.sending !== undefined)) void boardAnswers($).catch(() => undefined)
    if (hasPhones) void phoneDecisions($, share).catch(() => undefined)
  })
}

// Starts the timer, or starts it anew where the interval is another one now.
function repeat($: EngineInterface, id: Repeated, work: () => void): void {
  const ms = intervals[id]
  if (repeats.get(id)?.ms === ms) return
  stopRepeat(id)
  repeats.set(id, { ms, timer: $.clock.every(ms, work) })
}

function stopRepeat(id: Repeated): void {
  repeats.get(id)?.timer.cancel()
  repeats.delete(id)
}

// For the page that lists what jaira repeats: once a minute, only what ran.
async function writeRuns($: EngineInterface): Promise<void> {
  if (ran.size === 0) return
  const path = `${await jairaHome($)}/${RUNS_FILE}`
  const kept = await $.fs.read(path).catch(() => undefined)
  const now = new Map(ran)
  ran.clear()
  await $.fs.write(path, runsWith(kept, now))
}

// Messages of colleagues, and those of the person's other computer, wake the teamlead's
// session, and no other of the person's.
// jaira gives each to one session; nobody asks the model whether there are any.
async function wakeForMail($: EngineInterface): Promise<void> {
  if (isAskingMail || !board) return
  isAskingMail = true
  try {
    if (await carries($)) return
    const session = await fullId($)
    if (session === undefined || (await $.store.get(TEAMLEAD_PREFIX + session)) !== true) return
    // Set before the wait, so that a wake that fails meanwhile still counts.
    const fresh = isMailHeard ? [] : ['--fresh']
    isMailHeard = true
    ran.set('cockpit-messages', await $.clock.now())
    const r = await run($, ['jaira', 'answering', 'next', '--steer', '--json', '--session', session, ...fresh], board.dir, 45_000)
    const handed = r?.exitCode === 0 ? handedOf(r.stdout) : undefined
    if (handed === undefined) isMailHeard = false
    if (mailTold.session !== session) mailTold = { session, keys: new Set() }
    const told = mailTold.keys
    for (const [keys, line] of [[handed?.orders, orderLine], [handed?.questions, mailLine]] as const) {
      const news = keys?.filter(k => !told.has(k)) ?? []
      if (news.length === 0) continue
      for (const k of news) told.add(k)
      // Not waited for: it enters once the session is idle, which may take long.
      void wake($, line(news), async () => {
        for (const k of news) told.delete(k)
        isMailHeard = false
      })
    }
  } finally {
    isAskingMail = false
  }
}

async function isTeamleadNow($: EngineInterface): Promise<void> {
  const session = await fullId($)
  if (session === undefined || (await carries($))) return
  await $.store.set(TEAMLEAD_PREFIX + session, true)
}

// The minute's steps, one after the other: one that fails does not take the
// next with it.
async function eachMinute($: EngineInterface, threshold: number, nudgeLimit: number): Promise<void> {
  if (!(await carries($))) ran.set('cockpit-minute', await $.clock.now())
  await refreshBoard($).catch(() => undefined)
  // Not waited for: the model may take minutes over many tickets.
  void prepareForPhone($).catch(() => undefined)
  await wakeForDied($).catch(() => undefined)
  await wakeForStalled($).catch(() => undefined)
  await wakeForWaiting($).catch(() => undefined)
  await wakeForQuestions($).catch(() => undefined)
  await keepWarm($, threshold, nudgeLimit).catch(() => undefined)
  await reapMerged($).catch(() => undefined)
  await writeRuns($).catch(() => undefined)
}

// The address of the session a ticket reports to; '' for none.
async function parentOf($: EngineInterface, dir: string, id: string): Promise<string> {
  // Only a note written under the person's own name: anybody on the board writes
  // notes, and the address is where a worker's questions go.
  // Where jaira does not say who that is, no note counts.
  const names = await askMe($, dir) ?? []
  return (await noteOn($, dir, id, 'parent session', names))?.text.split(/\s/)[0]?.replace(/`/g, '') ?? ''
}

// Whether the ticket's parent session is another one and still listens: what
// the board shows about the ticket is then that session's to hear.
async function othersToTell($: EngineInterface, dir: string, id: string): Promise<boolean> {
  const parent = await parentOf($, dir, id)
  const socket = parent.replace(/^uds:/, '')
  return parent.startsWith('uds:') && socket !== (await $.env.get('CLAUDE_CODE_MESSAGING_SOCKET')) && await $.fs.exists(socket).catch(() => false)
}

// Once a session, when the board is found: a jaira older than the cockpit
// needs is said out loud, with both versions, before a press fails on it.
async function checkVersion($: EngineInterface, dir: string): Promise<void> {
  const r = await run($, ['jaira', '--version'], dir)
  installed = r?.exitCode === 0 ? versionOf(r.stdout) : undefined
  if (installed !== undefined && isOlder(installed, MIN_JAIRA)) await say($, t.tooOld(installed, MIN_JAIRA))
}

// Each minute with the board, as the TUI reads it: the release jaira's own
// cache knows, offered while it is newer than the jaira installed and not the
// one dismissed. The hourly check of the TUI and of next/resume/claim/move
// writes that cache, so the cockpit starts no check of its own.
async function refreshRelease($: EngineInterface): Promise<void> {
  // Off for the cockpit as for the TUI: a cache left from before still names a release.
  if ((await $.env.get('JAIRA_NO_UPDATE_CHECK')) === '1') return update($, releaseAtom, () => null)
  let cache: string | undefined
  try {
    cache = await $.fs.read(`${await jairaHome($)}/update-check.json`)
  } catch {}
  // A store that fails must not stop the board from being read after this.
  const dismissed = (await $.store.get(DISMISSED_RELEASE).catch(() => undefined)) as string | undefined
  const offer = offeredRelease(installed, cache, dismissed) ?? null
  await update($, releaseAtom, () => offer)
}

// Dismiss: this release is not offered again, in this session or a later
// one; the next one is.
async function dismissRelease($: EngineInterface, version: string): Promise<void> {
  await $.store.set(DISMISSED_RELEASE, version)
  await update($, releaseAtom, () => null)
  await say($, t.dismissed(version))
}

// Update, before anything is written: what is released, and what bringing
// this repository's setup up to date would change. The check only refreshes
// the release cache and the dry run writes nothing; the pane asks before the
// binary is replaced.
async function previewUpgrade($: EngineInterface, dir: string): Promise<void> {
  const r = await run($, ['jaira', 'self', 'upgrade', '--check', '--json'], dir, 30_000)
  const check = r?.exitCode === 0 ? upgradeCheckOf(r.stdout) : undefined
  if (check === undefined) return fail($, t.updateJaira, withoutWarnings(output(r)))
  if (check.upToDate) {
    installed = check.current
    await refreshRelease($)
    return say($, t.upToDate(check.current))
  }
  const dry = await run($, ['jaira', 'update', '--roles', '--lanes', '--dry-run'], dir, 30_000)
  const preview = dry === undefined ? 'jaira did not run' : withoutWarnings(`${dry.stdout}\n${dry.stderr}`)
  // Exit 3 is a preview too: it names the edited files an update leaves
  // alone. Anything else is no preview, and without one nothing is offered.
  if (dry?.exitCode !== 0 && dry?.exitCode !== 3) return fail($, t.updateJaira, `${t.dryRunFailed}\n${preview}`)
  await update($, upgradeAtom, () => ({ from: check.current, to: check.latest, preview }))
  const opened = await $.ui.open({ id: UPGRADE, title: t.upgradeTitle(check.current, check.latest), focus: true, closeOnEscape: true })
  if (!opened.isPlaced) await fail($, t.updateJaira, t.noRoomUpdate)
}

// Update, on the person's yes in that pane: the binary, then this
// repository's skills and lane files — the two commands the line after
// next/resume/claim/move names.
async function upgradeJaira($: EngineInterface, dir: string, to: string): Promise<void> {
  await $.ui.close({ id: UPGRADE })
  await update($, upgradeAtom, () => null)
  await say($, t.upgrading(to))
  const up = await run($, ['jaira', 'self', 'upgrade'], dir, 300_000)
  if (up?.exitCode !== 0) return fail($, t.updateJaira, withoutWarnings(output(up)))
  const setup = await run($, ['jaira', 'update', '--roles', '--lanes'], dir, 60_000)
  await checkVersion($, dir)
  await refreshRelease($)
  await update($, noticeAtom, () => null)
  await show($, t.upgraded(to), withoutWarnings(`${up.stdout}\n${up.stderr}\n${setup === undefined ? 'jaira update did not run' : `${setup.stdout}\n${setup.stderr}`}`))
}

async function noteOn($: EngineInterface, dir: string, id: string, kind: 'explain' | 'decision' | 'parent session', by?: string[]) {
  const shown = await run($, ['jaira', 'show', id, '--json'], dir)
  return shown?.exitCode === 0 ? noteOf(shown.stdout, kind, by) : undefined
}

// Where a ticket's work lives: running jaira anywhere else answers "on its
// ref and not on your disk".
async function ticketDir($: EngineInterface, b: { dir: string; repo: string }, id: string): Promise<string> {
  return (await ownTree($, b, id)) ?? b.repo
}

async function ownTree($: EngineInterface, b: { dir: string; repo: string }, id: string): Promise<string | undefined> {
  const r = await run($, ['git', 'worktree', 'list', '--porcelain'], b.dir)
  return r?.exitCode === 0 ? ownTreeFor(r.stdout, id) : undefined
}

// Where a press writes, with the ticket on that disk as its ref has it: a
// file on the ref alone or older than the ref refuses every write ("on its
// ref and not on your disk", a stale file), so it is pulled first. Pulled
// into the ticket's own worktree it stays, as the branch's; pulled into the
// main checkout only for this press, leave() takes it away again once the
// press is over, refused or not: a copy left there outranks the ref and shows
// the ticket in a lane it left long ago. Every write already sits on the ref,
// or whole in the outbox, so nothing goes with it. A refused pull (somebody
// else holds the ticket, no remote) stops the press: it never steals.
// copy names the file pulled into the main checkout, the one leave() removes.
type Here = { ok: true; dir: string; copy?: string; leave: () => Promise<void> } | { ok: false; why: string }

// carriedTo: Accept's press and the lane it moves to. Where the ticket has no
// worktree of its own and its newest commit of its own lies beyond the main
// checkout's HEAD, it takes the worktree of the one branch holding that
// commit (acceptTreeFor), and refuses where several do. Branches named after
// the ticket play no part: only where the commit is decides. A HEAD that
// reaches all of them needs no carrier: the move runs in the main checkout.
// now: the ticket where it was just read, in that checkout.
async function ticketHere($: EngineInterface, b: { dir: string; repo: string }, id: string, carriedTo?: string, now?: Look): Promise<Here> {
  const trees = await run($, ['git', 'worktree', 'list', '--porcelain'], b.dir)
  const porcelain = trees?.exitCode === 0 ? trees.stdout : ''
  let own = ownTreeFor(porcelain, id)
  if (own === undefined && carriedTo !== undefined) {
    // Counted against the main checkout's HEAD, not the default branch: only
    // commits the move there cannot reach send it elsewhere, and in a fork
    // whose master lags every later branch holds a merged ticket's commit.
    const beyond = await run($, ['git', 'log', '--branches', '--not', 'HEAD', '--format=%H %s'], b.repo)
    const sha = beyond?.exitCode === 0 ? commitNaming(beyond.stdout, id) : undefined
    if (sha !== undefined) {
      const held = await run($, ['git', 'branch', '--contains', sha, '--format=%(refname:short)'], b.repo)
      const base = branchesFor(porcelain, id).base ?? ''
      const place = acceptTreeFor(porcelain, id, carrierFor({ base, ...(held?.exitCode === 0 ? { holders: held.stdout } : {}) }))
      if ('ambiguous' in place) return { ok: false, why: t.acceptAmbiguous(id, place.ambiguous, carriedTo) }
      own = place.dir
    }
  }
  const dir = own ?? b.repo
  const stays: Here = { ok: true, dir, leave: async () => {} }
  const disk = async () => {
    const shown = await run($, ['jaira', 'show', id, '--json'], dir)
    return diskOf(shown?.exitCode === 0 ? shown.stdout : '')
  }
  const before = now?.dir === dir ? diskOf(now.json) : await disk()
  if (before.state === 'current') return stays
  const pulled = await jaira($, dir, ['pull', id])
  if (!pulled.ok) return { ok: false, why: pulled.why }
  if (own !== undefined || before.state !== 'ref-only') return stays
  const { path } = await disk()
  if (path === '') return stays
  return {
    ok: true,
    dir,
    copy: path,
    leave: async () => {
      const r = await run($, ['git', 'clean', '-fqx', '--', path], dir)
      // A line beside the band, never the message pane: that already holds
      // what the press itself had to say (a refusal, a note that was lost).
      if (r?.exitCode !== 0) await say($, t.copyNotRemoved(id, path, { why: output(r), isUnknown: r === undefined }), { kind: 'copyStays' })
    },
  }
}

// isUnknown: jaira was still running at its time limit, or never started - the
// host does not say which - so it may have done its work.
type Done = { ok: true; out: string } | { ok: false; why: string; isUnknown?: true }

async function jaira($: EngineInterface, cwd: string, args: string[], env?: Record<string, string>): Promise<Done> {
  const r = await run($, ['jaira', ...args], cwd, 30_000, env)
  if (r === undefined) return { ok: false, why: t.noAnswer, isUnknown: true }
  if (r.exitCode !== 0) return { ok: false, why: withoutWarnings(r.stderr || r.stdout) || `jaira exited ${r.exitCode}` }
  return { ok: true, out: withoutWarnings(r.stdout) }
}

// A press's move. Where jaira gave no answer the ticket says whether it went
// through: in `to` it did, and the press goes on from there (J5PZMF).
async function moveTo($: EngineInterface, dir: string, id: string, to: string, ...flags: string[]): Promise<Done> {
  const done = await jaira($, dir, ['move', id, '--to', to, ...flags], BY_PERSON)
  if (done.ok || done.isUnknown !== true) return done
  await say($, t.moveUnknown(id, to))
  const shown = await run($, ['jaira', 'show', id, '--json'], dir)
  const now = shown?.exitCode === 0 ? standOf(shown.stdout).status : undefined
  if (now === undefined) return { ...done, why: t.moveUnread(id, to) }
  if (now !== to) return { ok: false, why: t.moveNot(id, to, now) }
  await say($, t.moveWent(id, to))
  return { ok: true, out: '' }
}

// Whether a press's move found the ticket moved by another session first:
// jaira answers a move to the lane the ticket already sits in with exit 0 and
// '<handle> is already in <lane>' (internal/cli/flow.go), and a second Give
// back or Accept that went on from there would write its note, create its
// follow-ups and hand the work out a second time.
function movedBefore(d: Done, id: string, to: string): boolean {
  return d.ok && d.out.split(/\r?\n/).some(l => l.trim() === `${id} is already in ${to}`)
}

// One ticket as refreshBoard lists it, read by itself: a press from a phone
// waits for this alone, not for every board and every other ticket. 'gone'
// where it does not wait for the person here, 'unread' where nobody can say.
// What was read stays with it for the checks before its move (readNow).
type Look = { dir: string; json: string }
const readNow = new WeakMap<Waiting, Look>()
async function readWaiting($: EngineInterface, id: string): Promise<Waiting | 'gone' | 'unread'> {
  if (!board) return 'unread'
  const dir = await ticketDir($, board, id)
  const shown = await run($, ['jaira', 'show', id, '--json'], dir)
  // Its 5 is a missing ticket and an unreadable file alike.
  if (shown?.exitCode !== 0) return 'unread'
  const json = withoutWarnings(shown.stdout)
  if (parse(json) === undefined) return 'unread'
  // Today's board goes without a name, as in readBoards. A board jaira does
  // not give is no reason to judge the ticket by today's lanes.
  const on = standOf(json).board || 'default'
  const name = on === 'default' ? undefined : on
  const lanes = await run($, ['jaira', 'lanes', ...boardArgs(name), '--json'], board.dir)
  if (lanes?.exitCode !== 0 || !parse<{ lanes?: unknown[] }>(withoutWarnings(lanes.stdout))?.lanes?.length) return 'unread'
  const [w] = snapshotOf(lanes.stdout, `{"tickets":[${json}]}`, [], [], me, name).waiting
  if (w === undefined) return 'gone'
  readNow.set(w, { dir, json })
  return w
}

// Someone else's move came first: nothing of this press is written.
async function movedFirst($: EngineInterface, what: string, id: string, to: string): Promise<void> {
  await fail($, `${what} ${id}`, t.alreadyIn(id, to), { kind: 'decided', what: to })
  await refreshBoard($)
}

// Who hears, beside the person here, what a press says: a decision that came
// from a phone is answered there.
// reasons names what is said for the phone's few words (phone-words.ts): a
// head where it says why the ticket stays, a note where there is more to know.
type Reason = { kind: HeadKind | NoteKind; what?: string }
type Hear = (text: string, reasons: readonly Reason[]) => void
type Reasons = Reason | readonly Reason[]
const asList = (reasons: Reasons): readonly Reason[] => ('kind' in reasons ? [reasons] : reasons)
const listeners = new Set<Hear>()

async function say($: EngineInterface, text: string, reasons: Reasons = []): Promise<void> {
  for (const hear of listeners) hear(text, asList(reasons))
  await update($, noticeAtom, () => text)
  $.ui.toast(text)
}

// A notice that is over leaves the band, unless another took its place.
async function dropNotice($: EngineInterface, text: string): Promise<void> {
  await update($, noticeAtom, n => (n === text ? null : n))
  await update($, noticeOfAtom, n => (n?.text === text ? null : n))
}

// 'Execute still at work' is over once its ticket left the lane it was
// pressed in, whether or not that Execute ever comes back. A ticket on no
// board is filed away - where every board could be read.
async function settleNotice($: EngineInterface, boards: { list: string }[], isWhole: boolean): Promise<void> {
  const of = await read($, noticeOfAtom)
  if (of === null) return
  const lane = boards.flatMap(b => parse<{ tickets?: { handle: string; status: string }[] }>(withoutWarnings(b.list))?.tickets ?? []).find(x => x.handle === of.id)?.status
  if (lane === undefined ? isWhole : lane !== of.lane) await dropNotice($, of.text)
}

// Text a person reads whole, an error or an explanation: a pane of its own
// with a heading, the text wrapped, and Close. Where no pane fits, a toast
// carries it.
async function show($: EngineInterface, title: string, text: string): Promise<void> {
  await update($, messageAtom, () => ({ title, text }))
  const opened = await $.ui.open({ id: MESSAGE, title, focus: true, closeOnEscape: true })
  if (!opened.isPlaced) $.ui.toast(`${title}: ${text}`)
}

// A ticket waiting for a person, this one's or a teammate's.
async function waitingTicket($: EngineInterface, id: string | null): Promise<Waiting | undefined> {
  const view = await read($, boardAtom)
  return [...(view?.waiting ?? []), ...(view?.theirs ?? [])].find(w => w.id === id)
}

async function fail($: EngineInterface, what: string, why: string, reasons: Reasons = { kind: 'failed' }): Promise<void> {
  for (const hear of listeners) hear(`${t.failed(what)}: ${why}`, asList(reasons))
  await update($, noticeAtom, () => null)
  await show($, t.failed(what), why)
}

// The person pressed Accept: that press is the human exit the lane asks for,
// and nothing more. Accept moves the ticket to its next lane (snapshotOf sets
// acceptTo), one step: from signoff to done, from a person's lane mid-board
// on to the lane after it (M5JSE9), never past review and signoff - only
// through the approval lanes a requires-approval names, a move each
// (acceptVia, 6E52FW). The gates run first as a
// dry run; --force follows only when the human exit is all they refuse, so
// an open definition-of-done item or plan step still stops the press.
// refused: where a gate's refusal goes instead of the message pane - the
// Acceptance pane shows it beside the choices it keeps.
type Refused = (why: string, reason?: Reason) => Promise<void>

// before: what runs in the ticket's checkout ahead of the gates - the
// 'seen by a person' items the person ticked (DKMG91), so the dry run already
// counts them; a reason it gives stops the press as a gate's refusal does.
// onMoved: as for Give back, called once the ticket moved - the Acceptance
// pane closes then, and does not wait for a new worker to start.
async function accept($: EngineInterface, w: Waiting, share: number, after?: (dir: string) => Promise<void>, refused?: Refused, before?: (dir: string) => Promise<string | undefined>, onMoved?: () => Promise<void>): Promise<void> {
  if (!board || w.acceptTo === null) return
  const here = await ticketHere($, board, w.id, w.acceptTo, readNow.get(w))
  if (!here.ok) {
    await fail($, `${t.accept} ${w.id}`, here.why, { kind: 'again' })
    return
  }
  try {
    const away = w.acceptWakes ? await whyNotThere($, w.id, w.lane) : undefined
    const why = away?.text ?? await before?.(here.dir)
    if (why !== undefined) {
      const reason: Reason = away?.reason ?? { kind: 'refused', what: why }
      await (refused !== undefined ? refused(why, reason) : fail($, `${t.accept} ${w.id}`, why, reason))
      return
    }
    await accepting($, w, w.acceptTo, share, here.dir, after, refused, onMoved)
  } finally {
    await here.leave()
  }
}

async function accepting($: EngineInterface, w: Waiting, to: string, share: number, dir: string, after?: (dir: string) => Promise<void>, onRefused?: Refused, onMoved?: () => Promise<void>): Promise<void> {
  // The approval lanes on the way first, one move each, so each records its
  // own approval: a gate refusing one of them stops the press there, and
  // the ticket waits in that lane for the person, its earlier approvals kept.
  // A press that stops partway says where the ticket got to: the moves it
  // made stand, and the band, the ticket and the teamlead hear of them.
  let at = w.lane
  const partly = async (end: string) => {
    if (at === w.lane) return
    await jaira($, dir, ['note', w.id, `cockpit: ${t.acceptedNote(w.lane, at)}; ${oneLine(end)}`])
    void wake($, t.toSessionAccepted(w.id, w.lane, at, end))
    await refreshBoard($)
  }
  // onRefused says nothing was changed: only while that is so.
  const stopped = async (why: string, isUnknown = false) => {
    await partly(`${t.stoppedBefore(to)}: ${why}`)
    const reason: Reason = isUnknown ? { kind: 'unclear' } : { kind: 'refused', what: why }
    await (onRefused !== undefined && at === w.lane && !isUnknown ? onRefused(why, reason) : fail($, `${t.accept} ${w.id}`, why, reason))
  }
  // Where there are approval lanes to pass, the signoff hold comes before
  // any move - it says nothing was moved, and that must stay true - and
  // after the gates, never before: every lane of the chain and the last one
  // are tried from where the ticket is first, so an open definition-of-done
  // item opens no pull request either. The approvals the chain itself writes
  // are not there yet, so that refusal is left to the step that writes them.
  // Asked as the person's: under the mandate it would be judged as the teamlead's.
  const refusalTo = async (lane: string, also: readonly string[] = []) => {
    const dry = await run($, ['jaira', 'move', w.id, '--to', lane, '--dry-run', '--json'], dir, 30_000, BY_PERSON)
    return dry === undefined ? t.gatesUnread : dry.exitCode === 0 ? undefined : otherRefusal(dry.stderr || dry.stdout, also)
  }
  const chained = (w.acceptVia ?? []).length > 0
  if (chained) {
    for (const lane of [...(w.acceptVia ?? []), to]) {
      const stop = await refusalTo(lane, ['needs_approval'])
      if (stop !== undefined) return stopped(stop)
    }
    if (await heldInSignoff($, w, dir)) return
  }
  for (const via of w.acceptVia ?? []) {
    const stop = await refusalTo(via)
    if (stop !== undefined) return stopped(stop)
    const moved = await moveTo($, dir, w.id, via, '--force')
    if (!moved.ok) return stopped(moved.why, moved.isUnknown)
    at = via
  }
  const refused = await refusalTo(to)
  if (refused !== undefined) return stopped(refused)
  // After the gates, never before: a ticket an open definition-of-done item
  // still refuses opens no pull request either.
  if (!chained && await heldInSignoff($, w, dir)) return
  const turn = ++acceptTurns
  const done = await moveTo($, dir, w.id, to, '--force')
  if (movedBefore(done, w.id, to)) {
    await partly(`${w.id} was already in ${to}`)
    await movedFirst($, t.accept, w.id, to)
    return
  }
  if (done.ok) {
    await onMoved?.()
    // What the person decided on the review's notes goes onto the ticket once
    // it is accepted, as Give back writes it once the ticket went back: a
    // refused or failed Accept writes nothing and creates no follow-up.
    if (after !== undefined) await after(dir)
    // Into a lane an agent works, the ticket's worker goes on there (AZ549X);
    // anywhere else what runs next is the teamlead's to decide, never the
    // button's.
    const head = t.accepted(w.id, to)
    const h = w.acceptWakes
      ? await handOver($, w.id, { text: acceptedMessage(w.id, w.lane, to), head, handed: t.acceptedBy(head, 'old'), what: `'go on in ${to}'` }, share, dir)
      : undefined
    await say($, h === undefined ? head : h.said ?? t.acceptedBy(head, h.who), h?.note)
    // A pull request or a landing follows only the move that ends the work.
    const next = w.acceptEnds ? await afterAccept($, w.id, dir, turn) : { said: [], outcome: {} }
    // On the ticket first: a teamlead in another session reads it there, where the cockpit's own session is not its own.
    const noted = await jaira($, dir, ['note', w.id, `cockpit: ${t.acceptedNote(w.lane, to)}${h === undefined ? '' : `; goes on with ${t.whom(h.who)} - ${h.why}`}`])
    if (!noted.ok) await say($, t.acceptNoteLost(w.id, noted), { kind: 'noteLost' })
    // This session, the teamlead's, hears of it once the press has done all it
    // does: at once where it has to go on from there, else in passing. A lane
    // nobody works by itself is left to it too.
    await tell($, w.id, t.toSessionAccepted(w.id, w.lane, to, next.said.join('; '), h && t.workerIs(h.who, h.worker)), t.briefAccepted(w.id, w.lane, to, next.said.join('; ')), {
      ...next.outcome,
      open: next.outcome.open === true || w.acceptIdle === true,
      wrong: next.outcome.wrong === true || !noted.ok || (h !== undefined && leftToDo(h)),
    })
  } else {
    await partly(`${t.stoppedBefore(to)}: ${done.why}`)
    await fail($, `${t.accept} ${w.id}`, done.why, done.isUnknown ? { kind: 'unclear' } : { kind: 'refused', what: done.why })
  }
  await refreshBoard($)
}

// On a board whose .jaira/pr-when says signoff (JG3REW) the pull request
// opens while the ticket is in signoff, and done waits until its review round
// is settled. So Accept there does one of three things before any move: no
// pull request yet — it starts the pr lane and the ticket stays in signoff;
// one open and not settled — it says what is in the way and moves nothing;
// settled — it accepts as everywhere else. Another ticket on the branch not
// in signoff yet, or a forge that cannot be asked, holds it too: done would
// otherwise pass a review nobody could see. Known limit: a pull request
// merged or closed while its branch is still ahead of the base (a squash
// merge, an origin not fetched) is held as well — the forge still lists it,
// jaira pr shows none open, and which it is a person tells: they move the
// ticket by hand. Answers whether it held the ticket. A board saying done, a
// .jaira/pr saying none, a board without a signoff lane before done, and a
// board whose pr-when cannot be read are not touched.
async function heldInSignoff($: EngineInterface, w: Waiting, dir: string): Promise<boolean> {
  if (!board || w.acceptTo === null || !w.acceptEnds) return false
  const b = board
  // Without a note the line says that the pull request's review is still open.
  const hold = async (why: string, note?: Note) => {
    await fail($, `${t.accept} ${w.id}`, `${why}\n${t.staysInLane(w.id, w.lane)}`, note === undefined ? { kind: 'notYet' } : [{ kind: 'notYet' }, note])
    return true
  }
  // A pr-when that cannot be read counts as done (decided 22.11.): Accept
  // runs on every board, and a broken roles read must not stop every Accept
  // everywhere for the few boards that say signoff.
  const roles = await run($, ['jaira', 'roles', 'list', '--json'], b.dir, 30_000)
  if (roles?.exitCode !== 0 || prWhenOf(roles.stdout) !== 'signoff') return false
  const lanes = await run($, ['jaira', 'lanes', ...boardArgs(w.board), '--json'], b.dir)
  if (lanes?.exitCode !== 0) return hold(`jaira lanes: ${output(lanes)}`, { kind: 'prUnchecked' })
  if (lanesBetween(lanes.stdout, 'signoff', w.acceptTo).length === 0) return false
  const trees = await run($, ['git', 'worktree', 'list', '--porcelain'], b.dir)
  const porcelain = trees?.exitCode === 0 ? trees.stdout : ''
  const decided = await decideStep($, b, w.id, 'signoff', porcelain)
  if ('failed' in decided) return hold(decided.failed, decided.note)
  const { step, branch, hint, note, land, pending, has } = decided
  if (land) return false
  if (branch !== undefined && pending !== undefined && pending.length > 0) return hold(t.prWaitsSignoff(branch, pending), { kind: 'waitsFor', what: pending.join(', ') })
  if (step === 'pr' && branch !== undefined) {
    // No lock against a second press while the lane still runs (CRASZS,
    // decided 22.11.): gh and glab refuse a second pull request for one
    // branch, so a double press costs a second agent's tokens at most.
    const failed = await startPrLane($, b, w.id, branch, false, porcelain)
    if (failed !== undefined) return hold(failed.failed, failed.note)
    await say($, t.prOpensInSignoff(w.id, branch), { kind: 'notYet' })
    const noted = await jaira($, dir, ['note', w.id, `cockpit: Accept pressed; opening the pull request for ${branch}, the ticket stays in ${w.lane}`])
    await tell($, w.id, t.toSessionPrInSignoff(w.id, branch), t.briefPrInSignoff(w.id, branch), { wrong: !noted.ok })
    return true
  }
  if (has === true && branch !== undefined) {
    const r = await run($, ['jaira', 'pr', branch, '--json'], b.repo, 60_000)
    const open = r?.exitCode === 0 ? pullRequestsOf(r.stdout) : undefined
    if (open === undefined) return hold(t.prUnchecked(`jaira pr: ${output(r)}`), { kind: 'prUnchecked' })
    // The forge lists a pull request of this branch in some state or from
    // some fork, and none is open from origin: merged, closed, or somebody
    // else's of the same name. Whose round that is, a person tells.
    if (open.length === 0) return hold(t.prElsewhere(branch), { kind: 'prUnchecked' })
    const unsettled = open.flatMap(p => (p.settled ? [] : p.unsettled.map(u => `#${p.number}: ${u}`)))
    return unsettled.length > 0 ? hold(t.notSettled(branch, unsettled)) : false
  }
  return hint ? hold(hint, note) : false
}

// What a command said when it failed, for the message pane: its error, else
// its output, else that it gave no answer: still running at its time limit, or
// never started.
function output(r: Awaited<ReturnType<typeof run>>): string {
  return (r?.stderr || r?.stdout || 'no answer in time').trim()
}

// The repository a pull request of this board goes to and the branch it
// goes into, fetched: `upstream/main` in a fork, `origin/master` otherwise —
// what "ahead" is counted against. undefined where origin is missing or no
// forge can be told (the caller counts against the local base then, and a
// pull request cannot be opened anyway); a string says why it failed.
type Target = { on: Forge; repo: string; host?: string; base: string }

// The forge of origin and the repository its pull requests go to - the
// parent in a fork; undefined where no forge can be told, a string where the
// forge did not answer. host is set on GitHub Enterprise and behind an ssh
// alias on GitLab: every later call names it with the repository (onHost), or
// the tool asks github.com or gitlab.com.
async function forgeRepo($: EngineInterface, repoDir: string): Promise<{ on: Forge; repo: string; host?: string } | string | undefined> {
  const said = await run($, ['jaira', 'roles', 'forge', '--json'], repoDir)
  // Exit 3 is jaira's "no forge can be told"; anything else is a failure.
  if (said?.exitCode === 3) return undefined
  if (said?.exitCode !== 0) return `jaira roles forge: ${output(said)}`
  // The mod also runs beside an older jaira, which answers a command it does
  // not know with the help of 'roles' and exit 0.
  if (parse(withoutWarnings(said.stdout)) === undefined) return t.noRolesForge
  const origin = originOf(said.stdout)
  if (origin === undefined) return undefined
  const { on, host } = origin
  const view = await run($, repoViewCommand(on, origin.repo), repoDir, 30_000)
  const repo = view?.exitCode === 0 ? targetRepoOf(on, view.stdout) : undefined
  return repo === undefined ? `${on === 'github' ? 'gh' : 'glab'} repo view: ${output(view)}` : { on, repo, host }
}

async function pullTarget($: EngineInterface, repoDir: string): Promise<Target | string | undefined> {
  const found = await forgeRepo($, repoDir)
  if (found === undefined || typeof found === 'string') return found
  const { on, repo, host } = found
  const tool = on === 'github' ? 'gh' : 'glab'
  const targetView = await run($, repoViewCommand(on, onHost(on, repo, host)), repoDir, 30_000)
  const branch = targetView?.exitCode === 0 ? defaultBranchOf(on, targetView.stdout) : undefined
  if (branch === undefined) return `${tool} repo view ${repo}: ${(targetView?.stderr || 'no default branch').trim()}`
  const remotes = await run($, ['git', 'remote', '-v'], repoDir)
  const remote = remotes?.exitCode === 0 ? remoteFor(remotes.stdout, repo) : undefined
  if (remote === undefined) return t.noRemoteFor(repo)
  const fetched = await run($, ['git', 'fetch', remote, branch], repoDir, 60_000)
  if (fetched?.exitCode !== 0) return `git fetch ${remote} ${branch}: ${output(fetched)}`
  return { on, repo, host, base: `${remote}/${branch}` }
}

// Which step the press starts, and on which branch: the ticket's branch
// found, counted against the pull request's target, its tickets read, its
// pull requests asked for — stepAfterAccept (board.ts) decides from that.
// A forge that cannot be asked leaves the pull request unchecked: the rule
// gets undefined for it, and the hint says why no pull request was looked
// at. A string is a failure: no pull request is opened, and the pane says why.
//
// A board whose .jaira/pr says none (XB97NJ) takes no pull requests: the pr
// lane lands the branch instead, behind 'jaira roles pr-gate'. Landing needs
// a remote, not a forge: a host that names no forge lands on origin, as
// jaira-role-pr does there. What the role cannot land past stops here too,
// with its reason — no origin at all, a forge that does not answer (whether
// origin is a fork cannot be told), a fork whose parent no remote points at.
// The step is the same 'pr' and `land` says which of the two it is.
type Decided = { step: StepAfterAccept; branch?: string; hint: string; note?: Note; land?: boolean; pending?: string[]; has?: boolean }
// What stopped a step, as the person reads it and as the phone says it.
type Failed = { failed: string; note: Note }

// The logbook files of these tickets as they lie on disk in the branch's
// worktree: a restore takes the file away there before any commit says so.
// Without a worktree, as the branch holds them.
async function logbookOf($: EngineInterface, dir: string, branch: string, porcelain: string, ids: readonly string[]): Promise<string> {
  const wt = worktreeOfBranch(porcelain, branch)
  const isThere = async (path: string) => await $.fs.exists(path).catch(() => false)
  if (wt === undefined || !(await isThere(wt))) {
    const held = await run($, ['git', 'ls-tree', '-r', '--name-only', branch, '.jaira/logbook'], dir)
    return held?.exitCode === 0 ? held.stdout : ''
  }
  const listed = await run($, ['git', 'ls-files', '-z', '--cached', '--others', '--', ':(glob)**/.jaira/logbook/**'], wt)
  const files = (listed?.exitCode === 0 ? listed.stdout : '').split('\0').filter(f => ids.some(id => inLogbook(f, id)))
  const onDisk = await Promise.all(files.map(f => isThere(`${wt}/${f}`)))
  return files.filter((_, i) => onDisk[i]).join('\n')
}

// Which tickets no board lists may still be open, each with why. Past done is
// only what is in the logbook, as 'jaira roles pr-gate' has it: a rejected
// ticket is filed away too, in the archive, and holds.
// Where jaira has no answer, the branch's logbook files (logbook) give it: this
// checkout may not have the file yet, or no longer the ticket's board.
// Everything else holds: a ticket on a board not read or not in this checkout,
// one whose file here is damaged - jaira then finds none - and a scope that is
// no ticket.
async function doubtsOf($: EngineInterface, dir: string, ids: readonly string[], logbook: string, missing: readonly Missing[]): Promise<string[]> {
  const doubts = await Promise.all(ids.map(async id => {
    const shown = await run($, ['jaira', 'show', id, '--json'], dir, 30_000)
    if (shown?.exitCode !== 0) return inLogbook(logbook, id) ? [] : [t.mayBePending(id, `jaira show: ${saidBy(shown)}`)]
    const away = parse<{ filed_away?: string }>(withoutWarnings(shown.stdout))?.filed_away
    if (away) return inLogbook(away, id) ? [] : [t.isRejected(id)]
    return [t.mayBePending(id, missing.map(unread).join('; ') || t.onNoList)]
  }))
  return doubts.flat()
}

async function decideStep($: EngineInterface, b: { dir: string; repo: string }, id: string, when: 'signoff' | 'done', porcelain: string): Promise<Decided | Failed> {
  const found = branchesFor(porcelain, id)
  const asked = await pullTarget($, b.repo)
  // Under none a reason is held until there is something to land: a branch
  // with nothing ahead, or a ticket still open, is no failure.
  const target = typeof asked === 'string' ? undefined : asked
  // Without a forge to name it, the base is origin's default branch — what
  // 'pr-gate --land' and jaira-role-pr read — and the local one only where
  // origin has none to show.
  const base = target?.base ?? await originDefault($, b.repo) ?? found.base
  // The base decides, as the gate does: this checkout's .jaira/pr may be the
  // branch's own word for itself.
  const land = base !== undefined && await landsWithoutPullRequest($, b.repo, base)
  if (typeof asked === 'string' && !land) return { step: stepAfterAccept(0, [], undefined), hint: t.prUnchecked(asked), note: { kind: 'prUnchecked' } }
  // Several branches that could each be the ticket's: Accept picks none, as
  // Give back picks none (Alex, QTQW15) — a pull request for a branch stacked
  // on the ticket's proposes another ticket's work. The press says which.
  const carrier = await ticketBranch($, b, id, porcelain, base, found.base ?? '')
  if (carrier !== undefined && 'ambiguous' in carrier) return { step: 'none', hint: t.branchAmbiguous(id, carrier.ambiguous), note: { kind: 'branchUnclear' } }
  const branch = carrier?.branch
  if (branch === undefined || base === undefined || branch === found.base) return { step: 'none', hint: '' }
  // One subject per commit ahead: the count and the tickets in one walk.
  const subjects = await run($, ['git', 'log', '--format=%s', `${base}..${branch}`], b.repo)
  if (subjects?.exitCode !== 0) return { failed: `git log ${base}..${branch}: ${output(subjects)}`, note: { kind: 'prUnchecked' } }
  const ahead = subjects.stdout.split('\n').filter(Boolean).length
  if (ahead === 0) return { step: 'none', branch, hint: '' }
  const { boards, missing } = await readBoards($, b.dir, { timeoutMs: 30_000 })
  const { pending, unknown } = pendingOf(boards, ticketsNamed(subjects.stdout), when)
  if (pending.length > 0) return { step: stepAfterAccept(ahead, pending, false), branch, hint: land ? t.landWaits(branch, pending) : t.prWaits(branch, pending), note: { kind: 'waitsFor', what: pending.join(', ') }, land, pending }
  const logbook = unknown.length === 0 ? '' : await logbookOf($, b.dir, branch, porcelain, unknown)
  const doubts = await doubtsOf($, b.dir, unknown, logbook, missing)
  if (doubts.length > 0) return { failed: doubts.join('\n'), note: { kind: 'prUnchecked' } }
  if (land && typeof asked === 'string') return { failed: t.cannotLand(asked), note: { kind: 'noPr' } }
  if (land && target === undefined) {
    const origin = await run($, ['git', 'remote', 'get-url', 'origin'], b.repo)
    if (origin?.exitCode !== 0) return { failed: t.cannotLand(t.noOrigin), note: { kind: 'noPr' } }
  }
  if (land) return { step: stepAfterAccept(ahead, pending, false), branch, hint: '', land }
  if (target === undefined) return { failed: t.noForge(branch), note: { kind: 'noPr' } }
  const cmd = pullRequestsCommand(target.on, onHost(target.on, target.repo, target.host), branch)
  const listed = await run($, cmd, b.repo, 30_000)
  const has = listed?.exitCode === 0 ? hasPullRequest(listed.stdout) : undefined
  return { step: stepAfterAccept(ahead, pending, has), branch, ...(has === undefined ? { hint: t.prUnchecked(`${cmd[0]}: ${output(listed)}`), note: { kind: 'prUnchecked' } } : { hint: '' }), has }
}

// What the press starts once the ticket is in done, without a further word
// from the person: a pull request, where stepAfterAccept (board.ts) says the
// ticket's branch needs one, and nothing else. A pull request is opened only
// from here — a press of Accept is a person's — by the pr lane of spawn.sh.
// The next ticket is never started from here: which one runs next is the
// teamlead's call (X6JHQX), so without a pull request to open the press adds
// nothing to its "accepted" but why none was opened, where there is a reason. A step that cannot run
// starts nothing and says why in the message pane; the ticket stays in done,
// where the press put it: accepted is accepted, and what follows is the
// person's to start by hand then. It answers what it said, for the line
// Accept hands this session, and what of it the teamlead has to act on: a pull
// request that is not there, tickets that waited for this one, and steps the
// ticket owes after done.
async function afterAccept($: EngineInterface, id: string, dir: string, turn: number): Promise<{ said: string[]; outcome: Outcome }> {
  if (!board) return { said: [], outcome: {} }
  const step = await prAfterAccept($, board, id, turn)
  // next reads one board, and a ticket may wait for one on another.
  const waited = await Promise.all((lastLook?.boards ?? [{ name: undefined, lanes: '' }]).map(async b => {
    const next = await run($, ['jaira', 'next', '--all', ...boardArgs(b.name), '--json'], dir, 30_000)
    return next?.exitCode === 0 ? unblockedBy(next.stdout, b.lanes, id) : undefined
  }))
  const isRead = lastLook?.isWhole !== false && !waited.includes(undefined)
  const startable = waited.flatMap(ids => ids ?? [])
  const shown = await run($, ['jaira', 'show', id, '--json'], dir)
  const owed = shown?.exitCode === 0 ? owedOf(shown.stdout) : []
  if (owed.length > 0) for (const hear of listeners) hear(`${id}: ${t.afterDone(owed)}`, [{ kind: 'afterDone', what: String(owed.length) }])
  return {
    said: [
      ...(step.said === '' ? [] : [step.said]),
      ...(startable.length > 0 ? [t.startable(startable)] : []),
      ...(isRead ? [] : [t.nextUnread]),
      ...(owed.length > 0 ? [t.afterDone(owed)] : []),
    ],
    outcome: { startable, open: owed.length > 0, wrong: step.wrong || !isRead },
  }
}

// Accepts and the pr agents they start, in the order they happened.
let acceptTurns = 0
const prLanes = new Map<string, number>()
async function prAfterAccept($: EngineInterface, b: { dir: string; repo: string }, id: string, turn: number): Promise<{ said: string; wrong: boolean }> {
  const trees = await run($, ['git', 'worktree', 'list', '--porcelain'], b.dir)
  const decided = await decideStep($, b, id, 'done', trees?.exitCode === 0 ? trees.stdout : '')
  const stuck = async ({ failed, note }: Failed) => {
    await fail($, t.afterAccept(id), `${failed}\n${t.staysDone(id)}`, note)
    return { said: t.afterAcceptFailed(id), wrong: true }
  }
  const said = async (text: string, wrong: boolean, note: Note) => {
    await say($, text, note)
    return { said: text, wrong }
  }
  if ('failed' in decided) return stuck(decided)
  const { step, branch, hint, note, land, pending } = decided
  // No pull request to open: only why not, where there is a reason.
  // One that waits for the branch's other tickets is as it should be.
  if (step !== 'pr' || branch === undefined) return hint ? said(t.acceptedNoPr(id, hint), (pending ?? []).length === 0, note ?? { kind: 'prUnchecked' }) : { said: '', wrong: false }
  // Several tickets of one branch accepted at once each find the others done:
  // the first starts the one agent the branch needs. One started before this
  // ticket was accepted is not that agent.
  if ((prLanes.get(branch) ?? 0) > turn) return { said: '', wrong: false }
  prLanes.set(branch, ++acceptTurns)
  const failed = await startPrLane($, b, id, branch, land === true, trees?.exitCode === 0 ? trees.stdout : '')
  if (failed !== undefined) {
    prLanes.delete(branch)
    return stuck(failed)
  }
  return land ? said(t.landStarted(id, branch), false, { kind: 'landStarted' }) : said(t.prStarted(id, branch), false, { kind: 'prStarted' })
}

// The pr lane of spawn.sh on the ticket's branch, in the worktree that
// carries it — the role pushes from there — checked out again beside the
// repository where it went after done. A pull request it opens is looked for
// afterwards (followPullRequest), so the teamlead hears of it once. Answers
// why it could not start, or undefined.
async function startPrLane($: EngineInterface, b: { dir: string; repo: string }, id: string, branch: string, land: boolean, porcelain: string): Promise<Failed | undefined> {
  const bin = await herdr($)
  const script = await spawnScript($)
  if (bin === undefined || script === undefined) return { failed: land ? t.landNeedsHerdr(branch) : t.prNeedsHerdr(branch), note: { kind: 'noPr' } }
  let wt = porcelain ? worktreeOfBranch(porcelain, branch) : undefined
  if (wt === undefined) {
    wt = newWorktreeFor(b.repo, branch)
    const added = await run($, ['git', 'worktree', 'add', wt, branch], b.repo, 60_000)
    if (added?.exitCode !== 0) return { failed: `git worktree add ${wt} ${branch}: ${output(added)}`, note: { kind: 'prFailed' } }
  }
  const r = await run($, [...script, '--no-worktree', ...await parentArgs($), id.toLowerCase(), id, 'pr', wt], wt, 120_000)
  if (r?.exitCode !== 0) return { failed: `spawn.sh: ${output(r).slice(-160)}`, note: { kind: 'prFailed' } }
  if (!land) followPullRequest($, id, branch, b.repo, PR_LOOKS)
  return undefined
}

// ── following a pull request (CRASZS) ────────────────────────────────────
//
// The cockpit wakes nobody for a pull request's changes: the Overview shows
// where each stands (readPrs), and the teamlead follows one itself with
// 'jaira pr --watch' under a Monitor. What the cockpit adds is the one line
// that says a pull request is there to follow — once per pull request, kept
// in the store so a restarted session does not say it again. It comes from
// two places: a pull request the pr lane opens after Accept, looked for a
// bounded number of times (the lane runs in a Herdr tab whose report never
// reaches this session), and an agent's report that names one.
const PR_LOOK_EVERY_MS = 60_000
const PR_LOOKS = 20
const FOLLOWED_PREFIX = 'pr-followed:'

function followPullRequest($: EngineInterface, id: string, branch: string, repo: string, looks: number): void {
  if (looks <= 0) return void wake($, t.noPrSeen(id, branch, `looked for ${PR_LOOKS} minutes`))
  $.clock.after(PR_LOOK_EVERY_MS, () => void lookForPullRequest($, id, branch, repo, looks - 1))
}

async function lookForPullRequest($: EngineInterface, id: string, branch: string, repo: string, looks: number): Promise<void> {
  const r = await run($, ['jaira', 'pr', branch, '--json'], repo, 60_000)
  // No forge, no gh, no sign-in (exit 3), a usage error (2): asking again
  // changes nothing. A forge that failed (1) or a call that timed out may
  // answer next minute.
  if (r !== undefined && r.exitCode !== 0 && r.exitCode !== 1) return void wake($, t.noPrSeen(id, branch, `jaira pr: ${output(r).slice(-160)}`))
  const open = r?.exitCode === 0 ? pullRequestsOf(r.stdout)?.[0] : undefined
  if (open === undefined) return followPullRequest($, id, branch, repo, looks)
  await handPr($, open.number, open.tickets.length > 0 ? open.tickets : [id])
}

// The pull requests a report names by address, asked of jaira one by one:
// the first that is this repository's own (jaira pr reads the forge origin
// leads to, a fork's parent included), open, and whose address is the one
// the report wrote is handed over. A report quoting another project's pull
// request hands nothing over for it. After the report, not inside it: the
// forge's answer must not hold up the report reaching this session.
async function followNamed($: EngineInterface, named: { number: number; url: string }[], ticket: string): Promise<void> {
  const dir = board?.repo ?? (await project($))
  for (const { number, url } of named) {
    const r = await run($, ['jaira', 'pr', '--number', String(number), '--json'], dir, 60_000)
    const pr = r?.exitCode === 0 ? pullRequestsOf(r.stdout)?.[0] : undefined
    if (pr === undefined || !sameAddress(pr.url, url)) continue
    await handPr($, number, pr.tickets.length > 0 ? pr.tickets : [ticket])
    return
  }
}

// Hands a pull request to the teamlead, in passing: one that is open and waits
// for its review and its checks needs nobody yet. Nothing where this project's
// pull request was handed over before.
async function handPr($: EngineInterface, n: number, tickets: string[]): Promise<void> {
  const key = `${FOLLOWED_PREFIX}${await project($)}:${n}`
  if (await isMarked($, key, handed => handed !== undefined)) return
  await mark($, key, true)
  await tell($, tickets[0]!, t.followPr(n, tickets), t.briefPr(n, tickets), {})
}

// origin's default branch as a remote-tracking name: origin/HEAD where it
// resolves, else origin/main or origin/master; undefined when origin has
// none of them here.
async function originDefault($: EngineInterface, repo: string): Promise<string | undefined> {
  const head = await run($, ['git', 'rev-parse', '--abbrev-ref', '--verify', '-q', 'refs/remotes/origin/HEAD'], repo)
  if (head?.exitCode === 0 && head.stdout.trim()) return head.stdout.trim()
  const refs = await run($, ['git', 'for-each-ref', '--format=%(refname:short)', 'refs/remotes/origin/main', 'refs/remotes/origin/master'], repo)
  if (refs?.exitCode !== 0) return undefined
  return refs.stdout.split('\n').map(l => l.trim()).find(l => l === 'origin/main') ?? refs.stdout.split('\n').map(l => l.trim()).find(l => l === 'origin/master')
}

// Whether .jaira/pr says none as base holds it, read as jaira reads it: the
// first line that is neither blank nor a comment, a byte order mark dropped,
// exactly 'none'. No such file in base, or anything else in it, is the pull
// request path, as before. Read from the base, as 'jaira roles pr-gate
// --land' reads it, never off this checkout's disk.
async function landsWithoutPullRequest($: EngineInterface, repo: string, base: string): Promise<boolean> {
  const shown = await run($, ['git', 'show', `${base}:.jaira/pr`], repo)
  if (shown?.exitCode !== 0) return false
  const word = shown.stdout.replace(/^\uFEFF/, '').split('\n').map(l => l.trim()).find(l => l !== '' && !l.startsWith('#'))
  return word === 'none'
}

// The person's jaira settings, where jaira reads them: JAIRA_HOME, else
// ~/.jaira. undefined where there is no file.
async function settingsJson($: EngineInterface): Promise<string | undefined> {
  try {
    return await $.fs.read(`${await jairaHome($)}/settings.json`)
  } catch {
    return undefined
  }
}

// The last documents pasted into the prompt box: a message arrives with them
// already in its text, one called back from the history as well.
let pasted: string[] = []
let talkLooks = 0

// The tickets talked about, as the boards last read have them. The gate of the
// next step is asked, dry, for the rows on show alone; one it was not asked
// for has no button. Whichever look started last is the one shown.
async function showTalk($: EngineInterface): Promise<void> {
  if (!board || lastLook === undefined) return
  const look = ++talkLooks
  const { boards } = lastLook
  const { dir } = board
  const { prompt, answer } = await read($, talkAtom)
  const found = talkedOf(boards, [...new Set([...prompt, ...answer])])
  const shown = (await read($, talkOpenAtom)) ? found.length : BAND_TICKETS
  const rows = await Promise.all(found.map(async ({ step, ...x }, i): Promise<Talked> => {
    if (step === undefined || i >= shown) return x
    const dry = await run($, ['jaira', 'move', x.id, '--to', step.to, '--dry-run', '--json'], dir, 30_000, BY_PERSON)
    if (dry === undefined) return x
    const why = dry.exitCode === 0 ? undefined : otherRefusal(dry.stderr || dry.stdout)
    return { ...x, step: { ...step, ...(why === undefined ? {} : { missing: missingOf(why) }) } }
  }))
  if (look === talkLooks) await update($, talkAtom, now => ({ ...now, rows }))
}

async function talkOf($: EngineInterface, said: { prompt: string[] } | { answer: string[] }): Promise<void> {
  await update($, talkAtom, now => ({ ...now, ...said }))
  await showTalk($)
  await readMarks($)
}

async function openTalk($: EngineInterface, open: boolean): Promise<void> {
  await update($, talkOpenAtom, () => open)
  if (open) await showTalk($)
  await readMarks($)
}

// The one step of a row, as the person's: from the lane the row showed, and
// from no other - the ticket may have gone on since, and `to` lie behind it.
async function stepOn($: EngineInterface, x: Talked, to: string): Promise<void> {
  if (!board) return
  const what = `${talkWords.step(to)} ${x.id}`
  const here = await ticketHere($, board, x.id)
  if (!here.ok) return fail($, what, here.why)
  try {
    const shown = await run($, ['jaira', 'show', x.id, '--json'], here.dir)
    const now = shown?.exitCode === 0 ? standOf(shown.stdout).status : undefined
    if (now === undefined) return await fail($, what, talkWords.unread(x.id))
    if (now !== x.lane) return await fail($, what, talkWords.left(x.id, x.lane, now))
    const done = await moveTo($, here.dir, x.id, to)
    if (!done.ok) return await fail($, what, done.why)
    await say($, talkWords.moved(x.id, to))
  } finally {
    await here.leave()
    await refreshBoard($)
  }
}

// Each press's own mark in the lock: two presses in the same millisecond -
// the band's Acceptance, then Execute in its pane - must not free each
// other's lock when the first one's BUSY_MS runs out.
let presses = 0

// A press on Accept, Give back, Explain or Discuss: the row's buttons lock, drawn dim,
// until the action has done its part or BUSY_MS has passed; a press on a
// locked row does nothing, so a slow answer is not asked for twice. An action
// that answers 'hold' is done at once but keeps the row locked to BUSY_MS: a
// request sent to this session has no end to wait for, and a double click
// would send it twice. late: what to say when BUSY_MS frees the row while the
// action is still at work - Execute's, so the person sees why it wakes
// (N5ZZP6); other rows, the release row among them, stay silent.
async function once($: EngineInterface, id: string, action: () => Promise<void | 'hold'>, late?: { text: string; lane: string }): Promise<void> {
  const at = `${await $.clock.now()}:${++presses}`
  let took = false
  await update($, busyAtom, busy => {
    took = busy[id] === undefined
    return took ? { ...busy, [id]: at } : busy
  })
  if (!took) return
  // Whether this press's lock was still there to free: a reload may have
  // cleared it, and a later press holds its own.
  let freed = false
  const free = () => update($, busyAtom, busy => {
    if (busy[id] !== at) return busy
    freed = true
    const { [id]: _, ...rest } = busy
    return rest
  })
  let ended = false
  let isSaid = false
  $.clock.after(BUSY_MS, () => void free().then(async () => {
    if (!freed || ended || late === undefined) return
    isSaid = true
    await update($, noticeOfAtom, () => ({ ...late, id }))
    await say($, late.text)
    if (ended) await dropNotice($, late.text)
  }))
  let held = false
  try {
    held = (await action()) === 'hold'
  } finally {
    // A held action is done; only its lock waits for BUSY_MS.
    ended = true
    if (!held) await free()
    if (isSaid) await dropNotice($, late!.text)
  }
}

// The spawn.sh the roles were installed with: the project's own first, as
// the dispatcher's run-lane.sh finds it beside itself. Started through bash,
// not by its name: Windows runs no .sh by itself.
async function spawnScript($: EngineInterface): Promise<string[] | undefined> {
  const tail = '.claude/skills/jaira-dispatcher/scripts/spawn.sh'
  for (const dir of [board?.repo, await home($)]) {
    if (!dir) continue
    if (await $.fs.exists(`${dir}/${tail}`).catch(() => false)) return [await bash($), `${dir}/${tail}`]
  }
  return undefined
}

// On native Windows the Git Bash spawn.sh is written for: a bare `bash` there
// is System32's, which starts WSL. Claude Code names Git Bash in
// CLAUDE_CODE_GIT_BASH_PATH; else it sits three levels above git's exec path
// (<Git>/mingw64/libexec/git-core -> <Git>/bin/bash.exe).
async function bash($: EngineInterface): Promise<string> {
  if ((await $.env.get('OS')) !== 'Windows_NT') return 'bash'
  const named = await $.env.get('CLAUDE_CODE_GIT_BASH_PATH')
  if (named) return named
  const r = await run($, ['git', '--exec-path'], board?.repo ?? '.')
  const git = r?.exitCode === 0 ? r.stdout.trim().replaceAll('\\', '/').replace(/\/[^/]+\/[^/]+\/[^/]+$/, '') : ''
  return git ? `${git}/bin/bash.exe` : 'bash'
}

// Herdr App (herdr-core) sets no HERDR_ENV and has no herdr binary: inside it
// (HC_TERMINAL_ID set) the dispatcher's herdr-hc.sh carries out the same calls
// through hc, beside the spawn.sh this mod starts.
async function herdr($: EngineInterface): Promise<string | undefined> {
  if ((await $.env.get('HERDR_ENV')) === '1') return (await $.env.get('HERDR_BIN_PATH')) || 'herdr'
  if (!(await $.env.get('HC_TERMINAL_ID'))) return undefined
  const script = await spawnScript($)
  return script?.[1]?.replace(/spawn\.sh$/, 'herdr-hc.sh')
}

// server.sh for a ticket whose worker runs on another machine, by the record
// spawn.sh --on leaves beside the pane records; undefined for one worked here.
// none: server.sh says for sure that no worker runs there and none started.
type There = (args: string[], timeoutMs: number) => Promise<{ ok: true; out: string } | { ok: false; why: string; none?: boolean }>
async function thereFor($: EngineInterface, id: string): Promise<There | undefined> {
  const repo = board?.repo
  if (!repo || !(await $.fs.exists(`${repo}/.git/jaira/server/${id}`).catch(() => false))) return undefined
  const script = await spawnScript($)
  return async (args, timeoutMs) => {
    if (script === undefined) return { ok: false, why: 'its worker runs on another machine, and no server.sh was found here (jaira roles install)' }
    const r = await run($, [script[0]!, script[1]!.replace(/spawn\.sh$/, 'server.sh'), 'tell', '--root', repo, ...args], repo, timeoutMs)
    if (r?.exitCode === 0) return { ok: true, out: r.stdout.trim().split('\n').at(-1) ?? '' }
    const last = (r?.stderr || r?.stdout || '').trim().split('\n').at(-1)
    return { ok: false, why: r === undefined ? 'server.sh gave no answer in time' : last?.replace(/^server\.sh: /, '') || 'server.sh failed', none: r?.exitCode === 3 }
  }
}

// Before a move that hands a ticket to its worker on another machine: why it
// could not get there - the machine off, a dialog, no room for a new worker -
// for moved, the ticket would lie in its lane with nobody at it. The answer
// can take longer than the press holds its row, so the lane is read again.
// undefined: go on, as for every ticket worked here.
async function whyNotThere($: EngineInterface, id: string, lane: string): Promise<{ text: string; reason: Reason } | undefined> {
  const there = await thereFor($, id)
  if (there === undefined || !board) return undefined
  const asked = await there(['--check', id], 300_000)
  if (!asked.ok) return { text: asked.why, reason: { kind: 'again' } }
  const shown = await run($, ['jaira', 'show', id, '--json'], await ticketDir($, board, id))
  const stand = shown?.exitCode === 0 ? standOf(shown.stdout) : undefined
  return stand?.status === lane ? undefined
    : stand?.status === undefined ? { text: output(shown), reason: { kind: 'again' } }
    : { text: t.movedMeanwhile(id, lane, stand.status), reason: { kind: 'decided', what: stand.status } }
}

// The parent a tab this mod starts reports to: this session, by its
// messaging socket — the address spawn.sh and SendMessage take, as a
// teamlead's spawn.sh hands its workers. A question or a report then arrives
// here instead of waiting in a tab nobody looks at (T5QN9P). No socket, or
// one whose file is gone: no parent at all, and the tab asks in itself as
// before — spawn.sh refuses a parent nobody listens on, and would start no
// tab at all.
async function parentArgs($: EngineInterface): Promise<string[]> {
  const socket = await $.env.get('CLAUDE_CODE_MESSAGING_SOCKET')
  const live = socket ? await $.fs.exists(socket).catch(() => false) : false
  return live ? ['--parent', `uds:${socket}`] : ['--no-parent']
}

// Explain a review finding, or talk an open question through, in a Herdr tab
// of its own: the teamlead's chat is not where that conversation belongs.
// Without Herdr this session is asked instead: Explain by a subagent, which
// writes the same note a tab would; Discuss here, since a subagent cannot
// talk with a person. hear gets what became of the press.
async function openChat($: EngineInterface, id: string, kind: 'explain' | 'discuss', back = 'in-progress', hear: (text: string, came: HeadKind) => void = () => {}): Promise<void | 'hold'> {
  const what = `${kind === 'explain' ? t.explain : t.discuss} ${id}`
  const failed = (why: string, came: HeadKind = 'again') => {
    hear(`${t.failed(what)}: ${why}`, came)
    return fail($, what, why)
  }
  const told = (text: string) => {
    hear(text, 'chatOpened')
    return say($, text)
  }
  if (!board) return failed(t.noBoard)
  // One chat at a time on a ticket a chat holds a copy for: that chat removes
  // the copy when it ends, from under any other chat still writing there —
  // held until the copy was looked at, a minute after the chat was done.
  const holder = [...chats].find(([l, c]) => l.startsWith(`${id}/`) && c.copy !== undefined)
  if (holder !== undefined) return failed(t.chatHoldsCopy(id, holder[0].split('/')[1] === 'explain' ? t.explain : t.discuss))
  // The chat writes its note onto the ticket, which a file on the ref alone
  // or older than the ref refuses: pulled first, as for Accept (76ERHH). A
  // refused pull stops the press; it never steals.
  const here = await ticketHere($, board, id)
  if (!here.ok) return failed(here.why)
  const { dir } = here
  const label = `${id}/${kind}`
  // A copy pulled into the main checkout is the chat's to remove, as its last
  // step: only the chat knows when it wrote its last line. A press that opens
  // no chat removes it at once.
  const { copy } = here
  const opened = async () => chats.set(label, { since: await $.clock.now(), copy })
  if ((await herdr($)) === undefined) {
    await opened()
    await told(kind === 'explain' ? t.explainAsked(id) : t.discussHere(id))
    void wake($, kind === 'explain' ? t.explainBySubagent(id, dir, copy) : t.discussInThisChat(id, dir, back, copy))
    return 'hold'
  }
  const script = await spawnScript($)
  if (script === undefined) {
    await here.leave()
    return failed(t.noSpawn)
  }
  // A Discuss chat sends its decision to this session.
  // It moves the ticket back to the lane Give back would (backLaneOf): a
  // board without in-progress refuses that move. Only a lane other than
  // spawn.sh's default is passed: a project's older spawn.sh, kept by
  // jaira update --roles because someone edited it, refuses --back.
  const backArg = kind === 'discuss' && back !== 'in-progress' ? ['--back', back] : []
  const parent = kind === 'discuss' ? [...await parentArgs($), ...backArg] : []
  const removes = copy === undefined ? [] : ['--copy', copy]
  // Registered before spawn.sh runs, which waits up to two minutes for
  // claude while the row unlocks after BUSY_MS: a second press in that time
  // already finds this chat holding the copy.
  await opened()
  const r = await run($, [...script, '--no-worktree', ...parent, ...removes, id.toLowerCase(), id, kind, dir], dir, 120_000)
  if (r?.exitCode !== 0) {
    // spawn.sh may have failed after its tab came up (claude slow to start):
    // that chat runs and removes the copy itself, so it is not taken from
    // under it. No such tab: no chat started, and the copy goes at once.
    const tabs = await agentsOf($, dir)
    if (!(copy !== undefined && tabs.listed && tabs.tabs.some(x => x.label === label))) {
      chats.delete(label)
      await here.leave()
    }
    return failed((r?.stderr || r?.stdout || 'spawn.sh did not run').trim(), chats.has(label) || r === undefined ? 'unclear' : 'again')
  }
  await told(t.opened(id))
}

// '+N more' opens every waiting ticket in the band, with its buttons; the
// band scrolls where they do not fit. Opened, the explanations of all of
// them are read too.
async function toggleMore($: EngineInterface, open: boolean): Promise<void> {
  await update($, expandedAtom, () => open)
  if (open) await refreshBoard($)
}

// Every list of the Overview off one read of the boards: a ticket that just
// moved stands in one of them, not in two or in none. null: no board was read.
async function readOverview($: EngineInterface, dir: string): Promise<Overview & { theirs: Waiting[] } | null> {
  const mine = await askMe($, dir)
  const all = await readBoards($, dir, { next: true })
  if (all.boards.length === 0) return null
  return { ...overviewOf(all, await $.clock.now()), theirs: all.boards.flatMap(b => snapshotOf(b.lanes, b.list, [], [], mine, b.name).theirs) }
}

// The Overview pane, on the board as it is now: read afresh at each press.
// A board that could not be read is named there, and its tickets are missing;
// with none read the board's tabs say only that. `at` names the tab to open
// on, else it is the one shown last; Reports needs no board and does not wait
// for it. false: there is no room for the pane.
async function openOverview($: EngineInterface, dir: string | undefined, at?: { tab: OverviewTab; view: string | null }): Promise<boolean> {
  overviewDir = dir
  // Set before the board is read, which takes seconds: a tab the person
  // chooses meanwhile stands.
  if (at !== undefined) await setTab($, at.tab, at.view)
  else if (!overviewOpen) await setTab($, await read($, overviewTabAtom), null)
  await update($, overviewReadingAtom, () => dir !== undefined)
  const boardRead = (async () => {
    const view = dir === undefined ? null : await readOverview($, dir)
    await update($, overviewAtom, () => view)
  })().catch(() => undefined).finally(() => update($, overviewReadingAtom, () => false))
  if ((await read($, overviewTabAtom)) !== 'reports') await boardRead
  const opened = await $.ui.open({ id: OVERVIEW, title: overviewWords.title, focus: true, closeOnEscape: true })
  // Unplaced, the pane is not drawn and hears no close: no frames for it.
  overviewOpen = opened.isPlaced
  if (!opened.isPlaced) {
    $.ui.toast(overviewWords.noRoom)
    stopFrames()
    return false
  }
  void readPrs($)
  await refreshHeld($)
  await fillTab($)
  return true
}

// The open pull requests, for the Overview alone: nobody is woken for one.
// One read at a time: who asks during one gets that one.
function readPrs($: EngineInterface): Promise<void> {
  return readingPrs ??= prsRead($).finally(() => { readingPrs = undefined })
}

async function prsRead($: EngineInterface): Promise<void> {
  const dir = overviewDir
  if (dir === undefined) return
  prsReadAt = await $.clock.now()
  ran.set('cockpit-pull-requests', prsReadAt)
  const r = await run($, ['jaira', 'pr', '--all', '--json'], dir, 60_000)
  const prs = prsOf(r?.stdout ?? '', r?.exitCode === 0 ? undefined : output(r))
  await update($, overviewPrsAtom, () => prs)
}

// Each minute: due only while the pane is open.
async function refreshPrs($: EngineInterface): Promise<void> {
  if (overviewOpen && (await $.clock.now()) - prsReadAt >= intervals['cockpit-pull-requests'] - HALF_A_LOOK_MS) await readPrs($)
}

// A tab of the Overview pane; Reports starts on the list of tickets.
async function showTab($: EngineInterface, tab: OverviewTab): Promise<void> {
  await setTab($, tab, null)
  await fillTab($)
}

async function setTab($: EngineInterface, tab: OverviewTab, view: string | null): Promise<void> {
  if (tab === 'reports') await setReportsView($, view)
  await update($, overviewTabAtom, () => tab)
}

// Workers reads who stands where and starts its frames, every other tab stops
// them; Reports marks what it shows as read.
async function fillTab($: EngineInterface): Promise<void> {
  const tab = await read($, overviewTabAtom)
  if (tab !== 'workers') stopFrames()
  if (tab === 'reports') await readShown($)
  if (tab !== 'workers') return
  await readWorkers($)
  // The person may have shown another tab or closed the pane while it read.
  if (!overviewOpen || (await read($, overviewTabAtom)) !== 'workers') return
  frames ??= $.clock.every(FRAME_MS, () => void frame($))
}

function stopFrames(): void {
  frames?.cancel()
  frames = undefined
}

async function frame($: EngineInterface): Promise<void> {
  const n = await update($, workersFrameAtom, f => f + 1)
  if (n % READ_FRAMES === 0) await readWorkers($)
}

// How many frames ago the stone lost its last chunk; -1 when none ever fell.
async function fallingOf($: EngineInterface): Promise<number> {
  const fellAt = await read($, workersFellAtom)
  return fellAt < 0 ? -1 : (await read($, workersFrameAtom)) - fellAt
}

// The first line of the last report kept for each ticket, under the
// reports' lock like every other read of them; marks none read.
// A store that cannot be read leaves the lines without reports, not the tab
// without agents.
async function lastReports($: EngineInterface, ids: readonly string[]): Promise<Record<string, string>> {
  return locked(async () => {
    const lines: Record<string, string> = {}
    try {
      const root = await project($)
      for (const id of ids) {
        const last = (await stored($, keyOf(root, id)))[0]
        const line = typeof last?.text === 'string' ? reportLine(last.text) : ''
        if (line !== '') lines[id] = line
      }
    } catch {}
    return lines
  })
}

// Who is on the boards: their tickets, Herdr's tabs and this session's
// subagents. A ticket seen before keeps its colour and its hat, an agent
// the time it was first seen; one gone drops out, unless a board is missing
// from this read and no other lists its ticket, or Herdr's tabs are. The
// stone loses a chunk when the open work at it is less than at the read before.
// One read at a time, as readPrs.
function readWorkers($: EngineInterface): Promise<WorkersRead> {
  return reading ??= workersRead($).finally(() => { reading = undefined })
}

async function workersRead($: EngineInterface): Promise<WorkersRead> {
  const dir = overviewDir
  if (dir === undefined) return undefined
  const { boards, missing } = await readBoards($, dir)
  await update($, workersMissingAtom, () => missing)
  if (boards.length === 0) {
    await update($, workersAtom, () => null)
    return undefined
  }
  const { tabs, listed: isListed, unlisted, agents } = await agentsOf($, dir)
  await update($, workersUnlistedAtom, () => unlisted ?? null)
  const workers = workersOf(boards, tabs, agents)
  const ids = [...new Set(workers.map(f => f.id))]
  const keys = [...new Set(workers.map(workerKey))]
  const listed = new Set(boards.flatMap(b => [...lanesOf(b.list).keys()]))
  const isWhole = missing.length === 0 && unlisted === undefined
  const known = (now: string[], kept: Readonly<Record<string, unknown>>) => (isWhole ? now : [...new Set([...now, ...Object.keys(kept).filter(k => unlisted !== undefined || !listed.has(k.split('/')[0]!))])])
  const now = await $.clock.now()
  const frameNow = await read($, workersFrameAtom)
  const before = await read($, workersAtom)
  const reports = await lastReports($, ids)
  await update($, workersReportsAtom, () => reports)
  await update($, workersAtom, () => workers)
  await update($, workersColorsAtom, kept => pickOf(known(ids, kept), kept, COLORS))
  await update($, workersHatsAtom, kept => pickOf(known(ids, kept), kept, Object.keys(HATS)))
  await update($, workersSinceAtom, kept => Object.fromEntries(known(keys, kept).map(k => [k, kept[k] ?? now])))
  if (before !== null && isWhole && stoneOf(workers) < stoneOf(before)) await update($, workersFellAtom, () => frameNow)
  return { boards, tabs: isListed ? tabs : undefined, unlisted }
}

// A decision is read once: the pane shows it, the band lets it go.
async function readDecision($: EngineInterface, id: string, text: string): Promise<void> {
  await update($, decidedAtom, d => Object.fromEntries(Object.entries(d).filter(([k]) => k !== id)))
  await show($, t.decisionOf(id), text)
}

// An explanation is read in a pane that takes the keyboard: its options are
// a choice there, with an own answer beside them, and the choice goes onto
// the ticket as a decision.
async function readExplanation($: EngineInterface, id: string, notes: { text: string; decided?: string }): Promise<void> {
  await update($, explainingAtom, () => ({ id, ...notes }))
  const opened = await $.ui.open({ id: EXPLANATION, title: t.explanationOf(id), focus: true, closeOnEscape: true })
  if (!opened.isPlaced) $.ui.toast(`${t.explanationOf(id)}: ${notes.text}`)
}

// A ticket's open question, answered in the same pane (6E52FW): its numbered
// options, or Yes and No, each a row to pick, and an own answer beside them.
// What is picked goes onto the ticket and into its worker's tab, so the
// person never types into that tab.
async function readQuestion($: EngineInterface, id: string, question: string): Promise<void> {
  await update($, explainingAtom, () => ({ id, text: questionChoices(question, t.yes, t.no), question: true as const }))
  const opened = await $.ui.open({ id: EXPLANATION, title: t.answerOn(id), focus: true, closeOnEscape: true })
  if (!opened.isPlaced) $.ui.toast(`${t.answerOn(id)}: ${question}`)
}

// An own answer is typed in a pane of its own, opened with focus, as Give
// back asks: a field drawn into the open explanation pane after the pick is
// not sure to get the keyboard.
// question: the answer is to the ticket's open question - taken here, when
// the pane opens, since another pane opened while typing replaces what the
// explanation pane showed.
async function askOwnAnswer($: EngineInterface, id: string, question: boolean): Promise<void> {
  await $.ui.close({ id: EXPLANATION })
  await update($, answeringAtom, () => (question ? { id, question: true as const } : { id }))
  const opened = await $.ui.open({ id: ANSWER, title: t.answerOn(id), focus: true, closeOnEscape: true })
  if (!opened.isPlaced) await fail($, `${t.decide} ${id}`, t.noRoom)
}

// The choice is the decision itself: noted on the ticket first, as a Discuss
// chat notes it, then carried out — Give back with the choice as its reason,
// Accept where the band's own Accept would move it. A choice that does
// neither goes to this session's conversation, the teamlead's, so it is
// heard and not only left on the ticket.
// answers: the choice answers the ticket's open question rather than a
// review's explanation - the question goes off the ticket and the answer to
// its worker.
async function decide($: EngineInterface, id: string, text: string, action: Action | undefined, share: number, answers = false): Promise<void> {
  if (!board) return
  // One pull for the note and the press it carries out: the copy pulled for
  // the note is the one Accept and Give back then find on the disk.
  const here = await ticketHere($, board, id)
  if (!here.ok) return fail($, `${t.decide} ${id}`, here.why)
  try {
    await deciding($, id, text, action, share, here.dir, answers)
  } finally {
    await here.leave()
  }
}

async function deciding($: EngineInterface, id: string, text: string, action: Action | undefined, share: number, dir: string, answers = false): Promise<void> {
  // Read before the note, which moves it: when the question was last written.
  const waits = answers ? await waitingTicket($, id) : undefined
  const asked = waits === undefined ? undefined : parse<{ updated_at?: string }>((await run($, ['jaira', 'show', id, '--json'], dir))?.stdout ?? '')?.updated_at
  const done = await jaira($, dir, ['note', id, `decision: ${text}`])
  if (!done.ok) return fail($, `${t.decide} ${id}`, done.why)
  if (answers) {
    // Answered: the question goes off the ticket, as the worker would clear
    // it, and the answer into its tab - the note above stays the record a
    // worker started later reads.
    const cleared = await jaira($, dir, ['set', id, 'question='])
    if (!cleared.ok) return fail($, `${t.decide} ${id}`, cleared.why)
    if (waits !== undefined) {
      // Its first line is the question, unless the options open the text.
      const read = questionChoices(waits.question, t.yes, t.no).split('\n')
      const hasLead = read[1]?.startsWith('1) ') === true
      const question = hasLead ? read[0]! : waits.question
      const choices = hasLead ? read.slice(1) : read
      const at = Date.parse(asked ?? '')
      await record($, {
        thread: 0, ticket: id, title: waits.title, question, options: choices.map(c => c.replace(/^\d+\) /, '')),
        ...(Number.isNaN(at) ? {} : { askedAt: at }), answeredAt: await $.clock.now(), settled: 'answered', answer: text.replace(/^\d+\) /, ''),
      })
    }
    const worker = await toWorker($, id, `jaira-cockpit: ${id}: the person answered your question: ${text} (noted on the ticket as decision:, question cleared) - carry on`, dir)
    await say($, t.answeredTo(id, worker))
    await tell($, id, t.answerFor(id, text, worker), t.briefAnswered(id), { wrong: !('to' in worker) })
    await refreshBoard($)
    return
  }
  await update($, decidedAtom, d => ({ ...d, [id]: text }))
  // Answered from here on, before the next look at the notes says so too.
  await update($, explainedAtom, e => (e[id] === undefined ? e : { ...e, [id]: { ...e[id], decided: text } }))
  const w = (await read($, boardAtom))?.waiting.find(x => x.id === id)
  if (action === 'giveBack' && w !== undefined) return giveBack($, id, w.lane, w.backTo, text, share)
  if (action === 'accept' && w !== undefined && w.acceptTo !== null) {
    // As Execute: a press read off an older band moves nothing - mid-board
    // it would send a ticket that went on back a lane (M5JSE9).
    if (await stillIn($, w, t.accept) === undefined) return
    // The decision is the answer to the question the ticket waits on: it
    // goes off the ticket before the move, or the next lane inherits it.
    if (waitsForAnswer(w)) {
      const cleared = await jaira($, dir, ['set', id, 'question='])
      if (!cleared.ok) return fail($, `${t.accept} ${id}`, cleared.why)
    }
    await accept($, w, share)
    return
  }
  await say($, t.decidedOn(id))
  void wake($, t.decisionFor(id, text))
}

// What a person reads of a ticket before they decide, in the pane or on a
// phone: its head, its review notes, and the language they read in.
type ToRead = { story?: Story; returned?: Returned; items: readonly GapItem[]; language?: string }

async function toRead($: EngineInterface, w: Waiting): Promise<ToRead & { items: GapItem[]; json?: string }> {
  const language = languageOf(await settingsJson($))
  let json = readNow.get(w)?.json
  if (json === undefined && board) {
    const shown = await run($, ['jaira', 'show', w.id, '--json'], await ticketDir($, board, w.id))
    if (shown?.exitCode === 0) json = shown.stdout
  }
  const story = json === undefined ? undefined : storyOf(json)
  const returned = json === undefined ? undefined : returnedOf(json, w.reviewedIn !== undefined)
  return {
    items: markNew(itemsOf(w, json), returned),
    ...(json !== undefined ? { json } : {}),
    ...(language !== undefined ? { language } : {}),
    ...(story !== undefined ? { story } : {}),
    ...(returned !== undefined ? { returned } : {}),
  }
}

// The Acceptance pane (2V50Y5): one window instead of Accept, Give back and
// Verdict. It opens with focus, so its first note's buttons take the
// keyboard; the band holds it already when the row's button is pressed. The
// head and history are read once, on opening: the ticket, its commits, its
// release note and its pull request do not change while a person reads.
async function openAcceptance($: EngineInterface, w: Waiting): Promise<void> {
  if (!board) return
  await update($, givingAtom, () => w.id)
  await update($, typedAtom, () => '')
  await update($, refusalAtom, () => null)
  // The sentences Explain gave on its notes: asked again on a press, so a
  // changed language or a failed call is not shown on.
  await update($, reasonsAtom, ({ [w.id]: _, ...rest }) => rest)
  // Every opening starts on the original: Translate asks for the person's
  // language, never the opening (FMWBA8). A call still out from before shows
  // nothing.
  await untranslate($, w.id)
  const { json, language, story, returned, items } = await toRead($, w)
  await update($, choosingAtom, () => (items.length === 0 ? null : { id: w.id, items }))
  // PYR4JK: a ticket waiting on its question is not at its end - what only a
  // person can tick is checked there, not while the work still asks.
  const seen = json === undefined || waitsForAnswer(w) ? [] : seenItemsOf(json)
  await update($, seenAtom, () => (seen.length === 0 ? null : { id: w.id, items: seen }))
  await update($, storyAtom, () => ({ id: w.id, ...(story !== undefined ? { story } : {}), ...(language !== undefined ? { language } : {}), ...(returned !== undefined ? { returned } : {}), ...(json !== undefined ? { turn: turnOf(json, w.questionLanes ?? []) } : {}), release: [], pr: false }))
  const opened = await $.ui.open({ id: ACCEPTANCE, title: t.acceptanceOf(w.id), focus: true, closeOnEscape: true })
  if (!opened.isPlaced) return fail($, t.acceptanceOf(w.id), t.noRoom)
  // The rest fills in while the pane is up, outside the row's lock: Execute
  // pressed meanwhile is not lost to a lock the reading still holds.
  void readStory($, w)
}

// The Acceptance pane's history from git and the forge: added to what the
// pane already shows.
async function readStory($: EngineInterface, w: Waiting): Promise<void> {
  const code = await codeDir($, w.id)
  const log = await run($, ['git', 'log', '--format=%h', '--name-only', '-F', `--grep=${w.id}`, 'HEAD'], code)
  // A release note where the repository keeps them as jaira does, one file
  // per ticket; a repository without one shows no line - nothing is asked
  // of a board that keeps no notes.
  let note = ''
  try {
    note = await $.fs.read(`${code}/${RELEASE_NOTES}/${w.id}.md`)
  } catch {}
  const pr = await openPullRequest($, w.id)
  await update($, storyAtom, s => (s?.id !== w.id ? s : { ...s, ...(log?.exitCode === 0 ? { commits: commitsOf(log.stdout) } : {}), release: releaseLines(note), pr }))
}

const RELEASE_NOTES = 'core/release/notes'

// The checkout the ticket's code is in: its own worktree, where there is one.
async function codeDir($: EngineInterface, id: string): Promise<string> {
  if (!board) return ''
  const trees = await run($, ['git', 'worktree', 'list', '--porcelain'], board.dir)
  return trees?.exitCode === 0 ? worktreeFor(trees.stdout, id, board.repo) : board.repo
}

// Whether the ticket's branch has a pull request, in any state; false where
// nobody can tell - no forge, no branch, a failed call: the history leaves
// it out. Two calls to the forge and no fetch: the pane only looks.
// What the forge said, per ticket, for PULL_MS: opening the pane again in
// that time asks it nothing.
const PULL_MS = 5 * 60_000
const pulls = new Map<string, { at: number; pr: boolean }>()

async function openPullRequest($: EngineInterface, id: string): Promise<boolean> {
  const now = await $.clock.now()
  const kept = pulls.get(id)
  if (kept !== undefined && now - kept.at < PULL_MS) return kept.pr
  const pr = await askPullRequest($, id)
  // Only an answer is kept: a forge that could not be asked is asked again.
  if (pr !== undefined) pulls.set(id, { at: now, pr })
  return pr ?? false
}

// undefined where the forge could not be asked or did not answer.
async function askPullRequest($: EngineInterface, id: string): Promise<boolean | undefined> {
  if (!board) return false
  const trees = await run($, ['git', 'worktree', 'list', '--porcelain'], board.repo)
  const branch = trees?.exitCode === 0 ? branchesFor(trees.stdout, id).ticket : undefined
  if (branch === undefined) return false
  const found = await forgeRepo($, board.repo)
  if (found === undefined) return false
  if (typeof found === 'string') return undefined
  const listed = await run($, pullRequestsCommand(found.on, onHost(found.on, found.repo, found.host), branch), board.repo, 30_000)
  return listed?.exitCode === 0 ? hasPullRequest(listed.stdout) : undefined
}

// Explain on one note: one everyday sentence from the cheap model on why it
// matters for accepting the ticket, kept per ticket, note and language so a
// second press asks nothing. A press is the person asking: without a
// language set the sentence comes in the note's own.
const REASON_PREFIX = 'reason:'
const reasonKey = (language: string | undefined, note: string) => `${language ?? ''}\n${note}`
// What the ticket's own commits - those naming it - changed in the files a
// note names, in the checkout its code is in; '' where it names none or git
// has nothing to say. Each name matches at any depth, whole path or not.
async function noteDiff($: EngineInterface, id: string, note: string): Promise<string> {
  const paths = notePaths(note)
  if (paths.length === 0) return ''
  const specs = paths.map(p => `:(glob)**/${p}`)
  const log = await run($, ['git', 'log', '-p', '--format=%h %s', '-F', `--grep=${id}`, 'HEAD', '--', ...specs], await codeDir($, id))
  return log?.exitCode === 0 ? clipLines(log.stdout, DIFF_LINES) : ''
}

async function explainNote($: EngineInterface, id: string, title: string, text: string): Promise<void> {
  // Asked already and waiting: nothing twice. A sentence shown, or a failure,
  // is asked again - from the store where it is kept, in today's language.
  if ((await read($, reasonsAtom))[id]?.[text] === '') return
  const put = (said: string | undefined) => update($, reasonsAtom, r => {
    const { [text]: _, ...rest } = r[id] ?? {}
    return { ...r, [id]: said === undefined ? rest : { ...rest, [text]: said } }
  })
  await put('')
  const story = await read($, storyAtom)
  await put((await reasonFor($, id, title, story?.id === id ? story.story : undefined, text)) ?? t.noReason)
}

// The sentence on one note, kept or asked for; undefined where none came back.
async function reasonFor($: EngineInterface, id: string, title: string, story: Story | undefined, text: string): Promise<string | undefined> {
  const language = languageOf(await settingsJson($))
  const key = `${REASON_PREFIX}${id}`
  const kept = ((await $.store.get(key)) ?? {}) as Record<string, string>
  const keyOfNote = reasonKey(language, text)
  if (kept[keyOfNote] !== undefined) return kept[keyOfNote]
  let said: string | undefined
  try {
    const ctx = { title, goal: story?.goal ?? '', what: story?.what ?? '', diff: await noteDiff($, id, text) }
    const result = await $.model.complete({ model: 'haiku', prompt: reasonPrompt(language, ctx, text), maxTokens: 300, timeoutMs: MODEL_TIMEOUT_MS })
    said = result.isAnswered ? reasonOf(result.text) : undefined
  } catch {}
  // Read again and written under locked(), as the reports' store writes are:
  // a press on another note may have kept its sentence while this one waited.
  // A store that refuses it loses the copy, not the sentence.
  if (said !== undefined) await locked(async () => storeNewest($, REASON_PREFIX, key, { ...((await $.store.get(key)) ?? {}) as Record<string, string>, [keyOfNote]: said })).catch(() => undefined)
  return said
}

// Execute: what the person chose, carried out as executionOf says. The pane
// stays open, the choices in it, until the ticket really moved: a gate that
// refuses done is shown in it, and nothing is written.
// canType: whether the surface has a field to type a reason into (mobile has none).
async function execute($: EngineInterface, w: Waiting, typed: string, share: number, canType = true): Promise<void> {
  const c = await read($, choosingAtom)
  const what: Chosen = { items: c?.id === w.id ? c.items : [], seen: await seenOf($, w.id), typed, canType }
  // In the pane while it is still this ticket's, else in the message pane: a
  // refusal nobody sees reads as a move that went through.
  const refuse: Refused = async (text, reason) => {
    if ((await read($, givingAtom)) !== w.id) return fail($, t.acceptanceOf(w.id), text, reason)
    await update($, refusalAtom, () => ({ id: w.id, text }))
  }
  await update($, refusalAtom, () => null)
  await carryOut($, w, what, share, refuse, () => closeAcceptance($, w.id))
}

// What the person chose about a ticket, in the pane or signed on a phone.
type Chosen = { items: readonly GapItem[]; seen: readonly SeenItem[]; typed: string; canType: boolean }
// How the ticket moved, as the phone's head says it.
type Moved = 'accepted' | 'givenBack' | 'answerSent'

async function carryOut($: EngineInterface, w: Waiting, { items, seen, typed, canType }: Chosen, share: number, refuse: Refused, onMoved: (how: Moved) => Promise<void>): Promise<void> {
  const unticked = seen.filter(x => !x.checked).map(x => x.text)
  const e = executionOf(items, typed, w.acceptTo, unticked.length, waitsForAnswer(w))
  const refusal = executeRefusal(w, e, unticked, canType)
  if (refusal !== undefined) return refuse(refusal.text, refusal.reason)
  // The pane closes once the ticket moved, as for Accept: a refusal before
  // that leaves the person's marks in it.
  // PYR4JK: words typed while the ticket waits on its question are the
  // answer, a note to fix beside them or not: said so on the ticket, and the
  // question comes off it once it moved, so the worker does not read it as
  // still open.
  if (e.step === 'giveBack' || e.step === 'answer') {
    const words = typed.trim()
    const answers = waitsForAnswer(w) && words !== ''
    const extra = answers ? answered(w.question, words) : words
    const first = answers ? (dir: string) => clearQuestion($, dir, w.id) : undefined
    const onBack = () => onMoved(e.step === 'answer' ? 'answerSent' : 'givenBack')
    // Without notes too, words alone go under 'beheben:': the next acceptance
    // reads off it that no note stood then (returnedOf).
    if (items.length === 0) return giveBack($, w.id, w.lane, w.backTo, async dir => (await first?.(dir), answers ? extra : decisionLines([], new Map(), extra)), share, onBack)
    return giveBackWith($, w, items, extra, share, onBack, first)
  }
  await acceptWith($, w, items, e.asksWhy ? typed : '', share, (why, ticked, unsure, reason) => refuse(`${unsure !== undefined ? t.refusedUnsure(w.id, ticked, unsure) : ticked.length === 0 ? t.refused(w.id) : t.refusedTicked(w.id, ticked)}\n${why}`, reason), seen, () => onMoved('accepted'))
}

// ── decisions signed on a phone (KZ1CGZ) ─────────────────────────────────

// The page of jaira web files what a person signed there; the cockpit carries
// it out as if they had pressed Execute here. 'jaira web decisions take' hands
// each decision out once, its signature and the ticket checked again on the
// way, so of several open cockpits one gets it and none after a restart.
// Known limit: it is asked only while a phone is registered, every
// cockpit-phone, and at once where a look for asks found one waiting; the
// first look after a registration comes with the minute.
let hasPhones = false
let phoning = false

async function phoneDecisions($: EngineInterface, share: number): Promise<void> {
  if (phoning || !board) return
  phoning = true
  try {
    if (await carries($)) return
    for (;;) {
      ran.set('cockpit-phone', await $.clock.now())
      const r = await run($, ['jaira', 'web', 'decisions', 'take', '--json'], board.dir, 60_000)
      const taken = r?.exitCode === 0 ? phoneDecisionOf(withoutWarnings(r.stdout)) : undefined
      hasPhones = taken?.hasPhones === true
      // One failed look says nothing about the page: it stays watched.
      if (taken === undefined) return
      pageOpenFile = taken.pageOpenFile
      await watchPage($, share)
      if (taken.decision === undefined) return
      await phoneDecision($, taken.decision, share)
    }
  } finally {
    phoning = false
  }
}

// The tickets carried out for a phone now: what is said is about the one it
// names first, for the line on one ticket may name others of its branch.
const forPhone = new Set<string>()
const isAbout = (text: string, id: string) => {
  const [first] = [...forPhone].map(x => ({ x, at: text.indexOf(x) })).filter(({ at }) => at >= 0).sort((a, b) => a.at - b.at)
  return first?.x === id
}

// Over once the ticket moved, or did not: the page hears of the move at once,
// and the next decision waits for nothing that follows it - the notes, the
// worker, the pull request. What those come to replaces the text on the page.
async function phoneDecision($: EngineInterface, d: PhoneDecision, share: number): Promise<void> {
  let onMoved = () => {}
  const moved = new Promise<void>(done => { onMoved = done })
  await Promise.race([moved, carryOutForPhone($, d, share, onMoved)])
}

async function carryOutForPhone($: EngineInterface, d: PhoneDecision, share: number, onMoved: () => void): Promise<void> {
  if (!board) return
  const dir = board.dir
  // What the press said about this ticket is what the phone shows: say and
  // fail tell the person here at the same time.
  // reasons is the same in kinds, for the few words above it.
  const said: string[] = []
  const reasons: Reason[] = []
  let moved: Pick<PhoneOutcome, 'kind' | 'from' | 'to' | 'round'> | undefined
  let ran = false
  const put = (text: string, why: Reasons = []) => { said.push(text); reasons.push(...asList(why)) }
  const hear: Hear = (text, why) => { if (isAbout(text, d.ticket)) put(text, why) }
  const tell = (text: string, why: readonly Reason[]) =>
    jaira($, dir, ['web', 'decisions', 'done', d.id, ...(moved ? ['--moved'] : []), `--text=${text}`, `--outcome=${JSON.stringify(outcomeOf(moved, why))}`])
  try {
    const w = await readWaiting($, d.ticket)
    if (w === 'unread') put(t.phoneUnread(d.ticket), { kind: 'again' })
    else if (w === 'gone') put(t.phoneGone(d.ticket), { kind: 'decided' })
    else {
      const { json } = readNow.get(w)!
      const items = chosenItems(itemsOf(w, json), d.choices)
      const seen = waitsForAnswer(w) ? [] : seenItemsOf(json).map(x => ({ ...x, checked: d.seen.includes(x.n) }))
      if (items === undefined) put(t.phoneOther(w.id), { kind: 'textChanged' })
      else {
        await once($, w.id, async () => {
          ran = true
          forPhone.add(w.id)
          listeners.add(hear)
          await say($, t.phoneDecided(w.id))
          said.length = 0
          await carryOut($, w, { items, seen, typed: d.typed, canType: true }, share, async (why, reason) => put(why, reason), async how => {
            moved = { kind: how, from: w.lane, to: (how === 'accepted' ? w.acceptTo : w.backTo) ?? '', round: turnOf(json, w.questionLanes ?? []).round }
            await tell(t.phoneMoved(w.id, w.lane), [{ kind: 'finishing' }])
            onMoved()
            await closeAcceptance($, w.id)
          })
        })
        if (!ran) put(t.phoneBusy(w.id), { kind: 'busy' })
        else if (said.length === 0 && !moved) put(t.phoneSilent(w.id), { kind: 'unclear' })
      }
    }
  } catch (e) {
    put(t.phoneBroke(d.ticket, oneLine(e instanceof Error ? e.message : String(e))), { kind: moved ? 'failed' : 'unclear' })
  } finally {
    listeners.delete(hear)
    if (ran) forPhone.delete(d.ticket)
    await dropNotice($, t.phoneDecided(d.ticket))
  }
  if (said.length > 0) await tell(said.join('\n'), reasons)
}

// What a phone shows of a decision: how the ticket moved, or the first reason
// it did not, and what is still to know. Without a reason nobody can say
// whether anything was done, and it says that.
function outcomeOf(moved: Pick<PhoneOutcome, 'kind' | 'from' | 'to' | 'round'> | undefined, reasons: readonly Reason[]): PhoneOutcome {
  const notes = reasons.filter((x): x is Note => Object.hasOwn(NOTES, x.kind))
  const why = reasons.find((x): x is { kind: HeadKind; what?: string } => Object.hasOwn(HEADS, x.kind))
  // It moved, and then something went wrong: never a plain 'Accepted'.
  if (moved !== undefined && why !== undefined) notes.push({ kind: 'failed' })
  return { ...(moved ?? why ?? { kind: 'unclear' }), ...(notes.length > 0 && (moved ?? why) !== undefined ? { notes } : {}) }
}

// ── what the page on a phone asks for (362RRT) ───────────────────────────

// The page knows nothing itself: a press there files an ask - a kind, a
// ticket, a text - and the cockpit answers it with what its own button here
// would show or do. A new kind is one case in phoneAnswer and a button on the
// page. Translate and Explain on a note write nothing onto the ticket, and no
// kind touches a pane.
// outcome: the same in few words, always there where the answer is a message
// and no data.
type PhoneAnswer = { ok: true; answer: string; outcome?: PhoneOutcome } | { ok: false; answer: string; outcome: PhoneOutcome }
const no = (kind: HeadKind, answer: string, what?: string): PhoneAnswer => ({ ok: false, answer, outcome: { kind, ...(what === undefined ? {} : { what }) } })

// By name, not off a table: the engine lets $ only into a function it can see.
async function phoneAnswer($: EngineInterface, ask: PhoneAsk, share: number): Promise<PhoneAnswer> {
  switch (ask.kind) {
    case 'translate': return translateForPhone($, ask)
    case 'explain': return explainForPhone($, ask)
    case 'prepared': return preparedForPhone($)
    case 'questions': return questionsForPhone($)
    case 'answer': return answerFromPhone($, ask)
    case 'explain-ticket': return chatFromPhone($, ask, 'explain')
    case 'discuss': return chatFromPhone($, ask, 'discuss')
    case 'continue-here': return goOnFromPhone($, ask)
    case 'overview-workers': return workersForPhone($, share)
    case 'overview-board': return boardForPhone($)
    case 'overview-prs': return prsForPhone($)
    case 'overview-reports': return reportsForPhone($, ask)
  }
  return no('cockpitOld', t.phoneAskUnknown)
}

// While an unlocked page is open it is read every few seconds what it asks
// for. Whether one is open is a time in a file: no jaira is started for it.
// The page writes that time at least every 5 seconds.
const PAGE_OPEN_MS = 15_000
let pageOpenFile: string | undefined
let takingAsks = false

// Looks for an open page only while a phone could have one.
async function watchPage($: EngineInterface, share: number): Promise<void> {
  if (hasPhones && pageOpenFile !== undefined) repeat($, 'cockpit-phone-asks', () => void phoneAsks($, share).catch(() => undefined))
  else stopRepeat('cockpit-phone-asks')
}

async function isPageOpen($: EngineInterface): Promise<boolean> {
  if (pageOpenFile === undefined) return false
  try {
    return (await $.clock.now()) - Date.parse(JSON.parse(await $.fs.read(pageOpenFile)) as string) < PAGE_OPEN_MS
  } catch {
    return false
  }
}

async function phoneAsks($: EngineInterface, share: number): Promise<void> {
  if (takingAsks || !board) return
  takingAsks = true
  try {
    if (!(await isPageOpen($)) || await carries($)) return
    const { dir } = board
    ran.set('cockpit-phone-asks', await $.clock.now())
    for (;;) {
      const r = await run($, ['jaira', 'web', 'asks', 'take', '--json'], dir)
      const out = r?.exitCode === 0 ? withoutWarnings(r.stdout) : ''
      if (decisionWaits(out)) void phoneDecisions($, share).catch(() => undefined)
      const ask = phoneAskOf(out)
      if (ask === undefined) return
      // Not waited for: a slow model holds up no other ask.
      void answerPhone($, dir, ask, share)
    }
  } finally {
    takingAsks = false
  }
}

// The asks that start something: one that broke may have done it.
const ACTS: ReadonlySet<string> = new Set(['answer', 'explain-ticket', 'discuss', 'continue-here'])

async function answerPhone($: EngineInterface, dir: string, ask: PhoneAsk, share: number): Promise<void> {
  let said: PhoneAnswer
  try {
    said = await phoneAnswer($, ask, share)
  } catch (e) {
    said = no(ACTS.has(ask.kind) ? 'unclear' : 'again', t.phoneAskBroke(oneLine(e instanceof Error ? e.message : String(e))))
  }
  // By stdin: a list of questions may be longer than a command line.
  const tell = async ({ ok, answer, outcome }: PhoneAnswer) => {
    try {
      return (await $.process.run(['jaira', 'web', 'asks', 'done', ask.id, ...(ok ? ['--ok'] : []), ...(outcome === undefined ? [] : [`--outcome=${JSON.stringify(outcome)}`]), '--answer=-'], { cwd: dir, stdin: answer, timeoutMs: 30_000 })).exitCode === 0
    } catch {
      return false
    }
  }
  if (!(await tell(said))) await tell(no('unclear', t.phoneAnswerLost))
}

// Every text of the head and the notes with its translation, as JSON.
const notWaiting = (why: 'gone' | 'unread', id: string) => (why === 'gone' ? no('decided', t.phoneAskGone(id)) : no('again', t.phoneUnread(id)))

async function translateForPhone($: EngineInterface, { ticket }: PhoneAsk): Promise<PhoneAnswer> {
  const w = await readWaiting($, ticket)
  if (typeof w === 'string') return notWaiting(w, ticket)
  const r = await toRead($, w)
  if (r.language === undefined) return no('noLanguage', t.phoneNoLanguage(`${await jairaHome($)}/settings.json`))
  const shown = await translated($, w, r, r.language, await huntOn($, w.id))
  return shown === undefined ? no('again', t.phoneNoTranslation) : { ok: true, answer: JSON.stringify(shown) }
}

async function huntOn($: EngineInterface, id: string): Promise<HuntState | undefined> {
  return (await read($, huntsAtom))[id] ?? await huntIn($, id, await codeDir($, id))
}

async function explainForPhone($: EngineInterface, { ticket, text }: PhoneAsk): Promise<PhoneAnswer> {
  const w = await readWaiting($, ticket)
  if (typeof w === 'string') return notWaiting(w, ticket)
  const { items, story } = await toRead($, w)
  if (!items.some(x => x.text === text)) return no('textChanged', t.phoneNoteGone)
  const said = await reasonFor($, w.id, story?.title || w.title, story, text)
  return said === undefined ? no('again', t.noReason) : { ok: true, answer: said }
}

// What Translate and Explain would say about the tickets a phone shows, asked
// of the cheap model before anybody presses (46EQD5): with the calls and into
// the store of a press, so each text is asked about once. Only while a phone
// is registered, one call at a time, and once for each change of a ticket: a
// call that failed is asked again by the press.
const PREPARED_PREFIX = 'prepared:'
const PREPARED_TICKETS = 20
let preparing = false
async function prepareForPhone($: EngineInterface): Promise<void> {
  if (preparing || !hasPhones || !board || await carries($)) return
  preparing = true
  try {
    const language = languageOf(await settingsJson($))
    const hunts = await read($, huntsAtom)
    const changed = new Map((lastLook?.boards ?? []).flatMap(b => parse<{ tickets?: { handle: string; updated_at?: string }[] }>(withoutWarnings(b.list))?.tickets ?? []).map(x => [x.handle, x.updated_at]))
    const root = await project($)
    for (const w of ((await read($, boardAtom))?.waiting ?? []).slice(0, PREPARED_TICKETS)) {
      const key = `${PREPARED_PREFIX}${root}:${w.id}`
      const stand = [language, changed.get(w.id), hunts[w.id]?.state].join(' ')
      if (await isMarked($, key, was => was === stand)) continue
      // Before the calls: another cockpit then leaves this ticket to this one.
      await mark($, key, stand)
      const r = await toRead($, w)
      if (language !== undefined) await translated($, w, r, language, await huntOn($, w.id))
      for (const i of r.items) await reasonFor($, w.id, r.story?.title || w.title, r.story, i.text)
    }
    const keys = await markedKeys($, PREPARED_PREFIX)
    for (const old of keys.slice(0, Math.max(0, keys.length - KEPT_TICKETS))) await unmark($, old)
  } finally {
    preparing = false
  }
}

// What of that is there, by ticket, off the store alone: the page shows it on
// a press without asking again.
async function preparedForPhone($: EngineInterface): Promise<PhoneAnswer> {
  const language = languageOf(await settingsJson($))
  const out: Record<string, { texts: Record<string, string>; reasons: Record<string, string> }> = {}
  for (const w of (await read($, boardAtom))?.waiting ?? []) {
    const kept = (await $.store.get(REPHRASED_PREFIX + w.id)) as Rephrased | undefined
    const said = ((await $.store.get(REASON_PREFIX + w.id)) ?? {}) as Record<string, string>
    const mine = reasonKey(language, '')
    out[w.id] = {
      texts: kept === undefined || kept.language !== language ? {} : Object.fromEntries(kept.source.map((x, i) => [x, kept.shown[i]!])),
      reasons: Object.fromEntries(Object.entries(said).filter(([k]) => k.startsWith(mine)).map(([k, x]) => [k.slice(mine.length), x])),
    }
  }
  return { ok: true, answer: JSON.stringify(out) }
}

// The open questions as the 'Waiting for you' pane lists them (KTASHP).
async function questionsForPhone($: EngineInterface): Promise<PhoneAnswer> {
  await syncThreads($)
  return { ok: true, answer: JSON.stringify(listedAsks(asksOf(threads))) }
}

// An answer from there goes the way of a pick in that pane, and only to the
// question as the person saw it. The list decides which of two answers counts.
async function answerFromPhone($: EngineInterface, { text }: PhoneAsk): Promise<PhoneAnswer> {
  const reply = phoneReplyOf(text)
  if (reply === undefined) return no('again', t.phoneAskUnread)
  const key = askKey(reply.ask)
  // As written: the page numbers no options, and says word for word what it sends.
  const [a] = await change($, ts => (asksOf(ts).some(x => isAsShown(x, reply.ask)) ? answerThread(ts, new Set([key]), turn) : ts), 'answered', new Map([[key, reply.answer]]), true)
  if (a === undefined) {
    if (asksOf(threads).some(x => askKey(x) === key)) return no('textChanged', t.phoneAskChanged)
    const before = done.find(x => askKey(x) === key)?.answer
    return no('decided', before === undefined ? t.askGone : t.askAnswered(before))
  }
  const went = await reachOne($, a, answerLine(a, a.answer!), true)
  const where = went.to === 'asker' ? t.askSent : went.to === 'here' ? t.phoneAskHere(went.why) : t.phoneAskNowhere
  const lost = await notes.get(a)
  const noted = a.ticket === undefined ? [] : [lost ?? t.phoneAskNoted(a.ticket)]
  const answer = [where, ...noted].join('\n')
  if (went.to === 'nobody') return no('unclear', answer)
  const more: Note[] = [...(went.to === 'here' && went.why !== undefined ? [{ kind: 'atCockpit' } as const] : []), ...(lost === undefined ? [] : [{ kind: 'noteLost' } as const])]
  return { ok: true, answer, outcome: { kind: 'answerSent', ...(more.length > 0 ? { notes: more } : {}) } }
}

// ── what the person answered on the board (BDA5BZ) ───────────────────────

// Comms leaves an answer in a file, and any cockpit of the project carries it
// out as a pick in its own pane. Which of several does is decided by the list:
// the settled question is marked as sending until the answer went out, so that
// another cockpit takes over where one ended in between. Better twice, rarely,
// than never. dealt: when jaira was last told to forget one.
const FORGET_AGAIN_MS = 60_000
const SENDING_MS = 30_000
const dealt = new Map<string, number>()
let takingAnswers = false

async function boardAnswers($: EngineInterface): Promise<void> {
  if (takingAnswers || !board) return
  takingAnswers = true
  try {
    const path = `${await questionsDir($)}/answers.json`
    if (!(await $.fs.exists(path)) || await carries($)) return
    for (const b of boardAnswersIn(await $.fs.read(path), await project($))) {
      const key = `${b.file} ${b.at}`
      const now = await $.clock.now()
      const told = dealt.get(key)
      if (told !== undefined && now - told < FORGET_AGAIN_MS) continue
      if (told === undefined && !(await passOn($, b).catch(() => false))) continue
      dealt.set(key, now)
      await run($, ['jaira', 'inbox', 'answer-taken', b.file], board.dir)
    }
  } finally {
    takingAnswers = false
  }
}

// Whether the answer is dealt with; if not, it is looked at again.
async function passOn($: EngineInterface, b: BoardAnswer): Promise<boolean> {
  if (b.closed === true) {
    await closeFromBoard($, b)
    return true
  }
  const over = await answerFromBoard($, b)
  if (over === 'later') return false
  for (const a of over) {
    const went = await reachOne($, a, answerLine(a, b.answer), true)
    if (went.to === 'nobody') await say($, `${answerLine(a, b.answer)}\n${t.phoneAskNowhere}`)
  }
  if (over.length > 0) {
    await commit($, l => ({ ...l, done: l.done.map(({ sending, ...a }) => (sending === undefined || isRecordedAt(a, b) ? a : { ...a, sending })) }))
  }
  return true
}

// One the person closed there goes off the list as x takes it off, and no session
// hears of it. jaira wrote its record already, and one on no list is done.
async function closeFromBoard($: EngineInterface, b: BoardAnswer): Promise<void> {
  await change($, ts => answerThread(ts, new Set(asksOf(ts).filter(a => isRecordedAt(a, b) && readsAs(a, b)).map(askKey)), turn), 'dismissed')
}

// Files the answer, and answers with the question it is to be passed on for;
// 'later' while another cockpit is passing it on.
async function answerFromBoard($: EngineInterface, b: BoardAnswer): Promise<Ask[] | 'later'> {
  const not = async (why: string) => {
    await say($, why)
    return []
  }
  const answers = new Map<string, string>()
  const over = await change($, ts => {
    answers.clear()
    for (const a of asksOf(ts)) if (isRecordedAt(a, b) && readsAs(a, b)) answers.set(askKey(a), b.answer)
    return answers.size === 0 ? ts : answerThread(ts, answers, turn)
  }, 'answered', answers, true, true)
  if (over.length > 0) return over
  if (asksOf(threads).some(a => isRecordedAt(a, b))) return not(t.phoneAskChanged)
  const before = done.find(a => isRecordedAt(a, b))
  // Another cockpit took the same answer.
  if (before?.answer === b.answer) return before.sending === undefined ? [] : fileUnsent($, b)
  if (before !== undefined) return not(before.answer === undefined ? t.askGone : t.askAnswered(before.answer))
  const text = await $.fs.read(`${await questionsDir($)}/${b.file}`).catch(() => '')
  const open = askOfRecord(text, b)
  return open === undefined ? not(t.askGone) : fileUnsent($, b, open)
}

// Marks the settled question as being passed on by this cockpit: one that
// another left unsent, or one open in its file alone (open). The record and the
// note are written anew too: the other may have ended before them.
async function fileUnsent($: EngineInterface, b: BoardAnswer, open?: Ask): Promise<Ask[] | 'later'> {
  let mine: Ask | undefined
  let isSent = false
  await commit($, (l, now) => {
    const x = l.done.find(a => isRecordedAt(a, b))
    mine = undefined
    isSent = x !== undefined && x.sending === undefined
    if (isSent || (x?.sending !== undefined && now - x.sending < SENDING_MS)) return l
    if (x !== undefined) mine = { ...x, sending: now }
    else if (open !== undefined) mine = { ...open, answeredAt: now, settled: 'answered', answer: b.answer, sending: now }
    return mine === undefined ? l : { ...l, done: recent([mine, ...l.done.filter(a => a !== x)], now) }
  })
  if (mine === undefined) return isSent ? [] : 'later'
  await showThreads($)
  await record($, mine)
  noteAnswers($, [mine])
  return [mine]
}

// Explain or Discuss on the whole ticket: the chat the button here opens.
async function chatFromPhone($: EngineInterface, { ticket }: PhoneAsk, kind: 'explain' | 'discuss'): Promise<PhoneAnswer> {
  const w = await readWaiting($, ticket)
  if (typeof w === 'string') return notWaiting(w, ticket)
  if (kind === 'discuss' && w.question === '') return no('decided', t.phoneNoQuestion(w.id))
  let said = no('busy', t.phoneChatBusy(w.id))
  await once($, w.id, () => openChat($, w.id, kind, w.backTo, (answer, came) => { said = came === 'chatOpened' ? { ok: true, answer, outcome: { kind: came } } : no(came, answer) }))
  return said
}

// Go on here, under a give-back whose computer did not answer.
async function goOnFromPhone($: EngineInterface, { ticket: id }: PhoneAsk): Promise<PhoneAnswer> {
  if (!board) return no('noBoard', t.phoneNoBoard)
  const { dir } = board
  let said = no('busy', t.phoneBusy(id))
  await once($, id, async () => {
    const h = await goOnHere($, id, dir)
    const isOn = h.who === 'old' || h.who === 'new'
    const isThere = h.who === 'there'
    said = isOn ? { ok: true, answer: t.phoneGoesOn(id, h.who), outcome: { kind: 'goesOnHere' } }
      : isThere ? { ok: true, answer: t.phoneGoesOnThere(id), outcome: { kind: 'goesOnThere' } }
      : no('unclear', h.text)
    await jaira($, dir, ['note', id, `cockpit: ${isOn ? `goes on on this computer with ${t.whom(h.who)}` : isThere ? 'goes on on its own computer, which answers again' : 'going on on this computer failed'} - ${h.why}`])
    await refreshBoard($)
  })
  return said
}

async function clearQuestion($: EngineInterface, dir: string, id: string): Promise<void> {
  const cleared = await jaira($, dir, ['set', id, 'question='])
  if (!cleared.ok) await fail($, `${t.answer} ${id}`, t.questionNotCleared(id, cleared), { kind: 'questionStays' })
}

// The Overview on a phone (WKMZ1K): what the pane's tabs read, and nothing
// changed by it - a report shown there stays unread here.
async function stand<K extends OverviewKind>($: EngineInterface, data: Views[K]): Promise<PhoneAnswer> {
  return { ok: true, answer: JSON.stringify({ session: await sessionId($), at: await $.clock.now(), data }) }
}

async function workersForPhone($: EngineInterface, share: number): Promise<PhoneAnswer> {
  overviewDir ??= board!.dir
  const by = await readWorkers($)
  const found = await read($, workersAtom)
  if (by === undefined || found === null) return no('noBoard', t.phoneNoBoard)
  // Refused, the last whole list stays on the page beside the reason.
  if (by.unlisted !== undefined) return no('notRead', overviewWords.tabsUnread(by.unlisted))
  const stands = workerStands(await standsInput($, by.boards, by.tabs, share))
  const workers = workerRows(found, await read($, workersSinceAtom), await read($, workersReportsAtom), stands, await $.clock.now())
  return stand<'overview-workers'>($, { workers, missing: await read($, workersMissingAtom) })
}

async function boardForPhone($: EngineInterface): Promise<PhoneAnswer> {
  const view = await readOverview($, board!.dir)
  return view === null ? no('noBoard', t.phoneNoBoard) : stand<'overview-board'>($, { ...view, theirs: theirRows(view.theirs) })
}

async function prsForPhone($: EngineInterface): Promise<PhoneAnswer> {
  overviewDir ??= board!.dir
  await readPrs($)
  const prs = await read($, overviewPrsAtom)
  if (prs === null || prs.failed !== undefined) return no('notRead', overviewWords.prsFailed(prs?.failed ?? ''))
  return stand<'overview-prs'>($, prs)
}

// Every ticket's, newest first; the ask names the time of the last one the page
// has, '' at first. By time and not by count: reports come in on top meanwhile,
// and one held up at the cheap model below those. Those of that very time come
// again, on top of the ten; the page knows them.
async function reportsForPhone($: EngineInterface, { text }: PhoneAsk): Promise<PhoneAnswer> {
  if (text !== '' && !/^\d{4}-\d\d-\d\dT[\d:.]+Z$/.test(text)) return no('cockpitOld', t.phoneAskUnknown)
  const rows = await locked(async () => keptRows($, await project($)))
  const times = text === '' ? [] : rows.flatMap(([, kept]) => kept.map(r => r.at))
  const { reports, older } = reportsIn(rows, ALL_REPORTS, { from: times.filter(at => at > text).length, shown: REPORTS_SHOWN + times.filter(at => at === text).length })
  return stand<'overview-reports'>($, { reports: reportRows(reports), older })
}

// The 'seen by a person' items the Acceptance pane lists for this ticket.
async function seenOf($: EngineInterface, id: string): Promise<SeenItem[]> {
  const s = await read($, seenAtom)
  return s?.id === id ? s.items : []
}

// of: the ticket a press moved, which closes its own pane alone - the person
// may have another ticket's open by now, with marks and words in it (J5PZMF).
// Without it, the pane's own Close.
async function closeAcceptance($: EngineInterface, of?: string): Promise<void> {
  if (of !== undefined && (await read($, givingAtom)) !== of) return
  void update($, givingAtom, () => null)
  void update($, choosingAtom, () => null)
  void update($, seenAtom, () => null)
  void update($, typedAtom, () => '')
  void update($, refusalAtom, () => null)
  void $.ui.close({ id: ACCEPTANCE })
}

// ── review notes in the person's language ────────────────────────────────

// The Verdict pane's order: what stops the ticket first.
const CLASS_ORDER: readonly NoteClass[] = ['blocker', 'edge', 'limit', 'elsewhere']
const REPHRASED_PREFIX = 'rephrased:'
// Of all projects together. What is marked as made ahead goes by it too, or a
// text that fell out would never be made again.
const KEPT_TICKETS = 100
type Rephrased = { language: string; source: string[]; shown: string[] }
// The newest press of each ticket: a call answered after a later press,
// or after the pane opened again, shows nothing. No call is held back for one
// that waits (decision 22.11.2026: a rule that skips calls kept growing
// edges).
const newest = new Map<string, number>()
let rephrases = 0

// Translate in the Acceptance pane (FMWBA8): the head and every review note
// in the language the person set in their own settings.json, short and plain,
// asked of the cheap model in one call only when the person presses it - a
// second press goes back to the original. The ticket is never written: what
// Execute writes onto it stays the original text. The answer is kept in the
// store for as long as the language and the texts stay the same, so a ticket
// translated before is shown at once. No language set, a failed call or an
// answer that does not fit: the original stays, and the next press asks
// again.
async function translate($: EngineInterface, w: Waiting): Promise<void> {
  const on = (await read($, rephrasedAtom))[w.id] !== undefined || (await read($, translatingAtom)) === w.id
  await untranslate($, w.id)
  if (on) return
  const mine = rephrases
  // The language the pane opened with, which drew the button.
  const story = await read($, storyAtom)
  if (story?.id !== w.id || story.language === undefined) return
  const c = await read($, choosingAtom)
  await update($, translatingAtom, () => w.id)
  const shown = await translated($, w, { ...story, items: c?.id === w.id ? c.items : [] }, story.language, (await read($, huntsAtom))[w.id])
  if (newest.get(w.id) !== mine) return
  await update($, translatingAtom, x => (x === w.id ? null : x))
  if (shown !== undefined) await update($, rephrasedAtom, r => ({ ...r, [w.id]: shown }))
}

// The head and the notes as the pane draws them, each with its translation;
// undefined where none came back.
async function translated($: EngineInterface, w: Waiting, { story, returned, items }: ToRead, language: string, hunt: HuntState | undefined): Promise<Record<string, string> | undefined> {
  const reason = lightOf(w, hunt, items.map(x => x.cls)).reasons[0]
  // Fallbacks included.
  const head = [story?.title || w.title, story?.goal || w.goal, story?.what ?? '', story?.why ?? '', ...(reason === undefined ? [] : [t.lightReason(reason)])].filter(x => x !== '')
  const points = returned?.points ?? []
  const notes = [...new Set([...items.map(x => x.text), ...points.flatMap(p => [p.text, p.why]), returned?.unmatched ?? ''])].filter(x => x !== '')
  const texts = [...head, ...notes]
  const shown = await rephrased($, REPHRASED_PREFIX + w.id, language, texts, translatePrompt(language, head, notes))
  return shown === undefined ? undefined : Object.fromEntries(texts.map((x, i) => [x, shown[i]!]))
}

// The ticket's texts back to the original, and a call still out for it
// shows nothing when it is answered.
async function untranslate($: EngineInterface, id: string): Promise<void> {
  newest.set(id, ++rephrases)
  await update($, translatingAtom, x => (x === id ? null : x))
  await update($, rephrasedAtom, ({ [id]: _, ...rest }) => rest)
}

// The texts in that language: kept in the store, or asked of the cheap model
// and kept; undefined where the call fails or its answer does not fit.
async function rephrased($: EngineInterface, key: string, language: string, texts: readonly string[], prompt: string): Promise<string[] | undefined> {
  const kept = (await $.store.get(key)) as Rephrased | undefined
  if (kept?.language === language && kept.source.length === texts.length && kept.source.every((x, i) => x === texts[i])) return kept.shown
  const shown = await askHaiku($, prompt, texts.length, 4000)
  if (shown === undefined) return undefined
  await storeNewest($, REPHRASED_PREFIX, key, { language, source: [...texts], shown })
  return shown
}

// The cheap model's answer as n texts; undefined where the call fails, gives no
// answer in time, or the answer does not fit. The longest report takes about a
// minute.
const MODEL_TIMEOUT_MS = 90_000
async function askHaiku($: EngineInterface, prompt: string, n: number, maxTokens: number, keepsLines = false): Promise<string[] | undefined> {
  try {
    const result = await $.model.complete({ model: 'haiku', prompt, maxTokens, timeoutMs: MODEL_TIMEOUT_MS })
    return result.isAnswered ? rephrasedOf(result.text, n, keepsLines) : undefined
  } catch {
    return undefined
  }
}

// A model's answer kept in the store under key, the last one; the tickets read
// longest ago under the same prefix drop out.
async function storeNewest($: EngineInterface, prefix: string, key: string, value: unknown): Promise<void> {
  await setLast($, key, value)
  const keys = (await $.store.keys()).filter(k => k.startsWith(prefix))
  for (const old of keys.slice(0, Math.max(0, keys.length - KEPT_TICKETS))) await $.store.delete(old)
}

// The review's notes, each with what it starts as: its class, or how it was
// decided at an earlier acceptance, read off the ticket's notes. The classes
// of an Explain note count only while it explains this round's review.
function itemsOf(w: Waiting, showJson: string | undefined): GapItem[] {
  if (w.gaps.trim() === '') return []
  const items = gapItems(w.gaps, showJson === undefined ? undefined : explanationNotes(showJson)?.text, showJson === undefined ? undefined : decisionsOf(showJson))
  // What stops the ticket first, as the Verdict pane ordered them.
  return items.sort((a, b) => CLASS_ORDER.indexOf(a.cls) - CLASS_ORDER.indexOf(b.cls))
}

// The person's answers on the review's notes, carried out. Both read the
// ticket's lane again first: a second session or a teammate may have decided
// it since the pane opened, and then nothing is written twice. A press from a
// phone read it a moment ago (readWaiting).
async function stillIn($: EngineInterface, w: Waiting, what: string): Promise<{ board: string } | undefined> {
  if (!board) return undefined
  const now = readNow.get(w)
  if (now !== undefined) return { board: standOf(now.json).board }
  const shown = await run($, ['jaira', 'show', w.id, '--json'], await ticketDir($, board, w.id))
  const stand = shown?.exitCode === 0 ? standOf(shown.stdout) : undefined
  if (stand?.status === w.lane) return { board: stand.board }
  await (stand?.status === undefined
    ? fail($, `${what} ${w.id}`, output(shown), { kind: 'again' })
    : fail($, `${what} ${w.id}`, t.movedMeanwhile(w.id, w.lane, stand.status), { kind: 'decided', what: stand.status }))
  await refreshBoard($)
  return undefined
}

// A follow-up ticket per note marked so, following this one, the note word
// for word as its context; the handle of each, or why it was not created.
async function createFollowUps($: EngineInterface, dir: string, id: string, onBoard: string, items: readonly GapItem[]): Promise<Map<string, string>> {
  const out = new Map<string, string>()
  const lost: string[] = []
  // A note an earlier acceptance already made a follow-up keeps that ticket.
  for (const i of items.filter(x => x.choice === 'later' && x.follow === undefined)) {
    // Every value with '=' and the title, which jaira create takes only as
    // its argument, after '--': a finding that starts with '-' ('-race
    // fails') is never read as a flag.
    const r = await run($, ['jaira', 'create', `--context=${i.text}`, `--follows=${id}`, ...(onBoard ? [`--board=${onBoard}`] : []), '--json', '--', followTitle(i.text)], dir, 30_000)
    const handle = r?.exitCode === 0 ? createdHandle(r.stdout) : undefined
    if (handle === undefined) lost.push(i.text)
    out.set(i.text, handle ?? (r === undefined ? `(unknown whether created: ${t.noAnswer})` : `(not created: ${oneLine(withoutWarnings(output(r))).slice(0, 120).replace(/[()]/g, '')})`))
  }
  // Not only in the note: the person hears it, as for a note that was lost.
  if (lost.length > 0) await fail($, t.followUpsOf(id), t.followUpsLost(id, lost), { kind: 'noteLost' })
  return out
}

// first: written once the ticket moved, before the decisions are.
async function giveBackWith($: EngineInterface, w: Waiting, items: readonly GapItem[], extra: string, share: number, onMoved?: () => Promise<void>, first?: (dir: string) => Promise<void>): Promise<void> {
  const stand = await stillIn($, w, t.giveBack)
  if (stand === undefined) return
  await giveBack($, w.id, w.lane, w.backTo, async dir => (await first?.(dir), decisionLines(items, await createFollowUps($, dir, w.id, stand.board, items), extra)), share, onMoved)
}

// why: what the person typed to accept a blocker not fixed, which goes onto
// the ticket as a decision of its own.
// seen: the 'seen by a person' items the person ticked, each ticked on the
// ticket before the gates run, the person named in its proof (DKMG91);
// refused hears which of them were ticked before a later gate said no, and the
// one (unsure) jaira gave no answer about.
async function acceptWith($: EngineInterface, w: Waiting, items: readonly GapItem[], why: string, share: number, refused: (why: string, ticked: readonly number[], unsure?: number, reason?: Reason) => Promise<void>, seen: readonly SeenItem[] = [], onMoved?: () => Promise<void>): Promise<void> {
  const stand = await stillIn($, w, t.accept)
  if (stand === undefined) return
  const done: number[] = []
  let unsure: number | undefined
  await accept($, w, share, async dir => {
    const lines = decisionLines(items, await createFollowUps($, dir, w.id, stand.board, items))
    const notes = [...(lines === '' ? [] : [`Accepted from ${w.lane}: ${lines}`]), ...(why.trim() === '' ? [] : [`decision: ${t.acceptedDespite}: ${oneLine(why)}`])]
    for (const note of notes) {
      const noted = await jaira($, dir, ['note', w.id, note])
      if (!noted.ok) await fail($, t.noteOn(w.id), t.noteLost(w.id, noted, note, w.acceptTo ?? ''), { kind: 'noteLost' })
    }
  }, (why, reason) => refused(why, done, unsure, reason), seen.length === 0 ? undefined : async dir => {
    const shown = await jaira($, dir, ['show', w.id, '--json'])
    if (!shown.ok) return shown.why
    const { tick, changed } = seenToTick(seen, shown.out)
    if (changed.length > 0) return t.seenChanged(changed)
    for (const n of tick) {
      const ticked = await jaira($, dir, ['dod', w.id, String(n), '--done', '--proof', seenProof(me?.[0])])
      if (!ticked.ok) {
        if (ticked.isUnknown) unsure = n
        return ticked.why
      }
      done.push(n)
    }
    return undefined
  }, onMoved)
}

// Every session with a Herdr pane writes where it stands, so the session a
// person works from can tell whether the worker that carried a ticket is
// worth sending work back to.
async function writeRecord($: EngineInterface): Promise<void> {
  if (carrying === undefined) return
  const pane = await $.env.get('HERDR_PANE_ID')
  if (!pane) return
  const usage = await $.session.usage()
  const id = await sessionId($)
  const socket = await $.env.get('CLAUDE_CODE_MESSAGING_SOCKET')
  const record: SessionRecord = {
    session: id,
    ...(socket ? { address: `uds:${socket}` } : {}),
    pane,
    cwd: await $.session.cwd(),
    repo: await project($),
    ticket: carrying.ticket,
    role: carrying.role,
    lane: carrying.lane,
    ...(lastAnswerAt !== undefined ? { lastAnswerAt } : {}),
    tokens: usage.context.tokens ?? 0,
    ...(usage.context.window ? { window: usage.context.window } : {}),
    ttl: ttlMs(usage),
    updatedAt: await $.clock.now(),
  }
  await $.store.set(RECORD_PREFIX + id, record)
}

// Every session's record, those a day old dropped on the way.
async function readRecords($: EngineInterface): Promise<SessionRecord[]> {
  const now = await $.clock.now()
  const out: SessionRecord[] = []
  for (const key of await $.store.keys()) {
    if (!key.startsWith(RECORD_PREFIX)) continue
    const record = (await $.store.get(key)) as SessionRecord | undefined
    if (record === undefined || isExpired(record, now)) await $.store.delete(key)
    else out.push(record)
  }
  return out
}

// Give back: move, then note, then the work goes to the worker that
// carried it while that is cheaper — its tab alive, its cache warm, its
// context small, and always while it is at work — else its tab is closed
// FIRST and a new worker started, so a ticket never has two worker tabs. A
// second press finds the ticket in `to` already (movedBefore) and
// starts nothing. A new worker starts on the branch the ticket's commits
// ride on and reports to the ticket's teamlead (workPlace, spawnWorker).
// The choice and why go onto the ticket.
// The review lane is not touched here: the worker always hands it to a new
// agent, whose tab run-lane.sh closes after the lane.
// `to` is the lane the work is done in (Waiting.backTo): in-progress on the
// shipped board, another lane on a board without one (PGXJG0).
// onMoved: called once the ticket is back in `to` - the Acceptance
// pane closes then, and keeps the person's marks on any refusal before it.
async function giveBack($: EngineInterface, id: string, lane: string, to: string, given: string | ((dir: string) => Promise<string>), share: number, onMoved?: () => Promise<void>): Promise<void> {
  if (!board) return
  const here = await ticketHere($, board, id)
  if (!here.ok) return fail($, `${t.giveBack} ${id}`, here.why, { kind: 'again' })
  try {
    await givingBack($, id, lane, to, given, share, here.dir, onMoved)
  } finally {
    await here.leave()
  }
}

async function givingBack($: EngineInterface, id: string, lane: string, to: string, given: string | ((dir: string) => Promise<string>), share: number, dir: string, onMoved?: () => Promise<void>): Promise<void> {
  if (!board) return
  const away = await whyNotThere($, id, lane)
  if (away !== undefined) {
    await fail($, `${t.giveBack} ${id}`, away.text, away.reason)
    return refreshBoard($)
  }
  // Back to an earlier lane needs no --force since jaira 0.3.7,
  // so any other refusal of the move still stops it. The move goes first: a
  // note written before a refused move would say the ticket went back.
  // The worker is handed the ticket below, once the reason is on it. A jaira
  // that knows no --no-continue does nothing of its own after a move.
  let moved = await moveTo($, dir, id, to, '--no-continue')
  if (!moved.ok && /unknown flag: --no-continue/.test(moved.why)) moved = await moveTo($, dir, id, to)
  if (movedBefore(moved, id, to)) return movedFirst($, t.giveBack, id, to)
  if (!moved.ok) return fail($, `${t.giveBack} ${id}`, moved.why, moved.isUnknown ? { kind: 'unclear' } : { kind: 'refused', what: moved.why })
  await onMoved?.()
  // Decisions on the review's notes are written out only now: a follow-up
  // ticket is created for a ticket that really went back.
  const reason = typeof given === 'string' ? given : await given(dir)
  // The reason is the one thing the person typed: a note that did not land is
  // shown with its text, and the handover still goes on — the ticket already
  // sits in `to`, and nothing here could hand it out again.
  const note = `Given back from ${lane}: ${reason}`
  const noted = await jaira($, dir, ['note', id, note])
  if (!noted.ok) await fail($, t.noteOn(id), t.noteLost(id, noted, note, to), { kind: 'noteLost' })
  const h = await handOver($, id, { text: backMessage(id, lane, to, reason), head: t.backIn(id, to), handed: t.returnedTo(id, 'old'), what: 'the decision' }, share, dir)
  // Who got it, as it happened: the note and the toast say only that.
  const told = await jaira($, dir, ['note', id, `cockpit: given back to ${t.whom(h.who)} - ${h.why}`])
  await say($, h.said ?? t.returnedTo(id, h.who), h.note)
  // For this session, the teamlead's: the work is back and who carries it now,
  // so it starts no second worker beside this one.
  await tell($, id, t.toSessionGivenBack(id, lane, to, h.who, reason, h.worker), t.briefGivenBack(id, to, h.who), { wrong: leftToDo(h) || !noted.ok || !told.ok })
  await refreshBoard($)
}

// What a press hands a ticket's worker once the ticket moved: text is typed
// into its tab; head, handed and what are the press's own words for where the
// ticket is, that the old worker has it, and what the person tells the worker
// where the cockpit could not.
type Round = { text: string; head: string; handed: string; what: string }
// Who carries the ticket on, as it happened. why goes onto the ticket, worker
// says it to the teamlead in one piece, said to the person: always set where
// nobody was handed the ticket, so each reads the reason itself and not only
// where to find it.
// note: the same for the phone.
type Handed = { who: Who; why: string; worker: string; note: Note; said?: string }
// Whether somebody still has to see to it: nobody surely has the ticket, or
// the worker's line waits behind a dialog, which only `said` tells.
const leftToDo = (h: Handed) => h.who === 'none' || h.who === 'unsure' || h.said !== undefined

// The one way a ticket's next round reaches a worker, for Give back and for
// an Accept into a lane an agent works: the worker that carried it, or a new
// one, never two. Writes nothing on the ticket; the caller says who got it.
async function handOver($: EngineInterface, id: string, round: Round, share: number, dir: string): Promise<Handed> {
  const nobody = (why: string, worker: string, said: string, kind: NoteKind = 'noWorker'): Handed => ({ who: 'none', why, worker, note: { kind }, said })
  // One reason, said alike to the ticket, the teamlead and the person;
  // before: what the note adds ahead of it.
  const none = (reason: string, before = '') => nobody(`${before}${reason}`, `none: ${reason}`, t.noWorker(round.head, reason))
  // A worker may run in the tab the reason names, or not: nobody is told to
  // start one before looking there.
  const unsure = (why: string, reason: string): Handed => ({ who: 'unsure', why, worker: `none for sure: ${reason} - look there before you start one`, note: { kind: 'noWorker' }, said: t.lookFirst(round.head, reason) })
  if (!board) return none('no board here')
  const there = await thereFor($, id)
  if (there !== undefined) {
    // server.sh finds the worker there, or starts one, which can take minutes:
    // ten are the most the engine gives a command. One that failed, or was cut
    // off, may still have left a worker.
    const r = await there(['--start', id, round.text], 600_000)
    if (!r.ok) return r.none ? none(r.why) : unsure(r.why, r.why)
    const [who, where = ''] = r.out.split(' ')
    return { who: who === 'old' ? 'old' : 'new', note: { kind: who === 'old' ? 'sameWorker' : 'newWorker' }, why: `its worker runs on another machine, in ${where}`, worker: `${where} (another machine: keep server.sh watch running)` }
  }
  const away = await elsewhere($, id, dir, round, none, unsure)
  if (away !== undefined) return away
  const bin = await herdr($)
  // No Herdr: nobody to hand it to from here; the board says where it is.
  if (bin === undefined) return none('no Herdr in this session')
  const tabs = await run($, [bin, 'tab', 'list'], dir)
  // A tab list Herdr did not give (timeout, refusal) says nothing about the
  // old worker: read as "no tab", it would start a second worker beside one
  // that still runs. Nothing is started and no keys are sent; the person
  // hears that the tabs could not be read.
  if (tabs?.exitCode !== 0) {
    const why = tabs === undefined ? 'herdr tab list gave no answer' : `herdr tab list failed: ${(tabs.stderr || tabs.stdout).trim().slice(-160) || `exit ${tabs.exitCode}`}`
    return nobody(`${why}; the tab state could not be read, so no worker started and nothing typed`, `none: tab state unreadable (${why}) - check the ticket's worker tab, then start one if none runs`, t.tabsUnreadable(round.head))
  }
  const tab = carrierTab(tabsOf(tabs.stdout), id)
  const record = carrierOf(await readRecords($), id)
  // A worker at an approval dialog is never typed into: the text would land
  // in the dialog and the Enter would answer it for the person, unseen.
  // spawn.sh refuses the same pane for the same reason. Nor is it replaced:
  // the old one would still hang at its dialog beside a new one.
  const atDialog = (where: string) =>
    nobody(`the old worker waits at an approval dialog in ${where}; no Enter pressed, no second worker started`, `${where} waits at an approval dialog: answer it there, then type ${round.what} into it`, t.workerBlocked(round.head, where, round.what), 'workerAtDialog')
  if (tab?.agent_status === 'blocked') return atDialog(`tab ${tab.label}`)
  // A worker at work is never replaced: closing its tab would end it in the
  // middle of a step, and a new one beside it is the second worker this
  // press must never make. It gets its line typed in like any old
  // worker, whatever its cache and context say.
  const working = tab?.agent_status === 'working'
  const choice = working
    ? { reuse: true, why: 'the old worker is at work in its tab' }
    : chooseWorker({ ...(record ? { record } : {}), tabAlive: claudeIn(tab), now: await $.clock.now(), share })
  let why = choice.why
  if (choice.reuse && record) {
    // The keys go to the recorded pane, which need not be the tab above,
    // and a dialog can open in the second before the Enter: Herdr is asked
    // about that pane itself, before the text and again before the Enter.
    const typed = await typeInto($, bin, record.pane, round.text, dir)
    if (typed === 'dialog') return atDialog(`pane ${record.pane}`)
    // The text has arrived either way: Herdr App's hc send pressed Enter
    // with it, plain Herdr holds it in the input under the dialog. So it
    // is the old worker's, and only the Enter is left to the person.
    if (typed === 'dialogBeforeEnter') {
      return {
        who: 'old',
        note: { kind: 'workerAtDialog' },
        why: `${why}; a dialog opened before the Enter, none pressed`,
        worker: `${tab?.label ?? `${id}/worker`} (pane ${record.pane}) at an approval dialog: answer it, then press Enter there if ${round.what} still waits in its input`,
        said: t.dialogBeforeEnter(round.handed, record.pane, round.what),
      }
    }
    if (typed === 'typed') return { who: 'old', note: { kind: 'sameWorker' }, why, worker: `${tab?.label ?? `${id}/worker`} (pane ${record.pane})` }
    // The tab said working, its pane since names no claude: ended meanwhile,
    // or the recorded pane is not the tab's own.
    if (working && typed === 'ended') {
      const reason = `tab ${tab?.label} was at work, but no claude runs in pane ${record.pane} any more`
      return unsure(`${reason}; no second worker started`, reason)
    }
    why = `${why}, but ${typed === 'ended' ? 'no claude runs in its pane any more' : 'its pane took no text'}`
  }
  if (working) return nobody(`${why}; nothing recorded reaches its pane, tell it in tab ${tab?.label} - no second worker started`, `${tab?.label} at work, not reached: type ${round.what} into its tab, start no other`, t.notReached(round.head, tab?.label ?? '', round.what), 'tellWorker')
  const script = await spawnScript($)
  // Nothing to start a new one with: the old tab stays, so the ticket keeps
  // whatever worker it has, and whoever starts one by hand hears of it.
  const open = tab === undefined ? '' : `; the old worker's tab ${tab.label} is still open`
  if (script === undefined) return none(`no spawn.sh found (jaira roles install)${open}`, `${why}; `)
  const place = await workPlace($, board, id)
  // No branch it can tell for the ticket's own: nothing is started, the old
  // tab stays, and the person hears which branches it is between.
  if (place.stop) return none(`${place.why}${open}`, `${why}; `)
  if (tab !== undefined) await run($, [bin, 'tab', 'close', tab.tab_id], dir)
  // In its own tab, on the branch the ticket's commits ride on, reporting to
  // the ticket's teamlead.
  const started = await spawnWorker($, script, id, place)
  const where = `${place.why}; ${started.parentWhy}`
  if (started.ok) return { who: 'new', note: { kind: 'newWorker' }, why: `${why}; ${where}`, worker: `${id}/worker (${started.pane ? `pane ${started.pane}, ` : ''}on ${place.branch ?? 'a new branch'})` }
  const failed = `spawn.sh failed: ${started.err.slice(-160)}`
  // It may have failed, or run out of time, with its tab already up: a worker
  // may be starting there, so nobody is told to start another beside it.
  const after = await run($, [bin, 'tab', 'list'], dir)
  const left = after?.exitCode === 0 ? carrierTab(tabsOf(after.stdout), id) : undefined
  if (after?.exitCode === 0 && left === undefined) return none(failed, `${why}; ${where}; `)
  const look = left === undefined ? 'whether a tab came up could not be read' : `tab ${left.label} is open`
  return unsure(`${why}; ${where}; ${failed}; ${look}`, `${failed}; ${look}`)
}

// A ticket another computer of the person works goes on there: jaira finds which,
// and asks it. undefined for one that is worked here, and from a jaira that does
// not know the command. It waits up to 100 seconds for that computer's answer.
async function elsewhere($: EngineInterface, id: string, dir: string, round: Round, none: (reason: string) => Handed, unsure: (why: string, reason: string) => Handed): Promise<Handed | undefined> {
  const r = await run($, ['jaira', 'worker', 'continue', id, '--elsewhere', '--json'], dir, 180_000)
  if (r === undefined) {
    const reason = 'jaira did not say in time whether another computer works it'
    return unsure(reason, reason)
  }
  if (r.exitCode === 2) return undefined
  const said = parse<{ on?: string; went?: string; text?: string }>(withoutWarnings(r.stdout))
  if (said?.went === 'there') return { who: 'there', note: { kind: 'onItsComputer' }, why: 'that one took it', worker: `on ${said.on} (another computer: it reports by 'jaira inbox')` }
  if (said?.went !== 'silent') {
    if (r.exitCode === 0) return undefined
    const { message = '', reason = '' } = refusalOf(r.stderr)
    const text = message || `jaira exited ${r.exitCode}`
    return { ...none(text), why: forNote(reason) }
  }
  const silent = { ...none(said.text ?? ''), why: 'the other computer does not answer', note: { kind: 'computerSilent', what: said.on ?? '' } } as const
  // The page on the phone has a button of its own for it.
  if (forPhone.has(id)) return silent
  const choice = await $.ui.ask(oneLine(`${round.head}. ${said.text}`), { options: [t.goOnHere, t.leaveThere], header: t.silentHeader }).catch(() => undefined)
  return choice === t.goOnHere ? goOnHere($, id, dir) : silent
}

// The reason in what jaira prints with --json when it refuses.
const refusalOf = (stderr: string): { message?: string; reason?: string } => {
  // What it says while it waits stands above the reason.
  const json = stderr.slice(Math.max(0, stderr.search(/^\{/m)))
  return parse<{ error?: { message?: string; reason?: string } }>(json)?.error ?? { message: withoutWarnings(stderr).trim() }
}
// Everybody on the board's remote reads a ticket's notes: what a person's computers
// and folders are called, and what one of them said, stays in the toast.
const NOTED: Record<string, string> = { refused: 'the other computer refused it', other_clone: 'its worker runs in another clone on this computer', runs_elsewhere: 'another computer works it', changed: 'the ticket was changed meanwhile', with_a_person: 'it is with a person', at_dialog: 'its worker waits at a dialog', at_work: 'its worker is at work', offline: 'the remote is away' }
const forNote = (reason = '') => NOTED[reason] ?? 'jaira refused it, for a reason shown to the person'

// The ticket goes on on this computer, though another one works it: jaira writes
// that down first, and tells the other one to stop its worker. text is what went
// wrong in its words, for the person alone.
async function goOnHere($: EngineInterface, id: string, dir: string): Promise<Handed & { text: string }> {
  const own = await $.env.get('CLAUDE_CODE_MESSAGING_SOCKET')
  const listens = async (parent: string) => parent.startsWith('uds:') && await $.fs.exists(parent.slice(4)).catch(() => false)
  let parent: string | undefined
  for (const p of [await parentOf($, dir, id), `uds:${own ?? ''}`]) if (parent === undefined && await listens(p)) parent = p
  const to = parent === undefined ? [] : ['--parent', parent]
  // Asked again first: the press may come long after that computer was silent,
  // and a take-over loses what it has not pushed since it is back.
  const asked = await run($, ['jaira', 'worker', 'continue', id, ...to, '--json'], dir, 180_000)
  const first = asked === undefined ? undefined : parse<{ went?: string }>(withoutWarnings(asked.stdout))
  const isSilent = first?.went === 'silent'
  const r = isSilent ? await run($, ['jaira', 'worker', 'continue', id, '--here', ...to, '--json'], dir, 300_000) : asked
  const said = r?.exitCode === 0 ? parse<{ went?: string; text?: string; on?: string }>(withoutWarnings(r.stdout)) : undefined
  if (said?.went === 'there') return { who: 'there', note: { kind: 'onItsComputer' }, why: 'that one took it', worker: `on ${said.on} (another computer: it reports by 'jaira inbox')`, text: '' }
  if (said?.went === 'same' || said?.went === 'new') {
    const who = said.went === 'same' ? 'old' : 'new'
    return { who, note: { kind: who === 'old' ? 'sameWorker' : 'newWorker' }, why: `${isSilent ? 'the other computer did not answer; ' : ''}${said.text ?? ''}`, worker: said.text ?? '', text: '' }
  }
  const refusal = r === undefined ? {} : refusalOf(r.stderr)
  const text = r === undefined ? `jaira worker continue${isSilent ? ' --here' : ''} gave no answer in time` : refusal.message || `jaira exited ${r.exitCode}`
  const why = r === undefined ? text : forNote(refusal.reason)
  return { who: 'unsure', why, text, worker: `none for sure: ${text} - look with 'jaira worker ls' before you start one`, note: { kind: 'noWorker' }, said: t.lookFirst(id, text) }
}

// Types text into the tab of the worker that carries a ticket, when one
// runs and waits at no dialog. to: the tab it reached; held: a worker runs
// but was not reached - a dialog, no recorded pane, an unreadable tab list -
// so no second one may start beside it; none: no worker runs. Never starts
// a worker and never presses Enter into a dialog, as Give back does not.
async function toWorker($: EngineInterface, id: string, text: string, dir: string): Promise<Reached> {
  const there = await (await thereFor($, id))?.([id, text], 200_000)
  if (there !== undefined) return there.ok ? { to: there.out.replace(/^old /, '') } : there.none ? { none: there.why } : { held: there.why }
  const bin = await herdr($)
  if (bin === undefined) return { none: 'no Herdr in this session' }
  const tabs = await run($, [bin, 'tab', 'list'], dir)
  // A tab list Herdr did not give says nothing about the worker: it may
  // still run, so nobody is told to start one.
  if (tabs?.exitCode !== 0) return { held: 'the tab list could not be read' }
  const tab = carrierTab(tabsOf(tabs.stdout), id)
  if (tab === undefined) return { none: 'no worker tab' }
  if (!claudeIn(tab)) return { none: `no claude runs in ${tab.label} any more` }
  if (tab.agent_status === 'blocked') return { held: `${tab.label} waits at an approval dialog` }
  const record = carrierOf(await readRecords($), id)
  if (record === undefined) return { held: `${tab.label} runs, but no pane is recorded for it` }
  const where = `${tab.label} (pane ${record.pane})`
  const typed = await typeInto($, bin, record.pane, text, dir)
  return typed === 'typed' ? { to: where }
    : typed === 'dialogBeforeEnter' ? { held: t.enterLeft(where) }
    : typed === 'dialog' ? { held: `${where} waits at an approval dialog` }
    : typed === 'ended' && tab.agent_status !== 'working' ? { none: `no claude runs in ${where} any more` }
    : { held: `${where} took no text` }
}

// Types text into a pane and presses Enter, the way Give back hands a
// worker its round: never into a pane at an approval dialog, where the
// Enter would answer it for the person unseen, and Herdr is asked again
// after the text, since a dialog can open in the second before the Enter.
// 'gone': the pane took no text - it may have gone since the tab list.
// 'ended': no claude runs in it, before the text or before the Enter, and
// what is entered there runs in the shell it left.
async function typeInto($: EngineInterface, bin: string, pane: string, text: string, dir: string): Promise<'typed' | 'dialog' | 'dialogBeforeEnter' | 'ended' | 'gone'> {
  const before = await paneState($, bin, pane, dir)
  if (before === 'blocked') return 'dialog'
  if (before === 'ended') return 'ended'
  const sent = await run($, [bin, 'pane', 'send-text', pane, text], dir)
  if (sent?.exitCode !== 0) return 'gone'
  await $.clock.sleep(1000)
  const now = await paneState($, bin, pane, dir)
  if (now === 'blocked') return 'dialogBeforeEnter'
  if (now === 'ended') return 'ended'
  await run($, [bin, 'pane', 'send-keys', pane, 'enter'], dir)
  return 'typed'
}

// Herdr's own word on one pane, as spawn.sh reads it: blocked is its state
// for an approval dialog, ended a pane it names no claude in. A pane it
// cannot read is neither; the send-text after it finds out whether the pane
// is still there.
async function paneState($: EngineInterface, bin: string, pane: string, dir: string): Promise<'blocked' | 'ended' | 'other'> {
  const got = await run($, [bin, 'pane', 'get', pane], dir)
  const read = got?.exitCode === 0 ? parse<{ result?: { pane?: { agent?: string; agent_status?: string } } }>(got.stdout)?.result?.pane : undefined
  if (read === undefined) return 'other'
  return read.agent_status === 'blocked' ? 'blocked' : read.agent !== 'claude' ? 'ended' : 'other'
}

// Where a new worker for a ticket starts, and what spawn.sh is handed for
// it: the worktree of the branch its commits ride on, a new worktree on that
// branch where it has none, and only where the ticket has no branch at all a
// new <prefix>/<slug> as before. why goes onto the ticket's note.
type Place = { args: string[]; slug: string; root: string; branch?: string; why: string; stop?: true }

// The branch a ticket's work rides on, for Accept's pull request and Give
// back's new worker alike, as carrierFor (board.ts) settles it: its own
// worktree's, a <prefix>/<slug>, or the one branch holding its newest own
// commit; git is asked only as far as the answer is still open. base is
// what the log counts against, origin's default where there is one; never
// is the branch that is never a carrier: for Give back the local default
// branch, so the branch the main checkout stands on counts like any other,
// for Accept the main checkout's branch, as before QTQW15.
async function ticketBranch($: EngineInterface, b: { dir: string; repo: string }, id: string, porcelain: string, base: string | undefined, never: string): Promise<Carrier | undefined> {
  const found = branchesFor(porcelain, id)
  const local = never
  if (found.ticket !== undefined) return carrierFor({ own: found.ticket, base: local })
  const listed = await run($, ['git', 'branch', '--list', '--format=%(refname:short)', `*/${id.toLowerCase()}`], b.repo)
  const slugBranches = listed?.exitCode === 0 ? listed.stdout : undefined
  const named = carrierFor({ base: local, ...(slugBranches !== undefined ? { slugBranches } : {}) })
  if (named !== undefined || base === undefined) return named
  const log = await run($, ['git', 'log', '--branches', '--not', base, '--format=%H %s'], b.repo)
  const sha = log?.exitCode === 0 ? commitNaming(log.stdout, id) : undefined
  const held = sha ? await run($, ['git', 'branch', '--contains', sha, '--format=%(refname:short)'], b.repo) : undefined
  return carrierFor({ base: local, ...(held?.exitCode === 0 ? { holders: held.stdout } : {}) })
}

async function workPlace($: EngineInterface, b: { dir: string; repo: string }, id: string): Promise<Place> {
  const slug = id.toLowerCase()
  const trees = await run($, ['git', 'worktree', 'list', '--porcelain'], b.dir)
  const porcelain = trees?.exitCode === 0 ? trees.stdout : ''
  const base = (await originDefault($, b.repo)) ?? branchesFor(porcelain, id).base
  const carrier = await ticketBranch($, b, id, porcelain, base, (base ?? '').replace(/^[^/]+\//, ''))
  if (carrier === undefined) return { args: [], slug, root: b.repo, why: 'no branch carries the ticket yet, a new one is made' }
  if ('ambiguous' in carrier) return { args: [], slug, root: b.repo, why: t.branchAmbiguous(id, carrier.ambiguous), stop: true }
  const how = carrier.by === 'commit' ? 'holds the newest commit naming the ticket' : carrier.by === 'worktree' ? "is the ticket's worktree's" : 'is named after the ticket'
  const wt = worktreeOfBranch(porcelain, carrier.branch)
  if (wt !== undefined) return { args: ['--no-worktree'], slug, root: wt, branch: carrier.branch, why: `branch ${carrier.branch} ${how}, worktree ${wt}` }
  return { args: ['--branch', carrier.branch], slug, root: b.repo, branch: carrier.branch, why: `branch ${carrier.branch} ${how}, its worktree made again` }
}

// spawn.sh for a ticket's new worker, with the ticket's teamlead as its
// parent: the session its newest 'parent session:' note names, else — that
// session gone, or no note at all — this one, the person's, else none. A
// parent spawn.sh refuses (exit 2, no session listens there) stops it before
// a tab is made, so the next one is tried. parentWhy goes onto the note.
async function spawnWorker($: EngineInterface, script: string[], id: string, place: Place): Promise<{ ok: true; pane: string; parentWhy: string } | { ok: false; err: string; parentWhy: string }> {
  // The newest 'parent session: <address>' note — what a worker writes the
  // first time it reads its --parent — names the ticket's teamlead.
  const noted = (await parentOf($, place.root, id)) || undefined
  // This session only by a socket whose file is still there (T5QN9P).
  const socket = await $.env.get('CLAUDE_CODE_MESSAGING_SOCKET')
  const own = socket && await $.fs.exists(socket).catch(() => false) ? socket : undefined
  const tries: { flags: string[]; why: string }[] = []
  if (noted !== undefined) tries.push({ flags: ['--parent', noted], why: `reports to ${noted}, the ticket's parent session` })
  if (own && `uds:${own}` !== noted) tries.push({ flags: ['--parent', `uds:${own}`], why: `reports to this session${noted === undefined ? ' (no parent session noted on the ticket)' : ` (${noted} does not listen)`}` })
  tries.push({ flags: ['--no-parent'], why: 'no parent session reachable, asks in its own tab' })
  let err = ''
  for (const tried of tries) {
    const r = await run($, [...script, ...place.args, ...tried.flags, place.slug, id, 'worker', place.root], place.root, 120_000)
    if (r?.exitCode === 0) return { ok: true, pane: r.stdout.trim().split('\n').at(-1) ?? '', parentWhy: tried.why }
    err = (r?.stderr || r?.stdout || 'spawn.sh did not run, or gave no answer in two minutes').trim()
    const refusedParent = r?.exitCode === 2 && tried.flags[0] === '--parent' && err.includes(`--parent ${tried.flags[1]}: no `)
    if (!refusedParent) return { ok: false, err, parentWhy: tried.why }
  }
  return { ok: false, err, parentWhy: 'no parent session reachable' }
}

// What workerStands judges by. tabs: undefined where Herdr could not list them.
async function standsInput($: EngineInterface, boards: readonly Board[], tabs: Tab[] | undefined, share: number): Promise<Parameters<typeof workerStands>[0]> {
  return {
    records: await readRecords($),
    repo: await project($),
    ...(tabs === undefined ? {} : { tabs }),
    lanes: new Map(boards.flatMap(b => [...lanesOf(b.list)].map(([id, lane]) => [id, withBoard(lane, b.name)] as const))),
    now: await $.clock.now(),
    share,
  }
}

// The workers of this board, for the teamlead (the tool) and a person
// (/cockpit workers) alike: the asking session first, from its live figures,
// then every agent carrying a ticket, with whom a new round would go to.
async function workers($: EngineInterface, share: number): Promise<string> {
  let self = ''
  try {
    const usage = await $.session.usage()
    self = selfLine(usage.context.tokens ?? 0, usage.context.window, ttlMs(usage))
  } catch {}
  // A worker asking never looked for the board: it draws nothing.
  if (board === undefined) board = await findBoard($)
  if (board === null) return [self, t.workersNoBoard].filter(Boolean).join('\n')
  const { boards, missing } = await readBoards($, board.dir)
  const { tabs, listed } = await agentsOf($, board.dir)
  const lines = workerLines(await standsInput($, boards, listed ? tabs : undefined, share))
  return [self, lines.length === 0 ? t.workersNone : t.workersTitle, ...lines, ...missing.map(unread)].filter(Boolean).join('\n')
}

// ── context, cache, what was used ──────────────────────────────────────────

async function refreshCache($: EngineInterface): Promise<void> {
  if (await carries($)) return
  let usage
  try {
    usage = await $.session.usage()
  } catch {
    return
  }
  const state: CacheState = { tokens: usage.context.tokens ?? 0, lastAnswerAt: lastAnswerAt ?? null, ttl: ttlMs(usage) }
  await update($, cacheAtom, () => state)
  // What the person used: the five-hour and seven-day windows on a
  // subscription, else what this session cost. The band's head line shows
  // it beside the board's counts; the mod keeps no status line of its own.
  const used = windowsUsed(usage.rateLimits) || (usage.cost !== undefined ? `${t.usage} ${dollars(usage.cost.usd)}` : '')
  await update($, usedAtom, () => used)
}

// ── conversation threads ─────────────────────────────────────────────────

const THREADS_PREFIX = 'threads:'
const THREAD_SESSIONS = 20

async function threadsKey($: EngineInterface): Promise<string> {
  return THREADS_PREFIX + (await sessionId($))
}

// The project's threads and questions, in one entry every session shares, so
// a new teamlead session has the questions of the one before (2AYQY0).
const LIST_PREFIX = 'questions:'
const LIST_TRIES = 20
type List = { threads: Thread[]; done: Ask[] }

// What a turn left behind. The questions the assistant wrote in the fixed form
// are copied without a model, whoever started the turn. Then one call of the
// cheap model per turn of the person's, never per agent report: it files the
// turn under a thread, says which questions the person answered, and finds
// one written in any other form.
async function fileTurn($: EngineInterface, human: typeof personSaid, answer: string): Promise<void> {
  const reply = human && answeredBy(asksOf(human.saw), human.text)
  if (reply !== undefined) await late($, await settle($, new Map([[askKey(reply.ask), reply.words]])))
  const saw = (human?.saw ?? []).filter(x => x.question !== undefined && x.id !== reply?.ask.thread)
  // The list as it is, but with every question the person saw still on it.
  const known = [...threads.filter(x => !saw.some(s => s.id === x.id)), ...saw].sort((a, b) => a.id - b.id)
  const { asks: written, rest } = questionsIn(answer)
  const asks = onBoard(written)
  await fileAsks($, asks)
  if (human !== undefined) await classify($, known, saw, asks, human.text, asks.length > 0 && rest === '' ? '(only questions, filed already)' : rest)
  await lookTitles($)
}

async function classify($: EngineInterface, known: Thread[], saw: Thread[], asked: readonly Written[], human: string, answer: string): Promise<void> {
  let text: string
  try {
    const result = await $.model.complete({ model: 'haiku', prompt: classifyPrompt(known, human, answer, Boolean(board)), maxTokens: 600 })
    if (!result.isAnswered) return
    text = result.text
  } catch {
    return
  }
  const read = parseFiling(text)
  if (read === undefined) return
  // Only a question the person saw can be answered by what they wrote, and
  // one the assistant asked again after it was not.
  const open = new Map(asksOf(saw.filter(x => !asked.some(a => isSame(x, a)))).map(a => [a.thread, a]))
  const filing = { ...read, ...(board ? {} : { ticket: null, about: null }) }
  // The person's own words: what the model says they are only where they are.
  const said = (id: number) => {
    const words = read.words?.[id]
    return words !== undefined && human.includes(words) ? words : human
  }
  const me = await sessionId($)
  const asker = await fullId($)
  const answers = new Map(read.answered.flatMap(id => { const a = open.get(id); return a === undefined ? [] : [[askKey(a), said(id)] as const] }))
  // Read against the list as it is now: a question another session put on the
  // thread since is not the one answered, and one that is gone is said.
  let still: number[] = []
  const over = await change($, (ts, now) => {
    still = asksOf(ts).filter(a => answers.has(askKey(a))).map(a => a.thread)
    return file(ts, { ...filing, answered: still }, turn, now, me, asker)
  }, 'replaced', answers)
  await reach($, over)
  const met = new Set(still.map(id => askKey(open.get(id)!)))
  await late($, new Map([...answers].filter(([key]) => !met.has(key))))
}

async function fileAsks($: EngineInterface, asks: readonly Written[]): Promise<void> {
  if (asks.length === 0) return
  const me = await sessionId($)
  const asker = await fullId($)
  await change($, (ts, now) => filed(ts, asks, turn, now, me, asker))
}

// Without a board a question is about no ticket.
const onBoard = (asks: Written[]): Written[] => (board ? asks : asks.map(({ ticket: _, ...a }) => a))

// The title of a ticket a question names, read once: the pane shows it
// beside the id. A ticket jaira does not know keeps the thread's title,
// and is not asked about again.
async function lookTitles($: EngineInterface): Promise<void> {
  const b = board
  if (!b) return
  for (const id of untitled(threads)) {
    const shown = await run($, ['jaira', 'show', id, '--json'], b.dir)
    // No answer at all - a timeout - is tried again after the next turn;
    // an answer without a title is not. The lane read with it is the one
    // the question waits on.
    if (shown === undefined) continue
    const isKnown = shown.exitCode === 0
    const isPersons = isKnown && asksOfTicket(shown.stdout, (lastLook?.boards ?? []).map(l => l.lanes))?.lane !== undefined
    await change($, ts => titled(ts, id, (isKnown ? titleOf(shown.stdout) : undefined) ?? '', isKnown ? standOf(shown.stdout).status : undefined, isPersons))
  }
}

// The model's own question dialog: its questions are filed before it opens,
// so one that is dismissed, or a session that ends under it, leaves them open,
// and settled with what the person picked. A worker asking in its own tab has
// no list; its questions are recorded only. A session whose mark could not be
// read counts as one (carries) and is looked at again once the answer is in.
async function dialog($: EngineInterface, input: unknown): Promise<(result: unknown) => Promise<void>> {
  const askedAt = await $.clock.now()
  const file = async () => {
    // A session whose mark was just read has not looked for its board yet.
    if (board === undefined) await refreshBoard($)
    const asks = onBoard(dialogQuestions(input))
    await fileAsks($, asks)
    $.clock.after(0, () => void lookTitles($))
    // Its own questions alone: another ticket may have one in the same words.
    return new Map(threads.flatMap(x => {
      const a = asks.find(q => isSame(x, q))
      return a === undefined ? [] : [[a.title, askKey(asksOf([x])[0]!)] as const]
    }))
  }
  const filed = await carries($) ? undefined : await file()
  return async result => {
    const answers = dialogAnswers(result)
    const keys = filed ?? (await carries($) ? undefined : await file())
    if (keys !== undefined) {
      await late($, await settle($, new Map([...answers].flatMap(([title, said]) => (keys.has(title) ? [[keys.get(title)!, said] as const] : [])))))
      return
    }
    const answeredAt = await $.clock.now()
    const askedBy = await fullId($)
    for (const [i, a] of dialogQuestions(input).entries()) {
      const said = answers.get(a.title)
      await record($, { ...(carrying === undefined ? {} : { ticket: carrying.ticket }), ...a, thread: i + 1, question: a.title, askedAt, ...(askedBy === undefined ? {} : { askedBy }), ...(said !== undefined ? { answeredAt, answer: chosen(a.options, said), settled: 'answered' as const } : {}) })
    }
  }
}

// One change of the project's list, written only over the state it was worked
// out from: another session's write in between is read and the change worked
// out again, so neither overwrites the other. Where the store fails the
// change still holds in this session.
async function commit($: EngineInterface, f: (l: List, now: number) => List): Promise<{ before: List; after: List }> {
  const me = await sessionId($)
  const take = (l: List) => {
    threads = seenBy(l.threads, me)
    done = l.done
  }
  try {
    const key = LIST_PREFIX + (await project($))
    for (let i = 0; i < LIST_TRIES; i++) {
      // A Claude Code whose store has no versions (2.1.329) answers the value
      // alone; there the write is a plain one.
      const held = (await $.store.get(key, { isVersioned: true })) as { value?: unknown; version?: number } | List | undefined
      const version = held !== undefined && 'version' in held ? held.version : undefined
      const before = (version === undefined ? held : (held as { value?: unknown }).value) as List | undefined ?? { threads: [], done: [] }
      const after = f(before, await $.clock.now())
      let isSet = true
      if (after !== before && version === undefined) await $.store.set(key, after)
      else if (after !== before) isSet = (await $.store.set(key, after, { ifVersion: version! })).isSet
      if (isSet) {
        take(after)
        return { before, after }
      }
    }
  } catch {}
  const now = await $.clock.now()
  const before = { threads, done }
  const after = f(before, now)
  take(after)
  if (after !== before) $.ui.toast(t.asksNotStored)
  return { before, after }
}

// The threads after a change, and every question it settled moved to the
// pane's 'Answered' (CSQXKR): a pick, a filing, x, or its ticket moving on.
// how: what settled them; answers: the person's words, by askKey. A question
// asked or settled is recorded, and an answer noted on its ticket. isSending:
// an answered one is marked as not passed on yet. Answers what it settled.
async function change($: EngineInterface, f: (ts: Thread[], now: number) => Thread[], how?: Settled, answers?: ReadonlyMap<string, string>, isAsWritten = false, isSending = false): Promise<Ask[]> {
  let over: Ask[] = []
  const { before, after } = await commit($, (l, now) => {
    const next = f(l.threads, now)
    over = []
    if (next.length === l.threads.length && next.every((x, i) => x === l.threads[i])) return l
    over = settled(l.threads, next, now, how, answers, isAsWritten).map(a => (isSending && a.settled === 'answered' ? { ...a, sending: now } : a))
    return { threads: next, done: recent([...over, ...l.done], now) }
  })
  if (after === before) return over
  // Last, so that session.start drops the sessions heard from longest ago.
  try {
    await setLast($, await threadsKey($), { turn })
  } catch {}
  await showThreads($)
  const was = new Set(asksOf(before.threads).map(a => JSON.stringify(a)))
  for (const a of [...asksOf(after.threads).filter(x => !was.has(JSON.stringify(x))), ...over]) await record($, a)
  noteAnswers($, over)
  return over
}

// The person's words as the answer to exactly these questions (askKey).
// Answers with those that are no longer open.
// isPick: given by a button, so no session has read it yet.
async function settle($: EngineInterface, answers: ReadonlyMap<string, string>, isPick = false): Promise<Map<string, string>> {
  if (answers.size === 0) return new Map()
  const over = await change($, ts => answerThread(ts, answers, turn), 'answered', answers)
  await reach($, over, isPick)
  const met = new Set(over.map(askKey))
  return new Map([...answers].filter(([key]) => !met.has(key)))
}

// Every answer to the session that asked (J5PZMF): this one has the words
// already, unless a button gave them (isPick), and another gets them as a
// message. One that is not running, or refuses it, is said, and a pick goes
// into this session then. The other session reads a peer's message, not the
// person's own prompt: a sender's name is only claimed, so its cockpit lets
// the line through whole and makes no more of it.
async function reach($: EngineInterface, over: readonly Ask[], isPick = false): Promise<void> {
  for (const a of over) if (a.answer !== undefined) await reachOne($, a, answerLine(a, a.answer), isPick)
}

// Where the answer went, and why not to another session that asked. A pick
// into this session waits there until it is free: after WOKEN_MS it counts as
// taken, and only one refused before that as nobody's.
const WOKEN_MS = 5_000
async function reachOne($: EngineInterface, a: Ask, line: string, isPick: boolean): Promise<{ to: 'asker' | 'here' | 'nobody'; why?: string }> {
  const me = await fullId($)
  let why: string | undefined
  if (a.askedBy !== undefined && me !== undefined && a.askedBy !== me) {
    const sent = await $.session.send({ to: { sessionId: a.askedBy }, text: t.toAsker(line) }).catch(e => ({ isDelivered: false as const, reason: String(e) }))
    await say($, sent.isDelivered ? t.askSent : t.askerGone(sent.reason))
    if (sent.isDelivered) return { to: 'asker' }
    why = sent.reason
  }
  if (!isPick) return { to: 'here', why }
  const isTaken = await Promise.race([wake($, line), new Promise<true>(r => void $.clock.after(WOKEN_MS, () => r(true)))])
  return { to: isTaken ? 'here' : 'nobody', why }
}

// What the person said in the session to questions no longer open. One that
// was settled without an answer - 'Accept?', and the same turn moved the
// ticket - gets it now; of any other the person is told.
async function late($: EngineInterface, answers: ReadonlyMap<string, string>): Promise<void> {
  if (answers.size === 0) return
  let over: Ask[] = []
  await commit($, (l, now) => {
    const at = answeredLate(l.done, answers, now)
    over = at.over
    return over.length === 0 ? l : { ...l, done: at.done }
  })
  if (over.length > 0) await showThreads($)
  for (const a of over) await record($, a)
  noteAnswers($, over)
  await reach($, over)
  const filedNow = new Set(over.map(askKey))
  for (const key of answers.keys()) {
    if (filedNow.has(key)) continue
    const said = done.find(a => askKey(a) === key)?.answer
    await say($, said === undefined ? t.askGone : t.askAnswered(said))
  }
}

const questionsDir = async ($: EngineInterface) => `${await jairaHome($)}/questions`

// The question as it stands, in a file of its own under ~/.jaira: never in
// the repository, it may hold what is private.
async function record($: EngineInterface, a: Ask): Promise<void> {
  try {
    const { path, text } = recordOf(a, await project($))
    await $.fs.write(`${await questionsDir($)}/${path}`, text)
  } catch {
    $.ui.toast(t.askNotRecorded)
  }
}

// An answer goes onto the ticket it is about, wherever it was given. notes has
// the line that says why one did not.
// One after the other, and nobody waits: a note may pull the ticket first.
let noting: Promise<unknown> = Promise.resolve()
const notes = new WeakMap<Ask, Promise<string | undefined>>()
function noteAnswers($: EngineInterface, asks: readonly Ask[]): void {
  for (const a of asks) {
    if (a.answer === undefined) continue
    const noted = noting.then(() => noteAnswer($, a)).catch(e => (a.ticket === undefined ? undefined : t.answerNotNoted(a.ticket, { why: String(e), isUnknown: true })))
    notes.set(a, noted)
    noting = noted
  }
}
async function noteAnswer($: EngineInterface, a: Ask): Promise<string | undefined> {
  if (!board || a.ticket === undefined) return undefined
  const { ticket } = a
  const lost = async (why: Lost) => {
    const line = t.answerNotNoted(ticket, why)
    await say($, line, { kind: 'noteLost' })
    return line
  }
  const here = await ticketHere($, board, a.ticket)
  if (!here.ok) return lost(here)
  try {
    const noted = await jaira($, here.dir, ['note', a.ticket, answerNote(a)])
    return noted.ok ? undefined : await lost(noted)
  } finally {
    await here.leave()
  }
}

// What other sessions changed on the list since it was last read here.
async function syncThreads($: EngineInterface): Promise<void> {
  if (await carries($)) return
  const was = JSON.stringify([threads, done])
  await commit($, l => l)
  if (JSON.stringify([threads, done]) !== was) await showThreads($)
}

// The list a build before 2AYQY0 kept for this session alone, moved into the
// project's; its threads are numbered on from those there.
async function importThreads($: EngineInterface, old: { threads: Thread[]; done?: Ask[] }): Promise<void> {
  const me = await sessionId($)
  await commit($, l => {
    const from = Math.max(0, ...l.threads.map(x => x.id))
    return {
      threads: [...l.threads, ...old.threads.map(x => ({ ...x, id: x.id + from, session: me }))],
      done: [...l.done, ...(old.done ?? []).map(a => ({ ...a, thread: a.thread + from }))],
    }
  })
}

async function showThreads($: EngineInterface): Promise<void> {
  const counts: ThreadTally = tally(threads, turn)
  await update($, threadsAtom, () => counts)
  const asks: Ask[] = asksOf(threads)
  await update($, asksAtom, () => asks)
  done = recent(done, await $.clock.now())
  await update($, askedAtom, () => done)
  // Shown translated: a question that came since is translated too.
  const shown = await read($, asksShownAtom)
  if (shown.on && !shown.busy && askTexts([...asks, ...done]).some(x => shown.texts[x] === undefined)) void translateAsks($)
}

// Every question waiting on a ticket's lane, settled once the ticket left it.
// lists: 'jaira list --json' of every board read; a ticket in none of them
// - filed away, or on a board not read - is asked of jaira alone, and one
// jaira no longer knows has left its lane too. So is one whose listed lane
// differs from the lane it was asked in: the list was read before this
// refresh's awaits, and a question filed since may name a newer lane.
async function settleMoved($: EngineInterface, dir: string, lists: readonly string[]): Promise<void> {
  const ids = watched(threads)
  if (ids.length === 0) return
  const listed = new Map(lists.flatMap(l => [...lanesOf(l)]))
  const lanes = new Map<string, string | null>()
  for (const id of ids) {
    const lane = listed.get(id)
    if (lane !== undefined && threads.every(t => t.about !== id || t.aboutLane === undefined || t.aboutLane === lane)) {
      lanes.set(id, lane)
      continue
    }
    // Exit 5 is jaira's 'no such ticket' - a filed-away one still shows,
    // as done. Any other failure, a timeout, or an answer without a lane
    // that can be read says nothing and is asked again next round.
    const shown = await run($, ['jaira', 'show', id, '--json'], dir)
    const status = shown?.exitCode === 0 ? standOf(shown.stdout).status : undefined
    if (shown?.exitCode === 5) lanes.set(id, null)
    else if (status !== undefined) lanes.set(id, status)
  }
  await change($, ts => moved(ts, lanes, turn), 'moved')
}

async function openAsks($: EngineInterface): Promise<void> {
  // Every opening starts on the original; Translate asks for the person's
  // language, as the Acceptance pane does (FMWBA8).
  const language = languageOf(await settingsJson($))
  // A Translate call still out keeps busy, so the reopened pane starts no
  // second call beside it.
  await update($, asksShownAtom, s => ({ ...(language !== undefined ? { language } : {}), on: false, busy: s.busy, texts: {} }))
  const opened = await $.ui.open({ id: ASKS, title: t.asksTitle, focus: true, closeOnEscape: true })
  if (!opened.isPlaced) await say($, listThreads(threads, turn, t.threadsTitle, t.threadsNone))
}

// t / Translate: every question and option shown, in one call of the cheap
// model; pressed again, the originals. A failed call leaves the originals.
async function toggleTranslation($: EngineInterface): Promise<void> {
  const shown = await read($, asksShownAtom)
  // Back to the original; a call still out keeps busy until it returns, so
  // pressing t again starts no second call beside it.
  if (shown.on) {
    await update($, asksShownAtom, s => ({ ...s, on: false }))
    return
  }
  await update($, asksShownAtom, s => ({ ...s, on: true }))
  await translateAsks($)
}

async function translateAsks($: EngineInterface): Promise<void> {
  const shown = await read($, asksShownAtom)
  if (shown.language === undefined || shown.busy) return
  const language = shown.language
  const texts = askTexts([...(await read($, asksAtom)), ...(await read($, askedAtom))])
  if (texts.length === 0) return
  await update($, asksShownAtom, s => ({ ...s, busy: true }))
  // A call that throws frees Translate too, and leaves the originals.
  let said: string[] | undefined
  try {
    said = await rephrased($, `${REPHRASED_PREFIX}asks`, language, texts, asksTranslatePrompt(language, texts))
  } catch {
    said = undefined
  }
  await update($, asksShownAtom, s => (!s.on || s.language !== language
    ? { ...s, busy: false }
    : { ...s, busy: false, on: said !== undefined, texts: said === undefined ? s.texts : Object.fromEntries(texts.map((x, i) => [x, said[i]!])) }))
  // A question filed while the call was out was skipped by showThreads,
  // which does not start a second call beside a running one: translate it now.
  if (said === undefined) return
  const after = await read($, asksShownAtom)
  const current = askTexts([...(await read($, asksAtom)), ...(await read($, askedAtom))])
  if (after.on && after.language === language && current.some(x => after.texts[x] === undefined)) await translateAsks($)
}

// A pick is the person's answer: sent into the session that asked (reach),
// into this one as their message -
// queued behind a turn still running, never waiting for it - and the
// question leaves the list at once rather than after the next filing.
// The turn it starts is not filed: the engine runs no hook of this mod on
// what the mod submits itself, and hands back no answer for it, so nothing
// tells that turn apart from an agent's (1M3X77, a known limit).
async function answerAsk($: EngineInterface, a: Ask, choice: string): Promise<void> {
  if ((await settle($, new Map([[askKey(a), choice]]), true)).size > 0) return say($, t.askGone)
}

// x: settled without a word into the session - decided elsewhere, in the
// Acceptance pane or by hand.
async function dismissAsk($: EngineInterface, a: Ask): Promise<void> {
  await change($, ts => answerThread(ts, new Set([askKey(a)]), turn), 'dismissed')
}

// An answer the options did not offer is typed in the prompt, which starts
// with what it answers.
async function answerInChat($: EngineInterface, a: Ask): Promise<void> {
  await $.ui.close({ id: ASKS })
  await $.prompt.fill({ text: answerLine(a, '') })
}

// ── metrics ──────────────────────────────────────────────────────────────

async function writeMetrics($: EngineInterface): Promise<void> {
  if (!board || totals.input + totals.cacheRead + totals.cacheWrite === 0) return
  const path = `${await home($)}/.jaira/metrics.csv`
  let existing: string | undefined
  try {
    existing = await $.fs.read(path)
  } catch {}
  let arm = 'live'
  try {
    const settings = JSON.parse((await settingsJson($)) ?? '') as { dispatch?: unknown }
    if (typeof settings.dispatch === 'string') arm = settings.dispatch
  } catch {}
  const line = row({
    arm,
    ticket: carrying?.ticket ?? '',
    session: await sessionId($),
    lane: carrying?.role === 'lane' ? carrying.lane : carrying?.role ?? 'teamlead',
    totals,
    durationMs: (await $.clock.now()) - startedAt,
  })
  await $.fs.write(path, appended(existing, line))
}

// ── the cache guard ──────────────────────────────────────────────────────

// Hold a person's prompt onto a cold cache with a large context: send it,
// compact first, start over, or cancel. Answers the event's result when it
// holds the prompt back; undefined lets it go on.
async function guarded($: EngineInterface, text: string, origin: string, threshold: number, usdPerMTok: number | undefined) {
  const cache = await read($, cacheAtom)
  const held = guard({
    origin,
    text,
    tokens: cache.tokens,
    now: await $.clock.now(),
    lastAnswerAt: lastAnswerAt,
    ttl: cache.ttl,
    threshold,
    model: await $.session.model().catch(() => ''),
    ...(usdPerMTok === undefined ? {} : { usdPerMTok }),
  })
  if (held === undefined) return undefined
  const options = [t.guardSend, t.guardCompact, t.guardClear, t.guardCancel]
  let choice: string
  try {
    choice = await $.ui.ask(t.guardQuestion(held.k, held.coldMinutes, dollars(held.usd), held.isGuess), { options, header: t.guardHeader })
  } catch {
    // Nobody to ask (a -p run) or the question dismissed: send, as without
    // the guard.
    return undefined
  }
  if (choice === t.guardSend) return undefined
  // Whatever else they chose, their words wait in the prompt for them.
  await $.prompt.fill({ text })
  if (choice === t.guardCompact) $.clock.after(0, () => void $.session.compact({}))
  else if (choice === t.guardClear) $.clock.after(0, () => void $.command.run({ command: 'clear' }))
  return { drop: choice }
}

// A message on its way to the model takes along, beside its words, what went
// by without one, and the open questions where they are not as it was last told
// them. A slash command does not: a built-in asks no model.
async function enter($: EngineInterface, e: PromptSubmitInput, next: (e: PromptSubmitInput) => Promise<PromptSubmitResult>): Promise<PromptSubmitResult> {
  if (e.command !== undefined) return next(e)
  const open = asksOf(threads)
  const asks = open.length === 0 ? '' : openLine(open, await questionsDir($))
  const session = await sessionId($)
  const news = asks === (toldAsks.session === session ? toldAsks.line : '') ? [] : [asks === '' ? t.asksNoneOpen : asks]
  const { line: where, told } = await presenceLine($)
  const back = returning
  if (back !== '') news.push(t.isBack(back))
  if (where !== undefined && (back === '' || told !== '')) news.push(where)
  if (where !== undefined && isWriting(e.origin.kind, e.text) && (await read($, presenceAtom)).isKept) news.push(t.writesAway)
  const aside = await takeAside($)
  if (aside === undefined && news.length === 0) return next(e)
  let entered = false
  try {
    const r = await next({ ...e, context: [...(e.context ?? []), ...(aside === undefined ? [] : [aside.line]), ...news] })
    entered = r.drop === undefined
    if (entered) {
      toldAsks = { session, line: asks }
      toldAway = told
      if (returning === back) returning = ''
    }
    return r
  } finally {
    if (!entered) await aside?.undo()
  }
}

// ── where the person is (E38458) ─────────────────────────────────────────

// Read again for every message and every minute: the web, another session or a
// terminal may have set it. jaira is asked only where its file is there. What
// cannot be read, an older jaira included, counts as at the computer, and unread.
async function readPresence($: EngineInterface): Promise<Presence> {
  let now = AT_COMPUTER
  try {
    await $.fs.read(`${await jairaHome($)}/away.json`)
    now = { ...AT_COMPUTER, isUnread: true }
    const said = await run($, ['jaira', 'away', '--json'], await $.session.cwd(), 5_000)
    if (said?.exitCode === 0) now = presenceOf(withoutWarnings(said.stdout))
  } catch {}
  await update($, presenceAtom, () => now)
  return now
}

const untilOf = (p: Presence, now: number) => (p.until === undefined ? '' : t.until(whenOf(p.until, now)))

// The line a message takes along: with each one while the person is not at the
// computer, for a compaction forgets it, and once when they are again. A read that
// fails costs the line alone, never the message.
async function presenceLine($: EngineInterface, isWorker = false): Promise<{ line?: string; told: string }> {
  try {
    const session = await sessionId($)
    const now = await readPresence($)
    if (now.state === 'here') return { ...(toldAway === session && session !== '' ? { line: t.isAtComputer } : {}), told: '' }
    const until = untilOf(now, await $.clock.now())
    // The report of one that carries a ticket is the teamlead's to read.
    if (isWorker) return { line: t.isNotHere(until), told: session }
    return { line: now.state === 'away' ? (now.isActing ? t.isAwayWithMandate(until) : t.isAway(until)) : t.isOnPhone(until), told: session }
  } catch {
    return { told: toldAway }
  }
}

const askWords = async ($: EngineInterface) => returnWords(languageOf(await settingsJson($)))
const askedOf = (w: ReturnType<typeof returnWords>, p: Presence) => `${p.isKept ? w.askAgain : w.ask} ${awayWhere(w, p.awayIn ?? [], p.isEverywhere === true)}`

// The person's answer to whether they are back, for every project they are away in.
// Yes hands back what happened in this one.
async function answerBack($: EngineInterface, isBack: boolean): Promise<string | undefined> {
  const done = await jaira($, await $.session.cwd(), ['back', '--answer', isBack ? 'yes' : 'no', '--json'], BY_PERSON)
  if (!done.ok) await fail($, t.awaySwitch, done.why)
  wroteAt = await $.clock.now()
  await readPresence($)
  return done.ok ? returnOf(done.out) : undefined
}

// Asked before their message goes on. undefined where nobody answered: a -p run, or
// the question dismissed.
let askingBack = ''
async function askBack($: EngineInterface, now: Presence): Promise<boolean | undefined> {
  const w = await askWords($)
  try {
    askingBack = askedOf(w, now)
    const said = await $.ui.ask(askingBack, { options: [w.yes, w.no], header: t.backHeader })
    return said === w.yes ? true : said === w.no ? false : undefined
  } catch {
    return undefined
  }
}

// The person wrote here: they are asked whether they are back, unless their message
// says that they leave or they said No before. Without an answer 'away' is over in this
// project, and only here. What
// happened meanwhile goes to the model with their words. Where that cannot be written
// the mandate goes off, for it would act beside them; and they are told.
async function personWrote($: EngineInterface, isLeaving: boolean): Promise<void> {
  wroteAt = await $.clock.now()
  const now = await readPresence($)
  if (now.state !== 'away' && now.isUntold !== true && now.isUnread !== true) return
  if (now.state === 'away' && now.isKept === true) return
  if (now.state === 'away' && !isLeaving) {
    const isBack = await askBack($, now)
    if (isBack === false) {
      await answerBack($, false)
      return
    }
    const what = isBack === undefined ? undefined : await answerBack($, true)
    if (what !== undefined) {
      returning = what || returning
      return
    }
  }
  const dir = await $.session.cwd()
  const said = await run($, ['jaira', 'back', '--if-away', '--json'], dir, 15_000)
  if (said?.exitCode === 0) {
    returning = returnOf(withoutWarnings(said.stdout)) || returning
    return
  }
  if (now.isUnread !== true && now.isActing !== true) return
  const off = await run($, ['jaira', 'mandate', 'off'], dir, 15_000)
  await fail($, t.mandateSwitch, off?.exitCode === 0 ? t.mandateCut : t.mandateStuck)
}

// A press or /cockpit sets it. Back shows what happened in a pane; the text is
// handed back for where there is none. isPersons: they did it, and no plugin.
async function setPresence($: EngineInterface, state: Presence['state'], isAll: boolean, isPersons = true): Promise<string> {
  // Bare `jaira away --json` only reads.
  const args = [...(state === 'here' ? ['back', '--json'] : state === 'phone' ? ['away', 'phone'] : ['away']), ...(isAll ? ['--all'] : [])]
  const done = await jaira($, await $.session.cwd(), args, isPersons ? BY_PERSON : undefined)
  if (!done.ok) {
    await fail($, t.awaySwitch, done.why)
    return done.why
  }
  // Pressed: the person is here, whatever they last wrote.
  wroteAt = await $.clock.now()
  const now = await readPresence($)
  const what = state === 'here' ? returnOf(done.out) : ''
  if (what !== '') await show($, t.awayTitle, what)
  return what !== '' ? what : whereLine(now, wroteAt)
}

const whereLine = (p: Presence, now: number) =>
  `${t.whereYouAre} ${p.state === 'away' ? t.away : p.state === 'phone' ? t.onPhone : t.atComputer}${untilOf(p, now)}${p.isAll ? ` (${t.allProjects})` : ''}${p.isActing ? ` · ${t.acceptsForYou}` : ''}`

// The switch of the mandate, for this project alone.
async function setMandate($: EngineInterface, isOn: boolean): Promise<void> {
  const done = await jaira($, await $.session.cwd(), ['mandate', isOn ? 'on' : 'off'], BY_PERSON)
  if (!done.ok) await fail($, t.mandateSwitch, done.why)
  await readPresence($)
}

// The buttons to anywhere the person is not, here and in all projects.
function presenceButtons($: EngineInterface, { Button }: Pick<ElementTable, 'Button'>, at: string, states: readonly Presence['state'][]) {
  const one = { here: t.setBack, phone: t.setPhone, away: t.setAway }
  const all = { here: t.setBackAll, phone: t.setPhoneAll, away: t.setAwayAll }
  return states.flatMap(s => [
    <Button key={`${at}-${s}`} label={one[s]} onPress={() => void once($, 'presence', async () => { await setPresence($, s, false) })} />,
    <Button key={`${at}-${s}-all`} label={all[s]} onPress={() => void once($, 'presence', async () => { await setPresence($, s, true) })} />,
  ])
}

// The question in place of the state while they are away, on the band and in the
// Overview; after a No only the way back is left of it.
async function backQuestion($: EngineInterface, { Box, Button, Text }: Pick<ElementTable, 'Box' | 'Button' | 'Text'>, at: string, presence: Presence) {
  const w = await askWords($)
  const press = (isBack: boolean) => () => void once($, 'presence', async () => {
    const what = await answerBack($, isBack)
    if (what) await show($, t.awayTitle, what)
  })
  return (
    <Box key={`${at}-back`} flexDirection="row" flexWrap="wrap">
      <Text bold color="warning">{askedOf(w, presence)} </Text>
      <Button key={`${at}-yes`} label={w.yes} onPress={press(true)} />
      {presence.isKept ? null : <Button key={`${at}-no`} label={w.no} onPress={press(false)} />}
    </Box>
  )
}

// ── the hooks ────────────────────────────────────────────────────────────

// The Overview's Reports tab: the list, one ticket's reports or everybody's.
// Only drawn here; readShown marks what it shows as read.
async function reportsTab($: EngineInterface, { Box, Button, Text }: Pick<ElementTable, 'Box' | 'Button' | 'Text'>) {
  const view = await read($, paneAtom)
  const { from, shown, fresh } = await read($, reportsViewAtom)
  const { language, on: isOn, busy, failed } = await read($, reportsShownAtom)
  const { reports, older, tickets } = await reportsOf($, view, { from, shown })
  if (view === null) {
    return (
      <Box flexDirection="column">
        {tickets.length > 0 ? <Box flexDirection="row"><Button key="reports-all" label={t.allReports} onPress={() => void showReports($, ALL_REPORTS)} /></Box> : null}
        {tickets.length === 0 ? <Text dimColor>{filterWords.none}</Text> : null}
        {tickets.map(x => (
          <Box key={`reports-row-${x.id}`} flexDirection="row">
            <Button key={`reports-${x.id}`} label={x.id} onPress={() => void showReports($, x.id)} />
            <Text bold={x.unread > 0} dimColor={x.unread === 0} wrap="truncate-end"> {t.reportCount(x.n, x.unread, x.last)}</Text>
          </Box>
        ))}
      </Box>
    )
  }
  const isAll = view === ALL_REPORTS
  let csv = ''
  if (!isAll) {
    try {
      csv = await $.fs.read(`${await home($)}/.jaira/metrics.csv`)
    } catch {}
  }
  const usage = isAll ? [] : rowsOf(csv, view)
  const waiting = (await read($, boardAtom))?.waiting.find(w => w.id === view)
  const talked = (await read($, talkAtom)).rows.find(x => x.id === view)
  const isNew = new Set(fresh)
  const isTranslated = (r: Report) => r.translated !== undefined && r.translated.language === language
  const canTranslate = language !== undefined && reports.length > 0
  return (
    <Box flexDirection="column">
      <Box flexDirection="row" columnGap={1}>
        <Button key="reports-back" label={t.backToList} onPress={() => void showReports($, null)} />
        {from > 0 ? <Button key="reports-newest" label={t.newestReports} onPress={() => void showReports($, view)} /> : null}
        {canTranslate && (!isOn || busy || !reports.every(x => isTranslated(x.report))) ? <Button key="reports-translate" label={busy ? t.translating : t.translate} onPress={() => void (busy ? undefined : translateReports($))} /> : null}
        {canTranslate && isOn ? <Button key="reports-original" label={t.original} onPress={() => void showOriginals($)} /> : null}
      </Box>
      {waiting !== undefined ? <Text bold>{waiting.lane}{waiting.verdict !== '' ? ` · ${waiting.verdict}` : ''}</Text> : null}
      <Text bold>{isAll ? t.allReports : t.paneTitle(view)}</Text>
      {talked !== undefined ? <Text>{withBoard(talked.lane, talked.board)} · {talked.title}</Text> : null}
      {talked !== undefined && talked.goal !== '' ? <Text dimColor>{talked.goal}</Text> : null}
      {failed > 0 ? <Text color="warning">{t.reportsNotTranslated(failed)}</Text> : null}
      {reports.length === 0 ? <Text dimColor>{t.paneNothing}</Text> : null}
      {reports.map(({ ticket, report: r }, i) => (
        <Box key={`r-${i}`} flexDirection="column">
          <Text dimColor>── {isAll ? <Text bold>{ticket} · </Text> : null}{stamp(r.at)} · {r.origin}{r.held === true ? ` · ${heldLabel(r)}` : ''}{isUnread(r) || isNew.has(reportId(ticket, r)) ? <Text bold color="warning"> · {t.reportNew}</Text> : null} ──</Text>
          <Text>{isOn && isTranslated(r) ? r.translated!.text : body(r.text)}</Text>
        </Box>
      ))}
      {older > 0 ? <Box flexDirection="row"><Button key="reports-older" label={t.olderReports(older)} onPress={() => void olderReports($)} /></Box> : null}
      {isAll ? null : <Text bold>{t.paneUsage}</Text>}
      {isAll ? null : usage.length === 0 ? <Text dimColor>{t.paneNothing}</Text> : usage.map((u, i) => <Text key={`u-${i}`}>{u}</Text>)}
    </Box>
  )
}

// A session that carries a ticket hears where the person is, and nothing else. A
// line typed there ends no 'away': Herdr types the teamlead's exactly so.
async function withPresence($: EngineInterface, e: PromptSubmitInput, next: (e: PromptSubmitInput) => Promise<PromptSubmitResult>): Promise<PromptSubmitResult> {
  const { line, told } = await presenceLine($, true)
  if (line === undefined) return next(e)
  const r = await next({ ...e, context: [...(e.context ?? []), line] })
  if (r.drop === undefined) toldAway = told
  return r
}

const USAGE_COMMAND = 'cockpit'
const PLUGIN = 'jaira-cockpit'

export const register: Register = (on, options) => {
  const threshold = typeof options.cacheGuardTokens === 'number' ? options.cacheGuardTokens : 30_000
  // Without a default in the manifest, so that a price the person set can be
  // told from none.
  const usdPerMTok = typeof options.usdPerMTok === 'number' ? options.usdPerMTok : undefined
  const nudgeLimit = typeof options.cacheWakes === 'number' ? options.cacheWakes : DEFAULT_NUDGES
  // The share of a model's window, in percent, past which a ticket's next
  // round goes to a new worker.
  const share = typeof options.workerContextShare === 'number' ? options.workerContextShare : DEFAULT_CONTEXT_SHARE

  on('session.start', async ($, e, next) => {
    const started = await next(e)
    startedAt = await $.clock.now()
    // A reload drops the timers that free a pressed row; the lock is the host's and stays.
    await update($, busyAtom, () => ({}))
    // Kept before reports were scoped to a project; no project may show them.
    for (const k of await $.store.keys()) if (isUnscoped(k)) await $.store.delete(k)
    // A session that ended without session.end leaves its mark; the 50 heard
    // from last are plenty.
    const carryingKeys = (await $.store.keys()).filter(k => k.startsWith(CARRYING_PREFIX))
    for (const old of carryingKeys.slice(0, Math.max(0, carryingKeys.length - 50))) await $.store.delete(old)
    const teamleadKeys = (await $.store.keys()).filter(k => k.startsWith(TEAMLEAD_PREFIX))
    for (const old of teamleadKeys.slice(0, Math.max(0, teamleadKeys.length - 50))) await $.store.delete(old)
    // Every session keeps its threads; the 20 heard from last are enough.
    const threadKeys = (await $.store.keys()).filter(k => k.startsWith(THREADS_PREFIX))
    for (const old of threadKeys.slice(0, Math.max(0, threadKeys.length - THREAD_SESSIONS))) await $.store.delete(old)
    await readRecords($)
    const kept = (await $.store.get(await threadsKey($))) as { turn: number; threads?: Thread[]; done?: Ask[] } | undefined
    if (kept !== undefined) {
      turn = kept.turn
      if (kept.threads !== undefined) {
        await importThreads($, { ...kept, threads: kept.threads })
        await $.store.set(await threadsKey($), { turn })
        await showThreads($)
      }
    }
    toldAsks = { session: '', line: '' }
    toldAway = ''
    await syncThreads($)
    await readPresence($)
    await $.command.register({
      name: USAGE_COMMAND,
      description: 'The jaira cockpit: report [id] [all], threads, ticket <id>, workers, away|phone|back [all].',
      argumentHint: 'report [id] | threads | ticket <id> | workers | away [all] | phone [all] | back [all]',
      immediate: true,
    })
    await $.tool.register({
      name: 'report',
      description:
        'Returns the full text of the agent reports and task-notifications about one jaira ticket that reached this conversation shortened, or were held back from it as interim reports, newest first — only those not read yet, unless all is true. Without a ticket, lists the tickets that have kept reports.',
      inputSchema: {
        type: 'object',
        properties: {
          ticket: { type: 'string', description: 'The ticket handle, e.g. MG677R.' },
          all: { type: 'boolean', description: 'Also the reports already read before. Default false: only the new ones.' },
        },
      },
    })
    await $.tool.register({
      name: 'workers',
      description:
        "Lists this session's own context and prompt cache, then every agent carrying a ticket of this jaira board (worker or dispatcher, with an open Herdr tab): ticket, lane, context tokens, minutes its prompt cache stays warm, and whether the ticket's next round would go to the same worker or a new one, and why.",
      inputSchema: { type: 'object', properties: {} },
    })
    await refreshBoard($)
    await refreshCache($)
    await refreshHeld($)
    // The board moves while nobody types; the countdown moves with the clock.
    $.clock.every(60_000, () => {
      void eachMinute($, threshold, nudgeLimit)
      // A question open in its file alone is on no list here.
      void boardAnswers($).catch(() => undefined)
      void phoneDecisions($, share).catch(() => undefined)
      void refreshHeld($)
      void readShown($)
      void refreshPrs($)
      void syncThreads($)
      void refreshCache($)
      void readPresence($).catch(() => undefined)
      void repeatAll($, share)
      void update($, minuteAtom, n => n + 1)
    })
    for (const id of [...repeats.keys()]) stopRepeat(id)
    await repeatAll($, share)
    return started
  })

  on('session.receive', async ($, e, next) => {
    if (await carries($)) return next(e)
    // An answer another session's cockpit passed on arrives whole.
    if (!isAgentReport(e) || (e.origin as { plugin?: string }).plugin === PLUGIN) {
      untouched.add(e.text)
      return next(e)
    }
    const { held, text } = await sorted($, e.text, e.origin.kind)
    // Taken here, another session's message starts no turn and leaves no row.
    if (held !== undefined) return { consumed: t.heldReason(held) }
    // It reaches prompt.submit next: sorted once is enough.
    untouched.add(text ?? e.text)
    return next(text === undefined ? e : { ...e, text })
  }).catch(($, e, next) => next(e))

  on('prompt.submit', async ($, e, next) => {
    if (untouched.delete(e.text)) return enter($, e, next)
    const isCarrying = await carries($)
    // The line that starts a worker is heard even while the read of what this
    // session carries still fails.
    const start = AGENT_ORIGINS.has(e.origin.kind) ? undefined : startOf(e.text)
    if (start !== undefined && await isTakenUp($, start)) {
      // From here on the session is an agent's: what session.start drew goes.
      carrying = start
      await $.store.set(CARRYING_PREFIX + (await sessionId($)), start)
      await update($, boardAtom, () => null)
      // Now, not only at the turn's end: what it sends meanwhile is its own.
      await writeRecord($).catch(() => undefined)
      return withPresence($, e, next)
    }
    if (isCarrying) return withPresence($, e, next)
    if (!AGENT_ORIGINS.has(e.origin.kind) && isTeamleadStart(e.text)) await isTeamleadNow($).catch(() => undefined)
    if (AGENT_ORIGINS.has(e.origin.kind)) {
      // A background task of this session always reports in its own block.
      if (e.origin.kind === 'task-notification' && !NOTIFICATION.test(e.text)) return enter($, e, next)
      const { held, text } = await sorted($, e.text, e.origin.kind, agentName(e))
      // A subagent's message comes this way alone; a drop starts no turn.
      if (held !== undefined) return { drop: t.heldReason(held) }
      if (text === undefined) return enter($, e, next)
      shortened.set(e.text, text)
      // A row that never came keeps nothing alive for long.
      for (const old of [...shortened.keys()].slice(0, Math.max(0, shortened.size - 20))) shortened.delete(old)
      return enter($, { ...e, text }, next)
    }
    const held = await guarded($, e.text, e.origin.kind, threshold, usdPerMTok)
    if (held !== undefined) return held
    personSaid = isPersonsPrompt(e.origin.kind, e.text) ? { text: e.text, saw: threads } : undefined
    // A command the person types names tickets like any other message of theirs.
    if (isWriting(e.origin.kind, e.text.trimStart().replace(/^\//, ''))) {
      const prompt = handlesIn(e.text, pasted)
      $.clock.after(0, () => void talkOf($, { prompt }).catch(() => undefined))
    }
    if (isWriting(e.origin.kind, e.text)) {
      const leave = leaveOf(e.text, await $.clock.now())
      await personWrote($, leave !== undefined).catch(() => undefined)
      if (leave !== undefined) {
        const left = await jaira($, await $.session.cwd(), ['away', ...(leave.until === '' ? [] : ['--until', leave.until])], BY_PERSON)
        if (!left.ok) await fail($, t.awaySwitch, left.why)
      }
    }
    return enter($, e, next)
  }).catch(($, e, next) => next(e))

  // A paste comes without a key. Remembered only: the box stays as it is.
  on('prompt.edit', ($, e, next) => {
    if (e.key === undefined && isDocument(e.inputText)) pasted = [...pasted, e.inputText].slice(-20)
    return next(e)
  }).catch(($, e, next) => next(e))

  // Only the doors a delivery arrives by. The engine's own security default
  // (cc-plugin-sec-default, outermost in Team and Enterprise organisations)
  // passes every person's plugin over on attachment, hook-context and
  // compaction rows, and a hook on those names the cockpit as skipped. A
  // literal, so the engine reads the doors off the source.
  on('session.append', { door: ['prompt', 'delivery'] }, ($, e, next) => next(rewriteRow(e, shortened))).catch(($, e, next) => next(e))

  // Counted per answer, not per turn: a turn's usage is its answers' summed
  // under the last one's model, and a turn can change models on the way.
  on('turn.step', async function* ($, e, next) {
    const result = yield* next(e)
    if (e.agentId === undefined && result.usage !== null) totals = add(totals, result.usage)
    return result
  })

  on('turn.complete', async ($, e, next) => {
    const result = await next(e)
    if (e.agentId !== undefined) return result
    lastAnswerAt = await $.clock.now()
    if (e.reason === 'answer') woken = false
    if (!nudging) nudges = 0
    nudging = false
    turn++
    await writeRecord($)
    if (await carries($)) return result
    await refreshCache($)
    await refreshBoard($)
    const human = personSaid
    personSaid = undefined
    if (e.answer !== '') {
      $.clock.after(0, () => void fileTurn($, human, e.answer))
      $.clock.after(0, () => void talkOf($, { answer: handlesIn(e.answer) }).catch(() => undefined))
    }
    return result
  }).catch(($, e, next) => next(e))

  on('tool.call', async ($, e, next) => {
    if (e.tool === 'mcp__jaira-cockpit__report') {
      // A tool's arguments ride on `e` beside `tool`, not under a key of their own.
      const { ticket, all } = e as { ticket?: unknown; all?: unknown }
      return { result: await reports($, `${typeof ticket === 'string' ? ticket : ''}${all === true ? ' all' : ''}`) }
    }
    if (e.tool === 'mcp__jaira-cockpit__workers') return { result: await workers($, share) }
    if (e.tool === 'Skill' && e.agentId === undefined && e.skill === TEAMLEAD_SKILL) await isTeamleadNow($).catch(() => undefined)
    totals = { ...totals, tools: totals.tools + 1 }
    // The cockpit's own cache guard, and its question whether they are back, ask
    // through the same tool.
    if (e.tool === 'AskUserQuestion' && !e.questions.some(q => q.header === t.guardHeader || (q.header === t.backHeader && q.question === askingBack))) {
      const settle = await dialog($, e).catch(() => undefined)
      const answered = await next(e)
      await settle?.(answered.result).catch(() => undefined)
      return answered
    }
    if (e.agentId !== undefined && (e.tool === 'Bash' || e.tool === 'Monitor')) {
      const { agentId } = e
      const ran = await next(e)
      // A throw here would run the command a second time.
      try {
        const left = runOf(e.tool, e, ran.result, await $.clock.now(), ran.text)
        if (left !== undefined) await update($, runsAtom, all => ({ ...all, [agentId]: withRun(all[agentId], left) }))
      } catch {}
      return ran
    }
    return next(e)
   }).catch(($, e, next) => next(e))

  on('session.end', async ($, e, next) => {
    await writeMetrics($)
    await $.store.delete(CARRYING_PREFIX + (await sessionId($)))
    return next(e)
  }).catch(($, e, next) => next(e))

  on('command.run', { command: USAGE_COMMAND }, async ($, e) => {
    const [sub = '', ...rest] = (e.args ?? '').trim().split(/\s+/)
    // On the Reports tab; as text only where no pane is drawn or has room.
    if (sub === 'report') {
      const { ticket } = reportArgs(rest.join(' '))
      const isShown = await openReports($, ticket === '' ? null : ticket).catch(() => false)
      return { text: !isShown ? await reports($, rest.join(' ')) : ticket === '' ? t.paneReports : t.paneTitle(ticket) }
    }
    if (sub === 'workers') return { text: await workers($, share) }
    if (sub === 'away' || sub === 'phone' || sub === 'back') {
      if (rest.length > 1 || (rest.length === 1 && rest[0] !== 'all')) return { text: t.usageText }
      return { text: await setPresence($, sub === 'back' ? 'here' : sub, rest[0] === 'all', e.origin.kind === 'composer' || e.origin.kind === 'bridge') }
    }
    if (sub === 'threads') return { text: listThreads(threads, turn, t.threadsTitle, t.threadsNone) }
    if (sub === 'ticket' && rest[0]) {
      const id = rest[0].toUpperCase()
      await openReports($, id)
      return { text: t.paneTitle(id) }
    }
    return { text: t.usageText }
  })

  on('ui.render', { component: 'AbovePrompt' }, async ($, e, next) => {
    if (e.props.hasSurvey || (await carries($))) return next(e)
    const view = await read($, boardAtom)
    const cache = await read($, cacheAtom)
    const counts = await read($, threadsAtom)
    const held = await read($, heldAtom)
    const notice = await read($, noticeAtom)
    const explained = await read($, explainedAtom)
    const decided = await read($, decidedAtom)
    const used = await read($, usedAtom)
    const expanded = await read($, expandedAtom)
    const talkOpen = await read($, talkOpenAtom)
    const talk = (await read($, talkAtom)).rows
    const busy = await read($, busyAtom)
    const release = await read($, releaseAtom)
    const hunts = await read($, huntsAtom)
    const presence = await read($, presenceAtom)
    await read($, minuteAtom)
    const now = await $.clock.now()
    const silent = now - (wroteAt ?? startedAt)
    const isOffered = board !== null && presence.state === 'here' && silent >= SILENT_MS
    const waiting = view?.waiting ?? []
    const decisions = Object.entries(decided)
    const c = cacheView(cache.tokens, now, cache.lastAnswerAt ?? undefined, cache.ttl)
    const hasCache = cache.tokens > 0
    const hasThreads = counts.questions + counts.stale > 0
    // The head line: the board's counts and what was used, beside the title.
    const head = [
      ...(view !== null ? [t.workers(view.counts.worker), t.reviews(view.counts.review), t.waitingFor(view.counts.person)] : []),
      ...(used !== '' ? [used] : []),
    ]
    if (head.length === 0 && waiting.length === 0 && talk.length === 0 && decisions.length === 0 && !hasCache && !hasThreads && held.length === 0 && notice === null && release === null && presence.state === 'here' && !isOffered) return next(e)
    const table = $.ui.resolve(e)
    const { Box, Button, Text } = table
    const question = presence.state === 'away' ? await backQuestion($, table, 'presence', presence) : null
    const plain = e.surface === 'terminal' ? true : undefined
    const bracketed = (label: string) => (plain ? `[ ${label} ]` : label)
    // The session line: context, cache, the advice, threads; what asks for
    // action in the warning colour.
    const session: { text: string; color?: 'warning' | 'error' }[] = [
      { text: t.context(c.k) },
      ...(c.minutesLeft !== undefined ? [{ text: t.cacheLeft(c.minutesLeft) }] : cache.lastAnswerAt !== null ? [{ text: t.cacheCold, color: 'warning' as const }] : []),
      ...(c.hint === 'new' ? [{ text: t.hintNew, color: 'error' as const }] : c.hint === 'compact' ? [{ text: t.hintCompact, color: 'warning' as const }] : []),
    ]
    // As many of the held tickets as fit on one line, one at least; the rest
    // are a press away. 4: the frame's own columns, and a button's brackets.
    const heldRoom = e.props.bodyColumns - 4 - t.heldTitle.length - 1
    const heldWidth = (rows: typeof held) => rows.reduce((n, x) => n + t.heldCount(x.id, x.n, x.byModel).length + 4, 0) + (held.length > rows.length ? t.more(held.length - rows.length).length + 4 : 0)
    const heldShown = [BAND_TICKETS, 2, 1].map(n => held.slice(0, n)).find(rows => rows.length <= 1 || heldWidth(rows) <= heldRoom)!
    const band = bandRows(talk, waiting, BAND_TICKETS, { talk: talkOpen, waiting: expanded })
    // How many the button hides, or hid before it was pressed.
    const folded = bandRows(talk, waiting, BAND_TICKETS, { talk: talkOpen, waiting: false }).moreWaiting
    // A ticket's marks, in the theme's colours: a green tick or a red cross
    // per check, a dim '?' where nobody can tell, the review's blockers red.
    const tick = (key: string, ok: boolean | undefined) =>
      ok === undefined ? <Text key={key} dimColor>?</Text> : <Text key={key} color={ok ? 'success' : 'error'}>{ok ? '✓' : '✗'}</Text>
    const marks = (w: Waiting, hunt: Hunt | undefined) => [
      ...(w.shortPath !== undefined ? [<Text key="short" color="warning" bold>{w.shortPath.name}</Text>, SEP] : []),
      `${t.markDod} `, tick('dod', w.dodComplete),
      `${SEP}${t.markHunt} `, hunt === 'skipped' ? <Text key="hunt" dimColor>–</Text> : tick('hunt', hunt === 'ok' ? true : hunt === 'fail' ? false : undefined),
      ...(w.verdict !== ''
        ? [
          SEP, <Text key="blockers" {...(w.blockers.length > 0 ? { color: 'error' as const, bold: true } : { dimColor: true })}>{w.findingsKnown ? t.markBlockers(w.blockers.length) : t.markBlockersUnknown}</Text>,
          SEP, <Text key="notes" dimColor>{w.findingsKnown ? t.markNotes(w.notes.length) : t.markNotesUnknown}</Text>,
        ]
        : []),
      // A verdict an earlier round wrote: said, so a ticket moved on past a
      // refusing review does not reach the person silent.
      ...(w.reviewedIn !== undefined ? [SEP, <Text key="old" color="warning">{t.markOldReview(w.reviewedIn)}</Text>] : []),
      ...(w.question !== '' ? [SEP, <Text key="question" color="warning">?</Text>] : []),
    ]
    const waitingRow = (w: Waiting, isTalked: boolean) => (
      <Box key={`row-${w.id}`} flexDirection="column">
        <Box flexDirection="row">
          <Text wrap="truncate-end">
            <Text bold color={isTalked ? 'claude' : undefined}>{w.id}</Text>{SEP}{w.lane}{SEP}{marks(w, hunts[w.id]?.state)}{' '}
          </Text>
          {isTalked ? <Button key={`open-${w.id}`} label={talkWords.open} onPress={() => void openReports($, w.id)} /> : null}
          {/* Told apart by colour before they are read: the theme's own, so a
              light terminal reads them too; the focus inverts them as any.
              The engine draws a Button's brackets uncoloured, so the
              terminal gets them plain and in the label's colour. */}
          {/* One button for Accept, Give back and the verdict: the
              Acceptance pane shows the ticket and does what is chosen in it. */}
          <Button key={`acceptance-${w.id}`} label={t.acceptance} plain={plain} onPress={() => void once($, w.id, () => openAcceptance($, w))}><Text color="claude" dimColor={busy[w.id] !== undefined}>{bracketed(t.acceptance)}</Text></Button>
          {explained[w.id] !== undefined
            ? <Button key={`read-${w.id}`} label={t.readExplanation} onPress={() => void readExplanation($, w.id, explained[w.id]!)} />
            : null}
          {w.question !== '' && explained[w.id] === undefined
            ? <Button key={`answer-${w.id}`} label={t.answer} onPress={() => void readQuestion($, w.id, w.question)} />
            : null}
          {w.question !== ''
            ? <Button key={`discuss-${w.id}`} label={t.discuss} onPress={() => void once($, w.id, () => openChat($, w.id, 'discuss', w.backTo))} />
            : null}
        </Box>
      </Box>
    )
    // A frame of its own, so the band reads as the cockpit's and not as chat.
    return (
      <Box flexDirection="column" borderStyle="round" borderDimColor paddingX={1}>
        <Box flexDirection="row">
          <Box flexShrink={0}><Text bold color="claude">{t.bandTitle}</Text></Box>
          {head.length > 0 ? <Text dimColor wrap="truncate-end">{'   '}{head.join(SEP)}</Text> : null}
          {board ? <Button key="overview" label={overviewWords.button} onPress={() => void openOverview($, board!.dir)} /> : null}
        </Box>
        {/* What just happened on top, this person's own work below it. No
            blank line and no heading between: a mod's height is limited, and
            the head line says how many wait. The teammates' tickets are in
            the Overview. */}
        {notice !== null ? <Text dimColor wrap="truncate-end">{notice}</Text> : null}
        {presence.state === 'away' ? question : presence.state === 'phone'
          ? <Box key="presence" flexDirection="row" flexWrap="wrap"><Text bold color="warning">{whereLine(presence, now)} </Text>{presenceButtons($, table, 'presence', ['here'])}</Box>
          : isOffered
            ? <Box key="presence-offer" flexDirection="row" flexWrap="wrap"><Text dimColor>{t.silentFor(Math.floor(silent / 60_000))} </Text>{presenceButtons($, table, 'presence', ['away'])}</Box>
            : null}
        {release !== null && board
          ? (
            <Box flexDirection="row">
              <Text color="warning" wrap="truncate-end">{t.released(release.latest, release.installed)}{' '}</Text>
              <Button key="release-update" label={t.update} plain={plain} onPress={() => void once($, RELEASE, () => previewUpgrade($, board!.dir))}><Text color="success" dimColor={busy[RELEASE] !== undefined}>{bracketed(t.update)}</Text></Button>
              <Button key="release-dismiss" label={t.dismiss} onPress={() => void dismissRelease($, release.latest)} />
            </Box>
          )
          : null}
        {/* The tickets talked about on top. One that waits for the person has
            its row of below, with the same buttons and their gates. */}
        {band.talked.map(x => {
          const w = waiting.find(y => y.id === x.id)
          if (w !== undefined) return waitingRow(w, true)
          const { step } = x
          return (
            <Box key={`talk-${x.id}`} flexDirection="row">
              <Text wrap="truncate-end">
                <Text bold color="claude">{x.id}</Text>{SEP}{withBoard(x.lane, x.board)}{SEP}
                {/* Before the title, which is cut first where the row is narrow. */}
                {step?.missing !== undefined ? <Text key="missing" color="warning">{talkWords.missing(step.to, step.missing)}{SEP}</Text> : null}
                {x.title}{' '}
              </Text>
              <Button key={`open-${x.id}`} label={talkWords.open} onPress={() => void openReports($, x.id)} />
              {step !== undefined && step.missing === undefined
                ? <Button key={`step-${x.id}`} label={talkWords.step(step.to)} plain={plain} onPress={() => void once($, x.id, () => stepOn($, x, step.to))}><Text color="claude" dimColor={busy[x.id] !== undefined}>{bracketed(talkWords.step(step.to))}</Text></Button>
                : null}
            </Box>
          )
        })}
        {band.moreTalked > 0 || (talkOpen && talk.length > BAND_TICKETS)
          ? <Box flexDirection="row"><Button key={talkOpen ? 'talk-fewer' : 'talk-more'} label={talkOpen ? talkWords.fewer : talkWords.more(band.moreTalked)} onPress={() => void openTalk($, !talkOpen)} /></Box>
          : null}
        {/* One row per ticket: its marks say whether it can be accepted, the
            verdict, the notes and the question are a press on Verdict away. */}
        {band.waiting.map(w => waitingRow(w, false))}
        {folded > 0
          ? (
            <Box flexDirection="row">
              <Button
                key={expanded ? 'fewer' : 'more'}
                label={expanded ? t.fewer : t.more(folded)}
                onPress={() => void toggleMore($, !expanded)}
              />
            </Box>
          )
          : null}
        {decisions.map(([id, text]) => (
          <Box key={`decided-${id}`} flexDirection="row">
            <Text><Text bold>{id}</Text>{SEP}{t.decided}{' '}</Text>
            <Button key={`decision-${id}`} label={t.readDecision} onPress={() => void readDecision($, id, text)} />
          </Box>
        ))}
        {held.length > 0
          ? (
            <Box flexDirection="row">
              <Box flexShrink={0}><Text dimColor>{t.heldTitle} </Text></Box>
              {heldShown.map(x => <Button key={`held-${x.id}`} label={t.heldCount(x.id, x.n, x.byModel)} onPress={() => void openReports($, x.id)} />)}
              {held.length > heldShown.length ? <Button key="held-more" label={t.more(held.length - heldShown.length)} onPress={() => void openReports($, null)} /> : null}
            </Box>
          )
          : null}
        {hasCache || hasThreads
          ? (
            <Box flexDirection="row">
              {/* One text, cut at its end: parts of their own wrap each by itself. */}
              <Text wrap="truncate-end">
                {session.flatMap((part, i) => [
                  ...(i > 0 ? [<Text key={`sep-${i}`} dimColor>{SEP}</Text>] : []),
                  <Text key={`part-${i}`} color={part.color} dimColor={part.color === undefined}>{part.text}</Text>,
                ])}
                {hasThreads ? <Text key="threads-sep" dimColor>{SEP}</Text> : null}
              </Text>
              {/* The open questions are a press - or q - away: the 'Waiting
                  for you' pane lists them and answers them. Left lying alone
                  is only said. */}
              {counts.questions > 0
                ? <Button key="asks" hotkey="q" label={t.threadsOpen(counts.questions, counts.stale)} plain={plain} onPress={() => void openAsks($)}><Text color="warning">{bracketed(t.threadsOpen(counts.questions, counts.stale))}</Text></Button>
                : hasThreads ? <Text key="threads" color="warning">{t.threadsOpen(counts.questions, counts.stale)}</Text> : null}
            </Box>
          )
          : null}
      </Box>
    )
  })

  // The Acceptance pane, as laid out with Alex on 22.11.2026: the light and
  // the ticket on top, how it got here, each review note with ok / fix /
  // ticket and Explain, then what Execute will do and the button.
  on('ui.render', { component: 'Pane', requestId: ACCEPTANCE }, async ($, e) => {
    const id = await read($, givingAtom)
    const w = (await read($, boardAtom))?.waiting.find(x => x.id === id)
    const table = $.ui.resolve(e)
    const { Box, Button, Text } = table
    const Input = 'Input' in table ? table.Input : undefined
    if (w === undefined) return nothingPane(table, 'acceptance-head', { key: 'acceptance-close', onPress: () => void closeAcceptance($) })
    const choosing = await read($, choosingAtom)
    const items = choosing?.id === w.id ? choosing.items : []
    const seen = await seenOf($, w.id)
    const unseen = seen.filter(x => !x.checked).length
    const tick = (n: number) =>
      void update($, seenAtom, c => (c === null || c.id !== w.id ? c : { ...c, items: c.items.map(x => (x.n === n ? { ...x, checked: !x.checked } : x)) }))
    const story = await read($, storyAtom)
    const s = story?.id === w.id ? story : undefined
    const typed = await read($, typedAtom)
    const refusal = await read($, refusalAtom)
    const reasons = (await read($, reasonsAtom))[w.id] ?? {}
    const said = (await read($, rephrasedAtom))[w.id]
    const translating = (await read($, translatingAtom)) === w.id
    const tr = (x: string) => said?.[x] ?? x
    const hunt = (await read($, huntsAtom))[w.id]
    const light = lightOf(w, hunt, items.map(x => x.cls))
    const first = light.reasons[0]
    const asking = waitsForAnswer(w)
    const exec = executionOf(items, typed, w.acceptTo, unseen, asking)
    const now = await $.clock.now()
    const choose = (n: number, choice: GapItem['choice']) =>
      void update($, choosingAtom, c => (c === null || c.id !== w.id ? c : { ...c, items: c.items.map((x, i) => (i === n ? { ...x, choice } : x)) }))
    // One lock for the row and its pane: a chat Explain all opened, or a
    // press still running, holds it - one ticket is never written by two
    // presses at once. Execute then reads 'running…', dim, and a press on it
    // or Enter in the field does nothing (N5ZZP6): the label is the answer.
    const busy = (await read($, busyAtom))[w.id] !== undefined
    const executeLabel = busy ? t.running : t.execute
    const late = { text: t.stillRunning(w.id, BUSY_MS / 1000), lane: w.lane }
    const go = () => void once($, w.id, async () => execute($, w, await read($, typedAtom), share, Input !== undefined), late)
    // A choice's button: the chosen one bold in its colour, the others dim.
    const CHOICES: [GapItem['choice'], string, 'success' | 'error' | 'suggestion'][] = [['accept', t.choiceOk, 'success'], ['now', t.choiceFix, 'error'], ['later', t.choiceTicket, 'suggestion']]
    const story_ = s?.story
    const turn = s?.turn
    // V7Q8J5: what became of the points the person gave back, and the limits
    // they accepted before folded into one line. A ticket never given back
    // has neither.
    const returned = s?.returned
    const folds = (x: GapItem) => returned !== undefined && isSeenLimit(x)
    const limits = items.filter(folds).length
    const isDrawn = (x: GapItem) => s?.showsLimits === true || !folds(x)
    const firstDrawn = items.findIndex(isDrawn)
    const POINT = { fixed: [t.pointFixed, 'success', ''], stays: [t.pointStays, 'error', t.staysNoWhy], unclear: [t.pointUnclear, 'warning', t.unclearNoWhy] } as const
    // What the ticket went through is side information, drawn dim; the line
    // that says where it stands - DoD, bug hunt, review - stays bright.
    const history: { line: string; dim: boolean }[] = [
      ...(story_ !== undefined ? [{ line: [t.pass(story_.round), ...(story_.back !== undefined ? [t.backFrom(story_.back.count, story_.back.from)] : []), ...(story_.created !== undefined ? [t.age(now - story_.created)] : [])].join(SEP), dim: true }] : []),
      { line: [...(story_ !== undefined && story_.dod.total > 0 ? [t.dodCount(story_.dod.done, story_.dod.total, story_.dod.superseded)] : []), t.huntOnHead(hunt?.state ?? ''), t.review(w.verdict)].join(SEP), dim: false },
      ...((s?.commits?.commits ?? 0) > 0 || s?.pr ? [{ line: [...((s?.commits?.commits ?? 0) > 0 ? [t.commitsFiles(s!.commits!.commits, s!.commits!.files)] : []), ...(s?.pr ? [t.prOpen] : [])].join(SEP), dim: true }] : []),
    ]
    // MK8HD2: the pane reads in blocks, for a reader who skims. Each block
    // opens with its title in colour and a dim rule to the pane's edge (the
    // engine draws a Box's border on all four sides or none, so the rule is
    // text, cut where the pane ends); each head field starts with a bar in
    // its own colour. Theme keys only, so a light terminal reads it too.
    // The title alone shares the row with the rule: what would follow it on
    // that row goes on a line of its own, where it wraps instead of being cut.
    const section = (key: string, title: string) => (
      <Box key={key} marginTop={1}>
        <Text wrap="truncate-end"><Text bold color="claude">{title}</Text><Text dimColor>{` ${RULE}`}</Text></Text>
      </Box>
    )
    const field = (key: string, label: string, colour: 'suggestion' | 'success' | 'warning', text: string) => (
      <Box key={key} marginTop={1}>
        <Text wrap="wrap"><Text bold color={colour}>{`${BAR}${label}`}</Text> {text}</Text>
      </Box>
    )
    return (
      <Box flexDirection="column">
        {headRow({ Box, Button }, 'acceptance-head', { key: 'acceptance-close', label: t.close, onPress: () => void closeAcceptance($) })}
        {/* RQ4TKC: which ticket this is, and how often it lay here. */}
        <Text key="turn" wrap="truncate-end"><Text bold color="claude">{w.id}</Text>{turn === undefined ? '' : ` · ${t.round(turn.round)}`}</Text>
        {turn !== undefined && turn.lastBack !== '' ? <Text key="last-back" color="warning" wrap="truncate-end">{t.lastBack} {turn.lastBack}</Text> : null}
        <Text key="light" wrap="wrap">
          <Text bold color={LIGHT_COLOUR[light.color]}>● {t.light[light.color]}</Text>
          : {first === undefined ? t.lightAccept : tr(t.lightReason(first))}{light.reasons.length > 1 ? t.lightMore(light.reasons.length - 1) : ''}
        </Text>
        {w.shortPath !== undefined ? <Text key="short-path" wrap="wrap"><Text bold color="warning">{t.notChecked(w.shortPath.name, w.shortPath.notChecked)}</Text>{` · ${t.shortPathWhy} ${tr(w.shortPath.why)}`}</Text> : null}
        <Text key="title" bold wrap="wrap">{tr(story_?.title || w.title)}</Text>
        {/* PYR4JK: the question the ticket waits on comes first - it is what
            the person is here for. One that no longer holds the work up stays
            below, beside what was done. */}
        {asking ? field('question', t.question, 'warning', w.question) : null}
        {(story_?.goal || w.goal) ? field('goal', t.goal, 'suggestion', tr(story_?.goal || w.goal)) : null}
        {story_?.what ? field('what', t.done, 'success', tr(story_.what)) : null}
        {story_?.why ? field('why', t.why, 'warning', tr(story_.why)) : null}
        {w.question !== '' && !asking ? <Text key="question" color="warning" wrap="wrap">? {w.question}</Text> : null}
        {returned !== undefined && (returned.isStale || returned.points.length > 0 || returned.unmatched !== undefined) ? section('returned-head', t.returnedHeading) : null}
        {returned?.isStale ? <Text key="returned-stale" color="warning" wrap="wrap">{t.returnedStale}</Text> : null}
        {returned?.unmatched !== undefined ? <Text key="returned-unmatched" wrap="wrap"><Text color="warning">{t.returnedUnmatched}</Text> {tr(returned.unmatched)}</Text> : null}
        {(returned?.points ?? []).map((p, i) => {
          const [label, colour, noWhy] = POINT[p.state]
          const why = p.why !== '' ? tr(p.why) : returned?.isStale ? '' : noWhy
          return (
            <Box key={`point-${w.id}-${i}`} flexDirection="column">
              <Text wrap="wrap"><Text bold color={colour}>{label}</Text> {tr(p.text)}</Text>
              {why !== '' ? <Text wrap="wrap">{`  ${t.pointWhy} ${why}`}</Text> : null}
            </Box>
          )
        })}
        {section('history-head', t.historyHeading)}
        <Text key="history-where" dimColor wrap="wrap">{[w.id, w.lane, ...(w.reviewedIn !== undefined ? [t.reviewedIn(w.reviewedIn)] : [])].join(SEP)}</Text>
        {history.map(({ line, dim }, i) => <Text key={`history-${i}`} wrap="wrap" dimColor={dim}>{line}</Text>)}
        {(s?.release.length ?? 0) > 0 ? section('release-head', t.releaseNote) : null}
        {(s?.release ?? []).map((line, i) => <Text key={`release-${i}`} wrap="wrap">{line}</Text>)}
        {/* DKMG91: what only the person can tick, apart and above the review
            notes; Accept ticks these on the ticket before it moves it. */}
        {seen.length > 0 ? section('seen-head', t.checkYourself) : null}
        {seen.map((x, i) => (
          <Button key={`seen-${w.id}-${x.n}`} label={x.text} plain {...(i === 0 ? { autoFocus: true as const } : {})} onPress={() => tick(x.n)}>
            <Text wrap="wrap" {...(x.checked ? { color: 'success' } : {})}>{`${x.checked ? '[✓]' : '[ ]'} ${x.n}. ${x.text}`}</Text>
          </Button>
        ))}
        {items.length > 0 ? section('notes-head', t.notesChoose) : null}
        {returned !== undefined && !returned.tellsNew && !returned.isStale && items.length > 0 ? <Text key="new-unknown" dimColor wrap="wrap">{t.newUnknown}</Text> : null}
        {!w.findingsKnown ? <Text dimColor wrap="wrap">{t.notesNotKept}</Text> : null}
        {items.map((x, i) => !isDrawn(x) ? null : (
          <Box key={`note-${w.id}-${i}`} flexDirection="column" marginTop={i > firstDrawn ? 1 : 0}>
            <Text key={`text-${w.id}-${i}`} wrap="wrap">
              {`${NOTE_MARK[x.cls]} `}{x.isNew ? <Text bold color="warning">{`${t.isNew} `}</Text> : null}{tr(x.text)}
              {x.earlier !== undefined ? <Text dimColor>{` ${t.decidedBefore}`}</Text> : null}
            </Text>
            <Box flexDirection="row">
              {CHOICES.map(([c, label, colour], j) => (
                <Button key={`${c}-${w.id}-${i}`} label={label} plain {...(i === firstDrawn && j === 0 && seen.length === 0 && !asking ? { autoFocus: true as const } : {})} onPress={() => choose(i, c)}>
                  <Text {...(x.choice === c ? { bold: true, color: colour } : { dimColor: true })}>{x.choice === c ? `[•${label}]` : `[ ${label} ]`}</Text>
                </Button>
              ))}
              <Button key={`why-${w.id}-${i}`} label={t.explainNote} onPress={() => void explainNote($, w.id, story_?.title || w.title, x.text)} />
            </Box>
            {reasons[x.text] !== undefined ? <Text dimColor wrap="wrap">{`  ${reasons[x.text] === '' ? t.explaining : reasons[x.text]}`}</Text> : null}
          </Box>
        ))}
        {limits > 0
          ? (
            <Box marginTop={firstDrawn < 0 ? 0 : 1}>
              <Button key={`limits-${w.id}`} label={t.seenLimits(limits, s?.showsLimits === true)} plain {...(firstDrawn < 0 && seen.length === 0 && !asking ? { autoFocus: true as const } : {})} onPress={() => void update($, storyAtom, x => (x?.id !== w.id ? x : { ...x, showsLimits: x.showsLimits !== true }))}>
                <Text dimColor wrap="wrap">{t.seenLimits(limits, s?.showsLimits === true)}</Text>
              </Button>
            </Box>
          )
          : null}
        <Box marginTop={1}><Text bold wrap="wrap">{t.summary(exec.step, exec.fix, exec.followUps, w.acceptTo ?? '', w.acceptEnds)}</Text></Box>
        {refusal?.id === w.id ? <Text key="refusal" color="error" wrap="wrap">{refusal.text}</Text> : null}
        {Input !== undefined
          ? (
            <Input
              key={`typed-${w.id}`}
              {...fieldTexts(asking, exec.asksWhy, items.length > 0)}
              submitLabel={executeLabel}
              {...((items.length === 0 || asking) && seen.length === 0 ? { autoFocus: true as const } : {})}
              onInput={(text: string) => void update($, typedAtom, () => text)}
              onSubmit={(text: string) => {
                void update($, typedAtom, () => text)
                // Enter in the field never accepts by itself - one Enter too
                // many would take the ticket to done: that is Execute's.
                // Words typed, or a note to fix, it carries out.
                // While Execute reads running…, Enter does nothing at all -
                // not even the nothing-to-fix notice.
                if (busy) return
                const plan = executionOf(items, text, w.acceptTo, unseen, asking)
                if ((plan.step === 'accept' || plan.step === 'needSeen') && !plan.asksWhy) return void say($, t.nothingToFix(w.id))
                void once($, w.id, () => execute($, w, text, share), late)
              }}
            />
          )
          : null}
        <Box flexDirection="row">
          <Button key={`execute-${w.id}`} label={executeLabel} onPress={go}><Text bold dimColor={busy}>{executeLabel}</Text></Button>
          <Button key={`explain-all-${w.id}`} label={t.explainAll} onPress={() => void once($, w.id, () => openChat($, w.id, 'explain'))} />
          {s?.language !== undefined
            ? <Button key={`translate-${w.id}`} hotkey="t" label={said !== undefined ? t.original : translating ? t.translating : t.translate} onPress={() => void translate($, w)} />
            : null}
        </Box>
      </Box>
    )
  })

  on('ui.render', { component: 'Pane', requestId: EXPLANATION }, async ($, e) => {
    const explaining = await read($, explainingAtom)
    const { Box, Button, Text } = $.ui.resolve(e)
    if (explaining === null) return nothingPane({ Box, Button, Text }, 'explanation-head', { key: 'explanation-close', onPress: () => void $.ui.close({ id: EXPLANATION }) })
    const { id, decided } = explaining
    const x = explanationOf(explaining.text)
    const ticket = await waitingTicket($, id)
    const open = decided === undefined
    const pick = (o: Option) => {
      void $.ui.close({ id: EXPLANATION })
      void decide($, id, `${o.key}) ${o.text}`, o.action, share, explaining.question === true)
    }
    // An option whole: what it says, what picking it does in the band's
    // colours for that step, whether the review recommends it, highlighted;
    // the rest of the row neutral. Drawn as many rows as it needs.
    const mark = (a: Action) => (a === 'accept' ? t.actionAccept : t.actionGiveBack)
    // A review note's class in the theme's colours, so a light terminal reads
    // them too: a blocker red, a small edge yellow, a known limit dim, one
    // that belongs to another ticket blue.
    const noteMark = (cls: NoteClass, label: string) =>
      cls === 'limit'
        ? <Text dimColor>{`[${label}]`}</Text>
        : <Text bold color={cls === 'blocker' ? 'error' : cls === 'edge' ? 'warning' : 'suggestion'}>{`[${label}]`}</Text>
    const said = (o: Option) =>
      `${o.text}${o.action !== undefined ? ` ${mark(o.action)}` : ''}${o.key === x.recommended ? ` ${t.recommended}` : ''}`
    const line = (o: Option) => (
      <Text wrap="wrap">
        {o.text}
        {o.action !== undefined ? <Text color={o.action === 'accept' ? 'success' : 'error'}>{` ${mark(o.action)}`}</Text> : null}
        {o.key === x.recommended ? <Text color="suggestion">{` ${t.recommended}`}</Text> : null}
      </Text>
    )
    // Each row's digit is its place, whatever the note numbered it: the
    // engine draws it as '1:' before the row — before the label too, where a
    // surface draws no children, so the label leaves it out — and takes it
    // as the key that picks it, which a letter could not be in capitals. Own
    // answer is the digit after the last option.
    const digit = (key: string) => String(x.options.findIndex(o => o.key === key) + 1)
    const ownDigit = String(x.options.length + 1)
    return (
      <Box flexDirection="column">
        {headRow({ Box, Button }, 'explanation-head', { key: 'explanation-close', label: t.close, onPress: () => void $.ui.close({ id: EXPLANATION }) })}
        {about(Text, ticket)}
        <Box marginTop={ticket !== undefined ? 1 : 0}><Text bold>{explaining.question === true ? t.answerOn(id) : t.explanationOf(id)}</Text></Box>
        {x.parts.map((p, i) => p.kind === 'option'
          // Open, each option is a row of its own to pick: the engine's
          // Select draws one line per option and cuts a long one, so the
          // choice would hide what is chosen. Its digit picks it too.
          ? open
            ? <Button key={`pick-${id}-${p.key}`} plain hotkey={digit(p.key)} label={said(p)} {...(p.key === (x.recommended ?? x.options[0]?.key) ? { autoFocus: true as const } : {})} onPress={() => pick(p)}>{line(p)}</Button>
            : <Box key={`part-${i}`} flexDirection="row"><Text bold>{`  ${p.key}) `}</Text>{line(p)}</Box>
          // The status line: a green tick or a red cross per check.
          : p.kind === 'status'
            ? <Box key={`part-${i}`} flexDirection="row" marginBottom={1}><Text wrap="wrap">{p.checks.map((c, j) => (
                <Text key={`check-${j}`}>
                  {j > 0 ? '   ' : ''}
                  {c.unknown ? <Text dimColor>{'? '}</Text> : c.ok === undefined ? null : <Text color={c.ok ? 'success' : 'error'}>{c.ok ? '✓ ' : '✗ '}</Text>}
                  {c.label}
                </Text>
              ))}</Text></Box>
          // A review note: only its class mark coloured, the text plain.
          : p.kind === 'note'
            ? <Box key={`part-${i}`} flexDirection="row"><Text wrap="wrap">{noteMark(p.cls, p.label)} {p.text}</Text></Box>
          // The recommendation, bold in a colour of its own.
          : p.kind === 'recommendation'
            ? <Box key={`part-${i}`} marginTop={1}><Text wrap="wrap" bold color="claude">{p.text}</Text></Box>
          // A paragraph a line apart; the options one under the other.
          : <Box key={`part-${i}`} marginTop={i > 0 && x.parts[i - 1]?.kind !== 'status' ? 1 : 0} marginBottom={x.parts[i + 1]?.kind === 'option' ? 1 : 0}><Text wrap="wrap">{p.text}</Text></Box>)}
        {/* Answered already, on the ticket: the choice is read, not offered again. */}
        {open
          ? <Box marginTop={1}><Button key={`pick-${id}-own`} plain hotkey={ownDigit} {...(x.options.length === 0 ? { autoFocus: true as const } : {})} label={t.ownAnswer} onPress={() => void askOwnAnswer($, id, explaining.question === true)} /></Box>
          : <Box marginTop={1}><Text wrap="wrap"><Text bold>{t.decidedAs}</Text> {decided}</Text></Box>}
      </Box>
    )
  })

  on('ui.render', { component: 'Pane', requestId: ANSWER }, async ($, e) => {
    const answering = await read($, answeringAtom)
    const id = answering?.id ?? null
    const table = $.ui.resolve(e)
    const { Box, Text } = table
    const Input = 'Input' in table ? table.Input : undefined
    if (id === null || Input === undefined) return <Box><Text dimColor>{t.paneNothing}</Text></Box>
    return (
      <Box flexDirection="column">
        <Input
          key={`answer-${id}`}
          label={t.ownLabel}
          placeholder={t.ownPlaceholder}
          submitLabel={t.decide}
          autoFocus
          onSubmit={(answer: string) => {
            // Nothing typed: the pane stays open for the answer.
            if (answer.trim() === '') return
            void update($, answeringAtom, () => null)
            void $.ui.close({ id: ANSWER })
            // An own answer asks for something the options did not offer:
            // it goes back, with the answer as the reason - unless it answers
            // the ticket's open question, which goes to its worker instead.
            void (answering?.question === true
              ? decide($, id, answer.trim(), undefined, share, true)
              : decide($, id, answer.trim(), 'giveBack', share))
          }}
        />
      </Box>
    )
  })

  // The 'Waiting for you' pane (1M3X77): every question the session put to
  // the person and nobody answered, asked last first - its ticket and title,
  // the question, its options one row each. A digit picks an option, counted
  // down the whole pane, so the first nine are a key away.
  on('ui.render', { component: 'Pane', requestId: ASKS }, async ($, e) => {
    const asks = await read($, asksAtom)
    const now = await $.clock.now()
    // Pruned as it is drawn too: a pane left open over a day drops what aged.
    const asked = recent(await read($, askedAtom), now)
    const shown = await read($, asksShownAtom)
    const { Box, Button, Text } = $.ui.resolve(e)
    const close = { key: 'asks-close', label: t.close, onPress: () => void $.ui.close({ id: ASKS }) }
    // In the original until Translate is pressed; again, back to it (CSQXKR).
    const inShown = (x: string) => (shown.on ? shown.texts[x] ?? x : x)
    const translate = shown.language !== undefined && asks.length + asked.length > 0
      ? [<Button key="asks-translate" hotkey="t" label={shown.busy ? t.translating : shown.on ? t.original : t.translate} onPress={() => void toggleTranslation($)} />]
      : []
    const head = headRow({ Box, Button }, 'asks-head', close, translate)
    const when = (a: Ask) => [
      ...(a.askedAt !== undefined ? [t.askedAt(whenOf(a.askedAt, now))] : []),
      ...(a.answeredAt !== undefined ? [t.answeredAt(whenOf(a.answeredAt, now))] : []),
    ].join(' · ')
    const top = (a: Ask) => (
      <Text wrap="truncate-end">
        <Text bold color="claude">{a.ticket ?? t.asksNoTicket}</Text>{SEP}<Text bold>{a.title}</Text>
        {when(a) !== '' ? <Text dimColor>{SEP}{when(a)}</Text> : null}
      </Text>
    )
    if (asks.length === 0 && asked.length === 0) {
      return (
        <Box flexDirection="column">
          {head}
          <Text dimColor>{t.asksNone}</Text>
        </Box>
      )
    }
    let n = 0
    return (
      <Box flexDirection="column">
        {head}
        {asks.length === 0 ? <Text dimColor>{t.asksNone}</Text> : null}
        {asks.map((a, i) => (
          <Box key={`ask-${a.thread}`} flexDirection="column" marginTop={i > 0 ? 1 : 0}>
            {top(a)}
            <Text wrap="wrap">? {inShown(a.question)}</Text>
            {a.body !== undefined ? <Text wrap="wrap">{inShown(a.body)}</Text> : null}
            {a.options.map((o, j) => {
              n++
              return (
                <Button
                  key={`ask-${a.thread}-${j}`}
                  plain
                  label={inShown(o)}
                  {...(n <= 9 ? { hotkey: String(n) } : {})}
                  {...(i === 0 && j === 0 ? { autoFocus: true as const } : {})}
                  onPress={() => void answerAsk($, a, o)}
                >
                  <Text wrap="wrap">{inShown(o)}</Text>
                </Button>
              )
            })}
            <Box flexDirection="row" columnGap={1}>
              <Button key={`ask-${a.thread}-chat`} label={t.answerInChat} {...(a.options.length === 0 && i === 0 ? { autoFocus: true as const } : {})} onPress={() => void answerInChat($, a)} />
              <Button key={`ask-${a.thread}-done`} label={t.asksDone} {...(i === 0 ? { hotkey: 'x' } : {})} onPress={() => void dismissAsk($, a)} />
            </Box>
          </Box>
        ))}
        {asked.length > 0
          ? (
            <Box key="asks-answered" flexDirection="column" marginTop={1}>
              <Text dimColor>{'─'.repeat(Math.max(10, Math.min(60, e.props.bodyColumns)))}</Text>
              <Text dimColor bold>{t.asksAnswered}</Text>
              {asked.map((a, i) => (
                <Box key={`asked-${a.thread}-${a.answeredAt}-${i}`} flexDirection="column" marginTop={i > 0 ? 1 : 0}>
                  <Text dimColor wrap="truncate-end">{a.ticket ?? t.asksNoTicket}{SEP}{a.title}{when(a) !== '' ? `${SEP}${when(a)}` : ''}</Text>
                  <Text dimColor wrap="wrap">? {inShown(a.question)}</Text>
                  {a.answer !== undefined ? <Text dimColor wrap="wrap">-&gt; {inShown(a.answer)}</Text> : null}
                </Box>
              ))}
            </Box>
          )
          : null}
      </Box>
    )
  })

  on('ui.render', { component: 'Pane', requestId: OVERVIEW }, async ($, e) => {
    const elements = $.ui.resolve(e)
    const tab = await read($, overviewTabAtom)
    const reports = { unread: await read($, unreadReportsAtom), body: tab === 'reports' ? await reportsTab($, elements) : null }
    const presence = await read($, presenceAtom)
    const { Box, Text } = elements
    const isAway = presence.state === 'away'
    const row = <Box key="overview-where" flexDirection="row" flexWrap="nowrap"><Text wrap="truncate-end">{whereLine(presence, await $.clock.now())} </Text>{presenceButtons($, elements, 'where', (['here', 'phone', 'away'] as const).filter(s => s !== presence.state && !(isAway && s === 'here')))}<elements.Button key="where-mandate" label={presence.hasMandate ? t.mandateOff : t.mandateOn} onPress={() => void once($, 'presence', async () => { await setMandate($, presence.hasMandate !== true) })} /></Box>
    const where = isAway ? <Box key="overview-away" flexDirection="column">{await backQuestion($, elements, 'where', presence)}{row}</Box> : row
    const unread = await read($, overviewReadingAtom) ? overviewWords.reading : overviewDir === undefined ? t.workersNoBoard : overviewWords.unread
    return drawOverview(elements, where, await read($, overviewAtom) ?? unread, reports, await read($, overviewPrsAtom), { rows: (await read($, overviewAtom))?.theirs ?? [], open: await read($, theirsOpenAtom) }, { tab, folded: await read($, overviewFoldedAtom), people: await read($, overviewPeopleAtom), lanes: await read($, overviewLanesAtom), kinds: await read($, overviewKindsAtom) }, {
      close: () => {
        overviewOpen = false
        stopFrames()
        void $.ui.close({ id: OVERVIEW })
      },
      tab: tab => void showTab($, tab),
      theirs: () => void update($, theirsOpenAtom, open => !open),
      discuss: w => void once($, w.id, () => openChat($, w.id, 'discuss', w.backTo)),
      fold: key => void update($, overviewFoldedAtom, f => ({ ...f, [key]: !f[key] })),
      person: name => void update($, overviewPeopleAtom, p => cycled(p, name)),
      everybody: () => void update($, overviewPeopleAtom, () => NO_FILTER),
      lane: id => void update($, overviewLanesAtom, l => cycled(l, id)),
      allLanes: () => void update($, overviewLanesAtom, () => NO_FILTER),
      kind: kind => void update($, overviewKindsAtom, k => cycled(k, kind)),
      allKinds: () => void update($, overviewKindsAtom, () => NO_FILTER),
    }, {
      workers: await read($, workersAtom),
      missing: await read($, workersMissingAtom),
      unlisted: await read($, workersUnlistedAtom),
      colors: await read($, workersColorsAtom),
      hats: await read($, workersHatsAtom),
      since: await read($, workersSinceAtom),
      reports: await read($, workersReportsAtom),
      now: await $.clock.now(),
      falling: await fallingOf($),
      frame: await read($, workersFrameAtom),
      columns: e.props.bodyColumns,
      rows: e.props.scroll.bodyRows - OVERVIEW_ROWS,
    })
  })

  // The Workers tab's frames stop with the pane when the person closes it;
  // its own Close button stops them itself, as this hook does not hear it.
  on('ui.close', async ($, e, next) => {
    if (e.id === OVERVIEW) {
      overviewOpen = false
      stopFrames()
    }
    // Closed by key: what a press still has to say no longer fits in it.
    if (e.id === ACCEPTANCE) await update($, givingAtom, () => null)
    return next(e)
  }).catch(($, e, next) => next(e))

  // What the ticket is for, before anything about it: a pane opened from the
  // band is read by someone who may not remember the ticket.
  const about = (Text: ElementTable['Text'], w: Waiting | undefined) =>
    w === undefined
      ? []
      : [
        <Text key="about-title" bold wrap="wrap">{w.title}</Text>,
        ...(w.goal !== '' ? [<Text key="about-goal" wrap="wrap"><Text bold>{t.goal}</Text> {w.goal}</Text>] : []),
      ]

  on('ui.render', { component: 'Pane', requestId: MESSAGE }, async ($, e) => {
    const message = await read($, messageAtom)
    const { Box, Button, Text } = $.ui.resolve(e)
    return (
      <Box flexDirection="column">
        {headRow({ Box, Button }, 'message-head', { key: 'message-close', label: t.close, onPress: () => void $.ui.close({ id: MESSAGE }) })}
        <Text bold>{message?.title ?? ''}</Text>
        <Text wrap="wrap">{message?.text ?? ''}</Text>
      </Box>
    )
  })

  // Update's preview, and the one press that writes: Cancel holds the focus,
  // so an Enter pressed once too often writes nothing.
  on('ui.render', { component: 'Pane', requestId: UPGRADE }, async ($, e) => {
    const u = await read($, upgradeAtom)
    const { Box, Button, Text } = $.ui.resolve(e)
    if (u === null || !board) return <Box><Text dimColor>{t.paneNothing}</Text></Box>
    const dir = board.dir
    return (
      <Box flexDirection="column">
        <Text wrap="wrap">{t.upgradeIntro(u.from, u.to)}</Text>
        <Text wrap="wrap">{u.preview}</Text>
        <Box flexDirection="row" marginTop={1}>
          <Button key="upgrade-confirm" label={t.confirmUpgrade(u.to)} onPress={() => void once($, RELEASE, () => upgradeJaira($, dir, u.to))} />
          <Button key="upgrade-cancel" label={t.cancel} autoFocus onPress={() => void $.ui.close({ id: UPGRADE })} />
        </Box>
      </Box>
    )
  })
}
