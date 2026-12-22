---
id: 01MADABJG17PNVFERXMRFZBPD2
title: TUI delete removes a ticket that others still reference
status: critique
ready: true
creator: Kinan
goal: "Deleting in the TUI refuses a referenced ticket, as CLI and web do"
context: |-
  Delete a blocker in the TUI: the blocked-by can never clear.
  internal/tui/model.go:2217 passes force=true, which also skips the still-referenced refusal that CLI and web apply.
  Found by the bug hunt on YWGZM3, older than it (e33b6a97 only added the version argument). Found by reading, not run.
definition-of-done: "The TUI delete of a referenced ticket is refused with the referencing tickets named, with a test"
tags:
  - tui
blocked-by: []
related: []
follows: 01MA7AC9XJVA2EWBB890YWGZM3
commits: []
created-at: 2026-12-21T22:08:06Z
updated-at: 2026-12-22T09:31:14Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-2939201
claimed-at: 2026-12-22T09:23:32Z
outcome-what: The board delete calls edit.Delete unforced and hands it the typed handle. The shared refusal no longer mentions --force; the delete command adds that itself.
outcome-why: "The board deleted a ticket others pointed at, leaving a blocker that never clears."
outcome-resolves: "Referenced tickets are refused and named, for blocked-by and follows; an unreferenced one is still deleted after one typed handle."
---

# TUI delete removes a ticket that others still reference

## Definition of Done

- [x] The TUI delete of a referenced ticket is refused with the referencing tickets named, with a test
  proof: internal/tui/delete_test.go TestDeleteRefusesAReferencedTicketInTheBoard/blocked-by
- [x] an unreferenced ticket is still deleted after its handle is typed once, with no second question; a wrong handle still deletes nothing
  proof: TestDeleteRemovesTheTicketWhenTheHandleMatches and TestDeleteNeedsTheHandleTypedBack; model.go confirmDelete
- [x] the refusal in the terminal board and in the web does not offer --force, which neither has; 'jaira delete' still offers it; a test for the shared text and one for the command
  proof: core/edit/edit_test.go TestDeleteReferencedRefusalOffersNoForce; internal/cli/delete_test.go TestDeleteRefusesAReferencedTicket
- [x] a ticket that only follows the deleted one counts as a reference too, as in CLI and web
  proof: TestDeleteRefusesAReferencedTicketInTheBoard/follows

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] internal/tui/delete_test.go, seen failing first: X and the right handle on a ticket that another one is blocked by. Expect: the file is still there, the message names the other ticket, closing the message leads back to the open ticket. Second case with follows instead of blocked-by
- [x] internal/tui/model.go, confirmDelete: call edit.Delete with force=false and an ask function that returns the text already typed. Delete then checks the handle itself, so the separate ConfirmHandle call before it goes away. The version argument stays empty, as today
- [x] core/edit/file.go, Delete: end the refusal at 'delete or repair those first' and drop 'or pass --force'. The web shows this text unchanged today, so this corrects the web without touching web_write.go
- [x] internal/cli/delete.go: when the refusal's Reason is 'referenced', add ', or pass --force' to its message, so the command reads as before. Extend TestDeleteRefusesAReferencedTicket to look for it
- [x] release note core/release/notes/FZBPD2.md, one line: remove the link first when the terminal board refuses to delete a ticket that others point at
- [x] gofmt, vet, go test -race ./core/edit/ ./internal/tui/, then ./internal/cli/; commit code, note and ticket file together

## Progress
- **2026-12-22 09:11 · Kinan** — force=true in edit.Delete does two things: it skips the reference check and it skips asking for the handle. The board asks for the handle itself, so only the second was wanted. force=false with an ask function that hands over the typed text keeps the one question and brings the reference check back.
How the web does it: web_write.go already passes force=false and an ask function like that. It shows the refusal text as it is, so the browser says 'or pass --force' today. The fix is in the shared text; the command adds the hint itself.
Order changes slightly: a wrong handle on a referenced ticket now shows the reference refusal instead of 'that is not ...'. Nothing is deleted either way.
Checked: one unreadable ticket file does not block the delete, Referencing skips it. A rejected ticket that points here still counts.
There is no way to force the delete from the terminal board any more. 'jaira delete --force' is that way.
Edge left as it is: another process may add a reference between the check and the removal. CLI and web have the same gap.
- **2026-12-22 09:31 · Kinan** — Checked: the reference look and the removal are not under one lock, so a link written in between still dangles; same as CLI and web, older than this change.
