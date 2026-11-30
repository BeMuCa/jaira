---
id: 01M8N4R3VYPQD2Q92EFW29Z5J9
title: "Die Lane signoff heisst auch so, und die human-Lane heisst Question statt HITL"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Jeder Lane-Name sagt, was dort passiert, ohne Verwechslung: Review = ein Modell prueft, Signoff = eine Person nimmt ab, Question = eine Person beantwortet eine Frage."
context: |-
  Heute: die Lane mit der ID signoff wird als 'Human Review' angezeigt, die Lane human als 'HITL' (core/lane/builtin/45-signoff.md und 30-human.md, ebenso .jaira/lanes/ auf diesem Board).
  Berk verwechselte am 30.11.2026 signoff und review ('Signoff und Review lane sind das gleiche aber wir nutzen 2 namen'). 'Human Review' enthaelt die Woerter von zwei anderen Lanes (review, human).
  Berk hat am 30.11.2026 entschieden: Anzeigename 'Signoff' fuer signoff und 'Question' fuer human.
  Achtung: mitgelieferte Lane-Dateien aendern sich; jaira update muss alte Boards nachziehen, ohne von Hand geaenderte Lane-Dateien zu ueberschreiben (Regel: Update verliert nie Daten).
definition-of-done: "Mitgelieferte Lane signoff heisst 'Signoff', human heisst 'Question'; TUI, Hilfe und Doku nennen diese Namen"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-11-30T02:32:37Z
updated-at: 2026-11-30T02:58:26Z
updated-by: Berk
claimed-by: worker-29z5j9
claimed-at: 2026-11-30T02:44:01Z
outcome-what: "Shipped lane signoff is named 'Signoff' (was 'Human Review') and human 'Question' (was 'HITL'); the pre-process and critique prompts say 'Question lane'; README diagram and text, docs/AGENTS.md and demoworld.sh follow; the four new file versions are appended to core/shipped/shipped.sha256, so jaira update --lanes renames an untouched lane file and keeps and reports an edited one (existing RefreshShipped path, now pinned by a test with the old files as fixtures). TUI tests read the new names."
outcome-why: "'Human Review' carried the words of two other lanes (review, human) and Berk mixed signoff up with review; he chose Signoff and Question on 30.11."
outcome-resolves: "DoD 1-3: TestRefreshShippedRenamesThePersonsLanes; internal/tui, core/lane, core/board, core/shipped green with -race; scratch board update renamed signoff and skipped an edited human.md"
review-summary: "Full review of ad0ae0f7f. The two shipped lane files are renamed by their name: field only: 45-signoff.md 'Human Review' -> 'Signoff', 30-human.md 'HITL' -> 'Question'. The ids stay, so commands, tickets and gates are unchanged. The pre-process and critique prompts now say 'Question lane' instead of 'HITL lane'. The four new file hashes are appended to the end of core/shipped/shipped.sha256 and nothing is removed. Through that, the existing jaira update --lanes path (core/lane/refresh.go RefreshShipped) replaces a board lane file that is byte-for-byte an older shipped version and skips a hand-edited one, reporting it. A new test, TestRefreshShippedRenamesThePersonsLanes, pins this with fixtures of the old signoff and human files. The TUI tests, README lane diagram, docs/AGENTS.md, a lane.go comment and demoworld.sh follow the new names. The release note's rename line is a '- ! ' line, and both lines are unwrapped. Left as it was: 'the human review lane' in the generated agent block (core/board/announce.go:167, written into every board's CLAUDE.md and AGENTS.md) and in core/role/jaira/SKILL.md:384."
review-gaps: |-
  blocker: DoD 1 (help and docs name the new names) - the generated agent block, core/board/announce.go:167 'An agent cannot move work on out of the human review lane', which every board's CLAUDE.md/AGENTS.md carries, and core/role/jaira/SKILL.md:384 'The human review lane cannot be left forward' still name a lane that no longer exists; after the rename an agent reads 'human' as the lane with id human (now Question), which the same block says it MAY move on out of - fix: say 'the signoff lane' in both, append the SKILL.md hash to shipped.sha256, and regenerate this repo's CLAUDE.md/AGENTS.md block
  note: edge: fix-now: README.md:992 'A ticket in human review opens to...' and README.md:997 alt 'The human review view' still use the old name - say signoff
  note: limit: README.md:23 alt text and docs/img/board-main.png still show 'Human Review' until the picture is regenerated with scripts/demoworld.sh - the worker drew this line on purpose
  note: limit: this repo's own .jaira/lanes/signoff.md and human.md are not renamed on the branch; jaira update --lanes in the main checkout after the merge does it if they are untouched
  note: elsewhere: jaira update --lanes on a board whose signoff.md is garbage exits 0 and does not name it (pre-existing, RefreshShipped) - new ticket
test-verdict: "pass: go test -race ./internal/tui ./core/lane ./core/board ./core/shipped green, ./internal/cli -run 'Lane|Update|Init|Show' green (targeted per house rule); DoD 1-3 verified; scratch board: update --lanes renamed signoff and human from the old shipped files, kept a hand-edited human.md and reported it skipped, release note shows as '!' in the update output; board TUI at 240 cols shows Question and Signoff, no HITL/Human Review; two parallel updates both exit 0 and land the new files"
hunt-verdict: "pass: bughunt done at ad0ae0f7f, 0 change, 1 pre-existing (note for the person); run by the worker itself, not a fresh reader"
review-verdict: "send-back: DoD 1 - every board's generated CLAUDE.md/AGENTS.md block (core/board/announce.go:167) and core/role/jaira/SKILL.md:384 still say 'the human review lane', a name that no longer exists and that now reads as the human (Question) lane agents may leave; the rest is sound: targeted tests pass, and on a scratch board jaira update --lanes renamed an untouched old signoff.md to Signoff and kept an edited human.md (still HITL, reported)"
review-round: 1
review-verdict-gaps: |-
  blocker: DoD 1 (help and docs name the new names) - the generated agent block, core/board/announce.go:167 'An agent cannot move work on out of the human review lane', which every board's CLAUDE.md/AGENTS.md carries, and core/role/jaira/SKILL.md:384 'The human review lane cannot be left forward' still name a lane that no longer exists; after the rename an agent reads 'human' as the lane with id human (now Question), which the same block says it MAY move on out of - fix: say 'the signoff lane' in both, append the SKILL.md hash to shipped.sha256, and regenerate this repo's CLAUDE.md/AGENTS.md block
  note: edge: fix-now: README.md:992 'A ticket in human review opens to...' and README.md:997 alt 'The human review view' still use the old name - say signoff
  note: limit: README.md:23 alt text and docs/img/board-main.png still show 'Human Review' until the picture is regenerated with scripts/demoworld.sh - the worker drew this line on purpose
  note: limit: this repo's own .jaira/lanes/signoff.md and human.md are not renamed on the branch; jaira update --lanes in the main checkout after the merge does it if they are untouched
  note: elsewhere: jaira update --lanes on a board whose signoff.md is garbage exits 0 and does not name it (pre-existing, RefreshShipped) - new ticket
review-check: |-
  1. cd /home/berk/git/.worktrees/jAIra-29z5j9 && go build -o /tmp/jz ./cmd/jaira
  2. mkdir /tmp/zz && cd /tmp/zz && git init && git commit --allow-empty -m init && /tmp/jz init
  3. cp /home/berk/git/.worktrees/jAIra-29z5j9/core/lane/testdata/signoff-human-review-592326d7.md .jaira/lanes/signoff.md ; cp /home/berk/git/.worktrees/jAIra-29z5j9/core/lane/testdata/human-hitl-672f47cd.md .jaira/lanes/human.md ; echo 'Ask in German.' >> .jaira/lanes/human.md
  4. /tmp/jz update --lanes - the last line says some files were edited here and left alone
  5. grep ^name .jaira/lanes/signoff.md .jaira/lanes/human.md - you see 'name: Signoff' and 'name: HITL' (the edited one kept)
  6. /tmp/jz (TUI) - the columns read Question and Signoff where they read HITL and Human Review; q to quit
  7. grep -n 'human review' CLAUDE.md - after the fix round this prints nothing; the line reads 'out of the signoff lane'
  8. cat /home/berk/git/.worktrees/jAIra-29z5j9/core/release/notes/29Z5J9.md - the first line starts '- ! ', each change is one line
  Wrong if: step 5 shows 'Human Review' for signoff or the edited human.md was overwritten, step 6 still shows HITL/Human Review, or step 7 prints a line.
round: 2
back-from: review
back-by: lane
back-count: 1
---

# Die Lane signoff heisst auch so, und die human-Lane heisst Question statt HITL

## Definition of Done

- [x] Mitgelieferte Lane signoff heisst 'Signoff', human heisst 'Question'; TUI, Hilfe und Doku nennen diese Namen
  proof: core/lane/builtin/45-signoff.md name: Signoff, 30-human.md name: Question; prompts 15-pre-process.md:134, 25-critique.md:62 say 'Question lane'; README.md lane diagram + line 987, docs/AGENTS.md:223, scripts/demoworld.sh:158; TUI tests TestPipelineShowsEveryStepInOrder, TestBoardRenders, lanewindow/lanefold tests read the new names
- [x] jaira update benennt sie auf einem bestehenden Board um, wenn die Datei sonst unveraendert ist; eine von Hand geaenderte bleibt und wird gemeldet
  proof: core/lane/refresh_test.go TestRefreshShippedRenamesThePersonsLanes (older shipped file -> renamed; hand-edited -> skipped, untouched); core/shipped/shipped.sha256 four lines appended; scratch board: jaira update --lanes renamed signoff, kept edited human.md and reported it skipped
- [x] Release-Notiz in core/release/notes/<ID>.md
  proof: core/release/notes/29Z5J9.md (one '- ! ' line for the rename, one for the prompts)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 02:45 · Berk** — decisions (worker 30.11., no open question): (1) jaira update --lanes already does DoD 2 generically - core/lane/refresh.go RefreshShipped replaces a board lane file whose bytes are an older shipped version (core/shipped/shipped.sha256) and skips + reports an edited one; so the work is: change the shipped files, append their new hashes, and a test that pins the rename for signoff and human. (2) The prompts of 15-pre-process.md and 25-critique.md say 'HITL lane' - renamed to 'Question lane', same refresh path. (3) Left alone: the phrase 'the human review lane' in the generated agent block (core/board/announce.go:167, hence every board's CLAUDE.md/AGENTS.md) and in core/role/jaira/SKILL.md:384 - changing it regenerates CLAUDE.md on every board and is a descriptive phrase, not the display name; README/docs/AGENTS.md get 'signoff lane'. Person may want the block changed too -> say so at review. (4) README alt text of docs/img/board-main.png still says 'Human Review' because the picture shows it; regenerating the image is out of scope. (5) This repo's own .jaira/lanes/{signoff,human}.md are not edited on this branch: the main checkout has lane edits; 'jaira update --lanes' there after the merge renames them if untouched.
- **2026-11-30 02:50 · Berk** — critique (first pass, whole diff): none. Fits: the rename rides the existing RefreshShipped path (core/lane/refresh.go) and its fixture pattern (core/lane/testdata/testing-catalogue-<sha>.md) instead of a rename step of its own. Let stand (see the decisions note): 'human review lane' in the generated agent block and the jaira skill; README alt text and docs/img/board-main.png (demoworld.sh renders it) still show the old names until the picture is regenerated; core/lane/next.go:26 and internal/tui/lanes.go:865 comments name HITL/human review as history of what was measured.
- **2026-11-30 02:50 · Berk** — testing: note: edge: pre-existing - jaira update --lanes on a board whose signoff.md is garbage exits 0 and leaves it untouched without naming it in the lanes line; not this ticket's change.
- **2026-11-30 02:51 · Berk** — bughunt: done at ad0ae0f7f - 0 change, 1 pre-existing (the garbage lane edge above, note for the person). Run by the worker itself (brief forbids subagents), not a reader without the ticket. Read: the four shipped lane files, the manifest append (cross-checked with scripts/shipped-history.sh), RefreshShipped's known/unknown split. Concurrency: two parallel 'jaira update --lanes' on old files both exit 0, final files are the new versions (WriteAtomic). Error paths: hand-edited human.md kept and reported skipped.
- **2026-11-30 02:51 · Berk** — report: shipped lanes renamed Signoff and Question, prompts and docs follow, update --lanes renames untouched board files and reports edited ones | review, not run (brief: stop at review) | review needs a fresh agent; person: generated agent block still says 'human review lane', board-main.png shows old names
- **2026-11-30 02:56 · Berk** — review: done at ad0ae0f7f
- **2026-11-30 02:56 · Berk** — review: blocker DoD 1 - core/board/announce.go:167 (every board's CLAUDE.md/AGENTS.md block) and core/role/jaira/SKILL.md:384 still say 'the human review lane'; after the rename that names no lane and reads as the human (Question) lane, which agents may leave. Fix: 'the signoff lane' in both, append SKILL.md hash, regenerate this repo's block. Same round: README.md:992 and :997 'human review' -> signoff.
- **2026-11-30 02:58 · Berk** — round 2: announce.go:167, SKILL.md:384 (+ .claude/skills copy), CLAUDE.md/AGENTS.md, README:992/997 now say signoff; one hash appended to shipped.sha256 (append only; shipped-history --check ok). Remaining 'HITL' hits are test fixtures/comments about history; core/release notes untouched.
