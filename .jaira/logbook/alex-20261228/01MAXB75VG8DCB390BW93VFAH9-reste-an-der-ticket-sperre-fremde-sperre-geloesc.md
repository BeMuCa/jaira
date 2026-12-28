---
id: 01MAXB75VG8DCB390BW93VFAH9
title: "Reste an der Ticket-Sperre: fremde Sperre geloescht, zurueckgestellte Uhr, Restore ohne Sperre"
status: done
ready: true
creator: alex
assignee: alex
goal: "Eine Sperre schuetzt auch nach langem Einfrieren, nach einem Uhrsprung und beim Zurueckholen eines Tickets."
context: |-
  Funde des Bughunts von TJS93Y am 2026-12-28, alle aelter als TJS93Y, alle in core/ticket/store.go:
  - Freigeben loescht die Sperrdatei nach Namen, ohne zu pruefen, ob es noch die eigene ist. War ein Prozess ueber 30 s eingefroren (Laptop zu), trifft es die Sperre des naechsten; seit TJS93Y trifft auch das Auffrischen (holdLock) sie.
  - Das Alter einer Sperre haengt an der Uhr: wird sie zurueckgestellt, gilt eine tote Sperre so lange als frisch.
  - Restore/RestoreFrom nimmt die Ticket-Sperre nicht. (Archive, Delete und Logbook nehmen sie seit J1ZPNG.)
  - Mutate nahm die ID aus dem Dateinamen, auch wenn die Datei nur ueber die ID im Kopf gefunden wurde; nach J1ZPNG neu pruefen.
definition-of-done: "Jeder der vier Punkte ist am heutigen Code geprueft; was nicht mehr stimmt, steht als Notiz am Ticket"
tags:
  - concurrency
blocked-by: []
related:
  - 01MAX302MYZ6T24CN2C2TJS93Y
  - 01MASY0ABFWQ2FWCFGXXJ1ZPNG
commits:
  - 6dbb34dfc0efd171f1ad82841edd27d5fb65ccfd
  - 704bad1e46d9dd5157da90c108f7d47c3ddddafe
  - 3e3b73244d220b711b7e691a0dc49d31111541df
  - 60cd830d6d95a97f8d8b3e5dea1377c3c742a409
  - dd409017dc3b9feefc4add2f3e62a1f4180732ff
created-at: 2026-12-28T03:31:01Z
updated-at: 2026-12-28T10:49:19Z
updated-by: alex
claimed-by: NVV6MG-311805
claimed-at: 2026-12-28T10:25:14Z
outcome-what: "Die Sperrdatei traegt ein Token: Auffrischen und Freigeben fassen nur noch die eigene an, auch bei .break. Eine Sperre gilt als tot, wenn ihre Zeit mehr als 30 s zurueck oder voraus liegt, und wird erst nach 3 s ohne Lebenszeichen gebrochen. RestoreFrom nimmt die Ticket-Sperre. hold sperrt unter der ID im Kopf der Datei. jaira restore meldet eine belegte Sperre nicht mehr als not_archived."
outcome-why: Nach Einfrieren oder Uhrsprung konnten zwei Prozesse zugleich schreiben oder eine tote Sperre blieb liegen; Restore lief neben Schreibern.
outcome-resolves: "Alle vier Funde aus TJS93Y. Geprueft: Nebenlaeufigkeit (lebender Halter nach Uhrsprung), Fehlerwege (Token nicht schreibbar: Sperre wird entfernt und der Fehler gemeldet), Eingaben (ID kein ULID, Datei umbenannt), Rechte (ID aus der Datei wird nur als gueltige ULID Teil des Pfads)."
executed-by: opus-5-6 medium
review-summary: "Volles Review an 60cd830d6 (Sperrcode, darum kein Delta-Review). Jede Sperrdatei traegt jetzt ein eigenes Kennzeichen; Auffrischen und Freigeben lassen eine fremde Sperre in Ruhe. Tot ist eine Sperre, deren Zeit mehr als 30 s zurueck oder voraus liegt, und sie wird erst gebrochen, wenn der Wartende sie 3 s lang ohne Lebenszeichen beobachtet hat. Zeit, in der der Wartende selbst eingefroren war, zaehlt dabei fast nicht, neu auch nicht mehr fuer die Obergrenze von 60 s. Restore nimmt die Ticket-Sperre, und gesperrt wird unter der ID im Kopf der Datei. Bekommt restore die Sperre nicht, endet es mit Exit 1 statt mit 'nicht im Archiv'."
review-gaps: |-
  note: limit: ein Halter, der allein laenger als 30 s eingefroren war, verliert seine Sperre und schreibt nach dem Aufwachen trotzdem weiter; das Ticket schuetzt nur die Sperrdatei des naechsten Halters
  note: limit: internal/cli-Tests sind nicht gelaufen (Entscheidung des Teamleads, CI des Pull Requests); restore_lock_test.go lief noch nie, der Fall "Sperrordner nicht beschreibbar" ist hier nur mit dem gebauten Programm geprueft: Exit 1
  note: limit: Windows und echter Laptop-Schlaf sind nur gelesen, nicht ausprobiert
  note: elsewhere: V90MCT - core/ticket/store.go:1114 - restore prueft nur den gleichen Dateinamen; liegt dieselbe ID unter anderem Namen auf dem Board, steht das Ticket danach zweimal da; war vor diesem Ticket so
  note: elsewhere: CFN1YW - dort ruft RestoreFrom unrejectRef, das LockTicket selbst nimmt; nach dem Zusammenfuehren wartet restore auf seine eigene Sperre, unrejectRef muss dann ohne eigene Sperre laufen
hunt-verdict: "pass: bughunt done at 60cd830d6, 0 Funde; frueher gefunden: Blocker und Kanten behoben, 1 alter Fund abgelegt als V90MCT"
test-verdict: "pass: Runde 3 an 60cd830d6: core/ticket ganz und die Sperrtests mit -race gruen, wintrap und role gruen (RC=0); Test mit angehaltenem Warter wird ohne jede der beiden Kappungen rot; internal/cli left to CI (Teamlead), restore_lock_test.go daher noch nicht gelaufen; DoD 1-7 im Code geprueft; Verhalten am Programm in Runde 2 gesehen"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: alle sieben Punkte der Definition of Done sind im Code erfuellt, die Kante aus Runde 2 ist behoben, kein neuer Fund; internal/cli muss vor dem Merge in der CI gruen sein"
review-round: 3
review-verdict-gaps: |-
  note: limit: ein Halter, der allein laenger als 30 s eingefroren war, verliert seine Sperre und schreibt nach dem Aufwachen trotzdem weiter; das Ticket schuetzt nur die Sperrdatei des naechsten Halters
  note: limit: internal/cli-Tests sind nicht gelaufen (Entscheidung des Teamleads, CI des Pull Requests); restore_lock_test.go lief noch nie, der Fall "Sperrordner nicht beschreibbar" ist hier nur mit dem gebauten Programm geprueft: Exit 1
  note: limit: Windows und echter Laptop-Schlaf sind nur gelesen, nicht ausprobiert
  note: elsewhere: V90MCT - core/ticket/store.go:1114 - restore prueft nur den gleichen Dateinamen; liegt dieselbe ID unter anderem Namen auf dem Board, steht das Ticket danach zweimal da; war vor diesem Ticket so
  note: elsewhere: CFN1YW - dort ruft RestoreFrom unrejectRef, das LockTicket selbst nimmt; nach dem Zusammenfuehren wartet restore auf seine eigene Sperre, unrejectRef muss dann ohne eigene Sperre laufen
review-check: |-
  1. cd ~/projects/.worktrees/jaira-3vfah9 && go build -o /tmp/j3vfah9 ./cmd/jaira && export HOME=$(mktemp -d) && mkdir $HOME/r && cd $HOME/r && git init -q && /tmp/j3vfah9 init && /tmp/j3vfah9 create probe --goal g --context c --dod d  - "Created ... probe" erscheint (eigenes Terminal nehmen, HOME ist dort ein Testordner)
  2. /tmp/j3vfah9 archive $(ls .jaira/tickets | cut -d- -f1); f=$(ls .jaira/archive)  - "Archived ... probe" erscheint
  3. for d in $(find ~/.jaira -name locks); do echo 1 > $d/${f%%-*}.lock; touch -d "1 hour" $d/${f%%-*}.lock; done  - keine Ausgabe; zwei tote Sperren mit einer Zeit in der Zukunft liegen da
  4. time /tmp/j3vfah9 restore $f  - "Restored ..." nach etwa 6 Sekunden, kein Fehler
  5. /tmp/j3vfah9 archive ${f%%-*}; chmod 555 $(find ~/.jaira/repo -name locks); /tmp/j3vfah9 restore $f; echo $?  - "not restored: ... permission denied" und 1, nicht 5
  6. ls .jaira/archive  - die Datei liegt noch dort
given-back: 0 before round 3
---

# Reste an der Ticket-Sperre: fremde Sperre geloescht, zurueckgestellte Uhr, Restore ohne Sperre

## Definition of Done

- [x] Jeder der vier Punkte ist am heutigen Code geprueft; was nicht mehr stimmt, steht als Notiz am Ticket
  proof: Notiz am Ticket: alle vier Punkte geprueft
- [x] Freigeben und Auffrischen treffen nur die eigene Sperrdatei; Test
  proof: core/ticket/store.go holdLock/removeLock mit lostLock; TestLockFileLeavesTheNextHoldersLockAlone
- [x] Eine tote Sperre mit einer Zeit in der Zukunft wird erkannt; Test
  proof: core/ticket/store.go lockDead; TestLockFileTakesOverADeadLock/clock_set_back
- [x] Restore laeuft unter der Ticket-Sperre; Test
  proof: core/ticket/store.go RestoreFrom; TestRestoreTakesTheTicketLock
- [x] core/release/notes/<ID>.md, falls Benutzer es merken
  proof: core/release/notes/3VFAH9.md
- [x] Eine Schreiboperation sperrt unter der ID im Kopf der Datei, auch wenn die Datei anders heisst; Test
  proof: core/ticket/store.go lockID in hold; TestMutateLocksTheDeclaredID
- [x] Ein lebender Halter verliert seine Sperre nach Schlaf oder Uhrsprung nicht; Test
  proof: core/ticket/store.go lockGrace/lockLook in lockFile; TestLockFileSparesALivingHolderAfterAClockJump, TestLockFileFrozenWaiterSparesALivingHolder

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 09:19 · alex** — Teamlead 2026-12-28: feat/cfn1yw (fertig, wartet auf Alex) aendert RestoreFrom, hold und mutate in core/ticket/store.go. Vor dem Bauen dort nachlesen (git show feat/cfn1yw:core/ticket/store.go) und an diesen drei Stellen so klein wie moeglich bleiben; was CFN1YW schon erledigt, hier nur notieren.
- **2026-12-28 09:19 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 09:35 · alex** — Alle vier Punkte am Code vom 2026-12-28 geprueft, alle vier stimmten noch. (1) Freigeben und Auffrischen gingen nach Namen; die Sperrdatei .break hatte denselben Fehler. (2) Alter = Uhr. (3) RestoreFrom nahm keine Ticket-Sperre. (4) Teils erledigt: seit J1ZPNG schreibt mutate unter der ID im Kopf, aber hold sperrte noch unter der ID aus dem Dateinamen; jetzt lockID.
- **2026-12-28 09:35 · alex** — Entscheidung: Eine tot aussehende Sperre wird erst nach 3 s ohne Lebenszeichen gebrochen (lockGrace). Grund: Nach dem Aufklappen des Laptops oder einem Uhrsprung sieht auch die Sperre eines lebenden Prozesses tot aus, bis er sie nach 1 s auffrischt. Preis: nach einem Absturz wartet der naechste Befehl 3 s je Sperrdatei. Inode statt Token ging nicht: Dateisysteme vergeben die Nummer sofort neu, ein offenes Handle stoert unter Windows das Loeschen.
- **2026-12-28 09:35 · alex** — ACHTUNG beim Zusammenfuehren mit feat/cfn1yw: dort ruft RestoreFrom s.unrejectRef(id), und das nimmt LockTicket selbst. RestoreFrom haelt die Sperre hier schon - beides zusammen wartet 60 s auf sich selbst und verschluckt den Fehler. unrejectRef muss dann ohne eigene Sperre laufen. git meldet dafuer womoeglich keinen Konflikt.
- **2026-12-28 09:36 · alex** — waiting: go test ./internal/cli (Restore, Archive, Logbook, Reject, Lock) in der heavy-Schlange since 09:36
- **2026-12-28 09:50 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 09:50 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 09:52 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 09:53 · alex** — waiting: Bughunt (Subagent) und Testlaeufe seit 09:53
- **2026-12-28 09:55 · alex** — bughunt: change: blocker: core/ticket/store.go:2271 - class: the waiter was frozen together with a living holder on a clock that keeps running: time.Since(progress) is over lockGrace the moment both wake, so the grace is already spent and breakStale takes the lock before the holder's first renewal; two processes then hold it. Hits Ctrl-Z/fg of a pipeline, a paused container, and (read only, not run) laptop sleep on Windows, where Go's monotonic clock is INTERRUPT_TIME and counts the sleep; on Linux sleep does not count. Example: holder and waiter stopped 35 s, then continued. The break without any grace is older than the ticket, but this line is the ticket's and is meant to prevent exactly this, hence change. ran: 20 pairs of LockFile processes, kill -STOP, sleep 35, kill -CONT: 8 of 20 held the lock together, for 7.4 s each
- **2026-12-28 09:55 · alex** — bughunt: change: core/ticket/store.go:1099 with internal/cli/archive.go:145 - class: every LockTicket failure in RestoreFrom that is not ErrLockTimeout (permission denied, no space, read-only state directory, on Windows a denial that lasts to the deadline) is reported as not_archived, exit 5, although the file is in the archive; example: repo/<key>/locks not writable. ran: chmod 555 on that directory, jaira restore <file> --json: code 5, reason not_archived, message permission denied; the file stayed in the archive
- **2026-12-28 09:56 · alex** — bughunt: change: core/ticket/store.go:2271 with LockTicket (2182) - class: each dead lock file costs its own lockGrace, and a ticket in a git clone has two (state/ and repo/), so a crash while writing a ticket costs the next command about 6 s, not the about three seconds core/release/notes/3VFAH9.md:1 promises. ran: both lock files dated 1 h back, time jaira restore <file>: 6.09 s, exit 0
- **2026-12-28 09:56 · alex** — bughunt: pre-existing: core/ticket/store.go:1110 - class: restore refuses only a board file of the same name, not one that declares the same id under another name, so one ticket ends up on the board twice; checkMilestoneRestore guards milestones against this, tickets have no guard. Example: <id>-older-title.md on the board, <id>-first-title.md in the archive. blame: b4be15cdb (before the ticket). ran: jaira restore <id>-first-title.md: exit 0, jaira list shows the ticket twice
- **2026-12-28 09:56 · alex** — hunt report: 4 findings, 3 change (1 blocker, 2 edges), 1 pre-existing, all notes on 3VFAH9 | read whole: core/ticket/store.go, core/ticket/id.go, internal/cli/archive.go, the new tests lock_owner_test.go and restore_lock_test.go; lock_wait_test.go and lock_windows_test.go only as their diff; the other files of core/ticket and internal/cli not read | not checked: Windows behaviour (sleep, sharing violations) only read, no Windows machine; go test not run by this hunt. Not blind: I ran jaira show --json before I had the role text and saw the goal, context, outcome and notes
- **2026-12-28 09:56 · alex** — bughunt: done at 704bad1e4 - 4 findings (3 change, 1 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/3VFAH9.md core/ticket/lock_owner_test.go core/ticket/lock_wait_test.go core/ticket/lock_windows_test.go core/ticket/store.go internal/cli/archive.go internal/cli/restore_lock_test.go
- **2026-12-28 09:57 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 09:59 · alex** — Bughunt-Blocker behoben: lockFile zaehlt nur Zeit, in der es wirklich hingesehen hat (lockLook, hoechstens 250 ms je Blick), Schlaf zaehlt nicht. Test mit SIGSTOP: TestLockFileFrozenWaiterSparesALivingHolder, ohne die Kappung rot. Kanten: restore meldet jeden Sperrfehler mit Exit 1 (ErrNotLocked); Release-Notiz nennt 3 s je Sperrdatei, bis etwa 6 s je Ticket. Bleibt: ein Warter, der schon wartete und ueber 60 s mitgeschlafen hat, gibt danach mit Zeitueberschreitung auf (lockMaxWait); er schreibt dann nichts.
- **2026-12-28 09:59 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 10:00 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 10:00 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 10:00 · alex** — waiting: zweiter Bughunt (Subagent) und Testlaeufe seit 10:00
- **2026-12-28 10:03 · alex** — bughunt: change: core/ticket/store.go:2285 - class: lockMaxWait still counts the time a waiter was frozen, while the grace (quiet) no longer does; a waiter frozen for more than about 60 s fails with 'timed out waiting for lock', exit 1, on its first looks after waking instead of watching the lock on, whether the holder is dead or alive. Nothing is written, so an edge, not a blocker. Example: dead lock file, waiter stopped 62 s, then continued. Before the ticket the same waiter broke the dead lock and went on. ran: LockFile processes with kill -STOP, sleep 62, kill -CONT: dead lock 3 of 3 fail at HEAD, 3 of 3 succeed with store.go of bfd482811; living holder frozen beside it 3 of 3 fail at HEAD
- **2026-12-28 10:03 · alex** — hunt report: 1 finding, change, edge, as a note on 3VFAH9; the earlier blocker (holder and waiter frozen together) is gone: 0 of 20 pairs held the lock together after 35 s frozen, 8 of 20 last round | read whole: core/ticket/lock_freeze_test.go; read as a diff since 704bad1e4: core/ticket/store.go, internal/cli/archive.go, core/release/notes/3VFAH9.md, the other tests | not checked: Windows and real laptop sleep (no such machine), go test not run by this hunt. Not blind: I ran jaira show in full before I had the role text and saw goal, context, outcome and all notes, among them the implementer's remark on this same 60 s limit
- **2026-12-28 10:04 · alex** — bughunt: done at 3e3b73244 - 1 finding (1 change, 0 pre-existing) in 8 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/3VFAH9.md core/ticket/lock_freeze_test.go core/ticket/lock_owner_test.go core/ticket/lock_wait_test.go core/ticket/lock_windows_test.go core/ticket/store.go internal/cli/archive.go internal/cli/restore_lock_test.go
- **2026-12-28 10:04 · alex** — waiting: go test ./internal/cli (Restore, Archive, Logbook, Reject, Lock) in der heavy-Schlange seit 10:04
- **2026-12-28 10:23 · alex** — left to CI: go test ./internal/cli. Entscheidung des Teamleads vom 2026-12-28, weil die Schlange voll ist: die CI des Pull Requests laeuft internal/cli ganz, mit -race auf Linux und auf Windows, gemergt wird nur bei Gruen. Gilt auch fuer das Review: internal/cli dort nicht starten. Zuletzt gruen lief der Ausschnitt (Restore, Archive, Logbook, Reject, Lock) vor dem ersten Commit; der umgebaute Test restore_lock_test.go ist nur gebaut und geprueft mit go vet, noch nie gelaufen.
- **2026-12-28 10:23 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 10:23 · alex** — waiting: Review (neuer Agent) seit 10:23
- **2026-12-28 10:24 · alex** — waiting: Review-Agent review-3vfah9 (t1kg) seit 10:24; run-lane.sh brach beim Absenden ab, der Agent laeuft trotzdem, kein zweiter gestartet
- **2026-12-28 10:29 · alex** — review: done at 3e3b73244
- **2026-12-28 10:29 · alex** — review: fix-now: core/ticket/store.go:2284 - class: lockMaxWait zaehlt die Zeit mit, in der der Warter eingefroren war. Wer laenger als etwa 60 s gestoppt war, gibt nach dem Aufwachen mit Zeitueberschreitung auf, auch bei einer toten Sperre; vor dem Ticket brach er sie und lief weiter. Selbst gemessen: 2 von 2 scheitern nach 62 s SIGSTOP. Es wird nichts geschrieben. Fix: lange Luecken zwischen zwei Blicken nicht in waited zaehlen, aber mit groesserer Kappung als lockLook (etwa lockTimeout), sonst dehnt ein langsames Windows die Obergrenze
- **2026-12-28 10:29 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 10:34 · alex** — fix-now erledigt: lockFile zaehlt waited aus den Abstaenden zweier Blicke, je hoechstens lockTimeout; Schlaf laesst einen Warter nicht mehr aufgeben. Test: TestLockFileFrozenWaiterSparesALivingHolder, lockMaxWait dort im Kindprozess verkuerzt (darum var statt const); ohne jede der beiden Kappungen rot.
- **2026-12-28 10:34 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 10:34 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 10:34 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 10:34 · alex** — waiting: dritter Bughunt (Subagent) seit 10:34
- **2026-12-28 10:36 · alex** — hunt report: 0 findings; the earlier edge (a waiter frozen over 60 s gives up) is gone: LockFile processes stopped 62 s, 3 of 3 with a dead lock and 3 of 3 beside a holder frozen with them got the lock, the latter only after the holder released; a lock nobody renews still ends in a timeout after 5.1 s | read whole: nothing, no new file; read as a diff since 3e3b73244: core/ticket/store.go, core/ticket/lock_freeze_test.go; the other listed files are unchanged | not checked: Windows and real laptop sleep (no such machine), go test not run by this hunt. Not blind: I ran jaira show in full before I had the role text and saw goal, context, outcome, review and all notes
- **2026-12-28 10:36 · alex** — bughunt: done at 60cd830d6 - 0 findings (0 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/3VFAH9.md core/ticket/lock_freeze_test.go core/ticket/lock_owner_test.go core/ticket/lock_wait_test.go core/ticket/lock_windows_test.go core/ticket/store.go internal/cli/archive.go internal/cli/restore_lock_test.go
- **2026-12-28 10:37 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 10:37 · alex** — waiting: Review (neuer Agent) seit 10:37
- **2026-12-28 10:44 · alex** — review: done at 60cd830d6 - core/ticket ganz und Sperrtests mit -race, wintrap, role gruen; go vet auch fuer Windows. Am gebauten Programm: tote Sperren (Zeit voraus und zurueck) je 6,2 s, 63 s SIGSTOP vor toten Sperren: restore laeuft danach durch, Sperrordner ohne Rechte: Exit 1, Datei bleibt im Archiv
- **2026-12-28 10:44 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 10:46 · alex** — report: Sperren: Auffrischen und Freigeben nur an der eigenen Datei, tote Sperre auch bei zurueckgestellter Uhr erkannt, lebender Halter behaelt sie nach Schlaf, restore und Schreiben sperren unter der ID im Dateikopf | signoff, context 212k of 1000k, cache warm 60 min; Branch feat/3vfah9 gepusht auf origin, 60cd830d6 | offen: internal/cli left to CI (restore_lock_test.go lief noch nie), whole suite: not run yet; beim Zusammenfuehren mit CFN1YW unrejectRef ohne eigene Sperre aufrufen (git meldet keinen Konflikt); V90MCT neu; Abnahme und Pull Request brauchen einen Menschen bzw. den Teamlead; jaira 0.8.2 ist verfuegbar, nicht aktualisiert
- **2026-12-28 10:48 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
