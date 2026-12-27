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
updated-at: 2026-12-27T17:59:14Z
assignee: Sascha
assigned-by: Sascha
updated-by: Sascha
claimed-by: NVV6MG-2789570
claimed-at: 2026-12-27T17:52:12Z
outcome-what: "The bug-hunt check behind 'jaira move' ignores an uncommitted AGENTS.md or CLAUDE.md, symlinked or not, in which only jaira's own block was renewed; the block in this repository is brought to 0.8.0"
outcome-why: "Every jaira command after an update rewrites the block, and the move to signoff was then refused although nobody changed anything"
outcome-resolves: "DoD 1: gitrepo.HuntCoverage compares both sides outside the block as git's own diff shows them; tests for both sides, line endings, symlink, a board in a subdirectory. DoD 2: both files committed. Checked: concurrency (read only), error paths (git cannot answer: counts as open), unusual input (line endings, no last newline, deleted, no block), permissions (nothing new trusted)"
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "Bounds is one function now (board.blockBounds and the copy in managedBlock both went); left removeBlock's own marker search alone, it was there before; --show-prefix is asked again only when a file changed list is read, not worth sharing"
test-verdict: "pass: affected tests green (gitrepo with -race, board, gate, move, wintrap, shipped files, cli update; RC=0), DoD 1-2 verified in the tree. Scratch board: 0.8.0 refuses the move after renewing its block (rc 3), this build moves to signoff (rc 0); refused as before with a line outside the block, a code file, a deleted, unreadable or chmodded AGENTS.md. The change writes nothing, so no two-writer case. whole suite: not run yet"
hunt-verdict: "fail: a block renewed in a file whose line endings differ from a fresh checkout still counts as open (bughunt at a94b00885); edge: AGENTS.md as a symlink"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
