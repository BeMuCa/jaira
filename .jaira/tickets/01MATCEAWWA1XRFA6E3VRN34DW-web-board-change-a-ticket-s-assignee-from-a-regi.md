---
id: 01MATCEAWWA1XRFA6E3VRN34DW
title: "Web board: change a ticket's assignee from a registered phone, and on a ref-only ticket"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "A person can change the assignee of an open ticket in jaira web from a registered phone, and on this computer also when the ticket is only on its ref"
context: |-
  Wrong today: feat/web-board cannot change an assignee from a phone, or of a ticket that is only on its ref. Upstream master can (ZRAAR3, CW2X0F).
  Why: the merge of master f632334c1 kept the web board's pages; the page these lived on went away. Nobody decided to drop them.
  Kinan approved bringing it back on 2026-12-27. Plan: ~/.claude/plans/why-are-this-removed-delightful-fairy.md (Part 1).
  Still on the branch, unused: core/phone/change.go Store.Carry, core/refsync Syncer.Rewrite, sign(..., 'change', ...) in core/web/ui/src/entities/phone.
  Copy from f632334c1: handleChange (core/web/phone.go), SetAssignee (internal/cli/web_write.go), core/web/change_test.go.
  Out: the New ticket form and /api/form stay removed (PKKCQJ: people create epics, not tickets).
definition-of-done: "POST /api/changes takes a signed 'assign' change from a registered phone and writes it; 'create' and every other kind is refused, covered by tests including unregistered phone, no Face ID, other origin and sent twice"
tags:
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-26T23:54:41Z
updated-at: 2026-12-27T01:59:06.001Z
updated-by: Kinan
claimed-by: DZQ75T-4063099
claimed-at: 2026-12-27T00:48:09Z
outcome-what: "New edit.Assign writes the assignee on a file or, ref-only, on the ref (core/edit/assign.go). PATCH with only assignee uses it; POST /api/changes takes a signed 'assign' from a registered phone and nothing else (core/web/phone.go). The ticket panel offers the box on ref-only tickets with proposed names; through --allow-host it shows the name, 'Unlock with Face ID to change it' and Save (PhoneAssignee.svelte). Release notes CW2X0F, ZRAAR3, RN34DW, PHONE.md, design spec, README, COMMANDS.md, help text; dist rebuilt. Round 2: names come from rows() of filter-board (people.ts and its test deleted), the project key is a prop, assign.go calls CleanLine; the e2e now covers the linked worktree."
outcome-why: "The merge of master f632334c1 kept the web board's pages, so assigning from a phone and on a ref-only ticket was gone without anybody deciding it."
outcome-resolves: "DoD 1-4 and 6-8 met and proven on the items. Round 2 run: go test core/edit, core/web, core/phone, core/refsync, internal/cli, internal/wintrap, the core/role check, go vet and gofmt on core/edit (all ok, docker golang:1.27), npm test 521/521, npm run e2e 260/260 under the shared lock. Checked: proposed names unchanged, linked worktree says where to write and offers no Unlock. Open: DoD 5 asks for go test ./..., left to the final run before acceptance; DoD 9 is for a person on a real phone."
review-summary: |-
  core/web/ui/src/features/edit-ticket/model/people.ts lists assignees and creators once whatever the case; rows(data, "user") in features/filter-board/model/rows.ts already does that and is tested. Export rows from features/filter-board/index.ts, use rows(data, "user").map((r) => r.value) in widgets/ticket-panel/ui/Overview.svelte, delete people.ts, people.test.ts and the peopleOf export.
  core/web/ui/src/features/edit-ticket/ui/PhoneAssignee.svelte load() fetches /api/repos on mount and on every return to the page only to learn whether the board is a linked worktree; App.svelte already holds it live as repoInfo (repoInfo.project). Hand it down through TicketPanel and Overview as a prop and drop the request and the RepoInfo import.
  core/edit/assign.go calls CleanText, then foldLine; CleanLine in core/edit/edit.go is exactly those two. Call CleanLine(ticket.FieldAssignee, name).
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Web board: change a ticket's assignee from a registered phone, and on a ref-only ticket

## Definition of Done

- [x] POST /api/changes takes a signed 'assign' change from a registered phone and writes it; 'create' and every other kind is refused, covered by tests including unregistered phone, no Face ID, other origin and sent twice
  proof: core/web/change_test.go TestAPhoneGivesATicketToSomebodyOnce, TestAChangeThatDoesNotHoldWritesNothing ('create' refused), TestOnlyARegisteredPhoneAfterFaceIDWrites; web_test.go TestThePhonesPathsAnswerToAProofOnly (other origin)
- [x] The assignee of a ref-only ticket can be changed in the ticket panel without jaira pull; somebody else having changed it meanwhile answers 409 and writes nothing
  proof: internal/cli/web_write_test.go TestWebAssigneeThatCannotBeWrittenSaysSo (409, ref unmoved), TestWebSetsTheAssigneeInAFileAndOnARef (no file); e2e 'the assignee of a ticket on its ref is changed without a pull'
- [x] Through --allow-host the panel shows the assignee with an Unlock with Face ID button and sends the change signed; every other field stays read only
  proof: core/web/ui/src/features/edit-ticket/ui/PhoneAssignee.svelte; e2e 'the assignee of a ticket on its ref ...' (Unlock button, no assignee box); guard() 403: core/web/hub_test.go TestHubAllowHostReadsEveryProjectAndNeverWrites
- [x] Release notes CW2X0F and ZRAAR3 describe only what the branch does; docs/PHONE.md and the web-board design spec say how it works
  proof: core/release/notes/CW2X0F.md, ZRAAR3.md; docs/PHONE.md 'Change an assignee'; docs/superpowers/specs/2026-12-19-web-board-design.md POST /p/{key}/api/changes
- [ ] go test ./... (only the two TestReap*SSHAlias* failures that master has), npm test, npm run e2e pass and core/web/ui/dist is rebuilt
- [x] Assignee input: empty (nobody), alias, CRLF or line break (folded to one line), NUL refused, a very long name, a name with quotes or umlauts; the same result on a file and on a ref-only ticket, covered by tests
  proof: internal/cli/web_write_test.go TestWebSetsTheAssigneeInAFileAndOnARef (input table, NUL 400)
- [x] Two writers and half failures: a write of another clone between read and write answers 409; a refused push or an unreachable remote leaves the ref-only ticket unchanged and says so; an answer lost on the way and pressed again writes once
  proof: internal/cli/web_write_test.go TestWebAssigneeThatCannotBeWrittenSaysSo; core/web/change_test.go (sent twice: made)
- [x] Permissions: through --allow-host PATCH tickets/{id} still answers 403, and a change signed for another project is refused, covered by tests
  proof: core/web/hub_test.go TestHubAllowHostReadsEveryProjectAndNeverWrites (PATCH 403); core/web/change_test.go (signed for another project)
- [ ] seen by a person: on a registered phone through Tailscale (HTTPS), open a ticket under Board, unlock with Face ID, change the assignee, and see the new name there and on the computer

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/edit: new Assign(store, syncer, people, id, name, was *string, ifVersion): a ticket with a file goes through Store.Mutate, one only on its ref through Syncer.Rewrite, both with one callback (stale version, rejected, Writable, 'was' compared by canonical name, CleanText, foldLine, Canonical, setReady). Share the error switch of rejectOnRef (race, unsent, not found, no remote) instead of copying it
- [x] internal/cli/web_write.go: PatchTicket with only assignee set calls edit.Assign with p.Version; every other patch stays on edit.Patch, so a ref-only ticket still refuses goal, title and the rest. For a ref-only write return a nil Written: the answer is then read by id and keeps on-ref-only. New webSource.SetAssignee(id, assignee, was) for the phone, under begin() like Reject
- [x] Go tests in internal/cli/web_write_test.go (port TestThePageSetsTheAssignee, TestAnAssigneeThatCannotBeWrittenSaysSo): ref-only by version 200 without a file here, changed meanwhile in another clone 409 and nothing written, alias stored as canonical name, NUL refused, assignee together with goal on a ref-only ticket 409, rejected 409, push denied and offline write nothing
- [x] core/web: add SetAssignee to the Source interface (the server behind /p/{key}/api has a Source and no Writer), handleChange in phone.go for kind 'assign' only, strict body, POST /api/changes behind s.signed, path in signedPaths; takeRecorded then pushNow as the other writes do; a phone refusal answers its kind, MadeBefore answers made or before
- [x] core/web/change_test.go ported for assign: valid, sent twice (made), same number with other content (before), unregistered phone, posing phone, no Face ID, other site, signed for another project, unknown field, missing ticket or assignee, and 'create' refused without a write; add /api/changes to the origin table in web_test.go and to TestHubAllowHostReadsEveryProjectAndNeverWrites, with PATCH tickets/{id} still 403 there
- [x] places.json and places.ts: action 'assignee' for board and ref; places.test.ts; row {assignee, PATCH, {assignee: x}} in internal/cli/web_places_test.go; the read-only text for a ref says that the assignee can be changed all the same
- [x] SavedText: optional suggest list rendered as <datalist>; Overview: the assignee field follows takes(ticket, 'assignee'), names from the assignees and creators of data.tickets, deduplicated without case, by a small tested function
- [x] Phone transport: usePhone().load(project) and a request under /p/{repo} that does not need useProject (only /waiting sets that); Refused carries 'made' from a 409; signed assign call with a timeout that takes 'made' as success and keeps the change number until the outcome is known
- [x] PhoneAssignee.svelte in features/edit-ticket, shown in Overview when location.hostname is not loopback and the ticket takes 'assignee': the name; locked: button 'Unlock with Face ID to change it', called straight in the tap; no phone registered or no HTTPS: the name and one line how to register; unlocked: input with the same datalist and Save. Write through act() and re-read the ticket after it, after a refusal too
- [x] e2e in core/web/ui/e2e/move.e2e.ts: a board with a bare remote, change the assignee of a ref-only ticket on the computer and find it on the ref with no file here; the page under --allow-host with /p/*/api/phone stubbed shows the name and the Unlock button and no editable assignee box
- [x] Release notes: CW2X0F delete line 1 and take 'and not from a phone, where the page still only reads' out of line 2, keep lines 3 and 4 (checked, both true here); ZRAAR3 keep only the assignee line, worded for the ticket panel, delete the three about New ticket. Leave N5VFPB to the list-view ticket
- [x] Docs: docs/PHONE.md (how to change an assignee; 'writing stays refused' gets its exception; What protects it), design spec (POST /p/{key}/api/changes, PATCH row: assignee also on a ref-only ticket), README.md and docs/COMMANDS.md where they list what a phone may write, comments of Server.AllowHost if they no longer hold
- [x] npm run build and commit core/web/ui/dist with the source; npm test, npm run e2e, the Go tests of the touched packages (core/edit, core/web, core/phone, core/refsync, internal/cli) and the two commands of .jaira/tests-always

## Progress
- **2026-12-26 23:55 · Kinan** — env: no local Go. Run it as: docker run --rm -u $(id -u):$(id -g) -v ~:/home/rukawa -e HOME=/home/rukawa/.cache/jaira-go-home -e GOFLAGS=-buildvcs=false -w ~/orca/workspaces/jaira/.worktrees/web-board-RN34DW golang:1.27 go test ./... ; node/npm are local, page lives in core/web/ui. Ticket branch feat/rn34dw, worktree ~/orca/workspaces/jaira/.worktrees/web-board-RN34DW; it merges into feat/web-board, no PR per ticket.
- **2026-12-26 23:58 · Kinan** — pre-process: Part 1 of the plan file checked against a1d383bc3. Corrections:
1. handleChange cannot use Writer: /p/{key}/api is served by web.Server, which has a Source and no Writer. SetAssignee goes on Source; the PATCH route needs no new Writer method.
2. PATCH needs no 'was'. The page already sends the version it read, Rewrite fetches first, and drafts.ts re-reads on 409 and shows a conflict. Only the signed phone body carries 'was'.
3. edit.Patch cannot write a ref-only ticket (Store.Mutate answers ErrOnRefOnly) and its helpers setReady, stale and foldLine are private to core/edit, so the shared write belongs there, not in internal/cli.
4. webErr does not know ErrRaceLost, ErrUnsent or ErrOffline: a lost race would answer 500. rejectOnRef in core/edit/file.go already maps them; share that.
5. usePhone reads /api/phone through projectRequest, which throws 'no project is chosen' on the board page: only /waiting calls useProject. The repo key and the project key are the same function (web.ProjectKey), so /p/{repo} works. Refused has lost its 'made' field and needs it back.
6. CW2X0F line 2 is not true again as it stands: it ends 'and not from a phone, where the page still only reads'. ZRAAR3 line 4 (the form keeps what was typed) goes too.
- **2026-12-26 23:58 · Kinan** — pre-process: decisions.
- 'every other field stays read only' is met by the server: guard() answers 403 to every unsigned write through --allow-host. The panel does not know that today and still draws the other boxes as editable there; a save then fails with 'this address only reads'. The plan file says all other fields stay as they are, so this ticket does not change them. Hiding them would touch every control of the panel and is a ticket of its own.
- SetAssignee holds w.mu over the network trip of a ref-only write, as Reject does. Master released it and ran the store outside the lock; here every store call is serialised on w.mu. Cost: a slow remote holds up that one board meanwhile.
- The full Face ID press cannot run in e2e over plain HTTP (OriginOf wants https); the Go tests sign with core/phone/phonetest, the page is checked up to the Unlock button, the rest is the item for a person.
- **2026-12-27 00:22 · Kinan** — in-progress: full Face ID press verified once with a throwaway Playwright script (CDP virtual authenticator, https://board.test routed to loopback, not committed): ref-only ticket written, lost answer written once, somebody else's assignee 409. e2e in move.e2e.ts needs channel 'chromium': the headless shell ignores --unsafely-treat-insecure-origin-as-secure. Plan note 5 was wrong: repo key and project key differ for a linked worktree, so PhoneAssignee offers no write there.
- **2026-12-27 00:49 · Kinan** — critique: round 1, whole diff read; three findings, all code that exists already.
- core/web/ui/src/features/edit-ticket/model/people.ts lists assignees and creators once whatever the case; rows(data, "user") in features/filter-board/model/rows.ts already does that and is tested. Export rows from features/filter-board/index.ts, use rows(data, "user").map((r) => r.value) in widgets/ticket-panel/ui/Overview.svelte, delete people.ts, people.test.ts and the peopleOf export.
- core/web/ui/src/features/edit-ticket/ui/PhoneAssignee.svelte load() fetches /api/repos on mount and on every return to the page only to learn whether the board is a linked worktree; App.svelte already holds it live as repoInfo (repoInfo.project). Hand it down through TicketPanel and Overview as a prop and drop the request and the RepoInfo import.
- core/edit/assign.go calls CleanText, then foldLine; CleanLine in core/edit/edit.go is exactly those two. Call CleanLine(ticket.FieldAssignee, name).
- **2026-12-27 00:49 · Kinan** — critique: let stand, do not raise again.
- Linked worktree without a phone write: accepted. A signature names the project, which is the main checkout; written from there, the ticket's file in the worktree would fall behind. The panel says 'open the board of the main checkout' and docs/PHONE.md says it too.
- Syncer.Rewrite skips assigned-by, the end of the handover fields and hiding the home directory: may wait for 6WAKAA (its plan step 1 and a definition-of-done item of its own), which fixes it in the shared code. A second fix here would only collide with it.
  Effect until then: a ticket reassigned on its ref keeps the old assigned-by and handover note, so the inbox can name the wrong sender, or show nothing when the old assigned-by is the receiver.
  Condition: RN34DW must not reach master without 6WAKAA. If 6WAKAA is dropped or leaves the pull request, this fix comes back here.
- The other boxes look editable through --allow-host and w.mu is held over the network trip: decided in the pre-process notes.
- edit.Assign beside edit.Patch: Patch cannot write a ref, and 6WAKAA moves Assign onto the shared edit.Write.
- **2026-12-27 01:59 · Kinan** — in-progress round 2: the three critique findings are fixed (people.ts gone, rows() used with logbook dropped and sorted by name, so the proposed names are unchanged: compared old and new on 20000 random boards, throwaway; project key passed down from App.svelte, no /api/repos in PhoneAssignee; CleanLine in assign.go). Learned: a linked worktree board is visible in the page only when added to a running jaira web (POST /api/repos); a hidden start repo is filtered out in shared/lib/live.ts. The e2e adds it that way and checks 'open the board of the main checkout' and no Unlock button. Under load 30+ internal/cli passes 600s: run go test with -timeout 60m.
