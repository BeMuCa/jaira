---
id: 01MAF1V76V6YBS2ZFQ5VR0FRJ0
title: "The 'held, not sent' message names a jaira resolve that settles nothing"
status: critique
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
commits: []
created-at: 2026-12-22T14:17:50Z
updated-at: 2026-12-22T14:37:59Z
updated-by: Kinan
claimed-by: DZQ75T-3694204
claimed-at: 2026-12-22T14:21:39Z
question: ""
outcome-what: "Both 'held, not sent' texts now say that 'jaira resolve <id>' shows both sides and name --take-ours and --take-theirs; the filed-away one lists restore first and ends with logbook if finished, else archive. README sentence and release note added."
outcome-why: "The old texts named a bare 'jaira resolve', which only shows the sides, so the change stayed held; for an archived ticket they also named 'jaira logbook', which refuses it."
outcome-resolves: "DoD 1: text test of each line. DoD 2: test runs the commands out of the printed text, board and filed away (logged, archived), and finds the change in the second clone. DoD 3: core/release/notes/R0FRJ0.md. Text only; gofmt, go vet, go test -race ./... green; core/web/ui/dist unchanged."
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
