---
id: 01MAYSJ6Z7QWBFFHHW58NP4YQC
title: "Kleine Pfad- und Loeschfehler: Projektname mit Klammern, /archive/ im Pfad, Loeschen im TUI"
status: review
ready: true
creator: alex
assignee: Sascha
goal: "jaira arbeitet in jedem Projektordner gleich, und Loeschen warnt ueberall."
context: |-
  Gefunden beim Vergleich mit PR 392 (kinan9011, 2026-12-28), auf master im Code nachgelesen, nicht nachgestellt. Der PR hat eine eigene Loesung; sie ist Vorlage, uebernommen wird nur dieses Stueck, mit Nennung im Commit.
  1. core/lane/lane.go (z.B. Zeile 633) sucht mit filepath.Glob ueber den ganzen Pfad: heisst der Projektordner 'app [neu]', findet jaira die eigenen Lanes nicht. Ebenso boards.go, share.go.
  2. core/link/link.go PlaceOf: '/archive/' irgendwo im Pfad gilt als Archiv, auch wenn das Projekt selbst in so einem Ordner liegt. Ebenso internal/cli/tickets.go.
  3. core/lane/order.go: 'lanes remove' loescht <id>.md und uebergeht 'nicht gefunden'; eine Lane in einer anders benannten Datei bleibt.
  4. internal/tui/model.go (etwa 2937): Loeschen im Board prueft nicht, ob andere Tickets darauf zeigen; 'jaira delete' tut es.
  5. core/selfupdate/cache.go Stale: eine Pruefung mit Datum in der Zukunft wird nie erneuert.
definition-of-done: "Je Punkt 1 bis 5 ein Test, der vorher rot ist"
tags:
  - core
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:00:57Z
updated-at: 2026-12-28T18:31:32Z
updated-by: Sascha
claimed-by: NVV6MG-3453982
claimed-at: 2026-12-28T18:31:32Z
outcome-what: "Fuenf Pfad- und Loeschfehler behoben: Ordnernamen werden aufgelistet statt als Muster gelesen; der Ort eines Tickets kommt aus den Ordnern direkt ueber der Datei; 'lanes remove' loescht die Datei, die die Lane haelt; X im TUI verweigert, wenn andere Tickets darauf zeigen; eine Release-Pruefung aus der Zukunft wird erneuert, das Kind wird abgeholt. Geprueft: Nebenlaeufigkeit, Fehlerwege, ungewoehnliche Eingaben, Rechte."
outcome-why: "In Projektordnern mit [ oder unter archive/ verhielt jaira sich falsch, und das Board loeschte ohne die Pruefung der CLI."
outcome-resolves: "Punkte 1 bis 5 des Tickets; 1, 3 und 5 aus PR 392 uebernommen, 2 und 4 selbst gebaut."
executed-by: opus-5-6 medium
review-summary: "none"
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "nichts entfernt; geprueft: laneFilePaths ist die eine Auflistung fuer alle Lane-Ordner, referencesTo ist aus der CLI nach core/ticket umgezogen und steht nur noch dort, filedAway hat zwei Aufrufer"
test-verdict: "pass: tests: affected - Tests der geaenderten Stellen gruen (core/lane, link, session, release, selfupdate, epic; core/ticket, internal/tui, internal/cli nur die passenden), wintrap und core/role gruen, go vet auch fuer Windows; die breiten Laeufe von internal/cli und internal/tui liefen auf Weisung des Teamleads NICHT, sie laufen in der CI des Pull Requests. DoD 1 und 2 im Baum geprueft. Echtes Binary in 'archive/app [neu]': zwei Dateien fuer eine Lane rc=3 und nichts geloescht, my.md geloescht rc=0, delete mit Verweis rc=3, filed_away leer; paralleles Loeschen und Lane-Entfernen: beides angekommen."
hunt-verdict: "pass: bughunt done at 34bc3857e, 2 change (beide Raender, kein Blocker: Notizen), 2 pre-existing (Lane-Datei mit anderem Namen: Notiz; Datum in der Zukunft bei claim/session/bgrun: eigenes Ticket)"
---

# Kleine Pfad- und Loeschfehler: Projektname mit Klammern, /archive/ im Pfad, Loeschen im TUI

## Definition of Done

- [x] Je Punkt 1 bis 5 ein Test, der vorher rot ist
  proof: 1 core/lane/folder_name_test.go TestLanesAreReadFromTheirOwnFolderWhateverItsNameIs, core/session/load_test.go; 2 core/link/place_test.go, internal/cli/filedaway_test.go; 3 core/lane/remove_test.go TestRemoveDeletesTheFileThatHoldsTheLane; 4 internal/tui/delete_test.go TestDeleteRefusesATicketOthersPointAt; 5 core/selfupdate/cache_test.go TestPollCacheReplacesAFutureTimestamp; alle gegen 07bbabdaa rot
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/NP4YQC.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 17:32 · Sascha** — Alex 2026-12-28: was sich aus PR 392 direkt uebernehmen laesst, jetzt uebernehmen. Weg: 'git cherry-pick -n -x <sha>' in dieser Reihenfolge (Ref refs/scratch/pr392 liegt lokal), .jaira/, core/web/ui/dist und die Notizen des PRs weglassen, Konflikte auf master aufloesen, dann mit dem urspruenglichen Autor committen (git commit --author), im Betreff die ID dieses Tickets, im Text 'cherry picked from <sha>, PR 392'. Erst lesen, dann uebernehmen: was nicht zu master passt, bleibt weg, mit Grund in einer Notiz. Commits: Punkt 1 und 3: 4c9dbd690 256406b28 56b10f77d f433c8c2e (d978406fb nur, soweit es nicht den Web-Editor betrifft); Punkt 5: ab54c23f9 und dazu 2aea8c7c8. Punkt 2 und 4 selbst bauen.
- **2026-12-28 17:34 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 17:56 · Sascha** — Aus PR 392 weggelassen: Web-Lane-Editor (web_config.go samt Tests), master hat keinen; .jaira/ und Notizen des PRs; der Test aus 2aea8c7c8 (startet eine umbenannte Kopie des Test-Binaries, die auf master wegen testing.Testing() nichts startet) - dafuer ein eigener kleiner Test. Remove: die Absage bei zwei Lane-Dateien steht jetzt vor dem Speichern von new-tickets, das es im PR noch nicht gab.
- **2026-12-28 17:56 · Sascha** — Entscheidungen: X im TUI verweigert wie 'jaira delete' (nennt die Tickets und den Weg mit --force), statt nur zu warnen; die Pruefung liegt jetzt in core/ticket ReferencesTo, erkennt auch ein Kuerzel statt der vollen ID. Geschwister von Punkt 1 mitbehoben: core/session Load, core/release Cut, selfupdate Sweep (Windows, nur mit go vet geprueft). Rot-Nachweis: alle neuen Tests gegen 07bbabdaa gelaufen, alle rot; ausgenommen der Zombie-Test, der die neue Funktion braucht.
- **2026-12-28 17:56 · Sascha** — waiting: Tests internal/tui und internal/cli (Hintergrundlauf) since 17:56
- **2026-12-28 18:16 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 18:17 · Sascha** — critique: core/release/notes/NP4YQC.md nennt den abgeholten Kindprozess von jaira web nicht - Zeile ergaenzen. Sonst nichts: weitere Stellen mit <id>.md (share.go, corrections.go, lane.go:974) schreiben oder pruefen ausgelieferte Dateien und loeschen nichts.
- **2026-12-28 18:17 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 18:17 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 18:18 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 18:18 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 18:21 · Sascha** — testing: whole suite: not run yet. Teamlead 2026-12-28: Maschine voll, die breiten Laeufe von internal/cli und internal/tui aus der Warteschlange genommen; die ganze Suite laeuft auf drei Systemen in der CI des Pull Requests, gemergt wird erst bei gruen.
- **2026-12-28 18:21 · Sascha** — waiting: bug hunt (Agent im Hintergrund) since 18:21
- **2026-12-28 18:28 · Sascha** — bughunt: change: internal/tui/model.go:1991 - class: the check for tickets pointing at this one runs when X is pressed, not again when the typed handle deletes it (confirmDelete, model.go:2954, passes only ticket.Unchanged); same gap, but older, in internal/cli/delete.go:47 before the prompt; example: X, then another session creates a ticket with blocked-by on this one, then the handle and enter: the ticket is deleted and the new one keeps a dangling blocked-by; ran: scratch test through go test -overlay in internal/tui (deleted although referenced), and jaira delete with the answer held back while jaira create --follows ran (exit 0, deleted). Edge, narrow window.
- **2026-12-28 18:28 · Sascha** — bughunt: change: core/lane/share.go:209 - class: the error of listing one person's shared folder is dropped, only the shared folder itself warns; example: .jaira/shared/bob without read permission: 'jaira lanes shared' says 'no lanes have been published to this project', exit 0, no warning, although bob published one; ran: chmod 000 .jaira/shared/bob && jaira lanes shared. Edge: the old Glob was silent here too, marked change because the line that drops the error is new. A plain file in shared/ (ENOTDIR) should stay silent.
- **2026-12-28 18:28 · Sascha** — bughunt: pre-existing: core/lane/lane.go:974 - class: code that takes <id>.md for the file of a lane, though a lane may lie in a file of any name; also internal/cli/lanes.go:72 (lanes use --force) and core/lane/corrections.go:158 (read only: marks the correction as run without finding the file); example 1: own review lane in zz-review.md and no order file: the next command writes the shipped review.md, which sorts first, and the own lane is ignored (a warning says so); example 2: review in 10-review.md, 'jaira lanes use review --force' writes review.md, exit 0, but 10-review.md stays the lane, and 'lanes remove review' then refuses with exit 3; blame: 743737f7a7, f9e0ededd0 (before the ticket); ran: both examples in a scratch board
- **2026-12-28 18:28 · Sascha** — bughunt: pre-existing: internal/cli/claim.go:26 - class: an age from time.Since is compared only upwards, so a time in the future never expires; also claim.go:51, core/session/session.go:80 (a session stays live), core/bgrun/bgrun.go:119 (a background job is not due until that date); example: a claim written by a machine whose clock is ahead, claimed-at 2030-01-01: 'jaira claim' by another session is refused with exit 3 as claimed 'moments ago' until 2030 unless --steal; blame: ded0919b83, 8081e7daf3, d879a7a240 (before the ticket); ran: the claim example in a scratch board; session.go and bgrun.go read only
- **2026-12-28 18:28 · Sascha** — hunt report: 4 findings, 2 change (both edges, no blocker), 2 pre-existing, all as notes on NP4YQC | read whole: core/lane boards.go, corrections.go, order.go (from Installable on), share.go, core/release/cut.go, core/selfupdate cache.go and replace_windows.go, core/session/session.go, internal/cli/delete.go; read in parts around the change and its callers: core/lane/lane.go, core/link/link.go, core/ticket/store.go, internal/cli lanes.go and tickets.go, internal/tui/model.go; changed test files not read except internal/tui/delete_test.go | not checked: replace_windows.go was only read, no Windows here; the full internal/tui and internal/cli suites were not run (core/lane, link, session, selfupdate, release: ok); the hunter was not blind: it had printed the whole ticket with jaira show before reading its role
- **2026-12-28 18:28 · Sascha** — bughunt: done at 34bc3857e - 4 findings (2 change, 2 pre-existing) in 9 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/lane/boards.go core/lane/corrections.go core/lane/folder_name_test.go core/lane/lane.go core/lane/order.go core/lane/remove_test.go core/lane/share.go core/link/link.go core/link/place_test.go core/release/cut.go core/release/notes/NP4YQC.md core/release/notes_test.go core/selfupdate/cache.go core/selfupdate/cache_test.go core/selfupdate/reap_test.go core/selfupdate/replace_windows.go core/selfupdate/sweep_windows_test.go core/session/load_test.go core/session/session.go core/ticket/store.go docs/COMMANDS.md internal/cli/delete.go internal/cli/filedaway_test.go internal/cli/lanes.go internal/cli/lanes_test.go internal/cli/tickets.go internal/tui/delete_test.go internal/tui/devbuild_test.go internal/tui/model.go
- **2026-12-28 18:29 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 18:30 · Sascha** — Datum in der Zukunft bei claim/session: Ticket 49MVEP; bgrun steht schon in EFVG49.
- **2026-12-28 18:30 · Sascha** — waiting: review (Agent in eigenem Tab) since 18:30
