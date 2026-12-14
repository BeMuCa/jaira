---
id: 01M9SK2DVVGCJNXFCFKG8RAKZC
title: "Teamlead verliert Arbeit nach der Abnahme aus den Augen: keine Pflichten nach done, kein Wecker"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Was nach der Abnahme noch zu tun ist (z. B. Artefakt bauen, hochladen, Tag setzen), steht am Ticket und der Teamlead wird daran erinnert, bis es erledigt oder ausdrücklich abgegeben ist."
context: |-
  Was falsch ist: Ein Teamlead hat zugesagt, über Nacht ein Artefakt fertigzustellen und hochzuladen, und es nicht getan. Morgens fehlte es live.
  Ursachen: (1) Das Ticket war schon in done (Abnahme im Cockpit), die restlichen Schritte standen nirgends am Ticket – nur in einer Chat-Zusage. (2) Der Teamlead hat sie an den Worker delegiert und auf dessen Meldung gewartet; der Worker-Tab wurde nach dem Merge geschlossen (siehe 36VD0Q), die Meldung kam nie. (3) Die Teamlead-Sitzung war idle: kein Monitor, kein Wecker, keine Zeitgrenze. Niemand hat nachgesehen.
  (4) Ein Schritt (Erklärungen vertonen und hochladen) fehlte ganz in der Checkliste, die der Teamlead nach dem Merge abarbeitet.
  Ideen: am Ticket eine Liste 'nach done' (jaira dod --after-done?) die jaira logbook erst zulässt, wenn sie abgehakt ist; Cockpit zeigt offene Nach-done-Pflichten; die Teamlead-Rolle setzt bei jeder Zusage mit Wartezeit einen Wecker (ScheduleWakeup/Monitor) mit Frist und prüft danach selbst das Ergebnis statt auf Meldungen zu warten.
definition-of-done: "Ein Ticket kann Schritte 'nach der Abnahme' tragen; jaira logbook verweigert, solange einer offen ist (Test)"
tags:
  - cockpit
  - lanes
blocked-by: []
related: []
commits: []
created-at: 2026-12-14T06:15:35Z
updated-at: 2026-12-14T08:18:49Z
updated-by: Sascha
claimed-by: NX2CFP-93382
claimed-at: 2026-12-14T07:47:24Z
outcome-what: "Neue Body-Checkliste '## After done' (jaira dod --after-done), die jaira logbook auf jedem Weg (logbook <id>, --all, logbook-on-entry, Lane-Cap) blockiert, solange ein Schritt offen ist; after_done_items in show/list JSON und TUI; Cockpit-Overview zeigt 'Owed after done'; Teamlead-Skill: Wecker mit Frist + Ergebnis selbst prüfen."
outcome-why: "Nach-Abnahme-Zusagen standen nur im Chat; ein Teamlead hat ein Upload über Nacht versprochen, es nicht getan, und niemand hat nachgesehen."
outcome-resolves: "Was nach done noch zu tun ist, steht am Ticket, hält das Logbook auf und ist im Cockpit sichtbar; der Teamlead setzt Wecker und prüft selbst."
review-summary: none
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "hoisted the dash replacer in HeadingIn into a package var (core/ticket/schema.go dashAsSpace) — it was built twice per heading per name on every ticket parse; nothing else orphaned or duplicated by the fix round"
test-verdict: "pass: go build + go vet ./... green; go test -race -count=1 core/ticket internal/cli internal/tui core/role core/lane RC=0; full go test ./... RC=0 and claude plugin test 604 pass after rebase; DoD 1-3 verified in the tree (store.go Logbook/AfterDoneRefusal + tests, overview.ts/overview-pane.tsx + board.test.ts, teamlead SKILL section); scratch board: logbook with open after-done steps exits 3 and leaves the file, logbook --all leaves it and names it (rc 0), after --done + --superseded logbook files it; two parallel 'dod --after-done --add' both landed; 1 edge note (misleading 'could not be read' wording in the --all warning)"
hunt-verdict: "fail: bughunt done at 54cf1827a, 2 change: hand-written '## After-done' heading escapes the logbook gate (wrong result), lane cap skips owing tickets silently; 2 pre-existing noted for the person"
---

# Teamlead verliert Arbeit nach der Abnahme aus den Augen: keine Pflichten nach done, kein Wecker

## Definition of Done

- [x] Ein Ticket kann Schritte 'nach der Abnahme' tragen; jaira logbook verweigert, solange einer offen ist (Test)
  proof: core/ticket/store.go Logbook → Ticket.AfterDoneRefusal (schema.go); tests TestLogbookWaitsForTheAfterDoneChecklist, TestSweepsLeaveTicketsThatStillOweSomething, internal/cli TestLogbookRefusesUntilAfterDoneStepsAreKept
- [x] Das Cockpit zeigt Tickets mit offenen Nach-Abnahme-Schritten an
  proof: core/mod/builtin/jaira-cockpit/hooks/overview.ts overviewOf owed + overview-pane.tsx section 'Owed after done'; tests/board.test.ts 'an accepted ticket with open after-done steps heads the queue tab'
- [x] jaira-teamlead-Skill: jede Zusage mit Wartezeit bekommt einen Wecker mit Frist; nach Ablauf prüft der Teamlead das Ergebnis selbst (Dateizeit, Upload), nicht nur die Worker-Meldung
  proof: core/role/builtin/jaira-teamlead/SKILL.md section 'A promise with a wait gets an alarm and a check'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [ ] core/ticket: SectionAfterDone, Parser, AfterDoneItems, Clone; Store.Logbook verweigert bei offenen Items (typisierter Fehler)
- [x] Siblings: FileLane nennt und überspringt, TrimLane überspringt; CLI logbook <id> Exit + Text; dod --after-done; show/list JSON + Textausgabe
- [x] Cockpit Overview: Gruppe after done (overview.ts + pane + test)
- [x] jaira-teamlead SKILL: Wecker mit Frist + selbst prüfen; Nach-done-Schritte als --after-done
- [x] Release-Note core/release/notes/8RAKZC.md; Tests + Gates

## Progress
- **2026-12-14 07:47 · Sascha** — Sascha took this ticket over from as
- **2026-12-14 07:47 · Sascha** — parent session: uds:/run/user/1000/cc-socks/96191.sock
- **2026-12-14 07:47 · Sascha** — pull --steal: assignee 'as' ist Alexander Sacharov (Initialen), derselbe Mensch wie 'Sascha'
- **2026-12-14 07:48 · Sascha** — decision (worker): offene Entscheidungen selbst gesetzt, keine für die Person. (1) Format: eigene Body-Checkliste '## After done' (Aliase 'after acceptance', 'nach der abnahme'), parallel zu Plan/DoD; geschrieben mit 'jaira dod <id> --after-done --add ...', abgehakt mit 'jaira dod <id> <n> --after-done --done'. JSON-Feld after_done_items. Grund: gleiches Muster wie --plan, handeditierbar, kein neues Frontmatter. (2) 'ausdrücklich abgegeben' = [-] superseded mit --proof (wer/wohin), kein neuer Zustand. (3) Sperre sitzt in Store.Logbook, damit logbook <id>, logbook --all, logbook-on-entry und Lane-Cap alle gleich verweigern; --all/Doorway überspringen und nennen das Ticket, Cap überspringt es. Kein --force: superseded ist der Ausweg. (4) move nach done prüft die Liste NICHT – Nach-done-Schritte sind dort per Definition offen. (5) Cockpit: Overview-Pane bekommt Gruppe 'after done' aus jaira list --json.
- **2026-12-14 07:56 · Sascha** — Cockpit: Gruppe 'Owed after done' nur für Tickets in der Terminal-Lane (vorher sind die Schritte nicht fällig) und nur wenn nicht leer – sonst hätte jedes Board eine leere Überschrift und die bestehenden Label-Tests ändern sich. claude plugin test: 590 pass.
- **2026-12-14 08:00 · Sascha** — Nicht von mir: .jaira/lanes/in-progress.md, AGENTS.md, CLAUDE.md sind im Worktree durch ein jaira-Update geändert (Agent-Block 0.6.12) – bewusst NICHT mitcommittet. Vier Kategorien: Nebenläufigkeit – Prüfung in Store.Logbook liest den unter Lock geladenen Stand, keine neue Sperre; Fehlerpfade – FileLane prüft VOR dem Commit-Stempel, logbook <id> ebenso, TrimLane überspringt statt abzubrechen; Eingaben – Überschriften-Kollision geprüft (keine Alias enthält 'steps'/'plan'/'done when'), Test über 4 Schreibweisen; Rechte – nichts Neues von außen.
- **2026-12-14 08:00 · Sascha** — critique: (1) AfterDoneOpenError wird an drei Stellen von Hand gebaut – eine Methode am Ticket, die den Fehler oder nil liefert, in Store.Logbook, FileLane und logbookOut. (2) overview.ts: openOf([i]) > 0 → isOpen aus board.ts exportieren und direkt nutzen. Sonst: Form (eigene Checkliste wie Plan), Ort (Sperre in Store.Logbook) und Cockpit-Gruppe passen zum Bestand, nichts Spekulatives.
- **2026-12-14 08:05 · Sascha** — Rebase auf upstream/master (70 Commits, Bitte des Teamleads) ohne Konflikte; shipped.sha256 = upstream + 5 angehängte Zeilen (nicht per --write neu erzeugt, das hätte fremde Einträge umsortiert/entfernt). go test ./... grün, claude plugin test 604 pass. Critique-Fixes: AfterDoneRefusal() statt dreimal von Hand gebaut; isOpen exportiert.
- **2026-12-14 08:05 · Sascha** — critique (Runde 2): beide Befunde behoben (AfterDoneRefusal an allen drei Stellen, isOpen in overview.ts, Commit 7963197ef). Nichts weiter.
- **2026-12-14 08:06 · Sascha** — waiting: bughunt (background subagent) since 09:06
- **2026-12-14 08:08 · Sascha** — testing: note: edge: class: FileLane meldet übersprungene Tickets über PartialError, dessen Text 'N ticket(s) could not be read' lautet – für ein Ticket mit offenen After-done-Schritten (und vorher schon für eine Namenskollision) falsch; example: 'jaira logbook --all' auf Scratch-Board → 'warning: 1 ticket(s) could not be read: 1GNQEE still owes 2 after-done step(s) ...'; fix: FileLane eigenen Fehlertyp/Text 'N ticket(s) left on the board: ...' geben, Test über unlesbar/Kollision/owes.
- **2026-12-14 08:12 · Sascha** — bughunt: change: core/ticket/schema.go:546 - class: der After-done-Abschnitt wird nur an drei festen Teilstrings erkannt; jede andere Schreibweise fällt still aus dem Gate, und eine Überschrift mit dem Wort eines anderen Abschnitts zählt doppelt; example: '## After-done' (so nennt jaira den Abschnitt selbst: Kopfzeile von dod --after-done, Flag --after-done, Fehler 'this ticket has no after-done checklist') wird nicht erkannt - dod --after-done antwortet exit 3, jaira logbook legt das Ticket mit offenem Schritt ab (exit 0); '## After done steps' trifft zusätzlich planHeadings 'steps' (schema.go:540), offene Nach-done-Schritte zählen dann als offener Plan; kein Blocker, weil von der CLI geschriebene Tickets ('## After done', checklist.go:289) korrekt gegatet werden - nur handgeschriebene Überschriften; Vorbild für Varianten: dodHeadings führt 'definition of done' und 'definition-of-done'; ran: Scratch-Board, Überschrift per sed auf '## After-done', dod (exit 3) + logbook (exit 0, '- [ ] owed A' liegt im Logbook)
- **2026-12-14 08:12 · Sascha** — bughunt: change: core/ticket/trim.go:92 - class: ein Lane-Cap überspringt ein Ticket mit offenen After-done-Schritten stumm, die Release-Note (core/release/notes/8RAKZC.md Zeile 2) verspricht aber 'leave such a ticket on the board and name it'; FileLane nennt es (PartialError -> trim_error), TrimLane macht 'continue' ohne Spur; example: done-Lane mit holds: 1, älteres Ticket mit offenem Schritt, neues Ticket nach done verschoben -> Ausgabe nur 'Y9QGGK → done', --json '"trimmed": []' ohne trim_error, beide Tickets bleiben in done; kein Blocker (keine Daten verloren, Gate hält), aber Text und Verhalten widersprechen sich - entweder TrimLane meldet es wie FileLane, oder die Note sagt es anders; ran: Scratch-Board mit holds: 1, jaira move --to done (exit 0)
- **2026-12-14 08:12 · Sascha** — bughunt: pre-existing: core/ticket/store.go:581 - class: Store.Logbook liest, prüft und benennt die Datei um, ohne den Ticket-Lock (store.go:1735) zu nehmen, den Mutate hält; eine parallele Mutation schreibt danach per WriteAtomic auf den alten Pfad und erzeugt das Ticket auf dem Board neu, während es zugleich im Logbook liegt; das neue After-done-Gate erbt das: 'jaira dod <id> --after-done --add' parallel zu 'jaira logbook <id>' meldet exit 0, der Schritt steht nur auf der Board-Kopie, die Logbook-Kopie wurde ohne ihn abgelegt; example: logbook & (sleep 0.0x; dod --after-done --add) & wait -> 2/40 Läufe Ticket doppelt (Board + Logbook); dasselbe mit 'jaira note' statt dod -> 4/40 doppelt, also älter als 8RAKZC; blame: Load/Rename aus e8bbe2de6d/b93a85cc1c (vor dem Ticket); ran: Schleifenskript auf Scratch-Board
- **2026-12-14 08:12 · Sascha** — bughunt: pre-existing: core/ticket/checklist.go:239 - class: AddItem trimmt nur die Ränder des Textes und lässt Zeilenumbrüche im Inneren stehen (SetItemText/SetItemProof falten sie, AddItem nicht), so dass --add beliebige Struktur in den Body schreibt: Überschriften, weitere Checkboxen, auch bereits angehakte; example: jaira dod <id> --after-done --add $'upload video\n## Notes\nsee ticket' legt einen neuen Abschnitt '## Notes' an (exit 0), $'x\n- [x] y' fügt einem DoD einen angehakten Punkt ohne proof hinzu; blame: be1a330fee (vor dem Ticket); ran: Scratch-Board, dod --add mit Zeilenumbruch, jaira show --json
- **2026-12-14 08:12 · Sascha** — hunt report: 4 Funde, 2 change (beide kein Blocker: After-done-Überschrift nur in drei Schreibweisen erkannt; Lane-Cap überspringt stumm entgegen Release-Note), 2 pre-existing (Logbook ohne Ticket-Lock -> doppeltes Ticket, auch am After-done-Gate vorbei; AddItem lässt Zeilenumbrüche durch), alle als Notizen auf 8RAKZC | ganz gelesen: core/ticket (checklist.go, schema.go Checklist-Teil, store.go Logbook/Mutate/lock, trim.go, body.go AppendNote/Notes), core/lane/settle.go, core/move Settle-Aufruf, internal/cli checklist.go, logbook.go, flow.go Trim-Ausgabe, internal/tui view.go Checklist-Rendering, Cockpit overview.ts/overview-pane.tsx/board.ts isOpen/register.tsx openOverview; Doku-Dateien (SKILL.md, AGENTS.md, CLAUDE.md, lanes/in-progress.md, release note) gegen das Verhalten gelesen; erste Jagd, kein Diff-Lesen | nicht live geprüft: Cockpit-Overview im laufenden Claude (nur Code + list --json auf Scratch-Board, done-Tickets sind enthalten); TUI-Detailansicht nicht gestartet
- **2026-12-14 08:13 · Sascha** — bughunt: done at 54cf1827a - 4 findings (2 change, 2 pre-existing) in 8 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md AGENTS.md CLAUDE.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/overview.ts core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/8RAKZC.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 core/ticket/afterdone_test.go core/ticket/checklist.go core/ticket/schema.go core/ticket/store.go core/ticket/trim.go internal/cli/checklist.go internal/cli/logbook.go internal/cli/logbook_test.go internal/cli/tickets.go internal/tui/view.go
- **2026-12-14 08:13 · Sascha** — testing: class: Überschrift des After-done-Abschnitts nur an drei Teilstrings erkannt; example: '## After-done' (jairas eigener Name) → logbook legt Ticket mit offenem Schritt ab, '## After done steps' zählt auch als Plan; fix: Varianten mit Bindestrich, und eine After-done-Überschrift gehört keinem anderen Abschnitt – an der einen Stelle, die Überschriften zuordnet, Test über die Schreibweisen. Dazu (Ränder dieser Änderung): TrimLane meldet übersprungene Tickets wie FileLane; FileLane-Warnung nicht 'could not be read'.
- **2026-12-14 08:18 · Sascha** — Runde 2 in-progress: HeadingIn (schema.go) ist jetzt die eine Stelle, die Überschriften Abschnitten zuordnet (checklistUnder, checklistLineIndexes, sectionHeadingLine, TUI stripChecklistSections); Bindestrich/Unterstrich = Leerzeichen, eine After-done-Überschrift gehört keinem anderen Abschnitt. TrimLane gibt übersprungene Tickets als PartialError zurück (move: trim_error); PartialError.What = 'left on the board, not filed' für FileLane/TrimLane, sonst wie bisher 'could not be read'. Pre-existing Funde (Logbook ohne Ticket-Lock; AddItem lässt Zeilenumbrüche durch) bleiben Notizen für die Person. go test ./... RC=0.
- **2026-12-14 08:18 · Sascha** — critique (nach Hunt-Runde): beide change-Funde und der Wording-Rand an der Ursache behoben (HeadingIn als einzige Zuordnung, TrimLane/FileLane melden über PartialError.What). Nichts weiter.
