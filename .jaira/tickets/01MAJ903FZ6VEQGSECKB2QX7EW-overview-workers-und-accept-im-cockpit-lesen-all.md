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
updated-at: 2026-12-23T20:51:12Z
updated-by: Sascha
claimed-by: NX2CFP-3640547
claimed-at: 2026-12-23T20:21:07Z
outcome-what: "readBoards liest alle Boards des Repos an einer Stelle; Band, Overview, Workers, /cockpit workers und Accept benutzen es. Board-Name steht hinter der Lane, ein unlesbares Board wird genannt."
outcome-why: "In einem Repo mit mehreren Boards fehlten deren Tickets, und Accept uebersah offene Tickets auf einem anderen Board."
outcome-resolves: DoD 1-9 mit Tests belegt; DoD 10 sieht eine Person im Overview an.
review-summary: none
review-gaps: none
test-verdict: "pass: go test core internal scripts rc=0 (38 Pakete), Mod-Suite 1214/0, echtes Zwei-Board-Repo gelesen"
hunt-verdict: "fail: jaira ohne boards-Befehl falsch erkannt; Ticket auf einem Board, das dieser Checkout nicht hat, haelt den Pull Request nicht auf"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
  proof: board.test.ts 'a repository with several boards': 19 Tests, dazu 'what holds a pull request, by each board's own lanes'
- [x] Regel fuer Accept: lieber keinen Pull Request oeffnen und das unlesbare Board nennen als ein offenes Ticket uebersehen; nur wenn ein im Branch genanntes Ticket auf keinem lesbaren Board liegt
  proof: doubtsOf in core/mod/builtin/jaira-cockpit/hooks/register.tsx; board.test.ts 'a repository with several boards' > Accept with a board unread (2) und Accept with a ticket of the branch (5 Faelle)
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
- **2026-12-23 20:36 · Sascha** — critique+optimize: Diff gelesen, nichts zu aendern. afterAccept liest next weiter je Board aus lastLook, das selbst aus readBoards kommt; das ist kein zweiter Weg.
- **2026-12-23 20:36 · Sascha** — waiting: bug hunt (Subagent), Go-Suite (flock) und ganze Mod-Suite since 21:36
- **2026-12-23 20:45 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:742 - class: a jaira without the command boards (every release from MIN_JAIRA 0.3.7 up to 0.5.2) is taken for one whose boards could not be read, because readBoards looks for 'unknown command' and those builds never print it: they answer 'jaira takes no arguments, received 1' (exit 2, reason usage). Example: one board, jaira 0.5.2: the Overview and Workers always show 'Other boards could not be read: jaira boards: jaira takes no arguments ...', and Accept opens no pull request as soon as the branch names a ticket already filed in the logbook ('may still be open'); before this change it opened one. The test case 'a jaira that knows no boards has one' is green only because its mock prints an 'unknown command' text no such build prints. ran: v0.3.7 and v0.5.2 built from their tags, 'boards --json' in a scratch repo; and that real answer put into board.test.ts in a scratch copy (both the Overview and the Accept test fail)
- **2026-12-23 20:45 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1506 (pendingOf, board.ts:933) - class: a ticket the branch names that sits on a board this checkout does not have is counted as filed away, so Accept opens the pull request over it. readBoards knows only the boards under .jaira/boards/ of the checkout the session runs in, and nothing lands in missing for any other; 'unknown' is then ignored. Example: the branch adds .jaira/boards/video/ and carries MG677R (default) and V1V1V1 (video, draft); Accept on MG677R from the main checkout starts the pr lane, V1V1V1 is never named. jaira does tell it apart: 'jaira show V1V1V1 --json' exits 2, reason no_such_board. Unclear whether change or pre-existing: the result was the same before, but the deciding lines are this change's. ran: scratch repo with the board directory moved away (jaira boards and list exit 0 and do not mention the ticket, show exits 2), and a scratch test in a copy of board.test.ts (spawn.sh pr is started)
- **2026-12-23 20:45 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1985-2002 - class: a board missing from one read of the Workers tab is treated as if its agents had gone; only a read with no board at all keeps what was known. Example: two boards, one 'jaira list --board video' runs into its 15 s limit: at that read the stone drops a chunk though no work was done, and at the next good read every video agent's time seen starts again at '<1m' and it may get another colour and hat. Edge, for the display only. read: workersSinceAtom, pickOf and stoneOf are fed from the boards that were read; the early return is for boards.length === 0 alone
- **2026-12-23 20:45 · Sascha** — hunt report: 3 findings, all change (2 blockers, 1 edge), as notes on 2QX7EW | read whole: hooks/board.ts, overview.ts, overview-pane.tsx, register.tsx; read as a diff only: README.md, texts.ts, types/index.d.ts, the release note; board.test.ts only around the several-boards tests; shipped.sha256 not read | not independent as meant: the hunter ran the full 'jaira show' before reading its role and so saw the ticket's goal, notes and outcome. Not checked: the panes in a real terminal, Windows. The mod's own tests: 1214 pass, only the 3 scratch tests of the hunt fail
- **2026-12-23 20:46 · Sascha** — bughunt: done at cae04a0ee - 3 findings (3 change, 0 pre-existing) in 4 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/overview.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/2QX7EW.md core/shipped/shipped.sha256
- **2026-12-23 20:51 · Sascha** — Blocker der Jagd behoben an der Ursache: ein Ticket, das kein Board listet, wird bei jaira selbst nachgefragt (doubtsOf: show, Exit 5 oder filed_away = erledigt, sonst haelt es den Pull Request). 'boards' unbekannt = Exit 2 mit reason usage, so antworten die echten alten Versionen. Kante auch behoben: ein fehlendes Board loescht im Workers-Reiter weder Zeit noch Farbe und wirft keinen Brocken. Beide Waechter per Mutation geprueft.
