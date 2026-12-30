---
id: 01MAZ89ZH7FMTFNV1AVFVQQMT1
title: "Checkliste: Reste aus 5AVTFV bei Ueberschriften ohne Leerzeichen und zitierten Ueberschriften"
status: in-progress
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
created-at: 2026-12-28T21:18:36Z
updated-at: 2026-12-30T06:07:32Z
updated-by: Sascha
claimed-by: NVV6MG-3815
claimed-at: 2026-12-30T05:39:44Z
outcome-what: "one rule for which # line opens a checklist (core/ticket/sections.go); quoted Definition of Done below After done counts; progressNotes/trimNotes read dated notes only (ticket.NoteStarts, ticket.Notes)"
outcome-why: "a quoted or glued # line moved ticked options to the plan, or hid criteria from the move gate; list bullets were counted as notes"
outcome-resolves: "rule commented above scanSections; cases in sections_test.go and noteslast_test.go; release note written. Checked: no concurrency or permission surface (pure parsing), unusual input covered by the table tests, no error paths added"
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "pass: at a5f569f79 core/ticket, core/gate, core/move, internal/wintrap, shipped-file check, internal/cli (-run Note|Resume|Dod|Logbook|Plan|Show|Lane|Option), internal/tui (-run Detail|Checklist|Note), go vet all green; scratch board: quoted '## Plan the rollout' below Options keeps ticked planning, fenced ##Definition of Done below After done is refused by move to done (rc=3); unknown ticket rc=5; two parallel notes both land, a list stays inside its note. Whole suite not run yet."
hunt-verdict: "fail: a quoted heading below After done cuts the after-done list, open items pass the logbook"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
