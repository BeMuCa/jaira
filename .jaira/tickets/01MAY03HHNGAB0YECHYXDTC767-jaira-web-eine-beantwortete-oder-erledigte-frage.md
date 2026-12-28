---
id: 01MAY03HHNGAB0YECHYXDTC767
title: "jaira web: eine beantwortete oder erledigte Frage verschwindet, und man kann eine Frage selbst schliessen"
status: testing
ready: true
creator: alex
assignee: alex
goal: "Unter Waiting stehen im Browser nur Fragen, die wirklich noch offen sind; was erledigt ist, raeumt man mit einem Druck weg."
context: |-
  Alex am 2026-12-28: 'В вебе есть вопросы, на которые уже ответили, но они там; как их отменить?'
  Das Web zeigt jede Datei unter ~/.jaira/questions, in der weder 'answer' noch 'settled' steht (internal/cli/web_summary.go, seit BDA5BZ core/question). Auf dem Server sind es am 2026-12-28 27 Stueck, die aelteste vom 24.12.
  Warum sie bleiben: die Datei schliesst nur das Cockpit. Endet die Session, wird sie zusammengefasst, oder antwortet die Person frei im Chat ('Я принимаю'), bleibt die Datei offen.
  Schliessen ohne Antwort geht heute nur im Cockpit im Terminal: Taste x auf 'Waiting for you' (dismissAsk in hooks/register.tsx). Im Web fehlt es; 'done' auf der Seite Messages blendet nur den Eintrag dort aus.
definition-of-done: "Jede Frage unter Waiting und Messages hat 'Close without an answer'; danach ist sie in Web, Comms, 'jaira inbox' und Cockpit weg, und keine Session bekommt eine Antwort; Test"
tags:
  - web
  - cockpit
blocked-by: []
related:
  - 01MAWXXZJE43GEMB8F5XBDA5BZ
  - 01MAWXY73RWAJD8WH1M33RYR2E
  - 01M6H737KDSDZK78K4KRPB664F
commits: []
created-at: 2026-12-28T09:36:02Z
updated-at: 2026-12-28T11:11:59Z
updated-by: alex
claimed-by: NVV6MG-89731
claimed-at: 2026-12-28T10:09:42Z
executed-by: opus-5-6 medium
outcome-what: "jaira web closes chat questions without an answer, one by one or several through a confirming dialog, on Waiting and Messages. Close settles the record and leaves a 'closed' entry in answers.json, which the cockpit takes to drop the question from its list. The cockpit writes the ticket's lane into the record; jaira counts the question as settled once the ticket left it. The page says when the asking session has ended or is not known."
outcome-why: "Only a running cockpit settled a question's file, so answered or abandoned questions stayed in the browser for days."
outcome-resolves: "All six items, each with its test. Checked: concurrency (parallel Close under the answers lock, tested), error paths (partial failure names each question left), unusual input (reworded, unreadable, already answered, foreign file names), permissions (own user on loopback, signature elsewhere, only files on the project's own list are written)."
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "dropped the unused export of the Closed type. Left: the close() of the pages Waiting and Messages stay two (one hides what the cockpit still lists and signs always, the other reloads its list); Close and Give share answerTo and the lock but keep their own checks (Give refuses a settled question, Close counts it)"
---

# jaira web: eine beantwortete oder erledigte Frage verschwindet, und man kann eine Frage selbst schliessen

## Definition of Done

- [x] Jede Frage unter Waiting und Messages hat 'Close without an answer'; danach ist sie in Web, Comms, 'jaira inbox' und Cockpit weg, und keine Session bekommt eine Antwort; Test
  proof: TestAQuestionClosedOnThePageIsGoneEverywhere (Messages, Waiting, Summary, jaira inbox; Comms reads the same inbox.Look); board.test.ts 'a question closed there goes off the list, and no session and no ticket hears of it'
- [x] Mehrere Fragen lassen sich auf einmal schliessen, z.B. alle, die aelter als ein Tag sind, mit Rueckfrage; Test
  proof: TestClosingSeveralClosesWhatItCanAndNamesTheRest; close.test.ts 'ticked beforehand are the questions older than a day'; dialog features/close-questions/ui/CloseSeveral.svelte
- [x] Eine Frage zu einem Ticket, das seit der Frage die Lane verlassen hat, in der es wartete, gilt als erledigt; Test
  proof: TestAQuestionWhoseTicketLeftItsLaneIsSettled; board.test.ts 'the record says the lane of a ticket'
- [x] Eine Frage, deren Session nicht mehr laeuft, ist als solche gekennzeichnet, damit man sieht, dass niemand mehr auf die Antwort wartet; Test
  proof: TestThePageSaysWhetherAnybodyWaitsForTheAnswer, TestAgentRunning
- [x] Ueber --allow-host nur mit entsperrtem Geraet und unterschrieben, wie das Antworten; Test
  proof: TestMessagesAreForThePersonAlone (close: unsigned 403, signed 200), TestAnUnlockedDeviceReadsTheMessages (/api/questions)
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/DTC767.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 10:08 · alex** — Teamlead 2026-12-28: der Zweig steht auf origin/feat/bda5bz (PR 385, landet gerade; core/question ist von dort). T81WNT landet danach. Alex hat danach gefragt, also vor anderem. Das Schliessen soll denselben Weg gehen wie das Antworten aus Comms (~/.jaira/answers.json, das Cockpit erledigt), und wo kein Cockpit mehr laeuft, die Datei selbst.
- **2026-12-28 10:09 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 10:12 · alex** — decisions (worker, settled from code): 1) Close writes the record itself (settled: dismissed) AND leaves a 'closed' entry in questions/answers.json, always both - so nobody has to know whether a cockpit runs; the cockpit takes the entry like an answer and drops the question from its list, sending nothing to any session. 2) 'left its lane' = the cockpit writes the lane it already watches (aboutLane) into the record; jaira compares it with the ticket's lane now, same rule as the cockpit's own 'moved'. Records written before that have no lane and stay until closed. 3) 'session not running' = asked_by against ~/.claude/sessions/<pid>.json with a live pid; no asked_by (older cockpit) is shown as unknown, not as gone. 4) several at once = one dialog with a checkbox per question, those older than a day ticked beforehand; its button is the confirmation. 5) a closed question also keeps the same question in its ticket's field out of Comms until the ticket changes, as an answered one does.
- **2026-12-28 10:45 · alex** — live check (isolated home, headless Chromium, device registered over HTTPS, simulated cockpit): one closed on Waiting while the cockpit still listed it, several closed after the dialog, one closed on Messages on the computer; 'jaira inbox' lost each. A question the cockpit dismissed (x) now also keeps the same question in its ticket's field off the list - BDA5BZ had it the other way round, but then a closed question would come back through the ticket.
- **2026-12-28 10:45 · alex** — waiting: go tests for internal/cli and internal/tui in the heavy queue (own runs) since 10:45
- **2026-12-28 10:54 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 10:55 · alex** — waiting: tests of the critique fixes (own run) since 10:55
- **2026-12-28 10:55 · alex** — critique: WaitingPage.svelte: with no question on the cockpit's list but some in records, the page says 'No question from the chats is open' above 'Close several (n open)' - say that the rest is in the records alone; core/session/agent.go + web_questions.go: AgentRunning reads every session file anew for each question (27 x 15 reads per poll) - read the running sessions once per answer and look each question up
- **2026-12-28 10:55 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 11:10 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 11:11 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 11:11 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
