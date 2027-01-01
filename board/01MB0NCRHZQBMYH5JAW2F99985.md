---
id: 01MB0NCRHZQBMYH5JAW2F99985
title: "Cockpit: die Knoepfe sagen in der Sprache der Person, was beim Druck passiert"
status: done
ready: true
creator: Sascha
goal: "Wer das Cockpit zum ersten Mal sieht, versteht jeden wichtigen Knopf und die Abnahme, ohne jemanden zu fragen."
context: |-
  Berk am 2026-12-29, ueber Alex: im Cockpit sind alle Knoepfe unverstaendlich, die Abnahme auch. Alex sah dasselbe bei 'Back' (1CKBK7).
  Alex dazu: 'я бы даже сделал его мульти язычным. ну главные кнопки зависят от языка'.
  Heute sind alle Texte englisch und stehen an einer Stelle: core/mod/builtin/jaira-cockpit/hooks/texts.ts. Oben in der Datei steht ausdruecklich 'in English whatever the language'; das ist mit Alex' Wort ueberholt.
  Die Sprache der Person gibt es schon: "language" in ~/.jaira/settings.json, heute nur fuer Uebersetzungen genutzt.
  Beispiele, die nichts erklaeren: 'Execute', 'fix', 'ticket', 'Give back', 'Acceptance', 'Hunt', 'x done'.
definition-of-done: "Eine Liste aller Knoepfe mit altem und neuem Text und dem, was der Druck ausloest, steht im Ticket; Alex sieht sie vor dem Umbau (decision Alex 2026-12-29)"
tags:
  - cockpit
  - acceptance
blocked-by: []
related: []
follows: 01MB0N2EDDK5354YX23Z1CKBK7
commits:
  - 78e420878d156d9e01e0a14450776ccbf76fd2b6
  - d41bfc82528453a682edeebc8533b67557ec4ae4
  - 387aeb1a3b1f834bdefd00a225319464e62af972
  - a054e00d0914552cf22b5d26e72819be177894dd
  - 65557669213783e4e4af96e887eb4bd72216bfe5
  - a38e55398b31cc75153a99e63d3a6d8b86606a5b
created-at: 2026-12-29T10:26:33Z
updated-at: 2026-12-30T12:33:58Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-1422492
claimed-at: 2026-12-30T09:02:33Z
executed-by: sonnet-5-6 medium
outcome-what: "Cockpit main buttons and the Acceptance pane name what a press does, in English, German or Russian from settings.json (new hooks/words.ts); button rows wrap in narrow windows"
outcome-why: first-time users did not understand the buttons or the acceptance (Berk/Alex)
outcome-resolves: "DoD 2-7 proven by tests; DoD 1: list on the ticket, not read by Alex before the build (teamlead: do not wait); DoD 8: a person"
review-summary: "The cockpit's main buttons and Acceptance pane now say what a press does ('View acceptance' only opens; 'Accept → lane', 'Give back → lane', 'Send the answer' act), in English, German or Russian from settings.json. Delta review from a054e00d0: the last commit updates messages and README to the new button names and rebuilds the web bundle."
round: 3
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: with .jaira/pr-when=signoff and no settled pull request the button reads "Accept → done" though the press only starts the pr lane (register.tsx heldInSignoff says so afterwards); fix: the label knows about the hold
  note: edge: README.md:50-51 still lists the cockpit buttons as "Accept, Give back, Explain and Discuss"; fix: use the new labels
  note: limit: DoD 1 is unticked: the button list is on the ticket, but Alex did not see it before the build (teamlead note: build without waiting); no rework can change that, the person accepting decides
  note: limit: German and Russian cover the main buttons and the Acceptance pane only; toasts, the phone page, overview tabs, dialogs and the explanation pane stay English
test-verdict: "pass at 655576692 (messages and README only): web npm test 204, the describe around the renamed message 112/112, wintrap and shipped-version ok, web dist rebuilt; DoD 1 and 8 stay open; whole suite: not run yet"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2 (texts only, no locking or parser)"
review-verdict: "accept: DoD 2-7 are in the code; the earlier fix-now names are corrected; no blocker. DoD 1 (Alex sees the list before the build) is not met as worded and DoD 8 is a person's."
review-round: 3
review-check: "1. cd ~/projects/.worktrees/jaira-f99985 && claude --plugin-dir core/mod/builtin/jaira-cockpit  2. Put \"language\": \"Russisch\" into ~/.jaira/settings.json and send one message: the band reads Обзор доски, a waiting ticket has Посмотреть приёмку  3. Make the terminal narrow, about 60 columns: the buttons wrap, none is cut  4. Press Посмотреть приёмку: the pane opens, nothing is accepted, its button reads Принять → the lane name, the wording is understandable  5. Mark a note исправить сейчас: the button changes to Вернуть в the lane name  6. Put the old language back into settings.json"
review-verdict-gaps: |-
  note: edge: with .jaira/pr-when=signoff and no settled pull request the button reads "Accept → done" though the press only starts the pr lane (register.tsx heldInSignoff says so afterwards); fix: the label knows about the hold
  note: edge: README.md:50-51 still lists the cockpit buttons as "Accept, Give back, Explain and Discuss"; fix: use the new labels
  note: limit: DoD 1 is unticked: the button list is on the ticket, but Alex did not see it before the build (teamlead note: build without waiting); no rework can change that, the person accepting decides
  note: limit: German and Russian cover the main buttons and the Acceptance pane only; toasts, the phone page, overview tabs, dialogs and the explanation pane stay English
stop-after-fix: ""
given-back: 0 before round 3
question: ""
---

# Cockpit: die Knoepfe sagen in der Sprache der Person, was beim Druck passiert

## Definition of Done

- [ ] Eine Liste aller Knoepfe mit altem und neuem Text und dem, was der Druck ausloest, steht im Ticket; Alex sieht sie vor dem Umbau (decision Alex 2026-12-29)
- [x] Jeder Hauptknopf nennt die Folge in zwei bis vier Worten; Abnehmen und Zurueckgeben sagen, wohin das Ticket geht; Test
  proof: core/mod/builtin/jaira-cockpit/tests/words.test.ts 'a main button says in two to four words what its press does' and 'only the press that accepts says so, and accept and give back name the lane as it is'; hooks/words.ts executeLabelOf
- [x] Die Hauptknoepfe und die Abnahme erscheinen in der Sprache aus settings.json: Deutsch, Russisch, Englisch; jede andere oder keine ergibt Englisch; Test, der bei einem fehlenden Text scheitert
  proof: core/mod/builtin/jaira-cockpit/tests/words.test.ts 'German and Russian have a text for every English one' (fails on a missing text) and 'settings.json says German, Russian, or else English'; hooks/words.ts langOf
- [x] Worte, die das Cockpit oder die Agenten auswerten (Status:, ok, fail, Lane-Namen, 'needs you:'), bleiben unveraendert; Test
  proof: core/mod/builtin/jaira-cockpit/tests/words.test.ts 'only the press that accepts says so...' (lane names unchanged); hooks/words.ts takes no Status:/ok/fail/'needs you:' texts, texts.ts and return-words.ts untouched in this commit
- [x] Lange Texte passen auch in ein schmales Fenster; Test mit der laengsten Sprache
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'in Russian the band and the pane name what each press does, and their button rows wrap in a narrow window' (40 columns)
- [x] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
  proof: go test ./core/role -run '^TestEveryInstalledFileIsAShippedVersion$' ok at 78e420878; core/release/notes/F99985.md
- [x] Ein Knopf, der nur etwas oeffnet, heisst nicht wie eine Entscheidung: die Abnahme oeffnet 'Abnahme ansehen' / 'посмотреть приёмку', 'Abnehmen' steht nur auf dem Knopf, der wirklich abnimmt; Test (decision Alex 2026-12-29)
  proof: core/mod/builtin/jaira-cockpit/tests/words.test.ts 'only the press that accepts says so...' (viewAcceptance: View acceptance / Abnahme ansehen / Посмотреть приёмку)
- [ ] seen by a person: the cockpit band and the Acceptance pane with language Russisch in a narrow terminal window: buttons wrap, none is cut, the wording is understandable

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 22:38 · Sascha** — Teamlead 2026-12-29 (Alex away, usage limit short): branched from feat/1ckbk7. Put the list old button -> new text -> effect (EN/DE/RU) on the ticket so Alex can read it in the morning; build it then without waiting. Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-29 22:39 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 22:40 · Sascha** — BUTTON LIST (old -> EN / DE / RU : what a press does). <lane> = jaira lane name, never translated.
Band:
1. Acceptance -> View acceptance / Abnahme ansehen / Посмотреть приёмку : only opens the acceptance pane
2. Read explanation -> Read the explanation / Erklärung lesen / Читать объяснение : opens the explanation on the ticket
3. Answer -> Answer question / Frage beantworten / Ответить на вопрос : opens the open question with its options
4. Discuss -> Talk it over / Im Chat besprechen / Обсудить в чате : opens a chat about the question
5. Read decision -> Read the decision / Entscheidung lesen / Читать решение
6. +N more, show fewer -> +N more, show fewer / +N weitere, weniger zeigen / ещё N, свернуть
7. Overview -> Board overview / Board-Übersicht / Обзор доски : opens the overview
8. Update -> Update jaira / jaira aktualisieren / Обновить jaira : shows what an update changes, asks again
9. Dismiss -> Skip this release / Release überspringen / Пропустить этот релиз
10. Back, Phone, Away -> I'm back, I'm on phone, I'm away / Ich bin zurück, Ich bin am Telefon, Ich bin weg / Я здесь, Я на телефоне, Меня нет ; '... everywhere / überall / везде' for all projects
11. threads: N open question(s), M left lying -> N open questions, M left / N offene Fragen, M liegen / вопросов: N, отложено: M : opens the questions
Acceptance pane:
12. Execute (accept) -> Accept → <lane> / Abnehmen → <lane> / Принять → <lane> : moves the ticket on (the only button that accepts)
13. Execute (give back) -> Give back → <lane> / Zurück an <lane> / Вернуть в <lane> : ticket goes back to the worker
14. Execute (open question) -> Send the answer / Antwort senden / Отправить ответ : answer goes to the worker
15. ok / fix / ticket -> leave it / fix now / new ticket ; so lassen / jetzt beheben / neues Ticket ; оставить / исправить / новый тикет
16. ? -> Why it matters / Warum wichtig? / Почему это важно : one-sentence reason under the note
17. Explain all -> Explain the notes / Notizen erklären / Объяснить замечания : a chat explains the review
18. Translate, Original -> Translate ticket, Show original / Ticket übersetzen, Original zeigen / Перевести тикет, Показать оригинал
19. Close -> Close / Schließen / Закрыть
Questions pane:
20. Answer in the chat… -> Answer in the chat… / Im Chat antworten… / Ответить в чате…
21. x done -> Drop this question / Frage verwerfen / Убрать вопрос : the question is closed without an answer
Kept English on purpose: the page on the phone (jaira web), toasts after a press, the overview tabs, the cold-cache and upgrade dialogs.
- **2026-12-29 22:52 · Sascha** — waiting: cockpit plugin tests (claude plugin test, background) since 22:43
- **2026-12-29 23:25 · Sascha** — Board tests do not fit one 600s run on this loaded machine (load 12): run them split into 5 files in a copy (scratch probe), one after another; 5000ms timeouts are load. waiting: that run since 23:26
- **2026-12-30 00:28 · Sascha** — correction to the button list: DE for 'overview' is 'Board-Übersicht öffnen' (2-4 words). waiting: split board test run since 00:28
- **2026-12-30 01:52 · Sascha** — tests at 78e420878, under 'jaira queue run': board.test.ts split into 5 files in a scratch copy (one run exceeds 600s here) 981 board/words pass incl. overlap, other 5 files 471 pass, 0 fail; wintrap and shipped-version ok; 5000ms timeouts seen earlier were load and did not repeat. Item 1 left open: the list is on the ticket, Alex has not read it before the build (teamlead said not to wait); item 8 is a person's.
- **2026-12-30 01:52 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 01:53 · Sascha** — critique: core/mod/builtin/jaira-cockpit/hooks/texts.ts: the move to words.ts left 44 keys of t nobody reads (acceptance, why, execute, update, setBack.., mandateOn..) - delete them and rebuild core/web/ui/dist
core/mod/builtin/jaira-cockpit/hooks/words.ts:19 langOf repeats return-words.ts:49-51 - export the mapping there and use it in both
- **2026-12-30 01:53 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 02:04 · Sascha** — waiting: rerun of all covering tests after the critique cleanup (background shell) since 02:04
- **2026-12-30 04:39 · Sascha** — tests after the cleanup: web npm test 204 pass; other cockpit files 471 pass; wintrap, shipped-version ok; board chunks 0,1 all pass (384); chunks 2,3,4 (597) only 'timed out after 5000 ms' failures at load 15 (15 tests, no assertion failure), all of which passed in the run before the cleanup - testing lane to rerun them
- **2026-12-30 04:39 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 04:39 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 04:49 · Sascha** — waiting: queued test run after the optimize edit (words.ts EN -> t.*) since 04:49
- **2026-12-30 05:36 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:36 · Sascha** — waiting: bug hunter (background agent, sonnet) and rerun of board chunks 2-4 since 05:36
- **2026-12-30 06:13 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:5136 (value from :5014) - class: a second control reuses the button's new label although its press takes another path; example: Acceptance pane, field empty or blank: the field's submit reads 'Accept → done', Enter or submit there accepts nothing (register.tsx:5148 answers 'no note is marked fix now and nothing is typed ... press Accept'); same with a 'seen by a person' item unticked (step needSeen); DE and RU too. Against the change's own rule that only a press that accepts says so. Blocker because of that rule; no data is touched. ran: on a copy of the mod, test 'nothing marked fix now and nothing typed: Enter in the field accepts nothing' with expect(submitLabel).toBe('PROBE') - received 'Accept → done'
- **2026-12-30 06:13 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/texts.ts:248 - class: a message or doc names a button by its label from before the rename; example: the decision pane with no room says 'press Acceptance again' (register.tsx:2389) and no button reads Acceptance; also texts.ts:321 and :328 'under Read explanation' (the button now reads 'Read the explanation' / 'Erklärung lesen' / 'Читать объяснение'), README.md:56 and README.md:1129 'Read explanation'. read
- **2026-12-30 06:13 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/words.ts:407 - class: the label names a move the press will not make; example: a board whose .jaira/pr-when says signoff, ticket in signoff without a settled pull request: the button reads 'Accept → done', the press only starts the pr lane and the ticket stays in signoff (register.tsx:1604 heldInSignoff, a message says so afterwards). read
- **2026-12-30 06:13 · Sascha** — hunt report: 3 findings, 3 change (1 blocker), notes on F99985 | read whole: words.ts, return-words.ts, texts.ts, overview-pane.tsx, words.test.ts, the release note; read as diff plus the functions it touches: register.tsx (5456 lines), board.test.ts, shipped.sha256 (hashes of the changed mod files match), web bundle (token diff: minifier renames and langOf), index.html | not checked: full mod suite ran once, 471 pass 1 fail of 472 in 600.07s, the failing test's name was cut off by my own tail and I did not re-run it (queue was full) - testing must find out which; web bundle not rebuilt; layout with flexWrap not seen on a real terminal. Commit subjects of the three commits were in the session's starting context
- **2026-12-30 06:13 · Sascha** — bughunt: done at 387aeb1a3 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/return-words.ts core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/words.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/words.test.ts core/release/notes/F99985.md core/shipped/shipped.sha256 core/web/ui/dist/assets/index-DP6l49_I.js core/web/ui/dist/index.html
- **2026-12-30 06:15 · Sascha** — testing: note: edge: messages and README still name old buttons ('press Acceptance again' register.tsx:2389, 'Read explanation' texts.ts:321/328, README.md:56/1129); fix: use the new labels
testing: note: edge: with .jaira/pr-when=signoff and no settled PR the button reads 'Accept → done' though the press only starts the pr lane (heldInSignoff says so after); fix: label knows about the hold
waiting: tests after the hunt fix (field submit label) since 06:15
- **2026-12-30 06:51 · Sascha** — waiting: bug hunter on the correction (background agent) since 06:51
- **2026-12-30 07:17 · Sascha** — hunt report: 0 findings | read as a diff since the last round: register.tsx (field button label, with executeLabelOf, executionOf, executeRefusal and onSubmit around it), board.test.ts, shipped.sha256 (hash matches, go test ./core/shipped ok) | not run whole: tests/board.test.ts was killed at the 600 s file limit on a loaded machine (471 pass in the other files, 0 test failures); its 'give back with the review notes' block, which holds the changed assertion, passes alone on a copy (41/41); the other blocks of board.test.ts did not run
- **2026-12-30 07:17 · Sascha** — bughunt: done at a054e00d0 - fix check, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/return-words.ts core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/words.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/words.test.ts core/release/notes/F99985.md core/shipped/shipped.sha256 core/web/ui/dist/assets/index-DP6l49_I.js core/web/ui/dist/index.html
- **2026-12-30 07:18 · Sascha** — .jaira/lanes/testing.md in this worktree is modified (2 lines on who may sign a hunt decision), not by this ticket's work; left uncommitted. waiting: closing bug hunt (background agent) since 07:18
- **2026-12-30 07:55 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/texts.ts:248 - class: a message of the cockpit still names a button by its old label, also :244 ('press Update again', button is now 'Update jaira'), :321 explainAsked and :327 explainBySubagent ('under Read explanation', button is now 'Read the explanation' / 'Erklärung lesen' / 'Читать объяснение'); example: the explanation pane finds no room (register.tsx:2389) and says 'press Acceptance again', a button that no longer exists; edge, not a blocker; read
- **2026-12-30 07:55 · Sascha** — bughunt: change: README.md:1109 - class: the README names cockpit buttons by their old labels, also :1119 Discuss, :1127 Explain/Discuss, :1129 Read explanation, :1132 Read decision, :1137 Update and Dismiss; example: it says the Overview button, the band now reads 'Board overview' (in German or Russian 'Board-Übersicht öffnen' / 'Обзор доски'), and it does not say the buttons follow the language setting; edge, not a blocker; read
- **2026-12-30 07:55 · Sascha** — hunt report: 2 findings, both change, both edges, notes on F99985 | read whole: overview-pane.tsx diff only, words.ts, return-words.ts, texts.ts, words.test.ts, release note, shipped hashes (checked against the files); read as diff plus the functions around it, not whole: register.tsx, board.test.ts, overview-pane.tsx | checked: web bundle rebuilt identical to the committed one, type check clean, web tests 204 ok; not checked: 'claude plugin test' of the cockpit mod (waited 20 min in the build queue, stopped), the two hook files above were not read whole
- **2026-12-30 07:55 · Sascha** — bughunt: done at a054e00d0 - closing hunt, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/return-words.ts core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/words.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/words.test.ts core/release/notes/F99985.md core/shipped/shipped.sha256 core/web/ui/dist/assets/index-DP6l49_I.js core/web/ui/dist/index.html
- **2026-12-30 07:56 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 07:56 · Sascha** — waiting: fresh review agent (run-lane.sh) since 07:56
- **2026-12-30 08:10 · Sascha** — review: done at a054e00d0
- **2026-12-30 08:10 · Sascha** — review: fix-now: texts.ts:244, :248, :321, :328 name the old buttons (use Update jaira, View acceptance, Read the explanation); README.md:56, :62, :1109-1141 use the old labels and should say the buttons follow the language setting
- **2026-12-30 08:11 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 08:12 · Sascha** — fix-now of the review: texts.ts 244/248/321/328 and README button names; set stop-after-fix (under 50 lines, no lock/parser). waiting: web dist rebuild and tests since 08:12
- **2026-12-30 09:01 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:01 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:01 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:02 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:02 · Sascha** — waiting: fresh review agent on the delta since 09:02
- **2026-12-30 09:03 · Sascha** — review: done at 655576692
- **2026-12-30 09:03 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:04 · Sascha** — report: cockpit's main buttons and Acceptance pane name what a press does, EN/DE/RU from settings.json; messages and README names updated | signoff, context ~200k | open: DoD 1 (list on ticket, Alex has not read it) and DoD 8 (a person tries it); whole suite: not run yet; README.md:50-51 and the pr-when=signoff label are edges; acceptance page not built (limit short); .jaira/lanes/testing.md is modified in the worktree, not by this ticket, left uncommitted
jaira: F99985 todo -> signoff · branch: feat/f99985 · commits: 78e420878..655576692 (5) · gates: ok · notes: 4 · verdict: accept: DoD 2-7 in the code, no blocker; DoD 1 not met as worded, DoD 8 a person's
- **2026-12-30 09:44 · Sascha** — decision: 1) Yes
- **2026-12-30 09:44 · Sascha** — Accepted from signoff: the person answered the open question in the cockpit with option 1 (accept as it is), 2026-12-30. DoD 1 and 8 stay unticked: nobody tried it.
