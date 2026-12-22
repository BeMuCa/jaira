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
updated-at: 2026-12-22T08:22:57Z
updated-by: Sascha
claimed-by: NX2CFP-1105977
claimed-at: 2026-12-22T08:07:58Z
outcome-what: "reap.sh resolves every recorded folder through one helper, worktree_of: git's answer counts only when the folder belongs to this repository, and a subdirectory stands for its worktree. A folder that is no worktree any more keeps the ticket and its tabs, with the true reason: no .git, git's own error, or another repository."
outcome-why: "Every failure of git symbolic-ref was read as a detached HEAD, git's fatal line went through on every run, and inside another repository its branch was asked about at the forge."
outcome-resolves: "DoD 1-9, each with a test or file as proof. Checked: concurrency (unchanged, reap.lock), error paths (git failing), unusual input (nested repository, broken and empty .git, subdirectory, space in the path), permissions (nothing new trusted)."
review-summary: "reap.sh worktree_of: its cd changes the script's own directory when called outside a command substitution (parked-tab loop), so a relative HERDR_BIN_PATH breaks after it; make the function body a subshell"
review-gaps: "none: is_worktree is used twice, no existing helper in the scripts does the same (busy.sh and close-tab.sh ask git, which answers for a surrounding repository); one extra git call only per parked tab"
test-verdict: "pass: go build, vet and the whole suite green (3 shards, RC=0); DoD 1-7 verified in the tree; reap.sh run by hand on a scratch board with a space in the path: detached, no .git, no .git inside another repository, broken .git, dirty, intact - right reason each, exit 0, .env still there; two runs at once: one works, one skips; an intact worktree is still removed"
hunt-verdict: "fail: bughunt done at 9de39a23c, 3 change: a subdirectory of a live worktree is called no worktree; a parked tab closes over a running job; an empty .git directory lets git answer for the outer repository"
round: 3
back-from: critique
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
