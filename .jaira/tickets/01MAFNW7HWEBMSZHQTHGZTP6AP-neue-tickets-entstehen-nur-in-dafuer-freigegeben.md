---
id: 01MAFNW7HWEBMSZHQTHGZTP6AP
title: "Neue Tickets entstehen nur in dafuer freigegebenen Lanes, und der Teamlead weiss, in welche"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Ticket kann nur in Lanes angelegt werden, die das Board dafuer freigibt (Standard: ideas und backlog), dort aber immer. Kommt eine Idee, denkt der Teamlead sie sofort durch und schlaegt vor, welche Tickets er wo anlegen wuerde; angelegt wird nach dem Ja des Menschen."
context: |-
  Was falsch ist: 'jaira create --lane done "Titel"' legt ein Ticket direkt in done an, nur mit einem Titel. Kein Ziel, keine Definition of Done, kein Review, keine Abnahme durch einen Menschen. In review, signoff und in-progress geht es genauso. Ausprobiert am 22.12.2026 mit jaira 0.6.13 auf einer Kopie des Boards.
  Warum das schadet: jede Lane prueft beim Hineinziehen etwas. Wer das Ticket gleich in der Lane anlegt, umgeht alle Pruefungen, auch die Regel, dass ein Agent nichts abnehmen darf.
  Ausloeser: im Web-Board aus PR #290 (22.12.2026 ohne Merge geschlossen) hatte jede Lane ausser done einen Plus-Knopf, und die Web-API nahm sogar done an. Die Ursache liegt nicht im Web: internal/cli/tickets.go, Flag --lane, nimmt jede vorhandene Lane.
  Das Zweite: es steht nirgends, wann ein Ticket nach ideas und wann nach backlog gehoert. Der Teamlead legt darum viele kleine Backlog-Tickets an. Alex moechte eher grosse Tickets in ideas; zerlegt wird erst, wenn die Arbeit ansteht.
  Vorschlag fuer die Kriterien: ideas, wenn noch eine Frage offen ist, die Loesung nicht feststeht oder es mehrere Arbeitsschritte mit eigenem Ergebnis sind. backlog, wenn Ziel und Definition of Done feststehen und ein Worker sofort anfangen koennte. Ein Fund zu laufender Arbeit kommt auf das vorhandene Ticket und wird kein neues.
  Achtung: E06PWN (Teamlead schneidet eine grosse Aufgabe in mehrere kleine Tickets) will das Gegenteil, D7K1Q4 (Interview vor dem Anlegen) passt dazu. Beide vor dem Bau lesen und abstimmen.
definition-of-done: "jaira create --lane <lane> legt nur in freigegebenen Lanes an; jede andere wird abgelehnt, nichts wird geschrieben, und die Meldung nennt die erlaubten Lanes; Test"
tags:
  - cli
  - gates
  - lanes
  - roles
blocked-by: []
related: []
commits: []
created-at: 2026-12-22T20:07:55Z
updated-at: 2026-12-23T17:28:03Z
updated-by: Sascha
claimed-by: NX2CFP-2674563
claimed-at: 2026-12-23T17:21:25Z
outcome-what: "Neue Tickets entstehen nur in Lanes, die das Board dafuer freigibt (Datei new-tickets, Taste S); jaira-teamlead schlaegt erst Tickets vor und legt nach dem Ja an."
outcome-why: "create --lane done legte ein Ticket an allen Pruefungen vorbei an, und nirgends stand, was nach ideas und was in den Backlog gehoert."
outcome-resolves: "Eine Regel in core/gate, durch die create, sync-tasks und das Terminal-Board anlegen; Vorgabe ideas (context) und backlog; fuenf Kriterien fuer den Schnitt im Teamlead-Text."
review-summary: "Ein neues Ticket geht jetzt immer durch eine einzige Pruefung (gate.Create), egal ob es von der Kommandozeile, vom Terminal-Board oder von sync-tasks kommt. Das Board sagt in der Datei new-tickets neben seinen Lanes, welche Lanes neue Tickets annehmen und ob Ziel, Kontext oder Assignee dabei Pflicht sind; ohne Datei sind es ideas (mit Kontext) und backlog, sonst die erste Lane. Jede andere Lane lehnt ab, nennt die erlaubten und schreibt nichts; ein --force gibt es dafuer nicht. Unter S, New tickets stellt ein Mensch das um. Verlangt die Lane mehr als einen Titel, oeffnet n den Editor auf einem Entwurf. jaira-teamlead schlaegt bei einer neuen Idee erst Tickets vor, nach fuenf Kriterien, und legt sie nach dem Ja an; jaira-role-brainstorm nennt dieselben Groessen."
round: 4
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: fix-now: internal/tui/followup.go:87 (saveFollowUp), Klasse: Fehler, nachdem die Datei schon geschrieben ist - meldet gate.Create ErrNotRecorded, oder scheitern SetReady, reload oder Load, fuehrt die Meldung zurueck in den Entwurf; Titel aendern und nochmal speichern ergibt zwei Dateien mit derselben ID (nachgestellt: 6, 7, 8 Dateien). Fix: sobald das Ticket geschrieben ist, den Entwurf vor der Meldung aufgeben, sodass sie zum Board fuehrt; Test mit einem Recorder, der einmal scheitert
  note: edge: fix-now: core/lane/order.go:396 (Remove), Klasse: Schreiben aus einem alten Stand - die Regel kommt aus dem frueher geladenen Set, nicht aus der Datei; eine inzwischen geaenderte Pflichtangabe oder geoeffnete Lane geht still verloren. Fix: vor dem Speichern neu laden, wie change() in internal/tui/newtickets.go; Test
  note: edge: fix-now: internal/cli/lanes.go:177, Klasse: Ablehnung am Text erkannt - lanes remove auf der letzten offenen, leeren Lane meldet unter --json reason lane_occupied, obwohl kein Ticket darin liegt (nachgestellt, exit 3). Fix: eigener reason fuer diesen Fall; Test
  note: limit: sync-tasks spiegelt eine Aufgabe ohne Beschreibung nicht, wenn die Lane Kontext oder Ziel verlangt; sie wird bei jedem Lauf als Not mirrored genannt, so steht es in der Release-Note
  note: limit: speichern zwei Personen die Regel im selben Augenblick, gewinnt die letzte; die Datei hat keine Sperre
test-verdict: "pass: go test -race ./... RC=0 (38 Pakete), vet, Windows-Build und shipped-history --check gruen; DoD 1-9 im Baum geprueft, 10 bleibt fuer die Person; auf Scratch-Boards: done/signoff abgelehnt (3, nichts geschrieben), ideas ohne context abgelehnt, mit context angelegt, benanntes Board nimmt die erste Lane; schreibgeschuetztes tickets/ endet mit 1 ohne Rest; zwei parallele create landen beide"
hunt-verdict: "pass: bughunt done at ce8a7c69d, 4 change (alle edge, kein Blocker, als Notizen fuer die Person), 0 pre-existing"
review-verdict: "accept: DoD 1-9 am Code und mit der gebauten Binary geprueft, go vet und go test ./core/... ./internal/... gruen, kein Blocker; drei kleine Raender gehen als fix-now zurueck; DoD 10 bleibt fuer den Menschen offen"
review-round: 3
review-verdict-gaps: |-
  note: edge: fix-now: internal/tui/followup.go:87 (saveFollowUp), Klasse: Fehler, nachdem die Datei schon geschrieben ist - meldet gate.Create ErrNotRecorded, oder scheitern SetReady, reload oder Load, fuehrt die Meldung zurueck in den Entwurf; Titel aendern und nochmal speichern ergibt zwei Dateien mit derselben ID (nachgestellt: 6, 7, 8 Dateien). Fix: sobald das Ticket geschrieben ist, den Entwurf vor der Meldung aufgeben, sodass sie zum Board fuehrt; Test mit einem Recorder, der einmal scheitert
  note: edge: fix-now: core/lane/order.go:396 (Remove), Klasse: Schreiben aus einem alten Stand - die Regel kommt aus dem frueher geladenen Set, nicht aus der Datei; eine inzwischen geaenderte Pflichtangabe oder geoeffnete Lane geht still verloren. Fix: vor dem Speichern neu laden, wie change() in internal/tui/newtickets.go; Test
  note: edge: fix-now: internal/cli/lanes.go:177, Klasse: Ablehnung am Text erkannt - lanes remove auf der letzten offenen, leeren Lane meldet unter --json reason lane_occupied, obwohl kein Ticket darin liegt (nachgestellt, exit 3). Fix: eigener reason fuer diesen Fall; Test
  note: limit: sync-tasks spiegelt eine Aufgabe ohne Beschreibung nicht, wenn die Lane Kontext oder Ziel verlangt; sie wird bei jedem Lauf als Not mirrored genannt, so steht es in der Release-Note
  note: limit: speichern zwei Personen die Regel im selben Augenblick, gewinnt die letzte; die Datei hat keine Sperre
review-check: |-
  1. Im Worktree dieses Branches: go build -o /tmp/jz ./cmd/jaira
  2. Probe-Board anlegen: git init /tmp/zt && (cd /tmp/zt && /tmp/jz init) && cp .jaira/lanes/* /tmp/zt/.jaira/lanes/ ; eine Meldung "omitting directory corrections" ist harmlos
  3. cd /tmp/zt
  4. /tmp/jz create Probe --lane done -> abgelehnt, die Meldung nennt ideas und backlog, "Nothing was written"
  5. /tmp/jz create Idee --lane ideas -> abgelehnt, die Meldung nennt --context
  6. /tmp/jz create Idee --lane ideas --context "was waere wenn" -> "Created ..."
  7. /tmp/jz starten, das Board zt oeffnen, S druecken, mit j bis "New tickets", enter
  8. (seen by a person, DoD 10) Jede Lane steht in einer Zeile: [x] nimmt neue Tickets, [ ] nicht. Neben ideas steht "needs title, context", neben backlog "needs title". Ist das gut lesbar?
  9. Auf Backlog g druecken -> sofort "needs title, goal". Auf Todo enter -> sofort [x]
  10. Zweimal esc, dann n, einen Titel tippen, enter -> der Editor oeffnet sich, weil das Ziel fehlt. ctrl+s ohne Ziel -> Meldung "needs goal", esc fuehrt zurueck in den Entwurf
  11. Aufraeumen: rm -rf /tmp/zt /tmp/jz
---

# Neue Tickets entstehen nur in dafuer freigegebenen Lanes, und der Teamlead weiss, in welche

## Definition of Done

- [x] jaira create --lane <lane> legt nur in freigegebenen Lanes an; jede andere wird abgelehnt, nichts wird geschrieben, und die Meldung nennt die erlaubten Lanes; Test
  proof: internal/cli/createlane_test.go TestCreateRefusesALaneThatTakesNoNewTickets
- [x] In ideas reicht eine Beschreibung der Idee: Ziel, Definition of Done und Assignee sind dort nicht noetig, weil die Idee noch nicht reif ist; wer sie schon hat, darf sie angeben, und sie bleiben erhalten; Test (Entscheidung Alex 22.12.2026)
  proof: internal/cli/createlane_test.go TestCreateAnIdea
- [x] In den Einstellungen des Boards (Taste S) und in seinen Dateien steht je Lane, ob dort Tickets angelegt werden duerfen und was dabei Pflicht ist; ohne Angabe: ideas (nur Beschreibung) und backlog, auf einem Board ohne diese Lanes die Standard-Lane; Test (Entscheidung Alex 22.12.2026)
  proof: core/lane/newtickets_test.go TestNewTicketLanes, TestSaveNewTicketsKeepsOtherLines; internal/tui/newtickets_test.go TestSettingsNewTickets
- [x] Die Regel sitzt an einer Stelle im Kern, sodass CLI, Terminal-Board und ein spaeteres Web-Board dieselbe benutzen; --force hebt sie fuer Agenten nicht auf; Test
  proof: core/gate/create.go Create; core/gate/create_test.go TestOnlyCreateReachesTheStore, TestCheckNew; create kennt kein --force: TestCreateRefusesALaneThatTakesNoNewTickets
- [x] jaira-teamlead sagt: eine neue Idee sofort durchdenken und dem Menschen vorschlagen, welche Tickets entstehen (Titel, Lane, grobe Groesse, ein Satz warum so geschnitten); angelegt wird erst nach seinem Ja. Was noch unklar ist, wird ein Ticket in ideas; was klar ist, kommt in den Backlog (Entscheidung Alex 22.12.2026)
  proof: core/role/builtin/jaira-teamlead/SKILL.md, Abschnitt 'A new idea: think it through, propose the tickets, create after the yes'
- [x] Der Vorschlag richtet sich nach der Groessenregel aus E06PWN; beide Texte widersprechen sich nicht
  proof: jaira-teamlead und jaira-role-brainstorm ('Splitting') nennen dieselben Zahlen wie der Vorschlag auf E06PWN: 800 Zeilen, 8 DoD-Punkte, 300 Zeilen
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/ZTP6AP.md
- [x] jaira-teamlead nennt die fuenf Kriterien, nach denen es einen Schnitt vorschlaegt, in dieser Reihenfolge: 1. jedes Stueck hat ein eigenes, fuer den Benutzer sichtbares Ergebnis; 2. fuer jedes Stueck laesst sich eine Definition of Done schreiben, sonst kommt es nach ideas; 3. Groesse: ab etwa 800 Zeilen oder 8 DoD-Punkten schneiden, Stuecke unter 300 Zeilen zusammenlegen, wenn sie keine eigene Abnahme brauchen; 4. Stuecke, die dieselben Dateien aendern, bleiben zusammen oder laufen nacheinander; 5. Riskantes (etwa Schreiben von Daten) getrennt von Harmlosem. 1 und 2 entscheiden, 3 ist nur ein Anhalt (Entscheidung Alex 22.12.2026)
  proof: core/role/builtin/jaira-teamlead/SKILL.md, 'Cut by these five, in this order'
- [x] Randfaelle der Datei new-tickets: fehlt, leer, nur Kommentare, CRLF, unbekannte Lane, unbekanntes Feld, benanntes Board; jeder ergibt eine benutzbare Regel und bei Tippfehlern eine Warnung; Test
  proof: core/lane/newtickets_test.go TestNewTicketLanes, je Fall fuer default und benanntes Board
- [ ] seen by a person: im Terminal-Board S, dann New tickets: Lanes mit an/aus und Pflichtfeldern sind lesbar, Umschalten wirkt sofort

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/lane: new-tickets lesen und schreiben, Vorgabe, Warnungen; Tests
- [x] core/gate: eine Create-Funktion mit der Regel; Test, dass niemand daran vorbei anlegt
- [x] CLI: create und sync darueber, Meldung mit erlaubten Lanes, lanes --json zeigt es; Tests
- [x] Terminal-Board: Anlegen und Follow-up darueber, Eintrag in S; Tests
- [x] jaira-teamlead: Idee durchdenken, vorschlagen, fuenf Kriterien; brainstorm darauf abstimmen; Release-Note

## Progress
- **2026-12-22 20:10 · Sascha** — decision (Alex, 2026-12-22): in ideas steht nur die Beschreibung der Idee, ohne Definition of Done, weil sie noch nicht reif ist; ist eine da, darf sie mit. Beides gehoert in die Einstellungen: welche Lanes neue Tickets annehmen und was dort Pflicht ist. Die Pflichtangaben greifen wie heute erst beim Verlassen Richtung Arbeit.
- **2026-12-22 20:13 · Sascha** — decision (Alex, 2026-12-22, ersetzt die fruehere): der Wunsch 'lieber ein grosses Ticket in ideas als viele kleine' ist zurueckgenommen, weil die Messung ihn nicht stuetzt (Zahlen auf E06PWN). Der Satz dazu im Kontext gilt nicht mehr. Neu: der Teamlead bearbeitet eine Idee sofort, entscheidet selbst, wie er sie schneiden wuerde, und legt das als Vorschlag vor.
- **2026-12-22 20:23 · Sascha** — decision (Alex, 2026-12-22): die fuenf Kriterien fuer den Schnitt sind bestaetigt, siehe Definition of Done. 1 und 2 stehen schon in jaira-role-brainstorm ('Splitting'), die Zahlen in 3 kommen aus der Messung auf E06PWN.
- **2026-12-23 16:29 · Sascha** — teamlead 2026-12-23: der Branch geht von upstream/master ab (mit #300 bis #302). Klein halten: findet die Jagd immer neue Faelle derselben Regel, die Regel verkleinern. Die Jagd laeuft nach dem letzten Code-Commit, ihre Notiz nennt den Kopf des Branches. Als letzter Schritt vor signoff: git fetch upstream, upstream/master hineinnehmen, scripts/shipped-history.sh --write. Tests mit nice -n 19 und GOMAXPROCS=4 go test -p 2, einzeln unter flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock.
- **2026-12-23 16:30 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 16:32 · Sascha** — decision (worker): offene Punkte selbst gesetzt, keiner fuer die Person. (1) Die Einstellung liegt in einer Datei neben 'order' und 'description': .jaira/lanes/new-tickets (benanntes Board: .jaira/boards/<name>/lanes/new-tickets), eine Zeile je Lane, 'ideas: context'. Nicht im Frontmatter der Lane: eine geaenderte Lane-Datei gilt als selbst bearbeitet und bekaeme von 'jaira update --lanes' keine Neuerungen mehr. (2) 'Beschreibung der Idee' ist das Feld context (--context); in ideas ist es beim Anlegen Pflicht, in backlog bleibt es beim Titel. (3) Datei fehlt oder nennt keine Lane dieses Boards: die Vorgabe gilt, so nimmt ein Board immer irgendwo Tickets an. (4) Es gibt kein --force beim Anlegen, also nichts, was die Regel aufhebt; oeffnen kann eine Lane nur die Einstellung. (5) Regel in core/gate als eine Funktion, durch die jeder Weg anlegt (create, sync, Terminal-Board, Follow-up).
- **2026-12-23 16:37 · Sascha** — waiting: go test ./... unter heavy-tests.lock (eigene Session) since 16:37
- **2026-12-23 16:37 · Sascha** — Fund beim Probieren: 'create --lane ideas' meldete 'Skipped on the way to ideas: backlog ... done', wenn ideas in der Reihenfolge hinten steht; wird nach dem Testlauf ueber die precedence behoben. Fuer E06PWN: Zahlen (800 Zeilen, 8 DoD-Punkte, 300 Zeilen) stehen jetzt in jaira-teamlead und jaira-role-brainstorm; offen bleibt dort die Pruefung auf dem Scratch-Board.
- **2026-12-23 16:54 · Sascha** — critique: internal/cli/tickets.go: die Lane wird vor gate.Create noch einmal geprueft - die Regel steht damit zweimal; die Vorabpruefung streichen. internal/cli/sync.go: CheckNew und danach Create prueft doppelt; bei --dry-run CheckNew, sonst Create, eine Fehlerbehandlung. internal/tui/newtickets.go: g/c/d/a auf einer ausgeschalteten Lane schreibt trotzdem die Datei und macht aus der Vorgabe eine feste Regel; nichts schreiben. Ebenda: der Kommentar an newTicketsKeys verspricht eine Reihenfolge, die eine map nicht hat.
- **2026-12-23 16:55 · Sascha** — critique Runde 2: alle vier Punkte behoben, nichts Neues.
- **2026-12-23 16:56 · Sascha** — testing: class: Aufrufer, die ein Ticket ausserhalb der freigegebenen Lanes anlegen; example: scripts/lane-eval/clone.sh:74 'create --lane todo' wird jetzt abgelehnt (exit 3); fix: im Backlog anlegen und mit jaira move nach todo schieben. Andere Aufrufer per grep: keine.
- **2026-12-23 16:56 · Sascha** — waiting: go test -race ./... (eigene Session) und Bug-Hunt-Agent since 16:56
- **2026-12-23 16:58 · Sascha** — bughunt: change: blocker: scripts/lane-eval/clone.sh:74 - class: a shipped caller that still creates in a lane the rule closes; example: a golden ticket is filed afresh with create --lane todo, which is refused now, so clone.sh exits 3, leaves the clone without its r<run>.json, and the next run stops at "exists without". The loop at its end already walks a backlog ticket forward. No other caller with --lane found in core, internal, scripts, .github; ran: scripts/lane-eval/clone.sh <repo> <out> a 6XM7R2 1 with a binary built from e686d3563 (exit 3, lane_takes_no_new_tickets)
- **2026-12-23 16:58 · Sascha** — bughunt: change: blocker: internal/cli/sync.go:177, internal/tui/model.go:2432, internal/tui/followup.go:75 - class: a way to create that cannot supply a field its lane requires, so it is refused every time. Examples: (1) without any new-tickets file, a board that has ideas and no backlog creates in ideas, which needs context; sync-tasks puts the description into goal and never sets context, so no task is ever mirrored (exit 0, "Not mirrored", again on every run), and n on the board asks only for a title, so it can never create there; before the change both created in the first lane. (2) backlog with definition-of-done switched on under S: a follow-up draft has no such field in its editor and its body holds only the placeholder, so ctrl+s is refused whatever is typed; n is refused and the typed title is gone. ran: sync-tasks twice on such a board (0 created both times); scratch test on startFollowUp/saveFollowUp and on n
- **2026-12-23 16:59 · Sascha** — bughunt: change: core/lane/newtickets.go:131 - edge, class: SaveNewTickets rewrites the whole file and drops what the reader skipped; example: "# team rule", "backlog: goal # because of X" and "future: context" (a lane missing or not parsing right now) are gone after one key under S, New tickets; git has the old text only on a shared board. ran: scratch test, one key on that file, then read it back
- **2026-12-23 16:59 · Sascha** — bughunt: change: core/lane/order.go:380 (Remove) - edge, class: a lane leaves the board and its line stays in new-tickets; example: "jaira lanes remove todo" with todo in the file: every later command warns "new-tickets names lane todo, which this board does not have", and if it was the only line the default rule applies again without a word about that. Remove cleans the order file, not this one. ran: jaira lanes remove todo && jaira list (warning); the only-line case: read
- **2026-12-23 16:59 · Sascha** — bughunt: change: core/gate/create.go:57 - edge, class: a real criterion starting with "<" counts as the placeholder; example: backlog needs definition-of-done, body has "- [ ] <100 ms startup": refused with "add --dod". Only where the criterion comes from --body or a template; --dod "<100 ms startup" passes through the scalar. ran: both creates (exit 3, exit 0)
- **2026-12-23 16:59 · Sascha** — bughunt: change: internal/tui/newtickets.go:111 - edge, class: a list with more rows than the terminal pushes the footer off, because keepInView (line 137) cuts only the front and never the tail; example: 80x12 with the cursor on the first lane: switching off the last open lane is refused, but the error line and the key hints are below the edge, so the key seems dead. ran: scratch test, render(80, 12) gives 15 lines
- **2026-12-23 16:59 · Sascha** — bughunt: change: internal/cli/tickets.go:575 (managedField), used at 385-404 - edge, class: a template field that decides which rule applies is copied in after the lanes were chosen; example: template.md with "board: video", video takes new tickets only in todo: "jaira create x" is checked against the default board and writes board: video, status: backlog, while create --board video --lane backlog is refused. The template line is older, the rule it gets past is new, so marked change. ran: both creates (exit 0, exit 3)
- **2026-12-23 16:59 · Sascha** — hunt report: 7 findings, all change (2 blockers, 5 edges), as notes on ZTP6AP | read whole: core/gate/create.go, core/lane/newtickets.go, core/lane/boards.go, internal/tui/newtickets.go, followup.go, settings.go, signoff.go, internal/cli/sync.go; read around the create, lane-loading and settings paths only, not whole: core/lane/lane.go, internal/cli/tickets.go, internal/tui/model.go and the rest of their packages; SKILL.md texts and tests only as far as they call create | not checked: Windows, the full test suite (not run here), two people saving the rule at the same moment (no lock, window of milliseconds). The hunter had seen the ticket text before reading the rule against it, so this was not a blind read
- **2026-12-23 16:59 · Sascha** — bughunt: done at e686d3563 - 7 findings (7 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/gate/create.go core/gate/create_test.go core/lane/boards.go core/lane/lane.go core/lane/newtickets.go core/lane/newtickets_test.go core/release/notes/ZTP6AP.md core/role/builtin/jaira-role-brainstorm/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/createlane_test.go internal/cli/sync.go internal/cli/tags_test.go internal/cli/tickets.go internal/tui/fitwindow_test.go internal/tui/followup.go internal/tui/model.go internal/tui/newtickets.go internal/tui/newtickets_test.go internal/tui/returnto_test.go internal/tui/settings.go internal/tui/signoff.go
- **2026-12-23 17:03 · Sascha** — decision (worker): Regel verkleinert - definition-of-done ist kein waehlbares Pflichtfeld beim Anlegen mehr, nur goal, context, assignee: der Editor des Boards kann die Checkliste nicht schreiben, und ohne Definition of Done kommt ein Ticket ohnehin nicht aus dem Backlog. Damit entfaellt auch der Fund mit '<100 ms'. Verlangt die Lane mehr als n mitbringt, oeffnet das Terminal-Board den Editor auf einem Entwurf, statt abzulehnen; ein abgelehntes Speichern kehrt in den Entwurf zurueck. sync-tasks gibt den Text der Aufgabe als context mit, wo die Lane ihn verlangt. Speichern aendert nur die Zeilen der Lanes, Kommentare bleiben; 'lanes remove' nimmt die Zeile mit und lehnt ab, wenn es die letzte offene Lane ist. Ein board: aus der Vorlage entscheidet jetzt vor der Wahl der Lane. clone.sh legt im Backlog an, seine Schleife schiebt weiter.
- **2026-12-23 17:04 · Sascha** — critique Runde 3: Fix-Diff gegen die 7 Funde gelesen, alle beantwortet, kein neuer Punkt.
- **2026-12-23 17:06 · Sascha** — testing Runde 2: clone.sh laeuft durch (RC=0, Lane todo); 'lanes remove' lehnt die letzte offene Lane ab (RC=3, Lane-Datei bleibt), sonst geht die Zeile mit und der Kommentar bleibt; vet, Windows-Build, shipped-history --check gruen.
- **2026-12-23 17:06 · Sascha** — waiting: go test -race ./... (eigene Session) und Bug-Hunt-Agent since 17:06
- **2026-12-23 17:07 · Sascha** — bughunt: change: internal/tui/model.go:2035 (returnTo = modeEdit), with internal/tui/followup.go:88-106 - edge, class: saveFollowUp fails after the ticket file is already written (Create returns ErrNotRecorded, or SetReady/reload/Load fails), and the person is put back into a draft that claims nothing is on disk. Example: the outbox write fails once; esc back, ctrl+s says "already exists"; change the title and save again, and two files carry the same ticket id. esc "discards" a ticket that exists. Before, the message led back to the board. ran: scratch test with a Recorder failing on its first call (6 files, then 7, then 8)
- **2026-12-23 17:07 · Sascha** — bughunt: change: core/lane/order.go:396 (Remove) - edge, class: the rule is rewritten from the lane set loaded earlier, not from the file as it is now; example: the lanes screen is open, another session sets "backlog: goal" and opens review, then x removes todo: the file is back to a bare "backlog", the goal requirement and review are gone without a word. internal/tui/newtickets.go change() reloads before saving for this very reason. ran: scratch test, Load, SaveNewTickets with the new rule, Remove with the old set
- **2026-12-23 17:07 · Sascha** — bughunt: change: core/lane/order.go:400, mapped in internal/cli/lanes.go:177 - edge, class: a new refusal caught by a match on the text "cannot be removed"; example: "jaira lanes remove review --json" on an empty lane that is the last one open for new tickets answers reason lane_occupied, though no ticket is in it, so an agent goes looking for tickets to move. The message itself is right. ran: that command (exit 3, lane_occupied)
- **2026-12-23 17:07 · Sascha** — bughunt: change: internal/cli/sync.go:193 - edge, class: a task without a description still cannot meet a lane that needs context or goal; example: {"id":"1","subject":"only subject"} on a board whose lane asks for context (ideas without backlog, by default) is "Not mirrored" on every run, exit 0, while a task with a description beside it is mirrored. The refusal is named in the output and in the release note; it is what is left of the earlier sync-tasks finding. ran: sync-tasks twice (refused both times)
- **2026-12-23 17:07 · Sascha** — hunt report: 4 findings, all change, all edges, no blocker, as notes on ZTP6AP | read whole, new to the list: core/lane/order.go, scripts/lane-eval/clone.sh; every other file only as the diff since e686d3563 with the functions around it | clone.sh ran through on 6XM7R2 (exit 0, ticket in todo). Not checked: Windows, the full test suite, the TUI in a real terminal. The hunter had seen the ticket text and earlier notes before reading the code, so this was not a blind read
- **2026-12-23 17:07 · Sascha** — bughunt: done at ce8a7c69d - 4 findings (4 change, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/gate/create.go core/gate/create_test.go core/lane/boards.go core/lane/lane.go core/lane/newtickets.go core/lane/newtickets_test.go core/lane/order.go core/release/notes/ZTP6AP.md core/role/builtin/jaira-role-brainstorm/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/createlane_test.go internal/cli/sync.go internal/cli/tags_test.go internal/cli/tickets.go internal/tui/fitwindow_test.go internal/tui/followup.go internal/tui/model.go internal/tui/newtickets.go internal/tui/newtickets_test.go internal/tui/returnto_test.go internal/tui/settings.go internal/tui/signoff.go scripts/lane-eval/clone.sh
- **2026-12-23 17:08 · Sascha** — waiting: go test -race ./... (eigene Session) since 17:08
- **2026-12-23 17:20 · Sascha** — waiting: review lane, neuer Agent since 17:20
- **2026-12-23 17:26 · Sascha** — review: done at ce8a7c69d
- **2026-12-23 17:26 · Sascha** — review: fix-now: 1) internal/tui/followup.go saveFollowUp: nach geschriebener Datei nicht zurueck in den Entwurf (sonst zwei Dateien mit einer ID) 2) core/lane/order.go Remove: Regel vor dem Speichern neu laden 3) internal/cli/lanes.go: eigener reason statt lane_occupied fuer die letzte offene Lane. Je ein Test; Einzelheiten in review-gaps.
- **2026-12-23 17:27 · Sascha** — in-progress Runde 4: die drei fix-now der Review behoben, je ein Test (TestADraftWrittenButNotRecordedIsNotKept, TestRemoveALaneNamedInNewTickets, TestRemoveTheLastLaneForNewTickets). stop-after-fix nicht gesetzt: mit Tests ueber 50 Zeilen, also laeuft die Jagd.
