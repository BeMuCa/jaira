---
id: 01MAM0435MXT5C8GD8KZWCTRBP
title: "jaira queue verteilt schwere Laeufe nach gemessener Last statt einzeln"
status: testing
ready: true
creator: Sascha
assignee: Sascha
context: |-
  Am 2026-12-24 wurde die eine Schlange fuer schwere Laeufe selbst zum Engpass: Last nur 5 auf 4 Kernen, aber sieben Laeufe warteten bis zu 19 Minuten, die meisten klein. Eine Landung wartete 28 Minuten fuer 59 Sekunden Lauf.
  Vorschlag des zweiten Teamleads: neben dem einen schweren Lauf zwei kleine zulassen, nur solange die Last niedrig ist; wer zuerst kommt, ist zuerst dran.
  Offen: woran jaira einen kleinen Lauf erkennt (Angabe beim Aufruf oder gemessene Zeit) und ab welcher Last die leichte Spur zu ist.
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MAKPMBPGZG0MQ15F96DPRT1V
commits: []
created-at: 2026-12-24T12:23:56Z
updated-at: 2026-12-24T15:31:49Z
updated-by: Sascha
goal: "Tests, Videos und Builds aller Sessions lasten den Rechner gut aus, ohne ihn zu ueberladen: jaira kennt die Last jeder Art von Lauf und startet nur, was noch hineinpasst."
claimed-by: NVV6MG-872276
claimed-at: 2026-12-24T14:02:17Z
question: ""
outcome-what: "jaira queue plans heavy runs by the measured cores and memory of their kind (--as); small runs start at once; jaira queue shows load, place, wait and reason; role texts and docs name the kinds; cores measured on a crowded machine only raise the plan"
outcome-why: "one line for every heavy run was the bottleneck: small runs waited up to 19 minutes on a machine with free cores"
outcome-resolves: "all ten items, see their proofs; both critique findings answered. Open: macOS and Windows are vetted, not run"
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "loads.json now goes through ticket.WriteAtomic/ReadAtomic instead of a copy of that dance; left load_other.go (9 lines): without it the package no longer builds where jaira is not released; left Acquire's two callbacks: the reason for a remembered command has to be said before the wait; nothing else here reads cores or memory"
---

# Kleine Testlaeufe warten nicht hinter grossen: zweite, leichte Spur in 'jaira queue'

## Definition of Done

- [x] Wer einen schweren Lauf startet, nennt seine Art: 'jaira queue run --as video <befehl>' (suite, video, build, ...); ohne Art gilt ein Lauf als klein und startet sofort, ausser der Rechner ist wirklich voll; Test (decision Alex 2026-12-24)
  proof: internal/cli/queue.go --as; TestQueueSmallRunsPassTheHeavyOnes, TestAdmit 'a small one waits on a full machine'
- [x] jaira misst jeden Lauf samt Kindprozessen (genutzte Kerne, hoechster Speicher, Dauer) und merkt sich die Werte je Art und Rechner; der naechste Lauf dieser Art wird danach eingeplant, vor der ersten Messung nach einem vorsichtigen Startwert; Test
  proof: core/queue/run_unix.go usage, run_windows.go jobUsage, learn.go; TestARunIsMeasuredWithItsChildren, TestLearn
- [x] Gestartet wird, was in die freien Kerne und den freien Speicher passt: zwei Videos, die zusammen zu viel sind, laufen nacheinander, kleine Testlaeufe daneben; Test
  proof: core/queue/queue.go admit; TestAdmit 'two videos are too much together', 'a suite fits beside a video', 'a small one goes past them all'
- [x] Schwere Laeufe laufen mit niedriger Prioritaet und lassen kleine vor; unter den schweren ist zuerst dran, wer zuerst kam, und keiner wartet endlos; Test
  proof: core/queue/run_unix.go niceness/nicenessSmall, TestQueueRunsAtLowPriority; TestAdmit 'nobody overtakes an earlier heavy one', 'but not for ever'
- [x] 'jaira queue' zeigt je Lauf Art, erwartete und tatsaechliche Last und den Grund des Wartens; ein Teamlead sieht damit vor dem Start, was ein Lauf kosten wird (--json)
  proof: internal/cli/queue.go newQueueCmd; TestQueueShowsTheLineAndForgetsTheDead, TestQueueSmallRunsPassTheHeavyOnes
- [x] Laeuft auf Linux, macOS und Windows; was dort nicht messbar ist, faellt auf den Startwert zurueck; Test
  proof: core/queue/load_linux.go, load_darwin.go, load_windows.go; TestAdmit 'a machine that tells nothing', TestTheMachineIsRead. Tests run on Linux only; darwin and windows pass go vet, their run is CI's
- [x] Rollentexte sagen, welche Laeufe durch die Schlange gehen und mit welcher Art, Video-Rendern eingeschlossen; docs/COMMANDS.md und core/release/notes/WCTRBP.md
  proof: core/role/builtin/jaira-worker/SKILL.md 'Heavy runs go through the queue', jaira-role-pr, jaira-role-tester, jaira-teamlead; docs/COMMANDS.md; core/release/notes/WCTRBP.md
- [x] Niemand muss etwas einstellen oder absprechen: die Grenze kommt aus Kernen und Speicher des Rechners, auch Last von Programmen ausserhalb der Schlange zaehlt; Test (decision Alex 2026-12-24)
  proof: core/queue/load.go meter, admit; TestAdmit 'programs outside the queue count', 'memory taken outside counts', TestTheMachineIsRead
- [x] War ein als klein gestarteter Lauf in Wahrheit schwer, merkt jaira sich das und stellt denselben Befehl beim naechsten Mal in die Schlange, mit einer Zeile warum; Test (decision Alex 2026-12-24)
  proof: core/queue/learn.go heavy, Commands; TestLearn, TestQueueRemembersAHeavyRunCalledSmall
- [x] Wer warten muss, erfaehrt Platz und geschaetzte Wartezeit; die Rollentexte sagen dem Worker, was er dann tut: den Lauf in der Schlange lassen, an Unabhaengigem weiterarbeiten, im Ticket erst mit dem Ergebnis weitergehen; keine Tests weglassen
  proof: internal/cli/queue.go waitText, queue.go Ahead, TestAhead, TestQueueShowsTheLineAndForgetsTheDead; jaira-worker/SKILL.md 'leave it in the queue'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/queue/load*.go: Rechner lesen (Kerne, belegte Kerne, Speicher gesamt/frei): Linux /proc, macOS sysctl+vm_stat+loadavg, Windows GetSystemTimes+GlobalMemoryStatusEx; nicht lesbar = Startwert
- [x] run_unix.go/run_windows.go: Lauf samt Kindern messen (ps rss,time bzw. Job-Objekt), laufend in den Eintrag schreiben, am Ende je Art in loads.json lernen; klein gestartet und schwer gewesen = Befehl merken
- [x] queue.go: run.lock faellt weg, Zulassung unter registry.lock: schwere streng nach Reihenfolge und nur wenn Kerne und Speicher reichen, der erste schwere startet immer wenn sonst nichts schweres laeuft; kleine sofort, ausser der Rechner ist voll
- [x] internal/cli/queue.go: --as, Anzeige mit Art, erwarteter und tatsaechlicher Last, Wartegrund, Platz und Wartezeit; --json mit running als Liste und den gelernten Arten
- [x] Tests: Zulassung als Tabelle mit festem Rechner, Messen/Lernen und Neueinstufung ueber das echte Binary, vorhandene Tests auf --as umstellen
- [x] Rollentexte, docs/COMMANDS.md, README, core/release/notes/WCTRBP.md, DPRT1V-Zeile angleichen

## Progress
- **2026-12-24 12:58 · Sascha** — decision (teamlead 2026-12-24): the caller says --light, jaira does not guess from the measured time. Starts on feat/dprt1v once DPRT1V's three give-back fixes are committed: both change core/queue.
- **2026-12-24 12:59 · Sascha** — decision (Alex 2026-12-24): goes ahead when its turn comes; the load is to be levelled out and jaira itself is to fill the machine. Read by the teamlead as: a default from cores and free memory, no setting needed.
- **2026-12-24 13:00 · Sascha** — decision (Alex 2026-12-24): not a fixed number of tasks side by side but by the load of each kind. Example from Alex's own computer: two or three videos rendering at once ate everything and all else hung. This replaces the teamlead's --light decision of the same day.
- **2026-12-24 13:04 · Sascha** — decision (Alex 2026-12-24), agreed in the chat: one budget of cores and memory for the machine; small runs start at once; heavy runs name their kind, are measured and start when they fit; a run called small that was heavy is queued next time. Known limit: a program started outside jaira (a video by hand) only counts as load, jaira cannot slow it down. Which tests run is not part of this ticket: 4N1B66 (affected tests in the lanes, the whole suite once before the pull request) covers that.
- **2026-12-24 14:02 · Sascha** — teamlead 2026-12-24, rules on this server: on feat/dprt1v, which is reviewed and waits for the person and for CI; merge it in again if it gets commits. Extend core/queue, do not write a second one. ~/.local/bin/heavy is the stopgap this ticket replaces: read it and its log ~/.cache/heavy/log.tsv (real waits and run times of today), do not change it. Keep it small: when the plan passes about 800 changed lines, say so to the teamlead before writing. Two open edges of DPRT1V's review in core/queue/run_unix.go are the person's to decide, do not fix them unasked. Push to origin (the fork) after every commit, never to upstream; no pull request. Small runs through 'heavy --small', heavy ones through 'heavy'; TMPDIR=$HOME/.cache/go-tmp; never a test binary built under another name (XP80GG); afterwards look with pgrep for leftovers of your own. Leave jaira-web (7420), jaira-web-preview (7421), ~/.cache/jaira-preview and ~/.jaira alone; own JAIRA_HOME for tests. Never install into ~/.local/bin.
- **2026-12-24 14:02 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 14:03 · Sascha** — plan size: about 750 changed lines, tests and docs included, so under the 800 the teamlead set; to be counted again after the core/queue part. Settled from the code: the learned values live beside the line in ~/.jaira/queue, which is per machine already; 'running' in --json becomes a list, free to change because DPRT1V is unreleased; a heavy run never overtakes an earlier heavy one, which is what keeps anybody from waiting forever.
- **2026-12-24 14:06 · Sascha** — Size: my estimate of 750 lines was wrong. core/queue alone is about 700 (three platforms of measuring, learning, admission), with CLI, tests and docs about 1100. Core is written, uncommitted, builds and vets for linux, darwin, windows; untested. Question to the teamlead: 1) go on as one change of about 1100 lines (recommended: every part is a definition-of-done item) 2) split: this ticket Linux and macOS, Windows measuring as a follow-up (about 100 less, definition of done 6 gets weaker) 3) stop and rethink
- **2026-12-24 14:07 · Sascha** — decision (teamlead 2026-12-24): option 1, one change of about 1100 lines; every part belongs to an item the person agreed. Tests count in that number. Before the bug hunt, one pass that takes out what no item needs; commit core/queue on its own first, with its tests.
- **2026-12-24 14:20 · Sascha** — Found out: a test that asks for a heavy place on the real machine waits up to ten minutes on a busy server, as the rule says. Tests therefore fix the machine with JAIRA_TEST_MACHINE ('cores busy total-MB free-MB', core/queue/load.go); not documented for users.
- **2026-12-24 14:21 · Sascha** — waiting: core/queue tests and the TestQueue part of internal/cli, both behind 'heavy --small' (background tasks of this session) since 14:21
- **2026-12-24 14:33 · Sascha** — Dead end worth knowing: loads.json lies beside the entries, and live() took every *.json nobody locks for a dead process and removed it, so nothing was ever learned once somebody looked at the queue. live() now matches only the entry names; the core test looks at the queue before it reads what was learned.
- **2026-12-24 14:47 · Sascha** — waiting: core/role + core/shipped tests and the race run of core/queue (background tasks of this session, behind heavy) since 14:47
- **2026-12-24 15:02 · Sascha** — core/role: first run red, stopped by my own 8 minute limit on the loaded server, and TestServerWatchBringsTheRoundAfterAGiveBack failed in it (server_test.go:1071). This change touches only role texts there. waiting: the package again in two halves (background tasks of this session) since 15:02
- **2026-12-24 15:15 · Sascha** — core/role in two halves: only three TestServerWatch* tests red, all 'what was said before is still remembered': quiet() in server_test.go:689 gives the watch 3 seconds. Two of them green on the base 893fad239, but run alone there, so that proves nothing yet. waiting: the same three on both versions at the same time (background tasks) since 15:15
- **2026-12-24 15:18 · Sascha** — Existing flaw, not of this change and not fixed: TestServerWatch* in core/role fail on a loaded machine, because quiet() (server_test.go:689) gives the watch 3 seconds. Same code: red beside half the package, green twice each on their own.
- **2026-12-24 15:19 · Sascha** — critique: 1) core/queue/learn.go learn: cores measured while other programs filled the machine are what the run was given, not what it wants; a video that got one core is planned with one and three start together. Do not lower (or first-learn) cores from a run on a crowded machine. 2) core/queue/run_unix.go Run: the Getpriority check is not needed, the kernel already refuses to raise a priority; call Setpriority alone
- **2026-12-24 15:20 · Sascha** — critique round 1 answered: cores from a run that shared a full machine for more than half of its looks only ever raise the plan (learn.go crowded). Accepted limit: after ten minutes a heavy run with no other heavy one beside it starts even without enough free memory, because nobody may wait for ever. waiting: race run of core/queue and the TestQueue part of internal/cli (background tasks of this session) since 15:20
- **2026-12-24 15:24 · Sascha** — waiting: core/queue and TestQueue after the optimize edit (background tasks of this session) since 15:24; then commit, then testing
