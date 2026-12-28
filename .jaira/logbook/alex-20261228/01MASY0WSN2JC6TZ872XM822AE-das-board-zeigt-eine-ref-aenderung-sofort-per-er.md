---
id: 01MASY0WSN2JC6TZ872XM822AE
title: Das Board zeigt eine Ref-Aenderung sofort per Ereignis statt ueber den 2-Sekunden-Takt
status: done
ready: true
creator: Sascha
goal: "Bewegt ein Worker ein Ticket, zeigt das offene Board das sofort, und im Leerlauf startet es kaum noch git-Prozesse."
context: |-
  Heute fragt das Board alle 2 Sekunden git nach den Refs (Ahead in core/refsync/refsync.go). Ereignisse bekommt es nur fuer Ticket-Dateien und Sessions (fsnotify in internal/tui/model.go).
  Zu bauen: das Board beobachtet die Refs im .git-Ordner und liest nur bei einer Aenderung neu.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Gemessen am 2026-11-30 (Notiz auf AMJB8G, git 2.43 mit fsnotify):
  - refs/jaira/tickets allein zu beobachten reicht nicht. 'git pack-refs' und 'git gc' loeschen den leeren Ordner; der Beobachter ist weg, spaetere Aenderungen kommen ohne Ereignis.
  - packed-refs wird durch Umbenennen ersetzt. Also den .git-Ordner beobachten und nach dem Namen filtern.
  - Also: .git und die ganze Kette der Ref-Ordner beobachten, auch refs/jaira-local, und bei CREATE neu anmelden.
  - Als Sicherheit bleibt ein langsamer Takt von 30 s. Vorschlag aus AMJB8G, Berk hat dazu noch nichts gesagt.
  In einem Worktree liegen die Refs im gemeinsamen .git (git rev-parse --git-common-dir), nicht im Ordner des Worktrees.
  Nicht geprueft: das Ref-Format reftable, Windows, WSL auf /mnt/c, die CPU-Kosten des heutigen Takts.
definition-of-done: "Ein Move in einem anderen Worktree erscheint im offenen Board durch das Ereignis, nicht erst durch den Takt; Test"
tags:
  - concurrency
  - tui
blocked-by:
  - 01MASY05X6P152ZGE0N8MHERA9
related:
  - 01M8Q9EWPG7A45QT1PB4FWEF0J
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits:
  - b9986d6dd9dac9a389589dbb63b361ee2b6e7c5e
  - 29f5a0e47b8693d3a1edccb6c06de144fcaeb3a0
  - 158a50587961778696c19afa33f034d756d90147
  - d660161090c4e1566b0160d003722b75fd2356d9
created-at: 2026-12-26T19:42:40Z
updated-at: 2026-12-28T10:42:45Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-2831823
claimed-at: 2026-12-28T09:04:40Z
executed-by: opus-5-6 medium
outcome-what: "The board keeps one reading of the ticket refs (refsync.Refs) and lists from it on every 2s tick; it reads git again when a watcher on the shared .git (refs/ tree, packed-refs, reftable) reports a change, on its own writes and fetches, and after 30s at the latest."
outcome-why: "Every tick started 5-6 git processes, and a move made in another worktree showed only at the next tick."
outcome-resolves: "DoD 1+2: TestRefMoveInAnotherWorktreeShowsByEvent; 3: TestRefMoveShowsWithoutEvents; 4: 108 -> 2 git processes in 40s; 5: -race green. Checked: concurrency (Refs is immutable, writes never read it), error paths (failed read keeps the last state and retries), unusual input (reftable, new branch folders), permissions (nothing new trusted). Not tried: Windows, macOS, WSL /mnt/c."
review-summary: "Delta review from 29f5a0e47 (24 lines). The board now also watches the reftable folder in the git folder of its own worktree. In a clone with the reftable format a linked worktree keeps its HEAD there, so a checkout, a detach or a commit on a detached HEAD now reaches the open ticket's diff and commit list by event instead of after up to 30 s. The branch-and-HEAD test runs for both ref formats. The fix-now finding of the previous review is answered; the rest of the change was read whole in that review."
review-gaps: |-
  note: limit: race over internal/tui: left to CI - not run here, on the teamlead's word; the pull request is merged only when its full -race run is green. This review did not see the tests of internal/tui pass on 158a50587
  note: limit: a single road whose ref cannot be read once is skipped without an error (core/road/road.go LoadAll) and comes back with the next ref event or after 30 s, before after 2 s; the ticket says so
  note: limit: tried on Linux only; Windows, macOS and WSL /mnt/c are not, and where no file events come a change shows after up to 30 s, as the release note says
test-verdict: "pass: round 3 at 158a50587: the watcher, HEAD, idle and failure tests green with -race, reftable included; go vet and builds for linux, windows, darwin green; the packages' full runs were in rounds 1 and 2; not run on Windows, macOS, WSL /mnt/c"
hunt-verdict: "pass: stop-after-fix, no hunt in round 3"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: no blocker in the delta, the previous finding is closed by the code; without the new line the reftable test fails with 'no event' (tried). internal/wintrap and the core/role check pass; race over internal/tui: left to CI, not run here"
review-round: 3
review-verdict-gaps: |-
  note: limit: race over internal/tui: left to CI - not run here, on the teamlead's word; the pull request is merged only when its full -race run is green. This review did not see the tests of internal/tui pass on 158a50587
  note: limit: a single road whose ref cannot be read once is skipped without an error (core/road/road.go LoadAll) and comes back with the next ref event or after 30 s, before after 2 s; the ticket says so
  note: limit: tried on Linux only; Windows, macOS and WSL /mnt/c are not, and where no file events come a change shows after up to 30 s, as the release note says
review-check: "1. cd ~/projects/.worktrees/jaira-m822ae && go run ./cmd/jaira  2. open the ticket M822AE with Enter and scroll to its Progress: the notes of today are there  3. in a second terminal run: cd ~/projects/jaira && jaira note M822AE \"live probe\" - the note appears in the open ticket within about a second, no key pressed  4. there run: git pack-refs --all --prune, then jaira note M822AE \"live probe 2\" - it appears just as fast  5. leave the board alone for 20 seconds and watch pgrep -a git in the second terminal: at most a rare short git process, not several every 2 seconds"
stop-after-fix: "true"
given-back: 0 before round 3
---

# Das Board zeigt eine Ref-Aenderung sofort per Ereignis statt ueber den 2-Sekunden-Takt

## Definition of Done

- [x] Ein Move in einem anderen Worktree erscheint im offenen Board durch das Ereignis, nicht erst durch den Takt; Test
  proof: TestRefMoveInAnotherWorktreeShowsByEvent
- [x] Nach 'git pack-refs --all --prune' und nach 'git gc' kommen weitere Aenderungen noch als Ereignis an; Test
  proof: TestRefMoveInAnotherWorktreeShowsByEvent/pack-refs, /gc, /reftable (two rounds of packing each)
- [x] Kommt kein Ereignis (Beobachten nicht moeglich), zeigt das Board die Aenderung spaetestens nach 30 s; Test
  proof: TestRefMoveShowsWithoutEvents; refReadEvery in internal/tui/refwatch.go
- [x] Die Zahl der git-Prozesse im Leerlauf ist vorher und nachher gemessen und steht am Ticket
  proof: note 'measured idle': 108 -> 2 git processes in 40s; TestIdleTickStartsNoGit
- [x] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md
  proof: go test -race green: internal/tui, core/ticket, core/gitref, core/refsync, core/project; core/release/notes/M822AE.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 07:35 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 07:36 · alex** — first look: tick() in internal/tui/model.go reloads everything every 2s; git runs come from Store.List (Extra + Ahead in core/refsync), road.LoadAll, refMarks (Usable, Unsent, LostRaces). Idea: keep the 2s file rescan (stat only, needed on WSL /mnt/c), read git only on a ref event or after 30s; own writes and fetches always read fresh
- **2026-12-28 07:42 · alex** — decisions settled without a person: (1) the 2s tick stays for files (tickets, lanes, sessions, logbook: stat only, needed on WSL /mnt/c) but starts no git; git is read on a ref event, on the board's own writes and fetches, and after 30s. (2) the whole refs/ tree is watched, not only refs/jaira*: the open ticket's diff and commit list come from branches and were re-read every 2s too. (3) reftable has no files under refs/, so .git/reftable is watched as well. (4) idle before, measured on 12 ref-only tickets, 30s: 70 git processes, 5 per tick
- **2026-12-28 07:51 · alex** — measured idle, isolated clone, 12 tickets (11 ref-only, 1 as a file), both builds side by side, 40s after a 10s warm-up, git counted by a wrapper on PATH: before (0b17fc79c) 108 git processes = 6 per tick (54 for-each-ref objectname, 36 rev-parse, 18 for-each-ref refname); after 2 (the 30s net). Not counted: the fetch from the remote on its own timer.
- **2026-12-28 07:54 · alex** — dead end: a test with one move after pack-refs passes even when new folders are never watched, because the parent's CREATE event covers the first move; the test makes two moves per packing for that reason (checked by switching the re-watch off: it then fails)
- **2026-12-28 07:54 · alex** — waiting: go test -race of internal/tui, core/ticket, core/gitref, core/refsync (jaira queue, suite) since 07:54
- **2026-12-28 08:22 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 08:22 · alex** — critique: read the diff as a whole. Let stand: Refs as a value beside Syncer (a flag on the Syncer would let a write be judged by an old reading); the 2s file tick (needed where no file events come); session-file events also read git, as every tick did before
- **2026-12-28 08:22 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 08:22 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 08:22 · alex** — waiting: bug hunt (background agent) since 08:22
- **2026-12-28 08:28 · alex** — measured again on the committed build, side by side on two copies: 114 -> 2 git processes in 40s. Live latency 0.2-0.5s including the command itself.
- **2026-12-28 08:32 · alex** — bughunt: change: internal/tui/refwatch.go:67 - class: a change of HEAD that moves no ref under refs/ (git checkout of an existing branch, a commit on a detached HEAD, steps of a rebase) is filtered out as 'no ref', and the HEAD of a linked worktree (.git/worktrees/<name>/HEAD) is not watched at all, but diff and commit list of the open ticket fall back to the commits on this checkout (diffpane.go:348, signoff.go:125); example: checkout of a branch with a commit naming the ticket gives no event, and after the next tick the pane still says 'No diff yet', only a reload shows the commit: up to 30 s old instead of 2 s, unless the checkout also touches ticket files; edge, heals itself; ran: scratch test, checkout in the board's linked worktree, waited 2 s, tick, reload
- **2026-12-28 08:32 · alex** — bughunt: change: core/ticket/cache.go:25, core/ticket/store.go:1253 - class: a failed answer is remembered like a good one: CommonGitDir returns '' for 'git failed' too, and commonOnce keeps that for as long as the board is open; example: git fails on the first asking (or the board is opened before 'git init'), then works again: RepoStateDir stays on state/<tree> while the CLI uses repo/<clone>, so inbox acks and read marks of this board go to another folder than the CLI's, and startWatching gets no refs to watch; before the change the next call asked again; edge, needs a git failure at that one call; ran: scratch test with a failing git on PATH for the first call (board state/main-066d104f, CLI repo/main-e6111e71)
- **2026-12-28 08:32 · alex** — bughunt: change: internal/tui/model.go:574-584 - class: a failed read of the roads counts as a done one: only a failed ReadRefs resets refsAt, so roads are emptied and not asked for again at the next tick; example: for-each-ref on refs/jaira/roads fails once, all roads leave the Milestone Roadmap until the next ref event or up to 30 s, before the change the next 2 s tick brought them back; same for a single road that cannot be read, which road.LoadAll skips without an error (core/road/road.go:314); edge, heals itself; ran: scratch test with a git that fails only for roads (1 road, then 0, refsAt not zero, next tick 0)
- **2026-12-28 08:32 · alex** — hunt report: 3 findings, all change, none a blocker, as notes here | read whole: refwatch.go, refwatch_test.go, tui/refs.go, refsync/refs.go, refsync/local.go, gitref/local.go, ticket/cache.go; NOT read whole: model.go, refsync.go, store.go - only the diff and the functions around it and their callers | the hunter ran 'jaira show' in full before reading the role, so it had seen goal, outcome and notes: not a fully fresh look; held: 40 rounds of ref writes against parallel pack-refs lost no later event; not checked: macOS (kqueue opens a descriptor per file in a watched folder), Windows, WSL /mnt/c, an event-queue overflow or inotify limit (errors are dropped, the 30 s net is then all there is), -race
- **2026-12-28 08:32 · alex** — bughunt: done at b9986d6dd - 3 findings (3 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/gitref/local.go core/refsync/local.go core/refsync/refs.go core/refsync/refsync.go core/release/notes/M822AE.md core/ticket/cache.go core/ticket/store.go internal/tui/model.go internal/tui/refs.go internal/tui/refwatch.go internal/tui/refwatch_test.go
- **2026-12-28 08:33 · alex** — testing: class: an answer of git that failed is kept as if it were one (CommonGitDir memo, roads) - fix at the memo and at refsAt, not per caller; riding along: HEAD of the checkout is an event too, and a lost event (queue overflow) counts as a change
- **2026-12-28 08:33 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 08:35 · alex** — waiting: go test -race of internal/tui, core/ticket, core/project after the fix (jaira queue, suite) since 08:35
- **2026-12-28 09:00 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 09:00 · alex** — critique + optimize round 2: read the fix since b9986d6dd. gitwt.Dir was cut out of MainCheckout rather than written beside it; road.LoadAll still skips a single unreadable road without an error (as before this change), so that one comes back with the next event or after 30s
- **2026-12-28 09:00 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 09:00 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 09:00 · alex** — waiting: bug hunt round 2 (background agent) since 09:00
- **2026-12-28 09:03 · alex** — hunt report: 0 findings in the change since b9986d6dd | read whole: core/gitwt/gitwt.go (new to the list); read as a diff since the last round: core/ticket/cache.go, core/ticket/store.go, internal/tui/model.go, refwatch.go, refwatch_test.go, with reload, the tick, the event loop and their callers | tried and held: git failing on --git-common-dir while startWatching runs, the next ref change still came as an event (the answer was already kept from opening the board; a git that fails on every call up to and including startWatching was not tried: the 30 s net is then what is left). the hunter ran 'jaira show' in full before reading the role, so not a fully fresh look. not checked: macOS, Windows, WSL /mnt/c, a real event-queue overflow (read only), -race
- **2026-12-28 09:03 · alex** — bughunt: done at 29f5a0e47 - 0 findings (0 change, 0 pre-existing) in 5 modules, follow-up hunt since b9986d6dd; concurrency, error paths, input, permissions checked; files: README.md core/gitref/local.go core/gitwt/gitwt.go core/refsync/local.go core/refsync/refs.go core/refsync/refsync.go core/release/notes/M822AE.md core/ticket/cache.go core/ticket/store.go internal/tui/model.go internal/tui/refs.go internal/tui/refwatch.go internal/tui/refwatch_test.go
- **2026-12-28 09:03 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 09:03 · alex** — waiting: review (fresh agent) since 09:03
- **2026-12-28 09:15 · alex** — review: done at 29f5a0e47
- **2026-12-28 09:15 · alex** — review: fix-now: internal/tui/refwatch.go watchRefs - also watch <own>/reftable (r.add), where a linked worktree of a reftable clone has its HEAD, and run TestBranchAndHeadAreEvents for reftable too
- **2026-12-28 09:15 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 09:16 · alex** — stop-after-fix set by the worker: the fix is one watched folder and its test
- **2026-12-28 09:17 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 09:17 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 09:18 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 09:19 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 09:19 · alex** — waiting: review round 2 (fresh agent) since 09:19
- **2026-12-28 10:23 · alex** — race over internal/tui: left to CI (teamlead's word): the queued run was stopped before it started, not run here
- **2026-12-28 10:23 · alex** — review: done at 158a50587
- **2026-12-28 10:23 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 10:28 · alex** — report: the board shows a ref change by event (watcher on the shared .git) and asks git only then, at latest after 30 s; idle 108 -> 2 git processes in 40 s | signoff, context 77k of 1000k, cache warm 60 min after the last answer | whole suite: not run yet; the full -race run of internal/tui on 158a50587 was not made here (only the watcher, HEAD, failure and idle tests); idle count and live latency were measured before the third commit; not tried on Windows, macOS, WSL; branch not pushed; a person marks 2 steps: https://claude.ai/artifact/HhfN6g7Q8drSBQk2qaaUWB
- **2026-12-28 10:33 · alex** — Alex 2026-12-28 im Chat zu M822AE: 'Принимай'.
- **2026-12-28 10:38 · alex** — hunt report: 0 findings in the change since 29f5a0e47 | read whole: nothing new to the list; read as a diff: internal/tui/refwatch.go, refwatch_test.go, with the event loop in model.go, gitwt.Dir and fsnotify's inotify add | tried and held: git reads (status, log, for-each-ref, rev-parse) in a linked worktree of a reftable clone do not write its reftable folder, so the new watch cannot feed itself; read: a main checkout adds the same folder twice, which inotify keeps as one watch. the hunter ran 'jaira show' in full before reading the role, so not a fully fresh look. not checked: TestBranchAndHeadAreEvents was not run by this hunt (12 minutes in the heavy queue, stopped before it started) - left to the pull request's CI, whose git must know reftable or that half is skipped; macOS, Windows, WSL /mnt/c, -race
- **2026-12-28 10:38 · alex** — bughunt: done at 158a50587 - 0 findings (0 change, 0 pre-existing) in 1 module, follow-up hunt since 29f5a0e47; concurrency, error paths, input, permissions checked; files: README.md core/gitref/local.go core/gitwt/gitwt.go core/refsync/local.go core/refsync/refs.go core/refsync/refsync.go core/release/notes/M822AE.md core/ticket/cache.go core/ticket/store.go internal/tui/model.go internal/tui/refs.go internal/tui/refwatch.go internal/tui/refwatch_test.go
- **2026-12-28 10:39 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
