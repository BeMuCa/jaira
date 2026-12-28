---
id: 01MAYSJ6Z7QWBFFHHW58NP4YQC
title: "Kleine Pfad- und Loeschfehler: Projektname mit Klammern, /archive/ im Pfad, Loeschen im TUI"
status: done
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
commits:
  - 5fa05ab8d898710505918abb8ecdaeb167242b58
  - bbe818ee8cf4cdb6c8710917766b1573345d1aea
  - db4de50b30cdd92e12e4ec2f643a2c3663394a51
  - b2688f9ac9afb1ffb04cfce2fd956a78ee0f3b58
  - 35f2151d212c8578bd9dcbe8fea9c1224d76de68
  - 1672a9e0a562152558880d7b376775d7784bf6a5
  - c4a543f132f331c8f5df4cc3917803304ec07497
  - 34bc3857e7ce135878264ca02fe3a89443f94a18
  - 97870b7f5d75eb84a6f897a72fde74617fc0f5e3
created-at: 2026-12-28T17:00:57Z
updated-at: 2026-12-28T19:33:10Z
updated-by: Sascha
claimed-by: NVV6MG-3951085
claimed-at: 2026-12-28T19:12:34Z
outcome-what: "Fuenf Pfad- und Loeschfehler behoben: Ordnernamen werden aufgelistet statt als Muster gelesen; der Ort eines Tickets kommt aus den Ordnern direkt ueber der Datei; 'lanes remove' loescht die Datei, die die Lane haelt; X im TUI verweigert, wenn andere Tickets darauf zeigen; eine Release-Pruefung aus der Zukunft wird erneuert, das Kind wird abgeholt. Geprueft: Nebenlaeufigkeit, Fehlerwege, ungewoehnliche Eingaben, Rechte."
outcome-why: "In Projektordnern mit [ oder unter archive/ verhielt jaira sich falsch, und das Board loeschte ohne die Pruefung der CLI."
outcome-resolves: "Punkte 1 bis 5 des Tickets; 1, 3 und 5 aus PR 392 uebernommen, 2 und 4 selbst gebaut."
executed-by: opus-5-6 medium
review-summary: "Volle Pruefung bei 97870b7f5 (Runde 2, der Fix hatte mehr als 50 Zeilen). jaira listet Lane-, Board-, Shared- und Session-Ordner jetzt auf, statt ihren Pfad als Suchmuster zu lesen; ein Projekt 'app [neu]' findet so seine eigenen Lanes. Ob ein Ticket abgelegt ist, sagen nur noch die Ordner direkt ueber der Datei, nicht ein 'archive' weiter oben im Pfad. 'lanes remove' loescht die Datei, in der die Lane steht, und verweigert bei zwei Dateien. X im Board verweigert wie 'jaira delete', wenn andere Tickets hierher zeigen; beide fragen nach der Eingabe des Kuerzels noch einmal. Eine Release-Pruefung mit Datum in der Zukunft wird wiederholt, ihr Kindprozess wird abgeholt. Die vier fix-now-Punkte der ersten Pruefung sind behoben."
round: 3
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: internal/tui/model.go:2956 und internal/cli/delete.go:81 - die zweite Pruefung auf Verweise laeuft kurz vor dem Loeschen, nicht unter dessen Sperre; ein Verweis genau in diesem Augenblick wird noch uebersehen
  note: limit: Sweep unter Windows ist nur mit go vet geprueft, der Test dazu laeuft erst in der CI
  note: elsewhere: core/lane/lane.go:974, internal/cli/lanes.go:72, core/lane/corrections.go:158 - nehmen <id>.md als Datei der Lane an, auch wenn sie anders heisst; war vorher so, new ticket
  note: elsewhere: internal/cli/claim.go:26 und core/session/session.go:80 - ein Datum in der Zukunft laeuft nie ab; Ticket 49MVEP, core/bgrun in EFVG49
test-verdict: "pass: Runde 2, tests: affected - Tests der geaenderten Stellen, wintrap, core/role gruen, go vet auch fuer Windows; breite Laeufe von internal/cli und internal/tui auf Weisung des Teamleads der CI ueberlassen (whole suite: not run yet). DoD 1-2 im Baum geprueft. Echtes Binary: nicht lesbarer Ordner bob gibt eine Warnung, ada erscheint; ein Verweis, der waehrend der Eingabe entsteht, haelt das Loeschen auf (rc=3, Ticket noch da). Die drei neuen Tests fallen mit dem alten Code."
hunt-verdict: "pass: bughunt done at 97870b7f5, 0 change, 0 pre-existing"
review-verdict: "accept: DoD 1 und 2 erfuellt, die vier fix-now-Punkte sind behoben, kein Blocker. Tests der geaenderten Pakete gruen, internal/cli und internal/tui nur mit den passenden Tests; die ganze Suite steht noch aus (tests: affected)"
review-round: 3
review-verdict-gaps: |-
  note: limit: internal/tui/model.go:2956 und internal/cli/delete.go:81 - die zweite Pruefung auf Verweise laeuft kurz vor dem Loeschen, nicht unter dessen Sperre; ein Verweis genau in diesem Augenblick wird noch uebersehen
  note: limit: Sweep unter Windows ist nur mit go vet geprueft, der Test dazu laeuft erst in der CI
  note: elsewhere: core/lane/lane.go:974, internal/cli/lanes.go:72, core/lane/corrections.go:158 - nehmen <id>.md als Datei der Lane an, auch wenn sie anders heisst; war vorher so, new ticket
  note: elsewhere: internal/cli/claim.go:26 und core/session/session.go:80 - ein Datum in der Zukunft laeuft nie ab; Ticket 49MVEP, core/bgrun in EFVG49
review-check: |-
  1. cd ~/projects/.worktrees/jaira-np4yqc && mkdir -p ~/np4yqc-probe/archive/"app [neu]" && go build -o ~/np4yqc-probe/jaira ./cmd/jaira && export JAIRA_HOME=~/np4yqc-probe/home PATH=~/np4yqc-probe:$PATH && cd ~/np4yqc-probe/archive/"app [neu]" && git init -q && jaira init </dev/null && jaira create eins && jaira create zwei --follows "$(jaira list --json | grep -oE '"id": *"01[^"]*"' | head -1 | cut -d'"' -f4)" && jaira
  2. Im Board das Ticket "eins" mit Enter oeffnen: es steht im Backlog, nichts sagt "off the board"
  3. Grosses X druecken: eine Meldung nennt das Kuerzel von Ticket "zwei" mit (follows) und sagt "Nothing was deleted"; es wird kein Kuerzel verlangt
  4. Board verlassen, dann: mv .jaira/lanes/blocked.md .jaira/lanes/meine.md && jaira lanes remove blocked && ls .jaira/lanes - es sagt "removed blocked", und meine.md ist weg
  5. jaira lanes - blocked fehlt weiterhin, alle anderen Lanes sind da
  6. Aufraeumen: cd ~ && rm -r ~/np4yqc-probe, dann das Terminal schliessen. Das falsche Datum hat keinen Weg von Hand, das prueft go test ./core/selfupdate
stop-after-fix: ""
given-back: 0 before round 3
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
- **2026-12-28 18:59 · Sascha** — review: done at 34bc3857e
- **2026-12-28 18:59 · Sascha** — review: fix-now: 1) Release-Notiz Zeile 8 samt Kommentaren: nicht jaira web, sondern das Board im Terminal macht die stuendliche Pruefung; 2) Release-Notiz Zeile 7: neu ist eine Warnung, vorher war es still; 3) Verweise beim Loeschen selbst noch einmal pruefen, TUI confirmDelete und CLI delete; 4) core/lane/share.go:209: Warnung, wenn der Ordner einer Person nicht lesbar ist. Einzelheiten in review-gaps.
- **2026-12-28 19:00 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 19:01 · Sascha** — stop-after-fix gesetzt: vier fix-now-Punkte aus dem Review, unter 50 Zeilen, keine Sperre, kein Parser.
- **2026-12-28 19:06 · Sascha** — stop-after-fix wieder geloescht: der Fix ist mit Tests 116 Zeilen, also volle Runde mit Hunt ueber das Delta seit 34bc3857e.
- **2026-12-28 19:06 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 19:07 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 19:07 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 19:08 · Sascha** — waiting: bug hunt ueber das Delta seit 34bc3857e (Agent im Hintergrund) since 19:08
- **2026-12-28 19:11 · Sascha** — hunt report: 0 findings | read only as a diff since 34bc3857e, with the functions around it and their callers: core/lane/share.go, internal/cli/delete.go, internal/tui/model.go (confirmDelete, refuseReferenced, unseen, notify), core/selfupdate/cache.go (comment only), the release note and the changed tests; nothing read whole, no new file in the list | ran, ok: go test ./core/lane ./core/selfupdate, and ./internal/cli ./internal/tui with -run 'Delete|Shared'; not checked: the full internal/cli and internal/tui suites, Windows; left as is: the second link check runs just before store.Delete, not under its lock, so a link written in that instant is still missed (read, not reproduced); the hunter was not blind: it had printed the whole ticket with jaira show before reading its role
- **2026-12-28 19:11 · Sascha** — bughunt: done at 97870b7f5 - 0 findings (0 change, 0 pre-existing) in 5 modules, follow-up hunt since 34bc3857e; concurrency, error paths, input, permissions checked; files: core/lane/boards.go core/lane/corrections.go core/lane/folder_name_test.go core/lane/lane.go core/lane/order.go core/lane/remove_test.go core/lane/share.go core/link/link.go core/link/place_test.go core/release/cut.go core/release/notes/NP4YQC.md core/release/notes_test.go core/selfupdate/cache.go core/selfupdate/cache_test.go core/selfupdate/reap_test.go core/selfupdate/replace_windows.go core/selfupdate/sweep_windows_test.go core/session/load_test.go core/session/session.go core/ticket/store.go docs/COMMANDS.md internal/cli/delete.go internal/cli/delete_test.go internal/cli/filedaway_test.go internal/cli/lanes.go internal/cli/lanes_test.go internal/cli/tickets.go internal/tui/delete_test.go internal/tui/devbuild_test.go internal/tui/model.go
- **2026-12-28 19:11 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 19:11 · Sascha** — waiting: review Runde 2 (neuer Agent in eigenem Tab) since 19:11
- **2026-12-28 19:28 · Sascha** — review: done at 97870b7f5
- **2026-12-28 19:28 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 19:30 · Sascha** — Abnahme: https://claude.ai/artifact/5m9wtfG6G4PAPGUKzrMqWj (5 Schritte, Stand liegt fertig in ~/np4yqc-probe; der letzte Schritt raeumt ihn weg). Der Schritt 'off the board' der review-check gilt fuer 'jaira show', nicht fuer das Board: 0.8.5 druckt die Zeile dort nachweislich, der neue Stand nicht.
- **2026-12-28 19:30 · Sascha** — report: fuenf Pfad- und Loeschfehler behoben (1, 3, 5 aus PR 392 mit Autor Kinan, 2 und 4 selbst), Geschwister session/release/sweep mit; Branch feat/np4yqc auf origin gepusht | signoff, context 238k of 1000k, cache warm 60 min nach der letzten Antwort | offen: Abnahme durch eine Person; whole suite: not run yet, laeuft in der CI des Pull Requests; <id>.md-Annahme in lane.go:974, lanes.go:72, corrections.go:158 hat noch kein Ticket
- **2026-12-28 19:31 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
