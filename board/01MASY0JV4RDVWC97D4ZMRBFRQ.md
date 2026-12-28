---
id: 01MASY0JV4RDVWC97D4ZMRBFRQ
title: jaira update hebt vorhandene Ticket-Dateien verlustfrei auf ihren Ref
status: testing
ready: true
creator: Sascha
goal: "Wer sein Board aktualisiert, verliert keine Aenderung, die nur in einer Ticket-Datei steht."
context: |-
  Vorhandene Checkouts haben Ticket-Dateien, die neuer oder anders sind als ihr Ref. Wird die Datei zum Abzug (CFN1YW), wuerde der naechste Abzug solche Aenderungen ueberschreiben.
  Zu bauen: 'jaira update' vergleicht jede Datei unter .jaira/tickets/ mit ihrem Ref und bringt Fehlendes auf den Ref.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Faelle:
  - Die Datei ist ein frueherer Stand des Refs (gitref.Had): nichts zu tun.
  - Die Datei hat etwas, das der Ref nicht hat: feldweise zusammenfuehren mit core/merge, nie ueberschreiben, vorher eine Kopie behalten und ihren Pfad nennen.
  - Es gibt keinen Ref: anlegen. Vorsicht: fehlt der Ref, weil das Ticket gelandet oder abgelegt ist, darf es nicht wiederkommen.
  - In der Outbox (core/outbox) wartet noch ein ungesendeter Schreibvorgang.
  Jeder Worktree hat eigene Dateien, nicht nur der Haupt-Checkout.
  Muss zusammen mit CFN1YW in dasselbe Release.
definition-of-done: "Eine Datei, die neuer oder anders ist als ihr Ref, wird zusammengefuehrt; danach steht jede Aenderung aus Datei und Ref auf dem Ref; ein Test je Fall aus dem Kontext"
tags:
  - concurrency
  - cli
blocked-by: []
related: []
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T19:42:30Z
updated-at: 2026-12-28T14:44:38Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-2733976
claimed-at: 2026-12-28T08:56:20Z
executed-by: opus-5-6 medium
outcome-what: "jaira update compares every ticket file of every worktree with its ref (core/refsync/lift.go): a known state is left, a file made from the ref's present state is taken over whole, any other leaves the ref and puts its difference as a diff into a note; a ticket without a ref gets one"
outcome-why: "since CFN1YW the file is a copy of the ref, and the next export would write over what only the file holds; merging fields guessed, so whole states are compared"
outcome-resolves: "each case has a test in internal/cli/updatelift_test.go; a copy is kept and named; filed or deleted tickets stay off the board; the second update writes nothing; jaira restore no longer waits for its own lock"
review-summary: none
review-gaps: "after the rebuild: reuses gitrepo.TextDiff, Box.Keep, recordRef, HideHomeIn; core/merge/body.go and every per-value rule removed; nothing dead"
hunt-verdict: "fail: 3 blockers at ce757f72a: a file without a base brings back what was taken out; lists compared by first tokens; removals in the text undone without a word"
test-verdict: "pass: tests and hand checks green at ce757f72a; -race of internal/cli left to CI; see hunt-verdict"
round: 4
back-from: testing
back-by: lane
back-count: 1
question: ""
---

# jaira update hebt vorhandene Ticket-Dateien verlustfrei auf ihren Ref

## Definition of Done

- [x] Eine Datei, die neuer oder anders ist als ihr Ref, geht nicht verloren: steht der Ref noch auf dem gemeinsamen Vorfahren, wird sie ganz uebernommen; sonst bleibt der Ref und eine Notiz am Ticket zeigt den ganzen Unterschied als Diff mit dem Pfad der Kopie; ein Test je Fall (decision teamlead 2026-12-28)
  proof: core/refsync/lift.go takes, noted; internal/cli/updatelift_test.go:99 TestUpdateLiftsWhatOnlyTheFileHolds (taken over, noted), :202 TestUpdateTakesNoFileWhoseStampTwoStatesHave, :220 TestUpdateNotesFilesFromBeforeTheRef, :274 TestUpdateLeavesACopyOfTheRefAlone (known state), :301 TestUpdateGivesATicketWithoutARefOne, :429 TestUpdateSendsWhatWaitsFirst
- [x] Vor jeder Zusammenfuehrung bleibt eine Kopie der Datei, und update nennt ihren Pfad
  proof: core/refsync/lift.go once: Box.Keep before recordRef; internal/cli/updatelift_test.go:99 compares the copy with the file and finds its path in the output
- [x] Ein gelandetes oder abgelegtes Ticket kommt durch update nicht zurueck aufs Board; Test
  proof: internal/cli/updatelift_test.go:321 TestUpdateBringsNoTicketBack, :413 TestUpdateKeepsAFiledTicketInItsLane
- [x] Zweimal update hintereinander aendert beim zweiten Mal nichts; --dry-run zeigt, was passieren wuerde, und schreibt nichts; Test
  proof: internal/cli/updatelift_test.go:99: for-each-ref equal after --dry-run and after the second update, no further copy
- [x] Kommt im selben Release wie CFN1YW
  proof: the branch stands on feat/cfn1yw (c74c29a69 is an ancestor); both notes lie unreleased in core/release/notes/
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md
- [x] update sieht die Dateien aller Worktrees des Klons, auch auf einem Board im Unterordner; Test
  proof: internal/cli/updatelift_test.go:463 TestUpdateLiftsTheFilesOfEveryWorktree, for a board at the top and in sub
- [x] Nach dem Einmischen von 3VFAH9: jaira restore eines abgelehnten Tickets wartet nicht auf die eigene Sperre (unrejectRef nimmt keine eigene); Test
  proof: core/ticket/store.go unrejectRef; internal/cli/export_test.go:523 TestARestoredRejectionIsOffTheRef, red with the old lock put back

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 08:55 · alex** — Teamlead 2026-12-28: der Zweig steht auf feat/cfn1yw (c74c29a69), das fertig in signoff liegt und nur zusammen mit diesem Ticket ausgeliefert wird; blocked-by ist darum geloest. Beide gehen in einem Release nach master, das Alex freigibt. 2XBQ9C (IsDeletion, Board im Unterordner) landet gerade auf master: danach einmischen und die Faelle auch dort testen. CFN1YW DoD 9 (der naechste Schreibbefehl hebt auf, was nur in der Datei steht) wiederverwenden, keinen zweiten Weg bauen.
- **2026-12-28 08:56 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 09:00 · alex** — Decisions before the code (settled from the ticket and the code, open to objection):
1) update looks at the ticket files of EVERY worktree of the clone, not only the one it runs in. It reads the files and writes only refs; a file itself is never changed.
2) The merged state is a commit with two parents: the ref's state and a commit holding the file as it was. So the file is a former state of the ref from then on: a second update, the export hook and the CI check all see a mere copy, without a marker of their own.
3) Base of the three-way merge: the state in the ref's chain or in the git history of the file that is stamped no later than the file and differs from it least. Not "the newest state before the stamp": a file written without knowing a teammate's write would then seem to take that write back.
4) What both sides changed: the merge rule decides, the losing value goes into a note on the ticket. Not parked in conflict-theirs-<field>: a second worktree would overwrite it, and nothing on the board shows it.
5) No ref: created only when nothing says it was ever taken off (filed in any worktree, seen before, on the snapshot branch, filed on or removed from any branch). In doubt it is named and left alone; any write command puts it back.
6) Remote out of reach: nothing is lifted, update says so. Without a fetch a missing ref proves nothing.
- **2026-12-28 09:07 · alex** — waiting: go test of core/merge and internal/cli (own background run) since 09:07
- **2026-12-28 09:13 · alex** — Dry run of the new update on this repository (31 tickets on master, 20 checkouts): 7 s, nothing written. It would put 15 backlog tickets of September on refs; checked four of them: they lie on upstream/master in tickets/, were never filed, and simply predate the refs - creating a ref is right. 18 files of filed tickets are left alone; they are now named in one line instead of one each.
- **2026-12-28 09:14 · alex** — waiting: go test core/{merge,gitref,refsync} and internal/cli TestUpdate* (own background run) since 09:14
- **2026-12-28 09:34 · alex** — waiting: go test -race of core/{merge,gitref,refsync,outbox} and internal/cli Update* (own background run, queue is long) since 09:34
- **2026-12-28 10:05 · alex** — Base of the merge, final: the state with the file's own stamp (a change by hand leaves it); else, from the state committed at HEAD on, the likest one no later than the file, the older of two equals. Dead ends: counting differing lines took the state before an item existed; weighing a missing field above a changed one took too new a state and the file silently wrote over the ref's goal. So a base found by likeness also puts every value the file replaces into the note.
waiting: go test -race of core/refsync and internal/cli TestUpdate* (own background run) since 10:05
- **2026-12-28 10:23 · alex** — Teamlead: no -race run of internal/cli here, the pull request's CI does it. go test -race of core/merge, gitref, outbox, refsync was green (refsync 951 s), before the last change of lift.go.
waiting: go test internal/cli TestUpdate* without -race (own background run) since 10:23
- **2026-12-28 10:48 · alex** — Teamlead 2026-12-28, still to do on this branch: once 3VFAH9 is on master, merge master here. git shows no conflict, but RestoreFrom then holds the ticket lock while unrejectRef (from CFN1YW) takes LockTicket itself: 'jaira restore' would wait 60 s on its own lock. Let unrejectRef run without a lock of its own and add a test that restores a rejected ticket.
- **2026-12-28 11:00 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 11:00 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 11:01 · alex** — waiting: 3VFAH9 on upstream/master (PR 388, CI running) since 11:01; then merge, item 8, testing with the hunt
- **2026-12-28 12:20 · alex** — waiting: small tests after merging master with 3VFAH9 (own background run) since 12:20
- **2026-12-28 12:30 · alex** — waiting: the red run of TestARestoredRejectionIsOffTheRef, 8 of 8 places taken (own background run) since 12:20. Until it ends core/ticket/store.go carries the old lock in unrejectRef on purpose; the run puts the fixed file back itself. The merge of upstream/master is not committed yet.
- **2026-12-28 12:38 · alex** — unrejectRef no longer locks: RestoreFrom holds the lock, both under the declared id. TestARestoredRejectionIsOffTheRef with the old lock put back: red after 64 s, the rejection stayed on the ref.
waiting: small tests after the merge (own background run) since 12:38
- **2026-12-28 12:39 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 12:39 · alex** — optimize: the lock change that came with the merge (RestoreFrom/unrejectRef, 10 lines) read with both lists, nothing to say
- **2026-12-28 12:42 · alex** — testing, by hand on a scratch board with a remote and two worktrees: hand edits in both trees, two updates at once: both on the ref, each file's copy named; update beside a note: both there; copy folder or git objects not writable: exit 1, ref untouched; remote gone: exit 1, nothing lifted; kill -9 midway: the lock blocks up to 30 s (exit 1), then the change is merged; the second update leaves every ref as it is.
testing: note: edge: a file edited by hand again after its first merge keeps its old stamp and Chains follows first parents only, so a field changed in both goes to the note, not to the field; nothing is lost.
- **2026-12-28 12:42 · alex** — waiting: bug hunter (own background agent) and small tests in the queue since 12:42
- **2026-12-28 12:50 · alex** — bughunt: change: blocker: core/refsync/lift.go:354-367 - class: conflict keys an earlier git merge left in the file (merge-conflicts, conflict-theirs-<field>) are put back to what the ref has, and nothing says so; example: the file has goal=file goal, conflict-theirs-goal=parked third goal, merge-conflicts=[goal] and the ref has goal=ref goal: after update "parked third goal" is neither on the ref nor in the note. Second example, only the texts differ on both sides: conflict-theirs-goal arrives on the ref but merge-conflicts does not, so the conflict is no longer marked as open. The value is left only in the kept copy; ran: scratch test through internal/cli liftBoard + update, both fail
- **2026-12-28 12:50 · alex** — bughunt: change: blocker: core/refsync/lift.go:368-376 and :401 - class: a base found by likeness can be too new, and the guard for that covers only scalar fields (rd.Scalar errors on a list) and not the text (merge.Body is not told that the base is unsure), so what a teammate added counts as removed by the file and goes without a note; lists meant: tags, blocked-by, related, commits, approved; example: one write by grace sets goal, context and assignee, adds tag urgent and rewords item "second"; the file, stamped later, has the same goal, context and assignee but never saw her write: after update the tag is gone from the ref and the item has its old wording, no note, no "changed in the file and on the ref"; ran: scratch test with secondWriter + update, tag and rewording both lost
- **2026-12-28 12:50 · alex** — bughunt: change: blocker: core/refsync/lift.go:218-220 - class: a committed file with no ancestor in the ref is dropped without a word, also when it is no earlier state of the ref but a branch of its own; example: a ticket without a ref, committed in two worktrees with different lines, the other one stamped 5 minutes earlier: update puts the main file on a ref and reports nothing for the other, whose line "written on the other branch" is not on the ref; the condition only proves that git has the file, not that the ref has its content; ran: scratch test with two worktrees + update, fails
- **2026-12-28 12:50 · alex** — bughunt: change: internal/cli/updatelift.go:43-45 - class: Lift returns joined errors, and one ErrOffline among them clears all the others and claims nothing was compared; example: the ref fetch works, the later branch fetch (FetchBranches, for a ticket without a ref) has no network, another ticket file is unreadable: exit 0, the unreadable file is never named, and the output says both "Merged into ..." and "The ticket files were not compared with their refs"; not a blocker: needs the network to go between two fetches, and the next update names the file; ran: scratch test with a git wrapper that fails that one fetch
- **2026-12-28 12:51 · alex** — bughunt: change: core/refsync/lift.go:412 - class: what the merge does not carry (a comment in the frontmatter that only the file has) is neither lifted nor named, update reports nothing for the file; example: "# a remark by hand" above the closing --- of the file; not a blocker: the file stays, and Replacing keeps a copy before an export writes over it; ran: scratch test + update for the loss, read for the copy
- **2026-12-28 12:51 · alex** — hunt report: 5 findings, all change, 3 of them blockers, as notes on MRBFRQ | read whole: core/refsync/lift.go, local.go, refsync.go, core/gitref/gitref.go, local.go, core/merge/body.go, internal/cli/update.go, updatelift.go, updatelift_test.go; docs only as the diff; beside the list RestoreFrom/unrejectRef in core/ticket/store.go, changed in the merge commit; merge.Body fuzzed with 60000 random triples, no line lost | not checked: Windows, -race, two updates at once, a real network failure; the hunter had seen the ticket text (jaira show ran before the skill was read), so this hunt was not blind to the story
- **2026-12-28 12:51 · alex** — bughunt: done at e360d87a9 - 5 findings (5 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md README.md core/gitref/gitref.go core/gitref/local.go core/merge/body.go core/merge/body_test.go core/refsync/lift.go core/refsync/lift_test.go core/refsync/local.go core/refsync/refsync.go core/release/notes/MRBFRQ.md docs/COMMANDS.md internal/cli/update.go internal/cli/updatelift.go internal/cli/updatelift_test.go
- **2026-12-28 12:52 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 12:54 · alex** — after the hunt: bring() no longer collects losses per kind of conflict; whatever file or ref had and the result has not goes into the note, unless the base had it (for the ref only when the base is sure). Open conflict keys of a git merge stand as one side has them, whole. A committed file without an ancestor is skipped only when git shows a later ref state built on it (Forerun). A failed fetch of the branches no longer hides the other errors; comments only the file has go into the note.
waiting: tests of the fixes (own background run) since 12:54
- **2026-12-28 13:07 · alex** — TestUpdateNamesWhatAWrongBaseWouldTakeAway is red: the ref keeps 'second' instead of the reworded item, no note; cause not known yet, the test prints what the remote had.
waiting: that one test (own background run) since 13:07
- **2026-12-28 13:10 · alex** — the red test was a fault of the test: 'second' was not on the remote yet, so nothing was reworded; the code put tag and link into the note as it should.
waiting: internal/cli TestUpdate* second half and core tests (own background runs) since 13:10
- **2026-12-28 13:15 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 13:16 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 13:16 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 13:16 · alex** — waiting: bug hunter, round 2 over the diff since e360d87a9 (own background agent) since 13:16
- **2026-12-28 13:53 · alex** — bughunt: change: blocker: core/refsync/lift.go:484-508 (lacks) - class: only what a side HAS and the result lacks is noted, so a removal the merge undoes goes without a word; before 86079cfd1 merge.Contested/Conflicts caught it. Places: tags, blocked-by, related (merge.mergeList unions), any unknown list, a field emptied (:495). Examples, base sure: base tags [x, k], file [k], ref [x, k, y]: ref ends with [k, x, y], no note. The other way round, ref [k] and file [x, k, y]: x is back on the ref, no note - with blocked-by a ticket is blocked again. file goal "" against ref goal "refgoal", and links [a] against [a, b, c] with base [a, b]: update reports nothing at all; ran: scratch test through secondWriter + update, each case looked up on the ref
- **2026-12-28 13:53 · alex** — bughunt: change: blocker: core/refsync/lift.go:498-508 (lacks) - class: lists are compared by Doc.List, which gives one token per item, so items that are maps look equal whatever they hold; example: hand-written key links: base [{url: a}], ref [{url: refval}], file [{url: fileval}]: the ref keeps refval, fileval is nowhere, and update reports nothing for the file, so it does not even name a copy. Same line, smaller: a comment behind a list (tags: [x] # why x) is dropped silently, the comment scan at :405 sees whole-line comments only; before 86079cfd1 the map case was in merge.Conflicts and noted; ran: scratch test with secondWriter + update, both cases
- **2026-12-28 13:53 · alex** — bughunt: change: blocker: core/gitref/gitref.go:1252-1291 (Forerun), used in core/refsync/lift.go:218-223 - class: a commit with a ref state that stands on the file is taken as proof that its writer had the file, but since CFN1YW jaira export and the pre-commit hook write the ref over the file without reading it, so a merge commit proves nothing; example: ticket without a ref, own line committed on branch "own" in a second worktree, another line on main; jaira note on main makes the ref; main merges "own" and the ticket file of the merge commit comes from jaira export: update then says nothing about the file in "own", and its line "written on the other branch" is not on the ref; without that merge commit the same setup is merged correctly; ran: scratch test, git merge -s ours --no-commit (standing in for a settled conflict) + jaira export + commit + update
- **2026-12-28 13:53 · alex** — hunt report: 3 findings, all change, all blockers, as notes on MRBFRQ | read whole: none, no new file; read as a diff since e360d87a9: core/gitref/gitref.go, core/merge/body.go, body_test.go, core/refsync/lift.go, internal/cli/updatelift_test.go, AGENTS.md, CLAUDE.md, with core/merge/merge.go and internal/cli/export.go beside them | not checked: Windows, -race, Forerun through a real conflict with the pre-commit hook (only through jaira export by hand). AGENTS.md and CLAUDE.md are changed and not committed: an installed jaira 0.8.1 wrote its old section over the one of CFN1YW; committing them would take that text back. The hunter had seen the ticket text (jaira show ran before the skill was read), so this hunt was not blind to the story
- **2026-12-28 13:53 · alex** — bughunt: done at 86079cfd1 - 3 findings (3 change, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md README.md core/gitref/gitref.go core/gitref/local.go core/merge/body.go core/merge/body_test.go core/refsync/lift.go core/refsync/lift_test.go core/refsync/local.go core/refsync/refsync.go core/release/notes/MRBFRQ.md docs/COMMANDS.md internal/cli/update.go internal/cli/updatelift.go internal/cli/updatelift_test.go
- **2026-12-28 13:54 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 13:55 · alex** — Forerun is gone: a later commit on top of a file proves nothing since jaira export writes the ref into any commit. A committed file without an ancestor is merged like any other; on this repository (20 checkouts) that adds no merge at all. The note now takes every field a side had changed and the result does not say, removals and hand-written lists of maps included.
waiting: internal/cli TestUpdate* (own background run) since 13:55
- **2026-12-28 14:04 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 14:04 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 14:04 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 14:04 · alex** — waiting: bug hunter, round 3 over the diff since 86079cfd1 (own background agent) since 14:04
- **2026-12-28 14:22 · alex** — bughunt: change: blocker: core/refsync/lift.go:213-218 (Forerun removed), :247-270 (ancestor nil), :478 (lacks with base nil) - class: a committed file from before the ticket had a ref has no base, so everything that was later taken out on purpose counts as an addition of the file and comes back; the note names only the field whose value lost, not what came back. Example: ticket without a ref, committed with status review, approved [signoff alex], tags [wrong], related [x], item "second" and one more line; a second worktree "old" stands there; main commits a later state with status todo, the three lists empty, the item reworded and the line gone; update makes the ref from it and then merges the file of "old": the ref has status review, the withdrawn approval, tag, link, old item beside the reworded one and the line. The note says only "in the ref: status: todo". An approval that is back can pass a requires-approval gate. Git shows here that the old file is an ancestor of the state the ref was made from; at 86079cfd1 Forerun skipped such a file (read, not run there); ran: scratch test through liftBoard + strange + worktree + update
- **2026-12-28 14:22 · alex** — bughunt: change: blocker: core/refsync/lift.go:502-516 (lacks) - class: lists are compared as a set of the first token of each item, and the guard ("#", "{", ": ") does not see every item that is not plain text, nor the order; bring then returns nil, so update says nothing for the file and keeps no copy. Examples, key steps, base sure: base [a, b], ref [a, b, c], file [b, a]: the new order is lost; items that are lists: [a, b] / ref [a, c] / file [a, d]: d is lost; items that are block texts (- | with the text below): the text of the file is lost; a map whose value stands on the next line (- u: and below it - a): the value of the file is lost; ran: scratch test calling lifting.bring, all four return nil
- **2026-12-28 14:22 · alex** — bughunt: change: blocker: core/refsync/lift.go:410-414 with core/merge/body.go change() (the part behind "untouched") - class: what the file takes out of the text is undone without a word when the ref has changed the same place; the frontmatter names removals since ce757f72a, the text does not. Examples, base sure: the file deletes a line the ref reworded; the file deletes l1 and l2, the ref changed only l2: l1 is back too; the file deletes an item the ref ticked; the file unticks an item whose proof the ref changed: it stays ticked, and a ticked item is what the gate reads. In all four bring returns nil: no note, no copy, update reports nothing. body.go is older than the last hunt, but written by this ticket; ran: scratch test calling lifting.bring, all four return nil
- **2026-12-28 14:22 · alex** — hunt report: 3 findings, all change, all blockers, as notes on MRBFRQ | read whole: none, no new file; read as a diff since 86079cfd1: core/gitref/gitref.go, core/refsync/lift.go, lift_test.go, internal/cli/updatelift_test.go, AGENTS.md, CLAUDE.md, with core/merge/merge.go, body.go and core/ticket/frontmatter.go beside them | not checked: Windows, -race, a real network failure; findings 2 and 3 ran against bring, not through the whole update command. AGENTS.md and CLAUDE.md are still changed and not committed (0.8.1 text over the section of CFN1YW): do not commit them. The hunter had seen the ticket text (jaira show ran before the skill was read), so this hunt was not blind to the story
- **2026-12-28 14:22 · alex** — bughunt: done at ce757f72a - 3 findings (3 change, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md README.md core/gitref/gitref.go core/gitref/local.go core/merge/body.go core/merge/body_test.go core/refsync/lift.go core/refsync/lift_test.go core/refsync/local.go core/refsync/refsync.go core/release/notes/MRBFRQ.md docs/COMMANDS.md internal/cli/update.go internal/cli/updatelift.go internal/cli/updatelift_test.go
- **2026-12-28 14:24 · alex** — third round in a row from testing. Findings: the three 'bughunt: change: blocker' notes of 14:22, verbatim there.
Why it does not end: the definition of done is right; the merge guesses where it knows no common ancestor, and looks for losses with a rule per kind of value, so each hunt finds the next kind.
What I would do: (a) a file without a known ancestor on the ref is not merged any more: the ref stands, the note takes what the file says otherwise; (b) no looking into lists: a field only one side changed is taken as written, one both changed goes into the note unless the result has it exactly so; (c) in the text every change of the file that is not applied whole goes into the note, removals too.
Options: 1. one more round with (a)-(c) (recommended). 2. narrower: update merges nothing, it only puts what differs into the note and keeps the copy. 3. to the person.
Nothing is changed in the code yet, the ticket stays in testing.
- **2026-12-28 14:25 · alex** — decision (teamlead 2026-12-28): einfacher als Option 1, damit die Fehlerart aufhoert. update vergleicht ganze Staende und fuehrt keine Felder und Zeilen mehr zusammen. Genau vier Faelle: (1) die Datei ist ein bekannter frueherer oder der jetzige Stand: nichts; (2) der Ref steht noch auf dem sicheren gemeinsamen Vorfahren: die Datei wird ganz uebernommen; (3) beide haben sich geaendert oder der Vorfahre ist nicht sicher: der Ref bleibt, die Kopie bleibt, und eine Notiz am Ticket nennt ihren Pfad und den Unterschied als Diff, Zeile fuer Zeile, auch Entferntes; (4) kein Ref: wie bisher. Damit wird nichts geraten, nichts kommt von selbst zurueck, und jede Abweichung ist sichtbar. lacks, change und die Regeln je Wertart fallen weg. DoD 1 gilt als erfuellt, wenn jede Aenderung auf dem Ref steht, im Ticket selbst oder als Diff in der Notiz.
- **2026-12-28 14:27 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 14:29 · alex** — rebuilt as the teamlead decided: takes() is the only judgement left (the state committed where the file lies is the ref's, or the file has the ref's stamp and no other state has it), noted() writes the diff quoted. apart, ancestor, bring, lacks and core/merge/body.go are gone. On this repository a dry run would take over nothing and note 3 tickets (FCMP17, NFJCTK, ZWK0PF).
waiting: internal/cli TestUpdate* (own background runs) since 14:29
- **2026-12-28 14:30 · alex** — waiting: internal/cli TestUpdate* in two halves (own background run) since 14:30
- **2026-12-28 14:44 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 14:44 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 14:44 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 14:44 · alex** — waiting: bug hunter over the rebuild since ce757f72a, and small core tests (own background runs) since 14:44
