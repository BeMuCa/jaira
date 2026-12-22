---
id: 01MADBY55XVA8Y9HAR2WG3FG8F
title: Web panel hides body text typed under Progress or inside a checklist section
status: done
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
commits:
  - 1b90b9f2857fe59ca450a9a914fc37053f80e120
  - d24178a8a792097d2013669b2df07657bfc18b96
  - 1ee986951b7f2eb16631417ab8ecbc3a8fd7f965
  - 8768422946fc9aaa3b27cfd938ec35ca285105a9
  - 027e7524704e77d044e4f12e5e88f1561fbbd0e3
  - 3f4b63a99824865fb055048a16e53ffe71ec81ca
created-at: 2026-12-21T22:35:43Z
updated-at: 2026-12-22T14:24:24Z
updated-by: Kinan
claimed-by: DZQ75T-951767
claimed-at: 2026-12-22T10:01:36Z
outcome-what: "Only '#' signs followed by a space are a heading in the terminal detail view and in the checklist strip; a heading with its own text and nothing below keeps its label; bare section names still go when empty. The web panel strips the notes before the checklists."
outcome-why: "Lines like '#79 is the cause' never reached the terminal, and text after an emptied checklist section below Progress never reached the web panel."
outcome-resolves: "DoD 7: TestBodySectionsKeepHashLines. Round 4: TestWebPanelKeepsTypedProse shows '### Details' and its prose after an emptied '## After done' once, note and item once; StripNotes has no other caller beside StripChecklistSections."
review-summary: "Text a person types into a ticket body is no longer lost in the web panel or the terminal detail view. Before, both cut the whole Plan, Definition of Done and After done sections, and the web panel cut all of Progress. Now only what is drawn elsewhere is left out: the checklist items, the proof shown for each, the notes and the template line under Plan. Everything else stays under its heading, and a heading goes only when it is empty and is just a section's name. In both views only '#' signs followed by a space are a heading, so '#79 is the cause' shows as text; in the terminal a heading with its own text keeps its label with nothing below it. The web panel takes the notes out before the checklists, so text after an emptied section below Progress stays. Full review of the change against origin/feat/web-board at 027e7524."
round: 4
back-from: critique
back-by: lane
back-count: 1
review-gaps: "note: limit: criterion 6 (seen by a person) was struck out in favour of a rendering test and no person has looked yet; step 5 of the check covers it"
test-verdict: "pass: 87684229: same gates green; DoD 1-5 and 7 verified, 6 left as it stood for the person; '#79', '#42' between items, '### Plan B' and prose after an emptied section show once in the panel answer and in the terminal at 60/80/120; fresh and CRLF tickets show no empty section; unknown ticket 404 / exit 5; the change writes nothing"
hunt-verdict: "pass: bughunt done at 87684229, 1 change finding, not a blocker (release note wording), 1 pre-existing filed as 6XEGVB"
review-verdict: "accept: criteria 1 to 5 and 7 hold at 027e7524, in the code, in the tests and on a real board in both views; no blocker. Criterion 6 is struck, not seen by a person"
review-round: 4
review-check: |-
  1. Do steps 1 to 3 of the check on TQ4YRM: they build /tmp/jaira-try as $J and make a throwaway board with the ticket Demo.
  2. $J pull <id of Demo> , then open its file in .jaira/tickets/ in an editor. Type these lines and save: "Prose under plan." below ## Plan ; "Prose between." and "#42 blocks this" below the item in ## Definition of Done ; "Prose under progress." and "#79 is the cause" below ## Progress ; "### Plan C: after the freeze" as the last line. Then run: $J note <id of Demo> "a note"
  3. Run: $J web --port 4811 & (it goes on in the background). Open http://127.0.0.1:4811/ and the ticket Demo. The Body part shows each typed line once, under Definition of Done, Plan and Progress. The item "one" shows once under Done when, the note once under Notes. The line starting <Steps, in order is nowhere.
  4. Create a second ticket with $J create Fresh --goal g --context c --dod one and open it on the web. Its Body shows Options only, no empty Plan or Progress heading.
  5. Stop the web board with kill %1 and run $J. Press Enter twice: once for the board, once for Demo. The same lines stand readable below the checklists, "#42 blocks this" and "#79 is the cause" included, and "plan c: after the freeze" has a line of its own. Make the window narrow: no line runs past the edge.
review-verdict-gaps: "note: limit: criterion 6 (seen by a person) was struck out in favour of a rendering test and no person has looked yet; step 5 of the check covers it"
question: ""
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
- [x] Terminal detail view: only '#' signs followed by a space are a heading, a heading with its own text and nothing below it keeps its label, and the hunt's four examples show; tested through renderBodySections; a fresh ticket still shows no empty section
  proof: internal/tui/checklist_test.go TestBodySectionsKeepHashLines: hunt's four examples and fresh ticket through renderBodySections at 80 and 24; rule in core/ticket/bodyview.go HeadingText and BareSectionName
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
- **2026-12-22 08:18 · Kinan** — critique round 2: none. Both round-1 findings are fixed: headings with their own text stay (core/ticket/bodyview.go:86), a label over 12 columns gets its own line (internal/tui/view.go:1015). Callers checked: the web panel and the terminal detail body, which the split pane shares. A throwaway test over 318 ticket and logbook files found no body line lost and no checklist item doubled. Left alone per the round-1 note: the terminal still hides a heading with nothing under it.
- **2026-12-22 09:14 · Kinan** — critique: round 4, no finding. The finding of 08:58 is fixed in 87684229: internal/cli/web_panel.go:79 calls StripNotes first, and TestWebPanelKeepsTypedProse has the body.
Compared old and new order: all 341 markdown files under .jaira give the same text. 600000 random bodies: nothing doubled, 1667 lines the old order lost now show.
One case shows less than before (10 lines in the random bodies): a checklist section typed inside Progress, an item with a proof, then a note with its own 'proof:' line. The parser gives the note's proof to the item, so the item's real proof shows nowhere.
Let stand: the cause is checklistUnder in core/ticket/schema.go (e7577d98, older than this branch), and no ticket has such a body. Follow-up ticket filed.
Tests: core/ticket and internal/tui green. internal/cli had one failure, TestWebMoveRefusesATicketThatLeftTheLaneShown, 'TempDir RemoveAll cleanup: directory not empty', no assertion; alone it passes 5 of 5.
- **2026-12-22 14:24 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word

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
- **2026-12-22 08:22 · Kinan** — bughunt: change: blocker: internal/tui/view.go:1034 - class: renderBodySections turns every line starting '#' into a section label and drops a label with no text under it, so lines the strip now keeps never reach the terminal; also view.go:989 (flush, not filled). Examples: under ## Progress '#79 is the cause' or '#plan the rollout with ops' renders nothing; '### Plan B: after the freeze' above checklist items renders nothing; '#42 blocks this' between Plan items renders nothing. Web shows all four (rest keeps them). Unclear mark: the dropping code is older than the ticket, but the ticket's own test inputs (core/ticket/bodyview_test.go 'headings with their own text stay') and its release note promise them in the terminal view. ran: scratch test on a copy rendering StripChecklistSections output through renderBodySections at width 80, all four give ""
- **2026-12-22 08:22 · Kinan** — hunt report: 1 finding (1 change, blocker), note on G3FG8F | read whole: core/ticket/body.go, core/ticket/bodyview.go, internal/tui/view.go (plus checklist.go and the parser part of schema.go); read as diff or call site only: bodyview_test.go, checklist_test.go, web_panel_test.go, release note | not checked: rest of core/ticket and internal/tui packages; whether raw escape sequences in a ticket body reach the terminal through the renderer.
- **2026-12-22 08:22 · Kinan** — bughunt: done at 84beab9c - 1 finding (1 change, 0 pre-existing) in 6 files, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/G3FG8F.md core/ticket/body.go core/ticket/bodyview.go core/ticket/bodyview_test.go internal/cli/web_panel_test.go internal/tui/checklist_test.go internal/tui/view.go
- **2026-12-22 08:30 · Kinan** — testing: note: edge: hunter's 'change: blocker' view.go:1034 counted as not blocking. The terminal treats every '#' line as a section label and drops one with nothing under it; that renderer rule predates this ticket (same at 9c6cc3f4), critique round 1 said leave it, and the goal is the web panel, which shows all such lines. Release note says 'shows in the web panel and the terminal detail view': true except for lines starting '#' with no text below. Fix if wanted: treat only '#' followed by space as a heading and keep an empty label.
- **2026-12-22 08:38 · Kinan** — review: terminal drops lines starting with # that have nothing under them: follow-up, not this ticket. The rule in view.go:1034 is older, the goal is the web panel, which shows them. A fix must decide which empty headings show. No ticket filed: the lane prompt leaves that to the person.
- **2026-12-22 08:38 · Kinan** — review: done at 84beab9c
- **2026-12-22 08:39 · Kinan** — review: verdict accept, no blocker, but the move to signoff is refused by the installed jaira 0.6.13: 'no bug hunt finished on it'. The hunt note is there (bughunt: done at 84beab9c); 0.6.13 looks for notes under the first '## Progress' it finds, which on this ticket is inside a criterion. Options:
1. Move with the branch build, which finds Progress by whole line: /tmp/claude-1000/s/991345195485/scratchpad/jaira-branch move G3FG8F --to signoff (recommended; needs the teamlead's word, the house rules allow that build for notes only)
2. A person moves it with the installed jaira and --force
3. Leave it in review until the installed jaira has the MF8HD1 fix
- **2026-12-22 08:39 · Kinan** — decision (teamlead 2026-12-22): the hunt finding on internal/tui/view.go:1034 (flush, 989) is fixed in this ticket, in one more round. Lines like '#79 is the cause' or '#42 blocks this' are ordinary text and the release note says the terminal shows them. Only '#' signs followed by a space are a heading, and a heading with no text below it keeps its label. Test through renderBodySections with the hunt's four examples. An empty section the views leave out today (a fresh ticket's Progress, an untouched Plan) still must not appear: definition-of-done item 4 stands.
- **2026-12-22 08:40 · Kinan** — decision (teamlead 2026-12-22): the move review -> signoff is made with a build of this branch, without --force, once the follow-up hunt's closing line names the new head and the dry run passes. Why: the installed jaira 0.6.13 finds '## Progress' inside a criterion of this ticket and so does not see the hunt note; this branch matches the heading as a whole line (MF8HD1).
- **2026-12-22 08:48 · Kinan** — Round 3: one rule, ticket.HeadingText ('#' signs then space or end), used by renderBodySections, StripChecklistSections and ReadsAsStructure. A '#42 ...' line naming no section now stays inside its checklist section; the parsers are unchanged and still end the section there, so items after it are unparsed and show as text. Bare names that may go when empty: the checklist and options names, Progress, and Notes (older tickets seed it).
- **2026-12-22 08:58 · Kinan** — critique: internal/cli/web_panel.go:79 strips the checklists before the notes, so body text after an emptied checklist section below Progress is in no place in the web panel; call StripNotes first: DropLeadingTitle(StripChecklistSections(StripNotes(t.Body)))
Body that loses text (ran at 1ee98695): '## Progress', a note, '## After done', '- [ ] item', '### Details', 'prose'. The panel's rest is empty; the same with '# Other' as the last heading.
Why: the strip drops the emptied '## After done' heading, so the notes section in the stripped body runs on over '### Details' and StripNotes cuts it. Notes() reads the original body and ends at '## After done', so the text is no note either. Breaks definition of done 2 and 5. Older than this ticket (same at 9c6cc3f4), but it is the ticket's goal. The terminal view is right, it does not call StripNotes.
Add this body to the Go test of the web panel (internal/cli/web_panel_test.go).
Checked: 200000 random bodies with '#79', '#plan x', '# x', CRLF, items, proofs. Every line shows exactly once in the terminal; in the web panel too when the order is swapped.
Let stand: a hand-edited note that holds a line such as '#plan' and then a checkbox shows that item in the note and in the checklist. The parser reads it so, it is older, and 'jaira note' guards against it (ReadsAsStructure). Twice is better than lost.
- **2026-12-22 09:26 · Kinan** — bughunt: change: core/release/notes/G3FG8F.md:2 - class: the note says a '#79 ...' line is text now, not a heading, which holds for the views only; the checklist parser (core/ticket/checklist.go:616-619, older than the ticket) still ends the section on any '#' line, or starts one if it names a section; example: DoD '- [x] one / #79 is the cause / - [ ] two' parses as 1 item, so the unticked 'two' is not read by the gate; ran: scratch go test on checklistUnder (1 [{one done}]). not a blocker: the note line is what this change wrote wrong; fix by narrowing the line
- **2026-12-22 09:26 · Kinan** — bughunt: pre-existing: core/ticket/checklist.go:616-619 - class: any line starting '#' ends or starts a checklist section, unlike HeadingText; also the first pass of StripChecklistSections (core/ticket/bodyview.go:74-77) follows the same rule; example: an unticked Done-when item below a hand-typed '#79 ...' line is not counted, so the terminal gate can pass with it open; blame: older than the ticket's commits; ran: scratch go test (2 boxes, 1 parsed)
- **2026-12-22 09:26 · Kinan** — hunt report: 2 findings (1 change not a blocker, 1 pre-existing), notes on G3FG8F | follow-up hunt, diff 84beab9c..87684229 only, with body.go, bodyview.go and the TUI section renderer around it | not run: the go test suites and e2e
- **2026-12-22 09:26 · Kinan** — bughunt: done at 87684229 - 2 findings (1 change, 1 pre-existing) in 8 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/G3FG8F.md core/ticket/body.go core/ticket/bodyview.go core/ticket/bodyview_test.go internal/cli/web_panel.go internal/cli/web_panel_test.go internal/tui/checklist_test.go internal/tui/view.go
- **2026-12-22 09:28 · Kinan** — hunt correction: both findings above name core/ticket/checklist.go:616-619; the file is core/ticket/schema.go:616-619 (checklistUnder at 610). git blame: 0bcb3e803 and 1ac96d71f, neither names G3FG8F, so the pre-existing mark holds
- **2026-12-22 09:28 · Kinan** — bughunt: done at 87684229 - 2 findings (1 change, 1 pre-existing) in 8 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/G3FG8F.md core/ticket/body.go core/ticket/bodyview.go core/ticket/bodyview_test.go internal/cli/web_panel.go internal/cli/web_panel_test.go internal/tui/checklist_test.go internal/tui/view.go
- **2026-12-22 09:35 · Kinan** — testing: note: edge: hunter's release-note finding stays for review (core/release/notes/G3FG8F.md:2 says a '#79' line is text; true for the views, not for the checklist parser). The pre-existing parser finding is filed as 6XEGVB, with the '### Plan B' heading inside Definition of Done that is read as a Plan section (seen: dodone listed under plan, DoD items empty).
- **2026-12-22 10:04 · Kinan** — review: done at 027e7524
- **2026-12-22 10:05 · Kinan** — hunt report: 0 findings | follow-up hunt, diff 87684229..027e7524: only core/release/notes/G3FG8F.md:2 changed, checked against checklistUnder (core/ticket/schema.go:610) and StripChecklistSections; the other 7 files are unchanged since the last hunt | no tests run (no code changed); this hunter saw the whole ticket through jaira show, not only the closing line, so the read was not blind
- **2026-12-22 10:05 · Kinan** — bughunt: done at 027e7524 - 0 findings (0 change, 0 pre-existing) in 8 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/G3FG8F.md core/ticket/body.go core/ticket/bodyview.go core/ticket/bodyview_test.go internal/cli/web_panel.go internal/cli/web_panel_test.go internal/tui/checklist_test.go internal/tui/view.go
- **2026-12-22 10:05 · Kinan** — review -> signoff is made with a build of this branch, without --force (teamlead 2026-12-22). Why: the installed jaira 0.6.13 finds '## Progress' inside a criterion and does not see the hunt note. The hunt's closing line names the head 027e7524 and the dry run passed.
- **2026-12-22 10:06 · Kinan** — report: text typed under Progress or between checklist items shows in the web panel and the terminal detail view | signoff, context unknown | open: follow-ups 0T35J1, 6XEGVB (parser reads '#79' as a heading); merge is the teamlead's
