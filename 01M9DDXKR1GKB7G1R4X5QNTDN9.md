---
id: 01M9DDXKR1GKB7G1R4X5QNTDN9
title: "Die aktiven Boards stehen als Reiter senkrecht am linken Rand, das offene ausgeschrieben"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Man sieht jederzeit, auf welchem Board man ist und welche anderen aktiv sind, ohne die Kopfzeile zu lesen."
context: |-
  Folgt auf KVMG0K (Board-Fenster auf b, Shift+Pfeil wechselt Boards; Branch feat/KVMG0K-board-switch, in signoff, nicht auf master).
  Heute stehen die Projekte/Boards als Reiter oben ('1 jAIra | 2 requirementsgenie | ...'). Berk am 09.12. (Skizze): eine Leiste ganz links, senkrecht, das offene Board ausgeschrieben.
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
updated-at: 2026-12-13T23:14:21Z
updated-by: Berk
outcome-what: "Neue Leiste links in der Board-Ansicht (internal/tui/boardtabs.go): jedes aktive Board (plus das offene, falls inaktiv) senkrecht Buchstabe fuer Buchstabe, gekuerzt auf (Hoehe-4)/3 Buchstaben, hoechstens 8, Rest als ⋮; ▌ markiert das offene Board; ▲/▼ wenn nicht alle passen, das Fenster haelt das offene Board sichtbar. 3 Spalten breit, nur ab zwei Boards; renderBoard gibt den Lanes 3 Spalten weniger und verschiebt die Link-Linien-Koordinaten. Liste wird in reload() und beim Umschalten im b-Fenster gelesen, nicht pro Frame. Release-Notiz QNTDN9.md."
outcome-why: "Man soll jederzeit sehen, auf welchem Board man steht und welche anderen aktiv sind, ohne die Kopfzeile zu lesen (Berk 09.12./13.12.)."
outcome-resolves: "DoD 1,2,4,5,7 mit Tests (TestBoardTabsBar, TestBoardTabsBlockSize, TestBoardTabLettersLeaveRoomForThree); DoD 3 mit tmux-Abzuegen vorher/nachher unter jaira-reports/2026-12-13/qntdn9. Vier Kategorien: Nebenlaeufigkeit - ein anderer Schreiber an .jaira/active-boards wird beim naechsten reload gelesen; Fehlerpfad - ActiveBoards faellt bei Lesefehler auf alle Boards zurueck, nichts wird geschrieben; ungewoehnliche Eingabe - Namen sind per Regex ASCII (eine Zelle pro Buchstabe), sehr niedrige Hoehe und Overflow getestet; Berechtigungen - nichts Neues von aussen vertraut. Offen fuer eine Person: DoD 6 (seen by a person)."
review-summary: "Full review of 34b29069a..4645be224 (3 QNTDN9 commits). New internal/tui/boardtabs.go draws a 3-column bar down the left edge of the board view: one entry per active board (lane.ActiveBoards, in lane.AllBoards order) plus the open board when it is not active, each name stacked one letter per row, cut to (height-4)/3 letters (max 8) with ⋮ for the rest, the open board marked with ▌ and its highlight style. When the names do not fit, a window keeps the open board in view and ▲ / ▼ mark boards above/below. view.go renderBoard gives the lanes m.width-3 and starts the link-line card positions at x=3 when there are 2+ names; with one board nothing changes. The list is re-read on every reload (also after a board switch) and after space in the b window, which writes .jaira/active-boards first. The compact view (v) gets no bar. Tests: TestBoardTabsBar (8 cases incl. overflow, inactive open board, tall terminal, no row wider than the terminal), TestBoardTabsBlockSize (heights 1-30), TestBoardTabLettersLeaveRoomForThree. Release note core/release/notes/QNTDN9.md is one line."
round: 3
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: fix-now: internal/tui/boardtabs.go renderBoardTabs - when the bar is under 10 rows tall (boardTabLetters==1, e.g. an 80x17 terminal) every name longer than one letter is drawn as a bare ⋮, so no board name can be read (seen on the test binary at 80x17); put ⋮ in the last letter only when size[i] >= 2, and add a low-height case to TestBoardTabsBar
  note: elsewhere: internal/tui/view.go:646 - a lane showing "+N more" draws one row taller than bodyHeight, so it sticks out one row below the bar; it was there before this change (before-80x24.txt)
  note: limit: only the board view gets the bar, not the compact view (v), as the ticket note of 13.12. 22:39 decides
test-verdict: "pass: go build ./..., go vet ./internal/tui, go test -race -p 1 ./internal/tui ./core/role ./core/shipped all ok (RC=0); DoD 1,2,3,4,5,7 checked in the tree (TestBoardTab* run, release note present); DoD 6 (seen by a person) left open for Berk; normal case: binary at 4645be224 on test board, 8 active boards, 80x24 and 120x35 show the bar with ▌ and ▼/▲ (/home/berk/jaira-reports/2026-12-13/qntdn9/after-*.txt); failure path: .jaira/active-boards chmod 000 -> bar falls back to all boards, no crash (/home/berk/jaira-reports/2026-12-13/qntdn9/fail-unreadable-active-boards-80x24.txt); toggle off in b window -> bar drops the board at once (/home/berk/jaira-reports/2026-12-13/qntdn9/after-120x35-documentation-switched-off.txt); the change itself writes nothing, so no two-writer case"
hunt-verdict: "pass: bughunt done at 4645be224, 0 change, 0 pre-existing"
review-verdict: "accept: DoD 1-5 and 7 are met in the code and in tests (go test -race -p 1 ./internal/tui passes, vet and gofmt clean); DoD 6 stays open for the person; board names are ASCII-only (core/lane/boards.go:24), so the byte/rune length mix in renderBoardTabs cannot overrun; one fix-now edge for very short terminals"
review-round: 2
review-check: "1. In a terminal sized 120x35 run /home/berk/jaira-reports/testboards/run-tabs.sh (test board, no remote, own HOME)  2. Look at the left edge: names run downwards one letter per row, e.g. d e f a u l t; the open board has ▌ in front of its letters; a name longer than fits ends in ⋮  3. Press shift+down six times: ▌ moves down the bar, the header says board: <name>, and once the open board would leave the bar, ▲ appears at the top  4. Press q. Resize the terminal to 80x24 and start the script again  5. You see three lanes beside the bar, each name cut to 3 letters plus ⋮ (def⋮, bac⋮, doc⋮), and ▼ at the bottom because not all boards fit  6. Press b, move to every board except default with the arrow keys and press space on each to switch it off, then enter: the bar is gone and the lanes start at the left edge again; switch them back on the same way  7. Tick DoD 6 only if steps 2-6 look right: jaira dod QNTDN9 6 --done --proof \"seen at 120x35 and 80x24\""
review-verdict-gaps: |-
  note: edge: fix-now: internal/tui/boardtabs.go renderBoardTabs - when the bar is under 10 rows tall (boardTabLetters==1, e.g. an 80x17 terminal) every name longer than one letter is drawn as a bare ⋮, so no board name can be read (seen on the test binary at 80x17); put ⋮ in the last letter only when size[i] >= 2, and add a low-height case to TestBoardTabsBar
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
