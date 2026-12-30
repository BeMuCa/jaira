---
id: 01MB271PN1J1FRERXQ3Q98KPD2
title: "Die Human-Lane unterscheidet Frage, Aufgabe und Information"
status: in-progress
ready: true
creator: Berk
goal: "Ein Mensch sieht bei einem Ticket, das auf ihn wartet, sofort, ob er etwas beantworten, etwas tun oder nur etwas zur Kenntnis nehmen soll."
context: |-
  Berk am 30.12.2026, an 1BMR37 gesehen: im Feld question steht 'Bitte nach dem Release testen und die drei Punkte abhaken'. Das ist keine Frage, sondern eine Aufgabe; der Agent hatte kein anderes Feld.
  Heute kennt die Human-Lane nur --question, das Board zeigt dazu immer 'waiting on your answer', und die Notifications fuehren alles unter QUESTIONS. Nur ein Text, der mit 'reject?' beginnt, wird schon anders behandelt (core/inbox/derive.go).
  Berks Vorschlag: Frage und Aufgabe, eventuell dazu Information (nur bestaetigen).
  Bestehende Tickets ohne Angabe gelten als Frage.
definition-of-done: "Beim Verschieben in die Human-Lane gibt der Agent an, ob es Frage, Aufgabe oder Information ist; ohne Angabe Frage; Test"
tags:
  - lanes
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T00:54:20Z
updated-at: 2026-12-30T10:17:24Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: 98KPD2-review
claimed-at: 2026-12-30T10:15:27Z
outcome-what: "The question field carries a kind (question, task, info), chosen with --kind on move and set; card, open ticket, compact view, Notifications, inbox and --json show it apart from the text. Key a in the open ticket answers, reports done or confirms, writes a note, clears the question and moves the ticket back to the lane it asked from (new field asked-from)."
outcome-why: "An agent that needed the person to do something had only a question field, so a task was shown as a question, and an answered ticket had to be moved on by hand."
outcome-resolves: "Tests per item are named as proofs. Checked myself: concurrency (the answer holds only for the question it was typed under; question and lane change in one write), error paths (a refused move keeps the text), unusual input (texts that start like a kind, many lines, very long, low window), permissions (no gate changed; the person's move goes through the same gate as m)."
executed-by: opus-5-6 medium
review-summary: "An agent that puts a ticket into the human lane now says with --kind (on move and set) whether it is a question, a task or an information; without it, it is a question. The kind is stored as a prefix of the one question field ('task: ', 'info: '), written and split in core/ticket/question.go only, so an older jaira still reads plain text. Card, open ticket, compact view, Notifications, jaira inbox and --json (question_kind) show kind and text apart. Key a in the open ticket opens a window to answer a question or report a task done (text optional); an information is confirmed by the key alone. The same write adds a note, takes the question off and moves the ticket back to the lane it asked from, kept in the new field asked-from; where that is unknown the person picks the lane. Read in full and tried on a throwaway board with all three kinds; the tests of the touched packages are green, in internal/tui and internal/cli the ones of this subject."
round: 4
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: fix-now: core/move/move.go:260 (Request.Answered) - lost update: the board compares the question before the move, not in the write. A question another session sets in between is removed unanswered, because Move reads the ticket again and retries. Seen with a scratch test: "which?" answered, "delete the data?" set meanwhile, field empty after the move. Fix: hand the answered kind and text to the move, refuse inside the write when the ticket asks something else, and test it.
  note: elsewhere: new ticket - jaira workers (internal/cli/workers.go:726) and the cockpit (core/mod/builtin/jaira-cockpit/hooks/board.ts, overview.ts) show a task and an information as an open question; they do not read question_kind.
  note: elsewhere: core/inbox/chatquestion.go:58, there before this change - a chat question counts as the one on the ticket when that only starts with the same whole sentence, so two questions with the same first sentence show as one.
  note: limit: a question written with an older jaira whose text happens to start with "task: " or "info: " is read as that kind.
test-verdict: "pass: internal/tui whole, core/role (without the worker, spawn and server scripts), core/ticket, move, inbox, merge, gate, lane, internal/wintrap and the affected internal/cli tests are green at c73062643; tried with the released 0.8.10 on the same board: it reads, validates, sets and moves a task and keeps its kind. whole suite: not run yet"
hunt-verdict: "pass: two readings, no blocker. First: 3 findings, two fixed in c73062643, the third is the cockpit's (note). Second: 1 edge in the matching of chat questions, which was there before (note)."
review-verdict: "accept: every definition-of-done item is met and tried by hand; one small edge (a question asked during the move is lost) goes back once as fix-now"
review-round: 3
review-verdict-gaps: |-
  note: edge: fix-now: core/move/move.go:260 (Request.Answered) - lost update: the board compares the question before the move, not in the write. A question another session sets in between is removed unanswered, because Move reads the ticket again and retries. Seen with a scratch test: "which?" answered, "delete the data?" set meanwhile, field empty after the move. Fix: hand the answered kind and text to the move, refuse inside the write when the ticket asks something else, and test it.
  note: elsewhere: new ticket - jaira workers (internal/cli/workers.go:726) and the cockpit (core/mod/builtin/jaira-cockpit/hooks/board.ts, overview.ts) show a task and an information as an open question; they do not read question_kind.
  note: elsewhere: core/inbox/chatquestion.go:58, there before this change - a chat question counts as the one on the ticket when that only starts with the same whole sentence, so two questions with the same first sentence show as one.
  note: limit: a question written with an older jaira whose text happens to start with "task: " or "info: " is read as that kind.
review-check: |-
  1. In einem Terminal ausführen: cd ~/code/X_General/jaira-98KPD2 && ~/.local/go/bin/go build -o ~/jaira-demo/jaira-hand ./cmd/jaira && ~/jaira-demo/demo-hand.sh - nach dem Bauen steht dort "enter opens the board"; Enter drücken, ein Übungs-Board öffnet sich.
  2. Die Spalte HITL ansehen: Dort liegen drei Karten, und jede sagt etwas anderes: "asks" (Frage), "to do" (Aufgabe), "to note" (Information).
  3. Mit den Pfeiltasten auf "Rate limit the login" gehen, Enter, dann a drücken: Ein Fenster zeigt die Frage "Count per address or per account?" und "goes on in: Implementing". Eine Antwort tippen und Enter: Bei "lane" steht jetzt "in-progress", die Frage ist weg, und unter "progress" steht "answer:" mit deiner Antwort.
  4. Mit Esc zurück, in der Spalte HITL "Check the release on the phone" öffnen und a drücken: Das Fenster heißt "Report as done". Ohne Text Enter drücken: Das Ticket steht in "in-progress", unter "progress" steht "done".
  5. Mit Esc zurück, "Switch the old export off" öffnen und einmal a drücken: Es kommt kein Fenster; das Ticket steht sofort in "in-progress", unter "progress" steht "read and confirmed".
  6. Mit Esc zurück und i drücken: In den Notifications steht keines der drei Tickets mehr als Frage, Aufgabe oder Information. Zum Beenden Esc, dann q; die nächste Rückfrage des Skripts mit Strg+C abbrechen.
stop-after-fix: "true"
---

# Die Human-Lane unterscheidet Frage, Aufgabe und Information

## Definition of Done

- [x] Beim Verschieben in die Human-Lane gibt der Agent an, ob es Frage, Aufgabe oder Information ist; ohne Angabe Frage; Test
  proof: internal/cli/questionkind_test.go TestTheKindOfAQuestionIsAFlag, TestSetWritesAQuestionWithItsKind
- [x] Karte, Ticket-Ansicht und Notifications nennen die Art: 'wartet auf deine Antwort', 'wartet auf deine Erledigung', 'zur Kenntnis'; Test
  proof: internal/tui/settle_test.go TestTheBoardSaysWhatIsAskedOfYou; core/inbox/derive_test.go TestATaskAndAnInformationAreNoQuestions
- [x] Eine Frage wird beantwortet, eine Aufgabe als erledigt gemeldet (mit optionalem Text), eine Information mit einer Taste bestaetigt; danach laeuft das Ticket weiter; Test
  proof: internal/tui/settle_test.go TestAnAnswerSendsTheTicketOn; core/move/asked_test.go
- [x] Die Rollen- und Lane-Texte sagen dem Agenten, wann er welche Art nimmt
  proof: core/role/jaira/SKILL.md section The lanes; jaira-worker, jaira-role-lane, jaira-dispatcher; core/lane/builtin/30-human.md
- [x] Bestehende Tickets und eine aeltere jaira-Version lesen das Ticket weiter ohne Fehler; Test
  proof: core/ticket/question_test.go TestTheQuestionFieldIsReadableWithoutKinds
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/98KPD2.md
- [x] Board, Notifications und --json zeigen Art und Text getrennt, ohne das Praefix; genau eine Stelle im Code liest und schreibt es; eine Frage, deren Text zufaellig mit 'task:' oder 'info:' anfaengt, bleibt eine Frage; Test
  proof: core/ticket/question.go splitQuestion/JoinQuestion; core/ticket/question_test.go TestAQuestionKeepsItsKindAndItsText

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 09:27 · Berk** — decision (main 2026-12-30): the kind is a prefix of the question text ('task: ', 'info: '), not a new field, as 'reject?' already is; an older jaira shows it by itself. Board, notifications and --json show the kind on its own and the text without the prefix; one function reads and writes it; the kind is chosen with a flag. core/move/move.go may be changed for this ticket.
- **2026-12-30 09:27 · Berk** — decision (worker 2026-12-30): a question whose own text starts with task:/info:/question: is stored as 'question: <text>', so it stays a question. A new field asked-from holds the lane the ticket asked from; after the answer (key a in the open ticket) it goes back there. A ticket that came into human with an older jaira has none: the person picks the lane in the same window.
- **2026-12-30 09:37 · Berk** — note for the person who looks after the cockpit and the web page: --json has question_kind (question, task, info). Both show the text of a task and an information as an open question today; they should say 'to do' or 'to note' instead.
- **2026-12-30 09:37 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 09:37 · Berk** — critique: internal/tui/settle.go: seven switches over the kind, each with a word or two; one table of words per kind instead, read by a function askWords(t)
- **2026-12-30 09:39 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 09:39 · Berk** — waiting: bug hunt (subagent) since 10:39
- **2026-12-30 09:46 · Berk** — bughunt: change: core/inbox/chatquestion.go:30 - class: a consumer that lists the kinds 'question' and 'reject_request' by hand was not told about the new kinds task and info; example: a chat question and a ticket's '--kind task' (or info) question with the same text are listed twice, and after the chat question is answered the task entry stays, where a kind 'question' one is dropped; ran: scratch test of WithChat in a copy (question: 1 entry open, 0 answered; task and info: 2 open, 1 answered)
- **2026-12-30 09:46 · Berk** — bughunt: change: internal/cli/flow.go:150-156 - class: a kind with no question text is treated as a typed --kind, also when it came out of --from-lane JSON; example: lane output {"question":"","question_kind":"question"} moving a ticket that asks nothing exits 2 with '--kind says what --question is' though no --kind was passed (the field was ignored before), and on a ticket with a leftover question it re-kinds that old text; ran: echo '<that JSON>' | jaira move <id> --to todo --from-lane human (exit 2)
- **2026-12-30 09:46 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/board.ts:230,248,434 - class: readers of question in --json get the text without its kind and do not read question_kind (also jaira workers: internal/cli/workers.go:726); example: '--kind task --question "Test the login"' reaches the teamlead session as 'question: Test the login ... ask the person unless it is yours to decide' and the band says it waits for an answer to its question; read (no question_kind anywhere in core/mod/builtin/jaira-cockpit/hooks)
- **2026-12-30 09:46 · Berk** — hunt report: 3 findings, all change, 0 blockers, as bughunt notes on 98KPD2 | read: the whole diffs of 381fe839 and 2c52943e (settle.go, question.go in full), judgeAndMove to the end of move.go, the move command in flow.go; cockpit hooks/types only as the diff of merge dd52a2f7, docs and role texts as diffs | not read whole: the large files (register.tsx, board.ts, model.go, view.go, tickets.go) and the other listed files, nor the listed test files; no run of the cockpit or of a mixed-version remote answer; seen beyond the id: ticket file names in git --stat output
- **2026-12-30 09:46 · Berk** — bughunt: done at 2c52943e4 - first hunt, 3 findings (3 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/human.md core/inbox/derive.go core/inbox/derive_test.go core/inbox/inbox.go core/lane/builtin/30-human.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/move/asked_test.go core/move/move.go core/release/notes/98KPD2.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/jaira/SKILL.md core/shipped/lanes/human.1405837caab89c83.md.gz core/shipped/shipped.sha256 core/ticket/decode_once_test.go core/ticket/question.go core/ticket/question_test.go core/ticket/schema.go docs/COMMANDS.md internal/cli/claim.go internal/cli/flow.go internal/cli/questionkind_test.go internal/cli/setfields.go internal/cli/tickets.go internal/cli/web_write.go internal/tui/edit.go internal/tui/followup.go internal/tui/helpmarks_test.go internal/tui/lanefocus.go internal/tui/modal.go internal/tui/model.go internal/tui/pipeline.go internal/tui/settle.go internal/tui/settle_test.go internal/tui/view.go
- **2026-12-30 09:46 · Berk** — testing: findings 1 (chatquestion.go lists the kinds by hand) and 2 (kind of an empty question in --from-lane) go back to be fixed; finding 3 is the cockpit's, another worker's files, and stays a note.
- **2026-12-30 09:50 · Berk** — waiting: bug hunt of the fix (subagent) since 10:50
- **2026-12-30 10:02 · Berk** — bughunt: change: core/inbox/chatquestion.go:58 - class: a chat question counts as the ticket's question when only its first line (ending in ? ! . :) starts the field, whatever stands after it, so a different question of the same ticket is left out of the list (until the ticket changes, if answered); example: chat 'Which way?' matches field 'Which way? 1) delete the data 2) keep it', and 'Tests are red.' matches 'Tests are red. Skip them or fix them?'; edge, not a blocker: needs the same opening sentence on the same ticket; ran: scratch test of sameQuestion via go test -overlay (both true)
- **2026-12-30 10:02 · Berk** — hunt report: 1 finding (1 change, 0 blockers, edge), noted on 98KPD2 | read whole: core/inbox/chatquestion.go and its test; read as diff: core/inbox/inbox.go, internal/cli/flow.go, questionkind_test.go, plus callers (look.go, expiry.go, derive.go ReadGone, core/question, cli/inbox.go) | the full internal/cli package was not run to the end (my 500 s limit, exit 124); core/inbox and core/question pass whole, internal/cli passes for -run 'Kind|Question|Move|LaneOutput|Inbox'
- **2026-12-30 10:02 · Berk** — bughunt: done at c73062643 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/human.md core/inbox/chatquestion.go core/inbox/chatquestion_test.go core/inbox/derive.go core/inbox/derive_test.go core/inbox/inbox.go core/lane/builtin/30-human.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/move/asked_test.go core/move/move.go core/release/notes/98KPD2.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/jaira/SKILL.md core/shipped/lanes/human.1405837caab89c83.md.gz core/shipped/shipped.sha256 core/ticket/decode_once_test.go core/ticket/question.go core/ticket/question_test.go core/ticket/schema.go docs/COMMANDS.md internal/cli/claim.go internal/cli/flow.go internal/cli/questionkind_test.go internal/cli/setfields.go internal/cli/tickets.go internal/cli/web_write.go internal/tui/edit.go internal/tui/followup.go internal/tui/helpmarks_test.go internal/tui/lanefocus.go internal/tui/modal.go internal/tui/model.go internal/tui/pipeline.go internal/tui/settle.go internal/tui/settle_test.go internal/tui/view.go
- **2026-12-30 10:07 · Berk** — worked: testing on opus-5-6 low (by jaira move)
- **2026-12-30 10:15 · Berk** — review: done at c73062643
- **2026-12-30 10:15 · Berk** — review: fix-now: core/move/move.go:260 - check inside the write that the ticket still asks what was answered (kind and text), refuse otherwise so the typed answer is kept, with a test: a question set between the board's check and the write must survive
- **2026-12-30 10:15 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-30 10:17 · Berk** — set stop-after-fix: the correction is about 20 lines, no lock, no parser. An answer now names the question it is for, and the move refuses inside its write when the ticket asks something else (move.ErrAsksElse).
