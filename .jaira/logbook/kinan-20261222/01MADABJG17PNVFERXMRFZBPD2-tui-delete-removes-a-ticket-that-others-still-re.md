---
id: 01MADABJG17PNVFERXMRFZBPD2
title: TUI delete removes a ticket that others still reference
status: done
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
commits:
  - cf493b3fa11355644f4f9293be5960b39a28d694
  - 30ff8d05cef66a6df5e433289a88984cacdd91cc
  - a61456ca6d5f30c7646c8982bfcb1355aa25eaf8
  - 0536ad042839920c1a59ce0832c2dd915c7be292
created-at: 2026-12-21T22:08:06Z
updated-at: 2026-12-22T14:24:58Z
assignee: Kinan
updated-by: Kinan
claimed-by: DZQ75T-379641
claimed-at: 2026-12-22T09:53:42Z
outcome-what: The board delete calls edit.Delete unforced and hands it the typed handle. The shared refusal no longer mentions --force; the delete command adds that itself.
outcome-why: "The board deleted a ticket others pointed at, leaving a blocker that never clears."
outcome-resolves: "Referenced tickets are refused and named, for blocked-by and follows; an unreferenced one is still deleted after one typed handle."
review-summary: "Deleting a ticket in the terminal board now goes through the same check as the command and the web: if another ticket is blocked by it or follows from it, the delete is refused and those tickets are named. Before, the board passed the force setting, which skipped that check along with the second question. The typed handle is now handed to the shared delete, so the person still types it once and a wrong handle deletes nothing. The shared refusal no longer mentions --force, because the terminal board and the web have no such thing; 'jaira delete' adds that hint itself, also in its JSON answer."
review-gaps: |-
  note: limit: on a ticket others point at, a wrongly typed handle shows the refusal about the links instead of "that is not ..."; nothing is deleted either way
  note: elsewhere: core/edit/file.go:114 - a ticket that others name as their parent is still deleted; older, filed as K50FPJ
  note: elsewhere: core/edit/file.go:139 - a link added by another session at the same moment is missed; older, filed as FFEXHN
  note: elsewhere: core/edit/file.go:130 - the terminal board and the command delete a ticket that is in a milestone or an epic and leave a dead entry there, while the web refuses (internal/cli/web_write.go:264); tried with a milestone, which still counted 1 ticket; older, new ticket
round: 3
back-from: critique
back-by: lane
back-count: 1
test-verdict: "pass: Head 30ff8d05: build, gofmt, go vet, go test -race of all packages, npm test 468/468, e2e Chromium and Firefox 77/77 pass; check-ticket-commits is red on 6e724f62 only. DoD 1-4 covered by the tests in internal/tui, core/edit and internal/cli, all green. Terminal board behaviour checked through those tests only; jaira delete of a referenced ticket tried: exit 3, names the other ticket, offers --force, both files stay."
hunt-verdict: "pass: bughunt done at 30ff8d05, 0 change, 2 pre-existing (filed as K50FPJ and FFEXHN)"
review-verdict: "accept: all four criteria hold; the terminal board refuses as the command and the web do"
review-round: 3
review-check: |-
  1. In a scratch board (git init, jaira init), run: jaira create "Blocker" - note its six-character handle.
  2. Run: jaira create "Waits" --blocked-by <handle of Blocker>
  3. Run: jaira - open the ticket Blocker and press X (capital).
  4. Type the handle of Blocker and press Enter.
  5. You should see "still referenced by" with the handle of Waits, and no mention of --force. Blocker is still there.
  6. Leave the board. Run: jaira set <handle of Waits> blocked-by=
  7. Run: jaira - open Blocker, press X, type a wrong handle, press Enter. You should see that nothing was deleted.
  8. Press X again, type the right handle, press Enter. Blocker is gone, with no second question.
review-verdict-gaps: |-
  note: limit: on a ticket others point at, a wrongly typed handle shows the refusal about the links instead of "that is not ..."; nothing is deleted either way
  note: elsewhere: core/edit/file.go:114 - a ticket that others name as their parent is still deleted; older, filed as K50FPJ
  note: elsewhere: core/edit/file.go:139 - a link added by another session at the same moment is missed; older, filed as FFEXHN
  note: elsewhere: core/edit/file.go:130 - the terminal board and the command delete a ticket that is in a milestone or an epic and leave a dead entry there, while the web refuses (internal/cli/web_write.go:264); tried with a milestone, which still counted 1 ticket; older, new ticket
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
- **2026-12-22 09:50 · Kinan** — optimize: sent back. 1. core/edit/file.go: ConfirmHandle is called only by Delete in the same file since the terminal board stopped calling it. Rename it to confirmHandle, so no other package can check the handle and skip the reference check again. Behaviour stays the same.
Nothing else to remove. Left alone: the command adds the --force hint by looking at the refusal's reason, because only the command has that flag.
- **2026-12-22 09:53 · Kinan** — optimize finding not applied, on the teamlead's condition: origin/feat/tq4yrm (027e7524) still calls edit.ConfirmHandle in internal/tui/model.go:2273, so renaming it would break the build when the two branches meet unless that call goes. That branch did not change the call itself; it is the code from before this ticket. Rename it once no branch calls it.
- **2026-12-22 09:53 · Kinan** — The rename of ConfirmHandle to confirmHandle is safe and is done now: feat/tq4yrm shows the old call in internal/tui/model.go only because it was cut from the same base. It does not change that file, so a merge keeps the removal made here.
- **2026-12-22 09:54 · Kinan** — Rename applied after all, on the teamlead's correction: feat/tq4yrm does not change internal/tui/model.go, so its call to ConfirmHandle is only the code from before this ticket and goes away on merge.
- **2026-12-22 09:58 · Kinan** — bughunt: pre-existing: core/edit/file.go:105 - Delete only looks for blocked-by and follows links. A ticket that others name as their parent is deleted without a refusal, and 'jaira validate' then reports an error. Ran: create two tickets, set parent on one, delete the other: exit 0, then validate exit 3 with 'part of ..., which exists nowhere here'.
- **2026-12-22 09:58 · Kinan** — bughunt: pre-existing: core/edit/file.go:139 - The check for links pointing at a ticket and the removal happen without a lock between them. A second session that adds a blocked-by link in that moment leaves a link to a deleted ticket. Confirmed by reading only; the lock is taken only when a version is passed, and it covers the deleted ticket, not the ones linking to it.
- **2026-12-22 09:58 · Kinan** — hunt report: 2 findings, 0 brought in by this branch, noted above | read whole: core/edit/file.go, internal/cli/delete.go; terminal delete path in model.go and the web delete call read only around the change | not checked: model.go was not read whole; the two-session timing was not run
- **2026-12-22 09:58 · Kinan** — bughunt: done at 30ff8d05 - 2 findings (0 change, 2 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/edit/file.go internal/cli/delete.go
- **2026-12-22 09:59 · Kinan** — Line correction for the hunt notes above: the delete-a-parent finding is at core/edit/file.go:114 (the link check), the missing lock is between lines 139 and 166.
- **2026-12-22 09:59 · Kinan** — bughunt: done at 30ff8d05 - 2 findings (0 change, 2 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/edit/file.go internal/cli/delete.go
- **2026-12-22 10:25 · Kinan** — testing: checks rerun on 26ee752b and green (build, gofmt, vet, race tests, npm test, e2e in both browsers, dist rebuild; check-ticket-commits red on 6e724f62 only). This ticket's code did not change since 30ff8d05.
- **2026-12-22 10:28 · Kinan** — review: done at 26ee752b
- **2026-12-22 11:01 · Kinan** — testing: checks rerun on 84e39066 and green (build, gofmt, vet, race tests, npm test, e2e in both browsers; check-ticket-commits red on 6e724f62 only).
- **2026-12-22 11:02 · Kinan** — report: fixed, reviewed and accepted on feat/2x6dmr, head 84e39066 | signoff, context unknown | open: nothing for this ticket; Kinan accepts it with the whole umbrella
- **2026-12-22 14:24 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all tickets that are in signoff"); moved to done with --force on that word
