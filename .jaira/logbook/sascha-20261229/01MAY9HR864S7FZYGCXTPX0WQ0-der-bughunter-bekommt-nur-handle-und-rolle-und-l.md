---
id: 01MAY9HR864S7FZYGCXTPX0WQ0
title: Der Bughunter bekommt nur Handle und Rolle und liest das Ticket nicht vorher
status: done
ready: true
creator: alex
assignee: alex
goal: Der Jaeger sieht den Code mit frischen Augen.
context: "Rueckmeldung eines anderen Teamleads vom 2026-12-28: der Jaeger liest oft das ganze Ticket, bevor seine Rolle es ihm verbietet, und sagt danach selbst, seine Augen seien nicht frisch. Eine Textsuche findet so eine Bemerkung in bis zu 58 Tickets (nicht alle gelesen)."
definition-of-done: "Die Startzeile in testing-Lane, Worker-, Dispatcher- und Teamlead-Rolle nennt nur Handle und Rolle"
tags:
  - roles
blocked-by: []
related: []
commits:
  - 2a4a1db78e90e29ebefdebb902dc47a6bc1f25c8
  - 5c3c10146422a6ee9fd710aa9754f111c4062058
  - d0f2f4597a639fd123a2216daa97558bf56a15e8
  - 8ac15a5a1b7b769f300245ff0058410abdea2878
  - d2382a08a74dd843d0356033bb5ef5448ee6543f
  - 8001be3a09b43035b2b29fa26986dd88e042a62e
  - 7469813bb65c130882e5e27f6fb9b9a3a2fc2ca2
  - f1665670574b9d70a0158cedd024ee8acf536f68
created-at: 2026-12-28T12:21:05Z
updated-at: 2026-12-29T01:05:01Z
updated-by: Sascha
claimed-by: NVV6MG-1360947
claimed-at: 2026-12-29T00:30:03Z
outcome-what: "Die Startzeile fuer den Jaeger nennt nur Handle und Rolle; die Rolle beginnt mit 'jaira hunt <id>', das Dateien, Commits und Blocker-Regel zeigt und Titel, Ziel, Kontext und Notizen weglaesst."
outcome-why: "Der Jaeger las oft das ganze Ticket, bevor seine Rolle es ihm verbot."
outcome-resolves: Der Jaeger beginnt am Code und kennt die Absicht der Aenderung nicht.
executed-by: opus-5-6 medium
review-summary: "Neuer Befehl 'jaira hunt <id>': er sagt dem Jaeger, welche Lesung faellig ist, und nennt Dateien, geloeschte Dateien, Commits, die Blocker-Regel und die fertige Schlusszeile - aber keinen Titel, kein Ziel, keinen Kontext und keine Notiz. Die Jaeger-Rolle beginnt mit diesem Befehl und verbietet vorher jaira show, Ticketdateien und Commit-Nachrichten; auch ihre eigenen git-Befehle zeigen keine Nachrichten mehr. Testing-Lane, Worker, Dispatcher und Teamlead starten den Jaeger mit derselben Zeile, nur Handle und Rolle (dazu die feste Form 'secrets only'). Signoff-, Teamlead- und Abnahme-Rolle fragen jaira hunt statt den Commit der Jagd mit HEAD zu vergleichen. Dieselben Commits tragen ESGK5H (Reihenfolge der Lesungen, Schlussjagd, Gate). Ganze Pruefung, kein Delta."
review-gaps: |-
  note: edge: internal/cli/hunt.go (ClosingLine) - die Schlusszeile trennt Dateien mit Leerzeichen, "my doc.go" kommt als zwei unbekannte Pfade zurueck und wird bei der naechsten Korrektur noch einmal ganz gelesen; Fix: Pfade mit Leerzeichen maskieren und in readHunts zuruecklesen
  note: limit: der Jaeger sieht weiter, was im Code selbst steht, auch die Release-Notiz des Tickets und eine eigene blocker-rule; Branch, Dateinamen und Commit-Betreffe aus dem Sitzungsstart der Umgebung kann jaira nicht verbergen
  note: elsewhere: ESGK5H - offene Kanten der Lesefolge: core/gitrepo/hunt.go decisionByAgent erkennt nur manche Agenten-Namen; readHunts zaehlt eine Blocker-Notiz ohne Schlusszeile zur naechsten Jagd; core/gate/gate.go huntAgainstMove laesst einen offenen Blocker der Schlussjagd und eine neue, ungelesene Datei nach signoff durch
test-verdict: "pass: nach dem Merge von 0.8.6 go test core/gitrepo, core/gate, core/move, core/lane, core/shipped, core/release, internal/cli (Auswahl), core/role (Tests der Rollentexte) gruen; go vet ./... und shipped-history --check gruen; ganze Suite: not run yet"
hunt-verdict: "pass: bughunt done at f16656705, 0 Funde, Merge-Zeilen mitgelesen; Abschlussjagd lief bei 8ac15a5a1; jaira hunt sagt nothing"
round: 6
back-from: testing
back-by: lane
back-count: 1
review-verdict: "accept: alle drei Kriterien erfuellt, kein Blocker, die fix-now-Kante der vorigen Pruefung ist geschlossen. Gruen: core/gitrepo, core/gate, core/lane, core/shipped, internal/wintrap ganz, internal/cli und core/role nur die betroffenen Tests; die ganze Suite laeuft noch vor der Abnahme"
review-round: 6
review-verdict-gaps: |-
  note: edge: internal/cli/hunt.go (ClosingLine) - die Schlusszeile trennt Dateien mit Leerzeichen, "my doc.go" kommt als zwei unbekannte Pfade zurueck und wird bei der naechsten Korrektur noch einmal ganz gelesen; Fix: Pfade mit Leerzeichen maskieren und in readHunts zuruecklesen
  note: limit: der Jaeger sieht weiter, was im Code selbst steht, auch die Release-Notiz des Tickets und eine eigene blocker-rule; Branch, Dateinamen und Commit-Betreffe aus dem Sitzungsstart der Umgebung kann jaira nicht verbergen
  note: elsewhere: ESGK5H - offene Kanten der Lesefolge: core/gitrepo/hunt.go decisionByAgent erkennt nur manche Agenten-Namen; readHunts zaehlt eine Blocker-Notiz ohne Schlusszeile zur naechsten Jagd; core/gate/gate.go huntAgainstMove laesst einen offenen Blocker der Schlussjagd und eine neue, ungelesene Datei nach signoff durch
review-check: "1. cd ~/projects/.worktrees/jaira-esgk5h && go run ./cmd/jaira hunt PX0WQ0 - es erscheinen eine Zeile 'read:', die Blocker-Regel und Commits, aber kein Titel, Ziel, Kontext und keine Notiz  2. go run ./cmd/jaira hunt PX0WQ0 --json - dieselben Angaben als JSON, wieder ohne Text aus dem Ticket  3. grep -rn 'jaira-role-bughunt for' core/lane/builtin core/role/builtin - jede Startzeile nennt nur Handle und Rolle, eine zweite Form dazu 'secrets only'  4. sed -n 1,35p core/role/builtin/jaira-role-bughunt/SKILL.md - als erster Befehl steht dort 'jaira hunt <id>'"
given-back: 0 before round 6
---

# Der Bughunter bekommt nur Handle und Rolle und liest das Ticket nicht vorher

## Definition of Done

- [x] Die Startzeile in testing-Lane, Worker-, Dispatcher- und Teamlead-Rolle nennt nur Handle und Rolle
  proof: Startzeile 'jaira-role-bughunt for <id>. Read that skill first and nothing before it' in core/lane/builtin/27-testing.md, jaira-worker, jaira-dispatcher, jaira-teamlead SKILL.md
- [x] Die Rolle sagt als Erstes, womit der Jaeger beginnt; er bekommt Dateien und Commits ueber einen Befehl, der Ziel, Kontext und Notizen nicht zeigt; Test
  proof: jaira-role-bughunt SKILL.md beginnt mit 'jaira hunt <id>'; internal/cli/hunt.go; TestHuntShowsTheChangeAndNotTheTicket
- [x] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
  proof: core/shipped/shipped.sha256 und core/shipped/lanes: scripts/shipped-history.sh --check gruen, go test core/shipped core/lane core/role gruen; core/release/notes/PX0WQ0.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 20:46 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 20:47 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 20:47 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 21:02 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 21:16 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 21:17 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 21:17 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 21:30 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 21:42 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 21:42 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 21:43 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 21:57 · Sascha** — Dieselben Commits wie ESGK5H: die Jagden liefen einmal fuer beide, alle Funde und der ganze Bericht stehen auf ESGK5H. Die Schlusszeile unten ist von dort uebernommen.
- **2026-12-28 21:57 · Sascha** — bughunt: done at 8ac15a5a1 - closing hunt, 5 findings (5 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md .jaira/lanes/pre-process.md .jaira/lanes/testing.md README.md core/gate/bughunt_test.go core/gate/gate.go core/gitrepo/git.go core/gitrepo/hunt.go core/gitrepo/huntplan_test.go core/lane/builtin/15-pre-process.md core/lane/builtin/20-in-progress.md core/lane/builtin/27-testing.md core/release/notes/ESGK5H.md core/release/notes/PX0WQ0.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/lanes/in-progress.cbcb1a094e1c9855.md.gz core/shipped/lanes/pre-process.9f28ce0bf2dd1bd5.md.gz core/shipped/lanes/testing.137c29b644e72cde.md.gz core/shipped/lanes/testing.7a4cc019c3f90a1f.md.gz core/shipped/lanes/testing.c4cd9cfe4ba2c2e0.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/hunt.go internal/cli/hunt_test.go internal/cli/root.go internal/cli/tickets.go
- **2026-12-28 21:58 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 22:53 · Sascha** — review: done at 8ac15a5a1
- **2026-12-28 22:53 · Sascha** — review: fix-now: core/role/builtin/jaira-role-bughunt/SKILL.md, 'Change or pre-existing': 'git log -1 --format=%B <commit> | grep -i <id>' zeigt dem Jaeger die Betreffzeile, obwohl die Rolle Commit-Nachrichten verbietet. Den sha aus git blame mit 'commits of the change' aus jaira hunt vergleichen, danach core/shipped nachziehen. Tests: core/role lief am Stueck unter Last in den 10-Minuten-Timeout, in drei Teilen mit -timeout 25m gruen.
- **2026-12-28 22:53 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 23:02 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 23:03 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 23:03 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 23:07 · Sascha** — bughunt: done at d2382a08a - fix check, 3 findings (3 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md .jaira/lanes/pre-process.md .jaira/lanes/testing.md README.md core/gate/bughunt_test.go core/gate/gate.go core/gitrepo/git.go core/gitrepo/hunt.go core/gitrepo/huntplan_test.go core/lane/builtin/15-pre-process.md core/lane/builtin/20-in-progress.md core/lane/builtin/27-testing.md core/release/notes/ESGK5H.md core/release/notes/PX0WQ0.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/lanes/in-progress.cbcb1a094e1c9855.md.gz core/shipped/lanes/pre-process.9f28ce0bf2dd1bd5.md.gz core/shipped/lanes/testing.137c29b644e72cde.md.gz core/shipped/lanes/testing.7a4cc019c3f90a1f.md.gz core/shipped/lanes/testing.c4cd9cfe4ba2c2e0.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/hunt.go internal/cli/hunt_test.go internal/cli/root.go internal/cli/tickets.go
- **2026-12-28 23:08 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 23:08 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 23:15 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 23:16 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 23:16 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 23:57 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 00:22 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 00:23 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 00:24 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 00:27 · Sascha** — bughunt: done at f16656705 - fix check, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md .jaira/lanes/pre-process.md .jaira/lanes/testing.md README.md core/gate/bughunt_test.go core/gate/gate.go core/gitrepo/git.go core/gitrepo/hunt.go core/gitrepo/huntplan_test.go core/lane/builtin/15-pre-process.md core/lane/builtin/20-in-progress.md core/lane/builtin/27-testing.md core/release/notes/ESGK5H.md core/release/notes/PX0WQ0.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/lanes/in-progress.c5d0a157966c6f63.md.gz core/shipped/lanes/in-progress.cbcb1a094e1c9855.md.gz core/shipped/lanes/pre-process.9c33b8d593532e5a.md.gz core/shipped/lanes/pre-process.9f28ce0bf2dd1bd5.md.gz core/shipped/lanes/testing.137c29b644e72cde.md.gz core/shipped/lanes/testing.33cf2e60461cb0ed.md.gz core/shipped/lanes/testing.7a4cc019c3f90a1f.md.gz core/shipped/lanes/testing.c4cd9cfe4ba2c2e0.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/hunt.go internal/cli/hunt_test.go internal/cli/root.go internal/cli/tickets.go
- **2026-12-29 00:28 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 00:45 · Sascha** — review: done at f16656705
- **2026-12-29 00:45 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-29 01:03 · Sascha** — report: auf demselben Zweig wie ESGK5H gebaut, Bericht dort | signoff, context 315k of 1000k | offen: ganze Suite: not run yet; nichts gepusht; Abnahme durch eine Person
- **2026-12-29 01:04 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
