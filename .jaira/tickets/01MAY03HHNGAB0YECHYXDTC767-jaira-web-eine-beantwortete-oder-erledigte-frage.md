---
id: 01MAY03HHNGAB0YECHYXDTC767
title: "jaira web: eine beantwortete oder erledigte Frage verschwindet, und man kann eine Frage selbst schliessen"
status: critique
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
updated-at: 2026-12-28T11:29:17Z
updated-by: alex
claimed-by: NVV6MG-89731
claimed-at: 2026-12-28T10:09:42Z
executed-by: opus-5-6 medium
outcome-what: "jaira web closes chat questions without an answer, one by one or several through a confirming dialog, on Waiting and Messages. Close settles the record and leaves a 'closed' entry in answers.json, which the cockpit takes to drop the question from its list. The cockpit writes the ticket's lane into the record; jaira counts the question as settled once the ticket left it. The page says when the asking session has ended or is not known."
outcome-why: "Only a running cockpit settled a question's file, so answered or abandoned questions stayed in the browser for days."
outcome-resolves: "All six items, each with its test. Checked: concurrency (parallel Close under the answers lock, tested), error paths (partial failure names each question left), unusual input (reworded, unreadable, already answered, foreign file names), permissions (own user on loopback, signature elsewhere, only files on the project's own list are written)."
review-summary: none
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "round 3 (fix after the hunt): nothing removed. isReused reads field 22 of /proc/<pid>/stat as core/queue/load_linux.go:32 reads the CPU ticks; left apart: private to another package, other fields, Linux build only. From round 2: dropped the unused export of the Closed type; the close() of Waiting and Messages stay two; Close and Give share answerTo and the lock but keep their own checks"
hunt-verdict: "fail: hunt at 14380ec3a, 2 blockers: a write that is no move hides an open question on a board without a remote; a session under another CLAUDE_CONFIG_DIR reads as ended"
test-verdict: "pass: at 14380ec3a internal/cli (questions, inbox, messages, proxy, summary, waiting), core/question and core/session with -race, internal/wintrap and the shipped-files test green, each exit 0; core/web, core/inbox and the page's 188 tests green in the round before and untouched since. DoD 1-6 checked against the tests they name. Seen: scratch board without a remote, ticket moved in a worktree: the question shows in both checkouts, and is gone in the worktree once the ticket leaves the lane; one and several closed in a real browser in round 1. Failure path: a reworded or foreign question is refused by name and the rest closed. Two writers: TestClosingAtOnceLosesNothing. Not run: the whole suite (tests: affected)"
---

# jaira web: eine beantwortete oder erledigte Frage verschwindet, und man kann eine Frage selbst schliessen

## Definition of Done

- [x] Jede Frage unter Waiting und Messages hat 'Close without an answer'; danach ist sie in Web, Comms, 'jaira inbox' und Cockpit weg, und keine Session bekommt eine Antwort; Test
  proof: TestAQuestionClosedOnThePageIsGoneEverywhere (Messages, Waiting, Summary, jaira inbox; Comms reads the same inbox.Look); board.test.ts 'a question closed there goes off the list, and no session and no ticket hears of it'
- [x] Mehrere Fragen lassen sich auf einmal schliessen, z.B. alle, die aelter als ein Tag sind, mit Rueckfrage; Test
  proof: TestClosingSeveralClosesWhatItCanAndNamesTheRest; close.test.ts 'ticked beforehand are the questions older than a day'; dialog features/close-questions/ui/CloseSeveral.svelte
- [x] Eine Frage zu einem Ticket, das seit der Frage die Lane verlassen hat, in der es wartete, gilt als erledigt; Test
  proof: TestAQuestionWhoseTicketLeftItsLaneIsSettled (refs), TestABehindCopyOfATicketSettlesNoQuestion (no remote, two checkouts); board.test.ts 'the record says the lane of a ticket'
- [x] Eine Frage, deren Session nicht mehr laeuft, ist als solche gekennzeichnet, damit man sieht, dass niemand mehr auf die Antwort wartet; Test
  proof: TestThePageSaysWhetherAnybodyWaitsForTheAnswer, TestAgentsRunning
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
- **2026-12-28 11:12 · alex** — waiting: bug hunter and tests since 11:12
- **2026-12-28 11:15 · alex** — bughunt: change: blocker: core/question/question.go:232 (Current: now.Status != q.Lane) - class: the ticket copy this checkout reads is OLDER than the question, and any lane other than the recorded one counts as 'left it since'; nothing compares the ticket's time with q.Asked. Hits every board without a usable remote whose ticket moved in a worktree, through all callers: web_summary.go asked(), web_messages.go mailboard(), inbox.go waiting(), tui/inboxanswer.go chatQuestions(). example: main checkout still says in-progress, the worktree moved the ticket to human, the cockpit records lane human: the open question is missing in the main checkout, no error, and shown in the worktree; before this change it was listed in both. With a remote the ref's state is read and it is shown. ran: probe repo without remote, 'jaira inbox' in both checkouts (main: 'Nothing waiting for you.', exit 0; worktree: question listed)
- **2026-12-28 11:15 · alex** — bughunt: change: blocker: core/session/agent.go:36 (running stays nil without a session file) - class: no Claude Code session runs at all, and clean exits removed their files (on this machine every file left belongs to a live pid); an existing but empty sessions directory is treated like no Claude Code. example: the last session ends, then every question on Waiting and Messages says 'It is not known which session asked, or whether it still runs' instead of 'The session that asked has ended', though asked_by is on record. Unmet definition-of-done item 4 in that state. ran: RunningAgents() with an empty ~/.claude/sessions (nil), closableQuestion maps nil to unknown (read)
- **2026-12-28 11:15 · alex** — bughunt: change: core/session/agent.go:40 - class: a session file left by a killed session or a reboot whose pid now belongs to another process; only the pid is checked, though the file carries procStart and ClaimProcessAlive guards the same case by process name. example: {"sessionId":"x","pid":1} counts x as running, so its question gets no 'has ended' note. Edge. ran: RunningAgents() with that file (map[x:true])
- **2026-12-28 11:15 · alex** — hunt report: 3 findings, 3 change (2 blockers, 1 edge), 0 pre-existing, notes on DTC767 | read whole: core/question/question.go, core/session/agent.go, core/web/questions.go and phone.go, internal/cli/web_questions.go, web_messages.go, web_summary.go, internal/tui/inboxanswer.go, features/close-questions, WaitingPage, QuestionCard, MessagesPage, NoticeList; read in part, around the change and its call paths: asks.ts, threads.ts, register.tsx, core/web/web.go, messages.go, summary.go, internal/cli/inbox.go, tests, docs; dist only listed | not checked: no live cockpit and no browser was run, so the cockpit taking a closed entry and the pages are judged by reading; no test suite was run. The hunter saw the ticket's story (one jaira show at the start), so this was not a fully blind hunt
- **2026-12-28 11:15 · alex** — bughunt: done at 03b513155 - 3 findings (3 change, 0 pre-existing) in 7 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/asks.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/threads.ts core/mod/builtin/jaira-cockpit/tests/asks.test.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/question/question.go core/question/question_test.go core/release/notes/DTC767.md core/session/agent.go core/session/agent_test.go core/shipped/shipped.sha256 core/web/messages.go core/web/messages_test.go core/web/phone.go core/web/questions.go core/web/summary.go core/web/ui/dist/assets/index-DnoSEDee.css core/web/ui/dist/assets/index-_E7PbmQZ.js core/web/ui/dist/assets/index-eD06cyKf.css core/web/ui/dist/assets/index-xzdJoT48.js core/web/ui/dist/index.html core/web/ui/src/entities/message/model/types.ts core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/features/close-questions/api/questions.ts core/web/ui/src/features/close-questions/index.ts core/web/ui/src/features/close-questions/model/close.test.ts core/web/ui/src/features/close-questions/model/close.ts core/web/ui/src/features/close-questions/ui/AskerNote.svelte core/web/ui/src/features/close-questions/ui/CloseSeveral.svelte core/web/ui/src/pages/messages/ui/MessagesPage.svelte core/web/ui/src/pages/messages/ui/NoticeList.svelte core/web/ui/src/pages/waiting/model/question.test.ts core/web/ui/src/pages/waiting/model/question.ts core/web/ui/src/pages/waiting/ui/QuestionCard.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/web.go core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/inbox.go internal/cli/web_messages.go internal/cli/web_questions.go internal/cli/web_questions_test.go internal/cli/web_summary.go internal/tui/inboxanswer.go
- **2026-12-28 11:17 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 11:18 · alex** — fixed the hunt's three: Current compares the ticket's last write with the time asked (older copy = not known, question stays); an existing empty sessions/ means every session ended; procStart guards a reused pid. waiting: internal/cli tests (own run) since 11:18
- **2026-12-28 11:23 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 11:24 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 11:24 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 11:24 · alex** — waiting: second bug hunter and tests of the fix since 11:24
- **2026-12-28 11:25 · alex** — bughunt: change: blocker: core/question/question.go:217 (now.UpdatedAt.Before(q.Asked)) - class: the ticket copy this checkout reads is BEHIND in its lane but was written after the question, by anything that is no move (note, set, tag, dod); updated-at proves a write, not that the lane was left since. Board without a usable remote only; reaches web, Messages, jaira inbox and Comms through every caller of Current. example: main checkout says backlog, the worktree moved the ticket to human, the question is asked with lane human; 'jaira note' in the main checkout then makes the open question vanish there without a word, while the worktree still lists it. ran: probe repo without remote, jaira inbox in both checkouts before and after the note (main: listed, then 'Nothing waiting for you.', exit 0)
- **2026-12-28 11:26 · alex** — bughunt: change: blocker: core/session/agent.go:27-34 - class: the asking session keeps its files under a CLAUDE_CONFIG_DIR that jaira web was not started with, while ~/.claude/sessions exists; since 14380ec3a an empty one is enough to count as known (before: only one with a readable file in it). A running session is then marked 'has ended' instead of 'not known', which invites closing a question somebody waits on. Needs a second config directory; this machine has only ~/.claude. example: ~/.claude/sessions empty, live session in other/sessions. ran: scratch test of RunningAgents (without the variable: known=true live=false; with it: live=true); the page's text itself read, not run
- **2026-12-28 11:26 · alex** — bughunt: change: core/question/question.go:217 - class: the lane was left after the question, but updated-at is older than asked: status edited by hand in the file, or (read, not run) moved on a machine whose clock is behind. The question stays open until the next write or until a running cockpit settles it; before 14380ec3a it was settled. Edge, errs to the safe side. example: status backlog -> todo by hand, question with lane backlog still listed. ran: probe repo, sed on the ticket file, jaira inbox
- **2026-12-28 11:26 · alex** — hunt report: 3 findings, 3 change (2 blockers, 1 edge), 0 pre-existing, notes on DTC767 | follow-up hunt: read as a diff since 03b513155 with the code around it: core/question/question.go, core/session/agent.go and both tests; no file new to the change | not checked: no browser, no live cockpit, no macOS or Windows; whether Claude Code writes its session files atomically (one half-written now reads as 'ended' for one look, also when it is the only one); no test suite run. procStart was compared with /proc on 3 live sessions and matches. The hunter ran a full 'jaira show' before reading its rules and saw the ticket's story and the last hunt's notes: not a blind hunt
- **2026-12-28 11:26 · alex** — bughunt: done at 14380ec3a - 3 findings (3 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/asks.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/threads.ts core/mod/builtin/jaira-cockpit/tests/asks.test.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/question/question.go core/question/question_test.go core/release/notes/DTC767.md core/session/agent.go core/session/agent_test.go core/shipped/shipped.sha256 core/web/messages.go core/web/messages_test.go core/web/phone.go core/web/questions.go core/web/summary.go core/web/ui/dist/assets/index-DnoSEDee.css core/web/ui/dist/assets/index-_E7PbmQZ.js core/web/ui/dist/assets/index-eD06cyKf.css core/web/ui/dist/assets/index-xzdJoT48.js core/web/ui/dist/index.html core/web/ui/src/entities/message/model/types.ts core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/features/close-questions/api/questions.ts core/web/ui/src/features/close-questions/index.ts core/web/ui/src/features/close-questions/model/close.test.ts core/web/ui/src/features/close-questions/model/close.ts core/web/ui/src/features/close-questions/ui/AskerNote.svelte core/web/ui/src/features/close-questions/ui/CloseSeveral.svelte core/web/ui/src/pages/messages/ui/MessagesPage.svelte core/web/ui/src/pages/messages/ui/NoticeList.svelte core/web/ui/src/pages/waiting/model/question.test.ts core/web/ui/src/pages/waiting/model/question.ts core/web/ui/src/pages/waiting/ui/QuestionCard.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/web.go core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/inbox.go internal/cli/web_messages.go internal/cli/web_questions.go internal/cli/web_questions_test.go internal/cli/web_summary.go internal/tui/inboxanswer.go
- **2026-12-28 11:28 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 11:29 · alex** — fixed at the cause, the updated-at comparison is gone again. Lane left: with refs the ticket's lane is everybody's and is compared; without a remote only a lane move in the journal (shared by all worktrees) since the question counts. Limit, kept on purpose: status edited by hand in the file on a board without a remote settles nothing, the question stays until closed. Session ended: said only for one whose conversation file lies in a Claude Code directory that was read, else 'not known'; Claude Code deletes old conversations (30 days by default), such a question then says 'not known'.
- **2026-12-28 11:29 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
