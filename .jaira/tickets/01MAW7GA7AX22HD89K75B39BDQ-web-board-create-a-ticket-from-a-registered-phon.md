---
id: 01MAW7GA7AX22HD89K75B39BDQ
title: "Web board: create a ticket from a registered phone again"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: "A registered phone can create a ticket in the web board, signed with Face ID, as in release 0.7.3."
context: |-
  The web board branch removes a released feature: creating a ticket from a registered phone.
  It shipped in 0.7.3 (core/release/notes/0.7.3/CW2X0F.md and ZRAAR3.md). The branch replaced the page that held the 'New ticket' tab, and its signed route now takes only the kind 'assign' (handleChange in core/web/phone.go).
  Kinan decided on 2026-12-27 that it comes back before the pull request.
  Already there: the 'Create ticket' form on the computer (RNHVRK), the signed POST /api/changes, 'Unlock with Face ID' and the phone's assignee field (RN34DW).
  Master's version to port from: commit e9eff1e72, core/web/change_test.go (the 'create' cases, sent twice included) and the handler they test.
  Not wanted: the old 'New ticket' tab and /api/form. The board data already holds the names.
definition-of-done: "On a registered phone through the proxy the board shows Create ticket; after the unlock the same form as on the computer creates the ticket, signed as kind 'create' on /api/changes"
tags:
  - web
blocked-by: []
related: []
follows: 01MATKVYTH23RSCH5EXJRNHVRK
commits: []
created-at: 2026-12-27T17:06:52Z
updated-at: 2026-12-27T18:56:22.001Z
updated-by: Kinan
claimed-by: DZQ75T-3852667
claimed-at: 2026-12-27T18:24:32Z
outcome-what: "POST /api/changes takes kind 'create' beside 'assign' (core/web/phone.go): strict decode, no lane or follows, complete() before the number is used, edit.Create through Source.CreateTicket, the epic afterwards with its failure as epic_error. A change's number is kept 30 days. The board shows Create ticket through --allow-host; the dialog unlocks with Face ID, signs under the number of its kept draft, and keeps what was typed per repository, on the computer too."
outcome-why: "The web board branch had removed creating a ticket from a registered phone, released in 0.7.3; Kinan decided it comes back before the pull request."
outcome-resolves: "DoD 1 to 11, each with its proof. 12 (a real phone) is open: unlock, on-screen keyboard, create, see it on both. Checked: concurrency (same number twice, draft of two tabs: last letter wins), error paths (lost answer, failed epic, not queued, ticket not made), unusual input (empty, 100k, umlauts, line breaks, broken draft, full storage), permissions (signature, origin, unknown/lane/follows fields). Deviation: a line break in a title is folded by edit.Create for both pages, not refused."
review-summary: none
review-gaps: "visibilitychange line of both phone forms moved into usePhoneAccess, its load no longer exported; the phone e2e fills the form through typeTicket instead of its own copy; the viewport guard in CreateDialog stands before what needs it, two '!' gone. Critique points 1, 2, 3, 5 fixed, 6 documented. Left: the like listener in the two waiting pages (older code, does more than load), the computer's epic as a second request beside the phone's signed one (they differ on purpose), no expiry for a kept draft."
---

# Web board: create a ticket from a registered phone again

## Definition of Done

- [x] On a registered phone through the proxy the board shows Create ticket; after the unlock the same form as on the computer creates the ticket, signed as kind 'create' on /api/changes
  proof: e2e 'a registered phone creates a ticket, once, whatever became of the answer' (unlock, kind create on /api/changes, one ticket)
- [x] A phone that is not registered, a missing Face ID check, another site and a changed body are refused; the same signed request sent twice creates one ticket. Go tests ported from master cover each
  proof: core/web/change_test.go TestOnlyARegisteredPhoneAfterFaceIDWrites (unregistered, posing, no Face ID, other site/origin), TestAChangeThatDoesNotHoldWritesNothing (changed body), TestAPhoneCreatesATicketOnce (sent twice)
- [x] Missing required fields are named in the form, and what was typed stays after a refusal
  proof: change_test.go 'every field missing'/'blank fields' (400 naming them); e2e 'what was typed into Create ticket survives' (400 refusal keeps the text) and 'a ticket made on the board needs every field'
- [x] What was typed survives a reload, per repository, until the ticket is created or the form is emptied, on the phone and on the computer
  proof: e2e 'what was typed into Create ticket survives' (computer) and 'a registered phone creates a ticket' (phone, reload); features/create-ticket/model/draft.test.ts (per repository, dropped after create and when emptied)
- [x] Create epic and Create milestone stay off the phone
  proof: app/model/create.test.ts 'through --allow-host only the board creates'; e2e 'through --allow-host only the board offers to create'
- [x] An e2e test at 390 px covers unlock, fill in, create, and the new ticket opening
  proof: e2e 'a registered phone creates a ticket' at 390x844: unlock, fill, create, panel heading of the new ticket
- [x] core/release/notes/ZRAAR3.md no longer says a phone cannot create a ticket; docs/PHONE.md and the design spec describe it; no file in a version folder is changed
  proof: core/release/notes/ZRAAR3.md, docs/PHONE.md 'Create a ticket', design spec row POST changes and Create ticket; no version folder in git diff
- [x] One ticket from one form: sent twice, answered too late, reloaded before the answer, or edited after a lost answer never makes a second ticket by itself, and the phone can open the one that was made; a failed epic step does not free the number. Go and e2e tests
  proof: e2e 'a registered phone creates a ticket' (lost answer, reload, edited after a lost answer: one ticket, opened); change_test.go TestAPhoneCreatesATicketIntoAnEpic (failed epic keeps the number); core/phone TestANumberIsKnownForDays
- [x] A ticket from a phone obeys the computer's rules through the same functions (complete, edit.Create): required fields, one-line title, tags, names, board, lane. A signed lane, follows or unknown field is refused. Creator is the person jaira web runs as, assignee what the form says. One Go test compares both ways
  proof: internal/cli/web_phone_test.go TestAPhoneCreatesATicketAsTheComputerDoes; change_test.go rows 'a lane', 'a follow-up', 'a field nobody knows on a new ticket'. A line break in the title is folded by edit.Create for both, not refused
- [x] The draft handles: empty, very long, umlauts and line breaks, unreadable content, a storage that is full or refused, a tag or epic that is gone, another repository; it is in no request before Create is pressed
  proof: draft.test.ts (empty, 100k characters, umlauts, line breaks, unreadable, storage throwing/full, two repositories, gone tag); e2e survive test (gone epic) and phone test (no request carries the text before Create)
- [x] acceptance rule: asking the person to look at the board is better than making a second ticket, and keeping a text that is no longer needed is better than losing one
  proof: lost answer: e2e shows 'may already exist' again after a reload on the computer; phone 'unclear' says look at the board; draft.test.ts: a full storage keeps the last text and number
- [ ] seen by a person: on a real registered phone through the HTTPS proxy, unlock with Face ID, fill in Create ticket with the on-screen keyboard open (no zoom, every field and Create reachable), create it, and see it open there and on the computer

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/web/phone.go handleChange: a switch over the kind. 'create' decodes strictly into {TicketInput + epic}, refuses a non-empty lane or follows (errBody), and calls complete() of write.go, the function the computer's route calls, before the number is used up. The write calls Source.CreateTicket (new in the interface in web.go; webSource has the method already, so the same edit.Create), takes RecordedError apart as assign does and answers {id, handle, queued?, unqueued?, not_queued?, epic_error?}. Correct the comments that say 'the assignee and nothing else'. Test: core/web/change_test.go TestAPhoneCreatesATicketOnce (made, sent twice = 'made' with the same id, other text = 'before', stored although not queued)
- [x] Same place: with an epic in the body, Source.Assign after the ticket exists. A failure there goes into epic_error and is never the error of the write, or Carry would free the number and the next press would make a second ticket. Test: TestAPhoneCreatesATicketIntoAnEpic (login, unknown, closed; one ticket each, a repeat answers 'made' with the same epic_error)
- [x] Port master's 'create' cases into TestAChangeThatDoesNotHoldWritesNothing (each signed field changed: title, goal, context, dod, tags, assignee, board, epic; unknown field; lane; follows; missing fields = 400 that names them; line break in the title; the number stays free after each) and TestOnlyARegisteredPhoneAfterFaceIDWrites (unregistered, posing, no Face ID, other site; both kinds). The two 'create is refused' rows go away
- [x] internal/cli/web_phone_test.go: TestAPhoneCreatesATicketAsTheComputerDoes on a real board: the same body through POST /api/repos/{repo}/tickets and signed through /p/{key}/api/changes gives the same lane, board, tags, creator, assignee and ready; a line break in the title is refused in both with the same text; creator is the person jaira web runs as; the signed request twice leaves one ticket
- [x] core/phone/change.go: changeKept from 24 hours to 30 days, because the draft now keeps its number over days and a number forgotten makes a second ticket. Test: change_test.go TestANumberIsKnownForDays (29 days: made before; 31 days: file removed)
- [x] shared/api/http.ts: Refused also carries 'before', next to 'made'. Test: http.test.ts
- [x] features/edit-ticket/api/phone.ts: the signed send of assignByPhone becomes one function for both kinds, with createByPhone beside assignByPhone; same 60 s limit, same reading of 'made'. entities/phone: a small usePhoneAccess(repo, project) with what PhoneAssignee.svelte does today (load, look again when the page comes back, worktree/unregistered/locked/open, unlock straight in the tap); PhoneAssignee uses it and keeps its words. Test: the assignee e2e stays green unchanged
- [x] features/create-ticket/model/draft.ts: read, keep and drop one draft per repository key in localStorage ('jaira.new-ticket:<repo>'), through readSetting/writeSetting of shared/lib/theme.ts: {id, title, goal, context, dod, assignee, tags, epic}. The id is the change's number and lives as long as the draft, whatever is edited. A form equal to the untouched one (assignee preset) is empty and keeps nothing; anything unreadable gives a fresh draft; a tag the board no longer has is dropped. Test: draft.test.ts (round trip with umlauts and line breaks, two repositories, empty, broken JSON, wrong types, a storage that throws, dropped after create)
- [x] CreateTicketDialog.svelte: starts from the draft and keeps every letter, on the computer too; Cancel, Esc, a reload and a refusal keep it, a created ticket or an emptied form drops it. An epic no longer open leaves the draft once the epics are read. While it is sent the fields are inert (CreateDialog.svelte), so no letter is typed into a form that is about to go. Test: e2e 'what was typed into Create ticket survives' (computer: reload, Cancel, a refusal, second repository empty, gone after create, gone after emptying)
- [x] Same dialog from outside: 'Unlock with Face ID to create' while locked, with Create off and the fields open for typing; unregistered or a linked worktree shows one line on what to do instead of the fields. submit() asks for the open session, signs kind 'create' with the draft's id and handles: 'made' = opened as created; 'before' = 'X is there already, with the text as it was then', button Open ticket, text kept under a new number; 'unclear' = look at the board, new number; busy, locked, no answer = same number, press again; epic_error = the half-made message of today
- [x] app/model/create.ts: createOf(view, readOnly): from outside only the board creates, a ticket; App.svelte uses it for the button, n, Ctrl K, the key list and the empty board, and passes repoInfo.project to the dialog. Test: create.test.ts over every view, inside and outside; e2e 'through --allow-host nothing offers to create' becomes '... only the board offers to create', and an unregistered phone sees the line and no fields
- [x] CreateDialog.svelte below 760 px: fields at 16px (iOS zooms into smaller ones), fields and buttons 44px high, the dialog at the top instead of centred, its height following visualViewport so that Create can be scrolled above the keyboard. Test: 'at 390px all three forms fit the screen and send' extended by the font size and the dialog's top
- [x] e2e 'a registered phone creates a ticket' at 390x844: channel chromium, https://board.test routed to the loopback server with its Host and Origin, a CDP virtual authenticator holding a passkey the test made, its public key written as a fixture into the throwaway JAIRA_HOME/phone. Unlock, fill in, reload (text still there), no request carries the text before Create, Create, the panel opens the new ticket, one ticket on disk. Then the answer dropped after the server made it: reload, Create again, the same ticket opens, still one; and an edited text after a lost answer opens the first and makes none
- [x] Texts: core/release/notes/ZRAAR3.md (tab gone, the button makes it, on a registered phone too), new core/release/notes/B39BDQ.md (create from a phone in steps; the form keeps its text), docs/PHONE.md (Use it, What protects it), the design spec (row POST changes, Create, Create ticket), README.md, docs/COMMANDS.md row jaira web; internal/cli/web.go only if a sentence is no longer true. Nothing in a version folder
- [x] npm run build and commit core/web/ui/dist with the code; npm test, the e2e tests touched plus the assignee one, go test ./core/web ./core/phone and ./internal/cli -run 'Phone|TestWeb', .jaira/tests-always (Go in docker, see the note)

## Progress
- **2026-12-27 17:07 · Kinan** — Kinan, 2026-12-27: goes into the web board pull request.
- **2026-12-27 17:10 · Kinan** — pre-process, why the plan looks like this.
- The assignee's way makes a new number whenever the content changes (PhoneAssignee, pending). For create that would make a second ticket after a lost answer and one edited letter. So the number belongs to the draft and survives a reload, as on master.
- core/phone Carry frees the number when the write returns an error. Everything that can fail after the ticket exists (queueing, epic) must therefore be in the answer, not the error.
- The epic is in the signed body: the computer sends it as a second, unsigned request, which the proxy answers 403.
- complete() is only asked by the computer's route when follows is blank. The phone always asks it and takes no follows and no lane, or a signed request could go past the required fields or land outside the first lane.
- From outside the button shows on the board to everybody, not only to a registered phone: which it is, is known only after a question to the server. The dialog then says how to register, as the assignee does.
- Not a question for a person: the form keeps its text over Cancel too (definition of done 4: until created or emptied).
- **2026-12-27 17:10 · Kinan** — pre-process, limits and practical things.
- Limits: two tabs of one browser share a draft, the last letter typed wins; on the computer no number protects a repeated press, the message 'may already exist' stays as today. A number is known for 30 days. If jaira web dies between making the ticket and filing the answer, the page can only say 'look at the board'.
- Left out: a button that empties the form, a phone writing for a linked worktree, creating follow-ups, epics or milestones from a phone. A clicked [+] on the Roadmap still opens its dialog from outside and ends in 403, as RNHVRK left it.
- e2e over plain HTTP cannot sign: OriginOf wants https. RN34DW proved the way with a throwaway script (https://board.test routed to loopback, CDP authenticator). 'jaira web phone add' wants a person at a terminal: do not fake one, write the fixture key into the test's own JAIRA_HOME (fields: core/phone/verify.go Phone, file: core/phone/registry.go).
- Neighbours: 2YEXWV changes Ask.svelte, actions, web_move.go, MoveInput; 7BHXAN changes web_write.go (notes, claim), core/web/write.go, edit-ticket/api/write.ts. This plan touches none of those files' changed parts; shared are index.ts of edit-ticket, move.e2e.ts, the spec, App.svelte perhaps, and dist (never merge dist by hand, build it).
- Go runs in docker: docker run --rm --init -u $(id -u):$(id -g) -v ~:/home/rukawa -e HOME=/home/rukawa/.cache/jaira-go-home -e GOFLAGS=-buildvcs=false -w <this worktree> golang:1.27 go test <packages>. Big runs under: flock ~/.cache/jaira-heavy.lock.
- **2026-12-27 17:13 · Kinan** — in-progress, deviation from plan step 4: the computer's route does not refuse a line break in a title or a DoD line, edit.Create folds it into one line (edit.CleanLine). Master 0.7.3 refused it in its own tidy(), which this branch no longer has. DoD 9 asks for the computer's rules through the same functions, so the phone folds too and the test compares the folded result; no new refusal was added.
- **2026-12-27 18:20 · Kinan** — in-progress: beyond the plan, the computer's form keeps a 'sent' flag with its draft: the kept form survives a reload before the answer, and without it a second press there would look harmless (DoD 11). The milestone dialog on a phone keeps 14px fields and stands in the middle: it is not CreateDialog and is not offered from outside.
- **2026-12-27 18:24 · Kinan** — critique round 1: nothing to send back. Read: the whole commit, core/web/phone.go, core/phone/change.go, the create form with its draft, master's handler and tests (e9eff1e72).
Checked and let stand:
- Signature: covers number, kind, every field, board, epic, time and project. Every case of master's change_test.go is still there or covered; the one check that is gone is the refused line break (folded, note of 17:13).
- Failures: whatever fails after the ticket is made (epic, queue, tags) is in the answer and never frees the number (web_write.go CreateTicket answers a half-made ticket as made).
- 30 days: one small file per change, all read on each write; fine at the rate a person taps.
- Two tabs, two phones, a second repository: no case makes a second ticket without a press on a form that says so or was typed anew.
Small, can wait. Optimize may take them, none breaks the definition of done:
1. CreateTicketDialog.svelte byPhone, kind 'unclear': the draft gets a new number and the warning is lost on a reload, so a later press makes a second ticket without a word. The computer's form keeps its warning ('sent'). Fix: set draft.sent = true there and drop '!outside' where error is first set.
2. CreateTicketDialog.svelte: when the epics cannot be read, a kept draft still sends its epic although no epic field is shown and the hint says 'without one'. Fix: name draft.epic in that hint, or empty it for the send.
3. CreateTicketDialog.svelte made(): 'Set the epic in the ticket' cannot be done on a phone. Fix: add 'on the computer' when outside.
4. access.svelte.ts: its comment says it reads again when the page comes back, but both callers carry the same visibilitychange line. Fix: put the listener into the hook's onMount and delete both lines.
5. BoardPage.svelte, empty board from outside: the text offers 'describe an epic on the Epics page', which a phone cannot do.
6. A kept draft has no end: whoever uses the same browser later reads it, also while the page is locked or after Lock. docs/PHONE.md says it stays in the browser, not that Lock leaves it. One half sentence there.
- **2026-12-27 18:56 · Kinan** — optimize: all six points of the critique held against the code. 2 is solved by naming the epic, not by emptying it: a changed body under the same number after a lost answer would be read as another text, and the choice was typed by a person. 1: the warning stays with the draft until a ticket is made, a later refusal on a phone does not clear it, because the first ticket may still exist. Tests: both in the existing e2e tests ('a registered phone creates a ticket', 'what was typed into Create ticket survives'); 3 and 5 are wording for the outside page and have no test. Not run: the whole suite, Firefox.
