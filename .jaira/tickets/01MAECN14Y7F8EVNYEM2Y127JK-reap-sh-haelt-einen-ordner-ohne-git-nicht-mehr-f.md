---
id: 01MAECN14Y7F8EVNYEM2Y127JK
title: reap.sh haelt einen Ordner ohne .git nicht mehr fuer einen Worktree mit detached HEAD
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "reap.sh nennt fuer einen Ordner, der kein git-Worktree mehr ist, den wahren Grund und gibt keine fatal-Zeile von git aus."
context: |-
  reap.sh meldet 'has a detached HEAD' fuer Ordner, die gar keine git-Worktrees mehr sind, und davor jedes Mal 'fatal: not a git repository'.
  Gesehen am 22.12.2026 in einem anderen Repository: rund zehn solche Zeilen pro Lauf. Sechs der Ordner geprueft: in keinem gibt es noch ein .git, nur uebrige Dateien.
  Ursache: core/role/builtin/jaira-dispatcher/scripts/reap.sh prueft mit 'git -C "$w" symbolic-ref -q HEAD' und liest jeden Fehler als detached HEAD. Ohne Repository endet der Befehl mit 128, bei detached HEAD mit 1.
  Der Ordner darf nicht geloescht werden: darin koennen Dateien liegen, die sonst nirgends sind, zum Beispiel eine .env.
  Vorsicht: liegt der Ordner unter einem anderen Repository, findet git -C dieses statt keines. Ungeklaert ist, wodurch das .git verschwand; das gehoert nicht zu diesem Ticket.
  Tests: core/role/reap_test.go.
definition-of-done: "Fuer einen aufgezeichneten Ordner ohne eigenes .git meldet reap.sh, dass er kein git-Worktree mehr ist, nennt den Pfad und gibt keine fatal-Zeile aus; Test in core/role/reap_test.go"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-22T08:07:27Z
updated-at: 2026-12-22T08:31:09Z
updated-by: Sascha
claimed-by: NX2CFP-1105977
claimed-at: 2026-12-22T08:07:58Z
outcome-what: "reap.sh asks git once per recorded folder, in worktree_of: the folder must be a worktree of this repository, or a subdirectory git tracks files in. Anything else keeps the ticket and its tabs with the true reason: no .git, git's own error, or another repository."
outcome-why: "Every failure of git symbolic-ref was read as a detached HEAD, git's fatal line went through on every run, and inside another repository its branch was asked about at the forge."
outcome-resolves: "DoD 1-11, each with a test or file as proof. Checked: concurrency (unchanged, reap.lock), error paths (git refusing, unreadable folder), unusual input (nested repositories, broken and empty .git, subdirectory, space in the path), permissions (foreign owner, mode 000)."
review-summary: "none"
review-gaps: "none: read_worktree checks folded into one helper pair (worktree_of, no_worktree), each used by both loops; close-tab.sh and busy.sh ask git without checking whose repository answers, left alone"
test-verdict: "pass: whole suite green on 9de39a23c (3 shards, RC=0), core/role, core/shipped and go vet green again on 7e88555e2; DoD 1-9 verified in the tree; reap.sh run by hand on a scratch board with a space in the path and a recorded subdirectory: detached, no .git, nested repository, empty .git, broken .git keep the folder with the true reason and no fatal line of git's own, .env still there; two runs at once: one works, one skips; intact worktree and branch removed"
hunt-verdict: "fail: bughunt done at 7e88555e2, 2 change: a leftover inside this repository's own checkout is taken for that checkout; a folder git refuses is given a wrong reason"
round: 4
back-from: testing
back-by: lane
back-count: 1
---

# reap.sh haelt einen Ordner ohne .git nicht mehr fuer einen Worktree mit detached HEAD

## Definition of Done

- [x] Fuer einen aufgezeichneten Ordner ohne eigenes .git meldet reap.sh, dass er kein git-Worktree mehr ist, nennt den Pfad und gibt keine fatal-Zeile aus; Test in core/role/reap_test.go
  proof: reap_test.go TestReapKeepsAFolderThatIsNoWorktreeAnyMore/no_.git
- [x] Das gilt auch, wenn der Ordner innerhalb eines anderen Repositorys liegt; Test
  proof: reap_test.go TestReapKeepsAFolderThatIsNoWorktreeAnyMore/no_.git,_inside_another_repository
- [x] reap.sh loescht einen solchen Ordner nicht; Test
  proof: reap_test.go TestReapKeepsAFolderThatIsNoWorktreeAnyMore: .env left in the folder is still there, all three cases
- [x] Ein echter Worktree mit detached HEAD wird weiter mit diesem Grund behalten; Test
  proof: reap_test.go TestReapKeepsWhatIsNotFinished/detached_HEAD
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/Y127JK.md
- [x] Ein Ordner, dessen .git da ist, den git aber nicht lesen kann (kaputter gitdir-Verweis), wird mit gits eigener Fehlermeldung behalten, nicht als detached HEAD; Test
  proof: reap_test.go TestReapKeepsAFolderThatIsNoWorktreeAnyMore/a_.git_that_points_nowhere
- [x] Liegt der Ordner in einem anderen Repository, wird weder dessen Branch noch dessen Board fuer das Ticket gelesen; Test
  proof: branch: reap_test.go TestReapKeepsAFolderThatIsNoWorktreeAnyMore/no_.git,_inside_another_repository (outer branch 'elsewhere' is never asked about); board: closetab_test.go TestReapClosesAParkedTabOnceItsCacheIsCold/ticket_done,_worktree_without_.git_in_another_repository
- [x] Ein aufgezeichnetes Unterverzeichnis eines lebenden Worktrees oder des Haupt-Checkouts gilt als dieser Worktree und haelt das Ticket nicht auf; Test
  proof: reap_test.go TestReapTakesASubdirectoryForItsWorktree
- [x] Ein geparkter Tab, dessen Ordner kein Worktree dieses Repositorys mehr ist, bleibt offen; Test
  proof: closetab_test.go TestReapClosesAParkedTabOnceItsCacheIsCold/ticket_done,_worktree_without_.git (alone and in another repository)
- [x] Auch ein Ordner ohne .git innerhalb eines Checkouts dieses Repositorys wird gemeldet und behalten; Test
  proof: reap_test.go TestReapKeepsAFolderThatIsNoWorktreeAnyMore/no_.git,_inside_a_checkout_of_this_repository
- [x] Verweigert git einen lebenden Worktree (fremder Besitzer), nennt reap.sh gits eigenen Grund; Test
  proof: reap_test.go TestReapKeepsAFolderThatIsNoWorktreeAnyMore/refused_over_its_owner

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] failing tests in core/role/reap_test.go: folder without .git, the same inside another repository, broken .git file
- [x] reap.sh: one helper tells whether a recorded folder has its own .git; use it for the branch, the parked-tab loop and the keep check
- [x] reap.sh: read symbolic-ref's exit code, 1 is detached, anything else is git's own error
- [x] help text, release note, go test ./core/role

## Progress
- **2026-12-22 08:08 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 08:09 · Sascha** — decision (worker): class of fault = git -C on a recorded folder that is not its own worktree; three places in reap.sh (branch lookup, parked-tab loop, detached check). An unmerged ticket still says 'waiting' first: the new reason appears where the detached one did, after the merge checks. Folder and records stay, so the line repeats until a person deletes the folder; deleting it lets the next run finish. Edges: spaces in paths quoted; no concurrency change (reap.lock); Windows as before; permissions: git's own error is shown.
- **2026-12-22 08:14 · Sascha** — shipped-history.sh --write also adds and re-sorts lines of released versions; only the reap.sh line was added by hand, so this branch does not conflict with others. A worktree subdirectory recorded by spawn.sh --no-worktree has no .git either: the parked-tab loop therefore compares the common git directory, not .git.
- **2026-12-22 08:14 · Sascha** — critique: let stand - two checks on purpose: is_worktree (.git exists) for branch and keep, the common git directory for the parked-tab loop, because spawn.sh --no-worktree may record a subdirectory of a live worktree.
- **2026-12-22 08:17 · Sascha** — waiting: bug hunt (background agent) since 09:17
- **2026-12-22 08:18 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:149 (is_worktree), used at :345 and :396 - class: a recorded folder that is a subdirectory of a live worktree or of the main checkout has no .git of its own and is read as 'no worktree any more'; example: spawn.sh --no-worktree with a subdirectory as repo-root records <worktree>/sub (spawn.sh:201), and reap.sh then prints 'kept AB12CD: <worktree>/sub is not a git worktree any more: it has no .git' every round - false, and the help text and release note tell the person to delete that folder, which holds tracked files (same for <main checkout>/sub). The merged ticket's tabs and real worktree now stay for good; the script before this change closed the tabs and removed the worktree in the same round. At :345 the branch is no longer read from such a folder either. The parked-tab loop at :183 handles this case, these two places do not. ran: scratch test on newReapRig with a third record from spawn.sh --no-worktree in wt/sub and in repo/sub, new and old reap.sh side by side
- **2026-12-22 08:18 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:183-184 - class: a parked tab whose folder still exists but is not this repository's is judged on $root instead, so busy.sh is never asked about the folder the worker really sits in (close-tab.sh:211 skips it for the main checkout, else asks about the wrong worktree); example: parked tab, cache window over, .git gone from the folder, a process still running with its cwd there: reap.sh prints 'closing AB12CD tp1' and closes the tab. With .git it says 'kept: busy: process N (sleep) runs in ...'; before this change it said 'kept: ... is not in a git repository'. By close-tab.sh:204 a job in the worktree dies with the tab. ran: scratch test with sleep 60 in the folder, JAIRA_CACHE_WINDOW=0, new and old reap.sh side by side (the close is confirmed; the job's death is read from the script's comment, herdr was a stub)
- **2026-12-22 08:18 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:149 - class: .git exists but is a directory git does not accept as a repository, so git goes up although is_worktree says yes; example: an empty .git directory in a folder inside another repository: reap.sh asks the forge about the outer branch ('kept AB12CD: asking github about elsewhere failed'). An edge, no blocker: nothing is deleted. Marked change because is_worktree is on the path and is meant to prevent this; the script before it gave the same output. ran: scratch test with mkdir .git and git init -b elsewhere in the parent, new and old reap.sh side by side
- **2026-12-22 08:18 · Sascha** — hunt report: 3 findings, all change (2 blockers, 1 edge), as notes on Y127JK | read whole: reap.sh, reap_test.go, closetab_test.go, the release note, and beside them close-tab.sh, busy.sh, uncommitted.sh; read as a diff only: shipped.sha256, .jaira/lanes/in-progress.md; of spawn.sh only the parts that write the record | not checked: macOS, Windows, a real herdr closing a real tab; the hunter saw the ticket's full text before reading the rule against it, so this hunt was not blind to its story; go test ./core/role ./core/shipped passes
- **2026-12-22 08:18 · Sascha** — bughunt: done at 9de39a23c - 3 findings (3 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md core/release/notes/Y127JK.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/closetab_test.go core/role/reap_test.go core/shipped/shipped.sha256
- **2026-12-22 08:19 · Sascha** — decision (worker): one helper worktree_of replaces both checks: git's answer counts only when the folder belongs to this repository, and the folder is then its worktree's top. Dropped the '.git exists' test and judging a parked tab on the main checkout: a parked tab whose folder is not ours is kept, as before. Limit: a leftover inside a checkout of this same repository cannot be told from a subdirectory; it is left alone, never deleted.
- **2026-12-22 08:22 · Sascha** — critique: reap.sh worktree_of: its cd changes the script's own directory when called outside a command substitution (parked-tab loop), so a relative HERDR_BIN_PATH breaks after it; make the function body a subshell
- **2026-12-22 08:25 · Sascha** — waiting: second bug hunt (background agent) since 09:25
- **2026-12-22 08:27 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/reap.sh:152 (worktree_of), used at :354 and :197 - class: a recorded folder that lost its .git and lies inside a checkout of this same repository; git goes up, the common git directory matches, and the folder is taken for the checkout around it (:357 skips it as main, nothing sets lost). example: worktree at <repo>/.claude/worktrees/x without .git, .env left in it, ticket merged and done: reap.sh closes both tabs and never names the folder; after 'git worktree prune' it also deletes the branch and all records, so no later round mentions the leftover. A process still running in the folder does not hold the tabs either. Before this ticket the same setup printed 'kept' and closed nothing. The folder itself is not deleted. Narrow: spawn.sh's default ../.worktrees is outside the main checkout; reached when it is started from a checkout that itself lies inside the main one, or with --no-worktree there. Blocker because the output is wrong and the first definition-of-done item does not hold there. ran: scratch test on newReapRig with git worktree move into the repo, .git removed, with and without prune, with sleep 60 in the folder; new and pre-ticket reap.sh side by side
- **2026-12-22 08:27 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/reap.sh:159-163 (no_worktree) - class: worktree_of fails for a reason other than a lost repository, and no_worktree names a wrong one, because it repeats neither the cd nor the git call that failed. examples: (1) git refuses the live worktree over its owner (safe.directory): 'is not a worktree of this repository any more' instead of git's 'dubious ownership', since --git-dir skips that check; (2) a folder that may not be entered (mode 000): 'it has no .git', plus two raw 'cd: Permission denied' lines of bash. Edge, no blocker: ticket, tabs and folder are kept; but the help text tells the person to delete such a folder, and here it is a live worktree. ran: scratch test with GIT_TEST_ASSUME_DIFFERENT_OWNER=1 and safe.directory set for the main checkout only, and with chmod 000; pre-ticket reap.sh said 'detached HEAD' for (1) and exited 1 for (2)
- **2026-12-22 08:27 · Sascha** — hunt report: 2 findings, both change (1 blocker, 1 edge), as notes on Y127JK | read as a diff since 9de39a23c: reap.sh (its surroundings re-read), reap_test.go, closetab_test.go, shipped.sha256, .jaira/lanes/in-progress.md; the release note is unchanged since; close-tab.sh read beside them from its argument parsing on | not checked: macOS, Windows, a real herdr, a folder really owned by another user (simulated with git's test switch); this hunter ran a full 'jaira show' before reading the rule against it, so the hunt was not blind to the ticket's story; go test ./core/role ./core/shipped passes
- **2026-12-22 08:27 · Sascha** — bughunt: done at 7e88555e2 - 2 findings (2 change, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md core/release/notes/Y127JK.md core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/closetab_test.go core/role/reap_test.go core/shipped/shipped.sha256
- **2026-12-22 08:28 · Sascha** — decision (worker): the limit in the earlier decision note is gone. A folder without its own .git counts as a subdirectory of its checkout only when git tracks files in it; a leftover has none. Lesser mistake: keeping a ticket too long, over closing a tab or forgetting a folder. One function now asks git once and names the reason from that same answer.
