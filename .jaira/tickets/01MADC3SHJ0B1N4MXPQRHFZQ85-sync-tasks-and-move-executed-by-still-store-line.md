---
id: 01MADC3SHJ0B1N4MXPQRHFZQ85
title: sync-tasks and move --executed-by still store line breaks that split a row in jaira list
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: No jaira command can store a line break in a field that is shown as one row.
context: |-
  A ticket title with a line break splits its row in 'jaira list', so one ticket reads as two.
  7VBM68 stopped this for 'jaira set', 'jaira create', the terminal board and the web: the rule is edit.CleanLine in core/edit, which turns a line break into a space.
  Two older CLI writers bypass core/edit and still store the break:
  - 'jaira sync-tasks' writes the task subject as the title (internal/cli/sync.go:178 for a new ticket, :341 for a changed one)
  - 'jaira move --executed-by' (internal/cli/flow.go:163)
  The new-ticket case and the move case were reproduced on a throwaway board on 2026-12-21; :341 was only read.
  Suggested fix: call edit.CleanLine at the three places. It needs 7VBM68 merged first.
definition-of-done: "A task subject with a line break becomes a one-line title, for a new and for a changed ticket, with a test each"
tags:
  - cli
blocked-by: []
related: []
follows: 01MA7AC5ZATBSKW5YFWB7VBM68
commits: []
created-at: 2026-12-21T22:38:48Z
updated-at: 2026-12-22T09:50:49Z
updated-by: Kinan
claimed-by: DZQ75T-238051
claimed-at: 2026-12-22T09:49:39Z
outcome-what: "sync-tasks, move's executed-by and commits, dod --option, claim --session and checkpoint --focus, --why, --model and --session now store one line."
outcome-why: "A line break split one row in two, and in dod --option it added a second item that was already ticked."
outcome-resolves: "Tests with LF, CRLF, a lone CR, a trailing break and control characters; the checkpoint case covers focus, why, model and session and failed before the change."
review-summary: "internal/cli/session.go:67 stores 'checkpoint --model' without cleaning it, and the note with the list of writers does not name it, so definition-of-done item 3 is not met. The terminal board puts the model, and the text of --why, in the session's one row (internal/tui/view.go:415-419), and a line break in either splits that row. Clean both with edit.CleanLine next to session and focus."
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# sync-tasks and move --executed-by still store line breaks that split a row in jaira list

## Definition of Done

- [x] A task subject with a line break becomes a one-line title, for a new and for a changed ticket, with a test each
  proof: internal/cli/oneline_test.go TestSyncTasksStoresTitleAndOwnerAsOneLine
- [x] 'jaira move --executed-by' with a line break stores one line, with a test
  proof: oneline_test.go TestCommandsStoreOneLine/executed-by_flag and executed_by_from_lane_output
- [x] Any other CLI writer of a one-line field that bypasses core/edit is found and fixed or named in a note; release note added
  proof: note of 09:11 lists every writer; checkpoint --session added and fixed in session.go; core/release/notes/HFZQ85.md
- [x] 'jaira dod <id> --option' with a line break adds one unticked item and cannot add a second, ticked one; test
  proof: oneline_test.go TestDodOptionNameIsOneLine
- [x] commits, the session id of 'jaira claim --session', the owner of a synced task and 'jaira checkpoint --focus' are stored as one line; one table test or one test each
  proof: oneline_test.go TestCommandsStoreOneLine and TestSyncTasksStoresTitleAndOwnerAsOneLine
- [x] a second 'jaira sync-tasks' with the same broken subject and a changed description reports 0 updated: the stored one-line title counts as the same title; test
  proof: TestSyncTasksStoresTitleAndOwnerAsOneLine: second run reports 0 updated
- [x] acceptance rule: a synced task is never dropped and never stops the sync because of a control character in its subject; the character is removed
  proof: TestSyncTasksStoresTitleAndOwnerAsOneLine/control_character; TestSyncTasksSkipsASubjectOfControlCharacters

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] failing tests first, in internal/cli: sync-tasks with a line break in the subject for a new and for a changed task (LF, CRLF, a lone CR, a break at the end only); move --executed-by and executed_by from --from-lane; dod --option
- [x] internal/cli/sync.go: one small helper gives a task's title and owner as they are stored: edit.StripControl, then edit.CleanLine. Use it where a new ticket is made and in update, there also for the comparison with the stored title. A subject that is empty after this is skipped like an empty one. taskHash and the digest keep using the text as it came, so existing task maps still match
- [x] internal/cli/flow.go, move: clean executedBy and each entry of commits with edit.CleanLine before staged is built, after the --from-lane values are read. A refused text then stops the move, and --dry-run, before anything is written
- [x] internal/cli/checklist.go, setOption: clean the name with edit.CleanLine before it is compared with the options that exist, so a second call finds the item the first one made
- [x] internal/cli/claim.go: clean the value of --session once, before claim and --release both use it. internal/cli/session.go: clean --focus, which 'jaira sessions' prints in a row
- [x] go once more over the list of writers in the note on this ticket and correct it if one was missed
- [x] release note core/release/notes/HFZQ85.md, one line; gofmt, vet, go test -race ./internal/cli/; commit code, note and ticket file together

## Progress
- **2026-12-22 09:11 · Kinan** — All writers in internal/cli, without web_*.go. 7VBM68 is in this branch, edit.CleanLine is there.
To fix here:
sync.go new ticket and update: title. sync.go new ticket: assignee from the task's owner.
flow.go move: executed-by, from the flag and from --from-lane. commits from --from-lane can hold a line break too; 'jaira show' prints them in one row.
checklist.go dod --option: run on 2026-12-22, the name 'x, line break, - [x] forged' added a second item that is already ticked. This is the worst of them.
claim.go --session: the default is cleaned, a typed value is not. session.go --focus: it splits its row in 'jaira sessions'.
Fine, with the reason:
create, set, dod --add, --text: go through core/edit and are folded there. note, --proof, goal, context, question, reason, outcome, session --why: prose, may have several lines.
sync.go goal: prose. sync.go blocked-by: ids of existing tickets only. sync.go source-task-id: never shown in a row.
flow.go assignee: the name of the person acting, from git or JAIRA_USER, not a text given to the command; the same holds for creator and updated-by.
release.go: writes an empty assignee. mergedriver.go: puts back a value that another clone already stored.
reject --why: folded in core/edit. tags: only letters, digits and dashes survive. epic title and description, milestone goal: folded in their own packages. milestone and epic names: kebab form. people names: a line break is refused.
Why StripControl for a synced task: CleanLine refuses a control character. A refusal in the middle of a list would stop the sync before the task map is saved, and the next run would create the first tickets again.
- **2026-12-22 09:45 · Kinan** — Added to the list of writers: 'checkpoint --session' is printed in the same row as the focus by 'jaira sessions', so it is cleaned too. Task descriptions stay as they came: the goal is prose.
- **2026-12-22 09:48 · Kinan** — critique: 'jaira checkpoint --model' was missed. internal/cli/session.go:67 stores 'checkpoint --model' without cleaning it, and the note with the list of writers does not name it, so definition-of-done item 3 is not met. The terminal board puts the model, and the text of --why, in the session's one row (internal/tui/view.go:415-419), and a line break in either splits that row. Clean both with edit.CleanLine next to session and focus. Tried on 2026-12-22 with a throwaway test: a model of 'opus, line break, BROKEN' puts BROKEN on a row of its own on the board, and so does --why. The earlier note let --why stand as text of several lines; that does not hold, because the board shows it in the same row as the focus. To do: add model and why to the cleaning in internal/cli/session.go, extend the checkpoint case in internal/cli/oneline_test.go to both, correct the list of writers in a note, and name 'checkpoint --model' and '--why' in the line of core/release/notes/HFZQ85.md. Everything else in this diff stands.
- **2026-12-22 09:50 · Kinan** — Writers list corrected: 'checkpoint --why' and 'checkpoint --model' are one-row fields and are now cleaned in internal/cli/session.go; the earlier line that let 'session --why' stand as several lines was wrong, because the board shows it in the focus row. Swept again: the other parts of a session row are the id and focus (cleaned), the host name read from the system and the ticket handle.
