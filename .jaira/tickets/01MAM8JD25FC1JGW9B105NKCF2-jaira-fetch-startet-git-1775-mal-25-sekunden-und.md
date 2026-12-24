---
id: 01MAM8JD25FC1JGW9B105NKCF2
title: "jaira fetch startet git 1775-mal: 25 Sekunden und die halbe Last eines Servers"
status: critique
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
commits: []
created-at: 2026-12-24T14:51:33Z
updated-at: 2026-12-24T15:32:33Z
updated-by: Sascha
claimed-by: NVV6MG-1753477
claimed-at: 2026-12-24T14:52:55Z
outcome-what: "jaira fetch reads all ticket refs and all milestone refs in one cat-file --batch each, reads who I am once per run, checks filed-away tickets against one ref listing, and one OS file lock per repository lets one background fetch run at a time"
outcome-why: "a fetch asked git per ticket: 1785 processes and 16-25 s on 294 tickets, started by every session, cockpit and jaira web, often several at once"
outcome-resolves: "DoD 1: same process count at 10 and 300 tickets, tested. DoD 2: lock tested from two worktrees and jaira web. DoD 3: 2.2 s and 68 processes measured. DoD 4: refsync tests unchanged and green, output identical. DoD 5: note written. Checked: concurrency (lock probe vs start: child waits 200 ms; refs read by commit hash, so a ref moving mid-run cannot mix versions), error paths (no lock possible: runs anyway; killed holder frees the lock), unusual input (file names with spaces, refs without a ticket), permissions (nothing new trusted)"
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
