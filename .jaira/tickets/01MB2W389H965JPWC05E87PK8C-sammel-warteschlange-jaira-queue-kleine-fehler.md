---
id: 01MB2W389H965JPWC05E87PK8C
title: "Sammel: Warteschlange (jaira queue) - kleine Fehler"
status: optimize
ready: true
creator: Sascha
assignee: Sascha
goal: Die Warteschlange zaehlt richtig und raeumt hinter sich auf.
context: |
  Zusammengelegt am 2026-12-30 auf Wunsch der Person: was zusammen gemacht werden kann, wird zusammen gemacht (ein Worker, ein Review, ein PR).
  Jeder Teil unten war ein eigenes Ticket; die Punkte der Checkliste tragen seine Nummer.

  ## EFVG49 - Hintergrundlaeufe: gleichzeitige Befehle starten sie doppelt, und ein Stempel aus der Zukunft haelt sie an
  Ziel: Ein faelliger Hintergrundlauf startet genau einmal, auch bei gleichzeitigen Befehlen und nach einer verstellten Uhr.
  Zwei Fehler an derselben Stelle: Due/Spawn in core/bgrun/bgrun.go und Stale/PollCache in core/selfupdate/cache.go.
  1. Pruefen und Stempeln sind zwei Schritte ohne Sperre. Gleichzeitige Befehle sehen alle den alten Stempel, jeder startet einen eigenen Lauf. Im Versuch mit 8 Goroutinen: 30 von 200 Runden.
  2. Ein Stempel aus der Zukunft gilt als frisch. Ging die Uhr einmal 1000 Stunden vor, stehen fetch, snapshot und Release-Pruefung bis dahin still, ohne Meldung.
  Gefunden vom Bughunt zu XP80GG am 2026-12-24, war schon vorher da.
  Zuerst ansehen: 5NKCF2 (Branch feat/5nkcf2) bringt core/bgrun/lock.go mit und sperrt den fetch schon; hier bleibt nur, was danach noch offen ist.

  ## V8JV37 - jaira queue run gibt jedem Lauf einen eigenen temporaeren Ordner auf der Platte
  Ziel: Viele Testlaeufe auf einem Rechner fuellen /tmp nicht mehr, und kein Lauf scheitert, weil ein anderer den Platz verbraucht hat.
  Am 2026-12-24 um 21:09 war /tmp auf dem Server voll (tmpfs im RAM, 7,9 GB): Tests aller Sessions und eine Landung brachen mit 'No space left on device' ab, die Ursache sah aus wie ein Fehler im Code.
  Auf dem Server macht es seitdem das Hilfsskript 'heavy' so: je Lauf ein neuer Ordner unter /var/tmp als TMPDIR, am Ende geloescht, auch bei TERM. 'jaira queue run' ersetzt dieses Skript und kann es noch nicht.
  Falle: TMPDIR war dort ueberall schon auf /tmp gesetzt; 'gesetzt gewinnt' allein haette nichts geaendert.

  ## TCMV8M - Schlange unter Windows: eine kurze Speicherspitze gilt bis zum Ende des Laufs als Dauerverbrauch
  Ziel: Auch unter Windows zaehlt in der Schlange, was ein Lauf dauernd braucht, nicht seine hoechste Spitze.
  Rest aus dem Review von 5KQQRJ (2026-12-28), nur unter Windows; im Code gelesen, nicht auf Windows ausgefuehrt.
  core/queue/run_windows.go:93 liefert den bisherigen Hoechstwert des Speichers, der nie sinkt. queue.go:250 nimmt ihn als 'steady'. Nach einer Spitze ueber dem Plan duerfen kleine Laeufe bis zum Ende des Laufs wieder an einem wartenden grossen vorbei.

  ## 3ZWDH6 - Schlange: angehaltene Laeufe zaehlen falsch
  Ziel: Ein angehaltener Lauf verfaelscht keinen Plan und haelt die Schlange nie an.
  Zwei alte Fehler, gefunden beim Review von TS5QW2:
  1. core/queue/run_unix.go: die Zeit im Stillstand (Ctrl-Z) zaehlt als Arbeitszeit; so ein Lauf lernt zu wenige Kerne.
  2. core/queue/queue.go registry: wird ein Prozess genau dann angehalten, wenn er registry.lock haelt, steht die ganze Schlange, bis er geweckt wird (1 Treffer in 729 Versuchen).
definition-of-done: "[EFVG49] Test: viele gleichzeitige Spawn-Aufrufe auf einen Stempel starten einen Lauf, fuer bgrun und selfupdate"
tags:
  - cli
  - concurrency
  - core
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T07:02:10Z
updated-at: 2026-12-30T09:14:39Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T08:37:18Z"
claimed-by: NVV6MG-572911
claimed-at: 2026-12-30T08:37:46Z
executed-by: sonnet-5-6 medium
outcome-what: "bgrun/selfupdate claim a run under a lock, future stamp is due; queue run makes a per-run temp folder on disk and removes it; Windows reports current job memory; suspended time is left out; a registry.lock held 5s by one holder is taken away"
outcome-why: "fifth batch of queue faults: double background runs, /tmp filled, Windows peak counted for good, suspended runs falsifying plans and stopping the line"
outcome-resolves: "items 1-5,7-9 with tests; item 6 (CI windows-latest) needs a PR and stays open"
review-summary: none
---

# Sammel: Warteschlange (jaira queue) - kleine Fehler

## Definition of Done

- [x] [EFVG49] Test: viele gleichzeitige Spawn-Aufrufe auf einen Stempel starten einen Lauf, fuer bgrun und selfupdate
  proof: core/bgrun/claim_test.go TestOneOfManyStartsTheRun; core/selfupdate/claim_test.go TestOneOfManyRefreshes
- [x] [EFVG49] Test: ein Stempel aus der Zukunft gilt als faellig, fuer bgrun und selfupdate
  proof: core/bgrun/claim_test.go TestAStampFromTheFutureIsDue; core/selfupdate/claim_test.go TestOneOfManyRefreshes (from the future)
- [x] [V8JV37] jaira queue run setzt TMPDIR (Windows: TMP und TEMP) auf einen neuen Ordner je Lauf ausserhalb eines RAM-Dateisystems; ein eigener Wert ausser dem Standardordner bleibt; Test
  proof: core/queue/tmp.go TempDir; core/queue/tmp_test.go TestTempDir; internal/cli/queue_tmp_unix_test.go TestQueueRunHasATemporaryFolderOfItsOwn
- [x] [V8JV37] Der Ordner ist nach dem Ende weg, auch nach Ctrl-C, TERM und mit schreibgeschuetzten Dateien darin; Reste eines gekillten Laufs raeumt der naechste weg; Test
  proof: internal/cli/queue_tmp_unix_test.go TestQueueRunHasATemporaryFolderOfItsOwn (end, SIGINT, SIGTERM, kill -9); core/queue/tmp_test.go TestTempDir (read-only)
- [x] [TCMV8M] Fuer steady wird unter Windows der jetzige Speicher des Jobs gelesen; Test mit einer Spitze am Anfang
  proof: core/queue/run_windows.go jobMemory; core/queue/run_windows_test.go TestJobMemoryFallsAfterAPeak (compiled with GOOS=windows, not run here)
- [ ] [TCMV8M] In der CI auf windows-latest gruen
- [x] [3ZWDH6] Stillstand zaehlt nicht als Laufzeit; Test
  proof: core/queue/run_unix.go usage.idle; core/queue/run_unix_test.go TestUsageLeavesOutSuspendedTime
- [x] [3ZWDH6] Ein angehaltener Prozess mit registry.lock haelt die anderen hoechstens eine genannte Zeit auf; Test
  proof: core/queue/lock_unix.go registry (staleAfter 5s); core/queue/registry_unix_test.go TestRegistryIsTakenFromAStuckHolder
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/87PK8C.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 08:37 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. Branch starts from feat/ts5qw2 (queue code not merged yet). The two 'elsewhere' notes of TS5QW2 (suspended time counted as work; a stopped process holding registry.lock) may be fixed along if small.
- **2026-12-30 08:37 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 08:56 · Sascha** — waiting: internal/cli queue tests in the heavy queue (background) since 08:56
- **2026-12-30 08:56 · Sascha** — decisions: future stamp is due when more than Every ahead (same as selfupdate.Stale already had); temp folder /var/tmp/jaira-<uid>/run-*, else ~/.jaira/tmp, Windows %TEMP%/jaira-runs; registry.lock is taken away from the same holder after 5 s (poll, no pid check: covers SIGSTOP and frozen too); suspended time = all processes T, or a look late by >3 intervals without the work it would have done. DoD 6 (CI windows-latest) can only run on a PR: stays open.
- **2026-12-30 09:14 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:14 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
