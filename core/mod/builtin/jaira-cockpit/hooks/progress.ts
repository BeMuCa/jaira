// Whether what an agent waits for gets on: by its output and the CPU time it
// takes, not by how long it runs. Rules and words over plain values; every
// call is register.tsx's.

import { WORKING } from './board.ts'

// A run a subagent left in the background: its output file, or until when it
// ends by itself.
export type Run = { id: string; what: string; at: number; path?: string; until?: number }

// How long an agent may wait without any progress. A run may wait ten minutes
// for its turn in `jaira queue` and says nothing meanwhile.
export const STILL_MS = 20 * 60_000
// What one look adds at most: a machine that slept looked at nothing.
const LOOK_MS = 2 * 60_000
// The share of a core a run takes at least where it works: a loop that asks
// every few seconds whether something has come takes less.
const WORKS = 0.01
// The kernel counts CPU time for programs in hundredths of a second.
const TICK_MS = 10
const RUNS = 20

// Prints the size of each file given, who holds it open as its output, and the
// head of every process. Nothing of processes where there is no /proc.
export const RUNS_SCRIPT = `exec 2>/dev/null
i=0
for f; do printf 'f %s %s\\n' "$i" "$(wc -c <"$f")"; i=$((i+1)); done
for p in /proc/[0-9]*; do
  read -r l <"$p/stat" || continue
  printf 'p %s %s\\n' "\${p#/proc/}" "\${l##*) }"
  i=0
  for f; do
    if [ "$p/fd/1" -ef "$f" ] || [ "$p/fd/2" -ef "$f" ]; then printf 'h %s %s\\n' "$i" "\${p#/proc/}"; fi
    i=$((i+1))
  done
done
exit 0`

type Proc = { pid: number; parent: number; session: number; ms: number }
export type RunsLook = { sizes: Map<number, number>; holders: Map<number, number[]>; procs: Proc[] }

export function lookOf(printed: string): RunsLook {
  const look: RunsLook = { sizes: new Map(), holders: new Map(), procs: [] }
  for (const line of printed.split('\n')) {
    const [kind, a = '', ...rest] = line.trim().split(/\s+/)
    const n = Number(a)
    if (kind === 'f') look.sizes.set(n, Number(rest[0] ?? 0))
    if (kind === 'h') look.holders.set(n, [...(look.holders.get(n) ?? []), Number(rest[0])])
    // After the name: state, parent, group, session, and at 12 to 15 the time
    // it took and that of the children that ended.
    if (kind !== 'p' || rest.length < 15) continue
    const [parent = 0, , session = 0] = rest.slice(1, 4).map(Number)
    look.procs.push({ pid: n, parent, session, ms: rest.slice(11, 15).reduce((sum, x) => sum + Number(x), 0) * TICK_MS })
  }
  return look
}

// The CPU time each of these processes took, and each one they started or that
// runs in a session one of them leads, by its number.
export function cpuOf(look: RunsLook, roots: readonly number[]): Record<number, number> {
  const inside = new Set(roots)
  for (let before = -1; before !== inside.size;) {
    before = inside.size
    for (const p of look.procs) if (inside.has(p.parent) || inside.has(p.session)) inside.add(p.pid)
  }
  return Object.fromEntries(look.procs.filter(p => inside.has(p.pid)).map(p => [p.pid, p.ms]))
}

type Cpu = { at: number; cpu: Record<number, number> }

// Counted for each process: one that ended would take its time out of a sum.
export function isAtWork(before: Cpu, now: Cpu): boolean {
  const took = Object.entries(now.cpu).reduce((sum, [pid, ms]) => sum + Math.max(0, ms - (before.cpu[Number(pid)] ?? 0)), 0)
  return now.at > before.at && took >= WORKS * (now.at - before.at)
}

// The background run a tool call of a subagent left behind, off its result. The
// output's path stands in the words the model gets, not always beside them, and
// after what the command itself printed: the run's own is named after it.
export function runOf(tool: string, input: { command?: unknown; description?: unknown }, result: unknown, at: number, text = ''): Run | undefined {
  const r = (typeof result === 'object' && result !== null ? result : {}) as { backgroundTaskId?: unknown; backgroundOutputPath?: unknown; taskId?: unknown; timeoutMs?: unknown }
  const what = String(input.description || input.command || tool).replace(/\s+/g, ' ').trim().slice(0, 100)
  if (tool === 'Monitor' && typeof r.taskId === 'string') {
    return { id: r.taskId, what, at, ...(typeof r.timeoutMs === 'number' && r.timeoutMs > 0 ? { until: at + r.timeoutMs } : {}) }
  }
  if (tool !== 'Bash' || typeof r.backgroundTaskId !== 'string') return undefined
  const path = typeof r.backgroundOutputPath === 'string' ? r.backgroundOutputPath : [...text.matchAll(/ written to: (.+?\.output)(?=[.\s]|$)/g)].map(m => m[1]!).find(p => p.endsWith(`${r.backgroundTaskId}.output`))
  return { id: r.backgroundTaskId, what, at, ...(path === undefined ? {} : { path }) }
}

export const withRun = (runs: readonly Run[] | undefined, run: Run): Run[] => [...(runs ?? []), run].slice(-RUNS)

type Agent = { id: string; status: string; parentId?: string }

// The agents that ended their turn to wait and have no agent of their own at
// work: the lowest one of a chain is the one that stands still.
export function waitingAgents<A extends Agent>(agents: readonly A[]): A[] {
  return agents.filter(a => a.status === 'waiting' && !agents.some(c => c.parentId === a.id && WORKING.has(c.status)))
}

// How an agent stood at the last look. work: its runs as they were, ticket:
// when its ticket last changed. still: for how long nothing moved; told: who
// heard of it since its runs last did something, first the agent, then the person.
export type Watch = { at: number; movedAt: number; still: number; work: string; ticket: string; cpu: Record<number, number>; told: 0 | 1 | 2 }

export function standing(before: Watch | undefined, now: Pick<Watch, 'at' | 'work' | 'ticket' | 'cpu'> & { ends: boolean }): Watch {
  const { ends, ...seen } = now
  if (before === undefined) return { ...seen, movedAt: now.at, still: 0, told: 0 }
  const works = ends || now.work !== before.work || isAtWork(before, now)
  const moved = works || now.ticket !== before.ticket
  return {
    ...seen,
    movedAt: moved ? now.at : before.movedAt,
    still: moved ? 0 : before.still + Math.min(now.at - before.at, LOOK_MS),
    // A word on the ticket or a turn after the message is no progress of what it waits for.
    told: works ? 0 : before.told,
  }
}

// The same agent while it is in its turn: it stands no longer, but what it was
// told stays told, or its answer alone would start all over.
export const inTurn = (w: Watch, now: number): Watch => ({ ...w, still: 0, movedAt: now })

// Whose turn it is to hear of it, if anybody's.
export const toHear = (w: Watch): 'agent' | 'person' | undefined => (w.still < STILL_MS || w.told === 2 ? undefined : w.told === 0 ? 'agent' : 'person')

// ── words ────────────────────────────────────────────────────────────────
// Here and not in texts.ts: the web page is built from that file.

// An agent whose wait gets nowhere: the runs it waits for and since when.
export type StandsStill = { on: { what: string; since: string }[]; since: string; minutes: number; isCpuKnown: boolean }

const noProgress = (x: StandsStill) => `for ${x.minutes} min no new output, ${x.isCpuKnown ? 'no CPU time used' : 'its CPU time cannot be read on this system'}, no change on the ticket`
const waitsFor = (x: StandsStill) =>
  x.on.length === 0 ? 'The cockpit sees no run of it that is still alive.' : `It waits for: ${x.on.map(r => `"${r.what}" (started ${r.since})`).join('; ')}.`

export const progressWords = {
  toAgent: (x: StandsStill) =>
    `jaira-cockpit: what you wait for has not moved since ${x.since}: ${noProgress(x)}. ${waitsFor(x)} Look now whether it still gets on (its output, its processes, 'jaira queue'). If it hangs, stop it, find out why and go on, with a time limit this time. If it is right that it is quiet, or you no longer need it, say so in a note on your ticket or end your work with your report.`,
  notice: (name: string, x: StandsStill) => `${name}: its background agent has stood still since ${x.since}`,
  toSession: (name: string, agent: string, x: StandsStill, undelivered?: string) =>
    `jaira-cockpit: the background agent ${agent} (${name}) stands still since ${x.since}: ${noProgress(x)}. ${waitsFor(x)} ${undelivered === undefined ? 'It was told so and nothing changed.' : `It could not be told: ${undelivered}.`} Tell the person now, in one line, that it stands still and what it waits for. Then look at that run yourself, and stop it or the agent where it is dead; do not report it as still working.`,
}
