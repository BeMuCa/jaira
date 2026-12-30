---
id: 01MAZ89ZH7FMTFNV1AVFVQQMT1
title: "Checkliste: Reste aus 5AVTFV bei Ueberschriften ohne Leerzeichen und zitierten Ueberschriften"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Es gibt eine klare Regel, welche #-Zeile unter Options und After done einen Abschnitt beginnt, und die Liste wird ueberall gleich gelesen."
context: |-
  Reste aus Review und Fehlersuche von 5AVTFV (2026-12-28); keiner blockiert, es sind seltene, von Hand geschriebene Texte.
  Stelle: core/ticket/sections.go:117 und :124. Es braucht zuerst eine Regel, sonst zieht jede Korrektur die naechste nach sich (5AVTFV brauchte sechs Runden).
definition-of-done: "Regel entschieden und als Kommentar bei sections.go: wann oeffnet '##Plan:' oder '#Plan' unter Options einen Plan, wann ist es Text wie '#12 see the plan'"
tags:
  - core
blocked-by: []
related: []
follows: 01MAYSJ2YDZT2GK7RWE45AVTFV
commits:
  - a5f569f79cbf361ff2fdfac98fad8ecc3ee12524
  - 4cc572ea22f61a13bbc3a85d49333478ef1a27ed
  - afc0573fa59d52af9a81baa74bcb6fa10068e9cc
  - 69370bed8db6152c812fab2b9b647c907f5205db
  - c9eef2268e90155a623ef115b2db791bdc2a8f0c
created-at: 2026-12-28T21:18:36Z
updated-at: 2026-12-30T12:33:53Z
updated-by: Sascha
claimed-by: NVV6MG-2030702
claimed-at: 2026-12-30T07:25:09Z
outcome-what: "quoted plan lines with more words stay text below Options; a quoted Definition of Done below After done counts in both sections; progressNotes/trimNotes read dated notes only"
outcome-why: "a quoted # line moved ticked options to the plan, or hid criteria from the move gate; list bullets were counted as notes"
outcome-resolves: "rule commented above scanSections; cases in sections_test.go and noteslast_test.go; release note written"
executed-by: sonnet-5-6 medium
review-summary: "One rule for which '#' line starts a checklist, written above scanSections. Below Options, a quoted (indented, fenced, commented) line starts a Plan only when it is a bare section name, so '## Plan the rollout' there stays text and ticked options stay options; a quoted name of Definition of Done or After done still counts. Below After done, a quoted '## Definition of Done' now starts criteria too, and the boxes below stay in After done, so the move into the last lane and the logbook both wait. 'jaira resume' and 'show --notes-last' count only dated notes and give each note whole."
review-gaps: |-
  note: edge: a box below a quoted Definition of Done under After done stands in both lists, so adding an after-done item there (AddItem in core/ticket/checklist.go) also adds a criterion; fix: insert after the last box that is in that one list only, with a test
  note: limit: below Options a quoted plan heading with decoration (## Plan ##, Plan., **Plan**) is read as text; the rule counts bare names only, decided by the teamlead
  note: limit: hand-written notes without a date are no longer counted by resume and show --notes-last
  note: elsewhere: core/ticket/sections.go: a glued ##After done or ##Definition of Done below a Plan or DoD section opens nothing, so the logbook does not wait for its boxes; same before this change, new ticket
  note: elsewhere: core/ticket/sections.go: #Plan or ##Plan: outside every section opens a plan that a glued ##Definition of Done below cannot leave; same before this change, new ticket
test-verdict: "pass: at 69370bed8 core/ticket, core/gate, core/move, internal/wintrap, shipped-file check, internal/cli and internal/tui (selected -run), go vet ./core/ticket green. Whole suite not run yet."
hunt-verdict: "pass: bughunt done at 69370bed8; 5 readings, the last finding (decorated quoted plan heading) is a known limit by teamlead decision; earlier blockers fixed; 1 pre-existing and 1 edge stay as notes"
round: 4
back-from: testing
back-by: lane
back-count: "0"
question: ""
review-verdict: "accept: the five criteria are met and no blocker found; core/ticket, core/role shipped-files, wintrap and the covering internal/cli tests pass; the whole internal/cli package hit go test's 10-minute limit on a loaded machine and the whole suite was not run"
review-round: 4
review-check: "1. cd ~/projects/.worktrees/jaira-vqqmt1 && jaira queue run -- go test ./core/ticket -run TestSectionsOfHeadings -v  -> every case says PASS, ending in ok  2. jaira queue run -- go test ./internal/cli -run TestNotesAreReadPastALineThatIsNoSection -v  -> PASS: a list inside a note stays part of that note  3. go run ./cmd/jaira show VQQMT1 --notes-last 2  -> under Progress only the two newest dated notes are printed, the older ones are reported as hidden"
review-verdict-gaps: |-
  note: edge: a box below a quoted Definition of Done under After done stands in both lists, so adding an after-done item there (AddItem in core/ticket/checklist.go) also adds a criterion; fix: insert after the last box that is in that one list only, with a test
  note: limit: below Options a quoted plan heading with decoration (## Plan ##, Plan., **Plan**) is read as text; the rule counts bare names only, decided by the teamlead
  note: limit: hand-written notes without a date are no longer counted by resume and show --notes-last
  note: elsewhere: core/ticket/sections.go: a glued ##After done or ##Definition of Done below a Plan or DoD section opens nothing, so the logbook does not wait for its boxes; same before this change, new ticket
  note: elsewhere: core/ticket/sections.go: #Plan or ##Plan: outside every section opens a plan that a glued ##Definition of Done below cannot leave; same before this change, new ticket
given-back: 0 before round 4
---

# Checkliste: Reste aus 5AVTFV bei Ueberschriften ohne Leerzeichen und zitierten Ueberschriften

## Definition of Done

- [x] Regel entschieden und als Kommentar bei sections.go: wann oeffnet '##Plan:' oder '#Plan' unter Options einen Plan, wann ist es Text wie '#12 see the plan'
  proof: core/ticket/sections.go: comment 'Which # line opens a checklist is one rule' above scanSections
- [x] Eine zitierte Zeile mit 'plan' unter Options nimmt keine angehakten Optionen mit; Test
  proof: core/ticket/sections_test.go TestSectionsOfHeadings 'quoted fence/comment/item text below options'
- [x] Ein '##Definition of Done' in einem Codeblock unter After done: move und logbook urteilen gleich; Test
  proof: core/ticket/sections_test.go 'quoted ##Definition of Done below after done' rows: boxes counted as DoD, which move gates
- [x] internal/cli/tickets.go:946 und resume.go:254 zaehlen nur echte Notizen, nicht jede Zeile mit '- '; Test
  proof: internal/cli/noteslast_test.go TestNotesAreReadPastALineThatIsNoSection
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/VQQMT1.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 05:39 · Sascha** — Teamlead 2026-12-30 (Alex away, limit short): subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 05:41 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 05:41 · Sascha** — decision (worker 2026-12-30): a section name counts bare, with or without a colon ('#Plan', '##Plan:'); a plan name among other words ('#12 see the plan', '## Plan the rollout') is text where it was quoted or glued; Definition of Done and After done names keep counting as before. Quoted '## ...' exception now holds below After done as well as below Options, so move and logbook see the same boxes. Real notes = ticket.Notes' dated entries.
- **2026-12-30 05:55 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:55 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:55 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 05:55 · Sascha** — critique/optimize: nothing to change. Weighed: quoted '## ... definition of done ...' below After done now moves the following boxes to the criteria (stricter, intended); unquoted '## Plan:' below After done stays a subheading as before (edge, unchanged).
- **2026-12-30 06:05 · Sascha** — waiting: bug hunt (subagent) since 06:06
- **2026-12-30 06:06 · Sascha** — bughunt: change: blocker: core/ticket/sections.go:139 - class: a quoted line (indented, in a fence or comment) below "## After done" now counts as a heading (level >= 2; a bare Plan name, or any Definition of Done / After done heading), so it cuts the after-done list and moves what follows into another checklist; example: after-done "- [ ] upload", next line "  ## Plan", then "- [ ] tag": tag is now a Plan item (before: after=[upload, tag]). logbook gates on after-done only (internal/cli/logbook.go:313, core/ticket/store.go:882), so a ticket already in done files with tag still open. Same with a fenced "##Definition of Done" (tag becomes DoD) and "## Plan:" in a comment (tag becomes Plan). Also AddItem: after-done item "upload...\n## Plan\nsection" then a second add inserts the second item between the first and its further lines (core/ticket/checklist.go itemEnd stops at the new heading). ran: go test -run ZZProbe on copies of HEAD and HEAD~1 (old keeps all in after-done, AddItem intact); logbook gate: read
- **2026-12-30 06:06 · Sascha** — hunt report: 1 finding (1 change, blocker), note on VQQMT1 | read whole: sections.go, sections_test.go, body.go, resume.go, noteslast_test.go, release note, bodyview.go, checklist.go; tickets.go around show/trimNotes and its change | not run: the full test suite, and the logbook command end to end (gate read in code only)
- **2026-12-30 06:06 · Sascha** — bughunt: done at a5f569f79 - first hunt, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/VQQMT1.md core/ticket/body.go core/ticket/sections.go core/ticket/sections_test.go internal/cli/noteslast_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 06:07 · Sascha** — testing: class: a quoted line below After done moves boxes OUT of After done; fix: only a Definition of Done name opens there, and it adds the section (union with After done) instead of replacing it; itemEnd keeps an indented heading that keeps the section
- **2026-12-30 06:07 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:08 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:09 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:09 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:09 · Sascha** — waiting: bug hunt of the fix (subagent) and a short test run
- **2026-12-30 06:15 · Sascha** — bughunt: change: core/ticket/sections.go:174-180 (seen through AddItem, core/ticket/checklist.go AddItem) - edge, not a blocker. class: a box standing in two sections makes an append to one of them join the other; example: "## After done\n- [ ] upload\n  ## Definition of Done\n- [ ] tag\n" + add after-done "NEW" -> NEW is also a definition-of-done item, so the last lane is refused on it although it was filed as after-done (the same way an added criterion joins After done when the last DoD box sits in such a block). ran: scratch test calling AddItem and parsing the result
- **2026-12-30 06:15 · Sascha** — hunt report: 1 finding (change, not a blocker), note on VQQMT1; no pre-existing ones | read whole: core/ticket/checklist.go; read as diff: core/ticket/sections.go, core/ticket/sections_test.go, plus their readers in core/ticket/bodyview.go | ran core/ticket tests (pass); internal/cli tests not run
- **2026-12-30 06:15 · Sascha** — bughunt: done at 4cc572ea2 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/VQQMT1.md core/ticket/body.go core/ticket/checklist.go core/ticket/sections.go core/ticket/sections_test.go internal/cli/noteslast_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 06:15 · Sascha** — waiting: closing bug hunt (subagent); fix check's one finding is an edge (append to a box standing in two sections), left as a note
- **2026-12-30 06:35 · Sascha** — bughunt: change: blocker: core/ticket/sections.go:128-150 - class: a one-sign or quoted bare "#Plan", newly a heading that opens the plan (below Options/After done, or as first line of a body with no title), makes the glued "##Definition of Done" / "##After done" below it be refused (line 135, in&held != 0), so boxes that were counted as criteria or after-done before are now plan steps; examples: "## Options\n- [x] a\n#Plan\n- [ ] p\n##After done\n- [ ] tag" -> after-done old [tag], new [] (logbook no longer waits); "## After done\n- [ ] tag\n#Plan\n- [ ] p\n##Definition of Done\n- [ ] crit" -> DoD old [crit], new []; "#Plan\n##Definition of Done\n- [ ] crit" (no title) -> DoD old [crit], new []; ran: scratch go test comparing checklistUnder of c8bbd5ff6 and 4cc572ea2 on these bodies. The move into done still holds the boxes (as plan), the logbook gate does not. Narrow input: hand-written glued headings.
- **2026-12-30 06:35 · Sascha** — bughunt: pre-existing: core/ticket/sections.go:131-135 - class: a bare glued "##After done" (or "##Definition of Done") below a plan or DoD section opens nothing, so its boxes stay in that section and the logbook does not wait for them; example: "## Plan\n- [ ] p\n##After done\n- [ ] tag" -> tag is a plan step, after-done empty; same result on c8bbd5ff6 (ran: same scratch test with "##Plan"); contradicts the new doc comment "a line that is nothing but a section name ... is meant as that section".
- **2026-12-30 06:35 · Sascha** — hunt report: 2 findings, notes on VQQMT1 (1 change, a blocker; 1 pre-existing) | read whole: sections.go, body.go, checklist.go, resume.go, the note, the trim/brief parts of tickets.go; read as diff only: the rest of tickets.go; not read: sections_test.go and noteslast_test.go beyond the diff stat | not checked: no CLI run and no test suite, the box differences were confirmed at package level; ran a differential fuzz of the section walk (about 100k bodies per run). Nothing of the ticket was read beyond jaira hunt output.
- **2026-12-30 06:35 · Sascha** — bughunt: done at 4cc572ea2 - closing hunt, 2 findings (1 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/VQQMT1.md core/ticket/body.go core/ticket/checklist.go core/ticket/sections.go core/ticket/sections_test.go internal/cli/noteslast_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 06:36 · Sascha** — testing: decision (worker 2026-12-30): take the cause out - '#Plan' and '##Plan:' open no plan below a section (as on master), only outside every section; with that the new bare/colon logic goes. The pre-existing finding (glued ##After done below Plan/DoD) stays a note for the person.
- **2026-12-30 06:38 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 06:39 · Sascha** — waiting: bug hunt of the second fix (subagent) and short test run
- **2026-12-30 07:15 · Sascha** — bughunt: change: blocker: core/ticket/sections.go:138 - class: a quoted (indented, fenced or commented) plan heading below Options with a trailing colon is no longer taken as a section name, BareSectionName(text) sees "Plan:" (the colon trim went out with afc0573fa), so its open boxes become ticked-or-not options and the move into the last lane does not wait for them; example: "## Options\n- [x] review\n  ## Plan:\n- [ ] step": base c8bbd5ff6 and 4cc572ea2 count step in Plan, HEAD in Options (same for "## Vorgehen:"/"## Steps:"; under a level-one "# Definition of Done" the box even left DoD); blame: afc0573fa5; ran: scratch go test comparing the walk of c8bbd5ff6, 4cc572ea2 and HEAD
- **2026-12-30 07:15 · Sascha** — bughunt: pre-existing: core/ticket/sections.go:147 - class: a "#Plan" or "##Plan:" line outside every section opens a plan that a following glued "##Definition of Done" cannot leave, so its criteria are read as plan steps and the DoD stays empty; example: "# T\n#Plan\n##Definition of Done\n- [ ] crit" (crit counted in Plan); blame: lines older than the ticket, c8bbd5ff6 reads it the same; ran: scratch go test on both versions
- **2026-12-30 07:15 · Sascha** — hunt report: 2 findings (1 change blocker, 1 pre-existing), notes on VQQMT1 | read as a diff since 4cc572ea2: core/release/notes/VQQMT1.md, core/ticket/sections.go, core/ticket/sections_test.go, with HeadingText/BareSectionName, the writers in checklist.go and body.go and the plan gate around them | not checked: no end-to-end CLI move for the blocker (the walk was compared directly and gate.go:564 read), repository suite not run
- **2026-12-30 07:16 · Sascha** — bughunt: done at afc0573fa - fix check, 2 findings (1 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/VQQMT1.md core/ticket/body.go core/ticket/checklist.go core/ticket/sections.go core/ticket/sections_test.go internal/cli/noteslast_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 07:16 · Sascha** — question to teamlead (limit of four readings): round 4 finding: bughunt blocker at sections.go:138, caused by my afc0573fa removing the colon trim. The DoD is not wrong; the loop is not deeper each round: this is a one-line miss of the previous correction. I would: 1) BareSectionName(strings.TrimRight(text, ": ")) there, test over Plan:/Vorgehen:/Steps:, no further glued logic. 2) restore master's quoted rule (drops DoD 2). 3) keep as known limit. The pre-existing finding stays a note.
- **2026-12-30 07:17 · Sascha** — decision (teamlead 2026-12-30): hunt: option 1, one more correction: the quoted-heading check ignores a trailing colon, with a test over the three names; then on to review, no further hunt reading beyond the narrow one the gate asks for.
- **2026-12-30 07:19 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 07:19 · Sascha** — waiting: narrow bug hunt of the third fix (subagent)
- **2026-12-30 07:23 · Sascha** — bughunt: change: blocker: core/ticket/sections.go:138 - class: a quoted "## " plan heading below Options whose bare name carries any decoration other than a trailing colon or blank is read as text (the correction strips only ": \t"), so its open steps count as options and the plan gate (core/gate/gate.go:571) passes; example: "## Options\n- [x] o\n  ## Plan ##\n- [ ] p" gives plan=0, options=2; same for "Plan.", "**Plan**", "`Plan`", "Plan -", "Plan：" (full-width colon), and inside a code fence; all open the plan on base c8bbd5ff6. The input is rare (needs an indented/fenced heading); "Plan (agreed)" and "Plan: rollout" left out on purpose, the comment calls a name with more words text; ran: scratch test over ParsePlanItems on HEAD and base copies, jaira queue run -- go test ./core/ticket -run TestProbeBH -v
- **2026-12-30 07:23 · Sascha** — hunt report: 1 finding (1 change), note on VQQMT1; the move into the last lane was not run end to end, the parser result and the gate code were checked separately | read as a diff: core/ticket/sections.go core/ticket/sections_test.go, with HeadingText, BareSectionName and the plan gate | not checked: files outside the correction; core/ticket tests pass at 69370bed8; the whoever-started-me line named only the ticket id
- **2026-12-30 07:23 · Sascha** — bughunt: done at 69370bed8 - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/VQQMT1.md core/ticket/body.go core/ticket/checklist.go core/ticket/sections.go core/ticket/sections_test.go internal/cli/noteslast_test.go internal/cli/resume.go internal/cli/tickets.go
- **2026-12-30 07:23 · Sascha** — question to teamlead: bughunt at 69370bed8 blocker: a quoted plan heading below Options with decoration other than a colon (Plan ##, Plan., **Plan**) is read as text. 1) (recommended) keep as known limit: hand-written, indented or fenced, and the rule decided for DoD 1 counts bare names only; 2) correct once more (strip punctuation), which starts the next round of the same class.
- **2026-12-30 07:23 · Sascha** — decision (teamlead 2026-12-30): hunt: known limit - the rule counts bare names only; a hand-written '## Plan ##' / '## Plan.' / '**Plan**' below Options is text. Go on to review.
- **2026-12-30 07:24 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 07:24 · Sascha** — waiting: review (fresh agent) since 07:26
- **2026-12-30 08:25 · Sascha** — review: done at 69370bed8
- **2026-12-30 08:25 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 08:31 · Sascha** — waiting: review agent to finish its turn, then close its tab t1s7 (review-vqqmt1) since 08:31
- **2026-12-30 08:36 · Sascha** — report: one rule for which '#' line opens a checklist (commented above scanSections), a quoted Definition of Done below After done counts in both lists, resume/show --notes-last count dated notes only; review accept, no fix-now | signoff, context ~90k of 1000k, cache warm 60 min after this answer | whole suite: not run yet; whole internal/cli hit go test's 10-minute limit on the loaded machine (covering tests pass); review-check step 3 (show --notes-last 2) not run by review; 5 review notes for acceptance
- **2026-12-30 08:36 · Sascha** — Accepted from signoff: Alex 'можешь все принять' / 'ты сделаешь сам все' (2026-12-30).
