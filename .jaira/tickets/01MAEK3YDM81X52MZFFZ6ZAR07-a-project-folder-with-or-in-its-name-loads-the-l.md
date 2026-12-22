---
id: 01MAEK3YDM81X52MZFFZ6ZAR07
title: "A project folder with [ ] * or ? in its name loads the lanes of another folder"
status: critique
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
commits: []
created-at: 2026-12-22T10:00:27Z
updated-at: 2026-12-22T15:29:41Z
updated-by: Kinan
claimed-by: DZQ75T-199472
claimed-at: 2026-12-22T14:42:43Z
outcome-what: "core/lane lists lane files with os.ReadDir (laneFilePaths) instead of filepath.Glob: active check, board load, named boards, shared lanes, catalogue."
outcome-why: "The folder path was used as a pattern, so in x[1] the board showed the lanes of x1 or was set up again."
outcome-resolves: "Only the folder's own files are read (TestLanesAreReadFromTheirOwnFolderWhateverItsNameIs, fails on the old code); links, x.md folder and missing folder covered (TestLaneFolderLinksFoldersAndAbsence). Checked: error paths (Shared now returns an unreadable shared folder instead of showing nothing, as planned), unusual names; no concurrency change."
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
