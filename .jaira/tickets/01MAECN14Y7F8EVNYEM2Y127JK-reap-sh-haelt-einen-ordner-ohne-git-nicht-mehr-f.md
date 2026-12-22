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
updated-at: 2026-12-22T08:14:35Z
updated-by: Sascha
claimed-by: NX2CFP-1105977
claimed-at: 2026-12-22T08:07:58Z
outcome-what: "reap.sh asks a recorded folder for its own .git before asking git about it: a folder without one is kept as 'is not a git worktree any more', a .git git cannot read is kept with git's error, detached HEAD only on exit 1. The branch lookup and the parked-tab loop no longer take answers from a surrounding repository."
outcome-why: "Every failure of git symbolic-ref was read as a detached HEAD, git's fatal line went through on every run, and inside another repository its branch was asked about at the forge."
outcome-resolves: "DoD 1-7, each with a test or file as proof. Checked: concurrency (unchanged, reap.lock), error paths (git failing), unusual input (nested repo, broken .git, empty worktree field, subdirectory), permissions (nothing new trusted)."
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
