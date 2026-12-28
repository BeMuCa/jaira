---
id: 01MATF6BMZC5TBZS058R7BHXAN
title: "Web board: drag, move and claim a ticket that is only on its ref"
status: testing
ready: true
creator: Kinan
assignee: "Kinan"
goal: A card without a file in this checkout moves between lanes and is claimed on the web board like any other card.
context: |-
  On the web board a ticket whose file is not in the served checkout is read only: the panel tells the person to run 'jaira pull'. Kinan does not want to use a terminal and decided on 2026-12-27 that every action the panel offers for a normal ticket must work there too.
  6WAKAA does the decisions (Accept, Give back, answer) and builds the shared way to write such a ticket. This ticket uses that way for more actions; it does not invent a second one.
  Which place allows which action is in core/web/ui/src/features/edit-ticket/model/places.json; TestWebPlacesTableMatchesTheAPI holds it against the server.
definition-of-done: "A ref-only card can be dragged to another lane, moved from the panel and moved in a bulk move, with the same gates and refusals as a card with a file"
tags:
  - web
blocked-by:
  - 01MATF134C8BDF9YPMRZ6WAKAA
related: []
follows: 01MATF134C8BDF9YPMRZ6WAKAA
commits: []
created-at: 2026-12-27T00:42:45Z
updated-at: 2026-12-28T00:28:06.001Z
updated-by: Kinan
claimed-by: DZQ75T-3968671
claimed-at: 2026-12-28T00:19:53Z
assigned-by: Kinan
outcome-what: "A web board card with no current file here is dragged, moved (also in bulk) and claimed like any other; written on its ref. POST tickets/move takes version {id: version}; claim and release answer noted; badges read 'On ref' and 'Old file'; refsync reads refs through one readTicket with the id check. Refusals on such a card name the drag and the panel directly; 'jaira pull' only before a command that writes the file."
outcome-why: "Kinan does not use a terminal, so every panel action must work without 'jaira pull'."
outcome-resolves: "Drag, picker, panel Move, bulk, Claim and Release take ref-only and behind cards with the gates of a file, claim a card of nobody when it is taken up, keep the assignee on a decision, and write nothing on a half failure. A refused card is forced or given its reason on the page as the refusal says (TestWebRefusedCardWithoutACurrentFileIsForced, ...TakesTheReason). Checked: concurrency, error paths, unusual input, permissions."
review-summary: "none"
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "Judged only c61cfb20d and 7a8657d41. Removed TestWebRefusedCardWithoutACurrentFileIsForced: TestWebMovesACardWithoutACurrentFile already makes the same refused and forced press over ref and behind; its check of the words moved there. Left: the merge joins the sides without a second rule (needsBranches and moveOne both judge Store.Newest); web_words.go has no dead code from the rewording; TestWebMoveOfAColleaguesRefTicketIsStillRefused overlaps too, but is older than this round."
---

# Web board: drag, move and claim a ticket that is only on its ref

## Definition of Done

- [x] A ref-only card can be dragged to another lane, moved from the panel and moved in a bulk move, with the same gates and refusals as a card with a file
  proof: e2e/move.e2e.ts 'a card on its ref or behind it is dragged, moved, bulk moved and claimed like any other'; TestWebMovesACardWithoutACurrentFile, TestWebRefusedMoveOfACardSetsNoAssignee, TestWebBulkMoveOverFileRefAndBehind
- [x] Claim and release work on a ref-only ticket
  proof: TestWebClaimsATicketWithoutACurrentFile/ref; e2e Claim and Release in the panel
- [x] The same works for a ticket whose file here is older than its ref, and no unsent change in that file is lost
  proof: behind subtests of TestWebClaimsATicketWithoutACurrentFile and TestWebMovesACardWithoutACurrentFile (untouched()); TestWebClaimAndMoveOnAnOvertakenQueuedWrite
- [x] No ticket file is left in the served checkout, and only an action that sets the assignee changes it
  proof: untouched() in internal/cli/web_ref_decide_test.go; TestWebMovesACardWithoutACurrentFile, TestWebClaimsATicketWithoutACurrentFile (assignee kept)
- [x] Remote not reachable, or changed by somebody else meanwhile: the page says so and writes nothing; one such ticket in a bulk move does not stop the others
  proof: TestWebMoveThatCannotBeWrittenWritesNothing, TestWebBulkMoveOverFileRefAndBehind, TestWebBulkMoveOfflineAsksOnce; e2e 'read it again' with the other cards landing
- [x] Go tests, an e2e test, release note and design spec cover it
  proof: Go tests above, e2e/move.e2e.ts, core/release/notes/7BHXAN.md, docs/superpowers/specs/2026-12-19-web-board-design.md
- [x] Assignee on a ref, as on a file: a move that takes up a card of nobody (drag, picker, bulk) claims it for the person on the page, and assigned-by says so; a decision (a move out of a lane a question or a person holds, an answer, Accept) keeps the assignee, also nobody; a refused move sets none. One table test over ref and behind
  proof: TestWebMovesACardWithoutACurrentFile (ref, behind x me, nobody, colleague x four lanes, assigned-by); TestWebRefusedMoveOfACardSetsNoAssignee
- [x] Each card in a bulk move names the version it was shown in: a card without a current file that changed since, or that names no version, is refused alone with 409 and nothing written; ids and version keys take any spelling, two different versions for one ticket are 400 for that ticket alone. After such a refusal in the dialog the typed text stays and the next press lands on what the board shows then
  proof: TestWebBulkMoveOverFileRefAndBehind, TestWebBulkMoveVersionSpellings; e2e 'a retry on a file older than its ref keeps the note and lands on the next press'
- [x] Claim and release judge the ticket that is written, after the fetch: a claim another session took meanwhile is refused with 409, a rejected ticket too; the assignee stays; a claim made in the page does not let a decision pass over a change of somebody else that came in with it
  proof: TestClaimIsJudgedInsideTheWrite, TestWebClaimsATicketWithoutACurrentFile/*/claimed meanwhile and rejected, TestWebClaimNamesTheVersionItWasAppliedTo, api/write.ts NOTED
- [x] Half failures, over move, bulk, claim and release on a ref: offline, push denied, ref gone and a lost race write nothing on the ref or the file, and the page says why; in a bulk move an unreachable remote is asked once, not once per card. A file whose queued write was overtaken on the remote refuses a move, in a bulk too; a claim there goes into the file and is sent with the queue, as a note does today
  proof: TestWebClaimsATicketWithoutACurrentFile, TestWebMoveThatCannotBeWrittenWritesNothing, TestWebBulkMoveOfflineAsksOnce, TestWebClaimAndMoveOnAnOvertakenQueuedWrite; lost race: the push lease in refsync.Rewrite and edit.refWriteErr, no dedicated test per action
- [x] Permissions: a card of a colleague on its ref is refused with not_owner outside the lanes of a person unless forced, as with a file; through --allow-host move, claim and release answer 403
  proof: TestWebMovesACardWithoutACurrentFile/*/"grace"/* (not_owner, force); core/web TestHub guard rows for move, bulk, claim, release (hub_test.go)
- [x] Pull, Release, Rewrite and Reject of core/refsync refuse a ref that carries another ticket, or none, in one shared function; one table test over the four
  proof: refsync.go readTicket; TestARefThatCarriesAnotherTicketTakesNoWrite
- [x] acceptance rule: refusing a drop the person has to repeat is better than moving a ticket in a state they did not see
  proof: TestWebBulkMoveOverFileRefAndBehind (changed or unnamed version refused); moves.ts rereads keeps the version after a gate refusal

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/refsync/refsync.go: one readTicket(id) (ticket, lease, error) = Repo.Read + parseTicket + the id check of ticketOf; Pull, Release, Rewrite and Reject read through it, each keeps its own ErrNoRef wording. Test: rewrite_test.go TestARefThatCarriesAnotherTicketTakesNoWrite (four calls x another id, no ticket; ref unmoved, no file written or removed)
- [x] core/edit/claim.go: ClaimChange and ReleaseChange, the check of a live claim plus the fields, as functions a write runs (as NoteChange); Claim and ReleaseClaim keep their order and their messages and pass them to Store.Mutate, so the CLI stays as it is. Test: core/edit TestClaimIsJudgedInsideTheWrite; the claim tests of internal/cli unchanged
- [x] internal/cli/web_write.go: one helper noted(id, doing, change) = edit.Write plus the version read inside the write (From) and the one it left (To); AddNote, Claim and Release go through it, the web.Writer methods Claim and Release answer *web.Noted and core/web/write.go puts it into the answer as for a note. Test: internal/cli/web_ref_decide_test.go TestWebClaimsATicketWithoutACurrentFile (ref, behind, file x claim, release; ref written, untouched(), assignee kept, noted; claimed by another session meanwhile, rejected, offline, push denied, ref gone, queued write)
- [x] internal/cli/web_move.go moveOne: ClaimOnPull stays on for a move on a ref unless it decides: the lane left has RequiresHumanExit or RequiresQuestion, or the move brings answers. From stays pinned, so the lane judged is the lane written. core/move is not changed. Test: TestWebMovesACardWithoutACurrentFile (ref, behind x assignee me, nobody, a colleague x todo, in-progress, human, signoff; assigned-by, gate refusals equal to those of a file, not_owner and force, hook once, untouched())
- [x] Bulk version: POST tickets/move takes version {id: version} beside from and shown (shadowed in moveMany, one more map for MoveMany, resolved by byTicket); a clash is 400 for that ticket alone; the line in.Version = "" becomes the version of each ticket. After the first no_remote refusal the remaining tickets without a current file get the same answer without a further fetch. Tests: TestWebBulkMoveOverFileRefAndBehind (one changed meanwhile, one without version, one gate refusal, the others land), TestWebBulkMoveVersionSpellings, TestWebBulkMoveOfflineAsksOnce (the file card still lands)
- [x] internal/cli/web_board.go: a card with on-ref-only or behind-ref carries version, the same token as its panel; the Scan fingerprint takes the version of such a ticket too, or two writes in one second leave the board on an old version and every drop is refused. Tests: web_test.go TestWebCardOnARefCarriesItsVersion, TestWebScanSeesTwoRefWritesInOneSecond
- [x] places.json: claim for ref and behind; TestWebPlacesTableMatchesTheAPI and places.test.ts follow. places.ts ON_REF names move and claim. Foot.svelte: with move taken there, the reason beside an off Move button is "Not on the board on screen". api/write.ts: a claim or release takes noted from the answer, not the read before it, so EDITS keeps dod and tags only
- [x] move-ticket: canDrag no longer stops at on-ref-only and behind-ref (select.ts; picking, range, m and Move follow from it). versionsOf beside questionsOf: the version of each card without a current file, from the open panel if it shows that ticket, else from the card; taken in look() with shown, kept in the Dialog, sent by postMove. A file card names none: a refused move saves its typed text into the file, so its Retry would refuse itself. After a 409 that is not elsewhere the version is read again (fetchFull), so the next Retry lands. Tests: select.test.ts, moves.test.ts
- [x] card.ts badges: "Read-only" becomes "On ref", "Pull" becomes "Old file", their titles say that a move, a claim or a note is written to the ref, without jaira pull. Test: card.test.ts, the badge line in move.e2e.ts
- [x] e2e with a bare remote in core/web/ui/e2e/move.e2e.ts: drag, m, the Move button of the panel and a bulk move of file, ref and behind cards; one changed by another clone after the drag began is refused alone and lands on the next drop; claim and release from the panel; no new ticket file, the old one unchanged. "a retry on a file older than its ref keeps the note until the pull" becomes "... keeps the note and lands on the next press"
- [x] core/release/notes/7BHXAN.md (drag, move, bulk and claim without a pull; who is assigned; "- !" for version in POST tickets/move as a map, required for such a ticket); correct nothing in 6WAKAA.md unless it is still unreleased and a line is no longer true. docs/superpowers/specs/2026-12-19-web-board-design.md: rows POST move, tickets/move, claim and release, the board JSON, "What a decision names", "not draggable", the badges
- [x] npm run build and commit core/web/ui/dist; npm test, the e2e tests touched, Go tests of core/refsync, core/edit, core/move, core/web, internal/cli -run TestWeb, the claim tests of internal/cli, and .jaira/tests-always (Go in docker, see the note)

## Progress
- **2026-12-27 12:15 · Kinan** — From 6WAKAA, to settle in the plan: (1) a bulk move needs a version per ticket beside 'from' and 'shown'; until then 6WAKAA refuses tickets without a current file there. (2) Claim-on-pull is off for every move written on the ref, so dragging an unassigned card needs that split: a decision keeps the assignee, taking up work claims. (3) The commits and the bug hunt are read from every checkout of the ticket (inOwnTree in internal/cli/web_move.go); use it, do not write a second rule.
- **2026-12-27 16:34 · Kinan** — Kinan, 2026-12-27: goes into the web board pull request, together with 58SY0H and 2YEXWV.
- **2026-12-27 16:37 · Kinan** — pre-process, the three points of 6WAKAA:
1. Version per ticket: a map {id: version} in the bulk route, like from and shown. The board JSON has no version today, so the card gets one, only where a file here is missing or old.
2. Claim on pull: a card of nobody is claimed when it is taken up, as with a file; without that the gate refuses it for its missing assignee. Leaving a lane of a person or of a question, or answering, is a decision and keeps the assignee. That is the split 6WAKAA asked for and fits DoD 4: such a move is the action that sets the assignee.
3. Commits and bug hunt: inOwnTree as it is. 2YEXWV adds the remote branches there; nothing for it is planned here.
- **2026-12-27 16:37 · Kinan** — pre-process, why the page sends no version for a card with a current file: a refused move on a file saves the typed question, reason or outcome into the file, so Retry with the version from the drop would be refused by our own write. Also an agent that writes a note during a drag would refuse the drop, which passes today. Lane and question (from, shown) guard such a card as before. A file that goes old during the drag names no version and is refused; the version is then read again and the next press lands on the ref.
Fingerprint: Scan hashes updated_at, which has one second. With a version on the card a second write in the same second would go unseen.
- **2026-12-27 16:37 · Kinan** — build order: feat/2yexwv is merged before this is built. It changes the same places in moveOne (fetch before the lock, confirm, edit.Write for a file with ticks, inOwnTree for a file too) and pageWords for refusals. Take them as they are after the merge. Where its press already refuses a ticket on its ref because the fetch got no answer, use that answer for the rest of the bulk too instead of a second memory of it. Lanes without commits and without a person at the exit do no branch fetch there, so the no_remote rule of this plan is still needed for them.
Known limit, left: a bulk move holds the write lock of the board for one fetch and one push per card on a ref. git fetch has no timeout in core/gitref, so a remote that hangs instead of failing holds it too, as 6WAKAA does for one ticket.
- **2026-12-27 16:37 · Kinan** — for 58SY0H, the shared way to reuse:
- noted(id, doing, change) in internal/cli/web_write.go: a write on file, ref or old file with the version it was applied to. Fields, checklist, tags and new items each give it their change function; the ones in core/edit (Patch, Checklist, AddItems, Tag) have to be split from their Store.Mutate as NoteChange and ClaimChange are.
- After that EDITS in core/web/ui/src/features/edit-ticket/api/write.ts can go: every such write answers noted.
- A write that names a version in the request (fields, item) passes it to edit.Write as ifVersion, as Assign does.
- places.json opens the action for ref and behind; TestWebPlacesTableMatchesTheAPI holds it.
- Archive, File away and Delete do not fit edit.Write: they take the ref down or file it. New ref writes read through readTicket in core/refsync, which holds the id check.
Not planned here: any of those actions.
- **2026-12-27 16:37 · Kinan** — env: no Go on this machine; run it in docker as the first note of 6WAKAA says (docker run --init, golang:1.27, GOFLAGS=-buildvcs=false, -timeout 60m for internal/cli). Node and npm are local.
The id check changes the CLI in one case only: jaira release and jaira reject on a ref that carries another ticket are refused; jaira pull does so already.
A ref that carries another ticket is on no board (decodeRefs drops it), so the page meets it only when it changes under an open card.
- **2026-12-27 16:37 · Kinan** — plan step 3, queued write: edit.Write takes a file with a queued write as current, so a claim or release there is written on the file and merged by the next send, as today. The test expects 200 there and the queued text kept, not a refusal.
- **2026-12-27 20:22 · Kinan** — in-progress, merged feat/web-board and feat/2yexwv (clean). Departures from the plan: (1) the bulk 'remote unreachable' memory is fetchOutcome.noRemote, set from the edit.Refusal reason no_remote; 2YEXWV's noAnswer covers only a hung branch fetch. (2) Claim keeps its check before the write (CLI order and message) and ClaimChange asks it again inside. (3) The version is read again after a 409 that is neither elsewhere nor a gate refusal (rereads in moves.ts): a gate refusal wrote nothing, so adopting a newer version there would pass a change the person did not see. (4) 6WAKAA.md left as is: its lines stay true without the version map. (5) core/web/hub_test.go gained the 403 rows for move, bulk, claim, release; a queued-write test needs a pause of over a second, as 'older than its ref' compares updated-at.
- **2026-12-27 21:12 · Kinan** — e2e full run: 293 tests, 291 pass. One failure was my new test (show --json has no claimed_by; fixed, rerun green). The other, 'Accept from the page fetches work that is only on the remote', fails on the merged 2YEXWV base too (same message in its own e2e logs): the refusal now says 'jaira pull <id>' then 'jaira set', and the test forbids 'jaira pull'. Not changed here; belongs to 2YEXWV and reaches this branch through feat/web-board.
- **2026-12-27 21:13 · Kinan** — From the coordinator, for when feat/2yexwv is merged in again (only when told it is final; it failed testing at 7d3ea671e and gets another commit): (1) web_fetch.go: whether to fetch is being fixed there to read the ref version, not the old file; a ref-only move must be judged and fetched on the same version. This branch does not change web_fetch.go. (2) web_words.go says 'drag the card there and press Move anyway'; 2YEXWV rewords it because ref-only and behind cards could not be dragged. With 7BHXAN both can be dragged and forced, so after that merge the words must allow it again for every kind of card.
- **2026-12-27 21:15 · Kinan** — critique, round 1: one finding.
internal/cli/web_source.go:43 noRemote, web_move.go:261 (read), :488 (reset), :517-522 (set).
Failing case, by reading, not run: remote gone, bulk move of three cards A, B, C that are only on their ref. edit.refWriteErr names A in its text, so B gets 'B: A can only be written on its ref here ...'. errors.As also matches that wrapped answer, so noRemote is set again and C gets 'C: B: A can only be written ...'. The page names the wrong ticket, and the text grows with each card.
Shape: this is the state of one call, kept on webSource and cleared by a defer; pageAt.noRemote in web_words.go is a third thing with the same name. The 20:22 note says it is fetchOutcome.noRemote, the code does not do that.
Fix: drop the webSource field and the defer. Add one field to fetchOutcome (not named noRemote), set it once on MoveMany's local 'fetched' from the first card's refusal, and read it in moveOne beside fetched.noAnswer. Say it for the card itself: its own handle once, no other handle, that the ref could not be reached, nothing was written, try again when the remote is reachable; same status as the first card (500). That is one line in the struct in web_fetch.go, which 2YEXWV also edits; its fetch decision stays untouched.
Test: TestWebBulkMoveOfflineAsksOnce with three cards on their ref; the text of the second and third holds its own handle and no other.
Let stand: the claim check before and inside the write (note 20:22, 2), no version for a card with a file (note 16:37), version read again only after a 409 that is no gate refusal (note 20:22, 3), the lock held over fetch and push (note 16:37), the id check in both ticketOf and readTicket (plan step 1).
- **2026-12-27 21:30 · Kinan** — in-progress round 2: critique finding reproduced before the fix (TestWebBulkMoveOfflineAsksOnce with three ref-only cards: card 2 and 3 named the earlier ones). webSource.noRemote is gone; fetchOutcome.offline carries it. Field name is short on purpose: a longer one makes gofmt realign the struct lines 2YEXWV's branch also sits in. The underlying git error is now said on the first refused card only.
- **2026-12-27 21:31 · Kinan** — critique, round 2: nothing left. Judged only ab314b1f3..efaf38aca against the round 1 finding, by reading, no test run. The webSource field and its defer are gone; fetchOutcome.offline is set on MoveMany's local value and read in moveOne beside noAnswer; a later card names only itself and stays 500; the test has three cards on their ref. The first card alone carries the git error (note 21:30): let stand.
- **2026-12-27 22:21 · Kinan** — optimize: the 16:37 note that updated_at has one second is wrong. ticket.Touch moves it on by a millisecond, so two jaira writes in one second already differ in the Scan fingerprint; TestWebScanSeesTwoRefWritesInOneSecond therefore always skipped and proved nothing. The version in the fingerprint is still needed for a hand edit somebody sent, which keeps updated_at: TestWebScanSeesAHandEditOnARef (replaces the old test) fails without it.
- **2026-12-27 22:45 · Kinan** — Claimed with --steal and sent back from testing: the base (feat/2yexwv) got two more commits whose refusal texts send a person to 'jaira pull' for cards that this branch can drag. Merge them and reword here.
- **2026-12-27 23:28 · Kinan** — in-progress round 3: merged feat/2yexwv (d260235eb) without conflicts; ui/src unchanged by it, so dist stays. web_words.go: a refusal names the drag directly on a ref-only or behind card; 'jaira pull' stays only before jaira dod/set/receipt, which write a current file and the page offers neither on a ref (places.json: no fields, items, add-item); --steal stays for a ref-only card held by somebody else. Blocked reason is given with the move. Full e2e file not run (testing lane).
- **2026-12-27 23:38 · Kinan** — critique, round 3: nothing to change. Read c61cfb20d and 7a8657d41 only, plus the code they meet; no test run (the shared lock was queued behind full e2e runs, my run was cancelled).
Merge: needsBranches and moveOne both judge Store.Newest, so fetch and move see the same version, in a bulk too. fetchOutcome.offline is set only by MoveMany after a no_remote refusal and is read before any write; the merge does not touch it. pageAt.theirs is the rule of 'jaira pull' (only on its ref, assignee somebody else), false for an old file, which a plain pull refreshes. Claim and release do not go through pageWords.
Words on a card without a current file: not_owner, needs_reason, verdict_sendback and both hunt codes name page steps only. needs_commits names the push first, then pull and 'jaira set'. An open criterion in signoff names the Accept dialog. step_not_chosen names the next step first. A pull stays only before dod, set and receipt, which the page does not offer there.
Let stand: with no checklist at all the text names pull and 'jaira dod --add' before Move anyway. Move anyway only overrides the gate, it does not meet it, a card with a file has the same order, and 58SY0H replaces the pull with the panel.
