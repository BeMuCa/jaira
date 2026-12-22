---
id: 01MADBY55XVA8Y9HAR2WG3FG8F
title: Web panel hides body text typed under Progress or inside a checklist section
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "Whatever stands in a ticket's markdown body is visible in the web panel, wherever it was typed."
context: |-
  The web ticket panel leaves out part of a ticket's body without saying so.
  Two places: text under '## Progress' before the first note, and prose lines inside Plan, Definition of Done or After done.
  The text is saved in the file and shows in the panel's body editor (Edit), but not in the rendered panel. A reader does not know it is there.
  Cause: StripNotes and StripChecklistSections in core/ticket/bodyview.go cut the whole section; internal/cli/web_panel.go builds 'rest' from what is left. Both came with MF8HD1 (1a32ee40, 9aef0077, f5db0bcb).
  It matters more since 7VBM68, which lets people type into the body in the panel. Text after a note is fine: it shows as part of that note.
  Found while testing 7VBM68 on 2026-12-21. The terminal board uses the same functions; what it shows was not checked.
definition-of-done: "Prose under '## Progress' before the first note, and with no note at all, shows in the web panel"
tags:
  - web
blocked-by: []
related: []
follows: 01MA7AC5ZATBSKW5YFWB7VBM68
commits: []
created-at: 2026-12-21T22:35:43Z
updated-at: 2026-12-22T08:13:45Z
updated-by: Kinan
claimed-by: DZQ75T-832528
claimed-at: 2026-12-22T08:08:18Z
outcome-what: "StripChecklistSections leaves out only parsed items, the proof kept per item and the Plan placeholder; an empty section drops its heading only when the heading is exactly a section name. StripNotes cuts from the first note to the section end. Terminal detail view puts a label wider than 12 columns on its own wrapped line. No UI or dist change."
outcome-why: "Both functions cut whole sections, so typed prose was saved in the file but shown in neither the web panel nor the terminal detail view (Progress prose: web only)."
outcome-resolves: "DoD 1-5 proven by the tests named on each item; DoD 6 stays superseded by TestDetailKeepsChecklistProse. go vet ./... and go test ./... pass. Checked: concurrency, permissions, failure halfway do not apply (read-only functions); unusual input: empty, CRLF, indented lines, code block, duplicate section names, double proof, own-text headings, long heading."
review-summary: |-
  1. core/ticket/bodyview.go:67 closeSection drops a checklist heading that has no prose under it even when the heading itself says something: '### Plan B: after the freeze' above items, or '#plan the rollout with ops' typed under Progress, vanish from the panel. Definition-of-done item 5 lists what may be left out and headings with own text are not on it. Drop the heading only when its text is exactly a section name (compare with the names in kinds, dash and underscore as space, case ignored); otherwise count it as kept.
  2. internal/tui/view.go:1013 renderBodySections pads the label to 12 columns but 'definition of done' has 18, so the first prose line now shown under it runs 2 columns past the width and the follow-up split pane cuts a word (reproduced at widths 60, 80, 100). Wrap the first line by the real label width, or put a label longer than 12 on its own line.
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Web panel hides body text typed under Progress or inside a checklist section

## Definition of Done

- [x] Prose under '## Progress' before the first note, and with no note at all, shows in the web panel
  proof: TestStripNotesKeepsProse (prose with no note, before the first note); TestWebPanelKeepsTypedProse
- [x] Prose lines inside Plan, Definition of Done and After done show in the web panel beside their items
  proof: TestStripChecklistSectionsKeepsProse; TestWebPanelKeepsTypedProse
- [x] Notes and checklist items still show once each; a Go test covers each case; the terminal detail view is checked for the same loss
  proof: TestWebPanelKeepsTypedProse (notes and items once); TestDetailKeepsChecklistProse; TestDetailProseUnderLongLabelFits (widths 60, 80, 100)
- [x] A fresh ticket's panel shows no template placeholder, no empty section and no bare heading, also with CRLF line endings and after steps were added under the placeholder
  proof: TestStripChecklistSectionsKeepsProse (fresh, fresh CRLF, placeholder above items, empty sections, section names in any case/dash/underscore); TestStripNotesKeepsProse (empty section, CRLF); TestWebPanelKeepsTypedProse (fresh ticket)
- [x] Acceptance rule: showing a stray line is better than losing body text; only parsed items, their shown proof, notes and the exact template line are left out
  proof: core/ticket/bodyview.go: a heading goes only when empty and exactly a section name; TestStripChecklistSectionsKeepsProse (headings with their own text stay, second proof, orphan proof, angle brackets)
- [-] seen by a person: 'jaira' in a terminal, detail view of a ticket with prose under Plan: the prose stands readable below the checklists
  proof: not needed: the Go test over the rendered terminal detail view (plan item 7) proves it; the teamlead allows a person's item only where nothing else can
- **2026-12-22 07:25 · Kinan** — parent session: orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead); branch feat/tq4yrm carries TQ4YRM, G3FG8F, 17AV52 in this order, base origin/feat/web-board 9c6cc3f4
- **2026-12-22 07:40 · Kinan** — Found by a run (throwaway Go tests over NewBody tickets and the terminal detail view, deleted again).
Web panel: lost are prose and indented lines under an item in Plan, Definition of Done and After done, and prose under '## Progress' with no note and before the first note. 'rest' held only the Options section each time. Notes and items showed once.
Terminal detail view: loses the same prose in the three checklist sections. Progress prose shows there, because it never calls StripNotes.
Callers. StripChecklistSections: internal/cli/web_panel.go:79 and internal/tui/view.go:1490. StripNotes: internal/cli/web_panel.go:79 and core/ticket/body_test.go:133. So one fix in core/ticket/bodyview.go repairs both boards; the terminal is part of item 3.
A fresh ticket holds the line '<Steps, in order - filled in by ...>' under Plan (core/ticket/body.go:67). It is hidden today only because the whole section is cut, and it stays in the file after steps are added (316 tickets here carry it). Git history knows one wording.
- **2026-12-22 07:40 · Kinan** — Shape decided: leftover prose stays in the panel's existing Body section, under its own heading ('## Plan', '## Progress'), between the checklists and the notes. The Body section already renders markdown, so neither the UI source nor dist changes.
Not chosen: prose drawn between the items. That needs a new field per item, UI and terminal changes, and a dist rebuild, for the same text.
A removed item leaves an empty line, or the lines under two items would run together as one paragraph.
The placeholder is matched as the exact line, not as '<...>': a person may type a link or a tag in angle brackets.
A second 'proof:' line under one item: the parser keeps the last one, so the earlier one is shown as prose.
Left as it is: any line starting with '#' whose words name a section is a heading to every parser in core/ticket, so it is dropped when nothing stands under it. Markdown link definitions ('[a]: http://...') draw nothing in any markdown view.
Class of fault: a view cuts more than the other view shows. Input classes for the tests: empty section, untouched template, CRLF, indented lines, a code block, several sections with the same name. Concurrency, permissions and failure halfway do not apply: these are pure functions that only read.
- **2026-12-22 08:03 · Kinan** — critique: two findings, both reproduced with throwaway tests.
1. core/ticket/bodyview.go:67 closeSection drops a checklist heading that has no prose under it even when the heading itself says something: '### Plan B: after the freeze' above items, or '#plan the rollout with ops' typed under Progress, vanish from the panel. Definition-of-done item 5 lists what may be left out and headings with own text are not on it. Drop the heading only when its text is exactly a section name (compare with the names in kinds, dash and underscore as space, case ignored); otherwise count it as kept. The earlier note accepts this loss; item 5 does not, and item 4 asks for no bare heading only on a fresh ticket. None of the 337 ticket files here has such a heading today. Add a case each to TestStripChecklistSectionsKeepsProse. The terminal hides headings with nothing under them by its own older rule; leave that.
2. internal/tui/view.go:1013 renderBodySections pads the label to 12 columns but 'definition of done' has 18, so the first prose line now shown under it runs 2 columns past the width and the follow-up split pane cuts a word (reproduced at widths 60, 80, 100). Wrap the first line by the real label width, or put a label longer than 12 on its own line. Add a test with a long prose line under Definition of Done.
Older tickets, checked over all 337 files: notes outside Progress (this ticket has 3 under Definition of Done) show as text under that heading in both views; before, neither showed them. Notes in the older form '- **date** — text' without an author are not parsed as notes; the panel hid them, now it shows them under Progress. Both are better than before, nothing to change. They are not counted as notes and stand as raw markdown.

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/ticket/bodyview_test.go: failing table test for StripChecklistSections: prose before, between and after items in Plan, Definition of Done and After done stays under its heading; items and proofs are gone; the earlier of two proofs stays; a proof with no item above it stays; empty section, NewBody template, placeholder above real items and CRLF leave no heading; a code block keeps its lines
- [x] same file: failing test for StripNotes: prose with no note, prose before the first note (note and its continuation lines gone, prose once), empty section, a section after Progress; the cases in TestProgressHeadingIsAWholeLine stay unchanged
- [x] core/ticket/body.go: name the Plan placeholder line as one unexported constant, used by NewBody and by StripChecklistSections
- [x] core/ticket/bodyview.go StripChecklistSections: inside a checklist section leave out only parseCheckbox lines (put an empty line there), the proof line the parser keeps for an item, and the placeholder; write the heading only when a non-blank line is left; correct the comment
- [x] core/ticket/bodyview.go StripNotes: cut from the first noteStart match to the end of the section instead of the whole section; drop the heading only when nothing but blanks stands before it; correct the comment
- [x] internal/cli/web_panel_test.go: panel 'rest' of a ticket with prose in all four sections holds each prose line once and no item or note; 'notes' and the item lists still hold theirs once; a fresh ticket's 'rest' is Options only
- [x] internal/tui/checklist_test.go: the detail view shows prose of the three checklist sections once and each item once, no placeholder
- [x] core/release/notes/G3FG8F.md: one line, web panel and terminal detail view now show text typed under Progress or between checklist items
- [x] run go vet and go test ./... in docker, commit with the ticket file, push; no change to core/web/ui, no dist rebuild

## Progress
- **2026-12-22 08:13 · Kinan** — Critique round 1 fixed. An empty checklist heading goes only when its text is exactly a section name (any case, dash/underscore as space); '##Plan ##' or 'Plan:' therefore stays, on purpose. Terminal: a label wider than 12 columns takes its own wrapped line, so prose keeps the normal column.
