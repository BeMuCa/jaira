---
id: 01MAX302MYZ6T24CN2C2TJS93Y
title: "Unter Windows bleibt eine Datei-Sperre manchmal ueber 10 Sekunden belegt, und Schreiber geben auf"
status: in-progress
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
commits: []
created-at: 2026-12-28T01:07:20Z
updated-at: 2026-12-28T02:45:47Z
updated-by: alex
claimed-by: NVV6MG-3829418
claimed-at: 2026-12-28T02:39:24Z
---

# Unter Windows bleibt eine Datei-Sperre manchmal ueber 10 Sekunden belegt, und Schreiber geben auf

## Definition of Done

- [ ] Die Ursache ist nachgestellt oder am Code belegt und steht als Notiz am Ticket
- [ ] Scheitert das Freigeben der Sperre, wird es wiederholt, statt die Sperre liegen zu lassen; Test, der ohne die Aenderung rot ist
- [ ] Der Test oben ist unter Windows in der CI mehrfach hintereinander gruen, ohne dass er weniger prueft
- [x] core/release/notes/<ID>.md, falls Benutzer es merken
  proof: core/release/notes/TJS93Y.md
- [x] Eine Schlange aus vielen Schreibern laeuft leer, auch wenn sie zusammen laenger als 10 s braucht; ein haengender Halter wird weiter nach rund 5 s gemeldet, eine lange gehaltene Sperre nicht als tot gebrochen; Tests
  proof: core/ticket/store.go holdLock, lockMaxWait; TestLockFileWaitsOnWhileTheLockChangesHands (rot mit 10 s), TestLockFileStaysFreshWhileHeld (rot ohne Auffrischen), TestLockFileGivesUpOnAStuckHolder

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
