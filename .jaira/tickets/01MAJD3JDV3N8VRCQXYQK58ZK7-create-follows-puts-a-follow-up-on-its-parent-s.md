---
id: 01MAJD3JDV3N8VRCQXYQK58ZK7
title: "jaira create says nothing about the board, so follow-ups pile up on the wrong one"
status: testing
ready: true
creator: Sascha
goal: "A ticket created with --follows lands on the board its subject belongs to, and the person sees which board it went to and why; a repo with a code board and a docs board does not silently fill the docs board with code bugs."
context: |-
  What is wrong: in a repository with two boards, a follow-up created with 'jaira create --follows <parent>' lands on the parent's board, without --board and without a word about it.
  Seen on 2026-12-23 with jaira 0.6.14 in a repository with one board for code and one for processes and docs; 'jaira boards' shows a description for both.
  A few code tickets were filed on the docs board by mistake, and every bug-hunt follow-up of them inherited that board. By evening 38 code tickets stood there; the person noticed it by looking at the board, not from any message.
  Cost: those tickets ran through the docs lanes, whose prompts are written for text, not code; the code board's lanes were skipped.
  There it was put right by hand with 'jaira set <id> board=default'.
  Open questions for the design: should --follows inherit the board at all; should create compare title and context with the board descriptions and warn on a mismatch (the teamlead skill already asks agents to read 'jaira boards', but workers who file a follow-up in a hurry skip that).
definition-of-done: "jaira create --follows <parent> without --board either uses today's board or says on stderr which board it chose and why; test with a parent on a second board"
tags: []
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T21:32:21Z
updated-at: 2026-12-23T21:50:21Z
assignee: Sascha
updated-by: Sascha
claimed-by: NX2CFP-3642598
claimed-at: 2026-12-23T21:35:07Z
outcome-what: "jaira create names the board in its confirmation where the repo has several, and says on stderr when a follow-up is on another board than the ticket it follows, with the set line that moves it; seven skills/lane prompts tell agents to choose the board by subject"
outcome-why: "--follows does not carry the board over and create said nothing about the board, so follow-ups piled up on the wrong one unnoticed"
outcome-resolves: "1: followsAcrossBoards on stderr, --json too; 2: [board x] in the Created line; 3: worker, bughunt, dispatcher, signoff, acceptance, jaira skills and testing lane; 4: core/release/notes/K58ZK7.md. Checked: errors (unloadable parent gives no note, ticket is written), input (explicit default, one board, no parent); concurrency and permissions unchanged"
review-summary: none
review-gaps: "followsAcrossBoards reads the board off the ticket instead of taking it as a parameter; kept the skills' sentence repeated per file, each is loaded on its own"
---

# create --follows puts a follow-up on its parent's board, so code findings pile up on a docs board

## Definition of Done

- [x] jaira create --follows <parent> without --board either uses today's board or says on stderr which board it chose and why; test with a parent on a second board
  proof: internal/cli/tickets.go followsAcrossBoards; TestCreateSaysWhichBoardAFollowUpIsOn (stderr, with and without --json)
- [x] jaira create prints the board name in its confirmation line whenever the repo has more than one board; test
  proof: internal/cli/tickets.go newCreateCmd, 'Created ... [board x]'; TestCreateSaysWhichBoardAFollowUpIsOn, TestCreateNamesNoBoardWhereThereIsOne
- [x] the worker and bughunt skills tell agents to pass --board for follow-ups when jaira boards lists more than one board
  proof: jaira-worker/SKILL.md 'The bug hunt', jaira-role-bughunt/SKILL.md 'Given paths only'; also signoff, acceptance, dispatcher, jaira skill, testing lane
- [x] Release note in core/release/notes/K58ZK7.md
  proof: core/release/notes/K58ZK7.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-23 21:34 · Sascha** — teamlead 2026-12-23, nachgestellt in einem Wegwerf-Repo mit zwei Boards (jaira 0.6.14): 'jaira create --follows <parent>' erbt das Board NICHT. Der Parent lag auf dem zweiten Board, das neue Ticket landete auf default, auch vom Branch des Parents aus, und create sagte nichts ueber das Board. Der Titel des Tickets stimmt also fuer die CLI nicht. Auf das Board des Parents legen es nur: das Cockpit (createFollowUps in register.tsx reicht --board des Parents weiter), das Terminal-Board (internal/tui/followup.go) und Agenten, die selbst --board mitgeben. Die Skills jaira-worker, jaira-role-bughunt, jaira-role-signoff, jaira-role-acceptance und die testing-Lane nennen create --follows ohne ein Wort zum Board; nur jaira-teamlead sagt, wie man es waehlt.
- **2026-12-23 21:34 · Sascha** — decision (teamlead 2026-12-23): kein Abgleich von Titel oder Kontext mit den Board-Beschreibungen, kein neuer Mechanismus. create nennt das Board, sobald das Repo mehr als eins hat, und sagt es dazu, wenn der Parent auf einem anderen liegt. Die Skills und die testing-Lane bekommen je einen Satz: das Board nach dem Thema waehlen, nicht nach dem Parent. Cockpit und Terminal-Board bleiben beim Board des Parents, denn dort waehlt eine Person; Cockpit-Dateien nicht anfassen, drei andere Branches aendern sie. Keine Namen anderer Projekte in Ticket, Commit oder Test. Die Jagd laeuft nach dem letzten Code-Commit; vor signoff upstream/master hineinnehmen, scripts/shipped-history.sh --write, normal pushen. Go-Tests mit nice -n 19 und GOMAXPROCS=4 go test -p 2 unter flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock.
- **2026-12-23 21:35 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 21:49 · Sascha** — in-progress: volle Suite, vet und shipped-history --check gruen. create haengt '[board x]' ans Ende der Created-Zeile (nur bei mehreren Boards), damit 'Created <ID>  <Titel>' vorn gleich bleibt. Den Hinweis auf ein anderes Board gibt es auch bei ausdruecklichem --board, nur ohne den Grund 'because no --board was given'. Cockpit und Terminal-Board unveraendert.
