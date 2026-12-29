---
id: 01MB0Q24TVA480ZJRH6SYA7DJ0
title: jaira queue laesst auf einer kleinen Maschine zu viele Laeufe zugleich los
status: in-progress
ready: true
creator: Sascha
goal: "Die Schlange startet nur, was die Maschine wirklich traegt; die Last bleibt in der Naehe der Kernzahl."
context: |-
  Gemessen am 2026-12-29 10:53 auf einem Server mit 4 Kernen, Version 0.8.8 (ZZAX2Y): 8 Laeufe zugleich, Last 26.
  Darunter vier mit --as suite, geplant mit je 1,0 Kernen, und vier kleine. Kurz vorher warteten sie, dann starteten sechs in derselben Sekunde.
  Was wir sehen, noch nicht bewiesen:
  1. Die Art 'suite' gilt fuer alle Repos zusammen: ein winziger Testlauf senkt den Plan fuer eine ganze Suite (gelernt: 0,98 Kerne, 616 MB).
  2. Auf einer vollen Maschine bekommt ein Lauf wenig Zeit und gilt danach als leicht. So laesst die Schlange immer mehr los.
  3. Go-Tests starten tausende kurze git-Prozesse. Es ist zu pruefen, ob die in der Messung fehlen ('takes 0.1 cores').
  4. Die VM bekam zeitweise 20 % ihrer Rechenzeit vom Host nicht (steal in vmstat); das zaehlt heute nicht mit.
  Stellen: core/queue/learn.go, load_linux.go, queue.go. Notbehelf auf dem Server: ein Vorschalter wartet auf Last unter 12.
definition-of-done: "Der Fall ist als Test nachgestellt: 4 Kerne, mehrere wartende Suiten und kleine Laeufe zugleich; ohne die Aenderung starten zu viele"
tags:
  - concurrency
  - core
blocked-by: []
related: []
commits:
  - a5b1f581089ce3f077886227390560c6b701dcb2
created-at: 2026-12-29T10:55:42Z
updated-at: 2026-12-29T16:37:52Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-846268
claimed-at: 2026-12-29T14:53:01Z
outcome-what: "The queue counts heavy runs for a second small one, counts a small one as planned until two minutes and then with what it took lately, keeps small ones in order (ten minutes at most behind a suspended one), and no longer lets a run just started hide outside load. It learns per repository and kind (kept 30 days), never lower from a full machine, and counts orphans through the control group."
outcome-why: "On 4 cores 8 runs started together, load 26: the plan was too low, shared by all repositories, and small runs were let loose beside the heavy ones."
outcome-resolves: "All seven items, each with a test; measurement in the notes. Checked: concurrency (nested runs, one round), error paths, unusual input, permissions."
executed-by: opus-5-6 medium
review-summary: "none"
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "the correction removed Slot.work and Slot.peakMB (Slot.last already holds the looks) and the stat of foreign folders; known.Kinds stays, read only, for files of older versions; the model test looks every two seconds (52 s to 12 s)"
test-verdict: "pass: race run of core/queue, internal/cli Queue, wintrap, shipped files, vet on three systems, build: exit 0; DoD 1-7 checked; behaviour by hand, see note"
hunt-verdict: "fail: a run shorter than the first look lowers the plan on a full machine, against item 2"
---

# jaira queue laesst auf einer kleinen Maschine zu viele Laeufe zugleich los

## Definition of Done

- [x] Der Fall ist als Test nachgestellt: 4 Kerne, mehrere wartende Suiten und kleine Laeufe zugleich; ohne die Aenderung starten zu viele
  proof: core/queue/crowd_test.go TestASmallMachineIsNotOverrun; against the code before (go test -overlay) it fails, see note
- [x] Was ein Lauf auf einer vollen Maschine verbraucht hat, senkt den Plan nicht; Test
  proof: core/queue/queue_test.go TestAFullMachineTeachesNoLightRuns, TestLearn
- [x] Gelernt wird je Repo und Art, nicht ueber alle Repos; alte Eintraege bleiben lesbar; Test
  proof: core/queue/queue_test.go TestLearnedForEachRepository
- [x] Kurzlebige Kindprozesse zaehlen mit, wo die Kontrollgruppe das hergibt; Test
  proof: core/queue/limit_linux_test.go TestTheControlGroupSeesShortLivedOrphans; core/queue/run_unix_test.go TestUsageTakesWhatTheControlGroupSaw
- [x] Wird Platz frei, startet in einer Runde nur, was zusammen passt; Test
  proof: core/queue/queue_test.go TestOnlyWhatFitsTogetherStartsInOneRound
- [x] Messung vorher und nachher auf dem Server im Ticket; core/release/notes/<ID>.md
  proof: note 'measured' on this ticket; core/release/notes/YA7DJ0.md
- [x] Ein kleiner Lauf ohne --as, der nach etwa zwei Minuten noch laeuft, zaehlt ab da mit seinem gemessenen Verbrauch, sodass nichts Schweres daneben startet; Test
  proof: core/queue/queue_test.go TestALongSmallRunCountsWithWhatItTook, TestAdmit 'a long small one ...'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 12:26 · Sascha** — Messung 2026-12-29 12:26: Last 33. Kleine Laeufe ohne --as waren ganze Pakete (core/role 6 min, core/refsync 6 min, Cockpit-Suite) und starteten sofort neben zwei Landungen; vier --as cockpit warteten zugleich 39 min, weil ihr Plan 3,0 Kerne nur angenommen ist. Ein kleiner Lauf, der nach 1-2 Minuten noch laeuft, muss ab da als schwerer zaehlen.
- **2026-12-29 14:52 · Sascha** — Teamlead 2026-12-29: branched from feat/yak569 (accepted, its pull request lands now). Keep it small: change what is learned and what is let loose, no new scheduler. Measure on this server only with short synthetic runs (a busy loop of seconds), never by starting real suites side by side. Nobody may be starved: a run that waits keeps its place. The live ~/.jaira is not used by a new build.
- **2026-12-29 15:09 · Sascha** — measured 2026-12-29 (4 cores). Server, 4 suites + 4 small runs of one busy core for 6 s, old plan 0.98 cores: before at most 6 at once (14 s), after at most 4 (33 s). Model of the reported case (crowd_test.go, suites want 2.5 cores, small ones 1.2), most cores wanted at once before -> after: 11.0 -> 6.0, 19.4 -> 4.8, 9.7 -> 6.0, 7.3 -> 4.8, light suites 4.0 -> 3.0. It takes longer in exchange; the model gives no cost to overload, so its times flatter the old code.
- **2026-12-29 15:10 · Sascha** — found out: (3) of the context is true only for processes nobody waits for: waited children count already (live runs: group 0.68 / queue 0.67, 1.98 / 1.88 cores), orphans did not (0.07 s seen of 4.25 s). (4) is no gap: steal is counted as busy in ticks(). The real causes: small runs ignored the heavy ones; a run just started was taken for its plan in 'ours' and hid as much outside load; momentary dips of small runs; the shared plan.
- **2026-12-29 15:10 · Sascha** — decisions (worker): an old entry for all repositories counts with 3/4 of the cores at least, because one poisoned low never recovers (four side by side get one core each and confirm it). Small ones out of patience start only while small ones do not fill the cores; long small ones (1 core or more past 2 min) stop the patience of a heavy one, as a running heavy one does. Not done: telling wanted from given cores on a full machine through cpu.pressure; a kind only ever run on a full machine stays at the assumed 3 cores.
- **2026-12-29 15:10 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 15:11 · Sascha** — critique: core/queue/queue.go admit: a small run gives way to an earlier waiting one without end; one that is suspended (Ctrl-Z while it waits) keeps its lock and would hold up every small run on the machine for ever. End it after 'patience', as heldFor does. internal/cli/queue.go: rewrap the help lines the change made too long.
- **2026-12-29 15:11 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 15:13 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 15:13 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 15:16 · Sascha** — correction to 'measured': the model test was shortened since; its numbers now, before -> after: 11.0 -> 6.0, 19.4 -> 4.9, 9.7 -> 6.0, 7.3 -> 4.8, light suites 3.0 -> 3.0 (most cores wanted at once of 4).
- **2026-12-29 15:16 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 15:16 · Sascha** — waiting: bug hunt (background agent) since 15:16
- **2026-12-29 15:27 · Sascha** — testing: by hand with the built binary (home of its own): old loads.json read and kept, repos written; a failing command exits 1 and teaches nothing; a broken loads.json is measured anew, exit 0; two runs that end side by side both land in repos. Seen: note: edge: the first clean run of a kind in a repository replaces the assumed 3/4 of the cores whole, so 'sleep 3' as suite plans the next suite with 0.0 cores until a real one ends (was so before for the whole machine). Green so far: wintrap, shipped files, build, vet for Linux, Windows, macOS; waiting: race runs of core/queue, internal/cli Queue, and the bug hunt since 15:27
- **2026-12-29 16:25 · Sascha** — bughunt: change: blocker: core/queue/queue.go:486 with 218,223,229-233,241,248 - class: a run started inside a small one waits for the past load of the very run that waits for it. The tree of the small outer run includes its nested run, so after two minutes the outer's plan becomes the average and the peak memory of that nested run; once the nested one ends, around[] no longer skips the outer, and it is charged with max(plan, used) although it only sits there waiting. As long >= 1 core also makes it 'filled', blocked is true and patience never starts. Example: 'jaira queue run -- bash ci.sh' whose script runs 'jaira queue run --as a X' and then 'jaira queue run --as b Y'. The wait grows with the length of X: X at 3 of 4 cores for 600 s holds an unmeasured Y for 1200 s on an idle machine. The peak memory of X stays reserved for as long as the script lives. Second place, same class: line 223 counts the idle outer with 1 core in its first two minutes, so on 2 or 3 cores a first nested heavy run (needs 1.5 or 2.25) does not fit beside it. ran: both binaries with JAIRA_TEST_MACHINE='4 0 16000 12000', X = three busy loops for 130 s: new one 'needs 3.0 cores, 2.1 of 4 are free' with 0.0 cores busy, Y not started after 100 s (timeout, exit 124); the build before the change started Y within 2 s. The 1200 s and the 2-core case ran as a scratch test of admit and report.
- **2026-12-29 16:25 · Sascha** — bughunt: change: blocker: core/queue/queue.go:495-498 with 464-469 - class: the average over the looks at a not-full machine replaces the average of the run, however few those looks are. One look of 2 s is enough, and crowded() (learn.go:117) calls a look not crowded whenever the run itself takes 3/4 of the cores, so on a full machine it is the peaks that are kept and the light looks that are dropped. Example: a small 'go test ./x' that compiles 2 s at 3.6 of 4 cores and then takes 0.5 for 60 s on a full machine: average 0.6, learned 3.6. heavy() pairs that peak with the whole 62 s, so the command is written down as mistaken for small and stands in the heavy line next time, although it was light. The same with --as suite: a plan of 1.0 core jumps to 3.6 at once and comes down only by a quarter per run on a machine that is not full, so nothing runs beside it until then. ran: scratch test with report() and learn(), machine '4 0' then '4 4': next planned Cores:3.6 mistaken=true; for the kind Cores:3.6.
- **2026-12-29 16:25 · Sascha** — bughunt: change: core/queue/learn.go:79 - class: 'the most it took in any repository' is taken by cores alone, memory and time come along from that one repository. Example: suite in a: 3 cores, 500 MB, 10 s; in b: 2 cores, 8000 MB, 900 s; 'kinds' in jaira queue --json then says 500 MB and 10 s, against what the help, docs/COMMANDS.md and the release note promise. Only shown, no plan uses it, so no blocker. ran: scratch test of kinds().
- **2026-12-29 16:25 · Sascha** — bughunt: change: core/queue/learn.go:62-66 - class: file access to foreign folders under the lock of the whole machine. Every run that ends does os.Stat on every repository ever measured while it holds registry.lock (learn, queue.go:499-504). Example: one of them lies on a network drive that does not answer: the stat hangs, and with it every start, look and end in the queue, and 'jaira queue' itself, for all repositories. No blocker: needs a dead mount. read.
- **2026-12-29 16:25 · Sascha** — hunt report: 4 findings, all change, 2 of them blockers, as notes on YA7DJ0 | read whole: core/queue, internal/cli/queue.go; read as a diff only, although due whole: README.md, docs/COMMANDS.md; not read: the queue tests in internal/cli, the end of queue_green.go | not checked: macOS and Windows (read only), a hanging network drive (not tried). The git status given to me at the start showed the subjects of the ticket's commits, and a diffstat part of the ticket's file name; I read nothing else of it
- **2026-12-29 16:25 · Sascha** — bughunt: done at 0d5a7feb4 - first hunt, 4 findings (4 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/queue/crowd_test.go core/queue/learn.go core/queue/limit_linux.go core/queue/limit_linux_test.go core/queue/limit_other.go core/queue/queue.go core/queue/queue_test.go core/queue/run_unix.go core/queue/run_unix_test.go core/release/notes/YA7DJ0.md docs/COMMANDS.md internal/cli/queue.go
- **2026-12-29 16:26 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 16:33 · Sascha** — after hunt 1, all 4 findings fixed at the cause: a run whose inner one waits counts only with what it uses now, and a long small run with the average of the last 30 s, not of its life; the share of a free machine can only keep a plan, never raise it; 'kinds' is the most of each number; a repository is forgotten after 30 days instead of a stat under the lock. Found on the way: on a crowded machine small runs never add up to all cores (outside programs take some), so no patience from 3/4 of them on. Model now: 11.0 -> 4.8, 19.4 -> 4.9, 9.7 -> 4.8, 7.3 -> 4.8, 3.0 -> 3.0 cores wanted.
- **2026-12-29 16:33 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 16:33 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 16:33 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 16:34 · Sascha** — waiting: second bug hunt (background agent) since 16:34
- **2026-12-29 16:37 · Sascha** — bughunt: change: core/queue/queue.go:511 - class: a run that takes more than its plan while the machine is free, and shares a full machine for up to half of its looks, is measured with the average that the full time pulled down, because the free-time rate is capped at the old plan (s.e.Expect.Cores); for a run without --as that plan is 1 core, always below what heavy() asks (1.5 or more), so there the correction can never matter; example, 4 cores: 60 s at 2.9 cores on a free machine, then 50 s at 0.3 on a full one: without --as it is not remembered as heavy, though docs/COMMANDS.md says half the cores for 30 seconds is; with --as suite and a plan of 1 core the plan becomes 1.72, not about 2.9. The cap is there against short peaks, but it cannot tell 2 s from 60 s. Not a blocker: no plan gets smaller by it, and after two minutes a small run counts with its real use; ran: go test -overlay with a scratch test over Acquire, report, learn (Commands stays empty, suite 1.718)
- **2026-12-29 16:37 · Sascha** — bughunt: change: core/queue/queue.go:507 - class: a run that ends before the first look (2 s, 1 s at a terminal) has looks = 0, so crowded is always false and a run on a full machine lowers the plan, against the release note and docs/COMMANDS.md ("What a run took while the machine was full never makes the plan smaller"); example, 4 cores all busy, suite planned with 3 cores: four clean 1 s runs that got 0.2 cores each (a suite answered from the go test cache) take the plan to 2.3, 1.78, 1.38, 1.09, and then suites start side by side until one long run is measured. Marked change because line 507 decides it; before the ticket such a run lowered the plan too. Not a blocker: it needs several very short runs in a row and one long run puts it right; ran: go test -overlay with a scratch test over Acquire, learn
- **2026-12-29 16:37 · Sascha** — hunt report: 2 findings, both change, no blocker, as notes here | nothing read whole as a hunt target: read the correction since 0d5a7feb4 with core/queue/learn.go, queue.go, load.go, run_unix.go, limit_linux.go and internal/cli/queue.go around it; a script with two queued heavy steps, alone and twice side by side, ran through with the built binary (exit 0) | not checked: macOS and Windows, and a real machine under full load (the machine was set through JAIRA_TEST_MACHINE). The commit subjects of the branch were in the session context at the start, so not entirely without the frame
- **2026-12-29 16:37 · Sascha** — bughunt: done at 27186b53f - fix check, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/queue/crowd_test.go core/queue/learn.go core/queue/limit_linux.go core/queue/limit_linux_test.go core/queue/limit_other.go core/queue/queue.go core/queue/queue_test.go core/queue/run_unix.go core/queue/run_unix_test.go core/release/notes/YA7DJ0.md docs/COMMANDS.md internal/cli/queue.go
- **2026-12-29 16:37 · Sascha** — decision (worker 2026-12-29): hunt 2, queue.go:507 is corrected, it leaves item 2 unmet. queue.go:511 stays as edge: a mixed run can be learned too light by design, because peaks alone would else make light runs heavy (hunt 1); it never lowers a plan, and past two minutes the run counts with its real use.
- **2026-12-29 16:37 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
