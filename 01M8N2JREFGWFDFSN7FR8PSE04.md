---
id: 01M8N2JREFGWFDFSN7FR8PSE04
title: Worker schreiben Tickets nur auf den Ref; die Ticket-Datei im Worktree entsteht erst beim Commit
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Alle Sessions und Worker schreiben ein Ticket nur an einer Stelle - seinem Ref -, egal aus welchem Worktree; eine Ticket-Datei im Checkout ist nur noch eine Kopie, die jaira beim Commit oder Logbook frisch vom Ref zieht. Kein Checkout zeigt mehr einen veralteten Stand."
context: |-
  Was falsch ist: jede Ticket-Datei gibt es pro Worktree einmal plus auf dem Ref. Ein Worker schiebt das Ticket in seinem Worktree weiter, die Datei im Haupt-Checkout bleibt alt. Beispiel 26.11.2026: 3ADC5S stand im Haupt-Checkout auf backlog, war aber laut Ref schon in signoff ('[behind ref: pull it]').
  Berks Vorschlag (24.11. und 30.11.2026): alle arbeiten auf dem Original-Board (dem Ref) statt auf Kopien; eine Kopie zieht man sich erst ganz am Ende.
  Was es schon gibt, jeweils nur ein Teil: K6BGB0 (signoff) zeigt den Ref-Stand, wenn die Datei zurueckliegt; 1K3RA8 (human, wartet auf Berks A/B) holt den Ref vor einem Schreibbefehl selbst nach; DPSFGE (backlog) will Ticket-Kopien aus git status heraushalten. Prozessregel bisher: Board-Schreibbefehle nur aus dem Haupt-Checkout.
  Offen: was 'die Datei reitet mit dem Code' (CLAUDE.md) dann heisst - der Commit nimmt die Datei, die jaira unmittelbar davor vom Ref schreibt; ob 1K3RA8 und DPSFGE darin aufgehen.
definition-of-done: "Brainstorm: wie Schreiben nur auf den Ref und 'Ticket reitet mit dem Code' zusammengehen, und ob 1K3RA8/DPSFGE darin aufgehen; als Notiz"
tags:
  - concurrency
blocked-by: []
related:
  - 01M5MNWJF240306ZVDA41K3RA8
  - 01M4TRC37SNBER05X090DPSFGE
  - 01M4TRC0ZE0GNWDWA1XDK6BGB0
commits: []
created-at: 2026-11-30T01:54:44Z
updated-at: 2026-11-30T21:14:16Z
updated-by: Berk
claimed-by: 8pse04-worker
claimed-at: 2026-11-30T20:26:57Z
outcome-what: "Store.List laesst eine Ticket-Datei in tickets/ weg, die neben ihrer abgelegten Kopie (logbook/archive) liegt und nicht neuer ist; LoadAnywhere (show, web, links) liest dann die abgelegte Kopie. Nur eine nach dem Ablegen geschriebene Kopie loest weiter die Warnung 'one of the two has to go' aus."
outcome-why: "Im Haupt-Checkout stand dasselbe Ticket doppelt (PWAF22: Karte in done plus Logbook, mit Warnung), weil eine alte ungetrackte Kopie liegenblieb, als das Ablegen per Merge ankam. Der Ref-Stand nach Worker-Moves wurde schon gezeigt (K6BGB0); die Duplikate waren der Rest."
outcome-resolves: "DoD 2: Haupt-Board und jaira list zeigen ohne pull den Stand und kein Ticket doppelt. Gepruefte Kategorien: Nebenlaeufigkeit - nur Lesen, keine Datei wird geschrieben oder verschoben; Fehlerpfade - jede unlesbare Datei / fehlendes git / fehlender Stempel faellt auf die alte Warnung zurueck; Eingaben - CRLF, gleicher Stempel, neuerer Stempel, kein Stempel als Tabellentest; Rechte - nichts von aussen wird vertraut ausser git-Ausgabe im eigenen Repo."
review-summary: "none"
round: 3
back-from: human
back-by: person
back-count: 1
review-gaps: "removed: FiledAwayIDs' own directory walk (it reads filedCopies now); the 'where is it filed' path expression written twice (filedPlace). left: CRLF normalising beside refsync.hadBefore (other source); heldBefore's git calls (cached); filedCopies scans the logbook folders once per write in CheckFresh - a few ms, on a write path only."
test-verdict: "pass: gofmt/vet/build ok; go test -race -p 2 ./core/ticket ./core/link ./internal/tui ./internal/cli ./core/refsync ./core/web all ok (RC=0). DoD 1-3 checked against the tree. Function: scratch repo with worktree - worker move shows in main without pull; filed+merged copy leaves list and show reads the logbook; real main checkout read-only: PWAF22 gone, no warning, git status unchanged. Failure path: unreadable filed copy -> old warning, rc 0. Writes: none, two parallel lists fine."
hunt-verdict: "change: 3 findings at 39f62867f - blocker: an earlier stamp hides a board copy whose content the filed copy lacks (concurrent note); edge: writes still land on the hidden copy; edge: several copies per id decided from one pairing"
question: ""
---

# Worker schreiben Tickets nur auf den Ref; die Ticket-Datei im Worktree entsteht erst beim Commit

## Definition of Done

- [x] Brainstorm: wie Schreiben nur auf den Ref und 'Ticket reitet mit dem Code' zusammengehen, und ob 1K3RA8/DPSFGE darin aufgehen; als Notiz
  proof: jaira note 2026-11-30 'Brainstorm (DoD 1)' on 8PSE04
- [x] Ein Worker in einem Worktree bewegt ein Ticket; jaira list und das Board im Haupt-Checkout zeigen den neuen Stand ohne pull
  proof: core/ticket/store.go:1165 offBoardDuplicates + :1233 leftBehind (List), :259 CheckFresh refuses writes; TestABoardCopyLeftBehindItsFiledCopyIsOffTheBoard, TestABoardCopyTheFiledFileHeldInGitIsOffTheBoard, TestAWriteToACopyLeftBehindIsRefused, TestEachBoardCopyOfOneTicketIsJudgedByItself, TestACopyBehindOneOfTwoFilingsIsOffTheBoardWithoutAWarning; worktree move via Store.newest (TestListAndShowGiveTheRefStateOfAFileBehindIt)
- [x] Release-Notiz in core/release/notes/<ID>.md
  proof: core/release/notes/8PSE04.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 11:47 · Berk** — Berk 30.11. fragt: muss man den Ticket-Stand ueberhaupt committen, der Ref ist doch immer aktuell? Antwort im Chat: Zwischenstaende nein - der Ref ist die Wahrheit; gebraucht wird der Datei-Commit nur (1) als Logbook-Eintrag beim Ablegen (dauerhaftes Archiv in git), (2) damit der PR-Diff Code und Ticket zusammen zeigt, (3) auf einem Board ohne Remote/nicht geteilt. Beim Bauen pruefen, ob (2) die Lane-Commits rechtfertigt oder der Logbook-Commit allein reicht.
- **2026-11-30 20:26 · Berk** — Berk 30.11. (2): Das eigentliche Problem ist das Board im HAUPT-Checkout - dort sieht Berk veraltete (stale) und doppelte Tickets (z.B. PWAF22 einmal auf dem Board und einmal im Logbook), weil die Dateien dem Ref hinterherhinken. Ob die Dateien in den Agenten-Worktrees passen, ist egal. DoD 2 ist der Kern: das Haupt-Board zeigt den Ref-Stand ohne pull und ohne Duplikate. Idee dazu (Berk): Worker-Worktrees zuschneiden (git sparse-checkout), .jaira/ dort gar nicht auschecken - Worker schreiben ohnehin nur auf den Ref. Im Brainstorm pruefen: braucht jaira im Worktree .jaira/lanes (Lane-Dateien liest es heute aus dem Checkout) - Fallback auf den Haupt-Checkout ueber git-common-dir? Go-Build braucht den ganzen Quellbaum, also nur .jaira/ ausnehmen, nicht Code-Ordner.
- **2026-11-30 20:31 · Berk** — Brainstorm (DoD 1), 30.11., nachgemessen auf einem Scratch-Repo mit Worktree:
- Was heute schon geht: ein Worker bewegt ein Ticket im Worktree, 'jaira list' im Haupt-Checkout zeigt sofort die neue Lane. Die Refs liegen im gemeinsamen .git, und Store.List legt den Ref-Stand ueber eine aeltere Datei (K6BGB0, Store.newest, Marke '[behind ref: pull it]'). Ohne Datei zeigt Syncer.Extra den Ref.
- Was kaputt ist: die Duplikate. Reproduziert: Ticket im Haupt-Checkout gepullt (ungetrackte Kopie), im Worktree abgelegt (logbook), Branch nach master gemergt. Danach liegt es zweimal im Haupt-Checkout: tickets/ (alte Kopie) und logbook/. List warnt 'one of the two has to go' und zeigt die Karte weiter in done. Genau PWAF22: kein Ref mehr, ungetrackte Kopie status done, Logbook-Datei aus dem Merge.
- Die Kopie kommt nicht aus den Worker-Worktrees, sondern aus dem Haupt-Checkout selbst ('jaira pull' oder ein Schreibbefehl dort, der vorher pullen muss: ErrOnRefOnly).
- Plan fuer DoD 2 (nur Leser, schreibt keine Datei): ist die Board-Kopie nicht neuer als die abgelegte Kopie (updated-at frueher, oder gleich und gleiche Bytes), ist sie ein Rest. List laesst sie still weg, LoadAnywhere/show zeigt die abgelegte Fassung. Ist die Board-Kopie neuer, bleibt die Warnung 'only you can say which' - dann hat wirklich jemand nach dem Ablegen weitergeschrieben.
- 'Ticket reitet mit dem Code': bleibt wie es ist. Der Logbook-Commit traegt die Datei in den PR. Lesen nur vom Ref aendert daran nichts.
- 1K3RA8 (Schreibbefehl holt Ref selbst nach): geht NICHT darin auf, das ist die Schreibseite. Bleibt eigenes Ticket.
- DPSFGE (git status ohne Ticket-Kopien): geht NICHT darin auf. Die Rest-Kopie bleibt als ?? liegen und kann weiter einen Merge blockieren; sie ist nur nicht mehr sichtbar auf dem Board.
- Sparse-Checkout ohne .jaira/ fuer Worker: NICHT empfohlen. (1) jaira hat den Fallback schon: Discover (core/ticket/store.go:289) nimmt das Board des Haupt-Checkouts, wenn der Worktree kein .jaira/tickets hat (per gitwt.MainCheckout). Dann schreibt der Worker seine Ticket-Dateien IN den Haupt-Checkout - im Scratch-Test passiert. (2) Dann kann die Ticket-Datei nicht mit dem Code im Branch committet werden, und 'jaira logbook' legt sie im Haupt-Checkout ab statt im PR-Branch. Das bricht 'the ticket rides with the code' und den PR-Ablauf. (3) Es hilft dem Haupt-Board nicht: dessen Duplikate entstehen im Haupt-Checkout.
- Ganz auf Refs schreiben (Titel/Ziel dieses Tickets) ist groesser und hat schon ein Ideen-Ticket: AMJB8G. Hier gebaut wird nur, was DoD 2 verlangt (Berks Notiz 20:26).
- Noch offen, nicht gebaut: Ref schon weg (gelandet), aber master im Haupt-Checkout noch nicht gezogen -> die alte Kopie zeigt noch die alte Karte, ohne Duplikat. Die Warnung dafuer gibt es in 'jaira fetch' (Departed).
- **2026-11-30 20:36 · Berk** — in-progress: gebaut wie geplant, plus ein Fall aus dem echten Board: PWAF22 hat in beiden Kopien dasselbe updated-at, aber andere Bytes (Commit 2cfbea1d1 hat die abgelegte Datei ohne neuen Stempel geaendert). Darum: bei gleichem Stempel gilt die Board-Kopie auch als Rest, wenn die abgelegte Datei genau diese Bytes frueher in git hatte (git log --follow --raw, nur im Gleichstand). Mit dem neuen Binary read-only im Haupt-Checkout geprueft: 'jaira list' zeigt PWAF22 nicht mehr, keine Warnung, 'show PWAF22' liest die Logbook-Datei; git status dort unveraendert. Grenze: Gleichstand in derselben Sekunde mit Bytes, die nie committet wurden (nur im Scratch-Test moeglich) -> Warnung bleibt, wie vorher. Schreibbefehle auf die Rest-Datei sind unveraendert (Load sieht weiter die Datei) - vorher wie nachher.
- **2026-11-30 20:37 · Berk** — critique: heldBefore laeuft bei jedem List (TUI alle 2 s) zweimal git (gemessen 0.16 s fuer PWAF22 im echten Repo). Antwort cachen wie refsync.hadBefore (hadCache je Inhaltspaar). Sonst nichts: einfachere Form gesucht - die Pruefung muss in List sitzen, weil list/next/Board/Task-Spiegel alle dort lesen; LoadAnywhere ist die zweite Lesestelle (show/web/links). Ref-History statt git-History waere das bestehende Muster (Repo.Had), hilft aber bei PWAF22 nicht: dessen Ref ist weg.
- **2026-11-30 20:38 · Berk** — critique (2. Runde): nichts mehr. Cache sitzt; ein einmal gecachtes 'nein' bleibt bis zum Neustart, wie bei refsync.hadCache - akzeptiert.
- **2026-11-30 20:39 · Berk** — waiting: bughunt (background agent) since 21:39
- **2026-11-30 20:43 · Berk** — bughunt: change: blocker: core/ticket/store.go:1211 (leftBehind) with List at :1094 - class: a board copy changed concurrently with the filing is treated as left behind whenever its updated-at is earlier, though its content is not in the filed copy (an earlier stamp does not mean the filed copy contains it). This is exactly the documented rename-on-one-side, modify-on-the-other merge; clock skew between machines widens it. It is hidden from list and the board with no warning, show reads only the filed copy, and the release note tells users to delete the leftover. Example: filed copy stamped 11:00 without a note, board copy stamped 10:00 with a teammate's note; ran in a temp repo: jaira list -> 'No tickets match.' exit 0, no warning; jaira show <id> | grep -c note -> 0; grep on the board file -> 1
- **2026-11-30 20:43 · Berk** — bughunt: change: core/ticket/store.go:1494-1506 (LoadAnywhere) vs Load/resolve/Mutate - class: reads now redirect a left-behind id to the filed copy, but every write path (note, move, claim, set, dod, tag, logbook, archive, delete) still resolves to the hidden board copy. The write succeeds on a copy that show calls off the board, stamps it newer, and brings the ticket back onto the board with the 'one of the two has to go' warning. Example: show <id> prints 'off the board: .jaira/logbook/...', then jaira note <id> x -> 'Noted on ...' exit 0, the note lands in tickets/ (grep 1) and not in the logbook copy (grep 0), and the next jaira list shows the card again in backlog with the warning; ran in a temp repo
- **2026-11-30 20:43 · Berk** — bughunt: change: core/ticket/store.go:1155-1185,1096 (offBoardDuplicates + DeleteFunc by id) - class: with more than one copy on either side, the hide is decided per id from one pairing. (a) Two board files with one id: here[id] keeps the last path, but DeleteFunc drops every file with that id, so a copy written after the filing is hidden too. Ran: tickets/<id>-a-newer.md stamped 2031 and <id>-z-old.md equal to the logbook copy -> jaira list 'No tickets match.' with only the declared-by-both warning, while show still shows 'newer work'. (b) Filed in both archive and logbook: a tie with one filed copy hides the card, while the other filed copy reports 'is on the board as ...'. Ran: archive copy stamped 2020, logbook copy identical -> the warning says on the board, and list says 'No tickets match.'
- **2026-11-30 20:43 · Berk** — hunt report: 3 findings, all change (1 blocker), as notes on 8PSE04 | read whole: core/ticket/store.go, core/ticket/store_dupe_test.go, core/release/notes/8PSE04.md; read the refsync Extra filter (core/refsync/refsync.go:1849-1885) and the LoadAnywhere callers by grep only; no diff-only reads (first hunt) | not checked: the rest of package core/ticket beyond store.go (about 6k lines); heldBefore against a real merge history with git rename detection (only reasoned, nothing found); TUI not run, per instructions
- **2026-11-30 20:43 · Berk** — bughunt: done at 39f62867f - 3 findings (3 change, 0 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/8PSE04.md core/ticket/store.go core/ticket/store_dupe_test.go
- **2026-11-30 20:45 · Berk** — testing: Bughunt-Blocker ist eine Designfrage (Stempel oder Inhalt entscheidet), darum zu Berk statt zurueck nach in-progress. Die zwei Kanten (Schreiben auf die versteckte Kopie; mehrere Kopien je ID) sind klar und werden nach Berks Antwort mitgebaut. Gates gruen.
- **2026-11-30 20:45 · Berk** — report: Store.List blendet Rest-Kopien neben abgelegten Tickets aus, LoadAnywhere zeigt die abgelegte (3 Commits, PWAF22 im Haupt-Checkout read-only geprueft) | human, context unknown | wartet auf Berk: Option 1/2/3 zum Bughunt-Blocker; danach Kanten L2/L3 bauen, Review (fresh), signoff
- **2026-11-30 21:01 · Berk** — decision (Berk 30.11., via teamlead): "8PSE04: umsetzen!" - gelesen als Option 1 = meine Empfehlung: Stempel entscheidet weiter (aelter = Rest); Schreiben auf eine ausgeblendete Kopie wird verweigert mit Hinweis auf die abgelegte; mehrere Kopien je ID werden einzeln beurteilt; Release-Notiz ohne 'Rest-Datei loeschen'.
- **2026-11-30 21:07 · Berk** — in-progress Runde 2 (Option 1): (a) Store.CheckFresh verweigert jedes Schreiben auf eine Rest-Kopie (ErrLeftBehind, exit 3, reason left_behind) - sitzt dort, weil Mutate, Archive, Logbook und move alle CheckFresh rufen; Delete nicht, Reject geht ueber Mutate. (b) offBoardDuplicates urteilt je Board-Datei ueber alle abgelegten Kopien (filedCopies); Rest ist, was hinter irgendeiner Ablage liegt, und bekommt keine Warnung. (c) Release-Notiz ohne 'loeschen'. Unterwegs gefunden: der Rat 'jaira delete' waere falsch - delete nimmt auch den Ref weg, den eine abgelegte Datei bis zum Landen braucht; und restore verweigert, solange die Rest-Datei liegt. Darum sagt die Ablehnung: Datei von Hand entfernen, dann 'jaira restore <datei>'. Im Scratch-Repo geprueft: note/move exit 3, Datei unveraendert; rm + restore bringt das Ticket zurueck.
- **2026-11-30 21:07 · Berk** — critique Runde 3: nichts. Die Sperre sitzt in Store.CheckFresh, der einen Stelle, die Mutate/Archive/Logbook/move schon teilen - kein neuer Pfad je Befehl. Delete bleibt bewusst offen (Aufraeumen), Restore verweigert selbst, solange die Rest-Datei liegt.
- **2026-11-30 21:08 · Berk** — waiting: bughunt round 2 (background agent) since 22:08
- **2026-11-30 21:14 · Berk** — bughunt: change: blocker: internal/cli/logbook.go:394-403 - class: a command that loads a ticket with the board-only s.Load and judges its lane BEFORE CheckFresh runs reads the hidden left-behind copy as the live ticket, although List hides it and show/LoadAnywhere answer with the filed copy; also internal/cli/logbook.go:293 (jaira logbook <id>). example 1: ticket filed into logbook/<folder> in lane done, an older copy left in tickets/ (lane backlog); 'jaira logbook <milestone>' holding that ticket exits 3 milestone_unfinished '<id> (backlog) — finish or take those out with jaira milestone rm' - the board says the ticket is filed and done, the gate refuses, finishing is impossible (every write is refused left_behind) and the offered milestone rm drops a finished ticket from its milestone. example 2: 'jaira logbook <id>' on the same copy exits 3 with reason not_terminal and 'move it there first with jaira move <id> --to done' - that move is refused left_behind, and release note line 2 promises logbook is refused with left_behind. Gate lines are older than the ticket (blame c08ecb911, 7a5f0b3c2, b54bb3a5e), marked change because this ticket is what takes the copy off the board and makes writes to it impossible; before it the duplicate warning showed the copy. ran: temp repo, create+move --force done+logbook, cp older ticket file back into tickets/, then jaira logbook m4 (rc 3, milestone_unfinished) and jaira logbook <id> --json (code 3, not_terminal)
