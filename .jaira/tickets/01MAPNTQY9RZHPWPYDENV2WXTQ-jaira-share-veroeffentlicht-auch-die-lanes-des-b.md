---
id: 01MAPNTQY9RZHPWPYDENV2WXTQ
title: jaira share veroeffentlicht auch die Lanes des Boards
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer ein geteiltes Board klont, sieht und benutzt dieselben Lanes wie der, der es geteilt hat."
context: |-
  Nach jaira share arbeitet ein Kollege mit anderen Lanes als der, der geteilt hat, und niemand sagt es ihm.
  Nachgestellt mit 0.7.0: Board ohne signoff teilen, committen, klonen. AGENTS.md nennt die 9 Lanes des Boards, jaira lanes im Klon zeigt die 13 eingebauten.
  Ursache: jaira share schreibt /.jaira/lanes/ in .gitignore (AddLanesIgnore in core/board/gitignore.go, Aufruf in internal/cli/share.go). Das war Absicht: Lanes galten als Sache des Rechners.
  Alex hat am 25.12.2026 entschieden, dass sie mit dem Board reisen. Das jaira-Repo selbst committet seine Lanes schon.
  Dazu gefunden: hat das geteilte Board kein Ticket, fehlt .jaira/tickets im Klon, und jaira list sagt 'no .jaira directory found; run jaira init'.
  Gefunden im Probelauf.
definition-of-done: "jaira share laesst .jaira/lanes/ committen: ein Klon zeigt dieselben Lanes, Reihenfolge und Korrekturen; Test mit echtem Klon (Entscheidung Alex 2026-12-25)"
tags:
  - lanes
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-25T13:21:47Z
updated-at: 2026-12-25T14:44:38Z
updated-by: Sascha
claimed-by: NVV6MG-3234085
claimed-at: 2026-12-25T13:24:36Z
executed-by: opus-5-6 medium
outcome-what: "jaira share takes the old /.jaira/lanes/ line out of .gitignore instead of writing it, so the lanes are committed with the board; it asks git which lane files it takes and names the others; update and init name a shared board whose lanes are left out, update also lane files the team does not have; a clone without tickets/ is a board, recognised by the committed .gitattributes, and reads as empty everywhere"
outcome-why: "A clone of a shared board ran the built-in lanes instead of the board's, and nobody said so; a clone without tickets was no board at all"
outcome-resolves: "All eight items, see their proofs"
review-summary: "none"
round: 5
back-from: testing
back-by: lane
back-count: "0"
review-gaps: "inlined isBoard and isBoardDir, which only forwarded to ticket.HasBoard; Untracked and Ignored share one git call; left hasAttributes, a one-line forwarder with many callers"
test-verdict: "pass: round 2, affected tests green by exit code (core/ticket, project, gitrepo, refsync, release; internal/cli share/update/milestones subset; internal/tui launcher and browser; wintrap; shipped-version check); built binary: a rule on one lane file is named, without it the lanes go along; read-only clone without tickets lists as empty (exit 0) and gets no directory; two parallel creates both land; --undo says what the pull does to a teammate's lanes. Whole suite: not run yet"
hunt-verdict: "fail: share and update conclude 'goes along' from 'no rule ignores it'; a nested repository, an unreadable folder and a link are other reasons"
---

# jaira share veroeffentlicht auch die Lanes des Boards

## Definition of Done

- [x] jaira share laesst .jaira/lanes/ committen: ein Klon zeigt dieselben Lanes, Reihenfolge und Korrekturen; Test mit echtem Klon (Entscheidung Alex 2026-12-25)
  proof: internal/cli/sharelanes_test.go TestACloneOfASharedBoardHasItsLanes
- [x] Ein Board, das mit einer aelteren jaira geteilt wurde, erfaehrt, dass seine Lanes noch ignoriert sind, und mit welchem Befehl es sie veroeffentlicht; nichts wird ungefragt veroeffentlicht
  proof: internal/cli/sharelanes_test.go TestAnOldShareIsToldHowToPublishItsLanes
- [x] jaira share nennt vor dem Commit, dass die Lane-Dateien mitgehen; --undo macht das Board wieder ganz privat
  proof: internal/cli/sharelanes_test.go TestACloneOfASharedBoardHasItsLanes (named before the commit line), TestShareUndoMakesTheLanesPrivateToo
- [x] Ein Klon eines geteilten Boards ohne Tickets wird als Board erkannt, ohne jaira init
  proof: internal/cli/sharelanes_test.go TestACloneOfASharedBoardHasItsLanes (list without init) and TestWebOpensACloneWithoutTickets, core/ticket/discover_test.go TestDiscoverAClonedBoardWithoutTickets, core/project/discover_test.go TestDiscoverFindsAClonedBoardWithoutTickets, internal/tui/home_refs_test.go TestDescribeAClonedBoardWithoutTickets
- [x] Hilfetexte und Doku sagen dasselbe wie das neue Verhalten, Release-Note liegt in core/release/notes
  proof: README.md, docs/COMMANDS.md (init, update, share), help of share and update, core/release/notes/V2WXTQ.md
- [x] A linked worktree whose .jaira came without tickets/ still opens the main checkout's board
  proof: core/ticket/discover_test.go TestDiscoverSharedWorktreeWithoutTicketsUsesMain
- [x] A rule jaira did not write that still ignores the lane files is named by jaira share instead of claiming they go along
  proof: internal/cli/sharelanes_test.go TestShareNamesAForeignRuleOnTheLanes, TestShareNamesLaneFilesGitDoesNotTake, TestLaneStateIsWhatGitHolds
- [x] share, the hint and the release note say that pulling the published lanes replaces a teammate's own ignored lane files
  proof: lanesReplaceNote in internal/cli/update.go, asserted by TestAnOldShareIsToldHowToPublishItsLanes; core/release/notes/V2WXTQ.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] ticket: one test for 'is this a board' (tickets dir, or a shared .jaira without one), used by Discover, the project scan and the TUI browser
- [x] share: take the old lanes line out, load the lanes so files exist, name them before the commit, warn when another rule ignores them
- [x] update and init: say when a shared board's lanes are still ignored, write nothing
- [x] tests with a real clone: lanes, order, edits; ticketless clone; old share; undo
- [x] help texts, README, docs/COMMANDS.md, comments, release note

## Progress
- **2026-12-25 13:24 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-25 13:27 · Sascha** — Decisions settled from the code: (1) the publish command for a board an older jaira shared is 'jaira share' run again; it takes /.jaira/lanes/ out of .gitignore. (2) The hint comes from 'jaira update' (every command after an upgrade points there until it ran) and from 'jaira init' on a shared board; neither writes. (3) A shared board without .jaira/tickets is recognised by .jaira/.gitattributes naming the jaira merge driver, never by lanes/: ~/.jaira has lanes/ too. A linked worktree in that state still uses the main checkout's board.
- **2026-12-25 13:27 · Sascha** — Found: git pull overwrites an IGNORED untracked file without a word (tried with git here). A teammate who changed their own .jaira/lanes on a board an older jaira shared loses that change when they pull the commit that publishes the lanes. Not preventable from share; said in share's output, in the hint and in the release note.
- **2026-12-25 13:41 · Sascha** — Found by the clone test: a clone from before the lanes were shared keeps lane files the team does not have after the pull (git adds and overwrites, it does not delete), so its board still differs. Not deleted by jaira: it may be the person's own lane. 'jaira update' names them (lanes_uncommitted).
- **2026-12-25 13:41 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-25 13:41 · Sascha** — critique: internal/cli/share.go: with git unable to answer (ignore_unknown) lanesIgnoredBy is empty and share still says the lanes go with the board - say it only when git answered; core/ticket/store.go branchRoot comment has an unwrapped line - reflow
- **2026-12-25 13:41 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-25 13:45 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-25 13:45 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-25 13:45 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-25 13:49 · Sascha** — waiting: bug hunt (background agent) since 13:49
- **2026-12-25 13:55 · Sascha** — bughunt: change: blocker: internal/tui/home.go:223 - class: a reader that opens a board with ticket.At instead of ticket.Open although project.Discover/HasBoard now hand it boards without .jaira/tickets; example: a fresh clone of a shared board with no ticket file is found by the launcher and by 'projects add --scan', but describe() gets ErrNoStore from List and its line says 'unreadable' until some other command has made tickets/ there; also a board whose tickets live only on refs, whose counts then never show; ran: scratch test calling describe(root, catalogue, true) on a root with only .jaira/.gitattributes (err=no .jaira directory found; run 'jaira init'); the web hub uses Open and is fine
- **2026-12-25 13:55 · Sascha** — bughunt: change: blocker: internal/cli/share.go:137 - class: a person's ignore rule that hits some files in .jaira/lanes/ but not the first lane's: only lanes.Lanes[0] is asked, not every lane file nor 'order'; example: .gitignore holds '.jaira/lanes/review.md' (or 'order'): share says '10 lane(s) ... with their order and your edits', no warning, lanes_still_ignored=false, and the clone has 9 lanes without review; ran: jaira init, share, commit, clone, jaira lanes in the clone
- **2026-12-25 13:55 · Sascha** — bughunt: change: internal/cli/update.go:498 (lanesStillIgnored, used by update and init) - class: lane state judged by the text line in .gitignore, not by what git tracks; example: a board shared by 0.7.0 whose lanes were committed with 'git add -f' while the line is still there: update says 'its lanes are not [shared] ... every clone runs lanes of its own' and lanes_ignored=true, yet a clone brings the lane files; ran: git add -f .jaira/lanes, commit, jaira update, clone
- **2026-12-25 13:55 · Sascha** — bughunt: change: core/ticket/store.go:321 (Open at the end of Discover) - class: a read command makes tickets/ in a linked worktree while the main checkout has no board, and hasTickets(own) then pins that worktree to its own board for good; example: share committed on a branch, 'jaira list' in its worktree, branch merged in the main checkout, ticket created there without a remote: main lists it, the worktree says 'No tickets match', while a worktree where no command ran before the merge falls back to the main board; ran: exactly that sequence with git worktree add
- **2026-12-25 13:55 · Sascha** — bughunt: change: internal/cli/share.go:87-93 (--undo advice) - class: lanes are tracked now, so 'git rm -r --cached .jaira' plus a teammate's pull deletes the teammate's lane files too; example: board without signoff, undo + rm --cached + push, teammate pulls and runs 'jaira update' as the text says: .jaira/lanes is gone and the next load sets up the built-in lanes, order and edits lost (only in git history); with 0.7.0 the ignored lanes survived the same pull; the text says only that tickets show up as untracked; ran: both binaries, bare origin and two clones
- **2026-12-25 13:55 · Sascha** — bughunt: pre-existing: core/board/gitignore.go:231 (GitIgnores) - class: a .gitignore with CRLF endings and a blank line: git check-ignore -v .jaira/ matches the empty pattern and exits 0; example: 'x\r\n\r\ny\r\n' makes share warn 'a rule jaira did not write still ignores .jaira/ (.gitignore:4:)' and git still adds all files; since this ticket the same false answer also drops the 'lanes go with the board' lines and sets lanes_still_ignored=true; blame: 0c153490e (before the ticket); ran: both binaries, same false warning; git ls-files .jaira shows the files added
- **2026-12-25 13:55 · Sascha** — hunt report: 6 findings, 5 change (2 blockers: launcher shows a ticketless clone as unreadable; share promises lanes a rule ignores), 1 pre-existing, all as notes here | read whole: internal/cli/share.go, core/board/gitignore.go, core/project/discover.go and worktree.go, core/lane/corrections.go; read in part, around the change and its callers: core/ticket/store.go, core/lane/lane.go, core/gitrepo/git.go, internal/cli/tickets.go, update.go, web.go, mergedriver.go, internal/tui/browse.go; README and COMMANDS as a diff; tests only skimmed | not checked: real Windows, the TUI on a screen (describe called directly), the web page; the hunter saw the ticket's goal, context and DoD by running a plain 'jaira show' at the start, so this was not a fully blind hunt
- **2026-12-25 13:55 · Sascha** — bughunt: done at 5e69926e6 - 6 findings (5 change, 1 pre-existing) in 23 files, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/board/board_test.go core/board/exclude_test.go core/board/gitignore.go core/gitrepo/git.go core/lane/corrections.go core/lane/lane.go core/project/discover.go core/project/discover_test.go core/project/worktree.go core/release/notes/V2WXTQ.md core/ticket/discover_test.go core/ticket/store.go docs/COMMANDS.md internal/cli/mergedriver.go internal/cli/privateexclude_test.go internal/cli/share.go internal/cli/sharelanes_test.go internal/cli/sharestate_test.go internal/cli/tickets.go internal/cli/update.go internal/cli/web.go internal/tui/browse.go
- **2026-12-25 13:56 · Sascha** — testing: causes to fix, not the examples: (1) reading must work without tickets/ (Store.Paths), instead of Discover creating it - covers launcher, web, read-only clones and the pinned worktree; (2) which lane files are ignored is asked of git per file, for share, update and init; (3) --undo says what its commit does to a teammate's lanes
- **2026-12-25 13:56 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-25 14:14 · Sascha** — Fixed after the hunt: Store.Paths reads a shared board without tickets/ as empty and nothing creates the directory on a read; ignored lane files are asked of git one by one (Repo.Ignored), for share, update and init; --undo, docs and release note say a teammate's pull deletes the committed lanes. Left: the pre-existing CRLF false alarm of git check-ignore (GitIgnores); the lanes no longer depend on it, only the .jaira/ warning does.
- **2026-12-25 14:14 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-25 14:14 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-25 14:14 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-25 14:15 · Sascha** — waiting: bug hunt round 2 (background agent) since 14:15
- **2026-12-25 14:18 · Sascha** — bughunt: change: blocker: internal/cli/share.go:137 and internal/cli/update.go:512 (ignoredLaneFiles) - class: lane files reached through a symlink; git ls-files --others --ignored lists nothing there and exits 0, git commits only the link, and share takes the empty list for 'the lanes go'; example: .jaira/lanes is a link to a directory outside the repository: share says '10 lane(s) ... with their order and your edits', lanes_still_ignored=false, while git holds only the link and in a clone where the target is missing every command that loads lanes, jaira list too, ends with 'mkdir .jaira/lanes: file exists' (exit 1). At 5e69926e6 the same share said ignore_unknown 'beyond a symbolic link' and promised nothing, so 1a9d4d872 brought the false promise in; the broken clone itself follows from the committed link. A single linked lane file (review.md) gets the same promise and is missing in the clone; that one was already so at 5e69926e6. Rare setup, blocker only by the letter of the rule (wrong result); ran: jaira share, commit, clone, jaira lanes, with builds of both commits
- **2026-12-25 14:18 · Sascha** — bughunt: change: internal/cli/update.go:520 (laneFilesOnly) - class: any file without an extension in .jaira/lanes counts as a lane file, not only the names jaira writes (order, removed, corrections, description ...); it feeds share, lanesStillIgnored and uncommittedLanes; example: .gitignore holds '*~' and an editor left 'order~': share warns that a clone does not run your lanes, sets lanes_still_ignored=true and drops the 'lanes go' lines, although every real lane file is committed; at 5e69926e6 the same board got no warning; ran: jaira share with builds of both commits
- **2026-12-25 14:18 · Sascha** — hunt report: 2 findings, both change (1 blocker: share promises lanes behind a symlink), as notes here | follow-up hunt: the diff 5e69926e6..1a9d4d872 with the functions around it; core/board/gitignore.go and internal/cli/share.go seen whole again; internal/tui/home_refs_test.go, new in the list, read only as its added test, not whole | not checked: Windows, the TUI on a screen, the web page in a browser. Not a blind hunt: the hunter ran a plain 'jaira show' before reading the role's rules and saw goal, context, outcome and all earlier notes
- **2026-12-25 14:18 · Sascha** — bughunt: done at 1a9d4d872 - 2 findings (2 change, 0 pre-existing) in 24 files, follow-up hunt since 5e69926e6; concurrency, error paths, input, permissions checked; files: README.md core/board/board_test.go core/board/exclude_test.go core/board/gitignore.go core/gitrepo/git.go core/lane/corrections.go core/lane/lane.go core/project/discover.go core/project/discover_test.go core/project/worktree.go core/release/notes/V2WXTQ.md core/ticket/discover_test.go core/ticket/store.go docs/COMMANDS.md internal/cli/mergedriver.go internal/cli/privateexclude_test.go internal/cli/share.go internal/cli/sharelanes_test.go internal/cli/sharestate_test.go internal/cli/tickets.go internal/cli/update.go internal/cli/web.go internal/tui/browse.go internal/tui/home_refs_test.go
- **2026-12-25 14:18 · Sascha** — testing: class: the lane files were guessed from git's listing; fix at the cause: core/lane names the files jaira reads there, git is asked about those only, and a symlink among them is 'unknown', never a promise
- **2026-12-25 14:18 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-25 14:29 · Sascha** — waiting: affected cli tests after the symlink fix, the machine is loaded by 16XR9K's run, since 14:29
- **2026-12-25 14:30 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-25 14:30 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-25 14:31 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-25 14:32 · Sascha** — waiting: bug hunt round 3 (background agent) and the whole suite once (teamlead asked for it) since 14:32; vet, shipped-history, ticket-commits and the Windows build are green
- **2026-12-25 14:33 · Sascha** — bughunt: change: blocker: internal/cli/update.go:505 (lanesStillIgnored, used by update and init) - class: the error of ignoredLaneFiles is dropped and read as 'nothing is ignored'; since addffe9df a symbolic link among the lane files is such an error, a git that cannot answer is one too; example: a board shared by an older jaira, /.jaira/lanes/ still in .gitignore and only review.md a link: update and init say nothing and give lanes_ignored=false, while git holds none of the 10 lanes and a clone gets none. At 1a9d4d872 the same board got the hint and lanes_ignored=true, so addffe9df took it away. Rare setup, blocker by the letter of the rule (the hint of the definition of done is missing there); ran: jaira update --dry-run --json and jaira init --json with builds of both commits, then git clone
- **2026-12-25 14:33 · Sascha** — bughunt: change: blocker: internal/cli/share.go:152 (lanesGo) with internal/cli/update.go:512 (ignoredLaneFiles) - class: 'no rule ignores a lane file' is taken for 'git will commit it', but git leaves lane files out for other reasons too, and only the symbolic link is caught; example 1: .jaira/lanes is a git repository of its own: share says '10 lane(s) ... with their order and your edits', lanes_still_ignored=false, ignore_unknown empty, git add takes only a gitlink (it warns itself, exit 0), and the clone has an empty lanes/ and sets up the built-in lanes; example 2: .jaira/lanes cannot be listed (mode 311): share promises '0 lane(s)', because the ReadDir error in core/lane/order.go:38 is dropped. Not new in addffe9df: 1a9d4d872 does example 2 the same, example 1 was run on HEAD only. Rare setups, blocker by the letter of the rule (wrong result); ran: jaira share, git add, commit, clone, jaira lanes
- **2026-12-25 14:33 · Sascha** — hunt report: 2 findings, both change and both blocker by the letter, both rare setups, as notes here | follow-up hunt: core/lane/order.go, new in the list, read whole to Remove, the end of Remove not read; the diff 1a9d4d872..addffe9df with the functions around it; internal/cli/share.go from the git check on | not checked: Windows, macOS (ProjectFiles compares names byte by byte with git's, a decomposed umlaut could differ there), no test suite run. Not a blind hunt: the hunter ran a plain 'jaira show' before reading the role's rules and saw goal, context, outcome and all earlier notes
- **2026-12-25 14:34 · Sascha** — bughunt: pre-existing: core/lane/order.go:424 (Remove) - class: a lane file whose name is not its id; Remove deletes <id>.md and takes 'not there' for done; example: the lane review in .jaira/lanes/my-review.md: 'jaira lanes remove review' says 'removed review from this project', exit 0, the file stays and the lane is still on the board, now at the end because its line in order is gone; blame: fb9cf7d0b (before the ticket); ran: mv review.md my-review.md, jaira lanes remove review, jaira lanes
- **2026-12-25 14:34 · Sascha** — hunt report: replaces the hunt report just above: 3 findings, 2 change (both blocker by the letter, both rare setups) and 1 pre-existing, as notes here | follow-up hunt: core/lane/order.go, new in the list, read whole; the diff 1a9d4d872..addffe9df with the functions around it; internal/cli/share.go from the git check on | not confirmed: Add, Remove and MoveLane read and write the order file without a lock, 15 rounds of four parallel commands lost no line; not checked: Windows, macOS (ProjectFiles compares names byte by byte with git's, a decomposed umlaut could differ there), no test suite run. Not a blind hunt: the hunter ran a plain 'jaira show' before reading the role's rules and saw goal, context, outcome and all earlier notes
- **2026-12-25 14:34 · Sascha** — bughunt: done at addffe9df - 3 findings (2 change, 1 pre-existing) in 25 files, follow-up hunt since 1a9d4d872; concurrency, error paths, input, permissions checked; files: README.md core/board/board_test.go core/board/exclude_test.go core/board/gitignore.go core/gitrepo/git.go core/lane/corrections.go core/lane/lane.go core/lane/order.go core/project/discover.go core/project/discover_test.go core/project/worktree.go core/release/notes/V2WXTQ.md core/ticket/discover_test.go core/ticket/store.go docs/COMMANDS.md internal/cli/mergedriver.go internal/cli/privateexclude_test.go internal/cli/share.go internal/cli/sharelanes_test.go internal/cli/sharestate_test.go internal/cli/tickets.go internal/cli/update.go internal/cli/web.go internal/tui/browse.go internal/tui/home_refs_test.go
- **2026-12-25 14:36 · Sascha** — decision (worker 2026-12-25): the negative question 'is a lane file ignored' goes, with its symlink check and its error path; share, update and init ask git the positive one, which lane files it holds or would add, and everything else counts as left out. The findings end because no further reason why git skips a file needs a case of its own. JSON of share: lanes_left_out (a list) replaces lanes_still_ignored.
- **2026-12-25 14:36 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-25 14:44 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
