---
id: 01MAW7GDJZP2G34DHNDZBA08NR
title: "Web board: 'Waiting for me' keeps tickets assigned to the git name after a jaira name is chosen"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "Choosing a jaira name does not make a person's own tickets disappear from 'Waiting for me'."
context: |-
  After a person answers 'What should jaira call you?', 'Waiting for me' loses every ticket assigned to their git name, on a board without a remote.
  Where: internal/cli/web_waiting.go:104 compares the assignee with one name (out.Me). The board uses all names of a person (coreidentity.Aliases), so the card there still says it is theirs.
  The git name becomes an alias only once the people list is written; without a remote there is no list. By reading, the same happens with a remote that is offline, until a later fetch.
  Proven in the review of the merge of master 0.8.0: assignee 'gitada', chosen name 'Ada L', Waiting() went from 1 to 0 while the board card said AssigneeMe: true.
  Master has the same bug. The web board now asks everybody without a name, so more people meet it. Kinan wants it fixed in the web board pull request.
  Likely fix: coreidentity.Matcher(w.s.Root) at that line.
definition-of-done: "A Go test chooses a name on a board without a remote and still finds the ticket assigned to the git name in 'Waiting for me'"
tags:
  - web
blocked-by: []
related: []
commits:
  - 51402416f714ed4b616d9f74c4a63fa594511ea5
  - 6f8990fb6184e265adbf4977671f3bec5c218c9a
  - 68488316a480edc09d7ce16021d8b79352bd6d5e
created-at: 2026-12-27T17:06:55Z
updated-at: 2026-12-27T18:30:54Z
updated-by: Kinan
claimed-by: DZQ75T-3750384
claimed-at: 2026-12-27T18:20:52Z
outcome-what: "Waiting() decides 'mine' with coreidentity.Matcher, the rule the board's cards use, instead of comparing with the one name out.Me"
outcome-why: "A name chosen without a remote is in no people list, so tickets assigned to the git name, email or alias file names dropped off 'Waiting for me' and counted as gone"
outcome-resolves: "DoD 1-3: TestWebWaitingKnowsEveryNameOfMine covers every own name and look-alikes and agrees with the board cards; DoD 4: release note. internal/cli passes except the known TempDir cleanup flake; wintrap, shipped-version test, vet and gofmt pass"
review-summary: "'Waiting for me' used to compare a ticket's assignee with one name, the one jaira shows for you. It now asks the same function the board's cards ask, which knows all your names: the chosen name, the git name and email, the names in the people list and those in the personal alias file. So a ticket assigned to your git name stays on the page after you choose another name. Names are compared whole and without regard to case, so a similar name does not match. The phone page and the count beside the repository read the same list. A test compares page and cards for five own names and five look-alikes, and a release note is there. Tried in a browser: after choosing 'Ada L' three of five tickets are listed; the build before the change lists none."
review-gaps: |-
  note: edge: while the question whether a taken name is you is still open, the page can say it is for bob and leave out the tickets assigned to bob. Seen with the people list "bob: vscode, id=<other computer>" and "carol: cc", git name vscode and chosen name carol: the old build listed the bob and vscode tickets, this one only vscode. The page label comes from People().Canonical (internal/cli/web_waiting.go:49), the filter from Aliases, which drops the listed name (core/identity/identity.go, list.Names(me)[1:]). The board uses the same rule. It ends when the question is answered; the fix needs a decision whether that person counts as bob until then, and a test
  note: elsewhere: workCommit greps the ticket id case-sensitively (internal/cli/web_phone.go:312), there before this change, filed as 1J211N
test-verdict: "pass: at 6f8990fb6 go vet RC=0; full suite (test-shard 0 1) red only in the 4 failures known on master (TestReapLooksUpAnSSHAlias, TestReapTellsGlabTheProjectBehindAnSSHAlias, TestEnterOnAMessageOpensTheChatWithItsSender, TestTheChatKeepsItsPersonWhileTheListChanges), internal/cli ok, wintrap and core/role shipped versions ran in it apart from the 2 named Reap tests; DoD 1-4 verified (new test fails on 38fa2d824, passes here); in Chromium against 'jaira web': base lists no own ticket in /waiting after choosing a name, this build keeps git name and git email tickets with no remote, an unreachable ssh remote and a missing-path remote; bob and gitada2 not listed; name write refused gives HTTP 500, no name file, list unchanged; unreadable identity file leaves list unchanged; 2 e2e tests (name form, Waiting for me) pass; the change writes nothing, so no two-writer case"
hunt-verdict: "pass: bughunt done at 6f8990fb6, 0 change, 2 pre-existing (1 note for the person: 'me' label vs filtered names; 1 filed as 1J211N)"
review-verdict: "accept: all four criteria hold in the code and in a browser; one narrow edge with a name another person already has, no blocker"
review-round: 1
review-verdict-gaps: |-
  note: edge: while the question whether a taken name is you is still open, the page can say it is for bob and leave out the tickets assigned to bob. Seen with the people list "bob: vscode, id=<other computer>" and "carol: cc", git name vscode and chosen name carol: the old build listed the bob and vscode tickets, this one only vscode. The page label comes from People().Canonical (internal/cli/web_waiting.go:49), the filter from Aliases, which drops the listed name (core/identity/identity.go, list.Names(me)[1:]). The board uses the same rule. It ends when the question is answered; the fix needs a decision whether that person counts as bob until then, and a test
  note: elsewhere: workCommit greps the ticket id case-sensitively (internal/cli/web_phone.go:312), there before this change, filed as 1J211N
review-check: |-
  1. In a terminal, paste this one line. It builds this branch in docker, makes a scratch board in /tmp/ba08nr with a throwaway HOME and serves it on port 4794; your own page on port 4747 is not touched. The first build downloads modules and takes a few minutes. It ends with 'jaira web: http://127.0.0.1:4794/  (Ctrl-C to stop)'. Leave it running:
  (cd ~/orca/workspaces/jaira/.worktrees/web-board-BA08NR && rm -rf /tmp/ba08nr && mkdir -p /tmp/ba08nr/home /tmp/ba08nr/board && docker run --rm -u "$(id -u):$(id -g)" -v "$PWD:/src:ro" -v /tmp/ba08nr:/out -e HOME=/tmp -e GOFLAGS=-buildvcs=false -w /src golang:1.27 go build -o /out/jaira ./cmd/jaira && cd /tmp/ba08nr/board && export HOME=/tmp/ba08nr/home && unset JAIRA_USER JAIRA_HOME && git init -q && git config user.name gitada && git config user.email gitada@example.test && ../jaira init >/dev/null && for who in gitada GitAda gitada@example.test gitada2 grace; do ../jaira create "For $who" --assignee "$who" --goal g --context c --dod d >/dev/null; done && for f in .jaira/tickets/*.md; do id=$(basename "$f" | cut -c1-26); ../jaira move "$id" --to signoff --force >/dev/null; done; ../jaira web --port 4794 --no-open)
  2. Open http://127.0.0.1:4794/ in a browser. The board shows five cards in 'Human Review' (For gitada, For GitAda, For gitada@example.test, For gitada2, For grace) and above them the question 'What should jaira call you?' with gitada filled in.
  3. Replace gitada with Ada L and press Save. The question disappears and the five cards stay. The round letter at the top right is grey on the first three cards, which means yours, and purple on For gitada2 and For grace, which means somebody else's.
  4. Click 'Waiting for me' on the left. The line under the title starts with 'Ada L', the filter says 'All 3', and the list holds exactly For gitada, For GitAda and For gitada@example.test. For gitada2 and For grace are missing: they belong to others. Before this change the list was empty here.
  5. Press Ctrl-C in the terminal, then run: rm -rf /tmp/ba08nr. The page on port 4794 no longer loads; your page on port 4747 still does.
given-back: 0 before round 1
---

# Web board: 'Waiting for me' keeps tickets assigned to the git name after a jaira name is chosen

## Definition of Done

- [x] A Go test chooses a name on a board without a remote and still finds the ticket assigned to the git name in 'Waiting for me'
  proof: TestWebWaitingKnowsEveryNameOfMine (internal/cli/web_waiting_test.go): failed before the fix, passes after
- [x] A ticket assigned to somebody else is not listed, also when the names look alike
  proof: TestWebWaitingKnowsEveryNameOfMine: gitad, gitada2, Ada, Ada Lovelace, gitada@example.org are not listed
- [x] The waiting page and the board agree on which tickets are the person's own, by one shared rule
  proof: internal/cli/web_waiting.go uses coreidentity.Matcher like web_board.go; same test compares list and gone with card.AssigneeMe
- [x] A release note tells the reader about it
  proof: core/release/notes/BA08NR.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 17:07 · Kinan** — Kinan, 2026-12-27: goes into the web board pull request.
- **2026-12-27 17:46 · Kinan** — Other name comparisons checked: web_board.go and web_card.go already use Matcher; web_move.go passes Aliases; the page compares only against j[assignee], which Waiting() sets to out.Me. gate, move, filter and tui comparisons are outside the waiting page. Offline remote is the same code path, not tested on its own.
- **2026-12-27 17:47 · Kinan** — critique: nothing to send back at 51402416f. Matcher is built once per read, before the ticket loop. No other place in the web server or the waiting page decides 'mine' by one name: web_board.go and web_card.go use Matcher, web_move.go passes Aliases, phone, hub count and page all read through waiting(), the Overview gets its names from the cockpit's whoami with aliases. The page still compares with one name in waiting.ts:65, and that is right because waiting() writes out.Me into each listed ticket.
- **2026-12-27 18:19 · Kinan** — bughunt: pre-existing: internal/cli/web_waiting.go:34 (label reused at :150) - class: the name shown as "me" is resolved apart from the names the filter counts, so it can name a person whose tickets are not mine; example: list "bob: vscode, id=<other computer>" and "carol: cc", chosen name carol, git user.name vscode: /api/waiting says me=bob, shows the vscode ticket as assigned to bob, and leaves bob tickets out (the board marks them the same way); blame: older than the ticket, the same label and ticket came out before it; ran: scratch test calling webSource.Waiting in a copy of the tree
- **2026-12-27 18:19 · Kinan** — bughunt: pre-existing: internal/cli/web_phone.go:312 (workCommit, used by the waiting page at web_waiting.go:33) - class: the ticket id is grepped case-sensitively here while core/gitrepo/derive.go and git.go use --regexp-ignore-case; example: after "feat(A3K9QP): one", a newer "fix(a3k9qp): two" on a branch no worktree holds leaves Commit unchanged, so a phone decision on the older work is not refused; blame: 061a8fb4af (before the ticket); ran: scratch test calling workCommit before and after the lower-case commit (same value)
- **2026-12-27 18:19 · Kinan** — hunt report: 2 findings, 0 change, 2 pre-existing, both notes on BA08NR | read whole: internal/cli/web_waiting.go, web_waiting_test.go, release note, plus the helpers they call; no earlier hunt | not checked: a phone decision end to end through the cockpit, a deleted but unpruned worktree of a ticket, and the full suite (another agent runs it); ticket waiting and helper tests passed
- **2026-12-27 18:20 · Kinan** — bughunt: done at 6f8990fb6 - 2 findings (0 change, 2 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/BA08NR.md internal/cli/web_waiting.go internal/cli/web_waiting_test.go
- **2026-12-27 18:20 · Kinan** — hunt report correction: in the two findings above read web_waiting.go:49 for web_waiting.go:34, and web_waiting.go:35 for web_waiting.go:33
- **2026-12-27 18:20 · Kinan** — bughunt: done at 6f8990fb6 - 2 findings (0 change, 2 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/BA08NR.md internal/cli/web_waiting.go internal/cli/web_waiting_test.go
- **2026-12-27 18:20 · Kinan** — testing: of the two pre-existing bughunt notes, the case-sensitive id grep in workCommit (web_phone.go:312) is filed as 1J211N; the 'me' label resolved apart from the filter (web_waiting.go:34) stays here for the person to decide.
- **2026-12-27 18:24 · Kinan** — review: the bughunt note on the 'me' label calls it all pre-existing. Old and new build side by side (git name vscode, chosen name carol, both listed for others): the label bob is old, but the bob ticket was listed before this change and is not listed now. No blocker: DoD 3 asks for the board's rule, and jaira has no answer yet whether this person is bob.
- **2026-12-27 18:24 · Kinan** — review: done at 6f8990fb6
- **2026-12-27 18:30 · Kinan** — Kinan accepted this on 2026-12-27 in the session; the agent only carried out the move.
