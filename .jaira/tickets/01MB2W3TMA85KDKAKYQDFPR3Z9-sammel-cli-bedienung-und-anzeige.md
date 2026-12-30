---
id: 01MB2W3TMA85KDKAKYQDFPR3Z9
title: "Sammel: CLI-Bedienung und Anzeige"
status: optimize
ready: true
creator: Sascha
assignee: Sascha
goal: "Die Befehle zeigen und aendern Tickets so, wie man es erwartet."
context: |
  Zusammengelegt am 2026-12-30 auf Wunsch der Person: was zusammen gemacht werden kann, wird zusammen gemacht (ein Worker, ein Review, ein PR).
  Jeder Teil unten war ein eigenes Ticket; die Punkte der Checkliste tragen seine Nummer.

  ## S7YPBK - 'jaira show' zeigt ein langes Ticket zuerst kurz
  Ziel: Ein Agent liest von einem Ticket, was er braucht, nicht den ganzen Verlauf.
  Rueckmeldung eines anderen Teamleads vom 2026-12-28: Tickets haben dort im Median rund 2600 Woerter, das laengste 14000. Hier an 60 Tickets aus dem Logbook gemessen: Median 2365, das laengste 26467. Wer 'jaira show' ausfuehrt, liest alles.

  ## EJNK5X - 'jaira dod --text' nimmt den Haken weg, wenn sich ein Punkt aendert
  Ziel: Ein geaenderter Punkt der Definition of Done gilt erst wieder als erfuellt, wenn er neu belegt ist.
  Rueckmeldung eines anderen Teamleads vom 2026-12-28: er aenderte drei Punkte nach einer Entscheidung der Person; alle drei blieben abgehakt, mit dem alten Beleg. '--todo --proof ""' nahm den Haken weg, der Beleg blieb stehen. So kommt ein Ticket mit einem nie geprueften Punkt durch das Gate.

  ## DREYNP - Ein neuer Titel aendert auch Ueberschrift und Dateinamen des Tickets
  Ziel: Nach 'jaira set <id> title=...' zeigt das Ticket ueberall den neuen Titel, auch im Pull Request.
  'jaira set <id> title=...' aendert nur das Frontmatter. Die Zeile '# Titel' im Text und der Dateiname behalten den alten Titel, und kein Befehl aendert sie.
  Anlass: ein anderer Teamlead hat am 2026-12-29 25 Tickets uebersetzt; die Merge Requests zeigen weiter die alte Sprache.
  Stellen: core/ticket/body.go (schreibt die Ueberschrift), core/ticket/id.go (Slug, Filename), 'jaira set', 'jaira export'.

  ## HXESAA - jaira tasks und jaira tags beurteilen erledigt nach den Lanes der fragenden Tafel
  Ziel: Ob ein Ticket offen oder erledigt ist, entscheiden in jaira tasks und jaira tags die Lanes seiner eigenen Tafel.
  Ein Ticket in der Terminal-Lane einer anderen Tafel wird als offen gezeigt und gezaehlt.
  Beispiel: Tafel docs hat die terminale Lane published; jaira tasks listet so ein Ticket als pending, jaira tags zaehlt es als offen.
  Stellen: internal/cli/sync.go:486, internal/cli/tags.go:133 (countTags). Vom Bughunt zu 2VSRB5 in einem Scratch-Repo nachgestellt (2026-12-30), aelter als 2VSRB5.
  Fuer Blocker ist es in 2VSRB5 geloest; lane.LanesOf(root) gibt die Lanes je Ticket.

  ## 3AASF5 - Die Tafel kann nicht sagen, was als naechstes vorgeschlagen werden soll
  Ziel: Ein Teamlead kann jaira fragen, welches Ticket vorzuschlagen ist, wenn Haende frei werden, und bekommt eine Antwort, die nicht bloss 'das aelteste' lautet
  Ein Prioritaetsfeld gibt es nicht. Was es gibt, zielt auf anderes:
  - blocked-by ist eine harte Abhaengigkeit; das Ticket faellt ganz aus actionable heraus.
  - follows sagt 'dieses nach jenem'.
  - sortByProgress in internal/cli/flow.go:511 ordnet nach drei Schluesseln in dieser Reihenfolge: Lane-Precedence, dann wer die Ausgabe der Lane noch schuldet vor dem, der sie schon geliefert hat, dann das aeltere Ticket zuerst. ULIDs sortieren nach Zeit, der letzte Schluessel ist also FIFO.
  - jaira next gibt das erste aus dieser Ordnung.
  Die Ordnung ist gut und absichtlich: Angefangenes fertigmachen, bevor Neues beginnt.
  Die Luecke liegt dahinter. Unter frischen, gleich weit gekommenen Tickets lautet die Antwort heute 'wer zuerst angelegt wurde'. Auf die Frage eines Teamleads - was schlage ich vor, wenn diese hier durch sind - ist das keine Antwort, sondern das Fehlen einer.
  Offene Frage fuer die Brainstorm-Lane, absichtlich nicht entschieden:
  Eine Skala (hoch/mittel/niedrig) ist der naheliegende Weg und der, der in jedem Tracker verrottet: nach zwei Monaten ist alles hoch und die Sortierung wieder sinnlos. Eine Skala ohne Knappheit ist keine Skala.
  Der Gegenvorschlag, der hier zu pruefen ist: kein Grad, sondern ein knappes Kennzeichen - eine Handvoll Tickets traegt 'vorschlagen, wenn Haende frei werden'. Binaer statt abgestuft. Eine Liste von fuenf kann nicht entwerten, wie 'hoch' entwertet.
  Was die Lane entscheiden muss: ob Knappheit erzwungen wird (eine Obergrenze, die jaira durchsetzt) oder nur sichtbar gemacht (zwanzig Kennzeichen sind sofort als kaputt erkennbar). Erzwingen ist ehrlicher und aergert; Sichtbarmachen ist billiger und wird ignoriert.
  Zweitens: ob das Kennzeichen im Ticket steht oder in einer eigenen Datei. Im Ticket heisst, jede Umpriorisierung ist ein Ticket-Commit; in einer Datei heisst, die Reihenfolge ist eine Sache und nicht zwanzig.
  Nicht Teil dieses Tickets: die bestehende Ordnung in sortByProgress umbauen. Angefangenes zuerst bleibt.

  ## 3MJNYS - Das Hook-Beispiel liest die Lane-Rollen aus dem Board statt sie hart zu kennen
  Ziel: Das von 'jaira hook example' gedruckte Skript entscheidet anhand der Board-Lanes, welcher Lane-Wechsel einen Ton verdient, damit es auch auf einem Board mit eigenen Lane-Namen klingelt.
  Das Beispielskript aus core/hook/example/notify.sh nennt die Lanes 'human', 'signoff' und 'done' im Klartext.
  Auf einem Board, dessen Lanes anders heissen, ist es dadurch stumm - und zwar ohne Fehler, also merkt es niemand.
  Die Information gibt es im Binary bereits: core/lane kennt pro Lane, ob sie einem Menschen gehoert (requires-human-exit) und ob sie terminal ist.
  Sie kommt nur nicht heraus: 'jaira lanes --json' gibt requires-question und requires-human-exit nicht aus (geprueft am 2026-09-13). Ein Skript kann die Rolle einer Lane also nicht erfragen.
  Zwei Wege sind offen: entweder 'jaira lanes --json' um die Rollen-Felder erweitern und das Skript sie lesen lassen, oder jaira uebergibt dem Hook gleich eine Variable wie JAIRA_STATUS_ROLE. Der zweite Weg aendert den Hook-Vertrag in core/hook/hook.go und war in Ticket Y0A7DT ausdruecklich ausgeschlossen.
  Nicht Teil davon: an der Ton-Regel selbst etwas aendern. Ein Ton gehoert weiter nur dem Zustand, in dem sich ohne den Menschen nichts bewegt.
definition-of-done: "[S7YPBK] Ueber einer Laengengrenze zeigt 'jaira show' Ziel, Kontext, DoD, offene Punkte und die letzten Notizen; abgeschlossene Runden sind auf eine Zeile gefaltet, mit dem Befehl fuer das Ganze; Test"
tags:
  - cli
  - core
  - gates
blocked-by: []
related: []
commits:
  - 3c8b3a793a4b5e62a2ad1375edee4c615de9f2f3
created-at: 2026-12-30T07:02:29Z
updated-at: 2026-12-30T12:39:17Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T12:17:09Z"
claimed-by: NVV6MG-2146652
claimed-at: 2026-12-30T12:17:40Z
question: ""
executed-by: sonnet-5-6 medium
outcome-what: show faltet lange Tickets (--full); dod --text/--todo nimmt Haken/Beleg (--keep); neuer Titel zieht Ueberschrift und Dateiname nach; tasks/tags je Tafel des Tickets; Hook bekommt JAIRA_STATUS_ROLE. 3AASF5 nach JJMX2F.
outcome-why: "Rueckmeldungen und Funde: die Befehle zeigten oder aenderten Tickets anders als erwartet."
outcome-resolves: "DoD 1-10, 13 belegt; 12 gebaut und getestet, offen nur 'go test ./... -race' (tests: affected); 11 superseded. Geprueft: nebenlaeufig (Umbenennen unter Ticket-Lock), Fehlerpfade, ungewoehnliche Eingaben (Zeilenumbrueche, CR), Rechte (InBoard fuer den neuen Pfad)."
review-summary: none
---

# Sammel: CLI-Bedienung und Anzeige

## Definition of Done

- [x] [S7YPBK] Ueber einer Laengengrenze zeigt 'jaira show' Ziel, Kontext, DoD, offene Punkte und die letzten Notizen; abgeschlossene Runden sind auf eine Zeile gefaltet, mit dem Befehl fuer das Ganze; Test
  proof: core/ticket/fold.go FoldNotes; internal/cli/tickets.go show; TestFoldNotes*
- [x] [S7YPBK] Offene Fragen, Entscheidungen einer Person und offene Funde werden nie gefaltet; Test
  proof: core/ticket/fold.go heldNote; TestFoldNotesKeepsNewestDecisionsQuestionsAndFindings
- [x] [S7YPBK] --json bleibt vollstaendig wie bisher; '--full' zeigt alles
  proof: internal/cli/tickets.go: folding only in the text path, --full flag; --json uses showJSON untouched
- [x] [EJNK5X] 'jaira dod <n> --text' an einem abgehakten Punkt nimmt Haken und Beleg weg und sagt es; der alte Beleg steht als Notiz am Ticket; Test
  proof: internal/cli/checklist.go reworded; TestDoDRewordAndTodoTakeTheProofAway/reword
- [x] [EJNK5X] Ein Schalter behaelt beides, fuer reine Schreibfehler; Test
  proof: flag --keep; TestDoDRewordAndTodoTakeTheProofAway/typo
- [x] [EJNK5X] '--todo' nimmt auch den Beleg weg; Test
  proof: internal/cli/checklist.go; TestDoDRewordAndTodoTakeTheProofAway/todo
- [x] [DREYNP] Setzt man den Titel und gleicht die Ueberschrift noch dem alten, wird sie mit geaendert; eine von Hand geaenderte bleibt; Test
  proof: core/ticket/retitle.go; TestNewTitleRenamesHeadingAndFileOfAFileBoard
- [x] [DREYNP] Der naechste Export und der Commit-Hook schreiben die Datei unter dem neuen Namen und nehmen die alte weg; zwei Dateien eines Tickets entstehen nie; Test
  proof: core/refsync/refsync.go Export; TestExportAndHookRenameTheFileOfARetitledTicket
- [x] [DREYNP] Tickets, deren Titel schon geaendert wurde, lassen sich mit demselben Befehl nachziehen; Test
  proof: core/ticket/retitle.go (file slug, ref history); TestNewTitleRenames..., TestSettingTheTitleAgainReadsTheRefHistory
- [x] [HXESAA] jaira tasks und jaira tags zaehlen ein Ticket in der Terminal-Lane seiner eigenen Tafel als erledigt; ein Test prueft beide Richtungen
  proof: internal/cli/tags.go finished; TestTasksAndTagsUseTheLanesOfTheTicketsOwnBoard
- [-] [3AASF5] Ein Teamlead kann per CLI erfragen, welches Ticket als naechstes vorzuschlagen ist, und die Antwort beruht auf mehr als dem Alter; jaira next und jaira list beruecksichtigen das Ergebnis; die gewaehlte Mechanik macht sichtbar oder verhindert, dass sie durch Ueberbenutzung wertlos wird; Angefangenes wird weiterhin vor Neuem fertiggemacht; eine Zeile in core/release/NOTES.md unter ## Unreleased; go test ./... -race gruen
  proof: herausgenommen (Teamlead 2026-12-30), eigenes Backlog-Ticket JJMX2F
- [ ] [3MJNYS] Das gedruckte Beispielskript klingelt auf einem Board mit umbenannten Lanes fuer die Lane, die einem Menschen gehoert, und bleibt fuer die Agenten-Lanes stumm; ein Test belegt das mit umbenannten Lanes; go test ./... -race gruen
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/FPR3Z9.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 12:16 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. Branch starts from feat/13aamn (accepted, not merged yet).
- **2026-12-30 12:18 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 12:18 · Sascha** — Frage zu 3AASF5 (Mechanik fuers Vorschlagen, im Ticket offen gelassen): (1) (Recommended) binaeres Kennzeichen 'suggest' im Ticket, von jaira auf 5 begrenzt (das sechste wird abgelehnt und nennt die fuenf); next/list ziehen es unter gleich weit Gekommenen vor. (2) dasselbe ohne Grenze, nur die Anzahl wird gezeigt. (3) eine geordnete Liste in eigener Datei .jaira/suggest, geteilt ueber git. Ich baue inzwischen die anderen fuenf Teile.
- **2026-12-30 12:24 · Sascha** — waiting: go test core/* und internal/cli (Hintergrund bcwhshy8l, bbovzalhr) in der jaira-Queue hinter M9JEDZ since 12:24. Code der fuenf Teile ist geschrieben, noch nicht committet; 3AASF5 wartet auf die Entscheidung.
- **2026-12-30 12:30 · Sascha** — waiting: go test internal/cli (b6p8dhgm7) und core (bcwhshy8l) in der jaira-Queue since 12:30. Erster Lauf: drei ungenutzte Variablen, behoben.
- **2026-12-30 12:38 · Sascha** — 3MJNYS (Punkt 12) gebaut: JAIRA_STATUS_ROLE (core/hook/hook.go), TestHookIsToldTheRoleOfRenamedLanes, TestHookExampleSoundsOnlyForThePersonsLanes. Punkt bleibt offen nur wegen 'go test ./... -race' (tests: affected: laeuft erst vor der Abnahme).
- **2026-12-30 12:38 · Sascha** — note: der generierte Agent-Block (core/board/announce.go, CLAUDE.md) sagt noch, --text lasse Belege stehen; bewusst nicht geaendert, sonst gilt jeder Block als veraltet. Und: eine Ueberschrift, die sich vom Dateinamen nur in Gross/Kleinschreibung oder Satzzeichen unterscheidet, gilt als von jaira geschrieben.
- **2026-12-30 12:38 · Sascha** — 3AASF5 herausgenommen: keine Entscheidung, als die anderen fuenf fertig waren; Frage und Optionen stehen auf JJMX2F. Teamlead-Nachricht 2026-12-30.
- **2026-12-30 12:38 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:39 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
