---
id: 01MAD5QEH5FJ8TPSK7X9KPGDZK
title: "lane remove leaves a lane file not named <id>.md"
status: critique
ready: true
creator: Kinan
goal: "Removing a lane removes its file whatever the file is named, so the lane does not come back on the next load."
context: |-
  What is wrong: core/lane/order.go:393 removes a lane by deleting <id>.md only.
  A lane whose file has another name (the id in its frontmatter differs from the file name) keeps its file after 'remove'. The lane is taken out of the order, but the file stays in .jaira/lanes/.
  Not checked yet: whether the left-over file brings the lane back on the next load or only leaves litter.
  Older than the web work: the bug hunt on 095710 (web settings and lane editor) found it 2026-12-21 and marked it pre-existing. The web lane editor, the TUI and the CLI all call this same code, so one fix covers all three.
  Fix direction: find the file that holds the lane (lane.Load knows the path) and delete that file, not <id>.md.
definition-of-done: "remove deletes the file that actually holds the lane, also when it is not named <id>.md; test in core/lane"
tags:
  - cli
  - tui
blocked-by: []
related: []
follows: 01MA7ACNACBM7N415J29095710
commits: []
created-at: 2026-12-21T20:47:12Z
updated-at: 2026-12-22T10:09:37Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-1151139
claimed-at: 2026-12-22T10:07:18Z
outcome-what: "lane.Remove deletes the file whose id is the lane, not <id>.md. Two files with the same id are refused, both named. 'jaira lanes remove' exits with the validation code for that."
outcome-why: "A lane in a differently named file came back on the next load, and a <id>.md holding another lane was deleted."
outcome-resolves: "Tests cover another file name, two files with one id and an <id>.md holding another lane. Each failed on the old code. The full test run is still to tick."
review-summary: none
review-gaps: "none left. Commit d978406f answers all four findings: the web lane editor answers 409 through the existing condition, with a test; hasID and writeFile are gone from core/lane/remove_test.go; the comment on Remove is wrapped again. Left alone: laneFiles reads lane files in a loop like readLaneDir, but readLaneDir drops the second file with the same id, which is the one Remove has to see."
round: 3
back-from: testing
back-by: lane
back-count: 1
test-verdict: "fail: in a folder like x[1], 'lanes remove' deletes the lane file of the folder x1 and keeps its own (DoD 6 not met)"
hunt-verdict: "fail: bughunt done at 30ff8d05, 1 change (blocker: core/lane/order.go:383 searches with the folder path as a pattern), 0 pre-existing"
---

# lane remove leaves a lane file not named <id>.md

## Definition of Done

- [x] remove deletes the file that actually holds the lane, also when it is not named <id>.md; test in core/lane
  proof: core/lane/remove_test.go TestRemoveDeletesTheFileThatHoldsTheLane/other_file_name
- [x] after remove, the lane does not appear in 'jaira lanes' or on the board; test
  proof: internal/cli/lanes_test.go TestLanesRemoveDropsALaneHeldByAnotherFileName; remove_test.go loads the board again
- [x] go test ./... -race green; release note line in core/release/notes/<ID>.md if the behaviour visible to users changes
  proof: head 31e3fd61: go vet ./... and go test -race ./... ok, except core/role TestReapTearsDownWhatTheSetupBuilt/hangs timed out under load and passed 3 of 3 alone; core/release/notes/KPGDZK.md
- [x] two files with the same lane id: remove is refused, both files are named, nothing is deleted and the order file is unchanged; test
  proof: remove_test.go TestRemoveDeletesTheFileThatHoldsTheLane/two_files,_one_id
- [x] a file named <id>.md that holds another lane is never deleted, and that other lane is still on the board afterwards; test
  proof: remove_test.go TestRemoveDeletesTheFileThatHoldsTheLane/id.md_holds_another_lane
- [x] acceptance rule: refusing a remove is better than deleting a file that holds something else
  proof: core/lane/order.go Remove refuses two files before writing, and laneFiles lists only its own folder: remove_test.go TestRemoveReadsItsOwnFolderWhateverItsNameIs
- [x] The web lane editor answers 409, with the files named, when two files hold the lane to remove; test
  proof: internal/cli/web_config_test.go TestWebLaneRemoveRefusesALaneHeldByTwoFiles

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/lane test, seen failing first: three boards - the lane's file renamed to my.md; a second file with the same id; my.md holding review while review.md holds human. After Remove, load the board again and look at the lanes and the files
- [x] core/lane/order.go, Remove: read the *.md files of ProjectLanesDir(root) again and collect those whose parsed id is the wanted one. Do this at remove time and not from Lane.Source: Source may be old when the terminal board stood open, and it names only the first of two files. An unreadable or unparsable file does not count as a match
- [x] one match: delete exactly that file, then take the id out of the order as today. No match, the file is already gone: only clean the order, as today. Two or more: refuse before anything is written, name the files and say to keep one
- [x] return the path that was deleted; 'jaira lanes remove --json' prints it. With no match return the lane's Source
- [x] internal/cli/lanes.go: give the two-files refusal the validation exit code. Its text must not contain 'cannot be removed', which the command and the web read as 'tickets sit in it'. The terminal board and the web show the text as it is; web_config.go is not touched
- [x] one CLI test: after 'jaira lanes remove' of a lane in a differently named file, 'jaira lanes' no longer lists it
- [x] release note core/release/notes/KPGDZK.md, one line; gofmt, vet, go test -race ./core/lane/, then ./internal/tui/ and ./internal/cli/; commit code, note and ticket file together

## Progress
- **2026-12-22 09:10 · Kinan** — Answer to the open question: yes, the lane comes back. Tried with a throwaway test on Load, Remove, Load (test deleted again):
review.md renamed to my.md: Remove reports success with the path review.md, my.md stays, review is on the board again.
A second file a-copy.md with the id review: review.md is deleted, review comes back from a-copy.md.
my.md holds review and review.md holds human: Remove review deletes review.md. The human lane is gone and review is still there. That is data loss: lane files are per person and mostly not in git.
Why two files are refused and not both deleted: Load already warns about the second file and ignores it, so it may be a copy somebody kept on purpose.
Checked and fine: Export refuses to overwrite an existing <id>.md, and refresh and the editors use Lane.Source.
Not a defect: removing the very last lane sets the board up again with the default lanes on the next load. Load documents that.
Edges: a symlink is only unlinked, not followed. Named boards (.jaira/boards) are not reached by Remove, as today.
- **2026-12-22 09:23 · Kinan** — Checked: a second file or an order write failing halfway leaves at worst the file gone and the order line kept, which Load ignores; unreadable files hold no lane, as in Load; two writers unchanged from before. Full go test -race (item 3) is ticked only after the run over the head.
- **2026-12-22 09:48 · Kinan** — critique: nothing to change in this diff. Left open: when two files hold the lane, the web board's remove answers with status 500 instead of 409, because RemoveLane in internal/cli/web_config.go:305 knows only the refusal for a lane that holds tickets. The text naming both files is still sent. That file is off limits on this branch, so it is reported and not sent back.
- **2026-12-22 09:50 · Kinan** — Decision by the teamlead, 2026-12-22: internal/cli/web_config.go may be changed for this ticket. When two files hold the lane, the web lane editor must answer 409 with the text that names the files, not 500: RemoveLane also checks errors.Is(err, lane.ErrManyLaneFiles). One test.
- **2026-12-22 09:50 · Kinan** — optimize: sent back. 1. Open item: the web lane editor must answer 409 with both files named when two files hold the lane. In internal/cli/web_config.go, RemoveLane, add errors.Is(err, lane.ErrManyLaneFiles) to the condition that already wraps web.ErrConflict, not a second block. One test.
2. core/lane/remove_test.go: delete hasID. Every case in the table holds a human lane, so its check is always true; test only that human is still on the board.
3. core/lane/remove_test.go: delete writeFile and use writeLane from lane_test.go in the same package; it also creates the lane directory. Write the order file with SaveOrder or writeLane.
4. core/lane/order.go, comment on Remove: re-wrap the line that grew too long.
Left alone: laneFiles reads lane files in a loop like readLaneDir, but readLaneDir drops the second file with the same id, which is the one Remove has to see.
- **2026-12-22 09:58 · Kinan** — bughunt: change: blocker: core/lane/order.go:383 - Removing a lane can delete the lane file of a different project and leave its own file in place. The folder path is used as a search pattern, so characters like [ ] * ? in a folder name change which folder is searched. Example: projects in folders x1 and x[1] side by side; 'jaira lanes remove blocked' inside x[1] deletes x1/.jaira/lanes/blocked.md and reports success. Before this branch the file was addressed by its exact path. It needs two folders with such names, so it is rare. Ran it with the built binary in a fresh temporary folder: exit 0, x1 lost blocked.md, x[1] kept it. The same pattern search is older at core/lane/lane.go:570 and :751, where it makes x[1] show the lanes of x1.
- **2026-12-22 09:58 · Kinan** — hunt report: 1 finding, brought in by this branch, noted above | read whole: core/lane/order.go; lane.go, boards.go, web_config.go, lanes.go and the terminal lane screen read only around the lane loading and removal paths | not checked: those files were not read whole
- **2026-12-22 09:58 · Kinan** — bughunt: done at 30ff8d05 - 1 finding (1 change, 0 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked; files: core/lane/order.go
- **2026-12-22 10:06 · Kinan** — testing: class: the lane folder path is used as a search pattern, so [ ] * ? in a folder name change which folder is searched; example: folders x1 and x[1] side by side, 'jaira lanes remove blocked' inside x[1] exits 0, deletes x1/.jaira/lanes/blocked.md and keeps its own; fix: in laneFiles list the folder itself (os.ReadDir, keep names ending .md) instead of filepath.Glob, with a test over folder names holding [ ] * ?. The same pattern search in core/lane/lane.go is older and filed as 6ZAR07. The rest of the check passed: full suite green, another file name, two files with one id (exit 3, nothing changed) and two parallel removes work.
