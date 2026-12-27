---
id: 01MAWC4QVCNBGKMRN87AH6XDTS
title: Der Test TestARunIsMeasuredWithItsChildren/short faellt auf einem vollen Rechner zufaellig um
status: critique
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
commits: []
created-at: 2026-12-27T18:27:55Z
updated-at: 2026-12-27T19:19:06Z
assignee: Sascha
assigned-by: Sascha
updated-by: Sascha
claimed-by: NVV6MG-3141179
claimed-at: 2026-12-27T18:28:58Z
executed-by: opus-5-6 medium
outcome-what: "Test only (core/queue/queue_test.go): the measured command works until its children used 0.3 s of processor time (at least 5 s), then idles past one more look; the test watches the whole run, takes the highest cores and memory each from whichever look had it, and checks the work done; the child's 5 s start once it holds its 100 MB."
outcome-why: "On a full machine the live value was a single 10 ms tick and the looks covered only the first 4.5 s, so the ratio to the whole run said nothing. The memory half of case parent failed under the same load, too."
outcome-resolves: "Short children not being counted still fails the test (mutant without cutime/cstime: red with and without load); under a load where the old test failed 14 of 15 runs the new one is green 20 of 20. Checked: concurrency (observer ends with the run), error paths, input n/a, permissions n/a."
---

# Der Test TestARunIsMeasuredWithItsChildren/short faellt auf einem vollen Rechner zufaellig um

## Definition of Done

- [x] Der Fall short prueft weiter, dass kurze Kindprozesse mitgezaehlt werden, haengt aber nicht mehr am Verhaeltnis zweier winziger Werte; 20 Laeufe unter Volllast sind gruen
  proof: core/queue/queue_test.go:287 in measured, work bound by leastSpent (:198, :227); 20/20 green with 48 spinners on the test's core, old test 14/15 red there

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
