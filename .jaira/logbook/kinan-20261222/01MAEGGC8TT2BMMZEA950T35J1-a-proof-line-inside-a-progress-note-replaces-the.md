---
id: 01MAEGGC8TT2BMMZEA950T35J1
title: "A 'proof:' line inside a progress note replaces the proof of a checklist item above it"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "A checklist item shows the proof written under it, never a line out of a progress note."
context: |-
  A ticket body with '### Plan' typed inside '## Progress' shows the wrong proof for its item, and the real proof is shown nowhere in the web panel.
  Body that shows it: '## Progress', '### Plan', '- [x] step', '  proof: real', then a note '- **2026-01-01 10:00 · Ada** — note' whose next line is 'proof: from the note'.
  ParsePlanItems returns the item with proof 'from the note'.
  Cause: checklistUnder in core/ticket/schema.go takes any later 'proof:' line in the section as the proof of the last item; a note's dated heading does not end the item. The rule dates from commit e7577d98 (August 2026).
  The web panel (internal/cli/web_panel.go, 'rest') takes the notes out first and then the proof line, so 'proof: real' is lost there. Before commit 87684229 it was still shown as text.
  Found in the critique of G3FG8F. None of the 341 markdown files under .jaira has such a body, so it is rare.
definition-of-done: "For the body in the context, the Plan item has the proof 'real'; a Go test covers it"
tags:
  - web
  - tui
blocked-by: []
related: []
follows: 01MADBY55XVA8Y9HAR2WG3FG8F
commits:
  - 3750204ebe8c7c43bbacce90879995b6fec5fbbf
  - 3a5d58368a3c09b0d2190d054c5ed92f45fa4fab
created-at: 2026-12-22T09:14:49Z
updated-at: 2026-12-22T16:36:14Z
updated-by: Kinan
claimed-by: DZQ75T-1102504
claimed-at: 2026-12-22T16:29:23Z
outcome-what: "A note's dated line ends the checklist item above it in checklistUnder and StripChecklistSections (core/ticket)."
outcome-why: "A 'proof:' line inside a progress note was taken as the last item's proof, and the real proof vanished from the web panel."
outcome-resolves: "The reported body parses with proof 'real' and both texts show once (TestProofInANoteIsNotTheItemsProof, TestWebPanelShowsAProofAndANotesProofOnce). Checked: CRLF, two notes, hand-written note shape; no concurrency, error-path or permission change."
review-summary: "The dated first line of a progress note now ends the checklist item above it, as a heading does. A 'proof:' line inside the note is therefore the note's text and no longer overwrites the item's proof. The rule sits in the parser (core/ticket/schema.go checklistUnder) and in the function that takes the drawn checklists out of the body (core/ticket/bodyview.go StripChecklistSections), so the gate, the terminal and the web panel agree. It uses the pattern the note reader already uses to find a note."
review-gaps: "note: elsewhere: core/ticket/checklist.go:137 (SetItemProof) looks only at the line right below the item, there before this change: with a blank line or text between item and proof, jaira dod --proof writes a second proof line and the older one below still wins"
test-verdict: "pass: gates at 70c52da2: gofmt and vet clean, go test -race -p 2 ./... RC=0, npm test 477/477, check-ticket-commits red only on 6e724f62 (known); DoD 1-5 verified, named tests run; live web panel shows proof real and each text once for the ticket shape; dod --proof replaces the item line, note intact; bad index rc 3 file unchanged; 20x two parallel dod writes: 0 lost. Edge: a line without \"- \" or without time is not a note by the board rule, its proof: line still counts for the item"
hunt-verdict: "pass: bughunt done at b2cd356e, 0 findings of this change since 70c52da2"
review-verdict: "accept: all five criteria hold in the code and their tests; no blocker"
review-round: 1
review-check: |-
  Nothing here needs a person before the milestone test. To try it:
  1. Open a ticket that has a ticked Plan item with a proof, in jaira web or in the terminal board.
  2. Run: jaira note <id> $'checked it\nproof: from the note'
  3. Look at the Plan item: it still shows its own proof, and the note shows "proof: from the note", each once.
  Tests: go test ./core/ticket -run TestProofInANoteIsNotTheItemsProof and go test ./internal/cli -run TestWebPanelShowsAProofAndANotesProofOnce
review-verdict-gaps: "note: elsewhere: core/ticket/checklist.go:137 (SetItemProof) looks only at the line right below the item, there before this change: with a blank line or text between item and proof, jaira dod --proof writes a second proof line and the older one below still wins"
---

# A 'proof:' line inside a progress note replaces the proof of a checklist item above it

## Definition of Done

- [x] For the body in the context, the Plan item has the proof 'real'; a Go test covers it
  proof: TestProofInANoteIsNotTheItemsProof 'reported body' (core/ticket/proof_test.go)
- [x] In the web panel 'proof: real' and the note's 'proof: from the note' each show exactly once
  proof: TestWebPanelShowsAProofAndANotesProofOnce (internal/cli/web_note_proof_test.go)
- [x] Tested as well: a note without a proof line, two notes, a note between two items (the second item keeps its own proof), a dated note in another hand-written shape, an item without a proof above a note with one (stays without), CRLF
  proof: TestProofInANoteIsNotTheItemsProof rows 'note without proof', 'two notes', 'note between items', 'hand-written shape', 'item without proof', 'crlf'
- [x] A later proof line with no note or heading in between still wins, as today; the terminal detail view shows both texts of the example once
  proof: TestProofInANoteIsNotTheItemsProof rows 'later proof wins', and the stripped-body check (what the terminal detail view draws)
- [x] jaira dod --proof on such an item replaces the item's proof line and leaves the note unchanged; tested
  proof: TestProofInANoteIsNotTheItemsProof SetItemProof check (the writer behind jaira dod --proof)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Needs 6XEGVB (checklistUnder and StripChecklistSections on sectionScan); do that ticket first
- [x] Failing test core/ticket/proof_test.go TestProofInANoteIsNotTheItemsProof: the body of the context, plus the rows of the definition of done; compares ParsePlanItems and StripChecklistSections
- [x] core/ticket/schema.go checklistUnder: a line that matches noteStart (body.go, on the untrimmed line, as Notes reads it) ends the item above it, at the same place where a heading ends it since 6XEGVB. A proof line after it belongs to no item until the next checkbox
- [x] core/ticket/bodyview.go StripChecklistSections, first pass: the same condition, so 'proof: from the note' is not marked as drawn and stays as text in the terminal detail view, which does not take the notes out
- [x] New file internal/cli/web_note_proof_test.go, TestWebPanelShowsAProofAndANotesProofOnce, built like TestWebPanelKeepsTypedProse (newWriteBoard, editTicketFile): count both texts over rest, notes and plan_items. No change in web_panel.go
- [x] core/release/notes/0T35J1.md, in the same commit: '- Expect the proof written under a checklist item to stay: a proof: line inside a progress note below it no longer replaces it.'
- [x] gofmt, go vet, go test ./core/ticket ./internal/cli ./internal/tui in the container

## Progress
- **2026-12-22 14:42 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead), reached with orca orchestration send
- **2026-12-22 14:48 · Kinan** — teamlead 2026-12-22: scope frozen. No change in internal/tui (a test there broken by a shared function may be adapted); a ticket that needs one stops with a question to the teamlead. Defects older than this branch: file only data loss or a security fault. Any other: one line in the review notes.
- **2026-12-22 14:51 · Kinan** — The fix is in core/ticket only. web_panel.go is right as it is: StripNotes takes the note out, and what is left, 'proof: real', is then the proof the parser found too. The two only disagreed because the parser took the note's line.
noteStart and not noteHead: Notes() splits with noteStart, so a hand-written dated entry counts as a note there and has to here.
The line is matched untrimmed: an indented dated line is no note for Notes() either.
No change in internal/tui: view.go gets both through StripChecklistSections.
Seen and left alone, older: SetItemProof looks only at the line right below the item, the parser takes the last proof line. With text between item and proof, jaira dod --proof writes a line that the older one below it then hides.
- **2026-12-22 15:30 · Kinan** — critique and optimize, commit 3750204e: no finding. Both places use the existing noteStart on the untrimmed line, as Notes() does; no non-test change in internal/cli/web_*.go.
Judged together with the 6XEGVB round-1 patch (/tmp/claude-1000/s/979885652024/scratchpad/6XEGVB-round1.patch): it applies on 3750204e, and both hold together: core/ticket green, 33 focused cli and 39 focused tui tests green (the once-each web panel test included).
60000 generated bodies with that patch: every proof shows exactly once, on its item or as text.
Seen, older, let stand: with a blank line or text between item and proof, jaira dod --proof writes a line that the older one below hides (planner's note).
The condition heading-or-noteStart stands twice (schema.go:618, bodyview.go:78); let stand, one short line each.
- **2026-12-22 15:44 · Kinan** — hunt report: 0 findings of its own (the two section-walk findings are on 6XEGVB); checked concurrency, error paths, input, permissions | modules read whole: the source files of this ticket's commits, plus core/selfupdate/cache.go; read as a diff: none (first hunt); test files of the list only run, not read | not checked: the web note path in a browser
- **2026-12-22 15:44 · Kinan** — bughunt: done at 70c52da2 - 0 findings in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/0T35J1.md core/ticket/bodyview.go core/ticket/proof_test.go core/ticket/schema.go internal/cli/web_note_proof_test.go
- **2026-12-22 16:17 · Kinan** — hunt report: 0 findings | read as diff since 70c52da2: core/ticket/bodyview.go; read whole: none | only ran a scratch fuzz and AddItem repro in core/ticket; no suite, no -race
- **2026-12-22 16:17 · Kinan** — bughunt: done at 0794b3cd - 0 findings, 1 modules, follow-up hunt since 70c52da2; concurrency, error paths, input, permissions checked; files: core/release/notes/0T35J1.md core/ticket/bodyview.go core/ticket/proof_test.go core/ticket/schema.go internal/cli/web_note_proof_test.go
- **2026-12-22 16:26 · Kinan** — hunt report: 0 findings | seam diff 0794b3cd..b2cd356e only: core/edit set.go and checklist.go (setReady against this branch's core/ticket and core/gate), core/edit/tags.go, core/milestone/write.go, core/web web.go and config.go, internal/cli web_write.go, web_config.go, web_config_test.go; no module read whole; merge had no conflicts, merged code adds no new call into core/lane, core/market or core/selfupdate; go vet clean, focused tests of ticket, lane, market, selfupdate, edit, gate, milestone, web and internal/cli TestWeb* pass; scratch probe of 15 odd bodies through edit.SetBody: answered, stored and re-read ready agree | not checked: the umbrella's own code (hunted on its branch), web UI and e2e, full suite, -race
- **2026-12-22 16:26 · Kinan** — bughunt: done at b2cd356e - 0 findings, 0 modules read whole, follow-up hunt of the merge seam since 0794b3cd; concurrency, error paths, input, permissions checked; files: core/release/notes/0T35J1.md core/ticket/bodyview.go core/ticket/proof_test.go core/ticket/schema.go internal/cli/web_note_proof_test.go
- **2026-12-22 16:29 · Kinan** — review: done at b2cd356e
- **2026-12-22 16:33 · Kinan** — report: a note's dated line ends the checklist item above it, so its proof line stays with the note | lane signoff, dispatcher context 269k of 1000k, cache warm 60 min after its last answer | head b2cd356e, contains feat/web-board 1b018ff3: race suite, vet, npm test 478, browser tests 137/137 in Chromium and Firefox green; ticket-commit check red on 6e724f62 only; last ticket state left uncommitted in the worktree | open: nothing for a person
- **2026-12-22 16:36 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
