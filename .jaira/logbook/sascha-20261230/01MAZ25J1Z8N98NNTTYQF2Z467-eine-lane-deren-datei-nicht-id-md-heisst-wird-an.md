---
id: 01MAZ25J1Z8N98NNTTYQF2Z467
title: "Eine Lane, deren Datei nicht <id>.md heisst, wird an drei Stellen nicht gefunden"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "jaira findet die Datei einer Lane ueberall an ihrem Inhalt, nicht am Namen."
context: |-
  Gefunden im Review von NP4YQC (2026-12-28); war vorher schon so.
  'jaira lanes remove' sucht seit NP4YQC die Datei, die die Lane enthaelt. Drei andere Stellen nehmen weiter <id>.md an: core/lane/lane.go:974, internal/cli/lanes.go:72, core/lane/corrections.go:158.
definition-of-done: "Alle drei Stellen nutzen dieselbe Suche wie 'lanes remove'; Test je Stelle mit einer anders benannten Datei"
tags:
  - core
blocked-by: []
related: []
follows: 01MAYSJ6Z7QWBFFHHW58NP4YQC
commits:
  - 6f29c2e4eeb22783b60a8feeb7a1c0e1e12ec308
  - 12368ea653653d3b6d674a9ca164aad71ccb448c
created-at: 2026-12-28T19:31:20Z
updated-at: 2026-12-30T03:04:08Z
updated-by: Sascha
claimed-by: NVV6MG-4109924
claimed-at: 2026-12-30T02:02:36Z
outcome-what: "lanes use, the legacy migration and the lane corrections find a lane file by its content (lane.LaneFile/Use)"
outcome-why: "They assumed <id>.md, so a differently named lane file was missed or duplicated"
outcome-resolves: All three places search like lanes remove; two holders are both named and left alone; release note added
executed-by: sonnet-5-6 medium
review-summary: "Full review of 6f29c2e4e. 'lanes use', the legacy lane migration and the automatic lane correction now find a lane's board file by the lane id inside it, not by <id>.md. Two files with one lane are named and left alone. 'lanes use --force' writes into the file that holds the lane and refuses a <id>.md that holds another lane (new exit 3)."
review-gaps: |-
  note: edge: fix-now: core/lane/corrections.go:183 - one unreadable *.md (e.g. a dangling editor lock .#review.md) defers every correction although the holding file was read; defer only when no readable file carries the defect (case unread && !defective)
  note: edge: fix-now: core/lane/lane.go:987 - migration warns "could not write review" for a <id>.md that does not parse or holds another lane, where it was silent before; skip silently when that file exists
  note: edge: fix-now: core/release/notes/F2Z467.md - add a line that 'lanes use --force' now refuses a <id>.md holding another lane
  note: edge: core/lane/order.go:429 - an unreadable lane file holding the lane is skipped, so 'lanes use --force' writes <id>.md beside it; refusing there needs a new rule
  note: elsewhere: core/lane/corrections.go:155 - a board already marked by an older build never gets the content search
  note: elsewhere: core/lane/order.go:469 - 'lanes use --force' overwrites a <id>.md that does not parse, as Export did before
test-verdict: "pass: core/lane, wintrap, role version test, cli -run Lane green on 6f29c2e4e; scratch board: use refuses renamed/duplicate holders (rc=3), --force writes the renamed file; unreadable holder writes a second file (edge, noted); two parallel uses: both refused, existing file unchanged"
hunt-verdict: "pass: bughunt done at 6f29c2e4e, 2 change (0 blockers, notes), 2 pre-existing (notes for the person)"
review-verdict: "accept: the three places search by content and two holders are named, each tested; no blocker; three small edges go back once"
review-round: 1
review-check: "1. cd ~/projects/.worktrees/jaira-f2z467 && go build -o /tmp/jf ./cmd/jaira && d=$(mktemp -d) && git init -q $d && cd $d && /tmp/jf init && mv .jaira/lanes/review.md .jaira/lanes/zz.md  -> a board whose review lane sits in zz.md  2. /tmp/jf lanes use review  -> refused, names zz.md  3. /tmp/jf lanes use review --force  -> 'wrote .../zz.md', no review.md appears  4. cp .jaira/lanes/zz.md .jaira/lanes/review.md  -> two files hold one lane  5. /tmp/jf lanes use review --force  -> refused, names review.md and zz.md"
review-verdict-gaps: |-
  note: edge: fix-now: core/lane/corrections.go:183 - one unreadable *.md (e.g. a dangling editor lock .#review.md) defers every correction although the holding file was read; defer only when no readable file carries the defect (case unread && !defective)
  note: edge: fix-now: core/lane/lane.go:987 - migration warns "could not write review" for a <id>.md that does not parse or holds another lane, where it was silent before; skip silently when that file exists
  note: edge: fix-now: core/release/notes/F2Z467.md - add a line that 'lanes use --force' now refuses a <id>.md holding another lane
  note: edge: core/lane/order.go:429 - an unreadable lane file holding the lane is skipped, so 'lanes use --force' writes <id>.md beside it; refusing there needs a new rule
  note: elsewhere: core/lane/corrections.go:155 - a board already marked by an older build never gets the content search
  note: elsewhere: core/lane/order.go:469 - 'lanes use --force' overwrites a <id>.md that does not parse, as Export did before
round: 2
back-from: review
back-by: lane
back-count: 1
given-back: 0 before round 2
---

# Eine Lane, deren Datei nicht <id>.md heisst, wird an drei Stellen nicht gefunden

## Definition of Done

- [x] Alle drei Stellen nutzen dieselbe Suche wie 'lanes remove'; Test je Stelle mit einer anders benannten Datei
  proof: core/lane/order.go LaneFile/Use; TestCorrectionFindsALaneFileByContent, TestMigrationFindsALaneFileByContent, TestLanesUseFindsTheLaneFileByContent
- [x] Halten zwei Dateien dieselbe Lane, nennt jaira beide, statt eine zu raten; Test
  proof: TestCorrectionNamesBothFilesOfOneLane, TestMigrationFindsALaneFileByContent/two, TestLanesUseFindsTheLaneFileByContent
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/F2Z467.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 00:38 · Sascha** — Teamlead 2026-12-30 (Alex away, usage limit short): Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-30 00:39 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 00:50 · Sascha** — waiting: tests of core/lane, internal/cli in the queue (bpwy443mv) since 00:50. Code: lane.Use/LaneFile in core/lane/order.go, lanes use, migrateLegacy, applyCorrections; not yet committed.
- **2026-12-30 01:44 · Sascha** — Siblings left as they are (user catalogue, not the three places): core/lane/share.go Drift and internal/tui/lanes.go:694 look up the catalogue copy as <id>.md. 'lanes use --force' now refuses to overwrite a <id>.md that holds another lane (exit 3, lane_file_taken). First test run took all of core/role by my mistake (600s timeout); rerun targeted: green.
- **2026-12-30 01:44 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 01:44 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 01:44 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 01:47 · Sascha** — waiting: function test behind the queue (bfw5gs4zm) and bug hunter (subagent) since 01:47. Unit tests of core/lane, wintrap, role, cli -run Lane: green on 6f29c2e4e.
- **2026-12-30 01:49 · Sascha** — testing: note: edge: an unreadable lane file (chmod 000) holding the lane is skipped like Load does, so 'lanes use --force' writes <id>.md beside it (seen on a scratch board). waiting: bug hunter (subagent) since 01:49
- **2026-12-30 01:51 · Sascha** — bughunt: change: core/lane/corrections.go:168-187 - class: one unreadable *.md anywhere in the lane directory defers every correction, although the file that holds the lane was read fine (before the change only done.md was read); example: a dangling link .jaira/lanes/.#review.md (an editor lock) leaves 'logbook-on-entry: true' in done.md on every load, and the message names only the link, not that the correction was skipped; ran: ln -s /nonexistent .jaira/lanes/.#review.md && jaira lanes (exit 0, line still in done.md, no corrections file)
- **2026-12-30 01:51 · Sascha** — bughunt: change: core/lane/lane.go:987-995 - class: migrateLegacy takes a <id>.md that does not parse, or holds another lane, for 'no file', tries Export and warns (before: os.Stat found it and said nothing); example: legacy board without order file whose review.md lacks a prompt prints 'migrating ...: could not write review: ... review.md already exists; refusing to overwrite'; nothing is overwritten, the warning is only misleading; ran: rm order, break review.md, jaira lanes
- **2026-12-30 01:51 · Sascha** — bughunt: pre-existing: core/lane/corrections.go:155 - class: a board already marked by an older build never gets the content search; example: done lane in zz.md still carries logbook-on-entry: true, but .jaira/lanes/corrections already lists done-logbook-on-entry (the old code marked it when done.md was absent), so this build leaves it; blame: the marker predates the change; ran: rename done.md, keep corrections, jaira lanes (line stays)
- **2026-12-30 01:51 · Sascha** — bughunt: pre-existing: core/lane/order.go:429 and 469-474 - class: a lane file that does not parse counts as holding no lane, so 'lanes use <id> --force' writes <id>.md beside a broken renamed holder, or over a broken <id>.md meant to be another lane (the comment on Use says 'never'); example: zz.md with id: review and a bad holds: value gets a second file review.md; review.md with id: mine and no model-tier is overwritten; blame: Export with --force did both before the ticket; ran: jaira lanes use review --force (exit 0 in both)
- **2026-12-30 01:51 · Sascha** — hunt report: 4 findings (2 change, 0 blockers, 2 pre-existing), notes on F2Z467 | read whole: corrections.go, order.go, internal/cli/lanes.go, F2Z467.md, both new test files; lane.go lines 250-1079 plus its other writers (share.go, defaultboard.go, boards.go); read as diff: none | not checked: rest of the core/lane package and lane.go outside those lines, Windows and case-insensitive file names, the test suite was not run (testing lane)
- **2026-12-30 01:51 · Sascha** — bughunt: done at 6f29c2e4e - first hunt, 4 findings (2 change, 0 of them blockers, 2 pre-existing); concurrency, error paths, input, permissions checked; files: core/lane/corrections.go core/lane/lane.go core/lane/lanefile_test.go core/lane/order.go core/release/notes/F2Z467.md internal/cli/lanes.go internal/cli/lanesuse_test.go
- **2026-12-30 01:51 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 02:02 · Sascha** — waiting: fresh review (bq9uk4ydl) and go vet + push behind the queue (bagq4jhro) since 02:02
- **2026-12-30 02:02 · Sascha** — waiting: fresh review in tab t1rq (run-lane died on an hc timeout, the tab runs) and go vet + push (bagq4jhro) since 02:02
- **2026-12-30 02:17 · Sascha** — waiting: review's scratch-board build behind the queue (btpvxrlcq); tests of core/lane, wintrap, cli -run Lane, role green on 6f29c2e4e
- **2026-12-30 02:19 · Sascha** — review: done at 6f29c2e4e
- **2026-12-30 02:19 · Sascha** — review: fix-now: (1) corrections.go:183 defer only when no readable file carries the defect; (2) lane.go:987 no warning when <id>.md exists but holds no such lane; (3) release note line for the new lane_file_taken refusal. Details in review-gaps. No blocker.
- **2026-12-30 02:20 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 02:21 · Sascha** — decision (worker 2026-12-30): the review's three fix-now edges are not corrected — teamlead's note on this ticket says 'Correct blockers only, edges become notes'. Verdict is accept, no blocker, code unchanged since review (6f29c2e4e), so it goes to signoff; the edges stand in review-gaps for the person.
- **2026-12-30 02:21 · Sascha** — report: lanes use, legacy migration and lane corrections find a lane file by content, two holders are named | signoff, context 142k of 1000k, cache warm 60 min | acceptance by a person; 3 review edges left uncorrected (teamlead: blockers only), whole suite not run yet
- **2026-12-30 02:21 · Sascha** — Accepted from signoff: Alex 2026-12-29 'можешь все принять'. Done by the teamlead with --force; batch 2.
