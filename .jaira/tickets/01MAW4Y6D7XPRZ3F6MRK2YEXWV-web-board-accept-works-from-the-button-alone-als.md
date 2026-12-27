---
id: 01MAW4Y6D7XPRZ3F6MRK2YEXWV
title: "Web board: Accept works from the button alone, also when the code is only on the server or a check by a person is open"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: "A person can accept a ticket in signoff with the Accept button alone. No terminal is needed when the work is merged on the remote, or when the only open criteria are ones a person has to confirm."
context: |-
  Accept in the web board refuses tickets that are ready, and its message only names terminal commands.
  Seen on 2026-12-27 by Kinan in another repository, on a ticket in signoff. Two reasons came together:
  1. 'git has none for <ID> yet'. The work was merged into the story branch on the remote. The served checkout had that branch, 550 commits behind, and the ticket's worktree was deleted. jaira looks only at local checkouts (inOwnTree in internal/cli/web_move.go, since 6WAKAA: the served checkout and every worktree of the ticket). The remote-tracking branch origin/<branch> held the commits and was not asked.
  2. 'the definition of done is not met: criterion 9 (seen by a person: ...) is still open'. The person pressing Accept is the one who has to confirm it, but Accept does not offer that. They must find the checklist, tick it, and press Accept again.
  Where: Decide.svelte in core/web/ui/src/features/edit-ticket/ui prints the refusal as plain text. internal/cli/web_move.go builds the gate.
  Ruled out: an automatic git pull in the person's checkout. It changes their files and can conflict; reading the remote-tracking branches is enough to find the commits.
  Ruled out: Accept that forces past the gate. The ticket would be filed without its commits.
definition-of-done: "Accept on a ticket whose commits are only on a remote-tracking branch of the served repository succeeds and records those commits; the board fetches first, and changes no file and no branch of the checkout. Covered by a test with a checkout that is behind and no worktree for the ticket"
tags:
  - web
blocked-by: []
related: []
follows: 01MATF134C8BDF9YPMRZ6WAKAA
commits: []
created-at: 2026-12-27T16:22:01Z
updated-at: 2026-12-27T19:29:29.001Z
updated-by: Kinan
claimed-by: DZQ75T-601716
claimed-at: 2026-12-27T19:06:10Z
outcome-what: "Accept in jaira web finds commits on remote-tracking branches (fetched on the press, nothing else written), opens a dialog that ticks the open criteria in the move's own write with a proof line, and words refusals for the page. The bug hunt also reads remote-tracking branches and, for a current file, the ticket's worktrees."
outcome-why: "A ready ticket was refused: the work was merged only on the server, or a criterion only the person could confirm was open, and the message named only terminal commands."
outcome-resolves: "DoD 1-12 ticked with tests; 13 (seen by a person) open. Four categories: concurrency (fetch runs outside the write lock on its own git handle, one fetch joined; ticks and move one write under version), error paths (failed or hung fetch reported, refused move writes nothing), unusual input (duplicate or reworded or out of range confirm, CRLF, duplicate texts, binary patches), permissions (confirm only on accept with version, not in a bulk move; any local request can still accept, as before)."
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  1. removed: gitAt in internal/cli/web_fetch.go, now gitref.Remotes and gitrepo.Repo.Branch
  2. removed: test helper git2 in core/gitrepo/derive_test.go, the same as shell in addworktree_test.go
  3. folded: fetchFor returns fetchOutcome, no copying field by field in Move and MoveMany; expected texts in web_accept_test.go that the loop replaced at once
  4. fixed: a refusal for a ticket with no current file here names 'jaira pull <id>' before 'jaira dod', 'jaira set' and 'jaira receipt', which refuse without it
  5. left: the process group kill in core/queue/run_unix.go is a different thing (process tree, guard, usage), not shared with core/gitref/kill_unix.go
---

# Web board: Accept works from the button alone, also when the code is only on the server or a check by a person is open

## Definition of Done

- [x] Accept on a ticket whose commits are only on a remote-tracking branch of the served repository succeeds and records those commits; the board fetches first, and changes no file and no branch of the checkout. Covered by a test with a checkout that is behind and no worktree for the ticket
  proof: internal/cli/web_accept_test.go TestWebAcceptFindsCommitsOnTheRemote (ref/behind/file, checkout unchanged); e2e 'Accept from the page fetches work that is only on the remote'
- [x] Commits that are on no local and no remote-tracking branch are still refused
  proof: TestWebAcceptFindsCommitsOnTheRemote: first press, commits on no branch, 409 needs_commits and nothing written; TestWebAcceptReadsTheTicketsOwnWorktree: unpushed local branch refused
- [x] When criteria are open, Accept opens a dialog that lists each one with a tick of its own; the person confirms the ones they checked, and one press ticks them and accepts. Nothing is ticked in advance, and an unticked one still refuses. Covered by an e2e test
  proof: e2e 'Accept with open criteria asks for each one' (ref, behind, file): none ticked, unticked one refuses, both land
- [x] Each criterion ticked this way carries a proof line that says who confirmed it and that it was in the web board
  proof: TestWebAcceptConfirmsCriteria; e2e 'Accept with open criteria asks for each one' reads the proof lines
- [x] The dialog works the same for a ticket that is only on its ref
  proof: TestWebAcceptConfirmsCriteria/ref and e2e 'Accept with open criteria asks for each one (ref)'
- [x] A refusal shown in the web board names what to do on the page; a terminal command appears only when the page has no way to do it
  proof: internal/cli/web_words.go; TestWebRefusalsNameThePage (move and decision refusals only, as the plan says)
- [x] Release note in core/release/notes/2YEXWV.md
  proof: core/release/notes/2YEXWV.md; go test ./core/release ok
- [x] The commit list from remote-tracking branches holds no snapshot commit of the board branch, no commit whose subject scope names only other tickets, and no copy of a patch already listed (a rebased branch); one table test
  proof: TestWebAcceptCommitListFromTheRemote; core/gitrepo TestCommitsForTicketOnRemoteBranches, TestPatchIDs
- [x] A move into signoff counts remote-tracking code for the bug hunt: unhunted code only there is refused, a hunt whose commit is on such a branch passes, and a local branch that was rebased, hunted and not pushed passes beside its old copy on the remote; one table test over ref, behind and file
  proof: TestWebHuntGateOverEveryPlaceOfTheTicket: the three remote rows, over ref, behind, file
- [x] Offline, or no answer in 15 s: a ticket with a current file is judged on what was fetched last and the page says so, landed or refused; a ticket only on its ref is refused with nothing written. Covered by tests with a missing remote and with a fetch that never returns
  proof: TestWebAcceptOffline (missing remote), TestWebAcceptWithAFetchThatNeverReturns
- [x] The ticks and the move are one write: a refusal for any reason (an unticked criterion, no commits, an open plan step, another version, a lost race, offline) leaves every tick and proof as it was; table test over ref, behind and file
  proof: TestWebAcceptRefusedTicksNothing over ref, behind, file
- [x] acceptance rule: refusing a press the person has to repeat is better than accepting without the ticket's commits, or ticking a criterion whose text they did not see
  proof: TestWebAcceptRefusedTicksNothing (reworded criterion, another version), e2e 'a criterion reworded meanwhile refuses the press and loses its tick', TestWebAcceptFindsCommitsOnTheRemote
- [ ] seen by a person: in 'jaira web' in the browser, press Accept on a ticket in signoff with two open criteria; the dialog is readable, nothing is ticked, and tick both + Accept moves it to done

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/gitrepo: Repo gets Revs, the git revision arguments it reads instead of HEAD (empty = HEAD, so CLI and terminal board stay as they are). CommitsForTicket, HuntCoverage and HuntCheck use it; with Revs set there is no working tree to look at, and a commit whose subject scope names only other tickets is left out. Tests: core/gitrepo derive_test.go TestCommitsForTicketOnRemoteBranches (behind checkout, one commit on several branches once, merge naming the ticket, stranger's commit, snapshot branch), huntcoverage_test.go TestHuntCoverageOnRemoteBranches
- [x] core/gitrepo: PatchIDs(shas), 'git show' piped to 'git patch-id --stable' in one call; a commit without a patch (empty, merge) keeps its sha as key. Test: derive_test.go TestPatchIDs (rebased copy equal, amended one not, empty commit)
- [x] core/gitref: FetchBranches(remote): 'git fetch --quiet --no-tags --refmap= <remote> +refs/heads/*:refs/remotes/<remote>/*', no prune, metAnother retry and classify shared with Fetch. Test: core/gitref TestFetchBranchesTouchesOnlyTrackingBranches (HEAD, refs/heads, tags, index and files unchanged, also with a configured refspec that writes refs/heads)
- [x] internal/cli/web_move.go: before the write lock, Move and MoveMany fetch once when a target lane requires commits or a person's exit: the board's remote, and the one the served branch tracks when it is another. The fetch runs in a goroutine; the press waits 15 s at most and the fetch goes on, so the next press joins it. No remote: no fetch and no message. Tests: TestWebAcceptFetchesTheBranches, TestWebAcceptWithAFetchThatNeverReturns (hook for the fetch and a short wait; a second press starts no second fetch)
- [x] internal/cli/web_move.go inOwnTree: one more place, the remote-tracking branches of the served repository (--exclude the snapshot branch of the settings, --remotes); places compare by patch id instead of sha; used for a ticket with a current file too, not only onRef. Tests: TestWebAcceptFindsCommitsOnTheRemote (ref, behind, file; checkout behind, no worktree; commits recorded; HEAD, branches and files unchanged; on no branch still 409), new rows and place 'file' in TestWebHuntGateOverEveryPlaceOfTheTicket
- [x] Offline answer: MoveNotes gets fetch_error, shown by moveNote in notices.ts; a needs_commits or hunt refusal says the same in its text; a ticket with no current file here is refused at once when the fetch got no answer, before its own fetch could hang. Tests: TestWebAcceptOffline (file lands with fetch_error, file without commits 409, ref nothing written), notices.test.ts
- [x] core/web MoveInput gets confirm [{n, text}]; moveOne takes it only on the board's accept and only with version, ticks each item inside Stage with SetItemState and SetItemProof ('confirmed by <actor> in the web board on <date>', after a proof already there), refuses a number whose text differs or that is settled, and then always writes through edit.Write, so core/move judges and writes in one callback for a file as well. A bulk move takes none. Tests: TestWebAcceptConfirmsCriteria and TestWebAcceptRefusedTicksNothing, both over ref, behind and file; proof kept, CRLF body, two items with the same text
- [x] internal/cli/web_move.go: pageWords(violation) rewrites the text of a refused move by its gate code, core/gate stays as it is: tick it in the Accept dialog, set the assignee in the panel, Give back, Move anyway; the terminal command stays only for what the page cannot do (push a branch, a receipt, record commits by hand, a plan step on a ticket without a current file). Same for the stale, unsent and left-behind refusals of Accept, Give back, Reject and an answer. Test: TestWebRefusalsNameThePage, a table over every gate code that fails on a new code without a row
- [x] core/web/ui: panel.accept_confirms from web_panel.go (the terminal lane requires-non-model-signal); confirms(ticket) in model/panel.ts gives the open criteria (todo, doing). With some, the Accept button and the key a open Ask.svelte with a new kind 'accept', else accept() goes at once as today. Tests: web_panel_test.go, panel.test.ts
- [x] Ask.svelte kind 'accept': one label with a native checkbox per open criterion and its proof, none ticked, ticks kept by number and text so a changed text loses its tick; the button sends the ticked ones through accept() with the version, lane and question the dialog opened on; a refusal stays in the dialog. Escape while it writes is held, as for the others. e2e: 'Accept with open criteria asks for each one' (none ticked, one of two refuses and ticks nothing, both land with proof), over ref, behind and file; 'a criterion reworded meanwhile refuses the press and loses its tick'
- [x] e2e with a bare remote: Accept from the page on a checkout behind with the commits only on the remote lands; the refusal for commits nowhere names no 'jaira' command the page can replace
- [x] core/release/notes/2YEXWV.md (Accept dialog, commits from the remote, fetch on press, hunt over remote branches and for a file too, new API fields confirm and fetch_error); docs/superpowers/specs/2026-12-19-web-board-design.md: the POST move row, Decision box, Dialogs, What a decision names
- [x] npm run build and commit core/web/ui/dist; npm test, the e2e tests touched, Go tests of core/gitrepo, core/gitref, core/move, core/edit, core/web, internal/cli, and .jaira/tests-always

## Progress
- **2026-12-27 16:27 · Kinan** — Kinan, 2026-12-27: goes into the web board pull request.
- **2026-12-27 16:33 · Kinan** — pre-process, commits: which branches count.
- All remote-tracking branches of the served repository, read in one git call, so a commit on several branches counts once. Merges are handled as locally: recorded when they name the ticket, no work of their own for the hunt.
- The board's snapshot branch (jaira/board, or snapshot-branch in the settings) must be left out: its commit messages list full ticket ids ('added <id>', core/snapshot/snapshot.go message), so a ticket without any commit would pass the gate. Tried: git log --exclude='*/jaira/board' --remotes works.
- A commit whose subject scope names only other tickets is left out: remote branches carry everybody's unmerged work, and 'fix(OTHER1): follow-up of 2YEXWV' is not this ticket's.
- Union with the local places, not a fallback: a checkout that is behind can hold the first half of the commits.
- A commit on a local branch without a worktree and not pushed stays refused and names the branch, as 6WAKAA settled (TestWebAcceptReadsTheTicketsOwnWorktree).
- **2026-12-27 16:33 · Kinan** — pre-process, bug hunt: the remote branches are one more place in inOwnTree, judged as if they were checked out.
- Accept itself never asks for a hunt (gate.CheckAdvance: only a move INTO a person's lane, not Interactive). This is about a move into signoff made on the page.
- Today code that is only on the remote reads as 'no code changed' and passes. With the new place it owes a hunt.
- The hunt's commit counts when any remote-tracking branch reaches it. A later ticket commit on hunted files refuses, as locally.
- Compared by patch id: a branch rebased, hunted and not pushed must not owe a second hunt for its old copy on the remote. By sha it would, and that passes today.
- Known edge that stays: an amended commit whose old version is still on the remote, or a squash merge without the hunted branch, is refused. Push or 'Move anyway' gets past it; a checkout of that branch would be refused too.
- **2026-12-27 16:33 · Kinan** — pre-process, fetch and the one decision.
- The page's own fetch ('jaira fetch --background', once a minute, HoldFetch) brings refs/jaira only. The branch fetch is a second one, on a press only. It needs no HoldFetch: other refs.
- Fetched before the write lock (w.mu), or a slow remote would stop every write of the page. It goes on after the 15 s wait, so a big first fetch is not thrown away.
- No prune: a remote-tracking branch may be the last copy of somebody's work.
- Ticks go through edit.Write also for a current file, because move.Move without Write keeps the staged fields of a refused move: the ticks would stay behind. moveThrough writes nothing on a refusal. core/move needs no change.
- version covers the whole ticket as the page showed it (its bytes: criteria, proofs, notes, lane, question), checked on the ticket that is written. It does not cover the branches, the lane files or blockers; those are read at the press. On a current file a teammate's write that is not fetched yet does not refuse (known from 6WAKAA); the next sync merges it.
- Not in this ticket: refusals of other writes (epics, milestones, fields, claim) keep their texts; ticking plan steps in the dialog; Accept in the terminal board and the CLI.
- **2026-12-27 17:58 · Kinan** — in-progress, where the build differs from the plan or goes past its words:
- A file older than its ref (behind) counts as 'no current file': offline or no answer refuses it, nothing written.
- The reword press: the dialog is on the version it opened on, so after any write meanwhile the first press is refused and the second lands. That is DoD 12, not a bug.
- needs_commits on the page still names 'jaira set <h> commits=' (record by hand: the page has no way).
- Refusals say 'drag the card there and press Move anyway': the Accept box has no override button of its own.
- Bulk move result also shows fetch_error (MoveDialog), a line the plan did not name.
- shortcut: a fetch that never returns is joined by every press until jaira web restarts (internal/cli/web_fetch.go).
- go test ./internal/cli needs -timeout above the default 10m on a loaded machine.
- **2026-12-27 18:04 · Kinan** — critique: the shape stands (remote branches as one more place, ticks and move in one edit.Write, version checked inside the write). Two gate holes, one stuck state and three wrong words go back. 1, 2, 4 and 5 were reproduced with throwaway tests in a copy; 3 and 6 are read from the code.
1. core/gitrepo/derive.go:160, hunt gate. 'git patch-id --stable' ignores whitespace. Hunted in the worktree: 'if a:' with b() and c() indented. Served checkout: c() not indented, not hunted. The move into signoff lands with 200; the parent commit refused it with needs_bughunt. The commit list drops such a copy too. Fix: --verbatim in place of --stable. With it the case is refused and TestWebHuntGateOverEveryPlaceOfTheTicket, TestWebAcceptCommitListFromTheRemote and TestPatchIDs pass. A git before 2.39 does not know the flag; PatchIDs then falls back to the sha, which refuses more and never less. Add the whitespace row to TestPatchIDs or the hunt table.
2. internal/cli/web_move.go:78 and 99, commit gate. snapshot-branch is a setting of one machine (settings.Load), the branch on the remote is written by any teammate. With 'board: 1 ticket(s), +1 / added <id>' on origin/team/board, Accept of a ticket without any commit lands with 200 and records the snapshot commit. Fix: in ticketLog, with Revs set, leave out a subject of the form 'board: <n> ticket(s)' (core/snapshot/snapshot.go message); the --exclude and the settings read can then go. The snapshot row of TestWebAcceptCommitListFromTheRemote must use that real message, on a branch of another name.
3. internal/cli/web_fetch.go:447, the fetch that never returns: not acceptable for a server that runs for weeks. A dropped connection, or ssh asking for a passphrase on the server's terminal, is enough. After it every Accept of a ticket on its ref is refused with 'press again', which never helps, and one with a file waits 15 s and is judged on old branches. The only way out is to restart jaira web in the terminal. Fix: end the fetch after a deadline well above the wait (10 minutes, say), with exec.CommandContext and WaitDelay as in core/worker/worker.go:141, or at least do not join a fetch older than that. Test: with a short deadline a later press starts a second fetch.
4. internal/cli/web_words.go:551, hunt refusal. Commit pushed, amended, hunted in the worktree, not pushed: refused with 'run /jaira-role-bughunt, or Move anyway'. A second hunt is refused the same way; pushing the branch passes. The accepted edge in the 16:33 note stays, only the words are wrong. The HEAD it names is the served checkout's. Fix: when the place that owes the hunt is the remote-tracking one, say so and say 'push the hunted branch, then press again' ahead of Move anyway; for a worktree name its directory.
5. internal/cli/web_words.go:532 and 535, needs_commits without a remote: 'push its branch and press again' cannot be done. Fix: with no remote say 'merge <branch> into the served checkout, or check it out in a worktree of the ticket'.
6. internal/cli/web_words.go:546, no definition of done on a ticket on its ref or with an older file: 'Add one in the panel' is not possible there (places.json has no add-item for ref and behind). Fix: with onRef keep core/gate's 'Add one to the body' and name the command for it.
Small, can wait, no reason to send back: a scope of six capitals that is no ticket ('docs(README): <id>') reads as another ticket's and the commit is left out on the remote (derive.go:139). A revert and a re-apply of one patch count as one key in holds (web_move.go:65). A press that joins a fetch begun before the push is judged on the older branches and does not say so; the next press is right. edit.Write's own fetch for a ref ticket has no deadline either and holds the write lock; that is from 6WAKAA.
- **2026-12-27 18:21 · Kinan** — Critique round 1 fixed, all six. 1: patch ids now 'git patch-id --verbatim' (git >= 2.39; the project promises no git version; an older git gives no patch id, so every commit keeps its sha: more hunts, never fewer; noted in the release note). 2: snapshot commits are told by their whole message in gitrepo.ticketLog, the --exclude and the settings read are gone. 3: replaces the old 'shortcut: a fetch never returns' note: a fetch ends after 10 min; on unix its process group gets SIGTERM (git removes its locks), then SIGKILL. Because of the group, ssh cannot prompt at the terminal of 'jaira web' for this fetch and Ctrl-C does not reach it. Windows uses taskkill /T /F and may leave a ref lock (shortcut in core/gitref/kill_windows.go), not run there, cross-build only. 4-6: pageWords takes pageAt. Small matters left as they were.
- **2026-12-27 19:05 · Kinan** — critique round 2 of dcd4d09c4: all six findings are fixed, nothing goes back.
1. Patch ids: --verbatim gives a copy moved by other lines the same id, whitespace alone another one. An older git falls back to the sha.
2. Snapshots: the pattern matches everything core/snapshot message() writes; their files lie in board/, so the ticket file's own history does not find them either.
3. Hung fetch: also tried with git and its transport stopped on a prompt at a real terminal (state T, where SIGTERM waits): SIGKILL after 2 s ends both.
4-6. Words: read, and TestWebRefusalsNameThePage and the amended row of the hunt table pass.
Git 2.39 and no prompt at the server's terminal: agreed, no real harm. With a passphrase key and no ssh-agent, Accept of a ticket on its ref is refused each time; an agent solves it.
Small, no reason to send back: 'jaira dod <id> --add' (web_words.go:93) is refused for a ticket only on its ref with 'pull it first', so it takes two commands; the plan step's command has the same.
Run: the gitref and gitrepo packages, tests-always, the web accept, hunt and refusal tests; go vet of gitref and gitrepo for windows and darwin. Not run: taskkill on Windows, a real git before 2.39, e2e.
- **2026-12-27 19:29 · Kinan** — optimize: checked with a throwaway test on a ticket only on its ref and on one with an older file: 'jaira dod --add', 'dod --add --plan', 'dod --done', 'dod --option' and 'set commits=' are all refused before 'jaira pull' and all work after it. 'jaira receipt' writes the same way (read in the code, not run). So the pull is added in one place at the end of pageWords, for every such command. A pull makes the ticket the puller's; one that somebody else holds is refused there and names --steal.
