---
id: 01MATF6DRXBBS48Z22BC58SY0H
title: "Web board: edit fields, checklist, notes and tags of a ticket that is only on its ref, and archive or delete it"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: "The ticket panel is fully editable for a ticket without a file in this checkout, and no text sends the person to 'jaira pull'."
context: |-
  On the web board a ticket whose file is not in the served checkout is read only: the panel tells the person to run 'jaira pull'. Kinan does not want to use a terminal and decided on 2026-12-27 that every action the panel offers for a normal ticket must work there too.
  6WAKAA does the decisions (Accept, Give back, answer) and builds the shared way to write such a ticket. This ticket uses that way for more actions; it does not invent a second one.
  Which place allows which action is in core/web/ui/src/features/edit-ticket/model/places.json; TestWebPlacesTableMatchesTheAPI holds it against the server.
definition-of-done: "Title, goal, context and the other fields, checklist items, notes and tags can be edited on a ref-only ticket"
tags:
  - web
blocked-by:
  - 01MATF134C8BDF9YPMRZ6WAKAA
related: []
follows: 01MATF134C8BDF9YPMRZ6WAKAA
commits:
  - 179138ac3c30f374c4cd730727cfbcf6f9d55d1e
  - b3d4fef39a3df08d132be784ee4b5ca8f4c79db2
  - 5492b97b925862055c318e07af796cb8c4fc68c2
  - a9ca3401414735f4d29f990dcc70c7cc183816e3
  - c0eb651c290f3236b9198b15fc8ddf568e27667f
  - 4814ac3dd9b42a5fdf11e3bc88fa9ff64c841f80
  - ae9b929837e116245bd61c2ca7f6977502a21c67
  - e2fa348a797921a5547a31fbcff9e1f38c90c91c
  - aaf4ec02f4035224207760993936ec1bf9258614
  - 14ac4d97575502a92e7b337545eead6857d36ba2
  - bb19d69513c486a34bdb9c9970838bb1ade3eafa
  - 16de8a20446615d9a2b29baae0b2d553bff6f691
created-at: 2026-12-27T00:42:47Z
updated-at: 2026-12-28T02:39:48Z
updated-by: Kinan
claimed-by: DZQ75T-3566948
claimed-at: 2026-12-28T02:34:21Z
outcome-what: "The web board edits fields, checklist, notes and tags of a ticket with no current file here, and archives, files away and deletes it, all on its ref. No answer of the page sends the person to jaira pull. Archive, File away and Delete need the version shown. A refusal for missing commits on such a card now also names Move anyway, for work committed without the handle."
outcome-why: "A ticket that is only on its ref was read only in the web board."
outcome-resolves: "All 15 DoD items as proven before. Critique round 3: the one finding fixed; a real forced move without commits lands on ref and behind and records none. Checked: error path (refusal and override through real requests), unusual input (card only on ref, old file with unsent edit untouched). Concurrency and permissions: no change, text only."
review-summary: "none"
round: 4
back-from: critique
back-by: lane
back-count: 1
review-gaps: "Round 1: Removed: edit.Patch, ItemEdit.IfVersion and three unused parts of edit.Assign (ifVersion, nil was, two results), all without a caller since the page writes through edit.Write. Folded: the fetch preamble and the refused-push block of Remove and Rewrite (fetchUnqueued, pushRefused), the 'still referenced' refusal of Delete and DeleteAnywhere (unreferenced), the symlink removal of Store.Delete and dropOld (ticket.RemoveFile), test helpers in web_ref_file_test.go and web_ref_edit_test.go. DropCopy asks git before it fetches, so Undo of a committed copy needs no network. Comment of TestWebRestoreAfterArchive moved back to it. Left: Reject's own preamble (one plain fetch, other results), the .jaira search in FileCopy (the logbook can lie in another worktree than Store.Root), the double lane check in Set, Checklist, AddItems and Tag (keeps which refusal comes first), both rejection checks before an Undo, the equal rows in places.json. Round 2: After the merges 9ebb6283f and e23245699 and ca908edb9: removed TestWebRefusalPullStepsWork (no refusal names a pull). Kept its refusal half as TestPlainPullOfSomebodyElsesTicketIsRefused in handover_test.go: core/refsync tests the rule, but no other test ran the command. Nothing else to remove in the three hand edits; no check, copy or re-read touched."
---

# Web board: edit fields, checklist, notes and tags of a ticket that is only on its ref, and archive or delete it

## Definition of Done

- [x] Title, goal, context and the other fields, checklist items, notes and tags can be edited on a ref-only ticket
  proof: internal/cli/web_ref_edit_test.go TestWebEditsATicketWithoutACurrentFile; e2e 'fields, checklist and tags of a ticket on its ref|behind are edited in the panel'
- [x] Archive and delete work on a ref-only ticket, with the same confirmation as for one with a file
  proof: web_ref_file_test.go TestWebFilesATicketWithoutACurrentFile, TestWebDeletesATicketWithoutACurrentFile; e2e 'archive, Undo, file away and delete a ticket on its ref'
- [x] The same works for a ticket whose file here is older than its ref, and no unsent change in that file is lost
  proof: same tests, place behind; core/refsync/remove_test.go TestFileCopyKeepsTheOldFileAside and TestRemoveTakesTheRefThatWasRead
- [x] No ticket file is left in the served checkout, and the assignee changes only when the person edits it
  proof: TestWebEditsATicketWithoutACurrentFile checks the file here and assignee/assigned_by after every write; e2e held() unchanged
- [x] Remote not reachable, or changed by somebody else meanwhile: the page says so, writes nothing and keeps the typed text
  proof: TestWebEditThatCannotBeWrittenWritesNothing, TestWebFilingHalfFailures; e2e 'survives an unreachable remote' and 'a teammate writes a ticket ... while it is edited'
- [x] The panel and the card no longer call such a ticket read only or name 'jaira pull'
  proof: core/web/ui/src entities/ticket/model/behind.ts, features/edit-ticket/model/places.ts, wording.test.ts; TestWebNoAnswerNamesJairaPull
- [x] Go tests, an e2e test, release note and design spec cover it
  proof: web_ref_edit_test.go, web_ref_file_test.go, move.e2e.ts, core/release/notes/58SY0H.md, docs/superpowers/specs/2026-12-19-web-board-design.md
- [x] File away works on such a ticket too, as the panel offers it for one with a file: only from the last lane and with no open after-done step
  proof: TestWebFilesATicketWithoutACurrentFile 'file away/not in the last lane' and 'open after-done step'; core/edit/file.go fileableIn
- [x] After Archive or File away the only new file is the filed copy in .jaira/archive or .jaira/logbook, as for a ticket with a file; .jaira/tickets has none, and Undo leaves none there either
  proof: TestWebFilesATicketWithoutACurrentFile, TestWebRestoreAfterArchive; e2e 'archive, Undo, file away and delete'
- [x] Archive, File away and Delete write only on the version the person was shown: a ticket that changed since, also one not fetched yet, is refused with 409, nothing is filed and the ref still stands
  proof: TestWebFilingAndDeletingNameTheVersion (none, old, teammate wrote without a fetch, current)
- [x] Delete keeps the last text of the ref, and of an old file here, in a copy outside the repository; Archive and File away keep the old file the same way. The release note names the folder
  proof: TestRemoveTakesTheRefThatWasRead, TestFileCopyKeepsTheOldFileAside, TestWebDeletesATicketWithoutACurrentFile; release note names ~/.jaira/state/<tree>/replaced/
- [x] Half failures, one table test: offline, push denied, lost race, ref gone, name taken in the archive, copy not writable; no ref is lost, no text is lost, the page says what happened
  proof: TestWebFilingHalfFailures (offline, push denied, lost race, ref gone, name taken, copy not writable)
- [x] Input classes on a ref as on a file, one table test: empty value, CRLF, NUL refused, umlauts and quotes, very long, two items with the same text, a new title (the old file keeps its name)
  proof: TestWebInputsOnARefAsOnAFile
- [x] Permissions: through --allow-host every one of these writes answers 403; a ticket of a colleague can be edited and filed as one with a file can, and stays theirs
  proof: TestWebFilingAndDeletingNameTheVersion 'through the allowed host' (403 each); colleague grace stays assignee in TestWebFilesATicketWithoutACurrentFile and TestWebEditsATicketWithoutACurrentFile
- [x] acceptance rule: refusing a write the person has to repeat is better than writing, filing or deleting a text they did not see
  proof: TestWebFilingAndDeletingNameTheVersion and TestWebEditThatCannotBeWrittenWritesNothing: refused writes leave ref and files

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] merge check: feat/2yexwv and feat/7bhxan are in this branch; take noted(), readTicket and pageErr/pageWords (internal/cli/web_words.go) as they are there, write no second one
- [x] core/edit: split the change function out of Patch, Checklist, AddItems and Tag (as NoteChange); the lane check (Writable) runs inside each change, on the ticket that is written. The old functions keep their order, messages and signatures, so the CLI and the terminal board stay as they are. Test: core/edit TestTheChangesRefuseInsideTheWrite (unknown lane, item gone, stale version); existing core/edit and internal/cli tests unchanged
- [x] internal/cli/web_write.go: PatchTicket and SetItem go through edit.Write with the version of the request as ifVersion; AddItems and SetTags through noted(). Each answer is the ticket that write left, never a later read. The tag list .jaira/tags is written only after the ref took the tag. Test: TestWebEditsATicketWithoutACurrentFile (ref, behind, file x title, goal, context, body, tier, question, mode, waiting_on, item state/text/proof, new item in dod/plan/after-done, tag on/off; ref written, untouched(), assignee and assigned-by kept, same result as on a file), TestWebAnswerOfARefWriteIsThatWrite (a teammate writes before the answer)
- [x] the same writes refused: TestWebEditThatCannotBeWrittenWritesNothing (offline, push denied, lost race, other version, ref gone, rejected, queued write x field, item, new item, tag; ref unmoved, file unchanged, no line in .jaira/tags). TestWebRefusesARefOnlyAndAStaleTicket turns into the 200 cases
- [x] core/refsync: Remove(id, check): refuse a queued write, fetch, under the ticket lock ask oldFile, read through readTicket, ask check of that ticket, keep its text in <state dir>/replaced/, delete the ref under the lease of what was read, then keep and remove an old file here. A refused push removes nothing. restore() and this share one function that keeps a file aside. Test: core/refsync remove_test.go TestRemoveTakesTheRefThatWasRead (ref, behind with a hand edit; changed after the fetch, denied, offline, ref gone, other ticket on the ref, current file, queued write; kept copies byte for byte)
- [x] core/refsync: FileCopy(t, dir): write the bytes the ref just took as a new file into .jaira/archive or the logbook folder (InBoard, never over an existing file), then keep an old file aside and remove it from tickets/. Test: core/refsync TestFileCopyKeepsTheOldFileAside (ref, behind with a hand edit or a write that lost its race, name taken, symlinked folder)
- [x] core/edit/file.go: ArchiveAnywhere and LogbookAnywhere for the page: current file = Archive and Logbook as today; else check that the name is free, edit.Write (version, commits from inOwnTree, for File away also last lane and after-done, the check Logbook already has), then FileCopy. If only the copy fails, the ticket stays on the board and the message says so. DeleteAnywhere: same handle and "still referenced" checks as Delete, asked after the fetch, then Remove. Test: internal/cli TestWebFilesATicketWithoutACurrentFile and TestWebDeletesATicketWithoutACurrentFile (ref, behind x lands, wrong handle, referenced by a ticket that came with the fetch, not in the last lane, open after-done step; another clone still shows an archived card and no longer a deleted one)
- [x] version for these three: POST archive and logbook take an optional body {version, from}, DELETE takes version. Without a current file it is required (unread(), 409); given on a current file it is checked too. Test: TestWebFilingAndDeletingNameTheVersion (none, old, teammate wrote but not fetched, current; ref unmoved on each refusal; through --allow-host 403)
- [x] internal/cli/web_write.go Restore: a filed copy that says what the ref says or said (Repo.Had) and was never a file of this checkout (Box.Held) is removed instead of moved to tickets/, so Undo of an Archive leaves no ticket file; a rejected ticket and every other one is moved as today. Test: TestWebRestoreAfterArchive (ref-only: no file, card back; behind: no file, card back, old file kept aside; pulled ticket: file back; ref gone meanwhile: file back; CRLF copy)
- [x] web page: places.json rows ref and behind get what board has; whereOf asks for the unknown lane before ref and behind. Test: TestWebPlacesTableMatchesTheAPI with the unknown lane on a ref as one more placement, places.test.ts
- [x] web page: drafts.ts no longer refuses a behind ticket; api/write.ts loses EDITS and its extra read (new items and tags take noted from the answer); actions.svelte.ts sends archive, logbook and delete through decide() with the version seen at the click or when the dialog opened, a 409 reads the ticket again. Test: drafts.test.ts (a behind ticket saves; refusal, no answer and a teammate write of the same and of another field keep the text), seen.test.ts
- [x] texts: replace each place of the note "every text that names jaira pull". places.ts says where a change goes instead of "read only"; card.ts and behind.ts follow; web_late.go; pageErr on all ticket writes, claim and the kept list of File away; pageWords loses onRef, the page can tick there now. Test: TestWebNoAnswerNamesJairaPull (every write x stale, on a ref, left behind, queued, rejected, not queued), TestWebNotQueuedAdvice... follows the new words without a pull, card.test.ts, and a test that no string in core/web/ui/src names it
- [x] e2e in core/web/ui/e2e/move.e2e.ts on decidingBoard, ref and behind: edit goal, context, one item, a proof, a new item and a tag; archive and Undo; file away; delete with the handle typed. A teammate writes meanwhile: other field lands, same field shows both texts, delete is refused, the typed handle stays and the panel shows the new text. Remote moved away: the goal and the new item keep their text and land on the next press. held() is unchanged after every edit
- [x] core/release/notes/58SY0H.md: edit, archive, file away, delete without a pull; who still sees an archived card; where the kept copies lie; "- !" for the version that archive, logbook and DELETE need. Design spec: intro line of the writes, rows PATCH, dod, tags, archive, logbook, restore, DELETE, the badges, "What a decision names", Dialogs
- [x] npm run build and commit core/web/ui/dist; npm test, the e2e tests touched, Go tests of core/edit, core/refsync, core/web, internal/cli -run TestWeb and the CLI tests of set, dod, tag, archive, logbook, delete, restore, and .jaira/tests-always (Go in docker, first note of 6WAKAA)

## Progress
- **2026-12-27 16:38 · Kinan** — Kinan, 2026-12-27: goes into the web board pull request, together with 7BHXAN and 2YEXWV.
- **2026-12-27 16:42 · Kinan** — pre-process, Archive and File away on a ticket without a current file.
- Written: first the ref (commits added, version checked after the fetch, pushed under its lease), then the same bytes as a file in .jaira/archive or .jaira/logbook/<initials-date> of the served checkout. The ref stays.
- Others see: the card stays on every other board until that file is merged into a landing branch and the snapshot run takes the ref down. That is so for a ticket with a file today (RecordFiled in core/refsync says why). A person who never commits the file keeps the card on the boards of the others.
- Push refused or offline: nothing is written, not here either. Push taken and the copy fails: the ticket stays on the board, only its commit list is newer.
- Undo: Restore in the toast, the logbook page or the panel.
- Why not a mark on the ref that hides it everywhere: Store.List would have to read it, which changes the CLI and the terminal board, and older builds would still show the card. Reject does exactly that and is in the same menu.
- DoD 4 read together with DoD 2: "no ticket file" is about .jaira/tickets. An archive without a file in .jaira/archive does not exist. Added as an item of its own so that the person sees it at signoff.
- **2026-12-27 16:42 · Kinan** — pre-process, Delete on a ticket without a current file.
- Written: the ref is deleted on the remote and here, at once, only while it still is the version the person was shown. An old file here goes too, or the ticket would come back as a card.
- Others see: the card is gone after their next fetch. A checkout that has a file of it keeps the file, jaira fetch names it, and a later write there puts the ticket back; the same as after a delete of a ticket with a file.
- Push refused, offline or changed meanwhile: ref, file and typed handle stay. The dialog says why.
- Undo: none on the page, as for a file; the dialog still says "for good". A copy of the last text lies in ~/.jaira/state/<tree>/replaced/ (where jaira pull puts replaced files) and can be put into .jaira/tickets by hand. Kept because on a ref nobody has a second copy.
- Normal delete of a current file stays queued: when a teammate wrote it meanwhile the push loses and the ref stays (core/refsync/send.go).
- **2026-12-27 16:42 · Kinan** — pre-process, old file (behind), unsent changes and typed text.
- Edits: written on the ref, the old file stays byte for byte. Archive, File away, Delete: the old file leaves .jaira/tickets, always with a copy in replaced/. Left there it would make Restore refuse ("already on the board") and be committed beside the filed copy. If it held something the ref never had, the page names the copy (w.late.warn).
- A write still queued here: the file counts as current, an edit goes into it and is merged with the next send, as today. Archive, File away and Delete refuse when the ref moved past it (unseen()).
- Typed text: drafts.ts already keeps it on every error and compares the field after a 409, three tries. Another field changed by a teammate: saved. The same field: both texts are shown. Nothing new is needed there but dropping its refusal for behind.
- One fetch and one push per saved field under w.mu, so a slow remote slows every save. Known from 6WAKAA.
- **2026-12-27 16:42 · Kinan** — pre-process, every text that names jaira pull and can reach the page, and what it says instead:
1. entities/ticket/model/card.ts, badges Pull and Read-only: 7BHXAN renames them and drops the command; here only the title follows: changes go to the ref.
2. entities/ticket/model/behind.ts, shown by TicketCard.svelte (epic rows): 'The file in this checkout is older; this shows the newer ticket, and changes go there.'
3. features/edit-ticket/model/drafts.ts, error under a field: goes away, the save lands.
4. features/edit-ticket/model/places.ts, line under the title (no pull, but 'read only'): 'No file in this checkout: changes go to the ticket on its ref and are sent at once.' and for behind 'The file in this checkout is older and stays as it is; changes go to the newer ticket on its ref.'
5. core/refsync StaleError (three of its texts), core/ticket ErrStale and ErrOnRefOnly ('pull it first'), passed on by webErr for fields, items, tags, claim, archive, logbook, delete: pageErr of 2YEXWV, 'changed on the remote meanwhile; nothing was written - press again'. The core texts stay for the CLI.
6. The same StaleError in the kept list of File away for the whole lane (web_logbook.go): 'its file here is older than its ref; open it and press File away'.
7. core/edit/claim.go, claim of a rejected ticket: 'is rejected and off the board; nothing was written'.
8. internal/cli/web_late.go RecordFiled: 'Fix that, press Restore, then file it away or reject it again.' RecordDelete: 'Fix that, then delete it again; it is still on its ref.' Both steps have to be tried in the test, the pull was needed before.
Not on the page: core/link Whereabouts, jaira show, jaira fetch, the agent block.
- **2026-12-27 16:42 · Kinan** — pre-process, left out on purpose:
- File away for the whole lane still takes only tickets with a file here; a ref-only one goes by its own panel.
- Taking back a rejection that lies only on a ref: the page has no way, the logbook page says so. Edits on such a ticket are refused as already rejected.
- Archive, logbook, delete, set, dod and tag in the CLI and the terminal board: unchanged, they still ask for a pull.
- Restore of a filed copy whose ref is gone puts the file into .jaira/tickets, as today: it is the only copy.
- **2026-12-27 21:52 · Kinan** — Steps 1-12 done and committed. Left: e2e in move.e2e.ts (step 13), release note + design spec, npm run build + dist, final Go runs. edit.Claim's 'jaira pull' text is unreachable from the page (Write refuses a rejected ticket first), left as it is. web_words keeps pageAt.onRef only to drop the 'jaira set commits=' advice, which refuses on a ref-only ticket.
- **2026-12-27 23:29 · Kinan** — From coordinator: feat/7bhxan moved past efaf38aca (up to 7a8657d41, feat/2yexwv merged in). Do NOT merge yet, you will be told when final. After that merge: web_words.go refusal texts there still say 'jaira pull <id>' before editing a criterion, adding a checklist, ticking a plan step or choosing a step; this ticket makes checklists editable on such cards, so those texts must name the panel instead (Kinan wants no terminal when the page can do it). af6a03888 folded tests in web_ref_decide_test.go into table halfFailures: expect a conflict there. No shared signature changed. On this branch TestWebNoAnswerNamesJairaPull and core/web/ui wording.test.ts guard the wording; extend the former to those texts after the merge.
- **2026-12-28 00:10 · Kinan** — in-progress finished. Full e2e: 300/301, the one failure was a stale readonly assertion, fixed and rerun green (full file not run again after that fix). Departures from plan: PatchTicket lost its assignee special case; pageAt.onRef kept only to drop the commits hint; edit.Claim's rejected text unchanged (unreachable from the page). Not checked: tsc, Firefox e2e, a real phone, Windows/macOS, internal/cli tests outside TestWeb|Set|Dod|Tag|Archive|Logbook|Delete|Restore.
- **2026-12-28 00:20 · Kinan** — critique round 1, judged 16de8a204..179138ac3 as a whole. Found by reading; no test was run (the heavy queue was hours long). Each fix needs a test.
1. DATA LOSS, core/refsync/remove.go:205 DropCopy (Restore). When the fetch fails it trusts the local ref and deletes the filed copy. Case: archive a ref-only ticket, a teammate deletes it or the snapshot run takes its ref down, then press Restore offline. The copy is removed, the next fetch prunes the local ref, and the ticket is nowhere. Fix: on any fetch error return false, nil, so the copy is moved to tickets/ as before this ticket. That also repairs a second fault: a fetch error that is not "offline" (for example a repository that was not found) now blocks Restore of every filed ticket, which needed no network before. Undo while offline then leaves a ticket file; say so in the release note.
2. DATA LOSS, core/refsync/remove.go:223 DropCopy. It also deletes a copy that git tracks. Case: archive a ref-only ticket, commit the copy as the release note says, merge it, then press Restore before the next snapshot run (up to 3 days). core/snapshot reap finds the ID in the landing branch's history (gitref.Landed) and deletes the ref. The restored card disappears for everybody and no file is left. A teammate's filed copy that came with a merge behaves the same. Fix: drop only a copy git does not track (git ls-files --error-unmatch on the path); a tracked one goes to tickets/ through Restore. Test: archive, commit, push, Restore, snapshot: the ticket is still on the board.
3. WRONG RESULT, core/refsync/remove.go:99 and :148. The old file is looked up by its file name (localPath), but hasCurrentFile and the store go by the id in the frontmatter. Case: an old file named decide-me.md. Delete removes the ref and answers 200, the old file stays and is a card again. Archive and File away leave it in tickets/ beside the filed copy, and the page does not say so. Fix: let oldFile (refsync.go:2746) take the file from y.Store.Load(id) (ErrNotFound or ReadOnly means none) instead of localPath plus LoadFile.
4. core/refsync/remove.go:148 FileCopy takes any file it finds as an old one, also one that became current since Rewrite (a pull by another session, or edit.Write that took its file branch; fileRef in core/edit/file.go ignores which). It is removed from under that session. Fix: call y.oldFile(t.ID) under the lock, as Remove does; a current file is then refused.
5. WRONG TEXT, core/edit/file.go:616 fileRef. FileCopy also returns an error after the copy was made (old file not removable, remove.go dropOld). The page then says "is not archived: it is filed, but ... it stays on the board", and the hint where the unsent text of the old file was kept is lost. Fix: when dst is not empty, say that it is filed, name the old file to remove by hand, and return Old so that leftOld still runs.
6. internal/cli/web_words.go pageWords: with writesFile gone, a ticket with no current file is still told to run 'jaira receipt' (gate.go:563, :575) or 'jaira set ... back-count=0' (gate.go:499). Both go through Store.Mutate and refuse there with "pull it first". Fix: for at.onRef add where to run it: in the checkout that holds the ticket's file.
Let stand:
- The shortcut in core/edit/file.go (current file, version checked just before Archive or Logbook). A write in that gap is in the file that is moved and in the queued write, so no text is lost; it is only filed without having been seen. Older than this ticket: before it, these two routes checked no version at all. Delete checks inside the lock.
- Remove: check after the fetch, on the ticket that is deleted, lease of what was read, copies kept first. A teammate's newer version is refused. A queued write is refused.
- Edits: version checked inside the write; new items and tags only add. Rights: the --allow-host test covers every route with 403.
- "jaira pull" texts of the newer 7BHXAN commits: adapted after the merge, as the note of 2026-12-27 23:29 says.
- **2026-12-28 00:52 · Kinan** — critique round 1 fixed. Each finding's test failed first: 1 and 2 TestWebRestoreAfterArchive (offline deleted by teammate, fetch fails otherwise, committed copy, staged copy); 3 and 4 core/refsync remove_test.go (hand-named, became current); 5 TestWebFilingNamesAnOldFileItCannotRemove; 6 TestWebRefMoveHeldByAReceiptNamesThePage (receipt).
6, half not changed: the back-count=0 (max_rounds) text cannot reach the page. core/gate refuses it only when neither Interactive nor ByPerson, and web_move.go sets one of the two on every move.
Walk through the deletes (remove.go, edit/file.go): dropOld runs only after the old file's copy is in replaced/ (FileCopy: after the filed copy too); writeNew removes only the file it made with O_EXCL; Remove deletes the ref leased on what was read, after both copies; DropCopy only after a successful fetch, untracked copy, ref that has or had the text; Delete is the handle-typed delete of a current file as before.
Seen, left alone: refsync.go still finds a file by its name in localPath (release removal, TakeRefused). Web Delete whose old file cannot be removed answers the error and loses the kept-copy hint. gofmt -l lists internal/cli/web_ref_edit_test.go from an earlier commit of this ticket; CI runs no gofmt.
- **2026-12-28 01:12 · Kinan** — critique round 2, judged 179138ac3..29168a4b3 by reading; no Go test was run. All six findings of round 1 are answered; no new finding.
Every delete, and the copy that is certain at that moment:
- Remove (core/refsync/remove.go): the ref goes under the lease of the text that was read, after that text and the old file are in replaced/. Offline, denied, lost race: returns before any delete. A push that landed but reported an error, or a crash after it: both copies exist and the old file still stands.
- FileCopy: the old file goes after its copy in replaced/ and after the filed copy; the ref stays. A crash between the steps leaves one file too many, never one too few.
- DropCopy: only after a fetch that succeeded (it prunes, so a ref deleted by a teammate is gone here too), only for a copy git does not track, only while the ref has or had that text. Tried git ls-files --others in a scratch repository: names an ignored file, nothing for a staged or committed one.
- writeNew removes only the file it made itself (O_EXCL).
oldFile by the id inside the file: right for edits and Reject too. A hand-named current file is now refused instead of being bypassed, a hand-named old one counts as behind. An unreadable file still refuses.
Left open by the worker, decided:
- web Delete without the kept-copy hint when the old file cannot be removed: no finding. The answer is true (ref deleted, old file not removed, with its path), and the old file with its unsent text still stands and is shown as the card.
- localPath by name in Release and TakeRefused: older than this ticket (same lines at 16de8a204), not touched by it. For a hand-named file Release leaves the file, and TakeRefused clears the refusal mark without refreshing the file. Worth a ticket of its own.
- back-count=0 cannot reach the page: confirmed. The only gate call behind the page is core/move/move.go:343, and web_move.go sets Interactive or ByPerson on every request; gate.go:489 asks for neither.
For optimize, no findings: remove.go DropCopy fetches before it asks git whether the copy is tracked; the other order saves the network trip for every committed copy. internal/cli/web_ref_file_test.go:397: the comment of TestWebRestoreAfterArchive now stands above TestWebFilingNamesAnOldFileItCannotRemove.
- **2026-12-28 01:25 · Kinan** — optimize: no check, copy or re-read before a delete was removed; in DropCopy only the order changed, both still have to pass before the file goes. Go tests: core/edit, core/refsync, wintrap, the role check and the matching internal/cli tests are green.
Red and not from this ticket: core/ticket TestDecodeParsesOnceAndMatchesBefore. It decodes every ticket file of this repository with an old copy of Decode (decodeBefore in core/ticket/decode_once_test.go) that does not read assigned-by, and the ticket file of 7BHXAN has that field. The test and that file are the same at 16de8a204. It will turn a whole-suite run red until decodeBefore reads assigned-by.
Not run: npm test and e2e (no page change).
- **2026-12-28 01:26 · Kinan** — Lane in-progress again: the base moved (feat/web-board with 2YEXWV and B39BDQ, via 609b5d69a from feat/7bhxan) and needs a code change here: merge, and refusal texts that name the panel instead of 'jaira pull' where the panel now edits the checklist. Ticket goes back from testing.
- **2026-12-28 02:20 · Kinan** — Merged 609b5d69a. Refusal texts of a card without a current file are those of any card: every step they name is one the panel takes (TestWebRefusalPanelStepsWork, real requests, ref and behind). No pull is named; dropped pageAt.theirs, the writesFile prefix and TestWebRefusalPullStepsWork. 'jaira set commits=' stays hidden without a current file (push and press again does it). StepNotChosen now says 'under Edit body': the panel has no option tickbox. Green: internal/cli filter (only the new test failed on its own setup first, fixed, TestWebRefusal* rerun), core/edit, refsync, web, release, wintrap, shipped-version, go vet, npm test 548/548, affected e2e 98/98.
- **2026-12-28 02:27 · Kinan** — critique round 3, judged only the merge 9ebb6283f. One finding.
1. WRONG TEXT, internal/cli/web_words.go:78, case CodeNeedsCommits, 'if !at.onRef'. Failing case: a ticket only on its ref (or with an old file) in signoff, its work is committed and pushed, but no message names the handle. Accept answers 'Commit the change with <handle> in the message, push its branch, then press again'. There is nothing left to commit, and the text names no other step. Before the merge 2YEXWV named a way here (pull, then jaira set commits=); a card with a file still has one. The page does have a way: dragging the card offers Move anyway (web_move.go sets ForceAllowed), but the Accept button does not, so the text has to say it.
Fix: for at.onRef append something like '. If it is already committed without <handle>, drag the card there and press Move anyway; no commits are recorded then' (use pageForce). Tests: in TestWebRefusalsNameThePage the 'bare' commits check also asks for pageForce; in TestWebRefusalPanelStepsWork one press with force on a ticket without commits lands, ref and behind. Correct the comment of e2e move.e2e.ts:6651 ('Pushing the branch and pressing again does it all').
Checked, no finding:
- Both sides kept: outside the seven hand-edited files the merge takes each side as it was. No function or test of either side is lost that its own side had not removed or renamed, except TestWebRefusalPullStepsWork (its texts are gone). places.json is ours. dist rebuilt from the merged sources is identical.
- Edit body: shown on ref and behind (Overview.svelte, takes fields), holds the whole body with ## Options; the PATCH goes to the ref. A body whose Options list lacks the line needs it typed in; same as for a card with a file.
- waiting-on: the field 'Waiting on' is shown there for every editable ticket, and the next press is no longer refused. Assignee, tick, add, plan step: same, by TestWebRefusalPanelStepsWork.
- Restore, Archive, File away, Delete, edits: core/edit, core/refsync, core/ticket, core/gitrepo, core/gate, core/move, core/snapshot and internal/cli/web_write.go are byte for byte those of 64736a668.
Run: go test ./internal/cli for TestWeb Refus, Phone, Restore, Filing, Files, Deletes, Edits, Inputs, NoAnswer, Places, Accept, Fetch, Scan, Card: green. Not run: npm test, e2e, the rest of the Go suite.
- **2026-12-28 02:28 · Kinan** — Round 4 started: merging 37c07b680, then web_words.go:78.
- **2026-12-28 02:32 · Kinan** — Round 4: merged 37c07b680 (dist rebuilt; e2e teammate() takes their (id, text, write) form, three calls adapted). web_words.go: needs_commits without a current file now names Move anyway. Real request checked, ref and behind, signoff to done, no commit: force=true lands, commits stay empty (TestWebRefusalPanelStepsWork 'without commits'). Seen, left: web_accept_test.go TestWebRefusalPullStepsWork is still there although the round-3 merge note says dropped; it passes, only its comment is stale.
- **2026-12-28 02:33 · Kinan** — critique round 4, judged only e23245699 (merge of 37c07b680) and ca908edb9, by reading; no test was run. No finding.
Commits renamed: a ticket-only commit was folded into the merge, content unchanged; where older notes or reports say e1346a7ee, 4628170fb or 2e9404621, read e23245699 and ca908edb9.
1. The round 3 finding is answered. The new text is right wherever it appears (needs_commits, ticket only on its ref or with an old file): the gate refuses only with an empty commit list and nothing derived, so an override records none; web_move.go allows the override on every gate refusal, from signoff and from an earlier lane; the sentence is conditional, so it also holds beside 'Commits naming ... sit on' another branch and without a remote. Offline or a fetch without an answer returns before the gate, so the text never appears there. If the Accept also lacked criteria, the drag lists them too and asks before it overrides.
2. The merge keeps 7BHXAN's last fix whole: features/move-ticket is the same as at 37c07b680 and the built bundle has it. After a version refusal the dialog has no Move anyway until 'Move it' lists the rules anew; web_move.go then allows it again, so the new text can be followed. The three adapted teammate() calls in move.e2e.ts pass the same arguments as before.
For optimize, no finding: internal/cli/web_accept_test.go TestWebRefusalPullStepsWork is left over. It never dropped out in 9ebb6283f, the round 3 notes are wrong there. It presses nothing on the page and no refusal of a move names a pull now; it only runs the commands dod and pull. The old-file half is covered by TestPullBringsAStaleFileUpToItsRef (stalefile_test.go), --steal by core/refsync/refsync_test.go. Before deleting it, check that a plain pull of somebody else's ticket being refused is still tested elsewhere.
Optimize was not done in the same pass: the lane allows that under 50 changed lines of the whole diff, or since a review's commit; this ticket's diff is far larger and no review has run.
- **2026-12-28 02:39 · Kinan** — optimize round 2, judged only the hand edits of 9ebb6283f, e23245699 and ca908edb9. TestWebRefusalPullStepsWork is gone. That 'jaira pull' of somebody else's ticket is refused was tested only in core/refsync, and that 'jaira dod' refuses a ticket with no file here was tested nowhere else; both are now TestPlainPullOfSomebodyElsesTicketIsRefused (internal/cli/handover_test.go), which also checks that no file is left. Green: 13 tests in internal/cli (refusal texts, no answer names a pull, pull), go vet internal/cli, wintrap, shipped-version. Not run: npm test and e2e (no page change), the rest of the Go suite.
