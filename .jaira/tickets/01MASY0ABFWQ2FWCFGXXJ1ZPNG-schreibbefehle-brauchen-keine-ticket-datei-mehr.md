---
id: 01MASY0ABFWQ2FWCFGXXJ1ZPNG
title: "Schreibbefehle brauchen keine Ticket-Datei mehr, die Marken 'pull it' und 'behind ref' verschwinden"
status: critique
ready: true
creator: Sascha
goal: "Jedes Ticket laesst sich aus jedem Checkout lesen und aendern, ohne vorher 'jaira pull' zu tippen."
context: |-
  Heute lehnen note, move, dod, set und claim ab, wenn das Ticket nur auf seinem Ref liegt oder die Datei aelter ist: 'pull it first' (ErrOnRefOnly in core/ticket/store.go, StaleError in core/refsync/refsync.go).
  Zu bauen: diese Befehle lesen und schreiben den Ref direkt und legen keine Datei an.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Loest zwei Tickets ab, die dasselbe Problem mit Dateien flicken: 1K3RA8 (Branch feat/1K3RA8, holt die Datei selbst nach) und EZ3V6D (Marken entfernen). Vor dem Bauen beide lesen.
  Board ohne git oder ohne Remote: dort gibt es keine Refs, es schreibt weiter Dateien. Das war der Vorschlag auf AMJB8G; Berk hat dazu noch nichts gesagt.
  Wer ein Ticket in Arbeit nimmt (claim, pull), darf es damit nicht jemand anderem wegnehmen: die Pruefung auf den Assignee in Pull bleibt.
  Danach veraltet: 'pull it' in Hilfetexten, Rollen und dem Agenten-Block in CLAUDE.md.
definition-of-done: "note, move, dod, set und claim gehen auf ein Ticket ohne Datei in diesem Checkout; danach zeigt git status nichts Neues; ein Test je Befehl"
tags:
  - concurrency
  - cli
blocked-by:
  - 01MASY05X6P152ZGE0N8MHERA9
related:
  - 01M5MNWJF240306ZVDA41K3RA8
  - 01M5GFCE8T532CJF8NZMEZ3V6D
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T19:42:22Z
updated-at: 2026-12-28T00:28:22Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-3148273
claimed-at: 2026-12-27T22:59:34Z
outcome-what: "Load liest den neuesten Stand (Ref oder Datei), Mutate schreibt darauf und ohne Datei nur auf den Ref (ticket.RefStore, Syncer.Base/RecordRef/Replacing). Marken in TUI, list, show und web entfernt, claim nennt den fremden Assignee, TUI lehnt Entscheidungen auf ungesehenem Stand ab."
outcome-why: "Der Ref ist das Ticket, die Datei nur ein Abzug: ein Schreiben von der Datei aus musste ablehnen oder Neueres ueberschreiben."
outcome-resolves: "note, move, dod, set und claim gehen aus jedem Checkout ohne 'jaira pull', und eine alte Datei verdeckt oder ueberschreibt nichts mehr."
executed-by: opus-5-6 medium
review-summary: |-
  internal/cli/web_write.go webRefusal kennt ticket.ErrRejected und ticket.ErrMoved nicht, die Seite antwortet dann mit 500 statt 409: beide auf web.ErrConflict abbilden
  internal/cli/web_write.go SetAssignee und core/refsync/refsync.go Rewrite: die Kommentare sagen noch, 'jaira set' brauche eine Datei; sagen, was Rewrite heute unterscheidet (holt und sendet sofort, schreibt nichts, wenn der Remote ablehnt)
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Schreibbefehle brauchen keine Ticket-Datei mehr, die Marken 'pull it' und 'behind ref' verschwinden

## Definition of Done

- [x] note, move, dod, set und claim gehen auf ein Ticket ohne Datei in diesem Checkout; danach zeigt git status nichts Neues; ein Test je Befehl
  proof: internal/cli/nofile_test.go: TestNote/Move/Dod/Set/ClaimNeedsNoTicketFile
- [x] Die Marken 'pull it' und 'behind ref' kommen in TUI, 'jaira list' und Fehlermeldungen nicht mehr vor
  proof: internal/tui/checklist_test.go TestCardAsksNobodyToPull; internal/cli/stalefile_test.go TestListAndShowGiveTheRefStateOfAFileBehindIt
- [x] Eine vorhandene alte Datei verdeckt den Stand des Refs nicht und wird nicht auf den Ref zurueckgeschrieben; Test
  proof: internal/cli/stalefile_test.go TestAWriteOnAnOldFileStartsFromItsRef; core/refsync/base_test.go TestAnOldFileIsBroughtUpAndWhatOnlyItHasIsKept
- [x] Ein Board ohne git oder ohne Remote schreibt weiter Dateien; Test
  proof: internal/cli/nofile_test.go TestABoardWithoutARefKeepsWritingTheFile
- [x] Ein Ticket, das jemand anderem gehoert, wechselt den Assignee durch claim oder pull nicht stillschweigend; Test
  proof: internal/cli/nofile_test.go TestClaimAndPullLeaveSomebodyElsesTicketTheirs
- [x] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md
  proof: go test -race: internal/cli, internal/tui, internal/wintrap, core/{ticket,refsync,move,lane,link,gate,validate,web} ok (2026-12-28 00:14); core/release/notes/J1ZPNG.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 22:59 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 23:03 · alex** — Offene Entscheidungen vor dem Bauen: keine, die nur eine Person treffen kann. Aus Code und Rahmen gesetzt:
1. Ausgangspunkt jedes Schreibens ist der neueste Ref-Stand. Ohne Datei hier wird nur der Ref geschrieben. Gibt es hier eine Datei, wird sie nach dem Schreiben auf den neuen Stand gebracht, sonst traegt der Code-Commit bis CFN1YW ein altes Ticket.
2. Hat eine alte Datei Text, den der Ref nie hatte (Handbearbeitung), wird sie vor dem Ersetzen aufgehoben und der Ort genannt.
3. Load liest den neuesten Stand, nicht die alte Datei. So urteilen Gate, --dry-run und claim ueber denselben Stand wie das Schreiben (der Cockpit-Fall aus dem Review von 1K3RA8).
4. archive, logbook und delete gehen auch ohne Datei, sonst bliebe dort 'pull it first' uebrig.
5. claim aendert den Assignee nicht und sagt es, wenn das Ticket jemand anderem gehoert.
6. Die JSON-Felder on-ref-only und behind-ref bleiben, Cockpit und server.sh lesen sie.
- **2026-12-27 23:41 · alex** — waiting: go test -race der beruehrten Pakete (jaira queue, 4 Teile parallel) since 23:41
- **2026-12-28 00:22 · alex** — in-progress fertig. Fuer die Person: 'jaira delete' lehnte bei einer alten Datei ab, jetzt loescht es den Stand, den 'jaira show' zeigt. Im TUI wird Verschieben, Annehmen, Ablehnen, Loeschen und Speichern abgelehnt, wenn jemand das Ticket seit dem Anzeigen geaendert hat. Marke auch aus 'jaira web' entfernt (behind_ref weg). Folge-Ticket SPXYHR: Cockpit holt vor jedem Knopf noch die Datei.
- **2026-12-28 00:22 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 00:22 · alex** — critique: internal/cli/web_write.go webRefusal kennt ticket.ErrRejected und ticket.ErrMoved nicht, die Seite antwortet dann mit 500 statt 409: beide auf web.ErrConflict abbilden
internal/cli/web_write.go SetAssignee und core/refsync/refsync.go Rewrite: die Kommentare sagen noch, 'jaira set' brauche eine Datei; sagen, was Rewrite heute unterscheidet (holt und sendet sofort, schreibt nichts, wenn der Remote ablehnt)
Stehen gelassen: Rewrite bleibt neben Mutate, die Webseite braucht die sofortige Antwort des Remotes.
- **2026-12-28 00:22 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 00:23 · alex** — waiting: zwei kleine Testlaeufe in der heavy-Schlange (Web-Schreibtests, core/role shipped) since 00:23
- **2026-12-28 00:28 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
