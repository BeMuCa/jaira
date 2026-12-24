---
id: 01M8N2J5W69DK9T1M8W0QT6ETN
title: "jaira milestone rm nimmt keine ID heraus, deren Ticket es nicht mehr gibt"
status: done
ready: true
creator: Berk
assignee: Berk
goal: "Ein Milestone laesst sich von einer Zeile befreien, deren Ticket weg ist; rm lehnt eine solche ID nicht ab, sondern nimmt die Zeile heraus und sagt, dass das Ticket fehlte."
context: |-
  Berk, 30.11.2026, in einem anderen Repo: Ticket AK881R (01M4GMPVZQQHCG7HXEBXAK881R) gibt es nicht mehr - weder Datei noch Ref (am 29.10. abgelehnt, wiederhergestellt, Datei entfernt; Snapshot 01.11. 'removed').
  Die Milestones lastenheft-media und paket-import listen die ID noch, die TUI zeigt sie mit 'not on this board'.
  'jaira milestone rm lastenheft-media 01M4GMPVZQQHCG7HXEBXAK881R' lehnt ab: 'does not name a ticket here, so the link would point at nothing'. Der Satz passt zu add, nicht zu rm.
  Es gibt keinen Weg ohne Handedit, eine solche Zeile loszuwerden.
  Verwandt: PBDMS4 (signoff) zaehlt unbekannte IDs nicht mehr als offen, laesst die Zeile aber stehen.
definition-of-done: "jaira milestone rm <m> <id einer fehlenden Ticket> nimmt die Zeile heraus, exit 0, und meldet, dass das Ticket fehlte"
tags:
  - cli
blocked-by: []
related: []
commits:
  - d5db2971c4051a8d77932b1fc1a8d4f5d6c04dbc
  - ec0573974e7885f844d2f599c7786efff2ab2abb
  - baffe26528e7c731e887c14207de0eaadf4b38ac
  - 901cdbe6176e506e4996dba344b025b51910d032
  - 2a8436498c112c2452c98361a23152f2423437d0
  - 5febbb5f682fc4ad79ff5a4b8fce0e76d31edfc4
  - 5de635f75dccbeeade0954a4c1ee532f547ec429
created-at: 2026-11-30T01:54:25Z
updated-at: 2026-12-22T19:58:06Z
updated-by: Sascha
claimed-by: worker-qt6etn
claimed-at: 2026-11-30T02:33:54Z
outcome-what: "milestone rm: a name that is no ticket is matched against the milestone's own lines and removed with '(its ticket is missing ...)', --json 'missing'. Round 2: a handle whose ticket is no line here is tried as a line handle first, so a gone line sharing a handle with an existing ticket goes too; a ticket file that is there but cannot be read (body or frontmatter broken) refuses rm with exit 3 unreadable_ticket naming the read error, line kept. add unchanged."
outcome-why: "editMembers resolved every argument through resolveRef, which refuses an id with no ticket and folds every read error into no_such_ticket - right for add, wrong for rm; Berk's give-back named the two edges the first round left."
outcome-resolves: "DoD 1-5: TestRmTakesOutALineWhoseTicketIsGone, TestRmTakesOutAGoneLineWhoseHandleAnotherTicketCarries, TestRmNamesTheReadErrorOfAnUnreadableTicket; binary on a scratch board: unreadable file -> exit 3 with the parse error"
review-summary: "Full review of the round since baffe2652 (155 lines, so not a delta). milestone rm no longer goes through resolveRef, which turned every load error into 'no such ticket'. It now looks each name up itself with LoadAnywhere. A ticket that loads and is a line in the milestone gets removed as before. If the name finds no ticket, or several (not-found/ambiguous), rm matches it against the milestone's own lines by full id or handle. If the name finds a ticket that has no line here, rm still tries it as the handle of a line whose own ticket is gone (DoD 4). Only otherwise is it a no-op ('Nothing to do'). For each line matched that way, the new ticketGone decides 'missing' vs 'unreadable': LoadAnywhere first, then a scan of the ticket files by id prefix, because the index skips a file whose frontmatter does not parse. Any other read error refuses the whole rm with exit 3 unreadable_ticket, names the file and the parse error, and writes nothing (DoD 5). add is unchanged (resolveRef). Two new tests cover the shared handle and two kinds of broken file, each by handle and by full id. A second release-note line says the same."
round: 4
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: refusing rm for an existing but unreadable ticket file is deliberate and right - removing the line as missing would say something untrue, and nothing is written (checked: rm keep broken leaves both lines); the person can fix or delete the file and run rm again
  note: limit: the refusal wording for an ambiguous handle that matches no single line still reads 'names no ticket here' - wording only
  note: elsewhere: jaira epic rm keeps the same refusal for a gone ticket (internal/cli/epics.go:202), filed as QXGY2Q
test-verdict: "pass: go vet + go test -race ./internal/cli -run 'Milestone|TestRm' RC=0 (targeted per house rule; full suite is the main session's before the PR); DoD 1-5 verified in the tree and by test; scratch board: rm <handle> of a gone line sharing a handle with an existing ticket outside the milestone -> removed, 'missing', exit 0; repeat -> Nothing to do exit 0; unreadable file -> exit 3 with the parse error, line kept; two parallel rm on one milestone both landed"
hunt-verdict: "pass: bughunt done at 2a8436498, 0 change, 0 pre-existing; hunt run by the worker itself, not a fresh reader"
review-verdict: "accept: DoD 4 and 5 met; go test ./internal/cli -run 'TestRm|Milestone' passes; reproduced on a scratch board: unreadable file refuses rm (exit 3, names the parse error) and keeps the line, also in a multi-name rm; once the file is deleted the same rm removes the line and says missing; odd input (foo/bar, ../x, zz) is refused as no_such_ticket, not as unreadable"
review-round: 4
review-verdict-gaps: |-
  note: limit: refusing rm for an existing but unreadable ticket file is deliberate and right - removing the line as missing would say something untrue, and nothing is written (checked: rm keep broken leaves both lines); the person can fix or delete the file and run rm again
  note: limit: the refusal wording for an ambiguous handle that matches no single line still reads 'names no ticket here' - wording only
  note: elsewhere: jaira epic rm keeps the same refusal for a gone ticket (internal/cli/epics.go:202), filed as QXGY2Q
review-check: |-
  1. cd /home/berk/git/.worktrees/jAIra-qt6etn && go build -o /tmp/jq ./cmd/jaira
  2. mkdir /tmp/qt && cd /tmp/qt && git init && git commit --allow-empty -m init && /tmp/jq init
  3. /tmp/jq create keep --goal g --context c --dod d ; /tmp/jq create broken --goal g --context c --dod d - write down both 6-letter handles (KEEP, BROKEN)
  4. /tmp/jq milestone create m1 KEEP BROKEN
  5. echo junk > .jaira/tickets/*BROKEN*.md
  6. /tmp/jq milestone rm m1 KEEP BROKEN; echo $? - you see '"BROKEN" names a ticket jaira cannot read (...: file does not begin with '---') - fix the file, then run rm again' and 3; cat .jaira/milestones/m1-*.md still lists both ids
  7. rm .jaira/tickets/*BROKEN*.md ; /tmp/jq milestone rm m1 BROKEN; echo $? - you see 'BROKEN removed from "m1" (its ticket is missing: no file, no ref, not filed)' and 0
  8. Shared handle: go test -count=1 ./internal/cli -run TestRmTakesOutAGoneLineWhoseHandleAnotherTicketCarries - ok (a handle collision cannot be made by hand without forging an id)
  Wrong if: step 6 removes either line or says 'no file, no ref'; step 7 refuses or exits non-zero; step 8 fails.
---

# jaira milestone rm nimmt keine ID heraus, deren Ticket es nicht mehr gibt

## Definition of Done

- [x] jaira milestone rm <m> <id einer fehlenden Ticket> nimmt die Zeile heraus, exit 0, und meldet, dass das Ticket fehlte
  proof: internal/cli/milestones.go editMembers rm branch + memberNamed; binary on scratch board: rm media ak881r -> exit 0, 'its ticket is missing'
- [x] Test dafuer
  proof: internal/cli/milestones_test.go TestRmTakesOutALineWhoseTicketIsGone (full id, handle, lower-case handle; unknown name still exit 3)
- [x] Release-Notiz in core/release/notes/<ID>.md
  proof: core/release/notes/QT6ETN.md:1
- [x] rm <handle> nimmt auch dann die verschwundene Zeile heraus (oder fragt eindeutig nach), wenn ein bestehendes Ticket dieselbe Kurz-ID traegt
  proof: internal/cli/milestones.go editMembers rm loop (memberNamed when the named ticket is no line); TestRmTakesOutAGoneLineWhoseHandleAnotherTicketCarries
- [x] Eine vorhandene, aber nicht lesbare Ticket-Datei gilt nicht als fehlend: rm nennt den Lesefehler statt 'no file, no ref, not filed'
  proof: internal/cli/milestones.go ticketGone + unreadableTicket; TestRmNamesTheReadErrorOfAnUnreadableTicket (no frontmatter and broken frontmatter, by handle and full id: exit 3, line kept)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 02:05 · Berk** — Ursache: internal/cli/milestones.go:461 editMembers ruft resolveAll (milestones.go:792) fuer add UND rm; resolveRef (internal/cli/tickets.go:1919-1925) lehnt jede ID ohne Ticket ab. Fuer rm ist das falsch: dort ist die Zeile im Milestone das Ziel, nicht das Ticket. Entscheidungen (ohne Rueckfrage, Default): rm nimmt ein Argument, das kein Ticket nennt, als Zeile, wenn es eine Member-ID voll oder als Handle (Gross/klein egal) trifft; trifft es keine Zeile, bleibt die Ablehnung (Tippfehler). --json bekommt 'missing' mit den Handles, nur wenn nicht leer. add bleibt unveraendert.
- **2026-11-30 02:06 · Berk** — Geschwister: jaira epic rm (internal/cli/epics.go:202) hat denselben Fehler; nicht hier gefixt, weil core/epic.Assign nur fertige IDs nimmt und der Fix dort eine API-Aenderung waere - als QXGY2Q (follows QT6ETN) angelegt. milestone create <name> <ids> (milestones.go:134) bleibt bei resolveAll: dort ist es ein add. Mehrdeutiger Handle (zwei Zeilen mit gleichem Handle) wird abgelehnt statt geraten (memberNamed).
- **2026-11-30 02:07 · Berk** — critique: milestones.go:490 - missing bekommt die ID je Argument; derselbe Name zweimal (AK881R ak881r) steht doppelt in --json missing. Nur anhaengen, wenn noch nicht drin. Sonst nichts: Ort (editMembers, einziger Pfad fuer add/rm) passt, memberNamed hat einen Aufrufer und gehoert zu dieser Entscheidung; resolveRef fasst schon heute jeden Fehler zu 'no ticket' zusammen, also geht keine Meldung verloren.
- **2026-11-30 02:08 · Berk** — critique round 2: der eine Befund (missing doppelt) ist mit ec0573974 behoben und durch den Test abgedeckt (geprueft: ohne Fix zeigt er die Doppelung). Nichts weiter.
- **2026-11-30 02:09 · Berk** — bughunt: pre-existing: internal/cli/epics.go:202 - class: rm resolves names as tickets, so a line whose ticket is gone cannot be removed; example: jaira epic rm <e> <gone id> exits 3 'does not name a ticket here'; filed as QXGY2Q (follows QT6ETN); ran: read only
- **2026-11-30 02:09 · Berk** — bughunt: done at baffe2652 - 1 finding (0 change, 1 pre-existing) in 1 module (internal/cli/milestones.go editMembers/memberNamed), first hunt, run by the worker itself (brief forbade subagents), so not a reader without the ticket; concurrency: two parallel rm on one milestone both landed; error paths: a refused name aborts inside milestone.Edit before the write (good name in the same call not removed); input: handle any case, duplicate name, ambiguous handle refused; edge not filed: a handle of a gone line that also resolves to another existing ticket takes the ticket path and leaves the line (needs a handle collision, rare); permissions n/a
- **2026-11-30 02:09 · Berk** — report: milestone rm takes out a line whose ticket is gone and says so | review, not run (brief: stop at review) | review needs a fresh agent; QXGY2Q (epic rm) filed
- **2026-11-30 02:13 · Berk** — review: done at baffe2652
- **2026-11-30 02:32 · Berk** — Given back from signoff: Berk 30.11.2026 'QT6ETN: fixen' - die beiden Randfaelle aus dem Review: (1) eine verschwundene Zeile mit derselben Kurz-ID wie ein bestehendes Ticket bleibt stehen (rm <handle> sagt 'Nothing to do'); (2) eine Ticket-Datei, die existiert, aber nicht lesbar ist, wird als 'fehlt' entfernt mit dem falschen Text 'no file, no ref, not filed'.
- **2026-11-30 02:36 · Berk** — fix round 30.11.: rm resolves each name with LoadAnywhere itself (not resolveRef, which folds every error into no_such_ticket). NotFound/Ambiguous -> matched against the milestone's lines; any other read error -> refused exit 3 unreadable_ticket. A name whose ticket exists but is no line here is tried as a line handle first (DoD 4); if no line matches it stays 'Nothing to do' as before. A matched line is reported missing only if ticketGone: LoadAnywhere NotFound AND no file in .jaira/tickets whose name starts with the id - needed because idIndex skips a file whose frontmatter does not parse, so a header-broken file looks NotFound. Chose refusal (exit 3) over 'remove anyway with the error text': the line still points at a real file. Exit 3 not 1: nothing written, same as the other rm refusals.
- **2026-11-30 02:36 · Berk** — critique (round after give-back, read the delta since baffe2652): one finding - memberNamed's comment is stale (names resolveRef, misses the shared-handle case). Let stand: the file-name scan in ticketGone (needed: idIndex skips header-broken files, so LoadAnywhere says NotFound); ErrAmbiguous treated like NotFound for rm (memberNamed narrows it to the milestone's lines); the 'declares no ticket id' branch (reachable by a hand edit that drops the id).
- **2026-11-30 02:36 · Berk** — critique finding fixed: memberNamed comment rewritten.
- **2026-11-30 02:37 · Berk** — critique pass 2: the one finding (memberNamed comment) is addressed in 2a8436498; nothing else read, none.
- **2026-11-30 02:38 · Berk** — bughunt: done at 2a8436498 - 0 change, 0 pre-existing new in internal/cli/milestones.go editMembers/ticketGone/unreadableTicket/memberNamed; run by the worker itself (brief forbids subagents), so not a reader without the ticket. Checked: concurrency - all line matching and the file scan run inside milestone.Edit's lock, two parallel rm on one milestone both landed; error paths - an unreadable ticket aborts inside Edit before the save (line kept, test); input - id prefix scan uses the full 26-char id so no other file can match; handle any case. Edge, not a blocker, same as round 1: an ambiguous handle that matches two lines is refused with 'names no ticket here and no single line' - wording says 'no ticket' though two exist.
- **2026-11-30 02:38 · Berk** — report: rm takes out a gone line behind a shared handle; an unreadable ticket file refuses rm with its read error (exit 3) | review, not run (brief: stop at review) | review needs a fresh agent
- **2026-11-30 02:53 · Berk** — review: done at 2a8436498
- **2026-12-07 10:42 · Berk** — Berk accepted in the chat on 07.12.2026, Claude executed the move
- **2026-12-22 19:57 · Sascha** — Sascha took this ticket over from Berk
- **2026-12-22 19:58 · Sascha** — Sascha hat nur den Namen eines fremden Projekts aus dem Kontext entfernt (das Repo ist oeffentlich). Das Ticket gehoert weiter Berk, Lane und Inhalt sind unveraendert. Vor der naechsten Aenderung einmal: jaira pull QT6ETN
