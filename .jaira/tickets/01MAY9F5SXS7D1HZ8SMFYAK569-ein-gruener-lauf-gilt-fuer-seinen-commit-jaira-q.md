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
commits:
  - 230faa1cccfc355b52b1c0c6867a1a1aa33e0f09
  - 006dc875a17da11529db162493ab70830904d6ee
  - 230faa1cc
  - eaebf948c2e48b485d970e3c7eb1a07d569f56c8
  - f585f0f399d92dcb1052305472e9cd6ebcc97ed6
created-at: 2026-12-28T12:19:40Z
updated-at: 2026-12-29T09:39:18Z
updated-by: Sascha
claimed-by: NVV6MG-4013702
claimed-at: 2026-12-29T07:48:33Z
outcome-what: "jaira queue run keeps how a suite or browser run ended (commit, exit code, time, machine) and does not start the same command again where it was green, --again does; a second one waits for the first; queue tests wait until the line is empty"
outcome-why: "workers, lane agents and the teamlead ran the same checks on the same commit several times, each waiting in the queue; a stopped run still wrote into the folder its test removed"
outcome-resolves: "DoD 1-7 and the findings of two hunts (reports named as arguments: by a true message only). Checked: concurrency, error paths, unusual input, permissions"
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "read .jaira/tests-env through settings.TestsEnv, which shares its line reader with TestsAlways (was a second parser without the BOM case); left: the drop-the-oldest loop in green.go beside the one in learn.go (other types, five lines)"
round: 5
back-from: testing
back-by: lane
back-count: 3
hunt-verdict: "fail: runs.json readable by others, its hash can be guessed; host name in a line that gets quoted; go env may use the network"
test-verdict: "fail: tests green, sent back by the secrets hunt"
---

# Ein gruener Lauf gilt fuer seinen Commit: 'jaira queue run' schreibt ihn auf, der Naechste verlaesst sich darauf

## Definition of Done

- [x] 'jaira queue run' haelt nach einem Lauf Befehl, Commit, Exitcode, Zeit und Rechner fest; bei ungespeicherten Aenderungen im Arbeitsbaum gilt der Eintrag nicht; Test
  proof: core/queue/green.go Record, Keep; internal/cli/queue.go notGreen; TestQueueRunsAGreenCheckOnce (uncommitted, changed while it ran, stopped); the command only as a hash
- [x] Laeuft derselbe Befehl auf demselben Commit noch einmal, sagt jaira, dass er schon gruen war, und startet ihn nicht; ein Schalter erzwingt ihn; Test
  proof: internal/cli/queue.go runQueued green(), --again; core/queue/queue.go admit (Entry.Check); TestQueueRunsAGreenCheckOnce, TestQueueCheckThatWaitedForItselfDoesNotRun, TestAdmit
- [x] Andere Umgebung (Rechner, Version von Go/Node, Umgebungsvariablen einer Liste) macht den Eintrag ungueltig; ein roter Lauf wird nie uebersprungen; Test
  proof: internal/cli/queue_green.go checkStand; TestCheckStandIsOfOneEnvironment (machine, go, node, script), TestQueueRunsAGreenCheckOnce (variables, boards below and in the main checkout, red)
- [x] Nur der Lauf selbst schreibt den Eintrag, kein Befehl fuer Agenten
  proof: queue.Keep has one caller, runQueued in internal/cli/queue.go, after the command ended
- [x] testing, review, Tester- und Teamlead-Rolle nehmen den Eintrag als Beleg; docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: core/lane/builtin/27-testing.md, 40-review.md, jaira-role-tester and jaira-teamlead SKILL.md, docs/COMMANDS.md, core/release/notes/YAK569.md
- [x] Uebersprungen werden nur Arten, die pruefen (suite, browser); build, video, eigene Woerter und kleine Laeufe starten immer, weil sie etwas hinterlassen; Lauf mit eigener Eingabe (Pipe) wird weder notiert noch uebersprungen; Test
  proof: internal/cli/queue_green.go checkKinds, hasInput; internal/cli/queue_green_test.go TestQueueRunsAGreenCheckOnce (another kind, small, given input)
- [x] TestQueueStoppedRunLeavesNothingRunning wartet, bis der gestoppte Lauf seinen Schlangen-Ordner fertig geschrieben hat, bevor der Test ihn loescht (am 2026-12-29 rot im Release-Lauf 0.8.8: 'queue: directory not empty'); bleibt dort wirklich ein Prozess oder Eintrag zurueck, wird das Produkt behoben
  proof: internal/cli/queue_test.go ownLine: waits until the line is empty before the folder goes, fails after 30 s; used by newQueueRig and both parallel tests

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
- **2026-12-29 08:10 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 08:10 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 08:20 · Sascha** — waiting: affected tests after optimize (settings, cli), behind other repositories' runs in heavy, since 08:20; green: commit, move to testing, start the hunt
- **2026-12-29 08:26 · Sascha** — optimize: TestQueueCheckThatWaitedForItselfDoesNotRun went red under load: when a run ends its kind is learned as light, so a waiting twin starts before the result is kept; twins of a light kind also ran side by side. Not a cleanup: an entry carries the key of its check, and a twin waits while it runs
- **2026-12-29 08:27 · Sascha** — waiting: queue and settings tests after the twin fix, in heavy, since 08:27
- **2026-12-29 08:33 · Sascha** — item 7 measured: right after the command's child is silent the folder still holds '.jaira-tmp-*' (loads.json being written) and the run's own entry, gone 81 ms later; on a slow CI machine that met RemoveAll. After kill -9 a dead entry file stays until the next look at the line, as designed. No process stays behind. The wait is in the rig (ownLine), so every queue test has it, and one that leaves something in the line for 30 s now fails
- **2026-12-29 08:34 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 08:34 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 08:34 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 08:40 · Sascha** — bughunt: change: blocker: internal/cli/queue.go:382 - class: a run that did not get to its end but exits 0 is kept as green. queue.Run returns only the exit code and drops that it was stopped (core/queue/run_unix.go:141 itself says "a stopped command may still exit 0" and does not learn from it), and Keep looks neither at that nor at slot.OOM. Example: a suite script with trap "exit 0" on TERM/INT is stopped by kill -TERM after 4 s, before its failing end; the next call says "already green" and ends with 0, though the whole run would exit 1. Same pattern, read only: slot.OOM set (a child ended for memory, memory.events path in limit_linux.go) while the parent exits 0. ran: jaira queue run --as suite bash t2.sh & kill -TERM $!; then the same command again (exit 0, already green)
- **2026-12-29 08:40 · Sascha** — bughunt: change: blocker: internal/cli/queue.go:380 - class: a red run whose result cannot be kept leaves the earlier green record standing. When the tree changes during the run, on.key is emptied and Keep is skipped for red as well as for green; the stale green is neither overwritten nor removed, and nothing is said (line 386 speaks only for code 0). Example: green on a commit, then --again ends with 3 and leaves snapshot.txt behind (failing tests often write such files); remove the file, run the command again: "already green", exit 0. ran: exactly that in a scratch repository (0, 3, then already green with 0)
- **2026-12-29 08:40 · Sascha** — bughunt: change: blocker: internal/cli/queue_green.go:71 - class: board files are looked up at the top of the git working tree, not where the board is (ticket.Discover: subfolder, or the main checkout for a linked worktree without a board of its own). A missing tests-env is silently "no names", so another value of a listed variable is taken for the same check. Examples, .jaira/tests-env names SHOP_DB, suite passes only with SHOP_DB=a: (1) board not shared, in a linked worktree: SHOP_DB=a green, then SHOP_DB=b "already green", exit 0, while the main checkout runs it and gets 1; (2) board in sub/.jaira, command run in sub: the same false green. Same root at queue_green.go:61: the exclude of .jaira/tickets is fixed to the top, so in (2) a changed ticket file means "uncommitted changes" and nothing is kept. ran: both cases in scratch repositories
- **2026-12-29 08:40 · Sascha** — bughunt: change: core/queue/queue.go:180 - class: a run that waits for its twin keeps its place at the head of the line, and every later heavy run of any repository waits behind it (line 192), although it would fit beside what runs. Example: suite A runs, a second A waits for it, suite B of another repository needs 1 of 7 free cores: without the second A it starts, with it "its turn comes after suite"; the 10 minutes of patience do not help, and a hanging A holds up all heavy runs. ran: scratch test calling admit with [A running, B] and [A running, A waiting, B] (starts / blocked)
- **2026-12-29 08:40 · Sascha** — bughunt: change: internal/cli/queue_green.go:114 - class: a file the command WRITES and names as an argument counts as input, so its new content makes it another check: such a suite is never kept, however often it is green, and the message wrongly says the working tree or the commit changed. Example: go test -coverprofile=cover.out ./..., or a report file as --flag=file, with the file ignored by git. ran: a command that writes cover.out, named as --coverprofile=cover.out, three times in a row (started all three times, "not kept" each time)
- **2026-12-29 08:41 · Sascha** — hunt report: 5 findings, all change, 3 of them blockers, all as notes on YAK569 | read whole: core/queue green.go, queue.go, learn.go, run_unix.go, limit_linux.go, internal/cli queue.go and queue_green.go, green_test.go and queue_green_test.go; read as a diff: queue_test.go in both packages, settings.go, COMMANDS.md, lane and role texts; checked by hash only: the shipped lane copies | not checked: Windows and macOS, a real out-of-memory end with exit code 0 (read only), the full test suites were not run
- **2026-12-29 08:41 · Sascha** — bughunt: done at 8cfabdd98 - first hunt, 5 findings (5 change, 3 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .jaira/lanes/review.md .jaira/lanes/testing.md core/lane/builtin/27-testing.md core/lane/builtin/40-review.md core/queue/green.go core/queue/green_test.go core/queue/queue.go core/queue/queue_test.go core/release/notes/YAK569.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/settings/settings.go core/shipped/lanes/review.d298e2ce002812bf.md.gz core/shipped/lanes/testing.020ae318d15ee29a.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_green.go internal/cli/queue_green_test.go internal/cli/queue_test.go
- **2026-12-29 08:46 · Sascha** — corrected after the hunt: a stopped run, one that lost a process to memory, and one inside another run are never kept as green; red is kept whatever the tree did; board and tests-env come from ticket.Discover; a run that waits for its twin no longer holds the line. Left on purpose: a file the arguments name counts with its content even when the command writes it - input and output cannot be told apart, and running again is the safe side; the message now says so
- **2026-12-29 08:46 · Sascha** — waiting: tests of the corrections, in heavy, since 08:46
- **2026-12-29 09:11 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 09:11 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 09:11 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 09:11 · Sascha** — waiting: second bug hunt (agent) and the test runs over the correction since 09:11
- **2026-12-29 09:20 · Sascha** — bughunt: change: blocker: internal/cli/queue_green.go:64-71 - class: .jaira/tests-env of the tree that is tested is not read when its .jaira has no tickets directory (git drops an empty one, e.g. after the last ticket file went to the logbook): ticket.Discover then gives the main checkout, whose tests-env may be older or missing, or ErrNoStore in a clone without .jaira/.gitattributes. No warning, the named variables are just not in the key, so a red check is reported green. Before eaebf948c TestsEnv(top) read it. Examples: (1) linked worktree whose commit has tests-env with SHOP_DB and no tickets, main checkout has tickets and no tests-env; (2) plain repository with only .jaira/tests-env. ran in both: SHOP_DB=a jaira queue run --as suite -- sh -c "...", then SHOP_DB=b: "already green", exit 0, not started; in (1) the command was "test $SHOP_DB = a", which fails with b. Control with an empty .jaira/tickets directory: b runs. The tests-env of the tested tree has to count whether or not that tree holds a board; where both exist, naming the variables of both is the safe side.
- **2026-12-29 09:20 · Sascha** — bughunt: change: core/queue/queue.go:299-321 - class: Ahead does not know the rule admit and starved now have (a run that waits for its twin holds back nobody), so place, wait_seconds and the "waiting, N ahead" line count twins that the run goes past; example: suite A runs, the same suite waits for it, a build comes: admit lets the build go next, but it is told "waiting, 2 ahead" and shown at place 3, and a measured twin adds its whole duration to the estimate (that last part: read). Only what is shown is wrong, the order is right. ran: two equal "queue run --as suite -- sleep 12" and one --as build, then jaira queue
- **2026-12-29 09:20 · Sascha** — hunt report: 2 findings, both change, 1 blocker, as notes on YAK569 | read whole: core/queue/run_unix.go, run_windows.go, also queue.go, green.go, internal/cli/queue.go, queue_green.go; read as a diff: the tests, docs/COMMANDS.md; touched by it: ticket.Discover, settings.TestsEnv, gitwt.Top/MainCheckout, limit_linux.go | not checked: the Windows path (run_windows.go) and a stop at a real terminal were only read; the test suite was not run, that is the testing lane
- **2026-12-29 09:20 · Sascha** — bughunt: done at eaebf948c - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .jaira/lanes/review.md .jaira/lanes/testing.md core/lane/builtin/27-testing.md core/lane/builtin/40-review.md core/queue/green.go core/queue/green_test.go core/queue/queue.go core/queue/queue_test.go core/queue/run_unix.go core/queue/run_windows.go core/release/notes/YAK569.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/settings/settings.go core/shipped/lanes/review.d298e2ce002812bf.md.gz core/shipped/lanes/testing.020ae318d15ee29a.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_green.go internal/cli/queue_green_test.go internal/cli/queue_test.go
- **2026-12-29 09:25 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 09:25 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 09:25 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 09:25 · Sascha** — waiting: third bug hunt (agent) and tests since 09:25
- **2026-12-29 09:31 · Sascha** — hunt report: 0 findings | read as a diff since eaebf948c with callers and callees: core/queue/queue.go (Ahead, admit, twinRuns, heldFor, starved), internal/cli/queue_green.go, runQueued in internal/cli/queue.go, settings.TestsEnv, ticket.Discover, gitwt.Top; go test ./core/queue and go test ./internal/cli -run TestQueue -count=1 pass | not a finding, by reading only: a check started at the top of a repository does not read a tests-env of a board in a folder below it, the lists go from the command's folder upwards; Windows and macOS were not run
- **2026-12-29 09:31 · Sascha** — bughunt: done at f585f0f39 - fix check, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .jaira/lanes/review.md .jaira/lanes/testing.md core/lane/builtin/27-testing.md core/lane/builtin/40-review.md core/queue/green.go core/queue/green_test.go core/queue/queue.go core/queue/queue_test.go core/queue/run_unix.go core/queue/run_windows.go core/release/notes/YAK569.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/settings/settings.go core/shipped/lanes/review.d298e2ce002812bf.md.gz core/shipped/lanes/testing.020ae318d15ee29a.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_green.go internal/cli/queue_green_test.go internal/cli/queue_test.go
- **2026-12-29 09:32 · Sascha** — waiting: secrets-only hunter, then the closing hunt (agents), since 09:32
- **2026-12-29 09:38 · Sascha** — bughunt: change: blocker: core/queue/green.go:72 (key built at internal/cli/queue_green.go:103-128) - class: a secret that goes into the unsalted SHA-256 key of runs.json can be guessed offline by every account that can read the file, because WriteAtomic sets 0644 whatever the umask or the mode it had; these are the values of variables .jaira/tests-env names (the docs suggest a database address), passwords in the arguments and the content of files the command names; everything else in the key is known or stands beside it (commit, machine). Example: SHOP_DB=postgres://shop:sommer24@db/shop, umask 077: runs.json is 0644 in a 0755 folder, and a five-word list finds the password; chmod 600 is undone by the next run. Needs a home folder others may enter and a guessable password. Fix: ticket.WriteAtomicPrivate, as the entries are 0600 already. Same pattern, older: loads.json (hash of repo and command of a small run that was heavy). ran: jaira queue run --as suite -- true; stat runs.json; a script that hashes candidates (hit)
- **2026-12-29 09:38 · Sascha** — bughunt: change: internal/cli/queue.go:310-311 with core/lane/builtin/27-testing.md:106-108 and .jaira/lanes/testing.md, core/role/builtin/jaira-role-tester/SKILL.md:43-45 - class: the already-green line names the computer, and the lane tells the agent to quote it in test-verdict, a ticket field that is pushed and that jaira itself calls public; example: '... at 2026-12-29 09:37 on <hostname>; not started again' lands in the ticket and stays in its history, a laptop's host name often being its owner's name. core/session/session.go:164 says no id is built from the hostname any more, and HideHomeIn hides only the home folder. No blocker: a name, no access. Fix: leave the machine out of the line (records of another machine never match anyway, the host is in the key). ran: jaira queue run --as suite -- true, twice; the quoting: read
- **2026-12-29 09:38 · Sascha** — bughunt: change: internal/cli/queue_green.go:119-120 - class: looking up tool versions may use the network, for any suite or browser command, before the line and without a time limit; example: go.mod says go 1.99.0, the command is 'true', and 'go env' asks GOPROXY for golang.org/toolchain/@v/v0.0.1-go1.99.0.linux-amd64.zip, once before and once after the run; --as build asks nothing. A proxy that does not answer holds the command up. No blocker: what leaves is the version go.mod names. Fix: GOTOOLCHAIN=local for this one call (go.mod is part of the commit, GOTOOLCHAIN of the environment is in the key) and a timeout. ran: with GOPROXY set to a local server that logs requests
- **2026-12-29 09:38 · Sascha** — hunt report: secrets only, 3 findings, all change, as notes here | read whole: core/queue/green.go, queue.go, run_unix.go, run_windows.go, limit_linux.go, internal/cli/queue.go, queue_green.go and its test; lane, role, docs and settings files as diff; core/shipped archives only searched for secrets | not checked: Windows and macOS (no such machine), queue_test.go not read; whoever started it named only the id and 'secrets only', but the project's CLAUDE.md, commit subjects in the session's git status and, through a grep over .jaira, the cut-off start of four earlier bughunt notes were seen
- **2026-12-29 09:38 · Sascha** — secrets hunt: done at f585f0f39 - 3 findings (3 change, 1 of them a blocker); all 12 questions answered
