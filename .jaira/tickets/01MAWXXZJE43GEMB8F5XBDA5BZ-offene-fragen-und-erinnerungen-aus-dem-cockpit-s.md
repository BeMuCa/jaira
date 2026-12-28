---
id: 01MAWXXZJE43GEMB8F5XBDA5BZ
title: "Offene Fragen und Erinnerungen aus dem Cockpit stehen auch in den Notifications (Comms, jaira inbox) und lassen sich dort beantworten"
status: critique
ready: true
creator: alex
assignee: alex
goal: "Wer das Board im Terminal offen hat, sieht dort alles, was auf ihn wartet, auch die Fragen, die ein Teamlead im Chat gestellt hat, und beantwortet sie dort."
context: |-
  Alex am 2026-12-27: ansehen, wie Berks Chat mit den Notifications im Terminal arbeitet, und unsere Erinnerungen und Fragen aus dem Cockpit dort dazunehmen; dasselbe im Web (eigenes Ticket).
  Heute gibt es zwei Listen, die nichts voneinander wissen:
  - Comms (Taste i) und 'jaira inbox': core/inbox, Arten in inbox.go. Kind Question kommt nur aus dem Feld 'question' eines Tickets (derive.go).
  - Cockpit 'Waiting for you': Fragen aus dem Chat, je eine JSON-Datei unter ~/.jaira/questions/<Monat>/ (hooks/asks.ts), dazu 'Owed after done'.
  Die Fragen liegen nur auf diesem Rechner und koennen Privates nennen: sie duerfen nie auf einen Ref, in ein Ticket eines anderen Projekts oder zu anderen Personen.
  Berk arbeitet gerade an derselben Datei internal/tui/inbox.go (CN3SY9, BKHK32, JAS3WT). Darum erst danach bauen.
definition-of-done: "Offene Fragen dieses Projekts aus ~/.jaira/questions stehen als eigene Eintraege in Comms und 'jaira inbox', mit Text, Optionen und Empfehlung; Fragen anderer Projekte nicht; Test"
tags:
  - tui
  - cockpit
blocked-by: []
related:
  - 01M8MATJVWTNTWS8075FVX6N7V
  - 01MAVJYVV2K84W0D10DQCN3SY9
  - 01M8AF7J4NW1AXQGMSDVB2GKN7
commits: []
created-at: 2026-12-27T23:38:48Z
updated-at: 2026-12-28T03:30:06Z
updated-by: alex
claimed-by: NVV6MG-4128805
claimed-at: 2026-12-28T02:59:14Z
executed-by: opus-5-6 medium
outcome-what: "Comms und 'jaira inbox' zeigen offene Chat-Fragen (neues Paket core/question, Art chat_question) und offene after-done-Schritte (after_done). Enter in Comms beantwortet eine Frage (internal/tui/inboxanswer.go); die Antwort liegt in ~/.jaira/questions/answers.json, bis ein Cockpit sie im 10-s-Takt abholt und wie einen Klick im Pane ausfuehrt (boardAnswers in register.tsx)."
outcome-why: "Die Fragen aus dem Chat standen nur im Cockpit; wer das Board offen hatte, sah sie nicht und konnte sie dort nicht beantworten."
outcome-resolves: "DoD 1-6 mit Tests belegt; Punkt 7 sieht ein Mensch an. Geprueft: zwei Boards und zwei Cockpits zugleich (Lock, versionierter Store), Fehler mitten im Abholen (Antwort bleibt), kaputte und fremde Dateien, .gitignore im Fragenordner. Die ganze Suite lief nicht (tests: affected)."
review-summary: "Delta review from eadbe86aa (2 files, 9 lines); the change as a whole was read by the review before. While a chat's question is answered in Comms, backspace now takes back one typed digit and picks again as if the digits left had just been typed: with 3 options, 1, 2, 3, backspace, enter sends option 2 and no longer the words '12'. The digits left stay kept, so typing on ('23 d') still makes own words of them. Three cases were added to the test. This answers the one fix-now note of the previous review."
review-gaps: |-
  note: edge: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2902 (answerFromBoard) - with two cockpits open, one that stops between settling the question and sending the answer loses it: the other sees the same answer as already settled, passes nothing on and forgets it, so the asker never hears it. Only a retry in the same session is covered (broken). Read, not run; closing it needs a delivered mark in the list
  note: edge: core/mod/builtin/jaira-cockpit/hooks/register.tsx:4241 - the look for answers every ten seconds makes clock-heavy mod tests slower: "a pull request that never appears is looked for twenty times" took 3.3 to 5.0 s against 2.3 to 3.3 s before, with a limit of 5 s, so it can time out on a loaded machine (measured by the previous review, not again here)
  note: limit: a question answered in the chat comes back from the ticket's question field when the ticket changes more than a minute later with the question still set; the code prefers one shown twice over one nobody sees
test-verdict: "pass: round 4, only the fix: TestAnOptionIsPickedByItsNumberAndTheNumberTakenBack and its neighbours, wintrap, role green; live in the terminal: 1 2 5 backspace shows and sends 12 where 5 is no option; item 7 left for the person; whole suite: not run yet"
hunt-verdict: "pass: stop-after-fix, no hunt in round 4"
round: 5
back-from: signoff
back-by: person
back-count: 1
review-verdict: "accept: the fix-now note is closed and tested, no new defect in the delta; DoD 1 to 6 were judged by the previous review and their code is unchanged except this key, DoD 7 is the person's. Run green here: the Comms, inbox and answer tests of internal/tui, internal/wintrap and the shipped-version test. The cockpit tests were not run again (no change there); the whole suite is still to run before acceptance"
review-round: 4
review-check: "1. cd ~/projects/.worktrees/jaira-bda5bz && go run ./cmd/jaira - the board opens  2. In a second terminal: cd ~/projects/.worktrees/jaira-bda5bz && go build -o ~/.cache/bda5bz/jaira ./cmd/jaira && PATH=~/.cache/bda5bz:$PATH claude --plugin-dir core/mod/builtin/jaira-cockpit - a session with this build's cockpit starts  3. Tell that session: end your answer with the lines 'needs you: BDA5BZ | Which way?', '1. Left (Recommended)', '2. Right' - the question appears in its Waiting for you pane  4. On the board press i - within seconds '? BDA5BZ  Which way?' stands under QUESTIONS with both options  5. Press enter, 2, enter - the row goes and the line says 'answered; an open cockpit of this project passes it on'  6. Look at the session - within about ten seconds it receives 'BDA5BZ Which way?: Right', and the question is under Answered in the pane and gone from Comms"
review-verdict-gaps: |-
  note: edge: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2902 (answerFromBoard) - with two cockpits open, one that stops between settling the question and sending the answer loses it: the other sees the same answer as already settled, passes nothing on and forgets it, so the asker never hears it. Only a retry in the same session is covered (broken). Read, not run; closing it needs a delivered mark in the list
  note: edge: core/mod/builtin/jaira-cockpit/hooks/register.tsx:4241 - the look for answers every ten seconds makes clock-heavy mod tests slower: "a pull request that never appears is looked for twenty times" took 3.3 to 5.0 s against 2.3 to 3.3 s before, with a limit of 5 s, so it can time out on a loaded machine (measured by the previous review, not again here)
  note: limit: a question answered in the chat comes back from the ticket's question field when the ticket changes more than a minute later with the question still set; the code prefers one shown twice over one nobody sees
stop-after-fix: ""
given-back: 0 before round 4
---

# Offene Fragen und Erinnerungen aus dem Cockpit stehen auch in den Notifications (Comms, jaira inbox) und lassen sich dort beantworten

## Definition of Done

- [x] Offene Fragen dieses Projekts aus ~/.jaira/questions stehen als eigene Eintraege in Comms und 'jaira inbox', mit Text, Optionen und Empfehlung; Fragen anderer Projekte nicht; Test
  proof: TestOnlyTheOpenQuestionsOfTheProjectAreListed (core/question), TestInboxListsTheOpenQuestionsOfTheChats (internal/cli), TestAChatsQuestionIsShownWholeAndAnsweredInComms (internal/tui)
- [x] Eine Antwort in Comms kommt beim Cockpit genauso an wie eine dort gegebene: die Frage ist ueberall erledigt, die Session bekommt die Antwort einmal, am Ticket steht die answer-Notiz; Test
  proof: board.test.ts 'an answer given on the board' > goes once to the session that asked, onto the ticket, into the record and off the list; TestAnAnswerWaitsUntilItIsTaken (core/question)
- [x] Eine im Cockpit beantwortete Frage verschwindet aus Comms, und eine Frage, die auch im Feld 'question' des Tickets steht, erscheint nur einmal; Test
  proof: TestAQuestionSettledInTheCockpitLeavesComms (internal/tui), TestAQuestionInTheChatAndOnItsTicketIsListedOnce (core/inbox)
- [x] Offene after-done-Schritte ('Owed after done') der eigenen Tickets stehen dort auch; Test
  proof: TestStepsOwedAfterDoneAreListed (core/inbox)
- [x] Kein Text einer Frage geht auf einen Ref oder ins Netz; Test
  proof: TestAChatQuestionLeavesThisComputerNowhere (internal/cli); die answer-Notiz des Cockpits aus DoD 2 nennt die Frage wie bisher am Ticket
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/BDA5BZ.md
- [ ] seen by a person: in Comms (i) eine offene Chat-Frage oeffnen, mit enter beantworten; die Antwort kommt in der Session an und die Frage verschwindet in Comms und im Cockpit

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 23:43 · alex** — answer: На утро, не срочно: добавить ли `@Имя`, чтобы человек получал уведомление? -> да можно добавить
- **2026-12-27 23:45 · alex** — Alex 2026-12-28: nicht auf Berk warten. Ist Berk mit CN3SY9/BKHK32/JAS3WT zuerst auf master, mischen wir ein, sonst Berk. Darum: Aenderungen an internal/tui/inbox.go klein halten, Neues in eigene Dateien.
- **2026-12-28 00:49 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 00:52 · alex** — design: die Liste der offenen Fragen liegt im Store von Claude Code, Go kommt nicht heran; ~/.jaira/questions ist nur der Beleg. Darum schreibt Comms die Antwort in ~/.jaira/answers.json (0600, unter Lock), das Cockpit liest die Datei alle 2 s und beantwortet die Frage auf dem Weg eines Klicks im Pane (change/reach/noteAnswer). Wer zuerst kommt, entscheidet der versionierte Store, darum genau einmal. Fragen, die nur noch als Datei offen sind, werden ueber die done-Liste desselben Stores entschieden.
- **2026-12-28 00:52 · alex** — Entscheidungen: (1) 'kein Text einer Frage auf einen Ref' gilt fuer Comms/inbox und den Weg der Antwort; die answer-Notiz am Ticket schreibt weiter das Cockpit wie bisher, mit der Frage darin, weil DoD 2 genau diese Notiz verlangt. (2) Beantworten nur in Comms, nicht mit 'jaira inbox': sonst koennte ein Agent fuer den Menschen antworten. (3) Gleich ist eine Frage mit dem Feld 'question', wenn Ticket und Wortlaut (bis zu den Optionen) gleich sind; anders formulierte bleiben beide stehen, eine zu viel ist besser als eine verlorene.
- **2026-12-28 01:02 · alex** — Code, Tests und Doku stehen. Noch offen: answers.json nach ~/.jaira/questions/ verlegen und dort .gitignore '*' anlegen, denn ~/.jaira kann .jaira eines geteilten Boards sein; dann shipped.sha256 mit scripts/shipped-history.sh --write, wenn die Cockpit-Dateien fertig sind. core/web/ui/dist aendert sich nicht (gebaut und verglichen).
- **2026-12-28 01:02 · alex** — waiting: Tests internal/cli, internal/tui und Cockpit-Mod (heavy, drei Hintergrundlaeufe) since 01:02
- **2026-12-28 01:04 · alex** — waiting: Tests internal/tui, Cockpit-Mod und der eine CLI-Test (heavy) since 01:04
- **2026-12-28 01:13 · alex** — waiting: Cockpit-Tests auf dem Stand von master zum Vergleich (5 Zeitueberschreitungen bei Last oder durch den neuen 2-s-Takt?) since 01:13
- **2026-12-28 01:15 · alex** — Sackgasse: ein eigener 2-s-Takt im Cockpit fuer answers.json macht die Cockpit-Tests rund 25% langsamer (board.test.ts liegt schon nah an der 600-s-Grenze je Datei). Darum haengt der Blick am 10-s-Takt PHONE_EVERY_MS.
- **2026-12-28 01:16 · alex** — waiting: Cockpit-Tests in drei Teilen und die Go-/Web-Tests (heavy) since 01:16
- **2026-12-28 01:22 · alex** — waiting: Vergleich der 8 Zeitueberschreitungen (alle knapp ueber 5 s, Last 12) gegen master (heavy) since 01:22
- **2026-12-28 01:26 · alex** — Cockpit-Tests: in drei Teilen unter Last 12 liefen 8 Tests knapp ueber ihre 5 s; dieselben Bloecke allein: 189 von 189 gruen, gleich schnell wie master (109 s gegen 112 s). board.test.ts am Stueck reisst unter Last die 600-s-Grenze je Datei.
- **2026-12-28 01:26 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 01:26 · alex** — critique: gelesen und stehen gelassen: der Reader merkt sich erledigte Dateien (das Board laedt alle 2 s neu); answerUnlisted bleibt, weil es wirklich Fragen gibt, die nur noch als Datei offen sind (aus der Liste gefallen, Dialoge von Workern).
- **2026-12-28 01:26 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 01:27 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 01:29 · alex** — waiting: bug hunt (Hintergrund-Agent), und auf Wunsch des Teamleads keine neuen Laeufe, bis 0ZSCJJ in 'jaira queue' laeuft, since 01:29
- **2026-12-28 01:30 · alex** — bughunt: change: blocker: internal/tui/inboxanswer.go:97 (keyAnswering, default branch) - class: an answer in own words that starts with a digit naming an option loses that digit, because the digit picks the option and is not kept when typing goes on; examples: with two options "15" is sent as "5" and "2 days" as "days"; with ten or more options "10" picks option 1 and then becomes the own words "0". Existing test covers only a digit after a letter ("qx2") and a pick dropped for letters ("1ok" -> "ok"); read (the scratch test was not run, machine reserved)
- **2026-12-28 01:30 · alex** — bughunt: change: blocker: core/inbox/chatquestion.go:18 (WithChat) - class: a question that stands in the chat and in the question field of its ticket is hidden only while its chat record is open; once a cockpit settles the record, question.Reader.Open leaves it out, WithChat has nothing to match and the ticket row "question:<id>" comes back, unread, until somebody moves the ticket; example: answer it in Comms, the row goes, within about 10 s the cockpit takes the answer and the same question is listed again as new; the same when it is answered in the cockpit. Existing test covers IsAnswered true, not the state after it was taken; read
- **2026-12-28 01:30 · alex** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2869 (boardAnswers) and :2890, :2912 - class: once the list has the answer, a failed delivery is neither retried nor told; examples: (a) reach() ignores the "nobody" of reachOne (asker gone and prompt.submit refused), the answer is then forgotten with answer-taken though Comms said it is passed on, while answerFromPhone reports that case; (b) a throw or a session ending after commit() and before reach(): the retry finds the same answer in done, returns, and answer-taken drops it. The record says answered and the asker never hears it; read
- **2026-12-28 01:30 · alex** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2897 (answerUnlisted) with asks.ts askOfRecord - class: a record does not say who asked (recordOf writes no askedBy), so an answer to a question open only in its file goes into whichever cockpit took it, not to the asker, and nobody is told; example: a worker dismisses its AskUserQuestion dialog, the open record is listed in Comms, the answer lands in the teamlead session and the worker gets nothing; read
- **2026-12-28 01:30 · alex** — bughunt: change: internal/cli/inbox.go:149 (waiting) - class: a source that cannot be read is dropped without a word; examples: asked, _ := ...Open() drops the error, so an unreadable or damaged record gives "Nothing waiting for you." with exit 0, while Comms and the web summary name it; and where loadEnv fails (line 139) chat questions are left out though their files are readable; read
- **2026-12-28 01:30 · alex** — hunt report: 5 findings, all change, 2 blockers, as notes on BDA5BZ | read whole: core/question, core/inbox/{chatquestion,private,derive}.go, internal/tui/{inbox,inboxanswer}.go, internal/cli/{inbox,web_summary}.go, hooks/asks.ts, most of hooks/threads.ts; only the diff and the called paths: core/inbox/{inbox,rows}.go, core/settings/settings.go, core/ticket/store.go, internal/tui/model.go, hooks/register.tsx; tests partly, docs and shipped.sha256 not | nothing was run: the scratch tests were cancelled while waiting in heavy, the machine was reserved for 0ZSCJJ, so all five rest on reading. Not confirmed: whether $.fs.write is atomic; if not, a half-written record would close the answer screen in Comms and drop what was typed (checkAnswering)
- **2026-12-28 01:30 · alex** — bughunt: done at 7f96a4c26 - 5 findings (5 change, 0 pre-existing) in 8 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/chatquestion.go core/inbox/chatquestion_test.go core/inbox/derive.go core/inbox/inbox.go core/inbox/private.go core/inbox/rows.go core/mod/builtin/jaira-cockpit/hooks/asks.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/question/question.go core/question/question_test.go core/release/notes/BDA5BZ.md core/settings/settings.go core/shipped/shipped.sha256 core/ticket/store.go docs/COMMANDS.md internal/cli/inbox.go internal/cli/inboxchat_test.go internal/cli/web_summary.go internal/cli/web_summary_test.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/inboxanswer.go internal/tui/inboxanswer_test.go internal/tui/model.go
- **2026-12-28 01:33 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 01:34 · alex** — hunt report, addition: both blockers now reproduced, ran: heavy --small go test -overlay (scratch test) ./internal/tui -run "TestHunt(Digit|Back)$" | inboxanswer.go:97: typed "2 days", sent "days"; typed "15", sent "5" | chatquestion.go:18: rows while open [chat_question], while the answer waits [], after it was taken [question]. The other three findings still rest on reading
- **2026-12-28 01:34 · alex** — bughunt: done at 7f96a4c26 - 5 findings (5 change, 0 pre-existing) in 8 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/chatquestion.go core/inbox/chatquestion_test.go core/inbox/derive.go core/inbox/inbox.go core/inbox/private.go core/inbox/rows.go core/mod/builtin/jaira-cockpit/hooks/asks.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/question/question.go core/question/question_test.go core/release/notes/BDA5BZ.md core/settings/settings.go core/shipped/shipped.sha256 core/ticket/store.go docs/COMMANDS.md internal/cli/inbox.go internal/cli/inboxchat_test.go internal/cli/web_summary.go internal/cli/web_summary_test.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/inboxanswer.go internal/tui/inboxanswer_test.go internal/tui/model.go
- **2026-12-28 01:35 · alex** — Runde 2, Befunde der bug hunt behoben. Ziffern: was getippt wurde, bleibt den eigenen Worten erhalten; eine zweite Ziffer waehlt neu, wenn sie eine Option nennt. Ticket-Frage: eine beantwortete gilt 24 h als beantwortet (wie die Liste im Cockpit), danach erscheint sie wieder, wenn sie noch am Ticket steht - dann hat sie niemand abgeholt. Zustellung: 'nobody' wird gesagt, ein Abbruch nach dem Eintragen wird in derselben Session nachgeholt; endet die Session genau dazwischen, steht die Antwort nur im Record und am Ticket (gilt fuer jeden Klick im Cockpit auch). Record nennt jetzt asked_by; aeltere ohne das Feld gehen weiter in das Cockpit, das sie abholt. jaira inbox nennt, was es nicht lesen konnte, auf stderr.
- **2026-12-28 01:35 · alex** — waiting: gezielte Tests der Korrekturen (heavy --small) since 01:35
- **2026-12-28 01:41 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 01:42 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 01:42 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 01:42 · alex** — waiting: zweite bug hunt ueber 7f96a4c26..HEAD (Hintergrund-Agent) since 01:42
- **2026-12-28 01:49 · alex** — bughunt: change: blocker: core/question/question.go:77 (isJustAnswered) with core/inbox/chatquestion.go:22 (WithChat) - class: a question that is asked AGAIN on its ticket in the same words (or starting with them, sameQuestion) within 24 h of an answer in the chat is hidden from Comms and jaira inbox, though it is new and waits; WithChat compares only ticket and wording, never whether the ticket's question was set after the answer; example: 'Merge?' answered 'not yet' 20 h ago, the session later moves the ticket to human with 'Merge?' again: the row is missing until the 24 h are over. UpdatedAt alone does not tell the two apart: the cockpit's answer note moves it too; ran: heavy --small go test -overlay (scratch test) ./internal/tui -run TestHunt2Reask (derived 1 entry, after WithChat 0)
- **2026-12-28 01:49 · alex** — bughunt: change: internal/tui/inboxanswer.go:86 (keyAnswering, backspace) - class: digits typed to pick an option cannot be taken back; backspace ignores a.digits, so the deleted digit returns in front of what is typed next; examples: 3 options, keys 1, backspace, '3 d' sends '13 d'; 12 options, keys 1, backspace, 2 sends option 12 instead of 2. Not marked a blocker: the wrong pick or words stand on the screen before enter, and up/down clears the digits; ran: heavy --small go test -overlay (scratch test) ./internal/tui -run TestHunt2Backspace
- **2026-12-28 01:49 · alex** — hunt report: 2 findings, both change, 1 blocker, as notes on BDA5BZ; both reproduced | read as a diff since 7f96a4c26 with the functions around it: core/question, core/inbox/chatquestion.go, internal/cli/inbox.go, internal/tui/inboxanswer.go, hooks/asks.ts, hooks/register.tsx and their tests; the one new file, tests/asks.test.ts, only as its one-line diff | the cockpit tests were not run. Not confirmed, no way found to trigger it: in register.tsx (answerFromBoard, wasBroken) a throw after commit() and before record() makes the retry only pass the answer on, so the record would stay open and the ticket get no note
- **2026-12-28 01:49 · alex** — bughunt: done at 370c6050b - 2 findings (2 change, 0 pre-existing) in 6 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/chatquestion.go core/inbox/chatquestion_test.go core/inbox/derive.go core/inbox/inbox.go core/inbox/private.go core/inbox/rows.go core/mod/builtin/jaira-cockpit/hooks/asks.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/asks.test.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/question/question.go core/question/question_test.go core/release/notes/BDA5BZ.md core/settings/settings.go core/shipped/shipped.sha256 core/ticket/store.go docs/COMMANDS.md internal/cli/inbox.go internal/cli/inboxchat_test.go internal/cli/web_summary.go internal/cli/web_summary_test.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/inboxanswer.go internal/tui/inboxanswer_test.go internal/tui/model.go
- **2026-12-28 01:50 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 01:50 · alex** — Runde 3: eine beantwortete Frage bleibt nur verborgen, bis sich ihr Ticket mehr als 1 min nach der Antwort wieder aendert - das Ticket sagt nicht, wann seine Frage gesetzt wurde, und eine doppelt gezeigte ist besser als eine neue, die niemand sieht. Folge: notiert die Session etwas, ohne das Feld zu leeren, steht die alte Frage wieder in Comms. Backspace nimmt eine getippte Optionsziffer zurueck.
- **2026-12-28 01:51 · alex** — waiting: gezielte Go-Tests (heavy --small) since 01:51
- **2026-12-28 01:58 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 01:58 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 01:58 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 01:59 · alex** — waiting: dritte bug hunt ueber 370c6050b..HEAD (Hintergrund-Agent) since 01:59
- **2026-12-28 02:00 · alex** — bughunt: change: internal/tui/inboxanswer.go:87 (keyAnswering, backspace) - class: taking back a digit does not restore the pick from before it when the digits left name no option as one number: pickNumber(left) falls back only to the last digit when it gets that digit alone, here it gets the whole rest, so the rest becomes the reader's own words; needs 3 digits typed, the first two together above the number of options; example: 3 options, keys 1, 2 pick option 2, but 1, 2, 3, backspace, enter sends '12' in own words instead of option 2; going on with backspace, backspace, 2 sends '2' as own words, not option 2. Not marked a blocker: 'your own words: 12' stands on the screen before enter, and up/down picks again; ran: heavy --small go test -overlay (scratch test) ./internal/tui -run TestHunt3Back
- **2026-12-28 02:00 · alex** — hunt report: 1 finding, change, no blocker, as a note on BDA5BZ; reproduced | read as a diff since 370c6050b with the functions around it: core/inbox/chatquestion.go, core/question/question.go, internal/tui/inboxanswer.go and their tests; no new file | the cockpit tests were not run (no change there). This hunter printed the whole ticket with jaira show before reading the role, so it was not blind to the notes of the earlier rounds
- **2026-12-28 02:00 · alex** — bughunt: done at eadbe86aa - 1 finding (1 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/chatquestion.go core/inbox/chatquestion_test.go core/inbox/derive.go core/inbox/inbox.go core/inbox/private.go core/inbox/rows.go core/mod/builtin/jaira-cockpit/hooks/asks.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/asks.test.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/question/question.go core/question/question_test.go core/release/notes/BDA5BZ.md core/settings/settings.go core/shipped/shipped.sha256 core/ticket/store.go docs/COMMANDS.md internal/cli/inbox.go internal/cli/inboxchat_test.go internal/cli/web_summary.go internal/cli/web_summary_test.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/inboxanswer.go internal/tui/inboxanswer_test.go internal/tui/model.go
- **2026-12-28 02:00 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 02:00 · alex** — waiting: review durch einen neuen Agenten (Herdr-Tab BDA5BZ/review) since 02:00
- **2026-12-28 02:49 · alex** — review: done at eadbe86aa
- **2026-12-28 02:49 · alex** — review: fix-now: internal/tui/inboxanswer.go:87 - backspace after three digits: with 3 options 1, 2, 3, backspace, enter sends "12" as own words instead of option 2. When the digits left name no option together, pick the one their last digit names; add the case to TestAnOptionIsPickedByItsNumberAndTheNumberTakenBack
- **2026-12-28 02:49 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 02:50 · alex** — stop-after-fix gesetzt (worker): eine fix-now-Notiz der review, wenige Zeilen, kein Lock, kein Parser
- **2026-12-28 02:52 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 02:52 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 02:52 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 02:53 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 02:53 · alex** — waiting: review der Korrektur durch einen neuen Agenten (Herdr-Tab) since 02:53
- **2026-12-28 02:55 · alex** — review: done at 4b75b66ef
- **2026-12-28 02:55 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 02:57 · alex** — report: offene Chat-Fragen und after-done-Schritte stehen in Comms und 'jaira inbox', eine Chat-Frage wird in Comms beantwortet und vom Cockpit an die Session gegeben | signoff, context 228k of 1000k, cache warm 60 min | offen: Punkt 7 (Mensch) auf https://claude.ai/artifact/8o2drBnGRW8mNduo9qcepD; whole suite: not run yet; 3 note-Zeilen der review; die answer-Notiz des Cockpits am Ticket nennt den Fragetext wie bisher und geht mit dem Ticket auf den Ref
- **2026-12-28 02:58 · alex** — Given back from signoff (teamlead 2026-12-28), eine Runde, solange Alex schlaeft: (1) edge register.tsx:2902: die Antwort eines Menschen darf nicht verloren gehen, auch wenn bei zwei offenen Cockpits eines zwischen Erledigen und Senden endet; Zustellung erst als erledigt merken, wenn sie gesendet ist, sonst uebernimmt sie das andere; lieber selten zweimal als nie, mit Test. (2) edge register.tsx:4241: der Blick alle 10 s darf die Mod-Tests nicht an ihre 5-s-Grenze bringen; z.B. nur nachsehen, wenn eine Frage dieses Projekts offen ist. Danach Bughunt ueber den Kopf des Branches (der letzte deckt 4b75b66ef nicht). DoD 7 bleibt Alex' Sache; die Abnahmeseite danach auf den neuen Stand bringen.
- **2026-12-28 02:59 · alex** — Plan der Runde: (1) der beantwortete Eintrag in der gemeinsamen Liste traegt 'sending' bis nach dem Senden; ein anderes Cockpit laesst die Antwort so lange liegen und uebernimmt sie nach 30 s. (2) alle 10 s nur bei offener Frage dieses Projekts oder offener Zustellung, sonst einmal je Minute (Fragen, die nur als Datei offen sind).
- **2026-12-28 03:00 · alex** — waiting: Messung gegen master und gezielte Tests (heavy --small) since 03:00
- **2026-12-28 03:29 · alex** — Messung 'a pull request that never appears', Median aus 6 im Wechsel: master 2,85 s, dieser Stand 2,79 s, der vorige Stand 3,14 s (CPU 3,76 / 3,63 / 3,74 s). Unter Last reissen die Uhr-Tests ihre 5 s auch auf master.
- **2026-12-28 03:30 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
