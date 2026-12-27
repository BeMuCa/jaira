---
id: 01MAS5K697T55W8JBGB6TC2VR4
title: Eine Uebersicht zeigt alle Worker auf allen Rechnern der Person
status: critique
ready: true
creator: Sascha
goal: "Ein Blick zeigt, was gerade wo laeuft und was auf die Person wartet, am Handy wie beim Teamlead."
context: |-
  Heute zeigt der Overview nur die Worker, die eine Cockpit-Session auf ihrem eigenen Rechner sieht. Was auf einem zweiten Rechner laeuft, steht dort nicht.
  Wunsch: Alex am 26.12.2026, 'was passiert gerade und wo'.
  Grundlage: die Rueckmeldungen aus MXTWXJ. Sie kommen nur bei Ereignissen; ein Rechner, der still ist, muss deshalb als 'zuletzt gehoert um' erscheinen und nicht als laufend.
definition-of-done: "Je Worker: Rechner, Projekt, Ticket, Lane, seit wann, Zustand, wartet auf die Person ja oder nein; im Web und als jaira-Befehl mit --json; Test"
tags:
  - web
  - cockpit
blocked-by:
  - 01MAS5K1QEDG315CX6XGMXTWXJ
related:
  - 01MAS2NFNPP34HNDCVZARJFNYS
commits: []
created-at: 2026-12-26T12:35:46Z
updated-at: 2026-12-27T16:56:12Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-1614382
claimed-at: 2026-12-27T16:48:36Z
executed-by: opus-5-6 medium
outcome-what: "The listener sends each confirmed computer of the person one encrypted list of its workers; 'jaira worker overview [--json]' and the Overview's Workers tab in jaira web show all workers of all projects and computers, quiet computers as last heard."
outcome-why: Workers on a second computer were visible nowhere but there.
outcome-resolves: "Computer, project, ticket, lane, since, state and waiting per worker, in web and CLI; 30-minute mark; refs hold nothing in the clear. The findings of both hunts are fixed, each with a test."
review-summary: none
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "first pass: inlined a closure in web.go that only forwarded; the hub and the overview share ProjectNames, projectRoots and boardReadable. Second pass (fix after the hunt): nothing to remove; left: the cockpit's own worker list below the new one (it alone has the last report)"
test-verdict: "pass: affected tests green on 0580cf5b2 (wintrap, core/web, core/remote, core/role shipped, internal/cli overview/worker/listen; core/role AnotherComputer and core/inbox before the last small edits), page tests 170 of 170, screenshots 390 and 1440 px without overflow; whole suite: not run yet. Real binary, two homes, one bare remote: the laptop shows the server's worker from outside any project, a dialog as waiting; a computer without a listener as 'nothing heard'; remote gone: last state stays, reason named, exit 0; a listener and a command from the same computer at once: both lines arrive; nothing in the clear on the refs; a project whose git hangs is named after 60 s and the rest is shown"
hunt-verdict: "fail: 2 change findings of the follow-up hunt, both blockers: a remote that hangs hides the last state, and a board counts as having a ticket through the worktree's copy"
---

# Eine Uebersicht zeigt alle Worker auf allen Rechnern der Person

## Definition of Done

- [x] Je Worker: Rechner, Projekt, Ticket, Lane, seit wann, Zustand, wartet auf die Person ja oder nein; im Web und als jaira-Befehl mit --json; Test
  proof: core/web/workers.go WorkerRow; internal/cli/workers_overview.go newWorkerOverviewCmd; core/web/ui WorkersView.svelte; TestTheOverviewHoldsAllProjectsAndNamesWhatItCannotRead, TestTheOverviewOfAnotherComputer, TestAWorkerOnAnotherComputer (sees), TestOnlyASignedLookReadsTheWorkers
- [x] Ein Rechner ohne Nachricht seit einer festen Zeit ist als 'zuletzt gehoert um' markiert; Test
  proof: core/remote/overview.go QuietAfter 30 min; TestAComputerTellsOfAllItsWorkers, TestTheOverviewOfAnotherComputer (quiet, 'last heard')
- [x] Projektnamen und Tickets eines Rechners sieht nur die Person selbst, nie jemand anderes auf dem Ref; Test
  proof: TestOnlyThePersonReadsTheOverview (another person and an unconfirmed key see nothing); TestAWorkerOnAnotherComputer reads the real git refs for ticket, title, project, question; web: TestOnlyASignedLookReadsTheWorkers
- [x] Bei 390 und 1440 px ohne seitliches Scrollen, hell und dunkel, mit Screenshots geprueft
  proof: headless Chromium with mocked API, 390 and 1440 px, light and dark: no element wider than the screen, four screenshots looked at
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/TC2VR4.md
- [x] Der Ref wird durch die Uebersicht nicht laenger: ein neuer Stand ersetzt den alten, und ein Wechsel nur zwischen working und idle geht hoechstens alle 10 Minuten hinaus; Test
  proof: core/remote/overview.go isDue, remote.go post(replaces); TestTheOverviewIsOneLineAndNotSentWithEveryTurn
- [x] Raender: kein Schluessel, kein anderer Rechner, kein Listener dort, Remote weg, ein Projekt nicht lesbar, zwei Klone eines Repos, Uhr des anderen Rechners falsch, Steuerzeichen im Text: je Fall eine richtige Zeile oder ein benanntes Problem, der Rest bleibt sichtbar; Tests
  proof: TestTheOverviewSurvivesWhatGoesWrong, TestAClockThatIsAheadIsNotTakenForNews, TestTheOverviewOfAnotherComputer (no listener, two clones, offline, control characters, clone without refs), TestTheOverviewHoldsAllProjectsAndNamesWhatItCannotRead, TestAWorkerIsShownByTheBoardThatHasItsTicket, TestAWorkerInAWorktreeIsShownByTheBoardOfItsTicket, TestARemoteThatHangsHidesNothing, TestAProjectThatHangsHidesNoOther, TestALookThatWasCutOffIsNoNews; no key: workersOf passes over fs.ErrNotExist
- [x] Regel: lieber einen laufenden Worker als 'zuletzt gehoert' zeigen als einen stillen als laufend
  proof: ADR 0082 decision 3; TestAComputerTellsOfAllItsWorkers; core/web/ui model/workers.test.ts 'never among those that run'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/remote: event kind 'workers' with a list, sent by the listener when it changed, replacing its last one on the ref
- [x] core/remote: read what each other computer said last, with the time heard and quiet
- [x] internal/cli: rows of a project given by its folder instead of the process's own
- [x] internal/cli: 'jaira worker overview' over all projects, --json
- [x] core/web and internal/cli: POST /api/workers for a signed look
- [x] page: list above the cockpit's in the Workers tab, build dist
- [x] tests, among them real git refs that hold no name in the clear
- [x] screenshots 390 and 1440 px, light and dark
- [x] ADR, COMMANDS.md, README, teamlead role, release note

## Progress
- **2026-12-27 16:17 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 16:19 · Sascha** — decisions (worker 2026-12-27), none of them needs the person:
1. Source: 'jaira worker listen' sends one snapshot of all its workers, only when something changed, to every CONFIRMED computer of the person (jaira people trust), not only to those allowed to start workers: seeing is less than starting. It replaces its predecessor on the control ref, so it costs one line there. No heartbeat, as the context says: news come on events only.
2. A computer that does not run 'jaira worker listen' is listed as 'nothing heard'. No second transport.
3. Quiet after 30 minutes: longer than the 10 minutes jaira web may take to fetch a project nobody looks at.
4. Command: 'jaira worker overview' over all projects of this computer, from any folder. Web: the Overview's Workers tab, above what the cockpit says. jaira web reads it itself, no cockpit needed.
5. Web access as for the Summary: only to a signed look of a registered phone, because any account on the computer reaches the port and the board pages are readable through the proxy.
6. The project name never travels: the reader names the project after its own clone. A project without a clone here is therefore not shown.
7. waits for the person = dialog, question, or ticket in a person's lane.
- **2026-12-27 16:33 · Sascha** — TestAComputerAllowedLaterIsGreeted was changed: a confirmed but not allowed computer now learns this one's name through the list of workers (decision 1). It still gets no greeting and no command of it is carried out. Test runs of internal/cli that build a web hub must use testWebHub: newWebHub alone starts the test binary as its fetch.
- **2026-12-27 16:33 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 16:33 · Sascha** — critique: three findings, all about cost and shape, none about behaviour: see review-summary
- **2026-12-27 16:33 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 16:35 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 16:35 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 16:36 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 16:36 · Sascha** — waiting: bug hunt (background agent) since 16:36
- **2026-12-27 16:41 · Sascha** — bughunt: change: blocker: internal/cli/workers_overview.go:176 - class: several boards in one repository, whose workers are all given to whichever root comes first in the list (counted[f.common]), although workersOf joined them only with the tickets of that one board; example: boards app/ and site/ in one repository without a remote, a worker of a site ticket in signoff: with roots [site, app] it is project=site lane=signoff waits=true, with [app, site] it is project=app, title and lane empty (the page says "off the board"), waits=false - the worker that waits for the person is not shown as waiting, and one that is gone in the middle of its ticket would be left out (read: a ticket that is not found counts as finished). ran: scratch test with workersOverview over both orders (go test ./internal/cli)
- **2026-12-27 16:41 · Sascha** — bughunt: change: blocker: core/remote/listener.go:531 (with 585-605 and internal/cli/workers.go lookAll) - class: a look that was cut off by its context is taken for a true list of workers and sent: every record then reads "unknown", Look returns no error, and flush posts without the context; the same rows come out of workersOverview when the 25 s of core/web/workers.go:59 are over; example: Ctrl-C on "jaira worker listen" while it looks at the workers: the last line the other computer gets turns a worker at a dialog (dialog, waits=true) into unknown, waits=false, and adds a worker long gone whose ticket is in done; the listener has ended, so nothing corrects it. ran: scratch test, Listener with the real remoteHost, one Tick, then Tick with a cancelled context (returns nil), read back on the laptop with workersOverview
- **2026-12-27 16:41 · Sascha** — bughunt: change: internal/cli/workers_overview.go:257 - class: whether the remote is asked depends on the peers this clone already knows, so a clone whose refs are missing or older than the other computer's key never fetches, and nothing is said; example: a project whose clone has no jaira refs yet: "worker overview" lists 0 computers and 0 problems, on every run, and 1 computer after a git fetch of refs/jaira. remoteNode() has a guard for it (HasRefs), workersOf has none. Any other jaira command that fetches in that clone heals it. ran: scratch test, workersOverview(fetch=true) twice, then git fetch, then again
- **2026-12-27 16:41 · Sascha** — bughunt: change: internal/cli/workers_overview.go:150 - class: one project whose git or disk is slow or hangs holds up the whole overview: wg.Wait has no bound, and the context reaches only the questions to Herdr, not git, the store or the fetch; example: git slow in one of two projects, a deadline of 1 s: the answer came after 96 s, with no problem named. On the page the request gives up after 30 s, so no worker of any project is shown, and each refresh starts the same look again. The hub bounds its projects for this very case (answerWithin, core/web/hub.go:26). ran: scratch test with a git wrapper that sleeps 12 s per call in one project
- **2026-12-27 16:41 · Sascha** — bughunt: change: core/web/ui/src/pages/waiting/model/workers.ts:38 and internal/cli/workers_overview.go:112 - class: a worker whose state is unknown is treated as one that runs: only "gone" rows are left out when the ticket is finished or the same was started again, and the page puts every other state under "Running"; example: a record of a Herdr that does not answer any more, its ticket in done: it stays in the overview as unknown and stands under "Running" as "state not known", beside a newer worker of the same ticket too. "worker ls" lists it as well, but claims nothing about running. ran: scratch test (row lane=done state=unknown) and groupsOf in node ("Running: X state not known")
- **2026-12-27 16:41 · Sascha** — hunt report: 5 findings, all 5 change, 2 of them blockers, as notes on TC2VR4 | read whole: core/remote, core/inbox/control.go, core/web (web.go, hub.go, key.go, phone.go, workers.go), internal/cli workers*.go and web.go, the waiting page parts (workers, OverviewView, WorkersView; WaitingPage.svelte up to line 290 and its diff); as a diff only: README.md, docs/COMMANDS.md, jaira-teamlead/SKILL.md; tests workers_overview_test.go and overview_test.go read | not checked: the built files under core/web/ui/dist against their source, shipped.sha256, remoteworker_test.go, remote_test.go and web_test.go beyond what the scratch tests used, the page in a real browser or on a phone, Windows
- **2026-12-27 16:41 · Sascha** — bughunt: done at 73af368ff - 5 findings (5 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/control.go core/release/notes/TC2VR4.md core/remote/listener.go core/remote/overview.go core/remote/overview_test.go core/remote/remote.go core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/role/remoteworker_test.go core/shipped/shipped.sha256 core/web/hub.go core/web/key.go core/web/phone.go core/web/ui/dist/assets/index-CAMwgCp9.css core/web/ui/dist/assets/index-DhDIIZvN.css core/web/ui/dist/assets/index-vcB1RWci.js core/web/ui/dist/index.html core/web/ui/src/pages/waiting/api/workers.ts core/web/ui/src/pages/waiting/model/workers.test.ts core/web/ui/src/pages/waiting/model/workers.ts core/web/ui/src/pages/waiting/ui/OverviewView.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/ui/src/pages/waiting/ui/WorkersView.svelte core/web/web.go core/web/web_test.go core/web/workers.go docs/COMMANDS.md docs/adr/0082-sync-overview-of-all-workers.md internal/cli/web.go internal/cli/workers.go internal/cli/workers_overview.go internal/cli/workers_overview_test.go internal/cli/workers_remote.go
- **2026-12-27 16:43 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 16:46 · Sascha** — fix after hunt 1, all five: (1) of several boards in one repository the one that has the ticket shows the worker; (2) a look whose context ended is an error, so the listener sends no list; (3) the command always fetches, also where no other computer is known; (4) each project is looked at on its own, one that hangs is named and joined by the next look, not started twice; page 20 s, command 1 min; (5) unknown is a group of its own on the page, and is left out once the ticket is finished or the worker was started again. With a remote two boards in one repository share the ticket refs, so (1) has no twin on the other computer's side.
- **2026-12-27 16:46 · Sascha** — AGENTS.md and CLAUDE.md are changed in this worktree by jaira itself (its block went 0.6.3 -> 0.8.0 when the hunter wrote a note). Not part of this ticket, not committed, not reverted.
- **2026-12-27 16:46 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 16:47 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 16:47 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 16:47 · Sascha** — waiting: bug hunt 2 (background agent) since 16:47
- **2026-12-27 16:51 · Sascha** — bughunt: change: blocker: internal/cli/workers_overview.go:319-328 (with 322 the shared slots, 200 the answer) - class: a remote that hangs instead of failing (host behind a VPN that is down, dropped packets, slow ssh) hides what was already known: the rows of this computer are read before the fetch, but they are only handed over when the fetch has ended, and Repo.Fetch has no time bound. After the minute of 'jaira worker overview' the whole project is left out, its last state and its workers here too. Six such fetches also hold all slots, so every further project with a healthy remote is left out as well. docs/COMMANDS.md says for a remote that does not answer 'named and the last state shown'. Example: a worker here at a dialog (waits=true): without a fetch it is listed after 0.2 s, with a hanging remote the answer is 0 workers and 'it did not answer in time'; with six hanging projects the same for a seventh whose remote answers. jaira web is not hit, it does not fetch here. ran: scratch tests, core.sshCommand='sleep 25; false' on the clone, deadline 12 s; six such clones plus a healthy one, deadline 8 s
- **2026-12-27 16:51 · Sascha** — bughunt: change: blocker: internal/cli/workers_overview.go:239 (r.Lane != "" as 'has the ticket') - class: a board counts as having a ticket that it does not have: workerRows takes the lane from the copy in the worker's worktree (newestCopy, internal/cli/workers.go), and that copy is the one of the board at the top of the repository, whichever board asked. So with one board at the top and one in a folder below, both have a lane and the first in the list wins. Example: boards repo/ and repo/site/, no remote, a worker with a worktree on a ticket of repo/: with roots [repo, site] it is project=repo title='Root ticket', with [site, repo] it is project=site and the title is empty; its lane is also judged by the lanes of site. Hits only workers whose worktree exists and that are not gone; two boards side by side (app/, site/) are right. The test for this has records without worktree=. ran: scratch test with a real git worktree, workers() over both orders
- **2026-12-27 16:51 · Sascha** — hunt report: 2 findings, both change, both blockers, as notes on TC2VR4 | no module read whole (follow-up hunt); as a diff since 73af368ff with the code around it: internal/cli workers_overview.go, workers.go, workers_remote.go, web.go, workers_overview_test.go, core/web/workers.go, model/workers.ts and its test, docs/COMMANDS.md, AGENTS.md and CLAUDE.md (AGENTS.md only of the two) | not checked: the built page beyond that it holds the new group, the page in a browser, Windows, the race detector; the hunter saw the ticket's text and notes before it read the skill, so its eyes were not fully fresh
- **2026-12-27 16:51 · Sascha** — bughunt: done at 0580cf5b2 - 2 findings (2 change, 0 pre-existing) in 4 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md README.md core/inbox/control.go core/release/notes/TC2VR4.md core/remote/listener.go core/remote/overview.go core/remote/overview_test.go core/remote/remote.go core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/role/remoteworker_test.go core/shipped/shipped.sha256 core/web/hub.go core/web/key.go core/web/phone.go core/web/ui/dist/assets/index-2I-vFMNx.js core/web/ui/dist/assets/index-CAMwgCp9.css core/web/ui/dist/assets/index-DhDIIZvN.css core/web/ui/dist/assets/index-vcB1RWci.js core/web/ui/dist/index.html core/web/ui/src/pages/waiting/api/workers.ts core/web/ui/src/pages/waiting/model/workers.test.ts core/web/ui/src/pages/waiting/model/workers.ts core/web/ui/src/pages/waiting/ui/OverviewView.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/ui/src/pages/waiting/ui/WorkersView.svelte core/web/web.go core/web/web_test.go core/web/workers.go docs/COMMANDS.md docs/adr/0082-sync-overview-of-all-workers.md internal/cli/web.go internal/cli/workers.go internal/cli/workers_overview.go internal/cli/workers_overview_test.go internal/cli/workers_remote.go
- **2026-12-27 16:52 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 16:56 · Sascha** — fix after hunt 2: (1) the remotes are asked before the look, each for 10 s and on its own, the git of one that hangs is ended; then every project is read, so what was known is always shown. gitref.Repo got a Context for that. (2) which board has a ticket is read off the board's own list, not off the row's lane. Two boards in one repository with a common remote both hold every ticket: there the first in the list shows the worker, with the right title and lane.
- **2026-12-27 16:56 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
