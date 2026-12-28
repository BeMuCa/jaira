---
id: 01MAXB75VG8DCB390BW93VFAH9
title: "Reste an der Ticket-Sperre: fremde Sperre geloescht, zurueckgestellte Uhr, Restore ohne Sperre"
status: testing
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
updated-at: 2026-12-28T09:52:57Z
updated-by: alex
claimed-by: NVV6MG-3135728
claimed-at: 2026-12-28T09:19:28Z
outcome-what: "Die Sperrdatei traegt ein Token: Auffrischen und Freigeben fassen nur noch die eigene an, auch bei .break. Eine Sperre gilt als tot, wenn ihre Zeit mehr als 30 s zurueck oder voraus liegt, und wird erst nach 3 s ohne Lebenszeichen gebrochen. RestoreFrom nimmt die Ticket-Sperre. hold sperrt unter der ID im Kopf der Datei. jaira restore meldet eine belegte Sperre nicht mehr als not_archived."
outcome-why: Nach Einfrieren oder Uhrsprung konnten zwei Prozesse zugleich schreiben oder eine tote Sperre blieb liegen; Restore lief neben Schreibern.
outcome-resolves: "Alle vier Funde aus TJS93Y. Geprueft: Nebenlaeufigkeit (lebender Halter nach Uhrsprung), Fehlerwege (Token nicht schreibbar: Sperre wird entfernt und der Fehler gemeldet), Eingaben (ID kein ULID, Datei umbenannt), Rechte (ID aus der Datei wird nur als gueltige ULID Teil des Pfads)."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "lockID liest die ID jetzt ueber das vorhandene idOf statt selbst; sonst nichts zu entfernen. bgrun.Hold (Betriebssystem-Sperre) bewusst nicht uebernommen: aeltere jaira kennen nur die Sperrdatei."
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
  proof: core/ticket/store.go lockGrace in lockFile; TestLockFileSparesALivingHolderAfterAClockJump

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
