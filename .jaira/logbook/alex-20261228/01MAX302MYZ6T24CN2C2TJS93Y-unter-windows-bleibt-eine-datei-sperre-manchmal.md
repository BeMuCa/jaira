---
id: 01MAX302MYZ6T24CN2C2TJS93Y
title: "Unter Windows bleibt eine Datei-Sperre manchmal ueber 10 Sekunden belegt, und Schreiber geben auf"
status: done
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
  - a80fbcb53e2180d9f4baabcc8266c435428a8bce
  - 53a507c6989f091850368da2b50d8abffd426c2c
  - bb97878989cf22367516a303fb32d89326e9f79e
  - 09c4bf6da8a462bdd58f361ab6ac1be097a97814
created-at: 2026-12-28T01:07:20Z
updated-at: 2026-12-28T03:31:23Z
updated-by: alex
claimed-by: NVV6MG-266652
claimed-at: 2026-12-28T03:18:46Z
outcome-what: "lockFile (core/ticket/store.go): der Halter frischt seine Sperrdatei jede Sekunde auf (holdLock, hoechstens 5 min), Wartende warten bis 60 s statt 10 s, solange die Sperre wechselt oder der Halter lebt. Das Loeschen der Sperrdatei wird bis 5 s lang wiederholt (removeLock)."
outcome-why: "Auf vollen Windows-Rechnern brauchen 40 Schreiber zusammen ueber 10 s und einer allein bis 5 s; die Uebrigen gaben auf, ihre Aenderung ging mit Fehlermeldung verloren."
outcome-resolves: "DoD 1-5, belegt mit Windows-Laeufen und Tests. Geprueft: Gleichzeitigkeit (alte und neue Version schliessen sich aus, zweites unlock nimmt niemandem die Sperre), Fehlerwege (Loeschen scheitert, Halter tot), Eingaben und Rechte unveraendert. Grenze: ein lebender, haengender Halter wird erst nach 60 s gemeldet; sind alle Kerne ganz belegt, reicht auch das nicht."
executed-by: opus-5-6 medium
review-summary: "Wer eine Sperrdatei haelt, erneuert jetzt jede Sekunde ihre Zeit (holdLock, hoechstens 5 min lang). Wartende zaehlen das wie einen Halterwechsel als Lebenszeichen und geben erst nach 5 s ohne eines auf, spaetestens nach 60 s statt 10 s. So laeuft eine lange Schlange leer, auch wenn ein einzelner Schreiber ueber 5 s braucht, und eine lange gehaltene Sperre gilt nicht nach 30 s als tot. Laesst sich die Sperrdatei beim Freigeben nicht loeschen, weil unter Windows ein anderes Programm sie offen hat, wird es bis zu 5 s lang wiederholt (removeLock). Die Sperre eines toten Halters wird weiter nach 5 s gemeldet."
review-gaps: |-
  note: edge: TestUnlockWaitsForAnOpenHandle (core/ticket/lock_windows_test.go:109) lief unter Windows nur ohne das Wiederholen (rot), nie mit ihm: der Filter 'Lock|Stale' in den Probelaeufen trifft "Unlock" nicht; Abhilfe: vor dem Zusammenfuehren in der Windows-CI gruen sehen, keine Codeaenderung
  note: limit: sind alle Kerne ganz belegt (4 Dauerschleifen auf 4 Kernen), wird der Test aus dem Ticket unter Windows weiter rot; die Schreiber bekommen eine Fehlermeldung, keinen stillen Verlust
  note: limit: ein Halter, der lebt, aber haengt, wird erst nach 60 s gemeldet, vorher nach 5 s
  note: limit: holdLock verwirft den Fehler von Chtimes; auf einem Dateisystem, das die Zeit nicht setzen laesst, gilt eine Sperre nach 30 s wieder als tot, wie vorher
  note: elsewhere: core/ticket/store.go:2166 - unlock loescht die Sperrdatei nach Namen, ohne zu pruefen, ob sie noch die eigene ist; nach ueber 30 s Einfrieren trifft es die Sperre des naechsten Halters; war vorher schon so, neu ist nur, dass auch das Auffrischen (store.go:2158) sie dann trifft; neues Ticket
  note: elsewhere: core/ticket/store.go:2211 - das Alter einer Sperre haengt an der Uhr; wird sie zurueckgestellt, gilt eine tote Sperre so lange als frisch; neues Ticket
  note: elsewhere: core/ticket/store.go:478, 610, 653, 928 - Archive, Delete, Logbook und Restore nehmen die Sperre des Tickets nicht; ein gleichzeitiges Mutate legt die Datei wieder aufs Board; neues Ticket
  note: elsewhere: core/ticket/store.go:1931 - Mutate nimmt die ID aus dem Dateinamen, auch wenn die Datei nur ueber ihre ID im Kopf gefunden wurde; neues Ticket
test-verdict: "pass: core/ticket (-race), release und 11 Pakete, die die Sperre benutzen, RC=0; wintrap und shipped RC=0; DoD 1-5 geprueft; echtes Programm: 40 'jaira note' zugleich, 40 von 40 Notizen in 2 s; tote Sperre: exit 1 nach 5,2 s, nichts geschrieben, danach geht es weiter; Windows neben dem CI-Teil 120 von 120 (Lauf 52213816591); ganze Suite: noch nicht gelaufen"
hunt-verdict: "pass: bughunt done at bb9787898, 0 change, 4 pre-existing: 2 zur Sperre als Notiz fuer die Person (Uhr zurueckgestellt; unlock prueft nicht, ob es die eigene Sperre ist), 2 als Tickets JJX2QB und 1D7PZR"
review-check: "1. cd ~/projects/.worktrees/jaira-tjs93y && go build -o ~/jaira-tjs93y ./cmd/jaira && mkdir ~/probe-tjs93y && cd ~/probe-tjs93y && git init -q . && ~/jaira-tjs93y init  2. ~/jaira-tjs93y create probe - es erscheint die Nummer des Tickets  3. for i in $(seq 40); do ~/jaira-tjs93y note <Nummer> \"zeile $i\" & done; wait - keine Zeile 'timed out waiting for lock'  4. ~/jaira-tjs93y show <Nummer> | grep -c 'zeile' - es steht 40 da  5. cd ~/projects/.worktrees/jaira-tjs93y && go test ./core/ticket -run 'LockFile|TestUnlock' -v - alles PASS, der tote Halter wird nach rund 5 s gemeldet, auf den langsamen wird rund 7 s gewartet  6. das volle Windows laesst sich hier nicht von Hand zeigen: https://github.com/sashasoft90/jaira/actions/runs/52213816591, 'nogap shard 1' und '2' - je 'ok=60 bad=0'"
review-verdict: "accept: DoD 1-5 erfuellt, kein Blocker; ohne Auffrischen, ohne Wiederholen und mit 10 s Obergrenze werden die neuen Tests rot, Windows neben dem echten CI-Teil 120 von 120 gruen; offen bis zum CI-Lauf: der ganze Testlauf und TestUnlockWaitsForAnOpenHandle unter Windows"
review-round: 1
review-verdict-gaps: |-
  note: edge: TestUnlockWaitsForAnOpenHandle (core/ticket/lock_windows_test.go:109) lief unter Windows nur ohne das Wiederholen (rot), nie mit ihm: der Filter 'Lock|Stale' in den Probelaeufen trifft "Unlock" nicht; Abhilfe: vor dem Zusammenfuehren in der Windows-CI gruen sehen, keine Codeaenderung
  note: limit: sind alle Kerne ganz belegt (4 Dauerschleifen auf 4 Kernen), wird der Test aus dem Ticket unter Windows weiter rot; die Schreiber bekommen eine Fehlermeldung, keinen stillen Verlust
  note: limit: ein Halter, der lebt, aber haengt, wird erst nach 60 s gemeldet, vorher nach 5 s
  note: limit: holdLock verwirft den Fehler von Chtimes; auf einem Dateisystem, das die Zeit nicht setzen laesst, gilt eine Sperre nach 30 s wieder als tot, wie vorher
  note: elsewhere: core/ticket/store.go:2166 - unlock loescht die Sperrdatei nach Namen, ohne zu pruefen, ob sie noch die eigene ist; nach ueber 30 s Einfrieren trifft es die Sperre des naechsten Halters; war vorher schon so, neu ist nur, dass auch das Auffrischen (store.go:2158) sie dann trifft; neues Ticket
  note: elsewhere: core/ticket/store.go:2211 - das Alter einer Sperre haengt an der Uhr; wird sie zurueckgestellt, gilt eine tote Sperre so lange als frisch; neues Ticket
  note: elsewhere: core/ticket/store.go:478, 610, 653, 928 - Archive, Delete, Logbook und Restore nehmen die Sperre des Tickets nicht; ein gleichzeitiges Mutate legt die Datei wieder aufs Board; neues Ticket
  note: elsewhere: core/ticket/store.go:1931 - Mutate nimmt die ID aus dem Dateinamen, auch wenn die Datei nur ueber ihre ID im Kopf gefunden wurde; neues Ticket
given-back: 0 before round 1
---

# Unter Windows bleibt eine Datei-Sperre manchmal ueber 10 Sekunden belegt, und Schreiber geben auf

## Definition of Done

- [x] Die Ursache ist nachgestellt oder am Code belegt und steht als Notiz am Ticket
  proof: Notiz zur Ursache; https://github.com/sashasoft90/jaira/actions/runs/52212759200 (alte Sperre, 10.52 s, letzter Wechsel 0-1 s vorher)
- [x] Scheitert das Freigeben der Sperre, wird es wiederholt, statt die Sperre liegen zu lassen; Test, der ohne die Aenderung rot ist
  proof: core/ticket/store.go removeLock; TestUnlockWaitsForAnOpenHandle unter Windows 3x gruen (https://github.com/sashasoft90/jaira/actions/runs/52217031094), ohne Wiederholen rot (runs/52213816591); TestUnlockTriesAgain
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
- **2026-12-28 03:12 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 03:12 · alex** — waiting: bug hunt (subagent) since 03:12
- **2026-12-28 03:17 · alex** — bughunt: pre-existing: core/ticket/store.go:478 - class: a file move or removal made without the ticket lock that Mutate holds, also Logbook (store.go:653), Delete (:610), Restore (:928); example: Archive runs while a Mutate of the same ticket is between its read and its write; both report success, WriteAtomic then puts the file back, the ticket is on the board and in the archive, and its ref is written as an open ticket after the filing; blame: b4be15cdb, e8bbe2de6, 1c8884f75 (before the ticket); ran: overlay test calling Archive inside a Mutate fn (board 1, archive 1, records write/filed/write)
- **2026-12-28 03:17 · alex** — bughunt: pre-existing: core/ticket/store.go:1931 - class: a ticket whose file name does not start with its id, although resolve accepts such a file by its frontmatter id; Mutate takes the id for the lock and for the record from the file name (:2009), also filedCopies (:1367); example: a ticket file renamed to my-note.md, then a Mutate: the write is recorded under id "my", so the write is handed to the sync under the wrong id and not under the ticket own one; blame: 29a6fbb83, d66fcad47 (before the ticket); ran: overlay test with a stub recorder (records "write:my"); what refsync then does with id "my" was read, not run
- **2026-12-28 03:17 · alex** — bughunt: pre-existing: core/ticket/store.go:2211 - class: the age of a lock is wall-clock time against its mtime, so a clock step misjudges it, also the second look (:2224) and the guard (:2217); markFresh takes .Abs(), these do not; example: a holder dies and the clock is set back 1 h: the lock is not stale for over an hour and every write to it times out; blame: 8796d54df (before the ticket); ran: overlay test, lock file with mtime +1h (lockFile times out, breakStale false)
- **2026-12-28 03:17 · alex** — bughunt: pre-existing: core/ticket/store.go:2166 - class: unlock removes the lock file by name without checking it is still its own; example: a holder frozen for over 30 s (SIGSTOP, Ctrl-Z) has its lock broken, a second one takes it, the first wakes and its unlock deletes the second one lock, so a third gets in beside it; the line is from a80fbcb53 (this ticket) but only replaces the same os.Remove(path) at 2c2f2ead3:2105, the behaviour is older; ran: overlay test with the lock aged by hand instead of a real SIGSTOP (lock of the second holder gone after the unlock of the first)
- **2026-12-28 03:17 · alex** — hunt report: 4 findings, 0 change, 4 pre-existing, all notes on TJS93Y | read whole: core/ticket/store.go, lock_wait_test.go, lock_windows_test.go, lock_stale_test.go, the release note; of the lock callers in other packages only the parts around most of the locks; the other files of core/ticket not read | not checked: Windows behaviour was only read (Go sources), not run; a file system where Chtimes on an own file fails: holdLock drops that error, and a holder waiting up to 60 s for a second lock would then be broken after 30 s, no such file system at hand; the hunter saw the goal, context and done-when of the ticket by accident before reading the role
- **2026-12-28 03:17 · alex** — bughunt: done at bb9787898 - 4 findings (0 change, 4 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/TJS93Y.md core/ticket/lock_wait_test.go core/ticket/lock_windows_test.go core/ticket/store.go
- **2026-12-28 03:18 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 03:18 · alex** — waiting: review (fresh agent in its own tab) since 03:18
- **2026-12-28 03:27 · alex** — review: done at bb9787898
- **2026-12-28 03:27 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 03:29 · alex** — Offene Kante der Review geschlossen, ohne Codeaenderung: alle Sperrtests dreimal unter Windows gruen auf bb9787898, auch TestUnlockWaitsForAnOpenHandle mit dem Wiederholen: https://github.com/sashasoft90/jaira/actions/runs/52217031094. Der Filter der frueheren Laeufe hatte ihn verfehlt.
- **2026-12-28 03:30 · alex** — report: Halter frischen ihre Sperre jede Sekunde auf, Wartende warten bis 60 s statt 10 s, das Loeschen der Sperrdatei wird wiederholt | signoff, context 200k of 1000k, cache warm 60 min | offen: Abnahme durch eine Person; ganze Suite: noch nicht gelaufen; Zweig feat/tjs93y nicht gepusht; Folgetickets JJX2QB, 1D7PZR; 2 alte Fehler der Sperre (Uhr, fremde Sperre geloescht) nur als Notiz
- **2026-12-28 03:30 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
