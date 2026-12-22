---
id: 01M9DDXKR1GKB7G1R4X5QNTDN9
title: "Die aktiven Boards stehen als Reiter senkrecht am linken Rand, das offene ausgeschrieben"
status: signoff
ready: true
creator: Berk
assignee: Berk
goal: "Man sieht jederzeit, auf welchem Board man ist und welche anderen aktiv sind, ohne die Kopfzeile zu lesen."
context: |-
  Folgt auf KVMG0K (Board-Fenster auf b, Shift+Pfeil wechselt Boards; Branch feat/KVMG0K-board-switch, in signoff, nicht auf master).
  Heute stehen die Projekte/Boards als Reiter oben ('1 jAIra | 2 anderes-projekt | ...'). Berk am 09.12. (Skizze): eine Leiste ganz links, senkrecht, das offene Board ausgeschrieben.
  Ein Terminal kann Text nicht drehen. Senkrecht geht nur ein Zeichen pro Zeile (Buchstaben untereinander) oder eine schmale Spalte mit Nummer und Kurzname.
  Kostet Breite: jede Spalte links fehlt den Lanes.
definition-of-done: "Ganz links steht eine Leiste mit einem Eintrag je aktivem Board; das offene ist ausgeschrieben (Buchstaben untereinander), die anderen zeigen Nummer und Anfangsbuchstaben"
tags:
  - tui
blocked-by: []
related: []
follows: 01M5GFAS95B6CDJQYQFCKVMG0K
commits: []
created-at: 2026-12-09T12:54:41Z
updated-at: 2026-12-22T19:58:15Z
updated-by: Sascha
outcome-what: "Neue Leiste links in der Board-Ansicht (internal/tui/boardtabs.go): jedes aktive Board (plus das offene, falls inaktiv) senkrecht Buchstabe fuer Buchstabe, gekuerzt auf (Hoehe-4)/3 Buchstaben, hoechstens 8, Rest als ⋮; ▌ markiert das offene Board; ▲/▼ wenn nicht alle passen, das Fenster haelt das offene Board sichtbar. 3 Spalten breit, nur ab zwei Boards; renderBoard gibt den Lanes 3 Spalten weniger und verschiebt die Link-Linien-Koordinaten. Liste wird in reload() und beim Umschalten im b-Fenster gelesen, nicht pro Frame. Release-Notiz QNTDN9.md."
outcome-why: "Man soll jederzeit sehen, auf welchem Board man steht und welche anderen aktiv sind, ohne die Kopfzeile zu lesen (Berk 09.12./13.12.)."
outcome-resolves: "DoD 1,2,4,5,7 mit Tests (TestBoardTabsBar, TestBoardTabsBlockSize, TestBoardTabLettersLeaveRoomForThree); DoD 3 mit tmux-Abzuegen vorher/nachher unter jaira-reports/2026-12-13/qntdn9. Vier Kategorien: Nebenlaeufigkeit - ein anderer Schreiber an .jaira/active-boards wird beim naechsten reload gelesen; Fehlerpfad - ActiveBoards faellt bei Lesefehler auf alle Boards zurueck, nichts wird geschrieben; ungewoehnliche Eingabe - Namen sind per Regex ASCII (eine Zelle pro Buchstabe), sehr niedrige Hoehe und Overflow getestet; Berechtigungen - nichts Neues von aussen vertraut. Offen fuer eine Person: DoD 6 (seen by a person)."
review-summary: "Delta review from 4645be224 to 327bb67fd (13 lines, no locking or parser touched). The bar of board names on the left edge of the TUI (internal/tui/boardtabs.go renderBoardTabs) now only puts the ⋮ cut-off mark into a name when at least two letters are shown; when the terminal is so short that each name gets one letter (e.g. 80x17), every name shows its first letter instead of a bare ⋮, so the boards stay readable. A new case 'short terminal' in TestBoardTabsBar pins this (80x17 -> d, b, d). This answers the one fix-now finding of the previous review; the rest of the change (bar of stacked letters, max 3 columns, hidden with one board, ▲/▼ arrows, open board marked with ▌, release note) was read whole at 4645be224 and is unchanged."
round: 3
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: a name cut to one letter carries no ⋮, so at very low heights a cut name (docs -> d) looks the same as a board really named d; the comment on renderBoardTabs states this trade-off
  note: elsewhere: internal/tui/view.go:646 - a lane showing "+N more" draws one row taller than bodyHeight, so it sticks out one row below the bar; it was there before this change (before-80x24.txt)
  note: limit: only the board view gets the bar, not the compact view (v), as the ticket note of 13.12. 22:39 decides
test-verdict: "pass: round 3 after review fix-now; go build ./..., go vet ./internal/tui, go test -race -p 1 ./internal/tui ./core/role ./core/shipped all ok; new case TestBoardTabsBar/short_terminal passes; binary at 327bb67fd at 80x17 shows d, b, d, i with ▼ instead of bare ⋮ (/home/berk/jaira-reports/2026-12-13/qntdn9/after-80x17.txt); DoD 6 still open for the person; the change writes nothing"
hunt-verdict: "pass: bughunt done at 327bb67fd, 0 change, 0 pre-existing"
review-verdict: "accept: the fix-now finding is closed (boardtabs.go: size[i] > 1 before drawing ⋮) and covered by TestBoardTabsBar/short_terminal, which passes under go test -race -p 1 ./internal/tui; gofmt and vet clean; the demo binary at 80x17 shows d, b, d, i with ▼; DoD 1-5 and 7 met, DoD 6 stays open for the person"
review-round: 3
review-check: "1. In a terminal sized 120x35 run /home/berk/jaira-reports/testboards/run-tabs.sh (test board, no remote, own HOME)  2. Look at the left edge: names run downwards one letter per row, e.g. d e f a u l t; the open board has ▌ in front of its letters; a name longer than fits ends in ⋮  3. Press shift+down six times: ▌ moves down the bar, the header says board: <name>, and once the open board would leave the bar, ▲ appears at the top  4. Press q. Resize the terminal to 80x24 and start the script again  5. You see three lanes beside the bar, each name cut to 3 letters plus ⋮ (def⋮, bac⋮, doc⋮), and ▼ at the bottom because not all boards fit  6. Press q. Resize to 80x17 and start the script again: the bar shows single letters d, b, d, i (▌ before the first d) and ▼ at the bottom - no row is a bare ⋮  7. Press b, move to every board except default with the arrow keys and press space on each to switch it off, then enter: the bar is gone and the lanes start at the left edge again; switch them back on the same way  8. Tick DoD 6 only if steps 2-7 look right: jaira dod QNTDN9 6 --done --proof \"seen at 120x35 and 80x24\""
review-verdict-gaps: |-
  note: limit: a name cut to one letter carries no ⋮, so at very low heights a cut name (docs -> d) looks the same as a board really named d; the comment on renderBoardTabs states this trade-off
  note: elsewhere: internal/tui/view.go:646 - a lane showing "+N more" draws one row taller than bodyHeight, so it sticks out one row below the bar; it was there before this change (before-80x24.txt)
  note: limit: only the board view gets the bar, not the compact view (v), as the ticket note of 13.12. 22:39 decides
---

# Die aktiven Boards stehen als Reiter senkrecht am linken Rand, das offene ausgeschrieben

## Definition of Done

- [x] Ganz links steht eine Leiste mit einem Eintrag je aktivem Board, jeder Name als Buchstaben untereinander; jeder Name ist auf eine Hoechstzahl Buchstaben gekuerzt, so dass mindestens 3 Boardnamen gleichzeitig zu sehen sind; das offene Board ist hervorgehoben
  proof: internal/tui/boardtabs.go renderBoardTabs + boardTabLetters ((height-4)/3, cap 8); view.go renderBoard joins it left; TestBoardTabsBar (long names cut, open marked ▌), TestBoardTabLettersLeaveRoomForThree
- [x] Die Leiste ist hoechstens 3 Spalten breit und verschwindet bei nur einem Board
  proof: boardTabsWidth=3 (boardtabs.go); view.go barW only when len(m.tabBoards)>1; TestBoardTabsBlockSize, TestBoardTabsBar/one_board:_no_bar, /one_active_board_of_two:_no_bar
- [x] Bei 80x24 bleibt das Board benutzbar; vorher und nachher als Bildschirmabzug am Ticket
  proof: /home/berk/jaira-reports/2026-12-13/qntdn9/before-80x24.txt vs /home/berk/jaira-reports/2026-12-13/qntdn9/after-80x24.txt (and 120x35, shiftdown): 3 lanes still visible at 80x24, each one column narrower; TestBoardTabsBar checks no row wider than 80
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/QNTDN9.md
- [x] Passen nicht alle aktiven Boards in die Hoehe, zeigt ein Pfeil oben bzw. unten, dass es weitere gibt
  proof: boardtabs.go window loop keeps the open board in view, ▲ row 0 / ▼ last row; TestBoardTabsBar/more_than_fit_* ; /home/berk/jaira-reports/2026-12-13/qntdn9/after-80x24-shiftdown6.txt
- [ ] seen by a person: die Leiste links auf dem Demo-Board bei 120x35 und 80x24 (Pfeile, Hervorhebung, Kuerzung)
- [x] Eingabeklassen getestet: 1 aktives Board (keine Leiste), 2-3 Boards (alle passen, keine Pfeile), mehr Boards als Hoehe (Pfeile oben/unten, offenes Board immer sichtbar), offenes Board nicht aktiv (trotzdem gezeigt), sehr niedrige Hoehe, Namen laenger als die Hoechstzahl
  proof: TestBoardTabsBar (8 cases: one board, one active of two, two fit, long names, overflow top, overflow open below, open inactive, tall terminal), TestBoardTabsBlockSize (heights 1-30 x every open board)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-13 21:54 · Berk** — Berk 13.12.: gestapelte Buchstaben; Hoechstzahl Buchstaben je Name, damit mindestens 3 Boardnamen gleichzeitig sichtbar sind; ein Pfeil zeigt weitere Boards an.
- **2026-12-13 22:39 · Berk** — Auslegung: 'aktive Boards' = die Boards dieses Repos aus KVMG0K (.jaira/active-boards, Shift+Pfeil), nicht die Projekte (1-9). Die Projektzeile oben bleibt wie sie ist. Alle Namen werden gleich gekuerzt (DoD 1 vom 13.12. ersetzt den Titel 'das offene ausgeschrieben'); der volle Name steht weiter im Kopf ('board: <name>'). Das offene Board steht in der Leiste auch wenn es nicht aktiv ist (ueber b geoeffnet), sonst waere 'wo bin ich' nicht beantwortet. Nur die Board-Ansicht bekommt die Leiste, nicht die Kompaktansicht (v).
- **2026-12-13 23:05 · Berk** — Bildschirmabzuege (Text, tmux capture-pane, Testboard ohne Remote): vorher /home/berk/jaira-reports/2026-12-13/qntdn9/before-80x24.txt, /home/berk/jaira-reports/2026-12-13/qntdn9/before-120x35.txt; nachher /home/berk/jaira-reports/2026-12-13/qntdn9/after-80x24.txt, /home/berk/jaira-reports/2026-12-13/qntdn9/after-120x35.txt, nach 6x Shift+runter /home/berk/jaira-reports/2026-12-13/qntdn9/after-80x24-shiftdown6.txt. Gelernt: die Spalten sind bodyHeight hoch (Rahmen eingerechnet), nicht bodyHeight+2; eine Lane mit '+N more' ragt eine Zeile darueber hinaus (schon vorher so). Deshalb nimmt die Leiste bodyHeight und nicht lipgloss.Height der Spalten, sonst wechselt die Buchstabenzahl je nach Board. Verworfen: ein Trennstrich in Spalte 3 - er doppelt den Rahmen der ersten Lane ('││').
- **2026-12-13 23:05 · Berk** — critique 1: internal/tui/boardtabs.go renderBoardTabs: the row struct {mark, letter} plus the fill-in loop is a detour; build each row directly as its 3-cell string (blank row = three spaces) and pad the slice to height. internal/tui/view.go:302: the comment on the bar's height sits above barW, far from the bodyHeight it explains; put that half next to the renderBoardTabs call. Stehen gelassen: Leiste listet das offene Board auch wenn inaktiv (Notiz Auslegung); Kappe 8 Buchstaben ist Berks Hoechstzahl, nicht spekulativ; boardTabNames an zwei Stellen gelesen (reload, Leertaste im b-Fenster) passt zu stepBoard/openBoards, die ActiveBoards ebenso direkt lesen.
- **2026-12-13 23:06 · Berk** — critique 1 behoben: renderBoardTabs baut jede Zeile direkt als 3-Zellen-String (kein row-struct, keine Fuellschleife mehr); der Hoehen-Kommentar steht jetzt am renderBoardTabs-Aufruf in view.go.
- **2026-12-13 23:06 · Berk** — critique 2: beide Befunde aus critique 1 behoben (f9c5b4693), nichts Neues - review-summary none.
- **2026-12-13 23:07 · Berk** — hunt report: 0 findings, none on the change | boardtabs.go, boardwindow.go read whole; model.go and view.go read as the ticket's diff around the touched functions (reload, renderBoard) | rendering on a real terminal not run (TUI forbidden); instead fuzzed renderBoardTabs over 2-12 boards x heights 3-40 x every open board in a scratch test (deleted): row count equals height and the open board is always in view; heights under 3 are unreachable (bodyHeight floor in view.go:337)
- **2026-12-13 23:07 · Berk** — bughunt: done at 4645be224 - 0 findings (0 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/QNTDN9.md internal/tui/boardtabs.go internal/tui/boardtabs_test.go internal/tui/boardwindow.go internal/tui/model.go internal/tui/view.go
- **2026-12-13 23:13 · Berk** — review: done at 4645be224
- **2026-12-13 23:13 · Berk** — review: fix-now: internal/tui/boardtabs.go renderBoardTabs - bar under 10 rows (1 letter per name, e.g. 80x17) draws every longer name as a bare ⋮; keep the first letter when only one fits, test a low-height case
- **2026-12-13 23:14 · Berk** — review fix-now behoben: ein auf einen Buchstaben gekuerzter Name behaelt den Buchstaben statt ⋮ (boardtabs.go, Bedingung size[i] > 1); Testfall 'short terminal' in TestBoardTabsBar (80x17 -> d, b, d); Abzug /home/berk/jaira-reports/2026-12-13/qntdn9/after-80x17.txt.
- **2026-12-13 23:14 · Berk** — critique 3 (kleine Aenderung, 13 Zeilen seit 4645be224, zusammen mit optimize gelesen): der fix-now ist eine Bedingung plus ein Testfall in der vorhandenen Tabelle, keine einfachere Form, nichts Totes - review-summary none, review-gaps none.
- **2026-12-13 23:15 · Berk** — hunt report: 0 findings, none to place | read as a diff since 4645be224: internal/tui/boardtabs.go, internal/tui/boardtabs_test.go; the other 4 files unchanged since the first hunt | could not check: nothing
- **2026-12-13 23:15 · Berk** — bughunt: done at 327bb67fd - 0 findings (0 change, 0 pre-existing) in 6 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/QNTDN9.md internal/tui/boardtabs.go internal/tui/boardtabs_test.go internal/tui/boardwindow.go internal/tui/model.go internal/tui/view.go
- **2026-12-13 23:17 · Berk** — review: done at 327bb67fd
- **2026-12-22 19:57 · Sascha** — Sascha took this ticket over from Berk
- **2026-12-22 19:58 · Sascha** — Sascha hat nur den Namen eines fremden Projekts aus dem Kontext entfernt (das Repo ist oeffentlich). Das Ticket gehoert weiter Berk, Lane und Inhalt sind unveraendert. Vor der naechsten Aenderung einmal: jaira pull QNTDN9
