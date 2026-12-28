---
id: 01MAEK3YDM81X52MZFFZ6ZAR07
title: "A project folder with [ ] * or ? in its name loads the lanes of another folder"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "Lane files are read from the project's own folder, whatever the folder is called."
context: |-
  The lanes folder path is used as a search pattern, so in a folder named x[1] the board shows the lanes of the folder x1 next to it.
  Where: core/lane/lane.go around lines 570 and 751. Older than branch feat/2x6dmr.
  The same fault in lane remove is new on that branch and is fixed on KPGDZK itself.
definition-of-done: "Loading lanes in a folder named x[1] reads that folder only, with a test"
tags: []
blocked-by: []
related: []
follows: 01MAD5QEH5FJ8TPSK7X9KPGDZK
commits:
  - 56b10f77d4d27f3aacd7f0fe341a42b6275b5b3a
  - f433c8c2e408d1fc11990ae0257d70ff1ddeb044
  - 3a5d58368a3c09b0d2190d054c5ed92f45fa4fab
created-at: 2026-12-22T10:00:27Z
updated-at: 2026-12-22T16:36:21Z
updated-by: Kinan
claimed-by: DZQ75T-3956733
claimed-at: 2026-12-22T15:52:47Z
outcome-what: "core/lane lists lane files with os.ReadDir (laneFilePaths) instead of filepath.Glob: active check, board load, named boards, shared lanes, catalogue."
outcome-why: "The folder path was used as a pattern, so in x[1] the board showed the lanes of x1 or was set up again."
outcome-resolves: "Only the folder's own files are read (TestLanesAreReadFromTheirOwnFolderWhateverItsNameIs, fails on the old code); links, x.md folder and missing folder covered (TestLaneFolderLinksFoldersAndAbsence). Checked: error paths (Shared now returns an unreadable shared folder instead of showing nothing, as planned), unusual names; no concurrency change."
review-summary: "Lane files are now found by listing the folder instead of searching with a pattern, so [ ] * or ? in a folder name no longer means anything. One helper does it for today's board, named boards, the lane catalogue in the home folder and the shared lanes. Before, a board in x[1] read the lanes of a neighbour x1, or found none and was set up again over its own files. New beside it: a .jaira/shared that cannot be read gives a warning in jaira lanes shared and the web lane editor instead of looking empty, and the editor still opens."
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: elsewhere: core/session/session.go:45, internal/cli/web_board.go:317 and core/selfupdate/replace_windows.go:50 still use a folder name as a search pattern, so checkpoints in a folder named x[1] are not listed; no file is lost; there before this branch
  note: elsewhere: core/lane/share.go:209 skips one unreadable person folder inside .jaira/shared without a warning; the old code did the same
test-verdict: "pass: gates at 70c52da2: gofmt and vet clean, go test -race -p 2 ./... RC=0, npm test 477/477, check-ticket-commits red only on 6e724f62 (known); DoD 1-4 verified, named tests run; x[1], x*, x? beside matching neighbours: head sees no foreign lane (old binary does), own lane files unchanged, two parallel opens rc 0; .jaira/shared as a file: warning on stderr and in --json, rc 0"
hunt-verdict: "pass: bughunt done at b2cd356e, 0 findings of this change since 70c52da2"
review-verdict: "accept: all four criteria hold in the code and the core/lane tests pass at 70c52da2; no pattern search is left in core/lane outside tests"
review-round: 2
review-check: "Use this branch's build. 1. Run: mkdir -p '/tmp/lanes-try/x[1]' && cd '/tmp/lanes-try/x[1]' && git init && jaira init  2. Run: jaira lanes > ../a && sha256sum .jaira/lanes/* > ../s1  3. Run: jaira lanes > ../b && sha256sum .jaira/lanes/* > ../s2  4. Run: cmp ../a ../b && cmp ../s1 ../s2 && echo same  5. It prints: same. The board shows its own lanes and opening it rewrote no lane file."
review-verdict-gaps: |-
  note: elsewhere: core/session/session.go:45, internal/cli/web_board.go:317 and core/selfupdate/replace_windows.go:50 still use a folder name as a search pattern, so checkpoints in a folder named x[1] are not listed; no file is lost; there before this branch
  note: elsewhere: core/lane/share.go:209 skips one unreadable person folder inside .jaira/shared without a warning; the old code did the same
---

# A project folder with [ ] * or ? in its name loads the lanes of another folder

## Definition of Done

- [x] Loading lanes in a folder named x[1] reads that folder only, with a test
  proof: TestLanesAreReadFromTheirOwnFolderWhateverItsNameIs/x[1] (core/lane/folder_name_test.go)
- [x] Every place in core/lane that lists lane files does it by folder: today's board, named boards, shared lanes, the catalogue in the home folder; tested with [ ], * and ?
  proof: same test: Load, LoadBoard, Shared, Installable over x[1], x*, x?; laneFilePaths in core/lane/order.go; no filepath.Glob left outside tests
- [x] Opening a board in such a folder does not set it up again: its own lane and order files are unchanged after Load; tested
  proof: same test, lane file and order file unchanged after Load, with and without a matching neighbour
- [x] Unchanged and tested: a linked lane file and a linked shared folder are read, a folder named x.md is no lane file, a missing folder is no error
  proof: TestLaneFolderLinksFoldersAndAbsence

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Failing test core/lane/folder_name_test.go TestLanesAreReadFromTheirOwnFolderWhateverItsNameIs: folders 'x[1]' beside 'x1', 'x*' and 'x?' beside 'xa' (skip * and ? on Windows), each with another lane; Load, ProjectLanesActive, LoadBoard, Shared and Installable (JAIRA home in such a folder) see only their own files. Build it like TestRemoveReadsItsOwnFolderWhateverItsNameIs in remove_test.go
- [x] core/lane/order.go: cut func laneFilePaths(dir string) ([]string, error) out of laneFiles: os.ReadDir, no folders, names ending .md, full paths; a missing folder is no error. laneFiles calls it
- [x] Replace every filepath.Glob in core/lane outside tests: lane.go ProjectLanesActive and readLaneDir, order.go Installable, boards.go hasLaneFiles. They ignore the error, as they do today
- [x] core/lane/share.go Shared: os.ReadDir on the shared folder, laneFilePaths on each entry; do not filter entries with IsDir (a linked folder works today) and ignore an entry that is no folder. Keep the sort over the full paths so the order stays. Return the ReadDir error unless the folder is missing
- [x] grep filepath.Glob core/lane: only tests are left
- [x] core/release/notes/6ZAR07.md, in the same commit: '- Expect the board to show its own lanes in a folder with [ ] * or ? in its name; until now jaira read the lanes of a neighbouring folder or none.'
- [x] gofmt, go vet, go test ./core/lane ./internal/cli in the container

## Progress
- **2026-12-22 14:42 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead), reached with orca orchestration send
- **2026-12-22 14:49 · Kinan** — teamlead 2026-12-22: scope frozen. No change in internal/tui (a test there broken by a shared function may be adapted); a ticket that needs one stops with a question to the teamlead. Defects older than this branch: file only data loss or a security fault. Any other: one line in the review notes.
- **2026-12-22 14:51 · Kinan** — What is worse than the wrong lanes: when no neighbour folder matches, ProjectLanesActive finds nothing and Load sets the board up anew on every start, over the lanes already there. The second item of the added definition of done covers that.
An empty home folder path made Installable search the current folder; with ReadDir it finds nothing.
The same fault outside core/lane, not touched here: core/session/session.go:45 and internal/cli/web_board.go:317 (session files), core/selfupdate/replace_windows.go:50 (left-over .old files beside the binary), core/release/cut.go:31 (release notes, only run by the release workflow).
- **2026-12-22 15:25 · Kinan** — teamlead 2026-12-22, load rule until further notice: one heavy job per branch at a time (full Go suite, -race, or a full e2e run in one browser), full Go suites with -p 2. Focused tests may run beside it. No test is dropped. A timeout or red test from this period counts only after it was repeated alone; no raised timeout, no code change because of it.
- **2026-12-22 15:32 · Kinan** — critique at 56b10f77: one finding, sent back.
What is wrong: core/lane/share.go:202-204 returns the error when .jaira/shared cannot be read or is a file. Before this commit the list was empty.
What it stops, tried with golang:1.27: GET /lane-editor in jaira web answers 500, so the board's own lanes cannot be edited either. DELETE /lane-editor/lanes/blocked answers 500 although blocked.md is already deleted; every other lane write reads the editor again the same way. 'jaira lanes shared' ends with an error. The terminal board drops the error (internal/tui/lanes.go:113) and shows nothing. The board itself, list, next and move are not touched. The message names the path. The release note does not mention any of this.
Edit 1, core/lane/share.go: in 'if err != nil && !os.IsNotExist(err)' replace 'return nil, nil, err' with
  warnings = append(warnings, fmt.Sprintf("could not read the shared lanes: %v", err))
people is then empty and the function goes on. Shared already reports an unreadable file this way, and the web, 'lanes shared' and the terminal board already take these warnings, so no caller changes. This replaces the plan's 'Return the ReadDir error'.
Edit 2, doc comment of Shared: say that an unreadable shared folder is a warning too.
Edit 3, core/lane/folder_name_test.go: one test, .jaira/shared is a file: Shared gives no lanes, no error, one warning that holds the path. A file works on Windows too; chmod does not.
Edit 4, core/release/notes/6ZAR07.md, a second line: '- Look for a warning in jaira lanes shared and the web lane editor when .jaira/shared cannot be read; until now it looked as if nobody had shared a lane.'
Tried in a copy: with edit 1 GET and DELETE answer 200 with the warning, core/lane is green.
What optimize would cut, same round: the word 'glob' in the comments core/lane/order.go:15 and core/lane/corrections.go:12 is no longer true, write 'listing'. Nothing else: no dead code, no second helper; sort.Strings in Shared must stay (folders 'a' and 'a-b' sort differently as names and as paths).
Checked and closed: no filepath.Glob left in core/lane outside tests. Order, *.md only, case, dotfiles and links are as before; a folder named x.md no longer counts, as the definition of done asks. Setting the board up again: with the old glob back in ProjectLanesActive the case x[1] beside 'unmatched' fails on the extra lane files and the rewritten order file, so it is proven gone. The * and ? cases are skipped on Windows before a folder is made.
Left alone, one line each: an unreadable folder of one person inside .jaira/shared is still skipped without a word, as before.
- **2026-12-22 15:35 · Kinan** — critique round 2 at f433c8c2: no finding, all four edits are in as written.
Tried with golang:1.27 on a copy, once with a file in place of .jaira/shared and once with the folder locked: GET /lane-editor answers 200 with the warning; DELETE /lane-editor/lanes/blocked answers 200 with the warning and blocked.md is gone. 'jaira lanes shared' prints the warning on stderr, with --json under warnings, exit 0. The web page shows it: LaneEditor.svelte:277 has a Warnings block that does not depend on shared lanes being there (read, not opened in a browser). core/lane and the lane tests of internal/cli are green, vet and gofmt clean.
Correction to my round 1 note: the terminal board does not show this warning. internal/tui/lanes.go:815 prints shared warnings only when at least one shared lane was read. Older behaviour, internal/tui is frozen, and the release note does not promise it.
- **2026-12-22 15:43 · Kinan** — bughunt: pre-existing: core/session/session.go:45 - class: the project folder name is used as a Glob pattern (the fault this ticket fixed for lane folders), also internal/cli/web_board.go:317 (board change hash) and core/selfupdate/replace_windows.go:50 (Sweep, pattern from the install path); example: in a repository folder named sess[1] a checkpoint is saved but never listed, and a neighbour folder sess1 has the pattern-matching name; blame: 8081e7da (before the ticket); ran: in b/sess[1] jaira checkpoint --focus OWN (exit 0, file written under ~/.jaira/state/sess[1]-79cd5c01/sessions/), then jaira sessions says "No sessions have checkpointed". Sweep and web_board: read only
- **2026-12-22 15:43 · Kinan** — bughunt: pre-existing: core/lane/share.go:209 - class: a listing error of one publisher folder under .jaira/shared is dropped, only the top folder warns; example: chmod 000 .jaira/shared/mate, then jaira lanes shared says "no lanes have been published to this project", exit 0, no warning; the old Glob ignored the same error; ran: exactly that on a scratch board
- **2026-12-22 15:44 · Kinan** — hunt report: 2 findings (0 change), notes on 6ZAR07 | modules read whole: the source files of this ticket's commits, plus core/selfupdate/cache.go; read as a diff: none (first hunt); test files of the list only run, not read | not checked: Windows Sweep and the web change hash (read only); go test of core/lane passed
- **2026-12-22 15:44 · Kinan** — bughunt: done at 70c52da2 - 2 findings (0 change, 2 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/lane/boards.go core/lane/corrections.go core/lane/folder_name_test.go core/lane/lane.go core/lane/order.go core/lane/share.go core/release/notes/6ZAR07.md internal/cli/web_config_test.go
- **2026-12-22 15:53 · Kinan** — review: done at 70c52da2
- **2026-12-22 16:17 · Kinan** — hunt report: 0 findings | read as diff since 70c52da2: none, no file of the ticket changed since 70c52da2; read whole: none | only ran a scratch fuzz and AddItem repro in core/ticket; no suite, no -race
- **2026-12-22 16:17 · Kinan** — bughunt: done at 0794b3cd - 0 findings, 0 modules, follow-up hunt since 70c52da2; concurrency, error paths, input, permissions checked; files: core/lane/boards.go core/lane/corrections.go core/lane/folder_name_test.go core/lane/lane.go core/lane/order.go core/lane/share.go core/release/notes/6ZAR07.md internal/cli/web_config_test.go
- **2026-12-22 16:26 · Kinan** — hunt report: 0 findings | seam diff 0794b3cd..b2cd356e only: core/edit set.go and checklist.go (setReady against this branch's core/ticket and core/gate), core/edit/tags.go, core/milestone/write.go, core/web web.go and config.go, internal/cli web_write.go, web_config.go, web_config_test.go; no module read whole; merge had no conflicts, merged code adds no new call into core/lane, core/market or core/selfupdate; go vet clean, focused tests of ticket, lane, market, selfupdate, edit, gate, milestone, web and internal/cli TestWeb* pass; scratch probe of 15 odd bodies through edit.SetBody: answered, stored and re-read ready agree | not checked: the umbrella's own code (hunted on its branch), web UI and e2e, full suite, -race
- **2026-12-22 16:26 · Kinan** — bughunt: done at b2cd356e - 0 findings, 0 modules read whole, follow-up hunt of the merge seam since 0794b3cd; concurrency, error paths, input, permissions checked; files: core/lane/boards.go core/lane/corrections.go core/lane/folder_name_test.go core/lane/lane.go core/lane/order.go core/lane/share.go core/release/notes/6ZAR07.md internal/cli/web_config_test.go
- **2026-12-22 16:33 · Kinan** — report: lane folders are listed by name, never used as a pattern; an unreadable .jaira/shared is a warning | lane signoff, dispatcher context 269k of 1000k, cache warm 60 min after its last answer | head b2cd356e, contains feat/web-board 1b018ff3: race suite, vet, npm test 478, browser tests 137/137 in Chromium and Firefox green; ticket-commit check red on 6e724f62 only; last ticket state left uncommitted in the worktree | open: nothing for a person; the same pattern fault outside core/lane is named in the notes
- **2026-12-22 16:36 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
