---
id: 01MAFZQTMD13789QP1Z3PKKCQJ
title: "Web board: people create epics, the teamlead creates the tickets"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "A person describes features only: the web board offers New epic instead of New ticket, and the teamlead splits an epic into tickets after a yes."
context: |-
  Today a person can create tickets in the web board: header button, key n, the + of a lane (features/create-ticket).
  Kinan wants people to create only epics; the AI teamlead creates the tickets.
  The teamlead role (core/role/builtin/jaira-teamlead/SKILL.md) does not mention epics, so an empty epic would sit unnoticed.
  Decided by Kinan (2026-12-23): web board only, terminal n and jaira create stay; Raise follow-up stays; a repo without a remote gets no fallback, the epic form says to run jaira share; teamlead proposes the ticket list, creates after a yes.
  Plan: /home/rukawa/.claude/plans/i-want-to-disable-valiant-umbrella.md
definition-of-done: "The web board has no New ticket control (header, lane +, title box, draft form); n and the header button open the New epic form; features/create-ticket is deleted and core/web/ui/dist rebuilt"
tags:
  - web
blocked-by: []
related: []
commits:
  - ae982aa682079efa391b19faeffcc3dea045dfbd
  - b296a7b3ada6f3249b7f7694580b20eacc170a06
  - 79af4c4aedf0d9edc567aa85601de16a4427ee1f
  - 5ff4c2860255cc2f1b676f1d6ec12648af6af82e
  - eafaa3a846b98453ec8dd5ebab0079bacab79db1
  - 7d7fabde3fe8d0fe638920f85ddad66adf9d7583
created-at: 2026-12-22T23:00:16Z
updated-at: 2026-12-23T00:42:00Z
updated-by: Kinan
claimed-by: DZQ75T-3087235
claimed-at: 2026-12-23T00:13:03Z
outcome-what: "New epic form: Cancel disabled while a create is under way; held-answer e2e case asserts it; dist rebuilt"
outcome-why: "Review fix-now: a late answer deleted text typed into a reopened form"
outcome-resolves: "The review's fix-now edge"
review-summary: "Delta review from eafaa3a8, which a full review had read whole. New since then: on the New epic form, Cancel is inactive while a create is under way, so nobody can cancel, reopen the form and have the late answer delete the new text. An e2e assertion, a release note line and the rebuilt bundle come with it. The change as a whole: the web board no longer creates plain tickets. The header button and the key n open the New epic form on the Epics view; the + on each lane, the title box and the create-ticket feature are deleted, with the server code only they used. The server refuses a new ticket that follows no other ticket (400, no file written); Raise follow-up still works. Creating an epic without a git remote answers 400 and names git remote add, then jaira share. The teamlead role lists epics, and for an epic with no tickets it proposes a list and creates the tickets only after a yes."
round: 5
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: core/web/ui/src/features/create-epic/ui/CreateEpicForm.svelte:22 - Name, Title and Description stay editable while a create is under way, and the answer clears them: press Create, type the next epic over it, and that text is gone. Only unsaved form text is lost. Fix: make the fields inactive while busy too
  note: elsewhere: core/web/ui/src/pages/epics/ui/EpicsPage.svelte:68 - an active filter on the Epics page hides an epic without tickets, so one just created does not show up until the filter is cleared; there before this change
  note: elsewhere: internal/cli/people.go:159 - without a remote it still says 'jaira share' sets one up, which it does not; there before this change
test-verdict: "pass: at 7d7fabde npm test 318/318, e2e 144/144 (includes Cancel disabled during a held create), go test core/release core/web ok; Cancel enabled again after a refused create (temporary assertion, passed); dist rebuilt from the sources; DoD 6 left for the person"
hunt-verdict: "pass: stop-after-fix, no hunt in round 5"
review-verdict: "accept: the fix-now edge is closed and definition-of-done items 1 to 5 hold, no blocker. At 7d7fabde the epic e2e case, go test of core/release, core/web, core/shipped and the web hub, create and epic tests in internal/cli pass; a fresh vite build equals the committed dist. Item 6 is the person's"
review-round: 5
review-check: |-
  Needs docker, no Go. Everything happens in a throwaway folder, your real boards are not touched.
  1. Build: mkdir -p ~/pkkcqj-check/home && docker run --rm -u 1000:1000 -v /home/rukawa:/home/rukawa -e HOME=/home/rukawa/pkkcqj-check/home -e GOFLAGS=-buildvcs=false -w /home/rukawa/orca/workspaces/jaira/pkkcqj golang:1.27 go build -o /home/rukawa/pkkcqj-check/jaira ./cmd/jaira
  2. Open a new terminal and make a test board: export HOME=/home/rukawa/pkkcqj-check/home; cd ~/..; git config --global user.name check; git config --global user.email check@example.invalid; git init -q --bare remote.git; git init -q repo; cd repo; git commit -q --allow-empty -m init; ../jaira init
  3. Start it: ../jaira web --port 4799 --no-open   then open http://127.0.0.1:4799/ in the browser.
  4. seen by a person, header: the button top right says "New epic". There is no "New ticket" anywhere.
  5. seen by a person, lanes: no lane has a + button.
  6. seen by a person, Epics view: click an empty spot of the board, press n. The Epics view opens with the New epic form, the cursor is in Name.
  7. Type pay-later, press Create. A red message names "git remote add origin <url>" and "jaira share". Your text is still there.
  8. Stop the server with Ctrl-C and run: git remote add origin ../remote.git; git push -q origin HEAD; ../jaira web --port 4799 --no-open
  9. Reload the page, click "New epic" in the header, type pay-later, press Create. The form closes and the epic pay-later is in the list on the right.
  10. Press F12, open the Network tab and set throttling from "No throttling" to "3G". Click "New epic", type slow-one, press Create. Until the form closes, Create and Cancel are both greyed out.
  11. Stop with Ctrl-C, close that terminal. Clean up in another one: chmod -R u+w ~/pkkcqj-check; rm -rf ~/pkkcqj-check
review-verdict-gaps: |-
  note: edge: core/web/ui/src/features/create-epic/ui/CreateEpicForm.svelte:22 - Name, Title and Description stay editable while a create is under way, and the answer clears them: press Create, type the next epic over it, and that text is gone. Only unsaved form text is lost. Fix: make the fields inactive while busy too
  note: elsewhere: core/web/ui/src/pages/epics/ui/EpicsPage.svelte:68 - an active filter on the Epics page hides an epic without tickets, so one just created does not show up until the filter is cleared; there before this change
  note: elsewhere: internal/cli/people.go:159 - without a remote it still says 'jaira share' sets one up, which it does not; there before this change
stop-after-fix: "true"
---

# Web board: people create epics, the teamlead creates the tickets

## Definition of Done

- [x] The web board has no New ticket control (header, lane +, title box, draft form); n and the header button open the New epic form; features/create-ticket is deleted and core/web/ui/dist rebuilt
  proof: core/web/ui/e2e/move.e2e.ts 'a person creates an epic, not a ticket'; features/create-ticket deleted, dist rebuilt
- [x] POST /api/repos/{repo}/tickets without follows answers 400 and writes no file; with follows it still creates the ticket (Go test)
  proof: TestWebCreateNeedsATicketToFollow
- [x] Creating an epic on a board without a remote shows a message that names jaira share (Go test)
  proof: TestWebHubPicksUpARemoteAddedAndRemovedWhileRunning asserts 'jaira share'
- [x] jaira-teamlead SKILL.md lists epics when reading the board and describes proposing and creating tickets for an epic with none
  proof: core/role/builtin/jaira-teamlead/SKILL.md 'An epic without tickets is yours to split'
- [x] Release note, docs/COMMANDS.md and the web board spec say the same; go test ./... (except a failure that already happens on feat/web-board), npm test and npm run e2e pass
  proof: go test ./... green after shipped.sha256 line, npm test 318 pass, npm run e2e 144/144, core/release/notes/PKKCQJ.md
- [x] seen by a person: the web board header, lanes and Epics view in a browser, New epic opened with n
  proof: Kinan accepted the ticket on 2026-12-23 in the teamlead session

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] web: delete features/create-ticket, New epic button and n open the epic form, remove lane + and title box
- [x] server: POST tickets needs follows; CreateEpic names jaira share when there is no remote
- [x] teamlead role: list epics, propose tickets for an empty epic, create after yes
- [x] tests: Go (follows, no remote, changed create helpers), node tests, e2e
- [x] docs, release note, drop YWGZM3 create line, rebuild dist

## Progress
- **2026-12-22 23:21 · Kinan** — Run Go tests in docker golang:1.27 (no Go on host). Tests that need a plain ticket use the CLI create + 'jaira pull': with a remote, CLI create lands on the ref only. Removed the unreleased notes about the deleted create form (4BJWPB, YWGZM3 line, T6WC9A line).
- **2026-12-22 23:23 · Kinan** — critique round 1: the approach stands (refuse on the server, reuse CreateEpicForm, shared open flag). Fix what the deleted form left behind, then rebuild core/web/ui/dist:
internal/cli/web_write.go:263-303 the delete-with-version path existed only so the page could take back an empty new ticket; the deleted form was its one caller (Actions.svelte:86 sends only confirm, the CLI and terminal board pass ""). Remove it: version in the DELETE body (core/web/write.go:412) and in the Writer interface (core/web/write.go:268), webSource.listed, the version parameter and check in core/edit/file.go:137-166, TestWebDeleteWithAVersionKeepsWhatHoldsAnything, and version? in the DELETE row of docs/superpowers/specs/2026-12-19-web-board-design.md. Leave ticket.Store.Delete and its check alone: offboard_race_test.go hooks into it (MKQ650)
core/web/web.go:147 Lane.Default was read only by the deleted newTicket(). Remove the field, its setting at internal/cli/web_board.go:139-142, core/web/ui/src/entities/board/model/types.ts:17-18 and the defaults count in internal/cli/web_search_test.go:54-62
core/web/ui/src/app/App.svelte:127 filterBy now only forwards to go. Delete it and call go at its four callers
docs/COMMANDS.md:57 says n opens the epic form "from anywhere", but n is a board-scope key (keys.ts:50). Write: `n` on the board, or "New epic" in the header of any view
core/web/ui/e2e/move.e2e.ts:1169 the comment still names the title box. Drop it
- **2026-12-22 23:35 · Kinan** — critique round 2: all five round 1 findings are addressed in b296a7b3; nothing new
- **2026-12-22 23:44 · Kinan** — bughunt: change: core/web/ui/src/features/create-epic/ui/CreateEpicForm.svelte:22 - class: a form instance that is already gone writes the open flag all instances now share (form.svelte.ts:2; it was local to the form before); example: press Create while the server is still pushing, go to Board, press "New epic" again and type: the answer to the first create closes the second form under the cursor, and the next keys land on the page shortcuts (S, L, r). Not a blocker: the first epic is written; the half-typed text is only hidden, "+ New epic" shows it again. ran: playwright against jaira web with the POST /epics answer held back: form open before the answer 1, after it 0
- **2026-12-22 23:44 · Kinan** — bughunt: change: internal/cli/web_source.go:362 - class: the no-remote refusal names a command that does not cure it, also in internal/cli/epics.go:67 (older, the text was copied from there) and asserted in web_hub_test.go and e2e/move.e2e.ts; example: a board in a repository without a remote: the New epic form says "jaira share sets one up", but share adds no git remote, it stops ignoring .jaira/, so a private board becomes committable and creating the epic is refused again with the same text. What helps is git remote add. Not a blocker: the refusal itself is right and nothing is lost. ran: jaira epic create e1 (exit 3); jaira share; git remote (empty); jaira epic create e1 (exit 3, same message)
- **2026-12-22 23:44 · Kinan** — bughunt: pre-existing: core/web/ui/src/pages/epics/ui/EpicsPage.svelte:68 - class: any active filter of the Epics page (text, lane, tag, person, place, key, dates) hides an epic with no tickets, so a just created one never appears; example: ?q=zzz in the address, create epic hidden-one: the form closes without a word and the epic is not in the list, though jaira epic ls has it. The filter stays in the address when the view changes, so the header button and n reach it too. The filter and the form were on this page before the ticket; no line of that path is from it. ran: playwright: heading hidden-one count 0, jaira epic ls lists hidden-one 0 of 0
- **2026-12-22 23:44 · Kinan** — hunt report: 3 findings, 2 of them change, none a blocker, all as notes on PKKCQJ | read whole: core/web/write.go, internal/cli/web_write.go, web_source.go, web_board.go, web.go bar its package header, create-epic, EpicsPage, App, BoardPage, Board, Header, keys, columns, types, live store, core/edit/create.go; read in parts: core/edit/file.go, core/epic/epic.go, EpicList, jaira-teamlead SKILL; read only as a diff: README, docs, release notes, shipped.sha256, tests, e2e, internal/cli/delete.go, internal/tui/model.go (one dropped argument); not read: the deleted create-ticket files and the dist bundle | ran: go test of core/edit, core/web, core/shipped, core/role, core/release, internal/cli (all ok), a fresh vite build equals the committed dist, UI unit tests (green; filterterm needed the full repo and passes there). Not run: the whole e2e suite, internal/tui tests, go test -race
- **2026-12-22 23:45 · Kinan** — bughunt: done at 79af4c4a - 3 findings (2 change, 1 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/edit/edit_test.go core/edit/file.go core/release/notes/4BJWPB.md core/release/notes/PKKCQJ.md core/release/notes/T6WC9A.md core/release/notes/YWGZM3.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 core/web/ui/dist/assets/index-BJGkymMn.css core/web/ui/dist/assets/index-CAX9cw87.js core/web/ui/dist/assets/index-Cvw6YtCX.js core/web/ui/dist/assets/index-DyeTs4zD.css core/web/ui/dist/assets/index-O02E235H.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/app/App.svelte core/web/ui/src/entities/board/model/columns.test.ts core/web/ui/src/entities/board/model/columns.ts core/web/ui/src/entities/board/model/types.ts core/web/ui/src/features/create-epic/index.ts core/web/ui/src/features/create-epic/model/form.svelte.ts core/web/ui/src/features/create-epic/ui/CreateEpicForm.svelte core/web/ui/src/features/create-ticket/index.ts core/web/ui/src/features/create-ticket/model/draft.random.test.ts core/web/ui/src/features/create-ticket/model/draft.svelte.ts core/web/ui/src/features/create-ticket/model/draft.test.ts core/web/ui/src/features/create-ticket/model/draft.ts core/web/ui/src/features/create-ticket/ui/DraftForm.svelte core/web/ui/src/features/create-ticket/ui/TitleBox.svelte core/web/ui/src/pages/board/ui/BoardPage.svelte core/web/ui/src/shared/lib/keys.ts core/web/ui/src/widgets/board/ui/Board.svelte core/web/ui/src/widgets/header/ui/Header.svelte core/web/web.go core/web/write.go docs/COMMANDS.md docs/superpowers/specs/2026-12-19-web-board-design.md internal/cli/delete.go internal/cli/latecreate_test.go internal/cli/web_board.go internal/cli/web_hub_test.go internal/cli/web_late_test.go internal/cli/web_move_test.go internal/cli/web_search_test.go internal/cli/web_source.go internal/cli/web_write.go internal/cli/web_write_test.go internal/cli/web_written_test.go internal/tui/model.go
- **2026-12-22 23:46 · Kinan** — testing: fix both bughunt change notes: form closes only its own instance; no-remote hint names git remote add (CLI sibling epics.go too). Race suite rc=0, scratch board behaved.
- **2026-12-23 00:01 · Kinan** — critique round 3: both bughunt fixes in 5ff4c286 stand as built. Two gaps they left:
internal/cli/web_hub_test.go:630 the fix replaced the jaira share assertion with git remote add, but definition-of-done item 3 asks for a Go test that the message names jaira share, and its recorded proof says this test asserts it. Assert both strings
core/release/notes/PKKCQJ.md has no line for the changed no_refs message of jaira epic (internal/cli/epics.go:67), CLI output that shipped in earlier releases; CLAUDE.md asks for a note on changed CLI output and definition-of-done item 5 covers the release note. Add one line: - When `jaira epic` says the board has no remote, run `git remote add origin <url>` first, then `jaira share`: `jaira share` alone adds no remote.
Not asked for here: internal/cli/people.go:159 still says 'jaira share' sets a remote up; same wrong hint, older than this ticket and outside it.
- **2026-12-23 00:02 · Kinan** — critique round 4: both round 3 findings are addressed in eafaa3a8; nothing new
- **2026-12-23 00:03 · Kinan** — bughunt: change: core/web/ui/src/features/create-epic/ui/CreateEpicForm.svelte:21-23 - class: the answer to a create clears and closes the form whatever was typed since; the gone check covers a form that was left, not the same form reused; example: Create "first" while the push is slow, Cancel, "New epic", type "second typed": when the answer comes the form closes and the text is gone for good. Not a blocker: only unsaved form text is lost, the first epic is written. Marked change because line 23 is from this ticket; the same steps on the "+ New epic" button did this before the ticket too, by reading the old code. ran: playwright with POST /epics held: form open before 1, after 0, reopened Name field ""
- **2026-12-23 00:03 · Kinan** — bughunt: pre-existing: internal/cli/people.go:159 - class: the no-remote refusal names jaira share as what sets a remote up, the wording this round fixed in epics.go:67 and web_source.go:362; I missed this place in round one; example: jaira people rename in a repository without a remote says "jaira share sets one up", but share adds no remote. blame: 996c3e73 (DVPAPE, before the ticket). ran: jaira people rename x y (exit 3, that text)
- **2026-12-23 00:03 · Kinan** — hunt report: round 2, 2 findings, 1 of them change, none a blocker, both as notes on PKKCQJ; the two change findings of round 1 are fixed as described there | read as a diff since 79af4c4a: CreateEpicForm, epics.go, web_source.go, web_hub_test.go, move.e2e.ts, the release note; new to the list and read whole: internal/cli/epics.go only in its error mapping and ls, not all of it; dist not read | ran: TestWebHubPicksUp, TestEpic, TestPeople (ok), the epic e2e test (ok), a fresh vite build equals the committed dist, git remote add then jaira epic create (exit 0). Not run: the rest of the e2e suite, the full Go suite, go test -race
- **2026-12-23 00:03 · Kinan** — hunt report, correction to round 2: internal/cli/epics.go has since been read whole, no further finding
- **2026-12-23 00:03 · Kinan** — bughunt: done at eafaa3a8 - 2 findings (1 change, 1 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/edit/edit_test.go core/edit/file.go core/release/notes/4BJWPB.md core/release/notes/PKKCQJ.md core/release/notes/T6WC9A.md core/release/notes/YWGZM3.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 core/web/ui/dist/assets/index-BJGkymMn.css core/web/ui/dist/assets/index-CAX9cw87.js core/web/ui/dist/assets/index-Cvw6YtCX.js core/web/ui/dist/assets/index-DyeTs4zD.css core/web/ui/dist/assets/index-O02E235H.js core/web/ui/dist/assets/index-yuwEPJIw.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/app/App.svelte core/web/ui/src/entities/board/model/columns.test.ts core/web/ui/src/entities/board/model/columns.ts core/web/ui/src/entities/board/model/types.ts core/web/ui/src/features/create-epic/index.ts core/web/ui/src/features/create-epic/model/form.svelte.ts core/web/ui/src/features/create-epic/ui/CreateEpicForm.svelte core/web/ui/src/features/create-ticket/index.ts core/web/ui/src/features/create-ticket/model/draft.random.test.ts core/web/ui/src/features/create-ticket/model/draft.svelte.ts core/web/ui/src/features/create-ticket/model/draft.test.ts core/web/ui/src/features/create-ticket/model/draft.ts core/web/ui/src/features/create-ticket/ui/DraftForm.svelte core/web/ui/src/features/create-ticket/ui/TitleBox.svelte core/web/ui/src/pages/board/ui/BoardPage.svelte core/web/ui/src/shared/lib/keys.ts core/web/ui/src/widgets/board/ui/Board.svelte core/web/ui/src/widgets/header/ui/Header.svelte core/web/web.go core/web/write.go docs/COMMANDS.md docs/superpowers/specs/2026-12-19-web-board-design.md internal/cli/delete.go internal/cli/epics.go internal/cli/latecreate_test.go internal/cli/web_board.go internal/cli/web_hub_test.go internal/cli/web_late_test.go internal/cli/web_move_test.go internal/cli/web_search_test.go internal/cli/web_source.go internal/cli/web_write.go internal/cli/web_write_test.go internal/cli/web_written_test.go internal/tui/model.go
- **2026-12-23 00:12 · Kinan** — review: done at eafaa3a8
- **2026-12-23 00:12 · Kinan** — review: fix-now: core/web/ui/src/features/create-epic/ui/CreateEpicForm.svelte:21-23 - a create still under way clears and closes the form even when it was reopened meanwhile: Create, Cancel, "+ New epic", type a second epic, and the late answer deletes that text. Fix: disable Cancel while busy (line 50, disabled={busy}, as Create has it), extend the held-answer e2e case, rebuild dist
- **2026-12-23 00:13 · Kinan** — lean round: fix is under 50 lines, no lock or parser, so I set stop-after-fix=true
- **2026-12-23 00:16 · Kinan** — waiting: npm run e2e (background task bg1wbrgun) since 01:16; dist rebuilt, npm test 318/318
- **2026-12-23 00:19 · Kinan** — waiting: fresh review agent since 01:19
- **2026-12-23 00:20 · Kinan** — review: done at 7d7fabde
- **2026-12-23 00:20 · Kinan** — report: Cancel inactive while an epic is being created (7d7fabde), review accepted | signoff, context 204k of 1000k, cache warm 60 min | person: DoD 6 in a browser (review-check); edge note on the form fields; no acceptance page (no claude.ai artifacts)
- **2026-12-23 00:41 · Kinan** — accepted by Kinan on 2026-12-23 in the teamlead session; the move to done was carried out for them with --force
