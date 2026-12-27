---
id: 01MAWA2J8JWQBJNCXZS280CEVF
title: jairas eigener Block in AGENTS.md und CLAUDE.md haelt ein Ticket nicht mehr vor signoff auf
status: critique
ready: true
creator: Sascha
goal: "Ein Ticket kommt nach signoff, auch wenn jaira selbst seinen Block in AGENTS.md oder CLAUDE.md neu geschrieben hat."
context: |-
  Nach dem Update auf 0.8.0 schreibt jeder jaira-Befehl den Block in AGENTS.md und CLAUDE.md neu (committet ist 0.6.3).
  Der Schritt nach signoff wird dann abgelehnt: beide Dateien sind geaendert und nicht committet.
  Am 27.12.2026 blieben TC2VR4 und MHERA9 daran haengen, jedes Mal musste der Teamlead antworten. Das trifft jedes Projekt nach jedem Update.
  Von Hand hilft: git checkout -- AGENTS.md CLAUDE.md direkt vor dem Verschieben.
definition-of-done: "Sind AGENTS.md und CLAUDE.md nur innerhalb von jairas Block geaendert, zaehlt das bei 'jaira move' nicht als offene Aenderung; eine Aenderung ausserhalb des Blocks zaehlt wie bisher; Test fuer beides"
tags:
  - cli
blocked-by: []
related:
  - 01MAS5K697T55W8JBGB6TC2VR4
commits: []
created-at: 2026-12-27T17:51:47Z
updated-at: 2026-12-27T18:04:39Z
assignee: Sascha
assigned-by: Sascha
updated-by: Sascha
claimed-by: NVV6MG-2789570
claimed-at: 2026-12-27T17:52:12Z
outcome-what: "The bug-hunt check behind 'jaira move' ignores an uncommitted AGENTS.md or CLAUDE.md, symlinked or not, in which only jaira's own block was renewed; the block in this repository is brought to 0.8.0"
outcome-why: "Every jaira command after an update rewrites the block, and the move to signoff was then refused although nobody changed anything"
outcome-resolves: "DoD 1: gitrepo.HuntCoverage compares both sides outside the block as git's own diff shows them; tests for both sides, line endings, symlink, a board in a subdirectory. DoD 2: both files committed. Checked: concurrency (read only), error paths (git cannot answer: counts as open), unusual input (line endings, no last newline, deleted, no block), permissions (nothing new trusted)"
executed-by: opus-5-6 medium
review-summary: "Before a move, jaira asks git which files are changed but not committed; any such file made the bug hunt read as unknown and held the ticket. Now AGENTS.md and CLAUDE.md of the board are left out of that list when they differ from the last commit only inside jaira's own block. Old and new text are read off one full-file git diff, so line endings git ignores do not count; a symlinked instruction file is followed to its target. A change before or after the block, below the jaira:local marker, a removed or new block, or a deleted file still counts. The marker rules moved into the new package core/agentfile, shared by the writer and this check. The block in this repository's AGENTS.md and CLAUDE.md is renewed and committed, and a release note is added."
review-gaps: |-
  note: edge: fix-now: core/gitrepo/git.go onlyBlockChanged - with diff.suppressBlankEmpty=true git prints an empty context line without its leading space and patchSides drops it, so an empty line moved outside the block goes unseen (probe: covers instead of unknown); pass -c diff.suppressBlankEmpty=false on that diff and add a test case
  note: edge: fix-now: core/gitrepo/git.go HuntCoverage - with diff.relative=true and the board in a subdirectory the changed list names CLAUDE.md, agentFilePaths names sub/CLAUDE.md, and a block-only change still holds the ticket (probe: unknown); pass --no-relative on the diff --name-only call and add a test case
  note: elsewhere: internal/cli/update.go refreshStaleBoard - the same automatic refresh also rewrites shipped lane files under .jaira/lanes/, which still count as uncommitted code and hold a move; there before this change, new ticket
test-verdict: "pass: round 2, affected tests green (gitrepo hunt tests with -race, gitrepo, gate, move, board, wintrap, shipped files; RC=0), DoD 1-2 verified in the tree. Scratch board: a renewed block moves to signoff (rc 0), also with AGENTS.md a symlink and with autocrlf=true and LF on disk; a line outside the block is refused (rc 3). Round 1: 0.8.0 refuses the same move; deleted, unreadable, chmodded file and changed code still refused. The change writes nothing, so no two-writer case. whole suite: not run yet"
hunt-verdict: "pass: bughunt done at f47e55cf6, 1 change (edge, no blocker: only with diff.suppressBlankEmpty or diff.relative set, both off by default), 2 pre-existing (notes for the person: shipped lane files refreshed after an update still count as open; diff.relative)"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: both criteria are met and there is no blocker; two small edges under non-default git settings go back once as fix-now"
review-round: 2
review-verdict-gaps: |-
  note: edge: fix-now: core/gitrepo/git.go onlyBlockChanged - with diff.suppressBlankEmpty=true git prints an empty context line without its leading space and patchSides drops it, so an empty line moved outside the block goes unseen (probe: covers instead of unknown); pass -c diff.suppressBlankEmpty=false on that diff and add a test case
  note: edge: fix-now: core/gitrepo/git.go HuntCoverage - with diff.relative=true and the board in a subdirectory the changed list names CLAUDE.md, agentFilePaths names sub/CLAUDE.md, and a block-only change still holds the ticket (probe: unknown); pass --no-relative on the diff --name-only call and add a test case
  note: elsewhere: internal/cli/update.go refreshStaleBoard - the same automatic refresh also rewrites shipped lane files under .jaira/lanes/, which still count as uncommitted code and hold a move; there before this change, new ticket
review-check: "1. cd ~/projects/.worktrees/jaira-80cevf && go test ./core/gitrepo -run TestHuntCoverage -v  2. the lines \"AGENTS.md, block only\" and \"CLAUDE.md, block only\" say PASS: a renewed block does not hold a ticket  3. the lines \"before the block too\", \"after the block too\" and \"the project's own area in the block\" say PASS: a change of your own still holds it  4. run go run ./cmd/jaira update --dry-run: it names neither AGENTS.md nor CLAUDE.md, so the block here is current. A try by hand needs a ticket with a finished bug hunt in a scratch board, so the test stands in for it"
stop-after-fix: "true"
---

# jairas eigener Block in AGENTS.md und CLAUDE.md haelt ein Ticket nicht mehr vor signoff auf

## Definition of Done

- [x] Sind AGENTS.md und CLAUDE.md nur innerhalb von jairas Block geaendert, zaehlt das bei 'jaira move' nicht als offene Aenderung; eine Aenderung ausserhalb des Blocks zaehlt wie bisher; Test fuer beides
  proof: core/gitrepo/git.go onlyBlockChanged, agentFilePaths; core/gitrepo/huntcoverage_test.go TestHuntCoverage/jaira's_own_block (block only: covered, over line endings and a symlink; outside, local area, deleted, added: still open)
- [x] Der Block in diesem Repository ist auf den aktuellen Stand gebracht und mit committet
  proof: AGENTS.md:2 and CLAUDE.md:29 carry jaira:version 0.8.0, committed on feat/80cevf

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 17:52 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 17:55 · Sascha** — decision (worker 2026-12-27): the area below jaira:local counts as OUTSIDE the block - a person wrote it, jaira only preserves it. A block added or removed, or a file created or deleted, still counts as open: only renewing an existing block is let through.
- **2026-12-27 17:55 · Sascha** — The refusal came from the bug-hunt gate (hunt_uncommitted via gitrepo.HuntCoverage), the only place 'jaira move' looks at uncommitted files. core/agentfile is a package of its own because core/board's tests import gitrepo: gitrepo importing board would be a cycle.
- **2026-12-27 17:55 · Sascha** — Not touched, same block though: uncommitted.sh (close-tab.sh, reap.sh keep the tab/worktree) and land.sh still count a renewed block as uncommitted. The definition of done names 'jaira move' only. Also: a block committed under the ticket's id AFTER the hunt still makes the hunt stale.
- **2026-12-27 17:55 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 17:55 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 17:55 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 17:56 · Sascha** — waiting: bug hunt (background agent) since 17:56
- **2026-12-27 17:57 · Sascha** — bughunt: change: blocker: core/gitrepo/git.go:457-462 (onlyBlockChanged) with core/agentfile/agentfile.go SameOutsideBlock - class: a file whose line endings on disk differ from what a fresh checkout would write, a difference git itself ignores; the committed side is run through --filters, the disk side is compared raw. Examples, each with only the block changed and git diff HEAD showing only the block: autocrlf=true with LF on disk (what jaira init writes on Windows, a commit leaves the disk file in LF), autocrlf=input with CRLF on disk, autocrlf=true with an LF local area in a CRLF file; all three give HuntUnknown, so the move is still refused; ran: scratch test calling HuntCoverage via go test -overlay (state=2 in all three, plain LF gives 0)
- **2026-12-27 17:57 · Sascha** — bughunt: change: core/gitrepo/git.go:438-439 (withoutOwnBlocks) - class: the instruction file is a symlink to a file of another name or directory; jaira writes the block through the link (os.WriteFile in announceInAgentFile), git lists the target, and the target is not in agentfile.Names; example: AGENTS.md -> docs/agents.md, only the block renewed, gives HuntUnknown and the move is refused; edge, not a blocker. Marked change because the name check is new, though such a move was refused before as well; ran: scratch test via go test -overlay (status M docs/agents.md, state=2)
- **2026-12-27 17:57 · Sascha** — bughunt: pre-existing: internal/cli/update.go:120 (refreshStaleBoard) with core/gitrepo/git.go isBoardData - class: other files jaira rewrites by itself after an update still count as uncommitted code; the same refresh that renews the block calls lane.RefreshShipped, which replaces shipped lane files, and isBoardData counts .jaira/lanes/ and .jaira/boards/<name>/lanes/ as code; example: a shared board with an outdated shipped lane file, after the first command of a new version the move is refused with hunt_uncommitted; blame: b6f960e753 and older, before the ticket; read
- **2026-12-27 17:57 · Sascha** — hunt report: 3 findings, 2 change (1 blocker, 1 edge), 1 pre-existing, all notes on 80CEVF | read whole: core/agentfile, core/board/announce.go, the hunt and worktree parts of core/gitrepo (git.go to line 560, hunt.go); only as a diff: AGENTS.md, CLAUDE.md, crlf_test.go, huntcoverage_test.go, the release note; the other files of core/board and core/gitrepo not read | not checked: a real Windows checkout, only autocrlf on Linux; the lane-file finding is read, not run. This hunt was not blind: the hunter ran a plain jaira show and saw goal, outcome and notes before reading the code
- **2026-12-27 17:57 · Sascha** — bughunt: done at a94b00885 - 3 findings (2 change, 1 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/agentfile/agentfile.go core/board/announce.go core/board/crlf_test.go core/gitrepo/git.go core/gitrepo/huntcoverage_test.go core/release/notes/80CEVF.md
- **2026-12-27 17:58 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 17:59 · Sascha** — Why the two sides come from 'git diff' with full context and not from the disk or 'cat-file --filters': git ignores line endings by core.autocrlf, .gitattributes and what the index holds; only its own diff applies all of them. 'hash-object -w' was the other way, but it writes objects on a read.
- **2026-12-27 17:59 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 17:59 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 17:59 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 17:59 · Sascha** — waiting: bug hunt round 2 (background agent) since 17:59
- **2026-12-27 18:01 · Sascha** — bughunt: change: core/gitrepo/git.go:484 - class: git output read under diff.* settings of the user that the call does not switch off; two of them matter. (a) diff.suppressBlankEmpty=true prints an unchanged empty line without its leading space, patchSides (git.go:501) then takes the newline as the mark and drops the line from both sides, so moving only an empty line outside the block goes unseen; example: "rule\n\n<block>" committed, "\nrule\n<block>" on disk reads as HuntCovers, without the setting as HuntUnknown. Text itself is never missed, only the place of empty lines. (b) diff.relative=true with a board in a subdirectory: the list from git.go:417 names CLAUDE.md, agentFilePaths names sub/CLAUDE.md, git.go:437 finds no match and a block-only change still counts as open. Not a blocker: both need a setting that is off by default. -c diff.suppressBlankEmpty=false and --no-relative on the calls would close it; ran: scratch test of HuntCoverage per setting, board in "" and "sub", git 2.47.3
- **2026-12-27 18:01 · Sascha** — bughunt: pre-existing: core/gitrepo/git.go:417 - class: "git diff" run from the board directory without --no-relative, also in WorktreeDiff git.go:310 (that one only read); example: diff.relative=true and a board in sub/, an uncommitted zzz.go in the repository root is left out of the list and the hunt reads as HuntCovers; blame: 4ddb51bcc and a3deff81d (before the ticket); ran: scratch test of HuntCoverage with git add -N zzz.go
- **2026-12-27 18:01 · Sascha** — hunt report: 2 findings, 1 change (no blocker) and 1 pre-existing, both notes on 80CEVF | read as a diff since a94b00885: core/gitrepo/git.go, core/gitrepo/huntcoverage_test.go; the other six files did not change since; none read whole | not checked: Windows and macOS paths (only Linux here). The hunter printed the ticket file before reading the role, so goal and outcome were seen; the findings rest on code and test runs only
- **2026-12-27 18:01 · Sascha** — bughunt: done at f47e55cf6 - 2 findings (1 change, 1 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/agentfile/agentfile.go core/board/announce.go core/board/crlf_test.go core/gitrepo/git.go core/gitrepo/huntcoverage_test.go core/release/notes/80CEVF.md
- **2026-12-27 18:01 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 18:01 · Sascha** — waiting: review (fresh agent) since 18:01
- **2026-12-27 18:03 · Sascha** — review: done at f47e55cf6
- **2026-12-27 18:03 · Sascha** — review: fix-now: (1) onlyBlockChanged: -c diff.suppressBlankEmpty=false on the full-file diff, or an empty line moved outside the block goes unseen; (2) HuntCoverage: --no-relative on diff --name-only, or with diff.relative=true and a board in a subdirectory a block-only change still holds the ticket; one test case each in TestHuntCoverage. Both reproduced with a probe test.
- **2026-12-27 18:03 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 18:04 · Sascha** — stop-after-fix set by the worker: the two fix-now edges are 13 added lines, three git calls get -c flags; patchSides itself and no lock is touched.
- **2026-12-27 18:04 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
