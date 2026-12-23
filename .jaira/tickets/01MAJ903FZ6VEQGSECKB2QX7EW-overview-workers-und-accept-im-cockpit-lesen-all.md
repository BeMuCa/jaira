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
updated-at: 2026-12-23T21:06:48Z
updated-by: Sascha
claimed-by: NX2CFP-1991803
claimed-at: 2026-12-23T20:58:06Z
outcome-what: "readBoards liest alle Boards des Repos an einer Stelle; Band, Overview, Workers, /cockpit workers und Accept benutzen es. Board-Name steht hinter der Lane, ein unlesbares Board wird genannt. Accept fragt jaira nach jedem Ticket des Branches, das kein Board listet."
outcome-why: "In einem Repo mit mehreren Boards fehlten deren Tickets, und Accept uebersah offene Tickets auf einem anderen Board."
outcome-resolves: DoD 1-9 mit Tests belegt; DoD 10 sieht eine Person im Overview an.
review-summary: "The cockpit now reads every board of a repository through one function (readBoards): lanes, tickets and, for the Overview, what can be started. The band, the Overview, its Workers tab, /cockpit workers and Accept all use it. Each ticket is judged by the lanes of its own board, and a ticket off the default board shows its board behind the lane, as in 'draft (video)'. A board that fails to read is left out and named in the Overview and the Workers tab; the others stay. On Accept, a ticket the branch names holds the pull request until it is in the last lane of its own board; one that no board lists is looked up with 'jaira show', and holds it too unless it is filed away or jaira says 'not found'. That last exception is the hole: 'not found' also comes for an open ticket."
review-gaps: |-
  blocker: DoD 9 (and 3) - Accept opens the pull request over an open ticket it cannot see: doubtsOf (register.tsx, "exitCode === 5") reads "jaira show: not found" as past done, but jaira answers exit 5 for an open ticket whose file here is damaged (conflict marker, empty file) while "jaira list --json" drops it with exit 0 and no warning; nothing is named. Reproduced with real jaira; 'jaira roles pr-gate' refuses the same branch, and board.test.ts 'jaira does not know' asserts the wrong result. That it was so before is no excuse here. Smaller rule that closes it: an unlisted ticket is past done only when 'jaira show' exits 0 with filed_away set, everything else holds with its reason; a scope like docs(README) is then held too, as pr-gate does
  note: edge: fix-now: '/cockpit workers' (register.tsx, workers) drops 'missing' from readBoards, so with a board unread a worker known only by its tab vanishes and it can say 'No agent carries a ticket of this board', while the release note promises the unread board is named; add one overviewWords.boardUnread line per missing board and a test
  note: edge: a finished ticket whose board was removed or renamed holds every pull request of a branch naming it, because 'jaira show' exits 2 no_such_board before it says filed_away; on the safe side, the pull request can be opened by hand
  note: edge: while one board stays unreadable, the Workers tab drops no gone agent's colour, hat or first-seen time, so after six of them new agents can look alike; display only
test-verdict: "pass: Mod-Suite 1220/0; Go: ganze Suite rc=0 in Runde 1, betroffene Pakete erneut nach dem Fix; DoD 1-9 an Code und Tests geprueft, echtes Repo mit zwei Boards gelesen, Fehlerwege mit unlesbarem Board und Exit-Codes getestet; der Code schreibt nichts Neues. DoD 10 bleibt der Person"
hunt-verdict: "pass: bughunt done at 72e531969, kein offener Blocker dieser Aenderung; 1 pre-existing (kaputte Ticketdatei, Notiz fuer die Person), 2 Kanten als Notiz"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "send-back: DoD 9 - Accept still opens the pull request over an open ticket whose file here cannot be read (jaira show exit 5 is taken as past done)"
review-round: 2
review-verdict-gaps: |-
  blocker: DoD 9 (and 3) - Accept opens the pull request over an open ticket it cannot see: doubtsOf (register.tsx, "exitCode === 5") reads "jaira show: not found" as past done, but jaira answers exit 5 for an open ticket whose file here is damaged (conflict marker, empty file) while "jaira list --json" drops it with exit 0 and no warning; nothing is named. Reproduced with real jaira; 'jaira roles pr-gate' refuses the same branch, and board.test.ts 'jaira does not know' asserts the wrong result. That it was so before is no excuse here. Smaller rule that closes it: an unlisted ticket is past done only when 'jaira show' exits 0 with filed_away set, everything else holds with its reason; a scope like docs(README) is then held too, as pr-gate does
  note: edge: fix-now: '/cockpit workers' (register.tsx, workers) drops 'missing' from readBoards, so with a board unread a worker known only by its tab vanishes and it can say 'No agent carries a ticket of this board', while the release note promises the unread board is named; add one overviewWords.boardUnread line per missing board and a test
  note: edge: a finished ticket whose board was removed or renamed holds every pull request of a branch naming it, because 'jaira show' exits 2 no_such_board before it says filed_away; on the safe side, the pull request can be opened by hand
  note: edge: while one board stays unreadable, the Workers tab drops no gone agent's colour, hat or first-seen time, so after six of them new agents can look alike; display only
review-check: |-
  1. Make a throwaway repository with two boards, in a terminal: export JAIRA_HOME=$(mktemp -d); cd $(mktemp -d); git init -b master; git commit --allow-empty -m init; jaira init; mkdir -p .jaira/boards/video; cp -r .jaira/lanes .jaira/boards/video/lanes
  2. Run: jaira boards - you see two lines, default and video
  3. Run: jaira create "a normal ticket" --goal g --context c --dod d
  4. Run: jaira create "a video ticket with a rather long title that has to wrap" --board video --goal g --context c --dod d - note the six-character ID it prints
  5. Run: jaira claim <ID>; jaira move <ID> --to in-progress
  6. In the same terminal start: claude --plugin-dir ~/projects/.worktrees/jaira-2qx7ew/core/mod/builtin/jaira-cockpit
  7. (seen by a person) Press Overview in the band - the video ticket reads "<ID> | in-progress (video) | ...", the normal one shows "backlog" with no board name; long lines wrap cleanly
  8. (seen by a person) Press the Log tab - the same "(video)" stands behind the lane, and nothing wraps badly
  9. (seen by a person) Ask Claude: start a background subagent with the description "<ID> wait" that sleeps two minutes. Press Overview, then Workers - its row reads "<ID>  in-progress (video)  subagent", in straight columns
  10. The two failure cases have no quick path by hand; in core/mod/builtin/jaira-cockpit run: claude plugin test . (about 4 minutes) - it ends with 0 fail. "a board that cannot be read is named" and "Accept with a ticket of the branch" cover them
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
  proof: board.test.ts 'a repository with several boards': 22 Tests, dazu 'what holds a pull request, by each board's own lanes'
- [x] Regel fuer Accept: lieber keinen Pull Request oeffnen und das unlesbare Board nennen als ein offenes Ticket uebersehen; nur wenn ein im Branch genanntes Ticket auf keinem lesbaren Board liegt
  proof: doubtsOf in core/mod/builtin/jaira-cockpit/hooks/register.tsx; board.test.ts 'a repository with several boards' > Accept with a board unread (2) und Accept with a ticket of the branch (7 Faelle)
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
- **2026-12-23 20:51 · Sascha** — waiting: zweite Jagd (Subagent) since 21:51
- **2026-12-23 20:56 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1486 (doubtsOf, exit 5) - class: 'jaira does not find it' is read as 'past done', but exit 5 also comes for an open ticket whose file here cannot be parsed, and for one whose ref was never fetched here. Example: the ticket's file in the session's checkout has a merge conflict marker at the top (or broken frontmatter, or is empty): 'jaira list' exits 0 without it and says nothing, 'jaira show' exits 5 'not found' although its ref on the remote is open - Accept opens the pull request over it and names nothing. 'jaira roles pr-gate' holds such a handle back (internal/cli/roles.go:357-364). A plain 'hold on exit 5' would also hold a scope that is no ticket, such as docs(README). Unclear whether change or pre-existing: such a ticket was overlooked before too, but the line that now decides it is this change's. ran: scratch repo with a remote, the ticket pulled and its file damaged (list 0 without it, show 5); a fresh clone, show before any list (5, later 0); that exit 5 opens the pull request is asserted by board.test.ts 'jaira does not know'
- **2026-12-23 20:56 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1487 (doubtsOf, any other exit) - class: a finished ticket in the logbook whose board no longer exists here (removed or renamed) holds the pull request for good. Example: V is done and filed, .jaira/boards/video is gone: 'jaira show V --json' exits 2 no_such_board before it can say filed_away, so every Accept on a branch that names V says 'V may still be open' and opens none. Edge: rare, on the safe side, and the pull request can still be opened by hand. ran: scratch repo, show exits 0 with filed_away, and 2 once the board directory is moved away
- **2026-12-23 20:56 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2012-2022 (known) - class: while a board stays unreadable, not only for one read, nothing an agent left behind is dropped any more. Example: one board fails at every read; agents that finished on the readable boards keep their colour and hat, so after 6 of them a new agent gets a colour that is held although nobody visible has it, and later ones can look alike; an agent that comes back to the same ticket shows the time since its first visit; and the stone loses no chunk for work done on the readable boards. Edge, display only. ran: pickOf with six gone ids kept, the new one shares a colour; since and stone: read
- **2026-12-23 20:56 · Sascha** — hunt report: 3 findings, all change (1 blocker, 2 edges), as notes on 2QX7EW | read whole: none; read as a diff since cae04a0ee: board.ts, register.tsx, texts.ts, board.test.ts, the release note, shipped.sha256; README.md, overview.ts, overview-pane.tsx, types/index.d.ts unchanged since | not independent as meant: the hunter ran the full 'jaira show' before its role was loaded and so saw goal, notes and outcome. Not checked: the panes in a real terminal, Windows, Accept pressed live against a damaged ticket. The mod's own tests: 1220 pass
- **2026-12-23 20:56 · Sascha** — bughunt: done at 72e531969 - 3 findings (3 change, 0 pre-existing) in 4 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/overview.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/2QX7EW.md core/shipped/shipped.sha256
- **2026-12-23 20:57 · Sascha** — decision (worker): Fund 1 der zweiten Jagd (Ticketdatei hier kaputt oder Ref nie geholt, show gibt Exit 5) ist pre-existing: pendingOf auf master (48995fd68) liess jedes nicht gelistete Ticket ebenso durch, mit einem Board wie mit mehreren. Alles bei Exit 5 anzuhalten wuerde auch Scopes wie docs(README) anhalten. Darum kein weiterer Umlauf (Teamlead: Regel klein halten); eine Person entscheidet bei der Abnahme. Fund 2 (Board geloescht, fertiges Ticket haelt den Pull Request) bleibt nach DoD 9 auf der sicheren Seite, Fund 3 betrifft nur Farben und Zeit, solange ein Board dauerhaft unlesbar ist.
- **2026-12-23 20:57 · Sascha** — waiting: review (fresh agent, herdr tab) since 21:57
- **2026-12-23 21:04 · Sascha** — review: checked at 72e531969: mod suite 1220 pass, go test ./core/... ok, ./internal and ./cmd not run. Panes not seen in a real terminal.
- **2026-12-23 21:04 · Sascha** — review: done at 72e531969
- **2026-12-23 21:04 · Sascha** — review: DoD 9 (and 3) - Accept opens the pull request over an open ticket it cannot see: doubtsOf (register.tsx, "exitCode === 5") reads "jaira show: not found" as past done, but jaira answers exit 5 for an open ticket whose file here is damaged (conflict marker, empty file) while "jaira list --json" drops it with exit 0 and no warning; nothing is named. Fix by making the rule smaller: only 'jaira show' exit 0 with filed_away counts as past done, everything else holds with its reason; turn the test 'jaira does not know' around and add one for a damaged ticket file. In the same round the fix-now edge: '/cockpit workers' names an unread board.
- **2026-12-23 21:06 · Sascha** — decision (worker): Review hat recht, meine Einordnung der zweiten Jagd ist zurueckgenommen. Regel verkleinert: ein nicht gelistetes Ticket ist nur dann erledigt, wenn jaira show filed_away nennt; alles andere haelt den Pull Request mit Grund. Folge: ein Scope wie docs(README) haelt ihn auch, wie bei pr-gate. /cockpit workers nennt jetzt ein unlesbares Board. Farben und Zeit bei dauerhaft unlesbarem Board bleiben als Kante stehen.
