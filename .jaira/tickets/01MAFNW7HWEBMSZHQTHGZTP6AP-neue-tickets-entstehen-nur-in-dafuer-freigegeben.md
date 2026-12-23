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
updated-at: 2026-12-23T16:55:27Z
updated-by: Sascha
claimed-by: NX2CFP-142055
claimed-at: 2026-12-23T16:30:24Z
outcome-what: "Neue Tickets entstehen nur in Lanes, die das Board dafuer freigibt (Datei new-tickets, Taste S); jaira-teamlead schlaegt erst Tickets vor und legt nach dem Ja an."
outcome-why: "create --lane done legte ein Ticket an allen Pruefungen vorbei an, und nirgends stand, was nach ideas und was in den Backlog gehoert."
outcome-resolves: "Eine Regel in core/gate, durch die create, sync-tasks und das Terminal-Board anlegen; Vorgabe ideas (context) und backlog; fuenf Kriterien fuer den Schnitt im Teamlead-Text."
review-summary: "internal/cli/tickets.go: die Lane wird vor gate.Create noch einmal geprueft - die Regel steht damit zweimal; die Vorabpruefung streichen. internal/cli/sync.go: CheckNew und danach Create prueft doppelt; bei --dry-run CheckNew, sonst Create, eine Fehlerbehandlung. internal/tui/newtickets.go: g/c/d/a auf einer ausgeschalteten Lane schreibt trotzdem die Datei und macht aus der Vorgabe eine feste Regel; nichts schreiben. Ebenda: der Kommentar an newTicketsKeys verspricht eine Reihenfolge, die eine map nicht hat."
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Neue Tickets entstehen nur in dafuer freigegebenen Lanes, und der Teamlead weiss, in welche

## Definition of Done

- [x] jaira create --lane <lane> legt nur in freigegebenen Lanes an; jede andere wird abgelehnt, nichts wird geschrieben, und die Meldung nennt die erlaubten Lanes; Test
  proof: internal/cli/createlane_test.go TestCreateRefusesALaneThatTakesNoNewTickets
- [x] In ideas reicht eine Beschreibung der Idee: Ziel, Definition of Done und Assignee sind dort nicht noetig, weil die Idee noch nicht reif ist; wer sie schon hat, darf sie angeben, und sie bleiben erhalten; Test (Entscheidung Alex 22.12.2026)
  proof: internal/cli/createlane_test.go TestCreateAnIdea
- [x] In den Einstellungen des Boards (Taste S) und in seinen Dateien steht je Lane, ob dort Tickets angelegt werden duerfen und was dabei Pflicht ist; ohne Angabe: ideas (nur Beschreibung) und backlog, auf einem Board ohne diese Lanes die Standard-Lane; Test (Entscheidung Alex 22.12.2026)
  proof: core/lane/newtickets_test.go TestNewTicketLanes; internal/tui/newtickets_test.go TestSettingsNewTickets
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
