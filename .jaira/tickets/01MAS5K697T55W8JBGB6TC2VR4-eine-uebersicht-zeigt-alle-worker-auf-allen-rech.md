---
id: 01MAS5K697T55W8JBGB6TC2VR4
title: Eine Uebersicht zeigt alle Worker auf allen Rechnern der Person
status: testing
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
updated-at: 2026-12-27T16:36:06Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-1221894
claimed-at: 2026-12-27T16:16:57Z
executed-by: opus-5-6 medium
outcome-what: "The listener sends each confirmed computer of the person one encrypted list of its workers; 'jaira worker overview [--json]' and the Overview's Workers tab in jaira web show all workers of all projects and computers, quiet computers as last heard."
outcome-why: Workers on a second computer were visible nowhere but there.
outcome-resolves: "Computer, project, ticket, lane, since, state and waiting per worker, in web and CLI; 30-minute mark; refs hold nothing in the clear. The three critique findings are done."
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "inlined a closure in web.go that only forwarded; the hub and the overview share ProjectNames, projectRoots and boardReadable instead of a second copy; left as they are: the slots pattern of lookAll repeated for projects (four lines), the cockpit's own worker list below the new one (it alone has the last report)"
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
  proof: TestTheOverviewSurvivesWhatGoesWrong, TestAClockThatIsAheadIsNotTakenForNews, TestTheOverviewOfAnotherComputer (no listener, two clones, offline, control characters), TestTheOverviewHoldsAllProjectsAndNamesWhatItCannotRead; no key: overview.go Computers returns none on fs.ErrNotExist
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
