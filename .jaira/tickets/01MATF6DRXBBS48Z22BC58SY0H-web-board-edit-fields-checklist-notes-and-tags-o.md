---
id: 01MATF6DRXBBS48Z22BC58SY0H
title: "Web board: edit fields, checklist, notes and tags of a ticket that is only on its ref, and archive or delete it"
status: in-progress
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
commits: []
created-at: 2026-12-27T00:42:47Z
updated-at: 2026-12-27T23:56:29Z
updated-by: Kinan
claimed-by: DZQ75T-144325
claimed-at: 2026-12-27T21:30:56Z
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
