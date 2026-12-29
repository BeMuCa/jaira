---
id: 01MAY9F5SXS7D1HZ8SMFYAK569
title: "Ein gruener Lauf gilt fuer seinen Commit: 'jaira queue run' schreibt ihn auf, der Naechste verlaesst sich darauf"
status: in-progress
ready: true
creator: alex
assignee: alex
goal: Dieselbe Pruefung laeuft auf demselben Stand nur einmal.
context: |-
  Rueckmeldung eines anderen Teamleads vom 2026-12-28, auf Alex' Frage, was an jaira besser werden soll.
  Worker, Lane-Agenten und der Teamlead vor dem Landen fahren dieselben Pruefungen auf demselben Commit mehrmals; jeder Bau wartet dabei in der Schlange.
  Ein Agent, der 'gruen' nur schreibt, reicht als Beleg nicht: der Lauf selbst muss es festhalten.
definition-of-done: "'jaira queue run' haelt nach einem Lauf Befehl, Commit, Exitcode, Zeit und Rechner fest; bei ungespeicherten Aenderungen im Arbeitsbaum gilt der Eintrag nicht; Test"
tags:
  - gates
  - roles
blocked-by: []
related:
  - 01MAY96P52Z13MG9ZBH18TC0RA
commits: []
created-at: 2026-12-28T12:19:40Z
updated-at: 2026-12-29T08:10:05Z
updated-by: Sascha
claimed-by: NVV6MG-4013702
claimed-at: 2026-12-29T07:48:33Z
---

# Ein gruener Lauf gilt fuer seinen Commit: 'jaira queue run' schreibt ihn auf, der Naechste verlaesst sich darauf

## Definition of Done

- [x] 'jaira queue run' haelt nach einem Lauf Befehl, Commit, Exitcode, Zeit und Rechner fest; bei ungespeicherten Aenderungen im Arbeitsbaum gilt der Eintrag nicht; Test
  proof: core/queue/green.go Record, Keep; internal/cli/queue_green_test.go TestQueueRunsAGreenCheckOnce (uncommitted, changed while it ran); the command only as a hash
- [x] Laeuft derselbe Befehl auf demselben Commit noch einmal, sagt jaira, dass er schon gruen war, und startet ihn nicht; ein Schalter erzwingt ihn; Test
  proof: internal/cli/queue.go runQueued green(), --again; internal/cli/queue_green_test.go TestQueueRunsAGreenCheckOnce, TestQueueCheckThatWaitedForItselfDoesNotRun
- [x] Andere Umgebung (Rechner, Version von Go/Node, Umgebungsvariablen einer Liste) macht den Eintrag ungueltig; ein roter Lauf wird nie uebersprungen; Test
  proof: internal/cli/queue_green.go checkStand; TestCheckStandIsOfOneEnvironment (machine, go, node, script), internal/cli/queue_green_test.go TestQueueRunsAGreenCheckOnce (variables, red)
- [x] Nur der Lauf selbst schreibt den Eintrag, kein Befehl fuer Agenten
  proof: queue.Keep has one caller, runQueued in internal/cli/queue.go, after the command ended
- [x] testing, review, Tester- und Teamlead-Rolle nehmen den Eintrag als Beleg; docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: core/lane/builtin/27-testing.md, 40-review.md, jaira-role-tester and jaira-teamlead SKILL.md, docs/COMMANDS.md, core/release/notes/YAK569.md
- [x] Uebersprungen werden nur Arten, die pruefen (suite, browser); build, video, eigene Woerter und kleine Laeufe starten immer, weil sie etwas hinterlassen; Lauf mit eigener Eingabe (Pipe) wird weder notiert noch uebersprungen; Test
  proof: internal/cli/queue_green.go checkKinds, hasInput; internal/cli/queue_green_test.go TestQueueRunsAGreenCheckOnce (another kind, small, given input)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 07:48 · Sascha** — Teamlead 2026-12-29: branch starts from feat/zzax2y (accepted, its pull request is in CI), because both change core/queue. XX4FK3 and 3YBZEQ change roles at the same time: keep the role texts short. Wide suites run in CI only.
- **2026-12-29 07:48 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 07:51 · Sascha** — decisions (worker 2026-12-29), all settled from the code, none needs a person: (1) only the kinds that check something are kept and skipped: suite and browser. build, video, own words and small runs always start, because they leave something behind (a binary, node_modules, a film) that another worktree does not have; skipping 'npm ci' there would break it. (2) switch is --again, not --force: roles forbid agents --force. (3) the command is kept as a hash like in loads.json (it may carry a password, TestNoCommandIsKept); commit, exit code, time and machine are in clear. (4) changed files under .jaira/tickets do not count as uncommitted: every lane move writes them. (5) stdin with input (pipe, heredoc) is neither kept nor skipped: 'bash <<EOF' is the same command for every script. (6) environment list is built in, a board adds names in .jaira/tests-env
- **2026-12-29 08:00 · Sascha** — waiting: queue, lane and role tests (two small runs through heavy, machine is loaded) since 08:00
- **2026-12-29 08:10 · Sascha** — a script outside the repository ('bash /tmp/checks.sh') is the same command after an edit: found in own reading, so the content of every file the arguments name is part of the key
