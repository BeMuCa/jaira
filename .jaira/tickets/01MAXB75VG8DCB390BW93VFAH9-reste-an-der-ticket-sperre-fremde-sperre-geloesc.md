---
id: 01MAXB75VG8DCB390BW93VFAH9
title: "Reste an der Ticket-Sperre: fremde Sperre geloescht, zurueckgestellte Uhr, Restore ohne Sperre"
status: critique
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
commits: []
created-at: 2026-12-28T03:31:01Z
updated-at: 2026-12-28T09:59:35Z
updated-by: alex
claimed-by: NVV6MG-3135728
claimed-at: 2026-12-28T09:19:28Z
outcome-what: "Die Sperrdatei traegt ein Token: Auffrischen und Freigeben fassen nur noch die eigene an, auch bei .break. Eine Sperre gilt als tot, wenn ihre Zeit mehr als 30 s zurueck oder voraus liegt, und wird erst nach 3 s ohne Lebenszeichen gebrochen. RestoreFrom nimmt die Ticket-Sperre. hold sperrt unter der ID im Kopf der Datei. jaira restore meldet eine belegte Sperre nicht mehr als not_archived."
outcome-why: Nach Einfrieren oder Uhrsprung konnten zwei Prozesse zugleich schreiben oder eine tote Sperre blieb liegen; Restore lief neben Schreibern.
outcome-resolves: "Alle vier Funde aus TJS93Y. Geprueft: Nebenlaeufigkeit (lebender Halter nach Uhrsprung), Fehlerwege (Token nicht schreibbar: Sperre wird entfernt und der Fehler gemeldet), Eingaben (ID kein ULID, Datei umbenannt), Rechte (ID aus der Datei wird nur als gueltige ULID Teil des Pfads)."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "lockID liest die ID jetzt ueber das vorhandene idOf statt selbst; sonst nichts zu entfernen. bgrun.Hold (Betriebssystem-Sperre) bewusst nicht uebernommen: aeltere jaira kennen nur die Sperrdatei."
hunt-verdict: "fail: done at 704bad1e4, ein mit dem Halter eingefrorener Warter bricht dessen Sperre (Blocker), dazu 2 Kanten"
test-verdict: "fail: Bughunt-Blocker; eigene Laeufe gruen (Race der Sperrtests, wintrap, role), internal/cli steht noch in der Schlange"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
