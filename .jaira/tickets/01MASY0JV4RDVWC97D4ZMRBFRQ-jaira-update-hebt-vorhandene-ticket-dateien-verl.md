---
id: 01MASY0JV4RDVWC97D4ZMRBFRQ
title: jaira update hebt vorhandene Ticket-Dateien verlustfrei auf ihren Ref
status: in-progress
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
updated-at: 2026-12-28T09:34:43Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-2733976
claimed-at: 2026-12-28T08:56:20Z
executed-by: opus-5-6 medium
---

# jaira update hebt vorhandene Ticket-Dateien verlustfrei auf ihren Ref

## Definition of Done

- [ ] Eine Datei, die neuer oder anders ist als ihr Ref, wird zusammengefuehrt; danach steht jede Aenderung aus Datei und Ref auf dem Ref; ein Test je Fall aus dem Kontext
- [ ] Vor jeder Zusammenfuehrung bleibt eine Kopie der Datei, und update nennt ihren Pfad
- [ ] Ein gelandetes oder abgelegtes Ticket kommt durch update nicht zurueck aufs Board; Test
- [ ] Zweimal update hintereinander aendert beim zweiten Mal nichts; --dry-run zeigt, was passieren wuerde, und schreibt nichts; Test
- [ ] Kommt im selben Release wie CFN1YW
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md
- [ ] update sieht die Dateien aller Worktrees des Klons, auch auf einem Board im Unterordner; Test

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
