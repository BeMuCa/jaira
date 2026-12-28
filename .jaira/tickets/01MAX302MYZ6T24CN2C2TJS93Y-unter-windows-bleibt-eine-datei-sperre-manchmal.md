---
id: 01MAX302MYZ6T24CN2C2TJS93Y
title: "Unter Windows bleibt eine Datei-Sperre manchmal ueber 10 Sekunden belegt, und Schreiber geben auf"
status: optimize
ready: true
creator: alex
assignee: alex
goal: "Schreiben viele jaira-Prozesse zugleich, kommt unter Windows jeder dran; keine Aenderung geht mit 'timed out waiting for lock' verloren."
context: |-
  Am 2026-12-28 in der CI von PR 374 rot (windows 1/3), der PR beruehrt core/inbox und core/ticket nicht.
  core/inbox TestMarkReadBesideARecordLosesNothing: 40 Schreiber; neun geben nach 10 s auf: 'timed out waiting for lock ...inbox.lock'; es fehlen 4 Eintraege und 5 Lesemarken.
  lockFile (core/ticket/store.go) gibt nur auf, wenn die Sperre 10 s lang nicht den Besitzer wechselt. Es hat also ein Halter so lange gebraucht, oder das Loeschen der Sperrdatei ist gescheitert.
  Zu pruefen: scheitert os.Remove der Sperrdatei unter Windows, weil ein Wartender oder der Virenscanner sie gerade offen hat, und wird der Fehler verschluckt?
  Seit PR 369 laufen unter Windows je Teil sechs Testprozesse zugleich (scripts/test-shard.sh), die Rechner sind also voller als vorher.
definition-of-done: Die Ursache ist nachgestellt oder am Code belegt und steht als Notiz am Ticket
tags:
  - concurrency
  - ci
blocked-by: []
related:
  - 01MAV2E00P2JZDSD5YES5NG4KM
commits:
  - 53a507c6989f091850368da2b50d8abffd426c2c
  - a80fbcb53e2180d9f4baabcc8266c435428a8bce
created-at: 2026-12-28T01:07:20Z
updated-at: 2026-12-28T03:12:26Z
updated-by: alex
claimed-by: NVV6MG-3829418
claimed-at: 2026-12-28T02:39:24Z
outcome-what: "lockFile (core/ticket/store.go): der Halter frischt seine Sperrdatei jede Sekunde auf (holdLock, hoechstens 5 min), Wartende warten bis 60 s statt 10 s, solange die Sperre wechselt oder der Halter lebt. Das Loeschen der Sperrdatei wird bis 5 s lang wiederholt (removeLock)."
outcome-why: "Auf vollen Windows-Rechnern brauchen 40 Schreiber zusammen ueber 10 s und einer allein bis 5 s; die Uebrigen gaben auf, ihre Aenderung ging mit Fehlermeldung verloren."
outcome-resolves: "DoD 1-5, belegt mit Windows-Laeufen und Tests. Geprueft: Gleichzeitigkeit (alte und neue Version schliessen sich aus, zweites unlock nimmt niemandem die Sperre), Fehlerwege (Loeschen scheitert, Halter tot), Eingaben und Rechte unveraendert. Grenze: ein lebender, haengender Halter wird erst nach 60 s gemeldet; sind alle Kerne ganz belegt, reicht auch das nicht."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "nur ein Kommentar im Test umgebrochen; renameOver/ReadAtomic haben eine aehnliche Wiederholschleife, aber mit anderer Abbruchregel, darum nicht zusammengelegt"
---

# Unter Windows bleibt eine Datei-Sperre manchmal ueber 10 Sekunden belegt, und Schreiber geben auf

## Definition of Done

- [x] Die Ursache ist nachgestellt oder am Code belegt und steht als Notiz am Ticket
  proof: Notiz zur Ursache; https://github.com/sashasoft90/jaira/actions/runs/52212759200 (alte Sperre, 10.52 s, letzter Wechsel 0-1 s vorher)
- [x] Scheitert das Freigeben der Sperre, wird es wiederholt, statt die Sperre liegen zu lassen; Test, der ohne die Aenderung rot ist
  proof: core/ticket/store.go removeLock; TestUnlockWaitsForAnOpenHandle (Windows, ohne Wiederholen rot in https://github.com/sashasoft90/jaira/actions/runs/52213816591), TestUnlockTriesAgain
- [x] Der Test oben ist unter Windows in der CI mehrfach hintereinander gruen, ohne dass er weniger prueft
  proof: https://github.com/sashasoft90/jaira/actions/runs/52213816591 (nogap shard): 120 von 120 neben dem echten CI-Teil 1/3; core/inbox/inbox_test.go unveraendert
- [x] core/release/notes/<ID>.md, falls Benutzer es merken
  proof: core/release/notes/TJS93Y.md
- [x] Eine Schlange aus vielen Schreibern laeuft leer, auch wenn sie zusammen laenger als 10 s braucht oder einer allein ueber 5 s schreibt; die Sperre eines toten Halters wird weiter nach rund 5 s gemeldet, die eines lebenden nicht als tot gebrochen; Tests
  proof: core/ticket/store.go lockFile, holdLock; TestLockFileWaitsOnWhileTheLockChangesHands (rot mit 10 s), TestLockFileWaitsForASlowHolder und TestLockFileStaysFreshWhileHeld (rot ohne Auffrischen), TestLockFileGivesUpOnADeadHolder

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 02:28 · alex** — Zweites Mal rot am 2026-12-28 (PR 375, windows 1/3), derselbe Test; also kein Zufall. Am Code gelesen: lockFile (core/ticket/store.go) gibt mit 'func() { os.Remove(path) }' frei und verschluckt den Fehler. Scheitert das Loeschen unter Windows (Datei gerade offen), bleibt die Sperre liegen, bis sie als veraltet gilt, laenger als die 10 s. Das ist noch eine Vermutung: in der CI belegen. Gehoert in 0.8.2.
- **2026-12-28 02:39 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 02:41 · alex** — Beide roten CI-Laeufe (Job 161412303035, 161439867850) gelesen: Test endet nach 10.48 s und 10.92 s, 31 und 19 von 40 Schreibern kamen dran, die uebrigen gaben zusammen auf. Eine liegengebliebene Sperre haette sie 5 s (lockTimeout) nach dem letzten Wechsel beendet; 10 s ist lockMaxWait, die Obergrenze auch bei laufender Schlange. 0.3-0.5 s je Schreiben x 40 passt nicht in 10 s. Vermutung also: nicht das Loeschen, sondern lockMaxWait. In der CI noch zu belegen.
- **2026-12-28 02:42 · alex** — Weg: (1) unlock wiederholt das Loeschen; (2) der Halter frischt die Zeit seiner Sperrdatei alle 10 s auf, damit eine gehaltene Sperre nie als tot gilt; (3) deshalb darf lockMaxWait auf 60 s, die 5 s ohne Halterwechsel bleiben. 5NG4KM verwarf das Auffrischen, weil der Fortschritt an derselben Zeit erkannt wird: mit einem Abstand ueber lockTimeout stoert es nicht, zwischen zwei Auffrischungen liegen immer 5 s Stillstand. Verworfen: nur die Obergrenze heben (aeussere Sperre gilt nach 30 s als tot, siehe 5NG4KM 07:05).
- **2026-12-28 02:45 · alex** — Testlauf wie bei 5NG4KM (decision teamlead 2026-12-27): Wegwerf-Zweig tmp/tjs93y-windows nur auf dem Fork, nur lesen, keine Secrets, Zeitlimit; danach loeschen.
- **2026-12-28 02:45 · alex** — waiting: Windows-Lauf https://github.com/sashasoft90/jaira/actions/runs/52211831264 (Zweig tmp/tjs93y-windows, Worktree im Scratchpad 'probe') since 02:45
- **2026-12-28 02:52 · alex** — Erster Windows-Lauf 52211831264: bei 4 Dauerschleifen auf 4 Kernen alt 0/17 und neu (a80fbcb53) 0/18 gruen. Die Wartenden gaben auf, weil sich 10 s lang NICHTS aenderte: ein Halter braucht dort allein ueber 10 s, die Schlange laeuft nicht. Damit ist lockMaxWait als alleinige Ursache widerlegt; ob die roten CI-Laeufe dieser Fall waren, ist offen. burn3 und shard brachen durch einen Fehler im Pruefskript ab (grep ohne Treffer), kein Ergebnis. Naechster Lauf misst Haltezeit und Pausen der Wartenden.
- **2026-12-28 02:53 · alex** — waiting: Windows-Lauf https://github.com/sashasoft90/jaira/actions/runs/52212759200 (alt, neu, Auffrischen jede Sekunde; je burn3, burn4, echter CI-Teil) since 02:53
- **2026-12-28 03:02 · alex** — Ursache belegt, Windows-Lauf https://github.com/sashasoft90/jaira/actions/runs/52212759200 (je 60 Durchgaenge neben dem echten CI-Teil 1/3): (a) alte Sperre 1x rot, 10.52 s, letzter Halterwechsel 0-1 s vorher: die Schlange lief, lockMaxWait 10 s war zu kurz; genau das Bild der beiden roten CI-Laeufe. (b) Ein Halter brauchte allein 5 s (sync 4 s): 5 s ohne Wechsel sind kein haengender Halter; daran wurde auch a80fbcb53 1x rot. os.Remove ist in keinem Durchgang gescheitert: die Vermutung am Ticket war es nicht, das Wiederholen bleibt als DoD 2. (c) Bei 4 Dauerschleifen auf 4 Kernen schaut ein Wartender bis 7 s lang selbst nicht nach und haelt das fuer Stillstand.
- **2026-12-28 03:02 · alex** — Entschieden (Worker): der Halter frischt jede Sekunde auf, also ein Lebenszeichen, statt alle 10 s. Folge: eine tote Sperre wird weiter nach 5 s gemeldet, ein lebender, aber haengender Halter erst nach 60 s; vorher nach 5 s. Er verliert die Sperre nach 5 min + 30 s.
- **2026-12-28 03:02 · alex** — waiting: Windows-Lauf https://github.com/sashasoft90/jaira/actions/runs/52213816591 since 03:02
- **2026-12-28 03:11 · alex** — Windows-Lauf https://github.com/sashasoft90/jaira/actions/runs/52213816591: neben dem echten CI-Teil 1/3 240 von 240 gruen (4 Rechner), der langsamste Durchgang 27 s, mit den alten 10 s waere er rot. Verworfen: Zeiten, in denen der Wartende selbst nicht lief, nicht zaehlen: half bei 4 Dauerschleifen auf 4 Kernen nicht genug (0 von 9 gruen), und ohne die Regel sind es neben dem CI-Teil auch 120 von 120. Grenze bleibt wie bei 5NG4KM: sind alle Kerne ganz belegt, wird der Test rot; es gibt eine Fehlermeldung, keinen stillen Verlust.
- **2026-12-28 03:11 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 03:12 · alex** — worked: critique on opus-5-6 medium (by jaira move)
