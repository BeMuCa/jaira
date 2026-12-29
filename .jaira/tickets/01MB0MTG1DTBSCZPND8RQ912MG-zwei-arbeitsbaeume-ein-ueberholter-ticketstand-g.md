---
id: 01MB0MTG1DTBSCZPND8RQ912MG
title: "Zwei Arbeitsbaeume: ein ueberholter Ticketstand geht hinaus, eine gesendete Schreibung heisst verloren"
status: critique
ready: true
creator: Sascha
goal: "Schreiben mehrere Arbeitsbaeume dasselbe Ticket, steht am Ende der neueste Stand auf dem Remote, und jaira meldet jede Schreibung richtig."
context: |-
  Zwei Fehler aus dem Review von 3VFJ3F, beide schon vorher da:
  1. Falscher Inhalt: core/gitref/local.go tidyLocal nimmt eine Kette weg, deren letzter Text dem Remote gleicht. Der Eintrag eines anderen Arbeitsbaums fuer eine fruehere Schreibung dieser Kette geht danach einzeln hinaus und setzt den ueberholten Text auf den Remote (sendLocal, core/refsync/local.go:253).
  2. Falsche Meldung: core/refsync/local.go ab Zeile 298 nennt bei einer umstrittenen Kette den gerade gesendeten Eintrag verloren, ohne zu fragen, ob der Remote ihn schon hat. Verloren geht nichts.
definition-of-done: "Ein Eintrag fuer einen Stand, den die Kette schon ueberholt hat, setzt das Remote nie zurueck; Test mit zwei Arbeitsbaeumen, der ohne die Aenderung scheitert"
tags:
  - refs
  - concurrency
blocked-by: []
related: []
follows: 01MAZMR5F57KVD1AFY523VFJ3F
commits: []
created-at: 2026-12-29T10:16:35Z
updated-at: 2026-12-29T20:48:45Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-3075776
claimed-at: 2026-12-29T18:58:57Z
outcome-what: "tidyLocal still drops a chain whose last text the remote has, but keeps it readable under the refused ref (RefuseLocal, which now keeps earlier chains too); sendLocal never sends an entry of such a chain by itself, it is told and its text kept; after a failed push sendLocal calls a write sent when the remote's history has it (Took)."
outcome-why: "An overtaken entry of another tree went out alone over the newer text, and a write the remote had was told as lost with the chain on top of it."
outcome-resolves: "1: 16 cases of two trees (order, older build, text taken back, two chains). 2: contested chain in both orders, and a server refusal. 3: note file. Hunt round 1: the blocker is covered by TestAWriteAnOlderJairaSentIsNotLostLater, findings 2 and 3 by removing the code they were in."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "none; left: a delete that waits in one tree and an overtaken write in another are told as lost or sent depending on who sends first (was so before, nothing goes over the remote)"
test-verdict: "pass: core/refsync all 209 tests in 4 shards RC=0, gitref, snapshot, outbox, wintrap, role RC=0, vet RC=0, -race over the concurrency tests RC=0; internal/cli ref/lost/worktree tests RC=0; DoD 1-3 verified in the tree; built binary with two worktrees: newest stands, server refusal told and queued, 6 of 6 parallel notes arrive; whole suite: not run yet"
hunt-verdict: "fail: a chain whose text the remote took as another commit is kept, and the write that arrived is later told as lost"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Zwei Arbeitsbaeume: ein ueberholter Ticketstand geht hinaus, eine gesendete Schreibung heisst verloren

## Definition of Done

- [x] Ein Eintrag fuer einen Stand, den die Kette schon ueberholt hat, setzt das Remote nie zurueck; Test mit zwei Arbeitsbaeumen, der ohne die Aenderung scheitert
  proof: TestAnOvertakenWriteOfAnotherTreeNeverSetsTheRemoteBack (core/refsync/local_test.go, 8 of 16 cases fail on cdafce769); core/gitref/local.go tidyLocal + RefuseLocal, core/refsync/local.go sendLocal
- [x] Hat das Remote die Schreibung schon, heisst sie gesendet, gleich welcher Arbeitsbaum zuerst sendet; Test
  proof: TestAWriteTheRemoteHasIsSentWhenTheChainOnTopOfItLoses, TestAWriteTheRemoteHasIsSentWhenTheServerRefusesTheNextOne (core/refsync/local_test.go); core/refsync/local.go sendLocal
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/Q912MG.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 18:58 · Sascha** — Teamlead 2026-12-29: branched from feat/df2and (accepted, pull request 416). First write the two failing tests, then the smallest change; the question 'does the history of the remote hold this write' from 3VFJ3F is there to be reused, no second rule beside it. Never lose a ticket's text: in doubt keep and say so. While building only the touched tests, whole packages once before the review, all through 'heavy --as suite'.
- **2026-12-29 18:59 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 19:04 · Sascha** — Both tests failed first as described (remote set back to 'overtaken'; 2 told as lost instead of 1). Fix 1: tidyLocal asks Took (from 3VFJ3F) instead of comparing the last text; a chain whose text an older jaira already sent as its own commit is now merged and sent rather than dropped. Fix 2: sendLocal asks heldAs of the remote's history after ANY failed push, not only a contested one: a server refusal of the writes on top would mislabel it just the same.
- **2026-12-29 19:04 · Sascha** — waiting: go test core/refsync core/gitref core/outbox (heavy, own background run) since 19:04
- **2026-12-29 19:04 · Sascha** — First test run never started: heavy knows no --as (exit 127); call it as 'heavy <command>'. waiting: go test core/refsync gitref outbox snapshot since 19:04
- **2026-12-29 19:06 · Sascha** — Teamlead 2026-12-29: the parent branch feat/df2and gets one more fix commit (red CI, role scripts); merge upstream/master once 416 is merged, not before the review.
- **2026-12-29 19:17 · Sascha** — Keeping the chain in tidyLocal made mergeLocal see chains that end on their own base: a 3-way merge then takes the other side silently, which TestALostWriteWhoseTextTheRefHadBeforeIsTold forbids. mergeLocal now calls that contested, as before. core/refsync needs -timeout 30m on this machine (lock-wait tests take ~30 s each by design; the 10 min default ran out). waiting: that run since 19:17
- **2026-12-29 19:29 · Sascha** — decision (worker 2026-12-29): the expectation in TestAWriteTheTreeHasMovedOnFromIsNotSentOverTheNewerOne changed for writes, from 'rejected, text kept in a file' to 'sent, text in the history of the remote'. An older jaira had sent the newer text as its own commit; the chain is now merged in instead of dropped. Not chosen: go on dropping such a chain; then the overtaken entry can still go over the newer text when its tree had been in that text before (HeldBefore in send.go), against item 1. waiting: tests since 19:29
- **2026-12-29 19:37 · Sascha** — A chain that tidyLocal keeps is now met by an older jaira's queued delete; sendLocal deleted it with the ticket although the entry was marked Contested (send() asks that, sendLocal did not). It asks now. waiting: whole core/refsync + refs tests in internal since 19:37
- **2026-12-29 19:56 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 19:56 · Sascha** — critique: read whole diff, no finding. Let stand: the contested rule for chains ending on their base sits in mergeLocal, not in mergeApart, because the reason is reporting, not merging.
- **2026-12-29 19:56 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 19:57 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 19:57 · Sascha** — testing: built binary, one clone with two worktrees: offline 'overtaken' in w, then 'newest' in a; fetch from w first, remote has newest. Server refusal: told, stays queued, arrives after. 3+3 notes in parallel from both trees: all 6 on the remote. waiting: bug hunter (subagent) and test shards since 19:57
- **2026-12-29 20:09 · Sascha** — waiting: bug hunter (subagent) since 20:09; tests are green
- **2026-12-29 20:17 · Sascha** — bughunt: change: blocker: core/gitref/local.go:392 - class: a chain whose text the remote has taken as another commit is no longer dropped by tidyLocal (Took asks for ancestry only, the old check also took equal text), so the next event on the remote is judged against a write that did arrive. No other tree is involved: one write, no entry waiting. Example 1: a write of this build is sent by an older jaira as a commit of its own (the case SharedState and sendOrphans name) and its entry taken off; a teammate then changes the same field on top of it; Flush tells the write as lost (sendOrphans -> refuseOrphan, LostRaces 1). Example 2: same send, then the ref is deleted on the remote; Fetch leaves Gone(), and Departed says Unsent:true, a change that was never sent. ran: scratch tests in core/refsync, wt.setGoal, wait 1.1s (within one second the two commits get the same hash and it hides), Repo.Write(id, e.Content, e.Lease) + Box.Drop, then elsewhere() + Flush, or update-ref -d + Fetch + Departed: both pass at cdafce769 and fail at 7e367aba1. The other tree case the new check is for needs an entry of another tree in the chain; this one has none
- **2026-12-29 20:17 · Sascha** — bughunt: change: core/refsync/local.go:303 - class: heldAs also says yes for equal bytes, so a push that failed is reported as sent when the write takes earlier ones back to the text the remote has; example: one tree writes x and, byte for byte, the old text again, the server refuses the push: Flush reports the same ticket as sent and as failed, the entry is off the queue, the local ref stays, and every later Flush reports failed again (sendOrphans) with nothing in the outbox; at cdafce769 the same input gives one sent and no local ref. An offline or denied push takes the same branch (read only). Not a blocker: the text on the remote is the wanted one. ran: scratch test with record(before) after setGoal and a pre-receive hook that exits 1, Flush twice
- **2026-12-29 20:17 · Sascha** — bughunt: change: core/refsync/local.go:206 - class: base equal to ours is taken for writes that undo each other, but it is also what a merge gives when the remote already has all of the change here; example: the same person sets the same context on two machines, the merge commit has exactly the text of the remote, its push is refused or loses, then somebody changes another field: Flush tells the write as lost although its value stands on the remote. Not marked a blocker: it needs a push that fails between the merge and the next write, and at cdafce769 the same start was told as lost too, one Flush earlier by another path (tidyLocal), so the false report is not new, only this path to it. ran: scratch test with elsewhereSets(context same), pre-receive hook exit 1, Flush, hook removed, elsewhereSets(goal), Flush: Rejected, LostRaces 1
- **2026-12-29 20:18 · Sascha** — hunt report: 3 findings, all change, 1 of them a blocker, as notes here | read whole: core/gitref (non-test files), core/refsync/local.go, send.go, lost.go, rebase.go, refs.go, core/outbox (non-test files); refsync.go to line 1250 plus Departed; core/merge/merge.go in part; local_test.go to line 420 and the rest of the two test files only as the diff; not read: lift.go, first.go, prpoll.go, mentions.go, epic.go, road.go, schedule.go | not confirmed: whether outbox.settle can lease a write queued during a send on a teammate state through the new return at local.go:306 (needs three processes at one moment). The session start had shown me the subject lines of recent commits, the one of this change included, before I read the code
- **2026-12-29 20:18 · Sascha** — bughunt: done at 7e367aba1 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitref/local.go core/refsync/local.go core/refsync/local_test.go core/refsync/symlink_test.go core/release/notes/Q912MG.md
- **2026-12-29 20:19 · Sascha** — testing: class: keeping a delivered chain; the three hunt findings all come from it. fix, at the cause: tidyLocal drops such a chain as before, but leaves it readable under the refused ref, and sendLocal never sends an entry of a chain that is there by itself: it is told and its text kept. The rules in mergeLocal (base == ours) and for Contested deletes, and the changed expectation in symlink_test.go, go away again; the note 'decision (worker 2026-12-29)' about that test is void.
- **2026-12-29 20:19 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 20:20 · Sascha** — waiting: touched tests in core/refsync after the redesign since 20:20
- **2026-12-29 20:29 · Sascha** — waiting: core/refsync in 4 shards, neighbours, internal/cli ref tests, and the new tests against the old code, since 20:29
- **2026-12-29 20:48 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
