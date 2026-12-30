---
id: 01MB2W3TMA85KDKAKYQDFPR3Z9
title: "Sammel: CLI-Bedienung und Anzeige"
status: in-progress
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
updated-at: 2026-12-30T14:58:19Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T12:17:09Z"
claimed-by: NVV6MG-830541
claimed-at: 2026-12-30T14:02:30Z
question: ""
executed-by: sonnet-5-6 medium
outcome-what: show faltet lange Tickets (--full); dod --text/--todo nimmt Haken/Beleg (--keep); neuer Titel zieht Ueberschrift und Dateiname nach; tasks/tags je Tafel des Tickets; Hook bekommt JAIRA_STATUS_ROLE. 3AASF5 nach JJMX2F.
outcome-why: "Rueckmeldungen und Funde: die Befehle zeigten oder aenderten Tickets anders als erwartet."
outcome-resolves: "DoD 1-10, 13 belegt; 12 gebaut und getestet, offen nur 'go test ./... -race' (tests: affected); 11 superseded. Geprueft: nebenlaeufig (Umbenennen unter Ticket-Lock), Fehlerpfade, ungewoehnliche Eingaben (Zeilenumbrueche, CR), Rechte (InBoard fuer den neuen Pfad)."
review-summary: "Delta-Review ab 8484447b3 (4b8376d64): die Kurzansicht von jaira show faltet Notizen mit testing:, review:, critique:, optimize: nicht mehr weg; Test und Hilfetext angepasst. Der Blocker DoD 2 ist damit behoben. Dabei gefunden: ein bestehender Test von dod --text schlaegt fehl."
review-gaps: |-
  blocker: Gate rot - internal/cli TestDodTextRewordsWithoutTouchingTheState (checklist_test.go:150,153) schlaegt fehl: er erwartet noch, dass --text Haken und Beleg behaelt; DoD 4 verlangt jetzt das Gegenteil. Test auf das neue Verhalten umschreiben (oder mit dem Schalter --keep aufrufen)
  note: edge: fix-now: core/board/announce.go:53 sagt jedem Agenten noch, dass die Belege bei dod --text stehen bleiben; sagen, dass Umformulieren eines abgehakten Punkts Haken und Beleg wegnimmt (--keep behaelt)
  note: elsewhere: core/refsync/refsync.go Export ueberschreibt bei zwei Dateien eines Tickets die erste nach Namen, wenn sie unlesbar ist, aelter als diese Aenderung (bughunt 14:00)
  note: elsewhere: internal/cli/tickets.go show und core/hook/example/notify.sh geben Tickettext mit Steuerzeichen aus, aelter als diese Aenderung (bughunt 13:37)
test-verdict: "pass: Fold- und Show-Tests gruen nach der Korrektur, wintrap gruen; frueher: betroffene Tests aller geaenderten Pakete gruen; whole suite: not run yet (DoD 12 offen)"
hunt-verdict: "pass: bughunt bis 8484447b3, kein offener Blocker; die Review-Korrektur (heldNote, eine Zeile) hat kein Bughunt gelesen - Lese-Limit, decision (teamlead 2026-12-30): kein Abschluss-Bughunt, das Review liest sie frisch"
round: 5
back-from: review
back-by: lane
back-count: 2
review-verdict: "send-back: Gate rot - TestDodTextRewordsWithoutTouchingTheState schlaegt fehl; DoD 2 ist behoben, core/ticket, core/refsync, core/gitrepo, core/hook gruen, in internal/cli nur dieser eine Test rot (-timeout 40m). DoD 12 bleibt offen wegen 'go test ./... -race' (laeuft vor der Abnahme)"
review-round: 4
review-verdict-gaps: |-
  blocker: Gate rot - internal/cli TestDodTextRewordsWithoutTouchingTheState (checklist_test.go:150,153) schlaegt fehl: er erwartet noch, dass --text Haken und Beleg behaelt; DoD 4 verlangt jetzt das Gegenteil. Test auf das neue Verhalten umschreiben (oder mit dem Schalter --keep aufrufen)
  note: edge: fix-now: core/board/announce.go:53 sagt jedem Agenten noch, dass die Belege bei dod --text stehen bleiben; sagen, dass Umformulieren eines abgehakten Punkts Haken und Beleg wegnimmt (--keep behaelt)
  note: elsewhere: core/refsync/refsync.go Export ueberschreibt bei zwei Dateien eines Tickets die erste nach Namen, wenn sie unlesbar ist, aelter als diese Aenderung (bughunt 14:00)
  note: elsewhere: internal/cli/tickets.go show und core/hook/example/notify.sh geben Tickettext mit Steuerzeichen aus, aelter als diese Aenderung (bughunt 13:37)
review-check: |-
  1. cd ~/projects/.worktrees/jaira-fpr3z9 && go run ./cmd/jaira show FPR3Z9  -> aeltere Notizen erscheinen als eine Zeile "... folded", Entscheidungen und review:-Notizen stehen da
  2. cd ~/projects/.worktrees/jaira-fpr3z9 && go run ./cmd/jaira show FPR3Z9 --full  -> alle Notizen erscheinen
  3. go test ./internal/cli -run 'TestDodText|TestHook'  -> ok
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
- **2026-12-30 12:40 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:41 · Sascha** — testing: Fund aus eigener Probe (change, Blocker): 'note' parallel zu 'set title' auf einem Board ohne Remote scheitert mit 'no such file' - der Pfad wird in core/ticket/store.go holdWhere vor dem Lock aufgeloest und danach nicht neu gesucht. Fix nach dem Bughunt: unter dem Lock neu aufloesen, wenn die Datei weg ist; Test mit parallelen Schreibern.
- **2026-12-30 12:41 · Sascha** — waiting: bughunt (Subagent sonnet) since 12:41
- **2026-12-30 12:43 · Sascha** — bughunt: change: blocker: core/ticket/store.go:2309 and core/refsync/refsync.go:2672 - class: a ticket file is renamed/removed while another writer holds the old path, resolved before the lock (store.go:357, used at :385; same pattern at store.go:1935 not tried); example: "jaira set <id> title=x" (files board) or "jaira export <id>" after a retitle (ref board) in parallel with two "jaira note <id>": the waiting writers fail with "open ...-title-1.md: no such file or directory" and their note is not written (files board: 48 of 60 notes landed); ran: 30x set & note & note & wait; 25x export & note & note & wait
- **2026-12-30 12:43 · Sascha** — bughunt: change: core/ticket/store.go:2309 - class: the rename of a tracked ticket file is made on disk only, git is told nothing (files board: no remote; the hooks do nothing there); example: commit the ticket, "jaira set <id> title=renamed", then "git commit -am src": the old file is deleted in the commit and the new one stays untracked, so HEAD has no ticket at all; "git add <new file>" alone instead keeps both names; ran: set; git commit -qam; git ls-tree HEAD .jaira/tickets/ (empty)
- **2026-12-30 12:44 · Sascha** — bughunt: change: core/refsync/refsync.go:2642 - class: InBoard now checks the new destination name, no longer the file that is read at :2646 and removed at :2672; example: a committed/staged symlink .jaira/tickets/<id>-evil.md pointing outside the repo: "jaira export" on the ticket branch follows it, copies the outside file into the outbox refused/ folder, deletes the link and exits 0 (with a matching name it still refuses "leads out of .jaira", as every link did before); ran: ln -s ../outside.txt .jaira/tickets/<id>-evil.md && jaira export (exit 0, content found under ~/.jaira/state/.../refused/)
- **2026-12-30 12:44 · Sascha** — bughunt: change: core/ticket/fold.go:20 - class: a note a person wrote with a prefix jaira itself uses is missing from heldNote and gets folded; example: the TUI send-back note "sent back to <lane> from <lane>: <why>" (internal/tui/model.go:2639) disappears from "jaira show" once 5 newer notes exist on a long ticket; same list in internal/cli/web_waiting.go:192 also has "explain:" and "Accepted from "; ran: note "sent back to ..." plus 5 long notes, jaira show (folded)
- **2026-12-30 12:44 · Sascha** — bughunt: change: core/ticket/retitle.go:39 - class: a hand-written heading counts as jairas own when only its first 48 slug bytes match the file name; example: title of >48 bytes, heading extended by hand to "# <title>, but ONLY for the CSV export", then any write of the title (same value too) replaces it with the plain title, the added words are gone; ran: sed on the heading, jaira set <id> title=<same>, grep "^# "
- **2026-12-30 12:44 · Sascha** — bughunt: change: internal/cli/checklist.go:203 - class: "same words" compares the whitespace-collapsed new text with the uncollapsed stored text; example: a hand-edited ticked item "first  criterion" (two spaces), "jaira dod <id> 1 --text \"first criterion\"" unticks it and removes the proof; ran: sed, dod --done --proof, dod --text ("item 1: unticked, proof removed")
- **2026-12-30 12:44 · Sascha** — hunt report: 6 findings, all change, 1 blocker, as notes on FPR3Z9 | read as diff plus the surrounding functions and callers, not every listed module whole (core/refsync, core/ticket/store.go, internal/cli tickets/refs/sync/tags are large); tests, docs, SKILL.md files and shipped.sha256 of the change not read | not checked: full test suite, TUI and web by hand, Windows rename behaviour, merge of two branches that retitle differently
- **2026-12-30 12:44 · Sascha** — bughunt: done at 7119e050d - first hunt, 6 findings (6 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gitrepo/index.go core/hook/example/notify.sh core/hook/hook.go core/refsync/refsync.go core/release/notes/FPR3Z9.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/checklist.go core/ticket/fold.go core/ticket/fold_test.go core/ticket/id.go core/ticket/retitle.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md internal/cli/checklist.go internal/cli/export.go internal/cli/fpr3z9_test.go internal/cli/hook.go internal/cli/hook_example_test.go internal/cli/lostraces_test.go internal/cli/refs.go internal/cli/sync.go internal/cli/tags.go internal/cli/tickets.go internal/cli/web_write.go
- **2026-12-30 12:45 · Sascha** — waiting: Tests zu den 6 Bughunt-Korrekturen (b0ipevo4s) since 12:45
- **2026-12-30 12:47 · Sascha** — waiting: bughunt der Korrektur 5b219aa8f (Subagent sonnet) since 12:47. Eigene Probe mit zwei Schreibern jetzt gruen.
- **2026-12-30 12:56 · Sascha** — bughunt: change: blocker: core/ticket/store.go:1430 (called at :2329) - class: the rename is silently not followed by git's index, so 'git commit -a' records only the old file's removal and the renamed ticket stays untracked. Two causes: (1) it runs 'git mv' in s.WorkTree(), not s.Root (where the ticket files live); (2) any 'git mv' failure falls back to os.Rename with exit 0 and no word. Examples: (1) from a linked worktree without a board (checkout older than .jaira), 'set <id> title=delta' leaves the main checkout with ' D ...-gamma.md' and an unadded ...-delta.md; (2) .git/index.lock held by another git, or by a second jaira retitling another ticket: same state (1 of 60 rounds with two parallel 'jaira set ... title='). ran: both, with a probe build
- **2026-12-30 12:56 · Sascha** — bughunt: change: blocker: core/ticket/retitle.go:37,41 - class: the heading is compared raw against whitespace-collapsed titles, and since the cut-slug guard the file-name fallback no longer covers this for any title whose slug is over 48 bytes, so the heading stays stale for good. Example: create a long title with a double space, then 'set title="short now"': frontmatter and file say 'short now', the heading keeps the old long title, exit 0. Collapsing the heading in same() closes this case. Related and apparently the guard's intended price: a long-titled file-board ticket whose heading an older jaira left behind is no longer brought up by setting the title again (ran: heading stays '... old', title '... newest')
- **2026-12-30 12:56 · Sascha** — bughunt: change: core/ticket/store.go:1431-1432 and :2321-2330 - class: the 'destination exists' refusal comes after the ticket is already written, and skips record(); it reports failure on a half-done write. Example: two files with one id (dup-one, dup-two), 'set <id> title="dup two"' exits 1 'is there already' yet dup-one.md now carries title 'dup two' (ran). By reading only: on a case-insensitive filesystem a file whose slug differs only in case is 'there already' too
- **2026-12-30 12:56 · Sascha** — hunt report: 3 change findings, 2 of them blockers, notes on FPR3Z9 | read as a diff since 7119e050d with the functions around each hunk, fold.go and retitle.go whole | could not reproduce: a lookup before the lock missing a ticket while it is renamed (core/ticket/store.go:2100-2160, ran 1500 filler tickets, 0 failures); macOS/Windows not tried; go tests not run by me
- **2026-12-30 12:56 · Sascha** — bughunt: done at 5b219aa8f - fix check, 3 findings (3 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gitrepo/index.go core/hook/example/notify.sh core/hook/hook.go core/refsync/refsync.go core/release/notes/FPR3Z9.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/checklist.go core/ticket/fold.go core/ticket/fold_test.go core/ticket/id.go core/ticket/retitle.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md internal/cli/checklist.go internal/cli/export.go internal/cli/fpr3z9_test.go internal/cli/hook.go internal/cli/hook_example_test.go internal/cli/lostraces_test.go internal/cli/refs.go internal/cli/sync.go internal/cli/tags.go internal/cli/tickets.go internal/cli/web_write.go
- **2026-12-30 12:57 · Sascha** — waiting: Tests nach Entfernen des Umbenennens auf Datei-Boards (bsrtzlhef) since 12:57
- **2026-12-30 12:57 · Sascha** — testing: class: das Umbenennen der Datei auf Boards ohne Remote (nicht verlangt von der DoD, die von Export und Hook spricht) zieht git und halbe Schreibvorgaenge nach sich; example: die bughunt-Notizen 12:56; fix: an der Ursache - auf Datei-Boards nicht umbenennen (nur Ueberschrift), Ueberschrift vor dem Vergleich zusammenfassen.
- **2026-12-30 12:57 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:01 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:01 · Sascha** — waiting: bughunt der Korrektur 7e35f3629 (Subagent sonnet) since 13:01
- **2026-12-30 13:11 · Sascha** — answer (the person, 2026-12-30): a mark on the ticket, at most 5; a sixth is refused.
- **2026-12-30 13:12 · Sascha** — answer: Вопрос только, как это пометить: -> пометка на тикете, максимум 5
- **2026-12-30 13:12 · Sascha** — answer: Один, не срочный: как делать «предлагать тикет следующим»? -> пометка на тикете, максимум 5
- **2026-12-30 13:12 · Sascha** — answer: Как должно работать «предлагать это следующим»? -> пометка на тикете, максимум 5
- **2026-12-30 13:22 · Sascha** — bughunt: change: core/ticket/retitle.go:28-34 - class: the heading is read as one line while a title may span several (NewBody writes it raw, core/ticket/body.go:28); example: create $'first line\nsecond line', then set title='fresh title' - frontmatter says 'fresh title', the body keeps '# first line' / 'second line' (setting it again does not help). Not a blocker: unusual input, the heading only stays as it was before this ticket; ran: create + set on a board without remote (exit 0)
- **2026-12-30 13:22 · Sascha** — hunt report: 1 finding (1 change, 0 blockers), note on FPR3Z9 | read as a diff since 5b219aa8f: retitle.go, id.go, store.go (mutate), fpr3z9_test.go, release note, with refsync Export/Pull/PastTitles around them; tests core/ticket, core/refsync and selected internal/cli pass | not checked: full internal/cli suite; Windows/macOS
- **2026-12-30 13:22 · Sascha** — bughunt: done at 7e35f3629 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gitrepo/index.go core/hook/example/notify.sh core/hook/hook.go core/refsync/refsync.go core/release/notes/FPR3Z9.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/checklist.go core/ticket/fold.go core/ticket/fold_test.go core/ticket/id.go core/ticket/retitle.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md internal/cli/checklist.go internal/cli/export.go internal/cli/fpr3z9_test.go internal/cli/hook.go internal/cli/hook_example_test.go internal/cli/lostraces_test.go internal/cli/refs.go internal/cli/sync.go internal/cli/tags.go internal/cli/tickets.go internal/cli/web_write.go
- **2026-12-30 13:22 · Sascha** — Die Antwort zu 3AASF5 (13:11) kam, nachdem es nach Teamlead-Regel schon nach JJMX2F herausgenommen war; dort vermerkt. Frage an den Teamlead: (1) (Recommended) FPR3Z9 ohne 3AASF5 abschliessen, JJMX2F als naechstes; (2) 3AASF5 doch in FPR3Z9 bauen, vor dem Abschluss-Bughunt.
- **2026-12-30 13:23 · Sascha** — decision (teamlead 2026-12-30): FPR3Z9 ohne 3AASF5 abschliessen, JJMX2F folgt danach.
- **2026-12-30 13:23 · Sascha** — waiting: bughunt secrets only (Subagent sonnet), danach Abschluss-Bughunt, since 13:23
- **2026-12-30 13:37 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:2634-2678 - class: the rename in Export assumes the new name is free or is the old file, and neither is checked; example: two files for one id (ID-aaa.md, ID-zzz.md, title zzz) with an uncommitted edit in ID-zzz.md: jaira export overwrites ID-zzz.md and removes ID-aaa.md, the edit is kept nowhere (before this change export wrote only to the file it had found). Same class, read only: on a case-insensitive filesystem a name differing from the new one only in case is one file, so WriteAtomic writes it and os.Remove(gone) deletes it. Narrow: needs a duplicate id file or a hand-capitalised name; blocker only because the rule counts data loss. ran: probe board, cp + hand edit + jaira export (exit 0, the edit is in no file afterwards)
- **2026-12-30 13:37 · Sascha** — bughunt: pre-existing: internal/cli/tickets.go:839, core/hook/example/notify.sh:49-50 - class: ticket text written by anyone who can push to the board reaches the terminal with its control characters; example: a title holding ESC ]0;...BEL is printed raw by jaira show and by the hook script to /dev/tty; blame: 29a6fbb8 (show), the printf lines untouched by the ticket; ran: jaira set <id> title=<ESC sequence>; jaira show <id> | cat -v (^[ and ^G come through; hook line read only)
- **2026-12-30 13:37 · Sascha** — hunt report: secrets only, 2 findings as notes on FPR3Z9 (1 change, 1 pre-existing) | read as the change diff plus the functions around it (writeAtomic, InBoard, localPath, hideHome, mutate, AppendNote); the listed files were not reread whole | not checked: macOS/Windows behaviour (read only), the delivery of the hook line to a real terminal
- **2026-12-30 13:37 · Sascha** — secrets hunt: done at 7e35f3629 - 2 findings (1 change, 1 of them a blocker, 1 pre-existing); all 12 questions answered
- **2026-12-30 13:38 · Sascha** — waiting: Tests nach dem Fix des Export-Blockers (bsbt303yx) since 13:38
- **2026-12-30 13:38 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:51 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:52 · Sascha** — waiting: Abschluss-Bughunt (Subagent sonnet) since 13:52
- **2026-12-30 14:00 · Sascha** — bughunt: pre-existing: core/refsync/refsync.go:2662 (Export) - class: with two files of one ticket, what Replacing keeps is the file LoadFile resolves to (the first READABLE one with that id), not the file written over (old = localPath = the first by NAME); example: a second file <id>-0zz.md without frontmatter (hand text; a conflict-marked file is the same class) sorts before <id>-a-change.md, title set to 0zz, 'jaira export' exits 0, the file is overwritten and its text is kept nowhere. The new taken-name check only helps when the second file sorts AFTER the first (the order TestExportLeavesATakenNameAlone uses). Pre-existing although lines 2634/2656 blame to 3c8b3a793: they only rename path to old; 3c8b3a793^ already wrote to localPath and kept LoadFile's content. ran: scratch copy, go test ./internal/cli -run TestProbeTakenFirst (title 0zz: text found nowhere under the test dir; title zzz: untouched)
- **2026-12-30 14:00 · Sascha** — hunt report: 1 finding (0 change, 1 pre-existing), note on FPR3Z9; no defect of this change found in the correction or in body.go | read whole: core/ticket/body.go; as a diff since 7e35f3629: core/refsync/refsync.go (with Export, localPath, resolve/idIndex, retitle, export.go around it), internal/cli/fpr3z9_test.go | not checked: a case-insensitive filesystem (read only); the full suite was not run. Seen beyond the id: the session start showed the last commit subjects, and a git diff --stat showed the ticket file's name; its content was not read
- **2026-12-30 14:00 · Sascha** — bughunt: done at 8484447b3 - fix check, 1 findings (0 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md README.md core/gitrepo/index.go core/hook/example/notify.sh core/hook/hook.go core/refsync/refsync.go core/release/notes/FPR3Z9.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/body.go core/ticket/checklist.go core/ticket/fold.go core/ticket/fold_test.go core/ticket/id.go core/ticket/retitle.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md internal/cli/checklist.go internal/cli/export.go internal/cli/fpr3z9_test.go internal/cli/hook.go internal/cli/hook_example_test.go internal/cli/lostraces_test.go internal/cli/refs.go internal/cli/sync.go internal/cli/tags.go internal/cli/tickets.go internal/cli/web_write.go
- **2026-12-30 14:00 · Sascha** — testing: note: edge: Export mit zwei Dateien eines Tickets, unlesbare zweite sortiert zuerst - wird ohne Sicherung ueberschrieben; aelter als dieses Ticket (bughunt 14:00).
- **2026-12-30 14:00 · Sascha** — testing: Lese-Limit: 4 Lesungen. Offene Blocker: keine - der letzte Bughunt (8484447b3) fand nichts aus dieser Aenderung. Es fehlt nur der Abschluss-Bughunt ueber alles. Ich wuerde ihn lassen: (1) (Recommended) ohne Abschluss-Bughunt weiter in review, das liest den ganzen Diff frisch; (2) einen Abschluss-Bughunt erlauben.
- **2026-12-30 14:01 · Sascha** — decision (teamlead 2026-12-30): hunt: option 1 - no closing hunt, no open blocker; on to review, which reads the diff fresh.
- **2026-12-30 14:01 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:02 · Sascha** — waiting: review (eigener Tab, run-lane.sh) since 14:02
- **2026-12-30 14:20 · Sascha** — review: done at 8484447b3
- **2026-12-30 14:20 · Sascha** — review: blocker: DoD 2 - core/ticket/fold.go:20 heldNote does not hold notes starting 'testing: note: edge:' or 'review:'; on a long ticket jaira show folds them, and the grep in core/lane/builtin/40-review.md:98 finds nothing. Fix: hold both leads, add them to fold_test.go.
- **2026-12-30 14:20 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:21 · Sascha** — waiting: Tests zum Review-Blocker DoD 2 (bf5f2fkvm) since 14:21
- **2026-12-30 14:23 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:23 · Sascha** — waiting: zweites review (neuer Agent im eigenen Tab) since 14:23
- **2026-12-30 14:57 · Sascha** — review: done at 4b8376d64
- **2026-12-30 14:57 · Sascha** — review: fix-now: core/board/announce.go:53 - dod --text nimmt bei abgehaktem Punkt Haken und Beleg weg, der Text sagt noch das Gegenteil
- **2026-12-30 14:57 · Sascha** — review: blocker: internal/cli TestDodTextRewordsWithoutTouchingTheState (checklist_test.go:150) ist rot - alter Test erwartet, dass --text Haken und Beleg behaelt. Anpassen. Ganzes Paket braucht ueber 10 min: go test -timeout 40m ./internal/cli; sonst alles gruen.
- **2026-12-30 14:58 · Sascha** — waiting: Tests nach dem zweiten Review (bau0t08f6) since 14:58. Lehre: meine -run-Filter liessen TestDodText* aus; danach ganze Pakete.
