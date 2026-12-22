---
id: 01MAF1V76V6YBS2ZFQ5VR0FRJ0
title: "The 'held, not sent' message names a jaira resolve that settles nothing"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "Whoever follows the 'held, not sent' message word for word gets the held change sent."
context: |-
  When a ticket change is held because both sides changed it, jaira says: '<id> is held, not sent: body changed on both sides; jaira resolve <id> settles it'. That command settles nothing.
  Without a flag, 'jaira resolve <id>' only lists the two sides. The change stays held and teammates do not get it.
  What does send it: 'jaira resolve <id> --take-ours' keeps this side, --take-theirs takes the other one.
  Where: core/refsync/ticketmerge.go:245, and line 248 for a ticket that is filed away (restore, resolve, logbook). The text shows in the terminal and in push_error on the web board.
  Seen at ebb050a7 with a real web server: a note written after one that could not be queued was answered with this text.
  T6WC9A fixed the same mistake in its own message, internal/cli/web_late.go:46; use the same wording. Older than T6WC9A. The branch feat/j4gsj9 also changes core/refsync, so check it first.
definition-of-done: "both 'held, not sent' texts say that 'jaira resolve <id>' shows both sides and name --take-ours and --take-theirs as what settles it; Go test on the text of each"
tags:
  - cli
blocked-by: []
related: []
follows: 01MAEAH58VPDAJEHSXT6T6WC9A
commits:
  - 082431a6fec20a513f8b1f81d1be89d3f0299033
  - e805fc82fbf92e4a5e85f4c6fe73076daa618df8
  - 49807f82dfba2ea29c7c6be3a16451c46b2a8e4f
  - fa0d85484f7056ef812312ede6ef4a302f25fd74
  - 265ff93605dc5cf5dee7a0fca406c57645bbc93d
  - adf71c7e9098de64f88d1c42b3b7228cf1d97b85
created-at: 2026-12-22T14:17:50Z
updated-at: 2026-12-22T16:34:55Z
updated-by: Kinan
claimed-by: DZQ75T-2798707
claimed-at: 2026-12-22T15:30:03Z
question: ""
outcome-what: "Both 'held, not sent' texts now say that 'jaira resolve <id>' shows both sides and name --take-ours and --take-theirs; the filed-away one lists restore first and ends with logbook if finished, else archive. README sentence and release note added."
outcome-why: "The old texts named a bare 'jaira resolve', which only shows the sides, so the change stayed held; for an archived ticket they also named 'jaira logbook', which refuses it."
outcome-resolves: "DoD 1: text test of each line. DoD 2: test runs the commands out of the printed text, board and filed away (logged, archived), and finds the change in the second clone. DoD 3: core/release/notes/R0FRJ0.md. Text only; gofmt, go vet, go test -race ./... green; core/web/ui/dist unchanged."
review-summary: "Delta review from 49807f82 to fa0d8548: the message for a filed-away ticket now asks to note the reason and kind first and names '--kind obsolete' and '--duplicate-of <id>'; the release note says the same. The whole change is text only: the 'held, not sent' message names three commands: 'jaira resolve <id>' shows both sides, --take-ours keeps yours and sends it, --take-theirs takes theirs. For a filed-away ticket it starts with 'jaira restore <file>' and ends with reject, logbook or archive. README, the command list and two other release notes match. I ran the test that types the printed commands at this head: all 12 cases pass, and a ticket rejected as obsolete or duplicate keeps its kind and original."
round: 3
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: the message cannot know how a ticket was filed, so it names all three ways and the person picks
  note: limit: restoring a rejected ticket takes the rejection off. Who does not note reason, kind and original first has to look them up in git or on the remote
  note: limit: the message for a filed ticket is long, one line of roughly 600 characters
  note: elsewhere: SBS7R9 - a long line at the bottom of the terminal board can run two characters past the edge
test-verdict: "pass: at fa0d8548: core/refsync, internal/cli, internal/tui -race green (go vet and full race suite reported green by the worker), npm test 477/477, build leaves dist unchanged, e2e Chromium 123/123 and Firefox 123/123, commit check red on 6e724f62 only; by hand: held tickets rejected as duplicate and as obsolete, ours and theirs, commands as printed exit 0; second clone has the chosen goal, the kind, the duplicate target and related"
hunt-verdict: "pass: bughunt done at fa0d8548, 0 findings; the edge of 49807f82 (rejection kind and duplicate target) is fixed"
review-verdict: "accept: all three definition-of-done items are met, and the lost rejection kind of the last round is fixed and tested"
review-round: 3
review-verdict-gaps: |-
  note: limit: the message cannot know how a ticket was filed, so it names all three ways and the person picks
  note: limit: restoring a rejected ticket takes the rejection off. Who does not note reason, kind and original first has to look them up in git or on the remote
  note: limit: the message for a filed ticket is long, one line of roughly 600 characters
  note: elsewhere: SBS7R9 - a long line at the bottom of the terminal board can run two characters past the edge
review-check: |-
  1. Use two clones and a throwaway ticket that both have as a file.
  2. Clone A, network off: jaira set <id> goal=A. Clone B: jaira set <id> goal=B.
  3. Clone A, network on: jaira fetch. You see "<id> is held, not sent: goal changed on both sides" and three commands.
  4. Type the first one: it shows both goals. Type the one with --take-ours: no error.
  5. Clone B: jaira fetch, jaira pull <id>, jaira show <id>. The goal is A.
  The filed-away message: go test ./internal/cli -run TestFollowingTheHeldTextSendsTheChange types its commands for logged, archived and rejected tickets.
---

# The 'held, not sent' message names a jaira resolve that settles nothing

## Definition of Done

- [x] both 'held, not sent' texts say that 'jaira resolve <id>' shows both sides and name --take-ours and --take-theirs as what settles it; Go test on the text of each
  proof: core/refsync/ticketmerge.go TicketLine; internal/cli/heldtext_test.go TestHeldTextNamesWhatSettlesIt
- [x] following the new text word for word sends the held change to a second clone, for a ticket on the board and for one filed away; Go test
  proof: internal/cli/heldtext_test.go TestFollowingTheHeldTextSendsTheChange (board, logbook, archive; ours and theirs)
- [x] release note line in core/release/notes/<ID>.md
  proof: core/release/notes/R0FRJ0.md:1

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 14:21 · Kinan** — Teamlead 2026-12-22: goes along on feat/j4gsj9, as a text change only, because the holds of J4GSJ9 send people to this message. No plan lane: the definition of done says what the two texts must say. Same wording as internal/cli/web_late.go.
- **2026-12-22 14:31 · Kinan** — in-progress 2026-12-22: text change + internal/cli/heldtext_test.go + release note + README line are in the worktree of feat/j4gsj9, NOT committed. Red on old text, green on new; vet and race group 1 green. Group 2: only internal/tui TestTheFooterShowsEveryFlushReport fails - footer lines 2 cells too wide. Cause is older: internal/tui/view.go newsBlock calls wrap(text, m.width, 2) and wrap adds the indent on top of width; the longer text hits it. Fix is m.width-2 there (tried, internal/tui -race green, reverted). core/web/ui/dist unchanged. Also: filed-away text now names 'jaira archive' for unfinished tickets, because 'logbook' refuses them.
- **2026-12-22 14:33 · Kinan** — Coordinator: both texts shortened; with them internal/tui passes WITHOUT the view.go line, so the open question is moot. The footer overflow is an older defect of its own: reproduced on 01e4b021 with another long news line (81/80, 121/120 cells); the view.go line goes to the teamlead. Still uncommitted; full race run not repeated on the short texts.
- **2026-12-22 14:34 · Kinan** — Decision (dispatcher): the texts are short enough without a change in internal/tui; the footer overflow is older and has its own ticket. Text only, as the teamlead asked.
- **2026-12-22 14:39 · Kinan** — critique of 082431a6.
BLOCKER: core/refsync/ticketmerge.go TicketLine, the filed-away text. A rejected ticket lies in the archive too. 'jaira restore' takes its rejection off, and the text ends with 'if finished logbook, else archive'. Run with two clones: ada rejects offline, grace changes the goal, ada types the printed commands: the ticket ends archived without rejected-kind, here and on the ref, and nothing says so. With 'jaira reject' as the last step the rejection is on the ref again (run, ours and theirs).
Fix: name it, for example: then 'jaira logbook X' if finished, 'jaira reject X --why ...' if it was rejected, else 'jaira archive X'. Add 'reject' as a fourth place to TestFollowingTheHeldTextSendsTheChange and check Rejected.Kind on the ref; the release note's last sentence needs reject too. Run internal/tui after it, the footer draws this text.
EDGE 1: 'shows both, ... sends this one, ... takes the other': the word 'sides' is gone, so 'this one' refers to nothing, least of all on the web page. 'keeps yours' and 'takes theirs' is shorter and matches the flags.
EDGE 2: texts that still name a bare resolve as what settles it: docs/COMMANDS.md:172, README.md:1108, core/release/notes/J4GSJ9.md:3, core/release/notes/WTHAEG.md:2 (both notes unreleased). Add the two flags.
Holds: every other printed command does what the text says, for board, logbook and archive, ours and theirs. internal/cli/web_late.go and core/role/jaira/SKILL.md are right. The web page gets the same line through push_error, the commands are complete there. Optimize not started; nothing seen that is worth a cut.
- **2026-12-22 14:46 · Kinan** — Repair after critique: filed-away text names 'reject --why --force' (a person's call; reason to be noted before restore), 'keeps yours'/'takes theirs', 'shows both sides', four other texts name the flags. Footer: at 80 cells a filed-away line can still be 82 wide depending on the file name (older wrap defect, own ticket); the board text passes.
- **2026-12-22 14:47 · Kinan** — critique and optimize of 49807f82 in one pass (text only): nothing to repair, nothing to cut. A rejected ticket keeps its rejection and reason on the ref, ours and theirs; board, logbook and archive as before. The four other texts are right. Footer tests of internal/tui green.
Note, no finding: the printed 'jaira reject' always writes kind wontfix. A ticket rejected as obsolete or as a duplicate comes back as wontfix, and the link to the original is gone, unless the person adds --kind or --duplicate-of. The text only says to note the reason. '(note the reason and kind first)' would cover it.
- **2026-12-22 14:48 · Kinan** — bughunt: change: (not a blocker) filed-away held text: following it for a ticket rejected with --kind obsolete or --duplicate-of leaves it rejected as wontfix with no duplicate target: restore takes the rejection off and the printed 'jaira reject <id> --why "reason" --force' names no --kind/--duplicate-of. Reproduced on 49807f82, both sides. The text asks to note only the reason; it should say kind and duplicate target too.
- **2026-12-22 14:48 · Kinan** — hunt report: 1 change (non-blocker) | diff 5e76db70..49807f82, TicketLine whole, heldtext_test.go; printed commands typed through the CLI after a held fetch, ours and theirs: on board, archived, logbooked, rejected obsolete, rejected duplicate, both rejected, archived while teammate moved, logbooked while teammate moved, both archived - all reach the ref with the chosen goal, nothing left queued | not checked: TUI/web drawing of the line (footer width is SBS7R9), ticket filed twice, hand-named files (XB6RBA)
- **2026-12-22 14:48 · Kinan** — bughunt: done at 49807f82 - 1 finding (1 change, 0 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/refsync/ticketmerge.go internal/cli/heldtext_test.go README.md docs/COMMANDS.md core/release/notes/R0FRJ0.md core/release/notes/J4GSJ9.md core/release/notes/WTHAEG.md
- **2026-12-22 14:49 · Kinan** — Decision (dispatcher) on the hunt's change finding at 49807f82: accepted as an edge, no send-back on its own. Reason and rejection stay; the kind (obsolete, duplicate) and the duplicate's target are lost unless the person adds --kind or --duplicate-of. It needs a held change on an already rejected ticket. If the review sends anything back, the hint becomes 'note the reason and kind first' in the same commit. FOR SIGNOFF otherwise.
- **2026-12-22 15:04 · Kinan** — review: done at 49807f82
- **2026-12-22 15:05 · Kinan** — review: fix-now: 'note the reason and kind first' in TicketLine (core/refsync/ticketmerge.go) and in core/release/notes/R0FRJ0.md, as the dispatcher decided on 2026-12-22 14:49 for the case that the review sends something back. Same commit as J4GSJ9's release note line; run internal/cli heldtext_test.go and the footer tests of internal/tui.
- **2026-12-22 15:14 · Kinan** — bughunt: done at fa0d8548 - 0 findings (0 change), follow-up hunt: the rejection-kind non-blocker is gone, typed with --kind obsolete and --duplicate-of on both sides; concurrency, error paths, input, permissions checked; files: core/refsync/ticketmerge.go internal/cli/heldtext_test.go README.md docs/COMMANDS.md core/release/notes/R0FRJ0.md core/release/notes/J4GSJ9.md core/release/notes/WTHAEG.md
- **2026-12-22 15:21 · Kinan** — critique and optimize: done at fa0d8548. The printed commands were followed by TestFollowingTheHeldTextSendsTheChange, 12 of 12 rows green; a ticket rejected as obsolete or as a duplicate keeps kind, reason and original on the remote, with --take-ours and --take-theirs.
- **2026-12-22 15:31 · Kinan** — review: done at fa0d8548
- **2026-12-22 15:31 · Kinan** — report: all code pushed at fa0d8548, contains umbrella bd43c45c; gates on it: vet, go test -race ./..., npm test 477/477, e2e 123/123 on Chromium and on Firefox, dist unchanged; hunt closed at fa0d8548 | signoff, context 342k of 1000k, cache warm 60 min after the last answer | open: Kinan's signoff, limits per ticket are in review-gaps
- **2026-12-22 16:34 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets once the three branches are merged"); moved to done with --force on that word
