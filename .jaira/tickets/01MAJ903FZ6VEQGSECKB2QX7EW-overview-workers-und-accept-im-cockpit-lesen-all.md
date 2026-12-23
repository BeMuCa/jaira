---
id: 01MAJ903FZ6VEQGSECKB2QX7EW
title: "Overview, Workers und Accept im Cockpit lesen alle Boards des Repos, nicht nur das Standard-Board"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer in einem Repo mit mehreren Boards arbeitet, sieht im Overview und unter Workers die Tickets aller Boards, und Accept uebersieht kein offenes Ticket, das auf einem anderen Board liegt."
context: |-
  In einem Repo mit mehreren Boards fehlen im Cockpit die Tickets der anderen Boards: im Overview, im Reiter Workers und bei der Pruefung nach Accept.
  Gemeldet von einer Person am 2026-12-23; im Code von master (48995fd68) nachgelesen, nicht nachgestellt.
  Stellen in core/mod/builtin/jaira-cockpit/hooks/register.tsx, jede ruft jaira ohne --board auf:
  - openOverview: lanes, list und next --all
  - readWorkers: lanes und list
  - prAfterAccept: list fuer pendingOf, also welche Tickets des Branches noch nicht fertig sind
  Das Band oben macht es schon richtig: refreshBoard liest 'jaira boards --json' und danach jedes weitere Board mit --board (otherBoardsOf in board.ts). afterAccept liest next ebenfalls je Board.
  Jedes Board hat eigene Lanes, ein Ticket darf also nur gegen die Lanes seines Boards gelesen werden.
  Dieses Repo hat nur ein Board, darum faellt es hier nicht auf.
definition-of-done: "Overview zeigt die Tickets aller Boards des Repos in jedem seiner Abschnitte, jedes gegen die Lanes seines eigenen Boards gelesen"
tags:
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T20:20:33Z
updated-at: 2026-12-23T20:35:46Z
updated-by: Sascha
claimed-by: NX2CFP-3640547
claimed-at: 2026-12-23T20:21:07Z
---

# Overview, Workers und Accept im Cockpit lesen alle Boards des Repos, nicht nur das Standard-Board

## Definition of Done

- [x] Overview zeigt die Tickets aller Boards des Repos in jedem seiner Abschnitte, jedes gegen die Lanes seines eigenen Boards gelesen
  proof: overviewOf in core/mod/builtin/jaira-cockpit/hooks/overview.ts; board.test.ts 'a repository with several boards' > every section holds the tickets of all of them
- [x] Der Reiter Workers zeigt die Worker an Tickets aller Boards
  proof: workersOf in core/mod/builtin/jaira-cockpit/hooks/overview.ts; board.test.ts 'a repository with several boards' > the Workers tab and /cockpit workers name the agents on every board
- [x] Accept nennt ein noch offenes Ticket des Branches auch dann, wenn es auf einem anderen Board liegt
  proof: pendingOf in core/mod/builtin/jaira-cockpit/hooks/board.ts; board.test.ts 'a repository with several boards' > Accept names a ticket of the branch still open on another board
- [x] Bei einem Ticket, das nicht auf dem Standard-Board liegt, steht der Name seines Boards; in einem Repo mit nur einem Board sieht alles aus wie bisher
  proof: withBoard in core/mod/builtin/jaira-cockpit/hooks/board.ts; die alten Overview-Tests mit einem Board laufen unveraendert gruen
- [x] Laesst sich ein Board nicht lesen, bleiben die anderen sichtbar, und das Overview nennt das fehlende
  proof: board.test.ts 'a repository with several boards' > a board that cannot be read is named, the others stay (4 Faelle)
- [x] Alle Stellen benutzen denselben Weg, die Boards zu lesen, wie das Band; kein zweiter daneben
  proof: readBoards in core/mod/builtin/jaira-cockpit/hooks/register.tsx, benutzt von refreshBoard, decideStep, openOverview, readWorkers, workers
- [x] Release-Note unter core/release/notes/<ID>.md
  proof: core/release/notes/2QX7EW.md
- [x] Eingabeklassen: ein Board, mehrere, eines unlesbar, Standard-Board unlesbar, 'jaira boards' scheitert, jaira ohne den Befehl boards, gleicher Lane-Name auf zwei Boards, Board mit anderer End-Lane als done
  proof: board.test.ts 'a repository with several boards': 13 Tests, dazu 'what holds a pull request, by each board's own lanes'
- [x] Regel fuer Accept: lieber keinen Pull Request oeffnen und das unlesbare Board nennen als ein offenes Ticket uebersehen; nur wenn ein im Branch genanntes Ticket auf keinem lesbaren Board liegt
  proof: decideStep in core/mod/builtin/jaira-cockpit/hooks/register.tsx; board.test.ts 'a repository with several boards' > Accept with a board unread (2 Faelle)
- [ ] seen by a person: im Overview eines Repos mit zwei Boards steht der Board-Name hinter der Lane, in Queue, Log und Workers, und nichts bricht unschoen um

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] readBoards in register.tsx: ein Weg fuer Lanes, Liste und auf Wunsch next jedes Boards, mit den fehlenden; Band darauf umstellen
- [x] overviewOf und workersOf ueber mehrere Boards, Board-Name an Zeile und Worker, fehlende Boards im Overview
- [x] Accept: pendingOf je Board gegen dessen End-Lane, heldInSignoff gegen die Lanes des eigenen Boards
- [x] Geschwister: /cockpit workers liest auch alle Boards
- [x] Tests ueber die Eingabeklassen, Release-Note, shipped-history
- [x] Echtes Zwei-Board-Repo im Scratchpad gegen die jaira-Ausgaben pruefen

## Progress
- **2026-12-23 20:20 · Sascha** — teamlead 2026-12-23: der Branch geht von upstream/master ab (48995fd68). Klein halten: findet die Jagd immer neue Faelle derselben Regel, die Regel verkleinern. Mehrere Boards nur in einem Wegwerf-Repo im eigenen Scratchpad nachstellen, mit eigenem JAIRA_HOME; keine Namen anderer Projekte in Ticket, Commit oder Test. Die Jagd laeuft nach dem letzten Code-Commit. Als letzter Schritt vor signoff: git fetch upstream, upstream/master hineinnehmen, scripts/shipped-history.sh --write, normal pushen. Go-Tests mit nice -n 19 und GOMAXPROCS=4 go test -p 2 unter flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock.
- **2026-12-23 20:21 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 20:25 · Sascha** — decision (worker): Board-Name steht als 'lane (board)' in Overview, Workers und Accept; das Band selbst bleibt unveraendert, der Kontext nennt es schon richtig. Accept misst jedes Ticket an der End-Lane seines eigenen Boards, wie 'jaira roles pr-gate' (lanesReached in internal/cli/roles.go). Keine offene Frage an eine Person.
- **2026-12-23 20:35 · Sascha** — Echtes Repo mit zwei Boards im Scratchpad: overviewOf liest die echten jaira-Ausgaben richtig. Gefunden: jaira --json meldet Fehler als JSON, darum errorOf in board.ts (auch prsOf benutzt es jetzt). Eine kaputte Lane-Datei laesst jaira nicht scheitern, das Board bleibt dann lesbar. Vier Kategorien geprueft: Gleichzeitigkeit (readWorkers und openOverview schreiben getrennte Atome), Fehlerwege (je Board, boards-Befehl), ungewoehnliche Eingaben (null-Listen, fremde End-Lane), Rechte (nichts Neues von aussen).
