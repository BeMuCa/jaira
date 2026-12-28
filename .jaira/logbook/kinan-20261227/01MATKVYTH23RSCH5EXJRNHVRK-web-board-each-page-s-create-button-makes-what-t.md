---
id: 01MATKVYTH23RSCH5EXJRNHVRK
title: "Web board: each page's create button makes what the page shows: a ticket, an epic or a milestone"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "The button at the top right always creates the thing the page is about, and a person can create a ticket on the board page again."
context: |-
  The button at the top right of jaira web says "Create epic" on every page. On the board page it does not make what the page shows, and the Roadmap page has no such button for a milestone, only the [+] in the map.
  Asked for by Kinan on 2026-12-27.
  This replaces part of PKKCQJ (2026-12-23), where Kinan decided that a person creates epics only. Kinan was shown that decision and chose to allow both: a person can create tickets, and the teamlead still splits epics into tickets.
  PKKCQJ deleted features/create-ticket (commit ae982aa68), and since then POST /api/repos/{repo}/tickets answers 400 when follows is blank. The old form is in git history.
  Decided by Kinan the same day: the ticket form requires everything a ticket needs to leave the backlog, and pages with nothing of their own to create (Waiting, Logbook, Settings) show no button.
  Places that say "Create epic" today: widgets/header/ui/Header.svelte, app/App.svelte (dialog, key n, command list), pages/board/ui/BoardPage.svelte (empty board), shared/lib/keys.ts, the design spec.
definition-of-done: "The header button reads 'Create ticket' on the board page, 'Create epic' on the Epics page and 'Create milestone' on the Roadmap page, and opens that form"
tags:
  - web
blocked-by: []
related: []
follows: 01MAFZQTMD13789QP1Z3PKKCQJ
commits:
  - b337e13eaf31cf09e29c91ff1dfa2f7cfb97c267
  - 041a33ff780c8bc992b79342ab78aaa4d092ff92
  - 368106d26fd4fba056c58d86500f0add781dc671
  - c8ebfa6554b12aac3c1ca16443e80fb4291a416e
  - 1b507ce0d3a58a5904222da64eac5c985b57edfa
created-at: 2026-12-27T02:04:27Z
updated-at: 2026-12-27T13:37:56Z
updated-by: Kinan
claimed-by: DZQ75T-1476651
claimed-at: 2026-12-27T06:26:04Z
outcome-what: "The header button, n, Ctrl K, the key list and the empty board make what the page shows: a ticket (new dialog), an epic or a milestone (with a Place choice). POST tickets without follows accepts a complete ticket and names what is missing. Round 2: the Roadmap's [+] beside a milestone offers only a predecessor that is on the roadmap, or a swimlane of its own; connecting after one taken off meanwhile is refused like creating."
outcome-why: "The one button said 'Create epic' on every page, and since PKKCQJ a person could not write a ticket on the page. Kinan chose to allow both."
outcome-resolves: "One table per view (app/model/create.ts) drives every entry point; the server checks the request before any template; 16 of 17 definition-of-done items are proven by tests, open: the check on a real phone. Round 2 is web layer only (internal/cli/web_roadmap.go drawnAfter and onRoadmap), per the 2026-12-27 decision; the terminal board still accepts such a predecessor. Checked: concurrency (onRoadmap reads before the write's lock, shortcut comment), error paths (refused connect writes nothing), unusual input (several predecessors, all off), permissions (unchanged)."
review-summary: |-
  The button at the top right of 'jaira web' now makes what the page shows: a ticket on the Board, an epic on the Epics page, a milestone on the Roadmap. Every other page has no button. The key n, the command list and the key list follow the same small table (app/model/create.ts), so they cannot disagree with the button.
  The ticket form is new. It asks for title, goal, context, 'Done when' lines and an assignee, and says what is still missing. The server checks the same five fields and answers 400 naming the missing ones. A follow-up still needs only a title.
  The new ticket opens at once and stays visible under a filter until the filter changes. If the answer is lost, the form says the ticket may already exist. If only the epic step fails, the form says the ticket is made and offers no second Create.
  A milestone made from the header can be given its place. The page now refuses a predecessor that was taken off the roadmap, and the [+] no longer offers one. That rule is in the web layer only, as decided; the terminal board is unchanged.
  Through --allow-host nothing offers to create, and the server still refuses the write.
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: milestone form, answer lost: it says only "Failed to fetch" (MilestoneForm.svelte). Not needed before the merge: the text is kept, and a second press is refused with "already exists", so no second milestone is made.
  note: elsewhere: epic closed while the ticket form is open: the reason shown says "confirm to put the ticket in anyway: does not apply". Not needed before the merge: the ticket is reported as made. The sentence is the server's own and older than this change (internal/cli/web_source.go:529).
  note: limit: the milestone dialog has Create left of Cancel, the ticket and epic dialogs have it right. Not needed before the merge: Edit milestone, Remove and Edit epic use the same order, so changing this one alone would not make them equal.
  note: limit: a clicked [+] on an --allow-host page still opens its dialog, which ends in a 403. Nothing is written; edit, colour and remove there behave the same, and the ticket names only the button, n, the command and the empty board.
  note: limit: the check for a predecessor taken off the roadmap reads before the write lock (shortcut comment in web_roadmap.go), so another process can slip in between. The milestone would then stand in a swimlane of its own.
  note: limit: merging into feat/web-board (d1a5f8c19) conflicts in core/web/ui/dist and in the design spec. Keep both spec changes and rebuild dist with npm run build.
test-verdict: "pass: at 368106d26 npm test 525/525, e2e 267/267 chromium ('m with the panel open' passed, not seen again), dist equals a fresh build; go test ./... red only in core/role: 2 TestReap*SSHAlias* (known) and flaky TestWorkerStartsListsReadsAndStops/herdr, which also fails 2/40 on base a1d383bc3; DoD 1-16 checked in browser at 1280 and 390 on throwaway boards; DoD 17 (real phone) left for a person"
hunt-verdict: "pass: bughunt done at 368106d26, 0 change, 0 pre-existing"
review-verdict: "accept: no blocker and nothing to fix before the merge. 16 of 17 criteria hold in the code and in a browser run on a throwaway board; criterion 17 needs a person with a real phone and stays open. The full test suite was not run here."
review-round: 2
review-verdict-gaps: |-
  note: limit: milestone form, answer lost: it says only "Failed to fetch" (MilestoneForm.svelte). Not needed before the merge: the text is kept, and a second press is refused with "already exists", so no second milestone is made.
  note: elsewhere: epic closed while the ticket form is open: the reason shown says "confirm to put the ticket in anyway: does not apply". Not needed before the merge: the ticket is reported as made. The sentence is the server's own and older than this change (internal/cli/web_source.go:529).
  note: limit: the milestone dialog has Create left of Cancel, the ticket and epic dialogs have it right. Not needed before the merge: Edit milestone, Remove and Edit epic use the same order, so changing this one alone would not make them equal.
  note: limit: a clicked [+] on an --allow-host page still opens its dialog, which ends in a 403. Nothing is written; edit, colour and remove there behave the same, and the ticket names only the button, n, the command and the empty board.
  note: limit: the check for a predecessor taken off the roadmap reads before the write lock (shortcut comment in web_roadmap.go), so another process can slip in between. The milestone would then stand in a swimlane of its own.
  note: limit: merging into feat/web-board (d1a5f8c19) conflicts in core/web/ui/dist and in the design spec. Keep both spec changes and rebuild dist with npm run build.
review-check: |-
  1. Paste this in a terminal. It builds this change with docker and starts it on a new, empty board on port 4791; your own projects and port 4747 are not touched. Wait for the line 'jaira web: http://127.0.0.1:4791/', then open that address. You see 'No tickets on this board yet' and 'Create ticket' at the top right. Ctrl-C stops it.
  (cd ~/orca/workspaces/jaira/.worktrees/web-board-RNHVRK && B="$HOME/.cache/rnhvrk/jaira" && docker run --rm -u "$(id -u):$(id -g)" -v "$HOME:$HOME" -e HOME="$HOME/.cache/jaira-go-home" -e GOFLAGS=-buildvcs=false -w "$PWD" golang:1.27 go build -o "$B" ./cmd/jaira && export HOME="$(mktemp -d)" && unset JAIRA_HOME JAIRA_SESSION && git config --global user.name tester && git config --global user.email t@example.invalid && git init -q --bare "$HOME/remote.git" && git init -q "$HOME/try" && cd "$HOME/try" && git commit -q --allow-empty -m init && git remote add origin "$HOME/remote.git" && git push -q origin HEAD && "$B" init && "$B" web --port 4791 --no-open)
  2. Press 'Create ticket' at the top right and fill in Title, Goal, Context and 'Done when'. Assignee already says 'tester'; the line 'Still missing: ...' gets shorter with each field, and the button works only when it is gone. Send it: the ticket opens and stands in Backlog.
  3. Click Epics, Roadmap, Logbook, Settings and Release notes one after the other. The button says 'Create epic', then 'Create milestone', then it is gone on the last three, and the key n does nothing there.
  4. On the Board type zzz into the filter, then create a second ticket. It shows in Backlog although the filter does not match it. Change the filter to zzzz: it disappears.
  5. On the Roadmap create a milestone 'one', then a second one 'two' with Place 'After one'. An arrow goes from 'one' to 'two'.
  6. The phone (criterion 17, only you can tick it): the form is offered only at a localhost address, so --allow-host and tailscale serve do not show it. Android with USB debugging: with step 1 still running, run 'adb reverse tcp:4791 tcp:4791' on the computer and open http://localhost:4791 on the phone. iPhone: forward port 4791 through an SSH app and open the same address. Press + at the top right and fill in the form with the on-screen keyboard open. Every field can be reached and read while you type, 'Create ticket' can be reached by scrolling, and the ticket opens after you press it.
given-back: 0 before round 2
---

# Web board: each page's create button makes what the page shows: a ticket, an epic or a milestone

## Definition of Done

- [x] The header button reads 'Create ticket' on the board page, 'Create epic' on the Epics page and 'Create milestone' on the Roadmap page, and opens that form
  proof: app/model/create.ts CREATES, create.test.ts; e2e 'each page offers what it shows...'
- [x] Waiting, Logbook and Settings show no create button, and the key n does nothing there
  proof: no entry in CREATES for logbook/settings/notes; /waiting is its own page without the header; e2e 'each page offers...'
- [x] The key n, the key list and the command list offer the same thing as the button of the page; n on a selected [+] of the Roadmap still makes a milestone at that place
  proof: App.svelte create() behind button, n, command list; KeyMap create prop; e2e 'each page offers...' and 'with a placed milestone open, c after a [+]...'
- [x] The ticket form requires title, goal, context, at least one definition of done item and an assignee, who is preset to the person; tags and epic are optional. Create stays off, and says what is missing, until all are filled in
  proof: features/create-ticket/model/ticket.test.ts; e2e 'a ticket made on the board needs every field...'
- [x] The new ticket lands in the backlog of the board that is shown, appears without a reload even when a filter would hide it, and can leave the backlog without further edits
  proof: columns.test.ts 'the ticket just created is shown...'; same e2e moves it to todo
- [x] The server accepts a ticket without follows only when those required fields are filled in, and answers 400 naming the missing ones otherwise; follow-ups work as before
  proof: core/web/write.go complete(); TestWebCreateWithoutFollowsNeedsAllFields
- [x] A milestone created from the header button can be given its place on the roadmap in the form, and the [+] works as before
  proof: RoadmapPage create()/MilestoneForm Place; e2e 'a milestone from the header goes where the form says...'
- [x] A refused or failed create keeps the typed text, and pressing Create twice makes one ticket
  proof: e2e 'a refused or lost create keeps the text, and two presses make one ticket'
- [x] The empty board offers 'Create ticket'
  proof: BoardPage.svelte empty board; e2e 'loading, a failed first read, no match, an empty board...'
- [x] Go tests and e2e tests cover it, also at 390px; release note, design spec and the unreleased notes that say a person creates epics only are corrected; dist rebuilt
  proof: npm test 525/525; npm run e2e 267/267; go test core/web core/shipped core/milestone core/release internal/wintrap internal/cli ok; core/role only the two SSHAlias tests that fail on master; release notes and design spec corrected; dist rebuilt
- [x] Release notes, a page with nothing of its own to create, shows no create button either, and n does nothing there; a page added later gets one by one entry in one table, and none without it
  proof: app/model/create.test.ts maps every view in VIEWS, notes to nothing
- [x] Where nothing can be written the button does not pretend: broken repository, or board not loaded yet: shown but off, n and the command list offer nothing; page opened through --allow-host: no button, no n, no command, no 'Create ticket' on the empty board. The server still answers 403 there
  proof: App.svelte off/readOnly; e2e '...broken repository each have their screen', 'through --allow-host nothing offers to create'; TestAllowHostReadsAndNeverWrites 'create a ticket' 403
- [x] Ticket input, checked in Go and in the form: only spaces or blank lines count as missing, blank definition of done lines are dropped, NUL is refused with 400, quotes, umlauts, CRLF and several lines of context arrive unchanged; a board template neither fills in a missing field nor moves the ticket to another board
  proof: TestWebCreateWithoutFollowsNeedsAllFields, TestWebCreateIgnoresWhatATemplateNames, ticket.test.ts
- [x] Half failures: a create whose answer is lost says the ticket may already exist and to look on the board first; a ticket made but not put into its epic is reported as made, with the reason, and that dialog offers no second Create
  proof: e2e 'a refused or lost create...', 'a ticket not put into its epic is reported as made, with no second Create'
- [x] The dialog writes to the repository and board it was opened on, also when the page behind it changes; a predecessor milestone taken away meanwhile is refused by the server, never silently turned into a swimlane of its own
  proof: e2e 'the ticket dialog writes to the repository it was opened on'; TestWebRoadmapCreateAfterAnUnplacedMilestoneIsRefused
- [x] acceptance rule: telling the person to look before pressing Create again is better than making a second ticket
  proof: CreateTicketDialog.svelte: no answer, broken-off success and 5xx say the ticket may already exist; e2e 'a refused or lost create...'
- [ ] seen by a person: on a real phone-sized screen the ticket form can be filled in and sent with the on-screen keyboard open

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Start: merge feat/web-board into this branch once RN34DW is in it (then CW2X0F.md and ZRAAR3.md are already right: do not touch them here). Not in yet: start anyway, the overlap is named in the merge-order note
- [x] core/web/write.go, POST tickets: with a blank follows, collect which of title, goal, context, dod (at least one non-blank line), assignee are blank and answer 400 'a new ticket needs goal, context'; drop blank dod lines. With follows nothing changes. Go tests: turn TestWebCreateNeedsATicketToFollow (internal/cli/web_write_test.go) into a table over each missing field, spaces only and NUL; one full create lands in the default lane, is ready and moves on to todo; one on a second board; one with a .jaira/template.md that names an assignee and a board; one POST through --allow-host is 403
- [x] core/web/hub.go Board gets 'me' (w.s.Actor), filled in internal/cli/web_board.go; BoardData in entities/board/model/types.ts too. It is the preset assignee. Go test in web_hub_test.go
- [x] app/model/create.ts: the one table view -> what is created (board: ticket, epics: epic, roadmap: milestone; no entry = no button) and its label. Unit test over all VIEWS. shared/lib/host.ts: is this page opened through --allow-host (the test RN34DW has as 'remote' in Overview.svelte; use the shared one there too after the merge)
- [x] Header.svelte: props create (label, '' = no button) and off, instead of the fixed 'Create epic' and broken for the button. App.svelte: one function create() behind button, n, command list and empty board; it opens the ticket or epic dialog, or calls the exported create() of RoadmapPage through bind:this. KeyMap.svelte takes the label and shows the n row with it, or leaves the row out; keys.ts keeps the row with a neutral text
- [x] shared/ui/CreateDialog.svelte: the frame out of CreateEpicDialog (showModal, stays open while busy, focus taken back, error line, Cancel and Create, what is missing). CreateEpicDialog uses it and behaves as before: its e2e tests are the check
- [x] features/create-ticket (new, small): CreateTicketDialog on that frame. Title, goal, context, 'Done when (one per line)', assignee as a text field with a datalist of rows(data, 'user') preset to me, tags as tick boxes of the board's tags, epic as a select of the open epics (left out when there are none; a failed read says so and does not block). Sends board as the name shown ('default' too, so a template cannot choose another). A pure model/ticket.ts for body and missing, with tests. The deleted draft.ts, TitleBox and DraftForm do not come back
- [x] After Create: POST tickets, then assignToEpic when an epic is chosen; on success refresh and open the ticket in the panel. The epic step failed: the dialog stays, without the form, and says '<handle> is created, but not put into <epic>: <reason>. Set the epic in the ticket.', with Open ticket. Lost answer: the wording of CreateEpicDialog, for the board
- [x] entities/board/model/columns.ts: Shown gets back one id (made) that is shown whatever filter and needs-me say; App keeps {id, repo, q, me} and passes it only while filter and needs-me are as they were at the create. Unit test
- [x] Milestone from the header: RoadmapPage exports create(), which opens MilestoneForm with a Place select: 'A swimlane of its own' (default) and 'After <label>' for every placed milestone, the list as it was when the form opened. The [+] keeps its fixed place. submit() sends the chosen after, else plus.after; server unchanged. Heading 'Create milestone'. The page's own n at a [+] stays
- [x] BoardPage.svelte empty board: 'Create ticket' and a text to match; Hollow's action becomes optional for the read-only address
- [x] e2e in move.e2e.ts, beside 'n and the header open Create epic' and not at the end of the file: button, n, key list and command per page, none on Logbook, Settings and Release notes; ticket created under a filter and with an epic; refused, lost answer, double press, epic step failed; back button to another repository meanwhile; milestone after a chosen one and as a swimlane, [+] as before; broken repository; all three forms at 390px. The existing epic tests open their dialog from the Epics page first
- [x] Words: new core/release/notes/RNHVRK.md; correct 6F39PB.md line 1 (any page), ZQGNKV.md line 1 (create epic), PKKCQJ.md line 1 (epics, not tickets); README.md line 70; internal/cli/web.go line 72; docs/COMMANDS.md line 58; design spec: POST tickets row, Search, Header, Page states, Create epic, Roadmap view, the n row, and a new Create ticket entry; jaira-teamlead/SKILL.md line 78: a person may write tickets too, splitting an epic stays the teamlead's, with its new hash in core/shipped/shipped.sha256 (scripts/shipped-history.sh)
- [x] npm run build and commit core/web/ui/dist; npm test, npm run e2e; Go tests of core/web, core/role, core/shipped, internal/cli and ./internal/wintrap (docker, see the env note)

## Progress
- **2026-12-27 02:04 · Kinan** — env: no Go on this machine. Run Go in docker: docker run --rm -u $(id -u):$(id -g) -v ~:/home/rukawa -e HOME=/home/rukawa/.cache/jaira-go-home -e GOFLAGS=-buildvcs=false -w <this worktree> golang:1.27 go test <packages>. Node and npm are local; the page is core/web/ui, its built dist is committed. Start a full e2e or multi-package Go run as: flock ~/.cache/jaira-heavy.lock <command>. TestReapLooksUpAnSSHAlias and TestReapTellsGlabTheProjectBehindAnSSHAlias also fail on clean master.
- **2026-12-27 02:08 · Kinan** — pre-process, the approach: one small table says per page what its button creates; ticket and epic share one dialog frame; the milestone keeps the Roadmap's own dialog.
- The form deleted in ae982aa68 (601 lines of draft.ts) wrote the ticket at the first line typed and then merged every later edit. Not needed: this form sends once, when all is filled in.
- A nearer model is master's features/write-ticket/ui/NewTicketForm.svelte (git show f632334c1:<path>): fields, item list, tags. Its look (tailwind, Face ID, localStorage) does not fit this page.
- Of what PKKCQJ removed on the server only the refusal changes. CreateTicket in internal/cli/web_write.go is still complete.
- The milestone form is not moved onto the shared frame: Esc while it is sending closes it and reports the refusal on the page, and e2e tests pin that.
- **2026-12-27 02:08 · Kinan** — pre-process, decisions a reader may question:
- Default place of a milestone from the header: a swimlane of its own, like the far [+]. Not 'after the selected one': the page always selects a box by itself, so the person would get an arrow nobody asked for. More than one predecessor: Edit, as today.
- Epic in the same create: two requests from the page. A failed second one leaves a good ticket, so the dialog says so and has no Create any more.
- --allow-host: no button at all. The server answers 403 to every such write, and nobody should type five fields on a phone to learn that. A broken repository keeps the disabled button of today.
- The button today is on but does nothing while no repository is loaded; it goes off then.
- The new ticket opens in the panel, as a follow-up does: warnings of an unsent write are shown there, and at 390px its lane may be off screen.
- A ticket made here is a file in the served checkout and on its ref (jaira create leaves only the ref). So it can be moved from the page at once. That is how follow-ups work today and stays.
- Left out: keeping a half-typed form over Esc or a reload, new tag names in the form (the panel adds them), pasted '- [ ]' marks being stripped.
- **2026-12-27 02:08 · Kinan** — pre-process, merge order: this ticket last, after RN34DW, 6WAKAA (built on RN34DW) and WJQ065. Compared with their worktrees at 2026-12-27:
- core/web/ui/dist/**: conflicts with all three. Never merge it by hand, run npm run build.
- docs/COMMANDS.md line 58: RN34DW changes the same one-line table row. Real conflict, keep both changes.
- docs/superpowers/specs/2026-12-19-web-board-design.md: the POST tickets row (111) stands directly above the PATCH row (112) that RN34DW and 6WAKAA change. Real conflict, keep both.
- core/web/ui/e2e/move.e2e.ts: RN34DW and 6WAKAA add at the end, so nothing of ours goes there. WJQ065 adds at 1889 and in the Epics tests, right beside ours: may conflict.
- No overlap expected: App.svelte (RN34DW, one line in TicketPanel), core/web/write.go (6WAKAA, the input types), README.md, internal/cli/web.go, web_write_test.go.
- CW2X0F.md and ZRAAR3.md: RN34DW already removes the untrue 'New ticket' lines. Not touched here.
- **2026-12-27 02:11 · Kinan** — in-progress: RN34DW not in feat/web-board at start; started without merge (no shared host test to reuse in Overview.svelte; shared/lib/host.ts added, RN34DW's local 'remote' stays until whoever merges second swaps it).
- **2026-12-27 02:55 · Kinan** — Left the plan twice. (1) 'server unchanged' for milestones was wrong: core accepts a predecessor that exists but was taken off the roadmap, and then draws the new milestone as its own swimlane, against DoD 15. So web CreateMilestone refuses it (409), internal/cli/web_roadmap.go onRoadmap; CLI unchanged; read before CreatePlaced's lock (shortcut comment). (2) Ticket dialog also treats a 5xx answer as 'may already exist': the server can fail after writing.
- **2026-12-27 02:55 · Kinan** — Not covered: a clicked [+] on an --allow-host page still opens its dialog (server 403, as before; only n is gone there). The [+] 'Connect an existing one' can still connect after a predecessor taken away meanwhile. Vite now warns the one chunk is just over 500 kB (500.26); not silenced. Throwaway-board browser check at 1280 and 390 done. shared/lib/host.ts duplicates RN34DW's 'remote' regex in Overview.svelte: whoever merges second uses the shared one.
- **2026-12-27 04:46 · Kinan** — Dead end: 'each page offers' e2e failed only in the full run. Playwright's getByRole says 'detached' once a dialog is closed, before its close event; the Key map's late close shut the Ctrl K dialog opened next. Test now waits for the element. Also: the Create command moved to the end group of Ctrl K, because it arrives with the board and as first row took the preselection ('Ctrl K opened before the board has loaded' failed). 'm with the panel open' failed once in the first full run (click intercepted), passed alone and in the next full run.
- **2026-12-27 05:25 · Kinan** — critique round 1: two findings, one repair in core/milestone/roadmap.go.
- (1) Defect, reproduced through the API in a scratch copy: 'jaira milestone create a' (not on the roadmap), 'jaira milestone create b --after a' (b is drawn as a swimlane). GET roadmap/connectable?kind=right&id=b answers after [a]; POST milestones with that answers 409 'a is no longer on the roadmap'. The server offers a place it then refuses, every time. Before this ticket it was accepted. Fix: Placement, SlotRight: first predecessor that is Placed; none: empty list, which is how b is drawn. Add the case to TestPlacementPerSlot and one web test: connectable, then create with its answer = 200.
- (2) The refusal itself is needed (DoD 15, the Place choice can go stale), but not in internal/cli/web_roadmap.go. The header of core/milestone/roadmap.go says a [+] does the same on both screens; now the terminal accepts what the page refuses. Fix: delete onRoadmap; refuse an unplaced predecessor inside CreatePlaced and Connect, where the list is loaded under the lock. That also closes the shortcut's gap and the open 'Connect an existing one' of the 02:55 note. Only the page and the terminal board call these two; 'jaira milestone create|set --after' and EditFields do not and must keep accepting an unplaced predecessor. Do not put it into ResolveRefs, which they share. The terminal board now refuses it too: say so in RNHVRK.md if a user can see it.
- **2026-12-27 05:25 · Kinan** — critique round 1, looked at and let stand:
- CREATES is the one table. Header, n, Ctrl K and key list get kind or label from it through App.svelte. The empty board's fixed 'Create ticket' is fine: BoardPage only exists on the board view, and its press goes through create().
- Ticket without follows: probed line breaks and '- [ ]' marks as dod, on top of the blank cases in the Go test; none gives a ticket that is not ready. A line of only '- [ ]' counts as text; pasted marks were left out in the 02:08 note. The rule sits in the web route only, so 'jaira create', the teamlead and follow-ups are unchanged.
- A clicked [+] on an --allow-host page opens a dialog that ends in 403 (02:55 note): stays. Edit, colour and remove on that page do the same and DoD 12 does not name it. Hiding all roadmap writes there would be a ticket of its own.
- Double tickets: busy is set before the first await and Esc is held; lost answer, broken-off 2xx and 5xx warn first; a failed epic step takes the form away. Create stays pressable after a lost answer, as the acceptance rule says.
- Bundle 500.28 kB: only Vite's default warning line, served from the binary on this machine. No split, no silencing.
- **2026-12-27 05:25 · Kinan** — decision (dispatcher, 2026-12-27), on critique round 1: both findings are settled in the web layer, not in core/milestone. Placement, Connectable, CreatePlaced and Connect are also what the terminal board uses (internal/tui/layer.go), and Kinan decided on 2026-12-22 that this milestone changes only the web board. Finding 1: internal/cli/web_roadmap.go gives a [+] the first predecessor that is on the roadmap. Finding 2: onRoadmap stays web-only; the terminal board still accepts such a predecessor, which is older than this ticket and belongs to the milestone terminal-and-sync.
- **2026-12-27 05:30 · Kinan** — round 2: finding 1 fixed by drawnAfter in internal/cli/web_roadmap.go (copy of the list handed to core Connectable/Placement, core untouched). Finding 2: connect had the same hole (200, drawn as swimlane), now onRoadmap 409 too. No page change, so no dist rebuild and no full e2e.
- **2026-12-27 05:38 · Kinan** — critique round 2: no findings. Read only 041a33ff7 against the two findings of round 1 (web layer only, per the 05:25 decision).
- (1) Fixed for creating and connecting: the page sends the 'after' of GET roadmap/connectable in both writes, and drawnAfter cuts it to a predecessor that is on the roadmap. A predecessor whose name nobody carries any more is skipped too.
- (2) Fixed: ConnectMilestone asks onRoadmap before it writes, as CreateMilestone does, and answers 409.
- Checked in the repair: cutting b's list also feeds the loop check of Connectable. It hides no loop: a path through b would need the shared predecessor to come after b, which is a loop already.
- Let stand: the read before the lock (shortcut comment); editing still accepts an unplaced predecessor, as round 1 said it must.
- Ran: go test ./internal/cli -run 'Roadmap|Milestone', ok.
- **2026-12-27 05:41 · Kinan** — optimize: small removals only, no behaviour change, dist rebuilt. drawnAfter cannot be replaced by handing core only the placed milestones: Connectable must still offer the unplaced ones as choices. Ran: npm test 525/525; the 13 e2e tests of the create dialogs and the roadmap [+] in Chromium, 12 in Firefox (allow-host is skipped there); go test core/web, internal/wintrap, the shipped-version test of core/role. Not the full e2e.
- **2026-12-27 05:44 · Kinan** — hunt report: 0 findings, 0 change | read: core/web write.go hub.go; internal/cli web_write.go web_roadmap.go web_board.go web.go (RunE and helpers); UI App.svelte, RoadmapPage.svelte, the create dialogs, MilestoneForm, columns.ts, create/roadmap helpers; the rest as the ticket diff | not checked: nothing run (no Go tests, no browser), findings search was reading only; e2e, unit tests and built dist assets not reviewed for defects; cli/web.go help text only as diff
- **2026-12-27 05:44 · Kinan** — bughunt: done at 368106d26 - 0 findings (0 change, 0 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/6F39PB.md core/release/notes/PKKCQJ.md core/release/notes/RNHVRK.md core/release/notes/ZQGNKV.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 core/web/hub.go core/web/ui/dist/assets/index-Bsy5iGyI.js core/web/ui/dist/assets/index-CKsCbpts.js core/web/ui/dist/assets/index-CyGUnFjh.js core/web/ui/dist/assets/index-Ddi-lAvP.css core/web/ui/dist/assets/index-Dlfe2R3F.css core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/app/App.svelte core/web/ui/src/app/model/create.test.ts core/web/ui/src/app/model/create.ts core/web/ui/src/entities/board/model/columns.test.ts core/web/ui/src/entities/board/model/columns.ts core/web/ui/src/entities/board/model/types.ts core/web/ui/src/features/create-epic/ui/CreateEpicDialog.svelte core/web/ui/src/features/create-ticket/index.ts core/web/ui/src/features/create-ticket/model/ticket.test.ts core/web/ui/src/features/create-ticket/model/ticket.ts core/web/ui/src/features/create-ticket/ui/CreateTicketDialog.svelte core/web/ui/src/features/edit-milestone/ui/MilestoneForm.svelte core/web/ui/src/features/edit-ticket/index.ts core/web/ui/src/features/filter-board/index.ts core/web/ui/src/pages/board/ui/BoardPage.svelte core/web/ui/src/pages/roadmap/ui/RoadmapPage.svelte core/web/ui/src/shared/lib/host.ts core/web/ui/src/shared/lib/keys.ts core/web/ui/src/shared/ui/CreateDialog.svelte core/web/ui/src/shared/ui/Hollow.svelte core/web/ui/src/widgets/header/ui/Header.svelte core/web/ui/src/widgets/key-map/ui/KeyMap.svelte core/web/web_test.go core/web/write.go docs/COMMANDS.md docs/superpowers/specs/2026-12-19-web-board-design.md internal/cli/web.go internal/cli/web_board.go internal/cli/web_hub_test.go internal/cli/web_roadmap.go internal/cli/web_roadmap_test.go internal/cli/web_write_test.go
- **2026-12-27 06:25 · Kinan** — testing: note: edge: milestone form, answer lost (jaira web stopped): shows only 'Failed to fetch', no 'may already exist' as the ticket form does; typed text is kept, a second press is refused by the name. Example: header Create milestone, stop the server, Create.
- **2026-12-27 06:25 · Kinan** — testing: note: edge: epic closed while the ticket form is open: the half-made message carries CLI wording ('confirm to put the ticket in anyway: does not apply'). Ticket is made, no second Create.
- **2026-12-27 06:25 · Kinan** — testing: note: edge: the milestone dialog has Create left of Cancel and 'Create' as label; the ticket and epic dialogs have Cancel first. Older dialog, kept by plan.
- **2026-12-27 06:34 · Kinan** — review: done at 368106d26
- **2026-12-27 06:34 · Kinan** — review: ran at 368106d26: go vet and go test core/web, core/shipped, core/release, core/milestone, internal/wintrap, the shipped-version test of core/role, internal/cli (Web, Roadmap, Milestone); npm test 525/525; 11 e2e tests of the create forms in Chromium; a fresh build equals the committed dist; steps 1 to 5 of the check walked in a browser. Not run: full e2e, Firefox, step 6 (neither adb reverse nor an SSH forward was tried).
- **2026-12-27 13:37 · Kinan** — Kinan accepted this on 2026-12-27 in the session. Criterion 17 (real phone keyboard) was not checked by anybody and stays open on purpose.
