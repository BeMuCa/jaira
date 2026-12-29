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
updated-at: 2026-12-29T15:11:16Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-846268
claimed-at: 2026-12-29T14:53:01Z
outcome-what: "The queue counts heavy runs for a second small one, counts a small one as planned until two minutes and then with what it took, keeps small ones in order, and no longer lets a run just started hide outside load. It learns per repository and kind, never lower from a full machine, and counts orphans through the control group. jaira queue shows kinds by repository."
outcome-why: "On 4 cores 8 runs started together, load 26: the plan was too low, shared by all repositories, and small runs were let loose beside the heavy ones."
outcome-resolves: "All seven items, each with a test; measurement in the note. Checked: concurrency (all decisions under registry.lock, tests of one round), error paths (no control group, unreadable loads.json, repository gone), unusual input (old loads.json, JAIRA_TEST_MACHINE), permissions (only own cgroup files are read)."
executed-by: opus-5-6 medium
review-summary: "core/queue/queue.go admit: a small run gives way to an earlier waiting one without end; one that is suspended (Ctrl-Z while it waits) keeps its lock and would hold up every small run on the machine for ever. End it after 'patience', as heldFor does. internal/cli/queue.go: rewrap the help lines the change made too long."
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# jaira queue laesst auf einer kleinen Maschine zu viele Laeufe zugleich los

## Definition of Done

- [x] Der Fall ist als Test nachgestellt: 4 Kerne, mehrere wartende Suiten und kleine Laeufe zugleich; ohne die Aenderung starten zu viele
  proof: core/queue/crowd_test.go TestASmallMachineIsNotOverrun; against the code before (go test -overlay) it fails, see note
- [x] Was ein Lauf auf einer vollen Maschine verbraucht hat, senkt den Plan nicht; Test
  proof: core/queue/queue_test.go TestAFullMachineTeachesNoLightRuns, TestLearn
- [x] Gelernt wird je Repo und Art, nicht ueber alle Repos; alte Eintraege bleiben lesbar; Test
  proof: core/queue/queue_test.go TestLearnedForEachRepository (old kinds entry read, per repository learned)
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
