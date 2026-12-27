---
id: 01MAWC4QVCNBGKMRN87AH6XDTS
title: Der Test TestARunIsMeasuredWithItsChildren/short faellt auf einem vollen Rechner zufaellig um
status: done
ready: true
creator: Sascha
goal: "Die CI faellt nicht mehr wegen einer Messung um, die nur auf einem vollen Rechner daneben liegt."
context: |-
  Am 27.12.2026 in der CI von PR 367 rot (Ubuntu), der PR aendert core/queue nicht.
  core/queue/queue_test.go:266: gezeigt waren 0,0050 Kerne, gelernt 0,0116; verlangt ist mindestens die Haelfte (0,0058).
  Im Fall short laufen lauter kurze Prozesse, die auf einem vollen Rechner fast keine Rechenzeit bekommen. Bei so kleinen Werten sagt das Verhaeltnis nichts.
definition-of-done: "Der Fall short prueft weiter, dass kurze Kindprozesse mitgezaehlt werden, haengt aber nicht mehr am Verhaeltnis zweier winziger Werte; 20 Laeufe unter Volllast sind gruen"
tags:
  - ci
blocked-by: []
related:
  - 01MAWA2J8JWQBJNCXZS280CEVF
commits:
  - b5be4f57a4bd24df000dea4e1e3b994bee1caf1e
  - 6dd9496f45099a22ab88214952f086cf4edae1ea
  - 8637415b2b8f0eb12c8c5f2d517ae210cf119b2a
created-at: 2026-12-27T18:27:55Z
updated-at: 2026-12-27T19:43:57Z
assignee: Sascha
assigned-by: Sascha
updated-by: Sascha
claimed-by: NVV6MG-3701829
claimed-at: 2026-12-27T19:22:44Z
executed-by: opus-5-6 medium
outcome-what: "Test only (core/queue/queue_test.go): the measured command works until its children used 0.3 s of processor time (at least 5 s), then idles past one more look; the test watches the whole run and compares the work of all looks added up, not the highest look, with what was learned; the 100 MB child starts its 5 s once it holds the memory."
outcome-why: "On a full machine the live value was a single 10 ms tick and the looks covered only the first 4.5 s, so the ratio to the whole run said nothing. The memory half of case parent failed under the same load, too. Comparing the highest look (first version) let uncounted children pass on a full machine."
outcome-resolves: "Short children not being counted fails the test with and without load (mutant red 6/6 and idle); the right code is green 20/20 under load. Checked: concurrency (observer ends with the run), error paths; the change writes nothing and takes no input."
review-summary: "Full review (the uncommitted, generated AGENTS.md/CLAUDE.md block puts the change over the delta limit). Only one test changed, nothing in the program. The command the test measures now works until its child processes have used at least 0.3 s of processor time (and at least 5 s by the clock), then idles 3 s, so one more look still sees all of it. The test watches the whole run, adds up the work of all looks and asks for at least half of what was learned at the end. Before, it compared the highest look of the first 4.5 s with the average of the whole run, which on a full machine was one 10 ms tick against another. The finding of the first review is closed: with ended children left out of the count the test now fails under load too."
review-gaps: |-
  note: limit: core/queue/queue_test.go:227 - the fuller the machine the longer the test: about 45 s for a case at 0.008 cores, only the time limit of go test ends it
  note: elsewhere: core/queue/run_unix.go:422 - a reused process id counts a foreign process to the run, there before this change, ticket T4CREV
test-verdict: "pass: core/queue with -race, internal/wintrap, role version test, build, vet (linux, windows, darwin), commit and shipped-history checks green at 6dd9496f4; DoD 1: fixed test 20/20 green under load, mutant without ended children red 6/6 there and red without load; the change writes nothing, no two-writer case. macOS and Windows only vetted, not run. Whole suite: not run yet"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2"
review-verdict: "accept: the definition of done holds; own runs: right code green 6 of 6 under load and 1 of 1 idle, code that does not count ended children red 6 of 6 under load and 1 of 1 idle; the 20 runs under load are the implementer's, not repeated in full"
review-round: 2
review-check: "1. cd ~/projects/.worktrees/jaira-h6xdts && go test ./core/queue -run TestARunIsMeasuredWithItsChildren -count=1 -v  2. after about 16 seconds the lines for parent and short both say PASS  3. there is nothing to see in the app: only this test changed"
review-verdict-gaps: |-
  note: limit: core/queue/queue_test.go:227 - the fuller the machine the longer the test: about 45 s for a case at 0.008 cores, only the time limit of go test ends it
  note: elsewhere: core/queue/run_unix.go:422 - a reused process id counts a foreign process to the run, there before this change, ticket T4CREV
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: "true"
given-back: 0 before round 2
---

# Der Test TestARunIsMeasuredWithItsChildren/short faellt auf einem vollen Rechner zufaellig um

## Definition of Done

- [x] Der Fall short prueft weiter, dass kurze Kindprozesse mitgezaehlt werden, haengt aber nicht mehr am Verhaeltnis zweier winziger Werte; 20 Laeufe unter Volllast sind gruen
  proof: core/queue/queue_test.go:292 in measured compares the summed work of all looks, bound by leastSpent (:198, :227); 20/20 green under load (cores 1-2 full, 9 busy loops + 10 tests each), mutant without ended children red 6/6 there

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 18:29 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 18:30 · Sascha** — Cause: ps/proc count in 10 ms ticks and a look is 2 s, so 0.0050 cores shown was ONE tick. Also the test compared only the looks of the first 4.5 s with the whole run, so work after the last look counted as missing. Decision: no looser threshold; the command now works until its children have used a set amount of CPU time and then idles past one more look - then the highest look cannot be below the run's average, however full the machine is. Same for case parent (same comparison).
- **2026-12-27 18:31 · Sascha** — waiting: 20 runs under full load, old test and mutant as controls (background shell, scratchpad load.sh) since 18:31
- **2026-12-27 18:39 · Sascha** — First load run (12 spinners on the test's one core): new 20/20 green, but the OLD test was green 8/8 too - that load (0.038 cores learned) is weaker than the CI's 0.0116, so it proves nothing. Repeating with 48 spinners.
- **2026-12-27 18:39 · Sascha** — waiting: load run with 48 spinners (background shell) since 18:39
- **2026-12-27 19:00 · Sascha** — 48 spinners reproduce it: old test red 14/15 (all in case parent, memory: the child had not touched its 100 MB by the last look), new one red 3/20 for the same reason, mutant (ended children not counted) red 2/2. Fixed: the child's 5 seconds start only once it holds its memory. Repeating 20 runs.
- **2026-12-27 19:00 · Sascha** — waiting: 20 runs with 48 spinners (background shell) since 19:00
- **2026-12-27 19:19 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 19:19 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 19:19 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 19:21 · Sascha** — waiting: bug hunt (background agent) since 19:21
- **2026-12-27 19:21 · Sascha** — bughunt: pre-existing: core/queue/run_unix.go:422 - class: a process id of the last look that ps no longer lists under the run is read again by number alone (exact -> spent), with no check that it is still the same process; example: a child ends and within the 2 s to the next look its id goes to a program outside the run: that program's whole processor time counts as the run's, and it stays in the tree for every later look, so Used and the learned cores are too high. Rare: needs a reused id, realistic only with a small pid_max (32768) and many forks; blame: 1a80215d1 and d4b752a09 (WCTRBP, before the ticket); ran: scratch test that puts a foreign busy process's id into usage.tree (spent 0.94, 1.44, 1.95 s in three looks for a run that did nothing); the id reuse itself was simulated, not provoked
- **2026-12-27 19:21 · Sascha** — hunt report: 1 finding, 0 change, 1 pre-existing, as a note on H6XDTS | read whole: package core/queue (all platforms and tests); AGENTS.md and CLAUDE.md only as their uncommitted diff (generated block, adds lines only) | not checked: Windows and macOS only read and vetted, not run; the test ran 2/2 green with -race but not under full load by me; the hunter had seen the ticket's text and outcome before reading the role's rule not to, so these eyes were not fully fresh
- **2026-12-27 19:21 · Sascha** — bughunt: done at b5be4f57a - 1 finding (0 change, 1 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/queue/queue_test.go
- **2026-12-27 19:22 · Sascha** — bughunt pre-existing (reused process id) filed as T4CREV: another subject, the measuring itself, not this test
- **2026-12-27 19:22 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 19:22 · Sascha** — waiting: review (fresh agent in its own tab) since 19:22
- **2026-12-27 19:30 · Sascha** — waiting: review (fresh agent, tab t1b9) since 19:22; it stood at an approval dialog for rm of its own scratch logs, which Claude Code blocks by itself after 2 min - not answered by me
- **2026-12-27 19:34 · Sascha** — review: done at b5be4f57a
- **2026-12-27 19:34 · Sascha** — review: fix-now: core/queue/queue_test.go:287 - under full load case short stays green although ended children are not counted (load_linux.go f[11:13] instead of f[11:15]: 11 of 11 green with 9 busy loops at normal priority on the test's core). In the observer replace the highest cores by a sum, before most.Seconds is updated: sum += used.Cores * float64(max(0, used.Seconds-most.Seconds)); compare sum < took.Cores*float64(took.Seconds)/2 and adapt the comment above. Tried: right code 0.35-0.38 of 0.39 under load and 1.6 of 1.6 idle, broken code 0.07-0.08 of 0.39 and 0.24 of 1.7. Correction to the outcome: the mutant was red under the much heavier 48-loop load, not at the load of the CI run.
- **2026-12-27 19:35 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 19:35 · Sascha** — stop-after-fix set by the worker: the fix is a few lines in one test, no lock, no parser
- **2026-12-27 19:36 · Sascha** — waiting: parallel load run, 20x fixed test on cores 1-2, 6x mutant on core 3 (background shell) since 19:36
- **2026-12-27 19:36 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 19:37 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 19:38 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 19:38 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 19:38 · Sascha** — waiting: second review (new fresh agent in its own tab) since 19:38
- **2026-12-27 19:41 · Sascha** — review: ran at 6dd9496f4: 9 busy loops on one core plus 6 right and 6 broken test binaries (load_linux.go f[11:13], by go build overlay) at once: 6/6 green, 6/6 red (0.057-0.073 of about 0.37 s shown). go test ./core/queue, ./internal/wintrap and the role version test green; go vet for linux, windows, darwin clean. Windows and macOS not run.
- **2026-12-27 19:41 · Sascha** — review: done at 6dd9496f4
- **2026-12-27 19:42 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 19:42 · Sascha** — report: only core/queue/queue_test.go changed: the measuring test works a set amount of processor time and compares the summed work of all looks; 20/20 green under load, uncounted children fail it | signoff, context 154k of 1000k, cache warm 60 min after the last answer | open: a person accepts it; whole suite: not run yet; T4CREV (reused process id, pre-existing) filed; AGENTS.md and CLAUDE.md carry an uncommitted update of the generated jaira block that this worker did not make and did not commit
- **2026-12-27 19:43 · Sascha** — decision (teamlead 2026-12-27): keine neue Hunt fuer 6dd9496f4, das Delta nach b5be4f57a aendert nur core/queue/queue_test.go und die Review hat es gelesen.
- **2026-12-27 19:43 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
