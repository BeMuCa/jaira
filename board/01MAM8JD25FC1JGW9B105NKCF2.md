---
id: 01MAM8JD25FC1JGW9B105NKCF2
title: "jaira fetch startet git 1775-mal: 25 Sekunden und die halbe Last eines Servers"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Hintergrund-Abgleich kostet auf einem Board mit 300 Tickets unter 3 Sekunden und startet eine feste, kleine Zahl von git-Prozessen, egal wie viele Tickets es gibt."
context: |-
  Gemessen am 2026-12-24 mit GIT_TRACE2_EVENT auf dem jaira-Board (293 Ticket-Refs, Last rund 16 auf 4 Kernen, jaira 0.6.16): 'jaira fetch --json' lief 25,3 s, davon 14 s Rechenzeit. Der eigentliche 'git fetch' brauchte 1,1 s.
  1775 git-Prozesse: 665x 'rev-parse --verify --quiet', je 234x 'show refs/jaira/people:people', 'config user.name' und 'config user.email', 46x ls-tree. Also die Identitaet einmal je Ticket statt einmal je Lauf.
  Zum Vergleich: 'jaira list --json' startet 15.
  Folge: jede Session, jeder Cockpit und jaira web starten diesen Abgleich im Hintergrund, oft mehrere zugleich; 37 % der CPU war Systemzeit. Dadurch warteten kleine Testlaeufe ueber 20 Minuten auf Last unter 10, und die Handy-Seite reagierte langsam.
definition-of-done: "Die Identitaet wird je Lauf hoechstens einmal gelesen, Refs in einem Aufruf (for-each-ref oder cat-file --batch) statt je Ticket; Test zaehlt die git-Prozesse: bei 10 und bei 300 Tickets gleich viele, wenn sich nichts geaendert hat"
tags:
  - concurrency
  - cli
blocked-by: []
related: []
commits:
  - 5cfd1a9fd76c70956aecd9cba72cb4adb55582a4
  - 47be28024bdef9cfe25f97bd1fe328ee35de2a28
  - 01c48347e627169afda2e5bc6667722ffe37dae9
created-at: 2026-12-24T14:51:33Z
updated-at: 2026-12-24T18:44:43Z
updated-by: Sascha
claimed-by: NVV6MG-1093515
claimed-at: 2026-12-24T16:44:41Z
outcome-what: "jaira fetch reads all ticket refs and all milestone refs in one cat-file --batch each, reads who I am once per run, checks filed-away tickets against one ref listing, and one OS file lock per repository, given up after 5 minutes, lets one background fetch run at a time"
outcome-why: "a fetch asked git per ticket: 1785 processes and 16-25 s on 294 tickets, started by every session, cockpit and jaira web, often several at once"
outcome-resolves: "DoD 1: same process count at 10 and 300 tickets, tested. DoD 2: lock tested from two worktrees and jaira web. DoD 3: 2.2 s and 68 processes measured. DoD 4: refsync tests unchanged and green, output identical. DoD 5: note written."
review-summary: "Full review of the whole change (it touches locking), at 01c48347e. A fetch used to start several git processes for every ticket. Now it lists all refs once, reads all tickets in one git call and all milestones in two, and after the fetch looks up who you are once instead of once per ticket. Tickets already filed away are checked against that one list. Measured on this board with 295 tickets: 68 git processes and 2.8 s, with output identical to 0.6.16. A lock of the operating system, one per repository, lets one background fetch run at a time, from any worktree or jaira web; it is given up after 5 minutes, so a fetch that hangs does not block the later ones. The fetch that jaira web starts now waits for the lock itself, up to a minute, which closes the edge of the last review: two waiters behind a held lock both fetched and ended without an error. A fetch you type ignores the lock."
review-gaps: |-
  note: limit: internal/cli/refs.go:43 - who you are is read twice per command, once when the board is opened and once after the fetch, because the fetch can bring a new people list; the number does not grow with the tickets
  note: limit: core/refsync/refsync.go:2298 - Stranded still asks git per ticket that is filed away, older than 7 days and still has its ref; normally there are none, and the implementer left it on purpose
  note: limit: core/refsync/schedule.go:51 - a fetch that hangs loses the lock after 5 minutes but is not killed, so from then on a second one can run beside it; meant that way
  note: limit: the lock on Windows and macOS is only vetted for those systems, not run there
  note: elsewhere: core/gitref/gitref.go:231 - git calls to the remote have no time limit, so one dead connection stops the fetching of jaira web until it is restarted; there before this change, ticket EFJ80C
test-verdict: "pass: this round the lock, fetch, web and flag tests of internal/cli green, vet clean for linux and windows, two waiters behind one holder both fetch (3 of 3 rounds, binary, git fetch slowed to 1 s); earlier rounds: bgrun, gitref, identity and the lock tests green with -race, refsync, snapshot, release, web, touched tui and cli tests green (not the whole suite, by the teamlead's rule; CI runs it); on the jaira board 1.8-3.2 s at load 12-14 (0.6.16: 16.6 s), 68 git processes instead of 1785, output identical"
hunt-verdict: "pass: bughunt done at 01c48347e, 0 findings (follow-up hunt over the last change; the hunter read the diff and ran the binary, its go tests did not get a slot, they ran here); EFJ80C filed in round 2"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: every definition-of-done item holds, measured and tested; the edge of the last review is closed; no defects found in the change"
review-round: 3
review-verdict-gaps: |-
  note: limit: internal/cli/refs.go:43 - who you are is read twice per command, once when the board is opened and once after the fetch, because the fetch can bring a new people list; the number does not grow with the tickets
  note: limit: core/refsync/refsync.go:2298 - Stranded still asks git per ticket that is filed away, older than 7 days and still has its ref; normally there are none, and the implementer left it on purpose
  note: limit: core/refsync/schedule.go:51 - a fetch that hangs loses the lock after 5 minutes but is not killed, so from then on a second one can run beside it; meant that way
  note: limit: the lock on Windows and macOS is only vetted for those systems, not run there
  note: elsewhere: core/gitref/gitref.go:231 - git calls to the remote have no time limit, so one dead connection stops the fetching of jaira web until it is restarted; there before this change, ticket EFJ80C
review-check: |-
  1. In the repository, on branch feat/5nkcf2, run: go build -o "$HOME/jaira-5nkcf2" ./cmd/jaira  -> it ends without a message
  2. Run it once to bring everything up to date (this is a real fetch: it also sends what waits to be sent): JAIRA_NO_FETCH=1 "$HOME/jaira-5nkcf2" fetch --quiet  -> a list of tickets
  3. Run: rm -f "$HOME/trace.json"; time GIT_TRACE2_EVENT="$HOME/trace.json" JAIRA_NO_FETCH=1 "$HOME/jaira-5nkcf2" fetch --json --quiet > /dev/null  -> "real" is a few seconds at most, under 3 on a quiet machine with a quick network
  4. Run: grep -c '"event":"start"' "$HOME/trace.json"  -> about 70, not over 1500
  5. Run: go test ./internal/cli -run 'TestAFetchStartsTheSameNumber|TestOneBackgroundFetch'  -> "ok": 10 and 300 tickets cost the same, and no second background fetch starts
  6. Clean up: rm "$HOME/jaira-5nkcf2" "$HOME/trace.json"
---

# jaira fetch startet git 1775-mal: 25 Sekunden und die halbe Last eines Servers

## Definition of Done

- [x] Die Identitaet wird je Lauf hoechstens einmal gelesen, Refs in einem Aufruf (for-each-ref oder cat-file --batch) statt je Ticket; Test zaehlt die git-Prozesse: bei 10 und bei 300 Tickets gleich viele, wenn sich nichts geaendert hat
  proof: TestAFetchStartsTheSameNumberOfGitProcessesOnABigBoard (internal/cli/fetchcost_test.go); who I am: Syncer.WhoIsMe, asked once in Incoming; refs: Repo.ReadMany / ReadMilestones
- [x] Laeuft fuer ein Repository schon ein Hintergrund-Abgleich, startet kein zweiter, auch nicht aus einem anderen Worktree oder von jaira web; Test
  proof: TestOneBackgroundFetchPerRepository (internal/cli/fetchcost_test.go), TestHoldLetsOneInAtATime (core/bgrun/lock_test.go)
- [x] Gemessen auf dem jaira-Board vorher und nachher, als Notiz; unter 3 s ohne fremde Last
  proof: progress notes 'Before' and 'After' on this ticket: 16.6 s -> 2.2 s at load 14
- [x] Das Ergebnis bleibt gleich: Ankuenfte, Konflikte und Ausgang wie zuvor, die bestehenden Tests von refsync bleiben unveraendert gruen
  proof: go test ./core/refsync ok with no existing _test.go file changed; fetch --json byte-identical to 0.6.16 on the jaira board
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/5NKCF2.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-24 14:52 · Sascha** — teamlead 2026-12-24, rules on this server: on upstream/master, alone; this one is urgent, it loads the server for everybody. Measure with GIT_TRACE2_EVENT=<file> and JAIRA_NO_FETCH=1 JAIRA_NO_SNAPSHOT=1 JAIRA_NO_UPDATE_CHECK=1 'jaira fetch --json'; the N+1 looks like identity per ticket and rev-parse per ref (core/gitref/gitref.go:265, 400, 731, 740). Smallest change that keeps every result the same; no new cache on disk. Push to origin (the fork) after every commit, never to upstream; no pull request. Only tests of what the change touches, small runs through 'heavy --small', heavy ones through 'heavy'; TMPDIR=$HOME/.cache/go-tmp; never a test binary built under another name (XP80GG). Leave jaira-web (7420), jaira-web-preview (7421), ~/.cache/jaira-preview and ~/.jaira alone. Never install into ~/.local/bin.
- **2026-12-24 14:53 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 14:56 · Sascha** — Before (jaira 0.6.16, 294 ticket refs, load 10-13): 16.6 s wall, 7.2 s user + 5.6 s sys, 1785 git processes. Three N+1s, not one: Incoming (rev-parse + show per ticket, identity x3 per assigned ticket), Stranded (rev-parse for each of ~300 filed-away tickets), IncomingMilestones (rev-parse + ls-tree + show per milestone). Decision: single flight is an OS file lock (flock / LockFileEx) in the per-repository state directory, not store.LockFile - that one is broken after 30 s, and a fetch on a loaded machine runs longer. git children do not inherit it, and it goes with the process.
- **2026-12-24 15:32 · Sascha** — After, same board (294 ticket refs, load 14): 2.2 s wall, 1.3 s user + 0.3 s sys, 68 git processes (before: 16.6 s, 1785). --json output byte-identical to 0.6.16 once both had seen the same refs. Of the 68, 40 are 5 each for the 8 milestones that still have a ref from before IDs: that number cannot grow, left alone. Left linear on purpose: Stranded asks git (rev-parse + rev-list) per filed ticket that still has its ref AND is past the 7-day grace; here none. The command itself also reads who is acting when it opens the store, before the fetch: the read after it is separate because the fetch can bring a new people list.
- **2026-12-24 15:32 · Sascha** — Decisions on the single flight: a refused start writes no stamp, so the next command asks again. The open board (TUI) waits up to 1 min for the lock and then fetches anyway, because its own run is what announces arrivals. A typed 'jaira fetch' ignores the lock. Cost: when another worktree's fetch runs, jaira web skips one round (1 min), so its tree's milestone files come a round later; the refs are shared.
- **2026-12-24 15:33 · Sascha** — waiting: bug hunt (background agent) since 15:33
- **2026-12-24 15:42 · Sascha** — bughunt: change: blocker: core/bgrun/bgrun.go:124, core/refsync/schedule.go:35 (Lock, used by SpawnFetch and SpawnResend), internal/cli/fetch.go:88 - class: a lock with no upper bound held across a git call that has no timeout (gitref.run is a plain exec.Command, no ssh/http timeout set); one run that hangs stops every background fetch and resend of the repository, in all worktrees, silently, until that process dies. example: git fetch hangs on a dead connection (laptop suspended, ssh without keepalive); the network comes back and the interval is over, but no command starts a fetch, so teammates' tickets stop arriving and unsent writes are not resent; the open board also waits its full minute before each fetch (internal/tui/refs.go:129). 0.6.16 started a new one once the interval was over. ran: a git shim that sleeps on the first fetch, then works; 'jaira list', stamp aged, 'jaira list' again: 0.6.16 = 2 git fetches, this branch = 1 (twice)
- **2026-12-24 15:42 · Sascha** — bughunt: change: internal/cli/web.go:246 with core/web/web.go:269 - class: a skipped fetch is answered as a successful one; FetchNow sets last_fetch to now and clears fetch_error, whether the running fetch later fails, hangs or not. The child that loses the lock (internal/cli/fetch.go:89, return nil) exits 0 and reads the same way. example: another worktree's fetch hangs; GET /api/sync says last_fetch = now with no error, every minute, though the page has fetched nothing. not marked blocker: with a healthy fetch running the time is off by seconds only; it hides the finding above. ran: same shim, 'jaira web', curl /api/sync: last_fetch 15:35:53 at 15:35:55, 0 git fetches by web
- **2026-12-24 15:42 · Sascha** — hunt report: 2 findings, both change (1 blocker), as notes here | read whole: core/bgrun, core/gitref/gitref.go, core/refsync/refsync.go and schedule.go, core/identity, internal/cli fetch.go refs.go web.go fetchcost_test.go, internal/tui/refs.go; of the other refsync files only RepoState and noteWaiting in send.go | not confirmed: IncomingMilestones reads all milestone refs before its loop and asks pendingMilestone per file later; a send in another process that moves the ref and settles its entry in between would let the fetch write the older file back. The per-milestone read had the same window; not reproduced. Lock on Windows and macOS only vetted, not run. The hunter had run 'jaira show' before reading its rules, so it had seen the ticket's story and notes: not a fully fresh read
- **2026-12-24 15:42 · Sascha** — bughunt: done at 5cfd1a9fd - 2 findings (2 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/bgrun/bgrun.go core/bgrun/lock.go core/bgrun/lock_test.go core/bgrun/lock_unix.go core/bgrun/lock_windows.go core/gitref/gitref.go core/identity/identity.go core/refsync/refsync.go core/refsync/schedule.go core/release/notes/5NKCF2.md internal/cli/fetch.go internal/cli/fetchcost_test.go internal/cli/refs.go internal/cli/web.go internal/tui/refs.go
- **2026-12-24 15:50 · Sascha** — Answer to the hunt: (1) the lock is given up after 5 min even if the run still hangs (bgrun.Hold atMost), so a dead connection costs at most that, below the 10 min interval; tested in TestAHungHolderLosesTheLock. Not done: killing the hung process, which could cut a slow but living fetch in the middle of its writes. (2) jaira web now waits up to 1 min for its turn and then fetches itself; when the lock stays taken it shows that as the fetch error. A background child that loses the lock exits 1 for the same reason; nobody else reads its exit code.
- **2026-12-24 15:51 · Sascha** — waiting: second bug hunt (background agent) since 15:51
- **2026-12-24 15:57 · Sascha** — bughunt: change: internal/cli/web.go:246 - class: the lock is probed, released, and taken again later by another process (fetchInChild waits for its turn with HoldFetch, releases, then starts a child that waits only 200 ms at internal/cli/fetch.go:92), so any other waiter gets in between and the wait of up to a minute was for nothing; example: two 'jaira web' (or one and an open board, which waits the same minute at internal/tui/refs.go:129) wait for one running fetch: both see it free, both start a child, one child exits 1 and its page shows 'fetch failed' and logs it although nothing failed, until its next minute; needs a git fetch longer than 200 ms, usual on a real remote (with a 0.1 s fetch it does not show). Edge, not a blocker: the status is wrong for a minute, no ticket data is. ran: flock fetch.lock for 2 s, two 'jaira web' in two worktrees, git fetch slowed to 1 s: 6 of 6 rounds one page got fetch_error 'another background fetch of this repository is running'
- **2026-12-24 16:01 · Sascha** — bughunt: pre-existing: internal/cli/web.go:261 - class: a git call to the remote has no time limit (core/gitref/gitref.go:216, cmd.Run), and the caller waits for it without one; example: one git fetch on a dead connection and the page of 'jaira web' never fetches again until it is restarted, without 'fetch failed' or a log line; giving up the lock after 5 minutes frees other processes, not this one, because its loop still waits for its child; blame: e34498d014 and 7492144342 (before the ticket); ran: 'jaira web' with a git whose first fetch sleeps 400 s: after 390 s one fetch started, /api/sync still {}
- **2026-12-24 16:01 · Sascha** — hunt report: 2 findings, 1 change (edge, no blocker) and 1 pre-existing, both notes on 5NKCF2 | read whole: none, follow-up hunt; read as a diff since 5cfd1a9fd: core/bgrun/lock.go core/bgrun/lock_test.go core/refsync/schedule.go core/release/notes/5NKCF2.md internal/cli/fetch.go internal/cli/fetchcost_test.go internal/cli/web.go, with bgrun.go, tui/refs.go and core/web/web.go around them | not checked: Windows locks (no Windows here); the hunter's first command printed the start of the ticket (goal, context, definition of done) before the skill's rule against it was read
- **2026-12-24 16:01 · Sascha** — bughunt: done at 47be28024 - 2 findings (1 change, 1 pre-existing) in 7 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/bgrun/bgrun.go core/bgrun/lock.go core/bgrun/lock_test.go core/bgrun/lock_unix.go core/bgrun/lock_windows.go core/gitref/gitref.go core/identity/identity.go core/refsync/refsync.go core/refsync/schedule.go core/release/notes/5NKCF2.md internal/cli/fetch.go internal/cli/fetchcost_test.go internal/cli/refs.go internal/cli/web.go internal/tui/refs.go
- **2026-12-24 16:02 · Sascha** — testing: the hunt's pre-existing finding (git network calls without a time limit) is a ticket of its own now: ['EFJ80C']
- **2026-12-24 16:02 · Sascha** — testing: note: edge: two waiters both find the lock free, one page of jaira web shows 'another background fetch is running' for a minute although nothing failed; fix if wanted: fetchInChild tries again within its minute when the child lost the lock
- **2026-12-24 16:02 · Sascha** — waiting: review by a fresh agent (own tab) since 16:02
- **2026-12-24 16:20 · Sascha** — review: done at 47be28024
- **2026-12-24 16:20 · Sascha** — review: fix-now: internal/cli/web.go:246 - fetchInChild: when the child lost the lock to another waiter, wait and try again until the minute is over, instead of showing a failed fetch; with a test
- **2026-12-24 16:34 · Sascha** — review's fix-now closed: the child that jaira web starts waits for the lock itself (hidden flag fetch --wait), the page's process no longer looks at it, so there is no gap between looking and taking. Tried with the binary: two waiters behind one holder, git fetch slowed to 1 s, 3 rounds, both exit 0 each time.
- **2026-12-24 16:35 · Sascha** — waiting: third bug hunt (background agent) since 16:35
- **2026-12-24 16:43 · Sascha** — hunt report: 0 findings | read as a diff since 47be28024: internal/cli/fetch.go, internal/cli/web.go, internal/cli/fetchcost_test.go; nothing new to read whole; ran the built binary in a scratch repository: two fetches with --wait 1m behind a held lock both fetched, with --wait 1s and the default they exit 1, jaira web waited and then fetched | not checked: go test of core/bgrun and internal/cli did not get past the heavy queue (load 17-23) and was stopped; Windows locking only read. The hunter saw goal, context and definition of done by mistake (ran jaira show unpiped), so this hunt was not fully blind
- **2026-12-24 16:43 · Sascha** — bughunt: done at 01c48347e - 0 findings (0 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/bgrun/bgrun.go core/bgrun/lock.go core/bgrun/lock_test.go core/bgrun/lock_unix.go core/bgrun/lock_windows.go core/gitref/gitref.go core/identity/identity.go core/refsync/refsync.go core/refsync/schedule.go core/release/notes/5NKCF2.md internal/cli/fetch.go internal/cli/fetchcost_test.go internal/cli/refs.go internal/cli/web.go internal/tui/refs.go
- **2026-12-24 16:43 · Sascha** — waiting: second review by a fresh agent (own tab) since 16:43
- **2026-12-24 17:27 · Sascha** — review: done at 01c48347e
- **2026-12-24 17:28 · Sascha** — report: jaira fetch asks git once for all refs instead of per ticket (16.6 s and 1785 git processes -> 1.8-3.2 s and 68 on this board under load), and one background fetch runs per repository at a time | signoff, context 284k of 1000k, cache warm 60 min after its last answer | open: acceptance (steps in review-check); limits in review-gaps; git network calls without a time limit are EFJ80C, in backlog without an assignee; the whole test suite was not run here, CI does
- **2026-12-24 17:35 · Sascha** — Accepted from signoff: angenommen:
- note: limit: internal/cli/refs.go:43 - who you are is read twice per command, once when the board is opened and once after the fetch, because the fetch can bring a new people list; the number does not grow with the tickets
- note: limit: core/refsync/refsync.go:2298 - Stranded still asks git per ticket that is filed away, older than 7 days and still has its ref; normally there are none, and the implementer left it on purpose
- note: limit: core/refsync/schedule.go:51 - a fetch that hangs loses the lock after 5 minutes but is not killed, so from then on a second one can run beside it; meant that way
- note: limit: the lock on Windows and macOS is only vetted for those systems, not run there
- note: elsewhere: core/gitref/gitref.go:231 - git calls to the remote have no time limit, so one dead connection stops the fetching of jaira web until it is restarted; there before this change, ticket EFJ80C
- **2026-12-24 17:35 · Sascha** — cockpit: accepted by the person, signoff -> done
