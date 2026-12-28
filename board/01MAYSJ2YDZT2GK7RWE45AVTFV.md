---
id: 01MAYSJ2YDZT2GK7RWE45AVTFV
title: "Checkliste: eine Zeile mit # verdeckt offene Punkte vor dem Tor"
status: optimize
ready: true
creator: alex
assignee: Sascha
goal: Kein offener Punkt der Definition of Done bleibt ungezaehlt.
context: |-
  core/ticket/schema.go, checklistUnder: jede Zeile, die mit '#' anfaengt, gilt als Ueberschrift und beendet die Liste. Steht unter der Definition of Done '#79 ist die Ursache', zaehlen die offenen Punkte darunter nicht, und das Ticket kommt durch das Tor.
  Dazu: eine Zeile 'proof:' in einer spaeteren Notiz ohne Ueberschrift dazwischen ersetzt den Beleg des letzten Punkts.
  Gefunden beim Vergleich mit PR 392 (kinan9011, 2026-12-28), auf master im Code nachgelesen, nicht nachgestellt. Der PR hat eine eigene Loesung; sie ist Vorlage, uebernommen wird nur dieses Stueck, mit Nennung im Commit. Dort: core/ticket/sections.go.
definition-of-done: "Nur eine echte Markdown-Ueberschrift ('#' bis '######' mit Leerzeichen) beendet die Liste; '#79 ...' nicht; Test"
tags:
  - core
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:00:53Z
updated-at: 2026-12-28T18:52:25Z
updated-by: Sascha
claimed-by: NVV6MG-2771529
claimed-at: 2026-12-28T17:30:07Z
executed-by: opus-5-6 medium
outcome-what: "The checklist walk of PR 392 (kinan9011) decides which section a line stands in, for every reader and writer in core/ticket. On top: a proof counts only right below its item, indented text of an item is no heading, and resume, show --notes-last and the cockpit read notes to the next '## '."
outcome-why: "Any line starting with # ended a checklist, so open items below '#79 is the cause' were not counted and the ticket passed the gate; a proof: line in a later remark replaced the evidence."
outcome-resolves: "Open items below such a line, a subheading, a code comment or an item's own text are counted. Checked: unusual input (CRLF, fences, 200k fence lines, glued names), old against new on 986 real tickets without a difference; error paths, concurrency and permissions: nothing changed, the code is pure string work inside the existing lock."
review-summary: none
review-gaps: "round 2: nothing to remove; the detail view's stripping and rendering are the PR's own code with the proof pass cut to the one-line rule. Round 1: removed sectionLine.sub (back now, the detail view reads it) and four exported heading lists without an outside user"
test-verdict: "pass: core/ticket, core/gate, core/move, the changed tests in internal/cli and internal/tui, wintrap and the shipped-file check green at 744f250de; DoD 1-4 verified in the tree. Scratch board: '#79' line and a later 'proof:' line - before, one item, complete; now two items, first proof kept, move to done refused with exit 3 naming the open item; unknown item exits 3; a parallel dod and note both land. Not run here (machine full, teamlead's decision): whole suite, wide internal/cli, cockpit and page tests - CI of the pull request runs them; the two new cockpit assertions were run directly against board.ts and hold"
hunt-verdict: "fail: bughunt done at 744f250de, 4 change (2 blockers: a '#' line that is no markdown heading still hides open boxes; a comment naming a section moves boxes out of the Definition of Done), 1 pre-existing"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Checkliste: eine Zeile mit # verdeckt offene Punkte vor dem Tor

## Definition of Done

- [x] Nur eine echte Markdown-Ueberschrift ('#' bis '######' mit Leerzeichen) beendet die Liste; '#79 ...' nicht; Test
  proof: core/ticket/sections.go scanSections; TestSectionsOfHeadings ('hash reference between items', 'comment in an item', fences), TestAnOpenBoxBelowAPlanOrDoneLineAlwaysBlocks
- [x] Eine 'proof:'-Zeile gilt nur direkt unter ihrem Punkt; Test
  proof: core/ticket/schema.go checklistIn; TestSectionsOfHeadings ('proof below a remark', 'second proof', 'proof stays with its item')
- [x] Alle Stellen, die Abschnitte lesen oder schreiben, benutzen dieselbe Regel
  proof: checklists read and written: scanSections (TestCheckboxReadersAndWritersAgree); notes: ticket.NoteSpan in AppendNote, Notes, internal/cli progressNotes and trimNotes (TestNotesAreReadPastALineThatIsNoSection); cockpit hooks/board.ts NOTES_END
- [x] core/release/notes/<ID>.md sagt, dass offene Tickets dadurch abgelehnt werden koennen
  proof: core/release/notes/5AVTFV.md, first line

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 17:30 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 17:31 · Sascha** — decision (worker 2026-12-28): one rule, ticket.Heading: column 0, 1-6 '#', space or tab, then text. Column 0 because jaira itself indents a line to make it plain text (AppendNote, AddItem); an indented '# comment' in an item no longer ends the list. The Progress section keeps ending only at '## ' (level 2), as Notes always read it: a stored note on this board has '# Prompt' at column 0. Proof counts only on the line right below its item, the line SetItemProof writes. Not covered: a '# comment' at column 0 inside a code fence still ends the list; the criterion defines the rule by its line, and fences need a parser of their own (PR 392 has one).
- **2026-12-28 17:32 · Sascha** — Alex 2026-12-28: was sich aus PR 392 direkt uebernehmen laesst, jetzt uebernehmen. Weg: 'git cherry-pick -n -x <sha>' in dieser Reihenfolge (Ref refs/scratch/pr392 liegt lokal), .jaira/, core/web/ui/dist und die Notizen des PRs weglassen, Konflikte auf master aufloesen, dann mit dem urspruenglichen Autor committen (git commit --author), im Betreff die ID dieses Tickets, im Text 'cherry picked from <sha>, PR 392'. Erst lesen, dann uebernehmen: was nicht zu master passt, bleibt weg, mit Grund in einer Notiz. Commits: 1e2f8b84f 1b0a1a376 304455b15 a14313e1b 688b61994.
- **2026-12-28 17:49 · Sascha** — decision (worker 2026-12-28): Alex' note outranks my first note: the five commits of PR 392 are on the branch with their author, adapted to master; my own Heading rule is dropped. Replaced by theirs: subheadings stay in their section, '#' in a code fence is no heading, indented headings count. Left out: ReadsAsStructure, core/edit, the web board's move panel (not on master); the PR's StripChecklistSections that keeps prose in the detail view (a UI change of its own); its notes and tickets. Added on top: a proof counts only on the line right below its item (theirs still took one after a remark); text indented inside a list item is no heading unless it names a checklist ('  # install' below a criterion hid the next one, and jaira dod --add writes exactly that); jaira resume, show --notes-last and the cockpit read notes to the next '## '. Compared old against new on 986 real tickets of this machine: no list changed.
- **2026-12-28 17:49 · Sascha** — waiting: go tests, cockpit tests and web build (background, load 25) since 17:49
- **2026-12-28 18:06 · Sascha** — waiting: go tests in three small parts, cockpit and page tests (all queued behind other repositories) since 18:06. Before: internal/cli ran into go test's 10 minute limit with no failing test; now -timeout 40m as in CI.
- **2026-12-28 18:15 · Sascha** — testing scope (teamlead 2026-12-28): the machine is full, so run here only the tests written or changed plus core/ticket, core/gate, core/move. NOT run here: the wide internal/cli, cockpit and page runs; the pull request's CI runs the whole suite on three systems, and the teamlead merges only when it is green.
- **2026-12-28 18:25 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 18:26 · Sascha** — critique: nothing to send back. Weighed: the walk is larger than a one-line heading rule, but the person chose the PR's version and its tests hold the cases; the note reader is one function (ticket.NoteSpan) for core and CLI.
- **2026-12-28 18:26 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 18:27 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 18:28 · Sascha** — testing: note: pre-existing: jaira show --notes-last <n> and jaira resume count every '- ' line below Progress as a note, so a note holding a list is cut inside itself; example: --notes-last 1 on a note ending '- [ ] theirs' shows only its tail. Fix would be reading ticket.Notes there. Not this ticket's fault class.
- **2026-12-28 18:28 · Sascha** — waiting: bug hunter (background agent) and the narrow go tests since 18:28
- **2026-12-28 18:44 · Sascha** — bughunt: change: blocker: core/ticket/sections.go:82 (closingFence :127, item indent :83) - class: a line starting with '# ' that markdown does not read as a heading still ends the Definition of Done, so the open boxes below it are not counted and the move to done is not refused for them. Four forms: an indented code block (4 spaces, outside a list item), an HTML comment, a code fence nobody closes, and a tab-indented comment below an item indented by two spaces (a tab is measured as 1 column); example: '- [x] a', blank, 'Run:', blank, '    # install', blank, '- [ ] open' gives 1 DoD item instead of 2; the old parser hid the same boxes, marked change because the walk is this ticket's code; ran: jaira move <id> --to done --dry-run --json on a scratch board (exit 3 only for missing_outcome and needs_commits, while the control with a plain open box also gives needs_nonmodel_signal) for the first, second and fourth form, ParseDoDItems in a scratch test for all four
- **2026-12-28 18:44 · Sascha** — bughunt: change: blocker: core/ticket/sections.go:82 (named by sectionsNamed :20, a contains-match) - class: a '#' comment inside a code fence or inside an item's own text that merely contains a section name moves the boxes below it into that section. 'after done' takes criteria out of the Definition of Done, so the move to done passes with them open and only jaira logbook refuses later; example: a sh fence holding '# upload after done', or '  # clean up after done' below an item, then '- [ ] open' - open is an After-done item. jaira's own writer does it: jaira create --dod $'script:\n# cleanup after done' --dod two files 'two' under After done. Same pattern at :91 (opensHeld): in Options a line '#12 see the plan' or a fenced '# adapt the steps' turns the ticked options below into plan items, so OptionSet says no and a requires-option lane is walked past; the old parser did the same, marked change because the walk is this ticket's code; ran: jaira move --to done --dry-run --json (no needs_nonmodel_signal), jaira create + show --json (dod_items [script:], after_done_items [two]), scratch test for Options
- **2026-12-28 18:44 · Sascha** — bughunt: change: core/ticket/bodyview.go:41 - class: text under a subheading of Plan, Definition of Done or After done is shown nowhere in the TUI detail pane: the subheading now stays in the section and StripChecklistSections drops the section whole, while renderChecklist prints only boxes and proofs; before, the subheading ended the skipping and its text was shown; example: '### Test setup' + 'Use the staging key.' inside Definition of Done; ran: StripChecklistSections in a scratch test (both lines gone), old stripChecklistSections in internal/tui/view.go read
- **2026-12-28 18:45 · Sascha** — bughunt: change: core/ticket/body.go:125 - class: notes under a heading that is not exactly '## Progress' are no longer read; before, ticket.Notes and AppendNote matched the text anywhere, so notes were written below '### Progress' or '## Progress notes', and resume also read '## progress' in any case; example: a dated note below '### Progress' gives Notes() = 0, and the next jaira note opens a second section; no ticket of this board is affected (456 tickets, old and new parser agree on all four checklists and the number of notes); ran: ticket.Notes in a scratch test (0 and 0)
- **2026-12-28 18:45 · Sascha** — bughunt: pre-existing: internal/cli/tickets.go:946, also internal/cli/resume.go:254 - class: every '- ' line counts as a note, so a note holding a bullet list is cut, and resume drops all lines of a note that are no bullets (core/release/notes/5AVTFV.md says 'Read notes whole in jaira resume', which is not so); example: a note 'head two / - bullet A / - bullet B' with show --notes-last 1 prints only 'bullet B' and hides the note's head; blame: 8c195a572 and b6bac6886 (before the ticket; 59947fafb only re-indented the same condition); ran: jaira note + jaira show <id> --notes-last 1
- **2026-12-28 18:45 · Sascha** — hunt report: 5 findings, 4 of them change (2 blockers), all as notes on 5AVTFV | read whole: core/ticket/sections.go, checklist.go, body.go, bodyview.go, schema.go, internal/cli/resume.go, tickets.go, internal/tui/view.go, cockpit hooks/board.ts, sections_test.go, notebreak_test.go, the release note; as a diff only: core/gate/plan_test.go, board.test.ts, noteslast_test.go; named by the list but not read: afterdone_test.go, shipped.sha256, core/web/ui/dist | not checked: whether dist matches a fresh build of board.ts, the cockpit tests, other files of package core/ticket (store, locks) that the change does not touch; the first jaira show was not piped into grep, so this hunter saw the ticket's goal, context and outcome before reading the code
- **2026-12-28 18:45 · Sascha** — bughunt: done at 744f250de - 5 findings (4 change, 1 pre-existing) in 18 files, first hunt; concurrency, error paths, input, permissions checked; files: core/gate/plan_test.go core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/5AVTFV.md core/shipped/shipped.sha256 core/ticket/afterdone_test.go core/ticket/body.go core/ticket/bodyview.go core/ticket/checklist.go core/ticket/notebreak_test.go core/ticket/schema.go core/ticket/sections.go core/ticket/sections_test.go core/web/ui/dist/assets/index-BHR-6F7B.js core/web/ui/dist/index.html internal/cli/noteslast_test.go internal/cli/resume.go internal/cli/tickets.go internal/tui/view.go
- **2026-12-28 18:46 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 18:51 · Sascha** — round 2 answers the hunt at its cause: a '#' line in a fence, an HTML comment that starts a line, an indented code block or the text of a list item is quoted and neither ends Plan/Definition of Done nor carries boxes to another section (only a bare '## Definition of Done' opens it, for stray fences); below a '## ' section level one ends nothing unless it is a bare name; '#12 see the plan' and quoted lines leave Options alone; tabs count to the next multiple of 4. The PR's StripChecklistSections and long-label rendering are taken after all, or a subheading's text shows nowhere. '## progress' in any case is the notes heading again. Decided to leave: '### Progress' and '## Progress notes' are other sections (as in the PR; none on 986 tickets), a '## x' line inside a fence nobody closes still ends the list, and a '- ' line inside a note still counts as a note (pre-existing). Old against new on 986 real tickets: no checklist differs; walk 0.18 s for all.
- **2026-12-28 18:51 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 18:52 · Sascha** — critique round 2: read the hunt's findings and the change that answers them; all four change findings are answered, the wrong sentence in the release note too. Nothing to send back.
- **2026-12-28 18:52 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
