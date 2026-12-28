---
id: 01MAY4HAYJV7GVXY366WM0JSPY
title: "Der Board-Benchmark liegt im Repo unter bench/, mit Anleitung, Bewertungsliste und Ergebnissen, und ein Kollege kann ihn starten"
status: testing
ready: true
creator: Berk
goal: "Ein Kollege klont das Repo, liest bench/README.md und faehrt damit einen eigenen Arm (ein Board) gegen die Baseline, ohne jemanden zu fragen."
context: |-
  Heute liegt der Benchmark nur auf Berks Rechner unter ~/jaira-bench (eigenes git ohne Remote). Kein Kollege kann ihn nutzen.
  Berk am 28.12.: 'Wir wollen das benchmark projekt + erklaerung wie man damit arbeitet, also sandbox verhalten etc. Sauber beschrieben in das main mergen damit auch andere kollegen diese benutzen koennen. Auch die bewertungsliste soll da drinne stehen, damit wir vergleichen koennen.' Und: 'wir werden die Tests der boards wahrscheinlich oefters machen, daher sollten wir es sauber halten'.
  Was drin ist: toolshed (Verleih-Programm in Go, nur Standardbibliothek) als Startprojekt base2/, Aufgabensaetze tasks/, versteckte Pruefungen hidden/, Referenzloesungen reference/, Boards als arms/, Ausfuehrung in einer Sandbox harness/.
  Bekannt: Teile der Doku sind deutsch, das Repo ist englisch. Pfade wie ~ stehen in harness/sandbox.sh, harness/testbox.sh und Pruefungen. Mitschnitte (runs/) enthalten Kontodaten und kommen nie ins Repo. Der Benchmark laeuft gerade noch: ~/jaira-bench nur lesen.
  Verwandt: docs/LANE-EVAL.md und scripts/lane-eval (aelterer Vergleich zweier Arbeitsweisen), TGZQRJ, VB4JGA, AE2DSP.
  Das Repo ist oeffentlich: Aufgaben, Pruefungen und Loesungen sind nach dem Merge fuer jeden lesbar, auch fuer spaetere Modelle. Der zurueckgehaltene Satz SH darf deshalb erst nach der Bestaetigung hinein.
definition-of-done: "bench/ enthaelt Startprojekt, Aufgaben SD und SD2, Pruefungen, Referenzen, Arme und Harness; bench/ ist ein eigenes Go-Modul, sodass go build, go vet und go test ./... des Repos unveraendert laufen"
tags:
  - docs
  - lanes
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T10:53:28Z
updated-at: 2026-12-28T12:26:55Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: H96YNB-3766661
claimed-at: 2026-12-28T10:54:43Z
outcome-what: "bench/ holds the board benchmark: start project, sets TINY, SD and SD2, hidden checks, references, arms A0 and B1 to B6, harness, results, and README, GRADING and RESULTS in English. Program paths come from harness/env.sh. docs/LANE-EVAL.md says how the two relate."
outcome-why: "The benchmark lay on one computer without a remote, so no colleague could run or compare a board."
outcome-resolves: "DoD 1 to 6, each with its proof; checked from a fresh clone. The four categories: concurrency - the queue was not changed, two queues at once are not guarded; error paths - missing go, claude, jaira and a clone in a visible folder stop with a message; unusual input - a path with a space is refused; permissions - README says what the sandbox does not protect."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "README names queues/ now, nothing pointed to it; removed before this lane: commit.sh, lanes-from-shipped.py, hidden/_lib/READY, the BASE and CACHE overrides. Left: the dense style of the harness scripts, ported as they are"
---

# Der Board-Benchmark liegt im Repo unter bench/, mit Anleitung, Bewertungsliste und Ergebnissen, und ein Kollege kann ihn starten

## Definition of Done

- [x] bench/ enthaelt Startprojekt, Aufgaben SD und SD2, Pruefungen, Referenzen, Arme und Harness; bench/ ist ein eigenes Go-Modul, sodass go build, go vet und go test ./... des Repos unveraendert laufen
  proof: bench/go.mod; go list ./... names no bench package; go build and go vet ./... exit 0; internal/wintrap TestRepositoryIsClean passes with bench/runs filled (nested modules skipped in wintrap_scan_test.go)
- [x] bench/README.md (English) explains in this order: what toolshed is and the features per category; what a run is; what an agent sees and does not see in the sandbox; prerequisites; the exact commands from a clone to a graded comparison; how to add a board as an arm; what a run costs in money and time
  proof: bench/README.md sections 1 to 7 in that order
- [x] The grading list stands in the docs with every part and its points (hidden tests 40, function 20, defects 10, S1-S5 10, E1-E4 10, T1-T5 8, docs 2), the judges' instructions and the rule for 'better than the baseline'
  proof: bench/GRADING.md (points, 'The judges', 'When a board is better than the baseline'), bench/harness/judging.md
- [x] One results table with a row per run: arm, exact models and lanes, grade per category, tokens, cost, minutes, and exploratory or confirmed; the grade of every row can be recomputed from files in bench/results
  proof: bench/RESULTS.md, written by 'harness/report.py all --md RESULTS.md' from bench/results; the two judged runs give 94.2 and 91.6, runs without judges show '-'
- [x] No path, account or name of one computer is in bench/: every path comes from the clone or a documented variable; no transcript, no employer or client name, no email address
  proof: bench/harness/env.sh holds every program path; scan of the staged diff for names, domains, host name and home paths: no hit; bench/.gitignore keeps runs/ and transcripts out
- [x] From a fresh clone in another directory the documented commands run the hidden checks on the reference solution with all checks passed, and one tiny set runs through the sandbox to a result
  proof: fresh clone of c1bbb73ec in another directory: README section 5 commands gave 15 of 15 and 234 of 234 on the reference SD2; 'harness/series.py runs/try.txt' with B4 TINY try1 (Opus 5.6 high) finished ok, 2 tickets to signoff, 13.8 min, 7.39 $

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 11:20 · Berk** — decision (worker 2026-12-28): the two calibration runs A0__SD__p1 and A0__SD2__p1 are checked again with the frozen checks, because the stored hidden.json came from before a wrong check (T2 verify) was corrected; code = base2 + their diff.patch. harness/judging.md stays word for word, its three German keys included, so that new grades stay comparable. commit.sh is left out: it committed results by itself and used a private denylist in .git. lanes-from-shipped.py is left out: nothing calls it. The wintrap scan skips folders with their own go.mod: a finished run leaves Go files in bench/runs and would otherwise turn that test red for a colleague.
- **2026-12-28 11:27 · Berk** — waiting: hidden checks on the reference and one TINY run (arm B4) from a fresh clone, background job of this worker, since 12:27
- **2026-12-28 11:51 · Berk** — Found by the fresh clone and closed: harness/lanes.py was not executable; proxy.golang.org still resolved over IPv6 inside the sandbox; the sandbox left an empty folder per start in /dev/shm; hidden.sh hid a missing Go toolchain in its log; BASE and CACHE from a user's shell would have silently changed the start project (option removed). The judge path was run with a stand-in for claude, not with a model. The real TINY run is not in the results, its name try1 is the README's example and a job with a result is skipped.
- **2026-12-28 11:52 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 11:52 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 11:52 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 11:52 · Berk** — waiting: bug hunt (background agent) since 12:52
- **2026-12-28 12:23 · Berk** — bughunt: change: blocker: bench/harness/sandbox.sh:20 - class: the login folder is mounted writable and only the entries that exist in it at the start are covered, so everything a run creates there lands in the real folder of the user; example: BENCH_CLAUDE_HOME (or ~/.claude) that holds only the login, no projects/ and no skills/, which README section 4 suggests ("only the login is used"): the transcripts go to the real projects/, prepare.sh with a board installs the jaira roles into the real skills/, a CLAUDE.md the agent writes stays there and is seen by later runs, and the run is reported with 0 tokens because collect.py and lanes.py find no transcript; confirmed: ran harness/prepare.sh, cell.sh and collect.py with a stand-in for claude and a folder with only .credentials.json: "tok 0", claude-projects empty, transcript and jaira roles in the login folder
- **2026-12-28 12:23 · Berk** — bughunt: change: blocker: bench/harness/cell.sh:22 with bench/harness/series.py:29 - class: ending the queue does not end the cell, and nothing holds a cell for one worker; README section 5 says "Stop the queue whenever you like and start it again with the same command". Example 1, Ctrl-C: claude ends with 130, unshare and bash go on, cell.sh takes it for a crash and starts the agent again after 30 s, series.py stays alive. Example 2, kill of series.py: cell.sh and the agent go on, the same command starts a second cell.sh and a second agent in the same repository, and the run is collected and graded while the first agent still works. A paid run goes on unseen or its result is wrong; confirmed: ran series.py with a stand-in for claude, SIGINT to the process group (times: "end 1 rc=130", "start 2" 30 s later) and SIGTERM to series.py (two cell.sh on one cell, "done" logged 29 s before "end 1")
- **2026-12-28 12:23 · Berk** — bughunt: change: blocker: bench/harness/collect.py:77 and :87 - class: a claude process that ends without a result event (Ctrl-C, reboot, crash, lost connection) is left out of the cost, and without an "end" line in times also out of the minutes, while its tokens are counted; so the cost and minutes in summary.json, RESULTS.md and lanes.py are too low after every stop, which the README calls harmless, and no output says so (restarts is not a column of RESULTS.md); example: a cell with a first process of 2 h that was cut off and a second one of 10 min gives cost 1.0 $ (only the second) and 10.0 min, with the tokens of both; confirmed: ran collect.py on such a cell made with a stand-in for claude
- **2026-12-28 12:23 · Berk** — bughunt: change: bench/harness/sandbox.sh:20-22 - class: names in the login folder that the masking loop does not cope with. (a) $(basename $p) and [ -d $p ] are not quoted: a file with one space in its name is not covered and the agent reads it, against README section 3 ("those files and folders are empty"); with two spaces the sandbox does not start, only "basename: extra operand". (b) a relative symbolic link, as dotfile managers make them (CLAUDE.md -> ../dot/CLAUDE.md), points nowhere from the mount place: "mount point is a symbolic link to nowhere", rc 32, no run can start. Confirmed: ran sandbox.sh with an invented login folder: "my notes.md" was printed inside, "my own notes.md" rc=1, relative link rc=32
- **2026-12-28 12:23 · Berk** — bughunt: change: bench/harness/sandbox.sh:26 - class: /etc/hostname is taken as a search pattern without a look at it; example: the name "localhost" (default on some systems) turns "127.0.0.1 localhost" into "127.0.0.1 sandbox", so localhost has no address in the hosts file; a missing or empty /etc/hostname gives "no previous regular expression" and stops the sandbox. Confirmed: ran the sed line alone with both values; the mount on a missing file: read
- **2026-12-28 12:23 · Berk** — bughunt: change: bench/harness/collect.py:104 - class: a missing or old result of the hidden checks is taken as success. (a) collect.py ignores the exit code of hidden.sh: without hidden.json it writes a summary.json with hidden_error, exits 0, series.py logs "done" and skips the job for ever, report.py shows 0/0 and "-", brief.py ends with KeyError hidden_task. (b) hidden.sh:11 does not remove an old hidden.json in the out folder, so a failed check run returns 0 with the old result. (c) report.py:21 and brief.py:6 read the copy in summary.json, so checking a run again with hidden.sh, as GRADING.md demands after a corrected check, changes no grade. Confirmed: ran collect.py, hidden.sh, series.py --dry and brief.py with an inner/hidden.py that ends with 3; (c) read
- **2026-12-28 12:23 · Berk** — bughunt: change: bench/harness/series.py:44-48 - class: a job that can never start makes the queue wait for ever without a word; example: harness/agent-limit 1 (README: "the number of agents that may run at once") and any board with AGENTS=2: no line, no end; the same with less than 20 GB free disk or 2.5 GB memory (line 45). Confirmed: ran series.py with limit 1 and "B4 TINY z1": no output in 40 s; disk and memory: read
- **2026-12-28 12:23 · Berk** — bughunt: change: bench/harness/series.py:16 - class: queue lines are not checked against what is on the disk. (a) ready() looks for results/<run>/summary.json, but a judge needs runs/<run>/final: queues/sd2-exploration.txt, whose first line says "Run it with", has A0 SD2 1 and 2 as done in a clone, so it pays for the boards and then all judges of the groups fail. (b) an arm that does not exist ends the queue with a traceback from weight() instead of failing this one job. Confirmed: ran series.py --dry in a fresh copy and judge.py on A0__SD2__1 and 2 (FileNotFoundError runs/.../final), series.py with "B9 TINY a"
- **2026-12-28 12:23 · Berk** — bughunt: change: bench/harness/state.py:32 - class: stderr.log is never emptied and its last 2000 characters are searched for a usage limit, so an old limit text makes a later, other failure look like a limit; it then waits 900 s and tries again without an end, because only cuts are counted (cell.sh:22). Example: one limit, then a claude or Go that is not found any more. Confirmed: ran state.py with two streams without a result and an old limit line in stderr.log: "limit abc 900"
- **2026-12-28 12:23 · Berk** — bughunt: change: bench/harness/cell.sh:19 - class: a limit per ticket is counted over the whole run; README section 2 says at most four pushes per ticket, but the check is 4 x ticket number against all pushes so far; example: ticket 5 gets up to 20 when tickets 1 to 4 needed none. Confirmed: ran the expression with i=5
- **2026-12-28 12:23 · Berk** — bughunt: change: bench/harness/judge.py:44 - class: grades of a judge are checked for being numbers, not for their range 0 to 10; example: F1 = 95 is accepted, stored and counted by report.py. Confirmed: read
- **2026-12-28 12:24 · Berk** — bughunt: change: bench/harness/hidden.sh:10 - class: an outer time limit that does not end the box; timeout sends TERM, unshare and the first process in its own process namespace ignore it, so "timeout 1800" waits until the box ends by itself. Confirmed: ran timeout 3 testbox.sh <dir> sleep 25: rc 124 after 25 s
- **2026-12-28 12:26 · Berk** — bughunt: change: blocker: bench/harness/inner/hidden.py:19-21 with bench/hidden/_lib/bench.py main() - class: when the check files are cut off after 700 s, only the checks that ran are in the result, and collect.py:108 and report.py:21 take their number as the total, so a solution that hangs is graded on a part of the checks and gets too many points; hidden.json, summary.json and RESULTS.md do not say that checks are missing. Example: the SD2 reference with a deadlock in Desk.Return gives 42 of 65 (65 %, 25.8 of 40 points) although the set has 234 checks; 169 were never run. Confirmed: ran harness/hidden.sh on that code with the real SD2 checks ("TIMEOUT" in hidden.log, 65 entries in hidden.json); the unchanged reference needs 129 s and gives 234 of 234
- **2026-12-28 12:26 · Berk** — hunt report: 13 findings, all change, 4 of them blockers, all as notes on M0JSPY | read whole: bench/harness with inner/, README, GRADING, RESULTS, queues, the arm.env and models of all arms, hidden/_lib, hidden/_base, tasks/TINY, and of bench/base2 the packages store, journal, hooks, desk and jobs; read as a diff: internal/wintrap/wintrap_scan_test.go, docs/LANE-EVAL.md, .gitattributes; results/ checked by script only (hidden.json and summary.json agree in all 6 runs, no home path or address of a person) | not read whole: the rest of base2, the check files SD and SD2 (they were run: 234 of 234 on the reference, 3 of 234 on the bare start project), the reference patches, tasks SD and SD2, the lane texts in arms/. Defects seen in base2 are not findings here, because hidden/_base says that some are there on purpose (D1, D4) and the tasks build on them. No real model was run, so how claude itself reacts to Ctrl-C was only tried with a stand-in. The hunter had opened the ticket text before the role said not to; every finding was checked against the code alone
