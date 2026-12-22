---
id: 01MAEGGC8TT2BMMZEA950T35J1
title: "A 'proof:' line inside a progress note replaces the proof of a checklist item above it"
status: critique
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
commits: []
created-at: 2026-12-22T09:14:49Z
updated-at: 2026-12-22T15:21:59Z
updated-by: Kinan
claimed-by: DZQ75T-199472
claimed-at: 2026-12-22T14:42:32Z
outcome-what: "A note's dated line ends the checklist item above it in checklistUnder and StripChecklistSections (core/ticket)."
outcome-why: "A 'proof:' line inside a progress note was taken as the last item's proof, and the real proof vanished from the web panel."
outcome-resolves: "The reported body parses with proof 'real' and both texts show once (TestProofInANoteIsNotTheItemsProof, TestWebPanelShowsAProofAndANotesProofOnce). Checked: CRLF, two notes, hand-written note shape; no concurrency, error-path or permission change."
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
