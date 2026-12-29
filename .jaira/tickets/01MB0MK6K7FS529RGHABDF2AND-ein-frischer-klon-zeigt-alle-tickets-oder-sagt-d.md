---
id: 01MB0MK6K7FS529RGHABDF2AND
title: "Ein frischer Klon zeigt alle Tickets oder sagt, dass welche fehlen"
status: in-progress
ready: true
creator: Sascha
goal: "Wer klont und jaira startet, sieht dasselbe Board wie alle anderen."
context: |-
  Ein einfacher Klon holt refs/jaira/* nicht. 'jaira list' und 'jaira next' zeigen dann nur Tickets mit Datei, gemeldet am 2026-12-29: 10 von 26, ohne ein Wort dazu.
  Seit 0.8.7 leben offene Tickets nur auf ihrem Ref, der Rest ist also der groessere Teil. Das trifft das Kernversprechen: klonen, starten, denselben Stand sehen.
  Heute hilft 'jaira fetch', aber niemand sagt es.
definition-of-done: "Der erste Befehl in einem Klon mit Remote, aber ohne refs/jaira/*, holt sie; Test mit frischem Klon"
tags:
  - refs
  - cli
blocked-by: []
related: []
commits:
  - d315c2a1243c557087bf27c4a512d4eb704820e7
  - 17153a8ba5afd3a3f6ffc62bfc2864d1ab7089c1
  - 0ae302a331f35accd5f4bb3b8d7e6410a5298c2d
  - cc01e084fed323925fc2dd3f126231f8c959c987
  - 5266d62985645feefd2286f54064c8caea0a67d6
  - 15d34cd0f787593853069654a0a83b37e610d89a
created-at: 2026-12-29T10:12:36Z
updated-at: 2026-12-29T14:48:39Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-2237067
claimed-at: 2026-12-29T13:00:59Z
outcome-what: "The first command in a clone that has never fetched refs/jaira/* fetches them once, at most 30 s (core/refsync/first.go, called from openStore); while no fetch has worked, every command, the board and the launcher say that tickets may be missing"
outcome-why: "a clone does not bring refs/jaira/*, so list and next showed 31 of 329 tickets without a word"
outcome-resolves: "all five items: fresh-clone test, one stderr line, same 15 git processes and no network afterwards, board and launcher, release note"
executed-by: opus-5-6 medium
review-summary: "none"
round: 6
back-from: testing
back-by: lane
back-count: "0"
review-gaps: "none in the corrections; first pass: own write-and-rename replaced by ticket.WriteAtomic"
test-verdict: "fail: whole touched packages still in the queue; stopped for the correction"
hunt-verdict: "fail: a url changed while a fetch runs marks a repository nobody fetched (core/refsync/first.go markFetched)"
---

# Ein frischer Klon zeigt alle Tickets oder sagt, dass welche fehlen

## Definition of Done

- [x] Der erste Befehl in einem Klon mit Remote, aber ohne refs/jaira/*, holt sie; Test mit frischem Klon
  proof: internal/cli/firstfetch_test.go TestTheFirstCommandInAFreshCloneShowsTheWholeBoard; core/refsync/first.go FirstFetch
- [x] Ist das Remote nicht erreichbar, sagt eine Zeile auf stderr, dass Tickets fehlen koennen und dass 'jaira fetch' sie holt; Test
  proof: internal/cli/firstfetch_test.go TestAnUnreachableRemoteIsSaidUntilAFetchWorked; internal/cli/fetch.go sayNotFetched
- [x] Danach startet jaira so schnell wie vorher; kein Netzaufruf bei jedem Befehl; Messung im Ticket
  proof: note 'measured on a clone of this board' (15 git processes and 0 network calls before and after); TestARemoteWithoutTicketsIsAskedOnce
- [x] Das TUI zeigt dasselbe; Test
  proof: internal/tui/firstfetch_test.go TestABoardInAFreshCloneShowsAllOrSaysSo
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/DF2AND.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 13:00 · Sascha** — Teamlead 2026-12-29: starts from master. Speed is a constraint of the project: no network call in the normal start, only once in a clone that has a remote and no refs/jaira/* at all. While you build run only the tests your change touches, whole packages once before the review and through 'heavy', never two at a time; CI runs the rest.
- **2026-12-29 13:01 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 13:03 · Sascha** — design (settled from code, 2026-12-29): openStore fetches refs/jaira once, synchronously, at most 30 s, when this clone has never fetched them. A marker in the clone's common .git dir (not ~/.jaira: that is keyed by path, and a second clone at the same path would inherit it) says fetched/tried/due plus the remote name. After ONE failed try no command waits again: each prints one stderr line until any fetch (background, 'jaira fetch', board) succeeds. JAIRA_NO_FETCH=1: no fetch, only the line.
- **2026-12-29 13:13 · Sascha** — measured on a clone of this board (server load ~20, before/after interleaved, 7 runs each): fresh clone, first 'jaira list': before 31 tickets, after 329 in 2.6 s (one fetch, 428 refs). Every later 'jaira list': before median 1265 ms / min 1011, after median 1339 / min 998 = noise; git processes 15 before and 15 after, network calls 0 and 0.
- **2026-12-29 13:14 · Sascha** — waiting: whole touched packages (heavy go test, background task) since 13:14
- **2026-12-29 13:59 · Sascha** — first run of the whole touched packages: gitref, ticket, release, wintrap ok; refsync, tui, cli hit go's 10 min limit at server load 15-22, no test had failed. waiting: the three again with -timeout 40m (background task) since 13:59
- **2026-12-29 14:00 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 14:00 · Sascha** — critique: core/gitref/gitref.go run: WaitDelay applies to every git, so one that worked but left a child holding its output (ssh ControlPersist, gc) becomes an error after 2 s - set Cancel and WaitDelay only with Limit, and take ErrWaitDelay as success; core/refsync/first.go: errors.Join is cut apart again by TrimPrefix in internal/cli/fetch.go - return the fetch's own error; internal/cli/fetch.go: a made-up FetchTask to read the switch - a refsync.FetchDisabled like snapshot.Disabled
- **2026-12-29 14:01 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 14:02 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 14:02 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 14:03 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 14:04 · Sascha** — testing, real binary at 0ae302a33 on clones of this board: two first commands in parallel both list 329 tickets, no warning, one mark left; unreachable remote: rc 0 and one line, the second command does not try again; 'jaira fetch' after the remote is back ends the line, 329 tickets; .git read-only: rc 0, 32 tickets and the line
- **2026-12-29 14:04 · Sascha** — waiting: bug hunt (background agent) and the touched packages through heavy (~/.cache/jaira-probes/DF2AND.*/pkgs2.txt) since 14:04
- **2026-12-29 14:14 · Sascha** — bughunt: change: blocker: core/refsync/first.go:89 (NeverFetched, case "") - class: where the mark is not about the remote used now, any ref under refs/jaira/ counts as "fetched from this remote", also refs that came from another remote or were made here; the same goes for a remote whose URL changes under the same name, because readFetchMark (first.go:51) compares the name only. Example: a fork is origin and holds one ticket of its own, then git config jaira.remote upstream (the command jaira itself advises): the mark becomes "fetched<TAB>upstream" although upstream was never asked, jaira list shows 1 ticket, the ticket on upstream is missing and no line says so. No background fetch started within the next seconds either, the 10-minute stamp of the old remote still holds. With an unreachable new remote it stays silent for good: the mark says fetched, so nothing ever warns. Against the comment at first.go:45-46 "refs of one remote are not those of another". TestTheFirstFetchIsRememberedPerCloneAndRemote covers only a fork without any jaira ref. ran: probe clone with fork+upstream, jaira list twice, exit 0, no stderr, cat .git/jaira/first-fetch = "fetched upstream"; same with remote dead (http://127.0.0.1:1/none) = "fetched dead"; same silence after git remote set-url origin <other repository>
- **2026-12-29 14:14 · Sascha** — bughunt: change: internal/cli/root.go:324 (openStore -> firstFetch -> fetchMilestones, internal/cli/fetch.go:53) - class: a command run with --dry-run writes into the working tree when it is the first in a clone; g.dryRun is not asked, although root.go:232 says such a command promised to write nothing and nudgeIfStale holds off for it. Holds for every command with --dry-run that opens the store (move, update, sync-tasks, ...). Example: jaira update --dry-run in a fresh clone fetches, writes .jaira/milestones/round-one-R060G3.md and then prints "nothing was written (--dry-run)"; FetchMilestones also runs milestone.Migrate, which moves old files and queues writes. ran: jaira update --dry-run in a fresh clone, then ls .jaira/milestones (file there)
- **2026-12-29 14:14 · Sascha** — bughunt: change: core/refsync/first.go:109 (FirstFetch) - class: the limit is given to each wait on its own, not to the command: HoldFetch waits up to limit, then Fetch gets the full limit again (gitref.Repo.Limit is per git process, plus 2 s WaitDelay), so the first command can take twice the "at most 30 seconds" of the release note and docs/COMMANDS.md. Example: a background fetch hangs and ends after 24 s without a mark, then the first jaira list waits 30 s more on the same dead remote. ran: hanging uploadpack, jaira fetch --background ended by SIGINT after 25 s, jaira list beside it took 56 s
- **2026-12-29 14:14 · Sascha** — hunt report: 3 findings, all change, 1 of them a blocker, as notes on DF2AND | read whole: core/gitref/gitref.go and local.go, core/refsync/first.go, schedule.go, send.go, core/bgrun, internal/cli/fetch.go and root.go, internal/tui/refs.go, the new tests; read in the parts around the change and its callers only, not whole: core/refsync/refsync.go, core/ticket/store.go, internal/tui/home.go, model.go, view.go, internal/cli/refs.go, README.md, docs/COMMANDS.md | not blind: the diff I printed held the ticket file, so I read its goal, context, definition of done and outcome, and commit subjects stood in my start context. Not confirmed: a second first-command that waits for the lock returns "nothing to do" (first.go:113) while the first one is still writing the milestone files, so it could list too few; 12 of 12 parallel runs with 26 milestones were right. Not tried: Windows (kill instead of interrupt), a real ssh or https remote, the test suite
- **2026-12-29 14:14 · Sascha** — bughunt: done at 0ae302a33 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/gitref/limit_test.go core/refsync/first.go core/refsync/first_test.go core/refsync/refsync.go core/refsync/schedule.go core/refsync/send.go core/release/notes/DF2AND.md core/ticket/store.go docs/COMMANDS.md internal/cli/fetch.go internal/cli/firstfetch_test.go internal/cli/root.go internal/tui/firstfetch_test.go internal/tui/home.go internal/tui/model.go internal/tui/refs.go internal/tui/view.go
- **2026-12-29 14:14 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 14:15 · Sascha** — correction: the mark names the repository behind the remote, not the remote's name. A clone whose mark is about another repository and that has refs says the line and starts no network itself (teamlead: a normal start asks the network only in a clone with no refs/jaira at all); the background fetch or 'jaira fetch' ends it. Known limit: a clone with refs from before this version has no mark, and its refs are taken as fetched.
- **2026-12-29 14:17 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 14:18 · Sascha** — critique: core/refsync/first.go markFetched: the repository's name is learned in Usable, which a fetch through Repo alone (settleName, internal/cli/name.go) need not have called - ask Usable there
- **2026-12-29 14:18 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 14:18 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 14:18 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 14:18 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 14:20 · Sascha** — waiting: bug hunt of the correction (background agent) and the touched packages through heavy (~/.cache/jaira-probes/DF2AND.*/pkgs2.txt) since 14:20
- **2026-12-29 14:39 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:179 - class: a long-lived Syncer caches the repository name (y.board, sync.Once) while git fetch reads the remote url anew each time, so after the url changes markFetched (first.go:71) and NeverFetched (first.go:84-98) write the mark under the OLD repository name; reachable from the open board, whose one syncer (internal/tui/model.go:506) fetches on a timer; example 1: board open on A, "git remote set-url origin B", jaira fetch marks B, the next board fetch overwrites it with "fetched A", and every new command says tickets may be missing although B was just fetched - again after each board fetch; example 2 (silent): board opened on B, url set to A, the board fetches A (prunes the refs of B, the mark still says "fetched B"), url set back to B: only refs of A are here and NeverFetched says false, so tickets are missing without a word; ran: scratch test in core/refsync with two bare remotes, one Syncer kept across set-url and a new one per command (example 1: NeverFetched true, want false; example 2: refs [a.git] under remote B, NeverFetched false, want true)
- **2026-12-29 14:39 · Sascha** — bughunt: change: core/refsync/first.go:135 - class: the mark is read, then written later without looking again, so a state another process wrote in between is lost; also first.go:90, :98 and :129; example: FirstFetch runs into its limit on a slow remote while a "jaira fetch" beside it (foreground, takes no HoldFetch) has worked: "failed" goes over "fetched", and commands say tickets may be missing until the next fetch works, although all refs are here; no blocker: a false warning that the next fetch ends; ran: scratch test in core/refsync, upload-pack slowed for the first fetch only, FirstFetch(4s) beside Repo.Fetch() (refs present, NeverFetched true, want false)
- **2026-12-29 14:39 · Sascha** — hunt report: 2 findings, both change, 1 blocker, as notes on DF2AND | read as a diff since 0ae302a33 with its surroundings: core/gitref (run, Usable, boardName, Fetch, classify), core/refsync (first.go whole, refsync.go, schedule.go), internal/cli/fetch.go and root.go, internal/tui refs/model/home where they use the mark; no module read whole | not checked: Windows (kill instead of interrupt at the limit), and the board process itself - the first finding was run on the Syncer it uses, not through the TUI
- **2026-12-29 14:39 · Sascha** — bughunt: done at 5266d6298 - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/gitref/limit_test.go core/refsync/first.go core/refsync/first_test.go core/refsync/refsync.go core/refsync/schedule.go core/refsync/send.go core/release/notes/DF2AND.md core/ticket/store.go docs/COMMANDS.md internal/cli/fetch.go internal/cli/firstfetch_test.go internal/cli/root.go internal/tui/firstfetch_test.go internal/tui/home.go internal/tui/model.go internal/tui/refs.go internal/tui/view.go
- **2026-12-29 14:40 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 14:44 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 14:44 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 14:44 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 14:44 · Sascha** — waiting: third reading (background agent) and the touched packages through heavy (~/.cache/jaira-probes/DF2AND.*/pkgs2.txt) since 14:44
- **2026-12-29 14:47 · Sascha** — bughunt: change: blocker: core/refsync/first.go:93 - class: the mark names the url as read after the fetch, not the one git fetched from, so a url changed while a fetch runs marks a repository nobody fetched; example: a fetch from a is running, 'git remote set-url origin b', the fetch ends: the mark says 'fetched b', the clone holds only a's refs, NeverFetched is false, so no first fetch and no warning until a later fetch from b works (never, if b is unreachable). The window is the length of one fetch. The round before got this case right for a process that asked the url before its fetch; it was wrong only for a long-lived one. Reading the url before and after the fetch and marking only when both agree covers both directions. blame: 15d34cd0f; ran: scratch test whose remote.origin.uploadpack runs set-url and then git-upload-pack (go test -overlay, exit 1: mark is b, refs are a's)
- **2026-12-29 14:47 · Sascha** — bughunt: change: core/refsync/first.go:139 - class: a fetch that works beside FirstFetch is still reported as missing at one of its exits, the others now ask again; example: another process writes 'fetched' between the last read in NeverFetched (line 125) and the read in line 139: state is hasFetched, which is != notFetched, so ErrNotFetched is returned and the command warns that tickets may be missing although they are here. Tiny window, one false line, nothing is lost: an edge, no blocker. blame: d315c2a12; read
- **2026-12-29 14:47 · Sascha** — hunt report: 2 findings, both change, 1 blocker, as notes on this ticket | read as a diff with everything around it: core/refsync/first.go (whole), refsync.go (Usable, New, fetch), schedule.go HoldFetch, gitref Fetch/Board/UsableBoard/run, ticket LockFile, callers in internal/cli/fetch.go, root.go, internal/tui model.go, refs.go, home.go; the three new tests pass 5 times with -race | not checked: Windows; the race at first.go:139 was read, not reproduced. The session's start text showed me the five latest commit subjects of this branch before I began, so I was not entirely without the author's frame
- **2026-12-29 14:47 · Sascha** — bughunt: done at 15d34cd0f - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/gitref/limit_test.go core/refsync/first.go core/refsync/first_test.go core/refsync/refsync.go core/refsync/schedule.go core/refsync/send.go core/release/notes/DF2AND.md core/ticket/store.go docs/COMMANDS.md internal/cli/fetch.go internal/cli/firstfetch_test.go internal/cli/root.go internal/tui/firstfetch_test.go internal/tui/home.go internal/tui/model.go internal/tui/refs.go internal/tui/view.go
- **2026-12-29 14:48 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 14:48 · Sascha** — decision (worker 2026-12-29): the mark goes back to naming the remote, not the repository behind its url. All blockers of rounds 2 and 3 came from the url: it changes under an open board and under a running fetch. The name a process fetches from never does, so the caching, the asking again and the lock around it go. What round 1 showed stays covered: 'git config jaira.remote upstream' in a clone of a fork says that tickets may be missing. Known limit: 'git remote set-url' to another repository under the same name says nothing until the next fetch, at most ten minutes later in the background, as git itself keeps the old remote-tracking branches there.
