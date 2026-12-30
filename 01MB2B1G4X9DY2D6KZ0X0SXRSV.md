---
id: 01MB2B1G4X9DY2D6KZ0X0SXRSV
title: Im Chat sieht man einen angefangenen Entwurf und schreibt mit einem Enter daran weiter
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Wer eine angefangene Nachricht verlaesst und zurueckkommt, sieht den Text sofort und kann mit einem Enter weiterschreiben."
context: |-
  Berk am 30.12.2026 nach der Demo zu JAS3WT: man kann den Entwurf mit Enter nicht weiter ausfuehren.
  Nachgestellt auf dem Demo-Board: der Entwurf bleibt erhalten, ist aber unsichtbar, solange man nicht schreibt. Von der Personenliste braucht es zweimal Enter: das erste geht in die Unterhaltung und zeigt keinen Entwurf, erst das zweite oeffnet die Zeile mit dem Text.
definition-of-done: "Der Entwurf steht grau unter der Unterhaltung, sobald die Person ausgewaehlt ist; Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T02:04:07Z
updated-at: 2026-12-30T06:21:08Z
updated-by: Berk
claimed-by: 0SXRSV-worker
claimed-at: 2026-12-30T06:18:41Z
outcome-what: "A message begun and not sent stands dimmed under the conversation as soon as the person is selected, the people list marks who has one, and one enter on the person goes on writing at its end."
outcome-why: "The draft was kept but invisible until the second enter, so it looked lost."
outcome-resolves: "draftTo, keyComms, chatComposer and chatLabel in internal/tui/inbox.go. Checked: a double enter does not send; input: blanks only, control characters cleaned for the screen; nothing is written to disk, permissions unchanged."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: none
---

# Im Chat sieht man einen angefangenen Entwurf und schreibt mit einem Enter daran weiter

## Definition of Done

- [x] Der Entwurf steht grau unter der Unterhaltung, sobald die Person ausgewaehlt ist; Test
  proof: internal/tui/inbox_test.go TestADraftIsSeenAndWrittenOnWithOneEnter
- [x] Gibt es einen Entwurf, oeffnet ein Enter auf der Person direkt die Schreibzeile mit dem Cursor am Ende; Test
  proof: internal/tui/inbox_test.go TestADraftIsSeenAndWrittenOnWithOneEnter; TestEachConversationKeepsItsOwnDraft
- [x] In der Personenliste ist erkennbar, bei wem ein Entwurf liegt; Test
  proof: internal/tui/inbox_test.go TestADraftIsSeenAndWrittenOnWithOneEnter
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/0SXRSV.md
- [ ] seen by a person: a draft in the Chat tab on the demo board, and going on with it

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] show the draft dimmed under the conversation and mark its person in the list
- [x] one enter from the person into the draft, without a second one sending it
- [x] tests and release note

## Progress
- **2026-12-30 06:19 · Berk** — decision (worker 2026-12-30): the enter right after the one that opened a draft from the people list does not send, the footer says 'press enter again to send this'. Until now two enters led into the line, so the old habit would send half a message, which cannot be taken back.
- **2026-12-30 06:19 · Berk** — decision (worker 2026-12-30): the person being written to right now has no 'draft' mark, or the column would change its width with the first letter. A draft of blanks only is none. Drafts still live only while the board is open.
- **2026-12-30 06:20 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 06:20 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 06:20 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 06:21 · Berk** — waiting: bug hunt (subagent) since 07:21
