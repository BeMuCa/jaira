---
id: 01MASY0JV4RDVWC97D4ZMRBFRQ
title: jaira update hebt vorhandene Ticket-Dateien verlustfrei auf ihren Ref
status: optimize
ready: true
creator: Sascha
goal: "Wer sein Board aktualisiert, verliert keine Aenderung, die nur in einer Ticket-Datei steht."
context: |-
  Vorhandene Checkouts haben Ticket-Dateien, die neuer oder anders sind als ihr Ref. Wird die Datei zum Abzug (CFN1YW), wuerde der naechste Abzug solche Aenderungen ueberschreiben.
  Zu bauen: 'jaira update' vergleicht jede Datei unter .jaira/tickets/ mit ihrem Ref und bringt Fehlendes auf den Ref.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Faelle:
  - Die Datei ist ein frueherer Stand des Refs (gitref.Had): nichts zu tun.
  - Die Datei hat etwas, das der Ref nicht hat: feldweise zusammenfuehren mit core/merge, nie ueberschreiben, vorher eine Kopie behalten und ihren Pfad nennen.
  - Es gibt keinen Ref: anlegen. Vorsicht: fehlt der Ref, weil das Ticket gelandet oder abgelegt ist, darf es nicht wiederkommen.
  - In der Outbox (core/outbox) wartet noch ein ungesendeter Schreibvorgang.
  Jeder Worktree hat eigene Dateien, nicht nur der Haupt-Checkout.
  Muss zusammen mit CFN1YW in dasselbe Release.
definition-of-done: "Eine Datei, die neuer oder anders ist als ihr Ref, wird zusammengefuehrt; danach steht jede Aenderung aus Datei und Ref auf dem Ref; ein Test je Fall aus dem Kontext"
tags:
  - concurrency
  - cli
blocked-by: []
related: []
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T19:42:30Z
updated-at: 2026-12-28T12:38:58Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-2733976
claimed-at: 2026-12-28T08:56:20Z
executed-by: opus-5-6 medium
outcome-what: "jaira update compares every ticket file of every worktree of the clone with its ref and merges what only the file has into the ticket (core/refsync/lift.go, core/merge/body.go, internal/cli/updatelift.go)"
outcome-why: since CFN1YW the file is a copy of the ref; changes an older jaira or a hand left in it would be overwritten by the next export
outcome-resolves: "each case of the context has a test in internal/cli/updatelift_test.go; a copy is kept and named; filed or deleted tickets stay off the board; the second update writes nothing. Checked by myself: two writers (ticket lock, retry when the ref moved), error paths (one bad file does not stop the others, no network lifts nothing), unusual input (CRLF, unreadable file, subfolder board), permissions (links out of .jaira are refused). Open: item 8, after 3VFAH9 is on master"
review-summary: none
review-gaps: "reuses internal/cli worktrees(), Box.Keep, recordRef, Chains, lockTicket; renamed two fields that shadowed the syncer's; left board.worktrees and cli worktrees as the two there were before; nothing dead: AtHead, Beside, TakenOff, FetchBranches each have one caller in lift.go because git calls live in core/gitref"
---

# jaira update hebt vorhandene Ticket-Dateien verlustfrei auf ihren Ref

## Definition of Done

- [x] Eine Datei, die neuer oder anders ist als ihr Ref, wird zusammengefuehrt; danach steht jede Aenderung aus Datei und Ref auf dem Ref; ein Test je Fall aus dem Kontext
  proof: core/refsync/lift.go Lift; internal/cli/updatelift_test.go:88 TestUpdateLiftsWhatOnlyTheFileHolds, :179 TestUpdateLeavesACopyOfTheRefAlone (earlier state), :206 TestUpdateGivesATicketWithoutARefOne (no ref), :334 TestUpdateSendsWhatWaitsFirst (outbox); core/merge/body_test.go TestBodyDropsNoLineOfEitherSide
- [x] Vor jeder Zusammenfuehrung bleibt eine Kopie der Datei, und update nennt ihren Pfad
  proof: core/refsync/lift.go once: Box.Keep before recordRef; internal/cli/updatelift_test.go:88 compares the copy with the file and finds its path in the output
- [x] Ein gelandetes oder abgelegtes Ticket kommt durch update nicht zurueck aufs Board; Test
  proof: internal/cli/updatelift_test.go:226 TestUpdateBringsNoTicketBack (filed, deleted, landed, only a snapshot knows it), :318 TestUpdateKeepsAFiledTicketInItsLane
- [x] Zweimal update hintereinander aendert beim zweiten Mal nichts; --dry-run zeigt, was passieren wuerde, und schreibt nichts; Test
  proof: internal/cli/updatelift_test.go:88: for-each-ref equal after --dry-run and after the second update, no further copy
- [x] Kommt im selben Release wie CFN1YW
  proof: the branch stands on feat/cfn1yw (c74c29a69 is an ancestor); both notes lie unreleased in core/release/notes/
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md
- [x] update sieht die Dateien aller Worktrees des Klons, auch auf einem Board im Unterordner; Test
  proof: internal/cli/updatelift_test.go:368 TestUpdateLiftsTheFilesOfEveryWorktree, for a board at the top and in sub
- [ ] Nach dem Einmischen von 3VFAH9: jaira restore eines abgelehnten Tickets wartet nicht auf die eigene Sperre (unrejectRef nimmt keine eigene); Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 08:55 · alex** — Teamlead 2026-12-28: der Zweig steht auf feat/cfn1yw (c74c29a69), das fertig in signoff liegt und nur zusammen mit diesem Ticket ausgeliefert wird; blocked-by ist darum geloest. Beide gehen in einem Release nach master, das Alex freigibt. 2XBQ9C (IsDeletion, Board im Unterordner) landet gerade auf master: danach einmischen und die Faelle auch dort testen. CFN1YW DoD 9 (der naechste Schreibbefehl hebt auf, was nur in der Datei steht) wiederverwenden, keinen zweiten Weg bauen.
- **2026-12-28 08:56 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 09:00 · alex** — Decisions before the code (settled from the ticket and the code, open to objection):
1) update looks at the ticket files of EVERY worktree of the clone, not only the one it runs in. It reads the files and writes only refs; a file itself is never changed.
2) The merged state is a commit with two parents: the ref's state and a commit holding the file as it was. So the file is a former state of the ref from then on: a second update, the export hook and the CI check all see a mere copy, without a marker of their own.
3) Base of the three-way merge: the state in the ref's chain or in the git history of the file that is stamped no later than the file and differs from it least. Not "the newest state before the stamp": a file written without knowing a teammate's write would then seem to take that write back.
4) What both sides changed: the merge rule decides, the losing value goes into a note on the ticket. Not parked in conflict-theirs-<field>: a second worktree would overwrite it, and nothing on the board shows it.
5) No ref: created only when nothing says it was ever taken off (filed in any worktree, seen before, on the snapshot branch, filed on or removed from any branch). In doubt it is named and left alone; any write command puts it back.
6) Remote out of reach: nothing is lifted, update says so. Without a fetch a missing ref proves nothing.
- **2026-12-28 09:07 · alex** — waiting: go test of core/merge and internal/cli (own background run) since 09:07
- **2026-12-28 09:13 · alex** — Dry run of the new update on this repository (31 tickets on master, 20 checkouts): 7 s, nothing written. It would put 15 backlog tickets of September on refs; checked four of them: they lie on upstream/master in tickets/, were never filed, and simply predate the refs - creating a ref is right. 18 files of filed tickets are left alone; they are now named in one line instead of one each.
- **2026-12-28 09:14 · alex** — waiting: go test core/{merge,gitref,refsync} and internal/cli TestUpdate* (own background run) since 09:14
- **2026-12-28 09:34 · alex** — waiting: go test -race of core/{merge,gitref,refsync,outbox} and internal/cli Update* (own background run, queue is long) since 09:34
- **2026-12-28 10:05 · alex** — Base of the merge, final: the state with the file's own stamp (a change by hand leaves it); else, from the state committed at HEAD on, the likest one no later than the file, the older of two equals. Dead ends: counting differing lines took the state before an item existed; weighing a missing field above a changed one took too new a state and the file silently wrote over the ref's goal. So a base found by likeness also puts every value the file replaces into the note.
waiting: go test -race of core/refsync and internal/cli TestUpdate* (own background run) since 10:05
- **2026-12-28 10:23 · alex** — Teamlead: no -race run of internal/cli here, the pull request's CI does it. go test -race of core/merge, gitref, outbox, refsync was green (refsync 951 s), before the last change of lift.go.
waiting: go test internal/cli TestUpdate* without -race (own background run) since 10:23
- **2026-12-28 10:48 · alex** — Teamlead 2026-12-28, still to do on this branch: once 3VFAH9 is on master, merge master here. git shows no conflict, but RestoreFrom then holds the ticket lock while unrejectRef (from CFN1YW) takes LockTicket itself: 'jaira restore' would wait 60 s on its own lock. Let unrejectRef run without a lock of its own and add a test that restores a rejected ticket.
- **2026-12-28 11:00 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 11:00 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 11:01 · alex** — waiting: 3VFAH9 on upstream/master (PR 388, CI running) since 11:01; then merge, item 8, testing with the hunt
- **2026-12-28 12:20 · alex** — waiting: small tests after merging master with 3VFAH9 (own background run) since 12:20
- **2026-12-28 12:30 · alex** — waiting: the red run of TestARestoredRejectionIsOffTheRef, 8 of 8 places taken (own background run) since 12:20. Until it ends core/ticket/store.go carries the old lock in unrejectRef on purpose; the run puts the fixed file back itself. The merge of upstream/master is not committed yet.
- **2026-12-28 12:38 · alex** — unrejectRef no longer locks: RestoreFrom holds the lock, both under the declared id. TestARestoredRejectionIsOffTheRef with the old lock put back: red after 64 s, the rejection stayed on the ref.
waiting: small tests after the merge (own background run) since 12:38
