---
id: 01M4ZQ7SWKNCE7YKZMNAKQQD1H
title: "Die Swimlanes der Roadmap heissen Roads, tragen einen Namen und lassen sich im TUI umbenennen"
status: done
ready: true
creator: BeMuCa
assignee: berkc
goal: "Jede Swimlane der Milestone-Roadmap ist eine Road - ein eigenes Objekt auf seinem Ref mit Titel, Beschreibung und Milestone-Liste -, die ohne Titel Road-1..Road-n heisst und im TUI per Pfeiltaste gewaehlt und mit Enter benannt wird; Milestones wissen nichts von ihrer Road, Unfertiges bleibt im Milestone"
context: |-
  Was heute fehlt: Die Milestone-Roadmap im TUI (Taste L, aus D0SAHM) zeigt Swimlanes ohne Namen.
  Eine Swimlane ist heute der Baum unter einem Milestone ohne Vorgaenger; gebaut aus after: in core/milestone/layout.go (erstes after: entscheidet die Lane).
  Berk am 15.10.: Swimlanes heissen 'Road', bekommen Namen, Default Road-1..Road-n, per Pfeiltaste waehlen, mit Enter umbenennen.
  Entscheidungen Maintainer 03.11.2026 (Notizen): Road ist ein eigenes Objekt (Titel, Beschreibung, Liste ihrer Milestones); Milestones wissen nichts von ihrer Road.
  Eine Road ist die ganze Swimlane samt Verzweigungen; der Aufbau darin bleibt aus after:.
  Ein Milestone in zwei Roads ist verboten (exit 3); nach einem Merge meldet validate es.
  Road liegt nur auf ihrem Ref, wie Epics (refs/jaira/epics/ -> refs/jaira/roads/).
  Epics bleiben; das Etikett 'Epic' im TUI ist nicht Teil dieses Tickets (VD4ZDW).
  Unfertiges bleibt im Milestone - bisher rieten Hilfe und Vorlage zum Verschieben.
definition-of-done: "Jede Swimlane der Roadmap zeigt einen Road-Namen: 'road:' ihres ersten Milestones, sonst Road-1..Road-n in Anzeigereihenfolge; Test"
tags:
  - tui
blocked-by: []
related: []
commits:
  - 2e834d0b9a29a7bb6bb373009017ef81add17a64
  - cbc02c6d8b0d3e0a89fec19c0e92fcd692e4589c
  - ab7adf834d1fcb03141f1b26f2d0f0752a040fcb
  - 40cd909f4e98136adb8305888739521cc645f13a
  - 60167c57b70a1772588363f8024316eb811ed282
  - 347817d4ba1f7c17401638910c4cfa3e20514490
  - 253a8870dff3122ec09fbff8792e0bc74a342e15
  - 07dbb35e8f53f1ab2704e6d690e5dc664216f625
  - 60b78d918d67f012f357b9689da0eadbd052fbd6
  - 94792682d5ded521fb7f7f7eeed271561c6631fa
  - 33fe7cb622321cb7c86f37a4aac7c45879c21b17
  - 6b8b832be65861bd3875747cb589adcb693babbc
  - c7b4f9fea31606fe222857a1c416ebabc23cce83
  - 14377d37fc2a59bf8e303ec2a14a0c4efa2e41cd
  - d682a0091c191a572a819727b3dd09244c2565b5
  - fd1ba14662af4d1705baa487d46c7442fc02abab
  - c7b4f9fe
  - 6b8b832b
  - 33fe7cb6
  - "94792682"
  - 60b78d91
  - 07dbb35e
  - 253a8870
  - 347817d4
  - 60167c57
  - 40cd909f
  - ab7adf83
  - cbc02c6d
  - 2e834d0b
created-at: 2026-10-15T12:05:22Z
updated-at: 2026-12-26T13:31:33Z
updated-by: Berk
claimed-by: berk-ca-423748
claimed-at: 2026-11-03T23:32:10Z
question: ""
outcome-what: "Roads: a road is an object on refs/jaira/roads/<name> (title, description, milestone IDs); milestones carry no road field. Roadmap draws each road as a whole swimlane with a header (title, else Road-n); TUI: ↑ from a top reaches the header, enter names it, esc cancels. CLI: jaira road create|add|rm|set|ls. validate warns road_duplicate after a merge. Unfinished work advice now says it stays in its milestone (milestone help, new-file template, epic doc). Docs: README, COMMANDS.md, release note KQQD1H.md."
outcome-why: "Maintainer 03.11.2026: a swimlane should carry a name, be an object of its own, and a milestone must not know its road; unfinished work stays in its milestone. Roads reuse the epic ref path (gitref, outbox kind, refsync merge) so they travel without a branch merge."
outcome-resolves: "DoD 1 core/road + gitref + refsync tests; DoD 2 layout tests + TUI header tests; DoD 3 TUI navigation/enter/esc tests in internal/tui/layerroad_test.go; DoD 4 internal/cli/roads_test.go + validate test; DoD 5 advice text in milestones.go/milestone.go/epic.go; DoD 6 README, COMMANDS.md (TestEveryCommandIsDocumented), core/release/notes/KQQD1H.md."
review-summary: "Adds roads: a road is a small file on its own git ref refs/jaira/roads/<name> (title, description, created-at, one '- <milestoneID>' line per member), new package core/road, synced through gitref/outbox/refsync exactly like epics; the lost-race merge for epics and roads is now one shared function (core/refsync/rebase.go rebaseRef). milestone.Layout takes the road lists: a milestone's lane is the road listing it, else its first predecessor's lane, else its own; a predecessor in another lane becomes an extra arrow, so a lane can hold several tops. The TUI roadmap draws a header row over each lane (road title, else Road-1..n over unnamed lanes), up-arrow from a top reaches it, enter opens a name field that renames the road (title only) or, for an unnamed lane, creates a road listing every milestone drawn there; esc writes nothing. CLI 'jaira road create|add|rm|set|ls [--json]' refuses a milestone already in another road with exit 3 (milestone_in_road); 'jaira validate' warns road_duplicate when a merge put one in two roads, the older road draws it. Advice texts (milestone help, new-milestone template, epic package doc) now say unfinished work stays in its milestone; README, COMMANDS.md and release note KQQD1H.md added."
round: 2
review-gaps: |-
  note: the ticket frontmatter field definition-of-done still holds the old text ('road:' of the first milestone), which the lane payload hands every lane as input; the body DoD is the current one
  note: after the refactor into rebaseRef no refsync test covers an epic lost race; only the road one (TestAConcurrentRoadListingIsMergedNotLost) exercises the shared path
  note: jaira road ls does not fetch by itself, so another clone's new road shows only after a fetching command (same as epic ls, seen in testing)
  note: Ctrl-U does not clear the TUI road-name field, only backspace (seen in testing)
  note: core/road repeats core/epic's line-file mechanics (frontEnd/setField/Bytes); left by optimize as out of scope
test-verdict: "pass: go build ./... + go vet + go test of the 9 touched packages RC=0 (3 known hangers skipped per repo rule); DoD 1-6 verified in the tree; behaviour exercised on a scratch board with a bare remote: road create/set/ls --json, second road exit 3, ref on remote, second clone sees it after fetch, planted duplicate -> validate warning 'auth (older) draws it', TUI roadmap shows titles and Road-1, up+enter renames to the ref, esc writes nothing, naming an unnamed lane creates a road with both its milestones"
review-verdict: "The diff meets all six DoD items; vet clean and go test ./core/road ./core/milestone ./core/refsync ./core/outbox ./core/gitref ./core/epic ./internal/tui pass, ./internal/cli -run Road|Validate|EveryCommand|Milestone|Epic pass. No blocker found; five notes for the person to weigh."
review-round: 2
review-check: "1. cd /home/berkc/code/X_General/jaira-KQQD1H && go build -o /tmp/jr ./cmd/jaira  2. go test ./core/road ./core/milestone ./internal/tui ./internal/cli -run 'Road|Layout|Validate' -count=1 - all ok  3. In a board with a remote and two milestones a and b (b after a): /tmp/jr road create web a --title Web - prints 'Road \"Web\" (web) created with 1 milestone(s)'  4. /tmp/jr road create other b - exits 3, says milestone ... is already in road \"web\"  5. /tmp/jr road ls --json - one road with title Web and milestones [a]  6. /tmp/jr, open the Milestone Roadmap - the lane is headed 'Web', b sits under a in it  7. press up from the top bubble - the header is selected; enter, type 'Web App', enter - header now reads 'Web App'  8. on another unnamed lane the header reads Road-1; enter, esc - nothing written (road ls unchanged)"
---

# Die Swimlanes der Roadmap heissen Roads, tragen einen Namen und lassen sich im TUI umbenennen

## Definition of Done

- [x] Eine Road ist ein eigenes Objekt nur auf ihrem Ref refs/jaira/roads/<name> (wie Epics): Titel, Beschreibung, Liste ihrer Milestone-IDs; Milestones tragen kein Road-Feld; paralleles Schreiben wird gemergt wie bei Epics; Test
  proof: core/road/road.go Merge, core/road/road_test.go TestCreateRefusesAMilestoneInAnotherRoad; core/gitref/road_test.go TestRoadArrivesWithoutASharedBranch; core/refsync/road_test.go TestAConcurrentRoadListingIsMergedNotLost; no Road field in core/milestone
- [x] Roadmap: eine Road ist eine ganze Swimlane - ihre Milestones stehen in ihrer Lane, der Aufbau darin kommt weiter aus after:; ein Milestone ohne Road steht in der Lane seines ersten Vorgaengers; der Lane-Kopf zeigt den Road-Titel, sonst Road-1..Road-n in Anzeigereihenfolge; Test
  proof: core/milestone/layout.go Layout (lane = road, else predecessor's lane); internal/tui/layerdraw.go drawLayer header row; internal/tui/layerroad.go laneLabels; tests core/milestone/layout_test.go TestARoadListingAMilestoneWhoseParentIsElsewhere..., TestAMilestoneAfterARoadMemberIsInTheRoadsLane; internal/tui/layerroad_test.go TestUnnamedSwimlanesAreNumbered, TestARoadsTitleHeadsItsLane
- [x] TUI-Roadmap: vom obersten Bubble waehlt Pfeil hoch den Road-Kopf, Enter oeffnet ein Namensfeld, Enter speichert (eine unbenannte Lane wird dabei zur Road mit allen Milestones, die in ihr stehen), Esc bricht ab; Test
  proof: internal/tui/layer.go onRoad key handling (enter -> startRoadName); internal/tui/layerroad.go submitRoadName/keyRoadName; tests internal/tui/layer_test.go TestUpOnTheTopRowReachesTheRoadHeader; internal/tui/layerroad_test.go TestEnterNamesAnUnnamedLaneWithAllItsMilestones, TestEscInTheRoadFieldWritesNothing, TestABlankRoadNameIsRefused
- [x] CLI 'jaira road create|ls|set|add|rm' ('ls --json' traegt Titel, Beschreibung, Milestones); ein Milestone in einer zweiten Road wird mit exit 3 verweigert; liegt er nach einem Merge doch in zweien, zeichnet ihn die aeltere Road und 'jaira validate' meldet es; Test
  proof: internal/cli/roads.go roadFail (TakenError -> exit 3); internal/cli/roads_test.go TestAMilestoneInTwoRoadsIsRefused, TestARoadTravelsOnItsRefAndListsItsMilestones (ls --json); internal/cli/validate.go road_duplicate; TestValidateReportsAMilestoneInTwoRoads
- [x] Unfertiges bleibt im Milestone: Hilfe von 'jaira milestone' (internal/cli/milestones.go), Vorlage im neuen Milestone-File (core/milestone/milestone.go) und Paketdoku core/epic/epic.go sagen das statt 'in den naechsten verschieben'
  proof: internal/cli/milestones.go milestone Long help ('stays in the milestone it was planned in'); core/milestone/milestone.go newMilestone template comment and package doc; core/epic/epic.go package doc lines 7-8
- [x] README, docs/COMMANDS.md und eine Zeile in core/release/notes/KQQD1H.md
  proof: README.md Commands + Features + keys; docs/COMMANDS.md road rows; core/release/notes/KQQD1H.md (6 lines); internal/cli/commands_doc_test.go TestEveryCommandIsDocumented passes

## Options

- [x] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] gitref: RoadPrefix refs/jaira/roads/, Read/ReadAt/Write/List/SHA wie Epic
- [x] outbox: KindRoad 'roads' an jeder Stelle von KindEpic, Queue/Pending/DropRoad, Sender.WriteRoad
- [x] refsync/road.go wie epic.go (RoadNames, RoadContent, RecordRoad, rebaseRoad) + Haken in refsync.go; cli/refs.go refSubject/rejectedAdvice
- [x] core/road: Road (title, description, created-at, '- <msID>'), Merge 3-Wege, LoadAll aelteste zuerst, Create/Assign/Set unter Lock 'roads', TakenError, Owner/Duplicates/Groups/NewName; Tests
- [x] milestone.Layout(all, roads): Lane = Road die listet, sonst Lane des ersten Vorgaengers, sonst eigene; Vorgaenger in fremder Lane = Extra-Pfeil + Top; mehrere Tops je Lane; roads=nil unveraendert; Tests
- [x] CLI jaira road create|add|rm|set|ls [--json], zweite Road exit 3; Tests
- [x] validate: Warnung road_duplicate; Test
- [x] TUI: Roads laden, Kopfzeile je Lane (Titel / Road-n), Ziel onRoad per Pfeil hoch, Enter-Namensfeld, Enter speichert (unbenannt: Road mit allen Lane-Milestones), Esc; Hilfe; Tests
- [x] Ratschlag-Texte 'Unfertiges bleibt im Milestone' (milestones.go Hilfe, milestone.go Vorlage, epic.go Doku)
- [x] README, docs/COMMANDS.md, core/release/notes/KQQD1H.md

## Progress
- **2026-10-31 01:25 · berkc** — Maintainer 31.10.2026 (Punkt 11): Wenn Roads Name + Beschreibung bekommen, koennen sie als Epics dienen - eine Road ist dann ein Feature, die Milestones darauf die Runden. Im Plan pruefen, ob Epic und Road ein Objekt werden.
- **2026-11-03 17:18 · berkc** — Maintainer 03.11.2026: (1) Statt 'road:' am ersten Milestone: die Road ist ein eigenes Objekt (Name, Beschreibung, geordnete Liste ihrer Milestones) - Eltern/Kind; Milestones wissen nicht, zu welcher Road sie gehoeren. (2) Epics bleiben. Pro Board waehlbar, worauf das Etikett 'Epic' im TUI zeigt: auf einen Milestone, auf eine Road, oder auf das eigene Epic-Objekt - jedes Team entscheidet selbst. (3) Was in einem Milestone nicht fertig wird, bleibt in diesem Milestone. Klaeren im Brainstorm: Verhaeltnis Road-Liste zu after: (ersetzt die Liste after: innerhalb einer Road?), ein Milestone in zwei Roads, und dass Epic seit PG9P9Y externe Schluessel/Links traegt.
- **2026-11-03 17:22 · berkc** — Brainstorm 03.11 (Befund im Code): (a) Eine Swimlane ist heute KEINE Kette, sondern der Baum unter einem Top: core/milestone/layout.go baut Lanes aus after:, das erste after: entscheidet die Lane, Geschwister (zwei Milestones mit gleichem Vorgaenger) sind erlaubt und werden nebeneinander gezeichnet (internal/tui/layer.go placement onRight). Eine geordnete Liste kann Geschwister nicht ausdruecken. (b) Milestones sind repo-weit (.jaira/milestones/<name>-<ID>.md + Ref je ID), nicht pro Board; Epics liegen nur auf Refs (refs/jaira/epics/<name>, core/epic/epic.go). (c) Das TUI zeigt Epics heute nirgends - ein 'Epic'-Etikett, das man umbiegen koennte, existiert im TUI nicht; Epics sieht man nur in CLI und Web (Epic-Editor aus PG9P9Y). (d) 'Unfertiges wandert in den naechsten Milestone' steht nur als Rat: internal/cli/milestones.go:52 (Hilfe), core/milestone/milestone.go:174 (Kommentar im neuen Milestone-File), core/epic/epic.go:7 (Paketdoku). Punkt (3) des Maintainers dreht das um; kein Code verschiebt Tickets. (e) Pfeile in der Roadmap wandern heute zwischen Bubbles und [+]-Zielen, Enter auf einer Bubble oeffnet ihr Detail - fuer die Road-Auswahl reicht ein neues Ziel 'Road-Kopf' ueber dem Top (hoch vom Top); das entscheidet der Plan.
- **2026-11-03 17:22 · berkc** — Brainstorm: selbst entschieden (Widerspruch erwuenscht): (1) Epic und Road bleiben zwei Objekte (Maintainer 03.11 (2)), Road bekommt Name + Beschreibung + geordnete Milestone-Liste, Milestones tragen kein road:-Feld. (2) Ohne Road-Objekt bekommt eine Swimlane den Anzeigenamen Road-1..Road-n in Anzeigereihenfolge; geschrieben wird erst beim Umbenennen. (3) CLI als eigene Gruppe 'jaira road create|ls|set|add|rm|rename' wie 'epic'/'milestone', statt 'milestone set --road' - der Milestone weiss nichts von seiner Road, also gehoert der Befehl der Road. (4) Die drei Ratschlag-Texte aus (d) werden in diesem Ticket auf 'Unfertiges bleibt im Milestone' umgeschrieben. DoD 1-3 beschreiben noch das alte road:-am-ersten-Milestone-Modell und werden nach den Antworten neu geschrieben.
- **2026-11-03 17:23 · berkc** — OFFENE FRAGEN (Brainstorm 03.11, je eine Wahl, Empfehlung zuerst):
F1 Road-Liste vs after: - A (Empfohlen) Die Liste der Road IST die Reihenfolge in der Road; after: bleibt nur fuer Pfeile zwischen Roads; bestehende Swimlanes werden beim ersten Schreiben als Liste uebernommen (Baum flach nach Tiefe, dann Alter). Gibt eine Wahrheit; kostet: Geschwister in einer Lane gehen verloren (werden zwei Roads). - B Road listet nur Mitglieder, Reihenfolge/Layout kommt weiter aus after:. Behaelt Geschwister; kostet: zwei Wahrheiten (Listenordnung vs after:), die auseinanderlaufen koennen. - C Road nennt nur ihren Top-Milestone, der Rest folgt aus after:. Kleinstes Format; widerspricht 'geordnete Liste ihrer Milestones'.
F2 Ein Milestone in zwei Roads - A (Empfohlen) verboten: create/add verweigert (exit 3); kommt es per git-Merge doch zustande, zeichnet die aeltere Road ihn und validate meldet es. - B erlaubt, in beiden Roads gezeichnet (doppelte Bubble). - C erlaubt, gezeichnet in der ersten, die zweite zeigt einen Verweis.
F3 Wo liegt eine Road - A (Empfohlen) wie Milestones: Datei .jaira/roads/<name>-<ID>.md (eine Zeile pro Milestone-ID) plus Ref je ID; hand-editierbar, merge-faehig, Roadmap liest wie heute Dateien. - B nur auf Refs wie Epics (refs/jaira/roads/<name>); kein Datei-Konflikt im Branch, aber nicht im Diff sichtbar und offline nur ueber Outbox.
F4 Epic-Etikett pro Board - A (Empfohlen) eigenes Ticket: das TUI zeigt heute gar keine Epics, also braucht es erst eine Epic-Ansicht; dieses Ticket liefert nur Roads. Ablageort dort: eine committete Datei je Board neben den Lanes (.jaira/lanes/epic bzw. .jaira/boards/<n>/lanes/epic) mit milestone|road|epic. - B hier mit: Datei wie in A, und das TUI bekommt ein 'Epic'-Etikett an Karte/Roadmap. Macht das Ticket etwa doppelt so gross. - C Einstellung in ~/.jaira/settings.json (pro Person) - widerspricht 'jedes Team entscheidet'.
- **2026-11-03 22:58 · berkc** — Maintainer 03.11.2026 zu F1-F4: F1 'Eine Road ist eine ganze Swimlane' - die Road umfasst die ganze Swimlane samt Verzweigungen; Aufbau innerhalb bleibt aus after:, die Road fasst ihre Milestones zusammen (Milestones kennen ihre Road nicht). F2 verboten (exit 3, validate meldet Merge-Faelle). F3 nur Ref (wie Epics) - reicht, damit andere Klone/Boards sie sehen. F4 nicht in KQQD1H: 'Epic' wird vorerst ein Milestone sein; die Wahl gehoert in die Web-Zuordnungsseite (VD4ZDW).
- **2026-11-03 23:00 · berkc** — Brainstorm nach den Antworten 03.11/04.11 (Worker), selbst entschieden: (1) Road wie Epic per Name auf dem Ref (refs/jaira/roads/<name>, slug), Anzeige ueber title; Umbenennen im TUI aendert nur title - so braucht es kein Loeschen eines Refs (Refs werden nie geloescht). (2) Zu F1 'ganze Swimlane' + Mitgliederliste: Lane eines Milestones = die Road, die ihn listet; sonst die Lane seines ersten Vorgaengers (wie heute); sonst eigene Lane. Ein erster Vorgaenger in einer anderen Lane wird zum Pfeil zwischen Lanes, der Milestone ist dann ein Top seiner Lane; eine Lane kann so mehrere Tops nebeneinander haben. Ein neuer Milestone nach einem Road-Mitglied steht damit ohne Schreiben der Road in ihrer Lane - die Liste muss nicht bei jedem Platzieren nachgezogen werden. (3) Doppelte Mitgliedschaft nach Merge: die aeltere Road (created-at, dann Name) bekommt den Milestone. (4) F4 Epic-Etikett nicht hier (VD4ZDW). DoD 1-4 umformuliert, 5-6 neu.
- **2026-11-03 23:02 · berkc** — Plan (pre-process 04.11): Road spiegelt den Epic-Weg auf Refs (gitref -> outbox Kind -> refsync mit Merge bei verlorenem Rennen), weil F3 'nur Ref wie Epics' ist und Fetch schon refs/jaira/* holt - kein neuer Sync-Mechanismus. Eigenes Paket core/road statt Erweiterung von core/epic: Epic hat Externals, Status, Textkoerper und Ticket-Mitglieder, eine Road nichts davon. Layout bekommt die Road-Listen als [][]string, damit core/milestone core/road nicht importiert (road importiert milestone.ParseMember). Navigation im TUI ist geometrisch (layerScene.step), daher reicht ein Ziel onRoad in einer neuen Kopfzeile ueber der Lane; Pfeil hoch vom Top erreicht es ohne Sonderfall. Name des Refs fest (slug), Umbenennen im TUI aendert nur title - Refs werden nie geloescht.
- **2026-11-03 23:03 · berkc** — Step 1 gitref: RoadPrefix/RoadRefName/RoadSHA/ReadRoad/ReadRoadAt/WriteRoad/ListRoads mirror the epic ones. Test core/gitref/road_test.go mirrors milestone_test.go (no epic gitref test existed).
- **2026-11-03 23:04 · berkc** — Step 2 outbox: KindRoad (dir roads/) at queueKind ref switch, readDir kinds list, lost-race keep-queued condition, send switch; Sender gained WriteRoad (gitref.Repo has it). Test TestARoadIsQueuedSentAndKeptOnARace in outbox_test.go.
- **2026-11-03 23:07 · berkc** — Plan deviation (step 4): the plan says members are read with milestone.ParseMember, but that only accepts ticket ULIDs (ticket.ValidID); milestone IDs are six characters (milestone.IsID). core/road has its own parseMember on milestone.IsID. Plan step 3 (refsync/road.go) needs core/road to compile, so steps 3 and 4 were committed together after both tests passed. refsync has no epic rebase test; road_test.go there covers the lost race (TestAConcurrentRoadListingIsMergedNotLost).
- **2026-11-03 23:09 · berkc** — Step 5 layout: Layout(all, roads [][]string). Lane key = first listing road, else lane of first usable predecessor, else own top. A child joins its parent only when both have the same lane key; otherwise its arrow is Extra. nil roads: all 13 existing tests pass with ', nil' added; layerdraw.go passes nil until step 9 wires road.Groups.
- **2026-11-03 23:11 · berkc** — Step 6 CLI: internal/cli/roads.go (create/add/rm/set/ls, --json keys name,title,description,created_at,milestones[{id,name}]); milestone args resolved with milestoneNamed (logbook.go) and refuseAmbiguous; taken road -> exit 3 via TakenError. Tests internal/cli/roads_test.go.
- **2026-11-03 23:12 · berkc** — Step 7 validate: road_duplicate warning per duplicate (Path = the older road's ref); road_unreadable warning for a non-ErrNoRefs load error; ErrNoRefs silently skipped. Test TestValidateReportsAMilestoneInTwoRoads writes the second road with gitref.Repo.WriteRoad to simulate a merge.
- **2026-11-03 23:17 · berkc** — Step 8 TUI: layerTop 1->3 (header row at y=0). onRoad target per lane = header box over the lane's first column (1 row). Plan's 'Road-n' numbering counts lanes with no road. Enter on header opens stageRoadName (one field, pre-filled with the label); unnamed lane -> road.Create with every bubble in the lane; esc writes nothing. Changed behaviour: '↑ on a top' used to stay put (TestUpOnTheTopRowStays), now reaches the header; the test is updated to say so. Tests use newRemoteModel (bare remote) since the TUI Model holds a concrete *refsync.Syncer.
- **2026-11-03 23:21 · berkc** — Steps 9-10: advice text rewritten in milestones.go Long help, milestone.go template + package doc (package doc said unfinished moves to the next group: now false, so changed), epic.go package doc. Docs: README Commands block (TestEveryCommandIsDocumented needs a line per command), Features bullet, keys line; COMMANDS.md rows; release notes file KQQD1H.md.
- **2026-11-03 23:28 · berkc** — critique 1 (first pass, whole diff read): (1) core/refsync/road.go:82 rebaseRoad is a renamed copy of rebaseEpic (core/refsync/epic.go:89) - fold both into one refsync function parametrised by the kind's outbox/gitref/merge funcs, so the lost-race merge exists once. (2) core/road/road.go Owner is unused outside its test; Layout computes the same map (layout.go roadOf) - remove it. Let stand: separate core/road package (plan note 23:02), gitref/outbox mirrors, Layout/TUI/CLI shape, validate check inline. Next pass reads only these two.
- **2026-11-03 23:30 · berkc** — critique 2 fixed: rebaseEpic and rebaseRoad now both call Syncer.rebaseRef (core/refsync/rebase.go) with a refKind of func pieces (pending, queue, drop, record, readAt, read, write, merge); the wrappers at the end of core/refsync/epic.go and road.go pass epic.Merge / road.Merge and the Box/Repo methods. rebaseAttempts moved to rebase.go. Owner deleted from core/road/road.go with its test assertion; no caller anywhere (grep). No DoD proof named Owner or a moved line, so no dod re-proof. Epic behaviour: no refsync test covers an epic lost race (only road_test.go TestAConcurrentRoadListingIsMergedNotLost covers the road one), so epic equivalence rests on the line-by-line move plus go test ./core/refsync ./core/epic ./core/road (exit 0).
- **2026-11-03 23:32 · berkc** — critique 2: read only commit 94792682 against the two critique-1 findings; both resolved (rebase.go rebaseRef shared by epic/road; Owner gone, grep clean; go vet refsync/road clean). No new findings; next pass need not re-read critique scope.
- **2026-11-03 23:34 · berkc** — optimize: one edit (roadJSON takes the names map; ls hoists it). Considered and left: core/road duplicates core/epic's line-file mechanics (extracting would touch epic/milestone, not a cleanup); header x formula twice in layerdraw.go; harmless nil guard in tui reload. go test ./internal/cli -run 'Road|Validate' green.
- **2026-11-03 23:37 · berkc** — testing 04.11: gezeigt auf Scratch-Board (bare remote, HOME isoliert, Binary aus dem Branch): TUI Kopfzeile 'Auth v2 | Web | Road-1'; delta ohne Road steht in der Lane seines Vorgaengers gamma (Web); beta in zwei Roads (per git gepflanzt) wird von auth (aelter) gezeichnet. Beobachtet, kein Fehler dieses Tickets: Ctrl-U leert das Namensfeld nicht (Backspace geht); 'road ls' holt nicht selbst vom Remote - eine Road eines anderen Klons erscheint nach dem naechsten holenden Befehl (z.B. jaira list), im Fixture zeigte 'epic ls' ein frisches Epic ebenso nicht.
- **2026-11-03 23:43 · berkc** — review (fresh context): read the whole diff of the 12 commits (count matches git log origin/HEAD..HEAD), vet + tests of touched packages green. No blocker. Notes: stale frontmatter definition-of-done text; no epic lost-race test after rebaseRef refactor; road ls does not fetch; Ctrl-U in name field; road/epic line-file duplication.
- **2026-11-23 22:53 · berkc** — Merged origin/master (913 commits). Conflicts gitref.go/validate.go purely additive (roads + master's people ref / milestones_tracked). epic.go: master changed rebaseEpic (oursLease kept on requeue, y.fetch, queue with lease, dirty=true); ported into the shared rebaseRef in core/refsync/rebase.go so roads get the same fix; dropped refKind.record, now unused. No overlapping road work on master.
- **2026-11-23 22:58 · berkc** — Abnahme 23.11.2026, nach Merge c7b4f9fe: review-check Schritt 4 stimmt nicht mit dem Verhalten ueberein. Mit b after a und a in Road web legt 'jaira road create other b' die Road an (exit 0), schon vor dem Merge (6b8b832b gleich). exit 3 kommt nur fuer einen Milestone, der direkt in einer anderen Road steht ('road create third a'). Offen fuer die Person: b haengt per after: in der Lane von web, steht aber in Road other - Fehler oder erlaubt?
