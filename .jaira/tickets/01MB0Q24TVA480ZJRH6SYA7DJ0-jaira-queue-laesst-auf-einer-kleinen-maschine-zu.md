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
commits: []
created-at: 2026-12-29T10:55:42Z
updated-at: 2026-12-29T15:09:40Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-846268
claimed-at: 2026-12-29T14:53:01Z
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
