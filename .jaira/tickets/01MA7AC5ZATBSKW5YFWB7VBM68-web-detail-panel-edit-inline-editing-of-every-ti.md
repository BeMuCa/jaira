---
id: 01MA7AC5ZATBSKW5YFWB7VBM68
title: "Web detail panel, edit: inline editing of every ticket field and list"
status: testing
ready: true
creator: Kinan
assignee: Kinan
goal: "Everything in the panel is editable in place and saved through the write API, so no edit needs the CLI or $EDITOR."
context: |-
  TUI edits through a field editor (e: goal, context, assignee, title, tier, question, mode, waiting-on), $EDITOR for body and checklists (E), and accept a (sign-off), follow-up f, reject R, delete X (type the handle back). The TUI cannot tick DoD items, add notes, tag, claim or restore; the web should (decision D8). Kanzo saves each field on blur with PATCH and has a comment composer.
  Backend: the ticket write API ticket.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "Title, goal, context, assignee, tier, mode, question, waiting-on and the markdown body edit inline and save on blur; a stale-file 409 shows a 'pull it' message"
tags:
  - web
blocked-by:
  - 01MA7AARXF7HVE5QYNZXV5CF3Y
  - 01MA7AB8GXSNJW09K8SDMF8HD1
related: []
commits: []
created-at: 2026-12-19T14:12:59Z
updated-at: 2026-12-21T22:11:06Z
updated-by: Kinan
claimed-by: DZQ75T-458834
claimed-at: 2026-12-21T21:50:28Z
outcome-what: "The web panel edits every ticket field in place and does every ticket action: fields, body, notes, checklists with state/text/proof, tags, milestones, epics, claim, accept, follow-up, reject, archive, file away, delete, restore. Typed text lives in a draft store outside the components. API: item writes take a version, create takes follows, the panel payload names accept_to, follow_up, claim, terminal, unknown_lane."
outcome-why: "No edit should need the CLI or $EDITOR, and a page beside parallel agent sessions must not overwrite their writes or drop what a person typed."
outcome-resolves: "DoD 1-10 ticked. Critique rounds 1 and 2 fixed, at 98f3b448: a draft never moves onto a key another draft holds (it stays and shows as unsaved text); the writing draft takes the row on a rename; a discarded add is not sent and an emptied one is dropped; any pushed write clears the repository's not-pushed notices. Node tests for case A, case B and a 2000-sequence property test failed before and pass after."
review-summary: none
round: 3
back-from: critique
back-by: lane
back-count: 2
review-gaps: "Removed: the button-write helper and its busy lookup that Actions.svelte and Pickers.svelte each had (now post and busyOf in model/store.svelte.ts); the separate landed calls in NewText and the follow-up form (drafts.submit reports the answer); the extra notePush for epics in Pickers; the doubled locate in shownInRow, a doubled condition in rename, the text list built twice in Checklist; unused type Drafts, keyOf on the store, three exports nobody imports, two forwarding functions. Fixed: a plain read no longer clears 'not pushed yet' (drafts.ts settle). Left: epicsOf and epicMember until F1KZNF is merged; the one-line message(e) helper that shared/lib/live.ts and entities/ticket/model/loader.ts already had before this ticket; the shared h3 and button CSS of the components, as elsewhere in the page; Go side, nothing to cut."
---

# Web detail panel, edit: inline editing of every ticket field and list

## Definition of Done

- [x] Title, goal, context, assignee, tier, mode, question, waiting-on and the markdown body edit inline and save on blur; a stale-file 409 shows a 'pull it' message
  proof: core/web/ui/src/features/edit-ticket/ui/SavedText.svelte and widgets/ticket-panel/ui/TicketPanel.svelte; behind ref: drafts.test.ts 'a file behind its ref names jaira pull and writes nothing'
- [x] Notes composer appends a note; DoD, plan and after-done items can be added, edited, set todo/doing/done and given a proof
  proof: core/web/ui/src/features/edit-ticket/ui/Checklist.svelte, note composer in TicketPanel.svelte; TestWebNotesChecklistsAndTags; checked in the browser against jaira show
- [x] Tag picker (existing tags first, colour chips, new names allowed), milestone picker (multi-tick) and epic picker work; claim/release button works
  proof: core/web/ui/src/features/edit-ticket/ui/Pickers.svelte, shared/ui/Picker.svelte; tag, milestone, epic, claim and release checked in the browser
- [x] In a human-exit lane the panel offers Accept (signoff to done) and Raise follow-up; Reject asks for a one-line reason; Delete asks to type the handle back; Restore works on logbook and archive tickets
  proof: core/web/ui/src/features/edit-ticket/ui/Actions.svelte; TestWebPanelNamesAcceptFollowUpAndClaim; accept, follow-up, reject, delete, restore from logbook and archive checked in the browser
- [x] Edits made in the CLI appear in an open panel without losing text typed in a field that is being edited; go test ./... -race green; dist committed; release note line added
  proof: drafts.test.ts and browser check of a CLI edit while typing; on d14f45f4: go vet, go test -race ./... , npm test 177/177, fresh build equals committed dist; core/release/notes/7VBM68.md
- [x] Typed text is never lost, in every text input of the panel (fields, body, item text, proof, note, new item, follow-up, reject reason): a refused or failed save (400, 409, server gone), a switch to another ticket or repo and a closed panel keep it until it is saved or discarded, and coming back shows it; node test over the draft store, all outcomes
  proof: core/web/ui/src/features/edit-ticket/model/drafts.test.ts: 'typed text survives every refusal and failure, and another ticket', 'an added text stays until the server took it', 'every item draft is in exactly one row or listed as unsaved'; ticket switch, closed panel and stopped server checked in the browser
- [x] A change elsewhere on the ticket does not fail a save; a change to the same field does: both texts are shown, nothing is written until the person picks one. A checklist write reaches the item whose text was on screen even when its number moved, or is refused; Go test for the item version, node test for the retry
  proof: TestChecklistRefusesAStaleVersion, TestWebRefusesAChecklistWriteOnAStaleVersion; drafts.test.ts: 'a change elsewhere does not fail the save', 'a change to the same field shows both', 'a checklist write reaches the item that was on screen when its number moved'
- [x] Read-only places say so and offer only what the API takes there: on its ref only and behind its ref (names 'jaira pull <handle>'), logbook, archive, a lane this board lacks; one table test over place and action
  proof: TestWebPlacesTableMatchesTheAPI and core/web/ui/src/features/edit-ticket/model/places.test.ts over places.json
- [x] Input classes hold through the panel: emptied field, umlauts and emoji, CRLF in the file (opening and leaving a field writes nothing), a control character and a note line that reads as a heading (refused, text kept), a body near 1 MiB, two quick saves in a row
  proof: drafts.test.ts: emptied/umlauts/large body, CRLF, two quick saves; TestWebPatchesABodyNearTheLimit; TestEveryWriteRefusesWhatATicketFileCannotHold; CRLF file, heading note and over-limit body checked in the browser
- [x] Acceptance rule: asking the person once too often is better than overwriting another session's change or dropping typed text
  proof: drafts.test.ts 'a change to the same field shows both and writes nothing until one is picked', 'a state changed elsewhere is not overwritten'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Fetch; if origin/feat/web-board holds F1KZNF, merge it first and use its repoApi, fetchEpics(repo), assignToEpic(repo, ...) and epics[]; if not, add the same repo-scoped signatures (copy its core/web/ui/src/shared/api/repo.ts) so the later merge is trivial. npm ci in core/web/ui
- [x] Go, failing tests first in core/edit/edit_test.go and internal/cli/web_write_test.go: a checklist write with a stale version is 409 and changes nothing; POST tickets with follows links the new ticket, an unknown follows is refused
- [x] Go: add IfVersion to edit.ItemEdit, checked inside Checklist's Mutate with the refusal Patch uses (one shared helper); version on web.ItemEdit; follows on web.TicketInput, passed to edit.Spec
- [x] Go: move followUpContext and the follow-up title/assignee/context from internal/tui/signoff.go and followup.go into core/edit as one function; the TUI calls it, its tests stay green unchanged
- [x] Go: panel payload (internal/cli/web_panel.go) gains accept_to (terminal lane id of the ticket's own board, only in a human-exit lane), follow_up {title, context, assignee, board} and claim {by, live, mine} from session.ClaimActive; tests in web_panel_test.go
- [x] UI, tests first, pure module features/edit-ticket/model/drafts.ts (fetch injected): drafts keyed repo/ticket/slot holding text and base; one write queue per ticket; on 409 read again: behind ref says pull, same slot changed is a conflict, slot already equals the typed text counts as saved, otherwise retry with the new version, at most 3 times; locate(items, n, base) finds a moved item
- [x] UI: loader.put(ticket) in entities/ticket/model/loader.ts shows a write's answer and drops an older read still under way (test in loader.test.ts); type version, body, board and the new panel keys in full.ts
- [x] UI: EditField.svelte (always an input or auto-growing textarea, styled as text until hover or focus; saves on blur; Esc puts the old text back as in the TUI; Ctrl+Enter saves; readonly with a reason; conflict box with both texts, 'Use theirs' and 'Write mine'); use it in TicketPanel for title, goal, context, assignee, tier, question, waiting on; mode is a select
- [x] UI: body: rendered markdown with an Edit button that opens the whole body as text, saves on blur and stays open until Done
- [x] UI: checklists: state select, text and proof editable per item, an 'add item' line per section (also where the section is empty); note composer below the notes, Ctrl+Enter or button
- [x] UI: one shared/ui/Picker.svelte (filter box, ticked rows, colour chip, optional 'create'): tags (most used first, new name last), milestones (multi-tick, sent by ID), epics (multi-tick, closed ones hidden unless ticked, membership through a follow-up shown but fixed); claim/release button
- [x] UI: actions: Accept (move to accept_to), Raise follow-up (draft form, nothing written until Save, then opens the new ticket), Reject with a one-line reason, Archive, File away in the terminal lane, Delete with the handle typed back (closes the panel), Restore for filed tickets; a refusal shows the server's reasons beside the button, push_error as 'saved here, not pushed yet'. App.svelte: only new props on TicketPanel; beforeunload warns while a draft is open
- [x] Release note core/release/notes/7VBM68.md; API table of docs/superpowers/specs/2026-12-19-web-board-design.md for version, follows and the panel keys; npm run build and commit dist
- [x] Checks, run at the same time: go vet, go test -race for core/web with internal/cli, for internal/tui, and for the rest, npm test. Then playwright-cli against a throwaway board only (temp HOME, jaira web --port 0): every DoD item, a CLI edit while typing in the same and in another field, Accept, Delete, Restore; compare with jaira show

## Progress
- **2026-12-21 20:51 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send --to ...). Workers never ask the person; questions go onto the ticket and the dispatcher carries them up.
- **2026-12-21 20:51 · Kinan** — dispatcher, before the plan: no decision open for a person. Readings taken from spec, TUI and DoD: (1) a write that meets a changed ticket is refused (409 by version), the typed text stays in the field and nothing is overwritten silently; an edit elsewhere on the ticket must not make every blur fail, only a change to the field being typed in is a conflict. (2) The body editor edits the whole markdown body, as TUI E does, since PATCH body replaces it all. (3) Raise follow-up is a draft as in internal/tui/followup.go: nothing is written until it is saved, and it sets follows; POST tickets does not take follows yet (core/web/write.go), core/edit Create does. (4) YWGZM3 owns the general create flow, filter and key map; 8BKBNK owns drag and the refusal/force dialog. Keep edits to App.svelte and shared/lib/keys.ts small and additive.
- **2026-12-21 20:51 · Kinan** — base: feat/7vbm68 was fast-forwarded to feat/mf8hd1 (9f6785bd), which holds the umbrella 471319bb plus the accepted read view. The panel to extend is core/web/ui/src/widgets/ticket-panel/ui/TicketPanel.svelte. Go is not on the host: use docker golang:1.27 with this worktree mounted.
- **2026-12-21 20:55 · Kinan** — pre-process, why the plan looks like this.
Class of fault: a write made against an older read. PATCH tickets/{id} has a version, but it covers the whole file, so an agent's note would fail every blur. The page therefore retries when only something else changed, and asks when the same field changed.
PATCH dod/{n} has no version today: an item added by the CLI in between makes n point at another item, and the page would tick the wrong one. That is why ItemEdit gets a version.
Notes, tags, milestones and new items only add, so they need none. A note resent after a lost answer can appear twice; accepted limit.
The body is one field (dispatcher reading 2). An agent's note while the body is edited is a real conflict; 'Write mine' drops that note, so the box must show what is there now.
Fields are always inputs, not click-to-edit: a field that collapses on blur moves the layout under the pointer and the button being clicked is missed. The body is the exception and stays open until Done for the same reason.
An emptied item text or proof goes back to the old one: the API writes no empty ones. Removing an item is done in the body.
- **2026-12-21 20:55 · Kinan** — pre-process, found out and boundaries.
Accept needs the terminal lane of the ticket's own board; the page only knows the lanes of the board on screen, and a linked ticket can sit on another board. So the server names it (accept_to).
jaira show --json does not carry the claim, so the panel payload does.
GET /api/epics on this branch is the start repository only; /api/repos/{repo}/epics exists and is the one to use. F1KZNF (feat/f1kznf, in optimize) changes the same client files and TicketPanel's neighbour PanelSlot.
Archive and File away are not in the DoD but in D8 and the drawer list of the spec, one button each, endpoints built.
Left to others: letters e, a, f, n, R, x, X in the panel belong to the key map of YWGZM3; the force dialog and the lane picker to 8BKBNK. Accept here shows the refusal without a force.
YWGZM3 builds header pickers at the same time: shared/ui/Picker.svelte could serve both; whoever lands second should reuse it.
dist conflicts with every parallel branch: on a merge rebuild it, never merge it by hand.
Go in docker: docker run --rm -u $(id -u):$(id -g) -v $PWD:/src -w /src -v <cache dir>:/cache -e GOCACHE=/cache/b -e GOMODCACHE=/cache/m -e HOME=/tmp golang:1.27 go test ./... -race. The worktree's .git points outside the mount: mount /home/rukawa/projects/jaira/.git at the same path read-only and the worktree at its own path, or git tests fail.
- **2026-12-21 21:01 · Kinan** — pre-process, Go command tried here, use this one instead of the one in the note above. With W the worktree path and C a cache directory (a filled one: /tmp/claude-1000/s/380035314506/scratchpad/gocache):
docker run --rm -u $(id -u):$(id -g) -v $W:$W -v /home/rukawa/projects/jaira/.git:/home/rukawa/projects/jaira/.git:ro -v $C:/cache -e GOCACHE=/cache/b -e GOMODCACHE=/cache/m -e HOME=/tmp -w $W golang:1.27 go test -race ./core/web ./core/edit ./internal/cli
Green on the untouched branch. internal/cli alone takes 274 s with -race: run it in two containers side by side, one with -run '^Test[A-M]' and one with -skip '^Test[A-M]', both past a 600 s limit in the background. While working, -run Web is enough. Not run here: the other packages and the npm tests.
- **2026-12-21 21:05 · Kinan** — F1KZNF was not on origin/feat/web-board at implementation time (checked after fetch): shared/api/repo.ts is added here with F1KZNF's signature; epics are read and written under /api/repos/{repo}/epics.
- **2026-12-21 21:22 · Kinan** — Found while building: a queued button write must take repo and ticket id at the click (NewText send(repo,id,text), post() in Actions/Pickers), else a ticket switch redirects it. Svelte reserves the attribute name 'slot', so SavedText takes 'target'. Browser check: playwright-cli needs --browser=chromium here.
- **2026-12-21 21:28 · Kinan** — dispatcher: MF8HD1 is merged into origin/feat/web-board (4dcf961d) and origin/feat/mf8hd1 is deleted. Merge origin/feat/web-board only, never feat/mf8hd1; merge it at the next code commit and rebuild dist from source.
- **2026-12-21 21:35 · Kinan** — in-progress done at d14f45f4 (pushed). Accepted limits to judge: a ticket switch keeps drafts in memory only (a page reload asks first, then loses them); Accept/Reject/Archive act on the ticket as it is now, with no version guard; a behind-ref ticket still offers Delete because the API takes it. Not checked in a browser: behind-ref view, dark theme, narrow layout, Firefox/Safari. No Svelte type check exists in the repo.
- **2026-12-21 21:39 · Kinan** — critique round 1, whole diff read at d14f45f4 against origin/feat/web-board. Six findings, sent back:
- core/web/ui/src/features/edit-ticket/model/drafts.ts:178 (settle): base becomes the text sent, but the server stores another one (item text and proof have whitespace collapsed, assignee and mode are made canonical). Typing on while a save runs then ends in a false "changed elsewhere" against the page's own write. Take base from the answer: the slot's value read the same way as `now` in write().
- core/web/ui/src/features/edit-ticket/model/drafts.ts:67 (locate): items[n-1] is accepted without looking for a twin. With two items of the same text and one removed above them, the proof or state lands on the wrong one (DoD 7). Keep the section's item texts in the draft; where the text occurs more than once, accept n only while that list is unchanged, else return null, which already refuses and keeps the text.
- core/web/ui/src/features/edit-ticket/ui/Actions.svelte:82 (remove), same read at :68 (save): `ticket.id` is read after the await. DELETE answers only after its push, and the live update empties the panel before that, so it throws "Cannot read properties of null" and the panel stays open on "not found". Compare src with the address (TicketPanel's id prop, handed to Actions; it may be the handle) instead of the ticket.
- core/web/ui/src/features/edit-ticket/ui/Actions.svelte:57 (save): board comes from p.follow_up, which is null once the ticket left the human-exit lane. Raise follow-up, Accept, then Save files it on today's board instead of the ticket's. Use ticket.board, which the show JSON already carries: type it in full.ts and drop board from follow_up in internal/cli/web_panel.go:64, the spec line and the test.
- core/web/ui/src/shared/ui/Picker.svelte:69 and :35: a refused pick leaves the box ticked, because Svelte does not write `checked` again when r.on did not change, and add() empties the typed tag name before the server took it (DoD 6). Let onpick return Promise<boolean> (act already does); on false set the box back to r.on and keep the filter text.
- Dead or doubled code: internal/tui/followup.go:171 followUpContext lives only for two tests, so move TestFollowUpContext* to core/edit/followup_test.go and unexport FollowUpContext; core/web/ui/src/entities/board/index.ts:5 exports type Slot, which nobody imports; features/edit-ticket/api/write.ts:18 epicMember has a force parameter nobody passes; internal/cli/web_panel.go:59 and :68 look the same lane up twice, so do it once above the if.
Evidence: findings 1 and 2 by running drafts.ts under node with a fake server (1: text "one two", theirs "one"; 2: written to /dod/2, meant for the twin now at 1). 3 and 5 in Chromium: 5 with the real Picker, 3 with a small component of the same shape as remove(). 4 and 6 by reading. Findings 1, 2, 3 and 5 want a test or a browser check that fails today.
Let stand, do not raise again:
- Drafts live in memory only: DoD 6 asks for ticket switch and closed panel, and a reload asks first.
- Accept, Reject and Archive without a version: the TUI's accept does the same, and the gate reads the ticket fresh under the lock.
- Delete on a behind-ref ticket: DoD 8 is "what the API takes", and the handle is typed.
- loader.put dropping a read under way is sound: the server reads the answer after its push.
- Accept in the human lane: same rule as the TUI (atHumanCheckpoint).
For whoever merges F1KZNF (still unmerged): its fetchEpics(repo) in entities/epic/api/epics.ts makes epicsOf in features/edit-ticket/api/write.ts redundant; delete epicsOf then.
Not checked: go test, npm test, dist against source, behind-ref view, dark theme, narrow layout, other browsers.
- **2026-12-21 21:39 · Kinan** — critique, correction to the note above: settle is drafts.ts:177, locate is drafts.ts:61; web_panel.go looks the lane up at :21, :59 and :68. review-summary has the right lines.
- **2026-12-21 21:43 · Kinan** — Round 2, all six critique findings fixed. Item drafts now carry the section's item texts, because n plus text cannot tell twins apart; an own rename updates that list in the other drafts. After any await the panel asks the address (TicketPanel's id), not the ticket prop; same rule applied to the Picker's refused tick (box.isConnected). 3 and 5 checked in Chromium before and after, 1 and 2 by node test. F1KZNF not on feat/web-board yet, so epicsOf stays.
- **2026-12-21 21:48 · Kinan** — critique round 2, read d14f45f4..109e85e5. All six findings of round 1 are answered at their cause; do not open them again. Sent back for this:
- core/web/ui/src/features/edit-ticket/model/drafts.ts:123 (retarget, called from write() and rename()): it sets the new key without looking whether another draft holds it, so that draft's typed text is gone without a word (DoD 6). Guard it in retarget: where another draft holds the new key, leave d as it is; it then shows under "Unsaved text". In rename, retarget the draft being written first, so it is the one that keeps the row. Node test for both cases in the note.
- core/web/ui/src/features/edit-ticket/ui/Pickers.svelte:76 (epic): a push error now goes into notices, but a later epic write that is pushed does not clear it, so "not pushed yet" stays on screen. Delete the notice where r.push_error is empty, as landed() does. Small, would not send the ticket back alone.
Case A (was there before the fix, missed in round 1): list [b, c], text of b typed and unsaved. Elsewhere a is added on top, text of a typed at 1, a is removed elsewhere, then the draft of a is saved. It takes key 1/b, and the text typed for b is gone.
Case B (new with the fix, d14f45f4 keeps both): list [a, b], both texts typed, a removed elsewhere, a's draft saved and in conflict (key 1/b). Then b's draft (key 2/b) is saved while the person types on. rename moves both to key 1/b1, and what was typed on in b is gone.
Both run under node against drafts.ts with a fake server. npm test 180/180 on 109e85e5.
Not checked: go test, dist against source, the Chromium checks of findings 3 and 5 (taken from the in-progress note), behind-ref view, dark theme, narrow layout, other browsers.
- **2026-12-21 21:52 · Kinan** — Round 3. Cause: retarget overwrote another draft's key; it now leaves d where it is, and the draft that wrote moves first. Places checked for the class (second draft on the key, text typed during a save, late answer): drafts.ts drop (no-op unless d still holds its key), retarget (both callers: write reword-follow, rename), settle, save early drop and its queued runs, type, discard, resolve mine/theirs, submit (sent a draft discarded while queued, and kept an emptied one: both fixed); store.svelte.ts holds no draft, only act/landed; Actions.svelte discards after follow-up (form and Discard disabled while saving) and after delete (the ticket is gone). push_error: landed, epic and act go through notePush, any pushed write clears the repo's notices; RoadmapPage clears on its own next write; epic pages show only the sync record, which the server clears. Not cleared by a push the page did not make (CLI, background retry, roadmap write): the notice stays until the next ticket write from the panel.
- **2026-12-21 21:59 · Kinan** — critique round 3, read 109e85e5..98f3b448: nothing to send back, review-summary is none.
Both findings of round 2 are answered at their cause: retarget never takes a key another draft holds, and a pushed write clears the notice. The list of places in the in-progress note is complete for drafts.ts, store.svelte.ts and the components that call the store.
Evidence: npm test 187/187; six of the new tests fail on the 109e85e5 source. An own fuzz over drafts.ts (20000 random sequences: typing, saves, refusals, 409s, items added, moved, removed and reworded elsewhere) lost text 122 times on 109e85e5 and never on 98f3b448. Without items of the same text, none of 82367 writes reached another item than the one typed on.
Let stand: two items with the same text that swap places elsewhere, or one removed and added again, leave number and list as they were, so a proof can land on the other one. The page cannot see that; the texts are the same.
Small point, no reason to send back: drafts.ts:192, where the field already holds the typed text, hands a plain read to landed(), which clears "not pushed yet" for the whole repository although nothing was pushed. Only a write's answer should reach notePush; take it along if the file is touched again.
Not checked: go test (no Go file changed since 109e85e5), dist against source, any browser check of this round, behind-ref view, dark theme, narrow layout, other browsers.
- **2026-12-21 22:11 · Kinan** — optimize, for the next lanes: the store tells its saved callback whether something was written; only then the 'not pushed yet' notice may clear (drafts.ts settle, store.svelte.ts). NewText and the follow-up form hand their answer back to submit, which reports it, instead of reporting it themselves.
For whoever merges F1KZNF: besides epicsOf, epicMember in features/edit-ticket/api/write.ts is the same as its assignToEpic/removeFromEpic(repo, ...). A feature may not import another feature, so moving the calls to entities/epic is that merge's decision.
Checked: npm test 187/187; the critique's fuzz gives the same result before and after (82367 writes, 0 lost, 0 wrong; twin variant 111 on both); Chromium on a throwaway board: tag, refused tag, milestone, epic, claim, release, note, new item, state, notice kept on a read and cleared by a write, follow-up, refused accept, archive, restore, delete.
Not checked: an accept that goes through (the board refused it for missing commits, as it should), File away, Firefox/Safari, dark theme, narrow layout.
