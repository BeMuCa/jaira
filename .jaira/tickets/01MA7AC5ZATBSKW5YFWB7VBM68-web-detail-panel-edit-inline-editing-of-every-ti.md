---
id: 01MA7AC5ZATBSKW5YFWB7VBM68
title: "Web detail panel, edit: inline editing of every ticket field and list"
status: in-progress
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
updated-at: 2026-12-21T21:30:53Z
updated-by: Kinan
claimed-by: DZQ75T-2317500
claimed-at: 2026-12-21T21:02:07Z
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
- [ ] Edits made in the CLI appear in an open panel without losing text typed in a field that is being edited; go test ./... -race green; dist committed; release note line added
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
- [ ] Checks, run at the same time: go vet, go test -race for core/web with internal/cli, for internal/tui, and for the rest, npm test. Then playwright-cli against a throwaway board only (temp HOME, jaira web --port 0): every DoD item, a CLI edit while typing in the same and in another field, Accept, Delete, Restore; compare with jaira show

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
