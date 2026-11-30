---
id: 01M8N2J5W69DK9T1M8W0QT6ETN
title: "jaira milestone rm nimmt keine ID heraus, deren Ticket es nicht mehr gibt"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Ein Milestone laesst sich von einer Zeile befreien, deren Ticket weg ist; rm lehnt eine solche ID nicht ab, sondern nimmt die Zeile heraus und sagt, dass das Ticket fehlte."
context: |-
  Berk, 30.11.2026, Repo requirementsgenie: Ticket AK881R (01M4GMPVZQQHCG7HXEBXAK881R) gibt es nicht mehr - weder Datei noch Ref (am 29.10. abgelehnt, wiederhergestellt, Datei entfernt; Snapshot 01.11. 'removed').
  Die Milestones lastenheft-media und paket-import listen die ID noch, die TUI zeigt sie mit 'not on this board'.
  'jaira milestone rm lastenheft-media 01M4GMPVZQQHCG7HXEBXAK881R' lehnt ab: 'does not name a ticket here, so the link would point at nothing'. Der Satz passt zu add, nicht zu rm.
  Es gibt keinen Weg ohne Handedit, eine solche Zeile loszuwerden.
  Verwandt: PBDMS4 (signoff) zaehlt unbekannte IDs nicht mehr als offen, laesst die Zeile aber stehen.
definition-of-done: "jaira milestone rm <m> <id einer fehlenden Ticket> nimmt die Zeile heraus, exit 0, und meldet, dass das Ticket fehlte"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-11-30T01:54:25Z
updated-at: 2026-11-30T02:36:15Z
updated-by: Berk
claimed-by: worker-qt6etn
claimed-at: 2026-11-30T02:33:54Z
outcome-what: "milestone rm: a name that is no ticket is matched against the milestone's own lines (full id or handle, any case, via memberNamed) and that line is removed; the output adds '(its ticket is missing ...)', --json adds 'missing'. A name that matches no single line is still refused, exit 3, with rm wording. add unchanged. Help text and release note."
outcome-why: "editMembers resolved every argument through resolveRef, which refuses an id with no ticket - right for add, wrong for rm, which left a milestone line to a deleted ticket removable only by hand."
outcome-resolves: "rm <m> <id of a missing ticket> takes the line out, exits 0 and says the ticket was missing (TestRmTakesOutALineWhoseTicketIsGone; binary on a scratch board). Checked: concurrency - all matching happens inside milestone.Edit under its lock and touched/missing reset per call; error paths - a refused name aborts before the write (Edit returns before saving); input - handle in lower case, ambiguous handle refused; permissions n/a."
review-summary: "internal/cli/milestones.go editMembers no longer resolves every argument up front for rm. Each argument is still looked up as a ticket (resolveRef); for add a miss is refused exactly as before (exit 3). For rm a miss is kept aside and, inside the locked milestone.Edit, matched against the milestone's own lines by full id or handle in any case (new memberNamed; two lines with the same handle are refused, not guessed). A match is removed in the same single write as the other ids and reported with '(its ticket is missing: no file, no ref, not filed)'; --json adds a 'missing' list (each id once) only when non-empty. An argument that matches neither a ticket nor a line still exits 3 no_such_ticket, and nothing is written. rm --help gained one sentence; release note is one unwrapped line. Test TestRmTakesOutALineWhoseTicketIsGone covers full id, handle, lower-case handle, the duplicate name and the typo refusal. milestone.Edit calls its closure once (core/milestone/write.go:144-193), so dropping the reset guard in baffe2652 is safe."
round: 3
back-from: signoff
back-by: person
back-count: 1
review-gaps: |-
  note: edge: a gone line whose handle equals an existing ticket's handle - rm <m> <handle> resolves to the existing ticket, finds it not in the milestone and prints 'Nothing to do' (exit 0) while the dead line stays; the full id still removes it. Needs a handle collision, rare; fix would be to try memberNamed when the resolved ticket is not a member
  note: edge: rm treats ANY resolveRef failure as 'gone' (resolveRef folds every LoadAnywhere error into no_such_ticket, tickets.go:1919-1925) - a ticket file that exists but fails to parse has its line removed with the text 'no file, no ref, not filed', which is then untrue; fix: check errors.Is(err, ticket.ErrNotFound) from s.LoadAnywhere before taking the gone path
  note: elsewhere: jaira epic rm has the same refusal for a gone ticket (internal/cli/epics.go:202), already filed as QXGY2Q
test-verdict: "pass: go build ./..., go vet ./internal/cli green; go test -race ./internal/cli -run 'TestRm|Milestone' ok (full suite not run, brief: targeted only); DoD 1-3 verified (test run, release note line 1); binary on a scratch board: rm by handle exit 0 with 'its ticket is missing', rm of a good gone line plus an unknown name exit 3 and nothing written, two parallel rm of two gone lines both land"
hunt-verdict: "pass: bughunt done at baffe2652, 0 change, 1 pre-existing filed as QXGY2Q (epic rm); hunt run by the worker itself, not a fresh agent"
review-verdict: "accept: DoD 1-3 met; targeted tests pass; reproduced on a scratch board (rm by handle exit 0 with the missing note, --json missing listed once, typo and second rm exit 3, add of a gone id still exit 3); two rare edges noted, no blocker"
review-round: 2
review-verdict-gaps: |-
  note: edge: a gone line whose handle equals an existing ticket's handle - rm <m> <handle> resolves to the existing ticket, finds it not in the milestone and prints 'Nothing to do' (exit 0) while the dead line stays; the full id still removes it. Needs a handle collision, rare; fix would be to try memberNamed when the resolved ticket is not a member
  note: edge: rm treats ANY resolveRef failure as 'gone' (resolveRef folds every LoadAnywhere error into no_such_ticket, tickets.go:1919-1925) - a ticket file that exists but fails to parse has its line removed with the text 'no file, no ref, not filed', which is then untrue; fix: check errors.Is(err, ticket.ErrNotFound) from s.LoadAnywhere before taking the gone path
  note: elsewhere: jaira epic rm has the same refusal for a gone ticket (internal/cli/epics.go:202), already filed as QXGY2Q
review-check: |-
  1. cd /home/berk/git/.worktrees/jAIra-qt6etn && go build -o /tmp/jaira-qt6etn ./cmd/jaira
  2. Make a scratch board: mkdir /tmp/qt && cd /tmp/qt && git init && git commit --allow-empty -m init && /tmp/jaira-qt6etn init
  3. /tmp/jaira-qt6etn create keep --goal g --context c --dod d and /tmp/jaira-qt6etn create gone --goal g --context c --dod d; note both handles (last 6 characters of the ids shown).
  4. /tmp/jaira-qt6etn milestone create m1 <keep-handle> <gone-handle>
  5. Delete the ticket file: rm .jaira/tickets/*<gone-handle>*
  6. /tmp/jaira-qt6etn milestone rm m1 <gone-handle>; echo $? - you see '<HANDLE> removed from "m1" (its ticket is missing: no file, no ref, not filed)', 'm1 now holds 1 ticket(s).' and 0.
  7. Run the same command again - you see 'names no ticket here and no single line of milestone "m1"' and exit 3.
  8. /tmp/jaira-qt6etn milestone add m1 <gone-handle> - still refused with 'does not name a ticket here', exit 3.
  Wrong if: step 6 refuses the handle or exits non-zero, the line is still in .jaira/milestones/m1-*.md, or step 8 adds the line.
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
