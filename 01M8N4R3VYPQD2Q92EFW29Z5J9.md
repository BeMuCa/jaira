---
id: 01M8N4R3VYPQD2Q92EFW29Z5J9
title: "Die human-Lane heisst Question statt HITL; signoff behaelt den Namen Human Review"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Jeder Lane-Name sagt, was dort passiert: Review = ein Modell prueft, Human Review (signoff) = eine Person nimmt ab, Question (human) = eine Person beantwortet eine Frage."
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
updated-at: 2026-12-08T22:23:19Z
updated-by: Berk
claimed-by: worker-29z5j9
claimed-at: 2026-11-30T02:44:01Z
outcome-what: "The human lane is shown as Question (was HITL) in the lane file, README, prompts and tests; the signoff lane keeps its name Human Review"
outcome-why: "The name HITL says nothing to a newcomer; Berk decided on 07.12. that the signoff lane keeps Human Review, so only the human lane is renamed"
outcome-resolves: "The human lane reads Question everywhere; jaira update renames an untouched old lane file and keeps an edited one (TestRefreshShippedRenamesThePersonsLanes)"
review-summary: "Full review of the net diff against master at cfe6dba92 (the last review was at aeb6dc4a4, and a master merge came in since). What ships: the shipped human lane (core/lane/builtin/30-human.md) is now named Question instead of HITL. The pre-process and critique prompts now say 'Question lane'. The README lane diagram, one comment in lane.go and three TUI tests use the new name. The signoff lane is unchanged and stays Human Review, as Berk decided on 07.12. The manifest core/shipped/shipped.sha256 was regenerated with scripts/shipped-history.sh. No line from master was lost; one line moved because of sorting. Because the old HITL file's hash is in the manifest, jaira update --lanes replaces an untouched old human.md with the new one. A hand-edited human.md is left alone and reported as skipped. TestRefreshShippedRenamesThePersonsLanes and its fixture core/lane/testdata/human-hitl-672f47cd.md pin both cases. A release note is in core/release/notes/29Z5J9.md."
review-gaps: |-
  note: edge: fix-now: the ticket record still describes the dropped signoff rename. Title, goal, DoD 1 ('signoff heisst Signoff') and the DoD 1/2 proofs ('45-signoff.md name: Signoff', 'scripts/demoworld.sh:158', 'docs/AGENTS.md:223', 'update --lanes renamed signoff') no longer match the code. Fix: reword the title, the goal and DoD 1/2 to Berk's 07.12. decision (signoff stays Human Review; only human -> Question), and re-tick both items with true proofs (30-human.md name: Question; TestRefreshShippedRenamesThePersonsLanes)
  note: limit: docs/img/board-main.png still shows HITL until the screenshot is regenerated; out of scope by the worker's decision
  note: elsewhere: jaira update --lanes on a board whose signoff.md is garbage exits 0 and does not name the file; this was there before the change (core/lane/refresh.go), new ticket
test-verdict: "pass: build+vet ok, go test -race -p 1 core/lane core/shipped core/role internal/tui green; DoD 1-3 verified in tree (human=Question, signoff keeps Human Review, refresh test pins rename + skip of hand-edited, note in core/release/notes/29Z5J9.md); failure path (hand-edited file skipped) covered by TestRefreshShippedRenamesThePersonsLanes; no new writers"
hunt-verdict: "pass: bughunt done at cfe6dba92, 0 findings"
review-verdict: "accept: the code does what Berk decided on 07.12. (human -> Question, signoff keeps Human Review). Old boards are renamed by update --lanes and a hand-edited file is kept, verified on a scratch board. Build, vet and tests (core/lane, core/shipped, the tui lane tests) pass. shipped-history --check is ok. One fix-now: the ticket's title, goal and DoD proofs still describe the dropped Signoff rename."
review-round: 3
review-verdict-gaps: |-
  note: edge: fix-now: the ticket record still describes the dropped signoff rename. Title, goal, DoD 1 ('signoff heisst Signoff') and the DoD 1/2 proofs ('45-signoff.md name: Signoff', 'scripts/demoworld.sh:158', 'docs/AGENTS.md:223', 'update --lanes renamed signoff') no longer match the code. Fix: reword the title, the goal and DoD 1/2 to Berk's 07.12. decision (signoff stays Human Review; only human -> Question), and re-tick both items with true proofs (30-human.md name: Question; TestRefreshShippedRenamesThePersonsLanes)
  note: limit: docs/img/board-main.png still shows HITL until the screenshot is regenerated; out of scope by the worker's decision
  note: elsewhere: jaira update --lanes on a board whose signoff.md is garbage exits 0 and does not name the file; this was there before the change (core/lane/refresh.go), new ticket
review-check: |-
  1. cd /home/berk/git/.worktrees/jAIra-29z5j9 && grep -n '^name' core/lane/builtin/30-human.md core/lane/builtin/45-signoff.md  - you see 'name: Question' and 'name: Human Review'. Wrong if: signoff says Signoff, or human says HITL.
  2. git grep -n HITL -- core internal README.md docs scripts | grep -v _test.go  - only a comment in core/lane/next.go:26, the test fixture core/lane/testdata/human-hitl-672f47cd.md, and release notes. Wrong if: a prompt, help text or doc still says HITL.
  3. mkdir -p /tmp/q29 && go build -o /tmp/q29/jaira ./cmd/jaira && cd /tmp/q29 && mkdir b && cd b && git init -q && JAIRA_HOME=/tmp/q29/home /tmp/q29/jaira init  - a fresh board with no git remote.
  4. cp /home/berk/git/.worktrees/jAIra-29z5j9/core/lane/testdata/human-hitl-672f47cd.md .jaira/lanes/human.md && JAIRA_HOME=/tmp/q29/home /tmp/q29/jaira update --lanes | grep lanes: && grep ^name .jaira/lanes/human.md  - the output reads 'lanes: 1 updated' and then 'name: Question'. Wrong if: it still says HITL.
  5. { cat /home/berk/git/.worktrees/jAIra-29z5j9/core/lane/testdata/human-hitl-672f47cd.md; echo 'Ask in German.'; } > .jaira/lanes/human.md && JAIRA_HOME=/tmp/q29/home /tmp/q29/jaira update --lanes | head -2  - you see 'skipped .../human.md (edited here; ...)', and grep ^name .jaira/lanes/human.md still shows HITL. Wrong if: your edit is gone.
  6. Optional look at the board: cd /tmp/q29/b && JAIRA_HOME=/tmp/q29/home /tmp/q29/jaira, run only in this scratch copy because it has no remote. Restore the shipped file first with: /tmp/q29/jaira lanes use human --force. The lane row shows 'Question' and 'Human Review'. Wrong if: it shows HITL or Signoff.
  7. cat /home/berk/git/.worktrees/jAIra-29z5j9/core/release/notes/29Z5J9.md  - two lines, the first starts with '- ! ' and names human -> Question. Wrong if: a line is wrapped, or a line mentions a Signoff rename.
round: 4
back-from: review
back-by: lane
back-count: 1
---

# Die Lane signoff heisst auch so, und die human-Lane heisst Question statt HITL

## Definition of Done

- [x] Mitgelieferte Lane human heisst 'Question', signoff behaelt 'Human Review' (Berk 07.12.2026); TUI, Hilfe und Doku nennen diese Namen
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
- **2026-11-30 03:02 · Berk** — review: done at aeb6dc4a4
- **2026-11-30 03:03 · Berk** — review: accept at aeb6dc4a4, move to signoff refused by the bughunt gate (last hunt at ad0ae0f7f, HEAD aeb6dc4a4); round-2 delta is 8 lines of wording plus one manifest hash, no code path changed. Needs a bughunt covering HEAD, then: jaira move 29Z5J9 --to signoff
- **2026-11-30 03:04 · Berk** — hunt report: 0 findings | follow-up hunt: read as diff since ad0ae0f7f: announce.go, core/role/jaira/SKILL.md (+ .claude copy, identical), shipped.sha256, README/AGENTS/CLAUDE wording; lane files unchanged since the last round | not checked: full update path in a scratch board (unchanged since last round); ran go test core/shipped core/board: ok; manifest holds previous and new SKILL hash
- **2026-11-30 03:04 · Berk** — bughunt: done at aeb6dc4a4 - 0 findings (0 change, 0 pre-existing) in 8 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md AGENTS.md CLAUDE.md README.md core/board/announce.go core/lane/builtin/15-pre-process.md core/lane/builtin/25-critique.md core/lane/builtin/30-human.md core/lane/builtin/45-signoff.md core/lane/lane.go core/lane/refresh_test.go core/lane/testdata/human-hitl-672f47cd.md core/lane/testdata/signoff-human-review-592326d7.md core/release/notes/29Z5J9.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 docs/AGENTS.md internal/tui/lanefold_test.go internal/tui/lanewindow_test.go internal/tui/pipeline_test.go internal/tui/render_test.go scripts/demoworld.sh
- **2026-12-07 10:36 · Berk** — Given back from signoff: Berk 07.12.: 'Es sollte human review heissen und nicht signoff. und question fuer hitl ist okay.' Also: die Umbenennung der signoff-Lane in 'Signoff' zuruecknehmen, sie heisst weiter 'Human Review'; nur human -> 'Question' (statt HITL) bleibt. shipped.sha256 und Tests entsprechend.
- **2026-12-07 10:58 · Berk** — critique (round after person send-back, whole net diff vs master read): none. Signoff lane file back to name Human Review, only human -> Question; tests, README, docs follow. Stood on the 2026-11-30 notes for the generated block wording (signoff lane, id not display name).
- **2026-12-07 10:59 · Berk** — hunt report: 0 findings | read as a diff since aeb6dc4a4: core/board/announce.go, core/lane/lane.go and builtin lane files, README.md, SKILL.md, docs/AGENTS.md, tui tests; no new file was listed | not checked: the master merge parts of the diff that other tickets own; ran go test -race -p 1 ./core/lane ./core/board (ok)
- **2026-12-07 10:59 · Berk** — bughunt: done at cfe6dba92 - 0 findings (0 change, 0 pre-existing) in 8 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md AGENTS.md CLAUDE.md README.md core/board/announce.go core/lane/builtin/15-pre-process.md core/lane/builtin/25-critique.md core/lane/builtin/30-human.md core/lane/builtin/45-signoff.md core/lane/lane.go core/lane/refresh_test.go core/lane/testdata/human-hitl-672f47cd.md core/lane/testdata/signoff-human-review-592326d7.md core/release/notes/29Z5J9.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 docs/AGENTS.md internal/tui/lanefold_test.go internal/tui/lanewindow_test.go internal/tui/pipeline_test.go internal/tui/render_test.go scripts/demoworld.sh
- **2026-12-08 22:22 · Berk** — review: done at cfe6dba92
- **2026-12-08 22:22 · Berk** — review: fix-now: the ticket record still describes the dropped signoff rename. Reword the title, the goal and DoD 1/2 to Berk's 07.12. decision (signoff stays Human Review; only human -> Question). Re-tick DoD 1/2 with true proofs: 30-human.md name: Question, 45-signoff.md unchanged, TestRefreshShippedRenamesThePersonsLanes. The current proofs cite 45-signoff.md name: Signoff, demoworld.sh:158, docs/AGENTS.md:223 and 'update renamed signoff', and none of those is true any more. No code change needed.
