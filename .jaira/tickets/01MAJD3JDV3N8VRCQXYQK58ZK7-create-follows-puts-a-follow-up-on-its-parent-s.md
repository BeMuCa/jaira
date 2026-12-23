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
updated-at: 2026-12-23T21:56:33Z
assignee: Sascha
updated-by: Sascha
claimed-by: NX2CFP-3642598
claimed-at: 2026-12-23T21:35:07Z
outcome-what: "jaira create names the board in its confirmation where the repo has several, and says on stderr when a follow-up is on another board than the ticket it follows; seven skills/lane prompts tell agents to choose the board by subject"
outcome-why: "--follows does not carry the board over and create said nothing about the board, so follow-ups piled up on the wrong one unnoticed"
outcome-resolves: "1: followsAcrossBoards on stderr, --json too, parent's board read from its ref; 2: [board x] in the Created line; 3: worker, bughunt, dispatcher, signoff, acceptance, jaira skills and testing lane; 4: core/release/notes/K58ZK7.md. Checked: errors (unloadable parent gives no note, ticket is written), input (explicit default, one board, no parent, stale parent file); concurrency and permissions unchanged"
review-summary: none
review-gaps: "followsAcrossBoards reads the board off the ticket instead of taking it as a parameter; the unrunnable 'jaira set' hint is gone; kept the skills' sentence repeated per file, each is loaded on its own"
hunt-verdict: "fail: the 'jaira set' line in the note cannot run while the ticket is only on its ref; the parent's board is read from a possibly stale file"
test-verdict: "fail: suite not run on this round, stopped for the fix; DoD 1-4 seen in the built binary, bad --follows exits 5 and bad --board exits 2 with nothing written, two parallel creates both land"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
- **2026-12-23 21:50 · Sascha** — waiting: bug hunt (Subagent) und volle Suite (Hintergrundlauf) since 22:50
- **2026-12-23 21:54 · Sascha** — bughunt: change: blocker: internal/cli/tickets.go:207 - class: the note followsAcrossBoards prints gives a 'jaira set <new> board=<parent board>' line that cannot run in the state create has just left behind; example 1, the normal case on every board with a remote: create files the ticket on its ref only and removes the file, so the printed command answers 'on its ref and not on your disk; pull it first', exit 3, and nothing moves - it needs 'jaira pull <id>' first, which also claims the ticket; example 2: the parent's board has no lane files here any more, the command answers 'no such board', exit 2. core/release/notes/K58ZK7.md:2 promises the same line 'moves the new one'. Marked blocker because the text is false on every shared board; the refusal itself is loud and loses nothing. The tests miss it: newTwoBoards has no remote and never runs the printed command; ran: create --follows in a scratch repo with a bare remote, then the printed line (exit 3), after jaira pull exit 0; and with boards/docs removed (exit 2)
- **2026-12-23 21:54 · Sascha** — bughunt: change: internal/cli/tickets.go:198 - class: the parent's board is read from the file on disk (s.Load) without s.Newest, so a file older than its ref gives the wrong board; example: the parent was moved from docs to default in another clone and fetched here, 'jaira show' already says default (behind its ref), but create --follows prints 'which it follows, is on docs' and advises 'jaira set <new> board=docs', which would put the follow-up on the board the parent has left; the opposite move is silent where it should speak (read, not run). Edge, not a blocker: only a stderr hint, and only with a stale parent file; ran: two clones of a scratch repo, set board=default + release in one, fetch + create --follows in the other
- **2026-12-23 21:54 · Sascha** — bughunt: pre-existing: internal/cli/tickets.go:441 - class: a step that fails after gate.Create has written the ticket makes create exit 1 without naming the ticket, so a retry files a duplicate; example: .jaira/tags cannot be read, 'jaira create tagged --tag foo' exits 1 and the ticket file is there all the same; blame: the line is older than the ticket's commits; ran: mkdir .jaira/tags && jaira create tagged --tag foo (exit 1, ticket files 5 -> 6)
- **2026-12-23 21:54 · Sascha** — hunt report: 3 findings, 2 of them change (1 blocker), all as notes on K58ZK7 | read whole: internal/cli/tickets.go, internal/cli/boards_test.go, core/lane/boards.go; of the skills, testing lane, COMMANDS.md, release note and shipped.sha256 only the ticket's hunks, hashes checked against the files | not checked: the rest of package internal/cli was not read whole, only the called parts of root.go and refs.go; the hunter ran 'jaira show' in parallel with loading the skill and saw the goal, the start of the context and two ticked DoD items, so this hunt was not fully blind
- **2026-12-23 21:54 · Sascha** — bughunt: done at e919509f3 - 3 findings (2 change, 1 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/testing.md core/lane/builtin/27-testing.md core/release/notes/K58ZK7.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-bughunt/SKILL.md core/role/builtin/jaira-role-signoff/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/jaira/SKILL.md core/shipped/lanes/testing.a997dfd38061eb25.md.gz core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/boards_test.go internal/cli/tickets.go
- **2026-12-23 21:55 · Sascha** — decision (worker): der Hinweis nennt nur noch die Tatsache, kein 'jaira set'-Kommando: auf einem Board mit Remote liegt das neue Ticket nur auf seinem Ref, das Kommando verlangte erst ein pull samt claim. Board des Parents kommt aus s.Newest. Der pre-existing Fund (create scheitert nach dem Schreiben, ohne das Ticket zu nennen) bleibt als Notiz fuer die Person, kein eigenes Ticket.
