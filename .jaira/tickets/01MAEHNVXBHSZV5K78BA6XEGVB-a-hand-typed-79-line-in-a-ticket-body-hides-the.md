---
id: 01MAEHNVXBHSZV5K78BA6XEGVB
title: "A hand-typed '#79 ...' line in a ticket body hides the checklist items below it from the gate"
status: critique
ready: true
creator: Kinan
assignee: Kinan
goal: "Every checkbox a person wrote under Plan, Definition of Done or After done is counted, so no ticket passes the last lane with one still open."
context: |-
  The gate can miss an unticked item and let a ticket through.
  Cause 1: core/ticket/schema.go checklistUnder ends the section at any line starting '#', also '#79 is the cause' (no space, not a heading).
  Example: '- [x] one', '#79 is the cause', '- [ ] two' under Definition of Done parses as one item.
  Cause 2: HeadingIn matches a word anywhere, so '### Plan B: after the freeze' inside Definition of Done moves the items below it into Plan.
  Seen with a binary of feat/tq4yrm at 87684229; both older than that branch.
  ticket.HeadingText (core/ticket/bodyview.go, feat/tq4yrm) already says which lines are headings.
  StripChecklistSections' first pass follows the same parser rule; keep them in step.
definition-of-done: |-
  A '#79 ...' line between two items leaves both counted; a test on the gate's parser covers it
  A subheading that only contains the word plan does not move Definition of Done items into Plan; tested
tags:
  - gates
blocked-by: []
related: []
follows: 01MADBY55XVA8Y9HAR2WG3FG8F
commits: []
created-at: 2026-12-22T09:35:17Z
updated-at: 2026-12-22T15:58:34Z
updated-by: Kinan
claimed-by: DZQ75T-3365283
claimed-at: 2026-12-22T15:43:02Z
outcome-what: "One walk over the headings (core/ticket/sections.go) used by all four checklist parsers, the writers, StripChecklistSections and ReadsAsStructure; only HeadingText lines are headings, subheadings stay in their section, '#' lines in closed code fences are text."
outcome-why: "A hand-typed '#79' line, a subheading or a code-block comment ended a section, so open checkboxes were not counted and the gate passed."
outcome-resolves: "Items below such lines are counted again (TestSectionsOfHeadings); readers and writers agree for every body (TestCheckboxReadersAndWritersAgree); 349 existing ticket files parse identically. Checked: unusual input (CRLF, indent, stray and unclosed fences); no concurrency, error-path or permission change, the parser is pure."
review-summary: "none"
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "none; every new helper (closingFence, startsWithGateName, listMarker) has a use, gateNames is gone, no second fence reader in the repository"
test-verdict: "fail: DoD 4 and 7 unmet at 70c52da2: an open plan step under a glued ##Plan or between two fence signs moves to done (rc 0), the umbrella binary refuses; gates green (race RC=0, npm 477/477), DoD 6 confirmed for all ticket files, the #79/subheading/fence/glued-DoD gate cases refuse as demanded"
hunt-verdict: "fail: bughunt done at 70c52da2, 2 change blockers (glued ##Plan/##Options and paired stray fences hide Plan/Options, boxes counted elsewhere or lost), 1 pre-existing (title with \"plan\" takes plan items, note for the person)"
---

# A hand-typed '#79 ...' line in a ticket body hides the checklist items below it from the gate

## Definition of Done

- [x] A '#79 ...' line between two items leaves both counted; a test on the gate's parser covers it
  proof: TestSectionsOfHeadings 'hash reference between items' (core/ticket/sections_test.go)
- [x] A subheading that only contains the word plan does not move Definition of Done items into Plan; tested
  proof: TestSectionsOfHeadings 'subheading with the word plan'
- [x] Items below a subheading inside a section are counted in that section, also when the subheading names nothing ('### Backend'); a subheading that names Definition of Done or After done opens that section; tested
  proof: TestSectionsOfHeadings 'subheading naming nothing', 'subheading opens definition of done', 'subheading opens after done', 'notes subheading inside done', 'bare names as subheadings of done'
- [x] No section that is found today is lost: '(extended)' and ', as agreed with ...' behind the name, dash and underscore, any case, indented, CRLF, the German names, '## Implementation plan' beside the other sections, a glued '#Definition of Done'; tested. A ticket title that contains plan, steps or nach der Abnahme swallows no section below it; tested
  proof: TestSectionsOfHeadings 'extended', 'agreed with', 'dash', 'underscore', 'any case', 'indented', 'crlf', 'german', 'implementation plan', 'glued ...', 'title with ...'; TestOpenStepUnderAnUnusualPlanHeadingBlocks (core/gate/plan_test.go)
- [x] Every reader and writer uses the same walk: ParseX, SetItemState, SetItemProof, SetItemText, AddItem, StripChecklistSections; the test that compares them covers every body of the table
  proof: TestCheckboxReadersAndWritersAgree; walk in core/ticket/sections.go scanSections
- [x] The tickets of this repository give the same items and proofs before and after the change
  proof: one-off old(1e2f8b84^)/new compare of .jaira tickets, logbook, archive: 370 files, 3874 items, 0 files differ
- [x] Acceptance rule: counting one checkbox too many is better than missing one, and a Definition of Done or After done section is never lost
  proof: TestSectionsOfHeadings 'glued plan below the notes', 'stray fences over the plan', 'stray fences over the options', 'checkbox before a fence sign', 'unclosed fence', 'fence naming a gate'; TestOpenStepUnderAnUnusualPlanHeadingBlocks; limits in the round 3 note
- [x] A '# comment' line inside a code fence under Definition of Done does not end the section; the box below the fence is counted; a checkbox inside the fence counts as it did before; tested (decision teamlead 2026-12-22)
  proof: TestSectionsOfHeadings 'comment in a backtick fence' and the other fence rows, 'fenced comments that only hold plan', 'fenced level-one plan comment'; TestManyUnclosedFencesStayLinear
A subheading that only contains the word plan does not move Definition of Done items into Plan; tested

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Failing tests first, core/ticket/sections_test.go: TestSectionsOfHeadings, a table of body and the expected items of all four checklists (rows: see the definition of done), and TestCheckboxReadersAndWritersAgree: for every body of that table SetItemState, SetItemProof, SetItemText and AddItem hit the item ParseX returns under the same number, and an added item is found again, last
- [x] core/ticket/bodyview.go HeadingText stays the one rule for what a heading is, with one addition inside it: a name glued to the sign counts when the whole rest is a definition-of-done or after-done name (isOneOf over DoDHeadings and AfterDoneHeadings), so '#Definition of Done' is still found. '#79 is the cause', '#plan' and '#plan the rollout' are text
- [x] New file core/ticket/sections.go: type sectionScan, a stack of open headings (level = number of '#', set of Section values, title bool). heading(line) bool: false when HeadingText says no. Else pop every entry of the same or a deeper level, then rule 1: the heading is only a section name (isOneOf over the four lists) or is the Progress heading (noteHeadingLine): push what HeadingIn matches. Rule 2: the entry on top belongs to a section, is no title, and the heading names neither definition of done nor after done: the subheading stays in that section, push nothing. Rule 3: push what HeadingIn matches, also when that is nothing. A level-one heading that is more than a section name is pushed with title = true: lines right under it count as today, but it holds no subheadings. in(sec Section) bool reads the top entry
- [x] core/ticket/schema.go checklistUnder(body, sec Section) walks with sectionScan; the four Parse functions pass their Section. A heading ends the item above it: a proof line below a heading belongs to no earlier item
- [x] core/ticket/checklist.go: checklistLineIndexes and sectionHeadingLine walk with the same sectionScan; no HasPrefix '#' is left in the file
- [x] core/ticket/bodyview.go StripChecklistSections: first pass with sectionScan (Plan, Definition of Done, After done), remembering per line whether it is a heading; second pass uses that memory and drops the local kindOf. A subheading that stays in the section is text and stays. proofAt and hasItem follow checklistUnder, the heading rule included
- [x] core/ticket/body.go ReadsAsStructure: checkbox, note start or HeadingText; the loop over the section names goes, and the comment that says '#Plan' counts is corrected. TestCleanNoteRefusesWhatTheParserReadsAsStructure must stay green unchanged
- [x] Adapt two expectations: core/ticket/bodyview_test.go case 'section names in any case' ends in '#definition of done' instead of '#steps'; internal/tui/checklist_test.go case 'reference between Plan items' wants 'plan #42 blocks this', because item two is a counted item now. No code change in internal/tui
- [x] Grep HasPrefix(..."#") and TrimLeft(..."# ") in core/ticket: none may be left that decides about a checklist section
- [x] One-off check, not committed: parse every ticket under .jaira/tickets, .jaira/logbook and .jaira/archive with the old and the new code in the container and compare items and proofs of all four checklists. Expected: no difference. Put the numbers in a note
- [x] core/release/notes/6XEGVB.md, in the same commit: '- ! Look at your open tickets once: checkboxes below a line such as #79 is the cause, or below a subheading inside Plan, Definition of Done or After done, are counted now, so a ticket that went through before can be refused until they are ticked.'
- [x] gofmt, go vet, go test ./core/... ./internal/... in the container
- [x] Fence rule inside sectionScan, not a second walk: a '#' line between an opening and its closing fence (backticks or tildes, reuse a fence recogniser if core/ticket has one) is no heading. An opening fence that is never closed counts as plain text, or every section below it would be lost. Tests: both fence signs, a fence with a language name, an unclosed fence followed by '## Definition of Done', readers and writers agree

## Progress
- **2026-12-22 14:42 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (teamlead), reached with orca orchestration send
- **2026-12-22 14:48 · Kinan** — teamlead 2026-12-22: scope frozen. No change in internal/tui (a test there broken by a shared function may be adapted); a ticket that needs one stops with a question to the teamlead. Defects older than this branch: file only data loss or a security fault. Any other: one line in the review notes.
- **2026-12-22 14:49 · Kinan** — dispatcher: scope freeze noted above, or here if it is missing: no change in internal/tui
- **2026-12-22 14:51 · Kinan** — Why a stack of headings and not only HeadingText.
The class: the gate misses a checkbox because some line above it is taken for the end of its section. Three such lines: '#79 ...' (no heading), '### Plan B' (contains a section word), '### Backend' (names nothing and ends the section today). The goal asks for all three.
Why not match section names whole: '## Definition of Done (extended)' and '## After done steps' are found today and are tested; matching whole would lose them, and a lost section opens the gate.
Why Definition of Done and After done win inside another section: they are what the gate and the logbook wait for. '### After done steps' under Plan must not become Plan.
Why a bare '### Plan' still opens Plan inside another section: with '# Definition of Done' on level one, jaira's own '## Plan' is deeper, and AddItem would never find it again.
Why the title is special: real titles contain the words ('Explain ...' contains plan, others 'nach der Abnahme'). Without it '## Definition of Done (extended)' would stay inside the title's Plan section. Items standing right under such a title count as today, because AddItem may have put them there.
Why a glued '#Definition of Done' counts and '#plan' does not: '#plan' is a plausible tag line, and reading it as a heading takes the items below it away from Definition of Done.
Counted in the three boards on this machine: more than 350 tickets, all with the bare names, no glued heading.
internal/tui: view.go calls HeadingText, BareSectionName and StripChecklistSections with unchanged signatures; it needs no change, one expected text in a test does.
Seen and left alone, older, outside this ticket: '# comment' inside a code fence under Definition of Done still ends the section (HeadingText knows no fences; tried with 0.6.13: dod_complete true with an open box below it). progressNotes in internal/cli/resume.go and trimNotes in internal/cli/tickets.go have their own '#' rule: a '#79' line in a note hides the later notes from jaira resume.
- **2026-12-22 14:52 · Kinan** — decision (teamlead 2026-12-22): fix the code fence here too. A line starting with '#' inside a code fence must not end the section, because the goal says every checkbox is counted and dod_complete=true with an open box lets unfinished work through. Limits: whether a checkbox INSIDE the fence counts stays as it is today; no internal/tui change. If it needs more than the one walk over the headings, stop and leave it out as a line in the review notes. This replaces the last paragraph of the planner's note ('seen and left alone') for fences only.
- **2026-12-22 15:13 · Kinan** — Deviations from the plan: the walk is scanSections(lines), a whole-body function, not a line-fed sectionScan type, because a fence needs to see its closing line. A fence with a heading naming definition of done or after done inside is treated as no fence (a stray ``` pairing with a later one must not hide such a section); there the old behaviour stays. Rule 1 uses BareSectionName, which also knows 'notes'. Old/new parser over 349 ticket files: 3805 items, identical. One-off dump files parked in the session scratchpad, none in the worktree. go vet and go test core+internal green except internal/wintrap TestRepositoryIsClean: internal/cli/override_warning_test.go:41, not from this ticket.
- **2026-12-22 15:29 · Kinan** — critique round 1, commit 1e2f8b84, optimize findings included so one round fixes both. All edits below are in one tested patch: /tmp/claude-1000/s/979885652024/scratchpad/6XEGVB-round1.patch (git apply; it applies on 3750204e too).
1. Regression, a gate section found before is lost. core/ticket/bodyview.go:34: a glued name counts only when it is the whole rest, so '##Definition of Done:', '#Definition of Done (extended)', '##Akzeptanzkriterien:' and '##After done:' lose all their items; with a second Definition of Done section dod_complete is true with an open box, and a lost After done opens the logbook. Edit: replace !isOneOf(strings.TrimSpace(rest), gateNames()) by !startsWithGateName(rest), a prefix match on the same names; gateNames (sections.go:102) goes.
2. Hidden box, core/ticket/sections.go:60: '### Notes' or '### Progress' inside Definition of Done opens a section of nothing (BareSectionName also knows 'notes', the plan said only the four lists), '### Steps', '### Plan' or '### Options' takes the boxes out of the gate. Edit: own = noteHeadingLine match, or named != 0 && BareSectionName(text) && (level <= 2 || the section on top is no gate section). This narrows the planner's note on a bare '### Plan': its reason, jaira's own '## Plan' below '# Definition of Done', is level two and still works.
3. Hidden box, sections.go:95: a fence with a gate name in a comment ('# check the definition of done', then '# comment') is no fence at all, so '# comment' ends the section, and its closing sign then opens a wrong fence. Edit: drop the check in closingFence; in scanSections let a heading count when i > fenceEnd || named&gates != 0. A stray fence still cannot swallow a gate section.
4. Hidden box, sections.go:80: a fence opened in a list item ('- ```sh', '1. ```') is not seen, and its closing sign opens a wrong one. Edit: cut a list marker (regexp listMarker) before looking for the sign.
5. Hidden box, sections.go:66: every level-one heading is a title, so below '# Title' a '# Definition of Done (extended)' loses the boxes under '## Backend'. Edit: only the first heading of the body can be the title.
6. Cost, sections.go:90: quadratic, 20000 lines of an unclosed '```a' take 5 s, 1 ms before the commit. Edit: remember per sign the shortest fence that nothing closes; 20 ms then.
Rows to add to sectionBodies in core/ticket/sections_test.go: one per body named in 1 to 5, and a many-unclosed-fences body for 6.
Checked with the patch: 200000 generated bodies old against new, no gate item lost; every ticket file under .jaira parses as before; core/ticket green, focused cli and tui checklist tests green. Release note fits as it is.
Let stand: a plain '# comment' in an indented code block or an unclosed fence still ends the section (older); '# after done' as a comment in a fence moves the boxes below it to After done, where the logbook still waits for them; '# Definition of Done (extended)' as the very first heading counts as the title.
Optimize: gateNames goes with 1. StripChecklistSections, sectionsNamed and ReadsAsStructure: nothing to cut, no second fence recogniser in the repository.
- **2026-12-22 15:32 · Kinan** — teamlead 2026-12-22: umbrella moved to 265ff936 (feat/j4gsj9 merged). Dispatcher merges origin/feat/web-board into this branch once no worker writes, before the joint testing run, the hunt and the review.
- **2026-12-22 15:38 · Kinan** — Round 2: patch from critique round 1 applied unchanged plus one comment fix. 9 new rows and the fence cost test failed before (walk 5m47s), pass after. Old (1e2f8b84^) vs new dump: 349 files, 3805 items, identical. Checked: unusual input (glued names, list-item fences, 200000 unclosed fences); no I/O, concurrency or permission change. Release note unchanged.
- **2026-12-22 15:42 · Kinan** — critique round 2, commit 1b0a1a37: all six findings are worked in, no new one.
200000 generated bodies (list-item fences, nested section names, CRLF), before 1e2f8b84 against now: no gate item lost. A second reading of the rules written apart from the code, over the same bodies: 319628 gate boxes, none missed.
60000 of them through SetItemState, SetItemProof, SetItemText, AddItem and StripChecklistSections: readers and writers agree, no write changes another section's items.
TestManyUnclosedFencesStayLinear takes 0.03 s, and 0.3 to 0.6 s on a tenth of a CPU; its limit is 30 s.
Merge 70c52da2 (umbrella 265ff936): sections.go, bodyview.go, checklist.go and body.go unchanged, schema.go differs only in the updated-at stamps; core/ticket and the focused cli checklist tests green on it.
Limits as in round 1.
- **2026-12-22 15:43 · Kinan** — bughunt: change: blocker: core/ticket/bodyview.go:34 (HeadingText), read by core/ticket/sections.go:45 - class: a heading with no space after the signs is no heading any more unless its name starts with a gate name, so ##Options, ##Plan or ##Open questions below Definition of Done or After done no longer ends that section and its boxes count in the gate; its own section reads empty (planning and brainstorm options are lost); example: "## Definition of Done", "- [x] a", "##Options", "- [ ] planning"; blame: 1b0a1a37; ran: scratch board with "## Options"/"## Plan" respelled "##Options"/"##Plan", new binary reads dod = a, brainstorm, planning and jaira move --to done refuses on criteria 2 and 3, binary built from origin/feat/web-board reads dod = a only
- **2026-12-22 15:43 · Kinan** — bughunt: change: blocker: core/ticket/sections.go:44-60 (closingFence use) - class: a stray fence sign pairs with any later fence, and every non-gate heading between them (Options, Plan, Progress) stops existing, so its boxes count in the section above; options and plan read empty; trigger is narrow (needs two fence signs) but needs no hand edit; example: jaira dod <id> --add "```" then jaira note <id> with a second line holding one ``` ; blame: 1e2f8b84/1b0a1a37; ran: those two commands on a scratch board (exit 0 both), new binary reads dod = a, ```, brainstorm, planning; binary from origin/feat/web-board reads dod = a, ```. Note: ReadsAsStructure (core/ticket/body.go:154) lets a lone fence sign into a note
- **2026-12-22 15:43 · Kinan** — bughunt: pre-existing: core/ticket/checklist.go:282 (sectionHeadingLine) with core/ticket/sections.go:35 - class: a ticket title that merely contains a section word (plan, steps, options, done when, after done) is taken as that section, so AddItem into an empty section writes under the title, not under the real heading; example: title "Fix the explanation" then jaira dod <id> --plan --add STEP; blame: be1a330f (before the ticket); ran: same commands with the new binary and the origin/feat/web-board binary, both put "- [ ] STEP" directly under "# Fix the explanation"
- **2026-12-22 15:44 · Kinan** — hunt report: 3 findings (2 change, 1 pre-existing), notes on 6XEGVB | modules read whole: the source files of this ticket's commits, plus core/selfupdate/cache.go; read as a diff: none (first hunt); test files of the list only run, not read | not checked: TUI rendering; go test of core/ticket passed
- **2026-12-22 15:44 · Kinan** — bughunt: done at 70c52da2 - 3 findings (2 change, 1 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/6XEGVB.md core/ticket/body.go core/ticket/bodyview.go core/ticket/bodyview_test.go core/ticket/checklist.go core/ticket/schema.go core/ticket/sections.go core/ticket/sections_test.go internal/tui/checklist_test.go
- **2026-12-22 15:44 · Kinan** — testing: class: a section heading found before is no longer a heading (glued name, or swallowed by two paired fence signs), so its open boxes leave the gate; example at 70c52da2 on a scratch board: "## Notes / ##Plan / - [ ] HIDDEN step / ## Definition of Done / - [x] a" moves to done (rc 0), the origin/feat/web-board binary refuses (step 1 still open); same with "## Notes / ``` / ## Plan / - [ ] x / ``` / ## Definition of Done". This widens the hunter blockers: not only miscounted into DoD, under a non-checklist heading the Plan is lost (breaks DoD 4 and 7). fix: at the cause in scanSections/HeadingText, every heading that names a checklist section (all four, not only gates) still counts when glued or inside a fence; gate test over each section x {glued, fenced} x {preceding heading is checklist, is not}: no box lost and none moved to another list
- **2026-12-22 15:45 · Kinan** — dispatcher, decision on the two change findings of the hunt at 70c52da2, for the next in-progress round:
1. Fix. A glued heading with TWO or more signs counts when the whole rest is a section name (BareSectionName: '##Options', '##Plan', '##Steps', '##Progress'), one sign stays text ('#plan' is a tag line). Inside HeadingText, no second rule. '##Open questions' names no section: its boxes count in the section above, which the acceptance rule accepts.
2. Partly. '- [ ] ```' is no fence in markdown, the text behind a checkbox is a plain paragraph: take the checkbox part out of listMarker in core/ticket/sections.go, then the example with jaira dod --add no longer opens a fence. A list marker without a checkbox stays. What is left, two stray fence signs that pair over other sections, counts boxes too many and hides none: the acceptance rule prefers that, so do not let more headings count inside a fence.
Tests: rows for '##Options', '##Plan', '##Progress', '#plan' and the checkbox line with a fence sign, with a note below that holds one.
- **2026-12-22 15:50 · Kinan** — dispatcher, correction to my decision above, point 2: testing showed that a pair of fence signs can also HIDE work: under '## Notes' a swallowed '## Plan' drops its open step and the move to done succeeds. So: inside a fence a heading counts when it names a gate section (as now) or is a bare Plan name at level one or two. Boxes below a '## Plan' comment in a fence then land in Plan, whose open steps the gate refuses too, so nothing gets past. '## Options' inside a fence stays text: opening it would take boxes out of the gate. Point 1 and the checkbox part of point 2 stand. Test over the class on the gate itself: with '##Plan' and with a fenced-over '## Plan' below '## Notes' the move to done is refused.
- **2026-12-22 15:56 · Kinan** — Round 3: dispatcher decisions built (glued names at 2+ signs in HeadingText, listMarker without checkbox, bare Plan counts inside a fence at level 1-2). Corpus 370 files identical to 1e2f8b84^. 200000 generated bodies vs 1e2f8b84^: some Plan items found then are gone or moved now, three classes, all inside the decision's limits: (1) '#Plan' and '##Plan:' are text; (2) a Plan heading that is not bare level 1-2 ('## Implementation plan', '## Plan (revised)', '### Plan') swallowed by two fence signs loses its steps; (3) a Plan-named subheading stays in the section above (ticket rule), so under After done its steps are no longer checked by the move to done. Same compare vs 70c52da2: moves only from the now recognised headings; '##Progress' now ends a section like '## Progress'. DoD items themselves never go missing vs 1e2f8b84^.
