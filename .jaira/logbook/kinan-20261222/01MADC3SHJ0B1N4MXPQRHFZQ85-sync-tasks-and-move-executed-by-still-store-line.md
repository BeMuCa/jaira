---
id: 01MADC3SHJ0B1N4MXPQRHFZQ85
title: sync-tasks and move --executed-by still store line breaks that split a row in jaira list
status: done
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
commits:
  - 31e3fd6186969d66beaa84aedfaec2a87c44f503
  - 7512597a170a1370736b7916988bb3f5884f947b
  - a61456ca6d5f30c7646c8982bfcb1355aa25eaf8
  - 0536ad042839920c1a59ce0832c2dd915c7be292
created-at: 2026-12-21T22:38:48Z
updated-at: 2026-12-22T14:25:15Z
updated-by: Kinan
claimed-by: DZQ75T-238051
claimed-at: 2026-12-22T09:49:39Z
outcome-what: "sync-tasks, move's executed-by and commits, dod --option, claim --session and checkpoint --focus, --why, --model and --session now store one line."
outcome-why: "A line break split one row in two, and in dod --option it added a second item that was already ticked."
outcome-resolves: "Tests with LF, CRLF, a lone CR, a trailing break and control characters; the checkpoint case covers focus, why, model and session and failed before the change."
review-summary: "Texts that are shown as one row are now stored as one line by the commands that skipped that rule: the title and owner 'jaira sync-tasks' writes, 'move --executed-by' and the commits given to a move, the option name of 'jaira dod --option', the session name of 'claim', and all four texts of 'checkpoint'. A line break becomes a space. This also stops an option name from adding a second, already ticked item. For synced tasks, forbidden control characters are removed instead of refused, so one bad task cannot stop the whole sync, and the cleaned title is what the next sync compares, so it reports no change. The other commands refuse such characters before they write anything. Each case was run with the built program."
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: a name in the JAIRA_USER variable that holds a line break is still stored as it is in assignee, creator and updated-by (tried: "A, line break, B"); the ticket's notes leave it out on purpose, because it is the name of who is acting and not a text given to a command
  note: elsewhere: internal/cli/sync.go:185 and core/edit/stage.go:21 - long texts keep control characters; older, filed as SXM5B8
  note: elsewhere: internal/cli/sync.go - two syncs at the same moment create a task twice; older, filed as GWWYJT
test-verdict: "pass: Head 30ff8d05: build, gofmt, go vet, go test -race of all packages, npm test 468/468, e2e Chromium and Firefox 77/77 pass; check-ticket-commits is red on 6e724f62 only. DoD 1-7 verified. Tried with the built binary: line breaks in sync-tasks, move --executed-by, dod --option, claim and checkpoint are stored as one line; a control character in --focus or --executed-by exits 2 and writes nothing; broken JSON exits 2. 'dod --option' ticks its one item by design and leaves it unticked with --todo. Two parallel dod --option both land; two parallel sync-tasks make a duplicate, older than this branch (GWWYJT)."
hunt-verdict: "pass: bughunt done at 30ff8d05, 0 change, 1 pre-existing (filed as SXM5B8); the duplicate from parallel sync-tasks is GWWYJT"
review-verdict: "accept: all seven criteria hold; every writer in the list was run or read and stores one line"
review-round: 2
review-check: |-
  Use a bash shell and a scratch board (git init, jaira init).
  1. Run: echo '{"tasks":[{"id":"1","subject":"one\ntwo","description":"d"}]}' | jaira sync-tasks
  2. Run: jaira list - the title is "one two" on one row.
  3. Run: echo '{"tasks":[{"id":"1","subject":"one\ntwo","description":"other"}]}' | jaira sync-tasks - you should see "0 created, 0 updated".
  4. Run: jaira dod <handle> --option $'x\n- [x] forged' - one new item appears, "x - [x] forged", not two.
  5. Run: jaira checkpoint --focus $'a\nb' --why $'c\nd' --model $'e\nf'
  6. Run: jaira sessions - "a b" is on one row and "c d" on the next. Run: jaira - the session takes one row at the top.
review-verdict-gaps: |-
  note: limit: a name in the JAIRA_USER variable that holds a line break is still stored as it is in assignee, creator and updated-by (tried: "A, line break, B"); the ticket's notes leave it out on purpose, because it is the name of who is acting and not a text given to a command
  note: elsewhere: internal/cli/sync.go:185 and core/edit/stage.go:21 - long texts keep control characters; older, filed as SXM5B8
  note: elsewhere: internal/cli/sync.go - two syncs at the same moment create a task twice; older, filed as GWWYJT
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
- **2026-12-22 09:58 · Kinan** — bughunt: pre-existing: internal/cli/sync.go:176 - Longer texts from some commands are stored with control characters that 'jaira set' refuses, and are later printed to the terminal as they are. Places: the task description that sync-tasks writes as the goal (also line 355), and --question, --reason, --what, --why and --resolves on 'move' (core/edit/stage.go:21). Example: a description holding an escape code and a zero byte was stored and shown by 'jaira show'; 'move --question' with an escape code exit 0, the same text with 'set' exit 2. Ran both with the built binary.
- **2026-12-22 09:58 · Kinan** — hunt report: 1 finding, older than this branch, noted above; no defect found that the branch brought in | read whole: internal/cli/sync.go, internal/cli/session.go, internal/cli/claim.go; flow.go and checklist.go read around the changed commands | not checked: flow.go and checklist.go were not read whole
- **2026-12-22 09:58 · Kinan** — bughunt: done at 30ff8d05 - 1 finding (0 change, 1 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: internal/cli/sync.go internal/cli/session.go internal/cli/claim.go
- **2026-12-22 09:59 · Kinan** — Line correction for the hunt note above: the goal written by sync-tasks is at internal/cli/sync.go:185 and :359 (not 176 and 355).
- **2026-12-22 09:59 · Kinan** — bughunt: done at 30ff8d05 - 1 finding (0 change, 1 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: internal/cli/sync.go internal/cli/session.go internal/cli/claim.go
- **2026-12-22 10:25 · Kinan** — testing: checks rerun on 26ee752b and green (build, gofmt, vet, race tests, npm test, e2e in both browsers, dist rebuild; check-ticket-commits red on 6e724f62 only). This ticket's code did not change since 30ff8d05.
- **2026-12-22 10:29 · Kinan** — review: done at 26ee752b
- **2026-12-22 11:01 · Kinan** — testing: checks rerun on 84e39066 and green (build, gofmt, vet, race tests, npm test, e2e in both browsers; check-ticket-commits red on 6e724f62 only).
- **2026-12-22 11:02 · Kinan** — report: fixed, reviewed and accepted on feat/2x6dmr, head 84e39066 | signoff, context unknown | open: nothing for this ticket; Kinan accepts it with the whole umbrella
- **2026-12-22 14:25 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
