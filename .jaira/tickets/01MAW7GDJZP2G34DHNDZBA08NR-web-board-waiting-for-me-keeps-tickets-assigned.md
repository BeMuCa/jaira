---
id: 01MAW7GDJZP2G34DHNDZBA08NR
title: "Web board: 'Waiting for me' keeps tickets assigned to the git name after a jaira name is chosen"
status: testing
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
commits: []
created-at: 2026-12-27T17:06:55Z
updated-at: 2026-12-27T17:48:34.001Z
updated-by: Kinan
claimed-by: DZQ75T-2336593
claimed-at: 2026-12-27T17:47:48Z
outcome-what: "Waiting() decides 'mine' with coreidentity.Matcher, the rule the board's cards use, instead of comparing with the one name out.Me"
outcome-why: "A name chosen without a remote is in no people list, so tickets assigned to the git name, email or alias file names dropped off 'Waiting for me' and counted as gone"
outcome-resolves: "DoD 1-3: TestWebWaitingKnowsEveryNameOfMine covers every own name and look-alikes and agrees with the board cards; DoD 4: release note. internal/cli passes except the known TempDir cleanup flake; wintrap, shipped-version test, vet and gofmt pass"
review-summary: none
review-gaps: "TestWebWaitingKnowsEveryNameOfMine: replaced its own run closure with cliOK (web_hub_test.go:496) and its identity-file write with mustWrite (updatesetup_test.go:73), same behaviour. Left: the repository setup in the test, because no helper gives a board with a git name, no remote and no lanes directory; web_waiting.go, which already calls the shared Matcher once before the loop, and whose 'who' and 'strings' are still used elsewhere in the file."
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
