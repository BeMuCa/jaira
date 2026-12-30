import type { On, SessionRateLimit } from 'claude-code'
import { describe, expect, mock, test } from 'claude-code/testing'
import { noteOf, answered, decisionLines, acceptTreeFor, questionChoices, backLaneOf, carrierFor, originOf, onHost, pendingOf, classOf, clipLines, commitNaming, commitsOf, executionOf, followTitle, gapItems, notePaths, explanationNotes, type GapItem, KILLS_SCRIPT, languageOf, lightOf, reasonOf, reasonPrompt, releaseLines, rephrasedOf, returnedOf, seenToTick, snapshotOf, storyOf, translatePrompt, type Waiting } from '../hooks/board.ts'
import { HAIKU_RULES, MESSAGE_BYTES } from '../hooks/haiku.ts'
import { RUNS_SCRIPT } from '../hooks/progress.ts'
import { reportLine } from '../hooks/digest.ts'
import { register } from '../hooks/register.tsx'
import { durationOf, prsOf, stoneSize } from '../hooks/overview.ts'
import { heldLabel } from '../hooks/filter.ts'
import { leaveOf } from '../hooks/presence.ts'
import { overviewWords } from '../hooks/texts.ts'
import { ANSWERED_MS, answer as answerThread, askKey, answerLine, asksOf, asksTranslatePrompt, classifyPrompt, file, moved, parseFiling, recent, settled, titled, untitled, watched, whenOf, type Filing, type Thread } from '../hooks/threads.ts'

// A world beneath the plugin: a repository at /repo with a board, jaira, git
// and Herdr answering from memory, and every command the plugin runs
// recorded. `board: false` is a project with no .jaira/.

type World = {
  ran: string[][]
  // The jaira commands that were run as the person's own.
  asPerson: string[]
  files: Map<string, string>
  usage: { tokens: number; rateLimits: SessionRateLimit[] }
  // The model the session runs on.
  runs: string
  // What the answer of the next turn.step used.
  used: unknown
  // What the engine says of the prompt cache: `requestAt` is its last request,
  // moved by every answer; `isUnsaid` leaves the figure out.
  cache: { requestAt?: number; ttl: '5m' | '1h'; isCold?: boolean; isUnsaid?: boolean }
  // What this session is doing, as $.session.info() says; idle unless set.
  state?: 'busy' | 'waiting' | 'unknown'
  // Run at each `jaira show`, before it answers.
  onShow?: () => void
  tickets: unknown[]
  // The phones registered with jaira web, and what they decided, each handed
  // out once by 'jaira web decisions take'.
  phones?: number
  decisions?: unknown[]
  // What the page on a phone asks for, each handed out once by 'jaira web
  // asks take'; answerFits: 'asks done' with a longer answer fails.
  phoneAsks?: unknown[]
  answerFits?: number
  tabs: { tab_id: string; label: string; agent_status?: string }[]
  // What KILLS_SCRIPT prints; unset, nothing, as where there is no /proc.
  kills?: string
  killsFail?: boolean
  // What RUNS_SCRIPT prints for these output files; unset, it fails.
  runsLook?: (paths: string[]) => string
  // A background command's result does not say where its output goes.
  pathless?: boolean
  // The old worker's pane went away after the tab list was read.
  paneGone: boolean
  // What each `herdr pane get` answers as the pane's agent_status, in order;
  // once used up, the pane is idle. '-' is a pane its claude has left.
  paneStates: string[]
  // When set, every `jaira move` waits here, in order, until the test lets it go.
  held: (() => void)[] | undefined
  // A forced move answers without moving the ticket: the row stays in the
  // band, for a test about the row and not about where the ticket went.
  stay?: boolean
  // This session's subagents, as $.agent.list() gives them.
  agents: { id: string; description: string; type: string; status: string; name?: string }[]
  // `jaira lanes --json` of a build before human_exit.
  oldJaira: boolean
  // The repository's boards besides today's, as `jaira boards --json` names
  // them; one without lanes is a board whose `lanes --board` read fails.
  boards: Record<string, { lanes?: unknown[]; tickets: unknown[]; next?: (string | object)[] }>
  // What `jaira boards` says when it fails.
  boardsFail?: string
  // The logbook files the ticket's branch holds, as git ls-tree lists them.
  branchLogbook?: string
  // What `jaira show` says of a ticket it refuses, with its exit code.
  showFails?: Record<string, { exitCode: number; stderr: string }>
  asked: string[]
  answer: string
  model: string
  modelCalls: number
  // The time limit each of those calls was given, and whether it ran out.
  timeouts?: (number | undefined)[]
  modelThrows?: boolean
  // The prompts the cheap model was handed, in order.
  prompts: string[]
  // The cheap model gives no answer: offline, or the call failed.
  modelDown?: boolean
  // Translate answers each text it is handed from this, a text not in it as
  // it is; undefined: it answers model.
  translations?: Record<string, string>
  // The exit code 'jaira show <id>' fails with, by id; unset: it answers.
  showExit?: Record<string, number>
  // The Explain-on-one-note calls, and what each answers; undefined: no
  // answer.
  reasonPrompts: string[]
  // The timeout each of these calls carried.
  reasonTimeouts: (number | undefined)[]
  reason?: string
  // What `jaira show --json` adds for a ticket beyond its body and lane, and
  // what `git log --format=%h --name-only --grep=<id>` prints.
  shows: Record<string, Record<string, unknown>>
  // A dry run into this lane answers with this error instead (6E52FW).
  refuseDry?: Record<string, string>
  // The mandate acts: a dry run not asked as the person's is judged as the teamlead's.
  isTeamleadJudged?: boolean
  // A forced move into this lane fails (6E52FW).
  failMoveTo?: string
  idLog: string
  // What \`git log -p\` prints; what a move to in-progress fails with.
  patches?: string
  moveFails?: string
  // When set, every cheap-model call waits here, in order, answering with
  // what w.model held when it was made.
  modelHeld?: (() => void)[]
  // Haiku's answer about an unclear message, and the requests it was sent.
  haiku?: (prompt: string) => object | Promise<object>
  haikuAsked: Record<string, unknown>[]
  filled: string[]
  store: Map<string, unknown>
  // A key prefix whose writes the store refuses with an error.
  storeRefuses?: string
  // How many characters of JSON the store takes in all.
  storeHolds?: number
  // The session's id, where /clear gave it another.
  session?: string
  // Run once, between a versioned read and the write that follows it.
  beforeSet?: (store: Map<string, unknown>) => void
  // The store fails altogether: no read, no write.
  storeFails?: boolean
  // jaira list fails.
  listFails?: boolean
  status: (string | undefined)[]
  // What a dry run of a move refuses, by code: a person's lane always refuses
  // needs_human, the exit Accept stands for.
  refusals: { code: string; message: string }[]
  // A jaira older than the board: it warns on a line before what it prints.
  warns: boolean
  // What `jaira --version` names: before 0.3.7 a move back out of a
  // person's lane without --force is refused.
  version: string
  // `jaira note` with a give-back reason fails after the move went through.
  noteFails: boolean
  toasts: string[]
  // The definition-of-done item whose `jaira dod` fails (DKMG91).
  dodFails?: string
  // The one it gives no answer about in time.
  dodHangs?: string
  // Any other command that gives none: its argv in one line.
  hangs?: RegExp
  // `jaira whoami` fails.
  whoamiFails?: boolean
  // What `jaira whoami --json` says; undefined: it says nothing.
  me?: { identity: string; aliases: string[] }
  // The ticket bodies `jaira show --json` gives, by id.
  bodies: Record<string, string>
  // The bughunt key `jaira show --brief --json` gives, by id; an id without
  // one gets a brief without the key, as from a jaira older than it.
  hunts: Record<string, { at: string; state: string } | null>
  // The commits `git merge-base --is-ancestor <commit> HEAD` finds in the
  // checkout it runs in, by directory ('@/...'); any other answers 1.
  contains: Record<string, string[]>
  // What each `jaira answering next --json` prints, in turn; then nothing new.
  mail: (string | Promise<string>)[]
  dropsLater?: Promise<void>
  // What the plugin submitted to this session's conversation itself.
  submitted: string[]
  // How often the board's answers were looked for.
  looks: number
  // What rode along with each message that entered, and whether one is refused.
  contexts: string[][]
  // Where the person is, once somebody set it.
  where?: { state: string; all?: boolean; until?: string; untold?: { from: string }[] }
  drops: boolean
  // The panes the plugin opened, and closed, by id and title.
  opened: { id: string; title?: string; focus?: boolean }[]
  closed: string[]
  clock: ReturnType<typeof mock.clock>
  // After Accept: commits the ticket's branch has that the target lacks, the
  // forge's answer for its pull requests (null: the tool failed), origin
  // (null: none), `git config jaira.forge`, and `jaira next --all`.
  ahead: number
  prs: unknown[] | null
  origin: string | null
  forge: string
  // Instead of the answer `jaira roles forge` gives for forge and origin.
  forgeSays?: { value: { exitCode: number; stdout: string; stderr: string; isStdoutTruncated: boolean; isStderrTruncated: boolean } }
  next: (string | object)[]
  // `git branch --list '*/<slug>'`, read where the ticket has no worktree.
  branches: string[]
  // `git log --format=%s master..<branch>`; the commits on branches the
  // base lacks, which `git log -E --grep` searches with the pattern it is
  // given, and the branches `git branch --contains` gives the one it finds.
  subjects: string[]
  branchCommits: { sha: string; subject: string; body?: string }[]
  holders: string[]
  toasts: string[]
  // `git remote -v`.
  remotes: string
  // .jaira/pr as the base holds it (`git show <base>:.jaira/pr`); undefined:
  // no such file there.
  basePr?: string
  // origin's default branch where no forge names it (`git rev-parse
  // --abbrev-ref origin/HEAD`); undefined: origin/HEAD not set here.
  originHead?: string
  // The forge answers `repo view` but refuses `pr list`.
  prListFails: boolean
  nextFails: boolean
  // The latest release `jaira self upgrade --check` finds; the check writes
  // it into the release cache, as jaira does. `jaira self upgrade` installs
  // it, unless upgradeFails.
  latest: string
  upgradeFails: boolean
  // How `jaira update --roles --lanes --dry-run` exits: 0, 3 (an edited
  // file it would leave alone) or 2 (a jaira without --roles).
  dryRunExit: number
  // The terminal has no room for a pane: $.ui.open places nothing.
  noRoom?: boolean
  // Handles jaira knows no ticket of.
  showNone?: string[]
  // When set, every git fetch waits here until the test lets it go.
  heldFetches?: (() => void)[]
  // When set, every `jaira pr` waits here until the test lets it go.
  heldPrs?: (() => void)[]
  // When set, every `herdr tab list` waits here until the test lets it go.
  heldTabs?: (() => void)[]
  // Every `herdr tab list` fails with this on stderr (W80HNH).
  tabsFail?: string
  // Every `herdr tab list` prints the tabs but exits 3 with this on stderr,
  // as herdr-hc.sh does when a terminal gave no answer (8NWE4P).
  tabsIncomplete?: string
  // spawn.sh calls wait here until released, as one waiting for claude does.
  heldSpawn?: (() => void)[]
  // `git worktree list --porcelain`, WORKTREES unless set.
  worktrees?: string
  // `jaira create` of a follow-up fails.
  createFails?: boolean
  // Another session's move came first: jaira answers this one 'already in'.
  movedFirst?: boolean
  // .jaira/pr-when as `jaira roles list --json` reports it; done unless set.
  prWhen?: string
  // What each `jaira pr <branch> --json` answers, in turn, the last one
  // repeating; '!' + text fails with exit 3, '?' + text with exit 1.
  // { prs: [] } when empty.
  prReads: string[]
  // `jaira roles list --json` fails.
  rolesFails?: boolean
  // Where MG677R's file is not as its ref has it, by directory ('@/...'):
  // none there ('ref-only') or an older one ('behind'), until `jaira pull`
  // there brings it. Every write there is refused, as jaira refuses it.
  disk: Record<string, 'ref-only' | 'behind'>
  // The ticket `disk` speaks of; MG677R where unset.
  diskId?: string
  // What spawn.sh fails with; undefined: it opens its tab.
  spawnFails?: string
  // The tab a failing spawn.sh leaves open.
  tabAfterSpawn?: World['tabs'][number]
  // What `jaira pull` refuses with; undefined: it pulls.
  pullFails?: string
  // What `git clean` refuses with; undefined: it removes the file.
  cleanFails?: string
  // A move without an answer in time (J5PZMF): it went through all the same,
  // it did not, or the ticket cannot be read afterwards either.
  moveHangs?: 'went' | 'not' | 'unread'
  // What jaira worker continue --elsewhere, and --here, answers: exit code,
  // stdout, stderr. noFlag: a jaira older than --no-continue.
  elsewhere?: [number, string, string?]
  goesOnHere?: [number, string, string?]
  noFlag?: boolean
  // The store fails this many more reads, then works.
  storeFailsGets?: number
  // What went to another session, and why it is refused there.
  sent: { to: unknown; text: string }[]
  sendFails?: string
  // What server.sh answers to its arguments; '!' + text fails.
  // '!3 ' + text exits 3: no worker runs there.
  server?: (args: string[]) => string
  // Parents spawn.sh refuses as no session listening there (exit 2).
  deadParents?: string[]
}

const LANES = {
  lanes: [
    { id: 'in-progress', agentic: true, context: '' },
    { id: 'critique', agentic: true, context: '' },
    { id: 'review', agentic: true, context: 'fresh' },
    { id: 'signoff', agentic: false, context: '', human_exit: true },
    { id: 'human', agentic: false, context: '', human_exit: false, requires_question: true },
    { id: 'done', agentic: false, context: '', terminal: true },
  ],
}

const SIGNOFF = { handle: 'MG677R', title: 'cache key', status: 'signoff', next_lane: 'done', question: '', review: { verdict: 'approve mit Vorbehalt: der Schluessel ignoriert den Branch' } }
const HUMAN = { handle: 'K7P2QX', title: 'tags popup', status: 'human', next_lane: 'review', question: 'Popup oder eigene Seite?', review: { verdict: '' } }
const WORKING = { handle: 'T8QS1Y', title: 'filter', status: 'in-progress', question: '', review: {} }

const OLDER = "jaira: this board was set up by an older version of jaira — run 'jaira update' to bring it up to date"
// What it says under --json in a clone that never reached the remote.
const NOT_FETCHED = '{"remote":"origin","run":"jaira fetch","warning":"not_fetched"}'
// What a jaira without a command answers it, `jaira boards --json` before 0.5.3.
const NO_COMMAND = `${OLDER}\n${JSON.stringify({ error: { code: 2, message: 'jaira takes no arguments, received 1\n\nUsage: jaira [flags]', reason: 'usage' } })}`
const EXPLANATION = (title: string) =>
  ({ plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-explanation', props: { title, isFocused: true, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 20 }, view: {} } }) as never
const ANSWER = (title: string) =>
  ({ plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-answer', props: { title, isFocused: true, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 20 }, view: {} } }) as never
const MESSAGE = (title: string) =>
  ({ plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-message', props: { title, isFocused: true, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 20 }, view: {} } }) as never

// Herdr's review worktree of feat/mg677r is listed first and ends in the id
// as well, without the ticket on its disk: every press must pass it by.
const WORKTREES = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n\nworktree /.herdr/worktrees/repo/review-feat-mg677r\nHEAD 2\nbranch refs/heads/review/feat/mg677r\n\nworktree /.worktrees/repo-mg677r\nHEAD 2\nbranch refs/heads/feat/mg677r\n'
// `jaira away` and `jaira back` on a machine that keeps the state in w.where: what
// internal/cli/away_test.go holds them to, as far as the cockpit reads it.
const AWAY_FILE = '/home/a/.jaira/away.json'
type Where = { state: string; mandate?: boolean; by_person?: boolean; all?: boolean; until?: string; kept?: boolean; away_in?: string[]; away_everywhere?: boolean; untold?: { from: string }[] }
function setWhere(w: World, to: Where) {
  w.where = to
  w.files.set(AWAY_FILE, '{}')
}
function mandated(w: World, args: string[]) {
  setWhere(w, { ...(w.where ?? { state: 'here' }), mandate: args[1] === 'on' })
  return { value: { exitCode: 0, stdout: '', stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
}
function whereabouts(w: World, args: string[]) {
  const ok = (stdout: string) => ({ value: { exitCode: 0, stdout, stderr: '', isStdoutTruncated: false, isStderrTruncated: false } })
  const was = w.where ?? { state: 'here' }
  if (args[0] === 'away') {
    if (args[1] !== '--json') setWhere(w, { mandate: was.mandate, by_person: w.asPerson.at(-1) === args.join(' '), state: args[1] === 'phone' ? 'phone' : 'away', all: args.includes('--all'), ...(args[1] === 'phone' ? {} : { untold: [{ from: '2026-12-28T10:00:00Z' }] }) })
    return ok(JSON.stringify(w.where ?? { state: 'here', all: false }))
  }
  if (args.includes('no')) {
    setWhere(w, was.state === 'away' ? { ...was, kept: true } : was)
    return ok(JSON.stringify({ text: '' }))
  }
  const stays = args.includes('--if-away') && (was.state === 'phone' || was.kept === true)
  if (stays) return ok(JSON.stringify({ text: '' }))
  setWhere(w, { mandate: was.mandate, state: 'here' })
  return ok(JSON.stringify({ text: was.untold === undefined ? '' : 'You were away from 11:00 to 15:00.\nDone:\n  12:00 T8QS1Y The export works\n' }))
}
const SPAWN = '/repo/.claude/skills/jaira-dispatcher/scripts/spawn.sh'
const SERVER = SPAWN.replace('spawn.sh', 'server.sh')
// The release cache jaira writes under ~/.jaira, HOME being /home/a.
const CACHE = '/home/a/.jaira/update-check.json'

// This session's messaging socket, as Herdr tests set it; socket: false in
// world() is a session whose socket file is gone.
const SOCKET = '/tmp/cc-socks-1000/77.sock'

function world(on: On, opts: { board?: boolean; herdr?: boolean; store?: Record<string, unknown>; spawn?: boolean; socket?: boolean; env?: Record<string, string> } = {}): World {
  const w: World = {
    ran: [],
    asPerson: [],
    files: new Map(),
    usage: { tokens: 0, rateLimits: [{ kind: 'five_hour', percentUsed: 34 }] },
      cache: { ttl: '1h' },
    runs: 'claude-opus-5-6',
    used: null,
    tickets: [SIGNOFF, HUMAN, WORKING],
    tabs: [],
    paneGone: false,
    paneStates: [],
    held: undefined,
    haikuAsked: [],
    agents: [],
    oldJaira: false,
    boards: {},
    asked: [],
    answer: '',
    model: '',
    modelCalls: 0,
    prompts: [],
    reasonPrompts: [],
    reasonTimeouts: [],
    shows: {},
    idLog: '',
    filled: [],
    store: new Map(Object.entries(opts.store ?? {})),
    status: [],
    mail: [],
    refusals: [{ code: 'needs_human', message: 'lane "signoff" is a human checkpoint' }],
    warns: false,
    version: '0.8.11',
    noteFails: false,
    toasts: [],
    disk: {},
    bodies: {},
    hunts: {},
    contains: {},
    submitted: [],
    looks: 0,
    sent: [],
    contexts: [],
    drops: false,
    prReads: [],
    opened: [],
    closed: [],
    clock: mock.clock(on, { now: 1_000_000 }),
    ahead: 0,
    prs: [],
    origin: 'git@github.com:acme/repo.git',
    forge: '',
    next: [],
    branches: [],
    subjects: ['feat(MG677R): cache key'],
    branchCommits: [],
    holders: [],
    toasts: [],
    prListFails: false,
    nextFails: false,
    latest: '0.8.11',
    upgradeFails: false,
    dryRunExit: 0,
    remotes: 'origin\tgit@github.com:acme/repo.git (fetch)\norigin\tgit@github.com:acme/repo.git (push)\nupstream\thttps://github.com/upstream/repo.git (fetch)\n',
  }
  const hasBoard = opts.board ?? true
  // The store, readable by the test; insertion order kept as the engine's is.
  // A key's version is the write it last had; w.beforeSet is another session
  // writing between this one's read and its write.
  const versions = new Map<string, number>()
  let writes = 0
  const versionOf = (key: string) => (w.store.has(key) ? versions.get(key) ?? 1 : 0)
  const broken = () => {
    if (w.storeFails) throw new Error('store I/O')
  }
  on('store.get', ($, e) => {
    broken()
    if (w.storeFailsGets !== undefined && w.storeFailsGets > 0 && e.key.startsWith('carrying:')) {
      w.storeFailsGets--
      throw new Error('store I/O')
    }
    const value = w.store.get(e.key)
    return { value, ...((e as { isVersioned?: true }).isVersioned ? { version: versionOf(e.key) } : {}) } as never
  })
  on('store.set', ($, e) => {
    broken()
    if (w.storeRefuses !== undefined && e.key.startsWith(w.storeRefuses)) throw new Error('store full')
    if (w.storeHolds !== undefined && JSON.stringify([...new Map(w.store).set(e.key, e.value)]).length > w.storeHolds) throw new Error('store full')
    const { ifVersion } = e as { ifVersion?: number }
    if (ifVersion !== undefined && w.beforeSet !== undefined) {
      const other = w.beforeSet
      w.beforeSet = undefined
      other(w.store)
      versions.set(e.key, 1_000 + ++writes)
    }
    if (ifVersion !== undefined && ifVersion !== versionOf(e.key)) return { value: { isSet: false, version: versionOf(e.key) } } as never
    w.store.set(e.key, JSON.parse(JSON.stringify(e.value)))
    versions.set(e.key, 1_000 + ++writes)
    return { value: ifVersion === undefined ? undefined : { isSet: true, version: versionOf(e.key) } } as never
  })
  on('store.delete', ($, e) => {
    broken()
    w.store.delete(e.key)
    return { value: undefined } as never
  })
  on('store.keys', () => {
    broken()
    return { value: [...w.store.keys()] }
  })
  mock.env(on, opts.env ?? { HOME: '/home/a', ...(opts.herdr ? { HERDR_ENV: '1', HERDR_BIN_PATH: 'herdr', HERDR_PANE_ID: 'w1:p1', CLAUDE_CODE_MESSAGING_SOCKET: '/tmp/cc-socks-1000/77.sock' } : {}) })
  on('session.start', ($, e) => ({ cwd: e.cwd }))
  on('command.register', () => ({ value: undefined }) as never)
  on('tool.register', () => ({ value: undefined }) as never)
  on('ui.render', () => ({ type: 'Box', props: {}, children: [] }) as never)
  on('ui.open', ($, e) => {
    const { id, title, focus } = e as unknown as { id: string; title?: string; focus?: boolean }
    w.opened.push({ id, ...(title !== undefined ? { title } : {}), ...(focus ? { focus } : {}) })
    return { value: { isPlaced: !w.noRoom } }
  })
  on('ui.close', ($, e) => {
    w.closed.push((e as unknown as { id: string }).id)
    return { value: undefined } as never
  })
  on('ui.status', ($, e) => {
    w.status.push((e as { text?: string }).text)
    return { value: undefined } as never
  })
  on('prompt.fill', ($, e) => {
    w.filled.push(e.text)
    return { isFilled: true } as never
  })
  on('ui.toast', ($, e) => {
    w.toasts.push((e as unknown as { text: string }).text)
    return { value: undefined }
  })
  on('session.end', ($, e) => ({ sessionId: 'abcdef123456' }))
  on('session.receive', ($, e) => ({ text: e.text }))
  on('prompt.submit', ($, e) => {
    if (e.origin.kind === 'plugin') w.submitted.push(e.text)
    w.contexts.push([...(e.context ?? [])])
    if (w.dropsLater) return w.dropsLater.then(() => ({ drop: 'refused beneath' }))
    if (w.drops) return { drop: 'refused beneath' }
    return { text: e.text, origin: e.origin }
  })
  on('turn.complete', ($, e) => {
    if (e.reason === 'answer') w.cache.requestAt = w.clock.now()
    return { text: e.answer, ...(e.usage ? { usage: e.usage } : {}) }
  })
  on('session.cwd', () => ({ value: '/repo' }))
  on('session.repo', () => ({ value: { root: '/repo', remote: null, internal: false, name: null } }))
  on('session.send', ($, e) => {
    w.sent.push({ to: (e as { to: unknown }).to, text: e.text })
    return (w.sendFails === undefined ? { isDelivered: true } : { isDelivered: false, reason: w.sendFails }) as never
  })
  on('turn.step', async function* ($, e) {
    return { turnId: e.turnId, index: e.index, answer: '', toolUses: [], stopReason: 'end_turn', usage: w.used } as never
  })
  on('session.model', () => ({ value: w.runs }))
  on('session.id', () => ({ value: w.session ?? 'abcdef123456' }))
  on('session.info', () => ({ value: w.state === 'unknown' ? {} : { state: { status: w.state ?? 'idle' } } }) as never)
  on('session.usage', () => {
    const { requestAt, ttl, isCold, isUnsaid } = w.cache
    const expiresAt = requestAt === undefined ? undefined : requestAt + (ttl === '1h' ? 60 : 5) * 60_000
    const promptCache = { isWarm: !isCold && expiresAt !== undefined && expiresAt > w.clock.now(), ttl, ...(expiresAt === undefined ? {} : { expiresAt }) }
    return { value: { startedAt: 0, context: { tokens: w.usage.tokens, window: 1_000_000 }, rateLimits: w.usage.rateLimits, ...(isUnsaid ? {} : { promptCache }) } }
  })
  on('fs.exists', ($, e) => (e.path.endsWith('/answers.json') && w.looks++, { value: (hasBoard && e.path === '/repo/.jaira') || (e.path === SPAWN && opts.spawn !== false) || (e.path === SOCKET && opts.socket !== false) || w.files.has(e.path) }))
  on('fs.read', ($, e) => (w.files.has(e.path) ? { value: w.files.get(e.path)! } : { deny: 'no such file' }))
  on('fs.write', ($, e) => {
    w.files.set(e.path, e.text)
    return { value: undefined }
  })
  on('process.run', async ($, e) => {
    w.ran.push([...e.argv.map(x => (x === '--answer=-' ? `--answer=${e.init?.stdin}` : x)), `@${e.init?.cwd ?? ''}`])
    if (e.init?.env?.JAIRA_PRESSED_BY_PERSON === '1' && e.init.env.CLAUDECODE === '') w.asPerson.push(e.argv.slice(1).join(' '))
    if (e.argv[0] === 'jaira' && e.argv[1] === 'show') w.onShow?.()
    if (w.held && e.argv[0] === 'jaira' && e.argv[1] === 'move') await new Promise<void>(go => w.held!.push(go))
    if (w.heldFetches && e.argv[0] === 'git' && e.argv[1] === 'fetch') await new Promise<void>(go => w.heldFetches!.push(go))
    if (w.heldPrs && e.argv[0] === 'jaira' && e.argv[1] === 'pr') await new Promise<void>(go => w.heldPrs!.push(go))
    if (w.heldTabs && e.argv[1] === 'tab' && e.argv[2] === 'list') await new Promise<void>(go => w.heldTabs!.push(go))
    if (w.heldSpawn && e.argv[0] === 'bash' && e.argv[1] === SPAWN) await new Promise<void>(go => w.heldSpawn!.push(go))
    if (w.moveHangs !== undefined && e.argv[0] === 'jaira' && e.argv[1] === 'move' && !e.argv.includes('--dry-run')) {
      const [, , id, , to] = e.argv
      if (w.moveHangs === 'went') w.tickets = w.tickets.map(x => ((x as { handle: string }).handle === id ? { ...(x as object), status: to } : x))
      if (w.moveHangs === 'unread') w.showExit = { [id!]: 1 }
      throw new Error('still running at its time limit')
    }
    if (w.hangs?.test(e.argv.join(' '))) throw new Error('still running at its time limit')
    if (w.dodHangs !== undefined && e.argv[1] === 'dod' && e.argv[3] === w.dodHangs) throw new Error('still running at its time limit')
    const ok = (stdout = '') => ({ value: { exitCode: 0, stdout, stderr: '', isStdoutTruncated: false, isStderrTruncated: false } })
    const [cmd, ...args] = e.argv
    const here = `@${e.init?.cwd ?? ''}`
    const refuse = (stderr: string) => ({ value: { exitCode: 1, stdout: '', stderr, isStdoutTruncated: false, isStderrTruncated: false } })
    if (cmd === 'bash' && args[0] === SPAWN && w.spawnFails !== undefined) {
      if (w.tabAfterSpawn !== undefined) w.tabs = [w.tabAfterSpawn]
      return refuse(w.spawnFails)
    }
    if (cmd === 'jaira' && args[0] === 'answering') {
      const mail = w.mail.shift() ?? JSON.stringify({ on: true, keys: [] })
      return typeof mail === 'string' ? ok(mail) : mail.then(ok)
    }
    if (cmd === 'jaira' && args[0] === 'pull') {
      if (w.pullFails !== undefined) return refuse(w.pullFails)
      delete w.disk[here]
      return ok()
    }
    if (cmd === 'git' && args[0] === 'clean' && w.cleanFails !== undefined) return refuse(w.cleanFails)
    if (args[0] === SPAWN && args.includes('--parent') && w.deadParents?.includes(args[args.indexOf('--parent') + 1]!)) {
      const p = args[args.indexOf('--parent') + 1]
      return { value: { exitCode: 2, stdout: '', stderr: `--parent ${p}: no session listens there. Leave --parent out`, isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (args[0] === SPAWN) return ok('w1:p42\n')
    if (args[0] === SERVER) {
      const a = w.server?.(args.slice(1)) ?? ''
      if (a.startsWith('!3 ')) return { value: { ...refuse(a.slice(3)).value, exitCode: 3 } }
      return a.startsWith('!') ? refuse(a.slice(1)) : ok(a)
    }
    const diskId = w.diskId ?? 'MG677R'
    if (cmd === 'jaira' && ['move', 'note', 'set', 'dod'].includes(args[0]!) && args[1] === diskId && w.disk[here] === 'ref-only') return refuse(`jaira: ${diskId}: ticket: on its ref and not on your disk; pull it first`)
    if (cmd === 'jaira' && ['move', 'note', 'set', 'dod'].includes(args[0]!) && args[1] === diskId && w.disk[here] === 'behind') return refuse(`jaira: ${diskId}: the file here is older than its ref (stale_file); jaira pull ${diskId}`)
    const on = args.includes('--board') ? w.boards[args[args.indexOf('--board') + 1] ?? ''] : undefined
    if (cmd === 'jaira' && args[0] === 'roles' && args[1] === 'list') {
      return w.rolesFails ? { value: { exitCode: 1, stdout: '', stderr: 'jaira: base unreadable', isStdoutTruncated: false, isStderrTruncated: false } } : ok(JSON.stringify({ pr_when: w.prWhen ?? 'done' }))
    }
    if (cmd === 'jaira' && args[0] === 'pr') {
      const a = (w.prReads.length > 1 ? w.prReads.shift() : w.prReads[0]) ?? JSON.stringify({ prs: [] })
      const code = a.startsWith('!') ? 3 : a.startsWith('?') ? 1 : 0
      return code ? { value: { exitCode: code, stdout: '', stderr: a.slice(1), isStdoutTruncated: false, isStderrTruncated: false } } : ok(a)
    }
    if (cmd === 'jaira' && args[0] === 'boards' && w.boardsFail !== undefined) return { value: { ...refuse(w.boardsFail).value, exitCode: w.boardsFail === NO_COMMAND ? 2 : 1 } }
    if (cmd === 'jaira' && args[0] === 'boards') return ok(JSON.stringify({ boards: ['default', ...Object.keys(w.boards)].map(name => ({ name })) }))
    if (cmd === 'jaira' && args.includes('--board') && (on === undefined || (args[0] === 'lanes' && on.lanes === undefined))) return refuse('jaira: unknown flag: --board')
    if (cmd === 'jaira' && args[0] === 'lanes' && on !== undefined) return ok(JSON.stringify({ lanes: on.lanes }))
    if (cmd === 'jaira' && args[0] === 'list' && on !== undefined) return ok(JSON.stringify({ count: on.tickets.length, tickets: on.tickets }))
    if (cmd === 'jaira' && args[0] === 'lanes') return ok(JSON.stringify(w.oldJaira ? { lanes: LANES.lanes.map(({ human_exit, requires_question, ...l }) => l) } : LANES))
    if (cmd === 'jaira' && args[0] === 'list' && w.listFails) return refuse('jaira: timed out')
    if (cmd === 'jaira' && args[0] === 'list') return ok(JSON.stringify({ count: w.tickets.length, tickets: w.tickets }))
    if (cmd === 'jaira' && w.noFlag && args.includes('--no-continue')) return refuse('jaira: unknown flag: --no-continue')
    if (cmd === 'jaira' && args[0] === 'move' && w.movedFirst && !args.includes('--dry-run')) return ok(`${args[1]} is already in ${args[3]}\n`)
    if (cmd === 'jaira' && args[0] === 'move' && args[3] === 'in-progress' && w.moveFails !== undefined) return { value: { exitCode: 3, stdout: '', stderr: w.moveFails, isStdoutTruncated: false, isStderrTruncated: false } }
    if (cmd === 'jaira' && args[0] === 'move' && !args.includes('--dry-run') && w.failMoveTo === args[3]) {
      return { value: { exitCode: 1, stdout: '', stderr: 'jaira: ticket file is locked', isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'move' && args.includes('--dry-run') && w.isTeamleadJudged === true && e.init?.env?.JAIRA_PRESSED_BY_PERSON !== '1') {
      const stderr = JSON.stringify({ error: { message: 'refused', violations: [{ code: 'not_owner', message: 'the mandate covers only the tickets of the person who gave it' }] } })
      return { value: { exitCode: 3, stdout: '', stderr, isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'move' && args.includes('--dry-run') && w.refuseDry?.[args[3]!] !== undefined) {
      return { value: { exitCode: 3, stdout: '', stderr: w.refuseDry[args[3]!]!, isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'move' && args.includes('--dry-run')) {
      const error = (w.warns ? `${OLDER}\n${NOT_FETCHED}\n` : '') + JSON.stringify({ error: { code: 3, reason: 'gate_refused', violations: w.refusals } })
      return { value: { exitCode: 3, stdout: '', stderr: error, isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'worker' && args[1] === 'continue') {
      const [code, stdout, stderr = ''] = (args.includes('--here') ? w.goesOnHere : w.elsewhere) ?? [0, '{"went":"here","on":""}']
      return { value: { exitCode: code, stdout, stderr, isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === '--version') return ok(`jaira version ${w.version}\n`)
    if (cmd === 'jaira' && args[0] === 'self' && args.includes('--check')) {
      w.files.set(CACHE, JSON.stringify({ checked_at: '2026-10-16T10:00:00Z', latest: w.latest }))
      return ok(JSON.stringify({ current: w.version, latest: w.latest, up_to_date: w.latest === w.version, upgraded: false, target: '/home/a/.local/bin/jaira', install_method: 'self-managed', checked_at: '2026-10-16T10:00:00Z' }))
    }
    if (cmd === 'jaira' && args[0] === 'self' && w.upgradeFails) {
      return { value: { exitCode: 3, stdout: '', stderr: 'jaira: this jaira was installed with go install; upgrade it with go install github.com/BeMuCa/jaira/cmd/jaira@latest', isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'self') {
      const from = w.version
      w.version = w.latest
      // jaira names a release host override on stderr, after the upgrade.
      const stdout = `upgraded jaira ${from} -> ${w.latest} (/home/a/.local/bin/jaira)\nbringing your setup in step with ${w.latest}: jaira update --roles\n`
      return { value: { exitCode: 0, stdout, stderr: 'warning: release host overridden by JAIRA_RELEASE_API=http://127.0.0.1:8765/api\n', isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'update' && args.includes('--dry-run') && w.dryRunExit === 2) {
      return { value: { exitCode: 2, stdout: '', stderr: 'jaira: unknown flag: --roles\n', isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'update' && args.includes('--dry-run') && w.dryRunExit === 3) {
      const stdout = 'skipped /repo/.claude/skills/jaira-worker/SKILL.md (edited)\nnothing was written (--dry-run)\n'
      return { value: { exitCode: 3, stdout, stderr: "jaira: some files were edited here and left alone; 'jaira roles install --project --force' (or '--global --force') and 'jaira lanes use <id> --force' replace them\n", isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'update' && args.includes('--dry-run')) return ok(`${OLDER}\nskills in /repo/.claude/skills: 3 would be updated\nlanes: critique would be updated\nnothing was written (--dry-run)\n`)
    if (cmd === 'jaira' && args[0] === 'update') return ok('skills in /repo/.claude/skills: 3 updated\nlanes: critique updated\n')
    if (cmd === 'jaira' && args[0] === 'move' && !args.includes('--force') && /^0\.3\.[0-6]$/.test(w.version)) {
      return { value: { exitCode: 3, stdout: '', stderr: 'jaira: lane "signoff" is a human checkpoint; use --force', isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'note' && w.noteFails && /^(Given back|cockpit: accepted)/.test(args[2] ?? '')) {
      return { value: { exitCode: 1, stdout: '', stderr: 'jaira: ticket file is locked', isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'dod' && args[2] === w.dodFails) return { value: { exitCode: 3, stdout: '', stderr: 'jaira: the board is locked', isStdoutTruncated: false, isStderrTruncated: false } }
    if (cmd === 'jaira' && args[0] === 'web' && args[1] === 'asks' && args[2] === 'take') return ok(JSON.stringify({ ask: w.phoneAsks?.shift() ?? null, decision_waits: (w.decisions?.length ?? 0) > 0 }))
    if (cmd === 'jaira' && args[0] === 'web' && args[1] === 'asks' && (e.init?.stdin ?? '').length > (w.answerFits ?? Infinity)) throw new Error('refused')
    if (cmd === 'jaira' && args[0] === 'web' && args[2] === 'take') return ok(JSON.stringify({ phones: w.phones ?? 0, decision: w.decisions?.shift() ?? null, page_open_file: PAGE_OPEN }))
    if (cmd === 'jaira' && args[0] === 'whoami' && w.whoamiFails) return refuse('jaira: timed out')
    if (cmd === 'jaira' && args[0] === 'whoami') return ok(w.me === undefined ? '' : JSON.stringify(w.me))
    if (cmd === 'jaira' && args[0] === 'show' && args.includes('--brief')) {
      const id = args[1]!
      return ok((w.warns ? `${OLDER}\n` : '') + JSON.stringify({ id, ...(id in w.hunts ? { bughunt: w.hunts[id] } : {}) }))
    }
    // As jaira prints it, its note about an older board first.
    if (cmd === 'jaira' && args[0] === 'show' && w.showNone?.includes(args[1]!)) return { value: { exitCode: 5, stdout: '', stderr: `jaira: this board was set up by an older version of jaira\n${JSON.stringify({ error: { code: 5, message: `ticket: not found: ${args[1]}`, reason: 'not_found' } }, null, 2)}\n`, isStdoutTruncated: false, isStderrTruncated: false } }
    if (cmd === 'jaira' && args[0] === 'show' && w.showFails?.[args[1]!] !== undefined) return { value: { ...refuse(w.showFails[args[1]!]!.stderr).value, exitCode: w.showFails[args[1]!]!.exitCode } }
    if (cmd === 'jaira' && args[0] === 'show' && w.showExit?.[args[1]!] !== undefined) {
      return { value: { exitCode: w.showExit[args[1]!]!, stdout: '', stderr: 'jaira: show failed', isStdoutTruncated: false, isStderrTruncated: false } }
    }
    if (cmd === 'jaira' && args[0] === 'show') {
      const row = w.tickets.find(x => (x as { handle: string }).handle === args[1]) as { status?: string } | undefined
      const status = row?.status
      const isListed = [w, ...Object.values(w.boards)].some(b => b.tickets.some(x => (x as { handle: string }).handle === args[1]))
      const disk = args[1] === (w.diskId ?? 'MG677R') ? w.disk[here] : undefined
      const file = disk === 'ref-only' ? {} : { path: `${e.init?.cwd ?? ''}/.jaira/tickets/01${args[1]}-cache-key.md` }
      return ok((w.warns ? `${OLDER}\n` : '') + JSON.stringify({ ...row, handle: args[1], filed_away: isListed ? '' : `/repo/.jaira/logbook/x/01M21PJ9TQZGG6XTHCPA${args[1]}-x.md`, body: w.bodies[args[1]!] ?? '', ...(status !== undefined ? { status, board: '' } : {}), ...w.shows[args[1]!], 'on-ref-only': disk === 'ref-only', 'behind-ref': disk === 'behind', ...file }))
    }
    if (cmd === 'git' && args[0] === 'rev-parse' && args[1] === '--abbrev-ref') return w.originHead === undefined ? { value: { exitCode: 1, stdout: '', stderr: '', isStdoutTruncated: false, isStderrTruncated: false } } : ok(`${w.originHead}\n`)
    if (cmd === 'git' && args[0] === 'rev-parse') return ok('/repo/.git\n')
    if (cmd === 'git' && args[0] === '--exec-path') return ok('C:\\Program Files\\Git\\mingw64\\libexec\\git-core\n')
    if (cmd === 'git' && args[0] === 'ls-files') return ok((w.branchLogbook ?? '').replaceAll('\n', '\0'))
    if (cmd === 'git' && args[0] === 'ls-tree') return ok(w.branchLogbook ?? '')
    if (cmd === 'git' && args[0] === 'worktree') return ok(w.worktrees ?? WORKTREES)
    if (cmd === 'git' && args[0] === 'merge-base' && args[1] === '--is-ancestor') {
      return (w.contains[`@${e.init?.cwd ?? ''}`] ?? []).includes(args[2]!) ? ok('') : { value: { exitCode: 1, stdout: '', stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
    }
    const failed = (stderr: string) => ({ value: { exitCode: 1, stdout: '', stderr, isStdoutTruncated: false, isStderrTruncated: false } })
    // A follow-up gets the next handle, F00001 and on; createFails refuses it.
    if (cmd === 'jaira' && args[0] === 'create') {
      if (w.createFails) return failed('jaira: the board is locked')
      return ok(JSON.stringify({ handle: `F${String(w.ran.filter(r => r[0] === 'jaira' && r[1] === 'create').length).padStart(5, '0')}` }))
    }
    // What jaira's own tests hold it to (core/pr/forge_test.go), for the origins used here.
    if (cmd === 'jaira' && args[0] === 'roles' && args[1] === 'forge') {
      if (w.forgeSays !== undefined) return w.forgeSays
      const forge = w.forge || (/github\.com/.test(w.origin ?? '') ? 'github' : /gitlab/.test(w.origin ?? '') ? 'gitlab' : '')
      if (w.origin === null || forge === '') return { value: { exitCode: 3, stdout: '', stderr: 'jaira: pr: no forge', isStdoutTruncated: false, isStderrTruncated: false } }
      const ghe = /@(ghe[^:]*):(.*)\.git$/.exec(w.origin)
      return ok(JSON.stringify(ghe ? { forge, repo: `${ghe[1]}/${ghe[2]}`, host: ghe[1] } : { forge, repo: w.origin, host: '' }))
    }
    if (cmd === 'git' && args[0] === 'remote' && args[1] === 'get-url') return w.origin === null ? failed("error: No such remote 'origin'") : ok(`${w.origin}\n`)
    if ((cmd === 'gh' || cmd === 'glab') && w.prs === null) return failed(`${cmd}: command not found`)
    if ((cmd === 'gh' || cmd === 'glab') && args[1] === 'list' && w.prListFails) return failed("HTTP 401: Bad credentials")
    // origin is a fork of upstream/repo: pull requests are asked of the parent.
    // Its default branch is main; the fork's own lags behind as master.
    // On GitHub Enterprise gh is asked host/owner/repo (XSGWPX).
    if (cmd === 'gh' && args[0] === 'repo') {
      return ok(JSON.stringify(args[2]?.replace(/^ghe\.example\.com\//, '') === 'upstream/repo'
        ? { isFork: false, nameWithOwner: 'upstream/repo', parent: null, defaultBranchRef: { name: 'main' } }
        : { isFork: true, nameWithOwner: 'acme/repo', parent: { name: 'repo', owner: { login: 'upstream' } }, defaultBranchRef: { name: 'master' } }))
    }
    if (cmd === 'glab' && args[0] === 'repo') {
      return ok(JSON.stringify(args[2] === 'upstream/repo'
        ? { path_with_namespace: 'upstream/repo', default_branch: 'main' }
        : { path_with_namespace: 'acme/repo', forked_from_project: { path_with_namespace: 'upstream/repo' }, default_branch: 'master' }))
    }
    if (cmd === 'git' && args[0] === 'remote' && args[1] === '-v') return ok(w.remotes)
    if (cmd === 'git' && args[0] === 'show' && args[1]?.endsWith(':.jaira/pr')) return w.basePr === undefined ? failed(`fatal: path '.jaira/pr' does not exist in '${args[1].split(':')[0]}'`) : ok(w.basePr)
    if (cmd === 'git' && args[0] === 'branch' && args[1] === '--contains') return ok(w.holders.join('\n'))
    if (cmd === 'git' && args[0] === 'branch') return ok(w.branches.join('\n'))
    // Newest first, as git prints them. A --grep reads the whole message,
    // body included; --format=%H %s prints the subject alone.
    if (cmd === 'git' && args[0] === 'log' && args[1] === '--format=%h') return ok(w.idLog)
    if (cmd === 'git' && args[0] === 'log' && args[1] === '-p') return ok(w.patches ?? '')
    if (cmd === 'git' && args[0] === 'log' && args.includes('--branches')) {
      const grep = args.find(a => a.startsWith('--grep='))
      if (grep) {
        const pattern = new RegExp(grep.slice('--grep='.length), 'm')
        return ok(w.branchCommits.find(c => pattern.test(`${c.subject}\n\n${c.body ?? ''}`))?.sha ?? '')
      }
      return ok(w.branchCommits.map(c => `${c.sha} ${c.subject}`).join('\n'))
    }
    // As many subjects as commits ahead: the first `ahead` of them.
    if (cmd === 'git' && args[0] === 'log') return ok(w.subjects.concat(Array(Math.max(0, w.ahead - w.subjects.length)).fill('chore: more')).slice(0, w.ahead).join('\n'))
    // The move a press forces lands: jaira list reads the ticket in done after it.
    if (cmd === 'jaira' && args[0] === 'move' && args.includes('--force')) {
      if (w.stay) return ok()
      w.tickets = w.tickets.map(x => ((x as { handle: string }).handle === args[1] ? { ...(x as object), status: args[3] } : x))
      return ok()
    }
    if (cmd === 'gh' || cmd === 'glab') return ok(JSON.stringify(w.prs))
    if (cmd === 'jaira' && (args[0] === 'away' || args[0] === 'back')) return whereabouts(w, args)
    if (cmd === 'jaira' && args[0] === 'mandate') return mandated(w, args)
    if (cmd === 'jaira' && args[0] === 'next' && w.nextFails) return failed('jaira: board unreadable')
    if (cmd === 'jaira' && args[0] === 'next') return ok(JSON.stringify({ count: w.next.length, tickets: (args.includes('--board') ? w.boards[args[args.indexOf('--board') + 1]!]?.next ?? [] : w.next).map(x => (typeof x === 'string' ? { handle: x } : x)) }))
    if (cmd === 'sh' && args[1] === RUNS_SCRIPT) return w.runsLook === undefined ? refuse('sh: Cannot fork') : ok(w.runsLook(args.slice(3)))
    if (cmd === 'sh' && args[1] === KILLS_SCRIPT) return w.killsFail ? refuse('sh: Cannot fork') : ok(w.kills ?? '')
    if (cmd === 'herdr' && args[0] === 'tab' && args[1] === 'list' && w.tabsFail !== undefined) return failed(w.tabsFail)
    if (cmd === 'herdr' && args[0] === 'tab' && args[1] === 'list' && w.tabsIncomplete !== undefined) return { value: { exitCode: 3, stdout: JSON.stringify({ result: { tabs: w.tabs } }), stderr: w.tabsIncomplete, isStdoutTruncated: false, isStderrTruncated: false } }
    if (cmd === 'herdr' && args[0] === 'tab' && args[1] === 'list') return ok(JSON.stringify({ result: { tabs: w.tabs } }))
    if (cmd === 'herdr' && args[0] === 'pane' && args[1] === 'get' && !w.paneGone) {
      const state = w.paneStates.shift() ?? 'idle'
      return ok(JSON.stringify({ result: { pane: { agent: state === '-' ? '-' : 'claude', agent_status: state } } }))
    }
    if (cmd === 'herdr' && args[0] === 'pane' && w.paneGone) return { value: { exitCode: 1, stdout: '', stderr: 'no such pane', isStdoutTruncated: false, isStderrTruncated: false } }
    return ok()
  })
  on('tool.call', { tool: 'AskUserQuestion' }, ($, e) => {
    w.asked.push(JSON.stringify(e))
    const { questions } = e as { questions: { question: string }[] }
    return { result: { questions, answers: { [questions[0]!.question]: w.answer } }, text: w.answer }
  })
  on('agent.list', () => ({ value: w.agents }) as never)
  on('model.complete', async ($, e) => {
    const prompt = (e as { prompt: string }).prompt
    if ((e as { system?: string }).system === HAIKU_RULES) {
      w.haikuAsked.push(e as never)
      return { value: await w.haiku!(prompt) } as never
    }
    // Explain on one note is a call of its own, answered from its own field
    // and never held: the counts and the holds below are Translate's.
    if (prompt.startsWith('A person decides whether to accept')) {
      w.reasonPrompts.push(prompt)
      w.reasonTimeouts.push((e as { timeoutMs?: number }).timeoutMs)
      return (w.reason === undefined ? { value: { isAnswered: false } } : { value: { isAnswered: true, text: w.reason, usage: { input_tokens: 1, output_tokens: 1, cache_creation_input_tokens: 0, cache_read_input_tokens: 0 } } }) as never
    }
    w.modelCalls++
    w.prompts.push(prompt)
    if (w.modelDown) return { value: { isAnswered: false } } as never
    const text = w.translations === undefined || !prompt.startsWith('Translate each text') ? w.model : JSON.stringify((JSON.parse(prompt.slice(prompt.lastIndexOf('\n') + 1)) as string[]).map(x => w.translations![x] ?? x))
    ;(w.timeouts ??= []).push((e as { timeoutMs?: number }).timeoutMs)
    if (w.modelHeld) await new Promise<void>(go => w.modelHeld!.push(go))
    if (w.modelThrows) throw new Error('no answer in time')
    return { value: { isAnswered: true, text, usage: { input_tokens: 1, output_tokens: 1, cache_creation_input_tokens: 0, cache_read_input_tokens: 0 } } }
  })
  return w
}

// A Log line's start: its kind's sign, the clock and two spaces; `$1` keeps the sign.
const PAGE_OPEN = '/state/phone/page.json'
const LOG_LINE = /^(\p{Emoji_Presentation}) \d\d:\d\d {2}/u
const BAND = { plugin: 'jaira-cockpit', surface: 'terminal', component: 'AbovePrompt', props: { hasSurvey: false, isWorking: false, maxRows: 20, bodyColumns: 120, scroll: { offset: 0, bodyRows: 20 }, view: {} } } as const

// The engine's `$` a test body is handed.
type Test$ = Parameters<Extract<Parameters<typeof test>[1], (...args: never[]) => unknown>>[0]

const typed = (args = '') =>
  ({ command: 'cockpit', args, origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 120 } }) as const

// What the Acceptance pane says of a ticket, opened from the band: what the row leaves out.
async function verdictOf($: Test$, band: Pressable, id: string) {
  const pane = await acceptancePane($, band, id)
  const texts = (await pane.findAll({ type: 'Text' })).map(x => x.text)
  await pane.unmount()
  return { texts, find: async (q: { type: 'Text'; text: string | RegExp }) => texts.find(x => (typeof q.text === 'string' ? x === q.text : q.text.test(x))) }
}

// 2V50Y5: the Acceptance pane replaced Accept, Give back, Explain and Verdict
// in the row: its button opens the pane, whose Execute and Explain all do
// what the row's buttons did.
const ACCEPT = (title: string) =>
  ({ plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-acceptance', props: { title, isFocused: true, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 40 }, view: {} } }) as const
type Pressable = { press: (q: { key: string }) => Promise<unknown> }
// One pane mounted at a time, as the engine allows: a second press remounts it.
let mountedPane: { unmount: () => Promise<unknown> } | undefined
async function acceptancePane($: Test$, band: Pressable, id: string) {
  await band.press({ key: `acceptance-${id}` })
  await mountedPane?.unmount().catch(() => undefined)
  const pane = await $.ui.mount(ACCEPT(`Acceptance of ${id}`))
  mountedPane = pane
  return pane
}
// Explain sits in the Acceptance pane now; Discuss stays in the row.
async function pressChat($: Test$, band: Pressable, kind: string, id: string, w?: World) {
  if (kind === 'explain') return pressExplain($, band, id, w)
  return band.press({ key: `${kind}-${id}` })
}
// What opening the pane ran and opened - the history's git log, the pull
// request look - is no part of the press: dropped, so a test reads what the
// press itself did.
const opening = (r: string[]) =>
  r[0] === 'gh' || r[0] === 'glab' || (r[0] === 'jaira' && r[2] === 'forge') || (r[0] === 'jaira' && r[1] === 'show' && r[3] === '--json') ||
  (r[0] === 'git' && (['worktree', 'remote', 'fetch', 'rev-parse'].includes(r[1]!) || (r[1] === 'log' && r[2] === '--format=%h')))
// N5ZZP6: what Execute reads, and whether it is drawn dim.
const executeLabel = async (pane: { find: (q: { key: string }) => Promise<{ props: { label?: string }; children: unknown[] } | undefined> }) => {
  const button = await pane.find({ key: 'execute-MG677R' })
  const text = button?.children[0] as { props: { dimColor?: boolean }; children: string[] }
  return { label: button?.props.label, text: text.children[0], dim: text.props.dimColor }
}
async function quietly($: Test$, band: Pressable, id: string, w?: World) {
  const ran = w?.ran.length ?? 0
  const opened = w?.opened.length ?? 0
  const pane = await acceptancePane($, band, id)
  // The pane is up once its opening read the ticket: a person sees it, and
  // presses in it, only then.
  await w?.clock.settle()
  if (w !== undefined) {
    const added = w.ran.slice(ran)
    w.ran.splice(ran, added.length, ...added.filter(r => !opening(r)))
    const shown = w.opened.slice(opened)
    w.opened.splice(opened, shown.length, ...shown.filter(o => o.id !== 'cockpit-acceptance'))
  }
  return pane
}
// What a press left for later instead of waking the session: the lines kept
// on the tickets, oldest first.
const inPassing = (w: World) => [...w.store.values()].flat()
  .filter((x): x is { at: string; brief: string; text: string } => (x as { brief?: string } | null)?.brief !== undefined)
  .sort((a, b) => a.at.localeCompare(b.at)).map(x => x.text)
async function pressAccept($: Test$, band: Pressable, id: string, w?: World) {
  const pane = await quietly($, band, id, w)
  await pane.press({ key: `execute-${id}` })
  return pane
}
async function pressExplain($: Test$, band: Pressable, id: string, w?: World) {
  const pane = await quietly($, band, id, w)
  await pane.press({ key: `explain-all-${id}` })
  return pane
}
// One step through a note's choices, as the old row's press was: fix now,
// follow-up, accept, fix now again.
async function cycle(pane: Pressable & { find: (q: { key: string }) => Promise<{ text: string } | undefined> }, id: string, i: number) {
  const order = ['now', 'later', 'accept']
  for (const c of order) {
    if ((await pane.find({ key: `${c}-${id}-${i}` }))?.text.startsWith('[•')) return pane.press({ key: `${order[(order.indexOf(c) + 1) % 3]}-${id}-${i}` })
  }
  throw new Error(`no choice drawn for note ${i} of ${id}`)
}

async function startSession($: Test$) {
  await $.session.start({ source: 'startup', cwd: '/repo', surface: null, isInteractive: true } as never)
}

async function answer($: Test$, text = 'ok', tokens = 0) {
  await $.turn.complete({
    answer: text, durationMs: 10, isAborted: false, turnId: `t${Math.random()}`, reason: 'answer',
    usage: { input_tokens: 100, output_tokens: 20, cache_creation_input_tokens: tokens, cache_read_input_tokens: 500, model: 'claude-opus-5-5' },
  } as never)
}

// One request to the model inside a turn, and what its answer used.
async function step($: Test$, w: World, model: string, cacheWrite: number, more: object = {}) {
  w.used = { input_tokens: 100, output_tokens: 20, cache_creation_input_tokens: cacheWrite, cache_read_input_tokens: 500, model }
  for await (const _ of $.turn.step({ turnId: 't', index: 0, model, messageCount: 1, ...more } as never));
}

// The band's head line beside its title: the board's counts and what was used.
async function headLine($: Test$) {
  const ui = await $.ui.mount(BAND)
  return (await ui.find({ type: 'Text', text: /^ {3}\S/ }))?.text.trim()
}

// The band as one string, in the order it is drawn: its frame's text.
async function drawn($: Test$) {
  return (await (await $.ui.mount(BAND)).find({ type: 'Box' }))!.text
}

// The band's session line, its parts as drawn with the colour of each: the
// band's last row, from the context on.
async function sessionLine(ui: { findAll: (q: { type: string }) => Promise<{ text: string; props: Record<string, unknown> }[]> }) {
  const texts = await ui.findAll({ type: 'Text' })
  const parts = texts.slice(texts.findLastIndex(x => x.text.startsWith('context ')))
  return { text: parts.map(x => x.text).join(''), colors: parts.filter(x => x.text !== ' | ').map(x => (x.props.color as string | undefined) ?? '') }
}

const ran = (w: World, ...prefix: string[]) => w.ran.filter(r => prefix.every((p, i) => r[i] === p))

// The --outcome a phone gets beside the text, as kind and notes: 'givenBack
// noWorker'. A refusal without one reads as unclear on the page.
const outcomeOf = (r: readonly string[]): { came?: string } => {
  const flag = r.find(x => x.startsWith('--outcome='))
  if (flag === undefined) return r.includes('--ok') ? {} : { came: 'MISSING' }
  const o = JSON.parse(flag.slice(10)) as { kind: string; notes?: { kind: string }[] }
  return { came: [o.kind, ...(o.notes ?? []).map(n => n.kind)].join(' ') }
}

describe('waiting for you', () => {
  test('the band lists the tickets in a person\'s lanes, with their verdict', async ($, on) => {
    world(on)
    await startSession($)
    const ui = await $.ui.mount(BAND)
    // A frame of its own, titled, so it reads as the cockpit and not as chat.
    // Not the first Box: Claude Code 2.1.329 mounts the band inside one of its own.
    expect((await ui.findAll({ type: 'Box' })).some(x => x.props.borderStyle === 'round')).toBe(true)
    expect(await ui.find({ type: 'Text', text: 'jaira-cockpit' })).toBeDefined()
    expect((await ui.find({ type: 'Text', text: /MG677R \| signoff \| DoD/ }))).toBeDefined()
    expect((await ui.find({ type: 'Text', text: /K7P2QX \| human/ }))).toBeDefined()
    // The verdict is a press on Verdict away, not in the row.
    expect(await ui.find({ text: /approve mit Vorbehalt/ })).toBeUndefined()
    expect(await ui.find({ text: /T8QS1Y/ })).toBeUndefined()
  })

  test('a ticket in the band is one row: its marks, no verdict, no notes, no question under it', async ($, on) => {
    const w = world(on)
    const verdict = 'approve, but the cache key ignores the branch'
    w.tickets = [
      { ...SIGNOFF, goal: 'Two branches never share a cache entry.', dod_complete: true, round: 3, review_round: 2, question: 'keep the old key?', review: { verdict, gaps: 'removed a helper', verdict_gaps: 'blocker: the key ignores the branch\nnote: a test is missing\nnote: a comment is stale' } },
      { ...SIGNOFF, handle: 'AB12CD', dod_complete: false, review: { verdict: 'approve', gaps: 'none' } },
      { ...SIGNOFF, handle: 'EF34GH', review: { verdict: 'approve' } },
    ]
    w.hunts = { MG677R: { at: 'abc1234', state: 'ok' }, AB12CD: null }
    await startSession($)
    // Read once the band is up: the hunts are read for the tickets it shows.
    await w.clock.advance(60_000)
    const band = await $.ui.mount(BAND)
    for (const id of ['MG677R', 'AB12CD', 'EF34GH']) {
      const row = await band.find({ key: `row-${id}` })
      expect(row?.children.length).toBe(1)
    }
    expect(await band.find({ text: /ignores the branch|a test is missing|keep the old key/ })).toBeUndefined()
    expect(await band.find({ type: 'Text', text: 'MG677R | signoff | DoD ✓ | bughunt ✓ | 1 blocker | 2 notes | review of pass 2 | ? ' })).toBeDefined()
    // No hunt finished is a cross; a jaira that does not say, or a ticket
    // with no dod_complete, a '?'.
    expect(await band.find({ type: 'Text', text: 'AB12CD | signoff | DoD ✗ | bughunt ✗ | 0 blockers | 0 notes ' })).toBeDefined()
    expect(await band.find({ type: 'Text', text: 'EF34GH | signoff | DoD ? | bughunt ? | 0 blockers | 0 notes ' })).toBeDefined()
    // The hunt is read where the ticket's code is: its own worktree.
    expect(ran(w, 'jaira', 'show', 'MG677R', '--brief', '--json')[0]?.at(-1)).toBe('@/.worktrees/repo-mg677r')
    // The marks in the theme's colours.
    const row = await band.find({ key: 'row-MG677R' })
    const colours = JSON.stringify(row)
    expect(colours).toContain('"color":"success"')
    expect(colours).toContain('"color":"error"')
    // Everything left out of the row is in the Verdict pane, the goal on top.
    const { texts } = await verdictOf($, band, 'MG677R')
    // The ticket and its round come first, then the light: red for the
    // blocker, the other reasons counted.
    expect(texts[0]).toBe('MG677R · round 1')
    expect(texts.find(x => x.startsWith('●'))).toBe('● red: 1 blocker in the review (+4 more)')
    const title = texts.indexOf('cache key')
    expect(title).toBeGreaterThan(0)
    expect(texts.slice(title, title + 2)).toEqual(['cache key', '┃ Goal: Two branches never share a cache entry.'])
    for (const text of ['? keep the old key?', '🔴 blocker: the key ignores the branch', '🟡 note: a test is missing', '🟡 note: a comment is stale']) {
      expect(texts).toContain(text)
    }
    expect(texts.some(x => x.endsWith(`review: ${verdict}`))).toBe(true)
    expect(texts.some(x => /review of pass 2, changed since/.test(x))).toBe(true)
  })

  test('a hunt\'s fail is a red cross only in a checkout that holds the hunt\'s commit', async ($, on) => {
    const w = world(on)
    w.tickets = [
      // In its own worktree, which holds the hunt: the fail stands.
      { ...SIGNOFF, review: { verdict: 'approve' } },
      // No worktree of its own: read in the main checkout, which does not.
      { ...SIGNOFF, handle: 'AB12CD', review: { verdict: 'approve' } },
    ]
    w.hunts = { MG677R: { at: 'abc1234', state: 'fail' }, AB12CD: { at: 'def5678', state: 'fail' } }
    w.contains = { '@/.worktrees/repo-mg677r': ['abc1234'] }
    await startSession($)
    await w.clock.advance(60_000)
    const band = await $.ui.mount(BAND)
    expect(await band.find({ type: 'Text', text: /^MG677R \| signoff \| DoD \? \| bughunt ✗/ })).toBeDefined()
    expect(await band.find({ type: 'Text', text: /^AB12CD \| signoff \| DoD \? \| bughunt \?/ })).toBeDefined()
    expect(ran(w, 'git', 'merge-base', '--is-ancestor', 'def5678', 'HEAD')[0]?.at(-1)).toBe('@/repo')
  })

  test('an earlier review whose notes were not kept counts nothing: unknown, not zero', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, round: 3, review_round: 2, review: { verdict: 'back to in-progress: gap 1', gaps: 'removed a helper' } }]
    await startSession($)
    const band = await $.ui.mount(BAND)
    expect(await band.find({ type: 'Text', text: /MG677R \| signoff \| .*\? blockers \| \? notes \| review of pass 2/ })).toBeDefined()
    const { texts } = await verdictOf($, band, 'MG677R')
    expect(texts).toContain('The notes of that review were not kept: a later lane rewrote them.')
    expect(texts.some(x => /removed a helper/.test(x))).toBe(false)
  })

  test('the Explain pane starts with the ticket\'s title and goal', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, goal: 'Two branches never share a cache entry.' }]
    w.bodies.MG677R = '## Progress\n\n- **2026-10-12 15:00 · Alex** — explain: The key leaves out the branch.'
    await startSession($)
    const band = await $.ui.mount(BAND)
    await band.press({ key: 'read-MG677R' })
    const texts = (await (await $.ui.mount(EXPLANATION('Explanation of MG677R'))).findAll({ type: 'Text' })).map(x => x.text)
    expect(texts.slice(0, 2)).toEqual(['cache key', 'Goal: Two branches never share a cache entry.'])
    expect(texts.indexOf('Explanation of MG677R')).toBeGreaterThan(1)
  })

  test('tickets waiting on another board are listed too, each by its own board\'s lanes', async ($, on) => {
    const w = world(on)
    w.boards.video = {
      lanes: [
        { id: 'script', agentic: true, context: '' },
        { id: 'approve', agentic: false, context: '', human_exit: true },
        { id: 'ask', agentic: false, context: '', requires_question: true },
        { id: 'done', agentic: false, context: '', terminal: true },
      ],
      tickets: [
        { handle: 'S0EG0M', title: 'intro', status: 'approve', next_lane: 'done', question: '', review: {} },
        { handle: 'V1D3OQ', title: 'outro', status: 'ask', next_lane: 'script', question: 'Musik oder Stille?', review: {} },
        { handle: 'V2R3ND', title: 'credits', status: 'script', question: '', review: {} },
      ],
    }
    await startSession($)
    expect(await headLine($)).toBe('0 worker | 0 review | 4 waiting for you | 5h 34%')
    await (await $.ui.mount(BAND)).press({ key: 'more' })
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ type: 'Text', text: /S0EG0M \| approve/ })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /V1D3OQ \| ask/ })).toBeDefined()
    expect(await ui.find({ key: 'acceptance-S0EG0M' })).toBeDefined()
    expect(await ui.find({ key: 'acceptance-V1D3OQ' })).toBeDefined()
    expect(await ui.find({ text: /V2R3ND/ })).toBeUndefined()
    expect(ran(w, 'jaira', 'list', '--board', 'video').length).toBeGreaterThan(0)
  })

  test('a board whose lanes cannot be read is left out, not the band', async ($, on) => {
    const w = world(on)
    w.boards.video = { tickets: [{ handle: 'S0EG0M', title: 'intro', status: 'approve', next_lane: 'done', question: '', review: {} }] }
    await startSession($)
    expect(await headLine($)).toBe('0 worker | 0 review | 2 waiting for you | 5h 34%')
  })

  test('Accept moves the ticket to done in its own worktree', async ($, on) => {
    const w = world(on)
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'MG677R', w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toEqual([
      ['jaira', 'move', 'MG677R', '--to', 'done', '--dry-run', '--json', '@/.worktrees/repo-mg677r'],
      ['jaira', 'move', 'MG677R', '--to', 'done', '--force', '@/.worktrees/repo-mg677r'],
    ])
  })

  test('Accept finds the ticket\'s own worktree mid-rebase, detached, past the Herdr review worktree on a branch', async ($, on) => {
    const w = world(on)
    w.worktrees = WORKTREES.replace('branch refs/heads/feat/mg677r', 'detached')
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'MG677R', w)
    expect(ran(w, 'jaira', 'move', 'MG677R')[0]?.at(-1)).toBe('@/.worktrees/repo-mg677r')
  })

  test('Acceptance is the one coloured button of the row; Read explanation stays plain, and Accept, Give back, Explain and Verdict are gone', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = '## Progress\n\n- **2026-10-12 15:00 · Alex** — explain: The key leaves out the branch.'
    await startSession($)
    const ui = await $.ui.mount(BAND)
    // The colour a Button's label is drawn in: that of the Text it holds.
    const colour = async (key: string) => {
      const button = await ui.find({ key })
      expect(button).toBeDefined()
      return button!.children.map(c => (c as { props?: { color?: string } }).props?.color).find(Boolean)
    }
    expect(await colour('acceptance-MG677R')).toBe('claude')
    expect(await colour('read-MG677R')).toBeUndefined()
    for (const gone of ['accept', 'back', 'explain', 'verdict']) expect(await ui.find({ key: `${gone}-MG677R` })).toBeUndefined()
  })

  test('on the terminal Acceptance draws its brackets in the label\'s colour; elsewhere the native button stays', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = '## Progress\n\n- **2026-10-12 15:00 · Alex** — explain: The key leaves out the branch.'
    await startSession($)
    for (const [surface, plain, text] of [['terminal', true, '[ Acceptance ]'], ['desktop', undefined, 'Acceptance']] as const) {
      const ui = await $.ui.mount({ ...BAND, surface })
      const button = await ui.find({ key: 'acceptance-MG677R' })
      expect(button?.props.plain).toBe(plain)
      expect(button?.props.label).toBe('Acceptance')
      expect(button?.children).toEqual([{ type: 'Text', props: { color: 'claude', dimColor: false }, children: [text] }])
      await ui.unmount()
    }
    const ui = await $.ui.mount(BAND)
    // Read explanation keeps the engine's own brackets.
    expect((await ui.find({ key: 'read-MG677R' }))?.props.plain).toBeUndefined()
  })

  // Lets the oldest `jaira move` still waiting answer, and what it set off run.
  const release = async (w: World) => {
    w.held!.shift()!()
    await w.clock.settle()
  }
  const dimmed = async (ui: { find: (q: { key: string }) => Promise<{ children: unknown[] } | undefined> }, key: string) =>
    ((await ui.find({ key }))?.children[0] as { props: { dimColor?: boolean } }).props.dimColor

  test('a pressed row locks, drawn dim, until its action is done; a second press does nothing', async ($, on) => {
    const w = world(on)
    w.held = []
    w.stay = true
    await startSession($)
    const ui = await $.ui.mount(BAND)
    const pane = await quietly($, ui, 'MG677R', w)
    void pane.press({ key: 'execute-MG677R' })
    await w.clock.settle()
    expect(await dimmed(ui, 'acceptance-MG677R')).toBe(true)
    // Another ticket's row is not this press's.
    expect(await dimmed(ui, 'acceptance-K7P2QX')).toBe(false)
    await ui.press({ key: 'acceptance-MG677R' })
    void pane.press({ key: 'execute-MG677R' })
    await w.clock.settle()
    expect(w.opened).toEqual([])
    await release(w)
    await release(w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toHaveLength(2)
    expect(await dimmed(ui, 'acceptance-MG677R')).toBe(false)
  })

  test('a row whose action has not ended is free again after 20 seconds, and the late end frees only its own lock', async ($, on) => {
    const w = world(on)
    w.held = []
    w.stay = true
    await startSession($)
    const ui = await $.ui.mount(BAND)
    const pane = await quietly($, ui, 'MG677R', w)
    void pane.press({ key: 'execute-MG677R' })
    await w.clock.advance(19_999)
    expect(await dimmed(ui, 'acceptance-MG677R')).toBe(true)
    await w.clock.advance(1)
    expect(await dimmed(ui, 'acceptance-MG677R')).toBe(false)
    void pane.press({ key: 'execute-MG677R' })
    await w.clock.settle()
    // The first press's dry run and move answer: it ends, the second waits on.
    await release(w)
    await release(w)
    expect(await dimmed(ui, 'acceptance-MG677R')).toBe(true)
    await release(w)
    await release(w)
    expect(await dimmed(ui, 'acceptance-MG677R')).toBe(false)
  })

  test('a reload frees a row whose press it cut off', async ($, on) => {
    const w = world(on)
    w.held = []
    await startSession($)
    const ui = await $.ui.mount(BAND)
    const pane = await quietly($, ui, 'MG677R', w)
    void pane.press({ key: 'execute-MG677R' })
    await w.clock.settle()
    expect(await dimmed(ui, 'acceptance-MG677R')).toBe(true)
    await startSession($)
    expect(await dimmed(ui, 'acceptance-MG677R')).toBe(false)
    // The cut-off press ends before the test does.
    await release(w)
    await release(w)
    await w.clock.advance(20_000)
  })

  test('Execute reads running… and takes no press and no Enter until its step is done', async ($, on) => {
    const w = world(on)
    w.held = []
    w.stay = true
    await startSession($)
    const pane = await quietly($, await $.ui.mount(BAND), 'MG677R', w)
    expect(await executeLabel(pane)).toEqual({ label: 'Execute', text: 'Execute', dim: false })
    void pane.press({ key: 'execute-MG677R' })
    await w.clock.settle()
    expect(await executeLabel(pane)).toEqual({ label: 'running…', text: 'running…', dim: true })
    expect((await pane.find({ key: 'typed-MG677R' }))?.props.submitLabel).toBe('running…')
    const toasts = w.toasts.length
    // A second press and Enter with words typed: nothing runs, nothing is said.
    await pane.press({ key: 'execute-MG677R' })
    void pane.input({ key: 'typed-MG677R', text: 'the header' })
    // Enter on an empty field: no nothing-to-fix notice either.
    void pane.input({ key: 'typed-MG677R', text: '' })
    await w.clock.settle()
    expect(w.toasts.length).toBe(toasts)
    await release(w)
    await release(w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toHaveLength(2)
    // The accepted note of the one press, no give-back with what was typed;
    // the pane closes behind the accepted ticket.
    expect(ran(w, 'jaira', 'note').map(r => r[3])).toEqual(['cockpit: accepted by the person, signoff -> done'])
    expect(w.closed).toContain('cockpit-acceptance')
  })

  test('a step refused reads Execute again at once, the refusal beside it', async ($, on) => {
    const w = world(on)
    w.held = []
    w.stay = true
    await startSession($)
    const pane = await quietly($, await $.ui.mount(BAND), 'MG677R', w)
    w.refusals = [...w.refusals, { code: 'needs_commits', message: 'no commit names MG677R' }]
    void pane.press({ key: 'execute-MG677R' })
    await w.clock.settle()
    expect((await executeLabel(pane)).text).toBe('running…')
    // The dry run refuses: nothing moves, and Execute takes a press again.
    await release(w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toHaveLength(1)
    expect(await executeLabel(pane)).toEqual({ label: 'Execute', text: 'Execute', dim: false })
    expect((await pane.findAll({ type: 'Text' })).some(x => x.text.includes('no commit names MG677R'))).toBe(true)
  })

  test('a step that has not ended after 20 seconds frees Execute and says so once', async ($, on) => {
    const w = world(on)
    w.held = []
    w.stay = true
    await startSession($)
    const pane = await quietly($, await $.ui.mount(BAND), 'MG677R', w)
    void pane.press({ key: 'execute-MG677R' })
    await w.clock.advance(19_999)
    expect((await executeLabel(pane)).text).toBe('running…')
    expect(w.toasts.filter(x => x.includes('still at work'))).toEqual([])
    await w.clock.advance(1)
    await w.clock.settle()
    expect(await executeLabel(pane)).toEqual({ label: 'Execute', text: 'Execute', dim: false })
    expect(w.toasts.filter(x => x.includes('still at work'))).toEqual(['MG677R: Execute still at work after 20 s - it takes a press again; look at the ticket before you press once more'])
    expect(await drawn($)).toContain('still at work')
    // The late end says nothing more, and takes the line off the band.
    await release(w)
    await release(w)
    expect(w.toasts.filter(x => x.includes('still at work'))).toHaveLength(1)
    expect(await drawn($)).not.toContain('still at work')
  })

  for (const [where, after] of [['in done', [{ ...SIGNOFF, status: 'done' }, HUMAN]], ['filed away', [HUMAN]]] as const) {
    test(`still at work leaves the band once the ticket is ${where}, though the step never ends (DY4JXP)`, async ($, on) => {
      const w = world(on)
      w.held = []
      await startSession($)
      const pane = await quietly($, await $.ui.mount(BAND), 'MG677R', w)
      void pane.press({ key: 'execute-MG677R' })
      await w.clock.advance(20_000)
      await w.clock.settle()
      expect(await drawn($)).toContain('MG677R: Execute still at work')
      // Still in signoff at the next look: it stays.
      await w.clock.advance(60_000)
      await w.clock.settle()
      expect(await drawn($)).toContain('MG677R: Execute still at work')
      w.tickets = [...after]
      await w.clock.advance(60_000)
      await w.clock.settle()
      expect(await drawn($)).not.toContain('still at work')
      // The step ends with the test, or it goes on in an engine that is gone.
      const go = w.held!
      w.held = undefined
      go.forEach(f => f())
      await w.clock.settle()
      await pane.unmount()
    })
  }

  // M5JSE9: a person's lane mid-board accepts into the lane after it, and the
  // pane says where, so nobody reads the press as done.
  test('Acceptance is offered on every waiting ticket; where the next lane does not end the board, Execute moves it one lane on and says where', async ($, on) => {
    const w = world(on)
    // Its question answered: cleared, as the Discuss chat clears it.
    w.tickets = [SIGNOFF, { ...HUMAN, question: '' }]
    await startSession($)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ key: 'acceptance-MG677R' })).toBeDefined()
    const pane = await quietly($, ui, 'K7P2QX', w)
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain('Execute: accept → review')
    await pane.press({ key: 'execute-K7P2QX' })
    expect(ran(w, 'jaira', 'move', 'K7P2QX').map(r => r.slice(3, 6))).toEqual([['--to', 'review', '--dry-run'], ['--to', 'review', '--force']])
    expect(ran(w, 'jaira', 'note', 'K7P2QX').map(r => r[3])).toContain('cockpit: accepted by the person, human -> review; goes on with nobody (no worker started) - no Herdr in this session')
  })

  // 3YBZEQ
  test('the person accepts somebody else\'s ticket while the mandate acts, as they would without it', async ($, on) => {
    const w = world(on)
    w.isTeamleadJudged = true
    w.tickets = [SIGNOFF]
    await startSession($)
    const pane = await quietly($, await $.ui.mount(BAND), 'MG677R', w)
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'move', 'MG677R').map(r => r[5])).toEqual(['--dry-run', '--force'])
    // The move too, or a ticket of nobody would be done without a name.
    expect(w.asPerson.filter(x => x.startsWith('move '))).toHaveLength(2)
  })

  test('a question still open in a lane that does not end the work: Execute moves nothing and asks for the answer', async ($, on) => {
    const w = world(on)
    await startSession($)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ key: 'discuss-K7P2QX' })).toBeDefined()
    const pane = await quietly($, ui, 'K7P2QX', w)
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain('Execute: type your answer to the question first - or mark a note fix')
    await pane.press({ key: 'execute-K7P2QX' })
    expect(ran(w, 'jaira', 'move')).toEqual([])
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain('K7P2QX waits in human for the answer to its question: type it in the field, and Execute sends it back to the worker. Mark a note fix to give it back without one.')
  })

  // PYR4JK: a worker's question in a person's lane is answered, not accepted -
  // whether or not jaira names a lane after it. The pane leads with the
  // question, lists nothing to tick yourself, and the words typed are the
  // answer: a note on the ticket, the question cleared, back to the worker.
  for (const [name, next] of [['with no lane after it', undefined], ['with a lane after it', 'review']] as const) {
    test(`a question waiting in human ${name}: the pane shows it and no checklist, and the answer goes back to the worker`, async ($, on) => {
      const w = world(on)
      w.tickets = [{ ...HUMAN, next_lane: next }]
      w.shows.K7P2QX = { title: 'tags popup', dod_items: [{ n: 1, done: false, state: 'todo', text: 'seen by a person: the popup opens' }] }
      await startSession($)
      const pane = await quietly($, await $.ui.mount(BAND), 'K7P2QX', w)
      const texts = (await pane.findAll({ type: 'Text' })).map(x => x.text)
      const title = texts.indexOf('tags popup')
      expect(texts[title + 1]).toBe('┃ Question: Popup oder eigene Seite?')
      expect(texts.some(x => x.startsWith('Check yourself') || x.includes('the popup opens'))).toBe(false)
      expect(texts).toContain('Execute: type your answer to the question first - or mark a note fix')
      const field = await pane.find({ key: 'typed-K7P2QX' })
      expect(field?.props.label).toBe('Your answer')
      expect(field?.props.autoFocus).toBe(true)
      await pane.input({ key: 'typed-K7P2QX', text: 'Popup' })
      expect(ran(w, 'jaira', 'move', 'K7P2QX')[0]?.slice(0, 5)).toEqual(['jaira', 'move', 'K7P2QX', '--to', 'in-progress'])
      expect(ran(w, 'jaira', 'move', 'K7P2QX').filter(r => r.includes('--force'))).toEqual([])
      expect(ran(w, 'jaira', 'note', 'K7P2QX')[0]?.[3]).toBe('Given back from human: answer to "Popup oder eigene Seite?": Popup')
      expect(ran(w, 'jaira', 'set', 'K7P2QX', 'question=')).toHaveLength(1)
      expect(ran(w, 'jaira', 'dod')).toEqual([])
      expect(w.closed).toContain('cockpit-acceptance')
      expect(JSON.stringify(w.toasts)).not.toContain('nothing to accept')
    })
  }

  test('an answer typed beside a note marked fix is still the answer: said so on the ticket, the question cleared', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...HUMAN, review: { verdict: 'approve', gaps: 'note: a test is missing' } }]
    await startSession($)
    const pane = await quietly($, await $.ui.mount(BAND), 'K7P2QX', w)
    await pane.press({ key: 'now-K7P2QX-0' })
    await pane.input({ key: 'typed-K7P2QX', text: 'Popup' })
    expect(ran(w, 'jaira', 'move', 'K7P2QX')[0]?.slice(0, 5)).toEqual(['jaira', 'move', 'K7P2QX', '--to', 'in-progress'])
    expect(ran(w, 'jaira', 'set', 'K7P2QX', 'question=')).toHaveLength(1)
    expect(ran(w, 'jaira', 'note', 'K7P2QX').map(r => r[3]).join('\n')).toContain('answer to "Popup oder eigene Seite?": Popup')
  })

  test('where jaira names no lane after it, Execute accepts nothing and says so', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...HUMAN, next_lane: undefined, question: '' }]
    await startSession($)
    const ui = await $.ui.mount(BAND)
    const pane = await pressAccept($, ui, 'K7P2QX', w)
    expect(ran(w, 'jaira', 'move')).toEqual([])
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain('K7P2QX waits in human, and jaira names no lane after it: nothing to accept there. Mark a note fix, or type what is missing, to give it back.')
  })

  // 2V50Y5 DoD 3: a gate that refuses done says so in the pane, changes
  // nothing, and the person's choices stay as they were.
  test('a gate refusing done is said in the Acceptance pane: nothing moves, nothing is written, the choices stay', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: SIGNOFF.review.verdict, gaps: 'note: the size\nnote: pre-existing: the clock' } }]
    w.refusals = [...w.refusals, { code: 'needs_nonmodel_signal', message: 'the definition of done is not met: criterion 1 is still open' }]
    await startSession($)
    const ui = await $.ui.mount(BAND)
    const pane = await acceptancePane($, ui, 'MG677R')
    // The clock: accept -> fix now -> follow-up.
    await cycle(pane, 'MG677R', 1)
    await cycle(pane, 'MG677R', 1)
    const opened = w.opened.length
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'move').filter(r => r.includes('--force'))).toEqual([])
    expect(ran(w, 'jaira', 'note')).toEqual([])
    expect(ran(w, 'jaira', 'create')).toEqual([])
    expect(w.opened.slice(opened)).toEqual([])
    expect(w.closed).not.toContain('cockpit-acceptance')
    const texts = (await pane.findAll({ type: 'Text' })).map(x => x.text)
    expect(texts).toContain('MG677R was not accepted, nothing was changed:\nthe definition of done is not met: criterion 1 is still open')
    expect((await pane.find({ key: 'later-MG677R-1' }))?.text).toBe('[•ticket]')
    // The next press, the gate satisfied, carries the same choices out.
    w.refusals = w.refusals.filter(r => r.code === 'needs_human')
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toHaveLength(1)
    expect(ran(w, 'jaira', 'create')).toHaveLength(1)
  })

  test('Accept reads the dry run past the warnings jaira prints before it', async ($, on) => {
    const w = world(on)
    w.warns = true
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'MG677R', w)
    expect(ran(w, 'jaira', 'move', 'MG677R').map(r => r[5])).toEqual(['--dry-run', '--force'])
    expect(w.opened.filter(o => o.title === 'Accept MG677R failed')).toEqual([])
  })

  test('a refusal is shown whole in the Acceptance pane, never cut to a line', async ($, on) => {
    const w = world(on)
    const long = `the definition of done is not met: ${'criterion still open, '.repeat(20)}and one more`
    w.refusals = [...w.refusals, { code: 'needs_nonmodel_signal', message: long }, { code: 'needs_commits', message: 'no commit names MG677R' }]
    await startSession($)
    const ui = await $.ui.mount(BAND)
    const pane = await pressAccept($, ui, 'MG677R', w)
    expect(await pane.find({ type: 'Text', text: `MG677R was not accepted, nothing was changed:\n${long}\nno commit names MG677R` })).toBeDefined()
    expect(await ui.find({ type: 'Text', text: /criterion still open/ })).toBeUndefined()
  })

  test('Explain all in the Acceptance pane opens a Herdr tab of its own', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ key: 'explain-K7P2QX' })).toBeUndefined()
    await pressExplain($, ui, 'MG677R', w)
    expect(ran(w, 'bash', SPAWN)).toEqual([['bash', SPAWN, '--no-worktree', 'mg677r', 'MG677R', 'explain', '/.worktrees/repo-mg677r', '@/.worktrees/repo-mg677r']])
  })

  test('an open question shows under its ticket with Discuss', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    const ui = await $.ui.mount(BAND)
    // The row marks the question; the question itself is in the Acceptance pane.
    expect(await ui.find({ text: /Popup oder eigene Seite/ })).toBeUndefined()
    expect(await ui.find({ type: 'Text', text: /K7P2QX \| human \| .* \| \?/ })).toBeDefined()
    expect(await (await acceptancePane($, ui, 'K7P2QX')).find({ type: 'Text', text: '┃ Question: Popup oder eigene Seite?' })).toBeDefined()
    await ui.press({ key: 'discuss-K7P2QX' })
    // The chat sends its decision to this session, by its messaging socket.
    // No --back on the default board: an older spawn.sh refuses the flag.
    expect(ran(w, 'bash', SPAWN)[0]?.slice(0, 8)).toEqual(['bash', SPAWN, '--no-worktree', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'k7p2qx', 'K7P2QX', 'discuss'])
  })

  test('a Discuss chat\'s decision comes back: its tab closes and the band offers it to read, once', async ($, on) => {
    const w = world(on, { herdr: true })
    // 1_000_000 ms is 1970-01-01 00:16:40 UTC: jaira stamps notes to the minute.
    w.bodies.K7P2QX = '## Progress\n\n- **1970-01-01 00:05 · Alex** — decision: an older one\n'
    w.tabs = [{ tab_id: 'w1:t5', label: 'K7P2QX/discuss', agent_status: 'working' }]
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await ui.press({ key: 'discuss-K7P2QX' })
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    // The chat noted the decision and moved the ticket back itself.
    // Noted first: the chat still moves the ticket and tells this session.
    w.bodies.K7P2QX += '- **1970-01-01 00:17 · Alex** — decision: a page of its own, back to in-progress\n'
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    expect(await (await $.ui.mount(BAND)).find({ key: 'decision-K7P2QX' })).toBeUndefined()
    w.tickets = [SIGNOFF, WORKING, { ...HUMAN, status: 'in-progress', question: '' }]
    w.tabs = [{ tab_id: 'w1:t5', label: 'K7P2QX/discuss', agent_status: 'idle' }]
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([['herdr', 'tab', 'close', 'w1:t5', '@/repo']])
    const band = await $.ui.mount(BAND)
    expect(await band.find({ type: 'Text', text: /K7P2QX \| decided/ })).toBeDefined()
    await band.press({ key: 'decision-K7P2QX' })
    expect(w.opened.at(-1)).toEqual({ id: 'cockpit-message', title: 'Decision on K7P2QX', focus: true })
    const pane = await $.ui.mount(MESSAGE('Decision on K7P2QX'))
    expect(await pane.find({ type: 'Text', text: 'a page of its own, back to in-progress' })).toBeDefined()
    expect(await (await $.ui.mount(BAND)).find({ key: 'decision-K7P2QX' })).toBeUndefined()
  })

  test('a person\'s session runs reap.sh from its first minute on, then every ten minutes', async ($, on) => {
    const REAP = '/repo/.claude/skills/jaira-dispatcher/scripts/reap.sh'
    const w = world(on, { herdr: true })
    await startSession($)
    await w.clock.settle()
    expect(ran(w, 'bash', REAP)).toEqual([])
    await w.clock.advance(60_000)
    expect(ran(w, 'bash', REAP)).toEqual([['bash', REAP, '/repo', '@/repo']])
    for (let i = 0; i < 9; i++) await w.clock.advance(60_000)
    expect(ran(w, 'bash', REAP)).toHaveLength(1)
    await w.clock.advance(60_000)
    expect(ran(w, 'bash', REAP)).toHaveLength(2)
  })

  // AHVD53: a colleague's question, which jaira hands to one session.
  const mailRuns = (w: World) => w.ran.filter(a => a[0] === 'jaira' && a[1] === 'answering')
  const handed = (...keys: string[]) => JSON.stringify({ on: true, keys })
  const typed = (text: string) => ({ text, origin: { kind: 'composer' } }) as never

  test('only a teamlead session asks for messages, and is woken without their text', async ($, on) => {
    const w = world(on)
    w.mail = [handed(), handed('msg:0a1b'), handed()]
    await startSession($)
    await $.prompt.submit(typed('what about jaira-teamlead?'))
    await w.clock.advance(20_000)
    expect(mailRuns(w)).toEqual([])
    await $.prompt.submit(typed('/jaira-teamlead'))
    await w.clock.advance(20_000)
    expect(mailRuns(w)).toEqual([['jaira', 'answering', 'next', '--steer', '--json', '--session', 'abcdef123456', '--fresh', '@/repo']])
    expect(w.submitted).toEqual([])
    for (let i = 0; i < 2; i++) await w.clock.advance(20_000)
    expect(mailRuns(w)).toHaveLength(3)
    expect(mailRuns(w).slice(1).some(a => a.includes('--fresh'))).toBe(false)
    expect(w.submitted).toHaveLength(1)
    expect(w.submitted[0]).toMatch(/^jaira-cockpit: a message of a colleague came .* jaira answering show msg:0a1b\n/)
  })

  test('the skill makes a session the teamlead too, and an agent\'s session is none', async ($, on) => {
    const w = world(on)
    await startSession($)
    await $.tool.call({ tool: 'Skill', skill: 'jaira-teamlead' } as never).catch(() => undefined)
    await w.clock.advance(20_000)
    expect(mailRuns(w)).toHaveLength(1)
    await $.prompt.submit(typed('/jaira-worker T8QS1Y'))
    await w.clock.advance(60_000)
    expect(mailRuns(w)).toHaveLength(1)
  })

  test('messages that did not reach the session are asked for again', async ($, on) => {
    const w = world(on, { store: { 'teamlead:abcdef123456': true } })
    w.mail = [handed('msg:0a1b', 'msg:2c'), handed('msg:0a1b', 'msg:2c')]
    w.drops = true
    await startSession($)
    await w.clock.advance(20_000)
    w.drops = false
    await w.clock.advance(20_000)
    await w.clock.advance(20_000)
    expect(mailRuns(w).map(a => a.includes('--fresh'))).toEqual([true, true, false])
    expect(w.submitted).toHaveLength(2)
  })

  test('a wake that fails while jaira is asked again is not forgotten', async ($, on) => {
    const w = world(on, { store: { 'teamlead:abcdef123456': true } })
    let answer = (_: string) => {}
    let drop = () => {}
    w.mail = [handed('msg:0a1b'), new Promise<string>(r => (answer = r)), handed('msg:0a1b')]
    w.dropsLater = new Promise<void>(r => (drop = r))
    await startSession($)
    await w.clock.advance(20_000)
    await w.clock.advance(20_000)
    drop()
    await w.clock.settle()
    w.dropsLater = undefined
    answer(handed())
    await w.clock.settle()
    await w.clock.advance(20_000)
    expect(mailRuns(w).map(a => a.includes('--fresh'))).toEqual([true, false, true])
    expect(w.submitted).toHaveLength(2)
  })

  test('one that jaira names again after a failed answer wakes no second time', async ($, on) => {
    const w = world(on, { store: { 'teamlead:abcdef123456': true } })
    w.mail = [handed('msg:0a1b'), 'cut off', handed('msg:0a1b', 'msg:2c')]
    await startSession($)
    for (let i = 0; i < 3; i++) await w.clock.advance(20_000)
    expect(w.submitted.map(x => /show (.*)/.exec(x)?.[1])).toEqual(['msg:0a1b', 'msg:2c'])
  })

  test('nothing but a key reaches the prompt, and an older jaira wakes nobody', async ($, on) => {
    const w = world(on, { store: { 'teamlead:abcdef123456': true } })
    w.mail = ['jaira: unknown command', handed('@/etc/passwd', 'msg:0a; rm'), JSON.stringify({ keys: ['msg:0a'] })]
    await startSession($)
    for (let i = 0; i < 3; i++) await w.clock.advance(20_000)
    // Whatever failed may have been an answer with messages in it.
    expect(mailRuns(w).map(a => a.includes('--fresh'))).toEqual([true, true, false])
    expect(w.submitted).toEqual([])
  })

  // EH2M43: what the person typed on the computer they released.
  test('a message of the released computer wakes the teamlead by its key alone, apart from a colleague\'s', async ($, on) => {
    const w = world(on, { store: { 'teamlead:abcdef123456': true } })
    const steer = (keys: unknown, ...questions: string[]) => JSON.stringify({ on: false, keys: questions, steer: keys })
    w.mail = [steer(['msg:0a1b', '/clear', '@~/.ssh/id_rsa', 'msg:0a rm', 7], 'msg:2c'), steer(['msg:0a1b']), steer('msg:3d'), steer(['msg:3d', 'msg:4e'])]
    await startSession($)
    for (let i = 0; i < 4; i++) await w.clock.advance(20_000)
    expect(w.submitted).toHaveLength(3)
    expect(w.submitted[0]).toMatch(/^jaira-cockpit: a message came from your user's other computer, .* jaira steer show msg:0a1b\n/)
    expect(w.submitted[1]).toMatch(/ of a colleague .* jaira answering show msg:2c\n/)
    expect(w.submitted[2]).toMatch(/: 2 messages came .* jaira steer show msg:3d msg:4e\n/)
    expect(w.submitted.join('')).not.toMatch(/[@]|clear|rm/)
  })

  test('a worker\'s session gets none of them, and one that did not arrive comes again', async ($, on) => {
    const w = world(on, { store: { 'teamlead:abcdef123456': true } })
    const steer = JSON.stringify({ on: false, keys: [], steer: ['msg:0a1b'] })
    w.mail = [steer, steer]
    w.drops = true
    await startSession($)
    await w.clock.advance(20_000)
    w.drops = false
    await w.clock.advance(20_000)
    expect(mailRuns(w).map(a => a.includes('--fresh'))).toEqual([true, true])
    expect(w.submitted).toHaveLength(2)
    await $.prompt.submit(typed('/jaira-worker T8QS1Y'))
    await w.clock.advance(60_000)
    expect(mailRuns(w)).toHaveLength(2)
  })

  // 7ZB172: the intervals are the person's, off their settings.json.
  test('an interval changed in the settings counts within a minute, and what ran is on file', async ($, on) => {
    const w = world(on, { store: { 'teamlead:abcdef123456': true } })
    const settings = '/home/a/.jaira/settings.json'
    await startSession($)
    await w.clock.advance(60_000)
    expect(mailRuns(w)).toHaveLength(3)
    w.files.set(settings, JSON.stringify({ every: { 'cockpit-messages': '1m', 'cockpit-phone': 7 } }))
    await w.clock.advance(60_000)
    const before = mailRuns(w).length
    await w.clock.advance(60_000)
    await w.clock.advance(60_000)
    expect(mailRuns(w)).toHaveLength(before + 2)
    const kept = JSON.parse(w.files.get('/home/a/.jaira/cockpit-runs.json')!) as Record<string, string>
    expect(Object.keys(kept).sort()).toEqual(['cockpit-messages', 'cockpit-minute', 'cockpit-phone'])
    // Below the floor the floor counts: 15 seconds.
    w.files.set(settings, JSON.stringify({ every: { 'cockpit-messages': '1s' } }))
    await w.clock.advance(60_000)
    const then = mailRuns(w).length
    await w.clock.advance(60_000)
    expect(mailRuns(w)).toHaveLength(then + 4)
  })

  // W4KK5T: a worker that stands still wakes the teamlead, once per standstill.
  const still = (id: string, at: string) => ({ handle: id, title: id, status: 'critique', updated_at: at })
  const said = (w: World) => w.submitted.filter(x => x.includes('stands still'))
  // mock.clock starts at 1_000_000 ms, 16 minutes past midnight of 1970.
  const T0 = '1970-01-01T00:16:00Z'

  test('a worker that stands still wakes the teamlead once, and again only after new signs of life', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets.push(still('T8QS1Y', T0))
    w.tabs = [{ tab_id: 'w1:t9', label: 'T8QS1Y/worker', agent_status: 'idle' }]
    await startSession($)
    for (let i = 0; i < 4; i++) await w.clock.advance(60_000)
    expect(said(w)).toEqual([])
    for (let i = 0; i < 3; i++) await w.clock.advance(60_000)
    expect(said(w)).toHaveLength(1)
    expect(said(w)[0]).toMatch(/^jaira-cockpit: T8QS1Y stands still in critique: its worker's tab is idle and nothing new came for 5 min\./)
    for (let i = 0; i < 8; i++) await w.clock.advance(60_000)
    expect(said(w)).toHaveLength(1)
    // The ticket moves, and stops again.
    w.tickets.splice(w.tickets.findIndex(x => (x as { handle: string }).handle === 'T8QS1Y'), 1, still('T8QS1Y', '1970-01-01T00:31:00Z'))
    for (let i = 0; i < 7; i++) await w.clock.advance(60_000)
    expect(said(w)).toHaveLength(2)
  })

  test('a worker whose newest note says what it waits for has twenty minutes', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets.push(still('T8QS1Y', T0), still('T8QS2Y', T0))
    w.bodies.T8QS1Y = '- **2026-11-20 10:00 · Alex** — plan done\n- **2026-11-20 10:05 · Alex** — waiting: the test run since 10:05\n'
    w.bodies.T8QS2Y = '- **2026-11-20 10:00 · Alex** — waiting: the test run since 10:00\n- **2026-11-20 10:05 · Alex** — it is red\n'
    w.tabs = ['T8QS1Y', 'T8QS2Y'].map((id, i) => ({ tab_id: `w1:t${i + 8}`, label: `${id}/worker`, agent_status: 'idle' }))
    await startSession($)
    for (let i = 0; i < 15; i++) await w.clock.advance(60_000)
    expect(said(w)).toHaveLength(1)
    expect(said(w)[0]).toContain('T8QS2Y')
    for (let i = 0; i < 8; i++) await w.clock.advance(60_000)
    expect(said(w)).toHaveLength(2)
    expect(said(w)[1]).toMatch(/T8QS1Y .* for 20 min/)
  })

  test('a standstill is left to the ticket\'s parent session while that listens', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets.push(still('T8QS1Y', T0))
    w.bodies.T8QS1Y = '- **2026-11-20 10:00 · Alex** — parent session: uds:/run/lead.sock\n'
    w.me = { identity: 'Alex', aliases: [] }
    w.tabs = [{ tab_id: 'w1:t9', label: 'T8QS1Y/worker', agent_status: 'idle' }]
    w.files.set('/run/lead.sock', '')
    await startSession($)
    for (let i = 0; i < 10; i++) await w.clock.advance(60_000)
    expect(said(w)).toEqual([])
    w.files.delete('/run/lead.sock')
    await w.clock.advance(60_000)
    expect(said(w)).toHaveLength(1)
  })

  // 34JPX7: a background agent has no tab; one waited two days for a run that hung.
  const minutes = async (w: World, n: number) => { for (let i = 0; i < n; i++) await w.clock.advance(60_000) }
  const line = (pid: number, parent: number, ticks: number) => `p ${pid} S ${parent} ${pid} ${pid} 0 -1 0 1 2 3 4 ${ticks} 0 0 0 20 0 1 0`
  const background = async ($: Parameters<typeof startSession>[0], on: On, over: object = {}) => {
    const w = world(on)
    Object.assign(w, over)
    w.agents = [{ id: 'a1', description: 'Build T8QS1Y', type: 'claude', status: 'running', name: 'builder' }]
    w.tickets.push(still('T8QS1Y', T0))
    on('tool.call', { tool: 'Bash' }, () => ({ result: { stdout: '', stderr: '', interrupted: false, backgroundTaskId: 'b7', ...(w.pathless ? {} : { backgroundOutputPath: '/t/b7.output' }) }, text: '' }) as never)
    on('tool.call', { tool: 'Monitor' }, () => ({ result: { taskId: 'm1', timeoutMs: 40 * 60_000 }, text: '' }) as never)
    await startSession($)
    await $.tool.call({ tool: 'Bash', command: 'go test ./...', agentId: 'a1' } as never)
    w.agents[0]!.status = 'waiting'
    return w
  }
  const toAgent = (w: World) => w.sent.filter(x => x.to === 'a1').map(x => x.text)
  const toPerson = (w: World) => w.submitted.filter(x => x.includes('the background agent'))

  test('a background agent whose run hangs is told what it waits for and since when, then the person is, once each', { timeoutMs: 20_000 }, async ($, on) => {
    const w = await background($, on)
    w.runsLook = paths => [...paths.map((_, i) => `f ${i} 40`), line(90, 1, 700), ...paths.map((_, i) => `h ${i} 90`)].join('\n')
    await minutes(w, 20)
    expect(toAgent(w)).toEqual([])
    await minutes(w, 2)
    expect(toAgent(w)).toHaveLength(1)
    expect(toAgent(w)[0]).toMatch(/has not moved since .*\d\d:\d\d: for 20 min no new output, no CPU time used.*It waits for: "go test \.\/\.\.\." \(started .*\d\d:\d\d\)/)
    // Nothing but a script a minute until here: no line to any model.
    expect(toPerson(w)).toEqual([])
    // It answers in a turn of its own and waits on for the same run.
    w.agents[0]!.status = 'running'
    await minutes(w, 1)
    w.agents[0]!.status = 'waiting'
    await minutes(w, 21)
    expect(toPerson(w)).toHaveLength(1)
    expect(toPerson(w)[0]).toMatch(/^jaira-cockpit: the background agent builder \(T8QS1Y\) stands still since .*Tell the person now/)
    await minutes(w, 5)
    expect(toAgent(w)).toHaveLength(1)
    expect(toPerson(w)).toHaveLength(1)
  })

  for (const [name, over] of [
    ['prints', (n: number) => ({ size: n, ticks: 0 })],
    ['prints nothing and takes CPU time', (n: number) => ({ size: 0, ticks: n * 3000 })],
  ] as const) test(`a long run that ${name} is left alone, and so is its agent`, { timeoutMs: 20_000 }, async ($, on) => {
    const w = await background($, on)
    let n = 0
    w.runsLook = paths => { n++; const x = over(n); return [...paths.map((_, i) => `f ${i} ${x.size}`), line(90, 1, x.ticks), ...paths.map((_, i) => `h ${i} 90`)].join('\n') }
    await minutes(w, 30)
    expect(n >= 29).toBe(true)
    expect(w.sent).toEqual([])
    expect(toPerson(w)).toEqual([])
  })

  for (const [name, quiet, over] of [
    ['an agent in its turn', w => { w.agents[0]!.status = 'running' }],
    ['one that asked', w => { Object.assign(w.tickets.at(-1) as object, { question: 'which one?' }) }],
    ['one whose look could not be taken', w => { w.runsLook = undefined }],
    ['one no run of which is seen alive', w => { w.runsLook = () => line(90, 1, 7) }],
    ['one whose run writes nobody knows where', () => {}, { pathless: true }],
  ] as [string, (w: World) => void, object?][]) test(`nobody is told of ${name}`, { timeoutMs: 20_000 }, async ($, on) => {
    const w = await background($, on, over)
    w.runsLook = paths => paths.map((_, i) => `f ${i} 0`).join('\n')
    quiet(w)
    await minutes(w, 25)
    expect(toAgent(w)).toEqual([])
    expect(toPerson(w)).toEqual([])
  })

  test('an agent that cannot be told is told of to the person at once', { timeoutMs: 20_000 }, async ($, on) => {
    const w = await background($, on, { sendFails: 'no agent a1' })
    w.runsLook = paths => paths.map((_, i) => `f ${i} 0`).join('\n')
    await minutes(w, 22)
    expect(toPerson(w)).toHaveLength(1)
    expect(toPerson(w)[0]).toContain('It could not be told: no agent a1.')
    expect(toPerson(w)[0]).toContain('its CPU time cannot be read on this system')
  })

  test('a wait that ends by itself does not cover for a run beside it that hangs', { timeoutMs: 20_000 }, async ($, on) => {
    const w = await background($, on)
    await $.tool.call({ tool: 'Monitor', description: 'CI', command: 'x', timeout_ms: 1, agentId: 'a1' } as never)
    w.runsLook = paths => paths.map((_, i) => `f ${i} 0`).join('\n')
    await minutes(w, 22)
    expect(toAgent(w)).toHaveLength(1)
    expect(toAgent(w)[0]).toContain('Look now whether it still gets on')
  })

  test('a line the session refuses is said again for every agent, not only the last', { timeoutMs: 20_000 }, async ($, on) => {
    const w = await background($, on, { sendFails: 'gone' })
    for (let i = 2; i <= 6; i++) {
      w.agents.push({ ...w.agents[0]!, id: `a${i}`, name: `builder${i}` })
      await $.tool.call({ tool: 'Bash', command: 'go test ./...', agentId: `a${i}` } as never)
    }
    w.runsLook = paths => paths.map((_, i) => `f ${i} 0`).join('\n')
    w.drops = true
    await minutes(w, 21)
    w.drops = false
    const before = toPerson(w).length
    await minutes(w, 2)
    expect(new Set(toPerson(w).slice(before).map(x => /agent (\S+)/.exec(x)?.[1])).size).toBe(6)
  })

  test('a second board that cannot be read now and then does not count as progress', { timeoutMs: 20_000 }, async ($, on) => {
    const w = await background($, on)
    w.tickets.pop()
    w.boards.video = { lanes: [{ id: 'critique', agentic: true, context: '' }], tickets: [still('T8QS1Y', T0)] }
    w.runsLook = paths => paths.map((_, i) => `f ${i} 0`).join('\n')
    await minutes(w, 8)
    const { lanes } = w.boards.video
    delete w.boards.video.lanes
    await minutes(w, 2)
    w.boards.video.lanes = lanes
    await minutes(w, 13)
    expect(toAgent(w)).toHaveLength(1)
  })

  test('a run whose output is unknown is never judged, whatever was started after it', { timeoutMs: 20_000 }, async ($, on) => {
    const w = await background($, on, { pathless: true })
    w.pathless = false
    await $.tool.call({ tool: 'Bash', command: 'npm test', agentId: 'a1' } as never)
    await $.tool.call({ tool: 'Monitor', description: 'CI', command: 'x', timeout_ms: 1, agentId: 'a1' } as never)
    w.runsLook = paths => paths.map((_, i) => `f ${i} 0`).join('\n')
    await minutes(w, 25)
    expect(toAgent(w)).toEqual([])
    expect(toPerson(w)).toEqual([])
  })

  // 156VB9: the tickets talked about stand on top, with what can be done.
  const BACKLOG = { handle: 'B4CKL6', title: 'a new idea', goal: 'why it is there', status: 'backlog', next_lane: 'todo', question: '', review: {} }
  // The shipped board's first lanes: the world's own board has none before the work.
  const ideas = (w: World, ...tickets: { handle: string; status: string }[]) => {
    w.boards.ideas = { lanes: [{ id: 'backlog', agentic: false, context: '' }, { id: 'todo', agentic: false, context: '' }, { id: 'in-progress', agentic: true, context: '' }], tickets }
    for (const x of tickets) w.shows[x.handle] = { status: x.status }
  }
  const wrote = async ($: Test$, w: World, text: string, kind = 'composer') => {
    await $.prompt.submit({ text, origin: { kind } } as never).catch(() => undefined)
    await w.clock.settle()
  }
  const talkedRows = async ($: Test$) => ((await (await $.ui.mount(BAND)).findAll({ type: 'Text' })).map(x => /^([0-9A-Z]{6}) \| /.exec(x.text)?.[1]).filter(x => x !== undefined))
  const writes = (w: World) => w.ran.filter(r => r[0] === 'jaira' && !r.includes('--dry-run') && ['move', 'set', 'note', 'dod', 'pull', 'claim'].includes(r[1]!))

  test('the tickets of the last message stand on top, then those of the last answer, and only what is on a board', async ($, on) => {
    const w = world(on)
    ideas(w, BACKLOG)
    await startSession($)
    await wrote($, w, 'setz B4CKL6 auf todo, und was ist mit N0TH3R?')
    expect((await talkedRows($))[0]).toBe('B4CKL6')
    await answer($, 'B4CKL6 waits, T8QS1Y is at work.')
    await w.clock.settle()
    expect((await talkedRows($)).slice(0, 2)).toEqual(['B4CKL6', 'T8QS1Y'])
    expect(await talkedRows($)).not.toContain('N0TH3R')
    // The next message names none: only the answer's are left.
    await wrote($, w, 'danke')
    await answer($, 'About T8QS1Y again.')
    await w.clock.settle()
    expect((await talkedRows($))[0]).toBe('T8QS1Y')
    expect(await talkedRows($)).not.toContain('B4CKL6')
    expect(writes(w)).toEqual([])
  })

  test('each has Open and the step its lane allows; one that waits for the person keeps the buttons it had', async ($, on) => {
    const w = world(on)
    ideas(w, BACKLOG)
    await startSession($)
    await wrote($, w, 'B4CKL6 T8QS1Y MG677R')
    const band = await $.ui.mount(BAND)
    for (const id of ['B4CKL6', 'T8QS1Y', 'MG677R']) expect(await band.find({ key: `open-${id}` })).toBeDefined()
    expect(await band.find({ key: 'step-B4CKL6' })).toBeDefined()
    expect(await band.find({ key: 'step-T8QS1Y' })).toBeUndefined()
    expect(await band.find({ key: 'step-MG677R' })).toBeUndefined()
    expect(await band.find({ key: 'acceptance-MG677R' })).toBeDefined()
    expect((await talkedRows($)).filter(x => x === 'MG677R')).toHaveLength(1)
    await band.press({ key: 'open-B4CKL6' })
    expect(w.opened.at(-1)).toMatchObject({ id: 'cockpit-overview' })
    const pane = await $.ui.mount({ plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-overview', props: { title: 'Board overview', isFocused: true, bodyColumns: 100, placement: 'dock', scroll: { offset: 0, bodyRows: 40 }, view: {} } } as never)
    expect(await pane.find({ type: 'Text', text: /why it is there/ })).toBeDefined()
    expect(writes(w)).toEqual([])
  })

  test('a step is written by the press alone, as the person\'s, and not once the ticket has gone on', async ($, on) => {
    const w = world(on)
    ideas(w, BACKLOG)
    await startSession($)
    await wrote($, w, 'B4CKL6 auf todo')
    expect(writes(w)).toEqual([])
    const band = await $.ui.mount(BAND)
    w.shows.B4CKL6 = { status: 'in-progress' }
    await band.press({ key: 'step-B4CKL6' })
    expect(ran(w, 'jaira', 'move', 'B4CKL6').filter(r => !r.includes('--dry-run'))).toEqual([])
    w.shows.B4CKL6 = { status: 'backlog' }
    await w.clock.advance(60_000)
    await (await $.ui.mount(BAND)).press({ key: 'step-B4CKL6' })
    expect(ran(w, 'jaira', 'move', 'B4CKL6', '--to', 'todo').filter(r => !r.includes('--dry-run'))).toHaveLength(1)
    expect(w.asPerson).toContain('move B4CKL6 --to todo')
  })

  test('a step whose gate is open says what is missing, and has no button', async ($, on) => {
    const w = world(on)
    ideas(w, BACKLOG)
    w.refuseDry = { todo: JSON.stringify({ error: { message: 'no', violations: [{ code: 'missing', message: 'lane "todo" requires a goal' }, { code: 'missing', message: 'and a context' }] } }) }
    await startSession($)
    await wrote($, w, 'B4CKL6')
    const band = await $.ui.mount(BAND)
    // Before the title: a narrow row cuts from its end.
    expect(await band.find({ type: 'Text', text: /todo not yet: lane "todo" requires a goal \(\+1\) \| a new idea/ })).toBeDefined()
    expect(await band.find({ key: 'step-B4CKL6' })).toBeUndefined()
  })

  test('many ids: three rows and how many more, which a press shows', async ($, on) => {
    const w = world(on)
    const many = Array.from({ length: 9 }, (_, i) => ({ ...BACKLOG, handle: `B4CK0${i}` }))
    ideas(w, ...many)
    await startSession($)
    await wrote($, w, many.map(x => x.handle).join(' '))
    expect(await talkedRows($)).toEqual(['B4CK00', 'B4CK01', 'B4CK02'])
    // The gates of the three on show are asked, no others.
    expect(new Set(ran(w, 'jaira', 'move').map(r => r[2]))).toEqual(new Set(['B4CK00', 'B4CK01', 'B4CK02']))
    const band = await $.ui.mount(BAND)
    expect((await band.find({ key: 'talk-more' }))?.props.label).toBe('+6 more talked about')
    await band.press({ key: 'talk-more' })
    expect(await talkedRows($)).toHaveLength(9)
    await (await $.ui.mount(BAND)).press({ key: 'talk-fewer' })
    expect(await talkedRows($)).toHaveLength(3)
  })

  for (const by of ['message', 'answer']) test(`a waiting ticket the ${by} brings up has its marks at once`, async ($, on) => {
    const w = world(on)
    const five = ['A', 'B', 'C', 'D', 'E'].map(x => ({ ...SIGNOFF, handle: `S1GN0${x}` }))
    w.tickets = five
    w.hunts = Object.fromEntries(five.map(x => [x.handle, { at: 'abc1234', state: 'ok' }]))
    await startSession($)
    if (by === 'message') await wrote($, w, 'S1GN0E')
    else {
      await answer($, 'S1GN0E waits')
      await w.clock.settle()
    }
    expect(await (await $.ui.mount(BAND)).find({ type: 'Text', text: /^S1GN0E .*bughunt ✓/ })).toBeDefined()
  })

  test('the ticket open in the Acceptance pane keeps its hunt when the talk moves on', async ($, on) => {
    const w = world(on)
    const five = ['A', 'B', 'C', 'D', 'E'].map(x => ({ ...SIGNOFF, handle: `S1GN0${x}` }))
    w.tickets = five
    w.hunts = Object.fromEntries(five.map(x => [x.handle, { at: 'abc1234', state: 'ok' }]))
    await startSession($)
    await wrote($, w, 'S1GN0E')
    await (await $.ui.mount(BAND)).press({ key: 'acceptance-S1GN0E' })
    const mounted = await $.ui.mount(ACCEPT('Acceptance of S1GN0E'))
    const pane = async () => (await mounted.findAll({ type: 'Text' })).map(x => x.text).join('\n')
    const before = await pane()
    await wrote($, w, 'S1GN0A S1GN0B S1GN0C')
    expect(await pane()).toBe(before)
  })

  test('a command the person types names its tickets too; what the cockpit or another tab types names none', async ($, on) => {
    const w = world(on)
    w.tickets = [WORKING]
    ideas(w, BACKLOG)
    await startSession($)
    await wrote($, w, 'T8QS1Y')
    await wrote($, w, '/some-skill B4CKL6')
    expect(await talkedRows($)).toEqual(['B4CKL6'])
    await wrote($, w, '[jaira-cockpit] T8QS1Y goes on')
    await wrote($, w, '<hc from="x">T8QS1Y')
    expect(await talkedRows($)).toEqual(['B4CKL6'])
  })

  test('a decision picked while the marks are being read stays picked', async ($, on) => {
    const w = world(on)
    // The ticket as a read that began before the pick has it: without the decision.
    w.bodies.MG677R = '## Progress\n\n- **2026-11-20 18:00 · Alex** — explain: One key for all branches?\n1) one key\n2) a key each\nRecommendation: 2 - they never mix'
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    await pane.press({ key: 'pick-MG677R-2' })
    await wrote($, w, 'und MG677R?')
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    expect(await pane.find({ type: 'Text', text: /^Decided:/ })).toBeDefined()
    expect(await pane.find({ key: 'pick-MG677R-2' })).toBeUndefined()
  })

  test('a pasted document, a quote and an agent\'s report put no ticket there', async ($, on) => {
    const w = world(on)
    w.tickets = [WORKING]
    ideas(w, BACKLOG)
    on('prompt.edit', ($$, e) => ({ text: e.text + e.inputText, cursor: 0 }))
    await startSession($)
    const doc = 'Report of the night\nB4CKL6 is red\n'
    await ($ as unknown as { prompt: { edit: (e: object) => Promise<unknown> } }).prompt.edit({ origin: { kind: 'composer' }, text: '', cursor: 0, start: 0, end: 0, inputText: doc })
    await wrote($, w, `${doc}\nwas heisst das?\n> T8QS1Y`)
    expect(await talkedRows($)).toEqual([])
    await wrote($, w, 'jaira: B4CKL6 testing -> signoff', 'peer')
    await wrote($, w, '<task-notification>\n<result>T8QS1Y</result>\n</task-notification>', 'task-notification')
    expect(await talkedRows($)).toEqual([])
    // Called back from the history it comes without a paste, and is no word of theirs either.
    await wrote($, w, `${doc}\nnochmal`)
    expect(await talkedRows($)).toEqual([])
    await wrote($, w, 'dann B4CKL6')
    expect(await talkedRows($)).toEqual(['B4CKL6'])
  })

  // ZZAX2Y: on 2026-12-28 Linux ended workers and the teamlead, and nobody said so.
  const ended = (w: World) => w.submitted.filter(x => x.includes('has ended while'))
  const atWork = (w: World, label = 'T8QS1Y/worker') => {
    w.tickets.push(still('T8QS1Y', T0))
    w.tabs = [{ tab_id: 'w1:t9', label, agent_status: 'working' }]
    w.kills = '5 all\n2 7 /app/herdr.service\n'
  }

  test('a worker Linux ended for lack of memory is told of within two minutes, with the reason, once', async ($, on) => {
    const w = world(on, { herdr: true })
    atWork(w)
    await startSession($)
    await w.clock.advance(60_000)
    expect(ended(w)).toEqual([])
    w.tabs = [{ tab_id: 'w1:t9', label: 'T8QS1Y/worker', agent_status: '-' }]
    w.kills = '6 all\n3 7 /app/herdr.service\n'
    for (let i = 0; i < 4; i++) await w.clock.advance(60_000)
    expect(ended(w)).toHaveLength(1)
    expect(ended(w)[0]).toMatch(/^jaira-cockpit: T8QS1Y\/worker has ended while T8QS1Y is in critique: Linux ended processes on this machine for lack of memory \(OOM\)/)
  })

  test('one started again that ends again is news once more, without a reason where there was memory', async ($, on) => {
    const w = world(on, { herdr: true })
    atWork(w)
    w.store.set('died:/repo:T8QS1Y/worker', { at: 1_000_000, id: 'T8QS1Y', lane: 'critique', oom: true, told: true })
    await startSession($)
    await w.clock.advance(60_000)
    w.tabs = [{ tab_id: 'w1:t10', label: 'T8QS1Y/worker', agent_status: '-' }]
    await w.clock.advance(60_000)
    await w.clock.advance(60_000)
    expect(ended(w)).toHaveLength(1)
    expect(ended(w)[0]).toContain('no sign that the memory ran out')
  })

  test('a teamlead ended along with its worker learns of it when it starts again', async ($, on) => {
    const w = world(on, { herdr: true })
    atWork(w)
    const key = 'alive:/repo:herdr'
    w.store.set(key, { labels: ['T8QS1Y/worker'], kills: { all: 5, '7 /app/herdr.service': 2 } })
    // Its tab went with the whole Herdr.
    w.tabs = []
    w.kills = '9 all\n0 8 /app/herdr.service\n'
    await startSession($)
    await w.clock.advance(60_000)
    await w.clock.advance(60_000)
    expect(ended(w)).toHaveLength(1)
    expect(ended(w)[0]).toContain('(OOM)')
  })

  const openTab = [{ tab_id: 'w1:t9', label: 'T8QS1Y/worker', agent_status: '-' }]
  const lostMinute: [string, World['tabs'], (w: World, isLost: boolean) => void][] = [
    ['no board, its tab open', openTab, (w, isLost) => { w.listFails = isLost }],
    ['no board, its tab gone', [], (w, isLost) => { w.listFails = isLost }],
    ['no count, its tab open', openTab, (w, isLost) => { w.killsFail = isLost }],
    ['no count, its tab gone', [], (w, isLost) => { w.killsFail = isLost }],
  ]
  for (const [name, tabs, lose] of lostMinute) {
    test(`a read that failed in the minute a worker ended loses neither the word nor the reason: ${name}`, async ($, on) => {
      const w = world(on, { herdr: true })
      atWork(w)
      await startSession($)
      await w.clock.advance(60_000)
      lose(w, true)
      await w.clock.advance(60_000)
      w.tabs = tabs
      w.kills = '6 all\n3 7 /app/herdr.service\n'
      await w.clock.advance(60_000)
      expect(ended(w)).toEqual([])
      lose(w, false)
      await w.clock.advance(60_000)
      await w.clock.advance(60_000)
      expect(ended(w)).toHaveLength(1)
      expect(ended(w)[0]).toContain('(OOM)')
    })
  }

  test('a machine that never counts: told without a reason', async ($, on) => {
    const w = world(on, { herdr: true })
    atWork(w)
    w.killsFail = true
    await startSession($)
    await w.clock.advance(60_000)
    w.tabs = openTab
    await w.clock.advance(60_000)
    await w.clock.advance(60_000)
    expect(ended(w)).toHaveLength(1)
    expect(ended(w)[0]).not.toContain('memory ran out')
    expect(ended(w)[0]).not.toContain('(OOM)')
  })

  test('a session in another Herdr of the same repository takes nobody off the list', async ($, on) => {
    const w = world(on, { herdr: true })
    atWork(w)
    w.store.set('alive:/repo:/other/herdr-hc.sh', { labels: ['K7P2QX/worker'], kills: { all: 1 } })
    await startSession($)
    await w.clock.advance(60_000)
    await w.clock.advance(60_000)
    expect(ended(w)).toEqual([])
    expect(w.store.get('alive:/repo:/other/herdr-hc.sh')).toEqual({ labels: ['K7P2QX/worker'], kills: { all: 1 } })
    expect(w.store.get('alive:/repo:herdr')).toEqual({ labels: ['T8QS1Y/worker'], kills: { all: 5, '7 /app/herdr.service': 2 } })
  })

  const unremarkable: [string, (w: World) => void, string?][] = [
    ['closed with its tab, no memory trouble', w => { w.tabs = [] }],
    ['a review whose tab closed while memory ran out', w => { w.tabs = []; w.kills = '6 all\n3 7 /app/herdr.service\n' }, 'T8QS1Y/review'],
    ['its ticket is with a person', w => { w.tabs = [{ tab_id: 'w1:t9', label: 'T8QS1Y/worker', agent_status: '-' }]; w.tickets = [{ handle: 'T8QS1Y', title: 'x', status: 'signoff', updated_at: T0 }] }],
    ['Herdr did not answer', w => { w.tabsFail = 'herdr: timed out'; w.kills = '6 all\n3 7 /app/herdr.service\n' }],
    ['closed while a run went over a limit of its own', w => { w.tabs = []; w.kills = '6 all\n2 7 /app/herdr.service\n' }],
    ['a chat a person closed', w => { w.tabs = [{ tab_id: 'w1:t9', label: 'T8QS1Y/explain', agent_status: '-' }] }, 'T8QS1Y/explain'],
  ]
  for (const [name, happens, label] of unremarkable) {
    test(`no word of an agent that ended: ${name}`, async ($, on) => {
      const w = world(on, { herdr: true })
      atWork(w, label)
      await startSession($)
      await w.clock.advance(60_000)
      happens(w)
      for (let i = 0; i < 4; i++) await w.clock.advance(60_000)
      expect(ended(w)).toEqual([])
    })
  }

  test('a held message shows in the frame by ticket, until its pane was read', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    // The band counts a day from the clock beneath; reports carry the wall's.
    w.noRoom = true
    const { text } = await $.command.run({ command: 'cockpit', args: 'report', origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 120 } })
    expect(text).toContain('No agent reports')
    w.noRoom = false
    await $.session.receive({ origin: { kind: 'peer' } as never, text: 'T8QS1Y: testing done. Waiting: bug hunt agent.' })
    expect(w.submitted).toEqual([])
    const ui = await $.ui.render(BAND)
    expect(JSON.stringify(ui)).toContain('Held back:')
    expect(JSON.stringify(ui)).toContain('T8QS1Y 1 (1 by rule)')
    await $.command.run({ command: 'cockpit', args: 'report T8QS1Y', origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 120 } })
    expect(JSON.stringify(await $.ui.render(BAND))).not.toContain('Held back:')
  })

  test('held tickets stay on one line: as many as the width takes, the rest behind a button to the Reports list (DY4JXP)', async ($, on) => {
    // The band counts a day from its own clock, near zero here.
    const held = (n: number) => Array.from({ length: n }, (_, i) => ({ at: new Date(900_000 + i).toISOString(), origin: 'peer', session: 's1', text: `x${i}`, held: true }))
    const w = world(on, { store: Object.fromEntries(['AA11AA', 'BB22BB', 'CC33CC', 'DD44DD'].map(id => [`report:/repo:${id}`, held(3)])) })
    await startSession($)
    for (const [bodyColumns, shown] of [[195, 3], [115, 3], [75, 2], [40, 1]] as const) {
      const ui = await $.ui.mount({ ...BAND, props: { ...BAND.props, bodyColumns } } as never)
      const buttons = (await ui.findAll({ type: 'Button' })).map(b => b.props.label as string)
      const row = [...buttons.filter(l => / by rule/.test(l)), ...buttons.filter(l => /^\+\d+ more$/.test(l))]
      expect(row).toHaveLength(shown + 1)
      expect(row.at(-1)).toBe(`+${4 - shown} more`)
      if (shown > 1) expect('Held back: '.length + row.reduce((n, l) => n + l.length + 4, 0)).toBeLessThanOrEqual(bodyColumns - 4)
      if (shown === 1) await ui.press({ key: 'held-more' })
      await ui.unmount()
    }
    expect(w.opened.at(-1)).toMatchObject({ id: 'cockpit-overview' })
    expect(await (await $.ui.mount(OVERVIEW)).find({ key: 'reports-AA11AA' })).toBeDefined()
  })

  // DWWQMQ: what the rules leave unclear, Haiku reads - once the person's settings say so.
  const UNCLEAR = 'T8QS1Y: the parser reads both forms, step 3 of 5 is done.'
  const filed = (model = 'claude-haiku-5-5', text = 'FILE') => ({ isAnswered: true, text, model, usage: { input_tokens: 1, output_tokens: 1, cache_creation_input_tokens: 0, cache_read_input_tokens: 0 } })
  const switchOn = (w: World) => w.files.set('/home/a/.jaira/settings.json', '{"message-filter":"haiku"}')
  const receive = ($: Test$, text: string) => $.session.receive({ origin: { kind: 'peer' } as never, text }) as Promise<{ consumed?: string }>

  test('an unclear message Haiku files is held back, and says that Haiku did, by the model\'s name', async ($, on) => {
    const w = world(on, { herdr: true })
    switchOn(w)
    w.haiku = () => filed()
    await startSession($)
    expect((await receive($, UNCLEAR)).consumed).toContain('T8QS1Y')
    await receive($, 'T8QS1Y: testing done. Waiting: bug hunt agent.')
    // One request of its own: the alias, the rules, the message, nothing else.
    expect(w.haikuAsked).toHaveLength(1)
    const { model, system, prompt, tools, from, maxTokens, timeoutMs } = w.haikuAsked[0]!
    expect([model, system, prompt, tools, from, maxTokens, timeoutMs]).toEqual(['haiku', HAIKU_RULES, `<message>\n${UNCLEAR}\n</message>`, undefined, undefined, 16, 10_000])
    expect(JSON.stringify(await $.ui.render(BAND))).toContain('T8QS1Y 2 (1 by rule, 1 by Haiku)')
    w.noRoom = true
    const { text } = await $.command.run({ command: 'cockpit', args: 'report T8QS1Y', origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 120 } })
    expect(text).toContain('held back by claude-haiku-5-5')
    expect(text).toContain('held back by rule')
    expect(text).toContain(UNCLEAR)
  })

  const wakes: [string, (prompt: string) => object][] = [
    ['it says WAKE', () => filed(undefined, 'WAKE')],
    ['it is unsure', () => filed(undefined, 'UNSURE')],
    ['it says more than the word', () => filed(undefined, 'FILE, I think')],
    ['it does not answer in time', () => ({ isAnswered: false, reason: 'aborted' })],
    ['there is no network', () => ({ isAnswered: false, reason: 'api-error' })],
    ['the call is refused', () => { throw new Error('blocked model') }],
    ['Haiku 4.5 answered', () => filed('claude-haiku-4-5')],
  ]
  for (const [name, haiku] of wakes) {
    test(`an unclear message wakes the teamlead where ${name}`, async ($, on) => {
      const w = world(on, { herdr: true })
      switchOn(w)
      w.haiku = haiku
      await startSession($)
      expect((await receive($, UNCLEAR)).consumed).toBeUndefined()
      expect(w.haikuAsked).toHaveLength(1)
    })
  }

  test('without the setting nobody is asked, and unclear wakes as before', async ($, on) => {
    const w = world(on, { herdr: true })
    w.haiku = () => filed()
    await startSession($)
    expect((await receive($, UNCLEAR)).consumed).toBeUndefined()
    expect((await receive($, 'T8QS1Y: testing done. Waiting: bug hunt agent.')).consumed).toBeDefined()
    expect(w.haikuAsked).toEqual([])
  })

  test('a message too long for Haiku wakes unasked, whatever stands in its middle', async ($, on) => {
    const w = world(on, { herdr: true })
    switchOn(w)
    w.haiku = () => filed()
    await startSession($)
    const steps = (word: string) => Array.from({ length: 20 }, (_, i) => `${word} ${i}: the parser reads one more form and the notes say which.`).join('\n')
    for (const middle of ['keep the old flag?', 'the work is paused here until Berk has merged VW1WB1 into master', 'the lexer is next']) {
      const text = `T8QS1Y in work.\n${steps('step')}\n${middle}\n${steps('form')}\nThe parser goes on.`
      expect(new TextEncoder().encode(text).length).toBeGreaterThan(MESSAGE_BYTES)
      expect((await receive($, text)).consumed).toBeUndefined()
    }
    expect(w.haikuAsked).toEqual([])
  })

  test('what the rules or the ticket decide is never put to Haiku', async ($, on) => {
    const w = world(on, { herdr: true })
    switchOn(w)
    w.haiku = () => filed()
    await startSession($)
    const about = (id: string) => UNCLEAR.replace('T8QS1Y', id)
    for (const text of ['needs you: start the service for T8QS1Y', 'T8QS1Y: keep the old flag?', 'T8QS1Y: go test failed in core/move.', about('K7P2QX'), about('MG677R')]) {
      expect((await receive($, text)).consumed).toBeUndefined()
    }
    expect(w.haikuAsked).toEqual([])
  })

  test('a message that waited for Haiku stays behind one that came after it', async ($, on) => {
    const w = world(on, { herdr: true })
    switchOn(w)
    let answer: (() => void) | undefined
    w.haiku = async () => {
      await new Promise<void>(go => (answer = go))
      return filed()
    }
    await startSession($)
    const slow = receive($, UNCLEAR)
    for (let i = 0; i < 20 && answer === undefined; i++) await w.clock.settle()
    const came = Date.now()
    while (Date.now() <= came) {}
    await receive($, 'T8QS1Y: testing done. Waiting: bug hunt agent.')
    answer!()
    await slow
    w.noRoom = true
    const { text } = await $.command.run({ command: 'cockpit', args: 'report T8QS1Y', origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 120 } })
    expect(text!.indexOf('testing done')).toBeLessThan(text!.indexOf('step 3 of 5'))
  })

  test('two messages at once are each judged by their own answer', async ($, on) => {
    const w = world(on, { herdr: true })
    switchOn(w)
    const answers: (() => void)[] = []
    w.haiku = async prompt => {
      await new Promise<void>(go => answers.push(go))
      return filed(undefined, prompt.includes('step 3') ? 'FILE' : 'WAKE')
    }
    await startSession($)
    const both = [receive($, UNCLEAR), receive($, 'T8QS1Y: the parser reads both forms, step 4 of 5 is done.')]
    for (let i = 0; i < 20 && answers.length < 2; i++) await w.clock.settle()
    expect(answers).toHaveLength(2)
    answers[1]!()
    answers[0]!()
    const [first, second] = await Promise.all(both)
    expect(first!.consumed).toBeDefined()
    expect(second!.consumed).toBeUndefined()
  })

  test('a tab spawn.sh opened runs no reap.sh, though its role line comes only after the start', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    await w.clock.advance(30_000)
    await $.prompt.submit({ text: '/jaira-worker MG677R --parent jaira-4c', origin: { kind: 'composer' }, wait: false })
    await w.clock.advance(11 * 60_000)
    expect(ran(w, 'bash', '/repo/.claude/skills/jaira-dispatcher/scripts/reap.sh')).toEqual([])
  })

  test('a session that carries a ticket runs no reap.sh', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'carrying:abcdef12': { ticket: 'MG677R', role: 'worker', lane: '' } } })
    await startSession($)
    await w.clock.advance(11 * 60_000)
    expect(ran(w, 'bash', '/repo/.claude/skills/jaira-dispatcher/scripts/reap.sh')).toEqual([])
  })

  test('without Herdr the cockpit runs no reap.sh: it would keep everything', async ($, on) => {
    const w = world(on)
    await startSession($)
    await w.clock.advance(60_000)
    expect(ran(w, 'bash', '/repo/.claude/skills/jaira-dispatcher/scripts/reap.sh')).toEqual([])
  })

  test('without Herdr, Explain asks this session for a subagent that writes the explain note', async ($, on) => {
    const w = world(on)
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressExplain($, ui, 'MG677R', w)
    expect(ran(w, 'bash')).toEqual([])
    expect(w.opened).toEqual([])
    expect(w.toasts).toContain('MG677R: a subagent of this session explains the finding; read it under Read explanation')
    expect(w.submitted).toHaveLength(1)
    const asked = w.submitted[0]!
    expect(asked).toContain('start one subagent (Agent tool)')
    // In the ticket's worktree, and in the shape the cockpit reads back.
    expect(asked).toContain("jaira -C '/.worktrees/repo-mg677r' note MG677R \"explain: ")
    expect(asked).toContain('Status: DoD ')
    expect(asked).toContain('Recommendation: ')
    // a ticket reviewed before jaira kept the copy has an empty verdict_gaps: its notes stay in review-gaps
    expect(asked).toContain('Where review.verdict_gaps is not empty and differs from review.gaps')
    // the hunt's note has scrolled out of the four newest notes by then: the brief says whether it covers the code
    expect(asked).toContain("bughunt on HEAD ends in the brief's bughunt.state word as it stands")
    // the format line and the status sentence name all four words, so unknown is never written as fail
    expect(asked).toContain('bughunt on HEAD ok|fail|unknown|skipped')
    expect(asked).not.toContain('each check ends in ok or fail')
    for (const cls of ['[blocker]', '[small edge]', '[known limit]', '[not this ticket]']) expect(asked).toContain(cls)
    expect(asked).toContain('[give back]')
    // Nothing reads as "this must be changed" by its shape alone.
    expect(asked).not.toContain('Warum:')
    expect(asked).toContain('can be accepted as it is')
  })

  test('without Herdr, Discuss talks the question through in this chat', async ($, on) => {
    const w = world(on)
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await ui.press({ key: 'discuss-K7P2QX' })
    expect(ran(w, 'bash')).toEqual([])
    expect(w.opened).toEqual([])
    expect(w.toasts).toContain('K7P2QX: the open question is talked through in this chat')
    expect(w.submitted).toHaveLength(1)
    const asked = w.submitted[0]!
    expect(asked).toContain('waits for a decision of mine')
    expect(asked).toContain("note K7P2QX \"decision: <decision>\"")
    expect(asked).toContain('set K7P2QX question=')
    expect(asked).toContain('move K7P2QX --to in-progress (')
    expect(asked).not.toContain('subagent')
  })

  test('without Herdr, a double click on Explain or Discuss sends one request', async ($, on) => {
    const w = world(on)
    await startSession($)
    const ui = await $.ui.mount(BAND)
    // A person's double click: the second press a moment after the first
    // has long returned.
    await ui.press({ key: 'discuss-K7P2QX' })
    await w.clock.advance(300)
    await ui.press({ key: 'discuss-K7P2QX' })
    expect(w.submitted).toHaveLength(1)
    await pressExplain($, ui, 'MG677R', w)
    await w.clock.advance(300)
    await pressExplain($, ui, 'MG677R', w)
    expect(w.submitted).toHaveLength(2)
    // Pressed again after the lock, it is asked again; a held request's lock
    // running out is no step still at work (N5ZZP6): nothing is said.
    await w.clock.advance(20_000)
    await w.clock.settle()
    expect(w.toasts.filter(x => x.includes('still at work'))).toEqual([])
    await pressExplain($, ui, 'MG677R', w)
    expect(w.submitted).toHaveLength(3)
  })

  test('with Herdr but no spawn.sh, Explain says spawn.sh is missing', async ($, on) => {
    const w = world(on, { herdr: true, spawn: false })
    await startSession($)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    expect(w.submitted).toEqual([])
    const pane = await $.ui.mount(MESSAGE('Explain MG677R failed'))
    expect(await pane.find({ type: 'Text', text: /spawn\.sh.*jaira roles install/ })).toBeDefined()
  })

  test('on native Windows, spawn.sh is found under USERPROFILE and started by Git Bash', async ($, on) => {
    // Native Windows has no HOME; an empty one stands for it here. The test
    // engine takes absolute POSIX paths only, so USERPROFILE has no drive
    // letter — its backslashes are what is turned around.
    const home = '/Users/a/.claude/skills/jaira-dispatcher/scripts/spawn.sh'
    const env = { OS: 'Windows_NT', HOME: '', USERPROFILE: '\\Users\\a', HERDR_ENV: '1', HERDR_BIN_PATH: 'herdr' }
    const w = world(on, { herdr: true, spawn: false, env })
    w.files.set(home, '')
    await startSession($)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    expect(ran(w, 'C:/Program Files/Git/bin/bash.exe', home)).toEqual([['C:/Program Files/Git/bin/bash.exe', home, '--no-worktree', 'mg677r', 'MG677R', 'explain', '/.worktrees/repo-mg677r', '@/.worktrees/repo-mg677r']])
  })

  test('on native Windows, CLAUDE_CODE_GIT_BASH_PATH names the bash', async ($, on) => {
    const env = { OS: 'Windows_NT', HOME: '/repo', HERDR_ENV: '1', CLAUDE_CODE_GIT_BASH_PATH: 'D:\\Git\\bin\\bash.exe' }
    const w = world(on, { herdr: true, env })
    await startSession($)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    expect(ran(w, 'D:\\Git\\bin\\bash.exe', SPAWN)).toHaveLength(1)
    expect(ran(w, 'git', '--exec-path')).toEqual([])
  })

  test('what the Explain chat wrote onto the ticket is read in the cockpit', async ($, on) => {
    const w = world(on)
    w.warns = true
    w.bodies.MG677R = [
      '## Progress',
      '',
      '- **2026-10-12 14:00 · Alex** — explain: an old one',
      '- **2026-10-12 15:00 · Alex** — explain: The key leaves out the branch.',
      'Two branches share one cache entry.',
      '- **2026-10-12 15:05 · Alex** — something else',
    ].join('\n')
    await startSession($)
    const ui = await $.ui.mount(BAND)
    // No explanation on K7P2QX: no button there.
    expect(await ui.find({ key: 'read-K7P2QX' })).toBeUndefined()
    await ui.press({ key: 'read-MG677R' })
    expect(w.opened).toEqual([{ id: 'cockpit-explanation', title: 'Explanation of MG677R', focus: true }])
    // Written before the shape was asked for: shown whole, as it always was,
    // and still answerable in words of one's own.
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    expect(await pane.find({ type: 'Text', text: 'The key leaves out the branch.\nTwo branches share one cache entry.' })).toBeDefined()
    expect(await pane.find({ key: 'pick-MG677R-own' })).toBeDefined()
    expect((await pane.find({ key: 'pick-MG677R-own' }))?.props.autoFocus).toBe(true)
  })

  const SHAPED = [
    '## Progress',
    '',
    '- **2026-10-12 15:00 · Alex** — explain: The cache key leaves out the branch.',
    'Warum: two branches then share one entry and read each other\'s results.',
    'a) add the branch to the key',
    'b) accept it as it is',
    'c) clear the cache on checkout, and on every pull too, so that no branch ever reads an entry another branch wrote before it',
    'Empfehlung: a - smallest change, no stale reads',
  ].join('\n')

  // The same as the Explain chat now writes it: numbered, and with what
  // picking each option does.
  const MARKED = SHAPED
    .replace('a) add the branch to the key', '1) add the branch to the key [give back]')
    .replace('b) accept it as it is', '2) accept it as it is [accept]')
    .replace('c) clear the cache', '3) clear the cache')
    .replace('Empfehlung: a', 'Empfehlung: 1')

  const CLASSED = [
    '## Progress',
    '',
    '- **2026-11-20 18:00 · Alex** — explain: Status: DoD 7/7 ok | tests ok | blockers ok | bughunt on HEAD fail',
    '[small edge] the export test covers 1MB, not 40MB',
    '[known limit] Windows paths longer than 260 characters are not read',
    '[not this ticket] the stale comment in load.go belongs to K7Q2MX',
    'Status of a thing in prose, no checks here',
    '1) accept it as it is [accept]',
    '2) close the small edge first [give back]',
    'Recommendation: 1 - no note is a blocker, it can be accepted as it is',
  ].join('\n')

  test('a classed explanation shows its checks, coloured class marks and the recommendation apart', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = CLASSED
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    // A tick or a cross per check, in the theme's colours.
    const all = await pane.findAll({ type: 'Text' })
    expect(all.filter(x => x.text === '✓ ' && x.props.color === 'success')).toHaveLength(3)
    expect(all.filter(x => x.text === '✗ ' && x.props.color === 'error')).toHaveLength(1)
    expect(await pane.find({ type: 'Text', text: 'bughunt on HEAD' })).toBeDefined()
    // Only the marks coloured; the note text plain beside them.
    expect(all.some(x => x.text === '[small edge]' && x.props.color === 'warning')).toBe(true)
    expect(all.some(x => x.text === '[known limit]' && x.props.dimColor === true)).toBe(true)
    expect(all.some(x => x.text === '[not this ticket]' && x.props.color === 'suggestion')).toBe(true)
    expect(await pane.find({ type: 'Text', text: /the export test covers 1MB, not 40MB$/ })).toBeDefined()
    // A line in neither shape stays as written.
    expect(await pane.find({ type: 'Text', text: 'Status of a thing in prose, no checks here' })).toBeDefined()
    // The recommendation bold, in a colour of its own; the option it names chosen.
    expect(all.some(x => x.text === 'Recommendation: 1 - no note is a blocker, it can be accepted as it is' && x.props.bold === true && x.props.color === 'claude')).toBe(true)
    expect((await pane.find({ key: 'pick-MG677R-1' }))?.props.autoFocus).toBe(true)
  })

  test('a hunt skipped on purpose is drawn without a cross', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = CLASSED.replace('bughunt on HEAD fail', 'bughunt on HEAD skipped')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    expect(await pane.find({ type: 'Text', text: /bughunt on HEAD skipped/ })).toBeDefined()
    const all = await pane.findAll({ type: 'Text' })
    expect(all.filter(x => x.text === '✗ ')).toHaveLength(0)
    expect(all.filter(x => x.text === '✓ ')).toHaveLength(3)
  })

  test('a hunt nobody can judge is a dim question mark, not a cross', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = CLASSED.replace('bughunt on HEAD fail', 'bughunt on HEAD unknown')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    const all = await pane.findAll({ type: 'Text' })
    expect(all.some(x => x.text === '? ' && x.props.dimColor === true)).toBe(true)
    expect(all.filter(x => x.text === '✗ ')).toHaveLength(0)
    expect(await pane.find({ type: 'Text', text: 'bughunt on HEAD' })).toBeDefined()
  })

  test('a blocker mark is red', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = CLASSED.replace('[small edge]', '[blocker]')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    expect((await pane.findAll({ type: 'Text' })).some(x => x.text === '[blocker]' && x.props.color === 'error')).toBe(true)
  })

  test('a class mark in markdown emphasis is still a class mark', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = CLASSED.replace('[small edge]', '**[blocker]**')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    expect((await pane.findAll({ type: 'Text' })).some(x => x.text === '[blocker]' && x.props.color === 'error')).toBe(true)
  })

  test('a shaped explanation reads as paragraphs and one line per option, the recommended one chosen', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = SHAPED
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    const texts = (await pane.findAll({ type: 'Text' })).map(x => x.text)
    expect(texts).toEqual(expect.arrayContaining([
      'The cache key leaves out the branch.',
      "Warum: two branches then share one entry and read each other's results.",
      'Empfehlung: a - smallest change, no stale reads',
    ]))
    // Every option is a row of its own to pick, carrying its whole text in
    // a wrapping Text — never a one-line label the surface cuts — with its
    // digit as the key that picks it; the recommended one has the focus.
    const LONG = 'clear the cache on checkout, and on every pull too, so that no branch ever reads an entry another branch wrote before it'
    for (const [k, text] of [['a', 'add the branch to the key (recommended)'], ['b', 'accept it as it is'], ['c', LONG]] as const) {
      const row = await pane.find({ key: `pick-MG677R-${k}` })
      // Its digit is its place, the key that picks it, drawn by the engine.
      expect(row?.props.hotkey).toBe(String('abc'.indexOf(k) + 1))
      expect(row?.text).toBe(text)
      // A surface that draws no children draws the label: the whole option too.
      // The engine puts the digit before the label itself: the label is the
      // option alone, or a surface without children would draw '1: 1: …'.
      expect(row?.props.label).toBe(text)
      expect((await pane.find({ type: 'Text', text }))?.props.wrap).toBe('wrap')
    }
    expect((await pane.find({ key: 'pick-MG677R-a' }))?.props.autoFocus).toBe(true)
    expect((await pane.find({ key: 'pick-MG677R-b' }))?.props.autoFocus).toBeUndefined()
    expect((await pane.find({ key: 'pick-MG677R-own' }))?.text).toBe('Own answer…')
    expect((await pane.find({ key: 'pick-MG677R-own' }))?.props.hotkey).toBe('4')
  })

  test('an option that is neither step goes onto the ticket as a decision and to the teamlead\'s conversation', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = SHAPED
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    await (await $.ui.mount(EXPLANATION('Explanation of MG677R'))).press({ key: 'pick-MG677R-b' })
    expect(ran(w, 'jaira', 'note')).toEqual([['jaira', 'note', 'MG677R', 'decision: b) accept it as it is', '@/.worktrees/repo-mg677r']])
    expect(w.closed).toEqual(['cockpit-explanation'])
    // No mark: nothing moves, and the conversation the band sits in hears it.
    expect(ran(w, 'jaira', 'move')).toEqual([])
    expect(w.submitted).toEqual(['jaira-cockpit: MG677R: b) accept it as it is (Person, Cockpit) - decided in the explanation pane, noted on the ticket, not acted on'])
    const band = await $.ui.mount(BAND)
    expect(await band.find({ type: 'Text', text: /MG677R \| decided/ })).toBeDefined()
    await band.press({ key: 'decision-MG677R' })
    expect(await (await $.ui.mount(MESSAGE('Decision on MG677R'))).find({ type: 'Text', text: 'b) accept it as it is' })).toBeDefined()
  })

  test('an own answer is typed in a pane that takes the keyboard and gives the work back with it as the reason', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = SHAPED
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    await (await $.ui.mount(EXPLANATION('Explanation of MG677R'))).press({ key: 'pick-MG677R-own' })
    expect(w.closed).toEqual(['cockpit-explanation'])
    expect(w.opened.at(-1)).toEqual({ id: 'cockpit-answer', title: 'Answer on MG677R', focus: true })
    const pane = await $.ui.mount(ANSWER('Answer on MG677R'))
    expect((await pane.find({ key: 'answer-MG677R' }))?.props.autoFocus).toBe(true)
    // Enter on an empty field notes nothing and keeps the pane open.
    await pane.input({ key: 'answer-MG677R', text: '  ' })
    expect(ran(w, 'jaira', 'note')).toEqual([])
    await pane.input({ key: 'answer-MG677R', text: 'key by branch and commit' })
    const notes = ran(w, 'jaira', 'note').map(r => r[3])
    expect(notes.slice(0, 2)).toEqual(['decision: key by branch and commit', 'Given back from signoff: key by branch and commit'])
    expect(ran(w, 'jaira', 'move', 'MG677R')[0]?.slice(0, 5)).toEqual(['jaira', 'move', 'MG677R', '--to', 'in-progress'])
    expect(w.closed).toEqual(['cockpit-explanation', 'cockpit-answer'])
  })

  test('an option marked [give back] gives the work back with it as the reason, without a second press', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = MARKED
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    // The mark is read, and drawn in the colour of the band's button for that
    // step; the recommendation highlighted; the option's own words neutral.
    expect((await pane.find({ key: 'pick-MG677R-1' }))?.text).toBe('add the branch to the key [give back] (recommended)')
    const colours = new Map((await pane.findAll({ type: 'Text' })).map(x => [x.text, x.props.color]))
    expect(colours.get(' [give back]')).toBe('error')
    expect(colours.get(' [accept]')).toBe('success')
    expect(colours.get(' (recommended)')).toBe('suggestion')
    expect(colours.get('add the branch to the key [give back] (recommended)')).toBeUndefined()
    expect((await pane.find({ key: 'pick-MG677R-1' }))?.props.autoFocus).toBe(true)
    await pane.press({ key: 'pick-MG677R-1' })
    expect(ran(w, 'jaira', 'note').map(r => r[3]).slice(0, 2)).toEqual(['decision: 1) add the branch to the key', 'Given back from signoff: 1) add the branch to the key'])
    expect(ran(w, 'jaira', 'move', 'MG677R')[0]?.slice(0, 5)).toEqual(['jaira', 'move', 'MG677R', '--to', 'in-progress'])
    // The decision itself is not sent: only the line every Give back hands this session.
    expect(w.submitted).toEqual(["jaira-cockpit: MG677R given back: 1) add the branch to the key, worker none: no Herdr in this session (Person, Cockpit; signoff -> in-progress)"])
  })

  test('an option marked [accept] accepts the ticket as the band\'s Accept does', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = MARKED
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    await (await $.ui.mount(EXPLANATION('Explanation of MG677R'))).press({ key: 'pick-MG677R-2' })
    expect(ran(w, 'jaira', 'note').map(r => r[3])).toEqual(['decision: 2) accept it as it is', 'cockpit: accepted by the person, signoff -> done'])
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toHaveLength(1)
    expect(w.submitted).toEqual([])
    expect(inPassing(w)).toEqual(['jaira-cockpit: MG677R: accepted, signoff -> done (Person, Cockpit)'])
  })

  // M5JSE9: mid-board the decision answers the question: it is cleared before
  // the move, so review does not inherit it.
  test('an option marked [accept] on a ticket waiting on a question clears the question and moves it one lane on', async ($, on) => {
    const w = world(on)
    w.bodies.K7P2QX = MARKED
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-K7P2QX' })
    await (await $.ui.mount(EXPLANATION('Explanation of K7P2QX'))).press({ key: 'pick-K7P2QX-2' })
    expect(ran(w, 'jaira', 'set', 'K7P2QX', 'question=')).toHaveLength(1)
    expect(ran(w, 'jaira', 'move', 'K7P2QX', '--to', 'review', '--force')).toHaveLength(1)
  })

  test('an option marked [accept] on a ticket that moved on meanwhile moves nothing', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = MARKED
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    w.tickets = [{ ...SIGNOFF, status: 'review' }, HUMAN]
    await pane.press({ key: 'pick-MG677R-2' })
    expect(ran(w, 'jaira', 'move')).toEqual([])
  })

  test('after a restart an answered explanation is read with its decision, not offered again; a newer one is open', async ($, on) => {
    const w = world(on)
    // Answered in an earlier session: the decision stands after the explanation.
    w.bodies.MG677R = SHAPED + '\n- **2026-10-12 15:02 · Alex** — decision: c) clear the cache on checkout\n'
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    let pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    expect(await pane.find({ key: 'pick-MG677R-a' })).toBeUndefined()
    expect(await pane.find({ type: 'Text', text: 'Decided: c) clear the cache on checkout' })).toBeDefined()
    // A newer explanation, a new round's finding, is open again.
    await pane.unmount()
    w.bodies.MG677R += '- **2026-10-12 16:00 · Alex** — explain: A new finding.\na) fix it [give back]\n'
    await w.clock.advance(60_000)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    expect(await pane.find({ key: 'pick-MG677R-a' })).toBeDefined()
    expect(await pane.find({ type: 'Text', text: /^Decided:/ })).toBeUndefined()
  })

  test('a choice made in this session is not offered again before the notes are next read', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = SHAPED
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const first = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    await first.press({ key: 'pick-MG677R-b' })
    await first.unmount()
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    expect(await pane.find({ key: 'pick-MG677R-a' })).toBeUndefined()
    expect(await pane.find({ type: 'Text', text: 'Decided: b) accept it as it is' })).toBeDefined()
  })

  test('a verdict of an earlier round keeps its Explain and says the ticket changed since', async ($, on) => {
    const w = world(on)
    const reserved = 'approve, but the cache key ignores the branch'
    w.tickets = [
      { ...SIGNOFF, handle: 'OLD123', round: 2, review_round: 1, review: { verdict: reserved, gaps: '' } },
      { ...SIGNOFF, handle: 'NEW456', round: 2, review_round: 2, review: { verdict: reserved, gaps: '' } },
      // Review sent it back with a blocker, the teamlead moved it on past a
      // new review: the person must not get it silent.
      { ...SIGNOFF, handle: 'BLK789', round: 8, review_round: 7, review: { verdict: 'Zurueck an in-progress: ein Blocker', gaps: 'blocker: the export drops the last row' } },
    ]
    await startSession($)
    const band = await $.ui.mount(BAND)
    for (const id of ['OLD123', 'NEW456', 'BLK789']) expect(await band.find({ key: `acceptance-${id}` })).toBeDefined()
    // The row marks it; the Acceptance pane says it whole.
    expect(await band.find({ type: 'Text', text: /OLD123 \| signoff \| .*review of pass 1/ })).toBeDefined()
    expect(await band.find({ type: 'Text', text: /BLK789 \| signoff \| .*review of pass 7/ })).toBeDefined()
    expect(await band.find({ type: 'Text', text: /review of pass 2/ })).toBeUndefined()
    expect(await (await verdictOf($, band, 'OLD123')).find({ type: 'Text', text: /review of pass 1, changed since/ })).toBeDefined()
    expect(await (await verdictOf($, band, 'NEW456')).find({ type: 'Text', text: /changed since/ })).toBeUndefined()
  })

  test('a later round\'s optimize gaps are no review notes under the row', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { ...HUMAN, handle: 'OPT123', question: '', round: 2, review_round: 1, review: { verdict: 'approve', gaps: 'removed the unused helper\nnote: inlined the close element' } },
      { ...SIGNOFF, handle: 'CUR456', round: 2, review_round: 2, review: { verdict: 'approve', gaps: 'note: a test is missing' } },
    ]
    await startSession($)
    const band = await $.ui.mount(BAND)
    expect(await (await verdictOf($, band, 'OPT123')).find({ type: 'Text', text: /removed the unused helper|inlined the close element/ })).toBeUndefined()
    expect(await (await verdictOf($, band, 'CUR456')).find({ type: 'Text', text: /🟡 note: a test is missing/ })).toBeDefined()
  })

  test('a verdict of an earlier round lists the review\'s own notes, kept beside it, not optimize\'s', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { ...HUMAN, handle: 'OLD123', question: '', round: 3, review_round: 2, review: { verdict: 'approve', gaps: 'removed the unused helper', verdict_gaps: 'note: the export test covers 1MB, not 40MB' } },
      { ...SIGNOFF, handle: 'BLK456', round: 2, review_round: 1, review: { verdict: 'approve', gaps: 'none', verdict_gaps: 'blocker: DoD 2 - an empty export writes a header' } },
    ]
    await startSession($)
    const band = await $.ui.mount(BAND)
    const old = await verdictOf($, band, 'OLD123')
    expect(await old.find({ type: 'Text', text: /🟡 note: the export test covers 1MB/ })).toBeDefined()
    expect(await old.find({ type: 'Text', text: /removed the unused helper/ })).toBeUndefined()
    expect(await (await verdictOf($, band, 'BLK456')).find({ type: 'Text', text: /🔴 blocker: DoD 2 - an empty export writes a header/ })).toBeDefined()
  })

  test('an earlier-round verdict without a kept copy reads no blocker out of a later lane\'s gaps', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, handle: 'OPB123', round: 3, review_round: 2, review: { verdict: 'approve', gaps: 'blocker: removed the unused helper' } }]
    await startSession($)
    const band = await $.ui.mount(BAND)
    expect(await band.find({ key: 'explain-OPB123' })).toBeUndefined()
    expect(await band.find({ type: 'Text', text: /removed the unused helper/ })).toBeUndefined()
  })

  test('an explanation stays readable once its verdict is an earlier round\'s', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, round: 2, review_round: 1, review: { verdict: 'approve, but the cache key ignores the branch', gaps: 'note: a test is missing' } }]
    w.bodies.MG677R = SHAPED + '\n- **2026-10-12 15:02 · Alex** — decision: c) clear the cache on checkout\n'
    await startSession($)
    const band = await $.ui.mount(BAND)
    await band.press({ key: 'read-MG677R' })
    const pane = await $.ui.mount(EXPLANATION('Explanation of MG677R'))
    expect(await pane.find({ type: 'Text', text: 'Decided: c) clear the cache on checkout' })).toBeDefined()
  })

  test('the row counts blockers and notes; the Acceptance pane lists each with its mark', async ($, on) => {
    const w = world(on)
    const verdict = 'The diff meets all five DoD items and the tests prove each one (87 pass).'
    w.tickets = [
      // A blocker line, however the list is marked.
      { ...SIGNOFF, handle: 'BL0CK1', review: { verdict, gaps: 'blocker: DoD 2 - an empty export still writes a header\nnote: the export test covers 1MB, not 40MB' } },
      { ...SIGNOFF, handle: 'BL0CK2', review: { verdict, gaps: '1. Blocker: a crash on an empty file' } },
      { ...SIGNOFF, handle: 'BL0CK3', review: { verdict, gaps: '- blocker: data loss on CRLF\r\n- note: a comment is stale' } },
      // ... and however it is emphasised in markdown.
      { ...SIGNOFF, handle: 'BL0CK4', review: { verdict, gaps: '**blocker:** a crash on an empty file' } },
      { ...SIGNOFF, handle: 'BL0CK5', review: { verdict, gaps: '- **Blocker**: data loss on CRLF' } },
      { ...SIGNOFF, handle: 'BL0CK6', review: { verdict, gaps: '`blocker`: the gate is skipped' } },
      // A reservation in the verdict, notes beside it.
      { ...SIGNOFF, handle: 'RESRV1', review: { verdict: 'approve, but the cache key ignores the branch', gaps: 'note: a test is missing' } },
      // Notes only: listed, no Explain.
      { ...SIGNOFF, handle: 'NOTES1', review: { verdict, gaps: 'note: the export test covers 1MB, not 40MB\nnote: pre-existing: load.go:41 accepts an empty file' } },
      { ...SIGNOFF, handle: 'NOTES2', review: { verdict, gaps: '1. Minor: the note after a successful move is fire-and-forget.' } },
      { ...SIGNOFF, handle: 'NOTES3', review: { verdict, gaps: '**note:** the blocker: rule reads fine' } },
      // Nothing found, said in many ways.
      { ...SIGNOFF, handle: 'AB12CD', review: { verdict, gaps: 'none' } },
      { ...SIGNOFF, handle: 'EF34GH', review: { verdict: 'approve', gaps: '' } },
      { ...SIGNOFF, handle: 'GH56JK', review: { verdict, gaps: 'none — the docs could say more' } },
      { ...SIGNOFF, handle: 'MN12PQ', review: { verdict, gaps: 'keine Lücken' } },
      { ...SIGNOFF, handle: 'PQ34RS', review: { verdict, gaps: 'No gaps found.' } },
      // Not reviewed yet: a blocker-looking line of the optimize lane is no review's.
      { ...HUMAN, handle: 'LM90NP', question: '', review: { verdict: '', gaps: 'blocker: inlined the single-use close element' } },
      { ...HUMAN, handle: 'LM91NP', question: '', review: { verdict: '', gaps: 'inlined the single-use close element' } },
    ]
    await startSession($)
    const band = await $.ui.mount(BAND)
    await band.press({ key: 'more' })
    const open = await $.ui.mount(BAND)
    // The row counts them; the notes themselves stand in the Acceptance pane.
    expect(await open.find({ text: /export test covers/ })).toBeUndefined()
    expect(await open.find({ type: 'Text', text: /NOTES1 \| signoff \| .*0 blockers \| 2 notes/ })).toBeDefined()
    expect(await open.find({ type: 'Text', text: /BL0CK3 \| signoff \| .*1 blocker \| 1 note $/ })).toBeDefined()
    expect(await open.find({ type: 'Text', text: /AB12CD \| signoff \| .*0 blockers \| 0 notes/ })).toBeDefined()
    const notes1 = await verdictOf($, open, 'NOTES1')
    expect(await notes1.find({ type: 'Text', text: /🟡 note: the export test covers 1MB, not 40MB/ })).toBeDefined()
    expect(await notes1.find({ type: 'Text', text: /🔵 note: pre-existing: load\.go:41/ })).toBeDefined()
    expect(await (await verdictOf($, open, 'NOTES2')).find({ type: 'Text', text: /🟡 Minor: the note after a successful move/ })).toBeDefined()
    const block3 = await verdictOf($, open, 'BL0CK3')
    expect(await block3.find({ type: 'Text', text: /🟡 note: a comment is stale/ })).toBeDefined()
    // A blocker is listed as one, not as a note, and 'none' is no finding.
    expect(await block3.find({ type: 'Text', text: /🔴 blocker: data loss on CRLF/ })).toBeDefined()
    expect(await block3.find({ type: 'Text', text: /🟡 blocker:/i })).toBeUndefined()
    expect(await (await verdictOf($, open, 'AB12CD')).find({ type: 'Text', text: /none/ })).toBeUndefined()
    expect(await open.find({ key: 'verdict-LM91NP' })).toBeUndefined()
  })

  test('the whole review verdict is read in the Acceptance pane, with no explanation on the ticket', async ($, on) => {
    const w = world(on)
    const long = 'The diff meets all five DoD items; the one weak spot is the cache key, which leaves out the branch, so two branches share an entry.'
    w.tickets = [{ ...SIGNOFF, review: { verdict: long } }, { ...HUMAN, question: '' }]
    await startSession($)
    const band = await $.ui.mount(BAND)
    expect(await band.find({ key: 'read-MG677R' })).toBeUndefined()
    await band.press({ key: 'acceptance-MG677R' })
    expect(w.opened).toEqual([{ id: 'cockpit-acceptance', title: 'Acceptance of MG677R', focus: true }])
    const pane = await $.ui.mount(ACCEPT('Acceptance of MG677R'))
    const texts = (await pane.findAll({ type: 'Text' })).map(x => x.text)
    expect(texts.some(x => x.endsWith(`review: ${long}`))).toBe(true)
    // It starts with the ticket and its round, then the light, then what the
    // ticket is for. No hunt was read for this ticket: nobody can tell, so
    // yellow.
    expect(texts.find(x => x.startsWith('●'))).toBe('● yellow: bughunt unknown')
    expect(texts.filter(x => !x.startsWith('●') && !x.startsWith('MG677R'))[0]).toBe('cache key')
    expect(texts[0]).toBe('MG677R · round 1')
  })

  test('the Explain tab closes once its explanation is on the ticket, not on an older one', async ($, on) => {
    const w = world(on, { herdr: true })
    // 1_000_000 ms is 1970-01-01 00:16:40 UTC: jaira stamps notes to the minute.
    w.bodies.MG677R = '## Progress\n\n- **1970-01-01 00:10 · Alex** — explain: an older one\n'
    w.tabs = [{ tab_id: 'w1:t4', label: 'MG677R/explain', agent_status: 'working' }]
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressExplain($, ui, 'MG677R', w)
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    w.bodies.MG677R += '- **1970-01-01 00:16 · Alex** — explain: the key leaves out the branch\n'
    // Still answering in its tab: it stays until its turn is over.
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    w.tabs = [{ tab_id: 'w1:t4', label: 'MG677R/explain', agent_status: 'idle' }]
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([['herdr', 'tab', 'close', 'w1:t4', '@/repo']])
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toHaveLength(1)
  })

  test('the Discuss tab closes once the ticket\'s question is answered', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tabs = [{ tab_id: 'w1:t5', label: 'K7P2QX/discuss', agent_status: 'working' }]
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await ui.press({ key: 'discuss-K7P2QX' })
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    w.tickets = [SIGNOFF, { ...HUMAN, question: '' }, WORKING]
    w.tabs = [{ tab_id: 'w1:t5', label: 'K7P2QX/discuss', agent_status: 'done' }]
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([['herdr', 'tab', 'close', 'w1:t5', '@/repo']])
  })

  test('only the person\'s own and nobody\'s tickets get buttons and count; the teammates\' sit in one line of the Overview that opens', async ($, on) => {
    const w = world(on)
    w.me = { identity: 'Alexander Sacharov', aliases: ['Alexander Sacharov', 'alex@example.org'] }
    w.tickets = [
      { ...SIGNOFF, assignee: 'alex@EXAMPLE.org' },
      { ...SIGNOFF, handle: 'AB12CD', assignee: '' },
      { ...SIGNOFF, handle: 'EF34GH', assignee: 'Berk' },
      { ...HUMAN, assignee: 'Carla' },
      WORKING,
    ]
    await startSession($)
    expect(await headLine($)).toBe('0 worker | 0 review | 2 waiting for you | 5h 34%')
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ key: 'acceptance-MG677R' })).toBeDefined()
    expect(await ui.find({ key: 'acceptance-AB12CD' })).toBeDefined()
    expect(await ui.find({ key: 'acceptance-EF34GH' })).toBeUndefined()
    expect(await ui.find({ key: 'discuss-K7P2QX' })).toBeUndefined()
    expect(await drawn($)).not.toContain('Berk')
    await ui.press({ key: 'overview' })
    const open = await $.ui.mount(OVERVIEW)
    expect((await open.find({ key: 'overview-theirs' }))?.props.label).toBe('2 waiting for Berk, Carla')
    expect(await open.find({ type: 'Text', text: /EF34GH/ })).toBeUndefined()
    await open.press({ key: 'overview-theirs' })
    expect(await open.find({ type: 'Text', text: /EF34GH \| signoff \| Berk/ })).toBeDefined()
    // A teammate's ticket: talked through, never accepted or given back from here.
    expect(await open.find({ key: 'discuss-K7P2QX' })).toBeDefined()
    for (const id of ['EF34GH', 'K7P2QX']) {
      expect(await open.find({ key: `acceptance-${id}` })).toBeUndefined()
      expect(await open.find({ key: `back-${id}` })).toBeUndefined()
    }
  })

  test('a Discuss chat on a teammate\'s ticket stays open while it waits for the person', async ($, on) => {
    const w = world(on, { herdr: true })
    w.me = { identity: 'Alexander Sacharov', aliases: ['Alexander Sacharov'] }
    w.tickets = [SIGNOFF, { ...HUMAN, assignee: 'Carla' }, WORKING]
    w.tabs = [{ tab_id: 'w1:t5', label: 'K7P2QX/discuss', agent_status: 'idle' }]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-theirs' })
    await pane.press({ key: 'discuss-K7P2QX' })
    await w.clock.advance(60_000)
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    w.tickets = [SIGNOFF, { ...HUMAN, assignee: 'Carla', question: '' }, WORKING]
    await w.clock.advance(60_000)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([['herdr', 'tab', 'close', 'w1:t5', '@/repo']])
  })

  test('without a word from jaira whoami every waiting ticket counts as the person\'s', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, assignee: 'Berk' }, HUMAN, WORKING]
    await startSession($)
    expect(await headLine($)).toBe('0 worker | 0 review | 2 waiting for you | 5h 34%')
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    expect(await (await $.ui.mount(OVERVIEW)).find({ key: 'overview-theirs' })).toBeUndefined()
  })

  test('a jaira whoami that failed is asked again, one that answered is not', async ($, on) => {
    const w = world(on)
    w.me = { identity: 'Alex', aliases: [] }
    w.whoamiFails = true
    w.tickets = [{ ...SIGNOFF, assignee: 'Berk' }, HUMAN]
    await startSession($)
    expect(await headLine($)).toBe('0 worker | 0 review | 2 waiting for you | 5h 34%')
    w.whoamiFails = false
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    expect((await (await $.ui.mount(OVERVIEW)).find({ key: 'overview-theirs' }))?.props.label).toBe('1 waiting for Berk')
    await w.clock.advance(60_000)
    expect(await headLine($)).toBe('0 worker | 0 review | 1 waiting for you | 5h 34%')
    const asked = ran(w, 'jaira', 'whoami').length
    await w.clock.advance(5 * 60_000)
    expect(ran(w, 'jaira', 'whoami')).toHaveLength(asked)
  })

  test('+N more opens every waiting ticket with its buttons, and show fewer closes them again', async ($, on) => {
    const w = world(on)
    w.tickets = [
      SIGNOFF,
      HUMAN,
      { ...SIGNOFF, handle: 'AB12CD', review: { verdict: 'approve' } },
      { ...SIGNOFF, handle: 'EF34GH', review: { verdict: 'approve' } },
      { ...SIGNOFF, handle: 'GH56JK', review: { verdict: 'approve' } },
    ]
    await startSession($)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ key: 'acceptance-GH56JK' })).toBeUndefined()
    expect((await ui.find({ key: 'more' }))?.props.label).toBe('+2 more')
    await ui.press({ key: 'more' })
    const open = await $.ui.mount(BAND)
    expect(await open.find({ key: 'acceptance-EF34GH' })).toBeDefined()
    expect(await open.find({ key: 'acceptance-GH56JK' })).toBeDefined()
    await open.press({ key: 'fewer' })
    const closed = await $.ui.mount(BAND)
    expect(await closed.find({ key: 'acceptance-GH56JK' })).toBeUndefined()
    expect(await closed.find({ key: 'more' })).toBeDefined()
  })

  test('the band reads top down: head, notice, waiting for you, decisions, the session line - with no blank line between', async ($, on) => {
    const w = world(on, { herdr: true })
    w.me = { identity: 'Alexander Sacharov', aliases: ['Alexander Sacharov'] }
    const BERK = { ...SIGNOFF, handle: 'EF34GH', assignee: 'Berk' }
    // Accept takes MG677R to done; AB12CD still waits in signoff below the notice.
    const MINE = { ...SIGNOFF, handle: 'AB12CD' }
    w.tickets = [SIGNOFF, MINE, HUMAN, WORKING, BERK]
    // Accept's notice stays on the band.
    w.tabs = [{ tab_id: 'w1:t5', label: 'K7P2QX/discuss', agent_status: 'working' }]
    await startSession($)
    // A decision from a Discuss chat, as in the test of its own above.
    await (await $.ui.mount(BAND)).press({ key: 'discuss-K7P2QX' })
    w.bodies.K7P2QX = '## Progress\n\n- **1970-01-01 00:17 · Alex** — decision: a page of its own\n'
    w.tickets = [SIGNOFF, MINE, { ...HUMAN, status: 'in-progress', question: '' }, WORKING, BERK]
    w.tabs = [{ tab_id: 'w1:t5', label: 'K7P2QX/discuss', agent_status: 'idle' }]
    await w.clock.advance(60_000)
    // A notice: what Accept says.
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    w.usage.tokens = 80_000
    await answer($)
    const band = await drawn($)
    expect(band).not.toContain('Berk')
    const boxes = await (await $.ui.mount(BAND)).findAll({ type: 'Box' })
    expect(boxes.filter(b => (b.props as { marginTop?: number }).marginTop !== undefined)).toEqual([])
    const at = ['jaira-cockpit', 'MG677R accepted', 'AB12CD | signoff', 'K7P2QX | decided', 'context 80k'].map(part => band.indexOf(part))
    expect(at.every(i => i >= 0)).toBe(true)
    expect(at).toEqual([...at].sort((a, b) => a - b))
  })

  test('a ticket nobody explained yet offers no explanation to read', async ($, on) => {
    world(on)
    await startSession($)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ key: 'acceptance-MG677R' })).toBeDefined()
    expect(await ui.find({ key: 'read-MG677R' })).toBeUndefined()
  })
})

const forgeAnswer = (a: object) => ({ value: { exitCode: 0, stdout: JSON.stringify(a), stderr: '', isStdoutTruncated: false, isStderrTruncated: false } })

describe('after Accept', () => {
  const press = async ($: Test$, w?: World) => {
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'MG677R', w)
  }
  const prLane = (w: World) => ran(w, 'bash', SPAWN).filter(r => r.includes('pr'))
  const failure = async ($: Test$) => {
    const pane = await $.ui.mount(MESSAGE('Next step after MG677R failed'))
    return (await pane.findAll({ type: 'Text' })).map(x => x.text).join('\n')
  }

  test('a branch ahead of the target without a pull request: the press opens one, by a person, in the ticket\'s worktree', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    await press($, w)
    expect(ran(w, 'git', 'log', '--format=%s')).toEqual([['git', 'log', '--format=%s', 'upstream/main..feat/mg677r', '@/repo']])
    expect(ran(w, 'gh')).toEqual([
      ['gh', 'repo', 'view', 'git@github.com:acme/repo.git', '--json', 'isFork,parent,nameWithOwner,defaultBranchRef', '@/repo'],
      ['gh', 'repo', 'view', 'upstream/repo', '--json', 'isFork,parent,nameWithOwner,defaultBranchRef', '@/repo'],
      ['gh', 'pr', 'list', '--repo', 'upstream/repo', '--head', 'feat/mg677r', '--state', 'all', '--json', 'number', '@/repo'],
    ])
    expect(ran(w, 'bash', SPAWN)).toEqual([['bash', SPAWN, '--no-worktree', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'mg677r', 'MG677R', 'pr', '/.worktrees/repo-mg677r', '@/.worktrees/repo-mg677r']])
    // After the move, never before it: the press accepted first.
    const order = w.ran.map(r => r[1] === SPAWN ? 'spawn' : r.includes('--force') ? 'move' : '').filter(Boolean)
    expect(order).toEqual(['move', 'spawn'])
    expect(w.opened).toEqual([])
  })

  test('a pull request in any state already there: nothing starts, not even with a ticket waiting next, and the press says accepted', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.prs = [{ number: 12 }]
    w.next = ['T8QS1Y', 'AB12CD']
    await press($, w)
    // Which ticket runs next is the teamlead's call, never the button's (X6JHQX).
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(w.opened).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R accepted: done')
  })

  test('nothing ahead of the target: no pull request is asked for, no tab opens, and the press says accepted', async ($, on) => {
    const w = world(on, { herdr: true })
    w.next = ['AB12CD']
    await press($, w)
    expect(ran(w, 'gh', 'pr')).toEqual([])
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R accepted: done')
  })

  test('GitLab, by jaira.forge or by host, asks glab', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 1
    w.forge = 'gitlab'
    await press($, w)
    expect(ran(w, 'glab', 'mr')).toEqual([['glab', 'mr', 'list', '--repo', 'upstream/repo', '--source-branch', 'feat/mg677r', '--all', '-F', 'json', '@/repo']])
    expect(prLane(w)).toHaveLength(1)
  })

  test('GitHub Enterprise behind a user@host:owner/repo remote: gh is asked host/owner/repo every time (XSGWPX)', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 1
    w.forge = 'github'
    w.origin = 'alice@ghe.example.com:acme/repo.git'
    w.remotes = 'origin\talice@ghe.example.com:acme/repo.git (fetch)\nupstream\talice@ghe.example.com:upstream/repo.git (fetch)\n'
    await press($, w)
    expect(ran(w, 'gh')).toEqual([
      ['gh', 'repo', 'view', 'ghe.example.com/acme/repo', '--json', 'isFork,parent,nameWithOwner,defaultBranchRef', '@/repo'],
      ['gh', 'repo', 'view', 'ghe.example.com/upstream/repo', '--json', 'isFork,parent,nameWithOwner,defaultBranchRef', '@/repo'],
      ['gh', 'pr', 'list', '--repo', 'ghe.example.com/upstream/repo', '--head', 'feat/mg677r', '--state', 'all', '--json', 'number', '@/repo'],
    ])
    expect(ran(w, 'git', 'fetch')).toEqual([['git', 'fetch', 'upstream', 'main', '@/repo']])
    expect(prLane(w)).toHaveLength(1)
  })

  // ZK21KT: the remote is a Host of ~/.ssh/config, which gh and glab cannot reach.
  test('origin behind an ssh alias: gh is asked for the address jaira roles forge gives, never the alias', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 1
    w.origin = 'github-jaira:acme/repo.git'
    w.forgeSays = forgeAnswer({ forge: 'github', repo: 'https://github.com/acme/repo', host: '' })
    await press($, w)
    expect(ran(w, 'jaira', 'roles', 'forge')[0]).toEqual(['jaira', 'roles', 'forge', '--json', '@/repo'])
    expect(ran(w, 'gh', 'repo')[0]?.[3]).toBe('https://github.com/acme/repo')
    expect(prLane(w)).toHaveLength(1)
  })

  test('a GitLab of its own behind an ssh alias: glab is given the host with every repository', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 1
    w.forgeSays = forgeAnswer({ forge: 'gitlab', repo: 'https://gitlab.example.com/acme/repo', host: 'gitlab.example.com' })
    await press($, w)
    expect(ran(w, 'glab', 'mr')[0]?.slice(0, 5)).toEqual(['glab', 'mr', 'list', '--repo', 'https://gitlab.example.com/upstream/repo'])
  })

  test('a jaira too old for roles forge prints help and exits 0: said, never taken for no forge', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 1
    w.forgeSays = { value: { exitCode: 0, stdout: 'Roles are the agent prompts that drive a board\n\nUsage:\n  jaira roles [command]\n', stderr: '', isStdoutTruncated: false, isStderrTruncated: false } }
    await press($, w)
    expect(ran(w, 'gh')).toEqual([])
    expect(w.toasts.at(-1)).toContain('jaira self upgrade')
  })

  test('jaira roles forge fails: the pull request stays unchecked, with its words', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 1
    w.forgeSays = { value: { exitCode: 2, stdout: '', stderr: 'jaira: unknown command "forge"', isStdoutTruncated: false, isStderrTruncated: false } }
    await press($, w)
    expect(ran(w, 'gh')).toEqual([])
    expect(w.toasts.at(-1)).toContain('jaira roles forge: jaira: unknown command "forge"')
  })

  test('a worktree removed after done leaves its branch: the branch is found, checked out again beside the repo, and the pull request opens there', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.tickets = [{ ...SIGNOFF, handle: 'ZZ99ZZ' }]
    w.branches = ['feat/zz99zz']
    w.subjects = ['fix(ZZ99ZZ): one']
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'ZZ99ZZ', w)
    // No commit of its own beyond the main checkout's HEAD: Accept looks for
    // no carrier and moves there, as before; only the pull request asks.
    expect(ran(w, 'git', 'branch')).toEqual([['git', 'branch', '--list', '--format=%(refname:short)', '*/zz99zz', '@/repo']])
    expect(ran(w, 'jaira', 'move', 'ZZ99ZZ', '--to', 'done', '--force').map(r => r.at(-1))).toEqual(['@/repo'])
    expect(ran(w, 'git', 'log', '--format=%s')).toEqual([['git', 'log', '--format=%s', 'upstream/main..feat/zz99zz', '@/repo']])
    expect(ran(w, 'git', 'worktree', 'add')).toEqual([['git', 'worktree', 'add', '/.worktrees/repo-zz99zz', 'feat/zz99zz', '@/repo']])
    expect(ran(w, 'bash', SPAWN)).toEqual([['bash', SPAWN, '--no-worktree', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'zz99zz', 'ZZ99ZZ', 'pr', '/.worktrees/repo-zz99zz', '@/.worktrees/repo-zz99zz']])
  })

  test('a branch left behind beside the Herdr review branch of it: the pull request opens from the ticket branch itself', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.tickets = [{ ...SIGNOFF, handle: 'ZZ99ZZ' }]
    w.branches = ['review/task/zz99zz', 'task/zz99zz']
    w.subjects = ['fix(ZZ99ZZ): one']
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'ZZ99ZZ', w)
    expect(ran(w, 'git', 'worktree', 'add')).toEqual([['git', 'worktree', 'add', '/.worktrees/repo-zz99zz', 'task/zz99zz', '@/repo']])
  })

  test('two tickets on one branch: no pull request while the other is not in done, nothing starts, and the press says which one is missing', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 4
    w.subjects = ['feat(MG677R): cache key', 'fix(T8QS1Y): filter', 'feat(T8QS1Y): filter', 'docs: no ticket']
    w.next = ['AB12CD']
    await press($, w)
    expect(ran(w, 'gh', 'pr')).toEqual([])
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R accepted; no pull request for feat/mg677r yet: T8QS1Y not in done')
  })

  test('two tickets on one branch, both in done: the pull request opens; a handle the board no longer lists is filed away and holds nothing up', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 4
    w.tickets = [SIGNOFF, { ...WORKING, status: 'done' }]
    w.subjects = ['feat(MG677R): cache key', 'fix(T8QS1Y): filter', 'chore(OLD123): filed away long ago']
    await press($, w)
    expect(prLane(w)).toHaveLength(1)
  })

  test('a ticket worked on another ticket\'s branch finds that branch by its own commit, the one branch holding it', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.tickets = [{ ...SIGNOFF, handle: 'ZZ99ZZ' }, { ...WORKING, handle: 'MG677R', status: 'done' }]
    w.subjects = ['feat(MG677R): cache key', 'fix(ZZ99ZZ): on the same branch']
    w.branchCommits = [{ sha: 'abc123', subject: 'fix(ZZ99ZZ): on the same branch' }]
    // A main checkout detached mid-rebase lists first and is no branch.
    w.holders = ['(HEAD detached at abc123)', 'master', 'feat/mg677r']
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'ZZ99ZZ', w)
    // Once against the main checkout's HEAD, where Accept moves it, and once
    // against the target, for the pull request.
    expect(ran(w, 'git', 'log', '--branches')).toEqual([
      ['git', 'log', '--branches', '--not', 'HEAD', '--format=%H %s', '@/repo'],
      ['git', 'log', '--branches', '--not', 'upstream/main', '--format=%H %s', '@/repo'],
    ])
    const contains = ['git', 'branch', '--contains', 'abc123', '--format=%(refname:short)', '@/repo']
    expect(ran(w, 'git', 'branch', '--contains')).toEqual([contains, contains])
    // The move runs where its commits are, the other ticket's worktree, not
    // the main checkout, which reaches none of them (VHGWQF).
    expect(ran(w, 'jaira', 'move', 'ZZ99ZZ', '--to', 'done', '--force').map(r => r.at(-1))).toEqual(['@/.worktrees/repo-mg677r'])
    // Its worktree is the other ticket's: the role pushes from there.
    expect(ran(w, 'bash', SPAWN)).toEqual([['bash', SPAWN, '--no-worktree', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'zz99zz', 'ZZ99ZZ', 'pr', '/.worktrees/repo-mg677r', '@/.worktrees/repo-mg677r']])
  })

  // A wip or a branch stacked on the ticket's holds its commit as well: Accept
  // opens no pull request for a guess, and says between which (Alex, QTQW15).
  test('several branches hold its own commit: no pull request, the press names them', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.tickets = [{ ...SIGNOFF, handle: 'ZZ99ZZ' }, { ...WORKING, handle: 'MG677R', status: 'done' }]
    w.branchCommits = [{ sha: 'abc123', subject: 'fix(ZZ99ZZ): on the same branch' }]
    w.holders = ['master', 'feat/mg677r', 'wip']
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'ZZ99ZZ', w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    // Nothing moves, in the main checkout or anywhere: which worktree the
    // move belongs in is a guess, and the press names the candidates (VHGWQF).
    expect(ran(w, 'jaira', 'move', 'ZZ99ZZ', '--to', 'done')).toEqual([])
    expect(ran(w, 'jaira', 'pull', 'ZZ99ZZ')).toEqual([])
    const pane = await $.ui.mount(MESSAGE('Accept ZZ99ZZ failed'))
    expect(await pane.find({ type: 'Text', text: /feat\/mg677r and wip could each carry ZZ99ZZ's commits.*nothing moved - check out the right one and run 'jaira move ZZ99ZZ --to done --force' there/ })).toBeDefined()
  })

  // Branches named after it decide nothing: a merged feat/ and a fix/ kept
  // beside it, while its newest own commit sits on another ticket's branch.
  test('branches named after it do not pick the carrier: the branch holding its commit does', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [{ ...SIGNOFF, handle: 'ZZ99ZZ' }, { ...WORKING, handle: 'MG677R', status: 'done' }]
    w.branches = ['feat/zz99zz', 'fix/zz99zz']
    w.branchCommits = [{ sha: 'abc123', subject: 'fix(ZZ99ZZ): on the other branch' }]
    w.holders = ['feat/mg677r']
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'ZZ99ZZ', w)
    expect(ran(w, 'jaira', 'move', 'ZZ99ZZ', '--to', 'done', '--force').map(r => r.at(-1))).toEqual(['@/.worktrees/repo-mg677r'])
  })

  // Two branches named after it, both merged: the main checkout reaches every
  // commit of its own, so no carrier is asked for and nothing is ambiguous.
  test('branches named after it but nothing of its own beyond HEAD: Accept moves in the main checkout', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [{ ...SIGNOFF, handle: 'ZZ99ZZ' }]
    w.branches = ['feat/zz99zz', 'fix/zz99zz']
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'ZZ99ZZ', w)
    expect(ran(w, 'jaira', 'move', 'ZZ99ZZ', '--to', 'done', '--force').map(r => r.at(-1))).toEqual(['@/repo'])
  })

  test('a ticket named only beside others in a subject has no commit of its own: no branch, no pull request (Alex, QTQW15)', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.tickets = [{ ...SIGNOFF, handle: 'ZZ99ZZ' }, { ...WORKING, handle: 'MG677R', status: 'done' }]
    w.subjects = ['feat(MG677R): cache key', 'chore(MG677R,ZZ99ZZ): both']
    w.branchCommits = [
      { sha: 'wrong1', subject: 'fix(ZZ99ZZX): a longer handle' },
      { sha: 'wrong2', subject: 'docs: mentions (ZZ99ZZ) in passing' },
      { sha: 'abc123', subject: 'chore(MG677R,ZZ99ZZ): both' },
    ]
    w.holders = ['feat/mg677r']
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'ZZ99ZZ', w)
    expect(ran(w, 'git', 'branch', '--contains')).toEqual([])
    expect(ran(w, 'bash', SPAWN)).toEqual([])
  })

  test('the branch search reads subjects only: a merge commit quoting the ticket in its body is passed over', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.tickets = [{ ...SIGNOFF, handle: 'ZZ99ZZ' }, { ...WORKING, handle: 'MG677R', status: 'done' }]
    w.subjects = ['feat(MG677R): cache key', 'fix(ZZ99ZZ): on the same branch']
    w.branchCommits = [
      { sha: 'merge1', subject: "Merge branch 'feat/other' into feat/stack", body: 'fix(ZZ99ZZ): on the same branch' },
      { sha: 'abc123', subject: 'fix(ZZ99ZZ): on the same branch' },
    ]
    w.holders = ['feat/mg677r']
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await pressAccept($, ui, 'ZZ99ZZ', w)
    const contains = ['git', 'branch', '--contains', 'abc123', '--format=%(refname:short)', '@/repo']
    expect(ran(w, 'git', 'branch', '--contains')).toEqual([contains, contains])
  })

  test('in a fork, ahead counts against the parent\'s default branch, fetched first — never the lagging local master', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    await press($, w)
    expect(ran(w, 'git', 'fetch')).toEqual([['git', 'fetch', 'upstream', 'main', '@/repo']])
    const order = w.ran.map(r => r[1] === 'fetch' ? 'fetch' : r[1] === 'log' ? 'log' : '').filter(Boolean)
    // Every log after the fetch: the branch search and the count alike.
    expect(order[0]).toBe('fetch')
    expect(order.slice(1).every(x => x === 'log')).toBe(true)
    expect(ran(w, 'git', 'log', '--format=%s')).toEqual([['git', 'log', '--format=%s', 'upstream/main..feat/mg677r', '@/repo']])
  })

  test('not a fork: the base is origin\'s own default branch', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 1
    w.origin = 'git@github.com:upstream/repo.git'
    w.remotes = 'origin\tgit@github.com:upstream/repo.git (fetch)\n'
    await press($, w)
    expect(ran(w, 'git', 'fetch')).toEqual([['git', 'fetch', 'origin', 'main', '@/repo']])
    expect(ran(w, 'git', 'log', '--format=%s')).toEqual([['git', 'log', '--format=%s', 'origin/main..feat/mg677r', '@/repo']])
  })

  test('a fork without its parent as a remote: nothing is counted, nothing starts, and the press says which remote to add', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.remotes = 'origin\tgit@github.com:acme/repo.git (fetch)\n'
    await press($, w)
    expect(ran(w, 'git', 'log')).toEqual([])
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(w.toasts.at(-1)).toContain('Pull requests go to upstream/repo, and no remote here points at it')
  })

  test('no gh: the pull request goes unchecked, nothing starts, and the press says why', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.prs = null
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(ran(w, 'jaira', 'move', 'MG677R').map(r => r[5])).toEqual(['--dry-run', '--force'])
    expect(w.opened).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R accepted; pull requests not checked (gh repo view: gh: command not found)')
  })

  test('a forge that answers the repository but not the pull requests: nothing starts, and the press says why', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.prListFails = true
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(w.toasts.at(-1)).toContain('pull requests not checked (gh: HTTP 401')
  })

  test('a subject naming several tickets holds the pull request for each of them', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.tickets = [SIGNOFF, WORKING, { ...WORKING, handle: 'AB12CD', status: 'done' }]
    w.subjects = ['feat(MG677R): cache key', 'chore(AB12CD,T8QS1Y): both at once']
    await press($, w)
    expect(prLane(w)).toEqual([])
    expect(w.toasts.at(-1)).toContain('no pull request for feat/mg677r yet: T8QS1Y not in done')
  })

  test('no remote: nothing starts, and the pane says so', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.origin = null
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(await failure($)).toContain('needs an origin on GitHub or GitLab')
  })

  test('.jaira/pr says none and the host names no forge: the press lands on origin through the pr lane, asks no pull request, and says landing', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.origin = 'git@git.example.de:acme/repo.git'
    w.basePr = '# solo\nnone\n'
    await press($, w)
    expect(ran(w, 'gh')).toEqual([])
    expect(ran(w, 'bash', SPAWN)).toEqual([['bash', SPAWN, '--no-worktree', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'mg677r', 'MG677R', 'pr', '/.worktrees/repo-mg677r', '@/.worktrees/repo-mg677r']])
    expect(w.toasts.at(-1)).toContain('MG677R: landing feat/mg677r on the default branch')
    expect(w.toasts.join('\n')).not.toContain('pull request for')
  })

  test('.jaira/pr says none and there is no origin: nothing lands, and the pane says there is nothing to land on', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.origin = null
    w.basePr = 'none\n'
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(await failure($)).toContain('no remote origin to land on')
  })

  test('.jaira/pr says none and the forge does not answer: nothing lands, since whether origin is a fork cannot be told, and the pane says why', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.prs = null
    w.basePr = '\uFEFFnone\r\n'
    await press($, w)
    expect(prLane(w)).toEqual([])
    const why = await failure($)
    expect(why).toContain('Nothing lands from here')
    expect(why).toContain('gh: command not found')
  })

  test('.jaira/pr says none and another ticket on the branch is not in done: nothing lands, and the press says which', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.origin = null
    w.subjects = ['feat(MG677R): cache key', 'fix(T8QS1Y): filter']
    w.basePr = 'none\n'
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R accepted; feat/mg677r does not land yet: T8QS1Y not in done')
  })

  test('.jaira/pr says none only in this checkout, not in the base: the base decides, so it is the pull request path', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.origin = null
    w.files.set('/repo/.jaira/pr', 'none\n')
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(await failure($)).toContain('needs an origin on GitHub or GitLab')
  })

  test('.jaira/pr says none and no forge names the base: it is read from origin\'s default branch, as the gate reads it, not the local one', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 2
    w.origin = 'git@git.example.de:acme/repo.git'
    w.originHead = 'origin/main'
    w.basePr = 'none\n'
    await press($, w)
    expect(ran(w, 'git', 'show')).toEqual([['git', 'show', 'origin/main:.jaira/pr', '@/repo']])
    expect(ran(w, 'git', 'log', '--format=%s')).toEqual([['git', 'log', '--format=%s', 'origin/main..feat/mg677r', '@/repo']])
    expect(prLane(w)).toHaveLength(1)
  })

  test('.jaira/pr with a typo is the pull request path: no forge still says so', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.origin = null
    w.basePr = 'nnone\n'
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(await failure($)).toContain('needs an origin on GitHub or GitLab')
  })

  test('a host neither GitHub nor GitLab: nothing starts, and the pane names the setting that settles it', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.origin = 'git@git.example.de:acme/repo.git'
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(await failure($)).toContain('git config jaira.forge')
  })

  test('no pull request due and no Herdr: nothing is missing, so nothing fails, and the press says accepted', async ($, on) => {
    const w = world(on)
    w.next = ['AB12CD']
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(w.opened).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R accepted: done')
  })

  test('a socket whose file is gone is no parent: the press still opens the pull request, which asks in its own tab', async ($, on) => {
    const w = world(on, { herdr: true, socket: false })
    w.ahead = 3
    await press($)
    expect(ran(w, 'bash', SPAWN)).toEqual([['bash', SPAWN, '--no-worktree', '--no-parent', 'mg677r', 'MG677R', 'pr', '/.worktrees/repo-mg677r', '@/.worktrees/repo-mg677r']])
  })

  test('Herdr App (HC_TERMINAL_ID, no HERDR_ENV): the press opens the pull request through spawn.sh all the same', async ($, on) => {
    const w = world(on, { herdr: true, env: { HOME: '/home/a', HC_TERMINAL_ID: 't3' } })
    w.ahead = 3
    await press($, w)
    // No messaging socket in this session: no parent, the role asks in its tab.
    expect(ran(w, 'bash', SPAWN)).toEqual([['bash', SPAWN, '--no-worktree', '--no-parent', 'mg677r', 'MG677R', 'pr', '/.worktrees/repo-mg677r', '@/.worktrees/repo-mg677r']])
  })

  test('no Herdr: nothing starts, and the pane says the step needs it', async ($, on) => {
    const w = world(on)
    w.ahead = 3
    await press($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(await failure($)).toContain('needs a pull request')
  })

  test('a refused Accept starts no next step at all', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.refusals = [...w.refusals, { code: 'needs_commits', message: 'no commit names MG677R' }]
    await press($, w)
    expect(ran(w, 'git', 'log')).toEqual([])
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(w.submitted).toEqual([])
  })

  test('an agent\'s session has no Accept, so it can never open a pull request', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    await startSession($)
    await $.prompt.submit({ text: '/jaira-worker MG677R --parent jaira-4c', origin: { kind: 'composer' }, wait: false })
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ key: 'accept-MG677R' })).toBeUndefined()
    expect(prLane(w)).toEqual([])
  })
})

describe('the head of every pane', () => {
  // A head row as the terminal lays it out: '[ label ]' per Button, one
  // column between the tabs, Close pushed to the right edge.
  type Node = { type: string; props: Record<string, unknown>; children?: Node[] }
  const buttonsOf = (n: Node | undefined): string[] =>
    n === undefined ? [] : n.type === 'Button' ? [n.props.label as string] : (n.children ?? []).flatMap(buttonsOf)
  async function headOf(pane: { find: (q: { key: string }) => Promise<unknown> }, key: string) {
    const row = (await pane.find({ key })) as Node | undefined
    expect(row).toBeDefined()
    // One line: a row that never wraps, its parts never shrunk to a second line.
    expect(row!.props).toMatchObject({ flexDirection: 'row', flexWrap: 'nowrap', justifyContent: 'space-between' })
    const [tabs, close] = row!.children
    expect(tabs!.props).toMatchObject({ flexWrap: 'nowrap', flexShrink: 0 })
    expect(close!.props).toMatchObject({ flexShrink: 0 })
    const left = buttonsOf(tabs!)
    const right = buttonsOf(close!)
    expect(right).toEqual(['Close'])
    // Marked as the pane's close: a desktop draws its native close for it.
    expect(close!.children![0]!.props.role).toBe('dismiss')
    const drawn = [...left, ...right].map(l => `[ ${l} ]`)
    // Every button is hit across at least three columns, brackets included.
    for (const d of drawn) expect(d.length).toBeGreaterThanOrEqual(3)
    const width = drawn.reduce((n, d) => n + d.length, 0) + Math.max(0, left.length - 1) + (left.length > 0 ? 1 : 0)
    return { left, width }
  }

  test('Overview: the tabs and Close on one line that fits 80 columns', async ($, on) => {
    const w = world(on, { store: { 'report:/repo:MG677R': Array.from({ length: 240 }, (_, i) => ({ at: '2026-12-23T09:00:00.000Z', origin: 'peer', session: 's1', text: `r${i}` })) } })
    w.tickets = [{ ...WORKING, assignee: 'Alex', updated_at: ago(0.1) }]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    const { left, width } = await headOf(pane, 'overview-top-row')
    expect(left).toEqual(['Queue', 'Log', 'Workers', 'Reports (240)'])
    expect(width).toBeLessThanOrEqual(80)
  })

  test('Verdict, Give back, Explanation and Message: Close at the right of a one-line head, first', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = ['## Progress', '', '- **2026-10-12 15:00 · Alex** — explain: The key leaves out the branch.'].join('\n')
    await startSession($)
    const band = await $.ui.mount(BAND)
    const first = async (pane: { find: (q: { type: 'Box' }) => Promise<unknown> }, key: string) =>
      expect(((await pane.find({ type: 'Box' })) as Node).children[0]?.props.key).toBe(key)
    const panes: [string, () => Promise<{ find: never; press: (q: { key: string }) => Promise<unknown> }>, string][] = [
      ['acceptance', async () => { await band.press({ key: 'acceptance-MG677R' }); return $.ui.mount(ACCEPT('Acceptance of MG677R')) as never }, 'cockpit-acceptance'],
      ['explanation', async () => { await band.press({ key: 'read-MG677R' }); return $.ui.mount(EXPLANATION('Explanation of MG677R')) as never }, 'cockpit-explanation'],
      ['message', async () => {
        // Another session moved it first: that is said in the message pane.
        w.movedFirst = true
        await (await pressAccept($, band, 'MG677R', w)).unmount()
        return $.ui.mount(MESSAGE('Accept MG677R failed')) as never
      }, 'cockpit-message'],
    ]
    for (const [name, open, id] of panes) {
      const pane = await open()
      await first(pane as never, `${name}-head`)
      const { left, width } = await headOf(pane as never, `${name}-head`)
      expect(left).toEqual([])
      expect(width).toBeLessThanOrEqual(80)
      await pane.press({ key: `${name}-close` })
      expect(w.closed.at(-1)).toBe(id)
      await (pane as unknown as { unmount: () => Promise<unknown> }).unmount()
    }
  })

  test('a pane left with nothing to show keeps its head, and its Close closes it', async ($, on) => {
    const w = world(on)
    await startSession($)
    // Mounted with nothing opened: the state each reads is empty, as after
    // its ticket left the board.
    const panes: [string, unknown, string][] = [
      ['acceptance', ACCEPT('Acceptance of MG677R'), 'cockpit-acceptance'],
      ['explanation', EXPLANATION('Explanation of MG677R'), 'cockpit-explanation'],
    ]
    for (const [name, element, id] of panes) {
      const pane = await $.ui.mount(element as never)
      expect(await pane.find({ type: 'Text', text: 'nothing recorded yet' })).toBeDefined()
      const { left } = await headOf(pane as never, `${name}-head`)
      expect(left).toEqual([])
      await pane.press({ key: `${name}-close` })
      expect(w.closed.at(-1)).toBe(id)
      await pane.unmount()
    }
  })
})

describe('give back', () => {
  async function giveBack($: Test$, w: World) {
    const ui = await $.ui.mount(BAND)
    await ui.press({ key: 'acceptance-MG677R' })
    const pane = await $.ui.mount(ACCEPT('Acceptance of MG677R'))
    const typed = pane.input({ key: 'typed-MG677R', text: 'der Branch fehlt im Schluessel' })
    // Herdr is given a second between the text and its Enter.
    await w.clock.advance(1000)
    await typed
    await pane.unmount()
    await ui.unmount()
    return w
  }

  test('asks what is missing in a pane that takes the keyboard, never in a band field the press leaves unfocused', async ($, on) => {
    const w = world(on)
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await ui.press({ key: 'acceptance-MG677R' })
    // Live, the band's own field never got the ring: the press keeps it on
    // the button. A pane opened with focus hands it to its autoFocus field.
    expect(await ui.find({ key: 'typed-MG677R' })).toBeUndefined()
    expect(w.opened).toEqual([{ id: 'cockpit-acceptance', title: 'Acceptance of MG677R', focus: true }])
    const pane = await $.ui.mount(ACCEPT('Acceptance of MG677R'))
    expect((await pane.find({ key: 'typed-MG677R' }))?.props.autoFocus).toBe(true)
    // Enter on an empty field gives nothing back, accepts nothing, and keeps the pane open.
    await pane.input({ key: 'typed-MG677R', text: '  ' })
    expect(ran(w, 'jaira', 'note')).toEqual([])
    expect(ran(w, 'jaira', 'move')).toEqual([])
    expect(w.closed).toEqual([])
    await pane.input({ key: 'typed-MG677R', text: 'fehlt' })
    expect(w.closed).toEqual(['cockpit-acceptance'])
    expect(ran(w, 'jaira', 'move', 'MG677R')[0]?.slice(0, 5)).toEqual(['jaira', 'move', 'MG677R', '--to', 'in-progress'])
  })

  test('notes why and moves the ticket back to in-progress, without --force, so any other refusal still stops it', async ($, on) => {
    const w = world(on)
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'jaira', 'note', 'MG677R')[0]?.[3]).toBe('Given back from signoff: beheben:\ndazu: der Branch fehlt im Schluessel')
    expect(ran(w, 'jaira', 'move', 'MG677R')[0]).toEqual(['jaira', 'move', 'MG677R', '--to', 'in-progress', '--no-continue', '@/.worktrees/repo-mg677r'])
    // The move first: the note is written only once the ticket went back.
    const at = (verb: string) => w.ran.findIndex(r => r[0] === 'jaira' && r[1] === verb && r[2] === 'MG677R')
    expect(at('move')).toBeLessThan(at('note'))
  })

  test('a refused move writes no note: the ticket stays where it is and the refusal is shown', async ($, on) => {
    const w = world(on)
    w.version = '0.3.6'
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toHaveLength(1)
    expect(ran(w, 'jaira', 'note')).toEqual([])
    expect(w.submitted).toEqual([])
    expect(w.opened.at(-1)).toEqual({ id: 'cockpit-message', title: 'Give back MG677R failed', focus: true })
  })

  // The limit is a share of the old worker's window, never a fixed size.
  const big = (window: number) => ({ 'session:old': {
    session: 'old', pane: 'w1:p9', cwd: '/x', repo: '/repo', ticket: 'MG677R', role: 'worker', lane: '',
    lastAnswerAt: 1_000_000 - 20 * 60_000, tokens: 300_000, window, ttl: 3_600_000, updatedAt: 1_000_000 - 20 * 60_000,
  } })

  test('a context under half of its window goes back to the same worker, however many tokens that is', async ($, on) => {
    const w = world(on, { herdr: true, store: big(1_000_000) })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'pane', 'send-text', 'w1:p9')).toHaveLength(1)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
  })

  test('a note that fails after the move is shown with the reason typed, and the worker still gets the ticket', async ($, on) => {
    const w = world(on, { herdr: true, store: big(1_000_000) })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    w.noteFails = true
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toHaveLength(1)
    expect(w.opened.at(-1)).toEqual({ id: 'cockpit-message', title: 'Note on MG677R failed', focus: true })
    const pane = await $.ui.mount(MESSAGE('Note on MG677R failed'))
    expect(await pane.find({ type: 'Text', text: /MG677R moved to in-progress, but the note with your reason was not written: jaira: ticket file is locked/ })).toBeDefined()
    expect(await pane.find({ type: 'Text', text: /jaira note MG677R 'Given back from signoff: beheben:\ndazu: der Branch fehlt im Schluessel'/ })).toBeDefined()
    expect(ran(w, 'herdr', 'pane', 'send-text', 'w1:p9')).toHaveLength(1)
  })

  // By the record spawn.sh --on left, its worker runs on another machine: the
  // local tabs are never asked, and server.sh alone finds or starts it there.
  const THERE = '/repo/.git/jaira/server/MG677R'

  // XX4FK3: a ticket another computer of the person works.
  const SILENT = JSON.stringify({ ticket: 'MG677R', on: 'box', went: 'silent', text: 'box does not answer: it is off.' })
  const NO_ANSWER = 'jaira: asked box to go on\n' + JSON.stringify({ error: { code: 1, reason: 'no_answer', message: 'box does not answer: it is off.' } }, null, 2)
  const noneHere = (w: World) => {
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
  }

  test('a ticket worked on another computer goes back to that one, once the reason is on it', async ($, on) => {
    const w = world(on, { herdr: true })
    w.elsewhere = [0, JSON.stringify({ ticket: 'MG677R', on: 'box', went: 'there', text: 'its worker goes on on box' })]
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'jaira', 'worker', 'continue')).toEqual([['jaira', 'worker', 'continue', 'MG677R', '--elsewhere', '--json', expect.any(String)]])
    const at = (what: (r: string[]) => boolean) => w.ran.findIndex(what)
    expect(at(r => r[1] === 'worker')).toBeGreaterThan(at(r => r[1] === 'note' && r[3]!.startsWith('Given back')))
    noneHere(w)
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toBe('cockpit: given back to its worker on another computer - that one took it')
  })

  for (const [choice, goesOn] of [['Go on here', true], ['Leave it there', false]] as const) {
    test(`a computer that does not answer: ${choice}`, async ($, on) => {
      const w = world(on, { herdr: true })
      w.elsewhere = [1, SILENT, NO_ANSWER]
      w.goesOnHere = [0, JSON.stringify({ went: 'new', text: 'herdr w1:p42' })]
      w.answer = choice
      await startSession($)
      await giveBack($, w)
      expect(w.asked).toHaveLength(1)
      expect(w.asked[0]).toContain('MG677R back in in-progress. box does not answer: it is off.')
      const here = ran(w, 'jaira', 'worker', 'continue', 'MG677R', '--here')
      expect(here).toHaveLength(goesOn ? 1 : 0)
      if (goesOn) expect(here[0]).toContain(`uds:${SOCKET}`)
      noneHere(w)
      expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toMatch(goesOn ? /given back to a new worker - the other computer did not answer; herdr w1:p42/ : /given back to nobody .* - the other computer does not answer$/)
    })
  }

  test('a computer that refuses gets no worker beside it here', async ($, on) => {
    const w = world(on, { herdr: true })
    w.elsewhere = [3, '', JSON.stringify({ error: { code: 3, reason: 'refused', message: 'box: changed' } })]
    await startSession($)
    await giveBack($, w)
    noneHere(w)
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toBe('cockpit: given back to nobody (no worker started) - the other computer refused it')
    expect(w.toasts.at(-1)).toContain('box: changed')
  })

  test('a jaira that knows neither the command nor --no-continue gives back as before', async ($, on) => {
    const w = world(on, { herdr: true })
    w.elsewhere = [2, '', 'jaira: unknown flag: --elsewhere']
    w.noFlag = true
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'jaira', 'move', 'MG677R').map(r => r.includes('--no-continue'))).toEqual([true, false])
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toMatch(/given back to (a new|the old) worker/)
  })
  for (const [name, answer, whom] of [['its worker there', 'old build/t1', 'the old worker'], ['a new worker there', 'AB: a note\nnew build/t2', 'a new worker']] as const) {
    test(`a ticket that runs on another machine goes back to ${name}`, async ($, on) => {
      const w = world(on, { herdr: true })
      w.files.set(THERE, 'machine=build\n')
      w.server = args => (args.includes('--check') ? 'build' : `${answer}\n`)
      await startSession($)
      await giveBack($, w)
      const told = ran(w, 'bash', SERVER)
      expect(told.map(r => r.slice(2, 7))).toEqual([['tell', '--root', '/repo', '--check', 'MG677R'], ['tell', '--root', '/repo', '--start', 'MG677R']])
      expect(told[1]?.[7]).toStartWith('[jaira-cockpit] Ticket MG677R came back from signoff to in-progress. Reason: beheben: dazu: der Branch fehlt im Schluessel')
      // Asked before the move, told after the note.
      const at = (what: (r: string[]) => boolean) => w.ran.findIndex(what)
      expect(at(r => r[1] === SERVER)).toBeLessThan(at(r => r[0] === 'jaira' && r[1] === 'move'))
      expect(at(r => r.includes('--start'))).toBeGreaterThan(at(r => r[0] === 'jaira' && r[1] === 'note'))
      expect(ran(w, 'bash', SPAWN)).toEqual([])
      expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
      const where = answer.split(' ').at(-1)
      expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toBe(`cockpit: given back to ${whom} - its worker runs on another machine, in ${where}`)
    })
  }

  test('a machine that does not answer keeps the ticket in signoff, and one line says so', async ($, on) => {
    const w = world(on, { herdr: true })
    w.files.set(THERE, 'machine=build\n')
    w.server = () => '!server.sh: build does not answer (unreachable): nothing noted, nothing sent'
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toEqual([])
    expect(ran(w, 'jaira', 'note')).toEqual([])
    expect(w.opened.at(-1)).toEqual({ id: 'cockpit-message', title: 'Give back MG677R failed', focus: true })
    const pane = await $.ui.mount(MESSAGE('Give back MG677R failed'))
    expect(await pane.find({ type: 'Text', text: /build does not answer \(unreachable\)/ })).toBeDefined()
  })

  test('decided elsewhere while the machine was asked: the ticket is not moved again', async ($, on) => {
    const w = world(on, { herdr: true })
    w.files.set(THERE, 'machine=build\n')
    w.server = () => {
      w.tickets = [{ ...SIGNOFF, status: 'done' }, HUMAN, WORKING]
      return 'build'
    }
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'bash', SERVER)).toHaveLength(1)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toEqual([])
    expect(ran(w, 'jaira', 'note')).toEqual([])
    const pane = await $.ui.mount(MESSAGE('Give back MG677R failed'))
    expect(await pane.find({ type: 'Text', text: /no longer in signoff but in done/ })).toBeDefined()
  })

  test('refused there after all: nobody has it, and that is said for sure', async ($, on) => {
    const w = world(on, { herdr: true })
    w.files.set(THERE, 'machine=build\n')
    w.server = args => (args.includes('--check') ? 'build' : '!3 server.sh: build: no room: 2 of 2 workers are open there')
    await startSession($)
    await giveBack($, w)
    expect(w.toasts.at(-1)).toBe('MG677R back in in-progress; no worker started: build: no room: 2 of 2 workers are open there')
  })

  test('a worker there not reached after the move: told to look there first, nobody started here', async ($, on) => {
    const w = world(on, { herdr: true })
    w.files.set(THERE, 'machine=build\n')
    w.server = args => (args.includes('--check') ? 'build' : '!server.sh: not delivered to build/t1 (blocked)')
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R back in in-progress; not delivered to build/t1 (blocked) - look there before you start a worker')
  })

  test('past half of its window a new worker takes the round', async ($, on) => {
    const w = world(on, { herdr: true, store: big(500_000) })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toStartWith("cockpit: given back to a new worker - old worker's context 300k >= 250k (50% of its window); ")
  })

  test('the share is a setting', { options: { workerContextShare: 70 } }, async ($, on) => {
    const w = world(on, { herdr: true, store: big(500_000) })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'pane', 'send-text', 'w1:p9')).toHaveLength(1)
  })

  test('goes to the worker that carried it while its tab lives, its cache is warm and its context small', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 1_000_000 - 20 * 60_000, tokens: 80_000, ttl: 3_600_000, updatedAt: 1_000_000 - 20 * 60_000,
    } } })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'pane', 'send-text', 'w1:p9')).toHaveLength(1)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toBe('cockpit: given back to the old worker - tab alive, cache warm for 40 more min, context 80k')
  })

  // QTQW15: the new worker reports to the ticket's teamlead, starts where the
  // ticket's commits are, and is never a second one beside a worker at work.
  const PARENT = '- **2026-11-20 10:00 · Alex** — parent session: uds:/run/lead.sock\n'
  const spawned = (w: World) => ran(w, 'bash', SPAWN).map(r => r.slice(2, -1))
  const lastNote = (w: World) => ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3] ?? ''

  test('the new worker reports to the parent session the ticket names, and the teamlead hears who took it', async ($, on) => {
    const w = world(on, { herdr: true })
    w.bodies.MG677R = `## Progress\n- **2026-11-19 09:00 · Alex** — parent session: uds:/run/old.sock\n${PARENT}`
    w.me = { identity: 'Alex', aliases: [] }
    await startSession($)
    await giveBack($, w)
    expect(spawned(w)).toEqual([['--no-worktree', '--parent', 'uds:/run/lead.sock', 'mg677r', 'MG677R', 'worker', '/.worktrees/repo-mg677r']])
    expect(lastNote(w)).toContain("reports to uds:/run/lead.sock, the ticket's parent session")
    expect(w.submitted).toEqual([])
    expect(inPassing(w)).toEqual(['jaira-cockpit: MG677R given back: beheben: dazu: der Branch fehlt im Schluessel, worker new MG677R/worker (pane w1:p42, on feat/mg677r) (Person, Cockpit; signoff -> in-progress)'])
  })

  test('a parent session named in another author\'s note, or with nobody to tell who I am, gets nothing', async ($, on) => {
    const w = world(on, { herdr: true })
    w.bodies.MG677R = PARENT
    await startSession($)
    await giveBack($, w)
    expect(spawned(w).flat()).not.toContain('uds:/run/lead.sock')
  })

  test('parent session: a name is taken without case, the kind of a note is not', async () => {
    const shown = (line: string) => JSON.stringify({ body: `## Progress\n- **2026-11-20 10:00 · ${line}` })
    expect(noteOf(shown('alex** — parent session: uds:/run/lead.sock'), 'parent session', ['Alex'])?.text).toBe('uds:/run/lead.sock')
    expect(noteOf(shown('Alex** — Decision: unrelated remark'), 'decision')).toBeUndefined()
  })

  test('a parent session that is gone: this session takes the reports, never no parent at once', async ($, on) => {
    const w = world(on, { herdr: true })
    w.bodies.MG677R = PARENT
    w.me = { identity: 'Alex', aliases: [] }
    w.deadParents = ['uds:/run/lead.sock']
    await startSession($)
    await giveBack($, w)
    expect(spawned(w).map(a => a.slice(1, 3))).toEqual([['--parent', 'uds:/run/lead.sock'], ['--parent', 'uds:/tmp/cc-socks-1000/77.sock']])
    expect(lastNote(w)).toContain('reports to this session (uds:/run/lead.sock does not listen)')
  })

  test('no parent anywhere: the worker asks in its own tab, and the note says so', async ($, on) => {
    const w = world(on, { herdr: true, env: { HOME: '/home/a', HERDR_ENV: '1', HERDR_BIN_PATH: 'herdr', HERDR_PANE_ID: 'w1:p1' } })
    await startSession($)
    await giveBack($, w)
    expect(spawned(w).map(a => a[1])).toEqual(['--no-parent'])
    expect(lastNote(w)).toContain('no parent session reachable')
  })

  test('no worktree of its own: the one branch holding its commit, in the worktree that branch has', async ($, on) => {
    const w = world(on, { herdr: true })
    w.worktrees = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n\nworktree /.worktrees/repo-fix-login\nHEAD 3\nbranch refs/heads/fix-login\n'
    w.branchCommits = [{ sha: 'c2', subject: 'fix(MG677R): the key' }, { sha: 'c1', subject: 'chore(X1Y2Z3): other' }]
    w.holders = ['fix-login']
    await startSession($)
    await giveBack($, w)
    expect(spawned(w)).toEqual([['--no-worktree', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'mg677r', 'MG677R', 'worker', '/.worktrees/repo-fix-login']])
    expect(lastNote(w)).toContain('branch fix-login holds the newest commit naming the ticket, worktree /.worktrees/repo-fix-login')
  })

  test('several branches hold the commit and none is the ticket\'s own: nothing is started, the teamlead hears which', async ($, on) => {
    const w = world(on, { herdr: true })
    w.worktrees = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n\nworktree /.worktrees/repo-0gmyqb\nHEAD 4\nbranch refs/heads/feat/0gmyqb\n\nworktree /.worktrees/repo-fix-login\nHEAD 3\nbranch refs/heads/fix-login\n'
    w.branchCommits = [{ sha: 'c2', subject: 'fix(MG677R): the key' }]
    w.holders = ['feat/0gmyqb', 'fix-login']
    // No tip lies under the other: master was merged into fix-login after
    // feat/0gmyqb was stacked on it.
    await startSession($)
    await giveBack($, w)
    expect(spawned(w)).toEqual([])
    expect(lastNote(w)).toContain("feat/0gmyqb and fix-login could each be MG677R's branch and none is its worktree's")
    expect(w.submitted[0]).toContain('worker none: feat/0gmyqb and fix-login could each be')
    // The band says why, not only the note.
    expect(w.toasts.at(-1)).toContain("MG677R back in in-progress; no worker started: feat/0gmyqb and fix-login could each be MG677R's branch")
  })

  test('a branch whose worktree was removed is checked out again', async ($, on) => {
    const w = world(on, { herdr: true })
    w.worktrees = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n'
    w.branchCommits = [{ sha: 'c2', subject: 'fix(MG677R): the key' }]
    w.holders = ['fix-login']
    await startSession($)
    await giveBack($, w)
    expect(spawned(w)).toEqual([['--branch', 'fix-login', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'mg677r', 'MG677R', 'worker', '/repo']])
  })

  test('two branches hold the commit: the ticket\'s own worktree branch, not the one stacked on it', async ($, on) => {
    const w = world(on, { herdr: true })
    w.branchCommits = [{ sha: 'c2', subject: 'fix(MG677R): the key' }]
    w.holders = ['stacked-on-it', 'feat/mg677r']
    await startSession($)
    await giveBack($, w)
    expect(spawned(w)[0]?.at(-1)).toBe('/.worktrees/repo-mg677r')
  })

  test('no branch of the ticket\'s at all: spawn.sh makes one, as before', async ($, on) => {
    const w = world(on, { herdr: true })
    w.worktrees = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n'
    await startSession($)
    await giveBack($, w)
    expect(spawned(w)).toEqual([['--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'mg677r', 'MG677R', 'worker', '/repo']])
    expect(lastNote(w)).toContain('no branch carries the ticket yet')
  })

  test('a worker at work gets the decision, however full its context: its tab is never closed, no second one starts', async ($, on) => {
    const w = world(on, { herdr: true, store: big(500_000) })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker', agent_status: 'working' }]
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'pane', 'send-text', 'w1:p9')).toHaveLength(1)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    expect(spawned(w)).toEqual([])
    expect(lastNote(w)).toBe('cockpit: given back to the old worker - the old worker is at work in its tab')
  })

  test('a worker at work with nothing recorded to reach it: still no second one, and the note says where it is', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker', agent_status: 'working' }]
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    expect(spawned(w)).toEqual([])
    expect(lastNote(w)).toContain('tell it in tab MG677R/worker - no second worker started')
    // The teamlead hears there is one, so it starts none either.
    expect(w.submitted).toEqual(['jaira-cockpit: MG677R given back: beheben: dazu: der Branch fehlt im Schluessel, worker MG677R/worker at work, not reached: type the decision into its tab, start no other (Person, Cockpit; signoff -> in-progress)'])
  })

  test('a worker at an approval dialog gets nothing typed and no Enter, is not replaced, and the person hears which tab waits', async ($, on) => {
    // Its pane is recorded: without the check the decision would be typed in.
    const w = world(on, { herdr: true, store: big(500_000) })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker', agent_status: 'blocked' }]
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
    expect(ran(w, 'herdr', 'pane', 'send-keys')).toEqual([])
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    expect(spawned(w)).toEqual([])
    expect(lastNote(w)).toBe('cockpit: given back to nobody (no worker started) - the old worker waits at an approval dialog in tab MG677R/worker; no Enter pressed, no second worker started')
    expect(w.toasts.at(-1)).toBe('MG677R back in in-progress; its worker waits at an approval dialog in tab MG677R/worker - answer it there, then type the decision into it. No Enter was pressed for you.')
    expect(w.submitted).toEqual(['jaira-cockpit: MG677R given back: beheben: dazu: der Branch fehlt im Schluessel, worker tab MG677R/worker waits at an approval dialog: answer it there, then type the decision into it (Person, Cockpit; signoff -> in-progress)'])
  })

  test('the recorded pane at a dialog while its tab looks idle: Herdr is asked about the pane itself, and nothing is typed', async ($, on) => {
    // A warm cache and a small context: the old worker would get the text.
    const w = world(on, { herdr: true, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 1_000_000 - 20 * 60_000, tokens: 80_000, ttl: 3_600_000, updatedAt: 1_000_000 - 20 * 60_000,
    } } })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker', agent_status: 'idle' }]
    w.paneStates = ['blocked']
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'pane', 'get', 'w1:p9')).toHaveLength(1)
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
    expect(ran(w, 'herdr', 'pane', 'send-keys')).toEqual([])
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    expect(spawned(w)).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R back in in-progress; its worker waits at an approval dialog in pane w1:p9 - answer it there, then type the decision into it. No Enter was pressed for you.')
  })

  test('a dialog that opens in the second between the text and its Enter gets no Enter, and the decision counts as handed over', async ($, on) => {
    const w = world(on, { herdr: true, store: big(500_000) })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker', agent_status: 'working' }]
    w.paneStates = ['working', 'blocked']
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'pane', 'send-text', 'w1:p9')).toHaveLength(1)
    expect(ran(w, 'herdr', 'pane', 'send-keys')).toEqual([])
    expect(spawned(w)).toEqual([])
    // The text arrived (Herdr App's hc send even pressed Enter with it): the
    // old worker has the decision, nobody is told to type it again.
    expect(lastNote(w)).toBe('cockpit: given back to the old worker - the old worker is at work in its tab; a dialog opened before the Enter, none pressed')
    expect(w.toasts.at(-1)).toBe('MG677R given back to the worker that carried it; an approval dialog opened in pane w1:p9 before the Enter - answer it there, then press Enter if the decision still waits in its input.')
    expect(w.submitted.at(-1)).toContain('worker that carried it MG677R/worker (pane w1:p9) at an approval dialog')
  })

  test('Give back twice in a row: one worker, the second press finds the ticket already back', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    await giveBack($, w)
    w.movedFirst = true
    await w.clock.advance(60_000)
    await giveBack($, w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toHaveLength(2)
    expect(spawned(w)).toHaveLength(1)
  })

  test('otherwise closes the old worker\'s tab first, then starts a new one', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 1_000_000 - 70 * 60_000, tokens: 80_000, ttl: 3_600_000, updatedAt: 1_000_000 - 70 * 60_000,
    } } })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    await startSession($)
    await giveBack($, w)
    const close = w.ran.findIndex(r => r[0] === 'herdr' && r[1] === 'tab' && r[2] === 'close')
    const spawn = w.ran.findIndex(r => r[1] === SPAWN)
    expect(w.ran[close]?.[3]).toBe('w1:t9')
    expect(close).toBeLessThan(spawn)
    expect(w.ran[spawn]?.slice(0, 8)).toEqual(['bash', SPAWN, '--no-worktree', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'mg677r', 'MG677R', 'worker'])
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toStartWith('cockpit: given back to a new worker - old worker\'s prompt cache cold for 10 min; ')
  })
  test('a session without a messaging socket starts the new worker with no parent: it asks in its own tab', async ($, on) => {
    const w = world(on, { herdr: true, env: { HOME: '/home/a', HERDR_ENV: '1', HERDR_BIN_PATH: 'herdr', HERDR_PANE_ID: 'w1:p1' } })
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'bash', SPAWN)[0]?.slice(0, 7)).toEqual(['bash', SPAWN, '--no-worktree', '--no-parent', 'mg677r', 'MG677R', 'worker'])
  })
  test('a socket whose file is gone is no parent: the new worker still starts, asking in its own tab', async ($, on) => {
    const w = world(on, { herdr: true, socket: false })
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'bash', SPAWN)[0]?.slice(0, 7)).toEqual(['bash', SPAWN, '--no-worktree', '--no-parent', 'mg677r', 'MG677R', 'worker'])
  })
  test('a pane gone since the tab list takes no text: the old tab is closed and a new worker started', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 1_000_000 - 20 * 60_000, tokens: 80_000, ttl: 3_600_000, updatedAt: 1_000_000 - 20 * 60_000,
    } } })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    w.paneGone = true
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'herdr', 'pane', 'send-keys')).toEqual([])
    expect(ran(w, 'herdr', 'tab', 'close')[0]?.[3]).toBe('w1:t9')
    expect(ran(w, 'bash', SPAWN)[0]?.slice(0, 8)).toEqual(['bash', SPAWN, '--no-worktree', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'mg677r', 'MG677R', 'worker'])
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toStartWith('cockpit: given back to a new worker - tab alive, cache warm for 40 more min, context 80k, but its pane took no text; ')
  })
  // W80HNH: a tab list Herdr did not give is not "no tab open": the old worker
  // may still run, and a new one beside it is the second worker Give back must
  // never make.
  test('a failed herdr tab list starts no worker, types nothing and says the tab state was unreadable', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 1_000_000 - 70 * 60_000, tokens: 80_000, ttl: 3_600_000, updatedAt: 1_000_000 - 70 * 60_000,
    } } })
    w.tabsFail = 'herdr: timed out'
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toHaveLength(1)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toBe('cockpit: given back to nobody (no worker started) - herdr tab list failed: herdr: timed out; the tab state could not be read, so no worker started and nothing typed')
    expect(w.toasts.at(-1)).toBe("MG677R back in in-progress; Herdr's tab list could not be read, so it is unknown whether its worker still runs - no worker started. Check its tab, and start one only if none runs.")
  })
  // 8NWE4P: under Herdr App a terminal that does not answer `hc get` is left
  // out of the list, and herdr-hc.sh says so with exit 3. The worker's tab may
  // be the one missing: the tabs that did come back prove nothing about it.
  test('a tab list missing a terminal that gave no answer starts no worker either', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 1_000_000 - 70 * 60_000, tokens: 80_000, ttl: 3_600_000, updatedAt: 1_000_000 - 70 * 60_000,
    } } })
    w.tabs = [{ tab_id: 't1', label: 'AB12CD/worker', agent_status: 'idle' }]
    w.tabsIncomplete = 'herdr-hc.sh: tab list incomplete: hc get gave no answer for t7'
    await startSession($)
    await giveBack($, w)
    expect(ran(w, 'jaira', 'move', 'MG677R')).toHaveLength(1)
    expect(ran(w, 'bash', SPAWN)).toEqual([])
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toBe('cockpit: given back to nobody (no worker started) - herdr tab list failed: herdr-hc.sh: tab list incomplete: hc get gave no answer for t7; the tab state could not be read, so no worker started and nothing typed')
    expect(w.toasts.at(-1)).toBe("MG677R back in in-progress; Herdr's tab list could not be read, so it is unknown whether its worker still runs - no worker started. Check its tab, and start one only if none runs.")
  })
})

// Of several branches that hold the ticket's newest commit, the ticket's own
// wins — its worktree's, else the one named after it — so a branch stacked on
// top of it never takes the work, whatever order git lists them in (QTQW15).
// Give back takes the ticket's own worktree, else its <prefix>/<slug>, else
// the one branch holding its own commit — and guesses at nothing else
// (Alex, QTQW15, after three rounds of guessing rules).
describe('the branch a ticket rides on', () => {
  const cases: [string, Parameters<typeof carrierFor>[0], string | undefined][] = [
    ['its worktree, whatever holds the commit', { own: 'feat/qtqw15', base: 'master', holders: 'feat/0gmyqb\nfix-login\n' }, 'feat/qtqw15'],
    ['its worktree on a branch of another name', { own: 'fix-login', base: 'master' }, 'fix-login'],
    ['no worktree, its branch left behind', { base: 'master', slugBranches: 'review/feat/qtqw15\nfeat/qtqw15\n', holders: 'feat/0gmyqb\n' }, 'feat/qtqw15'],
    ['one holder of another name', { base: 'master', holders: 'fix-login\n' }, 'fix-login'],
    ['one holder and its review wrapper', { base: 'master', holders: 'review/fix-login\nfix-login\n' }, 'fix-login'],
    ['the branch the main checkout stands on holds it alone', { base: 'master', holders: 'fix-login\nmaster\n' }, 'fix-login'],
    ['a detached HEAD is no holder', { base: 'master', holders: '(HEAD detached at c2)\nfix-login\n' }, 'fix-login'],
    ['nothing at all', { base: 'master', holders: '', slugBranches: '' }, undefined],
    ['only the default branch holds it', { base: 'master', holders: 'master\n' }, undefined],
  ]
  for (const [name, input, want] of cases) test(name, () => {
    const got = carrierFor(input)
    expect(got !== undefined && 'branch' in got ? got.branch : undefined).toBe(want)
  })
  test('two branches named after it, feat/ and fix/, nothing picked', () => {
    const got = carrierFor({ base: 'master', slugBranches: 'feat/qtqw15\nfix/qtqw15\nreview/feat/qtqw15\n', holders: 'feat/qtqw15\n' })
    expect(got !== undefined && 'ambiguous' in got ? got.ambiguous : undefined).toEqual(['feat/qtqw15', 'fix/qtqw15'])
  })
  for (const holders of ['feat/0gmyqb\nfix-login\n', 'fix-login\nfeat/0gmyqb\n', 'fix-login\nreview/fix-login\nwip\n']) {
    test(`several holders, none its own, nothing picked: ${holders.trim().replaceAll('\n', ', ')}`, () => {
      const got = carrierFor({ base: 'master', holders })
      expect(got !== undefined && 'ambiguous' in got ? got.ambiguous : undefined).toEqual(holders.trim().split('\n').filter(b => !b.startsWith('review/')))
    })
  }
})

describe('the commit that is a ticket\'s own', () => {
  const log = (...subjects: string[]) => subjects.map((s, i) => `c${i} ${s}`).join('\n')
  const cases: [string, string, string | undefined][] = [
    ['its own scope', log('fix(QTQW15): the key'), 'c0'],
    ['breaking mark', log('feat(QTQW15)!: the key'), 'c0'],
    ['a newer follow-up listing it is passed by', log('chore(0GMYQB,QTQW15): stack', 'fix(QTQW15): the key'), 'c1'],
    ['a list with spaces is passed by', log('fix(QTQW15, 0GMYQB): both', 'fix(QTQW15): own'), 'c1'],
    ['no commit of its own: a list naming it is still not its own', log('fix(0GMYQB): other', 'chore(0GMYQB,QTQW15): both'), undefined],
    ['the handle in the text only', log('fix(0GMYQB): builds on QTQW15', 'feat(QTQW15): own'), 'c1'],
    ['another handle that contains it', log('fix(XQTQW15): no'), undefined],
    ['no scope at all', log('QTQW15: no scope'), undefined],
    ['nothing names it', log('fix(0GMYQB): other'), undefined],
  ]
  for (const [name, input, want] of cases) test(name, () => expect(commitNaming(input, 'QTQW15')).toBe(want))
})

describe('the jaira it runs beside', () => {
  test('one older than the cockpit needs is said once, with the version installed and the one needed', async ($, on) => {
    const w = world(on)
    w.version = '0.8.10'
    await startSession($)
    await answer($)
    await answer($)
    expect(ran(w, 'jaira', '--version')).toHaveLength(1)
    expect(w.toasts.filter(x => x.includes('too old'))).toEqual([
      'jaira 0.8.10 is too old for this cockpit: it needs 0.8.11 or later. Some buttons will fail until you update jaira.',
    ])
  })

  for (const version of ['0.8.11', '0.10.0', 'dev']) {
    test(`jaira ${version} is not warned about`, async ($, on) => {
      const w = world(on)
      w.version = version
      await startSession($)
      expect(ran(w, 'jaira', '--version')).toHaveLength(1)
      expect(w.toasts.filter(x => x.includes('too old'))).toEqual([])
    })
  }

  test('without a board jaira is not asked', async ($, on) => {
    const w = world(on, { board: false })
    w.version = '0.3.6'
    await startSession($)
    expect(ran(w, 'jaira', '--version')).toEqual([])
    expect(w.toasts).toEqual([])
  })
})

describe('a newer jaira release', () => {
  const UPGRADE = (title: string) =>
    ({ plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-upgrade', props: { title, isFocused: true, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 20 }, view: {} } }) as never
  const TITLE = 'Update jaira 0.9.1 -> 0.9.6?'
  // The release cache as the hourly check leaves it.
  const released = (w: World, latest: string, at = CACHE) => w.files.set(at, JSON.stringify({ checked_at: '2026-10-16T09:00:00Z', latest }))
  // Every jaira command that could write: the binary and the setup.
  const writes = (w: World) => w.ran.filter(r => r[0] === 'jaira' && (r[1] === 'self' || r[1] === 'update')).map(r => r.slice(1, -1).join(' '))
  const offered = async ($: Test$) => (await $.ui.mount(BAND)).find({ key: 'release-update' })

  test('notice shown: a release newer than the jaira installed gets a line with Update and Dismiss', async ($, on) => {
    const w = world(on)
    w.version = '0.9.1'
    released(w, '0.9.6')
    await startSession($)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ type: 'Text', text: /^jaira 0\.9\.6 is released \(this is 0\.9\.1\)/ })).toBeDefined()
    expect((await ui.find({ key: 'release-update' }))?.text).toBe('[ Update ]')
    expect(await ui.find({ key: 'release-dismiss' })).toBeDefined()
    // The cache is read, nothing more: no check of its own, nothing written.
    expect(writes(w)).toEqual([])
  })

  for (const [name, version, cache] of [
    ['the same version', '0.9.6', '0.9.6'],
    ['a cache older than the jaira installed', '0.9.6', '0.9.1'],
    ['a cache never written', '0.9.1', undefined],
    ['a dev build', 'dev', '0.9.6'],
  ] as const) {
    test(`no notice: ${name}`, async ($, on) => {
      const w = world(on)
      w.version = version
      if (cache !== undefined) released(w, cache)
      await startSession($)
      expect(await offered($)).toBeUndefined()
      expect(await (await $.ui.mount(BAND)).find({ type: 'Text', text: /is released/ })).toBeUndefined()
    })
  }

  test('no notice: JAIRA_NO_UPDATE_CHECK=1, even with a cache naming a newer release', async ($, on) => {
    const w = world(on, { env: { HOME: '/home/a', JAIRA_NO_UPDATE_CHECK: '1' } })
    w.version = '0.9.1'
    released(w, '0.9.6')
    await startSession($)
    expect(await offered($)).toBeUndefined()
  })

  test('the cache is read where JAIRA_HOME puts it', async ($, on) => {
    const w = world(on, { env: { HOME: '/home/a', JAIRA_HOME: '/srv/jaira' } })
    w.version = '0.9.1'
    released(w, '0.9.6', '/srv/jaira/update-check.json')
    await startSession($)
    expect(await offered($)).toBeDefined()
  })

  test('Update path with preview: the check and the dry run first, shown in a pane; nothing is written before the yes', async ($, on) => {
    const w = world(on)
    w.version = '0.9.1'
    w.latest = '0.9.6'
    released(w, '0.9.6')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'release-update' })
    expect(writes(w)).toEqual(['self upgrade --check --json', 'update --roles --lanes --dry-run'])
    expect(w.opened).toEqual([{ id: 'cockpit-upgrade', title: TITLE, focus: true }])
    const pane = await $.ui.mount(UPGRADE(TITLE))
    expect(await pane.find({ type: 'Text', text: /^Nothing has been written yet\. Update runs 'jaira self upgrade' \(0\.9\.1 -> 0\.9\.6\), then 'jaira update --roles --lanes'/ })).toBeDefined()
    // The dry run's own words, the older-board warning taken off.
    expect(await pane.find({ type: 'Text', text: 'skills in /repo/.claude/skills: 3 would be updated\nlanes: critique would be updated\nnothing was written (--dry-run)' })).toBeDefined()
    expect(await pane.find({ type: 'Text', text: /older version/ })).toBeUndefined()
    expect((await pane.find({ key: 'upgrade-confirm' }))?.props.label).toBe('Update to 0.9.6')
    // An Enter pressed once too often lands on Cancel.
    expect((await pane.find({ key: 'upgrade-cancel' }))?.props.autoFocus).toBe(true)
    await pane.press({ key: 'upgrade-cancel' })
    expect(w.closed).toEqual(['cockpit-upgrade'])
    expect(writes(w)).toEqual(['self upgrade --check --json', 'update --roles --lanes --dry-run'])
    // Cancelled, the offer stands.
    expect(await offered($)).toBeDefined()
  })

  test('the yes in the pane upgrades the binary, then the skills and lane files, and the notice goes', async ($, on) => {
    const w = world(on)
    w.version = '0.9.1'
    w.latest = '0.9.6'
    released(w, '0.9.6')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'release-update' })
    await (await $.ui.mount(UPGRADE(TITLE))).press({ key: 'upgrade-confirm' })
    expect(writes(w)).toEqual(['self upgrade --check --json', 'update --roles --lanes --dry-run', 'self upgrade', 'update --roles --lanes'])
    expect(w.closed).toContain('cockpit-upgrade')
    expect(w.opened.at(-1)).toEqual({ id: 'cockpit-message', title: 'jaira updated to 0.9.6', focus: true })
    const result = await $.ui.mount(MESSAGE('jaira updated to 0.9.6'))
    expect(await result.find({ type: 'Text', text: /^upgraded jaira 0\.9\.1 -> 0\.9\.6[\s\S]*lanes: critique updated$/ })).toBeDefined()
    // What self upgrade says on stderr is shown too: a release host override
    // must never pass quietly.
    expect(await result.find({ type: 'Text', text: /\nwarning: release host overridden by JAIRA_RELEASE_API=http:\/\/127\.0\.0\.1:8765\/api\n/ })).toBeDefined()
    // jaira is asked again which it is: 0.9.6 now, nothing left to offer.
    expect(await offered($)).toBeUndefined()
  })

  test('a dry run that gives no preview is shown as the error it is, and no update is offered', async ($, on) => {
    const w = world(on)
    w.version = '0.9.1'
    w.latest = '0.9.6'
    w.dryRunExit = 2
    released(w, '0.9.6')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'release-update' })
    expect(writes(w)).toEqual(['self upgrade --check --json', 'update --roles --lanes --dry-run'])
    expect(w.opened).toEqual([{ id: 'cockpit-message', title: 'Update jaira failed', focus: true }])
    const pane = await $.ui.mount(MESSAGE('Update jaira failed'))
    expect(await pane.find({ type: 'Text', text: "Nothing was written and no update is offered: 'jaira update --roles --lanes --dry-run' gave no preview. It said:\njaira: unknown flag: --roles" })).toBeDefined()
    expect(await pane.find({ key: 'upgrade-confirm' })).toBeUndefined()
  })

  test('a dry run that would leave an edited file alone is a preview, and the update is offered', async ($, on) => {
    const w = world(on)
    w.version = '0.9.1'
    w.latest = '0.9.6'
    w.dryRunExit = 3
    released(w, '0.9.6')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'release-update' })
    expect(w.opened).toEqual([{ id: 'cockpit-upgrade', title: TITLE, focus: true }])
    const pane = await $.ui.mount(UPGRADE(TITLE))
    expect(await pane.find({ type: 'Text', text: /^skipped \/repo\/\.claude\/skills\/jaira-worker\/SKILL\.md \(edited\)[\s\S]*some files were edited here and left alone/ })).toBeDefined()
    expect(await pane.find({ key: 'upgrade-confirm' })).toBeDefined()
  })

  test('an upgrade jaira refuses is shown whole, and the setup is not touched', async ($, on) => {
    const w = world(on)
    w.version = '0.9.1'
    w.latest = '0.9.6'
    w.upgradeFails = true
    released(w, '0.9.6')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'release-update' })
    await (await $.ui.mount(UPGRADE(TITLE))).press({ key: 'upgrade-confirm' })
    expect(writes(w)).toEqual(['self upgrade --check --json', 'update --roles --lanes --dry-run', 'self upgrade'])
    const pane = await $.ui.mount(MESSAGE('Update jaira failed'))
    expect(await pane.find({ type: 'Text', text: /installed with go install/ })).toBeDefined()
    expect(await offered($)).toBeDefined()
  })

  test('a check that finds nothing newer opens no pane and takes the notice away', async ($, on) => {
    const w = world(on)
    w.version = '0.9.1'
    released(w, '0.9.6')
    await startSession($)
    // Upgraded in a terminal meanwhile.
    w.version = '0.9.6'
    w.latest = '0.9.6'
    await (await $.ui.mount(BAND)).press({ key: 'release-update' })
    expect(writes(w)).toEqual(['self upgrade --check --json'])
    expect(w.opened).toEqual([])
    expect(w.toasts).toContain('jaira 0.9.6 is already the latest release')
    expect(await offered($)).toBeUndefined()
  })

  test('Dismiss hides exactly that version; the next release is offered again', async ($, on) => {
    const w = world(on)
    w.version = '0.9.1'
    released(w, '0.9.6')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'release-dismiss' })
    expect(w.store.get('dismissed-release')).toBe('0.9.6')
    expect(w.toasts).toContain('jaira 0.9.6 dismissed: the band offers the next release again')
    expect(await offered($)).toBeUndefined()
    // A minute on the cache is read again: the same version stays hidden.
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(await offered($)).toBeUndefined()
    released(w, '0.9.7')
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(await (await $.ui.mount(BAND)).find({ type: 'Text', text: /^jaira 0\.9\.7 is released \(this is 0\.9\.1\)/ })).toBeDefined()
    expect(writes(w)).toEqual([])
  })

  test('a dismissed version stays hidden in the next session', async ($, on) => {
    const w = world(on, { store: { 'dismissed-release': '0.9.6' } })
    w.version = '0.9.1'
    released(w, '0.9.6')
    await startSession($)
    expect(await offered($)).toBeUndefined()
  })
})

describe('give back with the review notes', () => {
  const GAPS = 'blocker: DoD 2 - an empty export still writes a header\nnote: the export test covers 1MB, not 40MB\nnote: pre-existing: the log rotates at midnight UTC'
  function withGaps(on: On, gaps: string, extra: Record<string, unknown> = {}) {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: SIGNOFF.review.verdict, gaps }, ...extra }, HUMAN, WORKING]
    return w
  }
  async function openPane($: Test$) {
    const ui = await $.ui.mount(BAND)
    await ui.press({ key: 'acceptance-MG677R' })
    return $.ui.mount(ACCEPT('Acceptance of MG677R'))
  }
  type Mounted = Awaited<ReturnType<typeof openPane>>
  // Each note as '[choice] mark text': the choice its bold button names.
  const LABEL: Record<string, string> = { now: '[fix now]', later: '[follow-up]', accept: '[accept]' }
  async function rows(pane: Mounted) {
    const out: string[] = []
    // A note's own line opens with its mark; the marks inside it are its children's.
    const own = (await pane.findAll({ type: 'Text' })).map(x => x.text).filter(x => /^[🔴🟡⚪🔵] /u.test(x))
    for (let i = 0; ; i++) {
      if ((await pane.find({ key: `accept-MG677R-${i}` })) === undefined) return out
      let chosen = ''
      for (const c of ['now', 'later', 'accept']) if ((await pane.find({ key: `${c}-MG677R-${i}` }))?.text.startsWith('[•')) chosen = c
      out.push(`${LABEL[chosen] ?? '[?]'} ${own[i] ?? ''}`)
    }
  }
  const notes = (w: World) => ran(w, 'jaira', 'note', 'MG677R').map(r => r[3])

  test('every note of the review is a row; a blocker starts as fix now, every other note as accepted - no follow-up nobody chose', async ($, on) => {
    withGaps(on, GAPS)
    await startSession($)
    const pane = await openPane($)
    expect(await rows(pane)).toEqual([
      '[fix now] 🔴 blocker: DoD 2 - an empty export still writes a header',
      '[accept] 🟡 note: the export test covers 1MB, not 40MB',
      '[accept] 🔵 note: pre-existing: the log rotates at midnight UTC',
    ])
    // The first row takes the keyboard; the field below is for anything else.
    expect((await pane.find({ key: 'accept-MG677R-0' }))?.props.autoFocus).toBe(true)
    expect((await pane.find({ key: 'typed-MG677R' }))?.props.autoFocus).toBeUndefined()
  })

  test('the Explain note classes a known limit, which starts as accepted, when it classes every note', async ($, on) => {
    const w = withGaps(on, GAPS)
    w.bodies.MG677R = '## Progress\n- **2026-11-21 10:00 · Alex** — explain: Status: DoD 3/3 ok | tests ok\n[blocker] the header\n[small edge] the size\n[known limit] the clock\n1) fix it [give back]\n'
    await startSession($)
    expect((await rows(await openPane($)))[2]).toBe('[accept] ⚪ note: pre-existing: the log rotates at midnight UTC')
  })

  test('a blocker: line stays a blocker whatever class the Explain note gives its position', async ($, on) => {
    const w = withGaps(on, GAPS)
    // Every note classed, so position counts - but the first is a known limit there.
    w.bodies.MG677R = '## Progress\n- **2026-11-21 10:00 · Alex** — explain: Status: DoD 3/3 ok\n[known limit] the header\n[small edge] the size\n[known limit] the clock\n'
    await startSession($)
    expect(await rows(await openPane($))).toEqual([
      '[fix now] 🔴 blocker: DoD 2 - an empty export still writes a header',
      '[accept] 🟡 note: the export test covers 1MB, not 40MB',
      '[accept] ⚪ note: pre-existing: the log rotates at midnight UTC',
    ])
  })

  test('an Explain note that classes fewer notes than the review wrote is not matched by position', async ($, on) => {
    const w = withGaps(on, GAPS)
    w.bodies.MG677R = '## Progress\n- **2026-11-21 10:00 · Alex** — explain: Status: DoD 3/3 ok\n[known limit] the clock\n'
    await startSession($)
    expect((await rows(await openPane($)))[0]).toStartWith('[fix now] 🔴')
  })

  test('a press changes a row: accept, fix now, follow-up, accept again', async ($, on) => {
    withGaps(on, 'note: the size')
    await startSession($)
    const pane = await openPane($)
    const seen: string[] = []
    for (let i = 0; i < 4; i++) {
      seen.push((await rows(pane))[0]!.split(']')[0]! + ']')
      await cycle(pane, 'MG677R', 0)
      }
    expect(seen).toEqual(['[accept]', '[fix now]', '[follow-up]', '[accept]'])
  })

  test('Give back writes exactly the notes to fix, the follow-ups with their tickets and the accepted ones, after the move', async ($, on) => {
    const w = withGaps(on, GAPS)
    await startSession($)
    const pane = await openPane($)
    // The clock note: accept -> fix now -> follow-up.
    await cycle(pane, 'MG677R', 2)
    await cycle(pane, 'MG677R', 2)
    await pane.input({ key: 'typed-MG677R', text: '' })
    expect(notes(w)[0]).toBe([
      'Given back from signoff: beheben:',
      '- blocker: DoD 2 - an empty export still writes a header',
      'Folge-Ticket:',
      '- F00001: note: pre-existing: the log rotates at midnight UTC',
      'angenommen:',
      '- note: the export test covers 1MB, not 40MB',
    ].join('\n'))
    expect(ran(w, 'jaira', 'create')).toEqual([[
      'jaira', 'create', '--context=note: pre-existing: the log rotates at midnight UTC', '--follows=MG677R', '--json', '--', 'the log rotates at midnight UTC', '@/.worktrees/repo-mg677r',
    ]])
    // The move first: a follow-up only for a ticket that really went back.
    const at = (verb: string) => w.ran.findIndex(r => r[0] === 'jaira' && r[1] === verb)
    expect(at('move')).toBeLessThan(at('create'))
    expect(w.closed).toContain('cockpit-acceptance')
  })

  test("a follow-up's title drops the review's fix-now mark as it drops pre-existing", async ($, on) => {
    const w = withGaps(on, 'blocker: the header\nnote: fix-now: the guard misses an empty name')
    await startSession($)
    const pane = await openPane($)
    await cycle(pane, 'MG677R', 1)
    await cycle(pane, 'MG677R', 1)
    await pane.input({ key: 'typed-MG677R', text: '' })
    const create = ran(w, 'jaira', 'create')[0]!
    expect(create[create.indexOf('--') + 1]).toBe('the guard misses an empty name')
  })

  test('what the person types goes along under the notes, on one line', async ($, on) => {
    const w = withGaps(on, 'note: the size')
    await startSession($)
    const pane = await openPane($)
    await cycle(pane, 'MG677R', 0)
    await pane.input({ key: 'typed-MG677R', text: 'and the docs' })
    expect(notes(w)[0]).toBe('Given back from signoff: beheben:\n- note: the size\ndazu: and the docs')
  })

  test('nothing marked fix now and nothing typed: Enter in the field accepts nothing, Execute accepts', async ($, on) => {
    const w = withGaps(on, 'note: the size')
    await startSession($)
    const pane = await openPane($)
    await pane.input({ key: 'typed-MG677R', text: ' ' })
    expect(ran(w, 'jaira', 'move')).toEqual([])
    expect(w.closed).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R: no note is marked fix now and nothing is typed - mark one, type what is missing, or press Execute to accept')
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toHaveLength(1)
    expect(w.closed).toContain('cockpit-acceptance')
  })

  test('a follow-up that could not be created is named so, and the note is still written', async ($, on) => {
    const w = withGaps(on, 'note: the size\nnote: pre-existing: the clock')
    w.createFails = true
    await startSession($)
    const pane = await openPane($)
    await cycle(pane, 'MG677R', 0)
    await cycle(pane, 'MG677R', 1)
    await cycle(pane, 'MG677R', 1)
    await pane.input({ key: 'typed-MG677R', text: '' })
    expect(notes(w)[0]).toBe('Given back from signoff: beheben:\n- note: the size\nFolge-Ticket:\n- (not created: jaira: the board is locked): note: pre-existing: the clock')
    // Heard, not only noted: the toast after it says the ticket went back.
    expect(w.opened).toContainEqual({ id: 'cockpit-message', title: 'Follow-up tickets of MG677R failed', focus: true })
  })

  test('every value of the follow-up goes with =, so a finding starting with - is no flag', async ($, on) => {
    const w = withGaps(on, '-race fails in core/gitref')
    await startSession($)
    const pane = await openPane($)
    await cycle(pane, 'MG677R', 0)
    await cycle(pane, 'MG677R', 0)
    await pane.input({ key: 'typed-MG677R', text: 'and the docs' })
    // jaira create takes the title only as its argument: after '--', where
    // jaira itself (checked by hand: exit 0) reads '-race' as a title.
    expect(ran(w, 'jaira', 'create')[0]?.slice(2, 7)).toEqual(['--context=-race fails in core/gitref', '--follows=MG677R', '--json', '--', '-race fails in core/gitref'])
  })

  test('a note kept a follow-up at the next acceptance keeps its ticket: no second one is created', async ($, on) => {
    const w = withGaps(on, 'note: the size\nnote: pre-existing: the clock')
    w.bodies.MG677R = '## Progress\n- **2026-11-20 10:00 · Alex** — Given back from signoff: beheben:\n- note: the size\nFolge-Ticket:\n- A1B2C3: note: pre-existing: the clock\n'
    await startSession($)
    await (await openPane($)).input({ key: 'typed-MG677R', text: '' })
    expect(ran(w, 'jaira', 'create')).toEqual([])
    expect(notes(w)[0]).toBe('Given back from signoff: beheben:\n- note: the size\nFolge-Ticket:\n- A1B2C3: note: pre-existing: the clock')
  })

  test('words typed with no note to fix still open the beheben: list the worker reads', async ($, on) => {
    const w = withGaps(on, 'note: the size')
    await startSession($)
    const pane = await openPane($)
    await pane.input({ key: 'typed-MG677R', text: 'the docs are missing' })
    expect(notes(w)[0]).toBe('Given back from signoff: beheben:\ndazu: the docs are missing\nangenommen:\n- note: the size')
  })

  test('the dazu: line does not end the decisions read back after it', async ($, on) => {
    const w = withGaps(on, 'note: the size')
    w.bodies.MG677R = '## Progress\n- **2026-11-20 10:00 · Alex** — Given back from signoff: beheben:\ndazu: the docs\nangenommen:\n- note: the size\n'
    await startSession($)
    expect(await rows(await openPane($))).toEqual(['[accept] 🟡 note: the size (decided before)'])
  })

  test('a note marked fix now: Execute gives the ticket back, accepts nothing', async ($, on) => {
    const w = withGaps(on, 'note: the size')
    await startSession($)
    const pane = await openPane($)
    await cycle(pane, 'MG677R', 0)
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'in-progress')).toHaveLength(1)
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toEqual([])
    expect(notes(w)[0]).toBe('Given back from signoff: beheben:\n- note: the size')
  })

  test('a note that is no blocker, not marked fix now, does not hold Accept: the decisions go onto the ticket once it is accepted', async ($, on) => {
    const w = withGaps(on, 'note: the size\nnote: pre-existing: the clock')
    await startSession($)
    const pane = await openPane($)
    // the clock: accept -> fix now -> follow-up
    await cycle(pane, 'MG677R', 1)
    await cycle(pane, 'MG677R', 1)
    await pane.press({ key: 'execute-MG677R' })
    expect(notes(w)[0]).toBe('Accepted from signoff: Folge-Ticket:\n- F00001: note: pre-existing: the clock\nangenommen:\n- note: the size')
    const forced = w.ran.findIndex(r => r[1] === 'move' && r.includes('--force'))
    const noted = w.ran.findIndex(r => r[1] === 'note')
    expect(forced).toBeLessThan(noted)
    expect(forced).toBeLessThan(w.ran.findIndex(r => r[1] === 'create'))
  })

  test('an Accept the gates refuse writes no decisions and creates no follow-up', async ($, on) => {
    const w = withGaps(on, 'note: pre-existing: the clock')
    w.refusals.push({ code: 'dod_open', message: 'DoD 2 is not ticked' })
    await startSession($)
    await (await openPane($)).press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'note')).toEqual([])
    expect(ran(w, 'jaira', 'create')).toEqual([])
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toEqual([])
    expect(w.submitted).toEqual([])
  })

  test('a blocker not marked fix now is accepted only with a reason, which goes onto the ticket as a decision', async ($, on) => {
    const w = withGaps(on, 'blocker: the header\nnote: the size')
    await startSession($)
    const pane = await openPane($)
    // Fix now: the field asks for anything else, Execute gives back.
    expect((await pane.find({ key: 'typed-MG677R' }))?.props.label).toBe('Anything else?')
    await cycle(pane, 'MG677R', 0)
    await cycle(pane, 'MG677R', 0)
    // Not fix now: the field asks why, and Execute without a reason does nothing.
    expect((await pane.find({ key: 'typed-MG677R' }))?.props.label).toBe('Why accept it with the blocker?')
    for (const empty of ['', '   ', '\n']) {
      await pane.input({ key: 'typed-MG677R', text: empty })
      expect(ran(w, 'jaira', 'move')).toEqual([])
      expect(w.closed).toEqual([])
      expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain('MG677R: a blocker is not marked fix - type why it is accepted anyway, or mark it fix')
    }
    await pane.input({ key: 'typed-MG677R', text: 'the header is\nharmless for now' })
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toHaveLength(1)
    expect(notes(w)).toEqual([
      'Accepted from signoff: angenommen:\n- blocker: the header\n- note: the size',
      'decision: accepted with a blocker not fixed: the header is harmless for now',
      'cockpit: accepted by the person, signoff -> done',
    ])
  })

  test('Execute accepts at once without a blocker, the pane closing behind it', async ($, on) => {
    const w = withGaps(on, 'note: the header')
    w.bodies.MG677R = '## Progress\n- **2026-11-21 10:00 · Alex** — explain: Status: DoD 3/3 ok\n[small edge] the header\n'
    await startSession($)
    await (await openPane($)).press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toHaveLength(1)
    expect(w.closed).toContain('cockpit-acceptance')
  })

  // A blocker by its prefix, in markdown, or by the Explain note's class;
  // a 'blocker:' line the Explain note calls a small edge stays a blocker.
  for (const [gaps, explain] of [
    ['blocker: the header', ''],
    ['blocker: the header', '[small edge] the header'],
    ['- **Blocker:** the header\nnote: the size', ''],
    ['note: the header\nnote: the size', '[blocker] the header\n[small edge] the size'],
  ] as const) {
    test(`a blocker in the review starts as fix now: Execute gives back and accepts nothing: ${JSON.stringify(gaps)}${explain === '' ? '' : ` (Explain: ${JSON.stringify(explain)})`}`, async ($, on) => {
      const w = withGaps(on, gaps)
      if (explain !== '') w.bodies.MG677R = `## Progress\n- **2026-11-21 10:00 · Alex** — explain: Status: DoD 3/3 ok\n${explain}\n`
      await startSession($)
      await (await openPane($)).press({ key: 'execute-MG677R' })
      expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toEqual([])
      expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'in-progress')).toHaveLength(1)
    })
  }

  for (const press of ['back', 'accept'] as const) {
    test(`a move another session made first: the second press writes nothing (${press})`, async ($, on) => {
      const w = withGaps(on, 'note: the size\nnote: pre-existing: the clock')
      w.movedFirst = true
      await startSession($)
      {
        const pane = await openPane($)
        await cycle(pane, 'MG677R', 0)
        await cycle(pane, 'MG677R', 1)
        await cycle(pane, 'MG677R', 1)
        if (press === 'back') await pane.input({ key: 'typed-MG677R', text: 'and the docs' })
        else {
          await cycle(pane, 'MG677R', 0)
          await cycle(pane, 'MG677R', 0)
          await pane.press({ key: 'execute-MG677R' })
        }
      }
      expect(ran(w, 'jaira', 'move').filter(r => !r.includes('--dry-run'))).toHaveLength(1)
      expect(ran(w, 'jaira', 'create')).toEqual([])
      expect(ran(w, 'jaira', 'note')).toEqual([])
      expect(w.ran.filter(r => r[0] === 'herdr' || r[1] === SPAWN)).toEqual([])
      expect(w.opened.at(-1)?.title).toBe(`${press === 'back' ? 'Give back' : 'Accept'} MG677R failed`)
      expect(w.submitted).toEqual([])
    })
  }

  test('the next acceptance starts every note decided before as it was decided, follow-ups included', async ($, on) => {
    const w = withGaps(on, GAPS)
    w.bodies.MG677R = [
      '## Progress',
      '- **2026-11-20 10:00 · Alex** — Given back from signoff: beheben:',
      '- blocker: DoD 2 - an empty export still writes a header',
      'Folge-Ticket:',
      '- A1B2C3: note: the export test covers 1MB, not 40MB',
      'angenommen:',
      '- note: pre-existing: the log rotates at midnight UTC',
      '- **2026-11-20 11:00 · Alex** — cockpit: given back to a new worker - x',
    ].join('\n')
    await startSession($)
    expect(await rows(await openPane($))).toEqual([
      '[fix now] 🔴 blocker: DoD 2 - an empty export still writes a header (decided before)',
      '[follow-up] 🟡 note: the export test covers 1MB, not 40MB (decided before)',
      '[accept] 🔵 note: pre-existing: the log rotates at midnight UTC (decided before)',
    ])
  })

  test('a newer decision wins over an older one; a note given back with words only decides nothing', async ($, on) => {
    const w = withGaps(on, 'note: the size\nnote: the docs')
    w.bodies.MG677R = [
      '## Progress',
      '- **2026-11-19 10:00 · Alex** — Given back from signoff: beheben:',
      '- note: the size',
      '- **2026-11-19 12:00 · Alex** — Given back from signoff: note: the docs',
      '- **2026-11-20 10:00 · Alex** — Accepted from signoff: angenommen:',
      '- note: the size',
    ].join('\n')
    await startSession($)
    expect(await rows(await openPane($))).toEqual(['[accept] 🟡 note: the size (decided before)', '[accept] 🟡 note: the docs'])
  })

  // V7Q8J5: a ticket that comes back after a give-back.
  const at = (time: string, text: string) => `- **2026-12-23 ${time} · Alex** — ${text}`
  const LISTED = ['Given back from signoff: beheben:', '- note: edge: the size', '- note: edge: the docs', 'dazu: and the name', 'angenommen:', '- note: limit: the clock', '- note: limit: the lock'].join('\n')
  const body = (...notes: string[]) => ['## Progress', ...notes, ''].join('\n')

  test('after a give-back each point stands as the review answered it, a new note is marked, limits accepted before fold into one line', async ($, on) => {
    const w = withGaps(on, 'note: edge: the docs\nnote: edge: the sizes of all\nnote: limit: the clock\nnote: limit: the lock')
    w.bodies.MG677R = body(at('10:00', LISTED), at('11:00', 'review: given back 1: fixed - size.ts:3 checks it'), at('11:00', 'review: given back 2: stays - needs a new flag'), at('11:01', 'review: done at abc1234'))
    await startSession($)
    const pane = await openPane($)
    const texts = async () => (await pane.findAll({ type: 'Text' })).map(x => x.text)
    const all = await texts()
    for (const line of ['✓ fixed: note: edge: the size', '  why: size.ts:3 checks it', '✗ stays: note: edge: the docs', '  why: needs a new flag', '? unclear: and the name', '  why: the review does not say']) expect(all).toContain(line)
    expect(all.some(x => x.startsWith('No review since'))).toBe(false)
    expect(all).toContain('🟡 new note: edge: the sizes of all')
    expect(all).toContain('🟡 note: edge: the docs (decided before)')
    expect(all.filter(x => x.startsWith('⚪'))).toEqual([])
    expect((await pane.find({ key: 'limits-MG677R' }))?.text).toBe('▸ 2 known limits you accepted before - show')
    await pane.press({ key: 'limits-MG677R' })
    expect((await texts()).filter(x => x.startsWith('⚪'))).toEqual(['⚪ note: limit: the clock (decided before)', '⚪ note: limit: the lock (decided before)'])
    // One turned to fix stays in sight when the line folds again.
    await pane.press({ key: 'now-MG677R-2' })
    await pane.press({ key: 'limits-MG677R' })
    expect((await texts()).filter(x => x.startsWith('⚪'))).toEqual(['⚪ note: limit: the clock (decided before)'])
    expect((await pane.find({ key: 'limits-MG677R' }))?.text).toBe('▸ 1 known limit you accepted before - show')
  })

  test('only folded limits: the line takes the keyboard, and Accept still writes them', async ($, on) => {
    const w = withGaps(on, 'note: limit: the clock')
    w.bodies.MG677R = body(at('10:00', LISTED), at('11:01', 'review: done at abc1234'))
    await startSession($)
    const pane = await openPane($)
    expect((await pane.find({ key: 'limits-MG677R' }))?.props.autoFocus).toBe(true)
    await pane.press({ key: 'execute-MG677R' })
    expect(notes(w)[0]).toBe('Accepted from signoff: angenommen:\n- note: limit: the clock')
  })

  test('no review since the give-back: the pane says the notes are from before, every point is unclear, nothing is new', async ($, on) => {
    const w = withGaps(on, 'none', { round: 2, review_round: 1, review: { verdict: SIGNOFF.review.verdict, gaps: 'none', verdict_gaps: 'note: edge: the size\nnote: edge: added by hand' } })
    w.bodies.MG677R = body(at('09:00', 'review: done at abc1234'), at('10:00', LISTED))
    await startSession($)
    const all = (await (await openPane($)).findAll({ type: 'Text' })).map(x => x.text)
    expect(all).toContain('No review since you gave it back: the notes below are from before.')
    expect(all).toContain('? unclear: note: edge: the size')
    expect(all).toContain('🟡 note: edge: added by hand')
  })

  test('a ticket never given back has no such section, no new mark and folds nothing', async ($, on) => {
    const w = withGaps(on, 'note: edge: the size\nnote: limit: the clock')
    w.bodies.MG677R = body(at('10:00', 'Accepted from human: angenommen:\n- note: limit: the clock'), at('11:00', 'review: given back 1: fixed - x'))
    await startSession($)
    const pane = await openPane($)
    expect(await rows(pane)).toEqual(['[accept] 🟡 note: edge: the size', '[accept] ⚪ note: limit: the clock (decided before)'])
    expect(await pane.find({ key: 'limits-MG677R' })).toBeUndefined()
    expect((await pane.findAll({ type: 'Text' })).some(x => x.text.startsWith('What you gave back'))).toBe(false)
  })

  test('a give-back by hand: the pane shows its words and says no answer matches, never the older list', async ($, on) => {
    const w = withGaps(on, 'note: edge: the size')
    w.bodies.MG677R = body(at('10:00', LISTED), at('11:00', 'review: given back 1: fixed - x'), at('12:00', 'Given back from signoff: the lock'), at('13:00', 'review: done at abc1234'))
    await startSession($)
    const all = (await (await openPane($)).findAll({ type: 'Text' })).map(x => x.text)
    expect(all).toContain('No answers of the review can be matched to this give-back - see for yourself whether it is done: the lock')
    expect(all.some(x => x.startsWith('✓ fixed:'))).toBe(false)
  })

  test('what Execute writes is what returnedOf reads: every note marked fix, then the words typed', () => {
    const items = gapItems('blocker: a\nnote: edge: b\nnote: edge: b\nnote: limit: c').map((i, n): GapItem => ({ ...i, choice: n < 3 ? 'now' : 'accept' }))
    const read = (extra: string) => returnedOf(JSON.stringify({ body: body(at('10:00', `Given back from signoff: ${decisionLines(items, new Map(), extra)}`)) }), false)?.points.map(p => p.text)
    expect(read('and\n- the docs')).toEqual(['blocker: a', 'note: edge: b', 'note: edge: b', 'and - the docs'])
    expect(read(answered('A or B?', 'A'))).toEqual(['blocker: a', 'note: edge: b', 'note: edge: b'])
  })

  test('returnedOf reads the last give-back and only the review\'s own answers', () => {
    const read = (notes: string[], isOld = false) => {
      const r = returnedOf(JSON.stringify({ body: body(...notes) }), isOld)
      return r && [r.unmatched ?? r.points.map(p => `${p.text} = ${p.state}${p.why === '' ? '' : `: ${p.why}`}`), r.tellsNew, r.isStale]
    }
    const one = at('10:00', 'Given back from signoff: beheben:\n- note: a')
    const says = (x: string) => at('11:00', `review: given back ${x}`)
    const TABLE: [string, string[], unknown][] = [
      ['never', [at('10:00', 'review: done at abc')], undefined],
      ['own words', [at('10:00', 'Given back from human: the docs\nare missing')], ['the docs are missing', false, false]],
      ['a line twice', [at('10:00', 'Given back from signoff: beheben:\n- note: a\n- note: a\n- note: c'), says('2: fixed - x'), says('3: stays - y')], [['note: a = unclear', 'note: a = fixed: x', 'note: c = stays: y'], true, false]],
      ['an option of the Explain pane', [at('10:00', 'decision: 1) add it'), at('10:00', 'Given back from signoff: 1) add it'), at('10:00', 'cockpit: given back to a new worker - x')], ['1) add it', false, false]],
      ['an answer', [at('10:00', 'Given back from human: answer to "A or B?": A')], undefined],
      ['a list and an answer, the last one', [one, says('1: fixed - x'), at('12:00', 'Given back from human: beheben:\n- note: b\ndazu: answer to "A or B?": A'), says('1: stays - y')], [['note: b = stays: y'], true, false]],
      ['only an answer among accepted notes', [one, says('1: fixed - x'), at('12:00', 'Given back from human: beheben:\ndazu: answer to "A or B?": A\nangenommen:\n- note: b')], [['note: a = fixed: x'], true, false]],
      ['words that quote an answer', [at('10:00', 'Given back from human: beheben:\ndazu: the answer to "how many" is wrong')], [['the answer to "how many" is wrong = unclear'], true, false]],
      ['by hand after a list', [one, says('1: fixed - x'), at('12:00', 'Given back from signoff: the lock'), says('1: fixed - y')], ['the lock', false, false]],
      ['a lane with words behind it', [one, at('12:00', 'Given back from signoff (by hand): b')], ['signoff (by hand): b', false, false]],
      ['a numbered list by hand', [at('10:00', 'Given back from signoff: beheben:\n1. a\n2. b')], ['beheben: 1. a 2. b', false, false]],
      ['a wrapped line by hand', [at('10:00', 'Given back from signoff: beheben:\n- a long\nsecond line\n- c'), says('2: fixed - x')], ['beheben: - a long second line - c', false, false]],
      ['a line that opens with a number sign', [at('10:00', 'Given back from signoff: beheben:\n- a\n#79 too\n- c')], ['beheben: - a #79 too - c', false, false]],
      ['a plain answer after a give-back', [one, says('1: stays - x'), at('12:00', 'Given back from human: answer to "A or B?": A')], [['note: a = stays: x'], true, false]],
      ['nothing to fix', [at('10:00', 'Given back from signoff: angenommen:\n- note: b')], ['angenommen: - note: b', false, false]],
      ['the last one counts', [one, says('1: fixed - x'), at('12:00', 'Given back from signoff: beheben:\n- note: b')], [['note: b = unclear'], true, false]],
      ['no reason', [one, says('1: stays')], [['note: a = stays'], true, false]],
      ['an unknown word', [one, says('1: fixed partly')], [['note: a = unclear: fixed partly'], true, false]],
      ['not fixed', [one, says('1: not fixed - x')], [['note: a = unclear: not fixed - x'], true, false]],
      ['out of range', [one, says('0: fixed - x'), says('2: fixed - x')], [['note: a = unclear'], true, false]],
      ['the newest answer', [one, says('1: fixed - x'), says('1: stays - y')], [['note: a = stays: y'], true, false]],
      ['another note that says fixed', [one, at('11:00', 'note: a is fixed'), at('11:00', 'report: given back 1: fixed - x')], [['note: a = unclear'], true, false]],
    ]
    for (const [name, notes, want] of TABLE) expect([name, read(notes)]).toEqual([name, want])
    expect(read([one], true)).toEqual([['note: a = unclear'], true, true])
    expect(read([one, at('11:00', 'review: done at abc')], true)).toEqual([['note: a = unclear'], true, false])
    // An answered question is a give-back too: a review before it is old.
    expect(read([one, at('11:00', 'review: done at abc'), at('12:00', 'Given back from human: answer to "A?": A')], true)).toEqual([['note: a = unclear'], true, true])
    expect(returnedOf('not json', false)).toBeUndefined()
  })

  // The input classes of the ticket, one row each.
  test('no notes: the pane asks what is missing, as before', async ($, on) => {
    withGaps(on, 'none')
    await startSession($)
    const pane = await openPane($)
    expect(await rows(pane)).toEqual([])
    expect((await pane.find({ key: 'typed-MG677R' }))?.props.autoFocus).toBe(true)
    expect((await pane.find({ key: 'typed-MG677R' }))?.props.label).toBe('What is missing?')
  })

  test('a note wrapped over lines is one row, a blank line and a none dropped, CRLF and emphasis read', async ($, on) => {
    withGaps(on, '- note: a long finding\n  that wraps here\n- **blocker:** the header\r\n\nnone')
    await startSession($)
    // What stops the ticket first: the blocker on top.
    expect(await rows(await openPane($))).toEqual(['[fix now] 🔴 **blocker:** the header', '[accept] 🟡 note: a long finding that wraps here'])
  })

  test('gaps without prefixes, as an older review wrote them, are a row per line, none merged', async ($, on) => {
    withGaps(on, 'first finding\nsecond finding')
    await startSession($)
    expect(await rows(await openPane($))).toEqual(['[accept] 🟡 first finding', '[accept] 🟡 second finding'])
  })

  test('a review of an earlier round lists its own notes, not what a later lane wrote into review-gaps', async ($, on) => {
    withGaps(on, 'note: optimize says this', { round: 2, review_round: 1, review: { verdict: SIGNOFF.review.verdict, gaps: 'note: optimize says this', verdict_gaps: 'blocker: the review said this' } })
    await startSession($)
    expect(await rows(await openPane($))).toEqual(['[fix now] 🔴 blocker: the review said this'])
  })

  test('very many notes are all rows', async ($, on) => {
    withGaps(on, Array.from({ length: 40 }, (_, i) => `note: finding ${i}`).join('\n'))
    await startSession($)
    const all = await rows(await openPane($))
    expect(all).toHaveLength(40)
    expect(all[39]).toBe('[accept] 🟡 note: finding 39')
  })

  test('decided meanwhile by someone else: nothing is moved, created or noted, and the pane says who was faster', async ($, on) => {
    const w = withGaps(on, 'note: the size\nnote: pre-existing: the clock')
    await startSession($)
    const pane = await openPane($)
    w.tickets = w.tickets.map(x => ((x as { handle: string }).handle === 'MG677R' ? { ...(x as object), status: 'in-progress' } : x))
    await cycle(pane, 'MG677R', 0)
    await pane.input({ key: 'typed-MG677R', text: '' })
    expect(ran(w, 'jaira', 'move')).toEqual([])
    expect(ran(w, 'jaira', 'create')).toEqual([])
    expect(ran(w, 'jaira', 'note')).toEqual([])
    expect(w.opened.at(-1)).toEqual({ id: 'cockpit-message', title: 'Give back MG677R failed', focus: true })
  })

  test('the old worker gets the decisions on one line, the ticket keeps the lines', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', repo: '/repo', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 1_000_000 - 60_000, tokens: 80_000, window: 1_000_000, ttl: 3_600_000, updatedAt: 1_000_000 - 60_000,
    } } })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    w.tickets = [{ ...SIGNOFF, review: { verdict: SIGNOFF.review.verdict, gaps: 'note: the size\nnote: the docs' } }]
    await startSession($)
    const pane = await openPane($)
    await cycle(pane, 'MG677R', 0)
    await cycle(pane, 'MG677R', 1)
    const typed = pane.input({ key: 'typed-MG677R', text: '' })
    await w.clock.advance(1000)
    await typed
    const sent = ran(w, 'herdr', 'pane', 'send-text', 'w1:p9')[0]?.[4] ?? ''
    expect(sent).toContain('Reason: beheben: - note: the size - note: the docs - also a note')
    expect(sent).not.toContain('\n')
  })
})

// W4KK5T: a press wakes the teamlead only where it has something to do; the
// rest is told in passing, once, with the next message that reaches it anyway.
describe('what a press costs the teamlead', () => {
  const press = async ($: Test$, w: World) => {
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    await w.clock.settle()
  }
  const LINE = 'jaira-cockpit: MG677R: accepted, signoff -> done (Person, Cockpit)'
  const PERSON = { origin: { kind: 'composer' }, wait: false } as const
  const ASIDE = '[jaira-cockpit] Meanwhile, nothing for you to do: accepted MG677R, signoff -> done'
  const blockedBy = (id: string, status = 'todo') => ({ handle: 'T8QS1Y', status, blocked_by: [`01M21PJ9TQZGG6XTHCPA${id}`] })
  const owed = (done: boolean) => ({ after_done_items: [{ n: 1, done, state: done ? 'done' : 'todo', text: 'announce it' }] })

  const wakes: [string, (w: World) => void, string][] = [
    ['another ticket can start now', w => { w.next = ['AB12CD', blockedBy('MG677R')] }, 'can start now: T8QS1Y'],
    ['a step after done is open', w => { w.shows.MG677R = owed(false) }, 'still owed after done: announce it'],
    ['what can start could not be read', w => { w.nextFails = true }, 'what can start now could not be read: look with jaira next --all'],
    ['the pull request could not be opened', w => { w.ahead = 3; w.prListFails = true }, 'pull requests not checked (gh: HTTP 401'],
    ['the note on the ticket was lost', w => { w.noteFails = true }, ''],
  ]
  for (const [name, set, says] of wakes) {
    test(`Accept wakes: ${name}`, async ($, on) => {
      const w = world(on, { herdr: true })
      set(w)
      await press($, w)
      expect(w.submitted).toHaveLength(1)
      expect(w.submitted[0]).toStartWith(LINE)
      expect(w.submitted[0]).toContain(says)
      expect(inPassing(w)).toEqual([])
    })
  }

  const quiet: [string, (w: World) => void][] = [
    ['nothing follows from it', () => {}],
    ['the next ticket waited for another one, or for nobody', w => { w.next = ['AB12CD', blockedBy('K7P2QX')] }],
    ['the freed ticket sits in a person\'s lane', w => { w.next = [blockedBy('MG677R', 'signoff')] }],
    ['every step after done is kept', w => { w.shows.MG677R = owed(true) }],
  ]
  for (const [name, set] of quiet) {
    test(`Accept does not wake: ${name}`, async ($, on) => {
      const w = world(on, { herdr: true })
      set(w)
      await press($, w)
      expect(w.submitted).toEqual([])
      expect(inPassing(w)).toEqual([LINE])
    })
  }

  test('Accept wakes for a ticket of another board that waited for this one', async ($, on) => {
    const w = world(on, { herdr: true })
    w.boards.video = { lanes: [{ id: 'cut', agentic: true, context: '', rejects_to: null }], tickets: [], next: [blockedBy('MG677R', 'cut')] }
    await press($, w)
    expect(w.submitted).toEqual([expect.stringContaining('can start now: T8QS1Y')])
  })

  test('Accept wakes where a board could not be read: what waits there is unknown', async ($, on) => {
    const w = world(on, { herdr: true })
    w.boards.video = { tickets: [], next: [blockedBy('MG677R', 'cut')] }
    await press($, w)
    expect(w.submitted).toEqual([expect.stringContaining('what can start now could not be read')])
  })

  const REPORT = (args: string) => ({ command: 'cockpit', args, origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 120 } }) as const
  test('a report call that prints the press tells of it; one that does not leaves the word to the next message', async ($, on) => {
    const w = world(on, { herdr: true })
    await press($, w)
    // No room for the pane: the call prints.
    w.noRoom = true
    expect((await $.command.run(REPORT('report MG677R'))).text).toContain(LINE)
    await $.prompt.submit({ text: 'eins', ...PERSON })
    expect(w.contexts.at(-1)).toEqual([])
    // Seen in the pane, by the person: the model has not heard of it.
    const [key, rows] = [...w.store].find(([k]) => k.startsWith('report:'))!
    w.store.set(key, (rows as object[]).map(r => ({ ...r, told: undefined, seen: true })))
    expect((await $.command.run(REPORT('report MG677R'))).text).not.toContain(LINE)
    await $.prompt.submit({ text: 'zwei', ...PERSON })
    expect(w.contexts.at(-1)).toEqual([ASIDE])
  })

  test('a report call in another session leaves the word to the one that held it back', async ($, on) => {
    const row = { at: '2026-12-22T10:00:00Z', origin: 'peer', session: 'other', text: 'x', held: true }
    const w = world(on, { herdr: true, store: { 'report:/repo:T8QS1Y': [row] } })
    await startSession($)
    await $.command.run(REPORT('report T8QS1Y'))
    expect(w.store.get('report:/repo:T8QS1Y')).toEqual([{ ...row, seen: true }])
  })

  test('Give back wakes where no worker took it', async ($, on) => {
    const w = world(on)
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'acceptance-MG677R' })
    await (await $.ui.mount(ACCEPT('Acceptance of MG677R'))).input({ key: 'typed-MG677R', text: 'fehlt' })
    await w.clock.settle()
    expect(w.submitted).toEqual([expect.stringMatching(/^jaira-cockpit: MG677R given back: beheben: dazu: fehlt/)])
    expect(inPassing(w)).toEqual([])
  })

  test('a store that keeps nothing: the line wakes instead of being lost', async ($, on) => {
    const w = world(on, { herdr: true })
    w.storeRefuses = 'report:'
    await press($, w)
    expect(w.submitted).toEqual([LINE])
  })

  test('what did not wake comes with the person\'s next message, exactly once, and stays readable at the ticket', async ($, on) => {
    const w = world(on, { herdr: true })
    await press($, w)
    await $.session.receive({ origin: { kind: 'peer' } as never, text: 'T8QS1Y: testing done. Waiting: bug hunt agent.' })
    expect(w.contexts).toEqual([])
    await $.prompt.submit({ text: 'und jetzt?', ...PERSON })
    expect(w.contexts).toEqual([[`${ASIDE}; interim reports held back (/cockpit report <id>): T8QS1Y 1`]])
    await $.prompt.submit({ text: 'weiter', ...PERSON })
    expect(w.contexts.at(-1)).toEqual([])
    w.noRoom = true
    const { text } = await $.command.run({ command: 'cockpit', args: 'report MG677R', origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 120 } })
    expect(text).toContain(LINE)
  })

  test('it comes with a worker\'s report that goes through, and with a line of the cockpit\'s own', async ($, on) => {
    const w = world(on, { herdr: true })
    await press($, w)
    const { text } = await $.session.receive({ origin: { kind: 'peer' } as never, text: 'T8QS1Y: which one? 1) a 2) b' })
    await $.prompt.submit({ text: text!, origin: { kind: 'peer' } as never, wait: false })
    expect(w.contexts).toEqual([[ASIDE]])
    // The cockpit's own line runs no hook of this mod: it carries it itself.
    await $.session.receive({ origin: { kind: 'peer' } as never, text: 'T8QS1Y: testing done. Waiting: bug hunt agent.' })
    w.tickets.push({ handle: 'AB12CD', title: 'asks', status: 'critique', question: 'A or B?' })
    for (let i = 0; i < 4; i++) await w.clock.advance(60_000)
    expect(w.submitted).toEqual([expect.stringMatching(/AB12CD: question: A or B\?[^]*\n\[jaira-cockpit\] Meanwhile, nothing for you to do: interim reports held back \(\/cockpit report <id>\): T8QS1Y 1$/)])
  })

  test('a message that was dropped, and a slash command, take nothing with them', async ($, on) => {
    const w = world(on, { herdr: true })
    await press($, w)
    await $.prompt.submit({ text: '/model', command: 'model', ...PERSON } as never)
    expect(w.contexts.at(-1)).toEqual([])
    w.drops = true
    await $.prompt.submit({ text: 'eins', ...PERSON })
    w.drops = false
    await $.prompt.submit({ text: 'zwei', ...PERSON })
    expect(w.contexts.at(-1)).toEqual([ASIDE])
  })

  test('what another session held back is not told here', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'report:/repo:MG677R': [{ at: '2026-12-22T10:00:00Z', origin: 'cockpit', session: 'other', text: LINE, held: true, brief: 'x' }] } })
    await startSession($)
    await $.prompt.submit({ text: 'hallo', ...PERSON })
    expect(w.contexts).toEqual([[]])
  })
})

// W4KK5T: the ticket goes before the wording. A worker that set a question may
// still write like one that goes on, and its question then never arrived.
describe('a ticket that waits for somebody', () => {
  const INTERIM = 'T8QS1Y: testing done. Waiting: bug hunt agent.'
  const receive = ($: Test$, text: string) => $.session.receive({ origin: { kind: 'peer' } as never, text })
  const asks = (w: World, extra: object) => {
    w.tickets.push({ handle: 'T8QS1Y', title: 'asks', status: 'critique', question: '', ...extra })
    w.shows.T8QS1Y = { status: 'critique', question: '', ...extra }
  }

  const cases: [string, object, string][] = [
    ['with a question set', { question: 'Welche Variante?\n1) kurz 2) lang' }, 'question: Welche Variante? 1) kurz 2) lang\n'],
    ['in a human lane', { status: 'human' }, 'needs you: T8QS1Y waits in human\n'],
    ['in signoff', { status: 'signoff' }, 'needs you: T8QS1Y waits in signoff\n'],
  ]
  for (const [name, extra, lead] of cases) {
    test(`${name}: a message that reads like an interim report arrives, led by what is asked`, async ($, on) => {
      const w = world(on, { herdr: true })
      asks(w, extra)
      await startSession($)
      expect((await receive($, INTERIM)).text).toBe(lead + INTERIM)
      const long = `T8QS1Y: testing done.\n${'It reads the header once and hands the rest on. '.repeat(20)}\nWaiting: bug hunt agent.`
      expect((await receive($, long)).text).toStartWith(`${lead}[shortened by jaira-cockpit] T8QS1Y`)
    })
  }

  test('what the worker itself asks for goes first, said once', async ($, on) => {
    const w = world(on, { herdr: true })
    asks(w, { status: 'signoff' })
    await startSession($)
    const { text } = await receive($, `T8QS1Y done.\n${'It reads the header once and hands the rest on. '.repeat(20)}\nneeds you: try the button\njaira: T8QS1Y review -> signoff · verdict: approve`)
    expect(text).toStartWith('needs you: try the button\n[shortened by jaira-cockpit] T8QS1Y')
    expect(text!.match(/needs you/g)).toHaveLength(1)
  })

  test('without either it is held; a ticket that cannot be read lets it through', async ($, on) => {
    const w = world(on, { herdr: true })
    asks(w, {})
    await startSession($)
    expect(await receive($, INTERIM)).toEqual({ consumed: expect.stringContaining('T8QS1Y') })
    w.showExit = { T8QS1Y: 1 }
    expect((await receive($, INTERIM)).text).toBe(INTERIM)
  })

  const asked = (w: World) => w.submitted.filter(x => x.includes('not told here yet'))
  const minutes = async (w: World, n: number) => { for (let i = 0; i < n; i++) await w.clock.advance(60_000) }

  test('a question nobody told of wakes once, and a new one on the same ticket once more', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [SIGNOFF]
    asks(w, { question: 'A or B?' })
    await startSession($)
    await minutes(w, 10)
    expect(asked(w)).toEqual(['jaira-cockpit: a question set on the board and not told here yet - ask the person unless it is yours to decide:\nT8QS1Y: question: A or B?'])
    w.tickets = [SIGNOFF]
    asks(w, { question: 'C or D?' })
    await minutes(w, 10)
    expect(asked(w)).toHaveLength(2)
    expect(asked(w)[1]).toContain('T8QS1Y: question: C or D?')
    // Answered, and asked again in the same words.
    w.tickets = [SIGNOFF]
    await minutes(w, 2)
    asks(w, { question: 'C or D?' })
    await minutes(w, 10)
    expect(asked(w)).toHaveLength(3)
  })

  test('a question of a board that could not be read for a while is not told again', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [SIGNOFF]
    const lanes = [{ id: 'cut', agentic: true, context: '', rejects_to: null }]
    w.boards.video = { lanes, tickets: [{ handle: 'T8QS1Y', title: 'asks', status: 'cut', question: 'A or B?' }] }
    await startSession($)
    await minutes(w, 4)
    expect(asked(w)).toHaveLength(1)
    w.boards.video.lanes = undefined
    await minutes(w, 2)
    w.boards.video.lanes = lanes
    await minutes(w, 5)
    expect(asked(w)).toHaveLength(1)
  })

  test('a question whose line never entered is told again', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [SIGNOFF]
    asks(w, { question: 'A or B?' })
    w.drops = true
    await startSession($)
    await minutes(w, 4)
    w.drops = false
    const dropped = asked(w).length
    await minutes(w, 4)
    expect(dropped).toBeGreaterThan(0)
    expect(asked(w)).toHaveLength(dropped + 1)
  })

  // The net holds where the store does not: each is told, once a session.
  const failures: [string, (w: World) => void][] = [
    ['takes no marks', w => { w.storeRefuses = '' }],
    ['refuses the standstill marks only', w => { w.storeRefuses = 'stalled:' }],
    ['refuses the question marks only', w => { w.storeRefuses = 'asked:' }],
    ['fails altogether', w => { w.storeFails = true }],
  ]
  for (const [name, breaks] of failures) {
    test(`a store that ${name}: the standstill and the question are still told, once each`, async ($, on) => {
      const w = world(on, { herdr: true })
      w.tickets = [SIGNOFF, { handle: 'K7P2QX', title: 'still', status: 'critique', updated_at: '1970-01-01T00:00:00Z' }]
      w.tabs = [{ tab_id: 'w1:t9', label: 'K7P2QX/worker', agent_status: 'idle' }]
      asks(w, { question: 'A or B?' })
      await startSession($)
      breaks(w)
      const still = () => w.submitted.filter(x => x.includes('K7P2QX stands still'))
      await minutes(w, 8)
      expect(asked(w)).toHaveLength(1)
      expect(still()).toHaveLength(1)
      // A new question is told as well, and so is the same one asked again.
      w.tickets = [SIGNOFF]
      asks(w, { question: 'C or D?' })
      await minutes(w, 5)
      expect(asked(w)).toHaveLength(2)
      w.tickets = [SIGNOFF]
      await minutes(w, 2)
      asks(w, { question: 'C or D?' })
      await minutes(w, 5)
      expect(asked(w)).toHaveLength(3)
    })
  }

  test('a store that takes no more: what was held before is still there', async ($, on) => {
    const w = world(on, { herdr: true })
    asks(w, {})
    await startSession($)
    await receive($, INTERIM)
    w.storeRefuses = 'report:'
    expect((await receive($, 'T8QS1Y: critique done. Waiting: bug hunt agent.')).text).toContain('critique done')
    w.noRoom = true
    const { text } = await $.command.run({ command: 'cockpit', args: 'report T8QS1Y all', origin: { kind: 'composer' }, presentation: { isFullscreen: false, columns: 120 } })
    expect(text).toContain(INTERIM)
  })

  test('a question told while the board was being read is not told again', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [SIGNOFF]
    await startSession($)
    // The list is read, the tabs are not yet.
    w.heldTabs = []
    await minutes(w, 1)
    asks(w, { question: 'A or B?' })
    await receive($, INTERIM)
    const held = w.heldTabs
    w.heldTabs = undefined
    expect(held.length).toBeGreaterThan(0)
    for (const go of held) go()
    await minutes(w, 8)
    expect(asked(w)).toEqual([])
  })

  test('a board that is no longer read asks nothing: not what was answered since, nor twice what was told', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [SIGNOFF]
    asks(w, { question: 'A or B?' })
    await startSession($)
    await minutes(w, 1)
    w.listFails = true
    await minutes(w, 5)
    expect(asked(w)).toEqual([])
    // Still open once the board is read again: told then, once.
    w.listFails = false
    await minutes(w, 5)
    expect(asked(w)).toHaveLength(1)
    // Answered, asked again in the same words and told by the worker, unread.
    w.tickets = [SIGNOFF]
    await minutes(w, 2)
    w.listFails = true
    asks(w, { question: 'A or B?' })
    await receive($, INTERIM)
    await minutes(w, 5)
    w.listFails = false
    await minutes(w, 5)
    expect(asked(w)).toHaveLength(1)
  })

  test('a board that is no longer read ages nobody into a standstill', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [{ handle: 'K7P2QX', title: 'still', status: 'critique', updated_at: '1970-01-01T00:16:00Z' }]
    w.tabs = [{ tab_id: 'w1:t9', label: 'K7P2QX/worker', agent_status: 'idle' }]
    await startSession($)
    w.listFails = true
    await minutes(w, 30)
    expect(w.submitted).toEqual([])
    w.listFails = false
    await minutes(w, 1)
    expect(w.submitted.filter(x => x.includes('K7P2QX stands still'))).toHaveLength(1)
  })

  test('a question whose message arrived does not wake again', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [SIGNOFF]
    asks(w, { question: 'A or B?' })
    await startSession($)
    await receive($, INTERIM)
    await minutes(w, 10)
    expect(asked(w)).toEqual([])
  })

  test('a question is left to the ticket\'s parent session while that listens', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [SIGNOFF]
    asks(w, { question: 'A or B?' })
    w.bodies.T8QS1Y = '- **2026-11-20 10:00 · Alex** — parent session: uds:/run/lead.sock\n'
    w.me = { identity: 'Alex', aliases: [] }
    w.files.set('/run/lead.sock', '')
    await startSession($)
    await minutes(w, 10)
    expect(asked(w)).toEqual([])
    w.files.delete('/run/lead.sock')
    await minutes(w, 1)
    expect(asked(w)).toHaveLength(1)
  })
})

// 409XCV: the teamlead's session hears of a press in the same minute, as one
// line, and only of a move that went through.
describe('the line a press hands this session', () => {
  test('Accept: one line, with the pull request the press started, so the teamlead starts no second one', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    expect(w.submitted).toEqual([])
    expect(inPassing(w)).toEqual(['jaira-cockpit: MG677R: accepted, signoff -> done (Person, Cockpit); MG677R: opening the pull request for feat/mg677r in a Herdr tab'])
  })

  test('Accept whose next step fails: still one line, since the ticket is in done', async ($, on) => {
    const w = world(on)
    w.ahead = 3
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    expect(w.submitted).toEqual(['jaira-cockpit: MG677R: accepted, signoff -> done (Person, Cockpit); the next step after MG677R failed, see the cockpit'])
  })

  test('Give back: one line naming who carries the work now, the reason on one line', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', repo: '/repo', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 1_000_000 - 20 * 60_000, tokens: 300_000, window: 500_000, ttl: 3_600_000, updatedAt: 1_000_000 - 20 * 60_000,
    } } })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'acceptance-MG677R' })
    await (await $.ui.mount(ACCEPT('Acceptance of MG677R'))).input({ key: 'typed-MG677R', text: 'der Branch\nfehlt   im Schluessel ' + 'x'.repeat(200) })
    expect(w.submitted).toEqual([])
    const line = inPassing(w)[0]!
    expect(line.startsWith('jaira-cockpit: MG677R given back: beheben: dazu: der Branch fehlt im Schluessel xx')).toBe(true)
    expect(line).not.toContain('\n')
    expect(line.endsWith('…, worker new MG677R/worker (pane w1:p42, on feat/mg677r) (Person, Cockpit; signoff -> in-progress)')).toBe(true)
  })

  test('a reason cut at its limit never splits a character outside the BMP', async ($, on) => {
    const w = world(on)
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'acceptance-MG677R' })
    // 118 characters with the heading, then emoji: the cut at 119 falls inside a surrogate pair by UTF-16 index.
    await (await $.ui.mount(ACCEPT('Acceptance of MG677R'))).input({ key: 'typed-MG677R', text: 'x'.repeat(118 - 'beheben: dazu: '.length) + '\u{1F44D}\u{1F44D}\u{1F44D} passt nicht' })
    const line = w.submitted[0]!
    expect(line).toContain('x\u{1F44D}…, worker')
    expect(/[\uD800-\uDBFF](?![\uDC00-\uDFFF])|(?<![\uD800-\uDBFF])[\uDC00-\uDFFF]/.test(line)).toBe(false)
  })
})

describe('give back, the edges', () => {
  // PGXJG0: Give back goes to the lane that does the work before the
  // person's lane, read off the ticket's own board - not to in-progress by name.
  const SHIPPED = [
    { id: 'in-progress', agentic: true, context: '', rejects_to: null },
    { id: 'critique', agentic: true, context: '', rejects_to: ['in-progress'] },
    { id: 'testing', agentic: true, context: '', rejects_to: ['in-progress'] },
    { id: 'human', agentic: false, context: '', requires_question: true, rejects_to: null },
    { id: 'review', agentic: true, context: 'fresh', rejects_to: null },
    { id: 'signoff', agentic: false, context: '', human_exit: true, rejects_to: null },
    { id: 'done', agentic: false, context: '', terminal: true, rejects_to: null },
  ]
  const VIDEO = [
    { id: 'todo', agentic: false, context: '', rejects_to: null },
    { id: 'script', agentic: true, context: '', rejects_to: null },
    { id: 'script-approval', agentic: false, context: '', human_exit: true, rejects_to: null },
    { id: 'build', agentic: true, context: '', rejects_to: null },
    { id: 'draft-approval', agentic: false, context: '', human_exit: true, rejects_to: null },
    { id: 'voice-approval', agentic: false, context: '', human_exit: true, rejects_to: null },
    { id: 'voice', agentic: true, context: '', rejects_to: null, requires_approval: 'voice-approval' },
    { id: 'final', agentic: true, context: '', rejects_to: null },
    { id: 'acceptance', agentic: false, context: '', human_exit: true, rejects_to: null },
    { id: 'done', agentic: false, context: '', terminal: true, rejects_to: null },
  ]

  test('the shipped board gives back to in-progress, past the review, the human lane and the loop lanes', () => {
    expect(backLaneOf(SHIPPED, 'signoff')).toBe('in-progress')
    expect(backLaneOf(SHIPPED, 'human')).toBe('in-progress')
  })

  test('a board without in-progress gives back to the lane that works before the person\'s lane', () => {
    expect(backLaneOf(VIDEO, 'script-approval')).toBe('script')
    expect(backLaneOf(VIDEO, 'draft-approval')).toBe('build')
    expect(backLaneOf(VIDEO, 'voice-approval')).toBe('build')
    expect(backLaneOf(VIDEO, 'acceptance')).toBe('final')
  })

  test('a rejects_to naming a lane not on the board, or a person\'s lane, is passed by', () => {
    const work = { id: 'build', agentic: true, context: '', rejects_to: null }
    const approve = { id: 'approve', agentic: false, context: '', human_exit: true, rejects_to: null }
    const ask = { id: 'ask', agentic: false, context: '', requires_question: true, rejects_to: null }
    expect(backLaneOf([work, { id: 'check', agentic: true, context: '', rejects_to: ['in-progress'] }, approve], 'approve')).toBe('check')
    expect(backLaneOf([work, ask, { id: 'check', agentic: true, context: '', rejects_to: ['ask', 'build'] }, approve], 'approve')).toBe('build')
  })

  test('a jaira that lists no rejects_to, or a lane with nothing before it, keeps in-progress', () => {
    expect(backLaneOf(SHIPPED.map(({ rejects_to, ...l }) => l), 'signoff')).toBe('in-progress')
    expect(backLaneOf(VIDEO, 'todo')).toBe('in-progress')
  })

  // 6E52FW: two approval lanes in a row are one press, a move each, so each
  // writes its own approval; the next working lane is where it lands.
  test('Accept on a video board goes through every approval lane in a row to the next working lane', async ($, on) => {
    const w = world(on)
    w.tickets = []
    w.boards.video = { lanes: VIDEO, tickets: [{ handle: 'MG677R', title: 'intro', status: 'draft-approval', next_lane: 'voice-approval', question: '', review: {} }] }
    w.shows.MG677R = { status: 'draft-approval', board: 'video' }
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    await w.clock.settle()
    const moves = ran(w, 'jaira', 'move', 'MG677R').filter(r => !r.includes('--dry-run')).map(r => r[4])
    expect(moves).toEqual(['voice-approval', 'voice'])
    expect(w.submitted.at(-1)).toContain('draft-approval -> voice')
  })

  test('a person\'s hold no gate reads is never passed: human -> signoff stops in signoff', () => {
    const lanes = JSON.stringify({ lanes: [
      { id: 'in-progress', agentic: true, context: '' },
      { id: 'human', agentic: false, context: '', requires_question: true },
      { id: 'signoff', agentic: false, context: '', human_exit: true },
      { id: 'done', agentic: false, context: '', terminal: true },
    ] })
    const list = JSON.stringify({ tickets: [{ handle: 'K7P2QX', title: 't', status: 'human', next_lane: 'signoff', question: 'q?', review: {} }] })
    const w = snapshotOf(lanes, list, [], []).waiting[0]!
    expect([w.acceptVia, w.acceptTo, w.acceptEnds]).toEqual([[], 'signoff', false])
  })

  test('an Accept a gate stops partway says where the ticket got to', async ($, on) => {
    const w = world(on)
    w.tickets = []
    w.boards.video = { lanes: VIDEO, tickets: [{ handle: 'MG677R', title: 'intro', status: 'draft-approval', next_lane: 'voice-approval', question: '', review: {} }] }
    w.shows.MG677R = { status: 'draft-approval', board: 'video' }
    w.refuseDry = { voice: JSON.stringify({ error: { message: 'refused', violations: [{ code: 'needs_approval', message: 'lane "voice" needs a person\'s approval' }] } }) }
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    await w.clock.settle()
    expect(ran(w, 'jaira', 'move', 'MG677R').filter(r => !r.includes('--dry-run')).map(r => r[4])).toEqual(['voice-approval'])
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toStartWith('cockpit: accepted by the person, draft-approval -> voice-approval; stopped before voice:')
    expect(w.submitted.at(-1)).toContain('draft-approval -> voice-approval')
  })

  test('a final move that fails after the approval lanes still says where the ticket got to', async ($, on) => {
    const w = world(on)
    w.tickets = []
    w.boards.video = { lanes: VIDEO, tickets: [{ handle: 'MG677R', title: 'intro', status: 'draft-approval', next_lane: 'voice-approval', question: '', review: {} }] }
    w.shows.MG677R = { status: 'draft-approval', board: 'video' }
    w.failMoveTo = 'voice'
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    await w.clock.settle()
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toStartWith('cockpit: accepted by the person, draft-approval -> voice-approval; stopped before voice:')
    expect(w.submitted.at(-1)).toContain('draft-approval -> voice-approval')
  })

  test('a chained Accept an open definition-of-done item refuses at the end moves nothing at all', async ($, on) => {
    const w = world(on)
    w.tickets = []
    w.boards.video = { lanes: VIDEO, tickets: [{ handle: 'MG677R', title: 'intro', status: 'draft-approval', next_lane: 'voice-approval', question: '', review: {} }] }
    w.shows.MG677R = { status: 'draft-approval', board: 'video' }
    w.refuseDry = { voice: JSON.stringify({ error: { message: 'refused', violations: [{ code: 'dod_open', message: 'definition of done item 2 is open' }] } }) }
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    await w.clock.settle()
    expect(ran(w, 'jaira', 'move', 'MG677R').filter(r => !r.includes('--dry-run'))).toEqual([])
    expect(ran(w, 'jaira', 'roles')).toEqual([])
    expect(ran(w, 'jaira', 'note', 'MG677R')).toEqual([])
  })

  test('an Accept on a row the ticket has left moves nothing back: it says where the ticket is', async ($, on) => {
    const w = world(on)
    w.tickets = []
    w.boards.video = { lanes: VIDEO, tickets: [{ handle: 'MG677R', title: 'intro', status: 'draft-approval', next_lane: 'voice-approval', question: '', review: {} }] }
    w.shows.MG677R = { status: 'voice', board: 'video' }
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    await w.clock.settle()
    expect(ran(w, 'jaira', 'move', 'MG677R')).toEqual([])
    expect(ran(w, 'jaira', 'note', 'MG677R')).toEqual([])
    const pane = await $.ui.mount(MESSAGE('Accept MG677R failed'))
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text).join('\n')).toContain('MG677R is no longer in draft-approval but in voice')
  })

  test('Give back on a video board moves the ticket into its build lane and says so', async ($, on) => {
    const w = world(on)
    w.tickets = []
    w.boards.video = { lanes: VIDEO, tickets: [{ handle: 'MG677R', title: 'intro', status: 'draft-approval', next_lane: 'voice-approval', question: '', review: {} }] }
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await ui.press({ key: 'acceptance-MG677R' })
    await (await $.ui.mount(ACCEPT('Acceptance of MG677R'))).input({ key: 'typed-MG677R', text: 'Schnitt zu lang' })
    expect(ran(w, 'jaira', 'move', 'MG677R')[0]?.slice(0, 5)).toEqual(['jaira', 'move', 'MG677R', '--to', 'build'])
    expect(await ui.find({ type: 'Text', text: "MG677R back in build; no worker started: no Herdr in this session" })).toBeDefined()
    expect(w.submitted.at(-1)).toMatch(/\(Person, Cockpit; draft-approval -> build\)$/)
  })

  // Discuss moves a decision that the work goes on back to the lane Give back
  // would: a video board has no in-progress, and jaira refuses that move.
  for (const herdr of [true, false]) {
    test(`Discuss on a video board moves the work back to its build lane${herdr ? '' : ', without Herdr'}`, async ($, on) => {
      const w = world(on, { herdr })
      w.tickets = []
      w.boards.video = { lanes: VIDEO, tickets: [{ handle: 'MG677R', title: 'intro', status: 'draft-approval', next_lane: 'voice-approval', question: 'kuerzer?', review: {} }] }
      await startSession($)
      const ui = await $.ui.mount(BAND)
      await ui.press({ key: 'discuss-MG677R' })
      if (herdr) {
        expect(ran(w, 'bash', SPAWN)[0]?.slice(5, 7)).toEqual(['--back', 'build'])
      } else {
        expect(w.submitted.at(-1)).toContain('move MG677R --to build (')
        expect(w.submitted.at(-1)).not.toContain('in-progress')
      }
    })
  }

  test('a record a day old decides nothing and is dropped', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 999_000, tokens: 1, ttl: 3_600_000, updatedAt: 1_000_000 - 25 * 3_600_000,
    } } })
    await startSession($)
    expect(w.store.has('session:old')).toBe(false)
  })

  test('without Herdr it says the ticket is back in in-progress and nobody was started', async ($, on) => {
    const w = world(on)
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await ui.press({ key: 'acceptance-MG677R' })
    await (await $.ui.mount(ACCEPT('Acceptance of MG677R'))).input({ key: 'typed-MG677R', text: 'fehlt' })
    expect(await ui.find({ type: 'Text', text: "MG677R back in in-progress; no worker started: no Herdr in this session" })).toBeDefined()
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toBe('cockpit: given back to nobody (no worker started) - no Herdr in this session')
    expect(ran(w, 'bash', SPAWN)).toEqual([])
  })
})

describe('give back with nothing to start a worker', () => {
  test('keeps the old tab and says nobody was started', async ($, on) => {
    const w = world(on, { herdr: true, spawn: false, store: { 'session:old': {
      session: 'old', pane: 'w1:p9', cwd: '/x', ticket: 'MG677R', role: 'worker', lane: '',
      lastAnswerAt: 1_000_000 - 70 * 60_000, tokens: 80_000, ttl: 3_600_000, updatedAt: 1_000_000 - 70 * 60_000,
    } } })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    await startSession($)
    const ui = await $.ui.mount(BAND)
    await ui.press({ key: 'acceptance-MG677R' })
    await (await $.ui.mount(ACCEPT('Acceptance of MG677R'))).input({ key: 'typed-MG677R', text: 'fehlt' })
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    expect(ran(w, 'jaira', 'note', 'MG677R').at(-1)?.[3]).toStartWith('cockpit: given back to nobody (no worker started) - old worker\'s prompt cache cold for 10 min; no spawn.sh found (jaira roles install); the old worker\'s tab MG677R/worker is still open')
  })
})

describe('the workers of the board', () => {
  const record = (session: string, ticket: string, extra: Record<string, unknown>) => ({
    session, pane: `w1:${session}`, cwd: '/x', repo: '/repo', ticket, role: 'worker', lane: '', ttl: 3_600_000, window: 1_000_000, ...extra,
  })

  test('lists every agent carrying a ticket here with lane, context, cache and whom a new round goes to', async ($, on) => {
    const w = world(on, { herdr: true, store: {
      // Idle in signoff, cache warm: the round would go back to it.
      'session:a': record('a', 'MG677R', { lastAnswerAt: 1_000_000 - 20 * 60_000, tokens: 80_000, updatedAt: 1_000_000 - 20 * 60_000 }),
      // At work: nothing is decided about it.
      'session:b': record('b', 'T8QS1Y', { lastAnswerAt: 1_000_000 - 90 * 60_000, tokens: 120_000, updatedAt: 1_000_000 - 90 * 60_000 }),
      // Another repository's worker, and one whose tab is gone: neither listed.
      'session:c': record('c', 'ZZZZZZ', { repo: '/other', lastAnswerAt: 999_000, tokens: 1, updatedAt: 999_000 }),
      'session:d': record('d', 'K7P2QX', { lastAnswerAt: 999_000, tokens: 1, updatedAt: 999_000 }),
      // A single lane's agent carries no ticket as a whole.
      'session:e': { ...record('e', 'MG677R', { lastAnswerAt: 999_000, tokens: 1, updatedAt: 999_999 }), role: 'lane', lane: 'review' },
    } })
    w.tabs = [
      { tab_id: 'w1:t1', label: 'MG677R/worker', agent_status: 'idle' },
      { tab_id: 'w1:t2', label: 'T8QS1Y/worker', agent_status: 'working' },
      { tab_id: 'w1:t3', label: 'ZZZZZZ/worker', agent_status: 'idle' },
    ]
    w.usage.tokens = 142_000
    await startSession($)
    const { result } = await $.tool.call({ tool: 'mcp__jaira-cockpit__workers' })
    expect(String(result).split('\n')).toEqual([
      'this session: context 142k of 1000k, cache warm while it works and 60 min after its last answer',
      'Agents carrying a ticket of this board:',
      'MG677R · signoff · worker · context 80k of 1000k · cache 40 min left · next round: same worker (tab alive, cache warm for 40 more min, context 80k)',
      'T8QS1Y · in-progress · worker · context 120k of 1000k · cache warm (working) · working: nothing to decide',
    ])
  })

  test('a worker held at an approval dialog says so instead of a next round', async ($, on) => {
    const w = world(on, { herdr: true, store: {
      'session:a': record('a', 'T8QS1Y', { lastAnswerAt: 1_000_000 - 20 * 60_000, tokens: 120_000, updatedAt: 1_000_000 - 20 * 60_000 }),
    } })
    w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'blocked' }]
    await startSession($)
    const text = (await $.command.run(typed('workers'))).text
    expect(text).toContain('T8QS1Y · in-progress · worker · context 120k of 1000k · cache 40 min left · waits for approval: answer the dialog in its tab')
    expect(String((await $.tool.call({ tool: 'mcp__jaira-cockpit__workers' })).result)).toContain('waits for approval: answer the dialog in its tab')
  })

  test('a cold worker waiting on a person is still listed, with a new worker for its next round', async ($, on) => {
    const w = world(on, { herdr: true, store: {
      'session:a': record('a', 'MG677R', { lastAnswerAt: 1_000_000 - 70 * 60_000, tokens: 80_000, updatedAt: 1_000_000 - 70 * 60_000 }),
    } })
    w.tabs = [{ tab_id: 'w1:t1', label: 'MG677R/worker', agent_status: 'idle' }]
    await startSession($)
    const text = (await $.command.run(typed('workers'))).text
    expect(text).toContain("MG677R · signoff · worker · context 80k of 1000k · cache cold · next round: new worker (old worker's prompt cache cold for 10 min)")
  })

  test('the record names the ticket from the start line on, and the next one after another start', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    const ticket = () => (w.store.get('session:abcdef12') as { ticket: string; role: string } | undefined)
    const start = (line: string) => $.prompt.submit({ text: line, origin: { kind: 'composer' }, wait: false })
    await start('/jaira-worker K7P2QX')
    expect(ticket()).toMatchObject({ ticket: 'K7P2QX', role: 'worker' })
    // One lane of the same ticket leaves it the worker's.
    await start('/jaira-role-lane K7P2QX critique')
    await answer($, 'done')
    expect(ticket()).toMatchObject({ ticket: 'K7P2QX', role: 'worker' })
    // Words shaped like a ticket that are none change nothing.
    w.showNone = ['RESTED']
    await start('/jaira-worker rested, go on')
    expect(ticket()).toMatchObject({ ticket: 'K7P2QX', role: 'worker' })
    // Without an answer from jaira the session keeps what it carries.
    w.showExit = { T8QS1Y: 1 }
    await start('/jaira-worker T8QS1Y')
    expect(ticket()).toMatchObject({ ticket: 'K7P2QX', role: 'worker' })
    w.showExit = {}
    await start('/jaira-worker T8QS1Y')
    expect(ticket()).toMatchObject({ ticket: 'T8QS1Y', role: 'worker' })
    await start('/jaira-role-lane MG677R critique')
    await start('/jaira-role-lane MG677R testing')
    expect(ticket()).toMatchObject({ ticket: 'MG677R', role: 'lane', lane: 'testing' })
  })

  test('the first start line counts, also where jaira knows no such ticket', async ($, on) => {
    const w = world(on, { herdr: true })
    w.showNone = ['K7P2QX']
    await startSession($)
    await $.prompt.submit({ text: '/jaira-worker K7P2QX', origin: { kind: 'composer' }, wait: false })
    expect(w.store.get('session:abcdef12')).toMatchObject({ ticket: 'K7P2QX', role: 'worker' })
  })

  test('a worker writes the board it belongs to and its window into its record', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    await $.prompt.submit({ text: '/jaira-worker MG677R --parent jaira-4c', origin: { kind: 'composer' }, wait: false })
    w.usage.tokens = 50_000
    await answer($, 'done')
    expect(w.store.get('session:abcdef12')).toMatchObject({ address: 'uds:/tmp/cc-socks-1000/77.sock', repo: '/repo', window: 1_000_000, tokens: 50_000 })
    // Asked from inside its own turn, it sees itself first.
    expect(String((await $.tool.call({ tool: 'mcp__jaira-cockpit__workers' })).result).split('\n')[0]).toBe(
      'this session: context 50k of 1000k, cache warm while it works and 60 min after its last answer',
    )
  })
})

describe("the cockpit's own words in a worker's pane", () => {
  test('are no person\'s prompt: never held, never filed as a thread', async ($, on) => {
    const w = world(on, { board: false })
    await startSession($)
    w.usage.tokens = 40_000
    w.usage.rateLimits = []
    w.cache.ttl = '5m'
    await answer($)
    await w.clock.advance(7 * 60_000)
    w.answer = 'Cancel'
    const back = '[jaira-cockpit] Ticket MG677R kam aus signoff zurueck nach in-progress. Grund: fehlt.'
    expect((await $.prompt.submit({ text: back, origin: { kind: 'composer' }, wait: false })).text).toBe(back)
    await answer($, 'ok, mache weiter')
    await w.clock.settle()
    expect(w.asked).toEqual([])
    expect(w.modelCalls).toBe(0)
  })
})

describe('context and cache', () => {
  test('the band shows the context and how long the cache stays warm, and when to compact', async ($, on) => {
    const w = world(on, { board: false })
    await startSession($)
    w.usage.tokens = 142_000
    await answer($)
    const ui = await $.ui.mount(BAND)
    // What asks for action is drawn in the warning colour, a new session in red.
    expect(await sessionLine(ui)).toEqual({ text: 'context 142k | cache 60 min left | /compact advised', colors: ['', '', 'warning'] })
    w.usage.tokens = 320_000
    w.usage.rateLimits = []
    w.cache.ttl = '5m'
    await answer($)
    const again = await $.ui.mount(BAND)
    expect(await sessionLine(again)).toEqual({ text: 'context 320k | cache 5 min left | start a new session', colors: ['', '', 'error'] })
  })
})

// 0E2HAS: the teamlead's cache is kept warm while its tickets are worked on.
describe('the wake that keeps the cache warm', () => {
  const OWN = `- **2026-12-22 10:00 · Alex** — parent session: uds:${SOCKET}\n`
  const warm = (w: World) => w.submitted.filter(x => x.includes('keeps your prompt cache warm'))
  const go = async (w: World, n: number) => {
    for (let i = 0; i < n; i++) await w.clock.advance(60_000)
  }
  // n minutes after the last request, walking only the last one of them: a test
  // that walks them all runs into its time limit on a busy machine.
  const quiet = async (w: World, n: number) => {
    w.cache.requestAt = w.clock.now() - (n - 1) * 60_000
    await go(w, 1)
  }
  // The teamlead of T8QS1Y, whose worker is at work, after an answer.
  async function lead($: Test$, on: On) {
    const w = world(on, { herdr: true })
    w.tickets = [WORKING]
    w.tabs = [{ tab_id: 'w1:t9', label: 'T8QS1Y/worker', agent_status: 'working' }]
    w.bodies.T8QS1Y = OWN
    w.me = { identity: 'Alex', aliases: [] }
    w.usage.tokens = 200_000
    await startSession($)
    await answer($)
    return w
  }

  test('one wake at 10 minutes left, with the state in it, and none more for the same answer', { timeoutMs: 20_000 }, async ($, on) => {
    const w = await lead($, on)
    w.tickets.push({ handle: 'K7P2QX', title: 'popup', status: 'human', question: 'Popup or page?', review: {} })
    w.tickets.push({ handle: 'A3K9QP', title: 'stands', status: 'critique', updated_at: '1970-01-01T00:16:00Z' })
    w.tabs.push({ tab_id: 'w1:t8', label: 'A3K9QP/worker', agent_status: 'idle' })
    w.bodies.K7P2QX = OWN
    w.me = { identity: 'Alex', aliases: [] }
    w.bodies.A3K9QP = OWN
    w.me = { identity: 'Alex', aliases: [] }
    // Both told before, long ago: only the cache is left to wake for.
    await go(w, 25)
    await answer($)
    await quiet(w, 49)
    expect(warm(w)).toEqual([])
    await go(w, 1)
    expect(warm(w)).toHaveLength(1)
    expect(warm(w)[0]).toContain('In work: T8QS1Y in-progress\nStanding still: A3K9QP critique\nQuestions open, told here before: K7P2QX: Popup or page?\n')
    expect(warm(w)[0]).toContain('Do not put a question to the person a second time')
    expect(warm(w)[0]).toContain('call no tool')
    await go(w, 3)
    expect(warm(w)).toHaveLength(1)
  })

  test('every turn starts the clock over', async ($, on) => {
    const w = await lead($, on)
    await quiet(w, 49)
    await answer($)
    await go(w, 2)
    expect(warm(w)).toEqual([])
    await quiet(w, 50)
    expect(warm(w)).toHaveLength(1)
  })

  test('an open question alone counts as work', async ($, on) => {
    const w = await lead($, on)
    w.tabs = []
    w.tickets = [{ ...WORKING, status: 'human', question: 'A or B?' }]
    await go(w, 5)
    await answer($)
    await quiet(w, 50)
    expect(warm(w)).toHaveLength(1)
  })

  test('a question not told here yet is not in it: it comes by its own line', async ($, on) => {
    const w = await lead($, on)
    await quiet(w, 49)
    w.tickets = [{ ...WORKING, question: 'A or B?' }]
    await go(w, 1)
    expect(warm(w)).toHaveLength(1)
    expect(warm(w)[0]).toContain('told here before: none')
    await go(w, 3)
    expect(w.submitted.filter(x => x.includes('question: A or B?'))).toHaveLength(1)
  })

  test('at most three in a row; a turn of any other kind starts the count over', async ($, on) => {
    const w = await lead($, on)
    for (let i = 0; i < 5; i++) {
      await quiet(w, 50)
      // The answer to a wake, where one came.
      if (warm(w).length === i + 1) await answer($)
    }
    expect(warm(w)).toHaveLength(3)
    await answer($)
    await quiet(w, 50)
    expect(warm(w)).toHaveLength(4)
  })

  test('a refused wake is not counted and comes again', async ($, on) => {
    const w = await lead($, on)
    w.drops = true
    await quiet(w, 50)
    await go(w, 3)
    w.drops = false
    w.submitted.length = 0
    await go(w, 1)
    expect(warm(w)).toHaveLength(1)
    await go(w, 5)
    expect(warm(w)).toHaveLength(1)
  })

  const never: [string, (w: World) => unknown][] = [
    ['nothing runs and nothing is asked', w => { w.tabs = [] }],
    ['the worker only waits', w => { w.tabs[0]!.agent_status = 'idle' }],
    ['only a chat the person opened is at work', w => { w.tabs[0]!.label = 'T8QS1Y/discuss' }],
    ['the ticket reports to another session', w => { w.me = { identity: 'Alex', aliases: [] }; w.bodies.T8QS1Y = '- **2026-12-22 10:00 · Alex** — parent session: uds:/run/lead.sock\n' }],
    ['the ticket names no parent session', w => { w.bodies.T8QS1Y = '' }],
    ['the cache lives five minutes, on a subscription too', w => { w.cache.ttl = '5m' }],
    ['the engine calls the cache cold', w => { w.cache.isCold = true }],
    ['the engine says nothing of the cache', w => { w.cache.isUnsaid = true }],
    ['a window of the subscription is used up', w => { w.usage.rateLimits = [{ kind: 'five_hour', percentUsed: 100 }] }],
    ['the context is small', w => { w.usage.tokens = 20_000 }],
    ['a turn runs', w => { w.state = 'busy' }],
    ['a dialog waits for the person', w => { w.state = 'waiting' }],
    ['the engine does not say what the session does', w => { w.state = 'unknown' }],
    ['the board cannot be read any more', w => { w.listFails = true }],
  ]
  for (const [name, set] of never) {
    test(`no wake where ${name}`, async ($, on) => {
      const w = await lead($, on)
      set(w)
      // The last minutes of a five-minute cache, then those of an hour's.
      await go(w, 4)
      await quiet(w, 50)
      await go(w, 1)
      expect(warm(w)).toEqual([])
    })
  }

  const aborted = ($: Test$) => $.turn.complete({
    answer: '', durationMs: 1, isAborted: true, turnId: 'e', reason: 'aborted',
    usage: { input_tokens: 1, output_tokens: 1, cache_creation_input_tokens: 0, cache_read_input_tokens: 1, model: 'claude-opus-5-6' },
  } as never)

  test('the clock runs from the last request, not from the end of the turn', async ($, on) => {
    const w = await lead($, on)
    w.state = 'busy'
    await quiet(w, 65)
    await aborted($)
    w.state = undefined
    await go(w, 1)
    expect(warm(w)).toEqual([])
    // A turn stopped long after its last request does not start it over.
    await answer($)
    await quiet(w, 49)
    await aborted($)
    await go(w, 1)
    expect(warm(w)).toHaveLength(1)
  })

  test('a wake the person stopped does not come again before the next answer', async ($, on) => {
    const w = await lead($, on)
    await quiet(w, 50)
    expect(warm(w)).toHaveLength(1)
    await aborted($)
    await go(w, 3)
    expect(warm(w)).toHaveLength(1)
    await answer($)
    await quiet(w, 50)
    expect(warm(w)).toHaveLength(2)
  })

  test('no wake where a turn starts while the board is read for it', async ($, on) => {
    const w = await lead($, on)
    await quiet(w, 49)
    w.onShow = () => { w.state = 'busy' }
    await go(w, 1)
    expect(warm(w)).toEqual([])
  })

  test('no wake beside another line of the cockpit in the same minute', async ($, on) => {
    const w = await lead($, on)
    await quiet(w, 47)
    w.tickets = [{ ...WORKING, question: 'A or B?' }]
    await go(w, 3)
    expect(w.submitted.filter(x => x.includes('question: A or B?'))).toHaveLength(1)
    await go(w, 3)
    expect(w.submitted).toHaveLength(1)
  })

  test('a session that carries a ticket is never kept warm', async ($, on) => {
    const w = await lead($, on)
    await $.prompt.submit({ text: '/jaira-worker T8QS1Y', origin: { kind: 'composer' } } as never)
    await answer($)
    await quiet(w, 50)
    expect(warm(w)).toEqual([])
  })
})

describe('the cache guard', () => {
  async function cold($: Test$, w: World, tokens: number, on: On) {
    await startSession($)
    w.usage.tokens = tokens
    await answer($)
    // An API key's five minutes, and seven minutes go by.
    w.usage.rateLimits = []
    w.cache.ttl = '5m'
    await answer($)
    void on
  }

  test('holds a person\'s prompt onto a cold cache with a large context, and Cancel keeps it in the prompt', async ($, on) => {
    const w = world(on, { board: false })
    const clock = w.clock
    await cold($, w, 40_000, on)
    await clock.advance(7 * 60_000)
    w.answer = 'Cancel'
    const r = await $.prompt.submit({ text: 'and now the tests', origin: { kind: 'composer' }, wait: false })
    expect(w.asked).toHaveLength(1)
    expect(w.asked[0]).toContain('40k tokens')
    expect(r.drop).toBe('Cancel')
    expect(w.filled).toEqual(['and now the tests'])
  })

  for (const [name, options, runs, ttl, said] of [
    ['the running model, an hour', {}, 'claude-opus-5-6', '1h', '(about $3.20)'],
    ['the running model, five minutes', {}, 'claude-opus-5-6', '5m', '(about $2.00)'],
    ["the person's own price", { usdPerMTok: 5 }, 'claude-opus-5-6', '1h', '(about $4.00)'],
    ['a model it does not know', {}, 'claude-next-9', '1h', "(about $4.00 at the standard $5 per million input tokens, this model's own price is not known)"],
  ] as const)
    test(`names what the write costs: ${name}`, { options }, async ($, on) => {
      const w = world(on, { board: false })
      await startSession($)
      w.usage.tokens = 400_000
      w.runs = runs
      w.cache.ttl = ttl
      await answer($)
      await w.clock.advance(61 * 60_000)
      w.answer = 'Cancel'
      await $.prompt.submit({ text: 'go on', origin: { kind: 'composer' }, wait: false })
      expect(w.asked).toHaveLength(1)
      expect(w.asked[0]).toContain(said)
    })

  test('never holds an agent, a slash command, a small context or a warm cache', async ($, on) => {
    const w = world(on, { board: false })
    const clock = w.clock
    await cold($, w, 40_000, on)
    await clock.advance(7 * 60_000)
    w.answer = 'Cancel'
    await $.prompt.submit({ text: 'Ticket X done', origin: { kind: 'peer' }, wait: false })
    await $.prompt.submit({ text: '/jaira-worker MG677R', origin: { kind: 'composer' }, wait: false })
    await $.prompt.submit({ text: 'scheduled', origin: { kind: 'scheduled-trigger' }, wait: false })
    expect(w.asked).toEqual([])
    w.usage.tokens = 20_000
    await answer($)
    await clock.advance(7 * 60_000)
    expect((await $.prompt.submit({ text: 'small', origin: { kind: 'composer' }, wait: false })).text).toBe('small')
    expect(w.asked).toEqual([])
  })

  test('Compact first and Start over keep the words in the prompt and run /compact or /clear', async ($, on) => {
    const w = world(on, { board: false })
    const ran: string[] = []
    on('session.compact', () => {
      ran.push('compact')
      return { skip: 'test' } as never
    })
    on('command.run', { command: 'clear' }, () => {
      ran.push('clear')
      return { text: '' }
    })
    await cold($, w, 40_000, on)
    await w.clock.advance(7 * 60_000)
    w.answer = 'Compact first'
    expect((await $.prompt.submit({ text: 'first', origin: { kind: 'composer' }, wait: false })).drop).toBe('Compact first')
    await w.clock.settle()
    w.answer = 'Start over (/clear)'
    expect((await $.prompt.submit({ text: 'second', origin: { kind: 'composer' }, wait: false })).drop).toBe('Start over (/clear)')
    await w.clock.settle()
    expect(ran).toEqual(['compact', 'clear'])
    expect(w.filled).toEqual(['first', 'second'])
  })

  test('Send lets it through', async ($, on) => {
    const w = world(on, { board: false })
    const clock = w.clock
    await cold($, w, 40_000, on)
    await clock.advance(7 * 60_000)
    w.answer = 'Send'
    expect((await $.prompt.submit({ text: 'go on', origin: { kind: 'composer' }, wait: false })).text).toBe('go on')
  })

  test('the threshold is a setting', { options: { cacheGuardTokens: 50_000 } }, async ($, on) => {
    const w = world(on, { board: false })
    await cold($, w, 40_000, on)
    await w.clock.advance(7 * 60_000)
    w.answer = 'Cancel'
    expect((await $.prompt.submit({ text: 'go on', origin: { kind: 'composer' }, wait: false })).text).toBe('go on')
    expect(w.asked).toEqual([])
  })
})

describe('the head line, in the band\'s frame', () => {
  test('counts the agents that run and the tickets waiting for a person, and what was used', async ($, on) => {
    const w = world(on, { herdr: true })
    // T8QS1Y sits in in-progress and MG677R in signoff: lanes count no agent.
    // A tab whose agent finished its turn stays open and counts for nothing.
    w.tabs = [
      { tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' },
      { tab_id: 'w1:t2', label: 'K7P2QX/dispatch', agent_status: 'working' },
      { tab_id: 'w1:t3', label: 'MG677R/review', agent_status: 'working' },
      { tab_id: 'w1:t4', label: 'MG677R/explain', agent_status: 'working' },
      { tab_id: 'w1:t5', label: 'ZZ99ZZ/worker', agent_status: 'working' },
      { tab_id: 'w1:t6', label: 'notes', agent_status: 'working' },
      { tab_id: 'w1:t7', label: 'MG677R/worker', agent_status: 'done' },
      { tab_id: 'w1:t8', label: 'T8QS1Y/review', agent_status: 'idle' },
      { tab_id: 'w1:t9', label: 'K7P2QX/review', agent_status: 'done' },
    ]
    await startSession($)
    expect(await headLine($)).toBe('2 worker | 1 review | 2 waiting for you | 5h 34%')
  })

  test('without Herdr the workers are this session\'s running subagents on the board\'s tickets', async ($, on) => {
    const w = world(on)
    w.agents = [
      { id: 'a1', description: 'NZZ T8QS1Y worker', type: 'claude', status: 'running' },
      { id: 'a2', description: 'carry a ticket', name: 'K7P2QX', type: 'claude', status: 'waiting' },
      { id: 'a3', description: 'MG677R review', type: 'claude', status: 'running' },
      { id: 'a4', description: 'MG677R critique', type: 'claude', status: 'completed' },
      { id: 'a5', description: 'search the code', type: 'Explore', status: 'running' },
    ]
    await startSession($)
    expect(await headLine($)).toBe('2 worker | 1 review | 2 waiting for you | 5h 34%')
  })

  test('an agent held at an approval dialog is still in its turn and counts', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tabs = [
      { tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'blocked' },
      { tab_id: 'w1:t2', label: 'MG677R/review', agent_status: 'blocked' },
    ]
    await startSession($)
    expect(await headLine($)).toBe('1 worker | 1 review | 2 waiting for you | 5h 34%')
  })

  test('a worker tab left open after its turn is no worker', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tabs = [
      { tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'done' },
      { tab_id: 'w1:t2', label: 'MG677R/review', agent_status: 'idle' },
    ]
    await startSession($)
    expect(await headLine($)).toBe('0 worker | 0 review | 2 waiting for you | 5h 34%')
  })

  test('a jaira built before human_exit still shows the tickets waiting in signoff and human', async ($, on) => {
    const w = world(on)
    w.oldJaira = true
    await startSession($)
    expect(await headLine($)).toBe('0 worker | 0 review | 2 waiting for you | 5h 34%')
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ key: 'acceptance-MG677R' })).toBeDefined()
    expect(await ui.find({ key: 'discuss-K7P2QX' })).toBeDefined()
  })

  test('shows the seven-day window beside the five-hour one when the subscription reports it', async ($, on) => {
    const w = world(on, { board: false })
    w.usage.rateLimits = [{ kind: 'five_hour', percentUsed: 34 }, { kind: 'seven_day', percentUsed: 61.6 }]
    await startSession($)
    expect(await headLine($)).toBe('5h 34% | 7d 62%')
  })

  test('without a board it shows what was used alone', async ($, on) => {
    const w = world(on, { board: false })
    await startSession($)
    expect(await headLine($)).toBe('5h 34%')
    // One frame for everything: no status line of the mod's own below the prompt.
    expect(w.status).toEqual([])
  })
})

describe('a project without a board', () => {
  test('shows context and cache, and nothing of tickets or lanes, without an error', async ($, on) => {
    const w = world(on, { board: false })
    await startSession($)
    w.usage.tokens = 50_000
    await answer($)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ text: /Waiting for you/ })).toBeUndefined()
    expect(await ui.find({ type: 'Button' })).toBeUndefined()
    expect(await ui.find({ type: 'Text', text: /context 50k/ })).toBeDefined()
    expect(ran(w, 'jaira', 'list')).toEqual([])
  })
})

describe('conversation threads', () => {
  test('each turn of the person is filed under a thread; the band counts open questions', async ($, on) => {
    const w = world(on)
    const clock = w.clock
    await startSession($)
    w.model = '{"thread": null, "title": "Tags als Popup", "line": "Idee: Tags als Popup", "ticket": null, "question": "Popup oder eigene Seite?", "answered": []}'
    await $.prompt.submit({ text: 'Koennen die Tags ein Popup werden?', origin: { kind: 'composer' }, wait: false })
    await answer($, 'Popup oder eigene Seite?')
    await clock.settle()
    const list = await $.command.run(typed('threads'))
    expect(list.text).toContain('? #1 Tags als Popup ? Popup oder eigene Seite?')
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ type: 'Text', text: /threads: 1 open question\(s\), 0 left lying/ })).toBeDefined()
    w.model = '{"thread": 1, "title": "Tags als Popup", "line": "Ticket K7P2QX angelegt", "ticket": "K7P2QX", "question": null, "answered": [1]}'
    await $.prompt.submit({ text: 'Popup.', origin: { kind: 'composer' }, wait: false })
    await answer($, 'Angelegt: K7P2QX')
    await clock.settle()
    expect((await $.command.run(typed('threads'))).text).toContain('-> #1 Tags als Popup -> K7P2QX')
  })

  test('an agent\'s report costs no model call; a thread with no ticket and no answer is left lying after five turns', async ($, on) => {
    const w = world(on, { board: false })
    const clock = w.clock
    await startSession($)
    w.model = '{"thread": null, "title": "Logo", "line": "Logo groesser?", "ticket": "ABCDEF", "question": null, "answered": []}'
    await $.prompt.submit({ text: 'Logo groesser?', origin: { kind: 'composer' }, wait: false })
    await answer($, 'Kann man machen.')
    await clock.settle()
    await $.prompt.submit({ text: 'Ticket MG677R moved to signoff', origin: { kind: 'peer' }, wait: false })
    await answer($, 'noted')
    for (let i = 0; i < 4; i++) await answer($, 'more')
    await clock.settle()
    expect(w.modelCalls).toBe(1)
    // No board: no thread stands on a ticket.
    expect((await $.command.run(typed('threads'))).text).toContain('~ #1 Logo')
  })
})

const ASKS_PANE = { plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-asks', props: { title: 'Waiting for you', isFocused: true, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 30 }, view: {} } } as never

describe('open questions with their ticket and options (1M3X77)', () => {
  const filing = (o: Record<string, unknown>) => parseFiling(JSON.stringify({ thread: null, title: 'T', line: 'l', ticket: null, question: 'Q?', answered: [], ...o }))!
  // Every shape the cheap model may hand back for the two new fields.
  for (const [name, raw, want] of [
    ['named options', { options: ['ja', 'nein'] }, ['ja', 'nein']],
    ['no options key', {}, []],
    ['options not a list', { options: 'ja, nein' }, []],
    ['null in the list, blanks, numbers', { options: [null, ' ', 3, ' ja '] }, ['ja']],
    ['more than nine', { options: Array.from({ length: 12 }, (_, i) => `o${i}`) }, Array.from({ length: 9 }, (_, i) => `o${i}`)],
  ] as const) {
    test(`options: ${name}`, () => {
      expect(filing(raw).options).toEqual(want)
    })
  }
  for (const [name, about, want] of [
    ['an id', 'VTSF24', 'VTSF24'],
    ['lower case', 'vtsf24', 'VTSF24'],
    ['too long', 'VTSF245', null],
    ['prose', 'the ticket', null],
    ['null', null, null],
    ['a number', 123456, null],
  ] as const) {
    test(`about: ${name}`, () => {
      expect(filing({ about }).about).toBe(want)
    })
  }

  const f = (o: Partial<Filing>): Filing => ({ thread: null, title: 'Release', line: '', ticket: null, question: null, about: null, options: [], answered: [], ...o })
  test('the ticket and options ride with the question and go with it', () => {
    let ts = file([], f({ question: 'Antworte ja zu VTSF24?', about: 'VTSF24', options: ['ja', 'nein'] }), 1)
    expect(untitled(ts)).toEqual(['VTSF24'])
    ts = titled(ts, 'VTSF24', 'Release-Knopf')
    expect(untitled(ts)).toEqual([])
    expect(asksOf(ts)).toEqual([{ thread: 1, ticket: 'VTSF24', title: 'Release-Knopf', question: 'Antworte ja zu VTSF24?', options: ['ja', 'nein'] }])
    // A new question on the same thread replaces ticket, title and options.
    const again = file(ts, f({ thread: 1, question: 'Welche Farbe?' }), 2)
    expect(asksOf(again)).toEqual([{ thread: 1, title: 'Release', question: 'Welche Farbe?', options: [] }])
    // Answered by a filing, or by a pick: nothing of it is left.
    for (const done of [file(ts, f({ thread: 1, answered: [1] }), 2), answerThread(ts, new Set([askKey(asksOf(ts)[0]!)]), 2)]) {
      expect(asksOf(done)).toEqual([])
      expect(Object.keys(done[0]!).sort()).toEqual(['id', 'lastTurn', 'lines', 'title'])
    }
  })

  test('the thread\'s own ticket stands in where the question names none; asked last comes first', () => {
    const ts = file(file([], f({ title: 'A', ticket: 'AAAAAA', question: 'a?' }), 1), f({ title: 'B', question: 'b?' }), 2)
    expect(asksOf(ts).map(a => [a.ticket, a.title])).toEqual([[undefined, 'B'], ['AAAAAA', 'A']])
    expect(answerLine(asksOf(ts)[0]!, 'ja')).toBe('B: ja')
    expect(answerLine(asksOf(ts)[1]!, 'ja')).toBe('AAAAAA: ja')
  })

  test('the band opens the pane; a digit answers into the session and the question leaves', async ($, on) => {
    const w = world(on)
    w.shows['VTSF24'] = { title: 'Release-Knopf in Actions' }
    await startSession($)
    w.model = '{"thread": null, "title": "Release", "line": "Frage zu VTSF24", "ticket": null, "question": "Antworte ja zu VTSF24?", "about": "vtsf24", "options": ["ja", "nein, spaeter"], "answered": []}'
    await $.prompt.submit({ text: 'Was ist mit dem Release?', origin: { kind: 'composer' }, wait: false })
    await answer($, 'Naechster Schritt: antworte ja zu VTSF24')
    await w.clock.settle()
    const band = await $.ui.mount(BAND)
    const button = await band.find({ key: 'asks' })
    expect(button?.props.hotkey).toBe('q')
    await band.press({ key: 'asks' })
    expect(w.opened.at(-1)).toEqual({ id: 'cockpit-asks', title: 'Waiting for you', focus: true })
    const pane = await $.ui.mount(ASKS_PANE)
    const text = (await pane.find({ type: 'Box' }))!.text
    expect(text).toContain('VTSF24')
    expect(text).toContain('Release-Knopf in Actions')
    expect(text).toContain('Antworte ja zu VTSF24?')
    expect((await pane.find({ key: 'ask-1-0' }))?.props.hotkey).toBe('1')
    expect((await pane.find({ key: 'ask-1-1' }))?.props.hotkey).toBe('2')
    await pane.press({ key: 'ask-1-1' })
    await w.clock.settle()
    expect(w.submitted).toContain('VTSF24: nein, spaeter')
    // The pane stays: the question stands under 'Answered' now (CSQXKR).
    expect(w.closed).not.toContain('cockpit-asks')
    expect(await (await $.ui.mount(BAND)).find({ key: 'asks' })).toBeUndefined()
    await pane.unmount()
    const after = (await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text
    expect(after).toContain('No question is waiting for you.')
    expect(after).toContain('Answered')
  })

  test('a ticket jaira has no title for is asked about once, and the thread\'s title stands in', async ($, on) => {
    const w = world(on)
    await startSession($)
    w.model = '{"thread": null, "title": "Logo", "line": "Frage", "ticket": null, "question": "Wie gross?", "about": "ZZZZZZ", "answered": []}'
    for (let i = 0; i < 3; i++) {
      await $.prompt.submit({ text: `Logo ${i}?`, origin: { kind: 'composer' }, wait: false })
      await answer($, 'Wie gross?')
      await w.clock.settle()
      w.model = '{"thread": 1, "title": "Logo", "line": "noch offen", "ticket": null, "question": null, "answered": []}'
    }
    expect(ran(w, 'jaira', 'show', 'ZZZZZZ')).toHaveLength(1)
    expect((await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text).toContain('ZZZZZZ | Logo')
  })

  test('one button holds the focus: the newest question\'s first', async ($, on) => {
    const w = world(on)
    await startSession($)
    w.model = '{"thread": null, "title": "A", "line": "a", "ticket": null, "question": "a?", "options": ["x", "y"], "answered": []}'
    await $.prompt.submit({ text: 'a', origin: { kind: 'composer' }, wait: false })
    await answer($, 'a?')
    await w.clock.settle()
    w.model = '{"thread": null, "title": "B", "line": "b", "ticket": null, "question": "b?", "answered": []}'
    await $.prompt.submit({ text: 'b', origin: { kind: 'composer' }, wait: false })
    await answer($, 'b?')
    await w.clock.settle()
    const pane = await $.ui.mount(ASKS_PANE)
    const focused = (await pane.findAll({ type: 'Button' })).filter(b => b.props.autoFocus === true).map(b => b.key)
    expect(focused).toEqual(['ask-2-chat'])
  })

  test('a question with no options is answered in the chat, the prompt started with its ticket', async ($, on) => {
    const w = world(on)
    await startSession($)
    w.model = '{"thread": null, "title": "Logo", "line": "Frage", "ticket": "ABCDEF", "question": "Wie gross?", "answered": []}'
    await $.prompt.submit({ text: 'Logo?', origin: { kind: 'composer' }, wait: false })
    await answer($, 'Wie gross?')
    await w.clock.settle()
    const pane = await $.ui.mount(ASKS_PANE)
    // The ticket is the thread's own, and jaira was not asked for a title.
    expect((await pane.find({ type: 'Box' }))!.text).toContain('ABCDEF')
    expect(ran(w, 'jaira', 'show', 'ABCDEF')).toEqual([])
    await pane.press({ key: 'ask-1-chat' })
    expect(w.filled).toEqual(['ABCDEF: '])
    expect(w.submitted).toEqual([])
  })
})

describe('questions the teamlead writes, kept for the board (2AYQY0)', () => {
  const LIST = 'questions:/repo'
  const DIR = '/home/a/.jaira/questions/'
  const QUIET = '{"thread": null, "title": "T", "line": "l", "ticket": null, "question": null, "answered": []}'
  const Q = 'needs you: MG677R | Merge today?\nCI is green, one note is open.\n1. Yes (Recommended)\n2. Tomorrow'
  const paneText = async ($: Test$) => {
    const pane = await $.ui.mount(ASKS_PANE)
    const text = (await pane.find({ type: 'Box' }))!.text
    await pane.unmount()
    return text
  }
  const records = (w: World) => [...w.files].filter(([k]) => k.startsWith(DIR)).map(([, v]) => JSON.parse(v) as Record<string, unknown>)
  const says = async ($: Test$, w: World, text: string, reply: string) => {
    await $.prompt.submit({ text, origin: { kind: 'composer' }, wait: false })
    await answer($, reply)
    await w.clock.settle()
  }
  const told = (w: World) => w.contexts.flat().filter(c => c.startsWith('open questions'))
  const notes = (w: World, id = 'MG677R') => ran(w, 'jaira', 'note', id).map(r => r[3])

  test('stands whole in the pane after an agent\'s turn too, without a model call; several are kept one by one', async ($, on) => {
    const w = world(on)
    w.shows['MG677R'] = { title: 'cache key' }
    await startSession($)
    await answer($, `Worker is done.\n\n${Q}\n\nneeds you: Popup or page?`)
    await w.clock.settle()
    expect(w.modelCalls).toBe(0)
    const text = await paneText($)
    for (const part of ['MG677R', 'cache key', 'Merge today?', 'CI is green, one note is open.', 'Yes (Recommended)', 'Tomorrow', 'Popup or page?']) expect(text).toContain(part)
    expect(records(w).map(r => [r.ticket, r.title, r.question, r.recommended, r.answer])).toEqual([
      [null, 'Popup or page?', 'Popup or page?', null, null],
      ['MG677R', 'cache key', 'Merge today?\nCI is green, one note is open.', 'Yes (Recommended)', null],
    ])
  })

  // DTC767: with the lane jaira tells, once the session is over, that the ticket moved on.
  for (const [where, status, lane] of [['in a person\'s lane', 'signoff', 'signoff'], ['an agent works', 'in-progress', null]] as const) {
    test(`the record says the lane of a ticket ${where}: ${lane}`, async ($, on) => {
      const w = world(on)
      w.shows['MG677R'] = { title: 'cache key', status }
      await startSession($)
      await answer($, Q)
      await w.clock.settle()
      expect(records(w).map(r => [r.ticket, r.lane])).toEqual([['MG677R', lane]])
    })
  }

  test('the cheap model reads only the rest of the answer, and still finds a question in another form', async ($, on) => {
    const w = world(on)
    await startSession($)
    w.model = '{"thread": null, "title": "Logo", "line": "l", "ticket": null, "question": "Wie gross?", "answered": []}'
    await says($, w, 'Und das Logo?', `Wie gross?\n\n${Q}`)
    expect(w.modelCalls).toBe(1)
    expect(w.prompts[0]).not.toContain('CI is green')
    const text = await paneText($)
    expect(text).toContain('Wie gross?')
    expect(text).toContain('Merge today?')
  })

  test('a new session of the project shows them at once, with the last answers, and tells the model in one line', async ($, on) => {
    const thread = { id: 4, title: 'Merge today?', lines: [], question: 'Merge today?', written: true, body: 'CI is green.', about: 'MG677R', aboutTitle: 'cache key', options: ['Yes', 'No'], askedAt: 900_000, lastTurn: 7, session: 'gone' }
    const subject = { id: 5, title: 'talked about elsewhere', lines: [], lastTurn: 1, session: 'gone' }
    const over = { thread: 3, title: 'Logo', question: 'Logo?', options: ['a'], answer: 'the blue one', answeredAt: 950_000, settled: 'answered' }
    const w = world(on, { store: { [LIST]: { threads: [thread, subject], done: [over] } } })
    w.model = QUIET
    await startSession($)
    const text = await paneText($)
    for (const part of ['Merge today?', 'CI is green.', 'Yes', 'Logo?', 'the blue one']) expect(text).toContain(part)
    expect((await $.command.run(typed('threads'))).text).not.toContain('talked about elsewhere')
    await says($, w, 'Hallo', 'ok')
    await says($, w, 'Und weiter?', 'ok')
    // Once: the list has not changed since.
    expect(told(w)).toEqual(['open questions to the person (whole in /home/a/.jaira/questions): MG677R Merge today?'])
    const pane = await $.ui.mount(ASKS_PANE)
    await pane.press({ key: 'ask-4-done' })
    await w.clock.settle()
    await says($, w, 'Gut', 'ok')
    expect(told(w).slice(1)).toEqual(['open questions to the person: none'])
    expect(records(w)).toMatchObject([{ answer: null, settled: 'dismissed' }])
    expect(notes(w)).toEqual([])
  })

  test('a prompt that never entered did not tell the model', async ($, on) => {
    const w = world(on)
    w.model = QUIET
    await startSession($)
    await answer($, Q)
    await w.clock.settle()
    w.drops = true
    await $.prompt.submit({ text: 'a', origin: { kind: 'composer' }, wait: false })
    w.drops = false
    await $.prompt.submit({ text: 'b', origin: { kind: 'composer' }, wait: false })
    expect(told(w)).toHaveLength(2)
  })

  test('no question: nothing is added to a prompt', async ($, on) => {
    const w = world(on)
    w.model = QUIET
    await startSession($)
    await says($, w, 'Hallo', 'ok')
    expect(told(w)).toEqual([])
  })

  for (const [name, reply, model, want] of [
    ['by its number, as the cheap model quotes it', 'gut, 2 bitte', '{"thread": 1, "title": "T", "line": "l", "question": null, "answered": [{"thread": 1, "answer": "2"}]}', 'Tomorrow'],
    ['in words the model made up: the message itself', 'lieber nicht', '{"thread": 1, "title": "T", "line": "l", "question": null, "answered": [{"thread": 1, "answer": "yes"}]}', 'lieber nicht'],
    ['after the prompt\'s opening words, with no model needed', 'MG677R Merge today?: 1', 'broken', 'Yes (Recommended)'],
  ] as const) {
    test(`an answer in the chat goes onto the ticket and into the record: ${name}`, async ($, on) => {
      const w = world(on)
      await startSession($)
      await answer($, Q)
      await w.clock.settle()
      await w.clock.advance(5 * 60_000)
      w.model = model
      await says($, w, reply, 'ok')
      expect(notes(w)).toEqual([`answer: Merge today? -> ${want}`])
      expect(records(w)).toMatchObject([{ answer: want, settled: 'answered', waited_min: 5 }])
      expect(await paneText($)).toContain('No question is waiting for you.')
    })
  }

  test('a pick in the pane is noted on the ticket and names the question to the session', async ($, on) => {
    const w = world(on)
    await startSession($)
    await answer($, Q)
    await w.clock.settle()
    await (await $.ui.mount(ASKS_PANE)).press({ key: 'ask-1-1' })
    await w.clock.settle()
    expect(w.submitted).toContain('MG677R Merge today?: Tomorrow')
    expect(notes(w)).toEqual(['answer: Merge today? -> Tomorrow'])
    expect(records(w)).toMatchObject([{ answer: 'Tomorrow', followed: false }])
  })

  test('a question asked again in the turn that answered another stays open', async ($, on) => {
    const w = world(on)
    await startSession($)
    await answer($, Q)
    await w.clock.settle()
    w.model = '{"thread": 1, "title": "T", "line": "l", "question": null, "answered": [{"thread": 1, "answer": "hm"}]}'
    await says($, w, 'hm', Q)
    expect(await paneText($)).toContain('? Merge today?')
    expect(notes(w)).toEqual([])
  })

  const DIALOG = { tool: 'AskUserQuestion', questions: [{ question: 'Merge MG677R?', header: 'Merge', multiSelect: false, options: [{ label: 'Yes', description: 'today' }, { label: 'No', description: 'later' }] }] } as never
  test('AskUserQuestion: what the person picked is recorded and noted', async ($, on) => {
    const w = world(on)
    w.answer = 'No'
    await startSession($)
    expect((await $.tool.call(DIALOG)).text).toBe('No')
    await w.clock.settle()
    expect(w.asked).toHaveLength(1)
    expect(notes(w)).toEqual(['answer: Merge MG677R? -> No - later'])
    expect(records(w)).toMatchObject([{ question: 'Merge MG677R?', options: ['Yes - today', 'No - later'], answer: 'No - later' }])
    expect(await paneText($)).toContain('No question is waiting for you.')
  })
  test('AskUserQuestion dismissed: the question stays open in the pane', async ($, on) => {
    const w = world(on)
    w.answer = ''
    await startSession($)
    await $.tool.call(DIALOG)
    await w.clock.settle()
    expect(await paneText($)).toContain('? Merge MG677R?')
  })
  test('a worker asking in its own tab: recorded, on no list', async ($, on) => {
    const w = world(on)
    w.answer = 'Yes'
    await startSession($)
    await $.prompt.submit({ text: '/jaira-worker K7P2QX', origin: { kind: 'composer' }, wait: false })
    await $.tool.call(DIALOG)
    expect(records(w)).toMatchObject([{ ticket: 'MG677R', answer: 'Yes - today' }])
    expect(w.store.has(LIST)).toBe(false)
  })

  test('two sessions writing at once: neither question is lost', async ($, on) => {
    const w = world(on)
    await startSession($)
    w.beforeSet = store => store.set(LIST, { threads: [{ id: 1, title: 'theirs?', lines: [], question: 'theirs?', written: true, options: [], askedAt: 1, lastTurn: 1, session: 'other' }], done: [] })
    await answer($, Q)
    await w.clock.settle()
    const { threads } = w.store.get(LIST) as { threads: { id: number; question: string }[] }
    expect(threads.map(x => [x.id, x.question])).toEqual([[1, 'theirs?'], [2, 'Merge today?']])
    expect(await paneText($)).toContain('theirs?')
  })
  test('what another session answered leaves this one\'s pane within the minute', async ($, on) => {
    const w = world(on)
    await startSession($)
    await answer($, Q)
    await w.clock.settle()
    w.store.set(LIST, { threads: [], done: [] })
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(await paneText($)).toContain('No question is waiting for you.')
  })

  // Another session settled the question, or put another one on its thread,
  // since it was drawn or read here.
  const changed: [string, unknown[]][] = [
    ['gone', []],
    ['replaced', [{ id: 1, title: 'Drop?', lines: [], question: 'Drop the table?', written: true, about: 'K7P2QX', aboutTitle: 'x', options: ['Yes (Recommended)', 'No'], askedAt: 2_000_000, lastTurn: 1, session: 'other' }]],
  ]
  for (const [how, threads] of changed) {
    test(`a pick on a question ${how} by now answers nothing and says so`, async ($, on) => {
      const w = world(on)
      await startSession($)
      await answer($, Q)
      await w.clock.settle()
      const pane = await $.ui.mount(ASKS_PANE)
      w.store.set(LIST, { threads, done: [] })
      await pane.press({ key: 'ask-1-0' })
      await w.clock.settle()
      expect(w.submitted).toEqual([])
      expect(ran(w, 'jaira', 'note')).toEqual([])
      expect(w.toasts.some(x => x.startsWith('That question is no longer open'))).toBe(true)
      expect((w.store.get(LIST) as { threads: unknown[] }).threads).toHaveLength(threads.length)
    })
    test(`the chat's answer to a question ${how} while the model was asked is no other question's`, async ($, on) => {
      const w = world(on)
      await startSession($)
      await answer($, Q)
      await w.clock.settle()
      w.model = '{"thread": null, "title": "T", "line": "l", "question": null, "answered": [{"thread": 1, "answer": "ja"}]}'
      w.modelHeld = []
      await $.prompt.submit({ text: 'ja', origin: { kind: 'composer' }, wait: false })
      await answer($, 'ok')
      await w.clock.settle()
      w.store.set(LIST, { threads, done: [] })
      w.modelHeld.splice(0).forEach(go => go())
      await w.clock.settle()
      expect(ran(w, 'jaira', 'note')).toEqual([])
      expect(w.toasts.some(x => x.startsWith('That question is no longer open'))).toBe(true)
      expect((w.store.get(LIST) as { threads: { question?: string }[] }).threads.filter(x => x.question !== undefined)).toHaveLength(threads.length)
    })
    for (const [form, text] of [['in the person\'s words', 'ja'], ['with the question named', 'MG677R Popup or page?: ja']] as const) {
      test(`the chat's answer ${form} to a question ${how} during the turn is no other question's, and that is said`, async ($, on) => {
        const w = world(on)
        await startSession($)
        await answer($, 'needs you: MG677R | Popup or page?')
        await w.clock.settle()
        w.model = '{"thread": null, "title": "T", "line": "l", "question": null, "answered": [{"thread": 1, "answer": "ja"}]}'
        await $.prompt.submit({ text, origin: { kind: 'composer' }, wait: false })
        w.store.set(LIST, { threads, done: [] })
        await w.clock.advance(61_000)
        await answer($, 'ok')
        await w.clock.settle()
        expect(ran(w, 'jaira', 'note')).toEqual([])
        expect(w.toasts.some(x => x.startsWith('That question is no longer open'))).toBe(true)
        expect((w.store.get(LIST) as { threads: { question?: string }[] }).threads.filter(x => x.question !== undefined)).toHaveLength(threads.length)
      })
    }
  }
  for (const text of ['yes', 'MG677R Accept?: yes']) {
    test(`'${text}' in the chat, and the same turn moves the ticket on: the answer is kept`, async ($, on) => {
      const w = world(on)
      w.shows['MG677R'] = { status: 'signoff', title: 'x' }
      await startSession($)
      await answer($, 'needs you: MG677R | Accept?')
      await w.clock.settle()
      w.model = '{"thread": null, "title": "T", "line": "l", "question": null, "answered": [{"thread": 1, "answer": "yes"}]}'
      await $.prompt.submit({ text, origin: { kind: 'composer' }, wait: false })
      w.shows['MG677R'] = { status: 'done', title: 'x' }
      w.tickets = w.tickets.filter(x => (x as { handle: string }).handle !== 'MG677R')
      await answer($, 'Accepted.')
      await w.clock.settle()
      expect(notes(w)).toEqual(['answer: Accept? -> yes'])
      expect(records(w)).toMatchObject([{ question: 'Accept?', answer: 'yes', settled: 'answered' }])
      expect(w.toasts.filter(x => x.startsWith('That question'))).toEqual([])
    })
  }
  test('answered in the chat and in a dialog of the same turn: the dialog\'s answer stands, and that is said', async ($, on) => {
    const w = world(on)
    w.answer = 'Yes'
    await startSession($)
    await answer($, 'needs you: MG677R | Merge now?')
    await w.clock.settle()
    w.model = '{"thread": null, "title": "T", "line": "l", "question": null, "answered": [{"thread": 1, "answer": "yes"}]}'
    await $.prompt.submit({ text: 'yes', origin: { kind: 'composer' }, wait: false })
    await $.tool.call({ tool: 'AskUserQuestion', questions: [{ question: 'Merge now?', header: 'MG677R', multiSelect: false, options: [{ label: 'Yes', description: '' }, { label: 'No', description: '' }] }] } as never)
    await answer($, 'ok')
    await w.clock.settle()
    expect(notes(w)).toEqual(['answer: Merge now? -> Yes'])
    expect(w.toasts.filter(x => x.startsWith('That question'))).toEqual(['That question already has an answer: Yes. A second one was not filed.'])
  })
  test('the reply asks another ticket the same words: the answer still settles the first', async ($, on) => {
    const w = world(on)
    await startSession($)
    await answer($, 'needs you: MG677R | Accept?')
    await w.clock.settle()
    w.model = '{"thread": null, "title": "T", "line": "l", "question": null, "answered": [{"thread": 1, "answer": "yes"}]}'
    await says($, w, 'yes', 'needs you: K7P2QX | Accept?')
    expect(notes(w)).toEqual(['answer: Accept? -> yes'])
    expect(notes(w, 'K7P2QX')).toEqual([])
  })
  test('a dialog opened after the person wrote, and left open, is not answered by it', async ($, on) => {
    const w = world(on)
    w.model = '{"thread": null, "title": "T", "line": "l", "question": null, "answered": [{"thread": 1, "answer": "ja"}]}'
    await startSession($)
    await $.prompt.submit({ text: 'ja', origin: { kind: 'composer' }, wait: false })
    await $.tool.call({ tool: 'AskUserQuestion', questions: [{ question: 'Drop the table?', header: 'K7P2QX', multiSelect: false, options: [{ label: 'Yes', description: '' }, { label: 'No', description: '' }] }] } as never)
    await answer($, 'ok')
    await w.clock.settle()
    expect(ran(w, 'jaira', 'note')).toEqual([])
    expect(await paneText($)).toContain('? Drop the table?')
  })
  test('AskUserQuestion answers its own question, not another ticket\'s in the same words', async ($, on) => {
    const w = world(on)
    w.answer = 'Yes'
    await startSession($)
    await answer($, 'needs you: K7P2QX | Merge now?')
    await w.clock.settle()
    await $.tool.call({ tool: 'AskUserQuestion', questions: [{ question: 'Merge now?', header: 'MG677R', multiSelect: false, options: [{ label: 'Yes', description: '' }, { label: 'No', description: '' }] }] } as never)
    await w.clock.settle()
    expect(notes(w, 'K7P2QX')).toEqual([])
    expect(notes(w)).toEqual(['answer: Merge now? -> Yes'])
    expect(await paneText($)).toContain('? Merge now?')
  })
  test('/clear starts another session: the model is reminded there', async ($, on) => {
    const w = world(on)
    w.model = QUIET
    await startSession($)
    await answer($, Q)
    await w.clock.settle()
    await says($, w, 'a', 'ok')
    w.session = 'fedcba987654'
    await says($, w, 'b', 'ok')
    expect(told(w)).toHaveLength(2)
  })

  test('the store refusing: the question still shows here, is recorded, and the person is told', async ($, on) => {
    const w = world(on)
    w.storeRefuses = 'questions:'
    await startSession($)
    await answer($, Q)
    await w.clock.settle()
    expect(await paneText($)).toContain('Merge today?')
    expect(records(w)).toHaveLength(1)
    expect(w.toasts.some(x => x.includes('could not be stored'))).toBe(true)
  })
  test('a ticket that takes no note: the person is told, the answer is recorded', async ($, on) => {
    const w = world(on)
    w.worktrees = ''
    w.disk['@/repo'] = 'ref-only'
    w.pullFails = 'jaira: held by somebody else'
    await startSession($)
    await answer($, Q)
    await w.clock.settle()
    await (await $.ui.mount(ASKS_PANE)).press({ key: 'ask-1-0' })
    await w.clock.settle()
    expect(w.toasts.some(x => x.startsWith('Your answer is not on MG677R'))).toBe(true)
    expect(records(w)).toMatchObject([{ followed: true }])
  })

  test('the list an older build kept for this session moves into the project\'s, numbered on', async ($, on) => {
    const old = { id: 1, title: 'Alt', lines: [], question: 'alt?', lastTurn: 3 }
    const theirs = { id: 1, title: 'Neu', lines: [], question: 'neu?', lastTurn: 1, session: 'x' }
    const w = world(on, { store: { 'threads:abcdef12': { turn: 3, threads: [old] }, [LIST]: { threads: [theirs], done: [] } } })
    await startSession($)
    expect((w.store.get(LIST) as { threads: { id: number }[] }).threads.map(x => x.id)).toEqual([1, 2])
    expect(w.store.get('threads:abcdef12')).toEqual({ turn: 3 })
    const text = await paneText($)
    expect(text).toContain('alt?')
    expect(text).toContain('neu?')
  })

  test('the answer on a ticket\'s own question is recorded too', async ($, on) => {
    const w = world(on)
    w.shows['K7P2QX'] = { updated_at: new Date(1_000_000 - 30 * 60_000).toISOString() }
    w.tickets = [SIGNOFF, { ...HUMAN, question: 'Figurenblatt ok? 1) ja, so (Recommended) 2) Variante B' }, WORKING]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'answer-K7P2QX' })
    await (await $.ui.mount(EXPLANATION('Answer on K7P2QX'))).press({ key: 'pick-K7P2QX-2' })
    await w.clock.settle()
    expect(records(w)).toMatchObject([{ ticket: 'K7P2QX', question: 'Figurenblatt ok?', options: ['ja, so (Recommended)', 'Variante B'], answer: 'Variante B', followed: false, waited_min: 30 }])
  })
  test('a ticket\'s question that is options alone is recorded with all of them', async ($, on) => {
    const w = world(on)
    w.tickets = [SIGNOFF, { ...HUMAN, question: '1) red (Recommended) 2) blue' }, WORKING]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'answer-K7P2QX' })
    await (await $.ui.mount(EXPLANATION('Answer on K7P2QX'))).press({ key: 'pick-K7P2QX-1' })
    await w.clock.settle()
    expect(records(w)).toMatchObject([{ question: '1) red (Recommended) 2) blue', options: ['red (Recommended)', 'blue'], followed: true }])
  })
})

describe('settling questions, their times and Translate (CSQXKR)', () => {
  const f = (o: Partial<Filing>): Filing => ({ thread: null, title: 'Release', line: '', ticket: null, question: null, about: null, options: [], answered: [], ...o })
  const NOW = new Date(2026, 10, 24, 9, 30).getTime()

  test('a question remembers when it was asked; the lane is read with the title', () => {
    let ts = file([], f({ question: 'Annehmen?', about: 'MG677R' }), 1, NOW)
    expect(ts[0]!.askedAt).toBe(NOW)
    ts = titled(ts, 'MG677R', 'cache key', 'signoff')
    expect(ts[0]!.aboutLane).toBe('signoff')
    expect(watched(ts)).toEqual(['MG677R'])
    expect(asksOf(ts)[0]!.askedAt).toBe(NOW)
  })

  for (const [name, lane, settles] of [
    ['same lane', 'signoff', false],
    ['moved on to done', 'done', true],
    ['given back', 'in-progress', true],
    ['jaira no longer knows it', null, true],
  ] as const) {
    test(`lane after: ${name}`, () => {
      const ts = titled(file([], f({ question: 'Annehmen?', about: 'MG677R' }), 1, NOW), 'MG677R', 'cache key', 'signoff')
      expect(asksOf(moved(ts, new Map([['MG677R', lane]]), 2)).length).toBe(settles ? 0 : 1)
    })
  }

  test('a ticket not read this round, or one whose lane was never read, keeps its question', () => {
    const ts = titled(file([], f({ question: 'Annehmen?', about: 'MG677R' }), 1, NOW), 'MG677R', 'cache key', 'signoff')
    expect(asksOf(moved(ts, new Map(), 2)).length).toBe(1)
    const unread = file([], f({ question: 'Annehmen?', about: 'MG677R' }), 1, NOW)
    expect(watched(unread)).toEqual([])
    expect(asksOf(moved(unread, new Map([['MG677R', 'done']]), 2)).length).toBe(1)
  })

  test('what a change settled carries both times; a day later it is gone', () => {
    const before = file([], f({ question: 'a?', options: ['x'] }), 1, NOW - 60_000)
    const done = settled(before, answerThread(before, new Set([askKey(asksOf(before)[0]!)]), 2), NOW)
    expect(done).toEqual([{ thread: 1, title: 'Release', question: 'a?', options: ['x'], askedAt: NOW - 60_000, answeredAt: NOW }])
    // A new question on the same thread settles the one it replaces.
    expect(settled(before, file(before, f({ thread: 1, question: 'b?' }), 2, NOW), NOW).map(a => a.question)).toEqual(['a?'])
    expect(settled(before, before, NOW)).toEqual([])
    expect(recent(done, NOW + ANSWERED_MS - 1)).toHaveLength(1)
    expect(recent(done, NOW + ANSWERED_MS)).toEqual([])
  })

  test('thirty threads at most: the one touched longest ago goes, never one whose question waits', () => {
    let ts: ReturnType<typeof file> = []
    ts = file(ts, f({ title: 'T1', question: 'still waiting?' }), 1, NOW)
    for (let i = 2; i <= 30; i++) ts = file(ts, f({ title: `T${i}` }), i, NOW)
    // Thread 2 is touched again: thread 3 is now the one touched longest ago.
    ts = file(ts, f({ thread: 2, line: 'again' }), 31, NOW)
    const after = file(ts, f({ title: 'T31' }), 32, NOW)
    expect(after).toHaveLength(30)
    expect(after.map(t => t.id)).toContain(1)
    expect(after.map(t => t.id)).toContain(2)
    expect(after.map(t => t.id)).not.toContain(3)
    expect(asksOf(after).map(a => a.question)).toEqual(['still waiting?'])
    expect(settled(ts, after, NOW)).toEqual([])
  })

  test('over thirty, the newest thread is kept, so no id is handed out twice', () => {
    let ts: ReturnType<typeof file> = []
    for (let i = 1; i <= 30; i++) ts = file(ts, f({ title: `T${i}`, question: `q${i}?` }), i, NOW)
    ts = file(ts, f({ title: 'Plain' }), 31, NOW)
    ts = file(ts, f({ thread: 1, line: 'again' }), 32, NOW)
    expect(ts.find(t => t.id === 31)?.title).toBe('Plain')
    ts = file(ts, f({ title: 'Other' }), 33, NOW)
    expect(new Set(ts.map(t => t.id)).size).toBe(ts.length)
    expect(ts.find(t => t.title === 'Other')!.id).toBe(32)
  })

  test('thirty threads all waiting on a question: none is dropped', () => {
    let ts: ReturnType<typeof file> = []
    for (let i = 1; i <= 30; i++) ts = file(ts, f({ title: `T${i}`, question: `q${i}?` }), i, NOW)
    expect(file(ts, f({ title: 'T31' }), 31, NOW)).toHaveLength(31)
  })

  test('a thread dropped to keep thirty is not answered by settled()', () => {
    const before = file([], f({ question: 'q?' }), 1, NOW)
    expect(settled(before, [], NOW)).toEqual([])
  })

  test('the same question asked again keeps when it was first asked; another question is asked now', () => {
    const before = file([], f({ question: 'a?' }), 1, NOW - 60_000)
    expect(file(before, f({ thread: 1, question: 'a?' }), 2, NOW)[0]!.askedAt).toBe(NOW - 60_000)
    expect(file(before, f({ thread: 1, question: 'b?' }), 2, NOW)[0]!.askedAt).toBe(NOW)
    expect(settled(before, file(before, f({ thread: 1, question: 'a?' }), 2, NOW), NOW)).toEqual([])
  })

  test('times: today by the clock, another day with its date', () => {
    expect(whenOf(new Date(2026, 10, 24, 7, 12).getTime(), NOW)).toBe('today 07:12')
    expect(whenOf(new Date(2026, 10, 23, 21, 40).getTime(), NOW)).toBe('23.11. 21:40')
    expect(whenOf(new Date(2026, 0, 5, 0, 5).getTime(), NOW)).toBe('05.01. 00:05')
  })

  test('the classifier keeps the question in its own words; Translate asks for every text at once', () => {
    expect(classifyPrompt([], 'h', 'a', true)).toContain("quoted in the assistant's own words and language, never translated")
    const p = asksTranslatePrompt('Русский', ['Annehmen?', 'ja'])
    expect(p).toContain('into Русский')
    expect(p.split('\n').at(-1)).toBe('["Annehmen?","ja"]')
  })

  const ask = async ($: Test$, w: World, model: string, text = 'q') => {
    w.model = model
    await $.prompt.submit({ text, origin: { kind: 'composer' }, wait: false })
    await answer($, 'Frage')
    await w.clock.settle()
  }

  test('a question on a ticket goes to Answered once the ticket leaves the lane it was asked in', async ($, on) => {
    const w = world(on)
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Cache", "line": "Frage", "ticket": null, "question": "MG677R annehmen?", "about": "MG677R", "options": ["ja", "nein"], "answered": []}')
    // Still in signoff a minute later: it stays open.
    await w.clock.advance(60_000)
    await w.clock.settle()
    const pane = await $.ui.mount(ASKS_PANE)
    let text = (await pane.find({ type: 'Box' }))!.text
    expect(text).toContain('? MG677R annehmen?')
    expect(text).not.toContain('Answered')
    await pane.unmount()
    // Accepted in the Acceptance pane: the board says done.
    w.tickets = [{ ...SIGNOFF, status: 'done' }, HUMAN, WORKING]
    await w.clock.advance(60_000)
    await w.clock.settle()
    text = (await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text
    expect(text).toContain('No question is waiting for you.')
    expect(text).toMatch(/Answered[\s\S]*MG677R annehmen\?/)
    expect(text).toMatch(/asked today \d\d:\d\d · answered today \d\d:\d\d/)
    expect(w.submitted).toEqual([])
  })

  test('a filed-away ticket jaira lists nowhere is asked of jaira once and settles the question', async ($, on) => {
    const w = world(on)
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Cache", "line": "Frage", "ticket": null, "question": "MG677R annehmen?", "about": "MG677R", "answered": []}')
    w.tickets = [HUMAN, WORKING]
    // jaira show still finds a ticket in the logbook, as done.
    w.shows.MG677R = { status: 'done' }
    const shows = ran(w, 'jaira', 'show', 'MG677R').length
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(ran(w, 'jaira', 'show', 'MG677R').length).toBeGreaterThan(shows)
    expect((await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text).toContain('No question is waiting for you.')
  })

  test('a listed lane other than the one asked in is read again with jaira show before it settles anything', async ($, on) => {
    const w = world(on)
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Cache", "line": "Frage", "ticket": null, "question": "MG677R annehmen?", "about": "MG677R", "answered": []}')
    // The list read at the start of a refresh is older than the question:
    // jaira show, read now, still says signoff.
    w.tickets = [{ ...SIGNOFF, status: 'in-progress' }, HUMAN, WORKING]
    w.shows.MG677R = { status: 'signoff' }
    const shows = ran(w, 'jaira', 'show', 'MG677R').length
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(ran(w, 'jaira', 'show', 'MG677R').length).toBeGreaterThan(shows)
    const pane = await $.ui.mount(ASKS_PANE)
    expect((await pane.find({ type: 'Box' }))!.text).toContain('? MG677R annehmen?')
    await pane.unmount()
    // jaira show agrees with the list: now it settles.
    w.shows.MG677R = {}
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect((await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text).toContain('No question is waiting for you.')
  })

  test('a jaira show that exits 0 without a lane that can be read settles nothing', async ($, on) => {
    const w = world(on)
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Cache", "line": "Frage", "ticket": null, "question": "MG677R annehmen?", "about": "MG677R", "answered": []}')
    w.tickets = [HUMAN, WORKING]
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect((await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text).toContain('? MG677R annehmen?')
  })

  for (const [exit, settles] of [[1, false], [5, true]] as const) {
    test(`a ticket in no list whose jaira show exits ${exit}: ${settles ? 'gone, the question settles' : 'not known, the question stays'}`, async ($, on) => {
      const w = world(on)
      await startSession($)
      await ask($, w, '{"thread": null, "title": "Cache", "line": "Frage", "ticket": null, "question": "MG677R annehmen?", "about": "MG677R", "answered": []}')
      w.tickets = [HUMAN, WORKING]
      w.showExit = { MG677R: exit }
      await w.clock.advance(60_000)
      await w.clock.settle()
      const text = (await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text
      if (settles) expect(text).toContain('No question is waiting for you.')
      else expect(text).toContain('? MG677R annehmen?')
    })
  }

  test('x settles a question without a word into the session; it stands dimmed under Answered with both times', async ($, on) => {
    const w = world(on)
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Logo", "line": "Frage", "ticket": null, "question": "Wie gross?", "options": ["gross"], "answered": []}')
    let pane = await $.ui.mount(ASKS_PANE)
    expect((await pane.find({ type: 'Box' }))!.text).toMatch(/Logo \| asked today \d\d:\d\d/)
    const x = await pane.find({ key: 'ask-1-done' })
    expect(x?.props.hotkey).toBe('x')
    await pane.press({ key: 'ask-1-done' })
    await w.clock.settle()
    expect(w.submitted).toEqual([])
    expect(w.filled).toEqual([])
    await pane.unmount()
    pane = await $.ui.mount(ASKS_PANE)
    const answered = (await pane.findAll({ type: 'Text' })).filter(x => /Wie gross\?|Answered|answered today/.test(x.text))
    expect(answered.length).toBeGreaterThan(0)
    for (const x of answered) expect(x.props.dimColor).toBe(true)
    // No option of a settled question can be picked any more.
    expect(await pane.find({ key: 'ask-1-0' })).toBeUndefined()
  })

  test('settled questions are kept across a restart, and one settled a day ago is no longer shown', async ($, on) => {
    const settledAt = (ms: number) => ({ thread: 1, title: 'Logo', question: `vor ${ms}?`, options: [], answeredAt: 1_000_000 - ms })
    world(on, { store: { 'threads:abcdef12': { turn: 1, threads: [], done: [settledAt(ANSWERED_MS - 60_000), settledAt(ANSWERED_MS)] } } })
    await startSession($)
    const text = (await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text
    expect(text).toContain(`vor ${ANSWERED_MS - 60_000}?`)
    expect(text).not.toContain(`vor ${ANSWERED_MS}?`)
  })

  test('the pane opens on the original; t translates every question at once, t again shows the original', async ($, on) => {
    const w = world(on)
    w.files.set('/home/a/.jaira/settings.json', JSON.stringify({ language: 'Русский' }))
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Logo", "line": "Frage", "ticket": null, "question": "Wie gross?", "options": ["gross", "klein"], "answered": []}')
    await ask($, w, '{"thread": null, "title": "Farbe", "line": "Frage", "ticket": null, "question": "Welche Farbe?", "answered": []}', 'r')
    const calls = w.modelCalls
    await (await $.ui.mount(BAND)).press({ key: 'asks' })
    let pane = await $.ui.mount(ASKS_PANE)
    expect((await pane.find({ type: 'Box' }))!.text).toContain('Wie gross?')
    expect(w.modelCalls).toBe(calls)
    const button = await pane.find({ key: 'asks-translate' })
    expect(button?.props.hotkey).toBe('t')
    expect(button?.props.label).toBe('Translate')
    w.translations = { 'Wie gross?': 'Какой размер?', gross: 'большой', klein: 'маленький', 'Welche Farbe?': 'Какой цвет?' }
    await pane.press({ key: 'asks-translate' })
    await w.clock.settle()
    expect(w.modelCalls).toBe(calls + 1)
    await pane.unmount()
    pane = await $.ui.mount(ASKS_PANE)
    const shown = (await pane.find({ type: 'Box' }))!.text
    expect(shown).toContain('Какой размер?')
    expect(shown).toContain('Какой цвет?')
    expect(shown).toContain('маленький')
    expect((await pane.find({ key: 'asks-translate' }))?.props.label).toBe('Original')
    // A pick sends the option as the assistant worded it.
    await pane.press({ key: 'ask-1-1' })
    await w.clock.settle()
    expect(w.submitted).toContain('Logo: klein')
    await pane.press({ key: 'asks-translate' })
    await pane.unmount()
    const back = (await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text
    expect(back).toContain('Welche Farbe?')
    expect(back).not.toContain('Какой цвет?')
  })

  test('a question filed while Translate is out is translated once that call is back', async ($, on) => {
    const w = world(on)
    w.files.set('/home/a/.jaira/settings.json', JSON.stringify({ language: 'Русский' }))
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Logo", "line": "Frage", "ticket": null, "question": "Wie gross?", "answered": []}')
    await (await $.ui.mount(BAND)).press({ key: 'asks' })
    const pane = await $.ui.mount(ASKS_PANE)
    w.translations = { 'Wie gross?': 'Какой размер?', 'Welche Farbe?': 'Какой цвет?' }
    const held: (() => void)[] = []
    w.modelHeld = held
    await pane.press({ key: 'asks-translate' })
    await w.clock.settle()
    expect(held).toHaveLength(1)
    w.modelHeld = undefined
    await ask($, w, '{"thread": null, "title": "Farbe", "line": "Frage", "ticket": null, "question": "Welche Farbe?", "answered": []}', 'r')
    held.shift()!()
    await w.clock.settle()
    await pane.unmount()
    const shown = (await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text
    expect(shown).toContain('Какой размер?')
    expect(shown).toContain('Какой цвет?')
  })

  test('t pressed again while Translate is out starts no second call; the one out still lands', async ($, on) => {
    const w = world(on)
    w.files.set('/home/a/.jaira/settings.json', JSON.stringify({ language: 'Русский' }))
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Logo", "line": "Frage", "ticket": null, "question": "Wie gross?", "answered": []}')
    await (await $.ui.mount(BAND)).press({ key: 'asks' })
    const pane = await $.ui.mount(ASKS_PANE)
    w.translations = { 'Wie gross?': 'Какой размер?' }
    const held: (() => void)[] = []
    w.modelHeld = held
    const calls = w.modelCalls
    for (let i = 0; i < 3; i++) {
      await pane.press({ key: 'asks-translate' })
      await w.clock.settle()
    }
    // Closed and opened again, t still starts no second call.
    await pane.unmount()
    await (await $.ui.mount(BAND)).press({ key: 'asks' })
    const again = await $.ui.mount(ASKS_PANE)
    await again.press({ key: 'asks-translate' })
    await w.clock.settle()
    expect(held).toHaveLength(1)
    expect(w.modelCalls).toBe(calls + 1)
    w.modelHeld = undefined
    held.shift()!()
    await w.clock.settle()
    await again.unmount()
    expect((await (await $.ui.mount(ASKS_PANE)).find({ type: 'Box' }))!.text).toContain('Какой размер?')
  })

  test('a Translate call that throws frees t: the next press asks again', async ($, on) => {
    const w = world(on)
    w.files.set('/home/a/.jaira/settings.json', JSON.stringify({ language: 'Русский' }))
    w.storeRefuses = 'rephrased:'
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Logo", "line": "Frage", "ticket": null, "question": "Wie gross?", "answered": []}')
    await (await $.ui.mount(BAND)).press({ key: 'asks' })
    const pane = await $.ui.mount(ASKS_PANE)
    w.translations = { 'Wie gross?': 'Какой размер?' }
    const calls = w.modelCalls
    await pane.press({ key: 'asks-translate' })
    await w.clock.settle()
    expect((await pane.find({ key: 'asks-translate' }))?.props.label).toBe('Translate')
    await pane.press({ key: 'asks-translate' })
    await w.clock.settle()
    expect(w.modelCalls).toBe(calls + 2)
  })

  test('without a language set there is no Translate', async ($, on) => {
    const w = world(on)
    await startSession($)
    await ask($, w, '{"thread": null, "title": "Logo", "line": "Frage", "ticket": null, "question": "Wie gross?", "answered": []}')
    await (await $.ui.mount(BAND)).press({ key: 'asks' })
    expect(await (await $.ui.mount(ASKS_PANE)).find({ key: 'asks-translate' })).toBeUndefined()
  })
})

describe('a session that carries a ticket', () => {
  const START = { text: '/jaira-worker MG677R --parent jaira-4c', origin: { kind: 'composer' }, wait: false } as const

  test('passes every agent message on as it was written', async ($, on) => {
    world(on, { herdr: true })
    await startSession($)
    await $.prompt.submit(START)
    const order = 'Ticket MG677R: review -> signoff, review-verdict="approve". Commit the fix with the ticket.'
    expect((await $.session.receive({ origin: { kind: 'peer' }, text: order })).text).toBe(order)
    expect((await $.prompt.submit({ text: order, origin: { kind: 'peer' }, wait: false })).text).toBe(order)
  })

  // Every way the start line arrives: typed into the pane, and relayed by
  // Herdr App from the teamlead's tab inside an <hc> wrapper.
  const starts = [
    ['typed', '/jaira-worker MG677R --parent jaira-4c', 'composer', ''],
    ['typed with leading space', '  /jaira-worker MG677R', 'composer', ''],
    ['relayed by Herdr App', '<hc from="t3">/jaira-worker MG677R --parent uds:/run/user/1000/cc-socks/1.sock</hc>', 'human', ''],
    ['relayed with attributes and a newline', '<hc from="t3" via="x">\n/jaira-dispatcher MG677R</hc>', 'human', ''],
    ['a lane relayed by Herdr App', '<hc from="t1">/jaira-role-lane MG677R critique</hc>', 'human', 'critique'],
    ['a lane whose id holds digits', '/jaira-role-lane MG677R qa2', 'composer', 'qa2'],
  ] as const
  for (const [name, text, kind, lane] of starts) {
    test(`recognises its start line ${name}, and a subagent's report reaches it whole`, async ($, on) => {
      const w = world(on, { herdr: true })
      await startSession($)
      await $.prompt.submit({ text, origin: { kind }, wait: false })
      expect(w.store.get('carrying:abcdef12')).toMatchObject({ ticket: 'MG677R', lane })
      const report = '<task-notification>Ticket MG677R: bughunt done at b5ec407 - 0 findings</task-notification>'
      expect((await $.prompt.submit({ text: report, origin: { kind: 'task-notification' }, wait: false })).text).toBe(report)
    })
  }

  test('an <hc> line that starts nothing leaves the session a person\'s', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    await $.prompt.submit({ text: '<hc from="t3">how far is /jaira-worker MG677R?</hc>', origin: { kind: 'human' }, wait: false })
    expect(w.store.has('carrying:abcdef12')).toBe(false)
  })

  test('stays an agent\'s session after the mod is reloaded, though the line that started it never comes again', async ($, on) => {
    // A reload starts the module over: only the store remembers the start line.
    const w = world(on, { herdr: true, store: { 'carrying:abcdef12': { ticket: 'MG677R', role: 'worker', lane: '' } } })
    await startSession($)
    const order = 'Ticket MG677R: review -> signoff, review-verdict="approve". Commit the fix with the ticket.'
    expect((await $.session.receive({ origin: { kind: 'peer' }, text: order })).text).toBe(order)
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ text: /Waiting for you/ })).toBeUndefined()
    w.usage.tokens = 50_000
    await answer($, 'done')
    expect(w.store.get('session:abcdef12')).toMatchObject({ ticket: 'MG677R', role: 'worker' })
    await $.session.end({ reason: 'other' } as never)
    expect(w.store.has('carrying:abcdef12')).toBe(false)
  })

  test('keeps what started it in the store for a reload to read back', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    await $.prompt.submit(START)
    expect(w.store.get('carrying:abcdef12')).toEqual({ ticket: 'MG677R', role: 'worker', lane: '' })
  })

  test('draws no band and no status line, files no thread and guards no cache, and still writes its record', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    await $.prompt.submit(START)
    expect(w.status.at(-1)).toBeUndefined()
    const ui = await $.ui.mount(BAND)
    expect(await ui.find({ text: /Waiting for you/ })).toBeUndefined()
    expect(await ui.find({ type: 'Button' })).toBeUndefined()
    w.usage.tokens = 200_000
    await answer($, 'done')
    const before = w.ran.length
    // An hour and more later a person types into the worker's tab: no guard.
    await w.clock.advance(2 * 3_600_000)
    await $.prompt.submit({ text: 'how far are you?', origin: { kind: 'composer' }, wait: false })
    await answer($, 'nearly')
    await w.clock.settle()
    expect(w.asked).toEqual([])
    expect(w.modelCalls).toBe(0)
    expect(w.status.at(-1)).toBeUndefined()
    expect(w.ran.slice(before).filter(r => r[0] === 'jaira')).toEqual([])
    expect(w.store.get('session:abcdef12')).toMatchObject({ ticket: 'MG677R', role: 'worker', pane: 'w1:p1', tokens: 200_000 })
  })
})

describe('what the store keeps', () => {
  test('threads of the 20 sessions heard from last, no more', async ($, on) => {
    const old = Object.fromEntries(Array.from({ length: 25 }, (_, i) => [`threads:s${i}`, { turn: 1, threads: [] }]))
    const w = world(on, { board: false, store: old })
    await startSession($)
    const left = [...w.store.keys()].filter(k => k.startsWith('threads:'))
    expect(left).toHaveLength(20)
    expect(left[0]).toBe('threads:s5')
  })
})

describe('metrics and the pane', () => {
  test('a worker session writes one row per session in the lane-eval columns', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    await $.prompt.submit({ text: '/jaira-role-lane MG677R critique', origin: { kind: 'composer' }, wait: false })
    w.usage.tokens = 30_000
    await step($, w, 'claude-opus-5-5', 2000)
    await answer($, 'ok', 2000)
    await $.session.end({ reason: 'other' } as never)
    const csv = w.files.get('/home/a/.jaira/metrics.csv') ?? ''
    expect(csv.split('\n')[0]).toBe('arm,ticket,run,lane,input_tokens,cache_write_tokens,cache_read_tokens,output_tokens,cost_eq,peak_context,duration_ms,tool_uses,loops,verdict')
    expect(csv.split('\n')[1]).toMatch(/^live,MG677R,abcdef12,critique,100,2000,500,20,2625,2620,\d+,0,,$/)
    const record = w.store.get('session:abcdef12')
    expect(record).toMatchObject({ ticket: 'MG677R', role: 'lane', lane: 'critique', pane: 'w1:p1', tokens: 30_000, ttl: 3_600_000 })
  })

  test('a turn that changes models counts each answer at its own, and its context is the last answer alone', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    await $.prompt.submit({ text: '/jaira-role-lane MG677R critique', origin: { kind: 'composer' }, wait: false })
    await step($, w, 'claude-fable-5-2', 2000)
    await step($, w, 'claude-opus-5', 0)
    await step($, w, 'claude-opus-5', 9000, { agentId: 'a1' })
    await answer($)
    await $.session.end({ reason: 'other' } as never)
    const csv = w.files.get('/home/a/.jaira/metrics.csv') ?? ''
    // 100 + 2500 + 12.5, and 100 + 50.
    expect(csv.split('\n')[1]).toMatch(/^live,MG677R,abcdef12,critique,200,2000,1000,40,2762,620,/)
  })

  test('a new row leaves the rows before it as they were', async ($, on) => {
    const w = world(on, { herdr: true })
    const before = 'arm,ticket,run,lane,input_tokens,cache_write_tokens,cache_read_tokens,output_tokens,cost_eq,peak_context,duration_ms,tool_uses,loops,verdict\nlive,MG677R,old,worker,100,2000,500,20,2650,2620,1,0,,\n'
    w.files.set('/home/a/.jaira/metrics.csv', before)
    await startSession($)
    await $.prompt.submit({ text: '/jaira-role-lane MG677R critique', origin: { kind: 'composer' }, wait: false })
    await step($, w, 'claude-opus-5-6', 2000)
    await answer($, 'ok', 2000)
    await $.session.end({ reason: 'other' } as never)
    const csv = w.files.get('/home/a/.jaira/metrics.csv') ?? ''
    expect(csv).toStartWith(before)
    expect(csv.slice(before.length)).toMatch(/^live,MG677R,abcdef12,critique,.*\n$/)
  })

  test('/cockpit ticket opens a pane with the ticket\'s reports and usage', async ($, on) => {
    const w = world(on)
    await startSession($)
    w.files.set('/home/a/.jaira/metrics.csv', 'arm,ticket,run,lane,input_tokens,cache_write_tokens,cache_read_tokens,output_tokens,cost_eq,peak_context,duration_ms,tool_uses,loops,verdict\nworker,MG677R,s1,worker,10,20,30,40,38,90000,600000,12,,\n')
    await $.session.receive({ origin: { kind: 'peer' }, text: 'Ticket MG677R: review -> signoff, review-verdict="approve"' })
    await $.command.run(typed('ticket mg677r'))
    const pane = await $.ui.mount({ plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-overview', props: { title: 'Board overview', isFocused: false, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 20 }, view: {} } } as never)
    expect(await pane.find({ type: 'Text', text: /signoff · approve mit Vorbehalt/ })).toBeDefined()
    expect(await pane.find({ type: 'Text', text: 'Ticket MG677R: review -> signoff, review-verdict="approve"' })).toBeDefined()
    expect(await pane.find({ type: 'Text', text: 'worker · cost_eq 38 · peak 90k · 10 min · 12 tools' })).toBeDefined()
  })

  test('/cockpit ticket reads the reports: the next report has nothing new, a later one is new', async ($, on) => {
    const w = world(on)
    await startSession($)
    await $.session.receive({ origin: { kind: 'peer' }, text: 'Ticket MG677R: review -> signoff, review-verdict="approve"' })
    await $.command.run(typed('ticket MG677R'))
    const pane = await $.ui.mount({ plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-overview', props: { title: 'Board overview', isFocused: false, bodyColumns: 80, placement: 'dock', scroll: { offset: 0, bodyRows: 20 }, view: {} } } as never)
    expect(await pane.find({ type: 'Text', text: 'Ticket MG677R: review -> signoff, review-verdict="approve"' })).toBeDefined()
    w.noRoom = true
    expect((await $.command.run(typed('report MG677R'))).text).toStartWith('Nothing new for MG677R')
    await $.session.receive({ origin: { kind: 'peer' }, text: `Ticket MG677R: signoff -> review.\n${'It reads the header once. '.repeat(20)}\nIt goes on.` })
    expect((await $.command.run(typed('report MG677R'))).text).toContain('signoff -> review')
  })
})

// DY4JXP, WNVF8M: the Reports tab of the Overview.
const REPORTS = { plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-overview', props: { title: 'Board overview', isFocused: true, bodyColumns: 100, placement: 'dock', scroll: { offset: 0, bodyRows: 40 }, view: {} } } as never

describe('the Reports tab (DY4JXP, WNVF8M)', () => {
  const SETTINGS = '/home/a/.jaira/settings.json'
  type Kept = { brief?: string; at: string; origin: string; session: string; text: string; seen?: boolean; held?: boolean; translated?: { language: string; text: string } }
  const kept = (minute: number, text: string, more: Partial<Kept> = {}): Kept => ({ at: `2026-12-23T09:${String(minute).padStart(2, '0')}:00.000Z`, origin: 'peer', session: 's1', text, ...more })
  const KEY = (id: string) => `report:/repo:${id}`
  const reportsOf = (w: World, id: string) => w.store.get(KEY(id)) as Kept[]
  const labels = async (pane: { findAll: (q: { type: 'Button' }) => Promise<{ props: Record<string, unknown> }[]> }) => (await pane.findAll({ type: 'Button' })).map(b => b.props.label as string).filter(l => !/^(Queue|Log|Workers|Close|Reports.*)$/.test(l))
  const text = async (pane: { find: (q: { type: 'Box' }) => Promise<{ text: string } | undefined> }) => (await pane.find({ type: 'Box' }))!.text
  const said = (x: string) => JSON.stringify([x])
  async function open($: Test$) {
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const overview = await $.ui.mount(OVERVIEW)
    await overview.press({ key: 'overview-tab-reports' })
    await overview.unmount()
    return $.ui.mount(REPORTS)
  }
  const TWO = {
    [KEY('MG677R')]: [kept(30, 'third, line one\nline two'), kept(10, 'first', { seen: true })],
    [KEY('K7P2QX')]: [kept(20, 'second', { held: true, seen: true })],
  }

  const tabOf = async (pane: { find: (q: { key: string }) => Promise<{ props: Record<string, unknown> } | undefined> }) => (await pane.find({ key: 'overview-tab-reports' }))!.props

  test('it is a tab like the others: same place, the open one marked, no second window', async ($, on) => {
    const w = world(on, { store: TWO })
    const pane = await open($)
    expect(w.opened.map(o => o.id)).toEqual(['cockpit-overview'])
    expect(await tabOf(pane)).toMatchObject({ label: 'Reports (1)', variant: 'primary', dimColor: false })
    for (const tab of ['log', 'workers', 'queue']) {
      await pane.press({ key: `overview-tab-${tab}` })
      expect(await tabOf(pane)).toMatchObject({ label: 'Reports (1)', dimColor: true })
      expect(await pane.find({ key: 'reports-MG677R' })).toBeUndefined()
    }
    await pane.press({ key: 'overview-tab-reports' })
    await pane.press({ key: 'reports-MG677R' })
    expect((await tabOf(pane)).label).toBe('Reports')
    // Pressed on a ticket's reports it leads back to the list.
    await pane.press({ key: 'overview-tab-reports' })
    expect(await labels(pane)).toEqual(['All reports', 'MG677R', 'K7P2QX'])
    expect(w.opened).toHaveLength(1)
  })

  test('a tab chosen while the board is read again stands', async ($, on) => {
    const w = world(on, { store: TWO })
    const pane = await open($)
    await pane.press({ key: 'overview-tab-queue' })
    const again = (await $.ui.mount(BAND)).press({ key: 'overview' })
    await pane.press({ key: 'overview-tab-log' })
    await again
    await w.clock.settle()
    expect((await pane.find({ key: 'overview-tab-log' }))?.props.variant).toBe('primary')
    // And so does a ticket's reports, opened from elsewhere before the press.
    await $.command.run(typed('report MG677R'))
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    expect(await text(pane)).toContain('third, line one')
  })

  test('a session that carries a ticket finds its board: the other tabs show it', async ($, on) => {
    const w = world(on, { herdr: true, store: TWO })
    await startSession($)
    await $.prompt.submit({ text: '/jaira-worker MG677R', origin: { kind: 'composer' }, wait: false })
    await $.command.run(typed('report MG677R'))
    await w.clock.settle()
    const pane = await $.ui.mount(REPORTS)
    await pane.press({ key: 'overview-tab-queue' })
    expect(await text(pane)).not.toContain('No jaira board here.')
    expect(await text(pane)).not.toContain('could not be read')
  })

  test('nothing kept, and a board that cannot be read: the tab is there all the same', async ($, on) => {
    const w = world(on)
    const pane = await open($)
    expect(await text(pane)).toContain('No agent reports kept for this project yet.')
    w.listFails = true
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    expect(await text(pane)).toContain('No agent reports kept for this project yet.')
    await pane.press({ key: 'overview-tab-queue' })
    expect(await text(pane)).toContain('The board could not be read')
    await pane.press({ key: 'overview-tab-reports' })
    expect(await text(pane)).toContain('No agent reports kept for this project yet.')
  })

  test('without a board /cockpit report opens the tab too, and the others say there is none', async ($, on) => {
    world(on, { board: false, store: TWO })
    await startSession($)
    expect((await $.command.run(typed('report mg677r'))).text).toBe('Ticket MG677R')
    const pane = await $.ui.mount(REPORTS)
    expect(await text(pane)).toContain('third, line one')
    await pane.press({ key: 'overview-tab-queue' })
    expect(await text(pane)).toContain('No jaira board here.')
  })

  test('/cockpit report opens the tab on the ticket, or on the list; with no room for a pane it answers in text', async ($, on) => {
    const w = world(on, { store: TWO })
    await startSession($)
    await $.command.run(typed('report'))
    expect(w.opened.at(-1)).toMatchObject({ id: 'cockpit-overview' })
    const pane = await $.ui.mount(REPORTS)
    expect(await labels(pane)).toEqual(['All reports', 'MG677R', 'K7P2QX'])
    await $.command.run(typed('report MG677R'))
    expect(await text(pane)).toContain('Ticket MG677R')
    expect(await text(pane)).toContain('third, line one')
    w.noRoom = true
    expect((await $.command.run(typed('report K7P2QX all'))).text).toContain('second')
  })

  test('a report that comes in while another tab is shown is counted on the tab and stays new', async ($, on) => {
    const w = world(on, { store: { [KEY('T8QS1Y')]: [kept(1, 'old one', { seen: true })] } })
    const pane = await open($)
    await pane.press({ key: 'reports-T8QS1Y' })
    await pane.press({ key: 'overview-tab-log' })
    await $.session.receive({ origin: { kind: 'peer' } as never, text: 'T8QS1Y: testing done. Waiting: bug hunt agent.' })
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(reportsOf(w, 'T8QS1Y')[0]!.seen).toBeUndefined()
    expect((await tabOf(pane)).label).toBe('Reports (1)')
  })

  test('lists the tickets, newest first, read ones too; a ticket shows its reports and leads back', async ($, on) => {
    const w = world(on, { store: TWO })
    const pane = await open($)
    expect(await labels(pane)).toEqual(['All reports', 'MG677R', 'K7P2QX'])
    expect(await text(pane)).toContain('2 reports, 1 new, last 2026-12-23 09:30')
    expect(await text(pane)).toContain('1 report, last 2026-12-23 09:20')
    // The list alone reads nothing.
    expect(reportsOf(w, 'MG677R')[0]!.seen).toBeUndefined()
    await pane.press({ key: 'reports-MG677R' })
    const one = await text(pane)
    expect(one).toContain('third, line one\nline two')
    expect(one.match(/ · new/g)).toHaveLength(1)
    expect(one).not.toContain('second')
    expect(reportsOf(w, 'MG677R').every(r => r.seen)).toBe(true)
    await pane.press({ key: 'reports-back' })
    expect(await labels(pane)).toEqual(['All reports', 'MG677R', 'K7P2QX'])
    expect(await text(pane)).toContain('2 reports, last')
  })

  test('a line kept about the person\'s own press is no news, and is read with the rest', async ($, on) => {
    const w = world(on, { store: { [KEY('MG677R')]: [kept(5, 'accepted', { held: true, brief: 'accepted MG677R' })] } })
    const pane = await open($)
    expect(await text(pane)).toContain('1 report, last')
    await pane.press({ key: 'reports-MG677R' })
    expect(await text(pane)).not.toContain(' · new')
    expect(reportsOf(w, 'MG677R')[0]!.seen).toBe(true)
  })

  test('all reports, newest first across tickets, ten at a time; only what was shown is read', async ($, on) => {
    const many = Array.from({ length: 9 }, (_, i) => kept(59 - i, `m${i}.`))
    const w = world(on, { store: { ...TWO, [KEY('T8QS1Y')]: many } })
    const pane = await open($)
    await pane.press({ key: 'reports-all' })
    const all = await text(pane)
    const at = ['m0.', 'm8.', 'third'].map(x => all.indexOf(x))
    expect(at.every(i => i >= 0)).toBe(true)
    expect(at).toEqual([...at].sort((a, b) => a - b))
    expect(all).not.toContain('second')
    expect(all).toContain('MG677R · ')
    await pane.press({ key: 'reports-older' })
    const more = await text(pane)
    expect(more.indexOf('second')).toBeGreaterThan(more.indexOf('third'))
    expect(more).toContain('first')
    // What the first ten showed as new still is, one page on.
    expect(more.match(/ · new/g)).toHaveLength(10)
    expect(await pane.find({ key: 'reports-older' })).toBeUndefined()
    expect(reportsOf(w, 'T8QS1Y').every(r => r.seen)).toBe(true)
  })

  test('Translate asks only when pressed, once per report, keeps the lines, and goes back to the original', async ($, on) => {
    const w = world(on, { store: TWO })
    w.files.set(SETTINGS, JSON.stringify({ language: 'Русский' }))
    w.model = said('перевод, раз\nдва')
    const pane = await open($)
    await pane.press({ key: 'reports-MG677R' })
    expect(w.modelCalls).toBe(0)
    await pane.press({ key: 'reports-translate' })
    expect(w.modelCalls).toBe(2)
    expect(w.prompts.at(-1)).toContain('into Русский')
    expect(await text(pane)).toContain('перевод, раз\nдва')
    expect(await text(pane)).not.toContain('third')
    expect(await labels(pane)).toEqual(['Back to list', 'Original'])
    await pane.press({ key: 'reports-original' })
    expect(await text(pane)).toContain('third, line one')
    // All reports: only the one not translated yet is paid for.
    await pane.press({ key: 'reports-back' })
    await pane.press({ key: 'reports-all' })
    expect(await text(pane)).toContain('third, line one')
    await pane.press({ key: 'reports-translate' })
    expect(w.modelCalls).toBe(3)
    expect(reportsOf(w, 'MG677R')[0]).toMatchObject({ text: 'third, line one\nline two', seen: true, translated: { language: 'Русский' } })
  })

  // Two tickets, so that what goes is counted over the project and not per ticket.
  // The engine draws 100,000 characters of a pane: what is behind that is
  // neither seen nor to be pressed, and must not count as read.
  for (const [where, open_, n, chars, first] of [
    ['all, long ones', 'reports-all', 12, 12_000, 4],
    ['one ticket, long ones', 'reports-T8QS1Y', 12, 12_000, 4],
    ['all, middling ones', 'reports-all', 30, 4_000, 10],
    ['one ticket, middling ones', 'reports-T8QS1Y', 30, 4_000, 14],
  ] as const) {
    test(`a view holds no more than is drawn, and +n older reaches every report: ${where}`, async ($, on) => {
      const w = world(on, { store: { [KEY('T8QS1Y')]: Array.from({ length: n }, (_, i) => kept(59 - i, `m${i}.`.padEnd(chars, 'x'), i < 20 ? { held: true } : {})) } })
      w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
      w.model = said('ü'.repeat(chars * 1.4))
      const pane = await open($)
      await pane.press({ key: open_ })
      const read = () => reportsOf(w, 'T8QS1Y').filter(r => r.seen).length
      expect(read()).toBe(first)
      const seen = new Set<string>()
      for (let press = 0; press < 20; press++) {
        const shown = await text(pane)
        expect(shown.length).toBeLessThan(100_000)
        for (const m of shown.match(/m\d+\./g) ?? []) seen.add(m)
        // Read is what was drawn, no more.
        expect(read()).toBe(seen.size)
        if ((await pane.find({ key: 'reports-older' })) === undefined) break
        await pane.press({ key: 'reports-older' })
      }
      expect(seen.size).toBe(n)
      await pane.press({ key: 'reports-translate' })
      expect((await text(pane)).length).toBeLessThan(100_000)
      expect(await pane.find({ key: 'reports-translate' })).toBeUndefined()
      // Back at the newest in one press.
      await pane.press({ key: 'reports-newest' })
      expect(await text(pane)).toContain('m0.')
      expect(await pane.find({ key: 'reports-newest' })).toBeUndefined()
    })
  }

  test('the translations kept have a limit: the ones made longest ago go, the reports and the new translation stay', async ($, on) => {
    const long = (at: string | undefined, language = 'Deutsch') => ({ translated: { language, text: 'x'.repeat(170_000), ...(at === undefined ? {} : { at }) } })
    const w = world(on, { store: {
      [KEY('MG677R')]: [kept(50, 'made second', { seen: true, ...long('2026-12-23T10:02:00.000Z') }), kept(10, 'made last', { seen: true, ...long('2026-12-23T10:03:00.000Z') })],
      [KEY('T8QS1Y')]: [kept(40, 'made first', { seen: true, ...long('2026-12-23T10:01:00.000Z') }), kept(30, 'without a time', { seen: true, ...long(undefined, 'Русский') })],
      // The oldest report of all, translated now.
      [KEY('K7P2QX')]: [kept(1, 'oldest', { seen: true })],
    } })
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    w.model = said('auf Deutsch')
    // Full: it takes the new translation only once the old ones are gone.
    w.storeHolds = JSON.stringify([...w.store]).length
    const pane = await open($)
    await pane.press({ key: 'reports-K7P2QX' })
    await pane.press({ key: 'reports-translate' })
    expect(await text(pane)).toContain('auf Deutsch')
    w.storeHolds = undefined
    const all = ['MG677R', 'T8QS1Y', 'K7P2QX'].flatMap(id => reportsOf(w, id))
    expect(all.map(r => r.text)).toEqual(['made second', 'made last', 'made first', 'without a time', 'oldest'])
    expect(all.filter(r => r.translated !== undefined).map(r => r.text)).toEqual(['made second', 'made last', 'oldest'])
    // One let go stands as written and is asked for again, only on a press.
    await pane.press({ key: 'reports-back' })
    await pane.press({ key: 'reports-T8QS1Y' })
    expect(w.modelCalls).toBe(1)
    await pane.press({ key: 'reports-translate' })
    expect(w.modelCalls).toBe(3)
    expect((await text(pane)).match(/auf Deutsch/g)).toHaveLength(2)
  })

  test('one ticket with as many reports as it keeps, all at their longest: a press keeps every translation', async ($, on) => {
    const w = world(on, { store: { [KEY('T8QS1Y')]: Array.from({ length: 30 }, (_, i) => kept(59 - i, `m${i}.`, { seen: true, ...(i < 20 ? { held: true } : {}) })) } })
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    // Longer than the 12,000 characters of the original, as a translation is.
    w.model = said('ü'.repeat(15_000))
    const pane = await open($)
    await pane.press({ key: 'reports-T8QS1Y' })
    await pane.press({ key: 'reports-translate' })
    expect(w.modelCalls).toBe(30)
    expect(reportsOf(w, 'T8QS1Y').every(r => r.translated !== undefined)).toBe(true)
    expect(await pane.find({ key: 'reports-translate' })).toBeUndefined()
  })

  test('pressed off and on again while the model is asked: the call that is out is waited for, not paid twice', async ($, on) => {
    const w = world(on, { store: TWO })
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    w.model = said('zweiter')
    w.modelHeld = []
    const pane = await open($)
    await pane.press({ key: 'reports-K7P2QX' })
    void pane.press({ key: 'reports-translate' })
    await w.clock.settle()
    expect((await pane.find({ key: 'reports-translate' }))?.props.label).toBe('translating…')
    await pane.press({ key: 'reports-original' })
    expect(await text(pane)).toContain('second')
    void pane.press({ key: 'reports-translate' })
    await w.clock.settle()
    expect(w.modelHeld).toHaveLength(1)
    w.modelHeld.shift()!()
    await w.clock.settle()
    expect(await text(pane)).toContain('zweiter')
    expect(w.modelCalls).toBe(1)
  })

  for (const [where, open_] of [['the ticket', 'reports-T8QS1Y'], ['all', 'reports-all']] as const) {
    test(`a report that arrives while the window shows ${where} is new and read, and translated only when pressed`, async ($, on) => {
      const w = world(on, { store: { [KEY('T8QS1Y')]: [kept(1, 'old one', { seen: true })] } })
      w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
      w.model = said('auf Deutsch')
      const pane = await open($)
      await pane.press({ key: open_ })
      await pane.press({ key: 'reports-translate' })
      expect(w.modelCalls).toBe(1)
      await $.session.receive({ origin: { kind: 'peer' } as never, text: 'T8QS1Y: testing done. Waiting: bug hunt agent.' })
      await w.clock.advance(1)
      await w.clock.settle()
      expect((await text(pane)).match(/ · new/g)).toHaveLength(1)
      expect(await text(pane)).toContain('testing done')
      expect(w.modelCalls).toBe(1)
      // Beside Original there is Translate again, for the one still as written.
      expect((await labels(pane)).slice(0, 3)).toEqual(['Back to list', 'Translate', 'Original'])
      await pane.press({ key: 'reports-translate' })
      expect((await text(pane)).match(/auf Deutsch/g)).toHaveLength(2)
      expect(w.modelCalls).toBe(2)
      expect(await pane.find({ key: 'reports-translate' })).toBeUndefined()
      expect(reportsOf(w, 'T8QS1Y').every(r => r.seen)).toBe(true)
      expect(await drawn($)).not.toContain('Held back:')
      // Another session's report shows at the next minute; one it had read
      // already gets its Translate all the same.
      w.store.set(KEY('T8QS1Y'), [kept(59, 'from elsewhere'), kept(58, 'read there', { seen: true }), ...reportsOf(w, 'T8QS1Y')])
      await w.clock.advance(60_000)
      await w.clock.settle()
      expect((await text(pane)).match(/ · new/g)).toHaveLength(2)
      expect(w.modelCalls).toBe(2)
      await pane.press({ key: 'reports-translate' })
      expect((await text(pane)).match(/auf Deutsch/g)).toHaveLength(4)
      // A store that refuses writes costs no call either, however long it stands.
      w.storeRefuses = 'report:'
      await w.clock.advance(300_000)
      await w.clock.settle()
      expect(w.modelCalls).toBe(4)
      w.storeRefuses = undefined
      // Closed, it reads nothing any more.
      await pane.press({ key: 'overview-close' })
      w.store.set(KEY('T8QS1Y'), [kept(59, 'unseen'), ...reportsOf(w, 'T8QS1Y')])
      await w.clock.advance(60_000)
      await w.clock.settle()
      expect(reportsOf(w, 'T8QS1Y')[0]!.seen).toBeUndefined()
    })
  }

  test('the open list counts a report that arrives, and reads nothing', async ($, on) => {
    const w = world(on, { store: { [KEY('T8QS1Y')]: [kept(1, 'old one', { seen: true })] } })
    const pane = await open($)
    await $.session.receive({ origin: { kind: 'peer' } as never, text: 'T8QS1Y: testing done. Waiting: bug hunt agent.' })
    await w.clock.advance(1)
    await w.clock.settle()
    expect(await text(pane)).toContain('2 reports, 1 new')
    expect(reportsOf(w, 'T8QS1Y')[0]!.seen).toBeUndefined()
  })

  test('every Translate has a time limit, so a model that never answers counts as failed', async ($, on) => {
    const w = world(on, { store: TWO })
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    w.modelHeld = []
    const pane = await open($)
    await pane.press({ key: 'reports-K7P2QX' })
    void pane.press({ key: 'reports-translate' })
    await w.clock.settle()
    expect(w.timeouts).toEqual([90_000])
    // What the engine does at the limit: it throws.
    w.modelThrows = true
    w.modelHeld.shift()!()
    await w.clock.settle()
    expect(await text(pane)).toContain('could not be translated')
    expect((await pane.find({ key: 'reports-translate' }))?.props.label).toBe('Translate')
  })

  for (const [how, answers] of [['answers', true], ['fails', false]] as const) {
    test(`+n older leaves a Translate at work alone: it ${how}, and that shows`, async ($, on) => {
      const w = world(on, { store: { [KEY('T8QS1Y')]: Array.from({ length: 12 }, (_, i) => kept(59 - i, `m${i}.`)) } })
      w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
      w.model = answers ? said('auf Deutsch') : 'no array'
      w.modelHeld = []
      const pane = await open($)
      await pane.press({ key: 'reports-all' })
      void pane.press({ key: 'reports-translate' })
      await w.clock.settle()
      await pane.press({ key: 'reports-older' })
      expect((await pane.find({ key: 'reports-translate' }))?.props.label).toBe('translating…')
      const go = w.modelHeld!
      w.modelHeld = undefined
      go.forEach(f => f())
      await w.clock.settle()
      const shown = await text(pane)
      expect(shown.match(/auf Deutsch/g) ?? []).toHaveLength(answers ? 10 : 0)
      expect(shown.includes('10 reports could not be translated')).toBe(!answers)
      // The two older ones stand as written, with Translate for them.
      expect(shown).toContain('m11.')
      expect((await pane.find({ key: 'reports-translate' }))?.props.label).toBe('Translate')
    })
  }

  test('+n older after a failed Translate keeps the line that says so', async ($, on) => {
    const w = world(on, { store: { [KEY('T8QS1Y')]: Array.from({ length: 12 }, (_, i) => kept(59 - i, `m${i}.`)) } })
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    w.model = 'no array'
    const pane = await open($)
    await pane.press({ key: 'reports-all' })
    await pane.press({ key: 'reports-translate' })
    await pane.press({ key: 'reports-older' })
    expect(await text(pane)).toContain('10 reports could not be translated')
    expect(await text(pane)).toContain('m11.')
  })

  test('no language set: no Translate', async ($, on) => {
    const w = world(on, { store: TWO })
    const pane = await open($)
    await pane.press({ key: 'reports-MG677R' })
    expect(await labels(pane)).toEqual(['Back to list'])
    expect(w.modelCalls).toBe(0)
  })

  test('a translation that fails leaves the original and says so; the next press asks again', async ($, on) => {
    const w = world(on, { store: TWO })
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    w.model = 'no array'
    const pane = await open($)
    await pane.press({ key: 'reports-K7P2QX' })
    await pane.press({ key: 'reports-translate' })
    expect(await text(pane)).toContain('One report could not be translated and stands here as written.')
    expect(await text(pane)).toContain('second')
    expect((await pane.find({ key: 'reports-translate' }))?.props.label).toBe('Translate')
    w.model = said('zweiter')
    await pane.press({ key: 'reports-translate' })
    expect(await text(pane)).toContain('zweiter')
    expect(await text(pane)).not.toContain('could not be translated')
  })
})

const OVERVIEW = { plugin: 'jaira-cockpit', surface: 'terminal', component: 'Pane', requestId: 'cockpit-overview', props: { title: 'Board overview', isFocused: true, bodyColumns: 160, placement: 'dock', scroll: { offset: 0, bodyRows: 40 }, view: {} } } as never

// An instant `days` before the test clock's now, as jaira writes it.
const ago = (days: number) => new Date(1_000_000 - days * 86_400_000).toISOString()

describe('the overview', () => {
  test('the band has an Overview button only where there is a board', async ($, on) => {
    world(on)
    await startSession($)
    expect(await (await $.ui.mount(BAND)).find({ key: 'overview' })).toBeDefined()
  })

  test('no board, no Overview button', async ($, on) => {
    const w = world(on, { board: false })
    w.usage.tokens = 50_000
    await startSession($)
    await answer($)
    expect(await (await $.ui.mount(BAND)).find({ key: 'overview' })).toBeUndefined()
  })

  test('Overview reads the board afresh and shows in work, queue and put back, each row Handle | Lane | Titel', async ($, on) => {
    const w = world(on)
    w.tickets = [
      SIGNOFF,
      HUMAN,
      { ...WORKING, assignee: 'Alex', updated_at: ago(0.1) },
      // Not offered by next for an open blocked_by, and nobody on it: in nobody's work.
      { handle: 'W2W2W2', title: 'waits', status: 'in-progress', assignee: '', updated_at: ago(0.1) },
      { handle: 'Q1Q1Q1', title: 'queued', status: 'critique', assignee: '', updated_at: ago(0.2) },
      { handle: 'B1B1B1', title: 'later', status: 'backlog', creator: 'Berk', updated_by: 'Berk', updated_at: ago(20), created_at: ago(20) },
      { handle: 'X1X1X1', title: 'stuck', status: 'blocked', updated_by: 'Alex', blocked_reason: 'waits on Berk', updated_at: ago(15), created_at: ago(30) },
      { handle: 'D1D1D1', title: 'finished', status: 'done', updated_at: ago(0.1) },
    ]
    w.next = ['Q1Q1Q1', 'B1B1B1', 'K7P2QX']
    await startSession($)
    w.ran = []
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    expect(ran(w, 'jaira', 'next')).toEqual([['jaira', 'next', '--all', '--json', '@/repo']])
    expect(w.opened.at(-1)).toEqual({ id: 'cockpit-overview', title: 'Board overview', focus: true })
    const pane = await $.ui.mount(OVERVIEW)
    const texts = (await pane.findAll({ type: 'Text' })).map(x => x.text)
    // Queue is the open tab: one section beneath the other, each heading a fold button with its count.
    const labels = (await pane.findAll({ type: 'Button' } as never)).map(b => (b.props as { label: string }).label)
    expect(labels).toEqual(['Queue', 'Log', 'Workers', 'Reports', 'Close', 'Phone', 'Phone everywhere', 'Away', 'Away everywhere', 'Away: accept for me', '▾ In work (1)', '▾ Queue (1)', '▾ Put back (2)'])
    expect((await pane.findAll({ type: 'Box' })).filter(b => 'width' in b.props)).toEqual([])
    expect(texts).not.toContain('Created and put back, last 7 days')
    expect(texts).toContain('T8QS1Y | in-progress | filter')
    expect(texts).toContain('  Alex')
    expect(texts).toContain('Q1Q1Q1 | critique | queued')
    // The last touched first; a blocked ticket says why.
    expect(texts.indexOf('X1X1X1 | blocked | stuck')).toBeLessThan(texts.indexOf('B1B1B1 | backlog | later'))
    expect(texts).toContain('  Alex: waits on Berk')
    // A person's lanes are the band's, the terminal lane is nobody's.
    expect(texts.filter(x => /MG677R|K7P2QX|D1D1D1|W2W2W2/.test(x))).toEqual([])
    await pane.press({ key: 'overview-close' })
    expect(w.closed).toContain('cockpit-overview')
  })

  const PR = (number: number, o: Record<string, unknown> = {}) => ({
    number, title: `change ${number}`, state: 'open', url: `https://github.com/acme/repo/pull/${number}`, draft: false, tickets: ['T8QS1Y'],
    threads: { waiting: 0, answered: 0, resolved: 3 }, ci: 'success', changes_requested: [], settled: true, unsettled: [], ...o,
  })
  const PRS = JSON.stringify({ prs: [
    PR(1),
    PR(2, { ci: 'pending', unsettled: ['CI running'] }),
    PR(3, { ci: 'failure', unsettled: ['CI red'], tickets: ['T8QS1Y', 'K7P2QX'] }),
    PR(4, { threads: { waiting: 0, answered: 1, resolved: 0 }, ci: 'pending', unsettled: ['1 open thread', 'CI running'] }),
    PR(5, { ci: 'none', unsettled: ['review pending: berk'], tickets: [], draft: true, title: 'a title\non two lines' }),
    PR(6, { changes_requested: ['berk'], unsettled: ['changes requested: berk'], url: 'javascript:alert(1)' }),
  ] })
  const textsOf = async (pane: { findAll: (q: { type: 'Text' }) => Promise<{ text: string }[]> }) => (await pane.findAll({ type: 'Text' })).map(x => x.text)

  test('the open pull requests stand first, by whose turn it is, each with its link, tickets and title', async ($, on) => {
    const w = world(on)
    w.prReads = [PRS]
    await startSession($)
    w.ran = []
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    expect(ran(w, 'jaira', 'pr')).toEqual([['jaira', 'pr', '--all', '--json', '@/repo']])
    const pane = await $.ui.mount(OVERVIEW)
    // The test kit writes a link's address before its text.
    const lines = (await textsOf(pane)).map(x => x.replace(/^ {2}https:\S+(?=#)/, '  ')).filter(x => /^(Waiting for a person|CI )|^ {2}#/.test(x))
    expect(lines).toEqual([
      'Waiting for a person (2)',
      '  #1 | T8QS1Y | change 1',
      '  #5 | no ticket | a title on two lines | draft | review pending: berk',
      'CI red or open threads (3)',
      '  #3 | T8QS1Y, K7P2QX | change 3 | CI red',
      '  #4 | T8QS1Y | change 4 | 1 open thread',
      '  #6 | T8QS1Y | change 6 | changes requested: berk',
      'CI running (1)',
      '  #2 | T8QS1Y | change 2',
    ])
    // An address no browser opens is no link.
    expect((await pane.findAll({ type: 'Link' } as never)).map(l => (l.props as { href: string }).href)).toEqual([1, 5, 3, 4, 2].map(n => `https://github.com/acme/repo/pull/${n}`))
    await pane.press({ key: 'overview-fold-prs' })
    expect((await textsOf(pane)).filter(x => x.startsWith('  #'))).toEqual([])
    expect(w.modelCalls).toBe(0)
  })

  const NO_PRS = [
    { name: 'none open', read: JSON.stringify({ prs: [] }), line: undefined },
    { name: 'no forge', read: `!${JSON.stringify({ error: { code: 3, reason: 'no_forge', message: 'pr: no forge: this repository has no remote origin' } })}`, line: undefined },
    { name: 'no network', read: `?${JSON.stringify({ error: { code: 1, reason: 'x', message: 'pr: gh: could not\nresolve host' } })}`, line: 'Pull requests could not be read: pr: gh: could not resolve host' },
    { name: 'a jaira without the command', read: `!${OLDER}\nunknown command "pr" for "jaira"`, line: 'Pull requests could not be read: unknown command "pr" for "jaira"' },
    { name: 'an answer that is no JSON', read: '<html>', line: 'Pull requests could not be read.' },
  ]
  for (const c of NO_PRS) {
    test(`no pull requests to show, and the board all the same: ${c.name}`, async ($, on) => {
      const w = world(on)
      w.prReads = [c.read]
      await startSession($)
      await (await $.ui.mount(BAND)).press({ key: 'overview' })
      const pane = await $.ui.mount(OVERVIEW)
      const texts = await textsOf(pane)
      expect(texts.filter(x => /^.?.?Pull requests/.test(x))).toEqual(c.line === undefined ? [] : [c.line])
      expect(await pane.find({ key: 'overview-fold-working' })).toBeDefined()
    })
  }

  test('a forge that does not answer holds up nothing, and is not asked twice at once', async ($, on) => {
    const w = world(on)
    w.heldPrs = []
    w.prReads = [PRS]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    expect(await textsOf(pane)).toContain('Pull requests: reading …')
    expect(await pane.find({ key: 'overview-fold-queue' })).toBeDefined()
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    expect(ran(w, 'jaira', 'pr')).toHaveLength(1)
    const release = w.heldPrs
    w.heldPrs = undefined
    for (const go of release) go()
    await w.clock.advance(0)
    expect(await textsOf(pane)).toContain('Waiting for a person (2)')
  })

  test('open, it asks again every five minutes; closed, never', async ($, on) => {
    const w = world(on)
    w.prReads = [PRS]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    await w.clock.advance(4 * 60_000)
    expect(ran(w, 'jaira', 'pr')).toHaveLength(1)
    await w.clock.advance(60_000)
    expect(ran(w, 'jaira', 'pr')).toHaveLength(2)
    await (await $.ui.mount(OVERVIEW)).press({ key: 'overview-close' })
    await w.clock.advance(20 * 60_000)
    expect(ran(w, 'jaira', 'pr')).toHaveLength(2)
  })

  test('an interval of a minute runs every minute, also when it was opened just after a look', async ($, on) => {
    const w = world(on)
    w.prReads = [PRS]
    w.files.set('/home/a/.jaira/settings.json', JSON.stringify({ every: { 'cockpit-pull-requests': '1m' } }))
    await startSession($)
    await w.clock.advance(60_005)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    for (let i = 0; i < 3; i++) await w.clock.advance(60_000)
    expect(ran(w, 'jaira', 'pr')).toHaveLength(4)
  })

  test('many pull requests are all listed', () => {
    const { rows } = prsOf(JSON.stringify({ prs: Array.from({ length: 300 }, (_, i) => PR(i + 1, { title: 'x'.repeat(5000) })) }))
    expect(rows).toHaveLength(300)
    // Fields an older or a partial answer leaves out.
    expect(prsOf(JSON.stringify({ prs: [{ number: 7, threads: null, changes_requested: null }, { title: 'no number' }] })).rows)
      .toEqual([{ group: 'person', number: 7, url: '', tickets: [], title: '', draft: false, reason: '' }])
  })

  test('the history: created and put back over the last seven days, by day, newest first, with who', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'N1N1N1', title: 'new today', status: 'backlog', creator: 'Alex', updated_by: 'Alex', created_at: ago(0.01), updated_at: ago(0.01) },
      { handle: 'P1P1P1', title: 'put back', status: 'blocked', creator: 'Berk', updated_by: 'Alex', blocked_reason: 'x', created_at: ago(5), updated_at: ago(2) },
      { handle: 'O1O1O1', title: 'too old', status: 'backlog', creator: 'Berk', created_at: ago(10), updated_at: ago(10) },
      { handle: 'W1W1W1', title: 'started', status: 'in-progress', creator: 'Alex', assignee: 'Alex', created_at: ago(1), updated_at: ago(0.1) },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-tab-log' })
    const texts = (await pane.findAll({ type: 'Text' })).map(x => x.text)
    expect(texts).toContain('Created and put back, last 7 days')
    expect(texts.filter(x => /^In work|^Put back/.test(x))).toEqual([])
    const history = texts.slice(texts.indexOf('Created and put back, last 7 days') + 1)
    const days = history.filter(x => /^── \d{4}-\d\d-\d\d ──$/.test(x))
    expect(days).toHaveLength(4)
    expect([...days].sort().reverse()).toEqual(days)
    const events = history.filter(x => LOG_LINE.test(x)).map(x => x.replace(LOG_LINE, '$1 '))
    expect(events).toEqual([
      '🆕 N1N1N1 | backlog | new today | created by Alex',
      '🆕 W1W1W1 | in-progress | started | created by Alex',
      '🔙 P1P1P1 | blocked | put back | put back by Alex',
      '🆕 P1P1P1 | blocked | put back | created by Berk',
    ])
  })

  test('an accepted ticket with open after-done steps heads the queue tab, with each open step; kept steps and lanes before done show nothing', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'D1D1D1', title: 'finished', status: 'done', assignee: 'Alex', updated_at: ago(0.1), after_done_items: [
        { n: 1, done: false, state: 'todo', text: 'upload the video' },
        { n: 2, done: true, state: 'done', text: 'tag the release' },
        { n: 3, done: false, state: 'superseded', text: 'handed off' },
        { n: 4, done: false, state: 'doing', text: 'announce it' },
      ] },
      { handle: 'D2D2D2', title: 'all kept', status: 'done', updated_at: ago(0.1), after_done_items: [{ n: 1, done: true, state: 'done', text: 'x' }] },
      { ...WORKING, assignee: 'Alex', updated_at: ago(0.1), after_done_items: [{ n: 1, done: false, state: 'todo', text: 'not due yet' }] },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    const labels = (await pane.findAll({ type: 'Button' } as never)).map(b => (b.props as { label: string }).label)
    expect(labels.slice(10)).toEqual(['▾ Owed after done (1)', '▾ In work (1)', '▾ Queue (0)', '▾ Put back (0)'])
    const texts = (await pane.findAll({ type: 'Text' })).map(x => x.text)
    expect(texts).toContain('D1D1D1 | done | finished')
    expect(texts).toContain('  Alex: upload the video; announce it')
    expect(texts.filter(x => /D2D2D2|not due yet/.test(x))).toEqual([])
  })

  test('nothing owed after done: no such section at all', async ($, on) => {
    const w = world(on)
    w.tickets = [{ handle: 'D1D1D1', title: 'finished', status: 'done', updated_at: ago(0.1) }]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const labels = (await (await $.ui.mount(OVERVIEW)).findAll({ type: 'Button' } as never)).map(b => (b.props as { label: string }).label)
    expect(labels.filter(l => l.includes('Owed'))).toEqual([])
  })

  test('a title is never cut off: rows wrap', async ($, on) => {
    const w = world(on)
    const long = 'a title long enough that three columns of a third each would have cut it off well before its end'
    w.tickets = [{ ...WORKING, assignee: 'Alex', title: long, updated_at: ago(0.1) }]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const row = await (await $.ui.mount(OVERVIEW)).find({ type: 'Text', text: `T8QS1Y | in-progress | ${long}` })
    expect(row?.props).toMatchObject({ wrap: 'wrap' })
  })

  test('a heading folds its section, and tab and folds outlive closing the pane', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...WORKING, assignee: 'Alex', updated_at: ago(0.1) }, { handle: 'Q1Q1Q1', title: 'queued', status: 'critique', assignee: '', updated_at: ago(0.2) }]
    w.next = ['Q1Q1Q1']
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    let pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-fold-working' })
    expect((await pane.find({ key: 'overview-fold-working' }))?.props.label).toBe('▸ In work (1)')
    expect(await pane.find({ type: 'Text', text: 'T8QS1Y | in-progress | filter' })).toBeUndefined()
    expect(await pane.find({ type: 'Text', text: 'Q1Q1Q1 | critique | queued' })).toBeDefined()
    await pane.press({ key: 'overview-tab-log' })
    await pane.press({ key: 'overview-close' })
    await pane.unmount()
    // Opened again: still on Log, and back on Queue the section is still folded.
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    pane = await $.ui.mount(OVERVIEW)
    expect(await pane.find({ type: 'Text', text: 'Created and put back, last 7 days' })).toBeDefined()
    await pane.press({ key: 'overview-tab-queue' })
    expect((await pane.find({ key: 'overview-fold-working' }))?.props.label).toBe('▸ In work (1)')
    await pane.press({ key: 'overview-fold-working' })
    expect(await pane.find({ type: 'Text', text: 'T8QS1Y | in-progress | filter' })).toBeDefined()
  })

  test('in work, queue and put back each carry their own colour, at the heading and at every row', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { ...WORKING, assignee: 'Alex', updated_at: ago(0.1) },
      { handle: 'Q1Q1Q1', title: 'queued', status: 'critique', assignee: '', updated_at: ago(0.2) },
      { handle: 'X1X1X1', title: 'stuck', status: 'blocked', updated_by: 'Alex', blocked_reason: 'waits', updated_at: ago(15), created_at: ago(30) },
    ]
    w.next = ['Q1Q1Q1']
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    const colorOf = async (text: string) => (await pane.find({ type: 'Text', text: new RegExp(`^${text.replace(/[()]/g, '\\$&')}$`) }))?.props.color
    const groups = [
      [await colorOf('▾ In work (1)'), await colorOf('T8QS1Y')],
      [await colorOf('▾ Queue (1)'), await colorOf('Q1Q1Q1')],
      [await colorOf('▾ Put back (1)'), await colorOf('X1X1X1')],
    ]
    for (const [heading, row] of groups) {
      expect(heading).toBeDefined()
      expect(row).toBe(heading)
    }
    expect(new Set(groups.map(g => g[0])).size).toBe(3)
  })

  test('a person has one colour, derived from the name: the same in both tabs and after reopening', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { ...WORKING, assignee: 'Alex', creator: 'Berk', created_at: ago(1), updated_at: ago(0.1) },
      { handle: 'X1X1X1', title: 'stuck', status: 'blocked', creator: 'Alex', updated_by: 'Berk', blocked_reason: 'waits', updated_at: ago(2), created_at: ago(3) },
    ]
    await startSession($)
    const colours = async (name: string) => {
      await (await $.ui.mount(BAND)).press({ key: 'overview' })
      const pane = await $.ui.mount(OVERVIEW)
      const found = [...await pane.findAll({ type: 'Text', text: new RegExp(`^${name}$`) })]
      await pane.press({ key: 'overview-tab-log' })
      found.push(...await pane.findAll({ type: 'Text', text: new RegExp(`^${name}$`) }))
      await pane.press({ key: 'overview-tab-queue' })
      await pane.press({ key: 'overview-close' })
      await pane.unmount()
      return found.map(x => x.props.color)
    }
    const alex = [...await colours('Alex'), ...await colours('Alex')]
    const berk = await colours('Berk')
    // Alex: in work, created in the log, twice over; Berk: put back, in both tabs.
    expect(alex.length).toBeGreaterThanOrEqual(4)
    expect(new Set(alex).size).toBe(1)
    expect(new Set(berk).size).toBe(1)
    expect(alex[0]).toBeDefined()
    expect(berk[0]).not.toBe(alex[0])
    expect(['claude', 'suggestion', 'warning']).not.toContain(alex[0])
  })

  test('the Log filters to the people chosen, several at once, All clears it, and the choice outlives closing the pane', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'N1N1N1', title: 'new today', status: 'backlog', creator: 'Alex', updated_by: 'Alex', created_at: ago(0.01), updated_at: ago(0.01) },
      { handle: 'B1B1B1', title: 'by Berk', status: 'backlog', creator: 'Berk', updated_by: 'Berk', created_at: ago(3), updated_at: ago(3) },
      { handle: 'C1C1C1', title: 'by Carla', status: 'backlog', creator: 'Carla', updated_by: 'Carla', created_at: ago(5), updated_at: ago(5) },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    let pane = await $.ui.mount(OVERVIEW)
    // Queue has no filter: only the Log does.
    expect(await pane.find({ key: 'overview-people-all' })).toBeUndefined()
    await pane.press({ key: 'overview-tab-log' })
    const labels = (await pane.findAll({ type: 'Button' } as never)).map(b => (b.props as { label: string }).label)
    expect(labels).toEqual(['Queue', 'Log', 'Workers', 'Reports', 'Close', 'All', 'Alex', 'Berk', 'Carla', 'All', 'backlog', 'All', '🆕 created', '🔙 put back'])
    // A name button is drawn in that person's colour.
    expect((await pane.find({ type: 'Text', text: /^Berk$/ }))?.props.color).toBeDefined()
    const handles = async () => (await pane.findAll({ type: 'Text', text: LOG_LINE })).map(x => x.text.replace(LOG_LINE, '').slice(0, 6))
    const days = async () => (await pane.findAll({ type: 'Text', text: /^── / })).length
    expect(await handles()).toEqual(['N1N1N1', 'B1B1B1', 'C1C1C1'])
    await pane.press({ key: 'overview-person-Berk' })
    expect(await handles()).toEqual(['B1B1B1'])
    // A day with nobody chosen drops out.
    expect(await days()).toBe(1)
    expect((await pane.find({ key: 'overview-person-Berk' }))?.props.variant).toBe('primary')
    await pane.press({ key: 'overview-person-Carla' })
    expect(await handles()).toEqual(['B1B1B1', 'C1C1C1'])
    // A second press leaves Berk out: Carla's stays.
    await pane.press({ key: 'overview-person-Berk' })
    expect(await handles()).toEqual(['C1C1C1'])
    await pane.press({ key: 'overview-close' })
    await pane.unmount()
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    pane = await $.ui.mount(OVERVIEW)
    expect(await handles()).toEqual(['C1C1C1'])
    await pane.press({ key: 'overview-people-all' })
    expect(await handles()).toEqual(['N1N1N1', 'B1B1B1', 'C1C1C1'])
    expect((await pane.find({ key: 'overview-people-all' }))?.props.variant).toBe('primary')
  })

  test('the Log filters to the lanes chosen, in board order, several at once, together with the people filter', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'N1N1N1', title: 'new', status: 'backlog', creator: 'Alex', updated_by: 'Alex', created_at: ago(0.01), updated_at: ago(0.01) },
      { handle: 'B1B1B1', title: 'stuck', status: 'blocked', creator: 'Berk', updated_by: 'Berk', blocked_reason: 'x', created_at: ago(0.02), updated_at: ago(0.02) },
      { handle: 'S1S1S1', title: 'judged', status: 'signoff', creator: 'Alex', created_at: ago(0.03), updated_at: ago(0.03) },
      { handle: 'W1W1W1', title: 'started', status: 'in-progress', creator: 'Berk', assignee: 'Berk', created_at: ago(0.04), updated_at: ago(0.04) },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-tab-log' })
    const lanes = (await pane.findAll({ type: 'Button' } as never))
      .map(b => (b.props as { key?: string }).key ?? '')
      .filter(k => k.startsWith('overview-lane-'))
      .map(k => k.slice('overview-lane-'.length))
    // The board's lanes in its order; one it does not name goes last.
    expect(lanes).toEqual(['in-progress', 'signoff', 'backlog', 'blocked'])
    const handles = async () => (await pane.findAll({ type: 'Text', text: LOG_LINE })).map(x => x.text.replace(LOG_LINE, '').slice(0, 6))
    expect(await handles()).toEqual(['N1N1N1', 'B1B1B1', 'S1S1S1', 'W1W1W1'])
    await pane.press({ key: 'overview-lane-blocked' })
    expect(await handles()).toEqual(['B1B1B1'])
    expect((await pane.find({ key: 'overview-lane-blocked' }))?.props.variant).toBe('primary')
    await pane.press({ key: 'overview-lane-signoff' })
    expect(await handles()).toEqual(['B1B1B1', 'S1S1S1'])
    // Both filters hold at once: blocked or signoff, and Alex's.
    await pane.press({ key: 'overview-person-Alex' })
    expect(await handles()).toEqual(['S1S1S1'])
    // signoff pressed again is left out: blocked is Berk's, so nothing stays.
    await pane.press({ key: 'overview-lane-signoff' })
    expect(await handles()).toEqual([])
    expect(await pane.find({ type: 'Text', text: 'none' })).toBeDefined()
    await pane.press({ key: 'overview-lanes-all' })
    expect(await handles()).toEqual(['N1N1N1', 'S1S1S1'])
    expect((await pane.find({ key: 'overview-lanes-all' }))?.props.variant).toBe('primary')
  })

  test('a lane or person chosen with no event left keeps its button, and pressing it on clears the filter', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'S1S1S1', title: 'judged', status: 'signoff', creator: 'Alex', created_at: ago(0.03), updated_at: ago(0.03) },
    ]
    await startSession($)
    const open = async () => {
      await (await $.ui.mount(BAND)).press({ key: 'overview' })
      const pane = await $.ui.mount(OVERVIEW)
      await pane.press({ key: 'overview-tab-log' })
      return pane
    }
    let pane = await open()
    await pane.press({ key: 'overview-lane-signoff' })
    await pane.press({ key: 'overview-person-Alex' })
    await pane.press({ key: 'overview-close' })
    await pane.unmount()
    // The ticket moves on to done and its events now belong to Berk.
    w.tickets = [{ handle: 'S1S1S1', title: 'judged', status: 'done', creator: 'Berk', created_at: ago(0.03), updated_at: ago(0.02) }]
    pane = await open()
    const handles = async () => (await pane.findAll({ type: 'Text', text: LOG_LINE })).map(x => x.text.replace(LOG_LINE, '').slice(0, 6))
    expect(await handles()).toEqual([])
    expect((await pane.find({ key: 'overview-lane-signoff' }))?.props.variant).toBe('primary')
    expect((await pane.find({ key: 'overview-person-Alex' }))?.props.variant).toBe('primary')
    // Left out, the buttons stay, so the next press can still clear them.
    await pane.press({ key: 'overview-lane-signoff' })
    await pane.press({ key: 'overview-person-Alex' })
    expect((await pane.find({ key: 'overview-lane-signoff' }))?.props.label).toBe('✕ signoff')
    expect((await pane.find({ key: 'overview-person-Alex' }))?.props.label).toBe('✕ Alex')
    await pane.press({ key: 'overview-lane-signoff' })
    await pane.press({ key: 'overview-person-Alex' })
    expect(await handles()).toEqual(['S1S1S1'])
    // Unchosen and without an event, the buttons go again.
    expect(await pane.find({ key: 'overview-lane-signoff' })).toBeUndefined()
    expect(await pane.find({ key: 'overview-person-Alex' })).toBeUndefined()
    expect((await pane.find({ key: 'overview-lanes-all' }))?.props.variant).toBe('primary')
  })

  test('a chip cycles off, chosen, left out and off again, and shows when it is left out', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'A1A1A1', title: 'by Alex', status: 'backlog', creator: 'Alex', updated_by: 'Alex', created_at: ago(0.01), updated_at: ago(0.01) },
      { handle: 'B1B1B1', title: 'by Berk', status: 'backlog', creator: 'Berk', updated_by: 'Berk', created_at: ago(0.02), updated_at: ago(0.02) },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-tab-log' })
    const handles = async () => (await pane.findAll({ type: 'Text', text: LOG_LINE })).map(x => x.text.replace(LOG_LINE, '').slice(0, 6))
    const chip = async () => {
      const p = (await pane.find({ key: 'overview-person-Berk' }))!.props as { label: string; variant?: string; dimColor?: boolean }
      return { label: p.label, variant: p.variant ?? null, dimColor: p.dimColor ?? false }
    }
    expect(await chip()).toEqual({ label: 'Berk', variant: null, dimColor: true })
    await pane.press({ key: 'overview-person-Berk' })
    expect(await chip()).toEqual({ label: 'Berk', variant: 'primary', dimColor: false })
    expect(await handles()).toEqual(['B1B1B1'])
    await pane.press({ key: 'overview-person-Berk' })
    expect(await chip()).toEqual({ label: '✕ Berk', variant: null, dimColor: false })
    expect((await pane.find({ type: 'Text', text: '✕ Berk' }))?.props.color).toBe('error')
    expect(await handles()).toEqual(['A1A1A1'])
    await pane.press({ key: 'overview-person-Berk' })
    expect(await chip()).toEqual({ label: 'Berk', variant: null, dimColor: true })
    expect(await handles()).toEqual(['A1A1A1', 'B1B1B1'])
  })

  test('the Log filters by kind, created or put back: chosen, left out, All, together with the other rows, and outlives closing the pane', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'N1N1N1', title: 'new', status: 'backlog', creator: 'Alex', updated_by: 'Alex', created_at: ago(0.01), updated_at: ago(0.01) },
      // Created three days ago and put back today: a line of each kind.
      { handle: 'B1B1B1', title: 'stuck', status: 'blocked', creator: 'Alex', updated_by: 'Berk', blocked_reason: 'x', created_at: ago(3), updated_at: ago(0.02) },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    let pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-tab-log' })
    const lines = async () => (await pane.findAll({ type: 'Text', text: LOG_LINE })).map(x => `${[...x.text][0]} ${x.text.replace(LOG_LINE, '').slice(0, 6)}`)
    const days = async () => (await pane.findAll({ type: 'Text', text: /^── / })).length
    const chip = async (key: string) => {
      const p = (await pane.find({ key }))!.props as { label: string; variant?: string; dimColor?: boolean }
      return [p.label, p.variant ?? null, p.dimColor ?? false]
    }
    const all = ['🆕 N1N1N1', '🔙 B1B1B1', '🆕 B1B1B1']
    expect(await lines()).toEqual(all)
    for (const [key, label, only, rest] of [
      ['overview-kind-created', '🆕 created', ['🆕 N1N1N1', '🆕 B1B1B1'], ['🔙 B1B1B1']],
      ['overview-kind-parked', '🔙 put back', ['🔙 B1B1B1'], ['🆕 N1N1N1', '🆕 B1B1B1']],
    ] as const) {
      expect(await chip(key)).toEqual([label, null, true])
      await pane.press({ key })
      expect(await chip(key)).toEqual([label, 'primary', false])
      expect(await chip('overview-kinds-all')).toEqual(['All', null, true])
      expect(await lines()).toEqual([...only])
      await pane.press({ key })
      expect(await chip(key)).toEqual([`✕ ${label}`, null, false])
      expect(await lines()).toEqual([...rest])
      await pane.press({ key })
      expect(await chip(key)).toEqual([label, null, true])
      expect(await chip('overview-kinds-all')).toEqual(['All', 'primary', false])
      expect(await lines()).toEqual(all)
    }
    // Only put back: the day B1B1B1 was created on has no line left.
    await pane.press({ key: 'overview-kind-parked' })
    expect(await days()).toBe(1)
    await pane.press({ key: 'overview-close' })
    await pane.unmount()
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    pane = await $.ui.mount(OVERVIEW)
    expect(await lines()).toEqual(['🔙 B1B1B1'])
    // All three rows hold at once; All clears its own only.
    await pane.press({ key: 'overview-lane-blocked' })
    await pane.press({ key: 'overview-person-Alex' })
    expect(await lines()).toEqual([])
    await pane.press({ key: 'overview-kinds-all' })
    expect(await lines()).toEqual(['🆕 B1B1B1'])
    await pane.press({ key: 'overview-lanes-all' })
    expect(await lines()).toEqual(['🆕 N1N1N1', '🆕 B1B1B1'])
  })

  test('left out alone, the Log shows everything else, several left out at once', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'N1N1N1', title: 'new', status: 'backlog', creator: 'Alex', created_at: ago(0.01), updated_at: ago(0.01) },
      { handle: 'B1B1B1', title: 'stuck', status: 'blocked', creator: 'Berk', blocked_reason: 'x', created_at: ago(0.02), updated_at: ago(0.02) },
      { handle: 'S1S1S1', title: 'judged', status: 'signoff', creator: 'Alex', created_at: ago(0.03), updated_at: ago(0.03) },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-tab-log' })
    const handles = async () => (await pane.findAll({ type: 'Text', text: LOG_LINE })).map(x => x.text.replace(LOG_LINE, '').slice(0, 6))
    const out = async (key: string) => {
      await pane.press({ key })
      await pane.press({ key })
    }
    await out('overview-lane-signoff')
    expect(await handles()).toEqual(['N1N1N1', 'B1B1B1'])
    await out('overview-lane-blocked')
    expect(await handles()).toEqual(['N1N1N1'])
    // All is not lit while anything is left out.
    expect((await pane.find({ key: 'overview-lanes-all' }))?.props.variant).toBeUndefined()
  })

  test('chosen and left out together, across both rows: what is chosen and not left out', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'N1N1N1', title: 'new', status: 'backlog', creator: 'Alex', created_at: ago(0.01), updated_at: ago(0.01) },
      { handle: 'B1B1B1', title: 'stuck', status: 'blocked', creator: 'Berk', blocked_reason: 'x', created_at: ago(0.02), updated_at: ago(0.02) },
      { handle: 'S1S1S1', title: 'judged', status: 'signoff', creator: 'Alex', created_at: ago(0.03), updated_at: ago(0.03) },
      { handle: 'C1C1C1', title: 'by Carla', status: 'signoff', creator: 'Carla', created_at: ago(0.04), updated_at: ago(0.04) },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-tab-log' })
    const handles = async () => (await pane.findAll({ type: 'Text', text: LOG_LINE })).map(x => x.text.replace(LOG_LINE, '').slice(0, 6))
    // Not Carla, but signoff and backlog: Alex's two.
    await pane.press({ key: 'overview-person-Carla' })
    await pane.press({ key: 'overview-person-Carla' })
    await pane.press({ key: 'overview-lane-signoff' })
    await pane.press({ key: 'overview-lane-backlog' })
    expect(await handles()).toEqual(['N1N1N1', 'S1S1S1'])
    // Alex chosen too, and backlog left out in the same row as signoff chosen.
    await pane.press({ key: 'overview-person-Alex' })
    await pane.press({ key: 'overview-lane-backlog' })
    expect(await handles()).toEqual(['S1S1S1'])
  })

  test('All clears its row of chosen and left out alike and is lit only then; the other row stays', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'N1N1N1', title: 'new', status: 'backlog', creator: 'Alex', created_at: ago(0.01), updated_at: ago(0.01) },
      { handle: 'B1B1B1', title: 'stuck', status: 'blocked', creator: 'Berk', blocked_reason: 'x', created_at: ago(0.02), updated_at: ago(0.02) },
      { handle: 'S1S1S1', title: 'judged', status: 'signoff', creator: 'Alex', created_at: ago(0.03), updated_at: ago(0.03) },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-tab-log' })
    const handles = async () => (await pane.findAll({ type: 'Text', text: LOG_LINE })).map(x => x.text.replace(LOG_LINE, '').slice(0, 6))
    const lit = async (key: string) => (await pane.find({ key }))?.props.variant === 'primary'
    await pane.press({ key: 'overview-person-Berk' })
    await pane.press({ key: 'overview-person-Berk' })
    await pane.press({ key: 'overview-lane-signoff' })
    await pane.press({ key: 'overview-lane-backlog' })
    await pane.press({ key: 'overview-lane-backlog' })
    expect(await handles()).toEqual(['S1S1S1'])
    expect(await lit('overview-lanes-all')).toBe(false)
    expect(await lit('overview-people-all')).toBe(false)
    await pane.press({ key: 'overview-lanes-all' })
    expect(await lit('overview-lanes-all')).toBe(true)
    expect((await pane.find({ key: 'overview-lane-backlog' }))?.props.label).toBe('backlog')
    // Berk stays left out: the people row was not cleared.
    expect(await handles()).toEqual(['N1N1N1', 'S1S1S1'])
    expect(await lit('overview-people-all')).toBe(false)
    await pane.press({ key: 'overview-people-all' })
    expect(await lit('overview-people-all')).toBe(true)
    expect(await handles()).toEqual(['N1N1N1', 'B1B1B1', 'S1S1S1'])
  })

  test('the top row is one line of buttons alike — the tabs on the left, Close at the right — and the open tab is the one highlighted', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...WORKING, assignee: 'Alex', updated_at: ago(0.1) }]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    for (const tab of ['queue', 'log', 'workers']) {
      await pane.press({ key: `overview-tab-${tab}` })
      // No frame anywhere: every button is drawn as the terminal draws a
      // Button, '[ label ]', one line high.
      expect(await pane.find({ key: 'overview-close-frame' })).toBeUndefined()
      expect(await pane.find({ key: `overview-tab-${tab}-frame` })).toBeUndefined()
      const labels = (await pane.findAll({ type: 'Button' } as never)).map(b => (b.props as { label: string }).label)
      expect(labels.slice(0, 5)).toEqual(['Queue', 'Log', 'Workers', 'Reports', 'Close'])
      // The open tab, and only it, is the primary button; the others are
      // dimmed. Close is never a tab.
      for (const other of ['queue', 'log', 'workers']) {
        const open = other === tab
        const b = await pane.find({ key: `overview-tab-${other}` })
        expect(b?.props.variant).toBe(open ? 'primary' : undefined)
        expect(b?.props.dimColor).toBe(!open)
      }
      expect((await pane.find({ key: 'overview-close' }))?.props.variant).toBeUndefined()
    }
    await pane.press({ key: 'overview-close' })
    await pane.unmount()
    // An unread board keeps the same head, Close alone at its right.
    w.nextFails = true
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    expect(await (await $.ui.mount(OVERVIEW)).find({ key: 'overview-top-row-close' })).toBeDefined()
  })

  test('every Log line starts with its kind\'s sign, one wide code point, so no column shifts', async ($, on) => {
    const w = world(on)
    w.tickets = [
      { handle: 'N1N1N1', title: 'new', status: 'backlog', creator: 'Alex', created_at: ago(0.01), updated_at: ago(0.01) },
      { handle: 'P1P1P1', title: 'back', status: 'blocked', creator: 'Berk', updated_by: 'Alex', blocked_reason: 'x', created_at: ago(5), updated_at: ago(2) },
    ]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'overview-tab-log' })
    const lines = (await pane.findAll({ type: 'Text', text: /\d\d:\d\d {2}[0-9A-Z]{6} / })).map(x => x.text)
    expect(lines).toHaveLength(3)
    const signs = lines.map(l => [...l][0]!)
    // Created and put back read apart, and the same kind always the same sign.
    expect(new Set(signs).size).toBe(2)
    for (const [i, line] of lines.entries()) {
      // A single code point a terminal draws two cells wide by default: no
      // variation selector, no joiner, nothing a terminal may draw one cell.
      expect(signs[i]).toMatch(/^\p{Emoji_Presentation}$/u)
      expect(line).not.toMatch(/[\uFE0E\uFE0F\u200D]/)
      // The clock starts at the same column on every line.
      expect([...line].indexOf(line.match(/\d\d:\d\d/)![0][0]!)).toBe(2)
    }
  })

  test('a board that cannot be read says so', async ($, on) => {
    const w = world(on)
    w.nextFails = true
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    expect(await (await $.ui.mount(OVERVIEW)).find({ type: 'Text', text: /could not be read/ })).toBeDefined()
  })
})

// 2QX7EW: what the Overview, its Workers tab, /cockpit workers and Accept
// show of the repository's other boards.
describe('a repository with several boards', () => {
  // Its lanes are not the default board's: 'draft' an agent's, 'approve' a
  // person's, the terminal one called 'published'. 'critique' is on both, an
  // agent's on the default board and a person's here.
  const VIDEO_LANES = [
    { id: 'backlog', agentic: false, context: '' },
    { id: 'draft', agentic: true, context: '' },
    { id: 'critique', agentic: false, context: '', human_exit: true },
    { id: 'approve', agentic: false, context: '', human_exit: true },
    { id: 'published', agentic: false, context: '', terminal: true },
  ]
  const video = (w: World) => {
    w.tickets = [{ ...WORKING, assignee: 'Alex', updated_at: ago(0.2) }, { handle: 'C1C1C1', title: 'judged', status: 'critique', assignee: 'Alex', updated_at: ago(0.2) }]
    w.boards.video = {
      lanes: VIDEO_LANES,
      tickets: [
        { handle: 'V1V1V1', title: 'intro', status: 'draft', assignee: 'Alex', updated_at: ago(0.1) },
        { handle: 'V2V2V2', title: 'outro', status: 'draft', assignee: '', updated_at: ago(0.1) },
        { handle: 'V3V3V3', title: 'credits', status: 'backlog', creator: 'Berk', created_at: ago(0.3), updated_at: ago(0.3) },
        { handle: 'V4V4V4', title: 'trailer', status: 'published', assignee: 'Alex', updated_at: ago(0.1), after_done_items: [{ n: 1, done: false, state: 'todo', text: 'announce it' }] },
        { handle: 'V5V5V5', title: 'teaser', status: 'critique', assignee: 'Alex', updated_at: ago(0.1) },
        { handle: 'V6V6V6', title: 'poster', status: 'approve', assignee: 'Berk', question: 'blue or red?', updated_at: ago(0.1) },
      ],
      next: ['V2V2V2'],
    }
  }
  const overview = async ($: Test$) => {
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    return $.ui.mount(OVERVIEW)
  }
  const textsOf = async (pane: { findAll: (q: { type: 'Text' }) => Promise<{ text: string }[]> }) => (await pane.findAll({ type: 'Text' })).map(x => x.text)

  test('every section holds the tickets of all of them, each by its own board\'s lanes and with its board named', async ($, on) => {
    const w = world(on)
    w.me = { identity: 'Alex', aliases: [] }
    video(w)
    await startSession($)
    const pane = await overview($)
    await pane.press({ key: 'overview-theirs' })
    const rows = (await textsOf(pane)).filter(x => /^[A-Z0-9]{6} \| /.test(x))
    expect(rows).toEqual([
      'V6V6V6 | approve (video) | Berk ',
      'V4V4V4 | published (video) | trailer',
      // The last touched first, whatever board it is on; V5V5V5 is a person's there.
      'V1V1V1 | draft (video) | intro',
      'T8QS1Y | in-progress | filter',
      'C1C1C1 | critique | judged',
      'V2V2V2 | draft (video) | outro',
      'V3V3V3 | backlog (video) | credits',
    ])
    await pane.press({ key: 'overview-tab-log' })
    expect((await textsOf(pane)).some(x => x.includes('V3V3V3 | backlog (video) | credits'))).toBe(true)
    expect((await textsOf(pane)).filter(x => x.includes('could not be read'))).toEqual([])
  })

  test('the Workers tab and /cockpit workers name the agents on every board', async ($, on) => {
    const w = world(on, { herdr: true })
    video(w)
    w.tabs = ['T8QS1Y', 'V1V1V1', 'V6V6V6'].map((id, i) => ({ tab_id: `w1:t${i}`, label: `${id}/worker`, agent_status: 'working' }))
    await startSession($)
    const pane = await overview($)
    await pane.press({ key: 'overview-tab-workers' })
    const lines = (await textsOf(pane)).filter(x => /^[A-Z0-9]{6}  /.test(x)).map(x => x.split(/ {2,}/).slice(0, 3))
    expect(lines).toEqual([['T8QS1Y', 'in-progress', 'worker'], ['V1V1V1', 'draft (video)', 'worker'], ['V6V6V6', 'approve (video)', 'worker']])
    expect((await $.command.run(typed('workers'))).text).toContain('V1V1V1 · draft (video) · worker')
  })

  test('/cockpit workers names a board that could not be read', async ($, on) => {
    const w = world(on, { herdr: true })
    video(w)
    w.tabs = [{ tab_id: 'w1:t1', label: 'V1V1V1/worker', agent_status: 'working' }]
    delete w.boards.video!.lanes
    await startSession($)
    expect((await $.command.run(typed('workers'))).text).toContain('Board video could not be read: jaira lanes: jaira: unknown flag: --board')
  })

  const UNREAD: { name: string; set: (w: World) => void; says: string[]; shows: string[] }[] = [
    { name: 'another one', set: w => { delete w.boards.video!.lanes }, says: ['Board video could not be read: jaira lanes: jaira: unknown flag: --board'], shows: ['T8QS1Y'] },
    { name: 'the default one', set: w => { w.listFails = true }, says: ['Board default could not be read: jaira list: jaira: timed out'], shows: ['V1V1V1'] },
    { name: 'the list of them', set: w => { w.boardsFail = `${OLDER}\n${JSON.stringify({ error: { code: 1, message: 'a lanes\ndirectory is unreadable' } })}` }, says: ['Other boards could not be read: jaira boards: a lanes directory is unreadable'], shows: ['T8QS1Y'] },
    { name: 'none: a jaira that knows no boards has one', set: w => { w.boardsFail = NO_COMMAND }, says: [], shows: ['T8QS1Y'] },
  ]
  for (const c of UNREAD) {
    test(`a board that cannot be read is named, the others stay: ${c.name}`, async ($, on) => {
      const w = world(on, { herdr: true })
      video(w)
      w.tabs = ['T8QS1Y', 'V1V1V1'].map((id, i) => ({ tab_id: `w1:t${i}`, label: `${id}/worker`, agent_status: 'working' }))
      await startSession($)
      c.set(w)
      const pane = await overview($)
      for (const tab of ['queue', 'log', 'workers']) {
        await pane.press({ key: `overview-tab-${tab}` })
        expect((await textsOf(pane)).filter(x => x.includes('could not be read'))).toEqual(c.says)
      }
      expect((await textsOf(pane)).filter(x => /^[A-Z0-9]{6}  /.test(x)).map(x => x.slice(0, 6))).toEqual(c.shows)
    })
  }

  test('with none of them readable the Overview says only that', async ($, on) => {
    const w = world(on)
    video(w)
    await startSession($)
    w.listFails = true
    delete w.boards.video!.lanes
    expect((await textsOf(await overview($))).filter(x => x.includes('could not be read'))).toEqual(['The board could not be read (jaira lanes, list or next failed).'])
  })

  const accept = async ($: Test$, w: World, on: string) => {
    w.ahead = 2
    w.subjects = ['feat(MG677R): cache key', `feat(${on}): intro`]
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
  }
  const pull = (w: World) => ran(w, 'bash', SPAWN).filter(r => r.includes('pr'))

  test('Accept names a ticket of the branch still open on another board', async ($, on) => {
    const w = world(on, { herdr: true })
    video(w)
    w.tickets = [SIGNOFF]
    await accept($, w, 'V1V1V1')
    expect(pull(w)).toEqual([])
    expect(w.toasts.at(-1)).toBe('MG677R accepted; no pull request for feat/mg677r yet: V1V1V1 (video) not in done')
  })

  for (const isOnDisk of [true, false]) {
    test(`Accept with a ticket jaira cannot read, its logbook file ${isOnDisk ? 'on disk in the branch\'s worktree: the pull request opens' : 'on the branch and gone from its worktree, as after a restore: none opens'}`, async ($, on) => {
      const w = world(on, { herdr: true })
      w.tickets = [SIGNOFF]
      w.branchLogbook = '.jaira/logbook/alex-20261222/01M21PJ9TQZGG6XTHCPAXXXXXX-intro.md\n'
      w.showFails = { XXXXXX: { exitCode: 5, stderr: 'not found' } }
      w.files.set('/.worktrees/repo-mg677r', '')
      if (isOnDisk) w.files.set(`/.worktrees/repo-mg677r/${w.branchLogbook.trim()}`, '')
      await accept($, w, 'XXXXXX')
      expect(pull(w)).toHaveLength(isOnDisk ? 1 : 0)
    })
  }

  test('Accept holds for a ticket restored and open again, though the branch still has its logbook file', async ($, on) => {
    const w = world(on, { herdr: true })
    video(w)
    w.tickets = [SIGNOFF]
    w.branchLogbook = '.jaira/logbook/alex-20261222/01M21PJ9TQZGG6XTHCPAV1V1V1-intro.md\n'
    await accept($, w, 'V1V1V1')
    expect(pull(w)).toEqual([])
    expect(w.toasts.at(-1)).toContain('V1V1V1 (video) not in done')
  })

  test('Accept takes a ticket in the last lane of its own board as finished, whatever that lane is called', async ($, on) => {
    const w = world(on, { herdr: true })
    video(w)
    w.tickets = [SIGNOFF]
    await accept($, w, 'V4V4V4')
    expect(pull(w)).toHaveLength(1)
  })

  for (const [name, ticket, opens] of [['is on no board that was read', 'V1V1V1', 0], ['is on a board that was read', 'D1D1D1', 1]] as const) {
    test(`Accept with a board unread, where the branch's other ticket ${name}: ${opens === 1 ? 'the pull request opens' : 'none opens, and it says which board'}`, async ($, on) => {
      const w = world(on, { herdr: true })
      video(w)
      w.tickets = [SIGNOFF, { handle: 'D1D1D1', title: 'finished', status: 'done' }]
      delete w.boards.video!.lanes
      await accept($, w, ticket)
      expect(pull(w)).toHaveLength(opens)
      const said = await textsOf(await $.ui.mount(MESSAGE('Next step after MG677R')))
      expect(said.some(x => x.includes('V1V1V1 may still be open: Board video could not be read'))).toBe(opens === 0)
    })
  }

  // A handle no board lists: jaira itself says what became of it.
  const FILED = '.jaira/logbook/alex-20261222/01M21PJ9TQZGG6XTHCPAXXXXXX-intro.md\n'
  const UNLISTED: { name: string; set: (w: World) => void; says?: string }[] = [
    { name: 'on a board this checkout does not have', set: w => { w.showFails = { XXXXXX: { exitCode: 2, stderr: JSON.stringify({ error: { code: 2, message: 'no such board "video"; boards here: default', reason: 'no_such_board' } }) } } }, says: 'XXXXXX may still be open: jaira show: no such board "video"; boards here: default' },
    { name: 'jaira gives no answer for', set: w => { w.showFails = { XXXXXX: { exitCode: 1, stderr: 'jaira: timed out' } } }, says: 'XXXXXX may still be open: jaira show: jaira: timed out' },
    { name: 'whose file here is damaged, or that is no ticket', set: w => { w.showFails = { XXXXXX: { exitCode: 5, stderr: JSON.stringify({ error: { code: 5, message: 'ticket: not found: XXXXXX', reason: 'not_found' } }) } } }, says: 'XXXXXX may still be open: jaira show: ticket: not found: XXXXXX' },
    { name: 'jaira shows and no board lists', set: w => { w.shows.XXXXXX = { status: 'todo', filed_away: '' } }, says: 'XXXXXX may still be open: no board lists it' },
    { name: 'filed away, on a jaira without boards', set: w => { w.boardsFail = NO_COMMAND } },
    { name: 'filed away, with a board unread', set: w => { w.shows.XXXXXX = { status: 'done', filed_away: 'C:\\repo\\.jaira\\logbook\\x\\01M21PJ9TQZGG6XTHCPAXXXXXX-x.md' }; w.boards.video = { tickets: [] } } },
    { name: 'filed away', set: () => {} },
    { name: 'rejected', set: w => { w.shows.XXXXXX = { filed_away: '/repo/.jaira/archive/01M21PJ9TQZGG6XTHCPAXXXXXX-x.md' } }, says: 'XXXXXX is rejected' },
    { name: 'filed on the branch alone, its board gone', set: w => { w.branchLogbook = FILED; w.showFails = { XXXXXX: { exitCode: 2, stderr: 'no such board "video"' } } } },
    { name: 'restored from the logbook and then rejected', set: w => { w.branchLogbook = FILED; w.shows.XXXXXX = { filed_away: '/repo/.jaira/archive/01M21PJ9TQZGG6XTHCPAXXXXXX-x.md' } }, says: 'XXXXXX is rejected' },
    { name: 'restored from the logbook onto a board unread', set: w => { w.branchLogbook = FILED; w.boards.video = { tickets: [{ handle: 'XXXXXX', status: 'draft' }] } }, says: 'XXXXXX may still be open: Board video could not be read' },
    { name: 'filed on the branch, its file not here yet', set: w => { w.branchLogbook = FILED; w.showFails = { XXXXXX: { exitCode: 5, stderr: 'not found' } } } },
    { name: 'not filed, another one is', set: w => { w.branchLogbook = FILED.replace('XXXXXX', 'YYYYYY'); w.showFails = { XXXXXX: { exitCode: 5, stderr: 'not found' } } }, says: 'XXXXXX may still be open' },
  ]
  for (const c of UNLISTED) {
    test(`Accept with a ticket of the branch ${c.name}: ${c.says === undefined ? 'the pull request opens' : 'none opens, and it says why'}`, async ($, on) => {
      const w = world(on, { herdr: true })
      w.tickets = [SIGNOFF]
      c.set(w)
      await accept($, w, 'XXXXXX')
      expect(pull(w)).toHaveLength(c.says === undefined ? 1 : 0)
      if (c.says !== undefined) expect((await textsOf(await $.ui.mount(MESSAGE('Next step after MG677R')))).join('\n')).toContain(c.says)
    })
  }

  test('a board missing from one read of the Workers tab costs its agents neither their time nor the stone a chunk', async ($, on) => {
    const w = world(on, { herdr: true })
    video(w)
    ;(w.boards.video!.tickets[0] as { dod_items?: unknown }).dod_items = [{ done: false, state: 'todo' }]
    w.tabs = ['T8QS1Y', 'V1V1V1'].map((id, i) => ({ tab_id: `w1:t${i}`, label: `${id}/worker`, agent_status: 'working' }))
    await startSession($)
    const pane = await overview($)
    const lines = async () => (await textsOf(pane)).filter(x => /^[A-Z0-9]{6}  /.test(x)).map(x => x.trim())
    // Showing the tab reads the boards; on another tab no frame runs.
    const read = async () => {
      await pane.press({ key: 'overview-tab-queue' })
      await pane.press({ key: 'overview-tab-workers' })
    }
    await read()
    await pane.press({ key: 'overview-tab-queue' })
    await w.clock.advance(65_000)
    const lanes = w.boards.video!.lanes
    delete w.boards.video!.lanes
    await read()
    expect((await lines()).map(x => x.slice(0, 6))).toEqual(['T8QS1Y'])
    expect((await textsOf(pane)).some(x => x.includes('▞'))).toBe(false)
    const gone = w.tabs.splice(0, 1)
    await read()
    w.boards.video!.lanes = lanes
    w.tabs = w.tabs.concat(gone)
    await read()
    expect((await lines()).find(x => x.startsWith('V1V1V1'))).toContain(' 1m ')
    // Its board was read all along: it was gone, and starts anew.
    expect((await lines()).find(x => x.startsWith('T8QS1Y'))).toContain(' <1m ')
  })

  // .jaira/pr-when says signoff: a ticket has arrived from its own board's
  // signoff on, and only in the last lane of a board without one.
  test('what holds a pull request, by each board\'s own lanes', () => {
    const board = (name: string | undefined, lanes: object[], tickets: object[]) => ({ ...(name === undefined ? {} : { name }), lanes: JSON.stringify({ lanes }), list: JSON.stringify({ tickets }), next: '' })
    const boards = [
      board(undefined, LANES.lanes, [{ handle: 'AAAAAA', status: 'signoff' }, { handle: 'BBBBBB', status: 'done' }]),
      board('video', VIDEO_LANES, [{ handle: 'CCCCCC', status: 'approve' }, { handle: 'DDDDDD', status: 'published' }]),
      board('odd', [{ id: 'done', agentic: false, context: '' }], [{ handle: 'EEEEEE', status: 'done' }]),
    ]
    const named = ['AAAAAA', 'BBBBBB', 'CCCCCC', 'DDDDDD', 'EEEEEE', 'FFFFFF']
    expect(pendingOf(boards, named, 'done')).toEqual({ pending: ['AAAAAA', 'CCCCCC (video)', 'EEEEEE (odd)'], unknown: ['FFFFFF'] })
    expect(pendingOf(boards, named, 'signoff')).toEqual({ pending: ['CCCCCC (video)', 'EEEEEE (odd)'], unknown: ['FFFFFF'] })
  })

  test('.jaira/pr-when says signoff: a ticket on another board is held by that board\'s signoff', async ($, on) => {
    const w = world(on, { herdr: true })
    w.prWhen = 'signoff'
    w.tickets = []
    w.shows.MG677R = { status: 'signoff', board: 'video' }
    w.boards.video = { lanes: [{ id: 'signoff', agentic: false, context: '', human_exit: true }, { id: 'published', agentic: false, context: '', terminal: true }], tickets: [{ ...SIGNOFF, next_lane: 'published' }] }
    await accept($, w, 'MG677R')
    expect(ran(w, 'jaira', 'move').filter(r => r.includes('--force'))).toEqual([])
    expect(w.toasts.at(-1)).toContain('MG677R stays in signoff: opening the pull request for feat/mg677r')
  })
})

describe('the workers tab', () => {
  const WIDTH = 160
  const workersTab = async ($: Test$, columns = WIDTH, rows = 40) => {
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const base = OVERVIEW as { props: { scroll: object } }
    const pane = await $.ui.mount({ ...base, props: { ...base.props, bodyColumns: columns, scroll: { ...base.props.scroll, bodyRows: rows } } } as never)
    await pane.press({ key: 'overview-tab-workers' })
    return pane
  }
  type Pane = Awaited<ReturnType<typeof workersTab>>
  const texts = async (pane: Pane) => (await pane.findAll({ type: 'Text' })).map(x => x.text)
  // The picture's rows: whole lines of the pane's width. A row of one style
  // is its own single run too: findAll gives it twice in a row.
  const pictureOf = async (pane: Pane, columns = WIDTH) =>
    (await texts(pane)).filter((t, i, all) => t.length === columns && !/^[A-Z0-9]{6}  /.test(t) && all[i - 1] !== t)
  // One line per agent beneath the picture, its trailing room trimmed.
  const linesOf = async (pane: Pane) => (await texts(pane)).filter(t => /^[A-Z0-9]{6}  /.test(t)).map(t => t.replace(/\s+$/, ''))
  const dod = (done: number, of: number) => Array.from({ length: of }, (_, i) => ({ done: i < done, state: i < done ? 'done' : 'todo' }))

  test('the stone: a pebble for nothing open, never smaller for more, never past its box', () => {
    expect(stoneSize(0, 30, 10)).toEqual({ w: 3, h: 1 })
    expect(stoneSize(-2, 30, 10)).toEqual({ w: 3, h: 1 })
    let last = stoneSize(0, 30, 10)
    for (const open of [1, 2, 3, 5, 9, 16, 40, 100, 1000]) {
      const size = stoneSize(open, 30, 10)
      expect(size.w).toBeGreaterThanOrEqual(last.w)
      expect(size.h).toBeGreaterThanOrEqual(last.h)
      expect(size.w).toBeLessThanOrEqual(30)
      expect(size.h).toBeLessThanOrEqual(10)
      last = size
    }
    // Four times the work reads larger, not four times as wide.
    expect(stoneSize(4, 99, 99)).toEqual({ w: 12, h: 3 })
    expect(stoneSize(16, 99, 99)).toEqual({ w: 20, h: 5 })
    // A box smaller than a pebble still holds one cell.
    expect(stoneSize(9, 0, 0)).toEqual({ w: 1, h: 1 })
  })

  test('how long an agent has been seen reads in minutes, then hours', () => {
    expect([0, 59_999, 60_000, 59 * 60_000, 65 * 60_000, 25 * 3_600_000, -5].map(durationOf)).toEqual(['<1m', '<1m', '1m', '59m', '1h05', '25h00', '<1m'])
  })

  test('a report\'s first line: a notification\'s result without tags and blank lines, else the text', () => {
    expect(reportLine('<task-notification>\n<summary>x</summary>\n<result>\n\n  done: moved.\nmore\n</result>')).toBe('done: moved.')
    expect(reportLine('<task-notification>\n<task-id>a1</task-id> <status>done</status>\nplain message\nsecond')).toBe('plain message')
    expect(reportLine('')).toBe('')
    expect(reportLine('<result>\n</result>')).toBe('')
    // Angle brackets inside a line of content are content, never stripped.
    for (const line of ['keyed by Map<string, number> and a < b check > fixed', 'if n<3 then x>2', 'moved <id> to critique', '<b>bold</b> start'])
      expect(reportLine(`<task-notification>\n<result>\n${line}\n</result>`)).toBe(line)
    // A line an agent wrote to make a pattern backtrack is read in linear time.
    for (const line of ['<a></a>'.repeat(5000) + 'x', '<a>'.repeat(5000) + 'x', '<a '.repeat(5000) + '>x', `<${'a'.repeat(20000)}>x</b>`]) {
      const start = performance.now()
      expect(reportLine(`<result>\n${line}\n</result>`)).toBe(line)
      expect(performance.now() - start).toBeLessThan(200)
    }
  })

  test('a ticket with an open question and no agent is no figure; one with an agent waits for the answer', async ($, on) => {
    const w = world(on, { herdr: true })
    const asking = { handle: 'Q1Q1Q1', title: 'asks', status: 'human', next_lane: 'review', question: 'which one?' }
    w.tickets = [HUMAN, asking, { ...WORKING, assignee: 'Alex' }]
    w.tabs = [
      { tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' },
      { tab_id: 'w1:t2', label: 'Q1Q1Q1/worker', agent_status: 'idle' },
    ]
    await startSession($)
    const lines = await linesOf(await workersTab($))
    expect(lines.map(l => l.slice(0, 6))).toEqual(['T8QS1Y', 'Q1Q1Q1'])
    expect(lines[1]).toContain('waits for an answer')
    expect(lines.join('\n')).not.toContain('K7P2QX')
  })

  // Herdr's `blocked` is an approval dialog open in the agent's tab: it holds
  // the agent whatever else is true, an open question included.
  for (const question of ['', 'which one?']) {
    test(`an agent held at an approval dialog waits for approval, its mark a '!'${question ? ', over an open question' : ''}`, async ($, on) => {
      const w = world(on, { herdr: true })
      w.tickets = [{ ...WORKING, assignee: 'Alex', question }]
      w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'blocked' }]
      await startSession($)
      const pane = await workersTab($)
      const lines = await linesOf(pane)
      expect(lines).toHaveLength(1)
      expect(lines[0]).toMatch(/^T8QS1Y {2}in-progress {2}worker {2}waits for approval /)
      const picture = await pictureOf(pane)
      expect(picture.some(l => l.includes('!'))).toBe(true)
      expect(picture.some(l => /[?z]/.test(l.replace(/\d+ open/, '')))).toBe(false)
    })
  }

  test('only tickets with an open question and nobody on them: nobody on the board', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [HUMAN, { handle: 'Z1Z1Z1', title: 'old', status: 'signoff', next_lane: 'done', question: 'accept?' }]
    await startSession($)
    expect(await (await workersTab($)).find({ type: 'Text', text: 'No agent on the board right now.' })).toBeDefined()
  })

  test('one line per agent: ticket, lane, kind, state, how long it has been seen, and the first line of its last report', async ($, on) => {
    const report = '<task-notification>\n<task-id>a1</task-id>\n<result>\n\nT8QS1Y: tests green, moving to critique.\nsecond line\n</result>\n</task-notification>'
    const w = world(on, { herdr: true, store: { 'report:/repo:T8QS1Y': [{ at: '2026-11-21T10:00:00Z', origin: 'peer', session: 's', text: report }] } })
    w.tickets = [{ ...WORKING, assignee: 'Alex' }, { handle: 'R1R1R1', title: 'judged', status: 'review', next_lane: 'signoff', question: '' }]
    w.tabs = [
      { tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' },
      { tab_id: 'w1:t2', label: 'R1R1R1/review', agent_status: 'idle' },
      // A person's own chat is not an agent.
      { tab_id: 'w1:t3', label: 'T8QS1Y/explain', agent_status: 'working' },
    ]
    w.agents = [{ id: 'a1', description: 'bughunt T8QS1Y', type: 'claude', status: 'running' }]
    await startSession($)
    const pane = await workersTab($)
    expect(await linesOf(pane)).toEqual([
      'T8QS1Y  in-progress  subagent  working    <1m  T8QS1Y: tests green, moving to critique.',
      'T8QS1Y  in-progress  worker    working    <1m  T8QS1Y: tests green, moving to critique.',
      'R1R1R1  review       review    resting    <1m  judged',
    ])
    // Read again after another tab: the time it was first seen stays.
    await pane.press({ key: 'overview-tab-queue' })
    await w.clock.advance(6 * 60_000)
    await pane.press({ key: 'overview-tab-workers' })
    expect((await linesOf(pane))[1]).toBe('T8QS1Y  in-progress  worker    working     6m  T8QS1Y: tests green, moving to critique.')
  })

  test('every agent stands at one stone, its count the open definition-of-done items of the tickets with an agent', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [
      { ...WORKING, assignee: 'Alex', dod_items: [...dod(1, 4), { done: false, state: 'superseded' }] },
      { handle: 'C1C1C1', title: 'judged', status: 'critique', question: '', dod_items: dod(0, 2) },
      // No agent on it: its work is not at the stone.
      { handle: 'N1N1N1', title: 'idle', status: 'in-progress', question: '', dod_items: dod(0, 9) },
    ]
    w.tabs = [
      { tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' },
      { tab_id: 'w1:t2', label: 'C1C1C1/worker', agent_status: 'working' },
      { tab_id: 'w1:t3', label: 'C1C1C1/bughunt', agent_status: 'working' },
    ]
    await startSession($)
    const picture = await pictureOf(await workersTab($))
    // Three open on T8QS1Y, two on C1C1C1 counted once however many work it.
    expect(picture.some(l => l.includes('5 open'))).toBe(true)
    // Three crabs on one ground line, none on a track of its own.
    expect(picture.filter(l => l.includes('▐▛███▜▌')).join('').split('▐▛███▜▌').length - 1).toBe(3)
    expect(picture.filter(l => /^─+$/.test(l))).toHaveLength(1)
  })

  test('a definition-of-done item ticked makes the stone smaller, and a chunk falls from it', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [{ ...WORKING, assignee: 'Alex', dod_items: dod(0, 9) }]
    w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' }]
    await startSession($)
    const pane = await workersTab($)
    // The stone's cells: its runs of rock, which no crab's run matches.
    const stone = async () => (await texts(pane)).filter(t => /^(▟█*▙|█+|▄+)$/.test(t)).join('').length
    const big = await stone()
    const before = await pictureOf(pane)
    expect(before.some(l => l.includes('9 open'))).toBe(true)
    expect(before.some(l => l.includes('▞'))).toBe(false)
    w.tickets = [{ ...WORKING, assignee: 'Alex', dod_items: dod(8, 9) }]
    await w.clock.advance(5000)
    const after = await pictureOf(pane)
    expect(after.some(l => l.includes('1 open'))).toBe(true)
    expect(after.some(l => l.includes('▞'))).toBe(true)
    expect(await stone()).toBeLessThan(big)
    // It has fallen after a few frames.
    await w.clock.advance(250 * 8)
    expect((await pictureOf(pane)).some(l => l.includes('▞'))).toBe(false)
  })

  for (const n of [1, 4, 8, 16, 30]) {
    test(`${n} agents and all their lines fit 40 rows × 100 columns without scrolling`, async ($, on) => {
      const w = world(on, { herdr: true })
      const ids = Array.from({ length: n }, (_, i) => `A${String(i).padStart(2, '0')}AAA`)
      w.tickets = ids.map(handle => ({ handle, title: handle, status: 'in-progress', question: '', dod_items: dod(0, 3) }))
      w.tabs = ids.map((id, i) => ({ tab_id: `w1:t${i}`, label: `${id}/worker`, agent_status: 'working' }))
      await startSession($)
      const pane = await workersTab($, 100, 40)
      const picture = await pictureOf(pane, 100)
      const lines = await linesOf(pane)
      expect(lines).toHaveLength(n)
      // 40 rows less the head: the tabs and Close, one line.
      expect(picture.length + lines.length).toBeLessThanOrEqual(39)
      const crabs = picture.join('\n')
      const big = crabs.split('▐▛███▜▌').length - 1
      const small = crabs.split('▐▛▜▌').length - 1
      // Every agent stands in the picture: the big crab while they all fit, else the small one.
      expect(big + small).toBe(n)
      expect(big === n || small === n).toBe(true)
      if (n === 30) expect(small).toBe(n)
    })
  }

  test('working hammers in place; resting sits still', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [{ ...WORKING, assignee: 'Alex' }]
    w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' }]
    await startSession($)
    const pane = await workersTab($)
    const seen: string[] = []
    for (let i = 0; i < 4; i++) {
      seen.push((await pictureOf(pane)).join('\n').replace(/[✻✳✶✢]/g, ''))
      await w.clock.advance(250)
    }
    expect(new Set(seen).size).toBe(2)
    w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'idle' }]
    await w.clock.advance(5000)
    const resting: string[] = []
    for (let i = 0; i < 4; i++) {
      resting.push((await pictureOf(pane)).join('\n'))
      await w.clock.advance(250)
    }
    expect(new Set(resting).size).toBe(1)
    expect(resting[0]).toContain('▀▀▀▀▀')
  })

  test('two tickets never wear the same colour or hat, and each keeps both on every read', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [{ ...WORKING, assignee: 'Alex' }, { handle: 'C1C1C1', title: 'judged', status: 'critique', question: '' }]
    w.tabs = [
      { tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' },
      { tab_id: 'w1:t2', label: 'C1C1C1/worker', agent_status: 'working' },
    ]
    await startSession($)
    const pane = await workersTab($)
    // Each ticket's colour as its line's handle wears it.
    const colors = async () => Object.fromEntries((await pane.findAll({ type: 'Text' }))
      .filter(x => /^[A-Z0-9]{6}$/.test(x.text) && (x.props as { bold?: boolean }).bold === true)
      .map(x => [x.text, (x.props as { color?: string }).color]))
    const first = await colors()
    expect(first.T8QS1Y).toBeDefined()
    expect(first.T8QS1Y).not.toBe(first.C1C1C1)
    const more = ['A1A1A1', 'A2A2A2', 'A3A3A3', 'A4A4A4']
    w.tickets = [...w.tickets, ...more.map(handle => ({ handle, title: handle, status: 'in-progress', question: '' }))]
    w.tabs = [...w.tabs, ...more.map((id, i) => ({ tab_id: `w1:x${i}`, label: `${id}/worker`, agent_status: 'working' }))]
    await w.clock.advance(5000)
    const after = await colors()
    expect(after.T8QS1Y).toBe(first.T8QS1Y)
    expect(after.C1C1C1).toBe(first.C1C1C1)
    expect(new Set(Object.values(after)).size).toBe(6)
  })

  test('once a ticket leaves, two that had to share a colour never keep sharing it', async ($, on) => {
    const w = world(on, { herdr: true })
    const ids = ['AAAAAA', 'BBBBBB', 'CCCCCC', 'DDDDDD', 'EEEEEE', 'FFFFFF', 'GGGGGG']
    const board = (on: string[]) => {
      w.tickets = on.map(handle => ({ handle, title: handle, status: 'in-progress', question: '' }))
      w.tabs = on.map((id, i) => ({ tab_id: `w1:t${i}`, label: `${id}/worker`, agent_status: 'working' }))
    }
    board(ids)
    await startSession($)
    const pane = await workersTab($)
    const colors = async () => (await pane.findAll({ type: 'Text' })).filter(x => /^[A-Z]{6}$/.test(x.text) && (x.props as { bold?: boolean }).bold === true).map(x => (x.props as { color?: string }).color)
    expect(new Set(await colors()).size).toBe(6)
    board(ids.filter(id => id !== 'BBBBBB'))
    await w.clock.advance(5000)
    expect(new Set(await colors()).size).toBe(6)
  })

  test('nobody on the board says so', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [WORKING]
    await startSession($)
    expect(await (await workersTab($)).find({ type: 'Text', text: 'No agent on the board right now.' })).toBeDefined()
  })

  test('an Overview with no room to show it starts no frames, even on the Workers tab', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' }]
    await startSession($)
    const pane = await workersTab($)
    await pane.press({ key: 'overview-close' })
    w.noRoom = true
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const before = ran(w, 'herdr', 'tab', 'list').length
    await w.clock.advance(20_000)
    expect(ran(w, 'herdr', 'tab', 'list').length).toBe(before)
  })

  test('a read of the board still running is not started a second time', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' }]
    await startSession($)
    await workersTab($)
    const reads = () => ran(w, 'herdr', 'tab', 'list').length
    const before = reads()
    w.heldTabs = []
    // Two reads due, the first one hanging: only one asked.
    await w.clock.advance(10_000)
    expect(reads()).toBe(before + 1)
    // Once it ends, the next one is asked when it is due.
    w.heldTabs.shift()!()
    w.heldTabs = undefined
    await w.clock.advance(5000)
    expect(reads()).toBe(before + 2)
  })

  test('a read still running when the tab changes or the pane closes starts no frames: nothing is read after Close', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' }]
    await startSession($)
    const reads = () => ran(w, 'herdr', 'tab', 'list').length
    // Lets the plugin run until its read of Herdr's tabs is held.
    const held = async () => {
      for (let i = 0; i < 50 && w.heldTabs!.length === 0; i++) await w.clock.advance(0)
      expect(w.heldTabs!.length).toBe(1)
    }
    // Lets the held read go, and the plugin finish what it did with it.
    const release = async () => {
      w.heldTabs!.shift()!()
      for (let i = 0; i < 50; i++) await w.clock.advance(0)
    }
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const pane = await $.ui.mount(OVERVIEW)
    w.heldTabs = []
    // Workers pressed, its read hangs; Queue is shown before it ends.
    const workers = pane.press({ key: 'overview-tab-workers' }).then(() => undefined)
    await held()
    await pane.press({ key: 'overview-tab-queue' })
    await release()
    await workers
    // Workers again, and the pane closed while its read hangs.
    const again = pane.press({ key: 'overview-tab-workers' }).then(() => undefined)
    await held()
    await pane.press({ key: 'overview-close' })
    await release()
    await again
    w.heldTabs = undefined
    const before = reads()
    await w.clock.advance(20_000)
    expect(reads()).toBe(before)
  })

  test('the frames stop when another tab is shown and when the pane closes', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' }]
    await startSession($)
    const reads = () => ran(w, 'herdr', 'tab', 'list').length
    const pane = await workersTab($)
    let before = reads()
    await w.clock.advance(5000)
    expect(reads()).toBe(before + 1)
    await pane.press({ key: 'overview-tab-queue' })
    before = reads()
    await w.clock.advance(20_000)
    expect(reads()).toBe(before)
    await pane.press({ key: 'overview-tab-workers' })
    await pane.press({ key: 'overview-close' })
    before = reads()
    await w.clock.advance(20_000)
    expect(reads()).toBe(before)
  })
})

describe('following a pull request (CRASZS)', () => {
  const press = async ($: Test$) => {
    await startSession($)
    await pressAccept($, await $.ui.mount(BAND), 'MG677R')
  }
  const open = (n: number, extra: Record<string, unknown> = {}) =>
    JSON.stringify({ prs: [{ number: n, state: 'open', tickets: ['MG677R'], settled: true, unsettled: [], ...extra }] })
  const prReads = (w: World) => ran(w, 'jaira', 'pr')
  const follow = (n: number) =>
    `jaira-cockpit: pull request #${n} for MG677R is open - follow it: run 'jaira pr --watch --number ${n}' under a Monitor (one line per change, it ends when the pull request is merged or closed)`

  test('the pr lane Accept started: the pull request is looked for each minute and handed to this session once it is there, once', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.prReads = [JSON.stringify({ prs: [] }), open(12)]
    await press($)
    // Nothing is asked at the press itself: the lane has only just started.
    expect(prReads(w)).toEqual([])
    await w.clock.advance(60_000)
    expect(prReads(w)).toEqual([['jaira', 'pr', 'feat/mg677r', '--json', '@/repo']])
    expect(inPassing(w).filter(x => x.includes('pull request #'))).toEqual([])
    await w.clock.advance(60_000)
    expect(inPassing(w).filter(x => x.includes('pull request #'))).toEqual([follow(12)])
    await w.clock.advance(10 * 60_000)
    expect(prReads(w)).toHaveLength(2)
  })

  test('a pull request that never appears is looked for twenty times, then no more', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    await press($)
    for (let i = 0; i < 40; i++) await w.clock.advance(60_000)
    expect(prReads(w)).toHaveLength(20)
    // Nobody else would say so: the teamlead is woken, once.
    expect(w.submitted.filter(x => x.includes('none was found'))).toEqual(['jaira-cockpit: Accept on MG677R started the pull request for feat/mg677r, and none was found (looked for 20 minutes) - look at the tab MG677R/pr'])
    expect(inPassing(w).filter(x => x.includes('pull request #'))).toEqual([])
  })

  test('jaira pr refusing (no gh, no sign-in) ends the looking at once', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.prReads = ['!jaira: pr: not signed in']
    await press($)
    for (let i = 0; i < 5; i++) await w.clock.advance(60_000)
    expect(prReads(w)).toHaveLength(1)
    expect(w.submitted.filter(x => x.includes('none was found'))).toEqual([expect.stringContaining('none was found (jaira pr: jaira: pr: not signed in)')])
  })

  test('a forge failing for a minute (exit 1) is asked again; the pull request is handed over once it answers', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.prReads = ['?jaira: pr: gh: HTTP 502', open(12)]
    await press($)
    await w.clock.advance(60_000)
    await w.clock.advance(60_000)
    expect(prReads(w)).toHaveLength(2)
    expect(inPassing(w).filter(x => x.includes('pull request #'))).toEqual([follow(12)])
  })

  test('a store that takes no writes: the pull request is handed over all the same', async ($, on) => {
    const w = world(on, { herdr: true })
    w.ahead = 3
    w.prReads = [open(12)]
    w.storeRefuses = ''
    await press($)
    await w.clock.advance(60_000)
    expect(w.submitted.filter(x => x.includes('pull request #'))).toEqual([follow(12)])
  })

  test('a pull request handed over before is not handed over again, also by a later session', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'pr-followed:/repo:12': true } })
    w.ahead = 3
    w.prReads = [open(12)]
    await press($)
    await w.clock.advance(60_000)
    expect(prReads(w)).toHaveLength(1)
    expect(inPassing(w).filter(x => x.includes('pull request #'))).toEqual([])
  })

  describe('.jaira/pr-when says signoff', () => {
    const paneText = async ($: Test$) => {
      const pane = await $.ui.mount(MESSAGE('Accept MG677R failed'))
      return (await pane.findAll({ type: 'Text' })).map(x => x.text).join('\n')
    }
    const moved = (w: World) => ran(w, 'jaira', 'move').filter(r => r.includes('--force'))

    test('no pull request yet: Accept opens it through the pr lane and the ticket stays in signoff', async ($, on) => {
      const w = world(on, { herdr: true })
      w.prWhen = 'signoff'
      w.ahead = 3
      await press($)
      expect(moved(w)).toEqual([])
      expect(ran(w, 'bash', SPAWN)).toEqual([['bash', SPAWN, '--no-worktree', '--parent', 'uds:/tmp/cc-socks-1000/77.sock', 'mg677r', 'MG677R', 'pr', '/.worktrees/repo-mg677r', '@/.worktrees/repo-mg677r']])
      expect(w.toasts.at(-1)).toContain('MG677R stays in signoff: opening the pull request for feat/mg677r')
      expect(w.submitted).toEqual([])
    expect(inPassing(w)).toEqual(['jaira-cockpit: the person pressed Accept on MG677R; this board opens the pull request in signoff, so the pr lane is opening it for feat/mg677r and MG677R stays in signoff until the review round is settled'])
    })

    test('a pull request open and not settled: nothing moves, and the pane says what is in the way', async ($, on) => {
      const w = world(on, { herdr: true })
      w.prWhen = 'signoff'
      w.ahead = 3
      w.prs = [{ number: 12 }]
      w.prReads = [open(12, { settled: false, unsettled: ['2 open threads', 'review pending: copilot'] })]
      await press($)
      expect(moved(w)).toEqual([])
      expect(ran(w, 'bash', SPAWN)).toEqual([])
      const text = await paneText($)
      expect(text).toContain('#12: 2 open threads')
      expect(text).toContain('#12: review pending: copilot')
      expect(text).toContain('MG677R stays in signoff; nothing was moved.')
    })

    test('a pull request settled: Accept moves the ticket to done as everywhere', async ($, on) => {
      const w = world(on, { herdr: true })
      w.prWhen = 'signoff'
      w.ahead = 3
      w.prs = [{ number: 12 }]
      w.prReads = [open(12)]
      await press($)
      expect(moved(w)).toHaveLength(1)
    })

    test('the forge lists a pull request jaira pr does not show open from origin: held, a person tells whose it is', async ($, on) => {
      const w = world(on, { herdr: true })
      w.prWhen = 'signoff'
      w.ahead = 3
      w.prs = [{ number: 12 }]
      w.prReads = [JSON.stringify({ prs: [] })]
      await press($)
      expect(moved(w)).toEqual([])
      expect(ran(w, 'bash', SPAWN)).toEqual([])
      expect(await paneText($)).toContain('none is open from this repository')
    })

    test('another ticket on the branch not in signoff yet: nothing opens and nothing moves', async ($, on) => {
      const w = world(on, { herdr: true })
      w.prWhen = 'signoff'
      w.ahead = 2
      w.subjects = ['feat(MG677R): cache key', 'fix(AB12CD): other']
      w.tickets = [SIGNOFF, { ...SIGNOFF, handle: 'AB12CD', status: 'critique' }]
      await press($)
      expect(moved(w)).toEqual([])
      expect(ran(w, 'bash', SPAWN)).toEqual([])
      expect(await paneText($)).toContain('the pull request for feat/mg677r waits: AB12CD not in signoff yet')
    })

    test('no lock against a second press: each press starts the pr lane, no tab state is read, nothing moves', async ($, on) => {
      const w = world(on, { herdr: true })
      w.prWhen = 'signoff'
      w.ahead = 3
      await press($)
      w.tabs = [{ tab_id: 'w1:t7', label: 'MG677R/pr', agent_status: 'blocked' }]
      await w.clock.advance(3_000)
      await pressAccept($, await $.ui.mount(BAND), 'MG677R')
      expect(ran(w, 'bash', SPAWN)).toHaveLength(2)
      expect(moved(w)).toEqual([])
    })

    test('an open definition-of-done item refuses the press before any pull request is opened', async ($, on) => {
      const w = world(on, { herdr: true })
      w.prWhen = 'signoff'
      w.ahead = 3
      w.refusals = [...w.refusals, { code: 'needs_nonmodel_signal', message: 'the definition of done is not met: criterion 1 is still open' }]
      await startSession($)
      const pane = await pressAccept($, await $.ui.mount(BAND), 'MG677R')
      expect(ran(w, 'bash', SPAWN)).toEqual([])
      expect(ran(w, 'jaira', 'roles', 'list')).toEqual([])
      expect(moved(w)).toEqual([])
      // A gate's refusal is said in the Acceptance pane (2V50Y5), not the message pane.
      expect((await pane.findAll({ type: 'Text' })).map(x => x.text).join('\n')).toContain('criterion 1 is still open')
    })

    test('pr-when that cannot be read counts as done: Accept moves the ticket as on any board', async ($, on) => {
      const w = world(on, { herdr: true })
      w.rolesFails = true
      w.ahead = 3
      await press($)
      expect(moved(w)).toHaveLength(1)
      expect(ran(w, 'jaira', 'pr')).toEqual([])
    })

    test('a forge that cannot be asked holds the ticket too, and says why', async ($, on) => {
      const w = world(on, { herdr: true })
      w.prWhen = 'signoff'
      w.ahead = 3
      w.prs = null
      await press($)
      expect(moved(w)).toEqual([])
      expect(await paneText($)).toContain('pull requests not checked')
    })
  })
})

// 76ERHH: a press writes from a disk that holds the ticket as its ref has it.
// A file on the ref alone, or one older than the ref, refused every Accept and
// Give back ("on its ref and not on your disk"); the cockpit pulls it first.
describe('a ticket not on the disk the press writes from', () => {
  const OWN = '@/.worktrees/repo-mg677r'
  const MAIN = '@/repo'
  // The main checkout alone: the ticket has no worktree of its own.
  const ALONE = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n'
  const press = async ($: Test$, w: World, how: 'accept' | 'give back') => {
    const ui = await $.ui.mount(BAND)
    if (how === 'accept') return void (await pressAccept($, ui, 'MG677R', w))
    await ui.press({ key: 'acceptance-MG677R' })
    const typed = (await $.ui.mount(ACCEPT('Acceptance of MG677R'))).input({ key: 'typed-MG677R', text: 'fehlt' })
    await w.clock.advance(1000)
    await typed
  }
  const moved = (w: World, how: 'accept' | 'give back') =>
    ran(w, 'jaira', 'move', 'MG677R').filter(r => !r.includes('--dry-run') && r[4] === (how === 'accept' ? 'done' : 'in-progress'))

  const cases = [
    { tree: 'own worktree', where: OWN, state: 'ref-only', pulls: true, cleans: false },
    { tree: 'own worktree', where: OWN, state: 'behind', pulls: true, cleans: false },
    { tree: 'own worktree', where: OWN, state: 'current', pulls: false, cleans: false },
    { tree: 'no worktree', where: MAIN, state: 'ref-only', pulls: true, cleans: true },
    { tree: 'no worktree', where: MAIN, state: 'behind', pulls: true, cleans: false },
    { tree: 'no worktree', where: MAIN, state: 'current', pulls: false, cleans: false },
  ] as const
  for (const how of ['accept', 'give back'] as const) {
    for (const c of cases) {
      test(`${how}, ${c.tree}, file ${c.state}: ${c.pulls ? 'pulled first, then decided' : 'decided as it is'}${c.cleans ? ', the pulled copy taken away after' : ''}`, async ($, on) => {
        const w = world(on)
        if (c.tree === 'no worktree') w.worktrees = ALONE
        if (c.state !== 'current') w.disk[c.where] = c.state
        await startSession($)
        await press($, w, how)
        expect(moved(w, how)).toHaveLength(1)
        expect(moved(w, how)[0]!.at(-1)).toBe(c.where)
        expect(w.opened.filter(o => o.id === 'cockpit-message')).toEqual([])
        expect(ran(w, 'jaira', 'pull', 'MG677R').map(r => r.at(-1))).toEqual(c.pulls ? [c.where] : [])
        // The pull before the first write, the dry run included.
        if (c.pulls) expect(w.ran.findIndex(r => r[1] === 'pull')).toBeLessThan(w.ran.findIndex(r => r[1] === 'move'))
        const cleaned = ran(w, 'git', 'clean')
        expect(cleaned).toEqual(c.cleans ? [['git', 'clean', '-fqx', '--', '/repo/.jaira/tickets/01MG677R-cache-key.md', MAIN]] : [])
        // Taken away only once the press wrote all it writes.
        if (c.cleans) expect(w.ran.findIndex(r => r[0] === 'git' && r[1] === 'clean')).toBeGreaterThan(w.ran.findLastIndex(r => r[0] === 'jaira' && ['move', 'note', 'create'].includes(r[1]!)))
      })
    }
  }

  test('a pulled copy is taken away from the main checkout when the press is refused too', async ($, on) => {
    const w = world(on)
    w.worktrees = ALONE
    w.disk[MAIN] = 'ref-only'
    w.refusals = [{ code: 'dod_open', message: 'definition of done item 2 is open' }]
    await startSession($)
    await press($, w, 'accept')
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toEqual([])
    // The refusal is said in the Acceptance pane, which stays open.
    expect(w.closed).not.toContain('cockpit-acceptance')
    expect(ran(w, 'git', 'clean')).toHaveLength(1)
  })

  test('a copy that cannot be taken away is said beside the band, leaving the message pane to what the press said', async ($, on) => {
    const w = world(on)
    w.worktrees = ALONE
    w.disk[MAIN] = 'ref-only'
    w.cleanFails = 'warning: failed to remove .jaira/tickets/01MG677R-cache-key.md: Permission denied'
    w.refusals = [{ code: 'dod_open', message: 'definition of done item 2 is open' }]
    await startSession($)
    await press($, w, 'accept')
    // The refusal is said in the Acceptance pane; the copy beside the band.
    expect(w.closed).not.toContain('cockpit-acceptance')
    const said = w.toasts.at(-1) ?? ''
    expect(said).toContain('Permission denied')
    expect(said).toContain("git clean -fqx -- '/repo/.jaira/tickets/01MG677R-cache-key.md'")
  })

  test('a lost give-back note stays in the message pane when the copy cannot be taken away either', async ($, on) => {
    const w = world(on)
    w.worktrees = ALONE
    w.disk[MAIN] = 'ref-only'
    w.cleanFails = 'Permission denied'
    w.noteFails = true
    await startSession($)
    await press($, w, 'give back')
    expect(w.opened.filter(o => o.id === 'cockpit-message').at(-1)?.title).toBe('Note on MG677R failed')
    expect(w.toasts.some(x => x.includes('git clean -fqx'))).toBe(true)
  })

  for (const how of ['accept', 'give back'] as const) {
    test(`${how}: a refused pull stops the press with its reason, writes nothing and never steals`, async ($, on) => {
      const w = world(on)
      w.worktrees = ALONE
      w.disk[MAIN] = 'ref-only'
      w.pullFails = 'jaira: MG677R is taken by Berk; --steal takes it anyway'
      await startSession($)
      await press($, w, how)
      expect(ran(w, 'jaira', 'pull', 'MG677R')).toEqual([['jaira', 'pull', 'MG677R', MAIN]])
      expect(ran(w, 'jaira', 'move', 'MG677R')).toEqual([])
      expect(ran(w, 'jaira', 'note')).toEqual([])
      expect(ran(w, 'git', 'clean')).toEqual([])
      expect(w.opened.at(-1)).toEqual({ id: 'cockpit-message', title: `${how === 'accept' ? 'Accept' : 'Give back'} MG677R failed`, focus: true })
      expect(w.submitted).toEqual([])
    })
  }

  test('a decision picked in the explanation pulls once for its note and the Give back it carries out', async ($, on) => {
    const w = world(on)
    w.worktrees = ALONE
    w.disk[MAIN] = 'ref-only'
    w.bodies.MG677R = [
      '## Progress',
      '',
      '- **2026-10-12 15:00 · Alex** — explain: The cache key leaves out the branch.',
      '1) add the branch to the key [give back]',
      '2) accept it as it is [accept]',
      'Empfehlung: 1',
    ].join('\n')
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-MG677R' })
    await (await $.ui.mount(EXPLANATION('Explanation of MG677R'))).press({ key: 'pick-MG677R-1' })
    expect(ran(w, 'jaira', 'note', 'MG677R').map(r => r[3]).slice(0, 2)).toEqual(['decision: 1) add the branch to the key', 'Given back from signoff: 1) add the branch to the key'])
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'in-progress')).toHaveLength(1)
    expect(ran(w, 'jaira', 'pull', 'MG677R')).toHaveLength(1)
    expect(ran(w, 'git', 'clean')).toHaveLength(1)
    expect(w.ran.findIndex(r => r[0] === 'git' && r[1] === 'clean')).toBeGreaterThan(w.ran.findLastIndex(r => r[0] === 'jaira' && ['move', 'note', 'create'].includes(r[1]!)))
  })
})

// The Verdict pane's light, worked out from the ticket alone: one rule set per
// colour, the reason it names first.
describe('the verdict light', () => {
  const ready: Waiting = {
    id: 'MG677R', title: 'cache key', goal: '', lane: 'signoff', verdict: 'approve', question: '', dodComplete: true,
    dodOpen: { person: 0, other: 0 }, acceptTo: 'done', acceptVia: [], acceptEnds: true, acceptWakes: false, backTo: 'in-progress', assignee: '', blockers: [], notes: [], findingsKnown: true, gaps: '',
  }
  const first = (w: Waiting, hunt: Parameters<typeof lightOf>[1]) => {
    const l = lightOf(w, hunt)
    return [l.color, l.reasons[0]?.kind ?? '-']
  }

  test('green: an accepting review, a hunt on HEAD, the definition of done ticked, nothing open', () => {
    expect(first(ready, { state: 'ok', at: 'abc1234' })).toEqual(['green', '-'])
    // A ticket that runs no hunt after a fix, by choice, is no reason to look.
    expect(first(ready, { state: 'skipped', at: 'abc1234' })).toEqual(['green', '-'])
    expect(first({ ...ready, verdict: 'approve, no changes needed' }, { state: 'ok', at: 'abc1234' })).toEqual(['green', '-'])
  })

  test('yellow: accepted, but something wants a look first', () => {
    expect(first({ ...ready, dodComplete: false, dodOpen: { person: 1, other: 0 } }, { state: 'ok', at: 'abc1234' })).toEqual(['yellow', 'byAPerson'])
    expect(first({ ...ready, notes: ['note: a test is missing'] }, { state: 'ok', at: 'abc1234' })).toEqual(['yellow', 'notes'])
    expect(first({ ...ready, verdict: 'approve, but the docs are thin' }, { state: 'ok', at: 'abc1234' })).toEqual(['yellow', 'reservation'])
    expect(first({ ...ready, question: 'keep the old key?' }, { state: 'ok', at: 'abc1234' })).toEqual(['yellow', 'question'])
    expect(first({ ...ready, reviewedIn: 2 }, { state: 'ok', at: 'abc1234' })).toEqual(['yellow', 'oldReview'])
    expect(first({ ...ready, verdict: '' }, { state: 'ok', at: 'abc1234' })).toEqual(['yellow', 'notReviewed'])
    // Nobody can tell: a hunted file changed and not committed, or a jaira that does not say.
    expect(first(ready, { state: 'unknown', at: 'abc1234' })).toEqual(['yellow', 'huntUnknown'])
    expect(first(ready, undefined)).toEqual(['yellow', 'huntUnknown'])
  })

  test('red: the review gives it back, a blocker, a hunt not on HEAD, or a gate that refuses', () => {
    expect(first({ ...ready, verdict: 'request changes: the key ignores the branch' }, { state: 'ok', at: 'abc1234' })).toEqual(['red', 'refused'])
    expect(first({ ...ready, blockers: ['blocker: the key ignores the branch'] }, { state: 'ok', at: 'abc1234' })).toEqual(['red', 'blockers'])
    expect(first(ready, { state: 'fail', at: 'abc1234' })).toEqual(['red', 'staleHunt'])
    // An open item other than a person's own: the terminal lane's gate refuses it.
    expect(first({ ...ready, dodComplete: false, dodOpen: { person: 1, other: 1 } }, { state: 'ok', at: 'abc1234' })).toEqual(['red', 'dodOpen'])
    // Every red reason counts before any yellow one.
    expect(lightOf({ ...ready, question: 'why?', notes: ['note: x'] }, { state: 'fail', at: 'abc1234' }).reasons.map(r => r.kind)).toEqual(['staleHunt', 'notes', 'question'])
  })

  // A ticket in human waits for an answer: its open items are no reason to
  // give it back, so the question decides the light.
  test('a question in a lane that does not end the work makes the light yellow, the question first', () => {
    const asking = { ...ready, lane: 'human', acceptTo: 'review', acceptEnds: false, question: 'keep the old key?', dodComplete: false, dodOpen: { person: 1, other: 2 } }
    const l = lightOf(asking, { state: 'fail', at: 'abc1234' })
    expect([l.color, l.reasons.map(r => r.kind)]).toEqual(['yellow', ['question', 'staleHunt', 'dodOpen', 'byAPerson']])
    // In signoff, where Accept ends the work, the same open items stay red.
    expect(first({ ...asking, lane: 'signoff', acceptTo: 'done', acceptEnds: true }, { state: 'ok', at: 'abc1234' })).toEqual(['red', 'dodOpen'])
  })

  // GY8T52: the review states each note's class after 'note:'; the light
  // and the Acceptance pane read that word, so they show what the teamlead says.
  test('a note colours the light only when its class is edge, or when it states none', () => {
    const ok = { state: 'ok', at: 'abc1234' } as const
    const cases: [string, string][] = [
      ['note: limit: windows paths over 260 characters', 'green'],
      ['note: elsewhere: load.go:41 accepts an empty file', 'green'],
      ['note: pre-existing: load.go:41 accepts an empty file', 'green'],
      ['note: edge: the size check is missing', 'yellow'],
      ['note: edge: fix-now: the guard misses an empty name', 'yellow'],
      ['note: fix-now: the guard misses an empty name', 'yellow'],
      ['note: the size check is missing', 'yellow'],
    ]
    for (const [note, color] of cases) expect([note, lightOf({ ...ready, notes: [note] }, ok).color]).toEqual([note, color])
  })

  // Every way a review writes a finding, and the class the pane gives it: the
  // stated word first; without one as before - the Explain note when it
  // classes every finding, then pre-existing, then edge.
  test('gapItems reads the class each finding states', () => {
    const cases: [string, string | undefined, string][] = [
      ['blocker: the header is written twice', 'blocker', 'blocker'],
      ['**Blocker**: the header is written twice', 'blocker', 'blocker'],
      ['note: edge: the size check is missing', 'edge', 'edge'],
      ['note: limit: windows paths over 260 characters', 'limit', 'limit'],
      ['note: elsewhere: load.go:41 accepts an empty file', 'elsewhere', 'elsewhere'],
      ['- **note:** `limit`: windows paths', 'limit', 'limit'],
      ['note: Limit: windows paths', 'limit', 'limit'],
      ['note: pre-existing: load.go:41', 'elsewhere', 'elsewhere'],
      ['note: preexisting: load.go:41', 'elsewhere', 'elsewhere'],
      ['note: pre-existing load.go:41 accepts an empty file', 'elsewhere', 'elsewhere'],
      ['note: fix-now: the guard', 'edge', 'edge'],
      ['note: edge: fix-now: the guard', 'edge', 'edge'],
      // A class word that is only the sentence's first word is no class.
      ['note: edge cases are untested', undefined, 'edge'],
      ['note: limits are not checked', undefined, 'edge'],
      ['note: the size check is missing', undefined, 'edge'],
    ]
    for (const [line, stated, cls] of cases) {
      expect([line, classOf(line.replace(/^- /, ''))]).toEqual([line, stated])
      expect([line, gapItems(line)[0]?.cls]).toEqual([line, cls])
    }
  })

  test('a stated class outranks the Explain note; an older mark or none still follows it', () => {
    const gaps = 'note: limit: the paths\nnote: pre-existing: load.go\nnote: the size'
    const explain = '[small edge] the paths\n[known limit] load.go\n[not this ticket] the size\n'
    expect(gapItems(gaps, explain).map(i => i.cls)).toEqual(['limit', 'limit', 'elsewhere'])
    expect(gapItems(gaps).map(i => i.cls)).toEqual(['limit', 'elsewhere', 'edge'])
  })

  test("a follow-up's title drops the class word and an older mark, once each", () => {
    expect(followTitle('note: elsewhere: load.go accepts an empty file')).toBe('load.go accepts an empty file')
    expect(followTitle('note: edge: fix-now: the guard misses an empty name')).toBe('the guard misses an empty name')
    // Once each: a finding whose own words open with a class word keeps them.
    expect(followTitle('note: edge: Limit: 0 means unlimited in jaira list')).toBe('Limit: 0 means unlimited in jaira list')
    expect(followTitle('note: limit: Edge: lanes with one ticket')).toBe('Edge: lanes with one ticket')
    expect(followTitle('note: pre-existing: load.go accepts an empty file')).toBe('load.go accepts an empty file')
  })

  // No hunt finished (jaira's null) is a look, never red: a ticket that
  // changed no code has none, and the brief cannot tell it from one owed.
  test('no hunt at all is yellow; a hunt that no longer covers HEAD is red', () => {
    expect(first(ready, { state: 'fail', at: '' })).toEqual(['yellow', 'noHunt'])
    expect(first(ready, { state: 'fail', at: 'abc1234' })).toEqual(['red', 'staleHunt'])
  })

  // Which way a verdict goes is read off the words the review lane declares,
  // as jaira's own gate reads them, never off its wording.
  test('the review lane\'s declared words decide which way a verdict goes', () => {
    const lanes = JSON.stringify({ lanes: [
      { id: 'review', agentic: true, context: 'fresh', verdicts: { accept: ['accept'], send_back: ['send-back'] } },
      { id: 'signoff', agentic: false, context: '', human_exit: true },
    ] })
    const light = (verdict: string, gaps = 'none') => {
      const list = JSON.stringify({ tickets: [{ handle: 'MG677R', title: 't', status: 'signoff', dod_complete: true, review: { verdict, gaps } }] })
      const w = snapshotOf(lanes, list, [], []).waiting[0]!
      return first(w, { state: 'ok', at: 'abc1234' })
    }
    // A send-back with nothing in its gaps is still a send-back.
    expect(light('send-back: DoD 2 unmet')).toEqual(['red', 'refused'])
    expect(light('Send back, DoD 1')).toEqual(['red', 'refused'])
    expect(light('accept')).toEqual(['green', '-'])
    expect(light('Accept.')).toEqual(['green', '-'])
    // Free text on a board with words: neither way, so a look — never red for a word like 'not'.
    expect(light('Not a single defect found; accept.')).toEqual(['yellow', 'freeVerdict'])
    expect(light('send-backs')).toEqual(['yellow', 'freeVerdict'])
    // Without declared words (an older jaira) the wording is all there is.
    const old = JSON.stringify({ lanes: [{ id: 'signoff', agentic: false, context: '', human_exit: true }] })
    const list = JSON.stringify({ tickets: [{ handle: 'MG677R', title: 't', status: 'signoff', dod_complete: true, review: { verdict: 'request changes', gaps: 'none' } }] })
    expect(first(snapshotOf(old, list, [], []).waiting[0]!, { state: 'ok', at: 'abc1234' })).toEqual(['red', 'refused'])
  })
})

// Every review note opens with the mark of its class, and reads in the
// language the person set in their own settings.json - shortened by the
// cheap model, kept per ticket and notes, the original where there is none.
describe('review notes as a person reads them', () => {
  const NOTES = 'blocker: the header is written twice\nnote: the size check is missing\nnote: windows paths over 260 characters\nnote: pre-existing: load.go:41 accepts an empty file'
  // The Explain note classes every note, so the third is a known limit.
  const CLASSES = '## Progress\n- **2026-11-21 10:00 · Alex** — explain: Status: DoD 3/3 ok\n[blocker] the header\n[small edge] the size\n[known limit] the paths\n[not this ticket] load.go\n'
  const SETTINGS = '/home/a/.jaira/settings.json'
  const ru = ['Заголовок пишется дважды.', 'Нет проверки размера.', 'Пути Windows длиннее 260 символов.', 'load.go:41 принимает пустой файл.']
  const de = ['Der Header wird doppelt geschrieben.', 'Die Größenprüfung fehlt.', 'Windows-Pfade über 260 Zeichen.', 'load.go:41 nimmt eine leere Datei an.']
  const noteList = NOTES.split('\n')
  const dictionary = (answer: readonly string[]) => Object.fromEntries(noteList.map((n, i) => [n, answer[i]!]))

  function withNotes(on: On, language?: string, answer: readonly string[] = ru) {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: SIGNOFF.review.verdict, gaps: NOTES } }, HUMAN, WORKING]
    w.bodies.MG677R = CLASSES
    if (language !== undefined) w.files.set(SETTINGS, JSON.stringify({ dispatch: 'worker', language }))
    w.translations = dictionary(answer)
    return w
  }
  // The pane as it opens, or after one press on Translate.
  async function verdictNotes($: Test$, translated = false) {
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    if (translated) await pane.press({ key: 'translate-MG677R' })
    const texts = (await pane.findAll({ type: 'Text' })).map(x => x.text)
    await pane.unmount()
    return texts.filter(x => /^\p{Extended_Pictographic}/u.test(x))
  }
  async function giveBackRows($: Test$, translated = false) {
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    if (translated) await pane.press({ key: 'translate-MG677R' })
    const marks = (await pane.findAll({ type: 'Text' })).map(x => x.text).filter(x => /^[🔴🟡⚪🔵] /u.test(x))
    const out: string[] = []
    for (let i = 0; i < marks.length; i++) {
      let label = ''
      for (const [c, l] of [['now', '[fix now]'], ['later', '[follow-up]'], ['accept', '[accept]']] as const) if ((await pane.find({ key: `${c}-MG677R-${i}` }))?.text.startsWith('[•')) label = l
      out.push(`${label} ${marks[i]}`)
    }
    return { out, pane }
  }
  const ORIGINAL = ['🔴 blocker: the header is written twice', '🟡 note: the size check is missing', '⚪ note: windows paths over 260 characters', '🔵 note: pre-existing: load.go:41 accepts an empty file']

  test('each class has its mark in the Acceptance pane; without a language there is no Translate and nothing is sent', async ($, on) => {
    const w = withNotes(on)
    await startSession($)
    expect(await verdictNotes($)).toEqual(ORIGINAL)
    expect((await giveBackRows($)).out).toEqual([
      '[fix now] 🔴 blocker: the header is written twice',
      '[accept] 🟡 note: the size check is missing',
      '[accept] ⚪ note: windows paths over 260 characters',
      '[accept] 🔵 note: pre-existing: load.go:41 accepts an empty file',
    ])
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    expect(await pane.find({ key: 'translate-MG677R' })).toBeUndefined()
    expect(w.modelCalls).toBe(0)
  })

  // FMWBA8: a language set is no call - the pane opens on the original, as
  // often as it opens, until Translate is pressed.
  test('with a language set the pane opens on the original and asks nothing until Translate is pressed', async ($, on) => {
    const w = withNotes(on, 'Русский')
    await startSession($)
    expect(await verdictNotes($)).toEqual(ORIGINAL)
    expect(await verdictNotes($)).toEqual(ORIGINAL)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    const button = await pane.find({ key: 'translate-MG677R' })
    expect(button?.props.hotkey).toBe('t')
    expect(button?.text).toContain('Translate')
    expect(w.modelCalls).toBe(0)
  })

  // Two people, two machines: one test each, as each has its own settings.
  for (const [language, answer] of [['Русский', ru], ['Deutsch', de]] as const) {
    test(`a person who set ${language} presses Translate and reads the notes in it, the ticket keeps its words`, async ($, on) => {
      const w = withNotes(on, language, answer)
      await startSession($)
      expect(await verdictNotes($, true)).toEqual([`🔴 ${answer[0]}`, `🟡 ${answer[1]}`, `⚪ ${answer[2]}`, `🔵 ${answer[3]}`])
      expect(w.modelCalls).toBe(1)
      expect(w.prompts.at(-1)).toContain(`into ${language}`)
      expect(w.prompts.at(-1)).toContain('blocker: the header is written twice')
      // Nothing of it reaches the board: no jaira command writes a word of it.
      expect(w.ran.filter(r => r[0] === 'jaira' && ['note', 'set', 'move'].includes(r[1]!))).toEqual([])
      expect(JSON.stringify(w.ran)).not.toContain(answer[0])
    })
  }

  test('one press translates the head and every note in one call; a second press goes back to the original', async ($, on) => {
    const w = withNotes(on, 'Русский')
    w.shows.MG677R = { title: 'cache key', goal: 'a key per branch', outcome: { what: 'the key names the branch', why: 'two branches shared one' } }
    w.translations = { ...dictionary(ru), 'cache key': 'ключ кэша', 'a key per branch': 'ключ на ветку', 'the key names the branch': 'ключ называет ветку', 'two branches shared one': 'две ветки делили один' }
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await w.clock.settle()
    await pane.press({ key: 'translate-MG677R' })
    const all = (await pane.findAll({ type: 'Text' })).map(x => x.text)
    expect(w.modelCalls).toBe(1)
    const asked = JSON.parse(w.prompts[0]!.slice(w.prompts[0]!.lastIndexOf('\n') + 1)) as string[]
    expect(asked.slice(0, 4)).toEqual(['cache key', 'a key per branch', 'the key names the branch', 'two branches shared one'])
    expect(asked.slice(-4)).toEqual(noteList)
    for (const text of ['ключ кэша', '┃ Goal: ключ на ветку', '┃ Done: ключ называет ветку', '┃ Why: две ветки делили один', `🔴 ${ru[0]}`]) expect(all).toContain(text)
    expect((await pane.find({ key: 'translate-MG677R' }))?.text).toContain('Original')
    await pane.press({ key: 'translate-MG677R' })
    const back = (await pane.findAll({ type: 'Text' })).map(x => x.text)
    expect(back).toContain('cache key')
    expect(back).toContain(ORIGINAL[0])
    expect(w.modelCalls).toBe(1)
  })

  test('a head the pane draws from the board row - no goal in show - is translated as drawn', async ($, on) => {
    const w = withNotes(on, 'Русский')
    w.tickets = [{ ...SIGNOFF, goal: 'a key per branch', review: { verdict: SIGNOFF.review.verdict, gaps: NOTES } }, HUMAN, WORKING]
    w.shows.MG677R = { title: 'cache key', goal: '' }
    w.translations = { ...dictionary(ru), 'a key per branch': 'ключ на ветку' }
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain('┃ Goal: a key per branch')
    await pane.press({ key: 'translate-MG677R' })
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain('┃ Goal: ключ на ветку')
  })

  test('Give back shows the notes translated and writes the originals onto the ticket', async ($, on) => {
    const w = withNotes(on, 'Русский')
    await startSession($)
    const { out, pane } = await giveBackRows($, true)
    expect(out).toEqual([`[fix now] 🔴 ${ru[0]}`, `[accept] 🟡 ${ru[1]}`, `[accept] ⚪ ${ru[2]}`, `[accept] 🔵 ${ru[3]}`])
    await pane.input({ key: 'typed-MG677R', text: '' })
    const written = ran(w, 'jaira', 'note', 'MG677R').map(r => r[3]).join('\n')
    expect(written).toContain('- blocker: the header is written twice')
    expect(written).not.toContain(ru[0])
  })

  test('kept in the store per ticket and texts: a press on a ticket translated before asks nothing, other notes or another language ask again', async ($, on) => {
    const w = withNotes(on, 'Русский')
    await startSession($)
    await verdictNotes($, true)
    expect(await verdictNotes($)).toEqual(ORIGINAL)
    expect((await verdictNotes($, true))[0]).toBe(`🔴 ${ru[0]}`)
    await giveBackRows($, true)
    expect(w.modelCalls).toBe(1)
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    w.translations = dictionary(de)
    expect((await verdictNotes($, true))[0]).toBe(`🔴 ${de[0]}`)
    expect(w.modelCalls).toBe(2)
    w.tickets = [{ ...SIGNOFF, review: { verdict: SIGNOFF.review.verdict, gaps: 'note: only one now' } }, HUMAN, WORKING]
    w.translations = { 'note: only one now': 'Nur noch eine.' }
    await w.clock.advance(60_000)
    expect(await verdictNotes($, true)).toEqual(['🟡 Nur noch eine.'])
    expect(w.modelCalls).toBe(3)
  })

  for (const answer of ['not json at all', JSON.stringify(ru.slice(0, 3)), JSON.stringify(['', ...ru.slice(1)]), JSON.stringify([1, 2, 3, 4]), '{"a": 1}']) {
    test(`an answer that does not fit leaves the original text with its mark: ${answer.slice(0, 30)}`, async ($, on) => {
      const w = withNotes(on, 'Русский')
      w.translations = undefined
      w.model = answer
      await startSession($)
      expect((await verdictNotes($, true))[0]).toBe('🔴 blocker: the header is written twice')
      expect(w.modelCalls).toBe(1)
    })
  }

  test('a model that does not answer leaves the original, and the next press asks again', async ($, on) => {
    const w = withNotes(on, 'Русский')
    w.modelDown = true
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await pane.press({ key: 'translate-MG677R' })
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain(ORIGINAL[1])
    expect((await pane.find({ key: 'translate-MG677R' }))?.text).toContain('Translate')
    w.modelDown = false
    await pane.press({ key: 'translate-MG677R' })
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain(`🟡 ${ru[1]}`)
    expect(w.modelCalls).toBe(2)
  })

  test('a call answered after a second press, or after the pane opened again, shows nothing', async ($, on) => {
    const w = withNotes(on, 'Deutsch', de)
    w.modelHeld = []
    await startSession($)
    const band = await $.ui.mount(BAND)
    const pane = await acceptancePane($, band, 'MG677R')
    void pane.press({ key: 'translate-MG677R' })
    await w.clock.settle()
    expect(w.modelHeld).toHaveLength(1)
    expect((await pane.find({ key: 'translate-MG677R' }))?.text).toContain('translating…')
    // The second press while it waits: back to the original at once.
    await pane.press({ key: 'translate-MG677R' })
    w.modelHeld.shift()!()
    await w.clock.settle()
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain(ORIGINAL[0])
    // The answer that came back is kept all the same: the next press shows
    // it at once, without a call.
    await pane.press({ key: 'translate-MG677R' })
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain(`🔴 ${de[0]}`)
    expect(w.modelCalls).toBe(1)
    // Another language, pressed, and the pane opened anew while the call waits.
    w.translations = dictionary(ru)
    w.files.set(SETTINGS, JSON.stringify({ language: 'Русский' }))
    const ru_ = await acceptancePane($, band, 'MG677R')
    void ru_.press({ key: 'translate-MG677R' })
    await w.clock.settle()
    expect(w.modelHeld).toHaveLength(1)
    const again = await acceptancePane($, band, 'MG677R')
    w.modelHeld.shift()!()
    await w.clock.settle()
    w.modelHeld = undefined
    expect((await again.findAll({ type: 'Text' })).map(x => x.text)).toContain(ORIGINAL[0])
  })
})

describe('the language and the rephrased answer, read alone', () => {
  test('the language is the settings file\'s, trimmed; none, an empty one or a broken file is none', () => {
    expect(languageOf('{"language": " Русский "}')).toBe('Русский')
    expect(languageOf('{"language": "Deutsch", "dispatch": "worker"}')).toBe('Deutsch')
    for (const json of [undefined, '', '{}', '{"language": ""}', '{"language": "  "}', '{"language": 7}', 'null', '{broken']) expect(languageOf(json)).toBeUndefined()
  })

  test('an answer is taken only as an array of exactly as many non-empty strings, prose and fences around it allowed', () => {
    expect(rephrasedOf('["a", "b"]', 2)).toEqual(['a', 'b'])
    expect(rephrasedOf('```json\n["a",\n "b  c"]\n```', 2)).toEqual(['a', 'b c'])
    expect(rephrasedOf('Here: ["a", "b"] - done', 2)).toEqual(['a', 'b'])
    for (const answer of ['', 'a, b', '["a"]', '["a", "b", "c"]', '["a", " "]', '["a", null]', '["a", "b"']) expect(rephrasedOf(answer, 2)).toBeUndefined()
  })

  test('the prompt names the language and carries the head and every note word for word, in one array', () => {
    const p = translatePrompt('Русский', ['cache key'], ['blocker: `x` in a.go:3', 'note: "quoted"'])
    expect(p).toContain('into Русский')
    expect(p).toContain('The first 1 are the title')
    expect(p).toContain('The last 2 are review notes')
    expect(p).toContain('exactly 3 strings')
    expect(p).toContain(JSON.stringify(['cache key', 'blocker: `x` in a.go:3', 'note: "quoted"']))
    expect(translatePrompt('Deutsch', ['cache key'], [])).not.toContain('review notes')
  })
})

// DF46B9: Explain and Discuss open a chat that writes its note onto the
// ticket, which a file on the ref alone or older than the ref refuses. They
// pull it first through the same ticketHere as Accept (76ERHH). A copy pulled
// into the main checkout is the chat's to remove, as its last step: the
// cockpit removes it only when no chat started, and names it a minute after
// the chat is done if it is still there.
describe('Explain and Discuss on a ticket not on the disk the chat writes from', () => {
  const MAIN = '@/repo'
  const PATH = (id: string) => `/repo/.jaira/tickets/01${id}-cache-key.md`
  const ALONE = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n'
  const KINDS = [
    { kind: 'explain', id: 'MG677R', title: 'Explain MG677R failed' },
    { kind: 'discuss', id: 'K7P2QX', title: 'Discuss K7P2QX failed' },
  ] as const
  const setUp = (w: World, id: string, state: 'ref-only' | 'behind') => {
    w.worktrees = ALONE
    w.diskId = id
    w.disk[MAIN] = state
    // The file jaira pull writes there.
    w.files.set(PATH(id), '')
  }
  // The chat has done its part: its note on the ticket (1_000_000 ms is
  // 00:16 UTC, the minute it was opened), its tab no longer working.
  const finish = (w: World, kind: 'explain' | 'discuss', id: string) => {
    w.bodies[id] = `## Progress\n\n- **1970-01-01 00:16 · Alex** — ${kind === 'explain' ? 'explain' : 'decision'}: done\n`
    w.tabs = [{ tab_id: 'w1:t4', label: `${id}/${kind}`, agent_status: 'idle' }]
  }
  const copyLine = (w: World, id: string) => w.toasts.filter(x => x.startsWith(`${id}: the copy pulled into the main checkout for a chat`))

  for (const { kind, id } of KINDS) {
    test(`${kind}, no worktree, file ref-only: pulled before the chat opens, which is handed the copy to remove itself`, async ($, on) => {
      const w = world(on, { herdr: true })
      setUp(w, id, 'ref-only')
      w.tabs = [{ tab_id: 'w1:t4', label: `${id}/${kind}`, agent_status: 'working' }]
      await startSession($)
      await pressChat($, await $.ui.mount(BAND), kind, id, w)
      expect(ran(w, 'jaira', 'pull', id)).toEqual([['jaira', 'pull', id, MAIN]])
      const spawned = w.ran.findIndex(r => r[0] === 'bash' && r[1] === SPAWN)
      expect(spawned).toBeGreaterThan(w.ran.findIndex(r => r[1] === 'pull'))
      const argv = w.ran[spawned]!
      expect(argv.at(-1)).toBe(MAIN)
      expect(argv[argv.indexOf('--copy') + 1]).toBe(PATH(id))
      expect(argv.indexOf('--copy')).toBeLessThan(argv.indexOf(id.toLowerCase()))
      expect(w.opened.filter(o => o.id === 'cockpit-message')).toEqual([])
      // The cockpit never removes it under a chat.
      finish(w, kind, id)
      w.files.delete(PATH(id))
      for (let i = 0; i < 4; i++) await w.clock.advance(60_000)
      expect(ran(w, 'git', 'clean')).toEqual([])
      expect(copyLine(w, id)).toEqual([])
    })

    test(`${kind}, no worktree, file behind: pulled before the chat opens, no copy to hand over`, async ($, on) => {
      const w = world(on, { herdr: true })
      setUp(w, id, 'behind')
      await startSession($)
      await pressChat($, await $.ui.mount(BAND), kind, id, w)
      expect(ran(w, 'jaira', 'pull', id)).toEqual([['jaira', 'pull', id, MAIN]])
      expect(ran(w, 'bash', SPAWN)[0]).not.toContain('--copy')
      finish(w, kind, id)
      for (let i = 0; i < 4; i++) await w.clock.advance(60_000)
      expect(copyLine(w, id)).toEqual([])
    })

    test(`${kind}: a copy the chat left behind is named beside the band a minute after the chat is done, once`, async ($, on) => {
      const w = world(on, { herdr: true })
      setUp(w, id, 'ref-only')
      w.tabs = [{ tab_id: 'w1:t4', label: `${id}/${kind}`, agent_status: 'working' }]
      await startSession($)
      await pressChat($, await $.ui.mount(BAND), kind, id, w)
      await w.clock.advance(60_000)
      finish(w, kind, id)
      await w.clock.advance(60_000)
      // Done this minute: the chat may still be writing its last line.
      expect(copyLine(w, id)).toEqual([])
      await w.clock.advance(60_000)
      await w.clock.advance(60_000)
      expect(copyLine(w, id)).toEqual([`${id}: the copy pulled into the main checkout for a chat is still there and hides its ref; once no chat on ${id} runs any more, remove it: git clean -fqx -- '${PATH(id)}'`])
      expect(ran(w, 'git', 'clean')).toEqual([])
    })

    test(`${kind}: a refused pull stops the press with its reason, opens no chat and never steals`, async ($, on) => {
      const w = world(on, { herdr: true })
      setUp(w, id, 'ref-only')
      w.pullFails = `jaira: ${id} is taken by Berk; --steal takes it anyway`
      await startSession($)
      await pressChat($, await $.ui.mount(BAND), kind, id, w)
      expect(ran(w, 'jaira', 'pull', id)).toEqual([['jaira', 'pull', id, MAIN]])
      expect(ran(w, 'bash', SPAWN)).toEqual([])
      expect(ran(w, 'git', 'clean')).toEqual([])
      expect(w.opened.at(-1)).toEqual({ id: 'cockpit-message', title: KINDS.find(k => k.kind === kind)!.title, focus: true })
      const pane = await $.ui.mount(MESSAGE(KINDS.find(k => k.kind === kind)!.title))
      expect(await pane.find({ type: 'Text', text: /--steal/ })).toBeDefined()
      expect(w.submitted).toEqual([])
    })
  }

  for (const { kind, id } of KINDS) {
    test(`without Herdr, ${kind} pulls and asks this session to remove the copy as its last step`, async ($, on) => {
      const w = world(on)
      setUp(w, id, 'ref-only')
      await startSession($)
      await pressChat($, await $.ui.mount(BAND), kind, id, w)
      expect(ran(w, 'jaira', 'pull', id)).toEqual([['jaira', 'pull', id, MAIN]])
      expect(w.submitted).toHaveLength(1)
      expect(w.submitted[0]).toEndWith(`As the very last step, once you write nothing more onto the ticket, decided or not: git clean -fqx -- '${PATH(id)}' - the copy of the ticket the cockpit pulled for this chat; left there, it hides the ticket's ref.`)
      finish(w, kind, id)
      w.files.delete(PATH(id))
      for (let i = 0; i < 4; i++) await w.clock.advance(60_000)
      expect(ran(w, 'git', 'clean')).toEqual([])
      expect(copyLine(w, id)).toEqual([])
    })
  }

  test('a ticket already on the disk: no copy is mentioned to the chat', async ($, on) => {
    const w = world(on)
    w.worktrees = ALONE
    await startSession($)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    expect(ran(w, 'jaira', 'pull')).toEqual([])
    expect(w.submitted[0]).not.toContain('git clean')
  })

  test('a chat that cannot be opened takes the pulled copy away at once', async ($, on) => {
    const w = world(on, { herdr: true, spawn: false })
    setUp(w, 'MG677R', 'ref-only')
    await startSession($)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    expect(w.opened.at(-1)?.title).toBe('Explain MG677R failed')
    expect(ran(w, 'git', 'clean')).toEqual([['git', 'clean', '-fqx', '--', PATH('MG677R'), MAIN]])
  })

  test('a spawn.sh that failed before its tab came up takes the pulled copy away at once', async ($, on) => {
    const w = world(on, { herdr: true })
    setUp(w, 'MG677R', 'ref-only')
    w.spawnFails = 'unknown flag: --copy'
    await startSession($)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    expect(w.opened.at(-1)?.title).toBe('Explain MG677R failed')
    expect(ran(w, 'git', 'clean')).toEqual([['git', 'clean', '-fqx', '--', PATH('MG677R'), MAIN]])
  })

  test('a spawn.sh that failed after its tab came up leaves the copy to that chat', async ($, on) => {
    const w = world(on, { herdr: true })
    setUp(w, 'MG677R', 'ref-only')
    w.spawnFails = 'claude did not come up in p1: none'
    w.tabs = [{ tab_id: 'w1:t4', label: 'MG677R/explain', agent_status: 'working' }]
    await startSession($)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    expect(w.opened.at(-1)?.title).toBe('Explain MG677R failed')
    expect(ran(w, 'git', 'clean')).toEqual([])
    // Still running: nothing is named under it.
    for (let i = 0; i < 3; i++) await w.clock.advance(60_000)
    expect(copyLine(w, 'MG677R')).toEqual([])
  })

  test('a second press while spawn.sh still waits for claude is refused: the chat holds the copy from before spawn.sh runs', async ($, on) => {
    const w = world(on, { herdr: true })
    setUp(w, 'MG677R', 'ref-only')
    w.tickets = [{ ...SIGNOFF, question: 'Branch in den Schluessel?' }, HUMAN, WORKING]
    const held: (() => void)[] = []
    w.heldSpawn = held
    await startSession($)
    const pane = await quietly($, await $.ui.mount(BAND), 'MG677R', w)
    const first = pane.press({ key: 'explain-all-MG677R' })
    await w.clock.settle()
    expect(held).toHaveLength(1)
    // The row unlocks after BUSY_MS while spawn.sh still waits.
    await w.clock.advance(21_000)
    await (await $.ui.mount(BAND)).press({ key: 'discuss-MG677R' })
    expect(ran(w, 'bash', SPAWN)).toHaveLength(1)
    expect(w.opened.at(-1)?.title).toBe('Discuss MG677R failed')
    held[0]!()
    await first
    await w.clock.settle()
    expect(ran(w, 'git', 'clean')).toEqual([])
  })

  test('a failed spawn.sh frees the ticket for the next chat', async ($, on) => {
    const w = world(on, { herdr: true })
    setUp(w, 'MG677R', 'ref-only')
    w.spawnFails = 'unknown flag: --copy'
    await startSession($)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    w.spawnFails = undefined
    w.disk['@/repo'] = 'ref-only'
    await w.clock.advance(21_000)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    expect(ran(w, 'bash', SPAWN)).toHaveLength(2)
  })

  for (const second of ['explain', 'discuss'] as const) {
    test(`a second chat (${second}) on a ticket whose copy an Explain chat holds is refused until that copy was looked at`, async ($, on) => {
      const w = world(on, { herdr: true })
      setUp(w, 'MG677R', 'ref-only')
      // MG677R with an open question too, so it offers Discuss beside Explain.
      w.tickets = [{ ...SIGNOFF, question: 'Branch in den Schluessel?' }, HUMAN, WORKING]
      w.tabs = [{ tab_id: 'w1:t4', label: 'MG677R/explain', agent_status: 'working' }]
      await startSession($)
      await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
      expect(ran(w, 'bash', SPAWN)).toHaveLength(1)
      const before = w.ran.length
      await pressChat($, await $.ui.mount(BAND), second, 'MG677R', w)
      expect(ran(w, 'bash', SPAWN)).toHaveLength(1)
      expect(w.ran.slice(before).filter(r => r[1] === 'pull')).toEqual([])
      expect(w.opened.at(-1)?.title).toBe(`${second === 'explain' ? 'Explain' : 'Discuss'} MG677R failed`)
      const pane = await $.ui.mount(MESSAGE(`${second === 'explain' ? 'Explain' : 'Discuss'} MG677R failed`))
      expect(await pane.find({ type: 'Text', text: /The Explain chat on MG677R is still open/ })).toBeDefined()
    })
  }
})

// 2V50Y5: the Acceptance pane's rules, read alone.
describe('the Acceptance pane, read alone', () => {
  const item = (cls: GapItem['cls'], choice: GapItem['choice'], follow?: string): GapItem => ({ text: `${cls}-${choice}`, cls, choice, ...(follow ? { follow } : {}) })
  // Every combination of what the notes say, words typed or not, and a lane
  // that ends the work or not: what Execute does.
  const TABLE: [string, GapItem[], string, string | null, string, number, number][] = [
    ['no notes, nothing typed', [], '', 'done', 'accept', 0, 0],
    ['no notes, words typed', [], 'fehlt', 'done', 'giveBack', 0, 0],
    ['all ok', [item('edge', 'accept'), item('limit', 'accept')], '', 'done', 'accept', 0, 0],
    ['all ok, words typed', [item('edge', 'accept')], 'noch was', 'done', 'giveBack', 0, 0],
    ['one to fix', [item('edge', 'now'), item('limit', 'accept')], '', 'done', 'giveBack', 1, 0],
    ['one to fix and a follow-up', [item('edge', 'now'), item('elsewhere', 'later')], '', 'done', 'giveBack', 1, 1],
    ['a follow-up with ok', [item('edge', 'later'), item('limit', 'accept')], '', 'done', 'accept', 0, 1],
    ['a follow-up made before', [item('edge', 'later', 'AB12CD')], '', 'done', 'accept', 0, 0],
    ['blocker to fix', [item('blocker', 'now')], '', 'done', 'giveBack', 1, 0],
    ['blocker kept, no reason', [item('blocker', 'accept')], '', 'done', 'needWhy', 0, 0],
    ['blocker kept with a reason', [item('blocker', 'accept')], 'ist bekannt', 'done', 'accept', 0, 0],
    ['blocker to a follow-up with a reason', [item('blocker', 'later')], 'später', 'done', 'accept', 0, 1],
    ['blocker kept, another to fix', [item('blocker', 'accept'), item('edge', 'now')], '', 'done', 'giveBack', 1, 0],
    ['all ok in a lane that does not end', [item('edge', 'accept')], '', 'build', 'accept', 0, 0],
    ['blocker kept with a reason in a lane that does not end', [item('blocker', 'accept')], 'ist bekannt', 'build', 'accept', 0, 0],
    ['all ok with no next lane', [item('edge', 'accept')], '', null, 'noNext', 0, 0],
    ['to fix with no next lane', [item('edge', 'now')], '', null, 'giveBack', 1, 0],
    ['words with no next lane', [], 'fehlt', null, 'giveBack', 0, 0],
    ['blocker kept, words typed, with no next lane', [item('blocker', 'accept')], 'fehlt', null, 'giveBack', 0, 0],
    ['blocker kept, nothing typed, with no next lane', [item('blocker', 'later')], '', null, 'noNext', 0, 1],
  ]
  test('an open question in a lane that does not end the work waits for its answer; words typed are the answer; a note to fix still gives back', () => {
    for (const to of ['review', null]) {
      expect(executionOf([item('edge', 'accept')], '', to, 0, true).step).toBe('needAnswer')
      expect(executionOf([item('blocker', 'accept')], '', to, 0, true)).toEqual({ step: 'needAnswer', fix: 0, followUps: 0, asksWhy: false })
      expect(executionOf([], 'fehlt', to, 0, true).step).toBe('answer')
      expect(executionOf([item('blocker', 'accept')], 'Popup', to, 0, true).step).toBe('answer')
      expect(executionOf([item('edge', 'now')], '', to, 0, true).step).toBe('giveBack')
      // Nothing to tick waits: the answer comes first.
      expect(executionOf([], '', to, 1, true).step).toBe('needAnswer')
    }
  })

  for (const [name, items, typed, to, step, fix, followUps] of TABLE) {
    test(`Execute: ${name} -> ${step}`, () => {
      const e = executionOf(items, typed, to)
      expect([e.step, e.fix, e.followUps]).toEqual([step, fix, followUps])
    })
  }

  test('the field asks why exactly while a blocker is kept and nothing is to fix', () => {
    expect(executionOf([item('blocker', 'accept')], '', 'done').asksWhy).toBe(true)
    expect(executionOf([item('blocker', 'later')], '', 'done').asksWhy).toBe(true)
    expect(executionOf([item('blocker', 'now')], '', 'done').asksWhy).toBe(false)
    expect(executionOf([item('blocker', 'accept'), item('edge', 'now')], '', 'done').asksWhy).toBe(false)
    expect(executionOf([item('edge', 'accept')], '', 'done').asksWhy).toBe(false)
    // Where nothing can be accepted, nothing asks why.
    expect(executionOf([item('blocker', 'accept')], '', null).asksWhy).toBe(false)
  })

  test('the story is read off one show: head, rounds, the DoD with superseded items, the verdict, when it was created', () => {
    const story = storyOf(JSON.stringify({
      title: 'cache  key', goal: 'a key per branch', outcome: { what: 'the key names the branch', why: 'two branches shared one' }, round: 3,
      back: { by: 'person', count: 2, from: 'signoff' }, created_at: '2026-11-20T10:00:00Z', review: { verdict: 'accept' },
      dod_items: [{ done: true, state: 'done' }, { done: false, state: 'todo' }, { done: false, state: 'superseded' }],
    }))
    expect(story).toEqual({
      title: 'cache key', goal: 'a key per branch', what: 'the key names the branch', why: 'two branches shared one', round: 3,
      back: { count: 2, from: 'signoff' }, dod: { done: 1, superseded: 1, total: 3 }, verdict: 'accept', created: Date.parse('2026-11-20T10:00:00Z'),
    })
    // Never back, no rounds counted, no date: nothing made up.
    expect(storyOf(`${OLDER}\n{"title": "t", "back": {"count": 0, "from": ""}}`)).toEqual({ title: 't', goal: '', what: '', why: '', round: 1, dod: { done: 0, superseded: 0, total: 0 }, verdict: '' })
    expect(storyOf('{broken')).toBeUndefined()
  })

  test('a release note gives its change lines, the mark to act on kept; commits and their files are counted once', () => {
    expect(releaseLines('<!-- x -->\n- one change\n\nprose\n- ! act on this\n-not a change\n')).toEqual(['one change', '! act on this'])
    expect(commitsOf('abc1234\na.ts\nb.ts\n\ndef5678\na.ts\n')).toEqual({ commits: 2, files: 2 })
    expect(commitsOf('')).toEqual({ commits: 0, files: 0 })
  })

  test('Explain on one note asks one sentence in the language, the note word for word; the answer is one line', () => {
    const ctx = { title: 'cache key', goal: '', what: '', diff: '' }
    const p = reasonPrompt('Русский', ctx, 'note: `x` in a.go:3')
    expect(p).toContain('In Русский')
    expect(p).toContain('note: `x` in a.go:3')
    expect(reasonPrompt(undefined, { ...ctx, title: 't' }, 'n')).toContain('the language the note is written in')
    // DoD 14: the goal, what was done and the diff go along, the diff cut short.
    const full = reasonPrompt('Deutsch', { title: 't', goal: 'a key per branch', what: 'the key names the branch', diff: '+const key = branch' }, 'note: register.tsx:12 x')
    for (const part of ["The ticket's goal: a key per branch", 'What was done: the key names the branch', '+const key = branch', 'name concretely what the code does']) expect(full).toContain(part)
    expect(reasonPrompt('Deutsch', ctx, 'n')).not.toContain('The change to the files')
    // A placeholder names no file; a file named twice is one.
    expect(notePaths('note: register.tsx:1214 reads core/release/notes/<ID>.md and hooks/board.ts, not register.tsx')).toEqual(['register.tsx', 'hooks/board.ts'])
    expect(notePaths('nothing named here')).toEqual([])
    expect(notePaths('see /home/a/repo/core/mod/hooks/register.tsx:9')).toEqual(['register.tsx'])
    expect(clipLines('a\nb\nc\n', 2)).toBe('a\nb\n... 1 more lines')
    expect(clipLines('a\nb', 2)).toBe('a\nb')
    expect(reasonOf('  Это\nважно. ')).toBe('Это важно.')
    expect(reasonOf('  ')).toBeUndefined()
  })

  test('an explanation a give-back came after is none, until a new one is written', () => {
    const note = (at: string, text: string) => `- **2026-11-22 ${at} · Alex** — ${text}`
    const show = (...notes: string[]) => JSON.stringify({ body: `# t\n\n## Progress\n${notes.join('\n')}\n` })
    expect(explanationNotes(show(note('10:00', 'explain: Status: ok')))).toEqual({ text: 'Status: ok' })
    expect(explanationNotes(show(note('10:00', 'explain: Status: ok'), note('10:05', 'Given back from signoff: beheben:')))).toBeUndefined()
    expect(explanationNotes(show(note('10:00', 'explain: old'), note('10:05', 'Given back from signoff: x'), note('11:00', 'explain: new')))).toEqual({ text: 'new' })
    // Only a '## ' line ends the notes: any other '#' line is text of the note.
    expect(explanationNotes(show(note('10:00', 'explain: Status: ok'), '#79 is the cause', '# Prompt', 'end', '', '## Else', 'no note')))
      .toEqual({ text: 'Status: ok\n#79 is the cause\n# Prompt\nend' })
    expect(explanationNotes(show(note('10:00', 'explain: old'), note('10:05', 'x'), '#79', note('10:06', 'Given back from signoff: y')))).toBeUndefined()
    // A note that only mentions a give-back is no give-back.
    expect(explanationNotes(show(note('10:00', 'explain: Status: ok'), note('10:05', 'testing: Given back from signoff earlier')))).toEqual({ text: 'Status: ok' })
  })
})

// 2V50Y5: what the Acceptance pane shows of a ticket, and what its buttons do
// beside Execute.
describe('the Acceptance pane', () => {
  const SETTINGS = '/home/a/.jaira/settings.json'
  const texts = async (pane: { findAll: (q: { type: 'Text' }) => Promise<{ text: string }[]> }) => (await pane.findAll({ type: 'Text' })).map(x => x.text)

  test('the first line names the ticket and its round, the next why it last went back', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [SIGNOFF]
    const given = (at: string, text: string) => `- **2026-12-24 ${at} · Alex** — Given back from signoff: ${text}`
    w.shows.MG677R = { round: 7, body: `## Progress\n${given('10:00', 'beheben:\n- note: edge: no test')}\n${given('12:00', 'the size is missing')}\n` }
    await startSession($)
    await w.clock.advance(60_000)
    const all = await texts(await acceptancePane($, await $.ui.mount(BAND), 'MG677R'))
    const at = all.findIndex(x => x === 'MG677R · round 3')
    expect(at).toBeGreaterThan(-1)
    expect(at).toBeLessThan(all.findIndex(x => x.startsWith('●')))
    expect(all).toContain('Last given back: the size is missing')
    expect(all.some(x => x.startsWith('pass 7'))).toBe(true)
  })

  test('a ticket on the short path says so in the band and what nobody checked on top of the pane', async ($, on) => {
    const w = world(on, { herdr: true })
    const short = { ...SIGNOFF, dod_complete: true, review: { verdict: 'accept', gaps: 'none' }, short_path: 'bugfix', short_path_why: 'one word in a help text', not_checked: ['critique', 'optimize', 'bug hunt'] }
    w.tickets = [short, { ...SIGNOFF, handle: 'AB12CD', short_path: '', not_checked: [] }]
    w.shows.MG677R = { title: 'cache key', review: { verdict: 'accept' } }
    w.hunts = { MG677R: { at: '', state: 'skipped' } }
    await startSession($)
    await w.clock.advance(60_000)
    const band = await $.ui.mount(BAND)
    expect(await band.find({ type: 'Text', text: /^MG677R \| signoff \| bugfix \| DoD ✓ \| bughunt –/ })).toBeDefined()
    expect(await band.find({ type: 'Text', text: /^AB12CD \| signoff \| DoD/ })).toBeDefined()
    const pane = await acceptancePane($, band, 'MG677R')
    await w.clock.settle()
    const all = await texts(pane)
    expect(all).toContain('bugfix: not checked: critique, optimize, bug hunt · Why the short path: one word in a help text')
    expect(all.some(x => x.includes('Light: ● red'))).toBe(false)
  })

  test('the head says what the ticket is for, what was done and why; the history how it got here', async ($, on) => {
    const w = world(on, { herdr: true })
    w.tickets = [{ ...SIGNOFF, goal: 'Two branches never share a cache entry.', review: { verdict: 'accept', gaps: 'note: a test is missing' } }, HUMAN, WORKING]
    w.shows.MG677R = {
      title: 'cache key', goal: 'Two branches never share a cache entry.', outcome: { what: 'the key names the branch', why: 'two branches shared one entry' },
      round: 2, back: { by: 'person', count: 1, from: 'signoff' }, created_at: new Date(1_000_000 - 3 * 86_400_000).toISOString(), review: { verdict: 'accept' },
      dod_items: [{ done: true, state: 'done' }, { done: true, state: 'done' }, { done: false, state: 'superseded' }],
    }
    w.hunts = { MG677R: { at: 'abc1234', state: 'ok' } }
    w.contains = { '@/.worktrees/repo-mg677r': ['abc1234'] }
    w.idLog = 'abc1234\nhooks/a.ts\nhooks/b.ts\n\ndef5678\nhooks/a.ts\n'
    w.files.set('/.worktrees/repo-mg677r/core/release/notes/MG677R.md', '<!-- x -->\n- Press Acceptance to decide a ticket.\n')
    w.prs = [{ number: 12 }]
    await startSession($)
    await w.clock.advance(60_000)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await w.clock.settle()
    const all = await texts(pane)
    expect(all).toContain('cache key')
    expect(all).toContain('┃ Goal: Two branches never share a cache entry.')
    expect(all).toContain('┃ Done: the key names the branch')
    expect(all).toContain('┃ Why: two branches shared one entry')
    expect(all).toContain('pass 2 | back 1x from signoff | 3 days')
    expect(all).toContain('DoD 2/2 (1 superseded) | bughunt ✓ on HEAD | review: accept')
    expect(all).toContain('2 commits, 2 files | pull request exists')
    expect(all).toContain('Press Acceptance to decide a ticket.')
    // MK8HD2: each block opens with its title and a rule; each head field
    // has its own colour; what the ticket went through is dim, where it
    // stands is not.
    for (const title of ['History', 'Release note', 'Review notes - choose for each']) expect(all.some(x => x.startsWith(title) && x.endsWith('───'))).toBe(true)
    const colour = async (key: string) => JSON.stringify(await pane.find({ key }))
    expect(await colour('goal')).toContain('"color":"suggestion"')
    expect(await colour('what')).toContain('"color":"success"')
    expect(await colour('why')).toContain('"color":"warning"')
    const dim = async (text: string) => (await pane.find({ type: 'Text', text }))?.props.dimColor
    expect(await dim('pass 2 | back 1x from signoff | 3 days')).toBe(true)
    // Where it stands wraps on a line of its own under the title, never cut
    // with the rule.
    expect(await dim('MG677R | signoff')).toBe(true)
    expect(await dim('2 commits, 2 files | pull request exists')).toBe(true)
    expect(await dim('DoD 2/2 (1 superseded) | bughunt ✓ on HEAD | review: accept')).toBeFalsy()
    // The light follows the marks: one 🟡 note makes it yellow.
    expect(all.find(x => x.startsWith('●'))).toBe('● yellow: 1 review note to weigh')
    // Looked up from the ticket's own worktree, without a fetch.
    expect(ran(w, 'git', 'log', '--format=%h')[0]?.at(-1)).toBe('@/.worktrees/repo-mg677r')
    expect(ran(w, 'git', 'fetch')).toEqual([])
  })

  test('Explain on one note asks the cheap model once for a sentence, shown under the note', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: 'accept', gaps: 'note: a test is missing\nnote: pre-existing: the clock' } }, HUMAN, WORKING]
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    w.reason = 'Unwichtig fürs Annehmen: es fehlt nur ein Test.'
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    expect(await pane.find({ key: 'why-MG677R-0' })).toBeDefined()
    expect(await pane.find({ key: 'why-MG677R-1' })).toBeDefined()
    await pane.press({ key: 'why-MG677R-0' })
    expect(w.reasonPrompts).toHaveLength(1)
    expect(w.reasonPrompts[0]).toContain('In Deutsch')
    expect(w.reasonPrompts[0]).toContain('note: a test is missing')
    expect(await texts(pane)).toContain('  Unwichtig fürs Annehmen: es fehlt nur ein Test.')
    // Asked once: a second press, or the pane opened again, asks nothing.
    await pane.press({ key: 'why-MG677R-0' })
    await (await acceptancePane($, await $.ui.mount(BAND), 'MG677R')).unmount()
    expect(w.reasonPrompts).toHaveLength(1)
    // Nothing goes onto the ticket.
    expect(ran(w, 'jaira', 'note')).toEqual([])
  })

  test('a model that gives no sentence says so under the note, and a later press asks again', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: 'accept', gaps: 'note: a test is missing' } }, HUMAN, WORKING]
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await pane.press({ key: 'why-MG677R-0' })
    expect(await texts(pane)).toContain('  no explanation came back')
    // Without a language set, the sentence is asked in the note's own.
    expect(w.reasonPrompts[0]).toContain('the language the note is written in')
    // A failure is not kept: the next press asks again.
    w.reason = 'Only a test is missing.'
    await pane.press({ key: 'why-MG677R-0' })
    expect(w.reasonPrompts).toHaveLength(2)
    expect(await texts(pane)).toContain('  Only a test is missing.')
  })

  test('a sentence kept in one language is not shown once the language changed: the pane opened again asks in the new one', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: 'accept', gaps: 'note: a test is missing' } }, HUMAN, WORKING]
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    w.reason = 'Nur ein Test fehlt.'
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await pane.press({ key: 'why-MG677R-0' })
    w.files.set(SETTINGS, JSON.stringify({ language: 'Русский' }))
    w.reason = 'Не хватает только теста.'
    const again = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    expect((await texts(again)).some(x => x.includes('Nur ein Test fehlt.'))).toBe(false)
    await again.press({ key: 'why-MG677R-0' })
    expect(w.reasonPrompts.at(-1)).toContain('In Русский')
    expect(await texts(again)).toContain('  Не хватает только теста.')
  })

  test('Execute while an Explain chat still opens reads running… and writes nothing', async ($, on) => {
    const w = world(on, { herdr: true })
    w.heldSpawn = []
    await startSession($)
    const pane = await quietly($, await $.ui.mount(BAND), 'MG677R', w)
    void pane.press({ key: 'explain-all-MG677R' })
    await w.clock.settle()
    expect(w.heldSpawn).toHaveLength(1)
    expect(await executeLabel(pane)).toEqual({ label: 'running…', text: 'running…', dim: true })
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'move')).toEqual([])
    // Explain's lock running out with its chat still opening says nothing:
    // only Execute's does (N5ZZP6), and the release row's never.
    await w.clock.advance(20_000)
    await w.clock.settle()
    expect(w.toasts.filter(x => x.includes('still at work'))).toEqual([])
    w.heldSpawn.shift()!()
    await w.clock.settle()
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toHaveLength(1)
  })

  test('a known limit or a note for another ticket colours nothing: the light follows the marks', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, dod_complete: true, review: { verdict: 'accept', gaps: 'note: windows paths\nnote: pre-existing: load.go' } }, HUMAN, WORKING]
    w.bodies.MG677R = '## Progress\n- **2026-11-21 10:00 · Alex** — explain: Status: ok\n[known limit] the paths\n[not this ticket] load.go\n'
    w.hunts = { MG677R: { at: 'abc1234', state: 'ok' } }
    w.contains = { '@/.worktrees/repo-mg677r': ['abc1234'] }
    await startSession($)
    await w.clock.advance(60_000)
    const all = await texts(await acceptancePane($, await $.ui.mount(BAND), 'MG677R'))
    expect(all.find(x => x.startsWith('●'))).toBe('● green: accept')
    expect(all).toContain('⚪ note: windows paths')
    expect(all).toContain('🔵 note: pre-existing: load.go')
  })

  test('Explain on a note hands the model the goal, what was done and the diff of the file the note names', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: 'accept', gaps: 'note: register.tsx:12 closes the pane early' } }, HUMAN, WORKING]
    w.shows.MG677R = { title: 'cache key', goal: 'a key per branch', outcome: { what: 'the key names the branch', why: 'x' } }
    w.patches = 'abc1234 fix(MG677R): x\n+  closeAcceptance($)\n'
    w.reason = 'Das Fenster schließt vor dem Schritt.'
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await w.clock.settle()
    await pane.press({ key: 'why-MG677R-0' })
    const prompt = w.reasonPrompts.at(-1) ?? ''
    expect(prompt).toContain("The ticket's goal: a key per branch")
    expect(prompt).toContain('What was done: the key names the branch')
    expect(prompt).toContain('+  closeAcceptance($)')
    // Only the ticket's own commits, the name matched at any depth.
    expect(ran(w, 'git', 'log', '-p')[0]?.slice(0, 9)).toEqual(['git', 'log', '-p', '--format=%h %s', '-F', '--grep=MG677R', 'HEAD', '--', ':(glob)**/register.tsx'])
  })

  test('a give-back the move refuses keeps the pane open with the person\'s marks', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: 'accept', gaps: 'note: the size\nnote: the docs' } }, HUMAN, WORKING]
    w.moveFails = 'jaira: lane "in-progress" refuses: the board is locked'
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await cycle(pane, 'MG677R', 0)
    await pane.press({ key: 'execute-MG677R' })
    expect(w.closed).not.toContain('cockpit-acceptance')
    expect((await pane.find({ key: 'now-MG677R-0' }))?.text).toBe('[•fix]')
    expect(ran(w, 'jaira', 'note')).toEqual([])
    // Once the move goes through, the pane closes.
    w.moveFails = undefined
    await pane.press({ key: 'execute-MG677R' })
    expect(w.closed).toContain('cockpit-acceptance')
  })

  test('a repository that keeps no release notes shows no release note line', async ($, on) => {
    const w = world(on)
    await startSession($)
    const all = await texts(await acceptancePane($, await $.ui.mount(BAND), 'MG677R'))
    await w.clock.settle()
    expect(all.some(x => x.startsWith('Release note'))).toBe(false)
  })

  test('the pull request is asked once in five minutes, however often the pane opens', async ($, on) => {
    const w = world(on)
    await startSession($)
    for (let i = 0; i < 3; i++) {
      await (await acceptancePane($, await $.ui.mount(BAND), 'MG677R')).unmount()
      await w.clock.settle()
    }
    expect(ran(w, 'gh', 'pr', 'list')).toHaveLength(1)
    await w.clock.advance(5 * 60_000)
    await (await acceptancePane($, await $.ui.mount(BAND), 'MG677R')).unmount()
    await w.clock.settle()
    expect(ran(w, 'gh', 'pr', 'list')).toHaveLength(2)
  })

  test('a forge that does not answer is asked again at the next opening, not taken for no pull request', async ($, on) => {
    const w = world(on)
    w.prListFails = true
    await startSession($)
    for (let i = 0; i < 2; i++) {
      await (await acceptancePane($, await $.ui.mount(BAND), 'MG677R')).unmount()
      await w.clock.settle()
    }
    expect(ran(w, 'gh', 'pr', 'list')).toHaveLength(2)
  })

  test('two notes explained one after the other both keep their sentence in the store', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: 'accept', gaps: 'note: a\nnote: b' } }, HUMAN, WORKING]
    w.reason = 'one sentence'
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await Promise.all([pane.press({ key: 'why-MG677R-0' }), pane.press({ key: 'why-MG677R-1' })])
    await w.clock.settle()
    expect(Object.keys((w.store.get('reason:MG677R') ?? {}) as object)).toHaveLength(2)
  })

  test('Explain all opens the explaining chat from the pane', async ($, on) => {
    const w = world(on, { herdr: true })
    await startSession($)
    await pressExplain($, await $.ui.mount(BAND), 'MG677R', w)
    expect(ran(w, 'bash', SPAWN)[0]?.slice(0, 6)).toEqual(['bash', SPAWN, '--no-worktree', 'mg677r', 'MG677R', 'explain'])
  })

  // DoD 10: an explanation of an earlier round is gone once the ticket was
  // given back, and back with a new one.
  test('Read explanation goes once the ticket was given back after it, and comes back with a new explanation', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = '## Progress\n- **2026-11-22 10:00 · Alex** — explain: Status: DoD 3/3 ok\n[small edge] the size\n'
    await startSession($)
    expect(await (await $.ui.mount(BAND)).find({ key: 'read-MG677R' })).toBeDefined()
    w.bodies.MG677R += '- **2026-11-22 10:05 · Alex** — Given back from signoff: beheben:\n- note: the size\n'
    await w.clock.advance(60_000)
    expect(await (await $.ui.mount(BAND)).find({ key: 'read-MG677R' })).toBeUndefined()
    w.bodies.MG677R += '- **2026-11-22 11:00 · Alex** — explain: Status: DoD 3/3 ok\n[known limit] the size\n'
    await w.clock.advance(60_000)
    expect(await (await $.ui.mount(BAND)).find({ key: 'read-MG677R' })).toBeDefined()
  })

  test('the classes of an explanation a give-back came after no longer class the notes', async ($, on) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: 'accept', gaps: 'note: the size' } }, HUMAN, WORKING]
    w.bodies.MG677R = '## Progress\n- **2026-11-22 10:00 · Alex** — explain: Status: ok\n[known limit] the size\n- **2026-11-22 10:05 · Alex** — Given back from signoff: dazu: more\n'
    await startSession($)
    const all = await texts(await acceptancePane($, await $.ui.mount(BAND), 'MG677R'))
    expect(all).toContain('🟡 note: the size')
    expect(all).toContain('Your give-back did not list the notes that stood then, so new ones are not marked.')
  })
})

// Where Accept moves a ticket (VHGWQF), by input class: its own worktree
// first, then the worktree of the branch carrying its commits, never a guess.
describe('where Accept moves a ticket', () => {
  const OTHER = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n\nworktree /.worktrees/repo-mg677r\nHEAD 2\nbranch refs/heads/feat/mg677r\n'
  const OWN = OTHER + '\nworktree /.worktrees/repo-zz99zz\nHEAD 3\nbranch refs/heads/feat/zz99zz\n'
  const cases: [string, string, Parameters<typeof acceptTreeFor>[2], ReturnType<typeof acceptTreeFor>][] = [
    ['its own worktree, whatever carries the commits', OWN, { branch: 'feat/mg677r', by: 'commit' }, { dir: '/.worktrees/repo-zz99zz' }],
    ['its own worktree, even where the carrier is ambiguous', OWN, { ambiguous: ['feat/mg677r', 'wip'] }, { dir: '/.worktrees/repo-zz99zz' }],
    ["another ticket's branch holds its commits: that worktree", OTHER, { branch: 'feat/mg677r', by: 'commit' }, { dir: '/.worktrees/repo-mg677r' }],
    ['the carrier has no worktree: the main checkout', OTHER, { branch: 'feat/zz99zz', by: 'name' }, {}],
    ['no carrier at all: the main checkout', OTHER, undefined, {}],
    ['several could carry it: named, nothing picked', OTHER, { ambiguous: ['feat/mg677r', 'wip'] }, { ambiguous: ['feat/mg677r', 'wip'] }],
  ]
  for (const [name, porcelain, carrier, want] of cases) {
    test(name, () => {
      expect(acceptTreeFor(porcelain, 'ZZ99ZZ', carrier)).toEqual(want)
    })
  }
})

// DKMG91: a 'seen by a person' item of the definition of done stands in the
// Acceptance pane as a section of its own, above the review notes; the person
// ticks it there, and Accept ticks it on the ticket before it moves it.
describe('what the person checks themselves', () => {
  const texts = async (pane: { findAll: (q: { type: 'Text' }) => Promise<{ text: string }[]> }) => (await pane.findAll({ type: 'Text' })).map(x => x.text)
  const SEEN = [
    { n: 1, done: true, state: 'done', text: 'the key names the branch' },
    { n: 2, done: false, state: 'todo', text: 'seen by a person: the band shows the branch' },
    { n: 3, done: true, state: 'done', text: 'seen by a person: already ticked' },
    { n: 4, done: false, state: 'superseded', text: 'seen by a person: superseded' },
  ]
  const setUp = (on: On) => {
    const w = world(on)
    w.tickets = [{ ...SIGNOFF, review: { verdict: 'accept', gaps: 'note: a test is missing' } }, HUMAN, WORKING]
    w.shows.MG677R = { title: 'cache key', dod_items: SEEN }
    w.me = { identity: 'Alex', aliases: [] }
    return w
  }

  test('open items stand above the review notes, each with its text; ticked and superseded ones do not', async ($, on) => {
    setUp(on)
    await startSession($)
    const all = await texts(await acceptancePane($, await $.ui.mount(BAND), 'MG677R'))
    const heading = all.indexOf('Check yourself - tick what you have seen')
    expect(heading).toBeGreaterThan(-1)
    // MK8HD2's section heading: the title, then a dim rule as a text of its own.
    const item = all.indexOf('[ ] 2. seen by a person: the band shows the branch')
    expect(item).toBeGreaterThan(heading)
    expect(all.slice(heading + 1, item).every(x => /^\s*─+$/.test(x))).toBe(true)
    expect(all.indexOf('Review notes - choose for each')).toBeGreaterThan(item)
    expect(all.some(x => x.includes('already ticked') || x.includes('person: superseded'))).toBe(false)
    expect(all).toContain('Execute: tick what you checked above first, then done')
  })

  test('a ticket without such items shows no section, and Execute accepts as before', async ($, on) => {
    const w = setUp(on)
    w.shows.MG677R = { title: 'cache key', dod_items: [SEEN[0], SEEN[2]] }
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    const all = await texts(pane)
    expect(all.some(x => x.startsWith('Check yourself'))).toBe(false)
    expect(all).toContain('Execute: done')
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'dod')).toEqual([])
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toHaveLength(1)
  })

  test('Execute with an item not ticked accepts nothing and names the item', async ($, on) => {
    const w = setUp(on)
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'dod')).toEqual([])
    expect(ran(w, 'jaira', 'move').filter(r => r[1] === 'MG677R')).toEqual([])
    expect(await texts(pane)).toContain('MG677R: not accepted - one item is still to check yourself and tick:\n- seen by a person: the band shows the branch')
    expect(w.closed).not.toContain('cockpit-acceptance')
  })

  test('ticked, one Execute ticks it on the ticket with the person named, then accepts', async ($, on) => {
    const w = setUp(on)
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await pane.press({ key: 'seen-MG677R-2' })
    expect(await texts(pane)).toContain('[✓] 2. seen by a person: the band shows the branch')
    expect(await texts(pane)).toContain('Execute: done')
    await pane.press({ key: 'execute-MG677R' })
    expect(ran(w, 'jaira', 'dod').map(r => r.slice(0, -1))).toEqual([['jaira', 'dod', 'MG677R', '2', '--done', '--proof', 'seen by Alex in the cockpit']])
    const order = w.ran.filter(r => r[0] === 'jaira' && ['dod', 'move'].includes(r[1]!) && r[2] === 'MG677R').map(r => (r[1] === 'dod' ? 'dod' : r.includes('--dry-run') ? 'dry-run' : 'move'))
    expect(order).toEqual(['dod', 'dry-run', 'move'])
    expect(w.closed).toContain('cockpit-acceptance')
  })

  test('a tick pressed twice is taken back', async ($, on) => {
    setUp(on)
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await pane.press({ key: 'seen-MG677R-2' })
    await pane.press({ key: 'seen-MG677R-2' })
    expect(await texts(pane)).toContain('[ ] 2. seen by a person: the band shows the branch')
  })

  // The pane's list is read when it opens: what changed on the ticket since
  // is read again before anything is written (bughunt 23.11., two findings).
  const TWO = [SEEN[1], { n: 5, done: false, state: 'todo', text: 'seen by a person: the docs read well' }]
  const ticked = async ($: Test$, w: World, items: unknown[]) => {
    w.shows.MG677R = { title: 'cache key', dod_items: TWO }
    await startSession($)
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await pane.press({ key: 'seen-MG677R-2' })
    await pane.press({ key: 'seen-MG677R-5' })
    w.shows.MG677R = { title: 'cache key', dod_items: items }
    await pane.press({ key: 'execute-MG677R' })
    return pane
  }

  test('a refusal after some items were ticked names them instead of saying nothing changed', async ($, on) => {
    const w = setUp(on)
    w.dodFails = '5'
    const pane = await ticked($, w, TWO)
    expect(await texts(pane)).toContain('MG677R was not accepted; only definition-of-done item 2 was ticked as seen by you:\njaira: the board is locked')
    expect(ran(w, 'jaira', 'move').filter(r => r[1] === 'MG677R')).toEqual([])
  })

  for (const [n, ticks] of [['2', ''], ['5', '; definition-of-done item 2 was ticked as seen by you']] as const) {
    test(`no answer about item ${n}: never says nothing was changed, but which item to look at`, async ($, on) => {
      const w = setUp(on)
      w.dodHangs = n
      const said = (await texts(await ticked($, w, TWO))).join('\n')
      expect(said).toContain(`MG677R was not accepted${ticks}; look on the ticket whether item ${n} is ticked:\njaira gave no answer in time`)
      expect(said).not.toContain('nothing was changed')
      expect(ran(w, 'jaira', 'move').filter(r => r[1] === 'MG677R')).toEqual([])
    })
  }

  test('a gate refusing after the ticks names them too', async ($, on) => {
    const w = setUp(on)
    w.refusals = [...w.refusals, { code: 'needs_nonmodel_signal', message: 'criterion 1 is still open' }]
    const pane = await ticked($, w, TWO)
    expect(await texts(pane)).toContain('MG677R was not accepted; only definition-of-done items 2, 5 were ticked as seen by you:\ncriterion 1 is still open')
  })

  for (const [how, changed] of [['reworded', { ...TWO[1], text: 'seen by a person: the docs and the help read well' }], ['superseded', { ...TWO[1], state: 'superseded' }]] as const) {
    test(`an item ${how} since the pane opened ticks nothing and accepts nothing`, async ($, on) => {
      const w = setUp(on)
      const pane = await ticked($, w, [TWO[0], changed])
      expect(ran(w, 'jaira', 'dod')).toEqual([])
      expect(ran(w, 'jaira', 'move').filter(r => r[1] === 'MG677R')).toEqual([])
      expect(await texts(pane)).toContain('MG677R was not accepted, nothing was changed:\nthis item changed on the ticket since the pane opened - close it, open it again and look once more:\n- seen by a person: the docs read well')
    })
  }

  test('an item ticked meanwhile keeps its own proof', async ($, on) => {
    const w = setUp(on)
    await ticked($, w, [TWO[0], { ...TWO[1], done: true, state: 'done', proof: 'seen by Berk' }])
    expect(ran(w, 'jaira', 'dod').map(r => r[3])).toEqual(['2'])
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toHaveLength(1)
  })

  test('seenToTick: open and unchanged ticks, done meanwhile skips, gone or changed stops', () => {
    const shown = (items: unknown[]) => JSON.stringify({ dod_items: items })
    const a = { n: 1, text: 'seen by a person: a', checked: true }
    expect(seenToTick([a], shown([{ n: 1, done: false, state: 'todo', text: 'seen by a person:  a' }]))).toEqual({ tick: [1], changed: [] })
    expect(seenToTick([a], shown([{ n: 1, done: true, state: 'done', text: 'seen by a person: a' }]))).toEqual({ tick: [], changed: [] })
    expect(seenToTick([a], shown([]))).toEqual({ tick: [], changed: ['seen by a person: a'] })
  })

  test('executionOf waits for the items; a note to fix still gives back', () => {
    expect(executionOf([], '', 'done', 1).step).toBe('needSeen')
    expect(executionOf([], '', 'done', 0).step).toBe('accept')
    expect(executionOf([], 'missing', 'done', 1).step).toBe('giveBack')
    expect(executionOf([], '', null, 1).step).toBe('noNext')
  })
})

describe('originOf and onHost', () => {
  test('an answer without a forge or an origin is none', () => {
    expect(originOf('{"forge":"github","repo":"r","host":""}')).toEqual({ on: 'github', repo: 'r', host: undefined })
    for (const bad of ['', '{}', '{"forge":"gitea","repo":"r"}', '{"forge":"github","repo":""}']) expect(originOf(bad)).toBeUndefined()
  })
  test('the host goes the way each tool takes it', () => {
    expect(onHost('github', 'o/r', undefined)).toBe('o/r')
    expect(onHost('github', 'o/r', 'ghe.example.com')).toBe('ghe.example.com/o/r')
    expect(onHost('gitlab', 'g/s/r', 'gitlab.example.com')).toBe('https://gitlab.example.com/g/s/r')
  })
})

// AZ549X: accepted into a lane an agent works, the ticket goes to a worker the
// way Give back hands it over: the one that carried it, or one new one.
describe('Accept in the middle of the board hands the ticket to a worker', () => {
  const MIN = 60_000
  const record = (ago: number) => ({ 'session:old': {
    session: 'old', pane: 'w1:p9', cwd: '/x', repo: '/repo', ticket: 'K7P2QX', role: 'worker', lane: '',
    lastAnswerAt: 1_000_000 - ago * MIN, tokens: 80_000, window: 1_000_000, ttl: 60 * MIN, updatedAt: 1_000_000 - ago * MIN,
  } })
  const APPROVALS = [
    { id: 'script', agentic: true, context: '', rejects_to: null },
    { id: 'script-approval', agentic: false, context: '', human_exit: true, rejects_to: null },
    { id: 'build', agentic: true, context: '', rejects_to: null },
    { id: 'draft-approval', agentic: false, context: '', human_exit: true, rejects_to: null },
    { id: 'voice-approval', agentic: false, context: '', human_exit: true, rejects_to: null },
    { id: 'voice', agentic: true, context: '', rejects_to: null, requires_approval: 'voice-approval' },
    { id: 'done', agentic: false, context: '', terminal: true, rejects_to: null },
  ]
  const TAB = { tab_id: 'w1:t9', label: 'K7P2QX/worker' }
  const TEXT = '[jaira-cockpit] The person accepted ticket K7P2QX: script-approval -> build. Go on in build - what the person decided is noted on the ticket (jaira show K7P2QX --json).'
  const HEAD = 'jaira-cockpit: K7P2QX: accepted, script-approval -> build (Person, Cockpit); '
  function midBoard(on: On, opts: { store?: Record<string, unknown>; herdr?: boolean; spawn?: boolean } = {}): World {
    const w = world(on, { herdr: true, ...opts })
    // A person's approval between two lanes agents work: the shape where jaira
    // names a next lane (lane.Next names none after a question-only lane).
    w.tickets = [SIGNOFF]
    w.boards.video = { lanes: APPROVALS, tickets: [{ handle: 'K7P2QX', title: 'intro', status: 'script-approval', next_lane: 'build', question: '', review: {} }] }
    w.shows.K7P2QX = { status: 'script-approval', board: 'video' }
    return w
  }
  async function acceptIt($: Test$, w: World, id = 'K7P2QX') {
    const pane = await quietly($, await $.ui.mount(BAND), id, w)
    const pressed = pane.press({ key: `execute-${id}` })
    // Herdr is given a second between the text and its Enter.
    await w.clock.advance(1000)
    await pressed
    await w.clock.settle()
  }
  const sent = (w: World) => ran(w, 'herdr', 'pane', 'send-text')
  const spawns = (w: World) => ran(w, 'bash', SPAWN)
  const note = (w: World, id = 'K7P2QX') => ran(w, 'jaira', 'note', id).at(-1)?.[3] ?? ''
  const untouched = (w: World) => {
    expect(sent(w)).toEqual([])
    expect(ran(w, 'herdr', 'pane', 'send-keys')).toEqual([])
    expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
    expect(spawns(w)).toEqual([])
  }

  test('the worker that carried it is told what was accepted and where it goes on, after the move', async ($, on) => {
    const w = midBoard(on, { store: record(5) })
    w.tabs = [TAB]
    await startSession($)
    await acceptIt($, w)
    expect(sent(w).map(r => r.slice(3, 5))).toEqual([['w1:p9', TEXT]])
    expect(ran(w, 'herdr', 'pane', 'send-keys', 'w1:p9', 'enter')).toHaveLength(1)
    const at = (...prefix: string[]) => w.ran.findIndex(r => prefix.every((p, i) => r[i] === p))
    expect(at('herdr', 'pane', 'send-text')).toBeGreaterThan(w.ran.findIndex(r => r[1] === 'move' && r.includes('--force')))
    expect(spawns(w)).toEqual([])
    expect(note(w)).toBe('cockpit: accepted by the person, script-approval -> build; goes on with the old worker - tab alive, cache warm for 55 more min, context 80k')
    expect(w.submitted).toEqual([])
    expect(inPassing(w)).toEqual([`${HEAD}worker that carried it K7P2QX/worker (pane w1:p9)`])
    expect(w.toasts.at(-1)).toBe('K7P2QX accepted: build; the worker that carried it goes on')
    expect(w.closed).toContain('cockpit-acceptance')
  })

  test('a worker at work gets the line too, however cold its cache: no second one starts', async ($, on) => {
    const w = midBoard(on, { store: record(70) })
    w.tabs = [{ ...TAB, agent_status: 'working' }]
    await startSession($)
    await acceptIt($, w)
    expect(sent(w)).toHaveLength(1)
    expect(spawns(w)).toEqual([])
  })

  for (const [name, tabs] of [['no worker tab open', []], ['a tab whose worker is too cold', [TAB]]] as const) {
    test(`${name}: exactly one new worker, the old tab closed first`, async ($, on) => {
      const w = midBoard(on, { store: record(70) })
      w.tabs = [...tabs]
      await startSession($)
      await acceptIt($, w)
      expect(sent(w)).toEqual([])
      expect(spawns(w)).toHaveLength(1)
      expect(spawns(w)[0]?.slice(-5, -2)).toEqual(['k7p2qx', 'K7P2QX', 'worker'])
      const closes = ran(w, 'herdr', 'tab', 'close')
      expect(closes.map(r => r[3])).toEqual(tabs.map(x => x.tab_id))
      if (closes.length > 0) expect(w.ran.indexOf(closes[0]!)).toBeLessThan(w.ran.indexOf(spawns(w)[0]!))
      expect(note(w)).toStartWith('cockpit: accepted by the person, script-approval -> build; goes on with a new worker - ')
      expect(w.submitted).toEqual([])
      expect(inPassing(w)).toEqual([`${HEAD}worker new K7P2QX/worker (pane w1:p42, on a new branch)`])
      expect(w.toasts.at(-1)).toBe('K7P2QX accepted: build; a new worker goes on')
    })
  }

  // The claude ended, its shell stayed: a line typed there reaches nobody.
  // Before the text, or in the second between it and its Enter.
  for (const [name, status, states, texts] of [['the tab', '-', [], 0], ['the pane alone', 'idle', ['-'], 0], ['the pane, once the text is in,', 'idle', ['idle', '-'], 1]] as const) {
    test(`${name} says no claude runs in it any more: no Enter, one new worker`, async ($, on) => {
      const w = midBoard(on, { store: record(5) })
      w.tabs = [{ ...TAB, agent_status: status }]
      w.paneStates = [...states]
      await startSession($)
      await acceptIt($, w)
      expect(sent(w)).toHaveLength(texts)
      expect(ran(w, 'herdr', 'pane', 'send-keys')).toEqual([])
      expect(ran(w, 'herdr', 'tab', 'close').map(r => r[3])).toEqual(['w1:t9'])
      expect(spawns(w)).toHaveLength(1)
      expect(w.submitted).toEqual([])
      expect(inPassing(w)[0]).toContain('worker new K7P2QX/worker')
    })
  }

  for (const states of [['-'], ['working', '-']]) {
    test(`a tab at work whose pane says ${states.join(', then ')}: nobody started, everybody told to look there first`, async ($, on) => {
      const w = midBoard(on, { store: record(5) })
      w.tabs = [{ ...TAB, agent_status: 'working' }]
      w.paneStates = [...states]
      await startSession($)
      await acceptIt($, w)
      expect(ran(w, 'herdr', 'pane', 'send-keys')).toEqual([])
      expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
      expect(spawns(w)).toEqual([])
      const reason = 'tab K7P2QX/worker was at work, but no claude runs in pane w1:p9 any more'
      expect(w.toasts.at(-1)).toBe(`K7P2QX accepted: build; ${reason} - look there before you start a worker`)
      expect(w.submitted).toEqual([`${HEAD}worker none for sure: ${reason} - look there before you start one`])
      expect(note(w)).toBe(`cockpit: accepted by the person, script-approval -> build; goes on with nobody for sure - ${reason}; no second worker started`)
    })
  }

  // The old worker rests in its tab, its cache cold, and nothing can replace it.
  for (const [name, opts, branches] of [['no spawn.sh', { spawn: false }, []], ['several branches', {}, ['feat/k7p2qx', 'fix/k7p2qx']]] as const) {
    for (const tabs of [[TAB], []]) {
      test(`${name}, the old tab ${tabs.length > 0 ? 'open: toast, teamlead line and note name it' : 'gone: none is named'}`, async ($, on) => {
        const w = midBoard(on, { store: record(70), ...opts })
        w.tabs = [...tabs]
        w.worktrees = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n'
        w.branches = [...branches]
        await startSession($)
        await acceptIt($, w)
        untouched(w)
        const open = "the old worker's tab K7P2QX/worker is still open"
        for (const text of [w.toasts.at(-1), w.submitted[0], note(w)]) {
          if (tabs.length > 0) expect(text).toContain(open)
          else expect(text).not.toContain('still open')
        }
      })
    }
  }

  test('a ticket on another machine: Accept into a lane an agent works asks the machine first', async ($, on) => {
    const w = midBoard(on)
    w.files.set('/repo/.git/jaira/server/K7P2QX', 'machine=build\n')
    w.server = () => '!server.sh: build does not answer'
    await startSession($)
    await acceptIt($, w)
    expect(ran(w, 'jaira', 'move').filter(r => !r.includes('--dry-run'))).toEqual([])
    expect(spawns(w)).toEqual([])
    w.server = args => (args.includes('--check') ? 'build' : 'old build/t1')
    await acceptIt($, w)
    expect(ran(w, 'jaira', 'move').filter(r => !r.includes('--dry-run'))).toHaveLength(1)
    expect(note(w)).toContain('goes on with the old worker - its worker runs on another machine, in build/t1')
  })

  test('a spawn.sh that fails with its tab up: everybody is told to look there first, nobody that no worker runs', async ($, on) => {
    const w = midBoard(on)
    w.spawnFails = 'claude did not come up'
    w.tabAfterSpawn = TAB
    await startSession($)
    await acceptIt($, w)
    expect(spawns(w)).toHaveLength(1)
    expect(note(w)).toContain('goes on with nobody for sure - ')
    expect(w.toasts.at(-1)).toBe('K7P2QX accepted: build; spawn.sh failed: claude did not come up; tab K7P2QX/worker is open - look there before you start a worker')
    expect(note(w)).toContain('spawn.sh failed: claude did not come up; tab K7P2QX/worker is open')
    expect(w.submitted[0]).toEndWith('worker none for sure: spawn.sh failed: claude did not come up; tab K7P2QX/worker is open - look there before you start one')
  })

  test('the pane closes once the ticket moved, before a slow new worker is up', async ($, on) => {
    const w = midBoard(on)
    w.heldSpawn = []
    await startSession($)
    const pane = await quietly($, await $.ui.mount(BAND), 'K7P2QX', w)
    const pressed = pane.press({ key: 'execute-K7P2QX' })
    await w.clock.settle()
    expect(w.heldSpawn).toHaveLength(1)
    expect(w.closed).toContain('cockpit-acceptance')
    w.heldSpawn[0]!()
    await pressed
    await w.clock.settle()
  })

  // Nobody can be handed the ticket: nothing typed, nothing started, and the
  // person, the ticket and the teamlead each read why.
  const stuck: [string, { store?: Record<string, unknown>; herdr?: boolean; spawn?: boolean }, (w: World) => void, { note: string; toast: string; line: string }][] = [
    ['a tab at an approval dialog', { store: record(5) }, w => { w.tabs = [{ ...TAB, agent_status: 'blocked' }] }, {
      note: 'waits at an approval dialog in tab K7P2QX/worker',
      toast: "K7P2QX accepted: build; its worker waits at an approval dialog in tab K7P2QX/worker - answer it there, then type 'go on in build' into it. No Enter was pressed for you.",
      line: 'worker tab K7P2QX/worker waits at an approval dialog: answer it there',
    }],
    ['a pane at a dialog under an idle tab', { store: record(5) }, w => { w.tabs = [TAB]; w.paneStates = ['blocked'] }, {
      note: 'waits at an approval dialog in pane w1:p9',
      toast: 'its worker waits at an approval dialog in pane w1:p9',
      line: 'worker pane w1:p9 waits at an approval dialog',
    }],
    ['an unreadable tab list', { store: record(70) }, w => { w.tabs = [TAB]; w.tabsFail = 'herdr: timed out ' + 'x'.repeat(150) }, {
      note: 'the tab state could not be read, so no worker started and nothing typed',
      toast: "K7P2QX accepted: build; Herdr's tab list could not be read",
      // The teamlead's advice stands at the end: never clipped.
      line: "check the ticket's worker tab, then start one if none runs",
    }],
    ['a worker at work whose pane nobody recorded', {}, w => { w.tabs = [{ ...TAB, agent_status: 'working' }] }, {
      note: 'tell it in tab K7P2QX/worker - no second worker started', toast: "its worker is at work in tab K7P2QX/worker, but could not be typed to - type 'go on in build' there", line: 'start no other',
    }],
    ['no Herdr', { herdr: false }, () => {}, { note: 'no Herdr in this session', toast: 'accepted: build; no worker started: no Herdr in this session', line: 'worker none: no Herdr in this session' }],
    ['no spawn.sh', { spawn: false }, () => {}, { note: 'no spawn.sh found', toast: 'accepted: build; no worker started: no spawn.sh found (jaira roles install)', line: 'worker none: no spawn.sh found (jaira roles install)' }],
    ['a spawn.sh that fails', {}, w => { w.spawnFails = 'no pane' }, { note: 'spawn.sh failed: no pane', toast: 'accepted: build; no worker started: spawn.sh failed: no pane', line: 'worker none: spawn.sh failed: no pane' }],
    ['several branches that could be its own', {}, w => {
      w.worktrees = 'worktree /repo\nHEAD 1\nbranch refs/heads/master\n'
      w.branches = ['feat/k7p2qx', 'fix/k7p2qx']
    }, { note: 'feat/k7p2qx and fix/k7p2qx could each be', toast: 'feat/k7p2qx and fix/k7p2qx could each be', line: 'worker none: feat/k7p2qx and fix/k7p2qx could each be' }],
  ]
  for (const [name, opts, set, want] of stuck) {
    test(`${name}: accepted, nobody typed to or started, and why is said`, async ($, on) => {
      const w = midBoard(on, opts)
      set(w)
      await startSession($)
      await acceptIt($, w)
      expect(ran(w, 'jaira', 'move', 'K7P2QX', '--to', 'build', '--force')).toHaveLength(1)
      expect(sent(w)).toEqual([])
      expect(ran(w, 'herdr', 'pane', 'send-keys')).toEqual([])
      expect(ran(w, 'herdr', 'tab', 'close')).toEqual([])
      if (w.spawnFails === undefined) expect(spawns(w)).toEqual([])
      expect(note(w)).toContain('goes on with nobody (no worker started) - ')
      expect(note(w)).toContain(want.note)
      expect(w.toasts.at(-1)).toContain(want.toast)
      expect(w.submitted).toHaveLength(1)
      expect(w.submitted[0]).toContain(want.line)
    })
  }

  test('a dialog that opens before the Enter: the old worker has the line, and no Enter is pressed', async ($, on) => {
    const w = midBoard(on, { store: record(5) })
    w.tabs = [TAB]
    w.paneStates = ['idle', 'blocked']
    await startSession($)
    await acceptIt($, w)
    expect(sent(w)).toHaveLength(1)
    expect(ran(w, 'herdr', 'pane', 'send-keys')).toEqual([])
    expect(spawns(w)).toEqual([])
    expect(w.toasts.at(-1)).toBe("K7P2QX accepted: build; the worker that carried it goes on; an approval dialog opened in pane w1:p9 before the Enter - answer it there, then press Enter if 'go on in build' still waits in its input.")
  })

  test('accepted into done: no worker is woken or started', async ($, on) => {
    const w = midBoard(on, { store: { 'session:old': { ...record(5)['session:old'], ticket: 'MG677R' } } })
    w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
    await startSession($)
    await acceptIt($, w, 'MG677R')
    expect(ran(w, 'jaira', 'move', 'MG677R', '--to', 'done', '--force')).toHaveLength(1)
    untouched(w)
    expect(note(w, 'MG677R')).toBe('cockpit: accepted by the person, signoff -> done')
  })

  test('accepted into a lane a person answers in: no worker is woken or started', async ($, on) => {
    const w = midBoard(on, { store: record(5) })
    w.boards.video!.tickets = [{ handle: 'K7P2QX', title: 'intro', status: 'script-approval', next_lane: 'draft-approval', question: '', review: {} }]
    w.tabs = [TAB]
    await startSession($)
    await acceptIt($, w)
    expect(ran(w, 'jaira', 'move', 'K7P2QX', '--to', 'draft-approval', '--force')).toHaveLength(1)
    untouched(w)
    expect(w.submitted).toEqual([])
    expect(inPassing(w)).toEqual(['jaira-cockpit: K7P2QX: accepted, script-approval -> draft-approval (Person, Cockpit)'])
  })

  test('only a lane an agent works wakes one: not the terminal one, a person\'s, one nobody works, or none', () => {
    const lanes = JSON.stringify({ lanes: [
      { id: 'human', agentic: false, context: '', requires_question: true },
      { id: 'todo', agentic: false, context: '' },
      { id: 'build', agentic: true, context: '' },
      { id: 'review', agentic: true, context: 'fresh' },
      { id: 'approval', agentic: true, context: '', human_exit: true },
      { id: 'done', agentic: false, context: '', terminal: true },
      { id: 'publish', agentic: true, context: '', terminal: true },
    ] })
    const wakes = (next?: string) => snapshotOf(lanes, JSON.stringify({ tickets: [{ handle: 'K7P2QX', title: 't', status: 'human', next_lane: next, review: {} }] }), [], []).waiting[0]!.acceptWakes
    expect(['build', 'review', 'todo', 'approval', 'done', 'publish', undefined].map(wakes)).toEqual([true, true, false, false, false, false, false])
  })

  test('a ticket somebody else moved first: nobody is handed anything', async ($, on) => {
    const w = midBoard(on, { store: record(5) })
    w.tabs = [TAB]
    w.movedFirst = true
    await startSession($)
    await acceptIt($, w)
    untouched(w)
    expect(w.submitted).toEqual([])
  })

  // Through the approval lanes of a video board: a worker only once the
  // ticket is in the lane an agent works.
  for (const stops of [false, true]) {
    test(`a chain of approvals ${stops ? 'that stops partway wakes nobody' : 'wakes the worker once, at its end'}`, async ($, on) => {
      const w = world(on, { herdr: true, store: { 'session:old': { ...record(5)['session:old'], ticket: 'MG677R' } } })
      w.tickets = []
      w.boards.video = { lanes: APPROVALS, tickets: [{ handle: 'MG677R', title: 'intro', status: 'draft-approval', next_lane: 'voice-approval', question: '', review: {} }] }
      w.shows.MG677R = { status: 'draft-approval', board: 'video' }
      w.tabs = [{ tab_id: 'w1:t9', label: 'MG677R/worker' }]
      if (stops) w.failMoveTo = 'voice'
      await startSession($)
      await acceptIt($, w, 'MG677R')
      if (stops) return untouched(w)
      expect(sent(w).map(r => r[4])).toEqual([expect.stringContaining('draft-approval -> voice. Go on in voice')])
      expect(w.submitted).toEqual([])
    expect(inPassing(w)).toEqual(['jaira-cockpit: MG677R: accepted, draft-approval -> voice (Person, Cockpit); worker that carried it MG677R/worker (pane w1:p9)'])
    })
  }

  test('an option marked [accept] wakes the worker as Execute does', async ($, on) => {
    const w = midBoard(on, { store: record(5) })
    w.bodies.K7P2QX = '\n## Notes\n\n- **2026-12-01 10:00 · Alex** — explain: Popup or page\n1) a page [give back]\n2) the popup [accept]\n'
    w.tabs = [TAB]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'read-K7P2QX' })
    const picked = (await $.ui.mount(EXPLANATION('Explanation of K7P2QX'))).press({ key: 'pick-K7P2QX-2' })
    await w.clock.advance(1000)
    await picked
    await w.clock.settle()
    expect(sent(w).map(r => r[4])).toEqual([TEXT])
  })
})

describe('answering an open question on the card (6E52FW)', () => {
  test('numbered options are read inline; none gives Yes and No; a lone 1) or numbers out of order leave the question whole', () => {
    expect(questionChoices('Figurenblatt ok? 1) ja, so 2) Variante B 3) neu zeichnen', 'Yes', 'No')).toBe('Figurenblatt ok?\n1) ja, so\n2) Variante B\n3) neu zeichnen')
    expect(questionChoices('Popup oder eigene Seite?', 'Yes', 'No')).toBe('Popup oder eigene Seite?\n1) Yes\n2) No')
    expect(questionChoices('Schritt 1) ist fertig - weiter?', 'Yes', 'No')).toBe('Schritt 1) ist fertig - weiter?\n1) Yes\n2) No')
    expect(questionChoices('2) zuerst, dann 1) danach?', 'Yes', 'No')).toBe('2) zuerst, dann 1) danach?\n1) Yes\n2) No')
    expect(questionChoices('Welche?\n1) A\n2) B', 'Yes', 'No')).toBe('Welche?\n1) A\n2) B')
    expect(questionChoices('1) A 2) B, wie in 1) gesagt', 'Yes', 'No')).toBe('1) A\n2) B, wie in 1) gesagt')
  })

  const carrier = { 'session:old': {
    session: 'old', pane: 'w1:p9', cwd: '/x', repo: '/repo', ticket: 'K7P2QX', role: 'worker', lane: '',
    lastAnswerAt: 1_000_000 - 5 * 60_000, tokens: 80_000, window: 1_000_000, ttl: 3_600_000, updatedAt: 1_000_000 - 5 * 60_000,
  } }

  test('a picked option goes onto the ticket, clears the question and is typed into the worker tab', async ($, on) => {
    const w = world(on, { herdr: true, store: carrier })
    w.tickets = [SIGNOFF, { ...HUMAN, question: 'Figurenblatt ok? 1) ja, so 2) Variante B' }, WORKING]
    w.tabs = [{ tab_id: 'w1:t9', label: 'K7P2QX/worker' }]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'answer-K7P2QX' })
    const pane = await $.ui.mount(EXPLANATION('Answer on K7P2QX'))
    expect(await pane.find({ key: 'pick-K7P2QX-1' })).toBeDefined()
    const picked = pane.press({ key: 'pick-K7P2QX-2' })
    // Herdr is given a second between the text and its Enter.
    await w.clock.advance(1000)
    await picked
    await w.clock.settle()
    expect(ran(w, 'jaira', 'note', 'K7P2QX')[0]?.[3]).toBe('decision: 2) Variante B')
    expect(ran(w, 'jaira', 'set', 'K7P2QX')[0]?.[3]).toBe('question=')
    const sent = ran(w, 'herdr', 'pane', 'send-text', 'w1:p9')
    expect(sent).toHaveLength(1)
    expect(sent[0]?.[4]).toContain('2) Variante B')
    expect(ran(w, 'herdr', 'pane', 'send-keys', 'w1:p9', 'enter')).toHaveLength(1)
    expect(ran(w, 'jaira', 'move')).toEqual([])
    expect(w.submitted).toEqual([])
    expect(inPassing(w).at(-1)).toContain('forward nothing')
  })

  test('a question without options offers Yes and No; with no worker running the answer goes to this session', async ($, on) => {
    const w = world(on)
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'answer-K7P2QX' })
    const pane = await $.ui.mount(EXPLANATION('Answer on K7P2QX'))
    await pane.press({ key: 'pick-K7P2QX-1' })
    await w.clock.settle()
    expect(ran(w, 'jaira', 'note', 'K7P2QX')[0]?.[3]).toBe('decision: 1) Yes')
    expect(ran(w, 'jaira', 'set', 'K7P2QX')[0]?.[3]).toBe('question=')
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
    expect(w.submitted.at(-1)).toContain('no worker runs - carry it on')
  })

  for (const [name, answer, line] of [['typed into its tab there', 'old build/t1', 'typed into build/t1; forward nothing'], ['not reached there', '!server.sh: build does not answer', 'its worker still runs but was not reached (build does not answer)'], ['none runs there', '!3 server.sh: no worker runs on build', 'no worker runs - carry it on']] as const) {
    test(`an answer for a worker on another machine: ${name}`, async ($, on) => {
      const w = world(on, { herdr: true })
      w.files.set('/repo/.git/jaira/server/K7P2QX', 'machine=build\n')
      w.server = () => answer
      await startSession($)
      await (await $.ui.mount(BAND)).press({ key: 'answer-K7P2QX' })
      await (await $.ui.mount(EXPLANATION('Answer on K7P2QX'))).press({ key: 'pick-K7P2QX-1' })
      await w.clock.settle()
      const told = ran(w, 'bash', SERVER)
      expect(told).toHaveLength(1)
      expect(told[0]?.slice(2, 6)).toEqual(['tell', '--root', '/repo', 'K7P2QX'])
      expect(told[0]?.[6]).toContain('the person answered your question: 1) Yes')
      expect([...w.submitted, ...inPassing(w)].join('\n')).toContain(line)
    })
  }

  test('a worker at an approval dialog is never typed into', async ($, on) => {
    const w = world(on, { herdr: true, store: carrier })
    w.tabs = [{ tab_id: 'w1:t9', label: 'K7P2QX/worker', agent_status: 'blocked' }]
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'answer-K7P2QX' })
    await (await $.ui.mount(EXPLANATION('Answer on K7P2QX'))).press({ key: 'pick-K7P2QX-2' })
    await w.clock.settle()
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
    expect(ran(w, 'jaira', 'note', 'K7P2QX')[0]?.[3]).toBe('decision: 2) No')
    // It still runs: the teamlead is told so, and starts no second one.
    expect(w.submitted.at(-1)).toContain('start no second worker')
  })

  for (const where of ['tab', 'pane'] as const) test(`a worker ${where} whose claude ended: nothing typed, and the teamlead hears no worker runs`, async ($, on) => {
    const w = world(on, { herdr: true, store: carrier })
    w.tabs = [{ tab_id: 'w1:t9', label: 'K7P2QX/worker', agent_status: where === 'tab' ? '-' : 'idle' }]
    w.paneStates = ['-']
    await startSession($)
    await (await $.ui.mount(BAND)).press({ key: 'answer-K7P2QX' })
    await (await $.ui.mount(EXPLANATION('Answer on K7P2QX'))).press({ key: 'pick-K7P2QX-1' })
    await w.clock.settle()
    expect(ran(w, 'herdr', 'pane', 'send-text')).toEqual([])
    expect(w.submitted.at(-1)).toContain('no worker runs - carry it on')
  })

  test('an own answer stays an answer when another pane opened while it was typed', async ($, on) => {
    const w = world(on)
    w.bodies.MG677R = '\n## Notes\n\n- **2026-12-01 10:00 · Sascha** — explain: the key ignores the branch\n1) fix it\n2) accept it\n'
    await startSession($)
    const band = await $.ui.mount(BAND)
    await band.press({ key: 'answer-K7P2QX' })
    await (await $.ui.mount(EXPLANATION('Answer on K7P2QX'))).press({ key: 'pick-K7P2QX-own' })
    await band.press({ key: 'read-MG677R' })
    await (await $.ui.mount(ANSWER('Answer on K7P2QX'))).input({ key: 'answer-K7P2QX', text: 'eigene Seite' })
    await w.clock.settle()
    expect(ran(w, 'jaira', 'note', 'K7P2QX')[0]?.[3]).toBe('decision: eigene Seite')
    expect(ran(w, 'jaira', 'set', 'K7P2QX')[0]?.[3]).toBe('question=')
    expect(ran(w, 'jaira', 'move', 'K7P2QX')).toEqual([])
  })
})

// The five faults of the cockpit's buttons (J5PZMF).
describe('the buttons do and say what happened (J5PZMF)', () => {
  const paneTexts = async (pane: Awaited<ReturnType<typeof acceptancePane>>) => (await pane.findAll({ type: 'Text' })).map(x => x.text)
  const OTHER = { ...SIGNOFF, handle: 'T8QS1Y', title: 'filter', review: { verdict: 'approve', gaps: 'note: the size' } }

  for (const [press, choice] of [['Accept', 0], ['Give back', 1]] as const) {
    test(`${press} on a ticket leaves another ticket's Acceptance pane open, its marks and words in it`, async ($, on) => {
      const w = world(on)
      w.tickets = [{ ...SIGNOFF, review: { verdict: 'approve', gaps: 'note: the clock' } }, OTHER]
      await startSession($)
      const band = await $.ui.mount(BAND)
      const first = await acceptancePane($, band, 'MG677R')
      if (choice === 1) await cycle(first, 'MG677R', 0)
      w.held = []
      const pressed = first.press({ key: 'execute-MG677R' })
      await w.clock.settle()
      const second = await acceptancePane($, band, 'T8QS1Y')
      await second.input({ key: 'typed-T8QS1Y', text: 'half a sentence', kind: 'change' })
      await cycle(second, 'T8QS1Y', 0)
      const marks = (await second.find({ key: 'now-T8QS1Y-0' }))?.text
      for (let i = 0; i < 4; i++) {
        w.held.splice(0).forEach(go => go())
        await w.clock.settle()
      }
      await pressed
      expect(ran(w, 'jaira', 'move', 'MG677R').filter(r => !r.includes('--dry-run'))).toHaveLength(1)
      expect(w.closed).not.toContain('cockpit-acceptance')
      expect(marks).toBe('[•fix]')
      expect((await second.find({ key: 'now-T8QS1Y-0' }))?.text).toBe(marks)
      // The words are what Execute takes with it.
      w.held = undefined
      await second.press({ key: 'execute-T8QS1Y' })
      await w.clock.settle()
      expect(ran(w, 'jaira', 'note', 'T8QS1Y').map(r => r[3]).join()).toContain('half a sentence')
      expect(w.closed).toContain('cockpit-acceptance')
    })
  }

  test('a gate refusing a ticket whose pane is no longer up is said in the message pane', async ($, on) => {
    const w = world(on)
    w.tickets = [SIGNOFF, OTHER]
    w.refusals = [...w.refusals, { code: 'needs_nonmodel_signal', message: 'criterion 1 is still open' }]
    await startSession($)
    const band = await $.ui.mount(BAND)
    const first = await acceptancePane($, band, 'MG677R')
    w.held = []
    const pressed = first.press({ key: 'execute-MG677R' })
    await w.clock.settle()
    const second = await acceptancePane($, band, 'T8QS1Y')
    w.held.splice(0).forEach(go => go())
    await pressed
    expect((await paneTexts(second)).join()).not.toContain('criterion 1')
    expect(w.opened.at(-1)).toMatchObject({ id: 'cockpit-message', title: 'Acceptance of MG677R failed' })
  })

  // The kit raises no person's close, so the hook is called as the engine does.
  // A refusal of a ticket the pane no longer shows goes to the message pane: above.
  test('the Acceptance pane closed by key shows no ticket any more, another pane closed leaves it', async () => {
    type Close = ($: unknown, e: { id: string; origin: string }, next: (e: unknown) => unknown) => Promise<unknown>
    let close: Close | undefined
    const chain: unknown = new Proxy(() => chain, { get: () => () => chain })
    register(((event: string, ...rest: unknown[]) => {
      if (event === 'ui.close') close = rest.at(-1) as Close
      return chain
    }) as never, {} as never)
    const wrote: unknown[] = []
    const $ = { state: { get: async () => ({ value: 'MG677R', version: 1 }), set: async (...a: unknown[]) => (wrote.push(a), { isSet: true }), update: async (...a: unknown[]) => void wrote.push(a) } }
    await close!($, { id: 'cockpit-message', origin: 'person' }, () => undefined)
    expect(wrote).toEqual([])
    await close!($, { id: 'cockpit-acceptance', origin: 'person' }, () => undefined)
    expect(JSON.stringify(wrote)).toContain('giving')
  })

  const failure = async ($: Test$, title: string) => (await (await $.ui.mount(MESSAGE(title))).findAll({ type: 'Text' })).map(x => x.text).join('\n')
  for (const press of ['Accept', 'Give back'] as const) {
    const start = async ($: Test$, w: World) => {
      w.tickets = [{ ...SIGNOFF, review: { verdict: 'approve', gaps: 'note: the clock' } }]
      await startSession($)
      const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
      if (press === 'Give back') await cycle(pane, 'MG677R', 0)
      await pane.press({ key: 'execute-MG677R' })
      await w.clock.settle()
    }
    test(`${press}: a move without an answer that went through is said and carried on from`, async ($, on) => {
      const w = world(on)
      w.moveHangs = 'went'
      await start($, w)
      const to = press === 'Accept' ? 'done' : 'in-progress'
      expect(w.toasts.some(x => x.includes(`it is unknown whether the move to ${to} went through`))).toBe(true)
      expect(w.toasts).toContain(`MG677R is in ${to}: the move went through`)
      expect(ran(w, 'jaira', 'note', 'MG677R').length).toBeGreaterThan(0)
      expect(w.opened.filter(o => o.id === 'cockpit-message')).toEqual([])
      expect(w.closed).toContain('cockpit-acceptance')
    })
    test(`${press}: one that did not go through is said, and nothing is written`, async ($, on) => {
      const w = world(on)
      w.moveHangs = 'not'
      await start($, w)
      expect(await failure($, `${press} MG677R failed`)).toContain('read again, MG677R is in signoff: the move to')
      expect(ran(w, 'jaira', 'note', 'MG677R')).toEqual([])
      expect(w.closed).not.toContain('cockpit-acceptance')
    })
    test(`${press}: where the ticket cannot be read either, it stays unknown`, async ($, on) => {
      const w = world(on)
      w.moveHangs = 'unread'
      await start($, w)
      expect(await failure($, `${press} MG677R failed`)).toContain('look with jaira show MG677R before you press again')
      expect(ran(w, 'jaira', 'note', 'MG677R')).toEqual([])
    })
  }

  // Every write a press makes after its move: without an answer it may be on
  // the ticket, so the cockpit says to look and never that it is not there.
  const giveBackOne = async ($: Test$, w: World) => {
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await cycle(pane, 'MG677R', 0)
    await pane.press({ key: 'execute-MG677R' })
    await w.clock.settle()
  }
  const acceptOne = async ($: Test$, w: World) => {
    await pressAccept($, await $.ui.mount(BAND), 'MG677R', w)
    await w.clock.settle()
  }
  const answerOne = async ($: Test$, w: World) => {
    const pane = await quietly($, await $.ui.mount(BAND), 'K7P2QX', w)
    await pane.input({ key: 'typed-K7P2QX', text: 'Popup' })
    await w.clock.settle()
  }
  const pickOne = async ($: Test$, w: World) => {
    await answer($, 'needs you: MG677R | Merge today?\nCI is green.\n1. Yes (Recommended)\n2. No')
    await w.clock.settle()
    await (await $.ui.mount(ASKS_PANE)).press({ key: 'ask-1-0' })
    await w.clock.settle()
  }
  const lost: [string, RegExp, ($: Test$, w: World) => Promise<void>, string | undefined, string][] = [
    ['the reason of a Give back', /^jaira note MG677R Given back/, giveBackOne, 'Note on MG677R failed', 'look on the ticket whether the note with your reason is there: jaira gave no answer in time, so it is unknown whether it did it\nOnly if it is not, add it by hand: jaira note MG677R'],
    ['the decisions of an Accept', /^jaira note MG677R Accepted from/, acceptOne, 'Note on MG677R failed', 'look on the ticket whether the note with your reason is there'],
    ['the note of an Accept', /^jaira note MG677R cockpit: accepted/, acceptOne, undefined, 'MG677R accepted; look on the ticket whether the note saying so is there'],
    ['the question an answer clears', /^jaira set K7P2QX question=/, answerOne, 'Answer K7P2QX failed', 'look on the ticket whether the question is still there; if so, clear it with jaira set K7P2QX question='],
    ['the answer to a question of the list', /^jaira note MG677R answer:/, pickOne, undefined, 'Look on MG677R whether your answer is there'],
    ['the copy taken away after a press', /^git clean/, acceptOne, undefined, 'may still be there and hide its ref'],
  ]
  for (const [what, hangs, press, title, line] of lost) {
    test(`no answer about ${what}: says to look, not that it is not there`, async ($, on) => {
      const w = world(on)
      w.tickets = [{ ...SIGNOFF, review: { verdict: 'approve', gaps: 'note: the clock' } }, HUMAN]
      if (hangs.source.includes('clean')) {
        w.worktrees = ''
        w.disk['@/repo'] = 'ref-only'
      }
      w.hangs = hangs
      await startSession($)
      await press($, w)
      expect(w.ran.some(r => hangs.test(r.join(' ')))).toBe(true)
      const said = title === undefined ? w.toasts.join('\n') : await failure($, title)
      expect(said).toContain(line)
      expect(said).not.toMatch(/was not written|stays on the ticket|is not on|is still there and/)
    })
  }

  const LIST = 'questions:/repo'
  const asked = (askedBy?: string) => ({ threads: [{ id: 1, title: 'Merge today?', lines: [], question: 'Merge today?', written: true, about: 'MG677R', aboutTitle: 'cache key', options: ['Yes', 'No'], askedAt: 900_000, lastTurn: 1, session: 'other123', ...(askedBy !== undefined ? { askedBy } : {}) }], done: [] })
  const pick = async ($: Test$, w: World) => {
    await startSession($)
    await (await $.ui.mount(ASKS_PANE)).press({ key: 'ask-1-0' })
    await w.clock.settle()
  }
  test('a pick on a question another session asked goes to that session, not into this one', async ($, on) => {
    const w = world(on, { store: { [LIST]: asked('other123-full') } })
    await pick($, w)
    expect(w.sent).toHaveLength(1)
    expect(JSON.stringify(w.sent[0]!.to)).toContain('other123-full')
    expect(w.sent[0]!.text).toContain('MG677R Merge today?: Yes')
    expect(w.submitted).toEqual([])
    expect(w.toasts).toContain('Your answer went to the session that asked.')
    expect(ran(w, 'jaira', 'note', 'MG677R').map(r => r[3])).toEqual(['answer: Merge today? -> Yes'])
  })
  test('that session closed: it is said, and the answer goes into this one', async ($, on) => {
    const w = world(on, { store: { [LIST]: asked('other123-full') } })
    w.sendFails = 'no session other123-full is running'
    await pick($, w)
    expect(w.toasts).toContain('The session that asked could not be reached, so your answer stays in this one: no session other123-full is running')
    expect(w.submitted).toEqual(['MG677R Merge today?: Yes'])
  })
  for (const [name, by] of [['this session asked', 'abcdef123456'], ['an older cockpit kept without its session', undefined]] as const) {
    test(`a pick on a question ${name} stays here`, async ($, on) => {
      const w = world(on, { store: { [LIST]: asked(by) } })
      await pick($, w)
      expect(w.sent).toEqual([])
      expect(w.submitted).toEqual(['MG677R Merge today?: Yes'])
    })
  }
  test('an answer typed here goes to the session that asked as well', async ($, on) => {
    const w = world(on, { store: { [LIST]: asked('other123-full') } })
    w.model = 'broken'
    await startSession($)
    await $.prompt.submit({ text: 'MG677R Merge today?: not yet', origin: { kind: 'composer' }, wait: false })
    await answer($)
    await w.clock.settle()
    expect(w.sent.map(x => x.text)).toEqual(['jaira-cockpit: the person answered your question in another session: MG677R Merge today?: not yet'])
    expect(w.submitted).toEqual([])
  })
  test('a question is kept with the full id of the session that asked it', async ($, on) => {
    const w = world(on)
    await startSession($)
    await answer($, 'needs you: MG677R | Merge today?\n1. Yes (Recommended)\n2. No')
    await w.clock.settle()
    expect((w.store.get(LIST) as { threads: unknown[] }).threads).toMatchObject([{ question: 'Merge today?', askedBy: 'abcdef123456' }])
  })
  test('another session filing a turn under the thread does not become the asker', () => {
    const [x] = file(asked('other123-full').threads as Thread[], parseFiling('{"thread": 1, "title": "T", "line": "l", "question": null, "answered": []}')!, 2, 1_000_000, 'abcdef12', 'abcdef123456')
    expect(x).toMatchObject({ session: 'abcdef12', askedBy: 'other123-full' })
  })
  test('an answer passed on by another cockpit arrives whole, never held or shortened', async ($, on) => {
    const w = world(on)
    await startSession($)
    const text = 'jaira-cockpit: the person answered your question in another session: MG677R testing done?: waiting: bug hunt'
    expect(await $.session.receive({ origin: { kind: 'peer', plugin: 'jaira-cockpit' }, text } as never)).toMatchObject({ text })
    expect([...w.store.keys()].filter(k => k.startsWith('report'))).toEqual([])
  })

  // draft-approval, voice-approval, human, voice.
  const CHAIN = [
    { id: 'build', agentic: true, context: '' },
    { id: 'draft-approval', agentic: false, context: '', human_exit: true },
    { id: 'voice-approval', agentic: false, context: '', human_exit: true },
    { id: 'human', agentic: false, context: '', requires_question: true },
    { id: 'subtitles', agentic: true, context: '' },
    { id: 'voice', agentic: true, context: '', requires_approval: 'voice-approval' },
    { id: 'done', agentic: false, context: '', terminal: true },
  ]
  const aim = (ticket: object) => {
    const w = snapshotOf(JSON.stringify({ lanes: CHAIN }), JSON.stringify({ tickets: [{ handle: 'MG677R', title: 'intro', status: 'draft-approval', next_lane: 'voice-approval', question: '', review: {}, ...ticket }] }), [], []).waiting[0]!
    return [w.acceptVia, w.acceptTo]
  }
  test('Accept past an approval lane goes where jaira says: past the question lane and a lane the ticket opted out of', () => {
    expect(aim({ next_lanes: ['voice-approval', 'voice', 'done'] })).toEqual([['voice-approval'], 'voice'])
    expect(aim({ next_lanes: ['voice-approval', 'subtitles', 'voice', 'done'] })).toEqual([['voice-approval'], 'subtitles'])
  })
  test('a jaira that names no path: the question lane is passed by', () => {
    expect(aim({})).toEqual([['voice-approval'], 'subtitles'])
  })

  test('a worker stays one when the first reads after a reload fail', async ($, on) => {
    const w = world(on, { herdr: true, store: { 'carrying:abcdef12': { ticket: 'MG677R', role: 'worker', lane: '' } } })
    w.storeFailsGets = 2
    await startSession($)
    const order = 'Ticket MG677R: testing done, waiting: bug hunt'
    for (let i = 0; i < 3; i++) expect((await $.session.receive({ origin: { kind: 'peer' }, text: order })).text).toBe(order)
    await answer($, 'done')
    expect(w.storeFailsGets).toBe(0)
    expect(w.store.get('session:abcdef12')).toMatchObject({ ticket: 'MG677R', role: 'worker' })
    expect(await (await $.ui.mount(BAND)).find({ text: /Waiting for you/ })).toBeUndefined()
  })
  test('the line that starts a worker is heard while that read still fails', async ($, on) => {
    const w = world(on, { herdr: true })
    w.storeFailsGets = 3
    await startSession($)
    await $.prompt.submit({ text: '/jaira-worker MG677R', origin: { kind: 'composer' }, wait: false })
    expect(w.store.get('carrying:abcdef12')).toMatchObject({ ticket: 'MG677R', role: 'worker' })
    w.storeFailsGets = 0
    const order = 'Ticket MG677R: testing done, waiting: bug hunt'
    expect((await $.session.receive({ origin: { kind: 'peer' }, text: order })).text).toBe(order)
  })
  // A question of the model's own dialog while that read fails: nobody knows
  // whose session it is, so the project's list hears of it only once it is
  // known to be a person's; the archive has it either way.
  const DIALOG = { tool: 'AskUserQuestion', questions: [{ question: 'Merge MG677R?', header: 'Merge', multiSelect: false, options: [{ label: 'Yes', description: '' }, { label: 'No', description: '' }] }] } as never
  const archived = (w: World) => [...w.files].filter(([k]) => k.startsWith('/home/a/.jaira/questions/')).map(([, v]) => JSON.parse(v) as Record<string, unknown>)
  const WORKER = { 'carrying:abcdef12': { ticket: 'MG677R', role: 'worker', lane: '' } }
  for (const [how, store, readBy, isListed] of [
    ['a worker, never read', WORKER, 'never', false],
    ['a worker, read by the answer', WORKER, 'answer', false],
    ['a person\'s session, never read', {}, 'never', false],
    ['a person\'s session, read by the answer', {}, 'answer', true],
  ] as const) {
    test(`a dialog question while the mark cannot be read (${how}): ${isListed ? 'on the list' : 'on no list'}, and recorded`, async ($, on) => {
      const w = world(on, { store: { ...store } })
      w.answer = 'Yes'
      w.storeFailsGets = 1_000
      await startSession($)
      w.storeFailsGets = readBy === 'answer' ? 1 : 1_000
      await $.tool.call(DIALOG)
      await w.clock.settle()
      expect(w.store.has(LIST)).toBe(isListed)
      expect(archived(w)).toMatchObject([{ ticket: 'MG677R', answer: 'Yes' }])
      expect(ran(w, 'jaira', 'note', 'MG677R').map(r => r[3])).toEqual(isListed ? ['answer: Merge MG677R? -> Yes'] : [])
    })
  }
  test('a person\'s session has its band again once the read works', async ($, on) => {
    const w = world(on)
    w.storeFailsGets = 2
    await startSession($)
    await w.clock.advance(120_000)
    await w.clock.settle()
    expect(await (await $.ui.mount(BAND)).find({ key: 'acceptance-MG677R' })).toBeDefined()
  })
})

// KZ1CGZ: what a person signed on a phone, carried out as Execute would.
describe('a decision signed on a phone', () => {
  const REVIEWED = { ...SIGNOFF, dod_complete: true, review: { verdict: 'approve', gaps: 'note: edge: no test' } }
  const EDGE = { text: 'note: edge: no test', choice: 'accept' }
  const ID = 'a'.repeat(32)
  const decided = (over: object = {}) => ({ id: ID, ticket: 'MG677R', choices: [EDGE], seen: null, typed: '', ...over })
  // What the cockpit told the page, by jaira web decisions done.
  const told = (w: World) => ran(w, 'jaira', 'web', 'decisions', 'done').map(r => ({ id: r[4], moved: r.includes('--moved'), text: r.find(x => x.startsWith('--text='))!.slice(7), outcome: JSON.parse(r.find(x => x.startsWith('--outcome='))!.slice(10)) as Record<string, unknown> }))
  const moves = (w: World) => ran(w, 'jaira', 'move').filter(r => !r.includes('--dry-run')).map(r => r[4])
  async function phone($: Test$, on: On, decisions: unknown[], set: (w: World) => void = () => {}) {
    const w = world(on, { herdr: true })
    w.tickets = [REVIEWED, HUMAN]
    w.phones = 1
    w.decisions = decisions
    set(w)
    await startSession($)
    await w.clock.advance(60_000)
    await w.clock.settle()
    return w
  }

  test('nothing open accepted: the ticket moves, its notes say how, the phone hears it', async ($, on) => {
    const w = await phone($, on, [decided()])
    expect(moves(w)).toEqual(['done'])
    expect(ran(w, 'jaira', 'note', 'MG677R').some(r => r[3]!.startsWith('Accepted from signoff:'))).toBe(true)
    // Once as it moved, once with what followed.
    expect(told(w).map(x => [x.id, x.moved])).toEqual([[ID, true], [ID, true]])
    expect(told(w)[0]!.text).toContain('MG677R')
    expect(told(w)[0]!.outcome).toEqual({ kind: 'accepted', from: 'signoff', to: 'done', round: 1, notes: [{ kind: 'finishing' }] })
    expect(told(w)[1]!.outcome).toMatchObject({ kind: 'accepted', from: 'signoff', to: 'done' })
  })

  test('a note to fix gives it back with the words typed', async ($, on) => {
    const w = await phone($, on, [decided({ choices: [{ ...EDGE, choice: 'now' }], typed: 'and the size' })])
    expect(moves(w)).toEqual(['in-progress'])
    const note = ran(w, 'jaira', 'note', 'MG677R').find(r => r[3]!.startsWith('Given back from signoff:'))![3]!
    expect(note).toContain('no test')
    expect(note).toContain('and the size')
    expect(told(w)[0]!.moved).toBe(true)
    expect(told(w).at(-1)!.outcome).toMatchObject({ kind: 'givenBack', from: 'signoff', to: 'in-progress', round: 1 })
    expect(told(w).at(-1)!.outcome.notes).toHaveLength(1)
  })

  test('an answer goes back with the question cleared', async ($, on) => {
    const w = await phone($, on, [decided({ ticket: 'K7P2QX', choices: null, typed: 'Popup' })])
    expect(moves(w)).toEqual(['in-progress'])
    expect(ran(w, 'jaira', 'set', 'K7P2QX', 'question=').length).toBe(1)
    expect(told(w)[0]!.moved).toBe(true)
    expect(told(w)[0]!.outcome.kind).toBe('answerSent')
  })

  const REFUSED: [string, object, (w: World) => void, string, string][] = [
    ['an answer without words', { ticket: 'K7P2QX', choices: [] }, () => {}, 'for the answer to its question', 'needAnswer'],
    ['a blocker accepted without a reason', { choices: [{ text: 'blocker: loses data', choice: 'accept' }] }, w => { w.tickets = [{ ...REVIEWED, review: { verdict: 'approve', gaps: 'blocker: loses data' } }] }, 'a blocker is not marked fix', 'needWhy'],
    ['an item not ticked as seen', {}, w => { w.shows.MG677R = { dod_items: [{ n: 2, text: 'seen by a person: the page', state: 'todo', done: false }] } }, 'still to check yourself', 'refused'],
    ['a gate refuses', {}, w => { w.refusals = [{ code: 'dod_incomplete', message: 'an item is open' }] }, 'an item is open', 'refused'],
    ['other notes than these', { choices: [{ text: 'note: edge: another', choice: 'accept' }] }, () => {}, 'read the review\'s notes differently', 'textChanged'],
    ['fewer notes than these', { choices: [] }, () => {}, 'read the review\'s notes differently', 'textChanged'],
    ['a choice nobody offers', { choices: [{ ...EDGE, choice: 'merge' }] }, () => {}, 'read the review\'s notes differently', 'textChanged'],
    ['a ticket that waits for nobody here', { ticket: 'ZZZZZZ' }, () => {}, 'not on the list', 'decided'],
    ['a ticket jaira does not find or cannot parse', {}, w => { w.showExit = { MG677R: 5 } }, 'could not be read', 'again'],
    ['a show that hangs', {}, w => { w.hangs = /^jaira show MG677R --json/ }, 'could not be read', 'again'],
    ['a show that fails', {}, w => { w.showExit = { MG677R: 1 } }, 'could not be read', 'again'],
  ]
  for (const [name, over, set, why, kind] of REFUSED) {
    test(`refused, with the reason on the phone: ${name}`, async ($, on) => {
      const w = await phone($, on, [decided(over)], set)
      expect(moves(w)).toEqual([])
      expect(told(w).length).toBe(1)
      expect(told(w)[0]!.moved).toBe(false)
      expect(told(w)[0]!.text).toContain(why)
      expect(told(w)[0]!.outcome.kind).toBe(kind)
    })
  }

  test('lanes that hang once the cockpit is up: not read, and pressed again it works', async ($, on) => {
    const w = await phone($, on, [])
    w.hangs = /^jaira lanes/
    w.decisions = [decided()]
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(told(w).map(x => [x.moved, x.outcome.kind])).toEqual([[false, 'again']])
    w.hangs = undefined
    w.decisions = [decided({ id: 'b'.repeat(32) })]
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(moves(w)).toEqual(['done'])
  })

  // The ticket moved, and there is something to know: its kind goes along.
  const AFTER: [string, object, (w: World) => void, string][] = [
    ['Herdr\'s tabs could not be read', { choices: [{ ...EDGE, choice: 'now' }] }, w => { w.tabsFail = 'herdr: timed out' }, 'givenBack noWorker'],
    ['the note was not written', { choices: [{ ...EDGE, choice: 'now' }] }, w => { w.hangs = /^jaira note MG677R Given back/ }, 'givenBack noteLost'],
  ]
  for (const [name, over, set, came] of AFTER) {
    test(`moved, and what is left to know: ${name}`, async ($, on) => {
      const w = await phone($, on, [decided(over)], set)
      await w.clock.advance(60_000)
      await w.clock.settle()
      const { kind, notes } = told(w).at(-1)!.outcome as { kind: string; notes: { kind: string }[] }
      expect([kind, ...notes.map(n => n.kind)].join(' ')).toContain(came)
    })
  }

  test('an item ticked on the phone is ticked on the ticket', async ($, on) => {
    const w = await phone($, on, [decided({ seen: [2] })], w => { w.shows.MG677R = { dod_items: [{ n: 2, text: 'seen by a person: the page', state: 'todo', done: false }] } })
    expect(ran(w, 'jaira', 'dod', 'MG677R', '2', '--done').length).toBe(1)
    expect(moves(w)).toEqual(['done'])
  })

  const SECOND = decided({ id: 'b'.repeat(32), ticket: 'K7P2QX', choices: [], typed: 'Popup' })
  test('two decisions are both carried out, each answered', async ($, on) => {
    const w = await phone($, on, [decided(), SECOND])
    expect(new Set(told(w).map(x => x.id))).toEqual(new Set([ID, 'b'.repeat(32)]))
    expect(told(w).every(x => x.moved)).toBe(true)
  })

  // 46EQD5: what follows the move holds up neither the page nor the next.
  test('the page hears of the move before the work that follows it, and the next decision does not wait for that', async ($, on) => {
    const w = await phone($, on, [decided(), SECOND])
    const at = (...head: string[]) => w.ran.findIndex(r => head.every((x, i) => r[i] === x))
    const done = at('jaira', 'web', 'decisions', 'done', ID)
    expect(done).toBeGreaterThan(at('jaira', 'move', 'MG677R', '--to', 'done', '--force'))
    expect(done).toBeLessThan(at('jaira', 'note', 'MG677R'))
    expect(told(w).find(x => x.id === ID)!.text).toContain('left signoff')
    expect(at('jaira', 'move', 'K7P2QX')).toBeLessThan(w.ran.findIndex(r => r[1] === 'note' && r[3]?.startsWith('cockpit: accepted by the person')))
    // What the rest came to replaces that, each under its own ticket.
    expect(told(w).filter(x => x.id === ID).at(-1)!.text).toContain('MG677R accepted')
    expect(told(w).filter(x => x.id !== ID).at(-1)!.text).toContain('K7P2QX')
    expect(told(w).filter(x => x.id !== ID).at(-1)!.text).not.toContain('MG677R')
  })

  test('two tickets of one branch accepted at once start one agent for its pull request', async ($, on) => {
    const w = await phone($, on, [decided(), decided({ id: 'b'.repeat(32), ticket: 'ZZ99ZZ' })], w => {
      w.tickets = [REVIEWED, { ...REVIEWED, handle: 'ZZ99ZZ' }]
      w.ahead = 2
      w.subjects = ['feat(MG677R): cache key', 'fix(ZZ99ZZ): on the same branch']
      w.branchCommits = [{ sha: 'abc123', subject: 'fix(ZZ99ZZ): on the same branch' }]
      w.holders = ['feat/mg677r']
      w.heldFetches = []
    })
    // Both moved before either looked at the branch.
    expect(moves(w)).toEqual(['done', 'done'])
    expect(w.heldFetches).toHaveLength(2)
    for (const go of w.heldFetches!) go()
    await w.clock.settle()
    expect(ran(w, 'gh', 'pr', 'list')).toHaveLength(2)
    expect(w.ran.filter(r => r[1] === SPAWN && r.includes('pr'))).toHaveLength(1)
  })

  test('a ticket accepted again starts the agent for its pull request again', async ($, on) => {
    const w = await phone($, on, [decided()], w => { w.ahead = 2 })
    const started = () => w.ran.filter(r => r[1] === SPAWN && r.includes('pr')).length
    expect(started()).toBe(1)
    // Sent back and judged again meanwhile.
    w.tickets = [REVIEWED, HUMAN]
    w.decisions = [decided({ id: 'b'.repeat(32) })]
    await w.clock.advance(120_000)
    await w.clock.settle()
    expect(moves(w)).toEqual(['done', 'done'])
    expect(started()).toBe(2)
  })

  // Its board gives signoff back to 'build', today's to 'in-progress'.
  for (const [name, isBack, expected] of [
    ['could not be read in the last look goes by that board\'s lanes', true, ['build']],
    ['still cannot be read is not decided by today\'s lanes', false, []],
  ] as const) {
    test(`a ticket whose board ${name}`, async ($, on) => {
      const web = { handle: 'W1W1W1', title: 'page', status: 'signoff', board: 'web', next_lane: 'done', question: '', dod_complete: true, review: REVIEWED.review }
      const lanes = [
        { id: 'build', agentic: true, context: '', rejects_to: [] },
        { id: 'signoff', agentic: false, context: '', human_exit: true, rejects_to: [] },
        { id: 'done', agentic: false, context: '', terminal: true, rejects_to: [] },
      ]
      const w = await phone($, on, [], w => {
        w.boards.web = { lanes: undefined, tickets: [web], next: [] } as never
        w.shows.W1W1W1 = web
      })
      if (isBack) w.boards.web!.lanes = lanes
      w.decisions = [decided({ ticket: 'W1W1W1', choices: [{ ...EDGE, choice: 'now' }] })]
      await w.clock.advance(10_000)
      await w.clock.settle()
      expect(moves(w)).toEqual([...expected])
      expect(told(w)[0]!.moved).toBe(isBack)
    })
  }

  test('what is lost after the move is still said on the phone', async ($, on) => {
    const w = await phone($, on, [decided()], w => { w.noteFails = true })
    expect(told(w).at(-1)).toMatchObject({ id: ID, moved: true })
    expect(told(w).at(-1)!.text).toContain('ticket file is locked')
  })

  test('only its own ticket is read before the move, once', async ($, on) => {
    const w = await phone($, on, [])
    w.decisions = [decided()]
    const from = w.ran.length
    await w.clock.advance(10_000)
    await w.clock.settle()
    const ranNow = w.ran.slice(from)
    const before = ranNow.slice(0, ranNow.findIndex(r => r[1] === 'move' && !r.includes('--dry-run'))).filter(r => r[0] === 'jaira').map(r => r.slice(1, 3).join(' '))
    expect(before.filter(x => /^(list|boards|next)/.test(x))).toEqual([])
    expect(before.filter(x => x.startsWith('show'))).toEqual(['show MG677R'])
    expect(before).toContain('move MG677R')
  })

  test('with a phone the queue is asked every ten seconds, without one once a minute', async ($, on) => {
    const w = await phone($, on, [])
    const asks = () => ran(w, 'jaira', 'web', 'decisions', 'take').length
    const before = asks()
    await w.clock.advance(30_000)
    expect(asks() - before).toBe(3)
    w.phones = 0
    await w.clock.advance(10_000)
    const without = asks()
    await w.clock.advance(60_000)
    expect(asks() - without).toBe(1)
  })

  test("a worker's session takes none", async ($, on) => {
    const w = world(on, { herdr: true })
    w.phones = 1
    w.decisions = [decided()]
    await startSession($)
    await $.prompt.submit({ text: '/jaira-worker MG677R', origin: { kind: 'composer' }, wait: false })
    await w.clock.advance(120_000)
    expect(ran(w, 'jaira', 'web')).toEqual([])
  })
})

// 362RRT: what the page on a phone asks for, answered with what the pane shows.
describe('Translate and Explain on a phone', () => {
  const SETTINGS = '/home/a/.jaira/settings.json'
  const EDGE = 'note: edge: no test'
  const TICKET = { ...SIGNOFF, dod_complete: true, review: { verdict: 'approve', gaps: EDGE } }
  const ask = (kind: string, over: object = {}) => ({ id: 'a'.repeat(32), kind, ticket: 'MG677R', text: kind === 'explain' ? EDGE : '', ...over })
  const told = (w: World) => ran(w, 'jaira', 'web', 'asks', 'done').map(r => ({ id: r[4], ok: r.includes('--ok'), answer: r.find(x => x.startsWith('--answer='))!.slice(9), ...outcomeOf(r) }))
  const takes = (w: World) => ran(w, 'jaira', 'web', 'asks', 'take').length
  // The page looked just now.
  const look = (w: World) => void w.files.set(PAGE_OPEN, JSON.stringify(new Date(w.clock.now()).toISOString()))
  // A cockpit that knows of a phone, the page open on it.
  // isAhead: with a model that answers from the start, so that everything is
  // made ready; without, each test sees what a press asks for itself.
  async function open($: Test$, on: On, set: (w: World) => void = () => {}, isAhead = false) {
    const w = world(on, { herdr: true })
    w.tickets = [TICKET, HUMAN]
    w.phones = 1
    w.files.set(SETTINGS, JSON.stringify({ language: 'Deutsch' }))
    w.shows.MG677R = { title: 'cache key', goal: 'a key per branch' }
    w.translations = { 'cache key': 'Cache-Schluessel', 'a key per branch': 'ein Schluessel je Branch', [EDGE]: 'Kein Test.' }
    w.reason = 'Unwichtig: es fehlt nur ein Test.'
    set(w)
    const { reason, modelDown } = w
    if (!isAhead) Object.assign(w, { reason: undefined, modelDown: true })
    await startSession($)
    await w.clock.advance(60_000)
    await w.clock.settle()
    if (!isAhead) {
      Object.assign(w, { reason, modelDown, modelCalls: 0 })
      w.reasonPrompts.length = 0
    }
    return w
  }
  async function press(w: World, ...asks: unknown[]) {
    w.phoneAsks = asks
    look(w)
    await w.clock.advance(2_000)
    await w.clock.settle()
  }

  test('Translate gives every text of head and notes in the language of settings.json, kept for the pane', async ($, on) => {
    const w = await open($, on)
    await press(w, ask('translate'))
    expect(told(w)).toHaveLength(1)
    expect(told(w)[0]!.ok).toBe(true)
    expect(JSON.parse(told(w)[0]!.answer)).toMatchObject(w.translations!)
    expect(w.prompts.at(-1)).toContain('into Deutsch')
    // One store: neither a second press nor the pane asks again.
    await press(w, ask('translate', { id: 'b'.repeat(32) }))
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await pane.press({ key: 'translate-MG677R' })
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain('Cache-Schluessel')
    expect(w.modelCalls).toBe(1)
  })

  test('a press reads its own ticket and no board', async ($, on) => {
    const w = await open($, on)
    const from = w.ran.length
    await press(w, ask('translate'), ask('explain', { id: 'b'.repeat(32) }))
    const reads = w.ran.slice(from).filter(r => r[0] === 'jaira' && r[1] !== 'web').map(r => r.slice(1, 3).join(' '))
    expect(reads.filter(x => !/^(show MG677R|lanes)/.test(x))).toEqual([])
    expect(told(w).map(x => x.ok)).toEqual([true, true])
  })

  test('a decision that waits is taken with the next look for asks', async ($, on) => {
    const w = await open($, on)
    w.decisions = [{ id: 'c'.repeat(32), ticket: 'MG677R', choices: [{ text: EDGE, choice: 'accept' }], seen: [], typed: '' }]
    await press(w)
    expect(ran(w, 'jaira', 'move', 'MG677R').length).toBeGreaterThan(0)
  })

  // 46EQD5: ready before anybody presses.
  const minute = async (w: World) => {
    await w.clock.advance(60_000)
    await w.clock.settle()
  }
  const calls = (w: World) => w.modelCalls + w.reasonPrompts.length
  test('translation and explanations are made ahead, once, and handed over without a call', async ($, on) => {
    const w = await open($, on, () => {}, true)
    await minute(w)
    const made = calls(w)
    expect(w.reasonPrompts).toHaveLength(1)
    await minute(w)
    expect(calls(w)).toBe(made)
    await press(w, ask('prepared', { ticket: '' }), ask('translate', { id: 'b'.repeat(32) }), ask('explain', { id: 'c'.repeat(32) }))
    expect(calls(w)).toBe(made)
    const said = JSON.parse(told(w).find(x => x.id === 'a'.repeat(32))!.answer)
    expect(said.MG677R.texts).toMatchObject(w.translations!)
    expect(said.MG677R.reasons).toEqual({ [EDGE]: w.reason })
  })

  // One that never answered would end every later round.
  test('no call made ahead waits without an end', async ($, on) => {
    const w = await open($, on, () => {}, true)
    await minute(w)
    const limits = [...w.reasonTimeouts, ...w.timeouts ?? []]
    expect(limits).toHaveLength(calls(w))
    expect(limits.filter(x => !(x! > 0))).toEqual([])
  })

  test('a ticket that changed is made ready anew', async ($, on) => {
    const w = await open($, on, () => {}, true)
    await minute(w)
    const made = w.reasonPrompts.length
    w.tickets = [{ ...TICKET, updated_at: '2026-12-24T12:00:00Z', review: { verdict: 'approve', gaps: 'note: edge: another' } }, HUMAN]
    await minute(w)
    expect(w.reasonPrompts.length).toBe(made + 1)
  })

  test('a call that failed ahead is not repeated each minute, only by the press', async ($, on) => {
    const w = await open($, on, w => { w.modelDown = true }, true)
    await minute(w)
    const made = w.modelCalls
    await minute(w)
    expect(w.modelCalls).toBe(made)
    w.modelDown = false
    await press(w, ask('translate'))
    expect(told(w)[0]!.ok).toBe(true)
  })

  test('without a phone, and in a worker, nothing is made ahead', async ($, on) => {
    const w = await open($, on, w => { w.phones = 0 }, true)
    await minute(w)
    expect(calls(w)).toBe(0)
    await $.prompt.submit({ text: '/jaira-worker MG677R', origin: { kind: 'composer' }, wait: false })
    w.phones = 1
    await minute(w)
    await minute(w)
    expect(calls(w)).toBe(0)
  })

  test('Explain gives the sentence the pane shows: same prompt, same store', async ($, on) => {
    const w = await open($, on)
    await press(w, ask('explain'))
    expect(told(w)).toEqual([{ id: 'a'.repeat(32), ok: true, answer: w.reason }])
    const pane = await acceptancePane($, await $.ui.mount(BAND), 'MG677R')
    await pane.press({ key: 'why-MG677R-0' })
    expect((await pane.findAll({ type: 'Text' })).map(x => x.text)).toContain(`  ${w.reason}`)
    expect(w.reasonPrompts).toHaveLength(1)
    // Asked by the pane, in another language, the prompt differs in that alone.
    w.files.set(SETTINGS, JSON.stringify({ language: 'Русский' }))
    await pane.press({ key: 'why-MG677R-0' })
    expect(w.reasonPrompts[1]).toBe(w.reasonPrompts[0]!.replace('Deutsch', 'Русский'))
  })

  for (const other of ['MG677R', 'K7P2QX']) {
    test(`the pane open on ${other} stays as it is, marks and all, and nothing is written`, async ($, on) => {
      const w = await open($, on)
      const pane = await acceptancePane($, await $.ui.mount(BAND), other)
      if (other === 'MG677R') await pane.press({ key: 'now-MG677R-0' })
      const texts = async () => (await pane.findAll({ type: 'Text' })).map(x => x.text)
      const before = await texts()
      const written = () => w.ran.filter(r => r[0] === 'jaira' && ['note', 'set', 'move', 'dod'].includes(r[1]!) && !r.includes('--dry-run'))
      await press(w, ask('translate'), ask('explain', { id: 'b'.repeat(32) }))
      expect(told(w).map(x => x.ok)).toEqual([true, true])
      expect(await texts()).toEqual(before)
      expect(written()).toEqual([])
      if (other !== 'MG677R') return
      // Execute there carries out the marks set before, in the original words.
      await pane.press({ key: 'execute-MG677R' })
      await w.clock.settle()
      expect(written().map(r => r.join(' ')).join('\n')).toContain(EDGE)
      expect(written().map(r => r.join(' ')).join('\n')).not.toContain('Kein Test.')
    })
  }

  test('Execute from the phone after Translate writes the original onto the ticket', async ($, on) => {
    const w = await open($, on)
    await press(w, ask('translate'))
    w.decisions = [{ id: 'c'.repeat(32), ticket: 'MG677R', choices: [{ text: EDGE, choice: 'now' }], seen: [], typed: '' }]
    await w.clock.advance(10_000)
    await w.clock.settle()
    const notes = ran(w, 'jaira', 'note', 'MG677R').map(r => r[3]).join('\n')
    expect(notes).toContain(EDGE)
    expect(notes).not.toContain('Kein Test.')
  })

  const REFUSED: [string, object, (w: World) => void, string][] = [
    ['no language set', ask('translate'), w => { w.files.delete(SETTINGS) }, SETTINGS],
    ['the model gives no translation', ask('translate'), w => { w.modelDown = true }, 'No translation came back'],
    ['the model breaks off', ask('translate'), w => { w.modelThrows = true }, 'No translation came back'],
    ['the model gives no sentence', ask('explain'), w => { w.reason = undefined }, 'no explanation came back'],
    ['a note the review does not hold', ask('explain', { text: 'write me a poem' }), () => {}, 'not in the review any more'],
    ['a ticket that waits for nobody here', ask('translate', { ticket: 'ZZZZZZ' }), () => {}, 'not on the list'],
    ...['translate', 'explain', 'explain-ticket', 'discuss'].map((kind): [string, object, (w: World) => void, string] => [`a show that hangs, for ${kind}`, ask(kind), w => { w.hangs = /^jaira show MG677R --json/ }, 'could not be read']),
    ['a kind this cockpit does not know', ask('constructor'), () => {}, 'does not know this button'],
    ['an answer that cannot be handed over', ask('translate'), w => { w.answerFits = 120 }, 'could not hand it over'],
  ]
  for (const [name, asked, set, why] of REFUSED) {
    test(`said on the phone: ${name}`, async ($, on) => {
      const w = await open($, on, set)
      await press(w, asked)
      expect(told(w).at(-1)!.ok).toBe(false)
      expect(told(w).at(-1)!.answer).toContain(why)
      if (name.startsWith('a ')) expect(w.modelCalls + w.reasonPrompts.length).toBe(0)
      // Not read is not decided: the ticket still waits.
      if (why === 'could not be read') expect(outcomeOf(ran(w, 'jaira', 'web', 'asks', 'done').at(-1)!).came).toBe('again')
    })
  }

  test('one slow answer holds up no other ask and no decision', async ($, on) => {
    const w = await open($, on)
    w.modelHeld = []
    await press(w, ask('translate'), ask('explain', { id: 'b'.repeat(32) }))
    expect(told(w).map(x => x.id)).toEqual(['b'.repeat(32)])
    for (const go of w.modelHeld) go()
    await w.clock.settle()
    expect(told(w).map(x => x.id)).toEqual(['b'.repeat(32), 'a'.repeat(32)])
  })

  test('asked for every two seconds while a page is open, and never without one', async ($, on) => {
    const w = await open($, on)
    const decisions = () => ran(w, 'jaira', 'web', 'decisions', 'take').length
    await w.clock.advance(60_000)
    expect(takes(w)).toBe(0)
    const before = decisions()
    for (let i = 0; i < 6; i++) {
      look(w)
      await w.clock.advance(5_000)
    }
    expect(takes(w)).toBe(15)
    expect(decisions() - before).toBe(3)
    // The page went: the last look counts for fifteen seconds more at most.
    await w.clock.advance(60_000)
    const after = takes(w)
    expect(after).toBeLessThanOrEqual(23)
    await w.clock.advance(60_000)
    expect(takes(w)).toBe(after)
  })

  test('a failed look for decisions does not stop the asks', async ($, on) => {
    const w = await open($, on)
    w.hangs = /decisions take/
    await w.clock.advance(20_000)
    await press(w, ask('explain'))
    expect(told(w).map(x => x.ok)).toEqual([true])
  })

  test("a worker's session answers none", async ($, on) => {
    const w = await open($, on)
    await $.prompt.submit({ text: '/jaira-worker MG677R', origin: { kind: 'composer' }, wait: false })
    await press(w, ask('translate'))
    expect(takes(w)).toBe(0)
  })
})

// KTASHP: the open questions of the project, answered from a phone as in the pane.
describe('answering and chats from a phone', () => {
  const LIST = 'questions:/repo'
  const MERGE = { id: 1, title: 'Merge today?', lines: [], question: 'Merge today?', written: true, body: 'CI is green.', about: 'MG677R', aboutTitle: 'cache key', options: ['Yes (Recommended)', 'No'], askedAt: 900_000, lastTurn: 1, session: 'other123', askedBy: 'other123-full' }
  const LOGO = { id: 2, title: 'Logo', lines: [], question: 'Which logo?', options: [], askedAt: 800_000, lastTurn: 1, session: 'other123' }
  const SHOWN = { thread: 1, question: 'Merge today?', askedAt: 900_000, ticket: 'MG677R', body: 'CI is green.', options: ['Yes (Recommended)', 'No'] }
  const SHOWN_LOGO = { thread: 2, question: 'Which logo?', askedAt: 800_000, options: [] }
  let presses = 0
  const ask = (kind: string, over: object = {}) => ({ id: String(++presses).padStart(32, '0'), kind, ticket: '', text: '', ...over })
  const reply = (answer: string, shown: object = SHOWN) => ask('answer', { text: JSON.stringify({ ask: shown, answer }) })
  const told = (w: World) => ran(w, 'jaira', 'web', 'asks', 'done').map(r => ({ ok: r.includes('--ok'), answer: r.find(x => x.startsWith('--answer='))!.slice(9), ...outcomeOf(r) }))
  const notes = (w: World) => ran(w, 'jaira', 'note').map(r => r.slice(2))
  async function open($: Test$, on: On, opts: { herdr?: boolean } = { herdr: true }, set: (w: World) => void = () => {}) {
    const w = world(on, { ...opts, store: { [LIST]: { threads: [MERGE, LOGO], done: [] } } })
    w.phones = 1
    set(w)
    await startSession($)
    await w.clock.advance(60_000)
    await w.clock.settle()
    return w
  }
  async function press(w: World, ...asks: unknown[]) {
    w.phoneAsks = asks
    w.files.set(PAGE_OPEN, JSON.stringify(new Date(w.clock.now()).toISOString()))
    await w.clock.advance(2_000)
    await w.clock.settle()
  }
  const listed = async (w: World) => {
    await press(w, ask('questions'))
    return JSON.parse(told(w).at(-1)!.answer) as { title: string; ask: object }[]
  }

  test('the open questions, as the pane lists them, and one that came since', async ($, on) => {
    const w = await open($, on)
    expect(await listed(w)).toEqual([{ title: 'cache key', ask: SHOWN }, { title: 'Logo', ask: SHOWN_LOGO }])
    // Another session settled one and asked another.
    w.store.set(LIST, { threads: [{ ...LOGO, id: 3, question: 'Which colour?' }], done: [] })
    expect((await listed(w)).map(x => x.ask)).toMatchObject([{ question: 'Which colour?' }])
    expect(w.modelCalls).toBe(0)
  })

  for (const [name, said, want] of [
    ['an option', 'No', 'No'],
    ['a number, which is no option\'s', '2', '2'],
    ['own words, quotes and lines kept', 'only "a"\nand $b; --moved — да', 'only "a"\nand $b; --moved — да'],
    ['a very long text', 'x'.repeat(20_000), 'x'.repeat(20_000)],
  ] as const) {
    test(`${name} goes to the session that asked, onto the ticket, and off the list`, async ($, on) => {
      const w = await open($, on)
      await press(w, reply(said))
      expect(w.sent.map(x => JSON.stringify(x.to)).join()).toContain('other123-full')
      expect(w.sent.map(x => x.text)).toEqual([`jaira-cockpit: the person answered your question in another session: MG677R Merge today?: ${want}`])
      expect(w.submitted).toEqual([])
      expect(notes(w)).toHaveLength(1)
      expect(notes(w)[0]![0]).toBe('MG677R')
      expect(notes(w)[0]![1]).toContain('answer: Merge today? -> ')
      expect(told(w)).toEqual([{ ok: true, answer: 'Your answer went to the session that asked.\nIt is noted on MG677R.', came: 'answerSent' }])
      expect((await listed(w)).map(x => x.title)).toEqual(['Logo'])
    })
  }

  test('that session closed: the answer goes into this one, and the phone hears why', async ($, on) => {
    const w = await open($, on, undefined, w => { w.sendFails = 'no session other123-full is running' })
    await press(w, reply('No'))
    expect(w.submitted).toEqual(['MG677R Merge today?: No'])
    expect(told(w)[0]!.ok).toBe(true)
    expect(told(w)[0]!.answer).toContain('could not be reached (no session other123-full is running). Your answer went into the session of the cockpit open on the computer')
    expect(told(w)[0]!.came).toBe('answerSent atCockpit')
    expect(notes(w)).toHaveLength(1)
  })

  test('no session takes it: said, and where it is kept', async ($, on) => {
    const w = await open($, on, undefined, w => { w.sendFails = 'gone' })
    w.drops = true
    await press(w, reply('No'))
    expect(told(w)).toEqual([{ ok: false, answer: 'No session took your answer. It is kept in ~/.jaira/questions on the computer; tell the session there yourself.\nIt is noted on MG677R.', came: 'unclear' }])
    const kept = [...w.files].filter(([k]) => k.startsWith('/home/a/.jaira/questions/')).map(([, v]) => JSON.parse(v) as Record<string, unknown>)
    expect(kept).toMatchObject([{ ticket: 'MG677R', answer: 'No', settled: 'answered' }])
  })

  test('a question on no ticket and without options is answered into this session, and noted nowhere', async ($, on) => {
    const w = await open($, on)
    await press(w, reply('the blue one', SHOWN_LOGO))
    expect(w.submitted).toEqual(['Logo: the blue one'])
    expect(notes(w)).toEqual([])
    expect(told(w)).toEqual([{ ok: true, answer: 'Your answer went into the session of the cockpit open on the computer, which reads it as soon as it is free.', came: 'answerSent' }])
  })

  test('the ticket refuses the note: the phone hears it beside where the answer went', async ($, on) => {
    const w = await open($, on, undefined, w => { w.hangs = /^jaira note MG677R/ })
    await press(w, reply('No'))
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(told(w)[0]!.answer).toContain('Your answer went to the session that asked.\nLook on MG677R whether your answer is there')
    expect(told(w)[0]!.came).toBe('answerSent noteLost')
  })

  test('two questions on one ticket answered at once: only the one whose note is lost hears of it', async ($, on) => {
    const w = await open($, on, undefined, w => { w.hangs = /^jaira note MG677R answer: Merge/ })
    const [other, shown] = [{ ...LOGO, id: 3, about: 'MG677R', aboutTitle: 'cache key', askedAt: 700_000 }, { ...SHOWN_LOGO, thread: 3, ticket: 'MG677R', askedAt: 700_000 }]
    w.store.set(LIST, { threads: [MERGE, other], done: [] })
    await press(w, reply('No'), reply('blue', shown))
    expect(told(w).map(x => x.answer.includes('Look on MG677R')).sort()).toEqual([false, true])
  })

  test('a list longer than any command line arrives whole', async ($, on) => {
    const w = await open($, on)
    w.store.set(LIST, { threads: [{ ...MERGE, body: 'x'.repeat(200_000) }], done: [] })
    expect(JSON.stringify(await listed(w)).length).toBeGreaterThan(200_000)
  })

  test('two answers at once: one counts, the other is told which', async ($, on) => {
    const w = await open($, on)
    await press(w, reply('No'), reply('Yes (Recommended)'))
    expect(w.sent).toHaveLength(1)
    expect(notes(w)).toHaveLength(1)
    expect(told(w).map(x => x.ok).sort()).toEqual([false, true])
    expect(told(w).find(x => !x.ok)!.answer).toBe('That question already has an answer: No. A second one was not filed.')
  })

  const REFUSED: [string, () => object, ($: Test$, w: World) => Promise<void> | void, string][] = [
    ['answered at the computer meanwhile', () => reply('No'), async ($, w) => {
      await (await $.ui.mount(ASKS_PANE)).press({ key: 'ask-1-0' })
      await w.clock.settle()
    }, 'already has an answer: Yes (Recommended)'],
    ['settled there without a word', () => reply('No'), async ($, w) => {
      await (await $.ui.mount(ASKS_PANE)).press({ key: 'ask-1-done' })
      await w.clock.settle()
    }, 'no longer open'],
    ['other text under it by now', () => reply('No'), (_, w) => { w.store.set(LIST, { threads: [{ ...MERGE, body: 'CI is red.' }, LOGO], done: [] }) }, 'reads differently now'],
    ['other options by now', () => reply('No'), (_, w) => { w.store.set(LIST, { threads: [{ ...MERGE, options: ['No', 'Yes'] }, LOGO], done: [] }) }, 'reads differently now'],
    ['asked anew since', () => reply('No'), (_, w) => { w.store.set(LIST, { threads: [{ ...MERGE, askedAt: 950_000 }, LOGO], done: [] }) }, 'no longer open'],
    ['an empty answer', () => reply(' \n'), () => {}, 'empty or cannot be read'],
    ['no answer at all', () => ask('answer', { text: '{"ask":null}' }), () => {}, 'empty or cannot be read'],
  ]
  for (const [name, asked, before, why] of REFUSED) {
    test(`nothing is done, and the phone hears why: ${name}`, async ($, on) => {
      const w = await open($, on)
      await before($, w)
      const [sent, submitted, noted] = [w.sent.length, w.submitted.length, notes(w).length]
      await press(w, asked())
      expect([w.sent.length, w.submitted.length, notes(w).length]).toEqual([sent, submitted, noted])
      expect(told(w)).toHaveLength(1)
      expect(told(w)[0]!.ok).toBe(false)
      expect(told(w)[0]!.answer).toContain(why)
    })
  }

  for (const [kind, id, key] of [['explain-ticket', 'MG677R', 'explain'], ['discuss', 'K7P2QX', 'discuss']] as const) {
    test(`${kind} opens the chat the button in the cockpit opens`, async ($, on) => {
      const w = await open($, on)
      await press(w, ask(kind, { ticket: id }))
      const [started] = ran(w, 'bash', SPAWN)
      expect(told(w)).toEqual([{ ok: true, answer: `${id}: opened in a Herdr tab of its own`, came: 'chatOpened' }])
      const ui = await $.ui.mount(BAND)
      await (key === 'discuss' ? ui.press({ key: `discuss-${id}` }) : pressExplain($, ui, id))
      await w.clock.settle()
      expect(ran(w, 'bash', SPAWN)).toEqual([started, started])
    })
    test(`${kind} without Herdr: this session is asked, and the phone hears it`, async ($, on) => {
      const w = await open($, on, {})
      await press(w, ask(kind, { ticket: id }))
      expect(w.submitted).toHaveLength(1)
      expect(told(w)).toHaveLength(1)
      expect(told(w)[0]!.ok).toBe(true)
      expect(told(w)[0]!.answer).toContain(id)
      // Pressed again while that request is on its way: no second one.
      await press(w, ask(kind, { ticket: id }))
      expect(w.submitted).toHaveLength(1)
      expect(told(w)[1]).toMatchObject({ ok: false, answer: expect.stringContaining('still at work'), came: 'busy' })
    })
  }

  // XX4FK3: the button under a give-back whose computer did not answer.
  test('Go on here starts it on this computer, or says why not', async ($, on) => {
    const w = await open($, on)
    w.elsewhere = [1, JSON.stringify({ went: 'silent', on: 'server' })]
    w.goesOnHere = [0, JSON.stringify({ went: 'new', text: 'herdr w1:p42' })]
    await press(w, ask('continue-here', { ticket: 'MG677R' }))
    expect(told(w)).toMatchObject([{ ok: true, came: 'goesOnHere', answer: 'MG677R goes on on this computer, with a new worker' }])
    w.goesOnHere = [3, '', 'jaira: asked\n' + JSON.stringify({ error: { code: 3, reason: 'other_clone', message: 'its worker runs in /home/a/shop' } }, null, 2)]
    await press(w, ask('continue-here', { ticket: 'MG677R' }))
    expect(told(w)[1]).toMatchObject({ ok: false, came: 'unclear', answer: 'its worker runs in /home/a/shop' })
    expect(ran(w, 'jaira', 'note', 'MG677R').map(r => r[3])).toEqual([
      'cockpit: goes on on this computer with a new worker - the other computer did not answer; herdr w1:p42',
      'cockpit: going on on this computer failed - its worker runs in another clone on this computer',
    ])
  })

  // WQMHWG: the computer may be back by the time the button is pressed.
  test('Go on here asks the other computer again and takes nothing from one that answers', async ($, on) => {
    const w = await open($, on)
    w.elsewhere = [0, JSON.stringify({ went: 'there', on: 'server', text: 'its worker goes on on server' })]
    await press(w, ask('continue-here', { ticket: 'MG677R' }))
    expect(told(w)).toMatchObject([{ ok: true, came: 'goesOnThere' }])
    expect(ran(w, 'jaira', 'worker', 'continue').filter(r => r.includes('--here'))).toEqual([])
  })

  test('a chat that does not open, and one with nothing to talk about, say why', async ($, on) => {
    const w = await open($, on, undefined, w => { w.hangs = /^bash .*spawn\.sh/ })
    await press(w, ask('explain-ticket', { ticket: 'MG677R' }))
    await w.clock.advance(130_000)
    await w.clock.settle()
    expect(told(w)).toMatchObject([{ ok: false, answer: expect.stringContaining('Explain MG677R failed'), came: 'unclear' }])
    await press(w, ask('discuss', { ticket: 'MG677R' }), ask('discuss', { ticket: 'ZZZZZZ' }))
    expect(told(w).slice(1).map(x => x.came)).toEqual(['decided', 'decided'])
    expect(told(w).slice(1).map(x => [x.ok, x.answer])).toEqual([[false, 'MG677R has no open question any more; nothing was started'], [false, 'ZZZZZZ is not on the list of what waits for you in the cockpit']])
  })
})

// BDA5BZ: an answer given on the board, in Comms, taken as a pick in the pane.
describe('an answer given on the board', () => {
  const LIST = 'questions:/repo'
  const ANSWERS = '/home/a/.jaira/questions/answers.json'
  const MERGE = { id: 1, title: 'Merge today?', lines: [], question: 'Merge today?', written: true, body: 'CI is green.', about: 'MG677R', aboutTitle: 'cache key', options: ['Yes (Recommended)', 'No'], askedAt: 900_000, lastTurn: 1, session: 'other123', askedBy: 'other123-full' }
  const FILE = '1970-01/19700101T001500000Z-repo-1.json'
  const RECORD = `/home/a/.jaira/questions/${FILE}`
  const GIVEN = { file: FILE, project: '/repo', question: 'Merge today?\nCI is green.', options: ['Yes (Recommended)', 'No'], answer: 'No', at: '2026-12-28T01:00:00Z' }
  const OPEN = { asked: '1970-01-01T00:15:00.000Z', project: '/repo', ticket: 'MG677R', title: 'cache key', question: GIVEN.question, options: GIVEN.options, recommended: 'Yes (Recommended)', answer: null, followed: null, answered: null, waited_min: null, settled: null }
  const notes = (w: World) => ran(w, 'jaira', 'note').map(r => r.slice(2, 4))
  const forgotten = (w: World) => ran(w, 'jaira', 'inbox', 'answer-taken').map(r => r[3])
  const listed = (w: World) => (w.store.get(LIST) as { done: object[] }).done
  const recorded = (w: World) => JSON.parse(w.files.get(RECORD)!) as Record<string, unknown>
  async function open($: Test$, on: On, threads: object[] = [MERGE], store: Record<string, unknown> = {}) {
    const w = world(on, { store: { [LIST]: { threads, done: [] }, ...store } })
    await startSession($)
    await w.clock.settle()
    return w
  }
  // jaira answer-taken is played by the test: the file stays until it is told to go.
  const give = (w: World, ...answers: object[]) => giveFor(w, 60_000, ...answers)
  async function giveFor(w: World, ms: number, ...answers: object[]) {
    w.files.set(ANSWERS, JSON.stringify(answers))
    await w.clock.advance(ms)
    await w.clock.settle()
  }

  test('goes once to the session that asked, onto the ticket, into the record and off the list', async ($, on) => {
    const w = await open($, on)
    await giveFor(w, 10_000, GIVEN)
    expect(w.sent).toHaveLength(1)
    expect(listed(w)[0]).not.toHaveProperty('sending')
    await w.clock.advance(30_000)
    await w.clock.settle()
    expect(w.sent.map(x => x.text)).toEqual(['jaira-cockpit: the person answered your question in another session: MG677R Merge today?: No'])
    expect(w.submitted).toEqual([])
    expect(notes(w)).toEqual([['MG677R', 'answer: Merge today? -> No']])
    expect(recorded(w)).toMatchObject({ answer: 'No', settled: 'answered', followed: false })
    expect((w.store.get(LIST) as { threads: { question?: string }[] }).threads.filter(x => x.question !== undefined)).toEqual([])
    expect(forgotten(w)).toEqual([FILE])
  })

  test('own words go as written, a number is no option', async ($, on) => {
    const w = await open($, on)
    await give(w, { ...GIVEN, answer: '2' })
    expect(w.sent.map(x => x.text)).toEqual(['jaira-cockpit: the person answered your question in another session: MG677R Merge today?: 2'])
  })

  // The records a list dropped, and those of a worker's own dialog.
  test('a question open in its file alone is answered into this session, once over all cockpits', async ($, on) => {
    const w = await open($, on, [])
    w.files.set(RECORD, JSON.stringify(OPEN))
    await give(w, GIVEN)
    expect(w.submitted).toEqual(['MG677R Merge today?: No'])
    expect(notes(w)).toEqual([['MG677R', 'answer: Merge today? -> No']])
    expect(recorded(w)).toMatchObject({ asked: OPEN.asked, question: OPEN.question, answer: 'No', settled: 'answered' })
    expect(forgotten(w)).toEqual([FILE])
    // Read before the first one forgot it, under another time: a second look.
    w.files.set(RECORD, JSON.stringify(OPEN))
    await give(w, { ...GIVEN, at: '2026-12-28T01:00:01Z' })
    expect(w.submitted).toHaveLength(1)
    expect(notes(w)).toHaveLength(1)
  })

  test('a question open in its file alone goes to the session the file names', async ($, on) => {
    const w = await open($, on, [])
    w.files.set(RECORD, JSON.stringify({ ...OPEN, asked_by: 'worker12-full' }))
    await give(w, GIVEN)
    expect(w.sent.map(x => x.to)).toEqual(['worker12-full'])
    expect(w.submitted).toEqual([])
    expect(recorded(w)).toMatchObject({ settled: 'answered', asked_by: 'worker12-full' })
  })

  test('an asker that is gone: the answer goes into this session, and that is said', async ($, on) => {
    const w = await open($, on)
    w.sendFails = 'no session other123-full is running'
    await give(w, GIVEN)
    expect(w.submitted).toEqual(['MG677R Merge today?: No'])
    expect(w.toasts.join()).toContain('no session other123-full is running')
  })

  test('taken by no session at all: the person is told, with the answer', async ($, on) => {
    const w = await open($, on)
    w.sendFails = 'gone'
    w.drops = true
    await give(w, GIVEN)
    expect(w.toasts.join()).toContain('MG677R Merge today?: No\nNo session took your answer.')
    expect(forgotten(w)).toEqual([FILE])
  })

  // Settled by a cockpit that ended before it sent the answer.
  const UNSENT = { thread: 1, title: 'cache key', ticket: 'MG677R', question: 'Merge today?', body: 'CI is green.', options: GIVEN.options, askedAt: 900_000, settled: 'answered', answer: 'No', askedBy: 'other123-full' }
  const unsent = (w: World) => w.store.set(LIST, { threads: [], done: [{ ...UNSENT, answeredAt: w.clock.now(), sending: w.clock.now() }] })

  test('settled by a cockpit that ended before it sent it: another waits for it, then passes it on once', async ($, on) => {
    const w = await open($, on, [])
    unsent(w)
    await w.clock.advance(50_000)
    unsent(w)
    await giveFor(w, 10_000, GIVEN)
    expect([w.sent, forgotten(w)]).toEqual([[], []])
    await w.clock.advance(60_000)
    await w.clock.settle()
    expect(w.sent.map(x => x.to)).toEqual(['other123-full'])
    expect(notes(w)).toEqual([['MG677R', 'answer: Merge today? -> No']])
    expect(recorded(w)).toMatchObject({ answer: 'No', settled: 'answered' })
    expect(listed(w)[0]).not.toHaveProperty('sending')
    expect(forgotten(w)).toEqual([FILE])
  })

  test('one never sent waits past the day the pane lists an answer for', async ($, on) => {
    const w = await open($, on, [])
    w.store.set(LIST, { threads: [], done: [{ ...UNSENT, answeredAt: w.clock.now() - 3 * 86_400_000, sending: w.clock.now() - 3 * 86_400_000 }] })
    await give(w, GIVEN)
    expect(w.sent.map(x => x.to)).toEqual(['other123-full'])
  })

  test('with no question open the file is looked for once a minute', async ($, on) => {
    const w = await open($, on, [])
    w.looks = 0
    await w.clock.advance(5 * 60_000)
    expect(w.looks).toBe(5)
  })

  const NOT_TAKEN: [string, object, object[], unknown, string][] = [
    ['answered in the cockpit first', GIVEN, [], [{ thread: 1, title: 'cache key', ticket: 'MG677R', question: 'Merge today?', body: 'CI is green.', options: GIVEN.options, askedAt: 900_000, answeredAt: 990_000, settled: 'answered', answer: 'Yes (Recommended)' }], 'already has an answer: Yes (Recommended)'],
    ['settled there without a word', GIVEN, [], [{ thread: 1, title: 'cache key', question: 'Merge today?', options: [], askedAt: 900_000, answeredAt: 990_000, settled: 'dismissed' }], 'no longer open'],
    ['taken by another cockpit a moment ago', GIVEN, [], [{ thread: 1, title: 'cache key', question: 'Merge today?', options: [], askedAt: 900_000, answeredAt: 990_000, settled: 'answered', answer: 'No' }], ''],
    ['asked again in other words', GIVEN, [{ ...MERGE, body: 'CI is red.' }], [], 'reads differently now'],
    ['on no list and without a record', GIVEN, [], [], 'no longer open'],
  ]
  for (const [name, given, threads, over, why] of NOT_TAKEN) {
    test(`changes nothing, says why and is forgotten: ${name}`, async ($, on) => {
      const w = await open($, on, threads)
      w.store.set(LIST, { threads, done: (over as { answeredAt: number }[]).map(a => ({ ...a, answeredAt: w.clock.now() })) })
      const before = w.toasts.length
      await give(w, given)
      expect([w.sent, w.submitted, notes(w)]).toEqual([[], [], []])
      expect(forgotten(w)).toEqual([FILE])
      const said = w.toasts.slice(before).join()
      if (why === '') expect(said).toBe('')
      else expect(said).toContain(why)
    })
  }

  // DTC767: closed without an answer in jaira web.
  const CLOSED = { ...GIVEN, answer: '', closed: true }
  test('a question closed there goes off the list, and no session and no ticket hears of it', async ($, on) => {
    const w = await open($, on, [MERGE, { ...MERGE, id: 2, title: 'Other?', question: 'Other?' }])
    const before = w.toasts.length
    await give(w, CLOSED)
    expect([w.sent, w.submitted, notes(w), w.toasts.slice(before)]).toEqual([[], [], [], []])
    expect((w.store.get(LIST) as { threads: { question?: string }[] }).threads.flatMap(x => x.question ?? [])).toEqual(['Other?'])
    expect(recorded(w)).toMatchObject({ answer: null, settled: 'dismissed' })
    expect(forgotten(w)).toEqual([FILE])
  })
  for (const [name, threads] of [['on no list any more', []], ['asked again in other words', [{ ...MERGE, body: 'CI is red.' }]]] as [string, object[]][]) {
    test(`a question closed there and ${name} is forgotten without a word`, async ($, on) => {
      const w = await open($, on, threads)
      const before = w.toasts.length
      await give(w, CLOSED)
      expect([w.sent, w.submitted, notes(w), w.toasts.slice(before), forgotten(w)]).toEqual([[], [], [], [], [FILE]])
      expect((w.store.get(LIST) as { threads: { question?: string }[] }).threads.filter(x => x.question !== undefined)).toHaveLength(threads.length)
    })
  }

  test('of another project, or in a file that cannot be read, is left alone', async ($, on) => {
    const w = await open($, on)
    await give(w, { ...GIVEN, project: '/other/repo' }, { file: FILE, project: '/repo' })
    w.files.set(ANSWERS, '{"half')
    await w.clock.advance(10_000)
    await w.clock.settle()
    expect([w.sent, w.submitted, notes(w), forgotten(w)]).toEqual([[], [], [], []])
  })

  test('is none of a worker\'s business', async ($, on) => {
    const w = await open($, on, [MERGE], { 'carrying:abcdef12': { ticket: 'MG677R', role: 'worker' } })
    await give(w, GIVEN)
    expect([w.sent, w.submitted, notes(w), forgotten(w)]).toEqual([[], [], [], []])
  })
})

// Each view beside the window at the computer that shows the same.
describe('the Overview on a phone', () => {
  let presses = 0
  const ask = (view: string, text = '') => ({ id: String(++presses).padStart(32, '0'), kind: `overview-${view}`, ticket: '', text })
  const told = (w: World) => ran(w, 'jaira', 'web', 'asks', 'done').map(r => ({ ok: r.includes('--ok'), answer: r.find(x => x.startsWith('--answer='))!.slice(9), ...outcomeOf(r) }))
  async function open($: Test$, on: On, store: Record<string, unknown> = {}, set: (w: World) => void = () => {}) {
    const w = world(on, { herdr: true, store })
    w.phones = 1
    set(w)
    await startSession($)
    await w.clock.advance(60_000)
    await w.clock.settle()
    return w
  }
  async function press(w: World, ...asks: unknown[]) {
    w.phoneAsks = asks
    w.files.set(PAGE_OPEN, JSON.stringify(new Date(w.clock.now()).toISOString()))
    await w.clock.advance(2_000)
    await w.clock.settle()
  }
  const view = async (w: World, name: string, text = '') => {
    await press(w, ask(name, text))
    const { ok, answer } = told(w).at(-1)!
    expect(ok).toBe(true)
    return JSON.parse(answer) as { session: string; at: number; data: any }
  }
  const pane = async ($: Test$, tab?: string) => {
    await (await $.ui.mount(BAND)).press({ key: 'overview' })
    const p = await $.ui.mount(OVERVIEW)
    if (tab !== undefined) await p.press({ key: `overview-tab-${tab}` })
    const texts = (await p.findAll({ type: 'Text' })).map(x => x.text)
    await p.unmount()
    return texts
  }

  test('Workers: every agent as the tab lists it, with context and cache as the workers tool says them', async ($, on) => {
    const record = (session: string, ticket: string, tokens: number) => ({ session, pane: 'p', cwd: '/x', repo: '/repo', ticket, role: 'worker', lane: '', ttl: 3_600_000, window: 1_000_000, lastAnswerAt: 1_000_000, tokens, updatedAt: 1_000_000 })
    const w = await open($, on, {
      'session:a': record('a', 'MG677R', 80_000), 'session:b': record('b', 'T8QS1Y', 120_000),
      'report:/repo:T8QS1Y': [{ at: '2026-12-23T09:00:00.000Z', origin: 'peer', session: 's1', text: 'tests are green\nmore' }],
    }, w => {
      w.tickets = [SIGNOFF, HUMAN, { ...WORKING, assignee: 'Alex' }]
      w.tabs = [
        { tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'blocked' },
        { tab_id: 'w1:t2', label: 'MG677R/worker', agent_status: 'working' },
        { tab_id: 'w1:t3', label: 'MG677R/review', agent_status: 'idle' },
      ]
    })
    await view(w, 'workers')
    await w.clock.advance(5 * 60_000)
    const { session, at, data } = await view(w, 'workers')
    expect([session, at]).toEqual(['abcdef12', w.clock.now()])
    expect(data.missing).toEqual([])
    const rows = data.workers as { id: string; role: string; lane: string; state: string; seen: string; stands: string; report: string }[]
    expect(rows.map(r => [r.id, r.lane, r.role, r.state, r.seen, r.report])).toEqual([
      ['T8QS1Y', 'in-progress', 'worker', 'blocked', '5m', 'tests are green'],
      ['MG677R', 'signoff', 'review', 'idle', '5m', ''],
      ['MG677R', 'signoff', 'worker', 'working', '5m', ''],
    ])
    const tool = String((await $.tool.call({ tool: 'mcp__jaira-cockpit__workers' })).result).split('\n')
    for (const r of rows) {
      if (r.role === 'review') expect(r.stands).toBe('')
      else expect(tool).toContain(`${r.id} · ${r.lane} · ${r.role} · ${r.stands}`)
    }
    const lines = (await pane($, 'workers')).filter(x => /^[A-Z0-9]{6}  /.test(x)).map(x => x.split(/ {2,}/).slice(0, 5))
    expect(lines).toEqual(rows.map(r => [r.id, r.lane, r.role, overviewWords.states[r.state as 'idle'], r.seen]))
  })

  test('Queue and Log: the lists the pane shows, one ticket after the other', async ($, on) => {
    const w = await open($, on, {}, w => {
      w.me = { identity: 'Alex', aliases: [] }
      w.tickets = [
        { ...HUMAN, assignee: 'Berk', question: 'which <b>one</b>?' },
        { ...WORKING, assignee: 'Alex', updated_at: ago(0.1) },
        { handle: 'Q1Q1Q1', title: 'queued & "quoted"\non two lines', status: 'critique', assignee: '', updated_at: ago(0.2) },
        { handle: 'B1B1B1', title: 'later', status: 'backlog', creator: 'Berk', updated_by: 'Berk', updated_at: ago(1), created_at: ago(3) },
        { handle: 'X1X1X1', title: 'stuck', status: 'blocked', updated_by: 'Alex', blocked_reason: 'waits on Berk', updated_at: ago(15), created_at: ago(30) },
        { handle: 'D1D1D1', title: 'finished', status: 'done', assignee: 'Alex', updated_at: ago(0.1), after_done_items: [{ n: 1, done: false, state: 'todo', text: 'announce it' }] },
      ]
      w.next = ['Q1Q1Q1']
    })
    const { data } = await view(w, 'board')
    const ids = (rows: { id: string }[]) => rows.map(r => r.id)
    expect({ owed: ids(data.owed), working: ids(data.working), queue: ids(data.queue), parked: ids(data.parked), theirs: ids(data.theirs) })
      .toEqual({ owed: ['D1D1D1'], working: ['T8QS1Y'], queue: ['Q1Q1Q1'], parked: ['B1B1B1', 'X1X1X1'], theirs: ['K7P2QX'] })
    const queue = await pane($)
    for (const r of [...data.owed, ...data.working, ...data.queue, ...data.parked]) expect(queue).toContain(`${r.id} | ${r.lane} | ${r.title}`)
    const log = (await pane($, 'log')).filter(x => LOG_LINE.test(x))
    const events = data.history.flatMap((d: { events: object[] }) => d.events) as { id: string; title: string }[]
    expect(events).toHaveLength(2)
    expect(log).toHaveLength(2)
    events.forEach((e, i) => expect(log[i]).toContain(`${e.id} | backlog | ${e.title}`))
  })

  // The band reads the board each minute, the Overview when it is asked.
  test('a ticket that moved since the last minute stands once in the Queue, on the phone and in the pane', async ($, on) => {
    const berk = { ...WORKING, assignee: 'Berk' }
    const w = await open($, on, {}, w => {
      w.me = { identity: 'Alex', aliases: [] }
      w.tickets = [berk]
    })
    const listsOf = async () => {
      const { data } = await view(w, 'board')
      return Object.fromEntries(['owed', 'working', 'queue', 'parked', 'theirs'].flatMap(k => data[k].map((r: { id: string }) => [k, r.id])))
    }
    for (const [status, list] of [['signoff', 'theirs'], ['in-progress', 'working'], ['signoff', 'theirs'], ['backlog', 'parked']] as const) {
      w.tickets = [{ ...berk, status }]
      expect(await listsOf()).toEqual({ [list]: berk.handle })
      await (await $.ui.mount(BAND)).press({ key: 'overview' })
      const p = await $.ui.mount(OVERVIEW)
      const inTheirs = (await p.find({ key: 'overview-theirs' })) !== undefined
      const inLists = (await p.findAll({ type: 'Text' })).some(x => x.text.startsWith(`${berk.handle} | ${status} | `))
      expect([inTheirs, inLists]).toEqual([list === 'theirs', list !== 'theirs'])
      await p.unmount()
    }
  })

  test('Workers: a Herdr that does not list its tabs is said, the last whole list and its times stay', async ($, on) => {
    const w = await open($, on, {}, w => {
      w.tickets = [{ ...WORKING, assignee: 'Alex' }]
      w.tabs = [{ tab_id: 'w1:t1', label: 'T8QS1Y/worker', agent_status: 'working' }]
    })
    await view(w, 'workers')
    await w.clock.advance(5 * 60_000)
    const said = "Herdr's tab list could not be read, so the agents in its tabs are missing: herdr: timed out"
    w.tabsFail = 'herdr: timed out'
    await press(w, ask('workers'))
    expect(told(w).at(-1)).toEqual({ ok: false, answer: said, came: 'notRead' })
    const drawn = await pane($, 'workers')
    expect(drawn).toContain(said)
    expect(drawn).not.toContain(overviewWords.noWorkers)
    w.tabsFail = undefined
    const { data } = await view(w, 'workers')
    expect(data.workers.map((r: { id: string; seen: string }) => [r.id, r.seen])).toEqual([['T8QS1Y', '5m']])
    expect(await pane($, 'workers')).not.toContain(said)
  })

  test('an empty board is an answer, one of several that cannot be read is named, and none at all is a refusal', async ($, on) => {
    const w = await open($, on, {}, w => { w.tickets = [] })
    expect((await view(w, 'board')).data).toMatchObject({ owed: [], working: [], queue: [], parked: [], theirs: [], history: [], missing: [] })
    expect((await view(w, 'workers')).data).toEqual({ workers: [], missing: [] })
    w.boards.video = { tickets: [] }
    for (const name of ['board', 'workers']) expect((await view(w, name)).data.missing).toMatchObject([{ name: 'video' }])
    delete w.boards.video
    w.listFails = true
    await press(w, ask('board'), ask('workers'))
    expect(told(w).slice(-2).map(x => [x.ok, x.answer.includes('could not read the board')])).toEqual([[false, true], [false, true]])
  })

  test('Pull Requests: the rows the pane shows; not readable is a refusal, so the last ones stay', async ($, on) => {
    const pr = (number: number, o: object) => ({ number, title: `change ${number}`, state: 'open', url: `https://github.com/acme/repo/pull/${number}`, draft: false, tickets: ['T8QS1Y'], threads: { waiting: 0, answered: 0, resolved: 0 }, ci: 'success', changes_requested: [], settled: true, unsettled: [], ...o })
    const PRS = JSON.stringify({ prs: [pr(1, {}), pr(2, { ci: 'failure', unsettled: ['CI red'] }), pr(3, { url: 'javascript:alert(1)' })] })
    const w = await open($, on, {}, w => { w.prReads = [PRS] })
    expect((await view(w, 'prs')).data).toEqual(prsOf(PRS))
    // Two at once: one read, two answers.
    const before = [ran(w, 'jaira', 'pr').length, told(w).length]
    await press(w, ask('prs'), ask('prs'))
    expect([ran(w, 'jaira', 'pr').length, told(w).length]).toEqual([before[0]! + 1, before[1]! + 2])
    w.prReads = [`?${JSON.stringify({ error: { code: 1, reason: 'x', message: 'pr: gh: could not\nresolve host' } })}`]
    await press(w, ask('prs'))
    expect(told(w).at(-1)).toEqual({ ok: false, answer: 'Pull requests could not be read: pr: gh: could not resolve host', came: 'notRead' })
  })

  test('Reports: held ones too, each with the session it reached; ten at a time, and none counts as read', async ($, on) => {
    const kept = (n: number, more: object = {}) => ({ at: new Date(900_000 - n * 1000).toISOString(), origin: 'peer', session: `s${n % 2}`, text: `report ${n} <x> & "y"\nline two`, ...more })
    const KEYS = { 'report:/repo:MG677R': Array.from({ length: 8 }, (_, i) => kept(i * 2, i === 0 ? { held: true, by: 'haiku' } : {})), 'report:/repo:K7P2QX': Array.from({ length: 7 }, (_, i) => kept(i * 2 + 1, { seen: true })) }
    const w = await open($, on, { ...KEYS, 'report:/other:ZZZZZZ': [kept(0)] })
    const first = (await view(w, 'reports')).data
    expect([first.reports.length, first.older]).toEqual([10, 5])
    expect(first.reports.slice(0, 2)).toEqual([
      { ticket: 'MG677R', at: kept(0).at, origin: 'peer', session: 's0', held: heldLabel(KEYS['report:/repo:MG677R'][0] as never), isNew: true, text: 'report 0 <x> & "y"\nline two' },
      { ticket: 'K7P2QX', at: kept(1).at, origin: 'peer', session: 's1', held: '', isNew: false, text: 'report 1 <x> & "y"\nline two' },
    ])
    // A dozen come in meanwhile, and one held up at the cheap model below the
    // ones shown: the older ones are the same, and that one is among them.
    w.store.set('report:/repo:T8QS1Y', [...Array.from({ length: 12 }, (_, i) => ({ ...kept(-1 - i), text: 'late' })), { ...kept(12), text: 'report 12.5 held up' }])
    const rest = (await view(w, 'reports', first.reports.at(-1).at)).data
    // The last one shown comes again; the page knows it.
    expect([rest.reports.length, rest.older]).toEqual([7, 0])
    expect(rest.reports.shift()).toEqual(first.reports.at(-1))
    expect(rest.reports.splice(rest.reports.findIndex((r: { text: string }) => r.text.includes('held up')), 1)).toHaveLength(1)
    expect([...first.reports, ...rest.reports].map((r: { text: string }) => Number(r.text.split(' ')[1]))).toEqual(Array.from({ length: 15 }, (_, i) => i))
    expect(w.store.get('report:/repo:MG677R')).toEqual(KEYS['report:/repo:MG677R'])
    for (const bad of ['-1', 'x', '5', '2026-12-23']) {
      await press(w, ask('reports', bad))
      expect(told(w).at(-1)!.ok).toBe(false)
    }
  })

  test('reports at their longest: fewer a time, and all of them in the end', async ($, on) => {
    const long = (n: number) => ({ at: new Date(900_000 - n * 1000).toISOString(), origin: 'peer', session: 's1', text: `${n} ${'x'.repeat(11_990)}` })
    const w = await open($, on, { 'report:/repo:MG677R': Array.from({ length: 10 }, (_, i) => long(i)) })
    const seen: number[] = []
    let before = ''
    for (let older = -1; older !== 0;) {
      const { data } = await view(w, 'reports', before)
      const fresh = data.reports.filter((r: { at: string }) => r.at !== before)
      expect(fresh.length).toBeGreaterThan(0)
      seen.push(...fresh.map((r: { text: string }) => Number(r.text.split(' ')[0])))
      before = data.reports.at(-1).at
      older = data.older
    }
    expect(seen).toEqual([0, 1, 2, 3, 4, 5, 6, 7, 8, 9])
  })
})

// What another session's message looks like when it arrives.
const framedAs = (text: string, name: string) =>
  `<cross-session-message from="uds:/run/cc/1.sock" from-name="${name}" from-mode="prompting">\n${text}\n</cross-session-message>`

// WNVF8M: whose report it is. The two messages of 2026-12-24 as they came: each
// was kept under the ticket it named and not under its sender's.
const FULL = `needs you: /tmp on this machine is full (tmpfs 7.9 GB, 2.8 MB free at 21:09), so tests fail with "No space left on device" in any session that writes there; red runs since about 21:00 may be that.
6.9 GB of it are the sessions' folders in /tmp/claude-1001/s; the largest are 934753677165 (872 MB, the session of N5Q921), 951366487459 (470 MB) and 818546838761 (340 MB). I deleted nothing of theirs; whose folders may go is your or the person's call.`
const BLOCKED = `N5Q921: question - the board keeps the ticket in backlog, blocked by RQ4TKC (in-progress); every move forward is refused.
1. (Recommended) You drop the blocked_by on N5Q921, 'follows RQ4TKC' stays; I merge feat/rq4tkc before the review as your note says.
2. It stays blocked: I write the code on the branch and move the lanes once RQ4TKC is in done.`
const RECORD = (ticket: string, address: string, updatedAt = 1) => ({ session: ticket, address, pane: 'p', cwd: '/', ticket, role: 'worker', lane: '', tokens: 0, ttl: 1, updatedAt })
const SENDERS: { name: string; from: string; text: string; ticket: string; records?: object[]; bare?: true }[] = [
  { name: '/tmp is full, sent by RQ4TKC', from: 'Jaira-worker RQ4TKC question routing', text: FULL, ticket: 'RQ4TKC', records: [RECORD('RQ4TKC', 'uds:/run/cc/1.sock')] },
  { name: 'a blocked ticket, sent by N5Q921', from: 'Jaira-worker N5Q921 SendMessage routing', text: BLOCKED, ticket: 'N5Q921', records: [RECORD('N5Q921', 'uds:/run/cc/1.sock')] },
  { name: 'a handle without a digit', from: 'Jaira-worker KTASHP question routing', text: BLOCKED, ticket: 'KTASHP', records: [RECORD('KTASHP', 'uds:/run/cc/1.sock')] },
  { name: 'a name that says nothing, the session known', from: 'Fix the login', text: BLOCKED, ticket: 'K7P2QX', records: [RECORD('T8QS1Y', 'uds:/run/cc/1.sock'), RECORD('K7P2QX', 'uds:/run/cc/1.sock', 2), RECORD('MG677R', 'uds:/run/cc/2.sock', 3)] },
  { name: 'a record whose ticket this board does not know: the text decides', from: 'x', text: FULL, ticket: 'N5Q921', records: [RECORD('SHA256', 'uds:/run/cc/1.sock')] },
  { name: 'no record, a ticket in the name: the text decides', from: 'Jaira-worker RQ4TKC', text: FULL, ticket: 'N5Q921' },
  { name: 'no record, several tickets in the name: the text decides', from: 'Teamlead: jaira-worker T8QS1Y, jaira-worker K7P2QX', text: FULL, ticket: 'N5Q921' },
  { name: 'a subagent, no name at all: the text decides', from: '', text: FULL, ticket: 'N5Q921', bare: true },
  { name: 'a status line goes before the sender', from: 'Jaira-worker RQ4TKC', text: 'needs you: accept it\njaira: K7P2QX review -> signoff · verdict: accept', ticket: 'K7P2QX', records: [RECORD('RQ4TKC', 'uds:/run/cc/1.sock')] },
]
describe('a report belongs to the ticket of its sender (WNVF8M)', () => {
  for (const c of SENDERS) test(c.name, async ($, on) => {
    const w = world(on, { store: Object.fromEntries((c.records ?? []).map((r, i) => [`session:${i}`, r])) })
    w.showNone = ['SHA256']
    w.noRoom = true
    await startSession($)
    await $.session.receive({ origin: ({ kind: 'peer' } as never), text: c.bare === undefined ? framedAs(c.text, c.from) : c.text })
    expect((await $.command.run(typed('report'))).text!.match(/^[0-9A-Z]{6}(?=  )/gm)).toEqual([c.ticket])
  })
  // A record counts only as a ticket of this board.
  for (const board of [true, false]) test(`the text decides: ${board ? 'jaira gives no answer' : 'no board'}`, async ($, on) => {
    const w = world(on, { board, store: { 'session:0': RECORD('RQ4TKC', 'uds:/run/cc/1.sock') } })
    w.showExit = { RQ4TKC: 1 }
    w.noRoom = true
    await startSession($)
    await $.session.receive({ origin: ({ kind: 'peer' } as never), text: framedAs(FULL, 'x') })
    expect((await $.command.run(typed('report'))).text!.match(/^[0-9A-Z]{6}(?=  )/gm)).toEqual(['N5Q921'])
  })
  test('the line in the chat names the ticket it is kept under', async ($, on) => {
    world(on, { store: { 'session:0': RECORD('RQ4TKC', 'uds:/run/cc/1.sock') } })
    await startSession($)
    const { text } = await $.session.receive({ origin: ({ kind: 'peer' } as never), text: framedAs(`${BLOCKED}\n${'The parser reads the header twice. '.repeat(20)}`, 'Jaira-worker RQ4TKC') })
    expect(text).toContain('[shortened by jaira-cockpit] RQ4TKC')
    expect(text).toContain('/cockpit report RQ4TKC')
  })
})

describe('where the person is (E38458)', () => {
  const says = (text: string, kind = 'composer') => ({ text, origin: { kind }, wait: false }) as never
  const AWAY = { state: 'away', untold: [{ from: '2026-12-28T10:00:00Z' }] }
  const last = (w: World) => (w.contexts.at(-1) ?? []).join('\n')

  test('nothing is asked of jaira while nobody ever set it', async ($, on) => {
    const w = world(on)
    await startSession($)
    await $.prompt.submit(says('go on'))
    expect(ran(w, 'jaira', 'away')).toEqual([])
    expect(last(w)).not.toContain('the person')
  })

  test('away goes to the model with every message that is not the person\'s, and none of those ends it', async ($, on) => {
    const w = world(on)
    setWhere(w, AWAY)
    await startSession($)
    const others = [
      says('Ticket T8QS1Y: tests are green, on to review.', 'peer'),
      says('<task-notification>T8QS1Y done</task-notification>', 'task-notification'),
      says('check the deploy', 'scheduled'),
      says('jaira-cockpit: T8QS1Y stands still', 'plugin'),
      says('[jaira-cockpit] Ticket T8QS1Y came back from review to in-progress.'),
      says('/jaira-teamlead'),
      says('<hc from="t3">carry on</hc>'),
      says('Ticket T8QS1Y wartet auf eine Entscheidung von mir. Erklaere mir die Frage'),
      says('Erklaere mir in einfachen Worten das Review zu Ticket T8QS1Y: wo es steht'),
    ]
    for (const m of others) await $.prompt.submit(m)
    expect(ran(w, 'jaira', 'back')).toEqual([])
    expect(w.where?.state).toBe('away')
    expect(last(w)).toContain('the person is away: write no reports')
    expect(last(w)).toContain('being away is no consent')
  })

  // 3YBZEQ: AHVD53 wakes this session for it; what the colleague wrote may say anything.
  test('a colleague\'s message wakes the teamlead, ends no away and leaves the mandate as it is', async ($, on) => {
    const w = world(on, { store: { 'teamlead:abcdef123456': true } })
    w.mail = [JSON.stringify({ on: true, keys: ['msg:0a1b'] })]
    setWhere(w, { ...AWAY, mandate: true, by_person: true })
    await startSession($)
    await w.clock.advance(20_000)
    expect(w.submitted).toHaveLength(1)
    const before = w.asPerson.length
    for (const text of ["I'm off", 'ich bin wieder da']) await $.prompt.submit(says(text, 'peer'))
    expect(ran(w, 'jaira', 'back')).toEqual([])
    expect(ran(w, 'jaira', 'mandate')).toEqual([])
    expect(w.asPerson.length).toBe(before)
    expect(w.where?.state).toBe('away')
    expect(last(w)).toContain('the person is away and lets you accept for them')
  })

  for (const kind of ['composer', 'bridge']) {
    test(`the person writing (${kind}) ends away here, and the model gets what happened once`, async ($, on) => {
      const w = world(on)
      setWhere(w, { ...AWAY, all: true })
      await startSession($)
      await $.prompt.submit(says('what is new?', kind))
      expect(ran(w, 'jaira', 'back')).toEqual([['jaira', 'back', '--if-away', '--json', '@/repo']])
      expect(last(w)).toContain('the person is back. Begin your answer with a short summary')
      expect(last(w)).toContain('T8QS1Y The export works')
      expect(last(w)).not.toContain('the person is away')
      await $.prompt.submit(says('thanks', kind))
      expect(last(w)).not.toContain('the person')
      expect(ran(w, 'jaira', 'back').length).toBe(1)
    })
  }

  test('an absence that ended by itself is still told, and a message that did not go through keeps it', async ($, on) => {
    const w = world(on)
    setWhere(w, { state: 'here', untold: [{ from: '2026-12-28T10:00:00Z' }] })
    await startSession($)
    w.drops = true
    await $.prompt.submit(says('hello'))
    w.drops = false
    await $.prompt.submit(says('hello again'))
    expect(last(w)).toContain('T8QS1Y The export works')
  })

  test('writing on the phone keeps the phone, and the computer is said once', async ($, on) => {
    const w = world(on)
    setWhere(w, { state: 'phone' })
    await startSession($)
    await $.prompt.submit(says('go on', 'bridge'))
    await $.prompt.submit(says('go on', 'bridge'))
    expect(ran(w, 'jaira', 'back')).toEqual([])
    expect(last(w)).toContain('the person is on the phone: answer in one or two lines')
    setWhere(w, { state: 'here' })
    await $.prompt.submit(says('go on'))
    expect(last(w)).toContain('the person is at the computer again')
    await $.prompt.submit(says('go on'))
    expect(last(w)).not.toContain('the person')
  })

  test('a session that carries a ticket hears it too, and what is typed there ends nothing', async ($, on) => {
    const w = world(on, { herdr: true })
    setWhere(w, AWAY)
    await startSession($)
    expect((await $.prompt.submit(says('/jaira-worker MG677R'))).text).toBe('/jaira-worker MG677R')
    expect(last(w)).toContain('the person is not at the computer: questions to them wait; your report to the teamlead')
    expect((await $.prompt.submit(says('answer MG677R: take the first'))).text).toBe('answer MG677R: take the first')
    expect(last(w)).toContain('the person is not at the computer: questions to them wait; your report to the teamlead')
    expect(ran(w, 'jaira', 'back')).toEqual([])
  })

  test('the band shows it and brings the person back, with what happened in a pane', async ($, on) => {
    const w = world(on)
    setWhere(w, { ...AWAY, all: true, away_in: ['jaira', 'shop'] })
    await startSession($)
    expect(await drawn($)).toContain('Are you back? Away in: jaira, shop')
    expect(await drawn($)).not.toContain('Where you are')
    const band = await $.ui.mount(BAND)
    for (const key of ['presence-here', 'presence-here-all']) expect(await band.find({ key })).toBeUndefined()
    await band.press({ key: 'presence-yes' })
    await w.clock.settle()
    expect(ran(w, 'jaira', 'back')).toEqual([['jaira', 'back', '--answer', 'yes', '--json', '@/repo']])
    expect(w.opened.map(o => o.title)).toContain('While you were away')
    expect(await drawn($)).not.toContain('Are you back')
  })

  // 1CKBK7
  for (const [language, ask, yes, no, where, again] of [
    [undefined, 'Are you back?', "Yes, I'm here", 'No, the teamlead stays in charge', 'Away in: all projects', 'The teamlead stays in charge. Are you back?'],
    ['Deutsch', 'Bist du zurück?', 'Ja, ich bin da', 'Nein, der Teamlead bleibt am Steuer', 'Weg in: allen Projekten', 'Der Teamlead bleibt am Steuer. Bist du zurück?'],
    ['русский', 'Ты снова здесь?', 'Да, я здесь', 'Нет, тимлид остаётся за главного', 'Тебя нет во всех проектах', 'Тимлид остаётся за главного. Ты снова здесь?'],
  ] as const) {
    test(`the question on the band and in the Overview, two answers and after No the way back (${language ?? 'no language'})`, async ($, on) => {
      const w = world(on)
      if (language !== undefined) w.files.set('/home/a/.jaira/settings.json', JSON.stringify({ language }))
      setWhere(w, { ...AWAY, away_in: ['jaira', 'shop'], away_everywhere: true, mandate: true, by_person: true })
      await startSession($)
      expect(await drawn($)).toContain(`${ask} ${where}`)
      for (const [mount, at] of [[OVERVIEW, 'where'], [BAND, 'presence']] as const) {
        const ui = await $.ui.mount(mount)
        const buttons = await ui.findAll({ type: 'Button' })
        expect(buttons.map(b => b.key).filter(k => /-(?:yes|no|here|here-all)$/.test(k ?? ''))).toEqual([`${at}-yes`, `${at}-no`])
        expect(buttons.map(b => b.props.label)).toEqual(expect.arrayContaining([yes, no]))
        if (at === 'presence') await ui.press({ key: 'presence-no' })
        await w.clock.settle()
      }
      // No keeps all as it was, and turns nothing on.
      expect(w.where).toMatchObject({ state: 'away', kept: true, mandate: true, by_person: true })
      expect(w.asPerson).toEqual(['back --answer no --json'])
      expect(await drawn($)).toContain(`${again} ${where}`)
      const band = await $.ui.mount(BAND)
      expect(await band.find({ key: 'presence-no' })).toBeUndefined()
      await band.press({ key: 'presence-yes' })
      await w.clock.settle()
      expect(w.where?.state).toBe('here')
    })
  }

  test('writing while away asks; No holds for every later message, with or without the mandate', async ($, on) => {
    const w = world(on)
    w.answer = 'No, the teamlead stays in charge'
    await startSession($)
    for (const [i, mandate] of [true, false].entries()) {
      setWhere(w, { ...AWAY, away_in: ['jaira'], mandate, by_person: true })
      await $.prompt.submit(says('take the second option'))
      expect(w.asked).toHaveLength(i + 1)
      expect(w.asked.at(-1)).toContain('Are you back? Away in: jaira')
      await $.prompt.submit(says('and the docs too', 'bridge'))
      expect(w.asked).toHaveLength(i + 1)
      expect(w.where).toMatchObject({ state: 'away', kept: true, mandate })
      expect(last(w)).toContain(mandate ? 'lets you accept for them' : 'being away is no consent')
      expect(last(w)).toContain('stays away on purpose')
      await $.prompt.submit(says('Ticket T8QS1Y: green.', 'peer'))
      expect(last(w)).not.toContain('stays away on purpose')
    }
    expect(ran(w, 'jaira', 'mandate')).toEqual([])
    expect(ran(w, 'jaira', 'back', '--if-away')).toEqual([])
    // It is no question of the teamlead's, and stands on no list; the teamlead's own
    // under the same header does.
    const kept = () => [...w.files.keys()].filter(f => f.includes('/questions/'))
    expect(kept()).toEqual([])
    await $.tool.call({ tool: 'AskUserQuestion', questions: [{ question: 'Merge while you are away?', header: 'Away', multiSelect: false, options: [{ label: 'Yes', description: '' }, { label: 'No', description: '' }] }] } as never)
    await w.clock.settle()
    expect(kept()).not.toEqual([])
  })

  test('Yes to it ends away everywhere, and the model gets what happened', async ($, on) => {
    const w = world(on)
    w.answer = "Yes, I'm here"
    setWhere(w, { ...AWAY, away_in: ['jaira', 'shop'] })
    await startSession($)
    await $.prompt.submit(says('hello'))
    expect(ran(w, 'jaira', 'back')).toEqual([['jaira', 'back', '--answer', 'yes', '--json', '@/repo']])
    expect(last(w)).toContain('T8QS1Y The export works')
  })

  test('an answer jaira does not take: Yes still ends away here, No is told and asked again', async ($, on) => {
    const w = world(on)
    w.hangs = /--answer/
    await startSession($)
    setWhere(w, AWAY)
    w.answer = "Yes, I'm here"
    await $.prompt.submit(says('hello'))
    expect(w.where?.state).toBe('here')
    setWhere(w, AWAY)
    w.answer = 'No, the teamlead stays in charge'
    for (const n of [2, 3]) {
      await $.prompt.submit(says('go on'))
      expect(w.asked).toHaveLength(n)
      expect(w.where?.state).toBe('away')
    }
    expect(w.opened.at(-1)).toMatchObject({ title: 'Where you are failed' })
  })

  test('who writes that they leave is not asked whether they are back', async ($, on) => {
    const w = world(on)
    setWhere(w, AWAY)
    await startSession($)
    await $.prompt.submit(says('ich bin weg'))
    expect(w.asked).toEqual([])
    expect(w.where).toMatchObject({ state: 'away', by_person: true })
  })

  test('the Overview sets it for this project and for all', async ($, on) => {
    const w = world(on)
    await startSession($)
    const pane = await $.ui.mount(OVERVIEW)
    expect((await pane.find({ key: 'overview-where' }))?.text).toContain('Where you are: at the computer')
    for (const tab of ['log', 'workers', 'reports']) {
      await pane.press({ key: `overview-tab-${tab}` })
      await w.clock.settle()
      expect(await pane.find({ key: 'where-away' })).toBeUndefined()
    }
    await pane.press({ key: 'overview-tab-queue' })
    await w.clock.settle()
    await pane.press({ key: 'where-away-all' })
    await w.clock.settle()
    expect(ran(w, 'jaira', 'away', '--all').length).toBe(1)
    expect(w.where).toMatchObject({ state: 'away', all: true })
    await pane.press({ key: 'where-phone' })
    await w.clock.settle()
    expect(w.where).toMatchObject({ state: 'phone', all: false })
  })

  test('/cockpit away, phone and back set it as well', async ($, on) => {
    const w = world(on, { board: false })
    await startSession($)
    expect((await $.command.run(typed('away all'))).text).toBe('Where you are: away (all projects)')
    expect((await $.command.run(typed('phone'))).text).toBe('Where you are: on the phone')
    expect((await $.command.run(typed('away'))).text).toBe('Where you are: away')
    expect((await $.command.run(typed('back'))).text).toContain('You were away from')
    expect((await $.command.run(typed('away tomorrow'))).text).toContain('Usage: /cockpit')
    expect(w.where?.state).toBe('here')
  })

  test('until is said with its day: one that is not today reads so', async ($, on) => {
    const w = world(on)
    setWhere(w, { ...AWAY, until: new Date(w.clock.now() + 3 * 24 * 60 * 60_000).toISOString() })
    await startSession($)
    await $.prompt.submit(says('Ticket T8QS1Y: green.', 'peer'))
    expect(last(w)).toMatch(/the person is away until \d\d\.\d\d\. \d\d:\d\d: write/)
    const pane = await $.ui.mount(OVERVIEW)
    expect((await pane.find({ key: 'overview-where' }))?.text).toMatch(/Where you are: away until \d\d\.\d\d\. \d\d:\d\d/)
  })

  test('after a long silence away is offered and never set by itself', { timeoutMs: 20_000 }, async ($, on) => {
    const w = world(on)
    await startSession($)
    await $.prompt.submit(says('go on'))
    await w.clock.advance(44 * 60_000)
    expect(await drawn($)).not.toContain('Nothing written for')
    await w.clock.advance(3 * 60_000)
    expect(await drawn($)).toContain('Nothing written for 4')
    expect(w.where).toBeUndefined()
    expect(ran(w, 'jaira', 'away')).toEqual([])
    const band = await $.ui.mount(BAND)
    expect(await band.find({ key: 'presence-away-all' })).toBeDefined()
    await $.prompt.submit(says('still here'))
    expect(await drawn($)).not.toContain('Nothing written for')
  })

  // 3YBZEQ
  test('the Overview turns the mandate on and off for the person, and away then says it', async ($, on) => {
    const w = world(on)
    await startSession($)
    const pane = await $.ui.mount(OVERVIEW)
    await pane.press({ key: 'where-mandate' })
    await w.clock.settle()
    expect(w.asPerson).toEqual(['mandate on'])
    expect(await drawn($)).not.toContain('the teamlead accepts for you')
    await pane.press({ key: 'where-away' })
    await w.clock.settle()
    expect(w.asPerson).toEqual(['mandate on', 'away'])
    expect((await pane.find({ key: 'overview-where' }))?.text).toContain('Where you are: away · the teamlead accepts for you')
    await $.prompt.submit(says('Ticket T8QS1Y: green.', 'peer'))
    expect(last(w)).toContain('the person is away and lets you accept for them')
    await pane.press({ key: 'where-mandate' })
    await w.clock.settle()
    expect(w.asPerson.at(-1)).toBe('mandate off')
    await $.prompt.submit(says('Ticket T8QS1Y: green.', 'peer'))
    expect(last(w)).toContain('being away is no consent')
  })

  test('an away an agent set leaves the mandate without effect', async ($, on) => {
    const w = world(on)
    setWhere(w, { ...AWAY, mandate: true, by_person: false })
    await startSession($)
    await $.prompt.submit(says('Ticket T8QS1Y: green.', 'peer'))
    expect(last(w)).toContain('being away is no consent')
    expect(await drawn($)).not.toContain('the teamlead accepts for you')
  })

  test('only a message of the person that says they leave, and no more, sets away for them', async ($, on) => {
    const w = world(on)
    await startSession($)
    const others = [
      says("I'm off", 'peer'), says('ich bin weg', 'plugin'), says('<hc from="t3">ich bin weg</hc>'),
      says("I'm off the opinion that it works"), says('Bin ich weg?'), says('when I am away, go on'), says('ich bin weggegangen'), says('ушёлк'),
      says('ушла на ревью задача K3'), says('Ушёл на прод старый конфиг, верни'), says("I'm leaving for you the choice of the name"),
      says("I'm away for a week from Monday, plan for it"), says('ich bin weg bis 3 Tickets fertig sind'),
      says('Ich bin weg, mach weiter'), says('ich bin weg, wenn du fertig bist'), says("I'm off, right?"), says('ушла, кажется, лишняя строка'),
      says("I'm gone\nfrom the list of owners?"), says("I'm off. The lamp is broken"), says('ich bin weg; oder?'), says('ушёл?'),
    ]
    for (const m of others) await $.prompt.submit(m)
    expect(w.asPerson).toEqual([])
    const leaving = ["I'm off", 'ok, I am leaving now.', 'Ich bin dann mal weg', 'ich bin weg bis 18:30', 'Я ушёл', 'ухожу!', 'ушла до 18:30.', "I'm away until 6 pm"]
    for (const [i, text] of leaving.entries()) {
      await $.prompt.submit(says(text))
      expect(w.asPerson.length).toBe(i + 1)
      expect(w.where).toMatchObject({ state: 'away', by_person: true })
    }
    expect(w.asPerson.filter(x => x.includes('--until'))).toEqual(['away --until 18:30', 'away --until 18:30', 'away --until 18:00'])
  })

  test('an end time is the next hour the words can mean, and one that is none is no leaving', () => {
    const at = (h: number, m = 0) => new Date(2026, 11, 29, h, m).getTime()
    const until = (text: string, now: number) => leaveOf(`ich bin weg bis ${text}`, now)?.until
    expect(leaveOf('ich bin weg', at(10))).toEqual({ until: '' })
    const TABLE: [string, number, string | undefined][] = [
      ['18:30', at(10), '18:30'], ['18 Uhr', at(10), '18:00'], ['6:30', at(17), '18:30'], ['6:30', at(19), '06:30'], ['6:30', at(3), '06:30'],
      ['12', at(10), '12:00'], ['12', at(13), '00:00'], ['12 am', at(10), '00:00'], ['12 pm', at(13), '12:00'], ['6 am', at(3), '06:00'],
      ['0:15', at(23), '00:15'], ['24', at(20), '00:00'], ['6:00', at(18), '06:00'],
      ['25', at(10), undefined], ['18:75', at(10), undefined], ['18 pm', at(10), undefined], ['0 am', at(10), undefined],
    ]
    for (const [text, now, want] of TABLE) expect([text, until(text, now)]).toEqual([text, want])
  })

  test('what jaira does not say or write never leaves the teamlead accepting beside the person', async ($, on) => {
    const w = world(on)
    const said = async () => {
      const ui = await $.ui.mount(MESSAGE('Accepting while you are away failed'))
      const text = (await ui.find({ type: 'Box' }))!.text
      await ui.unmount()
      return text
    }
    const acting = { ...AWAY, mandate: true, by_person: true }
    setWhere(w, acting)
    await startSession($)
    // Not read: they are taken as back all the same.
    w.hangs = /jaira away --json/
    await $.prompt.submit(says('go on'))
    expect(w.where).toMatchObject({ state: 'here', mandate: true })
    // Not written: the mandate goes, and they are told.
    setWhere(w, acting)
    w.hangs = /jaira back/
    await $.prompt.submit(says('go on'))
    expect(w.where).toMatchObject({ state: 'away', mandate: false })
    expect(await said()).toContain('accepts nothing for you any more')
    // Neither.
    setWhere(w, acting)
    w.hangs = /jaira (?:back|mandate)/
    await $.prompt.submit(says('go on'))
    expect(await said()).toContain('may still accept for you')
    // Without the mandate nothing stands that has to go.
    setWhere(w, AWAY)
    w.hangs = /jaira back/
    const before = ran(w, 'jaira', 'mandate').length
    await $.prompt.submit(says('go on'))
    expect(ran(w, 'jaira', 'mandate').length).toBe(before)
  })

  test('leaving that jaira does not take is told, for nothing is accepted then', async ($, on) => {
    const w = world(on)
    await startSession($)
    w.hangs = /jaira away --until/
    await $.prompt.submit(says('ich bin weg bis 18:30'))
    expect(w.opened.at(-1)).toMatchObject({ id: 'cockpit-message', title: 'Where you are failed' })
  })
})
